package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"sync"
	"time"

	"quintatimer-screen/internal/cache"
	"quintatimer-screen/internal/config"
	"quintatimer-screen/internal/eventimage"
	"quintatimer-screen/internal/model"
	"quintatimer-screen/internal/ranking"
	"quintatimer-screen/internal/source"
)

const (
	pollTimeout      = 20 * time.Second
	maxBackoff       = 60 * time.Second
	imageRetryEvery  = 30 * time.Second
	maxArrivalEvents = 3
	maxErrorLen      = 240
)

// Emitter envía eventos al frontend (en Wails, runtime.EventsEmit).
type Emitter func(event string, payload any)

// TestResult es el resultado de "Probar conexión".
type TestResult struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
	Count   int    `json:"count"`
}

// Service es la única fuente de verdad: consulta la fuente, calcula el
// ranking, detecta llegadas y mantiene el último estado válido.
type Service struct {
	log    *slog.Logger
	dir    string
	emit   Emitter
	client *http.Client
	// imageClient tiene un timeout mayor que el de sondeo: las imágenes del
	// evento pueden pesar varios MB.
	imageClient *http.Client

	mu          sync.RWMutex
	cfg         config.Config
	runners     []model.Runner
	boards      []model.ModalityBoard
	event       model.EventInfo
	tracker     *ranking.Tracker
	status      model.Status
	version     int64
	contentHash string
	imageGen    int
	imageTried  time.Time
	imageBusy   bool

	runMu  sync.Mutex
	cancel context.CancelFunc
	done   chan struct{}
}

func New(dir string, log *slog.Logger, emit Emitter, cfg config.Config, client *http.Client) *Service {
	s := &Service{log: log, dir: dir, emit: emit, cfg: cfg, client: client}
	s.imageClient = &http.Client{Timeout: 45 * time.Second}
	s.tracker = ranking.NewTracker(nil, nil, false)
	s.restoreCache()
	return s
}

func (s *Service) restoreCache() {
	d, err := cache.Load(s.dir)
	if err != nil {
		s.log.Warn("caché no disponible", "error", err)
	}
	if d == nil {
		return
	}
	ordered, boards := ranking.Rank(d.Snapshot.Runners)
	s.runners, s.boards, s.event = ordered, boards, d.Snapshot.Event
	s.tracker = ranking.NewTracker(d.Seen, d.Recent, d.Seeded)
	s.status = model.Status{Loaded: true, LastUpdate: d.SavedAt.Format(time.RFC3339)}
	if _, err := os.Stat(filepath.Join(s.dir, "event-image")); err == nil && s.event.ImageVersion != "" {
		s.imageGen = 1
	}
	s.log.Info("estado restaurado desde caché", "corredores", len(ordered))
}

// Start inicia el ciclo de actualización con la configuración vigente.
func (s *Service) Start(parent context.Context) {
	s.runMu.Lock()
	defer s.runMu.Unlock()
	s.startLocked(parent)
}

func (s *Service) startLocked(parent context.Context) {
	s.mu.RLock()
	cfg := s.cfg
	s.mu.RUnlock()

	src, err := source.FromConfig(cfg, s.client, s.dir)
	if err != nil {
		s.log.Error("no se pudo crear la fuente", "error", err)
		s.markOffline(cfg.Source, err)
		return
	}
	ctx, cancel := context.WithCancel(parent)
	s.cancel = cancel
	s.done = make(chan struct{})
	s.log.Info("fuente iniciada", "fuente", src.Name(), "intervaloSeg", cfg.IntervalSec)
	go s.run(ctx, src, time.Duration(cfg.IntervalSec)*time.Second, s.done)
}

func (s *Service) stopLocked() {
	if s.cancel == nil {
		return
	}
	s.cancel()
	select {
	case <-s.done:
	case <-time.After(5 * time.Second):
		s.log.Warn("el ciclo de actualización tardó en detenerse")
	}
	s.cancel, s.done = nil, nil
}

func (s *Service) Stop() {
	s.runMu.Lock()
	defer s.runMu.Unlock()
	s.stopLocked()
}

// Apply guarda la nueva configuración y reinicia la fuente. Si cambió el
// origen de datos, descarta el estado anterior para no mezclar eventos.
func (s *Service) Apply(parent context.Context, cfg config.Config) {
	s.runMu.Lock()
	defer s.runMu.Unlock()
	s.stopLocked()

	s.mu.Lock()
	changed := identity(s.cfg) != identity(cfg)
	s.cfg = cfg
	if changed {
		s.resetLocked()
	}
	s.mu.Unlock()
	if changed {
		s.log.Info("cambió el origen de datos; estado reiniciado", "fuente", cfg.Source)
		s.broadcast()
	}
	s.startLocked(parent)
}

func identity(c config.Config) string {
	switch c.Source {
	case config.SourceQuintaTimer:
		return c.Source + "|" + c.APIBase + "|" + c.EventSlug
	case config.SourceNetFile:
		return c.Source + "|" + c.NetFilePath + "|" + c.NetFileBackup
	default:
		return c.Source
	}
}

func (s *Service) resetLocked() {
	s.runners, s.boards, s.event = nil, nil, model.EventInfo{}
	s.tracker = ranking.NewTracker(nil, nil, false)
	s.status = model.Status{}
	s.contentHash, s.imageGen, s.imageTried = "", 0, time.Time{}
	_ = os.Remove(filepath.Join(s.dir, cache.FileName))
	_ = os.Remove(filepath.Join(s.dir, "event-image"))
	_ = os.Remove(filepath.Join(s.dir, "event-image.url"))
}

func (s *Service) Config() config.Config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg
}

func (s *Service) run(ctx context.Context, src source.DataSource, interval time.Duration, done chan struct{}) {
	defer close(done)
	failures := 0
	for {
		err := s.safePoll(ctx, src)
		wait := interval
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			failures++
			wait = interval << min(failures-1, 5)
			if wait > maxBackoff {
				wait = maxBackoff
			}
			if failures == 1 || failures%10 == 0 {
				s.log.Warn("fallo al actualizar", "fuente", src.Name(), "intentos", failures, "error", err)
			}
		} else {
			if failures > 0 {
				s.log.Info("conexión recuperada", "fuente", src.Name(), "intentosFallidos", failures)
			}
			failures = 0
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

func (s *Service) safePoll(ctx context.Context, src source.DataSource) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("error interno: %v", r)
			s.log.Error("panic en el ciclo de actualización", "panic", r, "stack", string(debug.Stack()))
			s.markOffline(src.Name(), err)
		}
	}()
	pctx, cancel := context.WithTimeout(ctx, pollTimeout)
	defer cancel()
	snap, ferr := src.Fetch(pctx)
	if errors.Is(ferr, source.ErrNoFile) {
		s.markWaiting(src.Name())
		return nil
	}
	if ferr != nil {
		if ctx.Err() != nil {
			return ferr
		}
		s.markOffline(src.Name(), ferr)
		return ferr
	}
	s.ingest(ctx, src.Name(), snap)
	return nil
}

func (s *Service) markWaiting(srcName string) {
	s.mu.Lock()
	changed := !s.status.Online || !s.status.Waiting || s.status.Error != ""
	s.status.Online, s.status.Waiting, s.status.Error, s.status.Source = true, true, "", srcName
	s.mu.Unlock()
	if changed {
		s.broadcast()
	}
}

func (s *Service) markOffline(srcName string, err error) {
	msg := err.Error()
	if len(msg) > maxErrorLen {
		msg = msg[:maxErrorLen] + "…"
	}
	s.mu.Lock()
	changed := s.status.Online || s.status.Error != msg || s.status.Source != srcName
	s.status.Online, s.status.Error, s.status.Source = false, msg, srcName
	s.mu.Unlock()
	if changed {
		s.broadcast()
	}
}

func (s *Service) ingest(ctx context.Context, srcName string, snap *model.Snapshot) {
	var arrivals []model.Runner
	var persist *cache.Data

	s.mu.Lock()
	changed := !s.status.Online || s.status.Error != "" || s.status.Waiting
	s.status.Online, s.status.Loaded, s.status.Waiting, s.status.Error, s.status.Source = true, true, false, "", srcName
	s.status.LastUpdate = time.Now().Format(time.RFC3339)

	if snap != nil {
		if prev, next := eventKey(s.event), eventKey(snap.Event); prev != "" && next != "" && prev != next {
			s.log.Info("cambió el evento del origen; se reinicia la línea base", "antes", prev, "ahora", next)
			s.tracker = ranking.NewTracker(nil, nil, false)
			s.runners = nil
		}
		ordered, boards := ranking.Rank(ranking.MergeArrival(s.runners, snap.Runners))
		arrivals = s.tracker.Update(ordered)
		hash := hashContent(ordered, snap.Event)
		if hash != s.contentHash {
			s.contentHash = hash
			changed = true
			persist = &cache.Data{
				Snapshot: model.Snapshot{Event: snap.Event, Runners: ordered},
				Seen:     s.tracker.Seen(),
				Recent:   s.tracker.RecentOldestFirst(),
				Seeded:   s.tracker.Seeded(),
			}
		}
		if snap.Event.ImageURL != s.event.ImageURL {
			s.imageGen, s.imageTried = 0, time.Time{}
		}
		s.runners, s.boards, s.event = ordered, boards, snap.Event
	}
	imageURL := s.event.ImageURL
	s.mu.Unlock()

	if persist != nil {
		if err := cache.Save(s.dir, persist); err != nil {
			s.log.Warn("no se pudo guardar la caché", "error", err)
		}
	}
	if changed {
		s.broadcast()
	}
	if len(arrivals) > maxArrivalEvents {
		arrivals = arrivals[len(arrivals)-maxArrivalEvents:]
	}
	for _, r := range arrivals {
		s.log.Info("nueva llegada", "dorsal", r.Bib, "modalidad", r.ModalityShort, "posicion", r.Position)
		s.emit("arrival", r)
	}
	s.ensureImage(ctx, imageURL)
}

func (s *Service) ensureImage(ctx context.Context, imageURL string) {
	if imageURL == "" {
		return
	}
	s.mu.Lock()
	if s.imageBusy || s.imageGen > 0 || time.Since(s.imageTried) < imageRetryEvery {
		s.mu.Unlock()
		return
	}
	s.imageBusy, s.imageTried = true, time.Now()
	s.mu.Unlock()
	s.log.Info("descargando imagen del evento", "url", imageURL)

	go func() {
		defer func() {
			if r := recover(); r != nil {
				s.log.Error("panic descargando imagen", "panic", r)
			}
			s.mu.Lock()
			s.imageBusy = false
			s.mu.Unlock()
		}()
		_, err := eventimage.Ensure(ctx, s.imageClient, s.dir, imageURL)
		if err != nil {
			s.log.Warn("no se pudo obtener la imagen del evento", "error", err)
			return
		}
		s.mu.Lock()
		stillCurrent := s.event.ImageURL == imageURL
		if stillCurrent {
			s.imageGen++
		}
		s.mu.Unlock()
		if stillCurrent {
			s.log.Info("imagen del evento lista")
			s.broadcast()
		}
	}()
}

// eventKey identifica al evento: el slug si existe, y si no el nombre.
func eventKey(e model.EventInfo) string {
	if e.Slug != "" {
		return e.Slug
	}
	return e.Name
}

func hashContent(r []model.Runner, ev model.EventInfo) string {
	raw, _ := json.Marshal(struct {
		R []model.Runner
		E model.EventInfo
	}{r, ev})
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// State devuelve la foto actual para el frontend.
func (s *Service) State() model.State {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.stateLocked()
}

func (s *Service) stateLocked() model.State {
	ev := s.event
	if s.imageGen > 0 && ev.ImageVersion != "" {
		ev.ImageVersion += "." + strconv.Itoa(s.imageGen)
	} else {
		ev.ImageVersion = ""
	}
	boards := s.boards
	if boards == nil {
		boards = []model.ModalityBoard{}
	}
	return model.State{
		Event:      ev,
		Modalities: boards,
		Recent:     s.tracker.Recent(),
		Status:     s.status,
		Version:    s.version,
	}
}

func (s *Service) broadcast() {
	s.mu.Lock()
	s.version++
	st := s.stateLocked()
	s.mu.Unlock()
	s.emit("state", st)
}

// Runners devuelve todos los corredores en orden de llegada (el último en
// registrarse queda al final).
func (s *Service) Runners() []model.Runner {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]model.Runner{}, s.runners...)
}

// ResetRace borra los datos de la carrera (corredores, llegadas, caché y copia
// propia) y reinicia la fuente. Conserva la configuración, el PIN y las imágenes.
func (s *Service) ResetRace(parent context.Context) {
	s.runMu.Lock()
	defer s.runMu.Unlock()
	s.stopLocked()

	s.mu.Lock()
	s.runners, s.boards, s.event = nil, nil, model.EventInfo{}
	s.tracker = ranking.NewTracker(nil, nil, false)
	s.status = model.Status{Online: true, Waiting: true, Source: s.status.Source}
	s.contentHash = ""
	s.mu.Unlock()

	for _, name := range []string{cache.FileName, source.CopyFileName, source.CopyFileName + ".bad"} {
		if err := os.Remove(filepath.Join(s.dir, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
			s.log.Warn("no se pudo borrar archivo al reiniciar", "archivo", name, "error", err)
		}
	}
	s.log.Info("carrera reiniciada por el administrador")
	s.broadcast()
	s.startLocked(parent)
}

// Lookup busca un dorsal entre quienes ya registran llegada.
func (s *Service) Lookup(bib int) model.LookupResult {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.status.Loaded {
		return model.LookupResult{Message: "Aún no hay resultados disponibles"}
	}
	for _, r := range s.runners {
		if r.Bib == bib {
			return model.LookupResult{Found: true, Runner: r}
		}
	}
	return model.LookupResult{Message: fmt.Sprintf("El dorsal %d aún no registra llegada", bib)}
}

// Test consulta la fuente indicada sin alterar el estado actual.
func (s *Service) Test(ctx context.Context, cfg config.Config) TestResult {
	if err := cfg.Validate(); err != nil {
		return TestResult{Message: err.Error()}
	}
	// Probar conexión no debe tocar la copia propia: solo informa.
	src, err := source.FromConfig(cfg, s.client, "")
	if err != nil {
		return TestResult{Message: err.Error()}
	}
	ctx, cancel := context.WithTimeout(ctx, pollTimeout)
	defer cancel()
	snap, err := src.Fetch(ctx)
	if errors.Is(err, source.ErrNoFile) {
		return TestResult{OK: true, Message: "La carpeta es accesible, pero todavía no contiene archivos de resultados (.racecheck, .csv o .json)."}
	}
	if err != nil {
		return TestResult{Message: err.Error()}
	}
	if snap == nil {
		return TestResult{OK: true, Message: "Conexión correcta"}
	}
	name := snap.Event.Name
	if name == "" {
		name = src.Name()
	}
	return TestResult{OK: true, Count: len(snap.Runners), Message: fmt.Sprintf("Conectado a «%s»: %d corredores con llegada", name, len(snap.Runners))}
}

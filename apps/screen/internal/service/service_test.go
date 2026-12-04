package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"quintatimer-screen/internal/config"
	"quintatimer-screen/internal/model"
	"quintatimer-screen/internal/source"
)

type recorder struct {
	mu     sync.Mutex
	states []model.State
	arr    []model.Runner
}

func (r *recorder) emit(ev string, p any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch ev {
	case "state":
		r.states = append(r.states, p.(model.State))
	case "arrival":
		r.arr = append(r.arr, p.(model.Runner))
	}
}

type fakeAPI struct {
	mu    sync.Mutex
	count int // participantes publicados (los primeros N del fixture)
	down  bool
	salt  int // cambia los ids como al reinsertar todo en cada subida
	all   []json.RawMessage
}

func newFakeAPI(t *testing.T) *fakeAPI {
	raw, err := os.ReadFile("../source/testdata/participants.json")
	if err != nil {
		t.Fatal(err)
	}
	var res struct {
		Participants []json.RawMessage `json:"participants"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		t.Fatal(err)
	}
	return &fakeAPI{all: res.Participants}
}

func (f *fakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.down {
		http.Error(w, "caído", http.StatusBadGateway)
		return
	}
	if r.URL.Path == "/api/events/demo" {
		_, _ = w.Write([]byte(`{"name":"Demo  Race","slug":"demo","date":"2026-11-21T00:00:00Z","imageUrl":""}`))
		return
	}
	if r.URL.Path != "/api/events/demo/participants" {
		http.NotFound(w, r)
		return
	}
	parts := make([]map[string]any, 0, f.count)
	for i, raw := range f.all[:f.count] {
		var m map[string]any
		_ = json.Unmarshal(raw, &m)
		m["id"] = fmt.Sprintf("%d-%d", f.salt, i)
		parts = append(parts, m)
	}
	body, _ := json.Marshal(map[string]any{"participants": parts, "totalCount": f.count})
	_, _ = w.Write(body)
}

func newTestService(t *testing.T, dir string, api string) (*Service, *recorder, source.DataSource) {
	t.Helper()
	rec := &recorder{}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	cfg := config.Default()
	cfg.EventSlug = "demo"
	cfg.APIBase = api + "/api"
	s := New(dir, log, rec.emit, cfg, http.DefaultClient)
	src, err := source.FromConfig(cfg, http.DefaultClient, dir)
	if err != nil {
		t.Fatal(err)
	}
	return s, rec, src
}

func TestServiceLifecycle(t *testing.T) {
	api := newFakeAPI(t)
	api.count = 5
	srv := httptest.NewServer(api)
	defer srv.Close()
	dir := t.TempDir()
	ctx := context.Background()

	s, rec, src := newTestService(t, dir, srv.URL)
	if err := s.safePoll(ctx, src); err != nil {
		t.Fatal(err)
	}
	st := s.State()
	if !st.Status.Online || !st.Status.Loaded || st.Event.Name != "Demo Race" {
		t.Fatalf("estado inicial: %+v", st.Status)
	}
	if len(rec.arr) != 0 || len(st.Recent) != 0 {
		t.Fatalf("la primera lectura no debe anunciar llegadas: %d", len(rec.arr))
	}

	api.mu.Lock()
	api.count = 8
	api.mu.Unlock()
	if err := s.safePoll(ctx, src); err != nil {
		t.Fatal(err)
	}
	if len(rec.arr) != 3 || len(s.State().Recent) != 3 {
		t.Fatalf("llegadas=%d recientes=%d", len(rec.arr), len(s.State().Recent))
	}

	api.mu.Lock()
	api.down = true
	api.mu.Unlock()
	if err := s.safePoll(ctx, src); err == nil {
		t.Fatal("esperaba error con la API caída")
	}
	off := s.State()
	if off.Status.Online || off.Status.Error == "" || off.Status.LastUpdate == "" {
		t.Errorf("debe marcar sin conexión: %+v", off.Status)
	}
	total := 0
	for _, b := range off.Modalities {
		total += b.Total
	}
	if total != 8 {
		t.Errorf("debe conservar el último estado válido: %d", total)
	}

	s2, rec2, src2 := newTestService(t, dir, srv.URL)
	if got := s2.State(); !got.Status.Loaded || len(got.Recent) != 3 {
		t.Fatalf("restauración de caché: %+v", got.Status)
	}
	api.mu.Lock()
	api.down = false
	api.count = 9
	api.mu.Unlock()
	if err := s2.safePoll(ctx, src2); err != nil {
		t.Fatal(err)
	}
	if len(rec2.arr) != 1 {
		t.Errorf("tras reiniciar solo debe anunciar la llegada nueva: %d", len(rec2.arr))
	}
}

func TestReuploadWithNewIDsAnnouncesNothing(t *testing.T) {
	api := newFakeAPI(t)
	api.count = 20
	srv := httptest.NewServer(api)
	defer srv.Close()
	s, rec, src := newTestService(t, t.TempDir(), srv.URL)
	ctx := context.Background()
	if err := s.safePoll(ctx, src); err != nil {
		t.Fatal(err)
	}
	api.mu.Lock()
	api.salt = 1 // el backend reinsertó todo: ids nuevos, mismos corredores
	api.mu.Unlock()
	if err := s.safePoll(ctx, src); err != nil {
		t.Fatal(err)
	}
	if len(rec.arr) != 0 || len(s.State().Recent) != 0 {
		t.Fatalf("una re-subida no debe generar llegadas: %d", len(rec.arr))
	}
	api.mu.Lock()
	api.salt, api.count = 2, 21
	api.mu.Unlock()
	if err := s.safePoll(ctx, src); err != nil {
		t.Fatal(err)
	}
	if len(rec.arr) != 1 {
		t.Fatalf("debe anunciar solo al corredor nuevo: %d", len(rec.arr))
	}
}

func TestLookup(t *testing.T) {
	api := newFakeAPI(t)
	api.count = 123
	srv := httptest.NewServer(api)
	defer srv.Close()
	s, _, src := newTestService(t, t.TempDir(), srv.URL)

	if res := s.Lookup(38); res.Found || res.Message == "" {
		t.Errorf("sin datos: %+v", res)
	}
	if err := s.safePoll(context.Background(), src); err != nil {
		t.Fatal(err)
	}
	if res := s.Lookup(38); !res.Found || res.Runner.Name != "Hernán Sergio Sarmiento Punto" {
		t.Errorf("dorsal 38: %+v", res)
	}
	if res := s.Lookup(9999); res.Found || res.Message != "El dorsal 9999 aún no registra llegada" {
		t.Errorf("dorsal inexistente: %+v", res)
	}
}

func TestPanicRecovered(t *testing.T) {
	s, _, _ := newTestService(t, t.TempDir(), "http://127.0.0.1:1")
	if err := s.safePoll(context.Background(), panicSource{}); err == nil {
		t.Error("el panic debe convertirse en error")
	}
}

type panicSource struct{}

func (panicSource) Name() string { return "panic" }
func (panicSource) Fetch(context.Context) (*model.Snapshot, error) {
	panic("boom")
}

func TestImageFromEventIsDownloaded(t *testing.T) {
	imgServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var buf bytes.Buffer
		img := image.NewRGBA(image.Rect(0, 0, 2, 2))
		img.Set(0, 0, color.RGBA{R: 220, G: 110, B: 40, A: 255})
		if err := png.Encode(&buf, img); err != nil {
			t.Error(err)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(buf.Bytes())
	}))
	defer imgServer.Close()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/events/demo":
			_, _ = fmt.Fprintf(w, `{"name":"Demo","slug":"demo","date":"2026-11-21T00:00:00Z","imageUrl":%q}`, imgServer.URL+"/fondo.png")
		case "/api/events/demo/participants":
			_, _ = w.Write([]byte(`{"participants":[],"totalCount":0}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	dir := t.TempDir()
	s, _, src := newTestService(t, dir, srv.URL)
	s.imageClient = imgServer.Client()
	if err := s.safePoll(context.Background(), src); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if s.State().Event.ImageVersion != "" {
			if _, err := os.Stat(filepath.Join(dir, "event-image")); err != nil {
				t.Fatalf("la imagen debía quedar en disco: %v", err)
			}
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("la imagen del evento no se descargó")
}

func TestTestConnection(t *testing.T) {
	api := newFakeAPI(t)
	api.count = 123
	srv := httptest.NewServer(api)
	defer srv.Close()
	s, _, _ := newTestService(t, t.TempDir(), srv.URL)
	cfg := s.Config()
	if res := s.Test(context.Background(), cfg); !res.OK || res.Count != 123 {
		t.Errorf("%+v", res)
	}
	cfg.EventSlug = "no-existe"
	if res := s.Test(context.Background(), cfg); res.OK {
		t.Errorf("esperaba fallo: %+v", res)
	}
}

func rcContent(event string, bibs ...int) string {
	s := "1|" + event + "\r\n;1|10K\r\n;SEXO|NOMBRE|CHIP|DORSAL|MODALIDAD|CATEGORIA|TIEMPO|POSICION|POS.CAT.|RITMO\r\n"
	for i, b := range bibs {
		s += fmt.Sprintf("M|Corredor %d|QT%d|%d|10K|Open|00:%02d:00|%d|%d|04:00 min/Km\r\n", b, b, b, 20+i, i+1, i+1)
	}
	return s
}

func newFolderService(t *testing.T, watch string) (*Service, *recorder, source.DataSource) {
	t.Helper()
	rec := &recorder{}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	cfg := config.Default()
	cfg.Source, cfg.NetFilePath, cfg.IntervalSec = config.SourceNetFile, watch, 1
	dir := t.TempDir()
	s := New(dir, log, rec.emit, cfg, http.DefaultClient)
	src, err := source.FromConfig(cfg, http.DefaultClient, dir)
	if err != nil {
		t.Fatal(err)
	}
	return s, rec, src
}

func TestFolderWatchRecognizesNewParticipants(t *testing.T) {
	watch := t.TempDir()
	path := watch + "/carrera.racecheck"
	ctx := context.Background()
	s, rec, src := newFolderService(t, watch)

	if err := s.safePoll(ctx, src); err != nil {
		t.Fatal(err)
	}
	if st := s.State(); !st.Status.Online || !st.Status.Waiting || st.Status.Loaded {
		t.Fatalf("sin archivo debe quedar esperando, sin error: %+v", st.Status)
	}

	_ = os.WriteFile(path, []byte(rcContent("Carrera A", 1, 2, 3)), 0o600)
	if err := s.safePoll(ctx, src); err != nil {
		t.Fatal(err)
	}
	if st := s.State(); st.Status.Waiting || !st.Status.Loaded || len(rec.arr) != 0 {
		t.Fatalf("la primera lectura es línea base: %+v arrivals=%d", st.Status, len(rec.arr))
	}

	_ = os.WriteFile(path, []byte(rcContent("Carrera A", 1, 2, 3, 4, 5)), 0o600)
	if err := s.safePoll(ctx, src); err != nil {
		t.Fatal(err)
	}
	if len(rec.arr) != 2 || rec.arr[0].Bib != 4 || rec.arr[1].Bib != 5 {
		t.Fatalf("debía reconocer a los dorsales 4 y 5: %+v", rec.arr)
	}
	if got := s.State().Recent; len(got) != 2 || got[0].Bib != 5 {
		t.Errorf("recientes: %+v", got)
	}

	if err := s.safePoll(ctx, src); err != nil || len(rec.arr) != 2 {
		t.Errorf("sin cambios no debe anunciar: %v %d", err, len(rec.arr))
	}
}

func TestFolderWatchEventChangeResetsBaseline(t *testing.T) {
	watch := t.TempDir()
	path := watch + "/carrera.racecheck"
	ctx := context.Background()
	s, rec, src := newFolderService(t, watch)
	_ = os.WriteFile(path, []byte(rcContent("Carrera A", 1, 2, 3)), 0o600)
	if err := s.safePoll(ctx, src); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(path, []byte(rcContent("Carrera B", 10, 11, 12, 13)), 0o600)
	if err := s.safePoll(ctx, src); err != nil {
		t.Fatal(err)
	}
	if len(rec.arr) != 0 || len(s.State().Recent) != 0 {
		t.Fatalf("otro evento no debe anunciar a todos: %d", len(rec.arr))
	}
	_ = os.WriteFile(path, []byte(rcContent("Carrera B", 10, 11, 12, 13, 14)), 0o600)
	if err := s.safePoll(ctx, src); err != nil || len(rec.arr) != 1 || rec.arr[0].Bib != 14 {
		t.Fatalf("tras el reinicio sí reconoce nuevos: %v %+v", err, rec.arr)
	}
}

func TestFolderWatchKeepsArrivalOrderAndReset(t *testing.T) {
	watch := t.TempDir()
	path := watch + "/carrera.racecheck"
	ctx := context.Background()
	s, rec, src := newFolderService(t, watch)

	// Francisco (1:41) llega primero; luego Vicente (1:30) aparece al inicio del archivo.
	hdr := "1|Carrera A\r\n;1|10K\r\n;SEXO|NOMBRE|CHIP|DORSAL|MODALIDAD|CATEGORIA|TIEMPO|POSICION|POS.CAT.|RITMO\r\n"
	row := func(name string, bib int, tm string, pos int) string {
		return fmt.Sprintf("M|%s|QT%d|%d|10K|Open|%s|%d|%d|04:00 min/Km\r\n", name, bib, bib, tm, pos, pos)
	}
	_ = os.WriteFile(path, []byte(hdr+row("Francisco", 1, "01:41:00", 1)), 0o600)
	if err := s.safePoll(ctx, src); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(path, []byte(hdr+row("Vicente", 2, "01:30:00", 1)+row("Francisco", 1, "01:41:00", 2)), 0o600)
	if err := s.safePoll(ctx, src); err != nil {
		t.Fatal(err)
	}
	got := s.Runners()
	if len(got) != 2 || got[0].Bib != 1 || got[1].Bib != 2 {
		t.Fatalf("orden de llegada: %+v", got)
	}
	if top := s.State().Modalities[0].Top; top[0].Bib != 2 {
		t.Errorf("el Top 7 va por tiempo: %+v", top)
	}
	if len(rec.arr) != 1 || rec.arr[0].Bib != 2 {
		t.Errorf("debía anunciar a Vicente: %+v", rec.arr)
	}

	s.ResetRace(ctx)
	defer s.Stop()
	if st := s.State(); st.Status.Loaded || len(st.Modalities) != 0 || len(st.Recent) != 0 || len(s.Runners()) != 0 {
		t.Fatalf("tras reiniciar debe quedar vacío: %+v", st)
	}
	for _, name := range []string{"cache.json", "respaldo.json"} {
		if _, err := os.Stat(filepath.Join(s.dir, name)); err == nil {
			t.Errorf("%s debía borrarse", name)
		}
	}
	if s.Config().Source != config.SourceNetFile {
		t.Error("la configuración debe conservarse")
	}
}

package source

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"quintatimer-screen/internal/fsutil"
	"quintatimer-screen/internal/model"
)

const (
	maxFileSize     = 20 << 20
	alwaysReadBelow = 2 << 20
	stabilityWait   = 300 * time.Millisecond
	shrinkMinPrev   = 10
)

// ErrNoFile indica que la carpeta es accesible pero aún no hay archivo de
// resultados. No es una falla: se conserva el último estado.
var ErrNoFile = errors.New("aún no hay un archivo de resultados en la carpeta")

var supportedExts = map[string]bool{".racecheck": true, ".csv": true, ".json": true}

// CopyFileName es el archivo propio donde el programa acumula los registros
// leídos del origen, en orden de llegada.
const CopyFileName = "respaldo.json"

// NetFile lee resultados desde un archivo, o desde una carpeta tomando el
// archivo más reciente (por ejemplo la carpeta que vigila el agente y la de
// completados, a donde el agente mueve el archivo tras subirlo). Funciona con
// rutas UNC, se basa en sondeo (las unidades de red no emiten eventos fiables)
// y solo escribe en su propia copia local, nunca en el origen.
type NetFile struct {
	path   string
	backup string
	event  string
	// dir es la carpeta donde vive la copia propia (respaldo.json). Si está
	// vacía, no se mantiene copia.
	dir string

	mu          sync.Mutex
	lastKey     string
	lastHash    string
	prevCount   int
	pendingHash string
}

func NewNetFile(path, backupDir, event, stateDir string) *NetFile {
	return &NetFile{path: path, backup: backupDir, event: event, dir: stateDir}
}

// copyState es el contenido de respaldo.json: los corredores ya vistos, en
// orden de llegada, más la identidad del origen que los produjo.
type copyState struct {
	Path      string          `json:"path"`
	Backup    string          `json:"backup"`
	EventCfg  string          `json:"eventConfig"`
	FileEvent string          `json:"fileEvent"`
	Event     model.EventInfo `json:"event"`
	Runners   []model.Runner  `json:"runners"`
	Updated   time.Time       `json:"updatedAt"`
}

// matches indica si la copia pertenece a la misma ruta de origen; así un
// cambio de carpeta no mezcla carreras. (El nombre de evento fijado en la
// configuración es solo cosmético y no invalida la copia.)
func (c *copyState) matches(n *NetFile) bool {
	return c.Path == n.path && c.Backup == n.backup
}

func (n *NetFile) Name() string { return "Archivo en red" }

type candidate struct {
	path string
	info os.FileInfo
}

func (n *NetFile) Fetch(ctx context.Context) (*model.Snapshot, error) {
	n.mu.Lock()
	defer n.mu.Unlock()

	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			if err := sleep(ctx, 400*time.Millisecond); err != nil {
				return nil, err
			}
		}
		snap, err := n.readOnce(ctx)
		if errors.Is(err, ErrNoFile) {
			// Si el archivo desaparece después de una lectura (el agente lo
			// mueve a completados), la pantalla sigue mostrando la copia. Al
			// arrancar no se usa la copia: evita mostrar la carrera anterior
			// cuando todavía no llegó el primer archivo del día.
			if n.lastHash != "" {
				if copied := n.copySnapshot(); copied != nil {
					return copied, nil
				}
			}
			return snap, err
		}
		if err == nil {
			return snap, nil
		}
		lastErr = err
		if errors.Is(err, os.ErrNotExist) || os.IsPermission(err) {
			break
		}
	}
	return nil, lastErr
}

func sleep(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

// pick elige el archivo a leer: el único indicado, o el más reciente entre
// la carpeta principal y la de respaldo.
func (n *NetFile) pick() (*candidate, error) {
	st, err := os.Stat(n.path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) || n.backup == "" {
			return nil, fmt.Errorf("ruta no disponible: %w", err)
		}
	}
	var dirs []string
	var files []string
	if err == nil && !st.IsDir() {
		files = append(files, n.path)
		if n.backup != "" {
			files = append(files, filepath.Join(n.backup, filepath.Base(n.path)))
		}
	} else {
		dirs = append(dirs, n.path)
		if n.backup != "" {
			dirs = append(dirs, n.backup)
		}
	}

	var best *candidate
	consider := func(path string) {
		info, err := os.Stat(path)
		if err != nil || info.IsDir() {
			return
		}
		if best == nil || info.ModTime().After(best.info.ModTime()) {
			best = &candidate{path: path, info: info}
		}
	}
	for _, f := range files {
		consider(f)
	}
	var readable int
	var dirErr error
	for _, d := range dirs {
		entries, err := os.ReadDir(d)
		if err != nil {
			dirErr = err
			continue
		}
		readable++
		for _, e := range entries {
			if !e.IsDir() && supportedExts[strings.ToLower(filepath.Ext(e.Name()))] {
				consider(filepath.Join(d, e.Name()))
			}
		}
	}
	if best != nil {
		return best, nil
	}
	if len(dirs) > 0 && readable == 0 {
		return nil, fmt.Errorf("carpeta no disponible: %w", dirErr)
	}
	return nil, ErrNoFile
}

func (n *NetFile) readOnce(ctx context.Context) (*model.Snapshot, error) {
	c, err := n.pick()
	if err != nil {
		return nil, err
	}
	if c.info.Size() > maxFileSize {
		return nil, fmt.Errorf("el archivo supera el tamaño máximo permitido (%d MB)", maxFileSize>>20)
	}

	key := fmt.Sprintf("%s|%d|%d", c.path, c.info.ModTime().UnixNano(), c.info.Size())
	if key == n.lastKey && c.info.Size() > alwaysReadBelow {
		return nil, nil
	}
	if key != n.lastKey {
		// Cambió: esperar a que termine de escribirse (tamaño y fecha estables).
		if err := sleep(ctx, stabilityWait); err != nil {
			return nil, err
		}
		again, err := os.Stat(c.path)
		if err != nil {
			return nil, fmt.Errorf("archivo no disponible: %w", err)
		}
		if again.Size() != c.info.Size() || !again.ModTime().Equal(c.info.ModTime()) {
			return nil, nil
		}
	}

	raw, err := readShared(c.path)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(raw)
	hash := hex.EncodeToString(sum[:])
	n.lastKey = key
	if hash == n.lastHash {
		return nil, nil
	}

	rows, fileEvent, err := parseFile(c.path, raw)
	if err != nil {
		return nil, err
	}
	runners, _ := RowsToRunners(rows)
	if len(rows) > 0 && len(runners) == 0 {
		return nil, errors.New("ningún registro tiene dorsal y tiempo válidos; revisa el formato del archivo")
	}

	// Un archivo mucho más corto que el anterior suele ser una escritura a
	// medias: se aplica solo si se confirma en la lectura siguiente.
	if n.prevCount >= shrinkMinPrev && len(runners) < n.prevCount/2 && n.pendingHash != hash {
		n.pendingHash = hash
		return nil, nil
	}
	n.pendingHash = ""
	n.lastHash = hash
	n.prevCount = len(runners)

	name := n.event
	if name == "" {
		name = fileEvent
	}
	if name == "" {
		name = strings.TrimSuffix(filepath.Base(c.path), filepath.Ext(c.path))
	}
	event := model.EventInfo{Name: name}
	if n.dir != "" {
		// La pantalla trabaja sobre la copia: los corredores nuevos se agregan
		// al final aunque en el origen aparezcan al principio o al medio.
		// Si la copia no se puede escribir, se muestra la lectura del origen
		// para no dejar la pantalla sin datos.
		if merged, err := n.mergeCopy(fileEvent, event, runners); err == nil {
			runners = merged
		}
	}
	return &model.Snapshot{Event: event, Runners: runners}, nil
}

func (n *NetFile) copyPath() string {
	if n.dir == "" {
		return ""
	}
	return filepath.Join(n.dir, CopyFileName)
}

// loadCopy lee la copia propia; devuelve nil si no existe o está dañada.
func (n *NetFile) loadCopy() *copyState {
	path := n.copyPath()
	if path == "" {
		return nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var st copyState
	if err := json.Unmarshal(raw, &st); err != nil {
		// Una copia dañada se aparta; la próxima lectura crea una nueva.
		_ = os.Rename(path, path+".bad")
		return nil
	}
	return &st
}

// copySnapshot devuelve la copia propia si corresponde a la fuente actual.
func (n *NetFile) copySnapshot() *model.Snapshot {
	st := n.loadCopy()
	if st == nil || !st.matches(n) || len(st.Runners) == 0 {
		return nil
	}
	return &model.Snapshot{Event: st.Event, Runners: st.Runners}
}

// mergeCopy fusiona la lectura del origen en la copia propia conservando el
// orden de llegada: un dorsal ya conocido actualiza sus datos en su sitio y
// uno nuevo se agrega al final.
func (n *NetFile) mergeCopy(fileEvent string, event model.EventInfo, incoming []model.Runner) ([]model.Runner, error) {
	state := copyState{Path: n.path, Backup: n.backup, EventCfg: n.event, FileEvent: fileEvent}
	merged := incoming
	prev := n.loadCopy()
	// Si el nombre del evento viene del archivo, un evento distinto en la
	// misma carpeta es otra carrera: se empieza una copia nueva.
	if prev != nil && prev.matches(n) && (n.event != "" || prev.FileEvent == fileEvent) {
		state = *prev
		state.FileEvent = fileEvent
		merged = mergeRunners(prev.Runners, incoming)
		if prev.Event == event && sameRunners(prev.Runners, merged) {
			return merged, nil
		}
	}
	state.Event = event
	state.Runners = merged
	state.Updated = time.Now()
	raw, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return merged, fmt.Errorf("serializando respaldo: %w", err)
	}
	if err := fsutil.WriteFileAtomic(n.copyPath(), raw, 0o600); err != nil {
		return merged, err
	}
	return merged, nil
}

// mergeRunners conserva el orden previo y agrega al final los dorsales que no
// estaban; los existentes se actualizan sin moverse.
func mergeRunners(prev, incoming []model.Runner) []model.Runner {
	out := make([]model.Runner, 0, len(prev)+len(incoming))
	index := make(map[string]int, len(prev)+len(incoming))
	for _, r := range prev {
		if _, ok := index[r.ID]; ok {
			continue
		}
		index[r.ID] = len(out)
		out = append(out, r)
	}
	for _, r := range incoming {
		if i, ok := index[r.ID]; ok {
			out[i] = r
			continue
		}
		index[r.ID] = len(out)
		out = append(out, r)
	}
	return out
}

func sameRunners(a, b []model.Runner) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func readShared(path string) ([]byte, error) {
	f, err := openShared(path)
	if err != nil {
		return nil, fmt.Errorf("abriendo archivo: %w", err)
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxFileSize+1))
	if err != nil {
		return nil, fmt.Errorf("leyendo archivo: %w", err)
	}
	if len(raw) > maxFileSize {
		return nil, fmt.Errorf("el archivo supera el tamaño máximo permitido (%d MB)", maxFileSize>>20)
	}
	return raw, nil
}

// ParseFile interpreta el contenido según la extensión
// (.racecheck, .csv o .json).
func ParseFile(path string, raw []byte) ([]Row, error) {
	rows, _, err := parseFile(path, raw)
	return rows, err
}

func parseFile(path string, raw []byte) ([]Row, string, error) {
	raw = bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))
	switch strings.ToLower(filepath.Ext(path)) {
	case ".racecheck":
		return ParseRaceCheck(raw)
	case ".json":
		rows, err := parseJSONRows(raw)
		return rows, "", err
	case ".csv":
		rows, err := parseCSVRows(toUTF8(raw))
		return rows, "", err
	default:
		return nil, "", fmt.Errorf("formato %q no soportado", filepath.Ext(path))
	}
}

func parseJSONRows(raw []byte) ([]Row, error) {
	type item struct {
		ID   string         `json:"id"`
		Data map[string]any `json:"data"`
	}
	var wrapped struct {
		Participants []item `json:"participants"`
	}
	if err := json.Unmarshal(raw, &wrapped); err == nil && wrapped.Participants != nil {
		rows := make([]Row, 0, len(wrapped.Participants))
		for _, p := range wrapped.Participants {
			rows = append(rows, Row{ID: p.ID, Data: p.Data})
		}
		return rows, nil
	}
	var flat []map[string]any
	if err := json.Unmarshal(raw, &flat); err != nil {
		return nil, fmt.Errorf("JSON con formato inesperado: %w", err)
	}
	rows := make([]Row, 0, len(flat))
	for _, m := range flat {
		rows = append(rows, Row{Data: m})
	}
	return rows, nil
}

func parseCSVRows(raw []byte) ([]Row, error) {
	r := csv.NewReader(bytes.NewReader(raw))
	r.Comma = detectDelimiter(raw)
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	records, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("CSV con formato inesperado: %w", err)
	}
	if len(records) == 0 {
		return nil, nil
	}
	header := records[0]
	rows := make([]Row, 0, len(records)-1)
	for _, rec := range records[1:] {
		data := make(map[string]any, len(header))
		for i, h := range header {
			if i < len(rec) {
				data[h] = rec[i]
			}
		}
		rows = append(rows, Row{Data: data})
	}
	return rows, nil
}

func detectDelimiter(raw []byte) rune {
	line := raw
	if i := bytes.IndexByte(raw, '\n'); i >= 0 {
		line = raw[:i]
	}
	best, bestN := ',', bytes.Count(line, []byte(","))
	for _, d := range []rune{';', '\t'} {
		if n := bytes.Count(line, []byte(string(d))); n > bestN {
			best, bestN = d, n
		}
	}
	return best
}

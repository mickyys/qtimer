package source

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"quintatimer-screen/internal/model"
)

func fixtureRows(t *testing.T) []Row {
	t.Helper()
	raw, err := os.ReadFile("testdata/participants.json")
	if err != nil {
		t.Fatal(err)
	}
	var res apiParticipants
	if err := json.Unmarshal(raw, &res); err != nil {
		t.Fatal(err)
	}
	rows := make([]Row, 0, len(res.Participants))
	for _, p := range res.Participants {
		rows = append(rows, Row{ID: p.ID, Data: p.Data})
	}
	return rows
}

func TestCleanName(t *testing.T) {
	cases := map[string]string{
		"Cristian  Vicencio":            "Cristian Vicencio",
		"Roberto  Barra ":               "Roberto Barra",
		"NICOLAS DIAZ MATUS":            "Nicolas Diaz Matus",
		"MANUEL MUÑOZ DIAZ":             "Manuel Muñoz Diaz",
		"MARÍA DE LOS ÁNGELES PÉREZ":    "María de los Ángeles Pérez",
		"Hernán Sergio Sarmiento Punto": "Hernán Sergio Sarmiento Punto",
		"   ":                           "",
	}
	for in, want := range cases {
		if got := CleanName(in); got != want {
			t.Errorf("CleanName(%q) = %q, quiero %q", in, got, want)
		}
	}
}

func TestCategoryLabel(t *testing.T) {
	cases := []struct{ mod, cat, want string }{
		{"13K Trail Chena", "13K Trail Chena 18 a 29  Masculino", "18–29 M"},
		{"13K Trail Chena", "13K Trail Chena 60 y mas  Femenino", "60+ F"},
		{"5K Trail Chena", "5K Trail Chena Open Femenino", "Open F"},
		{"5K Trail Chena", "5K Trail Chena 4.5 Masculino", "4.5 M"},
		{"5K Trail Chena", "", "General"},
	}
	for _, c := range cases {
		if got := CategoryLabel(c.mod, c.cat); got != c.want {
			t.Errorf("CategoryLabel(%q) = %q, quiero %q", c.cat, got, c.want)
		}
	}
}

func TestParseClock(t *testing.T) {
	cases := map[string]int64{
		"01:16:02":     4562000,
		"26:32":        1592000,
		"00:00:01.500": 1500,
		"00:00:01,5":   1500,
		"":             0,
		"abc":          0,
		"-1:00:00":     0,
		"00:00:00":     0,
		"1:2:3:4":      0,
	}
	for in, want := range cases {
		if got := ParseClock(in); got != want {
			t.Errorf("ParseClock(%q) = %d, quiero %d", in, got, want)
		}
	}
}

func TestRowsToRunnersFixture(t *testing.T) {
	runners, stats := RowsToRunners(fixtureRows(t))
	if len(runners) != 123 || stats.Skipped != 0 || stats.Duplicates != 0 {
		t.Fatalf("esperaba 123 corredores sin descartes, obtuve %d (%+v)", len(runners), stats)
	}
	byBib := map[int]int{}
	for _, r := range runners {
		byBib[r.Bib]++
		if r.Name == "" || r.TimeMs <= 0 || r.Position <= 0 || r.ModalityShort == "" {
			t.Errorf("corredor inválido: %+v", r)
		}
	}
	if len(byBib) != 123 {
		t.Errorf("dorsales repetidos: %d únicos", len(byBib))
	}
	var first *int
	for i, r := range runners {
		if r.Bib == 38 {
			first = &i
		}
	}
	if first == nil {
		t.Fatal("falta el dorsal 38")
	}
	r := runners[*first]
	if r.Name != "Hernán Sergio Sarmiento Punto" || r.Time != "01:16:02" || r.Pace != "05:50" ||
		r.CategoryLabel != "18–29 M" || r.CategoryPosition != 1 || r.ModalityShort != "13K" {
		t.Errorf("dorsal 38 mal normalizado: %+v", r)
	}
}

func TestRowsToRunnersInvalid(t *testing.T) {
	rows := []Row{
		{Data: map[string]any{"DORSAL": "10", "NOMBRE": "Ok", "MODALIDAD": "5K", "TIEMPO": "00:20:00"}},
		{Data: map[string]any{"DORSAL": "10", "NOMBRE": "Duplicado", "MODALIDAD": "5K", "TIEMPO": "00:21:00"}},
		{Data: map[string]any{"DORSAL": "11", "NOMBRE": "Sin tiempo", "MODALIDAD": "5K", "TIEMPO": ""}},
		{Data: map[string]any{"DORSAL": "x", "NOMBRE": "Sin dorsal", "MODALIDAD": "5K", "TIEMPO": "00:20:00"}},
		{Data: map[string]any{"dorsal": float64(12), "nombre": "", "tiempo": "00:22:00"}},
	}
	runners, stats := RowsToRunners(rows)
	if len(runners) != 2 || stats.Skipped != 2 || stats.Duplicates != 1 {
		t.Fatalf("obtuve %d corredores, %+v", len(runners), stats)
	}
	if runners[1].Name != "Sin nombre" || runners[1].Modality != "General" {
		t.Errorf("modo degradado incorrecto: %+v", runners[1])
	}
}

func TestQuintaTimer(t *testing.T) {
	ev, _ := os.ReadFile("testdata/event.json")
	pa, _ := os.ReadFile("testdata/participants.json")
	var eventCalls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/events/demo":
			eventCalls++
			_, _ = w.Write(ev)
		case "/api/events/demo/participants":
			_, _ = w.Write(pa)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	q := NewQuintaTimer(srv.URL+"/api", "demo", srv.Client())
	snap, err := q.Fetch(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Runners) != 123 || snap.Event.Name != "Trail Chena 2026 Naturaleza y Patrimonio" || snap.Event.ImageURL == "" {
		t.Fatalf("snapshot inesperado: %d corredores, %+v", len(snap.Runners), snap.Event)
	}
	if _, err := q.Fetch(context.Background()); err != nil || eventCalls != 1 {
		t.Errorf("el evento debería cachearse: llamadas=%d err=%v", eventCalls, err)
	}

	bad := NewQuintaTimer(srv.URL+"/api", "otro", srv.Client())
	if _, err := bad.Fetch(context.Background()); err == nil {
		t.Error("esperaba error para un evento inexistente")
	}
}

func TestQuintaTimerCorruptJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("<html>no es json"))
	}))
	defer srv.Close()
	if _, err := NewQuintaTimer(srv.URL, "x", srv.Client()).Fetch(context.Background()); err == nil {
		t.Error("esperaba error por datos corruptos")
	}
}

func TestNetFileCSV(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "resultados.csv")
	csv := "\xef\xbb\xbfDORSAL;NOMBRE;MODALIDAD;CATEGORIA;POSICION;POS.CAT.;TIEMPO;RITMO;SEXO\n" +
		"7;ÁLVARO  PÉREZ;10K;10K 18 a 29  Masculino;1;1;00:40:00;04:00 min/Km;M\n" +
		"8;Ana Soto;10K;10K 18 a 29  Femenino;2;1;00:41:30;04:09 min/Km;F\n"
	if err := os.WriteFile(path, []byte(csv), 0o600); err != nil {
		t.Fatal(err)
	}
	n := NewNetFile(path, "", "Mi evento", "")
	snap, err := n.Fetch(context.Background())
	if err != nil || snap == nil || len(snap.Runners) != 2 {
		t.Fatalf("snap=%+v err=%v", snap, err)
	}
	if snap.Runners[0].Name != "Álvaro Pérez" || snap.Event.Name != "Mi evento" {
		t.Errorf("normalización de CSV: %+v", snap.Runners[0])
	}
	if again, err := n.Fetch(context.Background()); err != nil || again != nil {
		t.Errorf("sin cambios debería devolver nil: %v %v", again, err)
	}
	time.Sleep(10 * time.Millisecond)
	if err := os.WriteFile(path, []byte(csv+"9;Luis;10K;10K Open Masculino;3;1;00:45:00;04:30 min/Km;M\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if snap, err = n.Fetch(context.Background()); err != nil || snap == nil || len(snap.Runners) != 3 {
		t.Errorf("tras cambiar: %v %v", snap, err)
	}
}

func TestNetFileJSONAndMissing(t *testing.T) {
	dir := t.TempDir()
	raw, _ := os.ReadFile("testdata/participants.json")
	path := filepath.Join(dir, "r.json")
	_ = os.WriteFile(path, raw, 0o600)
	snap, err := NewNetFile(path, "", "", "").Fetch(context.Background())
	if err != nil || len(snap.Runners) != 123 {
		t.Fatalf("JSON: %v", err)
	}
	if _, err := NewNetFile(filepath.Join(dir, "no-existe.csv"), "", "", "").Fetch(context.Background()); err == nil {
		t.Error("esperaba error por archivo inexistente")
	}
	bad := filepath.Join(dir, "malo.json")
	_ = os.WriteFile(bad, []byte("{corrupto"), 0o600)
	if _, err := NewNetFile(bad, "", "", "").Fetch(context.Background()); err == nil {
		t.Error("esperaba error por JSON corrupto")
	}
}

func TestMockProgresses(t *testing.T) {
	m := NewMock(time.Second)
	clock := time.Now()
	m.now = func() time.Time { return clock }
	m.start = clock
	a, err := m.Fetch(context.Background())
	if err != nil || len(a.Runners) != mockInitial {
		t.Fatalf("inicio: %v %d", err, len(a.Runners))
	}
	clock = clock.Add(10 * time.Second)
	b, _ := m.Fetch(context.Background())
	if len(b.Runners) != mockInitial+10 {
		t.Errorf("avance: %d", len(b.Runners))
	}
	clock = clock.Add(24 * time.Hour)
	c, _ := m.Fetch(context.Background())
	if len(c.Runners) != 123 {
		t.Errorf("final: %d", len(c.Runners))
	}
}

const raceCheckSample = "1|1ra Fecha  XCO Metropolitano 2025\r\n" +
	";1|CAD 3G\r\n" +
	";SEXO|NOMBRE|CHIP|DORSAL|MODALIDAD|CATEGORIA|TIEMPO|POSICION|POS.CAT.|RITMO\r\n" +
	"M|Máximo Quililongo|QT00066|66|CAD 3G|Cadetes|00:40:32|1|1|00:00 min/Km\r\n" +
	"M|patricio andres soto caceres|QT00067|67|CAD 3G|Cadetes|00:48:55|2|2|00:00 min/Km\r\n" +
	"\r\n" +
	";2|M SPRO 6G\r\n" +
	";SEXO|NOMBRE|CHIP|DORSAL|MODALIDAD|CATEGORIA|TIEMPO|POSICION|POS.CAT.|RITMO\r\n" +
	"F|ANA PÉREZ|QT00010|10|M SPRO 6G|Master Pro|01:10:00|1|1|05:30 min/Km\r\n" +
	"F|Sin Tiempo|QT00011|11|M SPRO 6G|Master Pro||2|2|\r\n" +
	"F|Fila|mal|formada\r\n"

func TestRaceCheck(t *testing.T) {
	rows, event, err := ParseRaceCheck([]byte(raceCheckSample))
	if err != nil || event != "1ra Fecha XCO Metropolitano 2025" || len(rows) != 4 {
		t.Fatalf("event=%q rows=%d err=%v", event, len(rows), err)
	}
	runners, stats := RowsToRunners(rows)
	if len(runners) != 3 || stats.Skipped != 1 {
		t.Fatalf("runners=%d %+v", len(runners), stats)
	}
	r := runners[1]
	if r.Name != "Patricio Andres Soto Caceres" || r.Modality != "CAD 3G" || r.ModalityShort != "CAD 3G" || r.Pace != "" {
		t.Errorf("normalización: %+v", r)
	}
	if runners[2].Name != "Ana Pérez" || runners[2].Pace != "05:30" || runners[2].Sex != "F" {
		t.Errorf("%+v", runners[2])
	}
}

func TestRaceCheckLatin1AndNetFile(t *testing.T) {
	latin := []byte("1|Evento\n;1|X\n;SEXO|NOMBRE|DORSAL|MODALIDAD|CATEGORIA|TIEMPO|POSICION\nM|Jos\xe9 Mu\xf1oz|5|10K|Open|00:40:00|1\n")
	path := filepath.Join(t.TempDir(), "carrera.racecheck")
	if err := os.WriteFile(path, latin, 0o600); err != nil {
		t.Fatal(err)
	}
	snap, err := NewNetFile(path, "", "", "").Fetch(context.Background())
	if err != nil || len(snap.Runners) != 1 || snap.Runners[0].Name != "José Muñoz" || snap.Event.Name != "Evento" {
		t.Fatalf("%+v %v", snap, err)
	}
}

func TestRunnerIDIgnoresSourceID(t *testing.T) {
	mk := func(id string) []Row {
		return []Row{{ID: id, Data: map[string]any{"DORSAL": "7", "NOMBRE": "A", "MODALIDAD": "5K", "TIEMPO": "00:20:00"}}}
	}
	a, _ := RowsToRunners(mk("id-antes"))
	b, _ := RowsToRunners(mk("id-despues"))
	if a[0].ID != b[0].ID || a[0].ID != "5K#7" {
		t.Errorf("la identidad debe ser estable: %q vs %q", a[0].ID, b[0].ID)
	}
}

func rcFile(event string, n int) string {
	var b strings.Builder
	b.WriteString("1|" + event + "\r\n;1|10K\r\n;SEXO|NOMBRE|CHIP|DORSAL|MODALIDAD|CATEGORIA|TIEMPO|POSICION|POS.CAT.|RITMO\r\n")
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&b, "M|Corredor %d|QT%05d|%d|10K|Open|00:%02d:00|%d|%d|04:00 min/Km\r\n", i, i, i, 20+i%40, i, i)
	}
	return b.String()
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestNetFileFolderPicksNewestAcrossFolders(t *testing.T) {
	watch, done := t.TempDir(), t.TempDir()
	write(t, filepath.Join(watch, "otro.txt"), "ignorado")
	write(t, filepath.Join(done, "carrera.racecheck"), rcFile("Evento A", 12))
	old := time.Now().Add(-time.Hour)
	_ = os.Chtimes(filepath.Join(done, "carrera.racecheck"), old, old)
	write(t, filepath.Join(watch, "carrera.racecheck"), rcFile("Evento A", 15))

	snap, err := NewNetFile(watch, done, "", "").Fetch(context.Background())
	if err != nil || len(snap.Runners) != 15 || snap.Event.Name != "Evento A" {
		t.Fatalf("debía tomar el más reciente: %v %+v", err, snap)
	}
}

func TestNetFileAgentMovesFile(t *testing.T) {
	watch, done := t.TempDir(), t.TempDir()
	src := filepath.Join(watch, "carrera.racecheck")
	write(t, src, rcFile("Evento A", 12))
	n := NewNetFile(watch, done, "", "")
	ctx := context.Background()
	if s, err := n.Fetch(ctx); err != nil || s == nil {
		t.Fatalf("primera lectura: %v", err)
	}
	// el agente sube y mueve el archivo a "completados"
	if err := os.Rename(src, filepath.Join(done, "carrera.racecheck")); err != nil {
		t.Fatal(err)
	}
	if s, err := n.Fetch(ctx); err != nil || s != nil {
		t.Fatalf("mover el archivo no debe contar como cambio ni como error: %v %v", s, err)
	}
	// el cronometraje escribe una versión nueva con más corredores
	write(t, src, rcFile("Evento A", 13))
	s, err := n.Fetch(ctx)
	if err != nil || s == nil || len(s.Runners) != 13 {
		t.Fatalf("la versión nueva debe leerse: %v %v", s, err)
	}
}

func TestNetFileEmptyAndUnreachableFolder(t *testing.T) {
	empty := t.TempDir()
	if _, err := NewNetFile(empty, "", "", "").Fetch(context.Background()); !errors.Is(err, ErrNoFile) {
		t.Errorf("carpeta vacía debe dar ErrNoFile: %v", err)
	}
	missing := filepath.Join(t.TempDir(), "no-existe")
	_, err := NewNetFile(missing, "", "", "").Fetch(context.Background())
	if err == nil || errors.Is(err, ErrNoFile) {
		t.Errorf("carpeta inalcanzable debe ser un error real: %v", err)
	}
	if _, err := NewNetFile(missing, empty, "", "").Fetch(context.Background()); !errors.Is(err, ErrNoFile) {
		t.Errorf("con respaldo accesible solo falta el archivo: %v", err)
	}
}

// rcBibs genera un .racecheck con los dorsales indicados en ese orden.
func rcBibs(event string, bibs ...int) string {
	var b strings.Builder
	b.WriteString("1|" + event + "\r\n;1|10K\r\n;SEXO|NOMBRE|CHIP|DORSAL|MODALIDAD|CATEGORIA|TIEMPO|POSICION|POS.CAT.|RITMO\r\n")
	for i, bib := range bibs {
		fmt.Fprintf(&b, "M|Corredor %d|QT%05d|%d|10K|Open|00:%02d:00|%d|%d|04:00 min/Km\r\n", bib, bib, bib, 20+i, i+1, i+1)
	}
	return b.String()
}

func bibOrder(runners []model.Runner) []int {
	bibs := make([]int, len(runners))
	for i, r := range runners {
		bibs[i] = r.Bib
	}
	return bibs
}

func wantBibs(t *testing.T, runners []model.Runner, want ...int) {
	t.Helper()
	got := bibOrder(runners)
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("orden de dorsales = %v, quiero %v", got, want)
	}
}

func TestNetFileCopyAppendsNewRunnersAtEnd(t *testing.T) {
	dir, state := t.TempDir(), t.TempDir()
	path := filepath.Join(dir, "carrera.racecheck")
	ctx := context.Background()
	n := NewNetFile(dir, "", "", state)

	write(t, path, rcBibs("Evento A", 1, 2, 3))
	snap, err := n.Fetch(ctx)
	if err != nil || snap == nil {
		t.Fatalf("primera lectura: %v", err)
	}
	wantBibs(t, snap.Runners, 1, 2, 3)

	// Un corredor nuevo al principio del archivo debe quedar al final.
	write(t, path, rcBibs("Evento A", 9, 1, 2, 3))
	snap, err = n.Fetch(ctx)
	if err != nil || snap == nil {
		t.Fatalf("tras agregar al principio: %v", err)
	}
	wantBibs(t, snap.Runners, 1, 2, 3, 9)

	// Y uno nuevo al medio también.
	write(t, path, rcBibs("Evento A", 9, 1, 8, 2, 3))
	snap, err = n.Fetch(ctx)
	if err != nil || snap == nil {
		t.Fatalf("tras agregar al medio: %v", err)
	}
	wantBibs(t, snap.Runners, 1, 2, 3, 9, 8)

	if _, err := os.Stat(filepath.Join(state, CopyFileName)); err != nil {
		t.Errorf("debía existir la copia propia: %v", err)
	}
}

func TestNetFileCopyUpdatesInPlace(t *testing.T) {
	dir, state := t.TempDir(), t.TempDir()
	path := filepath.Join(dir, "carrera.racecheck")
	ctx := context.Background()
	n := NewNetFile(dir, "", "", state)

	header := "1|Evento A\r\n;1|10K\r\n;SEXO|NOMBRE|CHIP|DORSAL|MODALIDAD|CATEGORIA|TIEMPO|POSICION|POS.CAT.|RITMO\r\n"
	write(t, path, header+
		"M|Uno|QT1|1|10K|Open|00:20:00|1|1|04:00 min/Km\r\n"+
		"M|Dos|QT2|2|10K|Open|00:30:00|2|2|04:00 min/Km\r\n"+
		"M|Tres|QT3|3|10K|Open|00:40:00|3|3|04:00 min/Km\r\n")
	if _, err := n.Fetch(ctx); err != nil {
		t.Fatal(err)
	}

	// El dorsal 2 mejora su tiempo: se actualiza sin moverse de su posición.
	write(t, path, header+
		"M|Uno|QT1|1|10K|Open|00:20:00|1|1|04:00 min/Km\r\n"+
		"M|Dos rápido|QT2|2|10K|Open|00:25:00|2|2|04:00 min/Km\r\n"+
		"M|Tres|QT3|3|10K|Open|00:40:00|3|3|04:00 min/Km\r\n")
	snap, err := n.Fetch(ctx)
	if err != nil || snap == nil {
		t.Fatal(err)
	}
	wantBibs(t, snap.Runners, 1, 2, 3)
	if r := snap.Runners[1]; r.Time != "00:25:00" || r.Name != "Dos rápido" {
		t.Errorf("el dorsal 2 no se actualizó: %+v", r)
	}
}

func TestNetFileCopySurvivesRestartAndSourceLoss(t *testing.T) {
	dir, state := t.TempDir(), t.TempDir()
	path := filepath.Join(dir, "carrera.racecheck")
	ctx := context.Background()
	write(t, path, rcBibs("Evento A", 1, 2, 3))
	if _, err := NewNetFile(dir, "", "", state).Fetch(ctx); err != nil {
		t.Fatal(err)
	}

	// Tras reiniciar, el archivo del origen trae solo el dorsal 1: la copia
	// conserva a los demás y sigue agregando al final.
	write(t, path, rcBibs("Evento A", 1))
	restarted := NewNetFile(dir, "", "", state)
	snap, err := restarted.Fetch(ctx)
	if err != nil || snap == nil {
		t.Fatal(err)
	}
	wantBibs(t, snap.Runners, 1, 2, 3)

	// Si el origen desaparece tras una lectura, la pantalla sigue leyendo la
	// copia.
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	snap, err = restarted.Fetch(ctx)
	if err != nil || snap == nil {
		t.Fatalf("sin archivo debía usar la copia: %v", err)
	}
	wantBibs(t, snap.Runners, 1, 2, 3)
}

func TestNetFileCopyResetsOnEventChange(t *testing.T) {
	dir, state := t.TempDir(), t.TempDir()
	path := filepath.Join(dir, "carrera.racecheck")
	ctx := context.Background()
	n := NewNetFile(dir, "", "", state)

	write(t, path, rcBibs("Evento A", 1, 2))
	if _, err := n.Fetch(ctx); err != nil {
		t.Fatal(err)
	}
	write(t, path, rcBibs("Evento B", 5, 6))
	snap, err := n.Fetch(ctx)
	if err != nil || snap == nil {
		t.Fatal(err)
	}
	wantBibs(t, snap.Runners, 5, 6)
}

func TestNetFileShrinkGuard(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "c.racecheck")
	write(t, path, rcFile("E", 30))
	n := NewNetFile(dir, "", "", "")
	ctx := context.Background()
	if s, _ := n.Fetch(ctx); s == nil || len(s.Runners) != 30 {
		t.Fatal("lectura inicial")
	}
	write(t, path, rcFile("E", 4)) // escritura a medias
	if s, err := n.Fetch(ctx); s != nil || err != nil {
		t.Fatalf("un archivo mucho más corto no se aplica de inmediato: %v %v", s, err)
	}
	s, err := n.Fetch(ctx)
	if err != nil || s == nil || len(s.Runners) != 4 {
		t.Fatalf("se aplica al confirmarse: %v %v", s, err)
	}
}

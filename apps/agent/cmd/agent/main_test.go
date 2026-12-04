package main

import (
	"agent/internal/config"
	"agent/internal/logger"
	"agent/internal/state"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

const raceFile = "1|Carrera\n;1|CAD\n;SEXO|NOMBRE|CHIP|DORSAL|TIEMPO\nM|Ana|C1|1|10:00\nF|Bea|C2|2|\nM|Sin|| 3|x\n"

func newTestProgram(t *testing.T, serverURL string) (*program, string) {
	t.Helper()
	logger.InitLogger(filepath.Join(t.TempDir(), "agent.log"))
	dir := t.TempDir()
	return &program{
		cfg: &config.Config{
			UploadEndpoint:     serverURL + "/api/events/upload",
			HTTPTimeoutSeconds: 5,
			IncrementalUpload:  true,
		},
		appState:  state.NewState(),
		statePath: filepath.Join(dir, "state.json"),
	}, dir
}

func TestIncrementalSendsOnlyNewOrModifiedRows(t *testing.T) {
	var requests []struct {
		Rows []map[string]string `json:"rows"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/events/upload-incremental" {
			t.Errorf("ruta inesperada: %s", r.URL.Path)
		}
		var body struct {
			Rows []map[string]string `json:"rows"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		requests = append(requests, body)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"inserted":1}`))
	}))
	defer srv.Close()

	p, dir := newTestProgram(t, srv.URL)
	file := filepath.Join(dir, "carrera.racecheck")
	write := func(content string) {
		if err := os.WriteFile(file, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	// 1ª vez: dos filas con clave (la de CHIP vacío se omite).
	write(raceFile)
	if err := p.processFileIncremental(file); err != nil {
		t.Fatal(err)
	}
	if len(requests) != 1 || len(requests[0].Rows) != 2 {
		t.Fatalf("primera carga: %+v", requests)
	}

	// 2ª vez sin cambios: no hay petición.
	if err := p.processFileIncremental(file); err != nil {
		t.Fatal(err)
	}
	if len(requests) != 1 {
		t.Fatalf("sin cambios no debe haber petición, hubo %d", len(requests))
	}

	// 3ª vez: se completa el tiempo de C2 y se agrega una fila nueva.
	write("1|Carrera\n;1|CAD\n;SEXO|NOMBRE|CHIP|DORSAL|TIEMPO\nM|Ana|C1|1|10:00\nF|Bea|C2|2|12:00\nM|Carlos|C4|4|11:00\n")
	if err := p.processFileIncremental(file); err != nil {
		t.Fatal(err)
	}
	if len(requests) != 2 || len(requests[1].Rows) != 2 {
		t.Fatalf("tercera carga debe enviar la modificada y la nueva: %+v", requests)
	}
	if requests[1].Rows[0]["CHIP"] != "C2" || requests[1].Rows[1]["CHIP"] != "C4" {
		t.Errorf("orden inesperado: %+v", requests[1].Rows)
	}
}

func TestIncrementalDoesNotMarkRowsOnServerError(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	p, dir := newTestProgram(t, srv.URL)
	file := filepath.Join(dir, "carrera.racecheck")
	if err := os.WriteFile(file, []byte(raceFile), 0644); err != nil {
		t.Fatal(err)
	}

	if err := p.processFileIncremental(file); err == nil {
		t.Fatal("debe fallar con un 500")
	}
	if len(p.appState.GetSentRows("carrera.racecheck")) != 0 {
		t.Fatal("no se deben marcar filas como enviadas tras un error")
	}
	if err := p.processFileIncremental(file); err != nil {
		t.Fatal(err)
	}
	if len(p.appState.GetSentRows("carrera.racecheck")) != 2 {
		t.Fatal("tras el reintento exitoso deben quedar 2 filas enviadas")
	}
}

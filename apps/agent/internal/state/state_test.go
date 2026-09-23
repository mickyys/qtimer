package state

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadStateCompatibilityWithLegacyJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")

	// state.json escrito antes de la Tarea 04: solo campos originales.
	legacy := `{"files":{"/watched/a.txt":{"hash":"abc","last_update":"2026-01-01T00:00:00Z","status":"Completed","retry_count":2}}}`
	if err := os.WriteFile(path, []byte(legacy), 0644); err != nil {
		t.Fatalf("write legacy state: %v", err)
	}

	s, err := LoadState(path)
	if err != nil {
		t.Fatalf("LoadState: %v", err)
	}

	fs, ok := s.Files["/watched/a.txt"]
	if !ok {
		t.Fatalf("expected file to be present")
	}
	if fs.Hash != "abc" || fs.Status != StatusCompleted || fs.RetryCount != 2 {
		t.Fatalf("legacy fields not preserved: %+v", fs)
	}
	// Los campos nuevos deben estar en su valor cero, sin errores.
	if fs.FileName != "" || fs.FileSize != 0 || !fs.ProcessedAt.IsZero() {
		t.Fatalf("new fields should default to zero: %+v", fs)
	}
	if !s.LastSync.IsZero() {
		t.Fatalf("last_sync should default to zero: %+v", s.LastSync)
	}
}

func TestFileStateRoundTripWithNewFields(t *testing.T) {
	s := NewState()
	s.SetFileState("/watched/report.pdf", FileState{
		Hash:        "def",
		FileName:    "report.pdf",
		FileSize:    4096,
		LastUpdate:  time.Now().UTC(),
		ProcessedAt: time.Now().UTC(),
		Status:      StatusCompleted,
		RetryCount:  3,
		Error:       "",
	})
	s.SetLastSync()

	data, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var loaded State
	if err := json.Unmarshal(data, &loaded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	fs := loaded.Files["/watched/report.pdf"]
	if fs.FileName != "report.pdf" || fs.FileSize != 4096 || fs.ProcessedAt.IsZero() || fs.Status != StatusCompleted {
		t.Fatalf("new fields did not round-trip: %+v", fs)
	}
	if loaded.LastSync.IsZero() {
		t.Fatalf("last_sync did not round-trip")
	}
}

func TestSetProcessedAtOnlyTouchesTarget(t *testing.T) {
	s := NewState()
	s.SetFileState("/watched/a.txt", FileState{Hash: "a", Status: StatusPending})
	s.SetFileState("/watched/b.txt", FileState{Hash: "b", Status: StatusPending})

	s.SetProcessedAt("/watched/a.txt")

	if s.Files["/watched/a.txt"].ProcessedAt.IsZero() {
		t.Fatalf("processed_at not set on target")
	}
	if !s.Files["/watched/b.txt"].ProcessedAt.IsZero() {
		t.Fatalf("processed_at set on unrelated file")
	}
}

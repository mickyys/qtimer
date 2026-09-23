package sender

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestSendFile verifica el multipart y el header X-Installation-Id de la
// decisión de Fase 1 (Task 05).
func TestSendFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "nota.txt")
	if err := os.WriteFile(file, []byte("hola"), 0644); err != nil {
		t.Fatal(err)
	}

	var gotHeader string
	var gotFile, gotHash string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Get("X-Installation-Id")
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("parse form: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		gotHash = r.FormValue("hash")
		fileHeader, ok := r.MultipartForm.File["file"]
		if ok && len(fileHeader) > 0 {
			f, err := fileHeader[0].Open()
			if err == nil {
				b, _ := io.ReadAll(f)
				gotFile = string(b)
				f.Close()
			}
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := SendFile(ctx, file, srv.URL+"/upload", "abc123", 5*time.Second, "00000000-0000-4000-8000-000000000000")
	if err != nil {
		t.Fatalf("SendFile() error = %v", err)
	}
	if gotHeader != "00000000-0000-4000-8000-000000000000" {
		t.Fatalf("X-Installation-Id = %q", gotHeader)
	}
	if gotHash != "abc123" {
		t.Fatalf("hash = %q", gotHash)
	}
	if gotFile != "hola" {
		t.Fatalf("contenido del archivo = %q", gotFile)
	}
}

func TestSendFileHeaderOpcional(t *testing.T) {
	file := filepath.Join(t.TempDir(), "a.txt")
	if err := os.WriteFile(file, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	var gotHeader string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Get("X-Installation-Id")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	// Sin installationID el header no debe enviarse.
	if err := SendFile(context.Background(), file, srv.URL, "h", 5*time.Second, ""); err != nil {
		t.Fatalf("SendFile() error = %v", err)
	}
	if gotHeader != "" {
		t.Fatalf("header presente sin installationID: %q", gotHeader)
	}
}

func TestSendFileHTTPErrorLeeCuerpo(t *testing.T) {
	file := filepath.Join(t.TempDir(), "b.txt")
	if err := os.WriteFile(file, []byte("y"), 0644); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte("upstream roto"))
	}))
	defer srv.Close()

	err := SendFile(context.Background(), file, srv.URL, "h", 5*time.Second, "id")
	if err == nil {
		t.Fatal("esperaba error no-OK")
	}
	if !strings.Contains(err.Error(), "502") || !strings.Contains(err.Error(), "upstream roto") {
		t.Fatalf("error no informa código/cuerpo: %v", err)
	}
}

package eventimage

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func pngBytes(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 220, G: 110, B: 40, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestHandlerServesEventImage(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, imageFile), pngBytes(t), 0o600); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	Handler(dir).ServeHTTP(rec, httptest.NewRequest("GET", Path, nil))
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("código %d, Content-Type %q", rec.Code, rec.Header().Get("Content-Type"))
	}
}

func TestHandlerNotFoundWithoutImage(t *testing.T) {
	h := Handler(t.TempDir())
	for _, path := range []string{Path, CustomPath, "/otra-ruta"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != 404 {
			t.Errorf("%s: código %d, esperaba 404", path, rec.Code)
		}
	}
}

func TestSaveCustom(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(t.TempDir(), "fondo.png")
	if err := os.WriteFile(src, pngBytes(t), 0o600); err != nil {
		t.Fatal(err)
	}
	if Exists(dir) || Version(dir) != "" {
		t.Fatal("no debía existir un fondo personalizado")
	}
	if err := SaveCustom(dir, src); err != nil {
		t.Fatal(err)
	}
	if !Exists(dir) || Version(dir) == "" {
		t.Fatal("debía quedar guardado el fondo personalizado")
	}
}

func TestSaveCustomRejectsNonImage(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(t.TempDir(), "notas.txt")
	if err := os.WriteFile(src, []byte("esto no es una imagen"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := SaveCustom(dir, src); err == nil {
		t.Fatal("esperaba error con un archivo que no es imagen")
	}
	if Exists(dir) {
		t.Fatal("no debía guardar nada")
	}
}

func TestHandlerServesCustomImage(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(t.TempDir(), "fondo.png")
	if err := os.WriteFile(src, pngBytes(t), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := SaveCustom(dir, src); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	Handler(dir).ServeHTTP(rec, httptest.NewRequest("GET", CustomPath, nil))
	if rec.Code != 200 {
		t.Fatalf("código %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "image/png" {
		t.Errorf("Content-Type = %q", ct)
	}
}

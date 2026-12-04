package eventimage

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"quintatimer-screen/internal/fsutil"
)

const (
	maxImageBytes = 15 << 20
	imageFile     = "event-image"
	markerFile    = "event-image.url"
	// Path es la ruta con la que el frontend pide la imagen del evento.
	Path = "/event-image"

	// CustomImageFile es la imagen de fondo elegida por el organizador. Vive
	// separada de la del evento para que la sincronización no la sobrescriba.
	CustomImageFile = "custom-background"
	// CustomPath es la ruta con la que el frontend pide el fondo propio.
	CustomPath = "/custom-background"
)

var allowedTypes = map[string]bool{"image/png": true, "image/jpeg": true, "image/webp": true}

// Ensure descarga la imagen del evento a disco si cambió; así la pantalla
// funciona sin internet. Devuelve true si se actualizó el archivo local.
func Ensure(ctx context.Context, client *http.Client, dir, imageURL string) (bool, error) {
	if imageURL == "" {
		return false, nil
	}
	u, err := url.Parse(imageURL)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return false, fmt.Errorf("URL de imagen no permitida: %q", imageURL)
	}
	marker := filepath.Join(dir, markerFile)
	imagePath := filepath.Join(dir, imageFile)
	if cur, err := os.ReadFile(marker); err == nil && string(cur) == imageURL {
		if _, err := os.Stat(imagePath); err == nil {
			return false, nil
		}
	}

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, imageURL, nil)
	if err != nil {
		return false, fmt.Errorf("creando solicitud de imagen: %w", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return false, fmt.Errorf("descargando imagen: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("imagen: HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxImageBytes+1))
	if err != nil {
		return false, fmt.Errorf("leyendo imagen: %w", err)
	}
	if len(body) > maxImageBytes {
		return false, fmt.Errorf("la imagen supera %d MB", maxImageBytes>>20)
	}
	if ct := strings.Split(http.DetectContentType(body), ";")[0]; !allowedTypes[ct] {
		return false, fmt.Errorf("formato de imagen no permitido: %s", ct)
	}
	if err := fsutil.WriteFileAtomic(imagePath, body, 0o600); err != nil {
		return false, err
	}
	if err := fsutil.WriteFileAtomic(marker, []byte(imageURL), 0o600); err != nil {
		return false, err
	}
	return true, nil
}

// Handler sirve las imágenes cacheadas; responde 404 si aún no existe, y el
// frontend cae a la imagen por defecto embebida.
func Handler(dir string) http.Handler {
	files := map[string]string{
		Path:       imageFile,
		CustomPath: CustomImageFile,
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name, ok := files[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		st, err := f.Stat()
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeContent(w, r, name, st.ModTime(), f)
	})
}

// Exists indica si ya hay una imagen de fondo personalizada en disco.
func Exists(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, CustomImageFile))
	return err == nil
}

// Version cambia cada vez que se reemplaza la imagen, para evitar la caché
// del navegador. Devuelve "" si todavía no hay archivo.
func Version(dir string) string {
	st, err := os.Stat(filepath.Join(dir, CustomImageFile))
	if err != nil {
		return ""
	}
	return strconv.FormatInt(st.ModTime().UnixNano(), 36)
}

// SaveCustom valida y copia una imagen local como fondo personalizado.
func SaveCustom(dir, srcPath string) error {
	f, err := os.Open(srcPath)
	if err != nil {
		return fmt.Errorf("abriendo la imagen: %w", err)
	}
	defer f.Close()
	body, err := io.ReadAll(io.LimitReader(f, maxImageBytes+1))
	if err != nil {
		return fmt.Errorf("leyendo la imagen: %w", err)
	}
	if len(body) > maxImageBytes {
		return fmt.Errorf("la imagen supera %d MB", maxImageBytes>>20)
	}
	if ct := strings.Split(http.DetectContentType(body), ";")[0]; !allowedTypes[ct] {
		return fmt.Errorf("formato de imagen no permitido: %s (usa PNG, JPG o WebP)", ct)
	}
	return fsutil.WriteFileAtomic(filepath.Join(dir, CustomImageFile), body, 0o600)
}

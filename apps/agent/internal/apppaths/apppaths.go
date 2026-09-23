// Package apppaths centraliza la resolución de rutas compartidas entre el
// Windows Service (cmd/agent) y la aplicación Desktop (cmd/desktop).
//
// Tras la decisión de la Fase 1 (Task 05) los artefactos de configuración,
// estado y logs viven en un directorio estándar de Windows:
//
//	%ProgramData%\QuintaTimer\Uploader\
//	    config.json        configuración compartida Service/Desktop
//	    state.json         estado de los archivos procesados
//	    installation_id    UUID v4 que acompaña cada subida (X-Installation-Id)
//	    logs\app.log       registro del servicio
//
// %ProgramData% es visible por el servicio (que suele correr bajo el sistema)
// y por la app del usuario, por lo que sirve de punto de unión sin necesidad
// de copiar datos. En sistemas que no sean Windows (desarrollo en macOS) se
// conserva el fallback junto al ejecutable para no alterar el flujo local.
package apppaths

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	// RootDir es el nombre de raíz de la empresa en ProgramData/LocalAppData.
	RootDir = "QuintaTimer"
	// SubDir es el nombre de la aplicación.
	SubDir = "Uploader"
)

// DataDir devuelve el directorio compartido del agente. En Windows apunta a
// %ProgramData%\QuintaTimer\Uploader; en el resto de plataformas devuelve el
// directorio del ejecutable (layout original de desarrollo).
func DataDir(exeDir string) string {
	if runtime.GOOS == "windows" {
		pd := os.Getenv("ProgramData")
		if pd == "" {
			pd = `C:\ProgramData`
		}
		return filepath.Join(pd, RootDir, SubDir)
	}
	return exeDir
}

// ConfigPath devuelve la ruta del archivo de configuración compartido.
func ConfigPath(exeDir string) string {
	return filepath.Join(DataDir(exeDir), "config.json")
}

// StatePath devuelve la ruta del archivo de estado.
func StatePath(exeDir string) string {
	return filepath.Join(DataDir(exeDir), "state.json")
}

// LogPath devuelve la ruta del log del servicio.
func LogPath(exeDir string) string {
	return filepath.Join(DataDir(exeDir), "logs", "app.log")
}

// InstallIDFilePath devuelve la ruta del archivo que guarda el UUID v4 de la
// instalación. Vive en el directorio compartido porque lo utiliza el propio
// Service en cada subida (header X-Installation-Id), no solo la UI.
func InstallIDFilePath(exeDir string) string {
	return filepath.Join(DataDir(exeDir), "installation_id")
}

// MigrateLegacy copia la configuración, el estado y el log del layout
// histórico (junto al ejecutable) hacia su nueva ubicación estándar. Solo
// mueve archivos si la versión nueva todavía no existe, para no pisar datos
// más recientes. Es idempotente y no falla si no queda nada legacy.
func MigrateLegacy(exeDir string) error {
	pairs := []struct{ legacy, current string }{
		{filepath.Join(exeDir, "config", "config.json"), ConfigPath(exeDir)},
		{filepath.Join(exeDir, "state.json"), StatePath(exeDir)},
		{filepath.Join(exeDir, "logs", "app.log"), LogPath(exeDir)},
	}
	for _, p := range pairs {
		if p.legacy == p.current {
			continue
		}
		if _, err := os.Stat(p.legacy); err != nil {
			// No hay archivo legacy; nada que migrar.
			continue
		}
		if _, err := os.Stat(p.current); err == nil {
			// La versión nueva ya existe; la priorizamos.
			continue
		}
		data, err := os.ReadFile(p.legacy)
		if err != nil {
			return fmt.Errorf("read legacy %s: %w", p.legacy, err)
		}
		if err := os.MkdirAll(filepath.Dir(p.current), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(p.current, data, 0644); err != nil {
			return err
		}
	}
	return nil
}

// LoadOrCreateInstallID devuelve el identificador de instalación guardado en
// path o, si no existe, genera un UUID v4 y lo persiste de forma estable.
func LoadOrCreateInstallID(path string) (string, error) {
	if data, err := os.ReadFile(path); err == nil {
		if id := strings.TrimSpace(string(data)); id != "" {
			return id, nil
		}
	} else if !os.IsNotExist(err) {
		return "", err
	}

	id, err := NewUUIDV4()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return "", err
	}
	if err := os.WriteFile(path, []byte(id), 0644); err != nil {
		return "", err
	}
	return id, nil
}

// NewUUIDV4 genera un identificador UUID versión 4 aleatorio (RFC 4122).
func NewUUIDV4() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generate random bytes: %w", err)
	}
	// Variante 10xx (RFC 4122) y versión 4 (0100).
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80

	var out [36]byte
	hex.Encode(out[0:8], b[0:4])
	out[8] = '-'
	hex.Encode(out[9:13], b[4:6])
	out[13] = '-'
	hex.Encode(out[14:18], b[6:8])
	out[18] = '-'
	hex.Encode(out[19:23], b[8:10])
	out[23] = '-'
	hex.Encode(out[24:36], b[10:16])
	return string(out[:]), nil
}

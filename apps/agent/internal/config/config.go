package config

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// Config holds the application configuration.
type Config struct {
	DirectoryToWatch     string `json:"directory_to_watch"`
	CompletedDirectory   string `json:"completed_directory"`
	ErrorDirectory       string `json:"error_directory"`
	UploadEndpoint       string `json:"upload_endpoint"`
	CheckIntervalSeconds int    `json:"check_interval_seconds"`
	HTTPTimeoutSeconds   int    `json:"http_timeout_seconds"`
	MaxRetries           int    `json:"max_retries"`
	RetryDelaySeconds    int    `json:"retry_delay_seconds"`
	// Autostart indica si el Desktop debe arrancar al iniciar sesión,
	// oculto en el System Tray. Lo gestiona la app Desktop (clave "Run").
	Autostart bool `json:"autostart"`
	// IncrementalUpload activa la subida de solo registros nuevos o modificados
	// (identificados por CHIP+DORSAL) en lugar del archivo completo.
	IncrementalUpload bool `json:"incremental_upload"`
}

// IncrementalEndpoint deriva la URL de la carga incremental a partir de
// UploadEndpoint (…/events/upload → …/events/upload-incremental).
func (c *Config) IncrementalEndpoint() string {
	base := strings.TrimRight(strings.TrimSpace(c.UploadEndpoint), "/")
	if strings.HasSuffix(base, "/upload") {
		return base + "-incremental"
	}
	return base + "/upload-incremental"
}

// LoadConfig reads the configuration from the given path.
func LoadConfig(path string) (*Config, error) {
	raw, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, err
	}

	// Configuraciones guardadas antes de existir el campo autostart no lo
	// llevan: se interpretan como activado para no romper el comportamiento
	// por defecto de instalaciones previas.
	if !jsonHasKey(raw, "autostart") {
		cfg.Autostart = true
	}

	return &cfg, nil
}

// jsonHasKey indica si el documento JSON top-level contiene la clave dada.
func jsonHasKey(raw []byte, key string) bool {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return false
	}
	_, ok := obj[key]
	return ok
}

// DefaultConfig devuelve una configuración nueva con los valores por defecto
// acordados para el formulario de configuración (Task 05). Las carpetas van
// vacías: el usuario debe elegirlas durante el onboarding.
func DefaultConfig() *Config {
	return &Config{
		UploadEndpoint:       "https://api.quintatimer.cl/api/events/upload",
		CheckIntervalSeconds: 60,
		HTTPTimeoutSeconds:   15,
		MaxRetries:           5,
		RetryDelaySeconds:    30,
		Autostart:            true,
	}
}

// Validate comprueba que la configuración cumple las reglas acordadas en la
// Fase 1 y las mantiene comprensibles para el usuario. Devuelve un único error
// con todos los problemas encontrados.
func (c *Config) Validate() error {
	var msgs []string

	dirs := []struct {
		value string
		label string
	}{
		{c.DirectoryToWatch, "la carpeta a monitorear"},
		{c.CompletedDirectory, "la carpeta de completados"},
		{c.ErrorDirectory, "la carpeta de errores"},
	}
	for _, d := range dirs {
		if strings.TrimSpace(d.value) == "" {
			msgs = append(msgs, d.label+" no puede estar vacía")
		}
	}
	if c.DirectoryToWatch != "" && c.DirectoryToWatch == c.CompletedDirectory {
		msgs = append(msgs, "la carpeta a monitorear debe ser distinta de la de completados")
	}
	if c.DirectoryToWatch != "" && c.DirectoryToWatch == c.ErrorDirectory {
		msgs = append(msgs, "la carpeta a monitorear debe ser distinta de la de errores")
	}
	if c.CompletedDirectory != "" && c.CompletedDirectory == c.ErrorDirectory {
		msgs = append(msgs, "la carpeta de completados debe ser distinta de la de errores")
	}

	if u, err := url.Parse(strings.TrimSpace(c.UploadEndpoint)); err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		msgs = append(msgs, "la URL del servidor debe tener el formato https://servidor/ruta")
	} else if u.Scheme == "http" {
		host := u.Hostname()
		if host != "localhost" && host != "127.0.0.1" && host != "::1" {
			msgs = append(msgs, "el servidor remoto exige https:// (http:// solo está permitido para localhost)")
		}
	}

	if c.CheckIntervalSeconds < 5 || c.CheckIntervalSeconds > 3600 {
		msgs = append(msgs, "el intervalo de revisión debe estar entre 5 y 3600 segundos")
	}
	if c.HTTPTimeoutSeconds < 1 || c.HTTPTimeoutSeconds > 600 {
		msgs = append(msgs, "el tiempo de espera HTTP debe estar entre 1 y 600 segundos")
	}
	if c.MaxRetries < 0 || c.MaxRetries > 100 {
		msgs = append(msgs, "los reintentos deben estar entre 0 y 100")
	}
	if c.RetryDelaySeconds < 0 || c.RetryDelaySeconds > 3600 {
		msgs = append(msgs, "la espera entre reintentos debe estar entre 0 y 3600 segundos")
	}

	if len(msgs) == 0 {
		return nil
	}
	return fmt.Errorf("%s.", strings.Join(msgs, "; "))
}

// Save persiste la configuración de forma atómica (archivo temporal + rename)
// creando el directorio padre si hace falta. Es la operación que usa la
// aplicación Desktop para compartir la configuración con el Service.
func (c *Config) Save(path string) error {
	path = filepath.Clean(path)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("crear el directorio de configuración: %w", err)
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("serializar la configuración: %w", err)
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return fmt.Errorf("escribir la configuración: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("guardar la configuración: %w", err)
	}
	return nil
}

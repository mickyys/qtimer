package config

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"quintatimer-screen/internal/fsutil"
)

const (
	SourceQuintaTimer = "quintatimer"
	SourceNetFile     = "netfile"
	SourceMock        = "mock"

	// BackgroundAuto muestra la imagen del evento y, si no hay, la de respaldo.
	// BackgroundCustom usa la imagen elegida por el organizador.
	// BackgroundNone deja solo el degradado sobre el color base.
	BackgroundAuto   = "auto"
	BackgroundCustom = "custom"
	BackgroundNone   = "none"

	DefaultAPIBase = "https://api.quintatimer.cl/api"
	DefaultPIN     = "1234"
	FileName       = "config.json"
)

// RunnerColumnIDs son las columnas disponibles en la vista Corredores.
var RunnerColumnIDs = []string{"position", "name", "bib", "modality", "category", "time", "pace"}

var defaultRunnerColumns = []string{"name", "bib", "category", "time"}

var slugRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,120}$`)

// Config es la configuración persistida junto al ejecutable.
type Config struct {
	Source         string   `json:"source"`
	APIBase        string   `json:"apiBase"`
	EventSlug      string   `json:"eventSlug"`
	NetFilePath    string   `json:"netFilePath"`
	NetFileBackup  string   `json:"netFileBackup"`
	NetFileEvent   string   `json:"netFileEvent"`
	IntervalSec    int      `json:"intervalSec"`
	IdleReturnSec  int      `json:"idleReturnSec"`
	RotationSec    int      `json:"rotationSec"`
	ArrivalSec     int      `json:"arrivalSec"`
	MockStepSec    int      `json:"mockStepSec"`
	Kiosk          bool     `json:"kiosk"`
	BackgroundMode string   `json:"backgroundMode"`
	RunnerColumns  []string `json:"runnerColumns"`
	PinHash        string   `json:"pinHash"`
}

// Public es la configuración que se expone a la interfaz (sin el hash del PIN).
type Public struct {
	Source            string   `json:"source"`
	APIBase           string   `json:"apiBase"`
	EventSlug         string   `json:"eventSlug"`
	NetFilePath       string   `json:"netFilePath"`
	NetFileBackup     string   `json:"netFileBackup"`
	NetFileEvent      string   `json:"netFileEvent"`
	IntervalSec       int      `json:"intervalSec"`
	IdleReturnSec     int      `json:"idleReturnSec"`
	RotationSec       int      `json:"rotationSec"`
	ArrivalSec        int      `json:"arrivalSec"`
	MockStepSec       int      `json:"mockStepSec"`
	Kiosk             bool     `json:"kiosk"`
	BackgroundMode    string   `json:"backgroundMode"`
	BackgroundVersion string   `json:"backgroundVersion"`
	RunnerColumns     []string `json:"runnerColumns"`
}

func Default() Config {
	return Config{
		Source:         SourceQuintaTimer,
		APIBase:        DefaultAPIBase,
		EventSlug:      "trail-chena-2026-naturaleza-y-patrimonio",
		IntervalSec:    5,
		IdleReturnSec:  15,
		RotationSec:    12,
		ArrivalSec:     15,
		RunnerColumns:  append([]string(nil), defaultRunnerColumns...),
		MockStepSec:    4,
		BackgroundMode: BackgroundAuto,
		PinHash:        HashPIN(DefaultPIN),
	}
}

func (c Config) Public() Public {
	return Public{
		Source: c.Source, APIBase: c.APIBase, EventSlug: c.EventSlug,
		NetFilePath: c.NetFilePath, NetFileBackup: c.NetFileBackup, NetFileEvent: c.NetFileEvent,
		IntervalSec: c.IntervalSec, IdleReturnSec: c.IdleReturnSec,
		RotationSec: c.RotationSec, ArrivalSec: c.ArrivalSec,
		MockStepSec: c.MockStepSec, Kiosk: c.Kiosk,
		BackgroundMode: c.BackgroundMode,
		RunnerColumns:  append([]string(nil), c.RunnerColumns...),
	}
}

// ApplyPublic copia los campos editables conservando el PIN actual.
func (c Config) ApplyPublic(p Public) Config {
	c.Source, c.APIBase, c.EventSlug = p.Source, strings.TrimSpace(p.APIBase), strings.TrimSpace(p.EventSlug)
	c.NetFilePath, c.NetFileBackup, c.NetFileEvent = strings.TrimSpace(p.NetFilePath), strings.TrimSpace(p.NetFileBackup), strings.TrimSpace(p.NetFileEvent)
	c.IntervalSec, c.IdleReturnSec, c.RotationSec = p.IntervalSec, p.IdleReturnSec, p.RotationSec
	c.ArrivalSec, c.MockStepSec, c.Kiosk = p.ArrivalSec, p.MockStepSec, p.Kiosk
	c.BackgroundMode = p.BackgroundMode
	c.RunnerColumns = append([]string(nil), p.RunnerColumns...)
	return c
}

// Validate comprueba la configuración y devuelve mensajes claros en español.
func (c Config) Validate() error {
	var errs []error
	switch c.Source {
	case SourceQuintaTimer:
		u, err := url.Parse(c.APIBase)
		if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
			errs = append(errs, errors.New("la URL de la API no es válida"))
		}
		if !slugRe.MatchString(c.EventSlug) {
			errs = append(errs, errors.New("el identificador (slug) del evento solo admite minúsculas, números y guiones"))
		}
	case SourceNetFile:
		if c.NetFilePath == "" {
			errs = append(errs, errors.New("indica la carpeta o el archivo de resultados"))
		} else if ext := strings.ToLower(filepath.Ext(c.NetFilePath)); ext != "" && ext != ".racecheck" && ext != ".csv" && ext != ".json" {
			errs = append(errs, errors.New("el archivo debe ser .racecheck, .csv o .json (o indica una carpeta)"))
		}
	case SourceMock:
	default:
		errs = append(errs, fmt.Errorf("origen de datos desconocido %q", c.Source))
	}
	minInterval := 3
	if c.Source == SourceNetFile {
		minInterval = 1
	}
	if c.IntervalSec < minInterval || c.IntervalSec > 300 {
		errs = append(errs, fmt.Errorf("el intervalo de actualización debe estar entre %d y 300 segundos", minInterval))
	}
	if c.IdleReturnSec < 5 || c.IdleReturnSec > 120 {
		errs = append(errs, errors.New("el retorno por inactividad debe estar entre 5 y 120 segundos"))
	}
	if c.RotationSec < 5 || c.RotationSec > 120 {
		errs = append(errs, errors.New("la rotación de modalidades debe estar entre 5 y 120 segundos"))
	}
	if c.ArrivalSec < 3 || c.ArrivalSec > 60 {
		errs = append(errs, errors.New("el tiempo por llegada debe estar entre 3 y 60 segundos"))
	}
	if c.MockStepSec < 1 || c.MockStepSec > 60 {
		errs = append(errs, errors.New("el paso de la simulación debe estar entre 1 y 60 segundos"))
	}
	switch c.BackgroundMode {
	case BackgroundAuto, BackgroundCustom, BackgroundNone:
	default:
		errs = append(errs, errors.New("el modo de fondo de pantalla no es válido"))
	}
	if len(c.RunnerColumns) == 0 {
		errs = append(errs, errors.New("selecciona al menos una columna para la vista Corredores"))
	}
	seen := map[string]bool{}
	for _, col := range c.RunnerColumns {
		if !slices.Contains(RunnerColumnIDs, col) || seen[col] {
			errs = append(errs, fmt.Errorf("columna de Corredores no válida: %q", col))
		}
		seen[col] = true
	}
	return errors.Join(errs...)
}

// Load lee config.json; si no existe o está dañado, crea uno por defecto.
// El segundo valor es una advertencia (por ejemplo, archivo dañado reemplazado).
func Load(dir string) (Config, string, error) {
	path := filepath.Join(dir, FileName)
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		cfg := Default()
		return cfg, "", Save(dir, cfg)
	}
	if err != nil {
		return Default(), "", fmt.Errorf("leyendo %s: %w", path, err)
	}
	cfg := Default()
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return restoreDefault(dir, path, raw, "configuración dañada: "+err.Error())
	}
	if cfg.PinHash == "" {
		cfg.PinHash = HashPIN(DefaultPIN)
	}
	if err := cfg.Validate(); err != nil {
		return restoreDefault(dir, path, raw, "configuración inválida: "+err.Error())
	}
	return cfg, "", nil
}

func restoreDefault(dir, path string, raw []byte, why string) (Config, string, error) {
	_ = os.WriteFile(path+".bad", raw, 0o600)
	cfg := Default()
	if err := Save(dir, cfg); err != nil {
		return cfg, why, err
	}
	return cfg, why + " (se restauraron los valores por defecto)", nil
}

// Save valida y escribe de forma atómica.
func Save(dir string, cfg Config) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("serializando configuración: %w", err)
	}
	return fsutil.WriteFileAtomic(filepath.Join(dir, FileName), raw, 0o600)
}

// HashPIN devuelve "sal$sha256(sal+pin)".
func HashPIN(pin string) string {
	salt := make([]byte, 8)
	_, _ = rand.Read(salt)
	s := hex.EncodeToString(salt)
	return s + "$" + digest(s, pin)
}

func digest(salt, pin string) string {
	sum := sha256.Sum256([]byte(salt + pin))
	return hex.EncodeToString(sum[:])
}

// CheckPIN compara en tiempo constante.
func (c Config) CheckPIN(pin string) bool {
	salt, want, ok := strings.Cut(c.PinHash, "$")
	if !ok {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(digest(salt, pin)), []byte(want)) == 1
}

// ValidatePIN exige 4 a 8 dígitos.
func ValidatePIN(pin string) error {
	if len(pin) < 4 || len(pin) > 8 {
		return errors.New("el PIN debe tener entre 4 y 8 dígitos")
	}
	for _, r := range pin {
		if r < '0' || r > '9' {
			return errors.New("el PIN solo admite dígitos")
		}
	}
	return nil
}

package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	wr "github.com/wailsapp/wails/v2/pkg/runtime"

	"quintatimer-screen/internal/config"
	"quintatimer-screen/internal/eventimage"
	"quintatimer-screen/internal/model"
	"quintatimer-screen/internal/service"
	"quintatimer-screen/internal/source"
)

const (
	maxPINFails = 5
	pinLockout  = 30 * time.Second
)

// App expone al frontend únicamente lo necesario; no contiene lógica de negocio.
type App struct {
	ctx     context.Context
	dir     string
	log     *slog.Logger
	svc     *service.Service
	version string

	mu          sync.Mutex
	pinFails    int
	lockedUntil time.Time
}

func NewApp(dir string, log *slog.Logger, version string) *App {
	return &App{dir: dir, log: log, version: version}
}

func (a *App) emit(event string, payload any) {
	if a.ctx != nil {
		wr.EventsEmit(a.ctx, event, payload)
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.svc.Start(ctx)
}

func (a *App) shutdown(_ context.Context) {
	a.svc.Stop()
	a.log.Info("aplicación cerrada")
}

func (a *App) GetState() model.State { return a.svc.State() }

func (a *App) GetConfig() config.Public {
	p := a.svc.Config().Public()
	p.BackgroundVersion = eventimage.Version(a.dir)
	return p
}

func (a *App) GetVersion() string { return a.version }

func (a *App) Lookup(bib int) model.LookupResult { return a.svc.Lookup(bib) }

// GetRunners devuelve todos los corredores en orden de llegada.
func (a *App) GetRunners() []model.Runner { return a.svc.Runners() }

// ResetAll borra los datos de la carrera y reinicia la lectura; exige el PIN.
func (a *App) ResetAll(pin string) error {
	if err := a.checkPIN(pin); err != nil {
		return err
	}
	a.svc.ResetRace(a.ctx)
	return nil
}

func (a *App) checkPIN(pin string) error {
	a.mu.Lock()
	if wait := time.Until(a.lockedUntil); wait > 0 {
		a.mu.Unlock()
		return fmt.Errorf("demasiados intentos; espera %d s", int(wait.Seconds())+1)
	}
	a.mu.Unlock()

	if a.svc.Config().CheckPIN(pin) {
		a.mu.Lock()
		a.pinFails = 0
		a.mu.Unlock()
		return nil
	}
	time.Sleep(400 * time.Millisecond)
	a.mu.Lock()
	a.pinFails++
	if a.pinFails >= maxPINFails {
		a.pinFails = 0
		a.lockedUntil = time.Now().Add(pinLockout)
		a.log.Warn("acceso a configuración bloqueado por intentos fallidos")
	}
	a.mu.Unlock()
	return errors.New("PIN incorrecto")
}

// VerifyPIN valida el PIN de administrador.
func (a *App) VerifyPIN(pin string) error { return a.checkPIN(pin) }

// SaveConfig valida, guarda de forma atómica y aplica la configuración.
// Si newPin no está vacío, también cambia el PIN.
func (a *App) SaveConfig(pin string, in config.Public, newPin string) error {
	if err := a.checkPIN(pin); err != nil {
		return err
	}
	cfg := a.svc.Config().ApplyPublic(in)
	if cfg.BackgroundMode == config.BackgroundCustom && !eventimage.Exists(a.dir) {
		return errors.New("elige una imagen para el fondo personalizado o cambia el fondo a Automático")
	}
	if newPin != "" {
		if err := config.ValidatePIN(newPin); err != nil {
			return err
		}
		cfg.PinHash = config.HashPIN(newPin)
	}
	if err := config.Save(a.dir, cfg); err != nil {
		return err
	}
	a.log.Info("configuración guardada", "fuente", cfg.Source, "pinCambiado", newPin != "")
	a.svc.Apply(a.ctx, cfg)
	if cfg.Kiosk {
		wr.WindowFullscreen(a.ctx)
	}
	return nil
}

// TestConnection prueba una configuración sin guardarla.
func (a *App) TestConnection(pin string, in config.Public) (service.TestResult, error) {
	if err := a.checkPIN(pin); err != nil {
		return service.TestResult{}, err
	}
	cfg := a.svc.Config().ApplyPublic(in)
	return a.svc.Test(a.ctx, cfg), nil
}

// PickFile abre el selector nativo de archivos de resultados y devuelve la
// ruta elegida, o "" si se cancela.
func (a *App) PickFile(pin string) (string, error) {
	if err := a.checkPIN(pin); err != nil {
		return "", err
	}
	path, err := wr.OpenFileDialog(a.ctx, wr.OpenDialogOptions{
		Title: "Seleccionar archivo de resultados",
		Filters: []wr.FileFilter{
			{DisplayName: "Resultados (*.racecheck, *.csv, *.json)", Pattern: "*.racecheck;*.csv;*.json"},
			{DisplayName: "Todos los archivos", Pattern: "*.*"},
		},
	})
	if err != nil {
		return "", fmt.Errorf("abriendo el selector de archivos: %w", err)
	}
	return path, nil
}

// PickDirectory abre el selector nativo de carpetas y devuelve la ruta
// elegida, o "" si se cancela.
func (a *App) PickDirectory(pin string) (string, error) {
	if err := a.checkPIN(pin); err != nil {
		return "", err
	}
	path, err := wr.OpenDirectoryDialog(a.ctx, wr.OpenDialogOptions{Title: "Seleccionar carpeta de resultados"})
	if err != nil {
		return "", fmt.Errorf("abriendo el selector de carpetas: %w", err)
	}
	return path, nil
}

// PickBackground abre el selector de imágenes y devuelve la ruta elegida,
// o "" si se cancela.
func (a *App) PickBackground(pin string) (string, error) {
	if err := a.checkPIN(pin); err != nil {
		return "", err
	}
	path, err := wr.OpenFileDialog(a.ctx, wr.OpenDialogOptions{
		Title: "Seleccionar imagen de fondo",
		Filters: []wr.FileFilter{
			{DisplayName: "Imágenes (*.png, *.jpg, *.jpeg, *.webp)", Pattern: "*.png;*.jpg;*.jpeg;*.webp"},
			{DisplayName: "Todos los archivos", Pattern: "*.*"},
		},
	})
	if err != nil {
		return "", fmt.Errorf("abriendo el selector de imágenes: %w", err)
	}
	return path, nil
}

// ListEvents devuelve los eventos publicados de QuintaTimer para el selector
// de configuración, usando la URL de la API indicada (aunque no esté guardada).
func (a *App) ListEvents(pin, apiBase string) ([]model.EventSummary, error) {
	if err := a.checkPIN(pin); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(a.ctx, 20*time.Second)
	defer cancel()
	return source.ListEvents(ctx, source.NewHTTPClient(), apiBase)
}

// SetBackground copia la imagen elegida como fondo y deja ese modo activo.
func (a *App) SetBackground(pin, path string) error {
	if err := a.checkPIN(pin); err != nil {
		return err
	}
	if path == "" {
		return errors.New("no se seleccionó ninguna imagen")
	}
	if err := eventimage.SaveCustom(a.dir, path); err != nil {
		return err
	}
	cfg := a.svc.Config()
	cfg.BackgroundMode = config.BackgroundCustom
	if err := config.Save(a.dir, cfg); err != nil {
		return err
	}
	a.log.Info("imagen de fondo actualizada", "origen", path)
	a.svc.Apply(a.ctx, cfg)
	return nil
}

// OpenLogsFolder abre la carpeta de logs en el explorador del sistema.
func (a *App) OpenLogsFolder() error {
	dir := filepath.Join(a.dir, "logs")
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", dir)
	case "darwin":
		cmd = exec.Command("open", dir)
	default:
		cmd = exec.Command("xdg-open", dir)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("abriendo carpeta de logs: %w", err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

func (a *App) ToggleFullscreen() {
	if wr.WindowIsFullscreen(a.ctx) {
		wr.WindowUnfullscreen(a.ctx)
	} else {
		wr.WindowFullscreen(a.ctx)
	}
}

func (a *App) ExitFullscreen() {
	if wr.WindowIsFullscreen(a.ctx) {
		wr.WindowUnfullscreen(a.ctx)
	}
}

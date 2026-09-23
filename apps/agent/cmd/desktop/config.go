package main

import (
	"fmt"
	"os"
	"path/filepath"

	"agent/internal/apppaths"
	"agent/internal/config"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// exeDir devuelve el directorio del binario del Desktop. Se usa para resolver
// las rutas estándar (ProgramData en Windows) de la misma forma que el Service.
func exeDir() (string, error) {
	ex, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Dir(ex), nil
}

// ReadConfig devuelve la configuración persistida en disco, la misma que lee
// el Service desde %ProgramData%. Si todavía no existe, devuelve los valores
// por defecto para pre-cargar el formulario de configuración.
func (a *App) ReadConfig() (*config.Config, error) {
	dir, err := exeDir()
	if err != nil {
		return nil, err
	}
	cfg, err := config.LoadConfig(apppaths.ConfigPath(dir))
	if err != nil {
		if os.IsNotExist(err) {
			return config.DefaultConfig(), nil
		}
		return nil, err
	}
	return cfg, nil
}

// HasValidConfig indica si ya existe una configuración guardada y válida. El
// frontend la usa para decidir si mostrar el onboarding de primera ejecución
// (Task 05). Ante cualquier problema de lectura se responde false para que el
// usuario pueda reconfigurar desde la interfaz.
func (a *App) HasValidConfig() (bool, error) {
	dir, err := exeDir()
	if err != nil {
		return false, err
	}
	cfg, err := config.LoadConfig(apppaths.ConfigPath(dir))
	if err != nil || cfg.Validate() != nil {
		return false, nil
	}
	return true, nil
}

// SaveConfig valida y persiste la configuración en el archivo compartido con
// el Service. El Service la aplica en el siguiente ciclo de revisión sin
// necesidad de reiniciar (solo el intervalo entre revisiones requiere un
// reinicio del servicio).
func (a *App) SaveConfig(cfg *config.Config) error {
	if cfg == nil {
		return fmt.Errorf("configuración vacía")
	}
	if err := cfg.Validate(); err != nil {
		return err
	}
	dir, err := exeDir()
	if err != nil {
		return err
	}
	return cfg.Save(apppaths.ConfigPath(dir))
}

// InstallationID devuelve el identificador de instalación (UUID v4) que se
// envía como header X-Installation-Id en cada subida. Lo crea de forma estable
// en el directorio compartido al primer acceso.
func (a *App) InstallationID() (string, error) {
	dir, err := exeDir()
	if err != nil {
		return "", err
	}
	return apppaths.LoadOrCreateInstallID(apppaths.InstallIDFilePath(dir))
}

// PickFolder abre el selector nativo de carpetas y devuelve la ruta elegida.
// Retorna una cadena vacía si el usuario cancela el diálogo.
func (a *App) PickFolder() (string, error) {
	path, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Selecciona una carpeta",
	})
	if err != nil {
		return "", err
	}
	return path, nil
}

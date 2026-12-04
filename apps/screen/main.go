package main

import (
	"embed"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"

	"quintatimer-screen/internal/config"
	"quintatimer-screen/internal/eventimage"
	"quintatimer-screen/internal/logging"
	"quintatimer-screen/internal/service"
	"quintatimer-screen/internal/source"
)

//go:embed all:frontend/dist
var assets embed.FS

// version se sobreescribe con: -ldflags "-X main.version=1.2.3"
var version = "1.3.1"

// baseDir es la carpeta donde viven config.json, cache, imagen y logs:
// junto al ejecutable (portable), o QTIMER_HOME si se define.
func baseDir() string {
	if d := os.Getenv("QTIMER_HOME"); d != "" {
		return d
	}
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}

func main() {
	dir := baseDir()
	log, closer, err := logging.New(filepath.Join(dir, "logs"))
	if err != nil {
		println("Error iniciando logs:", err.Error())
		os.Exit(1)
	}
	defer closer.Close()
	log.Info("inicio de la aplicación", "version", version, "carpeta", dir)

	cfg, warn, err := config.Load(dir)
	if err != nil {
		log.Error("error de configuración", "error", err)
	}
	if warn != "" {
		log.Warn(warn)
	}
	if cfg.BackgroundMode == config.BackgroundCustom && !eventimage.Exists(dir) {
		log.Warn("falta la imagen de fondo personalizada; se usará la imagen del evento")
		cfg.BackgroundMode = config.BackgroundAuto
		if err := config.Save(dir, cfg); err != nil {
			log.Warn("no se pudo guardar la configuración", "error", err)
		}
	}

	app := NewApp(dir, log, version)
	app.svc = service.New(dir, log, app.emit, cfg, source.NewHTTPClient())

	startState := options.Normal
	if cfg.Kiosk {
		startState = options.Fullscreen
	}

	err = wails.Run(&options.App{
		Title:            "Quinta Timer · Resultados",
		Width:            1280,
		Height:           720,
		MinWidth:         800,
		MinHeight:        450,
		WindowStartState: startState,
		AssetServer: &assetserver.Options{
			Assets:  assets,
			Handler: eventimage.Handler(dir),
		},
		Mac:              &mac.Options{DisableZoom: false},
		BackgroundColour: &options.RGBA{R: 5, G: 7, B: 13, A: 1},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Bind:             []interface{}{app},
	})
	if err != nil {
		log.Error("error en la aplicación", "error", err)
	}
}

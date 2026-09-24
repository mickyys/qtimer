package main

import (
	"embed"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// Solo una copia del Desktop (bandeja): si ya hay otra corriendo (por
	// ejemplo la lanzada al iniciar sesión), se le pide mostrar su ventana y
	// esta instancia termina.
	if ensureSingleInstance() {
		return
	}

	app := NewApp()

	// Arranque con --hidden (autostart de Windows): la ventana nace oculta,
	// solo visible en el System Tray.
	startHidden := false
	for _, arg := range os.Args[1:] {
		if arg == "--hidden" {
			startHidden = true
		}
	}

	// System Tray: ciclo de vida independiente de la ventana.
	// En Windows despliega el icono y menú en el área de notificaciones.
	go runTray(app)
	go watchShowRequest()

	err := wails.Run(&options.App{
		Title:     "QuintaTimer Uploader",
		Width:     1024,
		Height:    768,
		MinWidth:  800,
		MinHeight: 600,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		// Al pulsar la X la ventana se oculta a la bandeja del sistema en lugar
		// de cerrar la app; el único cierre real es "Salir" del System Tray.
		HideWindowOnClose: true,
		StartHidden:       startHidden,
		OnStartup:         app.startup,
		OnBeforeClose:     app.beforeClose,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}

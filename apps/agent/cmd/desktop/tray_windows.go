//go:build windows

package main

import (
	_ "embed"

	"github.com/getlantern/systray"
)

//go:embed build/windows/icon.ico
var trayIcon []byte

func runTray(app *App) {
	trayApp = app
	systray.Run(onTrayReady, onTrayExit)
}

func onTrayReady() {
	systray.SetIcon(trayIcon)
	systray.SetTitle("QuintaTimer Uploader")
	systray.SetTooltip("QuintaTimer Uploader")

	mStatus := systray.AddMenuItem("🟢 Todo sincronizado", "Estado de sincronización")
	mStatus.Disable()

	systray.AddSeparator()

	mOpen := systray.AddMenuItem("Abrir Uploader", "Abrir la ventana principal")
	mActivity := systray.AddMenuItem("Ver actividad", "Ver la actividad de sincronización")
	mSettings := systray.AddMenuItem("Configuración", "Abrir configuración")

	systray.AddSeparator()

	mPause := systray.AddMenuItem("Pausar sincronización", "Pausar o reanudar la sincronización")
	mRestart := systray.AddMenuItem("Reiniciar servicio", "Reiniciar el servicio de Windows")

	systray.AddSeparator()

	mQuit := systray.AddMenuItem("Salir", "Salir de la aplicación")

	go func() {
		for {
			select {
			case <-mOpen.ClickedCh:
				showWindow()
				emit("tray:open")
			case <-mActivity.ClickedCh:
				emit("tray:activity")
			case <-mSettings.ClickedCh:
				emit("tray:settings")
			case <-mPause.ClickedCh:
				emit("tray:pause")
			case <-mRestart.ClickedCh:
				emit("tray:restart")
			case <-mQuit.ClickedCh:
				quit()
				systray.Quit()
			}
		}
	}()
}

func onTrayExit() {
}

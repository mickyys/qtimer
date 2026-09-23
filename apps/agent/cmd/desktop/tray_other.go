//go:build !windows

package main

// runTray es un no-op en plataformas que no sean Windows.
// El System Tray (getlantern/systray) solo se despliega en Windows,
// el sistema operativo objetivo de la aplicación.
func runTray(app *App) {
}

func onTrayExit() {
}

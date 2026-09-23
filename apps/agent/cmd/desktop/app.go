package main

import (
	"context"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx      context.Context
	quitting bool
}

// trayApp es la referencia global usada por el System Tray para
// emitir eventos y controlar la app.
var trayApp *App

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	trayApp = a
}

// emit envía un evento al frontend (usado por el System Tray).
func emit(event string, data ...interface{}) {
	if trayApp == nil || trayApp.ctx == nil {
		return
	}
	runtime.EventsEmit(trayApp.ctx, event, data...)
}

// show muestra y enfoca la ventana principal desde el System Tray.
func showWindow() {
	if trayApp == nil || trayApp.ctx == nil {
		return
	}
	runtime.WindowShow(trayApp.ctx)
}

// quit termina la aplicación desde el System Tray.
func (a *App) quit() {
	a.quitting = true
	runtime.Quit(a.ctx)
}

// quit es la versión global usada por el System Tray.
func quit() {
	if trayApp == nil || trayApp.ctx == nil {
		return
	}
	trayApp.quit()
}

// beforeClose evita que cerrar la ventana detenga la aplicación:
// la oculta y mantiene vivo el System Tray. Solo el ítem "Salir"
// del menú (quit) permite el cierre real del proceso.
func (a *App) beforeClose(ctx context.Context) bool {
	if a.quitting {
		return true
	}
	runtime.WindowHide(a.ctx)
	return false
}

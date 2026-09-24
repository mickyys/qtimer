package main

import (
	"context"
	"sync"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx      context.Context
	quitting bool

	mu            sync.Mutex
	serviceNotice string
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
	// Registro de arranque con Windows (oculto en la bandeja) e instalación
	// automática del Windows Service si hace falta. Corre en segundo plano
	// para no retrasar el arranque de la ventana.
	go func() {
		a.syncAutostart()
		a.ensureAgentService()
	}()
}

// setServiceNotice guarda un detalle de la instalación del servicio (éxito o
// error) para que el Dashboard lo muestre sin races entre goroutines.
func (a *App) setServiceNotice(msg string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.serviceNotice = msg
}

// getServiceNotice devuelve el último detalle de instalación pendiente.
func (a *App) getServiceNotice() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.serviceNotice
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

// beforeClose controla el cierre de la aplicación. En Wails, devolver
// `true` significa "evitar el cierre": petición de cierre ignorada (true).
// La X está cubierta por HideWindowOnClose y solo la oculta a la bandeja,
// así que aquí solo se evalúa el cierre real: si quitting es false se
// cancela (protección), y si es true (Salir del System Tray) se permite.
func (a *App) beforeClose(ctx context.Context) bool {
	return !a.quitting
}

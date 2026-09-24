//go:build windows

package main

import "golang.org/x/sys/windows"

// Nombres de objetos de kernel (ámbito de sesión) para instancia única.
const (
	singleInstanceMutexName = `Local\QuintaTimerUploader.SingleInstance`
	showWindowEventName     = `Local\QuintaTimerUploader.ShowWindow`
)

// ensureSingleInstance garantiza que solo haya un Desktop (y por tanto una
// bandeja). Devuelve true si ya hay otra instancia en marcha: en ese caso le
// avisa por evento para que muestre su ventana y main() termina. Si no hay
// otra, deja creado el mutex que mantiene vivo esta instancia.
func ensureSingleInstance() bool {
	m, err := windows.CreateMutex(nil, false, windows.StringToUTF16Ptr(singleInstanceMutexName))
	if err == windows.ERROR_ALREADY_EXISTS || (err == nil && m == 0) {
		// Otra instancia ya tiene el mutex: pídele que muestre la ventana.
		if h, e := windows.CreateEvent(nil, 0, 0, windows.StringToUTF16Ptr(showWindowEventName)); e == nil {
			windows.SetEvent(h)
			windows.CloseHandle(h)
		}
		return true
	}
	if err != nil {
		// No se pudo crear el mutex: no bloqueamos el arranque.
		return false
	}
	return false
}

// watchShowRequest espera el evento con el que otra instancia pide mostrar la
// ventana principal (p. ej. el usuario lanza el acceso directo mientras la
// app ya corre oculta en la bandeja).
func watchShowRequest() {
	h, err := windows.CreateEvent(nil, 0, 0, windows.StringToUTF16Ptr(showWindowEventName))
	if err != nil {
		return
	}
	defer windows.CloseHandle(h)
	for {
		windows.WaitForSingleObject(h, windows.INFINITE)
		showWindow()
	}
}

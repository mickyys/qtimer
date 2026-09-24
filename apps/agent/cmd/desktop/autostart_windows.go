//go:build windows

package main

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/windows/registry"
)

// Clave "Run" de HKCU: se ejecuta al iniciar sesión en Windows.
const (
	autostartKeyPath = `Software\Microsoft\Windows\CurrentVersion\Run`
	autostartValue   = "QuintaTimer Uploader"
)

// ensureAutostart se mantiene como alias de applyAutostart(true) para
// cubrir las instalaciones que no pasan por el instalador. applyAutostart
// lee la configuración (por defecto, activado).
func ensureAutostart() {
	applyAutostart(true)
}

// applyAutostart activa o desactiva el arranque con Windows. Cuando enabled
// es true registra el Desktop en HKCU\...\CurrentVersion\Run de forma
// idempotente (si la clave ya apunta a este ejecutable no la toca); cuando es
// false elimina la entrada. Se llama desde el arranque de la app, desde
// SaveConfig y desde SetAutostart para mantener la configuración en disco y
// la clave "Run" sincronizadas.
func applyAutostart(enabled bool) {
	target := autostartTarget()
	if target == "" {
		return
	}

	k, err := registry.OpenKey(registry.CURRENT_USER, autostartKeyPath,
		registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()

	if !enabled {
		_ = k.DeleteValue(autostartValue)
		return
	}
	if current, _, err := k.GetStringValue(autostartValue); err == nil && current == target {
		return
	}
	_ = k.SetStringValue(autostartValue, target)
}

// autostartTarget devuelve la línea registrada en la clave "Run": el
// ejecutable actual con --hidden (arranca oculto en el System Tray).
func autostartTarget() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	abs, err := filepath.Abs(exe)
	if err != nil {
		return ""
	}
	return `"` + abs + `" --hidden`
}

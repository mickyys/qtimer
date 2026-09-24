package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"agent/internal/svcctl"
)

// findAgentBinary localiza el binario agente (agent.exe) que registra y
// ejecuta el servicio GoAgent. Prioriza el mismo directorio del Desktop (rutas
// empaquetadas por build-release.sh / el installer NSIS) y cae al layout
// legacy documentado en docs/AGENT_WINDOWS_INSTALL.md (C:\agent).
func findAgentBinary() (string, error) {
	dir, err := exeDir()
	if err != nil {
		return "", err
	}
	candidates := []string{
		filepath.Join(dir, "agent.exe"),
		filepath.Join(`C:\agent`, "agent.exe"),
	}
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			return c, nil
		}
	}
	return "", fmt.Errorf("no se encontró agent.exe junto al Desktop (%s): reinstala la aplicación o coloca agent.exe en C:\\agent", filepath.Join(dir, "agent.exe"))
}

// ensureAgentService comprueba que el servicio GoAgent exista en el SCM y, si
// no, lo instala apuntando a agent.exe y lo arranca. Corre en segundo plano al
// abrir la app (no bloquea la UI). Si falta el binario o no hay permisos de
// administrador, deja el detalle en serviceNotice para que el Dashboard lo
// muestre y el usuario pueda reintentar con InstallService.
func (a *App) ensureAgentService() {
	if runtime.GOOS != "windows" {
		return
	}

	installed, err := svcctl.IsInstalled()
	if err != nil {
		a.setServiceNotice(fmt.Sprintf("No se pudo consultar el servicio GoAgent: %v", err))
		return
	}
	if installed {
		return
	}

	// En una sesión normal no se pueden registrar servicios: en lugar de
	// intentar una instalación que fallará por permisos, se invita a usar el
	// botón "Instalar" del Dashboard, que relanza agent.exe elevado (UAC).
	// Nunca se eleva permisos automáticamente al abrir la app.
	if !isElevated() {
		a.setServiceNotice("El servicio GoAgent no está instalado. Pulsa \"Instalar\" en el Dashboard; pedirá permisos de administrador.")
		return
	}

	agentPath, err := findAgentBinary()
	if err != nil {
		a.setServiceNotice(err.Error())
		return
	}

	if err := svcctl.Install(agentPath); err != nil {
		a.setServiceNotice(fmt.Sprintf("No se pudo instalar el servicio GoAgent: %v", err))
		return
	}

	// Instalado sin aviso pendiente; se intenta arrancar para que la primera
	// vez ya quede funcionando (el arranque inicial no es un error crítico).
	a.setServiceNotice("")
	if err := svcctl.Start(); err != nil {
		a.setServiceNotice(fmt.Sprintf("Servicio GoAgent instalado pero no pudo iniciarse: %v", err))
	}
}

// InstallService registra el servicio GoAgent y lo arranca de forma manual.
// Expuesto a la UI como botón de recuperación cuando la instalación
// automática del arranque no pudo completarse (p. ej. sin permisos). Con una
// sesión sin administrador relanza agent.exe elevado (prompt de UAC): usa el
// verbo "setup" de agent.exe, que instala el servicio (si falta) y lo arranca
// en un único proceso, por lo que solo se muestra un aviso.
func (a *App) InstallService() error {
	if runtime.GOOS != "windows" {
		_, err := svcctl.IsInstalled()
		return err
	}

	agentPath, err := findAgentBinary()
	if err != nil {
		return err
	}
	if isElevated() {
		if err := svcctl.Install(agentPath); err != nil {
			return fmt.Errorf("no se pudo instalar el servicio GoAgent: %w", err)
		}
		if running, qerr := a.serviceRunning(); qerr == nil && running {
			return nil
		}
		return svcctl.Start()
	}
	// Sin administrador: si ya está registrado solo hace falta arrancarlo; si
	// no, "setup" (instala + arranca) evita un segundo prompt de UAC.
	installed, err := svcctl.IsInstalled()
	if err != nil {
		return err
	}
	if installed {
		return a.StartService()
	}
	if err := runElevated(agentPath, "setup"); err != nil {
		return fmt.Errorf("no se pudo instalar/iniciar el servicio GoAgent: %w", err)
	}
	return nil
}

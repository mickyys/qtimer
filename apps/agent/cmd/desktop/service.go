package main

import (
	"encoding/json"
	"fmt"
	"time"

	"agent/internal/config"
	"agent/internal/ipc"
	"agent/internal/state"
	"agent/internal/svcctl"
)

// copierClient es el cliente IPC del Desktop (requiere un Windows Service en
// ejecución). Se reutilizan las mismas rutas del pipe en Service y Desktop.
var pipeClient = ipc.NewClient(5 * time.Second)

// AgentStatus es la vista que consume el Dashboard del frontend: une lo que
// dice el SCM (servicio presente/caído) con lo que responde el Named Pipe
// (contadores y archivos en proceso). Si el pipe no responde se reporta el
// estado del servicio y los contadores en 0, sin errores que rompan la UI.
type AgentStatus struct {
	ServiceRunning  bool     `json:"service_running"`
	ServiceState    string   `json:"service_state"`
	ServicePID      uint32   `json:"service_pid"`
	PipeConnected   bool     `json:"pipe_connected"`
	Pending         int      `json:"pending"`
	Processing      int      `json:"processing"`
	Failed          int      `json:"failed"`
	Completed       int      `json:"completed"`
	ProcessingFiles []string `json:"processing_files"`
	LastSync        string   `json:"last_sync"`
}

// Status devuelve el estado combinado SCM + pipe.
func (a *App) Status() AgentStatus {
	out := AgentStatus{
		ServiceState: "stopped",
	}

	if q, err := svcctl.Query(); err != nil {
		out.ServiceState = "unavailable"
	} else {
		out.ServiceRunning = q.Running
		out.ServiceState = q.State
		out.ServicePID = q.PID
	}

	resp, err := pipeClient.Do(ipc.Request{Action: ipc.ActionStatus})
	if err != nil {
		out.PipeConnected = false
		return out
	}
	out.PipeConnected = resp.OK
	if !resp.OK {
		return out
	}

	var status struct {
		Running         bool     `json:"running"`
		Pending         int      `json:"pending"`
		Processing      int      `json:"processing"`
		Failed          int      `json:"failed"`
		Completed       int      `json:"completed"`
		ProcessingFiles []string `json:"processing_files"`
		LastSync        string   `json:"last_sync"`
	}
	_ = json.Unmarshal([]byte(resp.Data), &status)

	out.Pending = status.Pending
	out.Processing = status.Processing
	out.Failed = status.Failed
	out.Completed = status.Completed
	out.ProcessingFiles = status.ProcessingFiles
	out.LastSync = status.LastSync
	return out
}

// Config devuelve la configuración viva del Service (no la local del Desktop).
func (a *App) Config() (*config.Config, error) {
	resp, err := pipeClient.Do(ipc.Request{Action: ipc.ActionConfig})
	if err != nil {
		return nil, fmt.Errorf("no se pudo conectar con el servicio: %w", err)
	}
	if !resp.OK {
		return nil, fmt.Errorf("servicio rechazó la petición: %s", resp.Error)
	}
	var cfg config.Config
	if err := json.Unmarshal([]byte(resp.Data), &cfg); err != nil {
		return nil, fmt.Errorf("respuesta de config inválida: %w", err)
	}
	return &cfg, nil
}

// Files devuelve los estados por archivo que mantiene el Service.
func (a *App) Files() (map[string]state.FileState, error) {
	resp, err := pipeClient.Do(ipc.Request{Action: ipc.ActionFiles})
	if err != nil {
		return nil, fmt.Errorf("no se pudo conectar con el servicio: %w", err)
	}
	if !resp.OK {
		return nil, fmt.Errorf("servicio rechazó la petición: %s", resp.Error)
	}
	var files map[string]state.FileState
	if err := json.Unmarshal([]byte(resp.Data), &files); err != nil {
		return nil, fmt.Errorf("respuesta de files inválida: %w", err)
	}
	return files, nil
}

// Logs devuelve las últimas `lines` líneas del log del Service.
func (a *App) Logs(lines int) ([]string, error) {
	resp, err := pipeClient.Do(ipc.Request{Action: ipc.ActionLogs, Lines: lines})
	if err != nil {
		return nil, fmt.Errorf("no se pudo conectar con el servicio: %w", err)
	}
	if !resp.OK {
		return nil, fmt.Errorf("servicio rechazó la petición: %s", resp.Error)
	}
	var logs []string
	if err := json.Unmarshal([]byte(resp.Data), &logs); err != nil {
		return nil, fmt.Errorf("respuesta de logs inválida: %w", err)
	}
	return logs, nil
}

// ServiceStatus devuelve solo el estado del servicio según el SCM.
func (a *App) ServiceStatus() (svcctl.Status, error) {
	return svcctl.Query()
}

// StartService arranca el servicio vía SCM.
func (a *App) StartService() error {
	return svcctl.Start()
}

// StopService detiene el servicio vía SCM (espera a que quede stopped).
func (a *App) StopService() error {
	return svcctl.Stop()
}

// RestartService reinicia el servicio vía SCM.
func (a *App) RestartService() error {
	return svcctl.Restart()
}

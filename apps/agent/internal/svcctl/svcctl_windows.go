//go:build windows

// Package svcctl drives the QuintaTimer uploader Windows Service through the
// Service Control Manager. The Desktop uses these API-level calls (never the
// Named Pipe) to start/stop/restart/query the service, per the Fase 1 decision.
package svcctl

import (
	"errors"
	"fmt"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

// ServiceName is the Windows Service name registered by cmd/agent.
const ServiceName = "GoAgent"

// openQueryManager connects to the SCM with the minimal access required to
// inspect services (SC_MANAGER_CONNECT). Contrary to mgr.Connect(), which
// requests SC_MANAGER_ALL_ACCESS and therefore needs an elevated process, this
// succeeds for a regular user so the Desktop can render the service state in a
// normal (non-administrator) session.
func openQueryManager() (*mgr.Mgr, error) {
	h, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return nil, err
	}
	return &mgr.Mgr{Handle: h}, nil
}

// openQueryService opens name with only SERVICE_QUERY_STATUS. Standard users
// hold that right on services by default, so the Desktop can read the status
// without elevation; mutating operations (Start/Stop/Install) still go through
// all-access handles.
func openQueryService(m *mgr.Mgr, name string) (*mgr.Service, error) {
	p, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return nil, err
	}
	h, err := windows.OpenService(m.Handle, p, windows.SERVICE_QUERY_STATUS)
	if err != nil {
		return nil, err
	}
	return &mgr.Service{Name: name, Handle: h}, nil
}

// Status is a snapshot of the service control state.
type Status struct {
	Running bool   `json:"running"`
	State   string `json:"state"`
	PID     uint32 `json:"pid"`
	Err     string `json:"error,omitempty"`
}

// IsInstalled reports whether the GoAgent service is already registered in the
// SCM. A missing service is the normal "first run" state for the Desktop.
// Uses minimal SCM access so it works from a non-elevated process.
func IsInstalled() (bool, error) {
	m, err := openQueryManager()
	if err != nil {
		return false, fmt.Errorf("connect to SCM: %w", err)
	}
	defer m.Disconnect()

	return serviceExists(m)
}

// Install registers the agent binary as the GoAgent Windows service with
// automatic startup so it runs at boot. It is idempotent: if the service
// already exists it does nothing and returns nil. Creating a service requires
// an elevated (administrator) process.
func Install(agentPath string) error {
	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("connect to SCM: %w", err)
	}
	defer m.Disconnect()

	if ok, err := serviceExists(m); err != nil {
		return err
	} else if ok {
		return nil
	}

	cfg := mgr.Config{
		DisplayName: "Go File Agent",
		Description: "Monitors a directory and sends modified files.",
		StartType:   mgr.StartAutomatic,
	}
	// La ruta va entre comillas para tolerar espacios (p. ej. Program Files).
	binary := "\"" + agentPath + "\""
	s, err := m.CreateService(ServiceName, binary, cfg)
	if err != nil {
		if errors.Is(err, windows.ERROR_SERVICE_EXISTS) || errors.Is(err, windows.ERROR_DUPLICATE_SERVICE_NAME) {
			return nil
		}
		return fmt.Errorf("create service %s: %w", ServiceName, err)
	}
	s.Close()
	return nil
}

// Uninstall removes the GoAgent service from the SCM, stopping it first if it
// is running. It is a no-op when the service does not exist.
func Uninstall() error {
	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("connect to SCM: %w", err)
	}
	defer m.Disconnect()

	s, err := m.OpenService(ServiceName)
	if err != nil {
		if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
			return nil
		}
		return fmt.Errorf("open service %s: %w", ServiceName, err)
	}
	defer s.Close()

	if qs, err := s.Query(); err == nil && (qs.State == svc.Running || qs.State == svc.StartPending) {
		_, _ = s.Control(svc.Stop)
	}
	if err := s.Delete(); err != nil {
		return fmt.Errorf("delete service %s: %w", ServiceName, err)
	}
	return nil
}

// serviceExists devuelve true si el servicio GoAgent está registrado en el SCM.
func serviceExists(m *mgr.Mgr) (bool, error) {
	s, err := openQueryService(m, ServiceName)
	if err != nil {
		if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
			return false, nil
		}
		return false, fmt.Errorf("open service %s: %w", ServiceName, err)
	}
	s.Close()
	return true, nil
}

// Query returns the current service status from the SCM. Uses minimal SCM
// access so it works from a non-elevated process: a regular user can read the
// status but cannot start/stop/install the service.
func Query() (Status, error) {
	m, err := openQueryManager()
	if err != nil {
		return Status{}, fmt.Errorf("connect to SCM: %w", err)
	}
	defer m.Disconnect()

	s, err := openQueryService(m, ServiceName)
	if err != nil {
		return Status{}, fmt.Errorf("open service %s: %w", ServiceName, err)
	}
	defer s.Close()

	qs, err := s.Query()
	if err != nil {
		return Status{}, fmt.Errorf("query service %s: %w", ServiceName, err)
	}
	state := serviceStateString(qs.State)
	return Status{
		Running: qs.State == svc.Running,
		State:   state,
		PID:     qs.ProcessId,
	}, nil
}

// Start asks the SCM to start the service.
func Start() error {
	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("connect to SCM: %w", err)
	}
	defer m.Disconnect()

	s, err := m.OpenService(ServiceName)
	if err != nil {
		return fmt.Errorf("open service %s: %w", ServiceName, err)
	}
	defer s.Close()

	if err := s.Start(); err != nil {
		return fmt.Errorf("start service %s: %w", ServiceName, err)
	}
	return nil
}

// Stop asks the SCM to stop the service and waits until it is stopped.
func Stop() error {
	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("connect to SCM: %w", err)
	}
	defer m.Disconnect()

	s, err := m.OpenService(ServiceName)
	if err != nil {
		return fmt.Errorf("open service %s: %w", ServiceName, err)
	}
	defer s.Close()

	_, err = s.Control(svc.Stop)
	if err != nil {
		return fmt.Errorf("stop service %s: %w", ServiceName, err)
	}
	return waitForState(s, svc.Stopped, 30*time.Second)
}

// Restart stops (if running) and starts the service.
func Restart() error {
	qs, err := currentQuery()
	if err != nil {
		return err
	}
	if qs.State == svc.Running || qs.State == svc.StartPending {
		if err := Stop(); err != nil {
			return err
		}
	}
	return Start()
}

func currentQuery() (*svc.Status, error) {
	m, err := mgr.Connect()
	if err != nil {
		return nil, fmt.Errorf("connect to SCM: %w", err)
	}
	defer m.Disconnect()

	s, err := m.OpenService(ServiceName)
	if err != nil {
		return nil, fmt.Errorf("open service %s: %w", ServiceName, err)
	}
	defer s.Close()

	qs, err := s.Query()
	if err != nil {
		return nil, fmt.Errorf("query service %s: %w", ServiceName, err)
	}
	return &qs, nil
}

// waitForState polls the service state until it equals want or the timeout
// elapses. It mirrors svc's own polling loop without pulling in `svc`'s
// run-time machinery.
func waitForState(s *mgr.Service, want svc.State, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		qs, err := s.Query()
		if err != nil {
			return fmt.Errorf("query service %s: %w", ServiceName, err)
		}
		if qs.State == want {
			return nil
		}
		if qs.State == svc.StopPending || qs.State == svc.StartPending {
			// Wait a little less than the declared wait hint.
			hint := time.Duration(qs.WaitHint) * time.Millisecond
			if hint <= 0 {
				hint = 2 * time.Second
			}
			time.Sleep(hint / 2)
		} else {
			time.Sleep(500 * time.Millisecond)
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("service %s did not reach state %s within %s", ServiceName, serviceStateString(want), timeout)
		}
	}
}

func serviceStateString(st svc.State) string {
	switch st {
	case svc.Stopped:
		return "stopped"
	case svc.StartPending:
		return "start_pending"
	case svc.StopPending:
		return "stop_pending"
	case svc.Running:
		return "running"
	case svc.ContinuePending:
		return "continue_pending"
	case svc.PausePending:
		return "pause_pending"
	case svc.Paused:
		return "paused"
	default:
		return fmt.Sprintf("unknown(%d)", uint32(st))
	}
}

//go:build windows

// Package svcctl drives the QuintaTimer uploader Windows Service through the
// Service Control Manager. The Desktop uses these API-level calls (never the
// Named Pipe) to start/stop/restart/query the service, per the Fase 1 decision.
package svcctl

import (
	"fmt"
	"time"

	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

// ServiceName is the Windows Service name registered by cmd/agent.
const ServiceName = "GoAgent"

// Status is a snapshot of the service control state.
type Status struct {
	Running bool   `json:"running"`
	State   string `json:"state"`
	PID     uint32 `json:"pid"`
	Err     string `json:"error,omitempty"`
}

// Query returns the current service status from the SCM.
func Query() (Status, error) {
	m, err := mgr.Connect()
	if err != nil {
		return Status{}, fmt.Errorf("connect to SCM: %w", err)
	}
	defer m.Disconnect()

	s, err := m.OpenService(ServiceName)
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

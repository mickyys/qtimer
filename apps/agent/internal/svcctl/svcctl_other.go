//go:build !windows

package svcctl

import "errors"

// Stub for non-Windows platforms: service control is a Windows SCM concern.
// Desktop code running on macOS/Linux gets a consistent API that always errors.

const ServiceName = "GoAgent"

type Status struct {
	Running bool   `json:"running"`
	State   string `json:"state"`
	PID     uint32 `json:"pid"`
	Err     string `json:"error,omitempty"`
}

func Query() (Status, error) {
	return Status{}, errors.New("service control is only supported on Windows")
}

func IsInstalled() (bool, error) {
	return false, errors.New("service control is only supported on Windows")
}

func Install(agentPath string) error {
	return errors.New("service control is only supported on Windows")
}

func Uninstall() error {
	return errors.New("service control is only supported on Windows")
}

func Start() error {
	return errors.New("service control is only supported on Windows")
}

func Stop() error {
	return errors.New("service control is only supported on Windows")
}

func Restart() error {
	return errors.New("service control is only supported on Windows")
}

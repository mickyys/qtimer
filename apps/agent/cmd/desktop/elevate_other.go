//go:build !windows

package main

import "errors"

// Stub para macOS/Linux: el control del servicio es exclusivo de Windows.

func isElevated() bool {
	return false
}

func runElevated(agentPath, args string) error {
	return errors.New("elevación de permisos solo está disponible en Windows")
}

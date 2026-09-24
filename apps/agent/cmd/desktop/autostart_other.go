//go:build !windows

package main

// applyAutostart no aplica fuera de Windows. ensureAutostart se mantiene
// para no romper llamadas previas en builds no Windows.
func applyAutostart(enabled bool) {}

// ensureAutostart no aplica fuera de Windows.
func ensureAutostart() {}

//go:build !windows

package main

// ensureSingleInstance no aplica fuera de Windows (no hay bandeja única).
func ensureSingleInstance() bool { return false }

// watchShowRequest no aplica fuera de Windows.
func watchShowRequest() {}

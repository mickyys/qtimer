//go:build windows

package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

// Elevación por UAC: las operaciones de control del servicio (start/stop/
// restart/install) necesitan administrador. Cuando el Desktop se ejecuta sin
// elevación, se relanza agent.exe con el verbo "runas" para que Windows muestre
// el prompt de UAC y el SCM acepte la operación, en lugar de fallar con acceso
// denegado.

const (
	seeMaskNoCloseProcess = 0x00000040
	swHide                = 0
	infiniteWait          = 0xFFFFFFFF
)

type shellExecuteInfo struct {
	CbSize       uint32
	FMask        uint32
	HWnd         uintptr
	LpVerb       *uint16
	LpFile       *uint16
	LpParameters *uint16
	LpDirectory  *uint16
	NShow        int32
	HInstApp     uintptr
	LpIDList     uintptr
	LpClass      *uint16
	HKeyClass    uintptr
	DwHotKey     uint32
	HIcon        uintptr
	HProcess     uintptr
}

var (
	modShell32              = syscall.NewLazyDLL("shell32.dll")
	procIsUserAnAdmin       = modShell32.NewProc("IsUserAnAdmin")
	procShellExecuteExW     = modShell32.NewProc("ShellExecuteExW")
	modKernel32             = syscall.NewLazyDLL("kernel32.dll")
	procWaitForSingleObject = modKernel32.NewProc("WaitForSingleObject")
	procGetExitCodeProcess  = modKernel32.NewProc("GetExitCodeProcess")
)

// isElevated reports whether the current process has administrative rights.
func isElevated() bool {
	r, _, _ := procIsUserAnAdmin.Call()
	return r != 0
}

// runElevated relaunches agentPath elevated (UAC prompt) with the given
// arguments (e.g. "start", "stop", "restart", "setup") and waits for the
// operation to finish. It returns an error if Windows cannot start the process
// or if agent.exe exits non-zero.
func runElevated(agentPath, args string) error {
	verb, _ := syscall.UTF16PtrFromString("runas")
	file, _ := syscall.UTF16PtrFromString(agentPath)
	params, _ := syscall.UTF16PtrFromString(args)

	info := &shellExecuteInfo{
		CbSize:       uint32(unsafe.Sizeof(shellExecuteInfo{})),
		FMask:        seeMaskNoCloseProcess,
		LpVerb:       verb,
		LpFile:       file,
		LpParameters: params,
		NShow:        swHide,
	}

	r, _, callErr := procShellExecuteExW.Call(uintptr(unsafe.Pointer(info)))
	if r == 0 {
		return fmt.Errorf("no se pudo elevar permisos para %s: %v", agentPath, callErr)
	}

	h := info.HProcess
	if h == 0 {
		return fmt.Errorf("el proceso elevado de %s no devolvió un handle", agentPath)
	}
	procWaitForSingleObject.Call(h, infiniteWait)

	var exitCode uint32
	procGetExitCodeProcess.Call(h, uintptr(unsafe.Pointer(&exitCode)))
	syscall.CloseHandle(syscall.Handle(h))

	if exitCode != 0 {
		return fmt.Errorf("el agente elevado terminó con error (código %d)", exitCode)
	}
	return nil
}

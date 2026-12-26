//go:build windows && !amd64

package vst3

import (
	"syscall"
	"unsafe"
)

// nativeCall calls fn with args. Only Windows on x64 lives through a plugin's crash: see crashcall_windows_amd64.go.
func nativeCall(fn uintptr, args ...uintptr) (r1, r2 uintptr) {
	r1, r2, _ = syscall.SyscallN(fn, args...)
	return r1, r2
}

// noteUIThread has nothing to note here: see crashcall_windows_amd64.go.
func noteUIThread() {}

// anyDead reports whether any module has crashed: none can crash here, as a plugin's crash ends the program.
func anyDead() bool { return false }

// No window procedure is guarded here, as a plugin's crash ends the program: see procguard_windows_amd64.go.
func startGuards() {}
func stopGuards()  {}
func guardTick()   {}

// unguarded is the procedure proc: none is a guard here.
func unguarded(proc uintptr) uintptr { return proc }

// dispatch dispatches m.
func dispatch(m *msg) { _, _, _ = dispatchMessage.Call(uintptr(unsafe.Pointer(m))) }

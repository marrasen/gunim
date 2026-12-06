//go:build !windows

package single

import "syscall"

// alive reports whether a process numbered pid is running.
func alive(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil || err == syscall.EPERM
}

// started returns when the process numbered pid started, or zero, as
// here, where it is not known.
func started(int) int64 { return 0 }

// letToFront lets the process numbered pid bring its windows to the
// front: only Windows asks for that.
func letToFront(int) {}

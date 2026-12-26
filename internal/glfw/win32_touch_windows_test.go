package glfw

import (
	"runtime"
	"testing"
	"unsafe"
)

// Windows' pointer messages say what a finger did; a cancelled one, or one whose capture went, calls the touch off.
func TestAPointerMessageSaysWhatTheFingerDid(t *testing.T) {
	for _, c := range []struct {
		msg, flags uint32
		want       TouchPhase
	}{
		{_WM_POINTERDOWN, 0, TouchDown},
		{_WM_POINTERUPDATE, 0, TouchMove},
		{_WM_POINTERUP, 0, TouchUp},
		{_WM_POINTERUP, pointerFlagCanceled, TouchCancel},
		{_WM_POINTERCAPTURECHANGED, 0, TouchCancel},
	} {
		if got := touchPhaseOf(c.msg, c.flags); got != c.want {
			t.Errorf("message %#x with flags %#x is %v, want %v", c.msg, c.flags, got, c.want)
		}
	}
}

// Windows writes a whole POINTER_INFO, 96 bytes on a 64-bit Windows, into the struct gunim hands it.
func TestPointerInfoIsAsLargeAsWindows(t *testing.T) {
	if runtime.GOARCH == "386" {
		t.Skip("32-bit Windows lays it out smaller")
	}
	if n := unsafe.Sizeof(pointerInfo{}); n != 96 {
		t.Fatalf("pointerInfo is %d bytes, want 96", n)
	}
}

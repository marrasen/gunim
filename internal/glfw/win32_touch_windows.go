// SPDX-License-Identifier: Apache-2.0

package glfw

import "unsafe"

// A touch screen's fingers, as Windows' pointer messages say, in a window
// that takes touch. A window that doesn't leaves them to Windows, which
// makes a mouse of the first.

const (
	_WM_POINTERUPDATE         = 0x0245
	_WM_POINTERDOWN           = 0x0246
	_WM_POINTERUP             = 0x0247
	_WM_POINTERCAPTURECHANGED = 0x024c
	_PT_TOUCH                 = 2

	pointerFlagCanceled = 0x00008000
)

var procGetPointerInfo = user32.NewProc("GetPointerInfo")

// pointerInfo is POINTER_INFO.
type pointerInfo struct {
	pointerType      uint32
	pointerID        uint32
	frameID          uint32
	pointerFlags     uint32
	sourceDevice     uintptr
	hwndTarget       uintptr
	pixel            _POINT
	himetric         _POINT
	pixelRaw         _POINT
	himetricRaw      _POINT
	time             uint32
	historyCount     uint32
	inputData        int32
	keyStates        uint32
	performanceCount uint64
	buttonChangeType int32
}

// touchPhaseOf is what a pointer message says a finger did.
func touchPhaseOf(msg uint32, flags uint32) TouchPhase {
	switch {
	case msg == _WM_POINTERCAPTURECHANGED || flags&pointerFlagCanceled != 0:
		return TouchCancel
	case msg == _WM_POINTERDOWN:
		return TouchDown
	case msg == _WM_POINTERUP:
		return TouchUp
	}
	return TouchMove
}

// pointerMessage takes a pointer message for a finger on a touch screen
// to the touch callback, and reports whether it did: one it didn't goes
// on to Windows.
func (w *Window) pointerMessage(msg uint32, wParam _WPARAM) bool {
	if !w.takesTouch || w.callbacks.touch == nil || procGetPointerInfo.Find() != nil {
		return false
	}
	id := uint32(_LOWORD(uint32(wParam)))
	var kind uint32
	if ok, _, _ := procGetPointerType.Call(uintptr(id), uintptr(unsafe.Pointer(&kind))); ok == 0 || kind != _PT_TOUCH {
		return false
	}
	if msg == _WM_POINTERCAPTURECHANGED {
		return w.inputTouch(int(id), TouchCancel, 0, 0)
	}
	var info pointerInfo
	if ok, _, _ := procGetPointerInfo.Call(uintptr(id), uintptr(unsafe.Pointer(&info))); ok == 0 {
		return false
	}
	p := info.pixel
	if err := _ScreenToClient(w.platform.handle, &p); err != nil {
		return false
	}
	return w.inputTouch(int(id), touchPhaseOf(msg, info.pointerFlags), float64(p.x), float64(p.y))
}

// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The gunim Authors

//go:build freebsd || linux || netbsd

// gunim change: this file is gunim's. It lets a window belong to another, in front of it and under what covers it.

package glfw

import (
	"fmt"
	"unsafe"
)

// _XA_WM_TRANSIENT_FOR is the atom ICCCM names a window's owner by.
const _XA_WM_TRANSIENT_FOR = _Atom(68)

// SetOwner makes the window a transient window of owner's, which the window manager keeps in front of owner. It is
// a gunim addition.
//
// A popup is handed to the window manager first, where one runs: left out of its hands, it stays above every window.
func (w *Window) SetOwner(owner *Window) error {
	if !_glfw.initialized {
		return NotInitialized
	}
	if w.platform.overrideRedirect && w.monitor == nil && _glfw.platformWindow.NET_WM_STATE != 0 {
		if err := w.manage(); err != nil {
			return err
		}
	}
	xChangePropertyGeneric(_glfw.platformWindow.display, w.platform.handle, _XA_WM_TRANSIENT_FOR, _XA_WINDOW,
		_PropModeReplace, []_Culong{_Culong(owner.platform.handle)})
	xFlush(_glfw.platformWindow.display)
	return nil
}

// manage has the window manager stack a popup, one not shown yet, among the other windows. The popup asks for what it had
// without one: no frame, no place in the taskbar, and never the keyboard.
func (w *Window) manage() error {
	display, xw := _glfw.platformWindow.display, w.platform.handle

	hintsPtr := xAllocWMHints()
	if hintsPtr == 0 {
		return fmt.Errorf("glfw: x11: failed to allocate WM hints: %w", OutOfMemory)
	}
	hints := (*_XWMHints)(unsafe.Pointer(hintsPtr))
	hints.Flags = _StateHint | _InputHint
	hints.InitialState = _NormalState
	hints.Input = 0
	xSetWMHints(display, xw, hints)
	xFree(hintsPtr)

	if _glfw.platformWindow.NET_WM_WINDOW_TYPE != 0 {
		// A popup menu's type would keep it above every window here too. KWin hides a utility window while another
		// program is active, so there it is a dialog; elsewhere a dialog may get an opening animation of the desktop's.
		kind := "_NET_WM_WINDOW_TYPE_UTILITY"
		if windowManagerNameX11() == "KWin" {
			kind = "_NET_WM_WINDOW_TYPE_DIALOG"
		}
		xChangePropertyGeneric(display, xw, _glfw.platformWindow.NET_WM_WINDOW_TYPE, _XA_ATOM, _PropModeReplace,
			[]_Atom{xInternAtom(display, kind, false)})
	}
	// i3 gives the keyboard to a window clicked, input hint or not, unless the window says it takes it itself. The
	// message that asks it to is left unanswered.
	protocols := []_Atom{
		_glfw.platformWindow.WM_DELETE_WINDOW,
		_glfw.platformWindow.NET_WM_PING,
		xInternAtom(display, "WM_TAKE_FOCUS", false),
	}
	xSetWMProtocols(display, xw, &protocols[0], int32(len(protocols)))

	var attributes _XSetWindowAttributes
	attributes.OverrideRedirect = 0
	xChangeWindowAttributes(display, xw, _CWOverrideRedirect, &attributes)
	w.platform.overrideRedirect, w.platform.managed = false, true
	w.floating = false
	updateWindowHints(w)
	return nil
}

// skipTaskbar asks for no place in the taskbar and the pager for a popup about to show. A window manager forgets it as
// the popup hides.
func (w *Window) skipTaskbar() {
	display := _glfw.platformWindow.display
	xChangePropertyGeneric(display, w.platform.handle, _glfw.platformWindow.NET_WM_STATE, _XA_ATOM, _PropModeReplace, []_Atom{
		xInternAtom(display, "_NET_WM_STATE_SKIP_TASKBAR", false),
		xInternAtom(display, "_NET_WM_STATE_SKIP_PAGER", false),
	})
}

// SetShadowMargin tells the window manager how much of the window's edges is only shadow, in pixels: it keeps the rest on
// the screen, and lets the shadow go past. It is a gunim addition, on X11 alone.
func (w *Window) SetShadowMargin(left, top, right, bottom int) error {
	if !_glfw.initialized {
		return NotInitialized
	}
	display := _glfw.platformWindow.display
	xChangePropertyGeneric(display, w.platform.handle, xInternAtom(display, "_GTK_FRAME_EXTENTS", false), _XA_CARDINAL,
		_PropModeReplace, []_Culong{_Culong(left), _Culong(right), _Culong(top), _Culong(bottom)})
	xFlush(display)
	return nil
}

// windowManagerNameX11 is the name the running window manager gives itself, or "" for none.
func windowManagerNameX11() string {
	var check uintptr
	n := getWindowPropertyX11(_glfw.platformWindow.root, _glfw.platformWindow.NET_SUPPORTING_WM_CHECK, _XA_WINDOW, &check)
	if check == 0 {
		return ""
	}
	defer xFree(check)
	if n == 0 {
		return ""
	}
	// The window it names is another program's, and may be gone
	grabErrorHandlerX11()
	defer releaseErrorHandlerX11()
	var name uintptr
	n = getWindowPropertyX11(*(*_XID)(unsafe.Pointer(check)), _glfw.platformWindow.NET_WM_NAME,
		_glfw.platformWindow.UTF8_STRING, &name)
	if name == 0 {
		return ""
	}
	defer xFree(name)
	return string(unsafe.Slice((*byte)(unsafe.Pointer(name)), int(n)))
}

// Owner returns the X window the window is a transient of, or 0 for none. It is a gunim addition.
func (w *Window) Owner() (uintptr, error) {
	if !_glfw.initialized {
		return 0, NotInitialized
	}
	var data uintptr
	n := getWindowPropertyX11(w.platform.handle, _XA_WM_TRANSIENT_FOR, _XA_WINDOW, &data)
	if data == 0 {
		return 0, nil
	}
	defer xFree(data)
	if n == 0 {
		return 0, nil
	}
	return uintptr(*(*_Culong)(unsafe.Pointer(data))), nil
}

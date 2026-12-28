// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The gunim Authors

// gunim change: this file is gunim's. It lets a popup belong to one window, staying just above it rather than above
// every window.

package glfw

import (
	"errors"

	"golang.org/x/sys/windows"
)

// SetOwner keeps the window just above owner, below any window in front of owner, in place of above every window. It
// is a gunim addition. See raiseToOwner for where it goes among owner's other windows.
func (w *Window) SetOwner(owner *Window) error {
	if !_glfw.initialized {
		return NotInitialized
	}
	_SetWindowLongPtrW(w.platform.handle, _GWLP_HWNDPARENT, uintptr(owner.platform.handle))
	if _GetWindow(w.platform.handle, _GW_OWNER) != owner.platform.handle {
		return errors.New("glfw: SetOwner: the window's owner did not change")
	}
	w.platform.owner = owner.platform.handle
	w.floating = false
	if err := _SetWindowPos(w.platform.handle, _HWND_NOTOPMOST, 0, 0, 0, 0,
		_SWP_NOACTIVATE|_SWP_NOMOVE|_SWP_NOSIZE|_SWP_NOOWNERZORDER); err != nil {
		return err
	}
	return w.raiseToOwner()
}

// showAtOwner shows the window just above its owner, and leaves the owner where it stands. ShowWindow would put the
// window on top of every other, and bring the owner up with it, from behind the windows in front of it.
func (w *Window) showAtOwner() error {
	if err := w.raiseToOwner(); err != nil {
		return err
	}
	return _SetWindowPos(w.platform.handle, 0, 0, 0, 0, 0,
		_SWP_SHOWWINDOW|_SWP_NOACTIVATE|_SWP_NOMOVE|_SWP_NOSIZE|_SWP_NOZORDER|_SWP_NOOWNERZORDER)
}

// raiseToOwner puts the window just above its owner, below the window in front of the owner. One that takes the
// pointer goes above the owner's other windows too, such as its tool windows, which would hide it: a picture, such as
// a glow round the owner, stays under them.
func (w *Window) raiseToOwner() error {
	at := w.platform.owner
	if !w.mousePassthrough {
		at = w.frontOfOwner()
	}
	after := _GetWindow(at, _GW_HWNDPREV)
	if after == w.platform.handle {
		return nil
	}
	if after != 0 {
		ex, err := _GetWindowLongW(after, _GWL_EXSTYLE)
		if err != nil {
			return err
		}
		// Going under a topmost window would make this one topmost
		if uint32(ex)&_WS_EX_TOPMOST != 0 {
			after = _HWND_TOP
		}
	}
	return _SetWindowPos(w.platform.handle, after, 0, 0, 0, 0, _SWP_NOACTIVATE|_SWP_NOMOVE|_SWP_NOSIZE|_SWP_NOOWNERZORDER)
}

// frontOfOwner returns the front one of the windows that belong to w's owner, or to one of those, or the owner itself
// where none but w shows. It passes over topmost ones, such as a menu.
func (w *Window) frontOfOwner() windows.HWND {
	front := w.platform.owner
	h := front
	for range stackWalk {
		if h = _GetWindow(h, _GW_HWNDPREV); h == 0 {
			break
		}
		if h == w.platform.handle || !_IsWindowVisible(h) || !belongsTo(h, w.platform.owner) {
			continue
		}
		if ex, err := _GetWindowLongW(h, _GWL_EXSTYLE); err == nil && uint32(ex)&_WS_EX_TOPMOST == 0 {
			front = h
		}
	}
	return front
}

// belongsTo reports whether owner owns h, or owns a window that does, and so on.
func belongsTo(h, owner windows.HWND) bool {
	for range stackWalk {
		if h = _GetWindow(h, _GW_OWNER); h == 0 || h == owner {
			break
		}
	}
	return h == owner
}

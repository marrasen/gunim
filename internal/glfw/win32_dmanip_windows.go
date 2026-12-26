// SPDX-License-Identifier: Apache-2.0

package glfw

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// This file is a gunim change: a Precision Touchpad's swipes and pinches
// through DirectManipulation, as Edge, Chrome and Firefox take them.
//
// Without it, Windows turns a swipe into wheel turns, up and down or
// sideways, and keeps each swipe to the axis it began on until the
// fingers lift: a diagonal swipe scrolls one way only. Through
// DirectManipulation the window hears the swipe whole, on both axes at
// once, with Windows' own coasting after the fingers lift and the
// user's touchpad settings, and a pinch as a pinch.
//
// Each window has a viewport that stands for no real content. A
// touchpad's contact is handed to it as Windows asks, in
// DM_POINTERHITTEST, and as the fingers move DirectManipulation moves
// the viewport's content: the window hears how far it moved since the
// last update, as a pan or as a pinch. When the gesture ends the content
// goes back to where it started, for the next one. DirectManipulation
// moves the content only when asked to update, so while a gesture runs
// the event loop wakes every dmTick to ask.
//
// The mouse's wheel, and a touch screen, are left as they were. So is a
// touchpad where DirectManipulation can't start, or with
// GUNIM_NO_DIRECTMANIPULATION=1 set: its swipes come as wheel turns.
// Only amd64 has it: ZoomToRect takes floats, which Go's calls into
// Windows pass in the floating point registers there alone.

var (
	procCoCreateInstance        = ole32.NewProc("CoCreateInstance")
	procGetPointerType          = user32.NewProc("GetPointerType")
	procCreateWaitableTimerExW  = kernel32.NewProc("CreateWaitableTimerExW")
	procSetWaitableTimer        = kernel32.NewProc("SetWaitableTimer")
	procMsgWaitForMultipleObjEx = user32.NewProc("MsgWaitForMultipleObjectsEx")
)

const (
	_DM_POINTERHITTEST = 0x0250
	_PT_TOUCHPAD       = 5

	dmStatusRunning = 3
	dmStatusInertia = 4
	dmStatusReady   = 5

	// dmConfiguration is what the viewport follows: a swipe on both
	// axes, with coasting, and a pinch. It has no rails: a swipe that
	// starts along an axis may turn off it, as on a plane that scrolls
	// both ways it must.
	dmConfiguration = 0x1 | // INTERACTION
		0x2 | 0x4 | // TRANSLATION_X, TRANSLATION_Y
		0x10 | // SCALING
		0x20 // TRANSLATION_INERTIA
	dmManualUpdate = 0x2

	clsctxInprocServer      = 0x1
	timerHighResolution     = 0x2
	timerAllAccess          = 0x1F0003
	mwmoInputAvailable      = 0x4
	waitTimeout             = 0x102
	infinite                = 0xFFFFFFFF
	hundredNanosPerMilli    = 10000
	dmTick                  = 2 * time.Millisecond
	dmIdle                  = 500 * time.Millisecond
	dmViewportFallbackSize  = 1000
	dmScaleEpsilon          = 1e-5
	dmContentTransformCount = 6
)

var (
	clsidDirectManipulationManager = windows.GUID{Data1: 0x54e211b6, Data2: 0x3650, Data3: 0x4f75,
		Data4: [8]byte{0x83, 0x34, 0xfa, 0x35, 0x95, 0x98, 0xe1, 0xc5}}
	iidDirectManipulationManager = windows.GUID{Data1: 0xfbf5d3b4, Data2: 0x70c7, Data3: 0x4163,
		Data4: [8]byte{0x93, 0x22, 0x5a, 0x6f, 0x66, 0x0d, 0x6f, 0xbc}}
	iidDirectManipulationUpdateManager = windows.GUID{Data1: 0xb0ae62fd, Data2: 0xbe34, Data3: 0x46e7,
		Data4: [8]byte{0x9c, 0xaa, 0xd3, 0x61, 0xfa, 0xcb, 0xb9, 0xcc}}
	iidDirectManipulationViewport = windows.GUID{Data1: 0x28b85a3d, Data2: 0x60a0, Data3: 0x48bd,
		Data4: [8]byte{0x9b, 0xa1, 0x5c, 0xe8, 0xd9, 0xea, 0x3a, 0x6d}}
	iidDirectManipulationViewportEventHandler = windows.GUID{Data1: 0x952121da, Data2: 0xd69f, Data3: 0x45f9,
		Data4: [8]byte{0xb0, 0xf9, 0xf2, 0x39, 0x44, 0x32, 0x1a, 0x6d}}
)

// The methods used, by their place in each interface's table, after
// IUnknown's three: see directmanipulation.idl.
const (
	managerActivate         = 3
	managerDeactivate       = 4
	managerGetUpdateManager = 7
	managerCreateViewport   = 8

	updateManagerUpdate = 5

	viewportEnable                = 3
	viewportSetContact            = 5
	viewportGetStatus             = 8
	viewportSetViewportRect       = 12
	viewportZoomToRect            = 13
	viewportSetViewportOptions    = 19
	viewportActivateConfiguration = 22
	viewportAddEventHandler       = 25
	viewportRemoveEventHandler    = 26
	viewportStop                  = 29
	viewportAbandon               = 30

	contentGetContentTransform = 9
)

// comCall calls method i of COM object obj with args, and returns its
// HRESULT.
func comCall(obj uintptr, i int, args ...uintptr) int32 {
	vtbl := *(*uintptr)(unsafe.Pointer(obj))
	fn := *(*uintptr)(unsafe.Add(unsafe.Pointer(vtbl), i*int(unsafe.Sizeof(uintptr(0)))))
	hr, _, _ := syscall.SyscallN(fn, append([]uintptr{obj}, args...)...)
	return int32(hr)
}

// floatArg passes f where Windows takes a float, on amd64.
func floatArg(f float32) uintptr { return uintptr(math.Float32bits(f)) }

// dmGesture follows a gesture from the content's transforms, and says
// what each one is: how far a swipe moved, or how much a pinch spread.
// It knows nothing of COM, so it can be tested alone.
type dmGesture struct {
	// x, y and scale are the transform last taken in.
	x, y, scale float32
	// pinching says the gesture is a pinch: once its scale changed, it
	// stays one until it ends, though it moves too.
	pinching bool
	// coasting says the fingers have lifted and the swipe coasts on.
	coasting bool
}

// dmMove is what a transform taken in did.
type dmMove struct {
	// dx and dy are how far a swipe moved, or a pinch's fingers went
	// together.
	dx, dy float32
	// pinchStart says a pinch starts, before scale.
	pinchStart bool
	// scale is how much a pinch spread since the last, or 0 for none.
	scale float32
}

func newDMGesture() dmGesture { return dmGesture{scale: 1} }

// content takes in the content's transform, a 2D matrix as
// DirectManipulation gives it: scale in m[0] and m[3], offset in m[4]
// and m[5]. A pinch zooms about cx, cy, the pointer, which stands
// still on a touchpad: what the content moves past that zoom is the
// fingers going together.
func (g *dmGesture) content(m [dmContentTransformCount]float32, cx, cy float32) dmMove {
	scale, x, y := m[0], m[4], m[5]
	if scale <= 0 {
		return dmMove{}
	}
	var mv dmMove
	if !g.pinching && !nearOne(scale/g.scale) {
		g.pinching, mv.pinchStart = true, true
	}
	mv.dx, mv.dy = x-g.x, y-g.y
	if g.pinching {
		k := scale / g.scale
		mv.scale = k
		// The point under the pointer goes from cx, cy to there zoomed
		// by k; the rest of the move is the fingers'.
		mv.dx, mv.dy = x-cx+k*(cx-g.x), y-cy+k*(cy-g.y)
	}
	g.x, g.y, g.scale = x, y, scale
	return mv
}

// dmEnd is what a change of the viewport's status ends.
type dmEnd struct {
	// reset says the content has moved and goes back for the next
	// gesture.
	reset bool
	// pinch says a pinch ends.
	pinch bool
}

// status takes in a change of the viewport's status from previous to
// current.
func (g *dmGesture) status(current, previous int32) dmEnd {
	switch current {
	case dmStatusInertia:
		g.coasting = !g.pinching && previous == dmStatusRunning
	case dmStatusRunning:
		if previous == dmStatusInertia {
			// The fingers came down while it coasted: a gesture of its
			// own, from where the content stands.
			g.coasting = false
		}
	case dmStatusReady:
		end := dmEnd{reset: g.x != 0 || g.y != 0 || g.scale != 1, pinch: g.pinching}
		*g = newDMGesture()
		return end
	}
	return dmEnd{}
}

func nearOne(k float32) bool { return k > 1-dmScaleEpsilon && k < 1+dmScaleEpsilon }

// dmanip is a window's DirectManipulation: its manager, viewport and
// event handler, and the gesture going on.
type dmanip struct {
	window  *Window
	manager uintptr
	update  uintptr
	view    uintptr
	handler *dmHandler
	cookie  uint32
	gesture dmGesture
	// ticking says a gesture may be going on, and the event loop asks
	// for updates. heard is when the viewport last said anything.
	ticking bool
	heard   time.Time
	w, h    int32
	// status is the viewport's.
	status int32
	// fingers are the touchpad's, as its reports say; feel says reports
	// came, and pan a Windows pinch with the fingers, not by the
	// viewport. perMM is how far a swipe goes for the fingers'
	// millimetre.
	fingers fingers
	feel    bool
	perMM   fingersScale
	// spreading says a swipe's fingers spread, and pinch as it goes on.
	spreading bool
	// pad holds a frame of fingers as the window is handed it.
	pad []PadFinger
}

// dmHandler is an IDirectManipulationViewportEventHandler: a pointer to
// its method table first, as COM lays an object out.
type dmHandler struct {
	vtbl *dmHandlerVtbl
	refs int32
	dm   *dmanip
}

type dmHandlerVtbl struct {
	queryInterface          uintptr
	addRef                  uintptr
	release                 uintptr
	onViewportStatusChanged uintptr
	onViewportUpdated       uintptr
	onContentUpdated        uintptr
}

var (
	dmHandlerMethods     dmHandlerVtbl
	dmHandlerMethodsOnce sync.Once
	// dmTicking holds the windows with a gesture going on.
	dmTicking = map[*dmanip]bool{}
	dmTimer   windows.Handle
)

func dmHandlerTable() *dmHandlerVtbl {
	dmHandlerMethodsOnce.Do(func() {
		dmHandlerMethods = dmHandlerVtbl{
			queryInterface: syscall.NewCallback(func(this, riid, ppv uintptr) uintptr {
				id := (*windows.GUID)(unsafe.Pointer(riid))
				if *id != iidIUnknown && *id != iidDirectManipulationViewportEventHandler {
					*(*uintptr)(unsafe.Pointer(ppv)) = 0
					return eNoInterface
				}
				*(*uintptr)(unsafe.Pointer(ppv)) = this
				(*dmHandler)(unsafe.Pointer(this)).refs++
				return sOK
			}),
			addRef: syscall.NewCallback(func(this uintptr) uintptr {
				h := (*dmHandler)(unsafe.Pointer(this))
				h.refs++
				return uintptr(h.refs)
			}),
			release: syscall.NewCallback(func(this uintptr) uintptr {
				h := (*dmHandler)(unsafe.Pointer(this))
				h.refs--
				return uintptr(h.refs)
			}),
			onViewportStatusChanged: syscall.NewCallback(func(this, viewport, current, previous uintptr) uintptr {
				if d := (*dmHandler)(unsafe.Pointer(this)).dm; d != nil {
					d.statusChanged(int32(current), int32(previous))
				}
				return sOK
			}),
			onViewportUpdated: syscall.NewCallback(func(this, viewport uintptr) uintptr {
				return sOK
			}),
			onContentUpdated: syscall.NewCallback(func(this, viewport, content uintptr) uintptr {
				if d := (*dmHandler)(unsafe.Pointer(this)).dm; d != nil {
					d.contentUpdated(content)
				}
				return sOK
			}),
		}
	})
	return &dmHandlerMethods
}

// dmDebug is set by GUNIM_DEBUG_DIRECTMANIPULATION=1, which logs each
// step of a touchpad's gestures to standard error.
var dmDebug = os.Getenv("GUNIM_DEBUG_DIRECTMANIPULATION") == "1"

func dmLog(format string, args ...any) {
	if dmDebug {
		fmt.Fprintf(os.Stderr, "gunim directmanipulation: "+format+"\n", args...)
	}
}

// dmOff says DirectManipulation is turned off, or can't be used.
func dmOff() bool {
	return runtime.GOARCH != "amd64" || os.Getenv("GUNIM_NO_DIRECTMANIPULATION") != "" ||
		procGetPointerType.Find() != nil
}

// startDirectManipulation gives the window a viewport for a touchpad's
// gestures. Where one can't be made, the touchpad's swipes come as wheel
// turns, as without it.
func (w *Window) startDirectManipulation() {
	if dmOff() || initOLE() != nil {
		return
	}
	d := &dmanip{window: w, gesture: newDMGesture()}
	if !d.open() {
		d.close()
		return
	}
	w.platform.dm = d
}

// open makes the manager and the viewport, and reports whether they
// work.
func (d *dmanip) open() bool {
	hwnd := uintptr(d.window.platform.handle)
	ok := func(step string, hr int32) bool {
		if hr < 0 {
			dmLog("window %#x: %s failed: HRESULT %#x; the touchpad scrolls as a wheel", hwnd, step, uint32(hr))
			return false
		}
		return true
	}
	hr, _, _ := procCoCreateInstance.Call(uintptr(unsafe.Pointer(&clsidDirectManipulationManager)), 0,
		clsctxInprocServer, uintptr(unsafe.Pointer(&iidDirectManipulationManager)), uintptr(unsafe.Pointer(&d.manager)))
	if !ok("CoCreateInstance", int32(hr)) || d.manager == 0 {
		d.manager = 0
		return false
	}
	if !ok("GetUpdateManager", comCall(d.manager, managerGetUpdateManager,
		uintptr(unsafe.Pointer(&iidDirectManipulationUpdateManager)), uintptr(unsafe.Pointer(&d.update)))) {
		return false
	}
	if !ok("CreateViewport", comCall(d.manager, managerCreateViewport, 0, hwnd,
		uintptr(unsafe.Pointer(&iidDirectManipulationViewport)), uintptr(unsafe.Pointer(&d.view)))) {
		return false
	}
	if !ok("ActivateConfiguration", comCall(d.view, viewportActivateConfiguration, dmConfiguration)) ||
		!ok("SetViewportOptions", comCall(d.view, viewportSetViewportOptions, dmManualUpdate)) {
		return false
	}
	registerTouchpads()
	d.w, d.h = dmViewportFallbackSize, dmViewportFallbackSize
	if r, err := _GetClientRect(d.window.platform.handle); err == nil && r.right > 0 && r.bottom > 0 {
		d.w, d.h = r.right, r.bottom
	}
	if !ok("SetViewportRect", d.setRect()) {
		return false
	}
	d.handler = &dmHandler{vtbl: dmHandlerTable(), refs: 1, dm: d}
	if !ok("AddEventHandler", comCall(d.view, viewportAddEventHandler, hwnd, uintptr(unsafe.Pointer(d.handler)),
		uintptr(unsafe.Pointer(&d.cookie)))) {
		d.handler = nil
		return false
	}
	if !ok("Activate", comCall(d.manager, managerActivate, hwnd)) || !ok("Enable", comCall(d.view, viewportEnable)) {
		return false
	}
	dmLog("window %#x: started, %dx%d", hwnd, d.w, d.h)
	return true
}

// setRect makes the viewport as large as the window, and returns its
// HRESULT.
func (d *dmanip) setRect() int32 {
	r := _RECT{right: d.w, bottom: d.h}
	return comCall(d.view, viewportSetViewportRect, uintptr(unsafe.Pointer(&r)))
}

// resize follows the window to w by h pixels.
func (d *dmanip) resize(w, h int) {
	if w <= 0 || h <= 0 || (int32(w) == d.w && int32(h) == d.h) {
		return
	}
	d.w, d.h = int32(w), int32(h)
	comCall(d.view, viewportStop)
	if hr := d.setRect(); hr < 0 {
		dmLog("SetViewportRect(%dx%d) failed: HRESULT %#x", w, h, uint32(hr))
	}
}

// hitTest hands a touchpad's contact to the viewport, as Windows asks
// before the first move of the fingers, and reports whether it did.
func (d *dmanip) hitTest(wParam _WPARAM) bool {
	id := uint32(_LOWORD(uint32(wParam)))
	var kind uint32
	if ok, _, _ := procGetPointerType.Call(uintptr(id), uintptr(unsafe.Pointer(&kind))); ok == 0 || kind != _PT_TOUCHPAD {
		dmLog("hit test: pointer %d of type %d, not a touchpad", id, kind)
		return false
	}
	if hr := comCall(d.view, viewportSetContact, uintptr(id)); hr < 0 {
		dmLog("hit test: SetContact(%d) failed: HRESULT %#x", id, uint32(hr))
		return false
	}
	dmLog("hit test: touchpad contact %d", id)
	d.tick(true)
	return true
}

// tick starts or stops asking for updates.
func (d *dmanip) tick(on bool) {
	d.heard = time.Now()
	if on == d.ticking {
		return
	}
	d.ticking = on
	if on {
		dmTicking[d] = true
	} else {
		delete(dmTicking, d)
	}
}

func (d *dmanip) statusChanged(current, previous int32) {
	d.heard = time.Now()
	d.status = current
	dmLog("status %d -> %d", previous, current)
	switch current {
	case dmStatusRunning, dmStatusInertia:
		d.tick(true)
	}
	if previous == dmStatusRunning && current != dmStatusRunning {
		// The fingers lifted: a swipe says how far it goes for theirs.
		d.perMM.end(!d.gesture.pinching && !d.spreading)
		dmLog("a millimetre of the fingers is %.2f px", d.perMM.px(1))
	}
	end := d.gesture.status(current, previous)
	if end.pinch || (d.spreading && current != dmStatusRunning) {
		d.window.inputPinch(1, 0, 0, PinchEnd)
		d.spreading = false
	}
	if end.reset {
		comCall(d.view, viewportZoomToRect, floatArg(0), floatArg(0), floatArg(float32(d.w)), floatArg(float32(d.h)), 0)
	}
	if current == dmStatusReady {
		d.tick(false)
	}
}

func (d *dmanip) contentUpdated(content uintptr) {
	d.heard = time.Now()
	var m [dmContentTransformCount]float32
	if comCall(content, contentGetContentTransform, uintptr(unsafe.Pointer(&m[0])), dmContentTransformCount) < 0 {
		return
	}
	var cx, cy float32
	if p, err := _GetCursorPos(); err == nil && _ScreenToClient(d.window.platform.handle, &p) == nil {
		cx, cy = float32(p.x), float32(p.y)
	}
	mv := d.gesture.content(m, cx, cy)
	dmLog("content %v: %+v, coasting %v", m, mv, d.gesture.coasting)
	if mv.scale != 0 && d.feel {
		// The fingers pan a pinch, as they say.
		mv.dx, mv.dy = 0, 0
	}
	switch {
	case mv.pinchStart && d.spreading:
		d.window.inputPinch(float64(mv.scale), float64(mv.dx), float64(mv.dy), PinchMove)
	case mv.pinchStart:
		d.window.inputPinch(1, 0, 0, PinchStart)
		d.window.inputPinch(float64(mv.scale), float64(mv.dx), float64(mv.dy), PinchMove)
	case mv.scale != 0:
		d.window.inputPinch(float64(mv.scale), float64(mv.dx), float64(mv.dy), PinchMove)
	case (mv.dx != 0 || mv.dy != 0) && d.spreading:
		// A swipe that spread pans its pinch.
		d.window.inputPinch(1, float64(mv.dx), float64(mv.dy), PinchMove)
	case mv.dx != 0 || mv.dy != 0:
		if !d.gesture.coasting {
			d.perMM.swipe(mv.dx, mv.dy)
		}
		d.window.inputPan(float64(mv.dx), float64(mv.dy), d.gesture.coasting)
	}
}

// fingersFrame takes in where the touchpad's fingers are: what Windows
// leaves out of two fingers' gesture, they add. A pinch pans as they go
// together, and a swipe pinches as they spread.
func (d *dmanip) fingersFrame(on []finger) {
	d.feel = true
	mv, same := d.fingers.frame(on)
	dmLog("fingers %v: %+v, the same two %v, status %d", on, mv, same, d.status)
	if !same || d.status != dmStatusRunning {
		return
	}
	switch {
	case d.gesture.pinching:
		if mv.dx != 0 || mv.dy != 0 {
			d.window.inputPinch(1, float64(d.perMM.px(mv.dx)), float64(d.perMM.px(mv.dy)), PinchMove)
		}
	case d.spreading:
		if mv.scale != 1 {
			d.window.inputPinch(float64(mv.scale), 0, 0, PinchMove)
		}
	default:
		d.perMM.fingers(mv.dx, mv.dy)
		if pinchesFrom(mv.spread) {
			dmLog("the swipe's fingers spread by %.2f: it pinches too", mv.spread)
			d.spreading = true
			d.window.inputPinch(1, 0, 0, PinchStart)
			d.window.inputPinch(float64(mv.spread), 0, 0, PinchMove)
		}
	}
}

// close lets go of the viewport and the manager, as the window closes.
func (d *dmanip) close() {
	d.tick(false)
	if d.view != 0 {
		if d.handler != nil {
			comCall(d.view, viewportRemoveEventHandler, uintptr(d.cookie))
			d.handler.dm = nil
		}
		comCall(d.view, viewportAbandon)
		comRelease(d.view)
		d.view = 0
	}
	if d.manager != 0 {
		comCall(d.manager, managerDeactivate, uintptr(d.window.platform.handle))
	}
	if d.update != 0 {
		comRelease(d.update)
		d.update = 0
	}
	if d.manager != 0 {
		comRelease(d.manager)
		d.manager = 0
	}
}

// stopDirectManipulation takes the window's viewport away, as it closes.
func (w *Window) stopDirectManipulation() {
	if d := w.platform.dm; d != nil {
		d.close()
		w.platform.dm = nil
	}
}

// dmWait waits for a message, or for dmTick to pass while a gesture is
// going on, and reports whether it waited. With no gesture it waits
// not: the event loop waits for a message as it would anyway.
func dmWait() bool {
	if len(dmTicking) == 0 {
		return false
	}
	if dmTimer == 0 {
		h, _, _ := procCreateWaitableTimerExW.Call(0, 0, timerHighResolution, timerAllAccess)
		if h == 0 {
			// Before Windows 10 1803 a timer has no high resolution.
			h, _, _ = procCreateWaitableTimerExW.Call(0, 0, 0, timerAllAccess)
		}
		if h == 0 {
			return false
		}
		dmTimer = windows.Handle(h)
	}
	due := -int64(dmTick / time.Millisecond * hundredNanosPerMilli)
	if ok, _, _ := procSetWaitableTimer.Call(uintptr(dmTimer), uintptr(unsafe.Pointer(&due)), 0, 0, 0, 0); ok == 0 {
		return false
	}
	h := dmTimer
	_, _, _ = procMsgWaitForMultipleObjEx.Call(1, uintptr(unsafe.Pointer(&h)), infinite, _QS_ALLINPUT, mwmoInputAvailable)
	return true
}

// dmUpdate asks each window with a gesture going on to update it, and
// stops asking a window that has heard nothing for dmIdle and has no
// gesture running: a tap the viewport took, and no swipe.
func dmUpdate() {
	now := time.Now()
	for d := range dmTicking {
		comCall(d.update, updateManagerUpdate, 0)
		if now.Sub(d.heard) < dmIdle {
			continue
		}
		var status int32
		if comCall(d.view, viewportGetStatus, uintptr(unsafe.Pointer(&status))) >= 0 &&
			(status == dmStatusRunning || status == dmStatusInertia) {
			d.heard = now
			continue
		}
		d.tick(false)
	}
}

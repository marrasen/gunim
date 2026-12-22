//go:build linux || windows || darwin

package desktop

import (
	"time"

	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/driver/internal/touch"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/internal/glfw"
)

// fingers are a window's touch screen and touchpad fingers, for a window
// that takes them. The main thread alone touches them.
type fingers struct {
	// gestures and contacts make a touch screen's fingers taps, scrolls,
	// pinches and fingers of their own, as on Android.
	gestures *touch.Gestures
	contacts *touch.Contacts
	// pad is where each touchpad's finger down was last.
	pad map[int]geom.Point
}

// touchTarget is the window as the touch screen's gestures see it: a
// window that takes touch takes every finger.
type touchTarget struct{ w *Window }

// Push implements [touch.Window].
func (t touchTarget) Push(ev any) { t.w.in.Push(ev) }

// Origin implements [touch.Window]: the touch screen's places are the
// window's.
func (t touchTarget) Origin() geom.Point { return geom.Point{} }

// TakesFingers implements [touch.Window].
func (t touchTarget) TakesFingers() bool { return true }

// installFingers hands the window's fingers to the engine, once it takes
// them.
func (w *Window) installFingers() {
	gw := w.gw
	target := touchTarget{w}
	w.fingers.gestures = &touch.Gestures{Hit: func(geom.Point) touch.Window { return target }}
	w.fingers.contacts = touch.NewContacts(w.fingers.gestures)
	_, _ = gw.SetTouchCallback(func(_ *glfw.Window, id int, phase glfw.TouchPhase, x, y float64) {
		now := time.Now()
		var a touch.Action
		switch phase {
		case glfw.TouchCancel:
			w.fingers.contacts.Cancel(now)
			return
		case glfw.TouchDown:
			a = touch.Down
		case glfw.TouchUp:
			a = touch.Up
		case glfw.TouchMove:
			a = touch.Move
		}
		w.fingers.contacts.Report([]touch.Contact{{ID: id, Pos: w.logical(x, y), Phase: a}}, now)
	})
	_, _ = gw.SetPadFingersCallback(func(_ *glfw.Window, on []glfw.PadFinger, width, height float32) {
		if w.fingers.pad == nil {
			w.fingers.pad = map[int]geom.Point{}
		}
		padFingerEvents(w.fingers.pad, on, geom.Sz(width, height), time.Now(), func(e input.PadFinger) { w.in.Push(e) })
	})
}

// padFingerEvents turns a frame of a touchpad's fingers into
// [input.PadFinger]: the fingers gone from it lift, where they were last,
// then the new ones come down and the rest move, those that did. was is
// where each finger down was, and goes on to the frame's.
func padFingerEvents(was map[int]geom.Point, on []glfw.PadFinger, pad geom.Size, now time.Time, push func(input.PadFinger)) {
	for id, at := range was {
		gone := true
		for _, f := range on {
			if f.ID == id {
				gone = false
				break
			}
		}
		if gone {
			delete(was, id)
			push(input.PadFinger{ID: id, Pos: at, Pad: pad, Phase: input.FingerUp, Time: now})
		}
	}
	for _, f := range on {
		at := geom.Pt(f.X, f.Y)
		before, down := was[f.ID]
		was[f.ID] = at
		switch {
		case !down:
			push(input.PadFinger{ID: f.ID, Pos: at, Pad: pad, Phase: input.FingerDown, Time: now})
		case before != at:
			push(input.PadFinger{ID: f.ID, Pos: at, Pad: pad, Phase: input.FingerMove, Time: now})
		}
	}
}

// TakeFingers implements [driver.FingerTaker]: on, a touch screen's
// fingers in the window are fingers of their own, and touch as on a
// phone, in place of the mouse the system makes of them.
func (w *Window) TakeFingers(on bool) error {
	if !hasTouchScreen() {
		return driver.ErrNoFingers
	}
	return w.d.call(func() error {
		if !on {
			w.fingers.contacts.Cancel(time.Now())
		}
		return w.gw.SetTakesTouch(on)
	})
}

// TakePadFingers implements [driver.PadFingerTaker].
func (w *Window) TakePadFingers(on bool) error {
	if !readsPadFingers() {
		return driver.ErrNoPadFingers
	}
	return w.d.call(func() error {
		if !on {
			padFingerEvents(w.fingers.pad, nil, geom.Size{}, time.Now(), func(e input.PadFinger) { w.in.Push(e) })
		}
		return w.gw.SetTakesPadFingers(on)
	})
}

var (
	_ driver.FingerTaker    = (*Window)(nil)
	_ driver.PadFingerTaker = (*Window)(nil)
)

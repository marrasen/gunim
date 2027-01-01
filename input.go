package gunim

import (
	"cmp"
	"fmt"
	"math"
	"math/bits"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
)

// handlePlatform turns one raw platform event from the window into
// tree traffic.
func (u *UI) handlePlatform(ev any) { u.handleOn(u.root, ev) }

// handleOn turns one raw platform event into tree traffic, for the
// window whose tree starts at root: the main window's, or a popup's.
//
// Pointer events are routed by position, keyboard events by focus. The
// engine works out hover changes itself, on every widget's behalf. A
// press in a popup leaves focus where it is, so the node that opened a
// menu keeps the keyboard while the menu is clicked.
func (u *UI) handleOn(root *state, ev any) {
	if u.keepKey(root, ev) {
		u.tellBack()
		return
	}
	if !u.spentTouch(ev) && !u.touchEvent(root, ev) {
		u.handleRaw(root, ev)
	}
	// A driver that keeps a copy of the text hears what a key or a press did at
	// once, not at the next frame, which may be some way off. An input method
	// working on the copy meanwhile would work on old text. See TextStater. And a
	// browser decides whose the next key is before any frame. See KeyClaimer.
	switch ev.(type) {
	case input.KeyPress, input.TextInput, input.Composing, input.TextEdit, input.PointerDown, input.PointerUp,
		driver.BackAsked:
		u.takeTextAgain()
		u.syncText(u.focus, false)
		u.claimKeys(u.focus)
		u.tellBack()
	}
}

// onlyMoves reports whether ev is the pointer moving, or leaving the
// window, with no button held and no drag under way.
func (u *UI) onlyMoves(ev any) bool {
	switch e := ev.(type) {
	case input.PointerMove:
		return !e.Touch && u.capture == nil && u.drag == nil
	case input.PointerLeave:
		return u.capture == nil && u.drag == nil
	}
	return false
}

// handleRaw is handleOn past the reading of a finger's moves in
// touch.go, which sends what it makes of them here.
func (u *UI) handleRaw(root *state, ev any) {
	// The input asks for a frame, and stirs it: what it reaches is drawn
	// anew, and every Steady node that is no SteadyApart.
	u.poked, u.stirred = true, true
	was := u.byFinger
	u.byFinger = isTouch(ev)
	defer func() { u.byFinger = was }()
	if !u.onlyMoves(ev) {
		u.pressed = true
	}
	u.heldMods(ev)
	if u.goingAway {
		// A window on its way out takes nothing more.
		if s, ok := ev.(driver.StreamsOpened); ok {
			closeStreams(s.Streams)
		}
		closeStreams(dropStreams(ev))
		return
	}
	if u.fadeOut {
		// Nor does one fading out, or out, save word of the keyboard.
		switch ev.(type) {
		case driver.WindowFocus, driver.WindowShown, driver.WindowCovered, driver.FilesOpened, driver.StreamsOpened:
		default:
			closeStreams(dropStreams(ev))
			return
		}
	}
	// A finger beyond the first is overheard by none: its press beside another's calls nothing off.
	if root == u.root && u.finger == 0 {
		switch ev.(type) {
		case input.PointerMove, input.PointerDown, input.Scroll, input.KeyPress:
			if e, ok := ev.(input.Event); ok {
				u.overhear(e)
			}
		}
	}
	switch e := ev.(type) {
	case access.Request:
		u.accessRequest(e)
	case driver.DragOutEnded:
		if len(u.dragOuts) > 0 {
			id := u.dragOuts[0]
			u.dragOuts = u.dragOuts[1:]
			if e.Back {
				u.dragBack(id, e.At)
			} else {
				u.endDrop(id, e.Taken)
			}
		}
	case driver.FullScreenLeft:
		u.report(FullScreenLeft{})
	case driver.WindowMaximized:
		if u.chrome != nil {
			u.chrome.maximized = e.Maximized
		}
	case driver.MoveStarted:
		u.altAlone = false
		// The press that started it went to the system, and would have closed these
		if root == u.root {
			u.dismissFor(nil, nil)
		}
		return
	case input.Heading:
		u.headingEvent(e)
		return
	case driver.CameraReady:
		u.cameraReady()
		return
	case driver.CameraStopped:
		// One that stopped before the one that runs has nothing to say.
		if u.camera.on && e.Run == u.camera.run {
			u.cameraEnded(e.Err)
		}
		return
	case driver.BackAsked:
		u.backEnded(e)
		return
	case driver.BackProgress:
		if !u.behind {
			u.backGesture(e)
		}
		return
	case input.MediaSeek:
		target := u.focus
		if target == nil {
			target = u.appRoot()
		}
		// As a media key does, one nothing focused took goes to the
		// KeyCatchers: with nothing focused, as on a phone as a rule, it
		// bubbles from the root alone, above an application's view.
		if !u.bubble(target, e) {
			u.catchKey(e)
		}
		return
	case driver.FilesOpened:
		if root != u.root {
			return
		}
		u.opened = append(u.opened, input.FilesOpened{Paths: e.Paths, Time: u.Clock()})
		u.offerOpened()
		return
	case driver.StreamsOpened:
		if root != u.root {
			closeStreams(e.Streams)
			return
		}
		u.opened = append(u.opened, input.StreamsOpened{Streams: e.Streams, Time: u.Clock()})
		u.offerOpened()
		return
	case driver.WindowCovered:
		if root != u.root {
			return
		}
		// A window out of sight draws nothing, and the application
		// carries on unaware: music plays on under other windows.
		u.w.covered = e.Covered
		u.watchCamera()
		if !e.Covered {
			u.w.resumed, u.invalid = true, true
		}
		return
	case driver.WindowShown:
		if root != u.root {
			return
		}
		// A window no one sees draws nothing; shown again, it goes on
		// from where its animations held.
		u.w.hidden = !e.Shown
		if e.Shown {
			u.w.resumed, u.invalid = true, true
		} else {
			// Out of sight, the compass and the camera rest and the edges go back to
			// the system; the first frame shown takes both up again.
			u.watchHeading()
			u.watchCamera()
			u.keepEdgeSwipes()
		}
		var ev input.Event = input.WindowShown{Time: u.Clock()}
		if !e.Shown {
			ev = input.WindowHidden{Time: u.Clock()}
		}
		target := u.focus
		if target == nil {
			target = u.appRoot()
		}
		u.bubble(target, ev)
		// The whole window went out of sight, not one view: a view under
		// a dialog or an intro that holds the keyboard hears it too, so a
		// game's music stops with it.
		u.tellViews(target, ev)
		return
	case driver.FilesOver:
		if root != u.root {
			return
		}
		// Files from another program are offered to the nodes under
		// them as a drag inside the application is.
		u.invalid = true
		u.dragOverMods = e.Mods
		u.dragHover(e.Pos, input.Files{Paths: e.Paths})
		return
	case driver.FilesLeft:
		if root == u.root && u.dragAt != nil {
			u.deliver(u.dragAt, input.DragLeave{Time: u.Clock()})
			u.dragAt = nil
		}
		return
	case driver.WindowFocus:
		if root != u.root {
			return
		}
		u.altAlone = false
		u.keyboardAway, u.keyboardHeard = !e.Focused, true
		if e.Focused {
			// A press from behind has nothing left to bring to the front.
			u.behind = false
		}
		if !e.Focused {
			u.dismissFor(nil, nil)
		} else if u.w.app != nil {
			u.w.app.windows.focus(u.w)
		}
		var ev input.Event = input.WindowFocusGained{Time: u.Clock()}
		if !e.Focused {
			ev = input.WindowFocusLost{Time: u.Clock()}
		}
		target := u.focus
		if target == nil {
			target = u.appRoot()
		}
		if !u.bubble(target, ev) {
			u.catchKey(ev)
		}
	case input.PointerMove:
		if root == u.root {
			// A finger has no hover: it moves the pointer for a drag, and
			// lights nothing as it passes, nor as what is under it
			// scrolls.
			u.pointer, u.pointerIn = e.Pos, !e.Touch
			if u.drag != nil && u.drag.finger == u.finger {
				u.drag.mods = e.Mods
				u.dragTo(e.Pos)
				return
			}
		}
		if !e.Touch {
			u.updateHover(root, e.Pos, e.Time)
		}
		mk := func(local geom.Point) input.Event {
			return input.PointerMove{Pos: local, Mods: e.Mods, Touch: e.Touch, Finger: u.finger, Time: e.Time}
		}
		if u.capture != nil {
			if !u.capture.within(root) {
				// The press was in another window, which holds the pointer
				// until the release and hears its moves itself. A move from
				// this one was made up, as when a popup opens under the
				// pointer, and its point is in this window's space, not the
				// capture's.
				pointerf("move to %.1f,%.1f in another window than the press, left alone", e.Pos.X, e.Pos.Y)
				return
			}
			u.deliver(u.capture, mk(u.localHeld(u.capture, e.Pos)))
			u.shapePointer(root, e.Pos)
			return
		}
		u.dispatchTouch(root, e.Pos, mk, e.Touch)
		if e.Touch {
			u.fingerOn = u.hit(root, e.Pos)
		}
		u.shapePointer(root, e.Pos)
		if root == u.root {
			u.movedAt(e.Mods)
		}
	case input.PointerDown:
		u.altAlone = false
		u.following = nil
		u.showRings(false)
		if d := u.drag; root == u.root && d != nil && d.finger == u.finger && !e.Touch {
			if e.Button != d.button {
				// Another button leaves the drag be, and presses nothing.
				u.spent = u.spent.with(e.Button)
				return
			}
			// The release of the button dragging was lost.
			u.giveUpDrag()
		}
		if !e.Touch {
			if u.capture != nil && u.captureButtons.has(e.Button) {
				// The button's last release was lost, so what else is known to be down may be up too: the press ends here.
				u.dropPointer()
			}
			u.spent = u.spent.without(e.Button)
		} else {
			u.fingerSpent = false
		}
		// A side button presses nothing: it closes what a press closes, and goes back or forward as it is let go
		if sideButton(e.Button) {
			u.dismissFor(u.hit(root, e.Pos), u.onAnchorOf(root, e.Pos))
			return
		}
		if root == u.root {
			u.pointer = e.Pos
			u.behind, u.dragged = e.Behind, false
		}
		// A press outside a popup dismisses it; the press still goes
		// where it lands.
		u.dismissFor(u.hit(root, e.Pos), u.onAnchorOf(root, e.Pos))
		// On a chromeless window's edge or caption, the press moves or
		// sizes the window, where the system leaves that to the engine.
		if root == u.root && u.framePress(e.Pos, e) {
			return
		}
		// A press moves focus before it is delivered, so a text field
		// that is clicked is already focused when it sees the press. A
		// finger's primary press leaves it until the finger lifts from a
		// tap, as a press that goes on to scroll moves no focus; see
		// touch.go.
		was := u.focus
		if root == u.root && (!e.Touch || e.Button != input.ButtonPrimary) {
			u.focusAt(e.Pos, e.Touch)
		}
		focusing := u.focus != was
		held, dragged := u.capture, u.drag
		took := u.dispatchPress(root, e.Pos, func(local geom.Point) input.Event {
			return input.PointerDown{Pos: local, Button: e.Button, Mods: e.Mods, Clicks: e.Clicks, Focusing: focusing, Behind: e.Behind,
				Touch: e.Touch, Finger: u.finger, Time: e.Time}
		}, e.Touch)
		if u.drag != dragged && u.drag != nil {
			u.drag.button = e.Button
		}
		u.holdPointer(took, e.Button, e.Touch)
		if pointerDebug {
			pointerf("press %d at %.1f,%.1f in the %s: under it %s, taken by %s; held before %s, %d popups, drag %v, focus %s",
				e.Button, e.Pos.X, e.Pos.Y, u.rootName(root), u.chainAt(root, e.Pos), nodeName(u.capture), nodeName(held),
				len(u.popups), u.drag != nil, nodeName(u.focus))
		}
		u.shapePointer(root, e.Pos)
	case input.PointerUp:
		spent := e.Touch && u.fingerSpent || !e.Touch && u.spent.has(e.Button)
		if e.Touch {
			u.fingerSpent = false
		} else {
			u.spent = u.spent.without(e.Button)
		}
		if sideButton(e.Button) {
			if spent {
				return
			}
			from := u.hit(root, e.Pos)
			if from == nil {
				from = u.appRoot()
			}
			u.bubble(from, input.HistoryStep{Forward: e.Button == input.ButtonForward, Time: e.Time})
			return
		}
		if root == u.root && u.behind {
			// A press from behind that started no drag was a click, which
			// brings the window to the front, as it would have on the
			// press; a drag leaves it where it is.
			u.behind = false
			if !u.dragged {
				u.ToFront()
			}
		}
		if root == u.root && u.drag != nil && u.drag.finger == u.finger {
			if !e.Touch && e.Button != u.drag.button {
				// The drag goes on until the button that began it is let go.
				return
			}
			u.drag.mods = e.Mods
			if rest := u.captureButtons.without(e.Button); u.capture != nil && !e.Touch && rest != 0 {
				// The drop ends the press of any other button the source took.
				u.pressOver(rest, false)
				u.callOff(u.capture, rest, false, u.finger)
			}
			u.capture = nil
			u.dragDrop(e.Pos)
			u.updateHover(root, e.Pos, e.Time)
			return
		}
		if spent {
			// The press is over already, so no node hears of this.
			if !e.Touch {
				u.updateHover(root, e.Pos, e.Time)
			}
			u.shapePointer(root, e.Pos)
			return
		}
		mk := func(local geom.Point) input.Event {
			return input.PointerUp{Pos: local, Button: e.Button, Mods: e.Mods, Touch: e.Touch, Finger: u.finger, Time: e.Time}
		}
		if root == u.root {
			// Asked once the press is handled, which may have the node
			// start to take text.
			hit := u.hit(root, e.Pos)
			defer func() { u.askKeyboard(hit) }()
		}
		if pointerDebug {
			pointerf("release %d at %.1f,%.1f in the %s, to %s", e.Button, e.Pos.X, e.Pos.Y, u.rootName(root), nodeName(u.capture))
		}
		if c := u.capture; c != nil {
			if !e.Touch {
				if !u.captureButtons.has(e.Button) {
					// The node never took this button's press, so it doesn't hear the release.
					return
				}
				u.captureButtons = u.captureButtons.without(e.Button)
				if u.captureButtons != 0 {
					// The node has taken another button that is still down.
					u.deliver(c, mk(u.localHeld(c, e.Pos)))
					return
				}
			}
			u.capture = nil
			u.deliver(c, mk(u.localHeld(c, e.Pos)))
			if !e.Touch {
				// A finger has no hover, and a lifted one is nowhere: no node hears it enter.
				u.updateHover(root, e.Pos, e.Time)
			}
			u.shapePointer(root, e.Pos)
			return
		}
		u.dispatchTouch(root, e.Pos, mk, e.Touch)
	case input.Scroll:
		u.altAlone = false
		u.following = nil
		if !u.wheelZoomerAt(root, e.Pos) && u.zoomKey(e) {
			return
		}
		mk := func(local geom.Point) input.Event {
			return input.Scroll{Pos: local, Delta: e.Delta, Notches: e.Notches, Mods: e.Mods, Touch: e.Touch, Fling: e.Fling,
				Time: e.Time}
		}
		if t := u.touch; e.Touch && !e.Fling && t != nil && t.root == root && t.scrolling {
			u.fingerScroll(t, root, e.Pos, mk)
			return
		}
		if f := u.fling; e.Touch && e.Fling && f != nil && f.root == root && f.took != nil {
			u.flingScroll(f, root, e, mk)
			return
		}
		u.dispatchTouch(root, e.Pos, mk, e.Touch)
	case input.ScrollEnd:
		u.fingerScrollEnd(root, e)
	case input.Pinch:
		u.pinchEvent(root, e)
	case input.Finger:
		if u.takesTouches.Load() || len(u.hand.down) > 0 {
			u.touchFinger(root, e)
			return
		}
		u.fingerEvent(root, e)
	case input.PadFinger:
		u.padFingerEvent(root, e)
	case input.PointerLeave:
		if root == u.root {
			u.pointerIn = false
		}
		u.fingerGone(e.Time)
		u.updateHover(root, geom.Pt(-1, -1), e.Time)
	case input.Drop:
		data := e.Data
		if data == nil && e.Paths != nil {
			data = input.Files{Paths: e.Paths}
		}
		took := u.dispatchAt(root, e.Pos, func(local geom.Point) input.Event {
			return input.Drop{Pos: local, Data: data, Paths: e.Paths, Mods: e.Mods, Time: e.Time}
		})
		if took == nil {
			// The files a browser handed over are no one's.
			closeStreams(dropStreams(e))
		}
		// The node the files hovered over hears they left, if another
		// took them.
		if u.dragAt != nil && u.dragAt != took {
			u.deliver(u.dragAt, input.DragLeave{Time: e.Time})
		}
		u.dragAt = nil
	case input.KeyPress, input.KeyRelease:
		if k, ok := ev.(input.KeyPress); ok && k.Key == input.KeyTab {
			u.showRings(true)
		}
		tapped := u.altTap(ev)
		if u.drag != nil {
			// Keys speak to the drag while it lasts.
			u.dragKey(ev)
			return
		}
		if u.behind {
			// A window pressed from behind has no keyboard; what comes is
			// Escape, as the system says it is held, for a drag alone.
			return
		}
		u.keyEvent(ev)
		if tapped {
			u.keyEvent(input.AltTapped{Time: u.Clock()})
		}
	default:
		u.keyEvent(ev)
	}
}

// altTap follows Alt going down and up, and reports whether ev lets it go with nothing pressed while it was down.
// Alt pressed with another modifier held, as AltGr is, does not count.
func (u *UI) altTap(ev any) bool {
	switch e := ev.(type) {
	case input.KeyPress:
		if isAlt(e.Key) {
			if !e.Repeat {
				u.altAlone = e.Mods&^input.ModAlt == 0
			}
			return false
		}
		u.altAlone = false
	case input.KeyRelease:
		if isAlt(e.Key) && u.altAlone {
			u.altAlone = false
			return true
		}
	}
	return false
}

// heldMods follows the modifier keys held from the input ev: what a press, a move or a key says, and a modifier's
// own key going down or up.
func (u *UI) heldMods(ev any) {
	switch e := ev.(type) {
	case input.PointerDown:
		u.mods = e.Mods
	case input.PointerUp:
		u.mods = e.Mods
	case input.PointerMove:
		u.mods = e.Mods
	case input.Scroll:
		u.mods = e.Mods
	case input.KeyPress:
		u.mods = e.Mods | modKeys[e.Key]
	case input.KeyRelease:
		u.mods = e.Mods &^ modKeys[e.Key]
	case input.WindowFocusLost:
		u.mods = 0
		u.keyboardAway, u.keyboardHeard = true, true
	case input.WindowFocusGained:
		u.keyboardAway, u.keyboardHeard = false, true
	}
}

// sideButton reports whether b is a mouse's back or forward button.
func sideButton(b input.Button) bool { return b == input.ButtonBack || b == input.ButtonForward }

// buttons is a set of pointer buttons.
type buttons uint8

func (b buttons) has(one input.Button) bool        { return b&(1<<one) != 0 }
func (b buttons) with(one input.Button) buttons    { return b | 1<<one }
func (b buttons) without(one input.Button) buttons { return b &^ (1 << one) }

// first is the primary button where b has it, or else the next, and the primary for none.
func (b buttons) first() input.Button {
	if b == 0 {
		return input.ButtonPrimary
	}
	return input.Button(bits.TrailingZeros8(uint8(b)))
}

// holdPointer gives the pointer to took, the node that took a press of button, nil for none, until the button comes up.
// A node that holds the pointer already keeps it where nothing else takes the press. Where another node does, the one
// that held it hears its buttons let go at [input.Away], as it won't hear the real release.
func (u *UI) holdPointer(took *state, button input.Button, touch bool) {
	if took != nil && took.leaving() {
		// It was removed as it heard the press, so the press is over.
		u.pressOver(buttons(0).with(button), touch)
		u.callOff(took, buttons(0).with(button), touch, u.finger)
		took = nil
	}
	held, taken, finger := u.capture, u.captureButtons, u.captureTouch
	if held != nil && !touch && (took == nil || took == held) {
		if took == held {
			u.captureButtons = taken.with(button)
		}
		return
	}
	u.capture, u.captureButtons, u.captureTouch = took, buttons(0).with(button), touch
	if held != nil && held != took {
		u.pressOver(taken.without(button), finger)
		u.callOff(held, taken, finger, u.finger)
	}
}

// pressOver notes that the press of the buttons taken, or of the finger where touch says so, is over while they are
// still down, so no node hears them let go.
func (u *UI) pressOver(taken buttons, touch bool) {
	if touch {
		u.fingerSpent = true
		return
	}
	u.spent |= taken
}

// dropPointer takes the pointer from the node that holds it, which hears its buttons let go at [input.Away]. Nobody
// hears their real releases. The source of a drag that runs hears the drag's end alone.
func (u *UI) dropPointer() {
	held, taken := u.capture, u.captureButtons
	if held == nil {
		return
	}
	u.capture, u.captureButtons = nil, 0
	u.pressOver(taken, u.captureTouch)
	if u.drag == nil || u.drag.source != held {
		u.callOff(held, taken, u.captureTouch, u.finger)
	}
}

// callOff tells s that its press of the buttons taken is over, with nothing done. touch says a finger pressed, the one
// numbered finger.
func (u *UI) callOff(s *state, taken buttons, touch bool, finger int) {
	for ; taken != 0; taken = taken.without(taken.first()) {
		u.deliver(s, input.PointerUp{Pos: input.Away, Button: taken.first(), Touch: touch, Finger: finger, Time: u.timerClock()})
	}
}

// isAlt reports whether k is either Alt key.
func isAlt(k input.Key) bool { return k == input.KeyLeftAlt || k == input.KeyRightAlt }

// Type hands e to the focused node as if it came from the keyboard, for a keyboard drawn in the window, such as the
// touch kit's: a key ([input.KeyPress], [input.KeyRelease]), typed text ([input.TextInput]) or an edit of the
// focused node's text ([input.TextEdit]), which an on-screen keyboard makes from the node's [TextEditor.TextState],
// as a phone's keyboard does. It goes where a key from the keyboard goes, and bubbles from there; the focus stays
// where it is. It takes the way a key from the driver takes, through the same checks: a window going away, or
// fading out, takes none, and a key during a drag speaks to the drag. Other events, and a nil UI, do nothing.
func (u *UI) Type(e input.Event) {
	if u == nil {
		return
	}
	switch e.(type) {
	case input.KeyPress, input.KeyRelease, input.TextInput, input.TextEdit:
	default:
		return
	}
	u.handleOn(u.root, e)
}

// keyEvent delivers a keyboard or focus event. It goes to the focused
// node and bubbles from there, which is how a shortcut a text field
// ignores ends up at the window. With nothing focused it goes to the
// root, so a window-wide shortcut works before anything has been
// clicked. What nothing takes goes to the [KeyCatcher]s. It reports
// whether something took it, other than Tab, which moves the focus.
func (u *UI) keyEvent(ev any) bool {
	if u.zoomKey(ev) {
		return true
	}
	if ev, ok := ev.(input.Event); ok {
		// The keyboard leaves what has started to close before the key reaches it.
		u.leaveClosing()
		target := u.focus
		if target == nil {
			target = u.appRoot()
		}
		if te, ok := ev.(input.TextEdit); ok && te.Seq != 0 {
			u.textSeq = te.Seq
		}
		// Focus a key press moves is keyed
		if _, ok := ev.(input.KeyPress); ok {
			u.keyed = true
			defer func() { u.keyed = false }()
			u.firstTyped = nil
		}
		if _, ok := ev.(input.TextInput); ok && u.firstTyped != nil {
			s := u.firstTyped
			u.firstTyped = nil
			if h, ok := s.node.(Handler); ok && s.presence != Exiting {
				u.on(s, func() { h.Handle(ev, u) })
			}
			return true
		}
		if m := u.stopsAtModal(ev); m != nil {
			// A modal holds the keys: what it and its contents leave
			// goes no further, to the window's shortcuts or the
			// catchers behind it. Tab still walks it.
			if !u.keyFirst(ev, m) && !u.bubbleTo(target, ev, m) && !u.catchKeyIn(ev, m) {
				u.tab(ev)
				return false
			}
			return true
		}
		if !u.keyFirst(ev, nil) && !u.bubble(target, ev) && !u.catchKey(ev) {
			u.tab(ev)
			return false
		}
		return true
	}
	return false
}

// keyFirst offers a key press to the [KeyFirst] nodes above the focused node, the outermost first, unless the
// focused node is a [KeyKeeper] that keeps it, keeping to those
// inside top when top is not nil, and reports whether one took it. The text a typing press taken types goes to the
// KeyFirst that took it, as a [Handler], and to no one else.
func (u *UI) keyFirst(ev input.Event, top *state) bool {
	k, ok := ev.(input.KeyPress)
	if !ok || u.focus == nil {
		return false
	}
	if kk, ok := u.focus.node.(KeyKeeper); ok {
		var keeps bool
		u.on(u.focus, func() { keeps = kk.KeepsKey(k, u) })
		if keeps {
			return false
		}
	}
	type first struct {
		s *state
		n KeyFirst
	}
	var above []first
	for s := u.focus.parent; s != nil && (top == nil || s != top.parent); s = s.parent {
		if n, ok := s.node.(KeyFirst); ok {
			above = append(above, first{s, n})
		}
	}
	for i := len(above) - 1; i >= 0; i-- {
		f, took := above[i], false
		u.on(f.s, func() { took = f.n.KeyFirst(k, u) })
		if took {
			if k.Typed {
				u.firstTyped = f.s
			}
			return true
		}
	}
	return false
}

// overhear tells the [Overhearer]s the last frame drew of ev, in paint
// order, and then the one holding the pointer, where the last frame
// left it undrawn, as a fader scrolled out of view mid-drag.
func (u *UI) overhear(ev input.Event) {
	held := u.capture
	var walk func(s *state)
	walk = func(s *state) {
		if s.presence == Exiting || (s != u.root && s.drawn != u.seq) {
			return
		}
		if s == held {
			held = nil
		}
		if o, ok := s.node.(Overhearer); ok {
			u.hear(s, func() { o.Overhear(ev, u) })
		}
		for _, k := range s.kids {
			walk(k)
		}
	}
	walk(u.root)
	if held != nil && held.presence != Exiting {
		if o, ok := held.node.(Overhearer); ok {
			u.hear(held, func() { o.Overhear(ev, u) })
		}
	}
}

// catchKey offers ev to the [KeyCatcher]s the last frame drew, in paint order, and reports whether one took it.
func (u *UI) catchKey(ev input.Event) bool { return u.catchKeyIn(ev, nil) }

// catchKeyIn is catchKey keeping to the catchers inside m, popups
// opened from it included; a nil m offers ev to them all.
func (u *UI) catchKeyIn(ev input.Event, m *state) bool {
	var took bool
	var walk func(s *state)
	walk = func(s *state) {
		if took || s.presence == Exiting || (s != u.root && s.drawn != u.seq) {
			return
		}
		if c, ok := s.node.(KeyCatcher); ok && (m == nil || inside(s, m)) {
			u.on(s, func() { took = c.CatchKey(ev, u) })
		}
		for _, k := range s.kids {
			walk(k)
		}
	}
	walk(u.root)
	return took
}

// focusAt moves focus for a press at p: to the nearest [Focusable] at
// or above the node hit. A press inside the focused node, or on a
// [FocusKeeper], leaves focus where it is, which keeps a focused dialog
// focused when its panel is clicked, and so does a press on a
// [PressFocuser] that declines it. A press anywhere else drops it.
//
// A finger's press, with touch set, moves focus only to a node that
// takes text, and otherwise leaves it where it is, as a phone does: a
// tap on a button, a row or a message keeps the keyboard in the text
// being written.
func (u *UI) focusAt(p geom.Point, touch bool) {
	target := u.hit(u.root, p)
	for s := target; s != nil; s = s.parent {
		if f, ok := s.node.(Focusable); ok && f.Focusable() {
			if touch && !takingText(s) {
				return
			}
			if pf, ok := s.node.(PressFocuser); !ok || pf.FocusOnPress() {
				u.userFocus = true
				u.Focus(s.node)
				u.userFocus = false
			}
			return
		}
		if keepsFocus(s.node, u) {
			return
		}
	}
	if touch || target != nil && u.focus != nil && target.within(u.focus) {
		return
	}
	u.Focus(nil)
}

// keepsFocus reports whether a press on n leaves the focus where it is.
func keepsFocus(n Node, u *UI) bool {
	if k, ok := n.(FocusKeeperWhile); ok {
		return k.KeepsFocusWhile(u)
	}
	_, ok := n.(FocusKeeper)
	return ok
}

// tab moves focus when Tab went unhandled: forward, or back with Shift.
func (u *UI) tab(ev input.Event) {
	k, ok := ev.(input.KeyPress)
	if !ok || k.Key != input.KeyTab || k.Mods.Has(input.ModControl) || k.Mods.Has(input.ModAlt) {
		return
	}
	u.FocusNext(!k.Mods.Has(input.ModShift))
}

// FocusNext moves keyboard focus to the next [Focusable] node the last
// frame drew, in the order they were painted, or to the previous one
// when forward is false. It wraps around at either end, and scrolls the
// node into view through every [Revealer] around it. It counts from the
// node with the focus, though that node takes the focus no longer, as a
// control disabled while it had it, or one in a [Closer] closing. It passes a Closer closing by.
func (u *UI) FocusNext(forward bool) {
	if next := u.nextFocus(forward, true); next != nil {
		u.Focus(next.node)
		u.revealState(next)
	}
}

// nextFocus returns where [UI.FocusNext] moves the keyboard, or nil where it stays. Past either end it wraps round to
// the other where wrap is set, and gives nil where it is not.
func (u *UI) nextFocus(forward, wrap bool) *state {
	var order []*state
	// stale is the node with the focus, in order to count from, where it takes the focus no longer.
	var stale *state
	var walk func(s *state)
	walk = func(s *state) {
		if s.presence == Exiting {
			return
		}
		if c, ok := s.node.(Closer); ok && c.Closing() {
			// What closes is passed by; the keyboard still in it counts from there.
			if u.focus != nil && u.focus.within(s) {
				order, stale = append(order, u.focus), u.focus
			}
			return
		}
		if s != u.root && s.drawn != u.seq {
			return
		}
		// A scope with a modal of its own offers the modal in place of what is under it.
		if _, ok := s.node.(ModalScope); ok {
			if m := u.scopedModal(s); m != nil && m != s {
				walk(m)
				return
			}
		}
		if _, ok := s.node.(TabGroup); ok && s != u.root {
			// A group holding the focus where it takes it no longer counts from there.
			if u.focus != nil && u.focus.within(s) {
				if f, ok := u.focus.node.(Focusable); ok && !f.Focusable() {
					order, stale = append(order, u.focus), u.focus
					return
				}
			}
			if stop := u.tabStop(s); stop != nil {
				order = append(order, stop)
			}
			return
		}
		if f, ok := s.node.(Focusable); ok && f.Focusable() {
			if _, skip := s.node.(TabSkipper); !skip {
				order = append(order, s)
			}
		} else if ok && s == u.focus {
			order, stale = append(order, s), s
		}
		kids := s.kids
		if o, ok := s.node.(AccessOrderer); ok && len(kids) > 1 {
			// Tab goes the way a screen reader does, as through a list's rows built out of order.
			kids = slices.Clone(kids)
			slices.SortStableFunc(kids, func(a, b *state) int { return cmp.Compare(o.AccessOrder(a.node), o.AccessOrder(b.node)) })
		}
		for _, k := range kids {
			walk(k)
		}
	}
	// Tab keeps to a modal while there is one.
	if m := u.modal(u.focus); m != nil {
		walk(m)
	} else {
		walk(u.root)
	}
	if len(order) == 0 {
		return nil
	}
	at := -1
	for i, s := range order {
		if s == u.focus {
			at = i
		}
	}
	if !wrap && at >= 0 && (forward && at == len(order)-1 || !forward && at == 0) {
		return nil
	}
	var next int
	switch {
	case at < 0 && forward:
		next = 0
	case at < 0:
		next = len(order) - 1
	case forward:
		next = (at + 1) % len(order)
	default:
		next = (at - 1 + len(order)) % len(order)
	}
	if order[next] == stale {
		return nil
	}
	return order[next]
}

// leaveClosing moves the keyboard out of a [Closer] closing round it: to the place before it in Tab order, or
// nowhere where there is none. It never wraps round to the window's last control.
func (u *UI) leaveClosing() {
	if u.focus == nil || u.focus.closing() == nil {
		return
	}
	// Tab order goes by what the last frame drew.
	u.paintOwed()
	if next := u.nextFocus(false, false); next != nil {
		u.Focus(next.node)
		return
	}
	u.Focus(nil)
}

// tabStop is where Tab stops in group g: the node in it with the focus, or the one that last had it, or the first.
func (u *UI) tabStop(g *state) *state {
	stops := u.focusables(g)
	for _, want := range []*state{u.focus, g.tabStop} {
		for _, s := range stops {
			if s == want {
				return s
			}
		}
	}
	if len(stops) == 0 {
		return nil
	}
	return stops[0]
}

// focusables are the nodes under s, s left out, that Tab could visit, in paint order.
func (u *UI) focusables(s *state) []*state {
	var out []*state
	var walk func(s *state)
	walk = func(s *state) {
		if s.presence == Exiting || s.drawn != u.seq {
			return
		}
		if c, ok := s.node.(Closer); ok && c.Closing() {
			return
		}
		if f, ok := s.node.(Focusable); ok && f.Focusable() {
			if _, skip := s.node.(TabSkipper); !skip {
				out = append(out, s)
			}
		}
		for _, k := range s.kids {
			walk(k)
		}
	}
	for _, k := range s.kids {
		walk(k)
	}
	return out
}

// FocusWithin moves the focus to the next node group holds that Tab could visit, or the previous one when forward is
// false, as a [TabGroup]'s arrow keys do. It stops at either end, and reports whether the focus moved.
func (u *UI) FocusWithin(group Node, forward bool) bool {
	g, ok := u.index[group]
	if !ok {
		return false
	}
	stops := u.focusables(g)
	at := slices.Index(stops, u.focus)
	next := at + 1
	if !forward {
		next = at - 1
	}
	if at < 0 || next < 0 || next >= len(stops) {
		return false
	}
	u.focusStep = map[bool]int{true: 1, false: -1}[forward]
	u.Focus(stops[next].node)
	u.focusStep = 0
	u.revealState(stops[next])
	return true
}

// FocusFirst moves the focus to n, or to the first node inside it that Tab could visit, or takes it away when there is none,
// and reports whether a node took it.
func (u *UI) FocusFirst(n Node) bool {
	g, ok := u.index[n]
	if !ok {
		return false
	}
	if f, ok := n.(Focusable); ok && f.Focusable() {
		u.Focus(n)
		u.revealState(g)
		return true
	}
	if stops := u.focusables(g); len(stops) > 0 {
		u.Focus(stops[0].node)
		u.revealState(stops[0])
		return true
	}
	u.Focus(nil)
	return false
}

// FocusFirstLaidOut puts the keyboard on n, or on the first node inside it that Tab could visit, once a frame has laid n
// out: for a page about to show, which no frame has drawn yet, and so [UI.FocusFirst] cannot find. The node takes the
// keyboard before that frame paints, so the page shows with it. Where the keyboard moves before then, or nothing inside
// n takes it, it stays where it is.
//
// What is typed before that frame waits for it, so a key pressed right after the click that shows the page is the
// page's.
func (u *UI) FocusFirstLaidOut(n Node) {
	u.focusOnceLaidOut(n, false)
}

// FocusFirstLaidOutOrAbove is [UI.FocusFirstLaidOut] for a page that has the keyboard whatever is in it: where nothing
// inside n takes it, it goes to the nearest [Focusable] above n, as by a press on n, and where there is none, to
// nothing.
func (u *UI) FocusFirstLaidOutOrAbove(n Node) { u.focusOnceLaidOut(n, true) }

func (u *UI) focusOnceLaidOut(n Node, above bool) {
	s, ok := u.index[n]
	if !ok {
		u.stray("FocusFirstLaidOut", n)
		return
	}
	u.focusLaid = &laidFocus{in: s, from: u.focus, above: above}
	u.invalid = true
}

// laidFocus is a [UI.FocusFirstLaidOut] waiting for a layout: in is the node to focus inside, and from where the
// keyboard was when it was asked for. above says what is above takes it where nothing inside does, and waited that a
// frame has been drawn since.
type laidFocus struct {
	in, from      *state
	above, waited bool
}

// laidFocusDue reports whether the keyboard is still where it was as a [UI.FocusFirstLaidOut] was asked for, or
// nowhere as what had it has left the tree, and the node it names still there.
func (u *UI) laidFocusDue() bool {
	lf := u.focusLaid
	if lf == nil || lf.in.leaving() || u.index[lf.in.node] != lf.in {
		return false
	}
	if u.focus == lf.from {
		return true
	}
	gone := lf.from != nil && (u.index[lf.from.node] != lf.from || lf.from.leaving())
	return gone && u.focus == nil
}

// layoutAwaited reports whether a [UI.FocusFirstLaidOut] waits for the next frame.
func (u *UI) layoutAwaited() bool { return u.laidFocusDue() && !u.focusLaid.waited }

// keptKey is a key typed while a [UI.FocusFirstLaidOut] waits for its frame, in the window whose tree starts at root,
// with the keyboard on from.
type keptKey struct {
	root, from *state
	ev         any
}

// keepKey keeps a key, or what it types, or a Back, that comes while a [UI.FocusFirstLaidOut] waits for a frame, for that frame
// to hand out, and reports whether it did. A press hands out the keys before it first.
func (u *UI) keepKey(root *state, ev any) bool {
	switch ev.(type) {
	case input.KeyPress, input.KeyRelease, input.TextInput, input.Composing, input.TextEdit, driver.BackAsked:
		if u.handingKeys {
			return false
		}
		if !u.w.draws() {
			// No frame comes to wait for.
			u.handKeys()
			return false
		}
		if len(u.keysKept) == 0 && !u.layoutAwaited() {
			return false
		}
		u.keysKept = append(u.keysKept, keptKey{root, u.focus, ev})
		u.invalid = true
		return true
	case input.PointerDown:
		u.handKeys()
	}
	return false
}

// handKeys hands out the keys kept, in order, to the node that has the keyboard now. An edit of the text of the node
// that had it before is none of this one's: what it types is.
func (u *UI) handKeys() {
	if u.handingKeys || len(u.keysKept) == 0 {
		return
	}
	u.handingKeys = true
	defer func() { u.handingKeys = false }()
	u.paintOwed()
	for len(u.keysKept) > 0 {
		k := u.keysKept[0]
		u.keysKept = u.keysKept[1:]
		ev := k.ev
		if te, ok := ev.(input.TextEdit); ok && u.focus != k.from {
			if te.Seq != 0 {
				u.textSeq = te.Seq
			}
			if ev = (input.TextInput{Text: te.With, Time: te.Time}); te.With == "" || te.Composing[0] != te.Composing[1] {
				continue
			}
		}
		if _, ok := ev.(input.Composing); ok && u.focus != k.from {
			continue
		}
		u.handleOn(k.root, ev)
		if u.layoutAwaited() {
			// The key has shown another page, and the rest are that one's.
			u.invalid = true
			return
		}
	}
	u.keysKept = nil
}

// focusLaidOut ends a [UI.FocusFirstLaidOut] once the node it names has been laid out.
func (u *UI) focusLaidOut() {
	if !u.laidFocusDue() {
		u.focusLaid = nil
		return
	}
	lf := u.focusLaid
	if lf.in.laid != u.seq {
		// Not laid out yet, as in a popup still to open.
		lf.waited = true
		return
	}
	u.focusLaid = nil
	if f, ok := lf.in.node.(Focusable); ok && f.Focusable() {
		u.Focus(lf.in.node)
		return
	}
	var walk func(s *state) *state
	walk = func(s *state) *state {
		if s.presence == Exiting || s.laid != u.seq {
			return nil
		}
		if f, ok := s.node.(Focusable); ok && f.Focusable() {
			if _, skip := s.node.(TabSkipper); !skip {
				return s
			}
		}
		for _, k := range s.kids {
			if found := walk(k); found != nil {
				return found
			}
		}
		return nil
	}
	for _, k := range lf.in.kids {
		if first := walk(k); first != nil {
			u.Focus(first.node)
			return
		}
	}
	if !lf.above {
		return
	}
	for s := lf.in.parent; s != nil; s = s.parent {
		if f, ok := s.node.(Focusable); ok && f.Focusable() {
			u.Focus(s.node)
			return
		}
	}
	u.Focus(nil)
}

// Reveal scrolls n into view through every [Revealer] around it, as
// focusing it does, and leaves the keyboard where it is: for a list
// that follows what the user works in, such as a row for the pane in
// front.
//
// It goes by where the next frame lays n out and draws it. A node
// inserted just now, or one that content growing around it moves, is
// brought into view where it lands, and a scroll counts the content
// it gained. A node that goes on growing once revealed, as words
// growing in, is kept in view as it grows, until it keeps its size a
// few frames or the user scrolls or clicks. A container that lays a node out and skips drawing it,
// as widget.VirtualList does outside its view, reveals it by its own
// call, such as VirtualList.ScrollToKey.
func (u *UI) Reveal(n Node) {
	s, ok := u.index[n]
	if !ok {
		return
	}
	if !slices.Contains(u.revealing, s) {
		u.revealing = append(u.revealing, s)
	}
	u.invalid = true
}

// revealDrawn brings into view the nodes [UI.Reveal] named, now the
// frame has laid them out and drawn them. One the frame has yet to lay
// out waits for a frame that does; one it laid out and left undrawn,
// and one that left the tree, are dropped.
func (u *UI) revealDrawn() {
	u.followGrowing()
	if len(u.revealing) == 0 {
		return
	}
	pending := u.revealing
	u.revealing = nil
	for _, s := range pending {
		switch {
		case s.leaving() || u.index[s.node] != s:
		case s.drawn != u.seq && s.laid == u.seq:
			// Laid out and left undrawn, as a virtual list leaves a row
			// outside its view: the container that skipped it reveals
			// it by its own call.
		case s.drawn != u.seq:
			if !slices.Contains(u.revealing, s) {
				u.revealing = append(u.revealing, s)
			}
		default:
			// A scroll it starts is stepped later in the same frame,
			// which keeps the window drawing.
			u.revealState(s)
			u.follow(s)
		}
	}
}

// follow is a node revealed, its size as it was last brought into view,
// and how many frames have drawn it at that size since.
type follow struct {
	s     *state
	size  geom.Size
	still int
}

// followFrames is how many frames a node revealed keeps its size before
// it is no longer kept in view as it grows: a few, so a growth that
// starts a frame or two after the reveal is still followed.
const followFrames = 6

// follow keeps s in view as it grows, from the size it has now.
func (u *UI) follow(s *state) {
	f := follow{s: s, size: s.drawnSize()}
	for i := range u.following {
		if u.following[i].s == s {
			u.following[i] = f
			return
		}
	}
	u.following = append(u.following, f)
}

// followGrowing brings into view again each node revealed in the last
// few frames whose size has changed since, as words growing in it, so
// the view keeps to its end as it grows rather than stopping where it
// ended as it was revealed. One that keeps its size for followFrames
// frames, leaves the tree or is not drawn is let go.
func (u *UI) followGrowing() {
	keep := u.following[:0]
	for _, f := range u.following {
		s := f.s
		if s.leaving() || u.index[s.node] != s || s.drawn != u.seq {
			continue
		}
		if size := s.drawnSize(); size != f.size {
			f.size, f.still = size, 0
			u.revealState(s)
		} else {
			f.still++
			if f.still > followFrames {
				continue
			}
		}
		keep = append(keep, f)
	}
	clear(u.following[len(keep):])
	u.following = keep
}

// revealState asks each [Revealer] above s to bring s into view.
func (u *UI) revealState(s *state) {
	for a := s.parent; a != nil; a = a.parent {
		if r, ok := a.node.(Revealer); ok {
			r.Reveal(u.rectIn(s, a), u)
		}
	}
}

// RevealRect scrolls r, a part of n in n's own space such as one of its rows, into view through every [Revealer]
// around n, as the last frame drew n. It does nothing for a node not drawn yet.
func (u *UI) RevealRect(n Node, r geom.Rect) {
	if u == nil {
		return
	}
	s, ok := u.index[n]
	if !ok || s.drawn == 0 || s.leaving() {
		return
	}
	for a := s.parent; a != nil; a = a.parent {
		if rv, ok := a.node.(Revealer); ok {
			rv.Reveal(u.partIn(s, a, r), u)
		}
	}
	u.invalid = true
}

// rectIn returns s's box, as the last frame drew it, in a's space.
func (u *UI) rectIn(s, a *state) geom.Rect {
	return u.partIn(s, a, geom.Rect{Max: s.drawnSize().Point()})
}

// partIn returns r, in s's space, as the last frame drew s, in a's space.
func (u *UI) partIn(s, a *state, r geom.Rect) geom.Rect {
	inv, ok := a.toWindow.Invert()
	if !ok {
		return geom.Rect{}
	}
	out := geom.Rect{Min: geom.Pt(float32(math.Inf(1)), float32(math.Inf(1))), Max: geom.Pt(float32(math.Inf(-1)), float32(math.Inf(-1)))}
	for _, c := range []geom.Point{r.Min, {X: r.Max.X, Y: r.Min.Y}, {X: r.Min.X, Y: r.Max.Y}, r.Max} {
		flat, ok := a.proj.Unapply(s.screenAt(c))
		if !ok {
			continue
		}
		p := inv.Apply(flat)
		out.Min = geom.Pt(min(out.Min.X, p.X), min(out.Min.Y, p.Y))
		out.Max = geom.Pt(max(out.Max.X, p.X), max(out.Max.Y, p.Y))
	}
	return out
}

// updateHover sends [input.PointerLeave] and [input.PointerEnter] when
// the node under the pointer changes. The pointer is over a node and
// every node around it, so a card lights up while the pointer is over
// a button inside it. Each node the pointer leaves hears so, innermost
// first, and each node it enters hears so, outermost first. While a
// node holds the pointer,
// only it and what is inside it can be hovered, so a drag lights up
// nothing else, and the node learns when the pointer leaves it and
// comes back.
//
// root is the tree of the window the pointer is in. The pointer leaving
// one window clears the hover only when it was in that window, so it
// keeps what it found in the popup it moved into.
func (u *UI) updateHover(root *state, p geom.Point, t time.Time) {
	next := u.hit(root, p)
	if u.capture != nil && (next == nil || !next.within(u.capture)) {
		next = nil
	}
	if next == nil && u.hover != nil && !u.hover.within(root) {
		return
	}
	if next == u.hover {
		return
	}
	prev := u.hover
	u.hover = next
	u.reach(prev)
	u.reach(next)
	for s := prev; s != nil && s.parent != nil && (next == nil || !next.within(s)); s = s.parent {
		u.deliver(s, input.PointerLeave{Time: t})
	}
	var entered []*state
	for s := next; s != nil && s.parent != nil && (prev == nil || !prev.within(s)); s = s.parent {
		entered = append(entered, s)
	}
	for _, s := range slices.Backward(entered) {
		u.deliver(s, input.PointerEnter{Pos: u.local(s, p), Time: t})
	}
	// A claimer the pointer crosses between its claimed part and its
	// children stays hovered, and hears where the pointer went by a
	// move, even when a child takes the moves.
	for _, s := range []*state{prev, next} {
		if prev == nil || next == nil || !prev.within(s) || !next.within(s) {
			continue
		}
		if _, ok := s.node.(PointerClaimer); ok {
			u.deliver(s, input.PointerMove{Pos: u.local(s, p), Time: t})
		}
	}
}

// fingerGone tells the nodes a finger's move last reached that it has gone. A finger
// has no hover, so none hears it enter. But a move reaches them all the same, and a
// node that follows moves, to light the part under the pointer, would stay lit.
func (u *UI) fingerGone(t time.Time) {
	s := u.fingerOn
	u.fingerOn = nil
	for ; s != nil && s.parent != nil; s = s.parent {
		if u.hover != nil && u.hover.within(s) {
			return
		}
		u.deliver(s, input.PointerLeave{Time: t})
	}
}

// dispatchAt finds the topmost node under p and offers it the event
// built by mk, with the position translated into that node's space. A
// node that declines it passes the event on to its ancestors. It
// returns the node that took the event, or nil.
func (u *UI) dispatchAt(root *state, p geom.Point, mk func(local geom.Point) input.Event) *state {
	return u.dispatchTouch(root, p, mk, false)
}

// dispatchTouch is dispatchAt, which stops at a node holding a finger
// when touch says the event is a touch pointer's: the nodes inside it
// may take the event, and it and those around it hear the finger as
// [input.Finger] alone.
func (u *UI) dispatchTouch(root *state, p geom.Point, mk func(local geom.Point) input.Event, touch bool) *state {
	return u.dispatchUntil(root, p, mk, func(s *state) bool { return touch && u.holdsFinger(s) })
}

// dispatchPress is dispatchTouch for a press, which stops as well at a
// node another finger holds that takes no more than one.
func (u *UI) dispatchPress(root *state, p geom.Point, mk func(local geom.Point) input.Event, touch bool) *state {
	return u.dispatchUntil(root, p, mk, func(s *state) bool {
		if u.heldByOther(s) {
			u.pressStopped = true
			return true
		}
		return touch && u.holdsFinger(s)
	})
}

// dispatchUntil is dispatchAt, which stops at a node stop names.
func (u *UI) dispatchUntil(root *state, p geom.Point, mk func(local geom.Point) input.Event, stop func(*state) bool) *state {
	return u.dispatchFrom(u.hit(root, p), p, mk, stop)
}

// dispatchFrom is dispatchUntil from s up, whatever lies under p.
func (u *UI) dispatchFrom(s *state, p geom.Point, mk func(local geom.Point) input.Event, stop func(*state) bool) *state {
	for ; s != nil; s = s.parent {
		if stop(s) {
			return nil
		}
		if h, ok := s.node.(Handler); ok {
			var took bool
			u.on(s, func() { took = h.Handle(mk(u.local(s, p)), u) })
			if took {
				return s
			}
		}
	}
	return nil
}

// fingerScroll hands a scroll of t, a finger that scrolls, on: to what is
// under the point the finger landed on, as any scroll, while what took the
// finger's latest scroll is there; to that node, wherever it has gone, once
// it has moved or been covered from under the point. A swiped card keeps
// the finger's scrolls as it slides from under where the finger landed. A
// node round it that claims the point (see [PointerClaimer]) takes them
// before it, and one that declines them hands them on to those round it,
// as anywhere. A node gone from the tree, or hidden, keeps nothing.
//
// Only the nodes round the one that took the scroll may claim it then: a
// claimer elsewhere under the landing point, as a page beside a card that
// lies over the whole window, has to wait for the next finger.
func (u *UI) fingerScroll(t *touchPress, root *state, p geom.Point, mk func(local geom.Point) input.Event) {
	t.under = u.landedIn(root, t.start, t.took, t.under)
	if s := t.took; s != nil && u.shownStill(s) {
		if hit := u.hit(root, p); hit == nil || !hit.within(s) {
			if got := u.dispatchFrom(u.claimedAbove(s, p), p, mk, u.holdsFinger); got != nil {
				t.took = got
			}
			return
		}
	}
	if got := u.dispatchTouch(root, p, mk, true); got != nil {
		t.took = got
	}
}

// flingScroll hands on a scroll of fling f: to what took the finger's
// latest scroll, wherever it is now, and from it up through the nodes round it, as
// a list in a list that reaches its end hands the rest to the list round
// it. A node round it that claims the point takes it first. Where none of
// them takes it, or what took the scroll has gone or been hidden, the
// fling ends: it never goes to what lies under where the finger landed,
// as the page behind a card swiped aside.
//
// A node that lay under the landing point when it went, as a list a page
// builds again with more rows, at the same offset, hands the fling on to
// what replaced it there: what lies under the point takes it, as any
// scroll, and keeps the rest. Where that is not laid out yet, the step
// waits a frame for it. A node that slid from under the point first, as
// a card swiped away and then taken out, still ends its fling.
func (u *UI) flingScroll(f *touchFling, root *state, e input.Scroll, mk func(local geom.Point) input.Event) {
	p, s := e.Pos, f.took
	switch {
	case u.shownStill(s):
		f.under = u.landedIn(root, p, s, f.under)
		if u.dispatchFrom(u.claimedAbove(s, p), p, mk, u.holdsFinger) != nil {
			return
		}
	case f.under && (u.index[s.node] != s || s.leaving()):
		if got := u.dispatchTouch(root, p, mk, true); got != nil {
			f.took, f.held = got, false
			return
		}
		if !f.held {
			f.held, f.owed = true, e.Delta
			return
		}
	}
	if u.fling == f {
		u.fling = nil
	}
}

// landedIn reports whether s, while it shows, lies under p, the point a
// finger landed on, and was where s shows no longer.
func (u *UI) landedIn(root *state, p geom.Point, s *state, was bool) bool {
	if s == nil || !u.shownStill(s) {
		return was
	}
	hit := u.hit(root, p)
	return hit != nil && hit.within(s)
}

// fingerScrollEnd hands on the end of a finger's scroll: to what is under
// the point the finger landed on, up through what is round it, as any
// event; and, where that passed it by, to what took the finger's latest
// scroll and what is round it, so a node that followed the finger from
// under that point settles all the same.
func (u *UI) fingerScrollEnd(root *state, e input.ScrollEnd) {
	mk := func(local geom.Point) input.Event { return input.ScrollEnd{Pos: local, Time: e.Time, Off: e.Off} }
	var offered []*state
	if got := u.dispatchTouch(root, e.Pos, mk, true); got != nil {
		return
	}
	for s := u.hit(root, e.Pos); s != nil; s = s.parent {
		offered = append(offered, s)
	}
	t := u.ending
	if t == nil || t.took == nil || !u.shownStill(t.took) || slices.Contains(offered, t.took) {
		return
	}
	for s := t.took; s != nil && !slices.Contains(offered, s); s = s.parent {
		if u.holdsFinger(s) {
			return
		}
		if h, ok := s.node.(Handler); ok {
			var took bool
			u.on(s, func() { took = h.Handle(mk(u.local(s, e.Pos)), u) })
			if took {
				return
			}
		}
	}
}

// claimedAbove returns the outermost node round s that claims p, a point
// in window space, from those inside it (see [PointerClaimer]), or s.
func (u *UI) claimedAbove(s *state, p geom.Point) *state {
	from := s
	for a := s.parent; a != nil; a = a.parent {
		if c, ok := a.node.(PointerClaimer); ok && c.ClaimsPointer(u.local(a, p)) {
			from = a
		}
	}
	return from
}

// shownStill reports whether s is still in the tree, not on its way out,
// and drawn in the last frame: a node taken out or hidden keeps no finger.
func (u *UI) shownStill(s *state) bool {
	return u.index[s.node] == s && !s.leaving() && s.drawn == u.seq
}

// bubble offers e to s and then to each of its ancestors, and reports
// whether one took it.
func (u *UI) bubble(s *state, e input.Event) bool { return u.bubbleTo(s, e, nil) }

// bubbleTo is bubble stopping at top, which is the last node offered e;
// a nil top goes all the way up.
func (u *UI) bubbleTo(s *state, e input.Event, top *state) bool {
	for ; s != nil; s = s.parent {
		if top != nil && s == top.parent {
			return false
		}
		if h, ok := s.node.(Handler); ok {
			var took bool
			u.on(s, func() { took = h.Handle(e, u) })
			if took {
				return true
			}
		}
	}
	return false
}

// tellViews hands e to each view mounted at the root that bubbling it
// up from start did not pass, so every view in the window hears it
// once. A view on its way out hears nothing.
func (u *UI) tellViews(start *state, e input.Event) {
	for _, k := range u.viewsPast(start) {
		u.deliver(k, e)
	}
}

// viewsPast returns the views mounted at the root that bubbling up from
// start does not pass, leaving out those on their way out.
func (u *UI) viewsPast(start *state) []*state {
	passed := map[*state]bool{}
	for s := start; s != nil; s = s.parent {
		passed[s] = true
	}
	var views []*state
	for _, k := range u.appRoot().kids {
		if !passed[k] && k.presence != Exiting {
			views = append(views, k)
		}
	}
	return views
}

// offerOpened offers the files waiting for a node, oldest first. The
// first that no node takes stays, with those behind it, for the next
// frame.
func (u *UI) offerOpened() {
	for len(u.opened) > 0 && u.offerFiles(u.opened[0]) {
		u.opened = u.opened[1:]
		u.invalid, u.calm, u.apart, u.moved = true, false, false, false
	}
}

// offerFiles offers e to the focused node and up from it, then to each
// view mounted at the root it did not pass, until one takes it.
func (u *UI) offerFiles(e input.Event) bool {
	target := u.focus
	if target == nil {
		target = u.appRoot()
	}
	if u.bubble(target, e) {
		return true
	}
	for _, k := range u.viewsPast(target) {
		if u.bubbleTo(k, e, k) {
			return true
		}
	}
	return false
}

// deliver hands e to exactly one node and stops there. Enter, leave and
// focus changes concern a specific node, so they skip the bubbling that
// region events get.
func (u *UI) deliver(s *state, e input.Event) {
	if h, ok := s.node.(Handler); ok {
		u.on(s, func() { h.Handle(e, u) })
	}
}

// hit finds the topmost node under p, a point in window space.
//
// Each node is tested where the last frame drew it, through the
// transform it was painted under, so a scaled dialog or a panel sliding
// in takes clicks where it appears. The part of a node a clipping layer
// hides takes none, and neither does a node that frame left unpainted.
//
// Children are tested last-first because the last child painted is the
// one on top. A [PointerClaimer] keeps the points it claims from its
// children. Exiting nodes are skipped, so a click aimed at what lies
// behind a fading dialog reaches it.
func (u *UI) hit(s *state, p geom.Point) *state {
	at := u.hitBox(s, p)
	reach := u.byFinger && u.touchReach > 0
	if u.overhang <= 0 && !reach {
		return at
	}
	from := at
	if from == nil {
		from = s
	}
	if c, ok := from.node.(PointerClaimer); ok && from != s && c.ClaimsPointer(u.local(from, p)) {
		return at
	}
	if u.overhang > 0 {
		if o := u.overhangAt(from, p); o != nil {
			return o
		}
	}
	if reach {
		if o, _ := u.touchReachAt(from, p); o != nil {
			return o
		}
	}
	return at
}

// hitBox is hit by the nodes' boxes alone.
func (u *UI) hitBox(s *state, p geom.Point) *state {
	for _, k := range slices.Backward(s.kids) {
		if k.presence == Exiting || k.drawn != u.seq {
			continue
		}
		local := u.local(k, p)
		if !(geom.Rect{Max: k.drawnSize().Point()}).Contains(local) || !k.clip.Contains(p) {
			continue
		}
		if c, ok := k.node.(TouchClaimer); ok && u.byFinger && c.ClaimsTouch(local) {
			return k
		}
		if sh, ok := k.node.(Shaped); ok && !sh.Covers(local) {
			continue
		}
		if card, ok := popupCard(k); ok && !card.Contains(local) {
			// A popup's shadow, which its window does not take the pointer on
			continue
		}
		if c, ok := k.node.(PointerClaimer); ok && c.ClaimsPointer(local) {
			return k
		}
		if deep := u.hitBox(k, p); deep != nil {
			return deep
		}
		return k
	}
	if s.parent == nil {
		return nil
	}
	return s
}

// overhangAt finds the topmost [Overhanger] below s whose overhang holds p, a point in window space, looking only
// inside the nodes whose box, grown by the most any overhang reaches, holds p. s is the node the boxes alone put
// under p, so a node it finds lies under no other node's box there.
func (u *UI) overhangAt(s *state, p geom.Point) *state {
	for _, k := range slices.Backward(s.kids) {
		if k.presence == Exiting || k.drawn != u.seq || !k.clip.Contains(p) {
			continue
		}
		local := u.local(k, p)
		box := geom.Rect{Max: k.drawnSize().Point()}
		if !box.Inset(geom.Uniform(-u.overhang)).Contains(local) {
			continue
		}
		if deep := u.overhangAt(k, p); deep != nil {
			return deep
		}
		if o, ok := k.node.(Overhanger); ok {
			in := o.Overhang()
			if box.Inset(geom.Insets{Top: -in.Top, Right: -in.Right, Bottom: -in.Bottom, Left: -in.Left}).Contains(local) {
				return k
			}
		}
	}
	return nil
}

// touchReachAt finds the [TouchReacher] below s nearest p, a point in window space, whose reach holds p, and how far p
// is from its box, as overhangAt finds an overhang.
func (u *UI) touchReachAt(s *state, p geom.Point) (best *state, far float32) {
	far = float32(math.Inf(1))
	for _, k := range slices.Backward(s.kids) {
		if k.presence == Exiting || k.drawn != u.seq || !k.clip.Contains(p) {
			continue
		}
		local := u.local(k, p)
		box := geom.Rect{Max: k.drawnSize().Point()}
		if !box.Inset(geom.Uniform(-u.touchReach)).Contains(local) {
			continue
		}
		if deep, d := u.touchReachAt(k, p); deep != nil && d < far {
			best, far = deep, d
		}
		r, ok := k.node.(TouchReacher)
		if !ok {
			continue
		}
		in := r.TouchReach()
		if !box.Inset(geom.Insets{Top: -in.Top, Right: -in.Right, Bottom: -in.Bottom, Left: -in.Left}).Contains(local) {
			continue
		}
		dx := max(box.Min.X-local.X, local.X-box.Max.X, 0)
		dy := max(box.Min.Y-local.Y, local.Y-box.Max.Y, 0)
		if d := float32(math.Hypot(float64(dx), float64(dy))); d < far {
			best, far = k, d
		}
	}
	return best, far
}

// noteTouchReach widens how far past a box hit testing looks for a [TouchReacher] to a finger's press.
func (u *UI) noteTouchReach(in geom.Insets) {
	u.touchReach = max(u.touchReach, in.Top, in.Right, in.Bottom, in.Left)
}

// isTouch reports whether ev is a finger's.
func isTouch(ev any) bool {
	switch e := ev.(type) {
	case input.PointerDown:
		return e.Touch
	case input.PointerMove:
		return e.Touch
	case input.PointerUp:
		return e.Touch
	}
	return false
}

// noteOverhang widens how far past a box hit testing looks for an [Overhanger] to hold in.
func (u *UI) noteOverhang(in geom.Insets) {
	u.overhang = max(u.overhang, in.Top, in.Right, in.Bottom, in.Left)
}

// local converts a point in window space into s's own space, through
// the transform s was last painted under and any tilt round it. A node
// drawn with no area, scaled to zero, or tilted to show its back where
// it is one-sided, maps every point far outside itself.
func (u *UI) local(s *state, p geom.Point) geom.Point { return toLocal(s, p, s.proj.Unapply) }

// localHeld is local for a node that holds the pointer, as through a
// drag. Past the horizon of a layer tilted round it, the point stays on
// the layer, far out the way the pointer went, so what follows the
// pointer runs to its end rather than jumping off to no place.
func (u *UI) localHeld(s *state, p geom.Point) geom.Point {
	return toLocal(s, p, s.proj.UnapplyNear)
}

// toLocal is p in s's own space, taken back through the tilts round s
// by unapply.
func toLocal(s *state, p geom.Point, unapply func(geom.Point) (geom.Point, bool)) geom.Point {
	inv, ok := s.toWindow.Invert()
	flat, shown := unapply(p)
	if !ok || !shown {
		inf := float32(math.Inf(1))
		return geom.Pt(inf, inf)
	}
	return inv.Apply(flat)
}

// hoverAgain finds what the pointer rests over in the frame just drawn.
// What is under a still pointer moves as the window zooms, a list
// scrolls or tiles spring to new places, and hover and the pointer's
// shape follow it, as they would a move.
//
// A node that tracks the part under the pointer itself, such as a grid
// of tiles, hears of it by a move: when the point under the pointer is
// another in the node's space than the last move gave it, the move is
// given again, at the point it now is.
func (u *UI) hoverAgain(now time.Time) {
	if !u.pointerIn || u.drag != nil {
		return
	}
	u.updateHover(u.root, u.pointer, now)
	u.shapePointer(u.root, u.pointer)
	if u.capture != nil || u.hover == nil {
		return
	}
	if u.hover == u.movedOn && u.local(u.hover, u.pointer) == u.movedTo {
		return
	}
	mods := u.movedMods
	pointerf("move to %.1f,%.1f again, as what is under the pointer moved", u.pointer.X, u.pointer.Y)
	u.dispatchAt(u.root, u.pointer, func(local geom.Point) input.Event {
		return input.PointerMove{Pos: local, Mods: mods, Time: now}
	})
	u.movedAt(mods)
}

// pointerDebug is set by GUNIM_DEBUG_POINTER=1, which logs to standard error the moves the engine makes up or
// leaves alone, beside the ones the driver logs, to find where the pointer goes astray.
var pointerDebug = os.Getenv("GUNIM_DEBUG_POINTER") == "1"

// pointerf logs one line about the pointer, under GUNIM_DEBUG_POINTER=1.
// nodeName names the node of s for a log, by its type: "none" for no
// node.
func nodeName(s *state) string {
	if s == nil || s.node == nil {
		return "none"
	}
	return fmt.Sprintf("%T", s.node)
}

// chainAt names the nodes under p, from the topmost up, for a log.
func (u *UI) chainAt(root *state, p geom.Point) string {
	var names []string
	for s := u.hit(root, p); s != nil && len(names) < 8; s = s.parent {
		names = append(names, nodeName(s))
	}
	if len(names) == 0 {
		return "nothing"
	}
	return strings.Join(names, " < ")
}

// rootName says which of the window's trees root is, for a log.
func (u *UI) rootName(root *state) string {
	if root == u.root {
		return "window"
	}
	return "popup"
}

func pointerf(format string, args ...any) {
	if pointerDebug {
		fmt.Fprintf(os.Stderr, "gunim pointer engine %s: %s\n", time.Now().Format("15:04:05.000"), fmt.Sprintf(format, args...))
	}
}

// movedAt notes where the pointer's last move landed, for hoverAgain.
func (u *UI) movedAt(mods input.Mods) {
	u.movedOn, u.movedMods = u.hover, mods
	if u.hover != nil {
		u.movedTo = u.local(u.hover, u.pointer)
	}
}

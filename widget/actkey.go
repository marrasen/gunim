package widget

import "github.com/marrasen/gunim/input"

// ActKey follows the keys that work a control, by the rule every control in this package keeps: Enter acts as it
// goes down, and Space as it comes back up, as on Windows and in a browser. A key held down acts once: its repeats
// are taken and do nothing. A control outside this package keeps one and passes it each event, as plugui's Power
// does, and shows itself pressed while [ActKey.Held] says Space is down.
type ActKey struct {
	spaceDown bool
}

// Follow takes e for a control that acts on Space, and on Enter too where enter is set. act says the control acts
// now, and took that e was such a key, for the control to take. The keyboard leaving while Space is down ends the
// press, and nothing acts: the control losing focus, or the window losing the keyboard, whose drivers then let go of
// every key held. Enter acting while Space is down ends the Space press too, so the gesture acts once. Pass every
// event, so Follow hears the keyboard leave, and call [ActKey.Drop] where the control acts some other way, as by a
// click.
func (k *ActKey) Follow(e input.Event, enter bool) (act, took bool) {
	switch e := e.(type) {
	case input.KeyPress:
		switch {
		case e.Key == input.KeySpace:
			if !e.Repeat {
				k.spaceDown = true
			}
			return false, true
		case enter && (e.Key == input.KeyEnter || e.Key == input.KeyKPEnter):
			if e.Repeat {
				return false, true
			}
			k.spaceDown = false
			return true, true
		}
	case input.KeyRelease:
		if e.Key == input.KeySpace && k.spaceDown {
			k.spaceDown = false
			return true, true
		}
	case input.FocusLost, input.WindowFocusLost:
		k.spaceDown = false
	}
	return false, false
}

// Held reports whether Space is down on the control.
func (k *ActKey) Held() bool { return k.spaceDown }

// Drop ends a press by Space, with nothing acting, as when the control turns disabled or acts by a click.
func (k *ActKey) Drop() { k.spaceDown = false }

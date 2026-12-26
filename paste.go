package gunim

import "github.com/marrasen/gunim/driver"

// newPasteField makes the field [UI.Paste] opens where the program can't read the clipboard, or is nil; see
// RegisterPasteField.
var newPasteField func(u *UI, got func(text string, u *UI)) Node

// RegisterPasteField sets what [UI.Paste] opens where the program can't read the clipboard, as on a page a browser
// serves without HTTPS: a node laid over the whole window, which holds a field the user pastes into with the system's
// own menu or keys. It calls got with what they pasted, and takes itself out of the tree as it is done or cancelled.
// Package widget registers its own as it is imported. Without one, [UI.Paste] hands on the clipboard's error.
func RegisterPasteField(maker func(u *UI, got func(text string, u *UI)) Node) { newPasteField = maker }

// startPaste readies the window for [UI.Paste] to open a field over it, where the program can't read the clipboard:
// the frame at the top of its tree, which holds what the engine lays over the window.
func (u *UI) startPaste() {
	if u.pastesByHand() {
		u.windowFrame()
	}
}

// pastesByHand reports whether a paste the user asks for needs a field to paste into.
func (u *UI) pastesByHand() bool {
	sc, ok := u.w.dw.(driver.SealedClipboard)
	return ok && newPasteField != nil && sc.ClipboardSealed()
}

// Paste hands fn the text on the clipboard, for a paste the user asks for by a button or a menu.
//
// Where the program can read the clipboard, fn runs before Paste returns, with what [UI.ReadClipboard] returns. Where
// it can't, as on a page a browser serves without HTTPS, a field opens over the window for the user to paste into
// with the system's own menu or keys, and fn runs as they do, with what they pasted. The field closes then, and the
// keyboard goes back to where it was. Cancelled, by Cancel, Escape or a tap outside, fn never runs. A second Paste
// while the field is open puts its fn in place of the first's.
//
// A paste key in a text field is the platform's, which pastes with no field: Paste is for what the program pastes
// itself.
func (u *UI) Paste(fn func(text string, err error, u *UI)) {
	s, err := u.w.dw.Clipboard()
	if err == nil || !u.pastesByHand() {
		fn(s, err, u)
		return
	}
	if u.pasting != nil {
		u.Remove(u.pasting)
	}
	var n Node
	n = newPasteField(u, func(text string, u *UI) {
		if u.pasting == n {
			u.pasting = nil
		}
		fn(text, nil, u)
	})
	u.pasting = n
	u.Insert(u.windowFrame(), n)
}

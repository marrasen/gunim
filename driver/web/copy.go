//go:build js && wasm

package web

import (
	"errors"
	"syscall/js"
	"time"
	"unicode/utf16"
)

// A page a browser serves without HTTPS has no navigator.clipboard: the browser trusts only a secure page with the
// clipboard's own interface. Such a page can still copy with document.execCommand("copy"), as the browser runs it
// only while it handles the user's own click or key, and the user can paste into a field with the browser's menu. This
// file does the first, and the field [gunim.UI.Paste] opens does the second.
//
// gunim handles input in time for the command: a listener hands the event to the window, and Go runs every goroutine
// until all are idle before it hands back to the browser. So a button's OnClick, a menu's pick and a key's copy run
// while the browser is still handling the event that made them, and the event is window.event then.

// errCopyRefused is the error of a copy the browser refused: on a page without HTTPS it copies only in a click or a
// key of the user's.
var errCopyRefused = errors.New("web: the browser copies only as the user clicks or presses a key, on a page without HTTPS")

// clickWait is how long a copy the browser refused as a press is let go waits for the click that follows it, which a
// browser may allow where it allows no pointerup.
var clickWait = 500 * time.Millisecond

// sealed reports whether the browser keeps the clipboard's own interface from the page, as from one without HTTPS.
func sealed(method string) bool {
	c := js.Global().Get("navigator").Get("clipboard")
	return c.IsUndefined() || c.IsNull() || c.Get(method).IsUndefined()
}

// ClipboardSealed implements [driver.SealedClipboard]: a page the browser gives no navigator.clipboard.readText, as
// one served without HTTPS, can't read the clipboard, and the user pastes into a field there.
func (w *Window) ClipboardSealed() bool { return sealed("readText") }

// copyByCommand puts s on the clipboard with the browser's copy command. The browser runs it while it handles a click
// or a key of the user's, and refuses it otherwise. A press let go may not be enough, where the click that follows is:
// the copy then waits for that click, a moment at most.
func (d *Driver) copyByCommand(s string) error {
	if d.execCopy(s) {
		return nil
	}
	if ev := js.Global().Get("event"); !ev.Truthy() || ev.Get("type").String() != "pointerup" {
		return errCopyRefused
	}
	done := make(chan bool, 1)
	d.mu.Lock()
	d.copyOnClick = &pendingCopy{text: s, done: done}
	d.mu.Unlock()
	t := time.NewTimer(clickWait)
	defer t.Stop()
	select {
	case ok := <-done:
		if ok {
			return nil
		}
	case <-t.C:
		d.mu.Lock()
		d.copyOnClick = nil
		d.mu.Unlock()
	}
	return errCopyRefused
}

// pendingCopy is a copy waiting for the click after a press, which the browser may allow it in.
type pendingCopy struct {
	text string
	done chan bool
}

// clicked copies what waits for a click, as the browser handles the click.
func (d *Driver) clicked() {
	d.mu.Lock()
	p := d.copyOnClick
	d.copyOnClick = nil
	d.mu.Unlock()
	if p != nil {
		p.done <- d.execCopy(p.text)
	}
}

// execCopy runs the browser's copy command for s, and reports whether the browser copied. The command copies the
// selection, and fires a copy event first, whose clipboardData the page may fill in its place: that puts s on the
// clipboard, and the focus, the selection and the page stay as they are, so a phone's keyboard stays up. A browser
// that fires no copy event with nothing selected, as Safari, copies s from a hidden field instead, while it handles
// an event of the user's: elsewhere it refuses that too.
func (d *Driver) execCopy(s string) bool {
	if fired, ok := copyFromEvent(s); fired || !inUserEvent() {
		return ok
	}
	return d.copyFromField(s)
}

// inUserEvent reports whether the browser is handling an event of the user's just now.
func inUserEvent() bool {
	ev := js.Global().Get("event")
	return ev.Truthy() && ev.Get("isTrusted").Truthy()
}

// copyFromEvent puts s on the clipboard through the copy event the browser's copy command fires. It reports whether
// the browser fired the event, and whether it copied.
func copyFromEvent(s string) (fired, ok bool) {
	if copyByFieldOnly {
		return false, false
	}
	win, doc := js.Global(), js.Global().Get("document")
	filled := false
	fill := js.FuncOf(func(_ js.Value, a []js.Value) any {
		e := a[0]
		fired = true
		data := e.Get("clipboardData")
		if !data.Truthy() {
			return nil
		}
		if _, err := call(data, "setData", "text/plain", s); err != nil {
			return nil
		}
		filled = true
		// Nothing else hears it: the secret mirror keeps its own text off the clipboard, which this is not.
		e.Call("preventDefault")
		e.Call("stopImmediatePropagation")
		return nil
	})
	defer fill.Release()
	opts := map[string]any{"capture": true}
	win.Call("addEventListener", "copy", fill, opts)
	done, err := call(doc, "execCommand", "copy")
	win.Call("removeEventListener", "copy", fill, opts)
	return fired, err == nil && filled && done.Truthy()
}

// copyByFieldOnly has execCopy go straight to the hidden field, for a test of it in a browser that fires the event.
var copyByFieldOnly = false

// copyFromField puts s on the clipboard from a hidden field that holds it, selected, and reports whether the browser
// copied. The focus, its field's selection and the page's scroll go back to what they were after.
func (d *Driver) copyFromField(s string) bool {
	win, doc := js.Global(), js.Global().Get("document")
	body := doc.Get("body")
	if !body.Truthy() {
		return false
	}
	was := doc.Get("activeElement")
	var start, end js.Value
	direction := js.Undefined()
	if was.Truthy() && was.Get("setSelectionRange").Truthy() {
		start, end, direction = was.Get("selectionStart"), was.Get("selectionEnd"), was.Get("selectionDirection")
	}
	x, y := win.Get("scrollX"), win.Get("scrollY")
	field := doc.Call("createElement", "textarea")
	for k, v := range map[string]string{
		"position": "fixed", "left": "0", "top": "0", "width": "1px", "height": "1px",
		"opacity": "0", "border": "0", "padding": "0", "pointerEvents": "none",
	} {
		field.Get("style").Set(k, v)
	}
	// Read-only, so a phone shows no keyboard for it.
	field.Call("setAttribute", "readonly", "")
	field.Call("setAttribute", "aria-hidden", "true")
	field.Set("value", s)
	body.Call("appendChild", field)
	d.movingFocus = true
	field.Call("focus", map[string]any{"preventScroll": true})
	field.Call("setSelectionRange", 0, len(utf16.Encode([]rune(s))))
	ok, err := call(doc, "execCommand", "copy")
	field.Call("remove")
	if was.Truthy() && !was.Equal(body) {
		was.Call("focus", map[string]any{"preventScroll": true})
		if start.Type() == js.TypeNumber {
			_, _ = call(was, "setSelectionRange", start, end, direction)
		}
	}
	d.movingFocus = false
	if win.Get("scrollX").Float() != x.Float() || win.Get("scrollY").Float() != y.Float() {
		win.Call("scrollTo", x, y)
	}
	return err == nil && ok.Truthy()
}

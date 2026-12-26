//go:build js && wasm

package web

import "strconv"

// The mirror lies over a field whose text state asks for the system's menu ([input.TextState.SystemMenu]), as the field
// gunim's Paste opens on a page that can't read the clipboard. There a long press or a right click is the browser's,
// on a real field, and brings up its own menu with Paste, which pastes into the mirror. The mirror's text and caret
// are clear there, so what shows is the node gunim draws under it.

// overlay is how the mirror is styled while it lies over a field, and mirrorStyle how it is otherwise.
var (
	overlay = map[string]string{
		"opacity": "1", "pointerEvents": "auto", "color": "transparent", "background": "transparent",
		"caretColor": "transparent", "outline": "none", "zIndex": "2147483646", "fontSize": "16px",
	}
	mirrorStyle = map[string]string{
		"opacity": "0", "pointerEvents": "none", "color": "", "background": "", "caretColor": "", "outline": "",
		"zIndex": "", "fontSize": "", "width": "1px", "height": "1px",
	}
)

// layMirror lays the plain mirror over the field that takes text, where its state asks for the system's menu, and
// takes it back to its place out of sight otherwise.
func (d *Driver) layMirror() {
	d.mu.Lock()
	w := d.typing
	want := w != nil && w.state != nil && w.state.SystemMenu && !w.state.Secret && !w.textBox.Empty()
	var name string
	var left, top, width, height float64
	if want {
		box := w.textBox.Add(w.rectLocked().Min)
		left, top = float64(box.Min.X), float64(box.Min.Y)
		width, height = float64(box.Size().W), float64(box.Size().H)
		name = w.state.Name
	}
	was := d.overlaid
	d.overlaid = want
	d.mu.Unlock()
	el := d.plain
	style := el.Get("style")
	px := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) + "px" }
	if !want {
		if was {
			for k, v := range mirrorStyle {
				style.Set(k, v)
			}
			el.Call("setAttribute", "aria-hidden", "true")
			el.Call("removeAttribute", "aria-label")
		}
		return
	}
	if !was {
		for k, v := range overlay {
			style.Set(k, v)
		}
		// A screen reader that reads the page finds the field.
		el.Call("removeAttribute", "aria-hidden")
	}
	if name != "" {
		el.Call("setAttribute", "aria-label", name)
	} else {
		el.Call("removeAttribute", "aria-label")
	}
	cr := d.canvas.Call("getBoundingClientRect")
	style.Set("left", px(cr.Get("left").Float()+left))
	style.Set("top", px(cr.Get("top").Float()+top))
	style.Set("width", px(width))
	style.Set("height", px(height))
}

// mirrorOverlaid reports whether the mirror lies over a field, which keeps its place there.
func (d *Driver) mirrorOverlaid() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.overlaid
}

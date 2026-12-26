//go:build js && wasm

package web

import (
	"strconv"
	"strings"
	"syscall/js"
	"testing"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
)

// A page with navigator.clipboard copies through it, as before, and never runs the copy command. It can read the
// clipboard, so a paste needs no field. One without it can't.
func TestASecurePageCopiesAsBefore(t *testing.T) {
	_, w := testWindow(t)
	nav, doc := js.Global().Get("navigator"), js.Global().Get("document")
	var wrote []string
	write := js.FuncOf(func(_ js.Value, a []js.Value) any {
		wrote = append(wrote, a[0].String())
		return js.Global().Get("Promise").Call("resolve")
	})
	defer write.Release()
	read := js.FuncOf(func(js.Value, []js.Value) any { return js.Global().Get("Promise").Call("resolve", "read") })
	defer read.Release()
	commands := 0
	command := js.FuncOf(func(js.Value, []js.Value) any { commands++; return false })
	defer command.Release()
	defer define(doc, "execCommand", command.Value)()
	restore := define(nav, "clipboard", js.ValueOf(map[string]any{"readText": read, "writeText": write}))
	defer restore()
	if w.ClipboardSealed() {
		t.Fatal("a page with navigator.clipboard counts as sealed")
	}
	if err := w.SetClipboard("secure"); err != nil {
		t.Fatal(err)
	}
	if len(wrote) != 1 || wrote[0] != "secure" || commands != 0 {
		t.Fatalf("the copy wrote %q and ran the copy command %d times", wrote, commands)
	}
	define(nav, "clipboard", js.Undefined())
	if !w.ClipboardSealed() {
		t.Fatal("a page with no navigator.clipboard counts as one that reads it")
	}
	// Outside any event of the user's the command is refused, and no field takes the focus for it.
	before := doc.Get("activeElement")
	if err := w.SetClipboard("refused"); err == nil {
		t.Fatal("a refused copy says nothing of it")
	}
	if commands != 1 || !doc.Get("activeElement").Equal(before) {
		t.Fatalf("the refused copy ran the command %d times, and moved the focus", commands)
	}
}

// The mirror lies over a field whose state asks for the system's menu, clear, taking presses, and named for a screen
// reader, and goes back out of sight as the state stops asking, as typing ends, and for a secret.
func TestTheMirrorLiesOverAFieldForTheSystemsMenu(t *testing.T) {
	d, w := testWindow(t)
	w.SetTextInput(true)
	defer w.SetTextInput(false)
	m := d.plain
	style := m.Get("style")
	px := func(name string) float64 {
		v, _ := strconv.ParseFloat(strings.TrimSuffix(style.Get(name).String(), "px"), 64)
		return v
	}
	c := d.canvas.Call("getBoundingClientRect")
	lies := func() bool { return style.Get("pointerEvents").String() == "auto" }
	w.SetTextState(&input.TextState{SystemMenu: true, Name: "Paste here"}, 0)
	w.SetTextBox(geom.Rect{Min: geom.Pt(10, 20), Max: geom.Pt(210, 80)})
	if !lies() || style.Get("opacity").String() != "1" || style.Get("color").String() != "transparent" {
		t.Fatalf("the mirror is styled %q", style.Get("cssText"))
	}
	if px("left") != c.Get("left").Float()+10 || px("top") != c.Get("top").Float()+20 || px("width") != 200 || px("height") != 60 {
		t.Fatalf("the mirror lies at %q", style.Get("cssText"))
	}
	if m.Call("getAttribute", "aria-label").String() != "Paste here" || m.Call("hasAttribute", "aria-hidden").Bool() {
		t.Fatal("the mirror over the field is not named for a screen reader")
	}
	w.SetTextCaret(geom.Rect{Min: geom.Pt(100, 100), Max: geom.Pt(101, 116)})
	if px("left") != c.Get("left").Float()+10 {
		t.Fatal("the caret moved the mirror off the field")
	}
	w.SetTextState(&input.TextState{SystemMenu: true, Secret: true}, 0)
	if lies() {
		t.Fatal("the plain mirror lies over a secret")
	}
	w.SetTextState(&input.TextState{SystemMenu: true}, 0)
	if !lies() {
		t.Fatal("the mirror came back over the field")
	}
	w.SetTextState(&input.TextState{}, 0)
	if lies() || style.Get("opacity").String() != "0" || style.Get("width").String() != "1px" || !m.Call("hasAttribute", "aria-hidden").Bool() {
		t.Fatalf("the mirror stays over a plain field: %q", style.Get("cssText"))
	}
	w.SetTextState(&input.TextState{SystemMenu: true}, 0)
	w.SetTextInput(false)
	if lies() {
		t.Fatal("the mirror stays over the field as typing ends")
	}
}

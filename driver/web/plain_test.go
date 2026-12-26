//go:build js && wasm

package web_test

import (
	"context"
	"strings"
	"syscall/js"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/driver/web"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/widget"
)

// The tests named TestPlain run on a page a browser serves over plain HTTP under a name that is no secure context,
// as a phone's page in a tunnel: tools/webtest serves them as http://phone.test. Such a page has no
// navigator.clipboard. They need the runner's real clicks, taps and keys, and its reads of the browser's clipboard, and
// skip without it.

// plainPage fails the test on a page the browser counts as secure, and skips it without the runner.
func plainPage(t *testing.T) js.Value {
	t.Helper()
	if js.Global().Get("isSecureContext").Bool() || js.Global().Get("navigator").Get("clipboard").Truthy() {
		t.Fatal("the page is a secure context, with navigator.clipboard: open it as http://phone.test, not 127.0.0.1")
	}
	h := js.Global().Get("webtest")
	if !h.Truthy() {
		t.Skip("no test runner to click, tap and read the clipboard")
	}
	return h
}

// ask asks the runner for what, and returns its answer.
func ask(t *testing.T, what string, params any) js.Value {
	t.Helper()
	done := make(chan js.Value, 1)
	then := js.FuncOf(func(_ js.Value, a []js.Value) any { done <- a[0]; return nil })
	defer then.Release()
	js.Global().Get("webtest").Call("ask", what, params).Call("then", then)
	select {
	case v := <-done:
		if e := v.Get("error"); e.Truthy() {
			t.Fatalf("the runner could not %s: %s", what, e.String())
		}
		return v
	case <-time.After(30 * time.Second):
		t.Fatalf("the runner did not %s", what)
	}
	return js.Undefined()
}

// clipboard returns the text on the browser's clipboard, as the runner reads it on a secure page.
func clipboard(t *testing.T) string {
	t.Helper()
	return ask(t, "clipboard", nil).Get("text").String()
}

// uiDo is a patch that runs fn on the window's UI goroutine.
type uiDo struct{ fn func(*gunim.UI) }

// plain is a program on the page, with what it sent the application.
type plain struct {
	d       *web.Driver
	w       *gunim.Window
	intents chan gunim.Envelope
}

// showPlain starts a program with root as its window's content.
func showPlain(t *testing.T, root gunim.Node) *plain {
	t.Helper()
	d, err := web.Open()
	if err != nil {
		t.Fatal(err)
	}
	d.AfterLastWindow()
	ctx, cancel := context.WithCancel(context.Background())
	opened := make(chan *gunim.Window, 1)
	ended := make(chan struct{})
	p := &plain{d: d, intents: make(chan gunim.Envelope, 16)}
	go func() {
		defer close(ended)
		err := gunim.Main(ctx, func(a *gunim.App) error {
			w, err := a.NewWindow(gunim.WindowOptions{Root: widget.NewSurface(), SystemFrame: true})
			if err != nil {
				return err
			}
			w.RegisterTheme(widget.Dark())
			gunim.RegisterView(w, "page", func(struct{}) gunim.Node { return root }, func(gunim.Node, struct{}, *gunim.UI) {})
			gunim.RegisterPatch(w, "page", func(_ gunim.Node, p uiDo, u *gunim.UI) { p.fn(u) })
			if err := w.Client().Mount(gunim.Root, "page", "page", struct{}{}); err != nil {
				return err
			}
			opened <- w
			for e := range w.Client().Intents() {
				select {
				case p.intents <- e:
				default:
				}
			}
			return nil
		})
		if err != nil {
			t.Error(err)
		}
	}()
	p.w = <-opened
	t.Cleanup(func() {
		p.w.Close()
		cancel()
		<-ended
	})
	return p
}

// do runs fn on the UI goroutine, at the next frame, and waits for it.
func (p *plain) do(t *testing.T, fn func(*gunim.UI)) {
	t.Helper()
	done := make(chan struct{})
	if err := p.w.Client().Patch("page", uiDo{func(u *gunim.UI) { fn(u); close(done) }}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("the patch never ran")
	}
}

// at returns the middle of n on the page, in CSS pixels, once the window has laid it out.
func (p *plain) at(t *testing.T, n gunim.Node) (x, y float64) {
	t.Helper()
	var r geom.Rect
	for give := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		ok := false
		p.do(t, func(u *gunim.UI) { r, ok = u.Bounds(n) })
		if ok && !r.Empty() {
			break
		}
		if time.Now().After(give) {
			t.Fatal("the node was never laid out")
		}
	}
	c := p.d.Canvas().Call("getBoundingClientRect")
	m := r.Center()
	return c.Get("left").Float() + float64(m.X), c.Get("top").Float() + float64(m.Y)
}

// spyCopies records each copy command the page runs, with the event the browser was handling as it ran, and whether
// the mirror kept the keyboard. With refuseIn, the browser is taken to refuse the command while it handles an event
// of that type. It returns what it has recorded so far.
func spyCopies(t *testing.T, d *web.Driver, refuseIn string) func() []string {
	t.Helper()
	doc := js.Global().Get("document")
	prior := doc.Get("execCommand")
	var seen []string
	spy := js.FuncOf(func(this js.Value, a []js.Value) any {
		ev := js.Global().Get("event")
		kind := "no event"
		if ev.Truthy() {
			kind = ev.Get("type").String()
			if pt := ev.Get("pointerType"); pt.Type() == js.TypeString && pt.String() != "" {
				kind += " " + pt.String()
			}
			if !ev.Get("isTrusted").Bool() {
				kind += " (untrusted)"
			}
		}
		if a[0].String() == "copy" && kind == refuseIn {
			seen = append(seen, kind+" refused")
			return false
		}
		args := make([]any, len(a))
		for i, v := range a {
			args[i] = v
		}
		ok := prior.Call("apply", this, args).Bool()
		if a[0].String() == "copy" {
			seen = append(seen, kind)
		}
		return ok
	})
	doc.Set("execCommand", spy)
	t.Cleanup(func() {
		js.Global().Get("Reflect").Call("deleteProperty", doc, "execCommand")
		spy.Release()
	})
	return func() []string { return seen }
}

// waitFor waits for ok, a few seconds at most.
func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for give := time.Now().Add(5 * time.Second); !ok(); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(give) {
			a := activeElement()
			t.Fatalf("%s: %v has the keyboard, holding %q", what, a.Get("tagName"), a.Get("value"))
		}
	}
}

// settled waits for the field laid over the window to come to rest, as the dialog it is in grows in.
func settled(t *testing.T, m js.Value) {
	t.Helper()
	var last string
	waitFor(t, "the field never came to rest", func() bool {
		r := m.Call("getBoundingClientRect")
		now := r.Get("left").String() + r.Get("top").String() + r.Get("width").String() + r.Get("height").String()
		still := now == last
		last = now
		time.Sleep(100 * time.Millisecond)
		return still
	})
}

// A button's copy on a page without HTTPS runs as the browser handles the press that let the button go, by mouse
// and by finger, and puts the text on the clipboard. The field that has the keyboard keeps it, with its selection,
// and the page stays where it was scrolled: the phone's keyboard stays up. A browser that fires no copy event with
// nothing selected copies from a hidden field, and gives the field the keyboard back after. One that refuses the
// command as the press is let go copies as the click that follows comes.
func TestPlainCopyRunsInTheBrowsersOwnClick(t *testing.T) {
	plainPage(t)
	for _, c := range []struct {
		name, how string
		fieldOnly bool
		refuseIn  string
		want      string
	}{
		{"a mouse's click", "click", false, "", "pointerup mouse"},
		{"a finger's tap", "tap", false, "", "pointerup touch"},
		{"a hidden field's copy", "click", true, "", "pointerup mouse"},
		// Refused, the copy tries the hidden field too, before it waits for the click.
		{"the click after the press", "click", false, "pointerup mouse", "pointerup mouse refused, pointerup mouse refused, click mouse"},
	} {
		t.Run(c.name, func(t *testing.T) {
			field := widget.NewTextField()
			field.SetText("a field with the keyboard", nil)
			button := widget.NewButton("Copy")
			button.KeepFocus = true
			text := "copied with no HTTPS: " + c.name
			button.OnClick = func(u *gunim.UI) gunim.Intent { u.SetClipboard(text); return nil }
			p := showPlain(t, widget.Column(field, button))
			x, y := p.at(t, button)
			focusField(t, p.d, field)
			p.do(t, func(u *gunim.UI) { field.Select(2, 7); u.Invalidate() })
			waitFor(t, "the mirror never took the field's selection", func() bool {
				return p.d.Mirror().Get("selectionStart").Int() == 2 && p.d.Mirror().Get("selectionEnd").Int() == 7
			})
			web.CopyByFieldOnly(t, c.fieldOnly)
			copies := spyCopies(t, p.d, c.refuseIn)
			ask(t, "setClipboard", "before")
			scrolled := js.Global().Get("scrollY").Float()
			ask(t, c.how, map[string]any{"x": x, "y": y})
			waitFor(t, "the button never copied", func() bool { return len(copies()) > 0 && !strings.HasSuffix(strings.Join(copies(), ", "), "refused") })
			if got := strings.Join(copies(), ", "); got != c.want {
				t.Fatalf("the copy ran in %q, want %q", got, c.want)
			}
			if got := clipboard(t); got != text {
				t.Fatalf("the clipboard holds %q", got)
			}
			if !p.d.Mirror().Equal(activeElement()) {
				t.Fatalf("the field lost the keyboard to %v", activeElement().Get("tagName"))
			}
			m := p.d.Mirror()
			if m.Get("selectionStart").Int() != 2 || m.Get("selectionEnd").Int() != 7 || m.Get("value").String() != "a field with the keyboard" {
				t.Fatalf("the field's mirror holds %q selected %d-%d", m.Get("value"), m.Get("selectionStart").Int(), m.Get("selectionEnd").Int())
			}
			if got := js.Global().Get("scrollY").Float(); got != scrolled {
				t.Fatalf("the page scrolled from %v to %v", scrolled, got)
			}
			select {
			case e := <-p.intents:
				if f, ok := e.Intent.(gunim.ClipboardFailed); ok {
					t.Fatalf("the copy failed: %s", f.Reason)
				}
			default:
			}
		})
	}
}

// A copy outside any event of the user's, once the browser has forgotten the last one, is refused, and the program
// hears that the copy failed.
func TestPlainCopyOutsideAClickFails(t *testing.T) {
	plainPage(t)
	p := showPlain(t, widget.NewLabel("Nothing to press"))
	ua := js.Global().Get("navigator").Get("userActivation")
	for give := time.Now().Add(15 * time.Second); ua.Truthy() && ua.Get("isActive").Bool(); time.Sleep(100 * time.Millisecond) {
		if time.Now().After(give) {
			t.Fatal("the browser never forgot the last click")
		}
	}
	ask(t, "setClipboard", "before")
	p.do(t, func(u *gunim.UI) { u.SetClipboard("never copied") })
	select {
	case e := <-p.intents:
		if _, ok := e.Intent.(gunim.ClipboardFailed); !ok {
			t.Fatalf("the program heard %#v", e.Intent)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the program never heard the copy fail")
	}
	if got := clipboard(t); got != "before" {
		t.Fatalf("the clipboard holds %q", got)
	}
}

// A button's paste on a page without HTTPS opens a field over the window. The page's real field lies over it, named
// for a screen reader, so a long press or a right click there is the browser's own, with its Paste. The browser's paste
// there goes where the paste was asked for, and the field closes. Escape and a click outside close it with nothing
// pasted. A paste key in a field pastes as before, with no field opening.
func TestPlainPasteGoesThroughAFieldOfThePages(t *testing.T) {
	plainPage(t)
	target := widget.NewTextField()
	button := widget.NewButton("Paste")
	// The field keeps the keyboard, as under a toolbar's Paste, so it goes back there as the paste closes.
	button.KeepFocus = true
	button.OnClick = func(u *gunim.UI) gunim.Intent {
		u.Paste(func(s string, err error, u *gunim.UI) {
			if err == nil {
				target.SetText(target.Text()+s, u)
			}
		})
		return nil
	}
	p := showPlain(t, widget.Column(target, button))
	x, y := p.at(t, button)
	focusField(t, p.d, target)
	m := p.d.Mirror()
	overlaid := func() bool { return m.Get("style").Get("pointerEvents").String() == "auto" }
	text := func() string {
		var s string
		p.do(t, func(*gunim.UI) { s = target.Text() })
		return s
	}
	open := func() {
		t.Helper()
		ask(t, "click", map[string]any{"x": x, "y": y})
		waitFor(t, "no field opened to paste into", overlaid)
		settled(t, m)
	}

	ask(t, "setClipboard", "from the phone")
	open()
	if got := m.Call("getAttribute", "aria-label"); got.IsNull() || got.String() != "Paste here" {
		t.Fatalf("the page's field is named %v", got)
	}
	if m.Call("hasAttribute", "aria-hidden").Bool() {
		t.Fatal("the page's field is hidden from a screen reader")
	}
	r, c := m.Call("getBoundingClientRect"), p.d.Canvas().Call("getBoundingClientRect")
	if r.Get("width").Float() < 100 || r.Get("height").Float() < 30 || r.Get("left").Float() < c.Get("left").Float() ||
		r.Get("bottom").Float() > c.Get("bottom").Float() {
		t.Fatalf("the page's field lies at %v,%v %vx%v", r.Get("left"), r.Get("top"), r.Get("width"), r.Get("height"))
	}
	mx, my := r.Get("left").Float()+r.Get("width").Float()/2, r.Get("top").Float()+r.Get("height").Float()/2
	if hit := js.Global().Get("document").Call("elementFromPoint", mx, my); !hit.Equal(m) {
		t.Fatalf("a press on the field reaches %v", hit.Get("tagName"))
	}
	if !m.Equal(activeElement()) {
		t.Fatalf("%v has the keyboard, not the field", activeElement().Get("tagName"))
	}
	// The browser's own paste, as its menu's Paste or Ctrl+V does.
	ask(t, "key", map[string]any{"key": "v", "code": "KeyV", "keycode": 86, "modifiers": 2, "commands": []any{"paste"}})
	waitFor(t, "the paste never reached where it was asked for", func() bool { return text() == "from the phone" })
	waitFor(t, "the field stays after the paste", func() bool { return !overlaid() })
	waitFor(t, "the keyboard did not go back to the field", func() bool { return m.Equal(activeElement()) && m.Get("value").String() == "from the phone" })

	open()
	ask(t, "key", map[string]any{"key": "Escape", "code": "Escape", "keycode": 27})
	waitFor(t, "Escape left the field open", func() bool { return !overlaid() })

	open()
	ask(t, "click", map[string]any{"x": c.Get("left").Float() + 4, "y": c.Get("top").Float() + 4})
	waitFor(t, "a click outside left the field open", func() bool { return !overlaid() })
	if got := text(); got != "from the phone" {
		t.Fatalf("the field holds %q after cancelling", got)
	}

	// Ctrl+V in a field is the browser's, as before.
	waitFor(t, "the keyboard did not go back to the field", func() bool { return m.Equal(activeElement()) })
	ask(t, "setClipboard", ", again")
	ask(t, "key", map[string]any{"key": "v", "code": "KeyV", "keycode": 86, "modifiers": 2, "commands": []any{"paste"}})
	waitFor(t, "Ctrl+V never pasted into the field", func() bool { return text() == "from the phone, again" })
	if overlaid() {
		t.Fatal("Ctrl+V in a field opened a field to paste into")
	}
}

// A finger's paste opens the field as a mouse's does. A tap on it reaches the page's real field, which takes the
// keyboard as the browser's own field does, and the browser's paste there goes where the paste was asked for.
func TestPlainPasteByFinger(t *testing.T) {
	plainPage(t)
	target := widget.NewTextField()
	button := widget.NewButton("Paste")
	button.KeepFocus = true
	button.OnClick = func(u *gunim.UI) gunim.Intent {
		u.Paste(func(s string, err error, u *gunim.UI) {
			if err == nil {
				target.SetText(s, u)
			}
		})
		return nil
	}
	p := showPlain(t, widget.Column(target, button))
	x, y := p.at(t, button)
	m := p.d.Mirror()
	overlaid := func() bool { return m.Get("style").Get("pointerEvents").String() == "auto" }
	ask(t, "setClipboard", "by finger")
	ask(t, "tap", map[string]any{"x": x, "y": y})
	waitFor(t, "no field opened to paste into", overlaid)
	settled(t, m)
	r := m.Call("getBoundingClientRect")
	mx, my := r.Get("left").Float()+r.Get("width").Float()/2, r.Get("top").Float()+r.Get("height").Float()/2
	ask(t, "tap", map[string]any{"x": mx, "y": my})
	waitFor(t, "a tap on the field gave the page's field no keyboard", func() bool { return m.Equal(activeElement()) })
	ask(t, "key", map[string]any{"key": "v", "code": "KeyV", "keycode": 86, "modifiers": 2, "commands": []any{"paste"}})
	waitFor(t, "the field stays after the paste", func() bool { return !overlaid() })
	var got string
	p.do(t, func(*gunim.UI) { got = target.Text() })
	if got != "by finger" {
		t.Fatalf("the field holds %q", got)
	}
}

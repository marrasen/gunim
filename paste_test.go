package gunim

import (
	"testing"
	"time"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
)

// pasteStub stands for the paste field package widget registers: it takes the whole of what it is given, hears what
// is pressed on it, and notes where it was painted among the others.
type pasteStub struct {
	recorder
	give  func(string, *UI)
	order *[]string
}

func (p *pasteStub) Paint(*paint.Painter, Frame, geom.Size, Children) {
	*p.order = append(*p.order, "field")
}

// orderSpy is a node that notes where it was painted among the others.
type orderSpy struct {
	recorder
	name  string
	order *[]string
}

func (o *orderSpy) Paint(*paint.Painter, Frame, geom.Size, Children) {
	*o.order = append(*o.order, o.name)
}

// barSpy is a title bar that notes where it was painted.
type barSpy struct {
	barStub
	order *[]string
}

func (b *barSpy) Paint(*paint.Painter, Frame, geom.Size, Children) {
	*b.order = append(*b.order, "bar")
}

// registerPasteStub has Paste open stubs, noted in opened, till the test ends.
func registerPasteStub(t *testing.T, order *[]string) *[]*pasteStub {
	t.Helper()
	opened := &[]*pasteStub{}
	was := newPasteField
	RegisterPasteField(func(_ *UI, got func(string, *UI)) Node {
		s := &pasteStub{give: got, order: order}
		*opened = append(*opened, s)
		return s
	})
	t.Cleanup(func() { newPasteField = was })
	return opened
}

// Where the program can read the clipboard, Paste hands it on at once. Where it can't, the field opens over the whole
// window, over the application, which keeps its place and its ID, and takes the presses there. What it is given goes
// to Paste's fn, and nothing more as it closes.
func TestAPasteOnASealedClipboardOpensAFieldOverTheWindow(t *testing.T) {
	var order []string
	opened := registerPasteStub(t, &order)
	app := &orderSpy{name: "app", order: &order}
	w := NewOffscreen(geom.Sz(800, 600), app)
	run(w, 2)
	if err := w.Offscreen().SetClipboard("readable"); err != nil {
		t.Fatal(err)
	}
	var got []string
	take := func(s string, err error, _ *UI) {
		if err != nil {
			s = "error: " + err.Error()
		}
		got = append(got, s)
	}
	w.ui.Paste(take)
	if len(got) != 1 || got[0] != "readable" || len(*opened) != 0 {
		t.Fatalf("Paste on a clipboard it may read handed on %q and opened %d fields", got, len(*opened))
	}

	w.Offscreen().SealClipboard(true)
	w.ui.Paste(take)
	run(w, 2)
	if len(got) != 1 || len(*opened) != 1 {
		t.Fatalf("Paste on a sealed clipboard handed on %q and opened %d fields", got, len(*opened))
	}
	field := (*opened)[0]
	if r, ok := w.ui.Bounds(field); !ok || r != geom.Rc(0, 0, 800, 600) {
		t.Fatalf("the field lies at %v, want the whole window", r)
	}
	if r, _ := w.ui.Bounds(app); r != geom.Rc(0, 0, 800, 600) || w.ui.Root() != Node(app) {
		t.Fatalf("the application moved to %v, or lost its root", r)
	}
	order = order[:0]
	w.ui.Invalidate()
	run(w, 1)
	if len(order) < 2 || order[len(order)-1] != "field" {
		t.Fatalf("painted in the order %q, want the field last", order)
	}
	w.Input(input.PointerDown{Pos: geom.Pt(400, 300), Clicks: 1, Time: time.Now()})
	w.Input(input.PointerUp{Pos: geom.Pt(400, 300), Time: time.Now()})
	run(w, 1)
	if !field.got(input.PointerDown{}) || app.got(input.PointerDown{}) {
		t.Fatal("the press went past the field")
	}
	field.give("pasted", w.ui)
	w.ui.Remove(field)
	run(w, 2)
	if len(got) != 2 || got[1] != "pasted" {
		t.Fatalf("the field handed on %q", got)
	}
	if _, ok := w.ui.Bounds(field); ok {
		t.Fatal("the field stays")
	}
}

// A chromeless window's title bar and the field share the frame at the top of the tree: the field lies over the bar
// too, and is painted after it.
func TestAPasteFieldLiesOverTheTitleBar(t *testing.T) {
	var order []string
	opened := registerPasteStub(t, &order)
	app := &orderSpy{name: "app", order: &order}
	w := NewOffscreen(geom.Sz(800, 600), app)
	w.Offscreen().MakeChromeless(true)
	bar := &barSpy{order: &order}
	w.ui.startChrome(bar)
	w.Offscreen().SealClipboard(true)
	w.ui.startPaste()
	run(w, 2)
	w.ui.Paste(func(string, error, *UI) {})
	run(w, 2)
	field := (*opened)[0]
	if r, _ := w.ui.Bounds(field); r != geom.Rc(0, 0, 800, 600) {
		t.Fatalf("the field lies at %v, want the whole window", r)
	}
	if r, _ := w.ui.Bounds(app); r != geom.Rc(0, 30, 800, 570) {
		t.Fatalf("the application lies at %v, under the bar", r)
	}
	order = order[:0]
	w.ui.Invalidate()
	run(w, 1)
	if len(order) != 3 || order[0] != "app" || order[1] != "bar" || order[2] != "field" {
		t.Fatalf("painted in the order %q", order)
	}
	w.Input(input.PointerDown{Pos: geom.Pt(400, 10), Clicks: 1, Time: time.Now()})
	run(w, 1)
	if !field.got(input.PointerDown{}) || bar.got(input.PointerDown{}) {
		t.Fatal("a press on the bar went past the field")
	}
}

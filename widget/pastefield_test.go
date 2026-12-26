package widget

import (
	"errors"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
)

// pasteStage mounts a field to paste into in a phone's window whose program may not read the clipboard, gives the
// field the keyboard, and returns the window, the UI, a function that runs frames, the field and the paste field
// each Paste opens, as it opens.
func pasteStage(t *testing.T) (*gunim.Window, *grab, func(int), *TextField, *[]*AlertDialog) {
	t.Helper()
	opened := &[]*AlertDialog{}
	gunim.RegisterPasteField(func(u *gunim.UI, got func(string, *gunim.UI)) gunim.Node {
		n := newPasteField(u, got)
		*opened = append(*opened, n.(*AlertDialog))
		return n
	})
	t.Cleanup(func() { gunim.RegisterPasteField(newPasteField) })
	target := NewTextField()
	w, g, run := phoneStage(t, geom.Sz(412, 700), Column(target, alertPage()))
	w.Offscreen().SealClipboard(true)
	g.ui.Focus(target)
	run(2)
	return w, g, run, target, opened
}

// pasted is what a Paste handed on, and how often.
type pasted struct {
	text  string
	err   error
	times int
}

func (p *pasted) take(s string, err error, _ *gunim.UI) { p.text, p.err = s, err; p.times++ }

// Where the program can read the clipboard, Paste hands it on at once and opens nothing.
func TestAPasteReadsAClipboardItMay(t *testing.T) {
	w, g, run, _, opened := pasteStage(t)
	w.Offscreen().SealClipboard(false)
	if err := w.Offscreen().SetClipboard("on the clipboard"); err != nil {
		t.Fatal(err)
	}
	var p pasted
	g.ui.Paste(p.take)
	if p.times != 1 || p.text != "on the clipboard" || p.err != nil {
		t.Fatalf("Paste handed on %+v", p)
	}
	run(5)
	if len(*opened) != 0 {
		t.Fatal("Paste opened a field where it could read the clipboard")
	}
	// A clipboard that fails says why, and opens nothing either.
	w.Offscreen().SetClipboardError(errors.New("no clipboard"))
	g.ui.Paste(p.take)
	if p.times != 2 || p.err == nil {
		t.Fatalf("Paste handed on %+v", p)
	}
	if len(*opened) != 0 {
		t.Fatal("Paste opened a field for a clipboard that failed")
	}
}

// Where the program may not read the clipboard, Paste opens a field that fades and grows in, takes the keyboard, and
// asks for the system's own menu. What the user pastes there goes to the program, the field closes, and the keyboard
// goes back.
func TestAPasteOnASealedClipboardGoesThroughAField(t *testing.T) {
	w, g, run, target, opened := pasteStage(t)
	var p pasted
	g.ui.Paste(p.take)
	if p.times != 0 {
		t.Fatalf("Paste handed on %+v before anything was pasted", p)
	}
	if len(*opened) != 1 {
		t.Fatalf("Paste opened %d fields", len(*opened))
	}
	d := (*opened)[0]
	last := float32(0)
	for f := range 40 {
		run(1)
		v := d.in.Value()
		if f == 0 && v > 0.9 {
			t.Fatal("the field jumped in")
		}
		if v < last-1e-3 {
			t.Fatalf("frame %d: the field went back from %v to %v", f, last, v)
		}
		last = v
	}
	area := d.Body().(*TextArea)
	if !g.ui.HasFocus(area) {
		t.Fatal("the field to paste into lacks the keyboard")
	}
	if st := area.TextState(); !st.SystemMenu || st.Name != "Paste here" {
		t.Fatalf("the field's state asks for no system menu: %+v", st)
	}
	if d.Text == "" || d.Title != "Paste" {
		t.Fatalf("the field says %q under %q", d.Text, d.Title)
	}
	w.Input(input.TextEdit{Replace: [2]int{0, 0}, With: "line one\nline two", Selection: [2]int{17, 17}, Composing: [2]int{17, 17}, Pasted: true, Time: time.Now()})
	run(1)
	if p.times != 1 || p.text != "line one\nline two" || p.err != nil {
		t.Fatalf("the paste handed on %+v", p)
	}
	run(40)
	if _, ok := g.ui.Bounds(d); ok {
		t.Fatal("the field stays after the paste")
	}
	if !g.ui.HasFocus(target) {
		t.Fatal("the keyboard did not go back to where the paste was asked for")
	}
	if p.times != 1 {
		t.Fatalf("the paste was handed on %d times", p.times)
	}
}

// Typing in the field hands on nothing until the Paste button is pressed. Cancel, Escape and a tap outside close the
// field, and hand on nothing.
func TestAPasteFieldsButtonsAndKeys(t *testing.T) {
	for _, c := range []struct {
		name string
		act  func(w *gunim.Window, run func(int), d *AlertDialog, g *grab)
		want string
	}{
		{"paste button", func(w *gunim.Window, run func(int), d *AlertDialog, g *grab) {
			r, _ := g.ui.Bounds(d.buttons[pasteUse])
			tap(w, run, r.Center())
		}, "typed"},
		{"cancel", func(w *gunim.Window, run func(int), d *AlertDialog, g *grab) {
			r, _ := g.ui.Bounds(d.buttons[pasteCancel])
			tap(w, run, r.Center())
		}, ""},
		{"escape", func(w *gunim.Window, run func(int), _ *AlertDialog, _ *grab) { key(w, run, input.KeyEscape, 0) }, ""},
		{"outside", func(w *gunim.Window, run func(int), _ *AlertDialog, _ *grab) { tap(w, run, geom.Pt(200, 20)) }, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			w, g, run, target, opened := pasteStage(t)
			var p pasted
			g.ui.Paste(p.take)
			run(40)
			d := (*opened)[0]
			if !d.specs[pasteUse].Disabled {
				t.Fatal("Paste is on with nothing in the field")
			}
			w.Input(input.TextInput{Text: "typed"})
			run(5)
			if p.times != 0 {
				t.Fatalf("typing handed on %+v", p)
			}
			if d.specs[pasteUse].Disabled {
				t.Fatal("Paste stays off with text in the field")
			}
			c.act(w, run, d, g)
			run(40)
			if _, ok := g.ui.Bounds(d); ok {
				t.Fatal("the field stays")
			}
			if c.want == "" && p.times != 0 || c.want != "" && (p.times != 1 || p.text != c.want) {
				t.Fatalf("handed on %+v, want %q", p, c.want)
			}
			if !g.ui.HasFocus(target) {
				t.Fatal("the keyboard did not go back")
			}
		})
	}
}

// A second Paste while the field is open puts a field of its own in place of the first, and only its fn hears the
// paste.
func TestASecondPasteTakesTheFieldsPlace(t *testing.T) {
	w, g, run, _, opened := pasteStage(t)
	var first, second pasted
	g.ui.Paste(first.take)
	run(10)
	g.ui.Paste(second.take)
	run(40)
	if len(*opened) != 2 {
		t.Fatalf("%d fields opened", len(*opened))
	}
	if _, ok := g.ui.Bounds((*opened)[0]); ok {
		t.Fatal("the first field stays")
	}
	w.Input(input.TextEdit{With: "x", Selection: [2]int{1, 1}, Composing: [2]int{1, 1}, Pasted: true, Time: time.Now()})
	run(2)
	if first.times != 0 || second.times != 1 || second.text != "x" {
		t.Fatalf("the first heard %+v and the second %+v", first, second)
	}
}

// A screen reader hears the field as a dialog named Paste, described by how to paste, with a text field named by its
// hint and the two buttons.
func TestAScreenReaderHearsThePasteField(t *testing.T) {
	w, g, run, _, _ := pasteStage(t)
	var p pasted
	g.ui.Paste(p.take)
	w.Offscreen().ListenForAccess()
	run(40)
	tree := w.Offscreen().AccessTree()
	n := find(tree.Root, access.RoleDialog, "Paste")
	if n == nil || n.Description == "" {
		t.Fatalf("no dialog with its words:\n%s", treeText(tree.Root))
	}
	for _, name := range []string{"Cancel", "Paste"} {
		if find(n, access.RoleButton, name) == nil {
			t.Fatalf("no button %q in the dialog:\n%s", name, treeText(tree.Root))
		}
	}
	if !hasRole(n, access.RoleTextField) {
		t.Fatalf("no field in the dialog:\n%s", treeText(tree.Root))
	}
}

// The edit menu's Paste on a clipboard the program may not read opens the field, and what is pasted there goes in at
// the field's caret.
func TestAFieldsMenuPastesThroughThePasteField(t *testing.T) {
	w, g, run, target, opened := pasteStage(t)
	target.SetText("ab", g.ui)
	run(2)
	start, end := target.Selection()
	target.clipboard(input.KeyV, start, end, g.ui)
	run(40)
	if len(*opened) != 1 {
		t.Fatalf("the menu's Paste opened %d fields", len(*opened))
	}
	w.Input(input.TextEdit{With: "c", Selection: [2]int{1, 1}, Composing: [2]int{1, 1}, Pasted: true, Time: time.Now()})
	run(40)
	if got := target.Text(); got != "abc" {
		t.Fatalf("the field holds %q", got)
	}
}

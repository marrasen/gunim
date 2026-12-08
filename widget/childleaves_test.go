package widget

import (
	"image/color"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
)

// leaverInk is the leaver's own colour, which nothing else in a test window paints.
var leaverInk = color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff}

// leaver is a child that removes itself when Enter is pressed on it, as a dialog does when an action is picked, and
// fades out over a few frames before it leaves the tree.
type leaver struct {
	anim.Group
	in *anim.Float
}

func newLeaver() *leaver {
	l := &leaver{in: anim.NewFloat(0)}
	l.Add(l.in)
	return l
}

func (l *leaver) Transition(p gunim.Presence, _ gunim.Frame) bool {
	switch p {
	case gunim.Entering:
		l.in.Animate(1, anim.Snappy)
	case gunim.Exiting:
		l.in.Animate(0, anim.Gentle)
	case gunim.Present:
	}
	return !l.in.Active()
}

func (l *leaver) Focusable() bool { return true }

func (l *leaver) Access() access.Info { return access.Info{Role: access.RoleButton, Name: "leaver"} }

func (l *leaver) Handle(e input.Event, u *gunim.UI) bool {
	if k, ok := e.(input.KeyPress); ok && k.Key == input.KeyEnter {
		u.Remove(l)
		return true
	}
	return false
}

func (l *leaver) Layout(c gunim.Constraints, _ gunim.Frame, _ gunim.Children) geom.Size {
	return c.Constrain(geom.Sz(120, 40))
}

func (l *leaver) Paint(p *paint.Painter, _ gunim.Frame, box geom.Size, _ gunim.Children) {
	ink := leaverInk
	ink.A = uint8(paint.Round(255 * l.in.Value()))
	p.RRect(geom.Rect{Max: box.Point()}, 4, paint.Solid(ink))
}

// leaverDrawn returns the alpha the last frame drew the leaver at, and false where it drew no leaver.
func leaverDrawn(w *gunim.Window) (uint8, bool) {
	for _, op := range w.Offscreen().Ops() {
		if r, ok := op.(*paint.RRectOp); ok && r.Fill.Gradient == nil {
			if s := r.Fill.Solid; s.R == leaverInk.R && s.G == leaverInk.G && s.B == leaverInk.B {
				return s.A, true
			}
		}
	}
	return 0, false
}

func hasAccessName(n *access.Node, name string) bool {
	if n == nil {
		return false
	}
	if n.Name == name {
		return true
	}
	for _, k := range n.Children {
		if hasAccessName(k, name) {
			return true
		}
	}
	return false
}

// Each widget that holds one child, or a fixed few, keeps laying out, painting, hit testing, focusing and reading out
// at every frame of its child's exit and after the child has left the tree. Before the fix, the frame after the exit
// panicked with an index out of range in Children.At.
func TestAWidgetOutlivesItsChildLeaving(t *testing.T) {
	still := func(gunim.Frame) (any, bool) { return "still", true }
	// hidden is a node the wrapper keeps out of sight, as a closed drawer's panel: it stays undrawn once the child has
	// left, and the wrapper's other children keep their places.
	var hidden gunim.Node
	cases := []struct {
		name string
		wrap func(child gunim.Node) gunim.Node
	}{
		{"Sized", func(c gunim.Node) gunim.Node { return NewSized(c, 528, 270) }},
		{"Scroll", func(c gunim.Node) gunim.Node { return NewScroll(c) }},
		{"Steady", func(c gunim.Node) gunim.Node { return NewSteady(c, nil) }},
		{"Steady keyed", func(c gunim.Node) gunim.Node { return NewSteady(c, still) }},
		{"Group", func(c gunim.Node) gunim.Node { return NewGroup(Vertical, c) }},
		{"Themed", func(c gunim.Node) gunim.Node { return NewThemed(c, Dark()) }},
		{"Pad", func(c gunim.Node) gunim.Node { return NewPad(c) }},
		{"Card", func(c gunim.Node) gunim.Node { return NewCard(c) }},
		{"DropZone", func(c gunim.Node) gunim.Node { return NewDropZone(c) }},
		{"Draggable", func(c gunim.Node) gunim.Node { return NewDraggable(c, "data") }},
		{"DropTarget", func(c gunim.Node) gunim.Node { return NewDropTarget(c) }},
		{"Fold", func(c gunim.Node) gunim.Node { return NewFold(c, true) }},
		{"Hero", func(c gunim.Node) gunim.Node { return NewHero("tag", c) }},
		{"PullRefresh", func(c gunim.Node) gunim.Node { return NewPullRefresh(c) }},
		{"BottomSheet", func(c gunim.Node) gunim.Node { return NewBottomSheet("Sheet", c) }},
		{"Drawer main", func(c gunim.Node) gunim.Node {
			hidden = NewLabel("panel")
			return NewDrawer(c, hidden)
		}},
		{"Drawer panel", func(c gunim.Node) gunim.Node {
			d := NewDrawer(NewLabel("main"), c)
			d.SetOpen(true, nil)
			return d
		}},
		{"ContextMenu", func(c gunim.Node) gunim.Node { return NewContextMenu(c, nil) }},
		{"Tooltip", func(c gunim.Node) gunim.Node { return NewTooltip(c, "tip") }},
		{"DragGhost", func(c gunim.Node) gunim.Node { return NewDragGhost(c, geom.Pt(4, 4)) }},
		{"Toolbar", func(c gunim.Node) gunim.Node { return NewToolbar(c) }},
		{"Tabs", func(c gunim.Node) gunim.Node { return NewTabs([]string{"One"}, c) }},
		{"Keyboard", func(c gunim.Node) gunim.Node { return NewKeyboard(c) }},
		{"Row", func(c gunim.Node) gunim.Node { return Row(c) }},
		{"Dialog body", func(c gunim.Node) gunim.Node { d := NewDialog("Body"); d.Body = c; return d }},
		{"Sized in Steady", func(c gunim.Node) gunim.Node { return NewSteady(NewSized(c, 200, 100), still) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("a frame panicked: %v", r)
				}
			}()
			hidden = nil
			l := newLeaver()
			w := gunimtest.New(t, geom.Sz(800, 600), nil)
			w.PaintWhenLooked(false)
			gunim.RegisterView(w, "held", func(struct{}) gunim.Node { return tc.wrap(l) }, nil)
			if err := w.Client().Mount(gunim.Root, "held", "held", struct{}{}); err != nil {
				t.Fatal(err)
			}
			run := func(n int) {
				for range n {
					w.Frame(time.Second / 60)
				}
			}
			run(1)
			u := viewUI(t, w, "held", run)
			run(60)
			if a, ok := leaverDrawn(w); !ok || a != 255 {
				t.Fatalf("settled, the leaver is drawn %v at alpha %d", ok, a)
			}
			if r, ok := u.Bounds(hidden); hidden != nil && ok {
				t.Fatalf("settled, the hidden %T is drawn at %v", hidden, r)
			}
			if !u.Focus(l) {
				t.Fatal("the leaver takes no focus")
			}
			run(1)
			w.Input(input.KeyPress{Key: input.KeyEnter})
			run(1)
			if got := u.Presence(l); got != gunim.Exiting {
				t.Fatalf("after Enter the leaver is %v, want exiting", got)
			}
			// Every frame of the exit fades the leaver, till the frame it is gone.
			last, gone := uint8(255), 0
			for i := range 120 {
				run(1)
				a, ok := leaverDrawn(w)
				if !ok {
					gone = i
					break
				}
				if a > last {
					t.Fatalf("exit frame %d: the leaver went from alpha %d to %d", i, last, a)
				}
				last = a
			}
			if gone == 0 {
				t.Fatal("two seconds after Enter the leaver is still drawn")
			}
			// The frames after: the widget stands empty, and input, focus and access go on.
			for i := range 30 {
				run(1)
				if _, ok := leaverDrawn(w); ok {
					t.Fatalf("frame %d after the exit: the leaver is drawn again", i)
				}
				if _, ok := u.Bounds(l); ok {
					t.Fatalf("frame %d after the exit: the leaver still has bounds", i)
				}
				if u.Focused() == l {
					t.Fatalf("frame %d after the exit: the leaver keeps focus", i)
				}
				if r, ok := u.Bounds(hidden); hidden != nil && ok {
					t.Fatalf("frame %d after the exit: the hidden %T is drawn at %v", i, hidden, r)
				}
			}
			if hasAccessName(w.Access().Root, "leaver") {
				t.Fatal("after the exit the access tree still holds the leaver")
			}
			at := geom.Pt(60, 20)
			w.Input(input.PointerMove{Pos: at, Time: time.Now()})
			w.Input(input.PointerDown{Pos: at, Clicks: 1, Time: time.Now()})
			w.Input(input.PointerUp{Pos: at, Time: time.Now()})
			w.Input(input.KeyPress{Key: input.KeyTab})
			w.Input(input.KeyPress{Key: input.KeyEnter})
			run(30)
		})
	}
}

// The case #618 found: a dialog held in a Sized, closed from its Cancel button with the keyboard. The frame after the
// dialog's exit glide panicked, as Sized read a child that had left.
func TestADialogInASizedClosesFromTheKeyboard(t *testing.T) {
	d := NewDialog("Delete?")
	d.Body = NewLabel("This cannot be undone.")
	w := gunimtest.New(t, geom.Sz(800, 600), nil)
	w.PaintWhenLooked(false)
	gunim.RegisterView(w, "held", func(struct{}) gunim.Node { return NewSized(d, 528, 270) }, nil)
	c := w.Client()
	if err := c.Mount(gunim.Root, "held", "held", struct{}{}); err != nil {
		t.Fatal(err)
	}
	if err := c.Focus("held"); err != nil {
		t.Fatal(err)
	}
	run := func(n int) {
		for range n {
			w.Frame(time.Second / 60)
		}
	}
	run(1)
	u := viewUI(t, w, "held", run)
	run(60)
	if !u.Focus(d.cancel) {
		t.Fatal("Cancel takes no focus")
	}
	w.Input(input.KeyPress{Key: input.KeyEnter})
	run(1)
	if got := u.Presence(d); got != gunim.Exiting {
		t.Fatalf("after Enter on Cancel the dialog is %v, want exiting", got)
	}
	for i := range 120 {
		run(1)
		if _, ok := u.Bounds(d); !ok {
			if i == 0 {
				t.Fatal("the dialog left at once, with no exit glide")
			}
			break
		}
	}
	if _, ok := u.Bounds(d); ok {
		t.Fatal("two seconds after Cancel the dialog is still drawn")
	}
	run(30)
}

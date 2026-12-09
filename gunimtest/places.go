package gunimtest

import (
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
)

// Show mounts n as the root of a new window of size, as a view named "shown", runs a frame, and returns the window
// and its UI.
func Show(t testing.TB, size geom.Size, n gunim.Node) (*gunim.Window, *gunim.UI) {
	t.Helper()
	w := New(t, size, nil)
	gunim.RegisterView(w, "shown", func(struct{}) gunim.Node { return n }, nil)
	if err := w.Client().Mount(gunim.Root, "shown", "shown", nil); err != nil {
		t.Fatal(err)
	}
	return w, UI(t, w, "shown")
}

// uiProbe is the patch [UI] sends to reach a view's UI.
type uiProbe struct{}

// UI returns the UI of w through its view named view, mounted already, for a test that acts in the window as a node
// does. It runs one frame of w to reach it.
func UI(t testing.TB, w *gunim.Window, view string) *gunim.UI {
	t.Helper()
	var u *gunim.UI
	gunim.RegisterPatch(w, view, func(_ gunim.Node, _ uiProbe, ui *gunim.UI) { u = ui })
	if err := w.Client().Patch(view, uiProbe{}); err != nil {
		t.Fatal(err)
	}
	w.Frame(time.Second / 60)
	if u == nil {
		t.Fatalf("view %q gave no UI", view)
	}
	return u
}

// KeepsPlaces removes leaving through u, as a child that removes itself does, and runs w a second at 60 frames a
// second, painting every frame from then on. On every frame it fails t where one of stay is drawn at another place
// or size than before, or is drawn where it was undrawn, or the other way round. It is for a node that holds its
// children in fixed slots, such as a title and the buttons beside it: once a child leaves, the rest keep their
// slots.
func KeepsPlaces(t testing.TB, w *gunim.Window, u *gunim.UI, leaving gunim.Node, stay ...gunim.Node) {
	t.Helper()
	type place struct {
		box   geom.Rect
		drawn bool
	}
	w.PaintWhenLooked(false)
	w.Frame(time.Second / 60)
	was := make([]place, len(stay))
	for i, n := range stay {
		was[i].box, was[i].drawn = u.Bounds(n)
	}
	u.Remove(leaving)
	for f := range 60 {
		w.Frame(time.Second / 60)
		for i, n := range stay {
			box, drawn := u.Bounds(n)
			if drawn != was[i].drawn || drawn && box != was[i].box {
				t.Fatalf("frame %d after the %T left: the %T (%d of those staying) is drawn %v at %v, want %v at %v",
					f, leaving, n, i, drawn, box, was[i].drawn, was[i].box)
			}
		}
	}
	if _, ok := u.Bounds(leaving); ok {
		t.Fatalf("a second after it left, the %T is still drawn", leaving)
	}
}

package gallery

import (
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/input"
)

// stageRows mounts the gallery's own rows in an offscreen window, and returns them with a function that runs frames.
func stageRows(t *testing.T) (*gunim.Window, *ownRows, func(int)) {
	t.Helper()
	rows := newOwnRows()
	w := gunimtest.New(t, geom.Sz(500, 300), nil)
	w.PaintWhenLooked(false)
	gunim.RegisterView(w, "rows", func(struct{}) gunim.Node { return rows }, nil)
	if err := w.Client().Mount(gunim.Root, "rows", "rows", nil); err != nil {
		t.Fatal(err)
	}
	run := func(n int) {
		for range n {
			w.Frame(time.Second / 60)
		}
	}
	run(2)
	return w, rows, run
}

// The band shows on the first row at once, glides to the row a key picks on every frame, and shows the cursor's ring
// only while the keyboard came by Tab.
func TestTheGallerysOwnRowsGlideToThePick(t *testing.T) {
	w, o, run := stageRows(t)
	if top, _ := o.pill.Place(); top != 0 || o.pill.Shown() != 1 {
		t.Fatalf("at first the band is at %v, shown %v; want on the first row", top, o.pill.Shown())
	}
	w.Input(input.KeyPress{Key: input.KeyTab})
	run(30)
	if o.ring.Value() < 0.99 {
		t.Fatalf("with the keyboard by Tab the ring shows at %v", o.ring.Value())
	}
	w.Input(input.KeyPress{Key: input.KeyDown})
	last := float32(-1)
	for frame := range 60 {
		run(1)
		top, _ := o.pill.Place()
		if top < last-1 || top > o.h+2 {
			t.Fatalf("frame %d: the band is at %v, from %v, want gliding to the second row at %v", frame, top, last, o.h)
		}
		last = top
	}
	if top, _ := o.pill.Place(); o.picked != 1 || top != o.h {
		t.Fatalf("settled, row %d is picked and the band is at %v, want row 1 at %v", o.picked, top, o.h)
	}
}

// The band moves on the first frame after a key picks a row, and each row reads as an item of the list, selected
// while picked.
func TestTheGallerysOwnRowsMoveOnTheFrameAfterTheKeyAndReadAsItems(t *testing.T) {
	w, o, run := stageRows(t)
	w.Input(input.KeyPress{Key: input.KeyTab})
	run(10)
	w.Input(input.KeyPress{Key: input.KeyDown})
	run(1)
	if top, _ := o.pill.Place(); top <= 0 {
		t.Fatalf("a frame after Down the band is at %v, want it on its way down", top)
	}
	for i, n := range o.rows {
		r, ok := n.(*ownRow)
		if !ok {
			t.Fatalf("row %d is a %T, want an ownRow", i, n)
		}
		info := r.Access()
		if info.Role != access.RoleListItem || info.Name == "" {
			t.Fatalf("row %d reads as %v named %q, want a named list item", i, info.Role, info.Name)
		}
		if sel := info.State&access.StateSelected != 0; sel != (i == 1) {
			t.Fatalf("row %d reads selected %v, want only the picked row 1 selected", i, sel)
		}
	}
}

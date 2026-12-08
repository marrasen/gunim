package gallery

import (
	"testing"
	"time"

	"github.com/marrasen/gunim"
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

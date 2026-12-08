package widget

import (
	"testing"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
)

// A picture of a window with a drop-down's list open shows the list over the window, where its popup sits: each pixel
// the list's card covers is the list's own.
func TestAPictureShowsAnOpenMenu(t *testing.T) {
	w, run, d := newPicker(t)
	if !d.IsOpen() {
		t.Fatal("the list is not open")
	}
	pw := d.popup.Offscreen()
	if pw == nil {
		t.Fatal("the list has no window")
	}
	// The list's window takes its next frame once it reports the last shown, as a window on a display does.
	for range 30 {
		d.popup.Tick()
		run(1)
	}
	img := gunimtest.Pixels(t, w)
	alone, err := w.Offscreen().Pixels()
	if err != nil {
		t.Fatal(err)
	}
	list, err := pw.Pixels()
	if err != nil {
		t.Fatal(err)
	}
	at := pw.ToScreen(geom.Point{}).Sub(w.Offscreen().ToScreen(geom.Point{}))
	dx, dy := int(at.X), int(at.Y)
	card, shown := 0, 0
	b := list.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := list.RGBAAt(x, y)
			if c.A != 0xff {
				continue
			}
			card++
			if got := img.RGBAAt(x+dx, y+dy); got != c {
				t.Fatalf("at %d, %d the picture holds %v, and the list %v", x+dx, y+dy, got, c)
			}
			if alone.RGBAAt(x+dx, y+dy) != c {
				shown++
			}
		}
	}
	if card == 0 {
		t.Fatal("the list drew no card")
	}
	if shown*2 < card {
		t.Fatalf("of the list's %d card pixels, %d differ from the window without it", card, shown)
	}
}

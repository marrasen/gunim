package widget

import (
	"testing"

	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// A keyboard disabled while a key is still lit fades as one: on every frame it is faint and the key moves, one faint
// layer holds the panel, the keys at rest and the key that moves, so the panel never shows through that key. Before
// the fix, the key that moves had a faint layer of its own, over the faint panel.
func TestAFaintKeyboardShowsNoPanelThroughAKeyThatMoves(t *testing.T) {
	k, f, w, g, run := keyboardStage(t)
	w.PaintWhenLooked(false)
	g.ui.Focus(f)
	run(60)
	i := kbIndex(t, k, "g", keyChar)
	touchDown(w, k.rects[i].Center())
	run(10)
	touchUp(w, k.rects[i].Center())
	k.Disabled = true
	g.ui.Invalidate()
	th := theme.NewLive(Dark().With(Touch()...))
	checked := 0
	for frame := range 60 {
		run(1)
		dim := k.dim.Value()
		if k.moving == 0 || dim < 0.02 || k.top >= 399.5 {
			continue
		}
		checked++
		want := faintShows(th, dim)
		faint := 0
		for _, op := range w.Offscreen().Ops() {
			if l, ok := op.(*paint.LayerOp); ok && l.Opts.Opacity < 1 && abs32(l.Opts.Opacity-want) < 0.001 {
				faint++
			}
		}
		if faint != 1 {
			t.Fatalf("frame %d, faint at %v with key %d moving: %d faint layers, want one over the panel and every key",
				frame, dim, i, faint)
		}
	}
	if checked == 0 {
		t.Fatal("no frame showed the keyboard faint with a key moving")
	}
}

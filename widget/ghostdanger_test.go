package widget

import (
	"fmt"
	"image/color"
	"testing"
	"time"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// A ghost danger button with a label, and a quiet danger button, read at 4.5:1 on every frame: as each turns from plain
// to its kind at rest, as the pointer comes over it, and as the pointer leaves part way through the kind's fade back
// to plain and returns. The words are read over the button's fill laid on each ground a button stands on, in the dark
// and the light theme and in both contrast themes, at zoom 1 and 1.5. At rest the ghost one takes the quiet danger's
// red words on a clear fill.
func TestAGhostDangerButtonsWordsReadOnEveryFrame(t *testing.T) {
	for _, ghost := range []bool{true, false} {
		kind := ButtonDanger
		if !ghost {
			kind = ButtonQuietDanger
		}
		for name, th := range dangerIconThemes() {
			for _, zoom := range []float32{1, 1.5} {
				t.Run(fmt.Sprint("ghost ", ghost, " ", name, " ", zoom), func(t *testing.T) {
					b := NewButton("Delete account")
					b.Ghost = ghost
					w, run := stageLook(t, &frame{child: topRow(b), size: geom.Sz(400, 100)}, th, zoom)
					run(1)
					u := stageUI(t, w, run)
					live := theme.NewLive(th)
					check := func(phase string, n int) {
						t.Helper()
						for i := range n {
							run(1)
							ops := w.Offscreen().Ops()
							words := textOps(ops)
							if len(words) != 1 {
								t.Fatalf("%s frame %d: %d runs of words, want 1", phase, i, len(words))
							}
							ink, fill := words[0].Color, clearOrFill(ops, b.size)
							for _, g := range activeGrounds {
								ground := g.Get(live)
								ground.A = 0xff
								under := onGround(fill, ground)
								if r := paint.ContrastRatio(onGround(ink, under), under); r < 4.5 {
									t.Fatalf("%s frame %d: the words %v read at %.2f:1 on %v over %s %v, want 4.5:1",
										phase, i, ink, r, fill, g.Key(), ground)
								}
							}
						}
					}
					check("plain at rest", 10)
					b.Kind = kind
					u.Invalidate()
					check("turning to danger", 40)
					ops := w.Offscreen().Ops()
					nearInk(t, "at rest the words", textOps(ops)[0].Color, ButtonQuietInk.Get(live))
					if f := clearOrFill(ops, b.size); ghost && f.A != 0 {
						t.Errorf("at rest the button fills with %v, want clear", f)
					}
					mid := geom.Pt(b.size.W/2, b.size.H/2)
					w.Input(input.PointerMove{Pos: mid, Time: time.Now()})
					check("the pointer coming over", 40)
					nearInk(t, "under the pointer the fill", clearOrFill(w.Offscreen().Ops(), b.size), ButtonQuietHover.Get(live))
					b.Kind = ButtonPlain
					u.Invalidate()
					check("turning to plain", 5)
					w.Input(input.PointerMove{Pos: geom.Pt(390, 90), Time: time.Now()})
					check("the pointer leaving mid-fade", 4)
					b.Kind = kind
					w.Input(input.PointerMove{Pos: mid, Time: time.Now()})
					check("back to danger under the pointer", 60)
					w.Input(input.PointerMove{Pos: geom.Pt(390, 90), Time: time.Now()})
					check("the pointer leaving", 60)
				})
			}
		}
	}
}

// clearOrFill is the colour of the op that fills a button size big, or clear where none does.
func clearOrFill(ops []paint.Op, size geom.Size) color.NRGBA {
	for _, op := range ops {
		if r, ok := op.(*paint.RRectOp); ok && abs32(r.Rect.Size().W-size.W) < 0.5 && abs32(r.Rect.Size().H-size.H) < 0.5 {
			return r.Fill.Solid
		}
	}
	return color.NRGBA{}
}

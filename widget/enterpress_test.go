package widget

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/theme"
)

// quietPrimary is the dark theme with the primary's hover a shade off its fill, as a design's theme may set it: an
// Enter that pressed to the hover would barely change.
func quietPrimary() theme.Theme {
	return Dark().With(
		theme.Set(ButtonPrimaryFill, color.NRGBA{R: 0x2a, G: 0x6f, B: 0xd8, A: 0xff}),
		theme.Set(ButtonPrimaryHover, color.NRGBA{R: 0x2c, G: 0x71, B: 0xda, A: 0xff}),
	)
}

// Enter on a keyboard on the screen and the PIN pad's commit key, held, glide on every frame to their fill a tenth of
// the way to their ink, well apart from the key at rest, in a theme whose primary hover is a shade off its fill, and
// glide back as they are let go: at zoom 1 and 1.5, in that theme and in the light one.
func TestEnterHeldGlidesWellApartOnEveryFrame(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		for name, th := range map[string]theme.Theme{"quiet": quietPrimary(), "light": Light()} {
			for _, pad := range []bool{false, true} {
				what := fmt.Sprintf("zoom %v, %s, keyboard", zoom, name)
				var r geom.Rect
				s := stageKeys(t, pad, zoom)
				s.u.UseTheme(th)
				s.run(60)
				if pad {
					what = fmt.Sprintf("zoom %v, %s, PIN pad", zoom, name)
					r = pinKeyIn(t, s.u, s.p, pinEnter)
				} else {
					r = kbKeyIn(t, s.u, s.k, kbIndex(t, s.k, "enter", keyEnter))
				}
				scale := s.w.Offscreen().Scale()
				live := s.u.Theme()
				rest := ButtonPrimaryFill.Get(live)
				held := primaryPressed(rest, ButtonPrimaryInk.Get(live))
				var was color.NRGBA
				for f := range 120 {
					switch f {
					case 0:
						s.w.Input(input.PointerMove{Pos: r.Center()})
						s.w.Input(input.PointerDown{Pos: r.Center(), Button: input.ButtonPrimary, Clicks: 1})
					case 60:
						// Let go away from the key, so the press does nothing but light it.
						s.w.Input(input.PointerMove{Pos: geom.Pt(1, 1)})
						s.w.Input(input.PointerUp{Pos: geom.Pt(1, 1), Button: input.ButtonPrimary})
					}
					s.run(1)
					op := keyFill(t, s.w.Offscreen().Ops(), r, scale)
					if op == nil {
						t.Fatalf("%s, frame %d: nothing fills Enter", what, f)
					}
					fill := op.Fill.Solid
					if f > 0 && apart(was, fill) > 0x30 {
						t.Fatalf("%s, frame %d: the fill jumps from %v to %v", what, f, was, fill)
					}
					was = fill
					switch f {
					case 59:
						if apart(fill, held) > 2 {
							t.Errorf("%s: held, Enter fills with %v, want %v", what, fill, held)
						}
						if d := apart(fill, rest); d < 0x10 {
							t.Errorf("%s: held, Enter's fill %v is %d levels from its rest %v, want 16 or more", what, fill, d, rest)
						}
					case 119:
						if apart(fill, rest) > 2 {
							t.Errorf("%s: let go, Enter fills with %v, want %v", what, fill, rest)
						}
					}
				}
			}
		}
	}
}

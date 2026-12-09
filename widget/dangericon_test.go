package widget

import (
	"fmt"
	"image/color"
	"testing"
	"time"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// dangerIconThemes are the themes a danger icon button must read in: the dark and the light theme, and a dark and a
// light contrast theme.
func dangerIconThemes() map[string]theme.Theme {
	out := map[string]theme.Theme{"dark": Dark(), "light": Light()}
	for name, th := range contrastThemes() {
		out[name] = th
	}
	return out
}

// fillUnder returns the colour of the op that fills the button: a rounded rectangle as big as it.
func fillUnder(t *testing.T, ops []paint.Op, size geom.Size) color.NRGBA {
	t.Helper()
	for _, op := range ops {
		if r, ok := op.(*paint.RRectOp); ok && abs32(r.Rect.Size().W-size.W) < 0.01 && abs32(r.Rect.Size().H-size.H) < 0.01 {
			return r.Fill.Solid
		}
	}
	t.Fatalf("no op fills the button's %v", size)
	return color.NRGBA{}
}

// A danger IconButton draws its icon in danger's red at rest, and fills with the danger fill under the pointer with
// the strong ink on it, as a filled danger button does. At rest and under the pointer the icon reads at 3:1 or more
// on every ground a button stands on, in the dark and the light theme and in both contrast themes, at zoom 1 and 1.5.
func TestADangerIconButtonReadsAtRestAndUnderThePointer(t *testing.T) {
	for name, th := range dangerIconThemes() {
		for _, zoom := range []float32{1, 1.5} {
			t.Run(fmt.Sprint(name, " ", zoom), func(t *testing.T) {
				b := NewIconButton(icon.Trash2, "Delete")
				b.Kind = ButtonDanger
				w, run := stageLook(t, &frame{child: topRow(b), size: geom.Sz(400, 100)}, th, zoom)
				run(30)
				live := theme.NewLive(th)
				rest := iconInkOf(t, w.Offscreen().Ops(), icon.Trash2)
				nearInk(t, "at rest the icon", rest, ButtonDangerIcon.GetOr(live, ButtonQuietInk.Get(live)))
				if f := fillUnder(t, w.Offscreen().Ops(), b.size); f.A != 0 {
					t.Errorf("at rest the button fills with %v, want clear", f)
				}
				w.Input(input.PointerMove{Pos: geom.Pt(b.size.W/2, b.size.H/2), Time: time.Now()})
				run(60)
				ops := w.Offscreen().Ops()
				hot, fill := iconInkOf(t, ops, icon.Trash2), fillUnder(t, ops, b.size)
				nearInk(t, "under the pointer the fill", fill, ButtonDangerHover.Get(live))
				nearInk(t, "under the pointer the icon", hot, ButtonStrongInk.Get(live))
				for _, g := range activeGrounds {
					ground := g.Get(live)
					ground.A = 0xff
					if r := paint.ContrastRatio(onGround(rest, ground), ground); r < 3 {
						t.Errorf("at rest the icon %v reads at %.2f:1 on %s %v, want 3:1", rest, r, g.Key(), ground)
					}
					under := onGround(fill, ground)
					if r := paint.ContrastRatio(onGround(hot, under), under); r < 3 {
						t.Errorf("under the pointer the icon %v reads at %.2f:1 on %v over %s, want 3:1", hot, r, fill,
							g.Key())
					}
				}
			})
		}
	}
}

// A theme's own danger icon colour wins, and a plain IconButton keeps its quiet icon ink.
func TestADangerIconFollowsItsToken(t *testing.T) {
	own := color.NRGBA{R: 0xff, G: 0x20, B: 0x80, A: 0xff}
	for _, c := range []struct {
		name string
		kind ButtonKind
		th   theme.Theme
		want func(*theme.Live) color.NRGBA
	}{
		{"danger, the theme's red", ButtonDanger, Dark().With(theme.Set(ButtonDangerIcon, own)),
			func(*theme.Live) color.NRGBA { return own }},
		{"danger, the quiet red", ButtonDanger, Dark().With(theme.Set(ButtonQuietInk, own)),
			func(*theme.Live) color.NRGBA { return own }},
		{"plain", ButtonPlain, Dark().With(theme.Set(ButtonDangerIcon, own)),
			func(th *theme.Live) color.NRGBA { return fadedBy(Ink.Get(th), iconQuiet) }},
	} {
		b := NewIconButton(icon.Trash2, "Delete")
		b.Kind = c.kind
		w, run := stageLook(t, &frame{child: topRow(b), size: geom.Sz(400, 100)}, c.th, 1)
		run(30)
		nearInk(t, c.name+": at rest the icon", iconInkOf(t, w.Offscreen().Ops(), icon.Trash2), c.want(theme.NewLive(c.th)))
	}
}

// An IconButton turned to danger under the pointer, and left mid-fade, glides its icon on every frame: no frame
// steps a channel further than a fifth of the way, and it comes to rest in danger's red.
func TestADangerIconGlidesOnEveryFrame(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		b := NewIconButton(icon.Trash2, "Delete")
		w, run := stageLook(t, &frame{child: topRow(b), size: geom.Sz(400, 100)}, Light(), zoom)
		run(30)
		w.Input(input.PointerMove{Pos: geom.Pt(b.size.W/2, b.size.H/2), Time: time.Now()})
		run(60)
		live := theme.NewLive(Light())
		prev := iconInkOf(t, w.Offscreen().Ops(), icon.Trash2)
		b.Kind = ButtonDanger
		step := func(phase string, n int) {
			t.Helper()
			for i := range n {
				run(1)
				got := iconInkOf(t, w.Offscreen().Ops(), icon.Trash2)
				if d := apart(got, prev); d > 0xff/5 {
					t.Fatalf("zoom %v, %s frame %d: the icon jumped from %v to %v", zoom, phase, i, prev, got)
				}
				prev = got
			}
		}
		step("turning to danger", 8)
		if !b.tone.Active() {
			t.Fatalf("zoom %v: the kind's fade ended within 8 frames, so the leave below misses it", zoom)
		}
		w.Input(input.PointerMove{Pos: geom.Pt(390, 90), Time: time.Now()})
		step("leaving", 90)
		nearInk(t, fmt.Sprint("zoom ", zoom, ", at rest the icon"), prev, ButtonQuietInk.Get(live))
	}
}

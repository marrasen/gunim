package widget

import (
	"testing"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// hintLook is what a frame drew of a field's key hint: how strong it shows, from the layers round it, or -1 where it
// drew none, and its keycaps' boxes in the window's space.
type hintLook struct {
	opacity float32
	caps    []geom.Rect
}

// keyHintOf finds the key hint's keycaps among a field's ops: rounded boxes ringed inside their edge, with the
// keycaps' radius, and the opacity of the layers they are drawn in.
func keyHintOf(ops []paint.Op, th theme.Theme) hintLook {
	l := hintLook{opacity: -1}
	radius := PaletteKeyRadius.Get(theme.NewLive(th))
	stack := []float32{1}
	for _, op := range ops {
		switch op := op.(type) {
		case *paint.LayerOp:
			stack = append(stack, stack[len(stack)-1]*op.Opts.Opacity)
		case *paint.LayerEndOp:
			stack = stack[:len(stack)-1]
		case *paint.RRectOp:
			if op.Inset[0].Spread > 0 && op.Radius == radius {
				l.opacity = stack[len(stack)-1]
				l.caps = append(l.caps, geom.Rect{Min: op.Transform.Apply(op.Rect.Min), Max: op.Transform.Apply(op.Rect.Max)})
			}
		}
	}
	return l
}

// A field's key hint shows as a keycap for each key at the field's end while the field is empty and lacks the
// keyboard. It fades out on every frame as the field takes the keyboard, comes back as the field lets it go half way
// through, and goes as text arrives. A narrow field leaves it out before anything else.
func TestAFieldsKeyHintShowsUntilTheFieldIsUsed(t *testing.T) {
	th := Dark()
	f := NewTextField()
	f.Placeholder, f.Icon, f.KeyHint = "Search shares", icon.Search, "Ctrl K"
	other := NewTextField()
	w, run := stageLook(t, &frame{child: Column(f, other), size: geom.Sz(300, 200)}, th, 1)
	run(2)
	l := keyHintOf(w.Offscreen().Ops(), th)
	if l.opacity != 1 || len(l.caps) != 2 {
		t.Fatalf("at rest the hint shows at %v with %d keycaps, want 1 and 2", l.opacity, len(l.caps))
	}
	if end, want := l.caps[1].Max.X, f.size.W-FieldPadding.Default(); end > want+0.01 || end < want-0.01 {
		t.Fatalf("the last keycap ends at %v, want the field's end %v", end, want)
	}
	if h := l.caps[0].Size().H; h != PaletteKeyHeight.Default() {
		t.Fatalf("a keycap is %v tall, want %v", h, PaletteKeyHeight.Default())
	}
	// The placeholder keeps clear of the hint.
	if f.trail < f.size.W-l.caps[0].Min.X {
		t.Fatalf("the text's room ends at %v, over the hint at %v", f.size.W-f.trail, l.caps[0].Min.X)
	}

	// The field takes the keyboard: the hint fades out, one way, and lets go of its room.
	click(w, f.size.W/2, f.size.H/2)
	// turned says the hint has turned back toward showing, carrying on from how fast it fell.
	was, turned := float32(1), false
	for i := range 40 {
		if i == 4 {
			// The keyboard goes elsewhere half way: the hint turns and comes back.
			click(w, other.size.W/2, f.size.H+other.size.H/2)
		}
		run(1)
		l := keyHintOf(w.Offscreen().Ops(), th)
		o := max(l.opacity, 0)
		switch {
		case o > was+1e-4 && i < 4:
			t.Fatalf("frame %d: the hint grew from %v to %v while the field has the keyboard", i, was, o)
		case o > was+1e-4:
			turned = true
		case o < was-1e-4 && turned:
			t.Fatalf("frame %d: the hint turned back again, from %v to %v", i, was, o)
		}
		if l.opacity >= 0 && len(l.caps) != 2 {
			t.Fatalf("frame %d: the hint drew %d keycaps", i, len(l.caps))
		}
		was = o
	}
	if was != 1 {
		t.Fatalf("the field let the keyboard go and the hint ends at %v", was)
	}

	// Text arrives: the hint goes, and its room with it.
	f.SetText("anna", nil)
	run(40)
	if l := keyHintOf(w.Offscreen().Ops(), th); l.opacity >= 0 {
		t.Fatalf("with text the hint still shows at %v", l.opacity)
	}
	if f.hintW != 0 {
		t.Fatalf("with text the hint keeps %v of room", f.hintW)
	}

	// A narrow field drops the hint first and keeps its icon.
	narrow := NewTextField()
	narrow.Icon, narrow.KeyHint = icon.Search, "Ctrl Shift K"
	w, run = stageLook(t, &frame{child: Column(narrow), size: geom.Sz(80, 60)}, th, 1)
	run(2)
	if l := keyHintOf(w.Offscreen().Ops(), th); l.opacity >= 0 || !narrow.fits.icon {
		t.Fatalf("a narrow field shows the hint at %v and its icon %v, want no hint and the icon", l.opacity,
			narrow.fits.icon)
	}
}

// The key hint takes its keycaps' tokens, in a theme that sets them.
func TestAFieldsKeyHintTakesTheKeycapTokens(t *testing.T) {
	th := Dark().With(theme.Set(PaletteKeyHeight, 16))
	f := NewTextField()
	f.KeyHint = "F2"
	w, run := stageLook(t, &frame{child: Column(f), size: geom.Sz(300, 60)}, th, 1)
	run(2)
	l := keyHintOf(w.Offscreen().Ops(), th)
	if len(l.caps) != 1 || l.caps[0].Size().H != 16 {
		t.Fatalf("the hint drew %v, want one keycap 16 tall", l.caps)
	}
}

// textClip returns the right edge of the clip the field with the key hint draws its text in, in the window's space:
// the first clipping layer of whole opacity after the keycaps, as the field draws the hint before its text.
func textClip(ops []paint.Op, th theme.Theme) (float32, bool) {
	radius := PaletteKeyRadius.Get(theme.NewLive(th))
	seen := false
	for _, op := range ops {
		switch op := op.(type) {
		case *paint.RRectOp:
			seen = seen || op.Inset[0].Spread > 0 && op.Radius == radius
		case *paint.LayerOp:
			if seen && op.Opts.Clip && op.Opts.Opacity == 1 {
				return op.Transform.Apply(op.Opts.Bounds.Max).X, true
			}
		}
	}
	return 0, false
}

// The placeholder never runs under the key hint: on every frame the hint shows, at zoom 1 and 1.5, the text's clip
// ends left of the first keycap. The field takes the keyboard, so the hint fades out, then lets it go half way, so it
// comes back.
func TestAPlaceholderStaysClearOfTheKeyHintAsItFades(t *testing.T) {
	th := Dark()
	for _, zoom := range []float32{1, 1.5} {
		f := NewTextField()
		f.Placeholder, f.KeyHint = "Search shares and people everywhere", "Ctrl K"
		other := NewTextField()
		w, run := stageLook(t, &frame{child: Column(f, other), size: geom.Sz(260, 200)}, th, zoom)
		run(2)
		check := func(when string, frame int) {
			t.Helper()
			ops := w.Offscreen().Ops()
			l := keyHintOf(ops, th)
			if l.opacity <= 0 || len(l.caps) == 0 {
				return
			}
			edge, ok := textClip(ops, th)
			if !ok {
				t.Fatalf("zoom %g, %s, frame %d: the field drew no clip for its text", zoom, when, frame)
			}
			if edge > l.caps[0].Min.X+1e-3 {
				t.Fatalf("zoom %g, %s, frame %d: the text runs to %v, %v px into the key hint at %v, shown at %.2f",
					zoom, when, frame, edge, edge-l.caps[0].Min.X, l.caps[0].Min.X, l.opacity)
			}
		}
		check("at rest", 0)
		click(w, f.size.W/2, f.size.H/2)
		for i := range 40 {
			run(1)
			check("taking the keyboard", i)
		}
		click(w, f.size.W/2, f.size.H+f.size.H/2)
		for i := range 40 {
			if i == 3 {
				click(w, f.size.W/2, f.size.H/2)
			}
			if i == 8 {
				click(w, f.size.W/2, f.size.H+f.size.H/2)
			}
			run(1)
			check("letting it go", i)
		}
	}
}

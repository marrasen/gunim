package widget

import (
	"image/color"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// quietKeys is the dark theme with a hover a few levels off the buttons' fill, as a design's theme often sets it:
// a key that lit to the hover would barely change as it is held.
func quietKeys() theme.Theme {
	return Dark().With(
		theme.Set(Ink, color.NRGBA{R: 0xe8, G: 0xea, B: 0xef, A: 0xff}),
		theme.Set(ButtonFill, color.NRGBA{R: 0x20, G: 0x24, B: 0x2d, A: 0xff}),
		theme.Set(ButtonHover, color.NRGBA{R: 0x26, G: 0x2a, B: 0x34, A: 0xff}),
		theme.Set(ButtonEdge, color.NRGBA{R: 0x26, G: 0x2a, B: 0x33, A: 0xff}),
	)
}

// keyFill returns the one rounded rectangle that fills the key at r, in the window's logical pixels, or nil where
// nothing fills it. It finds the key by its centre and its width, squashed as it may be.
func keyFill(t *testing.T, ops []paint.Op, r geom.Rect, scale float32) *paint.RRectOp {
	t.Helper()
	box := geom.Rect{Min: r.Min.Mul(scale), Max: r.Max.Mul(scale)}
	var found *paint.RRectOp
	for _, op := range rrects(ops) {
		d := devRect(op, scale)
		if !box.Contains(d.Center()) || d.Size().W < box.Size().W*0.85 || d.Size().W > box.Size().W*1.05 {
			continue
		}
		if found != nil {
			t.Fatalf("two fills over the key at %v: %v and %v", r, devRect(found, scale), d)
		}
		found = op
	}
	return found
}

// pinKeyIn is key i of p in the window's logical pixels.
func pinKeyIn(t *testing.T, u *gunim.UI, p *PinPad, i int) geom.Rect {
	t.Helper()
	b, ok := u.Bounds(p)
	if !ok {
		t.Fatal("the pad was not laid out")
	}
	return p.keys[i].Add(b.Min)
}

// A digit held glides to the pressed fill on every frame, well apart from the key at rest, at zooms 1 and 1.5, in a
// theme whose hover is a few levels off the buttons' fill: the light theme comes in while it is held, and it glides
// back as it is let go. The delete key is a plain icon at rest, in Ink at 70%, and fills as it is held. A digit
// keeps the buttons' edge.
func TestAPinPadKeyHeldGlidesWellApartOnEveryFrame(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		p := NewPinPad(4, "Unlock")
		w, run := stage(t, &frame{child: offAt(Column(p)), size: geom.Sz(400, 380)})
		w.Offscreen().SetZoom(zoom)
		u := stageUI(t, w, run)
		u.UseTheme(quietKeys())
		run(30)
		scale := w.Offscreen().Scale()
		for _, key := range []int{8, pinDelete} {
			r := pinKeyIn(t, u, p, key)
			mid := r.Center()
			var was color.NRGBA
			for frame := range 150 {
				switch frame {
				case 0:
					w.Input(input.PointerMove{Pos: mid})
					w.Input(input.PointerDown{Pos: mid, Button: input.ButtonPrimary, Clicks: 1})
				case 40:
					u.UseTheme(Light().With(theme.Set(ButtonEdge, color.NRGBA{R: 0xc4, G: 0xc9, B: 0xd3, A: 0xff})))
				case 90:
					w.Input(input.PointerUp{Pos: mid, Button: input.ButtonPrimary})
				}
				run(1)
				th := u.Theme()
				op := keyFill(t, w.Offscreen().Ops(), r, scale)
				var fill color.NRGBA
				if op != nil {
					fill = op.Fill.Solid
				}
				if frame > 0 && apart(was, fill) > 0x30 {
					t.Fatalf("zoom %v, key %d, frame %d: the fill jumps from %v to %v", zoom, key, frame, was, fill)
				}
				was = fill
				rest := ButtonFill.Get(th)
				if key == pinDelete {
					rest = color.NRGBA{}
				}
				switch frame {
				case 39, 89:
					if d := apart(fill, pinPressed(th)); d > 2 {
						t.Errorf("zoom %v, key %d, frame %d: held, the fill is %v, want %v", zoom, key, frame, fill, pinPressed(th))
					}
					if d := apart(fill, rest); d < 0x10 {
						t.Errorf("zoom %v, key %d, frame %d: held, the fill %v is %d levels from the rest fill %v, want 16 or more",
							zoom, key, frame, fill, d, rest)
					}
				case 149:
					if d := apart(fill, rest); d > 2 {
						t.Errorf("zoom %v, key %d: let go, the fill is %v, want %v", zoom, key, fill, rest)
					}
					edge := color.NRGBA{}
					if op != nil {
						edge = op.Inset[0].Color
					}
					want := ButtonEdge.Get(th)
					if key == pinDelete {
						want = color.NRGBA{}
					}
					if apart(edge, want) > 2 {
						t.Errorf("zoom %v, key %d: the edge is %v, want %v", zoom, key, edge, want)
					}
				}
			}
			u.UseTheme(quietKeys())
			run(60)
		}
		// At rest the delete key records no fill, and its icon is Ink at 70%.
		th := u.Theme()
		r := pinKeyIn(t, u, p, pinDelete)
		if op := keyFill(t, w.Offscreen().Ops(), r, scale); op != nil {
			t.Errorf("zoom %v: at rest the delete key records a fill %v and an edge %v, want none",
				zoom, op.Fill.Solid, op.Inset[0].Color)
		}
		var ink []color.NRGBA
		for _, op := range w.Offscreen().Ops() {
			if m, ok := op.(*paint.MaskOp); ok && r.Contains(m.Transform.Apply(m.Rect.Center())) {
				ink = append(ink, m.Color)
			}
		}
		if want := fadedBy(Ink.Get(th), iconQuiet); len(ink) != 1 || apart(ink[0], want) > 2 {
			t.Errorf("zoom %v: the delete key's icon is drawn in %v, want one icon in %v", zoom, ink, want)
		}
	}
}

// The digits are set in MediumFont, or in the face PinKeyFont or the pad's Face names, and the word on the commit key
// in a button's face. A theme's PinDotEdgeWidth rings the empty dots.
func TestAPinPadSetsItsDigitsInItsOwnFace(t *testing.T) {
	bold, regular := text.Inter(text.SemiBold, false), text.Inter(text.Regular, false)
	for _, c := range []struct {
		what        string
		entries     []theme.Entry
		face        theme.Token[*text.Face]
		digit, word *text.Face
	}{
		{"unset", nil, theme.Token[*text.Face]{}, text.InterMedium(), text.InterMedium()},
		{"pinpad.key.font set", []theme.Entry{theme.Set(PinKeyFont, bold), theme.Set(ButtonFont, regular)},
			theme.Token[*text.Face]{}, bold, regular},
		{"Face set", []theme.Entry{theme.Set(PinKeyFont, bold)}, theme.Fixed(regular), regular, text.InterMedium()},
		{"touch", Touch(), theme.Token[*text.Face]{}, text.InterMedium(), text.InterMedium()},
	} {
		p := NewPinPad(4, "Unlock")
		p.Face = c.face
		th := theme.NewLive(Dark().With(append(c.entries, theme.Set(PinDotEdgeWidth, 3))...))
		p.Layout(gunim.Tight(geom.Sz(304, 328)), gunim.Frame{Scale: 1, Theme: th}, gunim.Children{})
		ops := paintedIn(p, geom.Sz(304, 328), th)
		// The keys at rest are the pad's child, which the engine paints.
		var rest paint.Painter
		p.paintRest(&rest, gunim.Frame{Scale: 1, Theme: th}, geom.Sz(304, 328))
		ops = append(ops, rest.Ops()...)
		faces := map[uint32]int{}
		strokes := 0
		for _, op := range ops {
			if r, ok := op.(*paint.TextOp); ok && len(r.Glyphs) > 0 {
				faces[r.Glyphs[0].Face]++
			}
			if r, ok := op.(*paint.RRectOp); ok && r.Stroke.Width > 0 {
				if r.Stroke.Width != 3 {
					t.Errorf("%s: an empty dot's ring is %v wide, want 3", c.what, r.Stroke.Width)
				}
				strokes++
			}
		}
		if strokes != 4 {
			t.Errorf("%s: %d dots ringed, want 4", c.what, strokes)
		}
		digits, word := faceIndex(c.digit), faceIndex(c.word)
		if digits == word {
			if faces[digits] != 11 {
				t.Errorf("%s: the faces drawn are %v, want 11 runs in face %d", c.what, faces, digits)
			}
			continue
		}
		if faces[digits] != 10 || faces[word] != 1 {
			t.Errorf("%s: the faces drawn are %v, want 10 digits in face %d and the word in %d", c.what, faces, digits, word)
		}
	}
}

// Under the touch theme, the words of a wait are medium, as a design sets them at weight 500.
func TestAPinPadsWaitIsMediumUnderTheTouchTheme(t *testing.T) {
	p := NewPinPad(4, "Unlock")
	p.SetWaiting(5*time.Second, nil)
	th := theme.NewLive(Dark().With(Touch()...))
	p.Layout(gunim.Tight(geom.Sz(304, 328)), gunim.Frame{Scale: 1, Theme: th}, gunim.Children{})
	var faces []uint32
	for _, op := range paintedIn(p, geom.Sz(304, 328), th) {
		if r, ok := op.(*paint.TextOp); ok && len(r.Glyphs) > 0 && r.Transform.Apply(geom.Point{}).Y < PinDotRow.Get(th) {
			faces = append(faces, r.Glyphs[0].Face)
		}
	}
	if want := faceIndex(text.InterMedium()); len(faces) != 1 || faces[0] != want {
		t.Fatalf("the wait's words are drawn in faces %v, want one run in face %d", faces, want)
	}
}

// A wait after a wrong PIN draws its ring and its words in the red of an error, ToastErrorInk, or in PinWaitInk
// where a theme sets it, fading in with the wait and out as it ends, on every frame.
func TestAPinPadWaitsInTheRedOfAnError(t *testing.T) {
	waitInk := color.NRGBA{R: 0xff, G: 0xa0, B: 0x30, A: 0xff}
	for _, set := range []bool{false, true} {
		p := NewPinPad(4, "Unlock")
		w, run := stage(t, &frame{child: Column(p), size: geom.Sz(400, 460)})
		u := stageUI(t, w, run)
		th := Dark()
		if set {
			th = th.With(theme.Set(PinWaitInk, waitInk))
		}
		u.UseTheme(th)
		run(10)
		p.SetWaiting(2*time.Second, u)
		var was float32
		for frame := range 200 {
			run(1)
			want := ToastErrorInk.Get(u.Theme())
			if set {
				want = waitInk
			}
			var ink []color.NRGBA
			for _, op := range w.Offscreen().Ops() {
				switch op := op.(type) {
				case *paint.RibbonOp:
					ink = append(ink, op.Points[0].Color)
				case *paint.TextOp:
					if op.Transform.Apply(geom.Point{}).Y < PinDotRow.Get(u.Theme()) {
						ink = append(ink, op.Color)
					}
				}
			}
			if p.Waiting() && len(ink) != 2 {
				t.Fatalf("set %v, frame %d: waiting, the pad draws %d parts of the wait, want the ring and the words",
					set, frame, len(ink))
			}
			for _, c := range ink {
				if c.R != want.R || c.G != want.G || c.B != want.B {
					t.Fatalf("set %v, frame %d: the wait is drawn in %v, want %v", set, frame, c, want)
				}
				a := float32(c.A) / float32(want.A)
				if frame > 0 && abs32(a-was) > 0.35 {
					t.Fatalf("set %v, frame %d: the wait's strength jumps from %.2f to %.2f", set, frame, was, a)
				}
				was = a
			}
		}
		if p.Waiting() {
			t.Fatalf("set %v: the pad still waits after 200 frames of a 2 s wait", set)
		}
	}
}

// keyboardUp mounts a keyboard under a field in the window at zoom, in th, focuses the field and runs until the
// keyboard has landed.
func keyboardUp(t *testing.T, zoom float32, th theme.Theme) (*Keyboard, *gunim.Window, *gunim.UI, func(int)) {
	t.Helper()
	f := NewTextField()
	k := NewKeyboard(Column(f))
	// The stage's window is 800 by 600 device pixels: 533 by 400 at zoom 1.5.
	w, run := stage(t, &frame{child: offAt(k), size: geom.Sz(520, 380)})
	w.Offscreen().SetZoom(zoom)
	u := stageUI(t, w, run)
	u.UseTheme(th)
	run(2)
	u.Focus(f)
	run(90)
	if !k.Shown() {
		t.Fatal("the keyboard did not come up with the field focused")
	}
	return k, w, u, run
}

// kbKeyIn is key i of k in the window's logical pixels.
func kbKeyIn(t *testing.T, u *gunim.UI, k *Keyboard, i int) geom.Rect {
	t.Helper()
	b, ok := u.Bounds(k)
	if !ok {
		t.Fatal("the keyboard was not laid out")
	}
	return k.rects[i].Add(b.Min)
}

// A letter held glides to the pressed fill on every frame, well apart from the key at rest, at zooms 1 and 1.5, in a
// theme whose hover is a few levels off the buttons' fill, and glides back as it is let go.
func TestAKeyboardKeyHeldGlidesWellApartOnEveryFrame(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		k, w, u, run := keyboardUp(t, zoom, quietKeys())
		scale := w.Offscreen().Scale()
		for _, key := range []string{"a", "delete"} {
			kind := keyChar
			if key == "delete" {
				kind = keyDelete
			}
			i := kbIndex(t, k, key, kind)
			r := kbKeyIn(t, u, k, i)
			mid := r.Center()
			var was color.NRGBA
			for frame := range 120 {
				switch frame {
				case 0:
					w.Input(input.PointerDown{Pos: mid, Button: input.ButtonPrimary, Clicks: 1})
				case 60:
					w.Input(input.PointerUp{Pos: mid, Button: input.ButtonPrimary})
				}
				run(1)
				th := u.Theme()
				op := keyFill(t, w.Offscreen().Ops(), r, scale)
				if op == nil {
					t.Fatalf("zoom %v, key %s, frame %d: nothing fills the key", zoom, key, frame)
				}
				fill := op.Fill.Solid
				if frame > 0 && apart(was, fill) > 0x30 {
					t.Fatalf("zoom %v, key %s, frame %d: the fill jumps from %v to %v", zoom, key, frame, was, fill)
				}
				was = fill
				rest := ButtonFill.Get(th)
				if key == "delete" {
					rest = KeyboardKeyFill.Get(th)
				}
				switch frame {
				case 59:
					if want := keyPressed(rest, th); apart(fill, want) > 2 {
						t.Errorf("zoom %v, key %s: held, the fill is %v, want %v", zoom, key, fill, want)
					}
					if d := apart(fill, rest); d < 0x10 {
						t.Errorf("zoom %v, key %s: held, the fill %v is %d levels from the rest fill %v, want 16 or more",
							zoom, key, fill, d, rest)
					}
				case 119:
					if apart(fill, rest) > 2 {
						t.Errorf("zoom %v, key %s: let go, the fill is %v, want %v", zoom, key, fill, rest)
					}
				}
			}
		}
	}
}

// shiftLook returns Shift's fill, its arrow's ink, and the lock's bar under the arrow, or nil.
func shiftLook(t *testing.T, ops []paint.Op, r geom.Rect, scale float32) (fill, ink color.NRGBA, bar *paint.RRectOp) {
	t.Helper()
	op := keyFill(t, ops, r, scale)
	if op == nil {
		t.Fatal("nothing fills Shift")
	}
	fill = op.Fill.Solid
	box := geom.Rect{Min: r.Min.Mul(scale), Max: r.Max.Mul(scale)}
	for _, o := range ops {
		switch o := o.(type) {
		case *paint.MaskOp:
			if box.Contains(o.Transform.Apply(o.Rect.Center()).Mul(scale)) {
				ink = o.Color
			}
		case *paint.RRectOp:
			if d := devRect(o, scale); box.Contains(d.Center()) && d.Size().W < box.Size().W/2 {
				bar = o
			}
		}
	}
	return fill, ink, bar
}

// Shift turned on fills on every frame, at zooms 1 and 1.5, in the dark, light and contrast themes, from its rest
// fill to KeyboardShiftFill with its arrow in KeyboardShiftInk: Ink and KeyboardFill where a theme leaves them, the
// key turned over. Pressed twice it locks, and a bar KeyboardLock tall fades in under the arrow. Held while it is
// on, it goes a step toward its arrow's ink, and let go it glides off. On every frame Shift is not gliding between
// on and off, its arrow reads on its fill at 4.5:1 or more.
func TestShiftOnFillsTheKeyOnEveryFrame(t *testing.T) {
	themes := map[string]theme.Theme{
		"dark":     quietKeys(),
		"light":    Light(),
		"contrast": Dark().With(Contrast(blackContrast)...),
	}
	for name, base := range themes {
		for _, zoom := range []float32{1, 1.5} {
			k, w, u, run := keyboardUp(t, zoom, base.With(theme.Set(KeyboardLock, 3)))
			w.TimeByFrames(true)
			scale := w.Offscreen().Scale()
			i := kbIndex(t, k, "", keyShift)
			r := kbKeyIn(t, u, k, i)
			mid := r.Center()
			down := func() { w.Input(input.PointerDown{Pos: mid, Button: input.ButtonPrimary, Clicks: 1}) }
			up := func() { w.Input(input.PointerUp{Pos: mid, Button: input.ButtonPrimary}) }
			tap := func() { down(); up() }
			th := u.Theme()
			panel := KeyboardFill.Get(th)
			rest, on := KeyboardKeyFill.Get(th), colorOr(KeyboardShiftFill, Ink, th)
			restInk, onInk := Ink.Get(th), colorOr(KeyboardShiftInk, KeyboardFill, th)
			var was color.NRGBA
			steps := 0
			for frame := range 220 {
				switch frame {
				case 0:
					tap()
				case 60, 62:
					// Two taps in a row lock it.
					tap()
					if frame == 60 {
						tap()
					}
				case 100:
					// Held while it is on.
					down()
				case 140:
					// Let go, the tap turns it off.
					up()
				}
				run(1)
				fill, ink, bar := shiftLook(t, w.Offscreen().Ops(), r, scale)
				if d := apart(was, fill); frame > 0 && d > 0 {
					steps++
					if d > apart(rest, on)/2 {
						t.Fatalf("%s, zoom %v, frame %d: Shift's fill jumps from %v to %v", name, zoom, frame, was, fill)
					}
				}
				was = fill
				if v := k.shiftOn.Value(); v > 0.99 || v < 0.01 {
					shown := laidOver(fill, panel, fill.A)
					if got := paint.ContrastRatio(laidOver(ink, shown, ink.A), shown); got < 4.5 {
						t.Fatalf("%s, zoom %v, frame %d: Shift's arrow %v reads at %.2f:1 on its fill %v, want 4.5:1",
							name, zoom, frame, ink, got, fill)
					}
				}
				switch frame {
				case 59:
					if apart(fill, on) > 2 || apart(ink, onInk) > 2 {
						t.Errorf("%s, zoom %v: on, Shift is %v with its arrow in %v, want %v and %v",
							name, zoom, fill, ink, on, onInk)
					}
					if bar != nil {
						t.Errorf("%s, zoom %v: on once, Shift draws the lock's bar", name, zoom)
					}
				case 99:
					if k.shift != shiftLocked {
						t.Fatalf("%s, zoom %v: two taps in a row leave Shift at %d, want it locked", name, zoom, k.shift)
					}
					if bar == nil {
						t.Fatalf("%s, zoom %v: locked, Shift draws no bar", name, zoom)
					}
					if h := bar.Rect.Size().H; abs32(h*scale-3*scale) > 1 {
						t.Errorf("%s, zoom %v: the lock's bar is %v tall, want KeyboardLock's 3", name, zoom, h)
					}
					if apart(bar.Fill.Solid, onInk) > 2 {
						t.Errorf("%s, zoom %v: the lock's bar is %v, want the arrow's %v", name, zoom, bar.Fill.Solid, onInk)
					}
				case 139:
					want := anim.Mix(anim.ColorCodec, on, onInk, keyPress)
					if apart(fill, want) > 2 || apart(fill, on) < 0x0c {
						t.Errorf("%s, zoom %v: held while on, Shift is %v, want %v, a step from %v",
							name, zoom, fill, want, on)
					}
				case 219:
					if apart(fill, rest) > 2 || apart(ink, restInk) > 2 || bar != nil {
						t.Errorf("%s, zoom %v: off, Shift is %v with its arrow in %v and bar %v, want %v and %v and none",
							name, zoom, fill, ink, bar != nil, rest, restInk)
					}
				}
			}
			if steps < 6 {
				t.Errorf("%s, zoom %v: Shift's fill changed on %d frames, want it to glide on and off", name, zoom, steps)
			}
		}
	}
}

// The keyboard's panel has a line along its top, DividerWidth thick, in DividerInk or KeyboardEdge where a theme sets
// it, which rides up with the panel on every frame as it opens.
func TestTheKeyboardsPanelHasATopEdge(t *testing.T) {
	edge := color.NRGBA{R: 0x50, G: 0x60, B: 0x70, A: 0xff}
	for _, set := range []bool{false, true} {
		th := Dark().With(theme.Set(DividerWidth, 2))
		if set {
			th = th.With(theme.Set(KeyboardEdge, edge))
		}
		f := NewTextField()
		k := NewKeyboard(Column(f))
		w, run := stage(t, &frame{child: k, size: geom.Sz(600, 400)})
		u := stageUI(t, w, run)
		u.UseTheme(th)
		run(2)
		u.Focus(f)
		for frame := range 90 {
			run(1)
			if k.top >= 399.5 {
				continue
			}
			want := DividerInk.Get(u.Theme())
			if set {
				want = edge
			}
			var lines []*paint.RRectOp
			for _, op := range rrects(w.Offscreen().Ops()) {
				if op.Rect.Size().W >= 599 && op.Rect.Size().H < 3 {
					lines = append(lines, op)
				}
			}
			if len(lines) != 1 {
				t.Fatalf("set %v, frame %d: %d lines across the panel, want one", set, frame, len(lines))
			}
			l := lines[0]
			if abs32(l.Rect.Min.Y-k.top) > 1 || abs32(l.Rect.Size().H-2) > 0.01 || apart(l.Fill.Solid, want) > 2 {
				t.Fatalf("set %v, frame %d: the line is %v in %v, want 2 tall at the panel's top %v in %v",
					set, frame, l.Rect, l.Fill.Solid, k.top, want)
			}
		}
	}
}

// The touch kit's new parts read: a held key well apart from its rest, Shift's arrow on its fill, the delete key's
// icon and the wait's words, in the dark theme and the light.
func TestTheTouchKitsPressedStatesRead(t *testing.T) {
	for name, base := range map[string]theme.Theme{"dark": Dark(), "light": Light()} {
		th := theme.NewLive(base.With(Touch()...))
		for _, c := range []struct {
			what   string
			fg, bg color.NRGBA
			least  float64
		}{
			{"Shift's arrow on its fill", colorOr(KeyboardShiftInk, KeyboardFill, th), colorOr(KeyboardShiftFill, Ink, th), 4.5},
			{"the wait's words", colorOr(PinWaitInk, ToastErrorInk, th), Background.Get(th), 4.5},
			{"the delete key's icon", pinDeleteOver(th),
				Background.Get(th), 3},
		} {
			if got := paint.ContrastRatio(c.fg, c.bg); got < c.least {
				t.Errorf("%s: %s reads at %.2f:1, want %.1f:1 or more", name, c.what, got, c.least)
			}
		}
		for _, c := range []struct {
			what          string
			rest, pressed color.NRGBA
		}{
			{"a PIN key", ButtonFill.Get(th), pinPressed(th)},
			{"a letter key", ButtonFill.Get(th), keyPressed(ButtonFill.Get(th), th)},
			{"a key with no letter", KeyboardKeyFill.Get(th), keyPressed(KeyboardKeyFill.Get(th), th)},
		} {
			if d := apart(c.rest, c.pressed); d < 0x10 {
				t.Errorf("%s: %s held is %d levels from its rest, want 16 or more", name, c.what, d)
			}
		}
	}
}

// pinDeleteOver is the delete key's icon laid over the window's background.
func pinDeleteOver(th *theme.Live) color.NRGBA {
	c := quietOr(PinDeleteInk, th, Ink.Get(th), iconQuiet)
	return laidOver(c, Background.Get(th), c.A)
}

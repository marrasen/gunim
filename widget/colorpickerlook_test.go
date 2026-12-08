package widget

import (
	"image/color"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// stripKnob returns the knob and the halo drawn on the strip n, in device pixels: the knob is the round op with a
// drop shadow whose centre is on the strip's middle row, and the halo the round stroke there. halo is nil while
// none is drawn.
func stripKnob(t *testing.T, ops []paint.Op, u *gunim.UI, n gunim.Node, scale float32) (knob, halo *paint.RRectOp) {
	t.Helper()
	r, ok := u.Bounds(n)
	if !ok {
		t.Fatal("the strip was not drawn")
	}
	mid := r.Center().Y * scale
	for _, op := range rrects(ops) {
		d := devRect(op, scale)
		if abs32(d.Center().Y-mid) > 1 || abs32(d.Size().W-d.Size().H) > 0.5 || d.Size().W > r.Size().W*scale/2 {
			continue
		}
		switch {
		case op.Shadow != (paint.Shadow{}):
			knob = op
		case op.Stroke.Width > 0:
			halo = op
		}
	}
	if knob == nil {
		t.Fatal("no knob on the strip")
	}
	return knob, halo
}

// The hue strip's knob lights under the pointer on every frame, at zooms 1 and 1.5: the pointer comes onto the
// strip, the theme switches to the light one while it is there, the knob is pressed and dragged off the strip, let
// go there, and the pointer leaves. The knob grows by colorpicker.knob.grow and a halo of Ink at 14% rings it, each
// gliding in and out with no jump. It stays lit through the drag off the strip and goes out once it is let go.
func TestAPickerKnobLightsUnderThePointerOnEveryFrame(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		p := NewColorPicker(color.NRGBA{R: 0x5b, G: 0x8c, B: 0xff, A: 0xff})
		w, run := stage(t, &frame{child: offAt(p), size: geom.Sz(240, 340)})
		w.Offscreen().SetZoom(zoom)
		u := stageUI(t, w, run)
		run(30)
		scale := w.Offscreen().Scale()
		strip, _ := u.Bounds(p.hueBar)
		on := geom.Pt(strip.Min.X+40, strip.Center().Y)
		size := ColorPickerKnob.Default()
		grow := ColorPickerKnobGrow.Default()
		var wasD float32
		var wasA uint8
		between := 0
		for frame := range 200 {
			switch frame {
			case 10:
				w.Input(input.PointerMove{Pos: on})
			case 50:
				u.UseTheme(Light())
			case 90:
				w.Input(input.PointerDown{Pos: on, Button: input.ButtonPrimary, Clicks: 1})
			case 100:
				w.Input(input.PointerMove{Pos: geom.Pt(on.X, strip.Max.Y+60)})
				w.Input(input.PointerLeave{})
			case 130:
				w.Input(input.PointerUp{Pos: geom.Pt(on.X, strip.Max.Y+60), Button: input.ButtonPrimary})
			}
			run(1)
			th := u.Theme()
			knob, halo := stripKnob(t, w.Offscreen().Ops(), u, p.hueBar, scale)
			d := devRect(knob, scale).Size().W / scale
			var a uint8
			if halo != nil {
				a = halo.Stroke.Color.A
				if wide := halo.Stroke.Width; abs32(wide-ColorPickerKnobHaloWidth.Default()) > 0.01 {
					t.Fatalf("zoom %v, frame %d: the halo is %v wide", zoom, frame, wide)
				}
			}
			if d < size-0.05 || d > size+grow+0.05 {
				t.Fatalf("zoom %v, frame %d: the knob is %v across, want %v to %v", zoom, frame, d, size, size+grow)
			}
			if frame > 0 && (abs32(d-wasD) > grow*0.6 || abs(int(a)-int(wasA)) > 0x18) {
				t.Fatalf("zoom %v, frame %d: the knob jumps from %v across, halo %#x, to %v, halo %#x", zoom, frame, wasD, wasA, d, a)
			}
			if a > 0 && a < 0x20 && frame < 50 {
				between++
			}
			wasD, wasA = d, a
			want := fadedBy(Ink.Get(th), knobHalo)
			switch {
			case frame < 10:
				if halo != nil || abs32(d-size) > 0.01 {
					t.Fatalf("zoom %v, frame %d: at rest the knob is %v across with a halo %v", zoom, frame, d, halo != nil)
				}
			case frame == 49, frame == 89, frame == 129:
				if halo == nil || apart(halo.Stroke.Color, want) > 2 || abs32(d-size-grow) > 0.05 {
					t.Fatalf("zoom %v, frame %d: lit, the knob is %v across with halo %+v, want %v and %v", zoom, frame, d, halo, size+grow, want)
				}
			case frame == 199:
				if halo != nil || abs32(d-size) > 0.01 {
					t.Fatalf("zoom %v: let go off the strip, the knob is %v across with a halo %v", zoom, d, halo != nil)
				}
			}
		}
		if between < 2 {
			t.Errorf("zoom %v: the halo showed half lit on %d frames, want it to fade in", zoom, between)
		}
	}
}

// A knob's halo and shadow come from their tokens where a theme sets them, and the knob's colour shows
// colorpicker.knob.inset in from its rim.
func TestAPickerKnobTakesItsTokens(t *testing.T) {
	halo := color.NRGBA{R: 0x10, G: 0x20, B: 0x30, A: 0x40}
	shadow := paint.Shadow{Offset: geom.Pt(0, 2), Blur: 4, Spread: 2, Color: color.NRGBA{A: 0x73}}
	th := theme.NewLive(Dark().With(theme.Set(ColorPickerKnobHalo, halo), theme.Set(ColorPickerKnobShadow, shadow),
		theme.Set(ColorPickerKnobInset, 2), theme.Set(ColorPickerKnob, 18)))
	p := &paint.Painter{}
	paintPickKnob(p, th, geom.Pt(50, 50), color.NRGBA{R: 0xff, A: 0xff}, 1)
	ops := rrects(p.Ops())
	if len(ops) != 3 {
		t.Fatalf("a lit knob draws %d ops, want 3", len(ops))
	}
	if ops[0].Shadow != shadow || ops[0].Rect.Size().W != 20 {
		t.Errorf("the knob is %v across with shadow %+v", ops[0].Rect.Size().W, ops[0].Shadow)
	}
	if ops[1].Stroke.Color != halo {
		t.Errorf("the halo is %v, want %v", ops[1].Stroke.Color, halo)
	}
	if got := ops[2].Rect.Size().W; got != 16 {
		t.Errorf("the knob's colour is %v across, want 16", got)
	}

	// The dark and light themes cast it in their knob shadow, and a contrast theme casts none.
	for _, c := range []struct {
		th   theme.Theme
		want color.NRGBA
	}{{Dark(), color.NRGBA{A: 0x58}}, {Light(), color.NRGBA{A: 0x40}}} {
		live := theme.NewLive(c.th)
		if got := ColorPickerKnobShadow.Get(live); got != knobShadowIn(c.want) || got.Color != KnobShadow.Get(live) {
			t.Errorf("the knob's shadow is %+v, want it in %v", got, c.want)
		}
	}
	hc := theme.NewLive(ForLook(Dark(), contrastLook))
	if got := ColorPickerKnobShadow.Get(hc); got.Color.A != 0 {
		t.Errorf("a contrast theme's knob casts %+v", got)
	}
	if got := quietOr(ColorPickerKnobHalo, hc, Ink.Get(hc), knobHalo); got != (color.NRGBA{R: 0xff, G: 0xff, A: 0xff}) {
		t.Errorf("a contrast theme's halo is %v, want the highlight", got)
	}
}

// contrastLook is a system look with a contrast theme of black, white and yellow.
var contrastLook = gunim.SystemLook{Contrast: &gunim.ContrastColors{Window: color.NRGBA{A: 0xff},
	WindowText: color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}, Highlight: color.NRGBA{R: 0xff, G: 0xff, A: 0xff}}}

// The knob's shadow glides on every frame of a switch into a contrast theme and back out, and of a switch to a
// theme that sets colorpicker.knob.shadow, at zooms 1 and 1.5: its colour, blur and offset each move by less than
// a third of the way on any frame, and land on the theme's values.
func TestAPickerKnobsShadowGlidesThroughASwitch(t *testing.T) {
	own := paint.Shadow{Offset: geom.Pt(0, 3), Blur: 8, Spread: 2, Color: color.NRGBA{A: 0x90}}
	for _, zoom := range []float32{1, 1.5} {
		p := NewColorPicker(color.NRGBA{R: 0x5b, G: 0x8c, B: 0xff, A: 0xff})
		w, run := stage(t, &frame{child: offAt(p), size: geom.Sz(240, 340)})
		w.Offscreen().SetZoom(zoom)
		u := stageUI(t, w, run)
		run(30)
		scale := w.Offscreen().Scale()
		steps := []struct {
			th   theme.Theme
			want paint.Shadow
		}{
			{ForLook(Dark(), contrastLook), knobShadowIn(color.NRGBA{})},
			{Dark(), knobShadowIn(color.NRGBA{A: 0x58})},
			{Dark().With(theme.Set(ColorPickerKnobShadow, own)), own},
			{Light(), knobShadowIn(color.NRGBA{A: 0x40})},
		}
		knob, _ := stripKnob(t, w.Offscreen().Ops(), u, p.hueBar, scale)
		was := knob.Shadow
		for i, step := range steps {
			u.UseTheme(step.th)
			moved := 0
			for frame := range 90 {
				run(1)
				knob, _ := stripKnob(t, w.Offscreen().Ops(), u, p.hueBar, scale)
				sh := knob.Shadow
				if d := abs(int(sh.Color.A) - int(was.Color.A)); d > 0x30 {
					t.Fatalf("zoom %v, switch %d, frame %d: the shadow's alpha jumps from %#x to %#x", zoom, i, frame, was.Color.A, sh.Color.A)
				}
				if abs32(sh.Blur-was.Blur) > 2 || abs32(sh.Offset.Y-was.Offset.Y) > 1 || abs32(sh.Spread-was.Spread) > 1 {
					t.Fatalf("zoom %v, switch %d, frame %d: the shadow jumps from %+v to %+v", zoom, i, frame, was, sh)
				}
				if sh != was {
					moved++
				}
				was = sh
			}
			if was != step.want {
				t.Fatalf("zoom %v, switch %d: the shadow lands on %+v, want %+v", zoom, i, was, step.want)
			}
			if moved < 3 {
				t.Errorf("zoom %v, switch %d: the shadow moved on %d frames, want it to glide", zoom, i, moved)
			}
		}
	}
}

// The square and both strips carry a ring inside their edge, in Ink at 10% where the theme leaves colorpicker.edge,
// in the same op as their last fill.
func TestThePickersSquareAndStripsHaveAnEdge(t *testing.T) {
	for _, c := range []struct {
		th   theme.Theme
		want func(*theme.Live) color.NRGBA
	}{
		{Dark(), func(th *theme.Live) color.NRGBA { return fadedBy(Ink.Get(th), pickEdge) }},
		{Light(), func(th *theme.Live) color.NRGBA { return fadedBy(Ink.Get(th), pickEdge) }},
		{Dark().With(theme.Set(ColorPickerEdge, color.NRGBA{R: 1, G: 2, B: 3, A: 4})), func(*theme.Live) color.NRGBA {
			return color.NRGBA{R: 1, G: 2, B: 3, A: 4}
		}},
	} {
		th := theme.NewLive(c.th)
		p := NewColorPicker(color.NRGBA{R: 0x5b, G: 0x8c, B: 0xff, A: 0x80})
		for _, part := range []gunim.Node{p.plane, p.hueBar, p.alpBar, p.swatch} {
			pt := &paint.Painter{}
			box := geom.Sz(200, 14)
			if part == p.plane {
				box = geom.Sz(200, 200)
			}
			part.Paint(pt, gunim.Frame{Scale: 1, Theme: th}, box, gunim.Children{})
			edged := 0
			for _, op := range rrects(pt.Ops()) {
				if in := op.Inset[0]; in.Spread == 1 && in.Color == c.want(th) && op.Rect == (geom.Rect{Max: box.Point()}) {
					edged++
				}
			}
			if edged != 1 {
				t.Errorf("%T draws %d edges in %v", part, edged, c.want(th))
			}
		}
	}
}

// swatchRule returns where the line between the old colour and the new stands in the swatch, from its left in
// logical px, and false while none is drawn.
func swatchRule(t *testing.T, ops []paint.Op, u *gunim.UI, q *pickSwatch, scale float32) (float32, bool) {
	t.Helper()
	r, ok := u.Bounds(q)
	if !ok {
		t.Fatal("the swatch was not drawn")
	}
	for _, op := range rrects(ops) {
		d := devRect(op, scale)
		if abs32(d.Size().H-r.Size().H*scale) < 0.5 && d.Size().W <= scale+0.01 && d.Min.X >= r.Min.X*scale-1 &&
			d.Max.X <= r.Max.X*scale+1 && abs32(d.Min.Y-r.Min.Y*scale) < 0.5 {
			return d.Center().X/scale - r.Min.X, true
		}
	}
	return 0, false
}

// glyphX is where a run's first glyph stands across, in logical px.
func glyphX(op *paint.TextOp) float32 { return op.Transform.Apply(op.Glyphs[0].At).X }

// The swatch shows one colour while the colour picked is the one the picker started with, at zooms 1 and 1.5. On
// every frame after a key changes the colour, the old colour slides in from the left until it fills half the
// swatch, and slides out again once the swatch brings the old colour back.
func TestThePickersSwatchSplitsOnlyOnceTheColourChanges(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		p := NewColorPicker(color.NRGBA{R: 0x5b, G: 0x8c, B: 0xff, A: 0xff})
		w, run := stage(t, &frame{child: offAt(p), size: geom.Sz(240, 340)})
		w.Offscreen().SetZoom(zoom)
		u := stageUI(t, w, run)
		run(30)
		scale := w.Offscreen().Scale()
		sb, _ := u.Bounds(p.swatch)
		if abs32(sb.Size().W-sb.Size().H) > 0.01 {
			t.Fatalf("zoom %v: the swatch is %v, want a square", zoom, sb.Size())
		}
		half := sb.Size().W / 2
		var was float32
		moving := 0
		for frame := range 120 {
			switch frame {
			case 10:
				u.Focus(p.plane)
				w.Input(input.KeyPress{Key: input.KeyLeft, Mods: input.ModShift})
				w.Input(input.KeyRelease{Key: input.KeyLeft, Mods: input.ModShift})
			case 60:
				u.Focus(p.swatch)
				w.Input(input.KeyPress{Key: input.KeySpace})
				w.Input(input.KeyRelease{Key: input.KeySpace})
			}
			run(1)
			at, shown := swatchRule(t, w.Offscreen().Ops(), u, p.swatch, scale)
			if !shown {
				at = 0
			}
			if at < -0.01 || at > half+0.01 {
				t.Fatalf("zoom %v, frame %d: the line is at %v in a swatch %v wide", zoom, frame, at, 2*half)
			}
			if abs32(at-was) > half*0.6 {
				t.Fatalf("zoom %v, frame %d: the line jumps from %v to %v", zoom, frame, was, at)
			}
			if at > 0.5 && at < half-0.5 {
				moving++
			}
			was = at
			switch frame {
			case 9:
				if shown {
					t.Fatalf("zoom %v: with the colour unchanged the swatch shows a line at %v", zoom, at)
				}
			case 59:
				if abs32(at-half) > 0.6 {
					t.Fatalf("zoom %v: changed, the line is at %v, want %v", zoom, at, half)
				}
			case 119:
				if shown || p.Value() != p.Original() {
					t.Fatalf("zoom %v: brought back to %v, the swatch shows a line %v", zoom, p.Value(), shown)
				}
			}
		}
		if moving < 4 {
			t.Errorf("zoom %v: the old colour slid on %d frames, want it to glide in and out", zoom, moving)
		}
	}
}

// A picker whose old colour is set apart before its first layout shows both colours on its first frame.
func TestAPickerChangedBeforeItsFirstLayoutShowsTheOldColourAtOnce(t *testing.T) {
	p := NewColorPicker(color.NRGBA{R: 0x5b, G: 0x8c, B: 0xff, A: 0xff})
	p.SetOriginal(color.NRGBA{R: 0xff, A: 0xff}, nil)
	_, run := stage(t, &frame{child: p, size: geom.Sz(240, 340)})
	run(1)
	if got := p.swatch.split.Value(); got != 1 {
		t.Fatalf("on the first frame the old colour is %v of the way in", got)
	}
}

// The row under the strips holds the swatch, the hex after a "#" in upper case, and the opacity in percent. The
// opacity field follows the strip and sets it, and an opaque picker leaves it out, its room going to the hex.
func TestThePickersRowHoldsTheHexAndTheOpacity(t *testing.T) {
	p, w, run, changed, committed := pickerStage(t, color.NRGBA{R: 0x5b, G: 0x8c, B: 0xff, A: 0xff})
	u := stageUI(t, w, run)
	if p.hex.Text() != "5B8CFF" || p.hex.Prefix != "#" {
		t.Fatalf("the hex field holds %q after %q", p.hex.Text(), p.hex.Prefix)
	}
	if p.alpNum.Value() != 100 || p.alpNum.Text() != "100" || p.alpNum.Suffix != "%" {
		t.Fatalf("the opacity field holds %v, written %q%s", p.alpNum.Value(), p.alpNum.Text(), p.alpNum.Suffix)
	}
	hb, _ := u.Bounds(p.hex)
	ab, ok := u.Bounds(p.alpNum)
	sb, _ := u.Bounds(p.swatch)
	if !ok || ab.Max.X > 200.01 || hb.Max.X > ab.Min.X || sb.Max.X > hb.Min.X || ab.Min.Y != hb.Min.Y {
		t.Fatalf("the row is swatch %v, hex %v and opacity %v", sb, hb, ab)
	}

	// The strip moves the field.
	u.Focus(p.alpBar)
	key(w, run, input.KeyHome, 0)
	run(2)
	if p.alpNum.Value() != 0 || p.hex.Text() != "5B8CFF" {
		t.Fatalf("at opacity 0 the fields hold %q and %v", p.hex.Text(), p.alpNum.Value())
	}
	// The field moves the strip, and Enter commits.
	u.Focus(p.alpNum)
	p.alpNum.SetText("", u)
	before := len(*changed)
	w.Input(input.TextInput{Text: "50"})
	run(1)
	if got := p.Value().A; got != 0x80 || len(*changed) == before {
		t.Fatalf("typing 50 gives alpha %#x", got)
	}
	n := len(*committed)
	key(w, run, input.KeyEnter, 0)
	if len(*committed) != n+1 {
		t.Fatal("Enter in the opacity field commits nothing")
	}

	o := NewColorPicker(color.NRGBA{R: 0x5b, G: 0x8c, B: 0xff, A: 0xff})
	o.Opaque = true
	w2, run2 := stage(t, &frame{child: o, size: geom.Sz(200, 300)})
	run2(1)
	u2 := stageUI(t, w2, run2)
	ob, _ := u2.Bounds(o.hex)
	if ob.Max.X < 199.99 {
		t.Fatalf("an opaque picker's hex field ends at %v, want the picker's end", ob.Max.X)
	}
	for _, op := range textOps(w2.Offscreen().Ops()) {
		if glyphX(op) >= 199 {
			t.Fatalf("an opaque picker draws text at %v, past its hex field", glyphX(op))
		}
	}
}

// Escape in the opacity field closes the picker a colour button opened, as it does in the hex field.
func TestEscapeInThePickersOpacityFieldClosesIt(t *testing.T) {
	b := NewColorButton(color.NRGBA{B: 0xff, A: 0xff})
	w, run := stage(t, &frame{child: b, size: geom.Sz(54, 36)})
	u := stageUI(t, w, run)
	b.Open(u)
	run(10)
	u.Focus(b.Picker().alpNum)
	key(w, run, input.KeyEscape, 0)
	run(30)
	if b.IsOpen() {
		t.Fatal("Escape in the opacity field leaves the picker open")
	}
}

// A colour button with Hex leads with its chip and writes the hex after it in upper case, in colorbutton.hex.ink;
// with HexFirst the hex comes first and the chip at the end.
func TestAColorButtonWithHexLeadsWithItsChip(t *testing.T) {
	for _, first := range []bool{false, true} {
		b := NewColorButton(color.NRGBA{R: 0x3f, G: 0xbf, B: 0x7f, A: 0x80})
		b.Hex, b.HexFirst = true, first
		ink := color.NRGBA{R: 0xa2, G: 0xa8, B: 0xb5, A: 0xff}
		th := theme.NewLive(Dark().With(theme.Set(ColorHexInk, ink)))
		f := gunim.Frame{Scale: 1, Theme: th}
		size := b.Layout(gunim.Tight(geom.Sz(200, 28)), f, gunim.Children{})
		if b.hexText.s != "#3FBF7F80" {
			t.Fatalf("the button writes %q", b.hexText.s)
		}
		p := &paint.Painter{}
		b.Paint(p, f, size, gunim.Children{})
		var chip *paint.RRectOp
		for _, op := range rrects(p.Ops()) {
			if op.Fill.Solid == b.Value() {
				chip = op
			}
		}
		runs := textOps(p.Ops())
		if chip == nil || len(runs) != 1 {
			t.Fatalf("HexFirst %v: the button draws a chip %v and %d runs", first, chip != nil, len(runs))
		}
		if got := runs[0].Color; got != ink {
			t.Errorf("HexFirst %v: the hex is in %v, want %v", first, got, ink)
		}
		textX := glyphX(runs[0])
		if lead := chip.Rect.Max.X <= textX; lead == first {
			t.Errorf("HexFirst %v: the chip spans %v and the hex starts at %v", first, chip.Rect, textX)
		}
		if !first && (chip.Rect.Min.X != ControlGap.Default() || textX-chip.Rect.Max.X < ControlGap.Default()) {
			t.Errorf("the chip spans %v and the hex starts at %v, want the chip and the hex %v in", chip.Rect, textX,
				ControlGap.Default())
		}
	}
}

// A field's Prefix stands before the text in the placeholder's ink, apart from it: the text and the caret start
// after it, and Text holds the text alone.
func TestAFieldsPrefixStandsBeforeItsText(t *testing.T) {
	plain, pre := NewTextField(), NewTextField()
	pre.Prefix = "#"
	for _, f := range []*TextField{plain, pre} {
		f.SetText("ab", nil)
	}
	w, run := stage(t, &frame{child: Column(plain, pre), size: geom.Sz(200, 100)})
	run(2)
	u := stageUI(t, w, run)
	if pre.Text() != "ab" {
		t.Fatalf("the field holds %q", pre.Text())
	}
	adv := pre.prefixRun.run.Advance
	if adv <= 0 || abs32(pre.lead-plain.lead-adv) > 0.01 {
		t.Fatalf("the text starts %v after a plain field's, want the prefix's %v", pre.lead-plain.lead, adv)
	}
	pb, _ := u.Bounds(pre)
	inks := map[color.NRGBA]int{}
	for _, op := range textOps(w.Offscreen().Ops()) {
		if y := op.Transform.Apply(op.Glyphs[0].At).Y; y > pb.Min.Y && y < pb.Max.Y {
			inks[op.Color]++
		}
	}
	if inks[Placeholder.Default()] != 1 || inks[Ink.Default()] != 1 {
		t.Fatalf("the field with a prefix draws runs in %v", inks)
	}
	// A click on the prefix puts the caret before the text.
	u.Focus(pre)
	click(w, pb.Min.X+FieldPadding.Default()+1, pb.Center().Y)
	run(2)
	if pre.caret != 0 {
		t.Fatalf("a click on the prefix puts the caret at %d", pre.caret)
	}
}

// In a popup, letting go of a drag on the opacity field and a screen reader setting it commit and leave the popup
// open. Enter commits and closes it.
func TestThePickersOpacityFieldClosesThePopupOnlyOnEnter(t *testing.T) {
	p, w, run, _, committed := pickerStage(t, color.NRGBA{R: 0x5b, G: 0x8c, B: 0xff, A: 0x80})
	closes := 0
	p.done = func(*gunim.UI) { closes++ }
	u := stageUI(t, w, run)
	if p.alpNum.Value() != 50 {
		t.Fatalf("the opacity field starts at %v", p.alpNum.Value())
	}
	r, _ := u.Bounds(p.alpNum)
	c := r.Center()
	pressDrag(w, run, c, c.Add(geom.Pt(0, -10)), c.Add(geom.Pt(0, -20)), c.Add(geom.Pt(0, -30)))
	w.Input(input.PointerUp{Pos: c.Add(geom.Pt(0, -30)), Button: input.ButtonPrimary, Time: time.Now()})
	run(2)
	if p.alpNum.Value() <= 50 || len(*committed) != 1 {
		t.Fatalf("a drag up leaves the field at %v with %d commits", p.alpNum.Value(), len(*committed))
	}
	if closes != 0 {
		t.Fatal("letting go of a drag on the opacity field closes the popup")
	}
	if !p.alpNum.AccessAct(access.Request{SetValue: true, Value: 70}, u) || p.Value().A != 0xb3 || len(*committed) != 2 {
		t.Fatalf("a screen reader's 70 gives alpha %#x and %d commits", p.Value().A, len(*committed))
	}
	if closes != 0 {
		t.Fatal("a screen reader setting the opacity closes the popup")
	}
	u.Focus(p.alpNum)
	p.alpNum.SetText("", u)
	w.Input(input.TextInput{Text: "60"})
	run(1)
	key(w, run, input.KeyEnter, 0)
	if closes != 1 || p.Value().A != 0x99 || len(*committed) != 3 {
		t.Fatalf("Enter after 60 closes %d times, gives alpha %#x and %d commits", closes, p.Value().A, len(*committed))
	}
}

// A number typed with more places than the field writes is held to them as it is committed, so the value is the
// one the field shows.
func TestANumberFieldCommitsTheValueItShows(t *testing.T) {
	n := NewNumberField(0, 100)
	var heard float64
	n.OnCommit = func(v float64, _ *gunim.UI) gunim.Intent { heard = v; return nil }
	w, run := stage(t, &frame{child: Column(n), size: geom.Sz(200, 60)})
	u := stageUI(t, w, run)
	u.Focus(n)
	n.SetText("", u)
	w.Input(input.TextInput{Text: "50.5"})
	run(1)
	key(w, run, input.KeyEnter, 0)
	if n.Value() != 51 || heard != 51 || n.Text() != "51" {
		t.Fatalf("50.5 committed gives %v, heard %v, written %q; want 51", n.Value(), heard, n.Text())
	}
}

// A "#" typed or pasted into the hex field goes, since the field writes its own.
func TestThePickersHexFieldDropsATypedHash(t *testing.T) {
	p, w, run, _, _ := pickerStage(t, color.NRGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff})
	u := stageUI(t, w, run)
	u.Focus(p.hex)
	p.hex.SetText("", u)
	w.Input(input.TextInput{Text: "#5B8CFF"})
	run(1)
	if p.hex.Text() != "5B8CFF" || p.Value() != (color.NRGBA{R: 0x5b, G: 0x8c, B: 0xff, A: 0xff}) {
		t.Fatalf("pasting #5B8CFF leaves %q and picks %v", p.hex.Text(), p.Value())
	}
}

// The swatch takes the keyboard and a screen reader's press only while it shows the old colour. Bringing the old
// colour back by the keyboard moves the keyboard on to the hex field.
func TestThePickersSwatchIsAStopOnlyWhileItShowsTheOldColour(t *testing.T) {
	p, w, run, _, _ := pickerStage(t, color.NRGBA{R: 0xff, A: 0xff})
	u := stageUI(t, w, run)
	if p.swatch.Focusable() {
		t.Fatal("an unchanged swatch takes the keyboard")
	}
	if a := p.swatch.Access(); a.Role == access.RoleButton || len(a.Actions) > 0 || a.Name != "Colour #FF0000" {
		t.Fatalf("an unchanged swatch says %+v", a)
	}
	if p.swatch.AccessAct(access.Request{Action: access.ActionPress}, u) {
		t.Fatal("an unchanged swatch takes a screen reader's press")
	}
	u.Focus(p.hueBar)
	key(w, run, input.KeyTab, 0)
	key(w, run, input.KeyTab, 0)
	if u.Focused() != gunim.Node(p.hex) {
		t.Fatalf("Tab past the strips lands on %T, want the hex field", u.Focused())
	}
	u.Focus(p.plane)
	key(w, run, input.KeyLeft, input.ModShift)
	if !p.swatch.Focusable() || p.swatch.Access().Name != "Back to #FF0000" {
		t.Fatalf("a changed swatch takes the keyboard %v, and says %q", p.swatch.Focusable(), p.swatch.Access().Name)
	}
	u.Focus(p.swatch)
	key(w, run, input.KeySpace, 0)
	if p.Value() != p.Original() || u.Focused() != gunim.Node(p.hex) {
		t.Fatalf("Space on the swatch gives %v and leaves the keyboard on %T", p.Value(), u.Focused())
	}
}

// A screen reader hears the colour in upper case: the picker, its hex field with the "#", and a colour button.
func TestAScreenReaderHearsTheHexInUpperCase(t *testing.T) {
	c := color.NRGBA{R: 0x5b, G: 0x8c, B: 0xff, A: 0x80}
	p := NewColorPicker(c)
	if got := p.Access().Value; got != "#5B8CFF80" {
		t.Errorf("the picker says %q", got)
	}
	if got := p.hex.Access().Value; got != "#5B8CFF" {
		t.Errorf("the hex field says %q", got)
	}
	if got := NewColorButton(c).Access().Value; got != "#5B8CFF80" {
		t.Errorf("the button says %q", got)
	}
	f := NewTextField()
	f.Prefix = "$"
	if got := f.Access().Value; got != "" {
		t.Errorf("an empty field with a prefix says %q", got)
	}
}

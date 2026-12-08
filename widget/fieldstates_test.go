package widget

import (
	"image/color"
	"math"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// fieldBox returns the one op that draws a field's box: the rounded rectangle with an edge inside it.
func fieldBox(t *testing.T, ops []paint.Op) *paint.RRectOp {
	t.Helper()
	var found *paint.RRectOp
	for _, op := range rrects(ops) {
		if op.Inset[0].Spread > 0 {
			if found != nil {
				t.Fatalf("two field boxes: %v and %v", found.Rect, op.Rect)
			}
			found = op
		}
	}
	if found == nil {
		t.Fatal("no field box drawn")
	}
	return found
}

// apart is how far a and b are apart, as the largest step of a channel, alpha too, each colour taken over its
// alpha, so a clear colour is as near a faint one as it looks.
func apart(a, b color.NRGBA) int {
	pre := func(c color.NRGBA) color.NRGBA {
		m := func(v uint8) uint8 { return uint8(int(v) * int(c.A) / 0xff) }
		return color.NRGBA{R: m(c.R), G: m(c.G), B: m(c.B), A: c.A}
	}
	a, b = pre(a), pre(b)
	d := 0
	for _, c := range [][2]uint8{{a.R, b.R}, {a.G, b.G}, {a.B, b.B}, {a.A, b.A}} {
		d = max(d, abs(int(c[0])-int(c[1])))
	}
	return d
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// The focus ring takes its ink, width and gap from the theme, its ink following Accent where the theme leaves it, and
// the ring round a group takes its own, rounded by FocusGroupRadius where the view gives no radius.
func TestTheFocusRingsTakeTheirTokens(t *testing.T) {
	ink := color.NRGBA{R: 0xff, G: 0x80, A: 0xff}
	accent := color.NRGBA{R: 0x10, G: 0x90, B: 0x40, A: 0xff}
	r := geom.Rc(10, 10, 100, 30)
	ring := func(th *theme.Live, group bool, radius float32) *paint.RRectOp {
		t.Helper()
		var p paint.Painter
		if group {
			GroupRing(&p, r, radius, 1, th)
		} else {
			FocusRing(&p, r, radius, 1, th)
		}
		ops := rrects(p.Ops())
		if len(ops) != 1 {
			t.Fatalf("the ring drew %d shapes, want one stroke", len(ops))
		}
		return ops[0]
	}

	got := ring(theme.NewLive(theme.Make("t", theme.Set(Accent, accent))), false, 4)
	if got.Stroke.Color != accent || got.Stroke.Width != 2 || got.Rect != r.Inset(geom.Uniform(-3)) || got.Radius != 7 {
		t.Errorf("the default ring is %v wide in %v round %v, radius %v; want 2 wide in the accent, 2 out from %v",
			got.Stroke.Width, got.Stroke.Color, got.Rect, got.Radius, r)
	}
	th := theme.NewLive(theme.Make("t", theme.Set(Accent, accent), theme.Set(FocusInk, ink),
		theme.Set(FocusWidth, 3), theme.Set(FocusGap, 1)))
	got = ring(th, false, 4)
	if got.Stroke.Color != ink || got.Stroke.Width != 3 || got.Rect != r.Inset(geom.Uniform(-2.5)) || got.Radius != 6.5 {
		t.Errorf("the ring is %v wide in %v round %v, radius %v; want FocusInk, FocusWidth and FocusGap",
			got.Stroke.Width, got.Stroke.Color, got.Rect, got.Radius)
	}

	got = ring(theme.NewLive(theme.Make("t", theme.Set(FocusInk, ink))), true, 0)
	if want := (color.NRGBA{R: 0xff, G: 0x80, A: 0x66}); got.Stroke.Color != want || got.Stroke.Width != 1 ||
		got.Rect != r.Inset(geom.Uniform(0.5)) || got.Radius != 0 {
		t.Errorf("the default group ring is %v wide in %v round %v, radius %v; want FocusInk at 40%%, just inside",
			got.Stroke.Width, got.Stroke.Color, got.Rect, got.Radius)
	}
	th = theme.NewLive(theme.Make("t", theme.Set(FocusGroupInk, ink), theme.Set(FocusGroupWidth, 2),
		theme.Set(FocusGroupGap, 1), theme.Set(FocusGroupRadius, 10)))
	got = ring(th, true, 0)
	if got.Stroke.Color != ink || got.Stroke.Width != 2 || got.Rect != r.Inset(geom.Uniform(2)) || got.Radius != 8 {
		t.Errorf("the group ring is %v wide in %v round %v, radius %v; want its own tokens", got.Stroke.Width,
			got.Stroke.Color, got.Rect, got.Radius)
	}
	if got = ring(th, true, 6); got.Radius != 4 {
		t.Errorf("a group ring given radius 6 is rounded %v, want the view's own radius, 2 in", got.Radius)
	}
}

// A link's ring stands FocusPad out from its words, on top of the gap every ring keeps.
func TestALinksRingStandsOutFromItsWords(t *testing.T) {
	l := NewLink("More")
	l.ring.Jump(1)
	box := geom.Sz(60, 18)
	th := theme.NewLive(theme.Make("t", theme.Set(FocusPad, 3)))
	for _, op := range rrects(paintedIn(l, box, th)) {
		if op.Stroke.Width == 2 {
			if want := (geom.Rect{Max: box.Point()}).Inset(geom.Uniform(-3 - 3)); op.Rect != want {
				t.Fatalf("the ring runs round %v, want %v", op.Rect, want)
			}
			return
		}
	}
	t.Fatal("no ring drawn")
}

// A field's states glide on every frame, from awkward states: the pointer comes over it as it takes the keyboard, a
// problem comes mid-glide, the pointer leaves, and the problem goes. The box stays one op, on whole device pixels on
// every frame the field keeps its size, and within a device pixel of them while the words grow it in and out; its
// colours glide without a jump, the field's height glides without one, and each state lands on its tokens. At zooms
// 1 and 1.5, for a text field, a number field with steppers and a text area.
func TestAFieldsStatesGlideOnEveryFrame(t *testing.T) {
	type subject struct {
		node    gunim.Node
		problem func(string)
		words   func() float32
	}
	subjects := func() []subject {
		f := NewTextField()
		f.SetText("anna@", nil)
		n := NewNumberField(0, 100)
		n.Suffix, n.Steppers = " ms", true
		n.SetValue(48, nil)
		a := NewTextArea()
		a.Rows = 3
		a.SetText("Anna joins from the relay.", nil)
		return []subject{
			{f, func(s string) { f.Problem = s }, func() float32 { return f.trouble.room }},
			{n, func(s string) { n.Problem = s }, func() float32 { return n.trouble.room }},
			{a, func(s string) { a.Problem = s }, func() float32 { return a.trouble.room }},
		}
	}
	for _, zoom := range []float32{1, 1.5} {
		for _, sub := range subjects() {
			glide(t, zoom, sub.node, sub.problem, sub.words)
		}
	}
}

// glide runs TestAFieldsStatesGlideOnEveryFrame on f at zoom, problem setting its Problem and words giving the room
// the words take.
func glide(t *testing.T, zoom float32, f gunim.Node, problem func(string), words func() float32) {
	t.Helper()
	w, run := stage(t, &frame{child: offAt(Column(f)), size: geom.Sz(300, 200)})
	w.Offscreen().SetZoom(zoom)
	run(3)
	u := stageUI(t, w, run)
	scale := w.Offscreen().Scale()
	th := u.Theme()
	rest := fieldBox(t, w.Offscreen().Ops()).Rect.Size().H
	var was *paint.RRectOp
	var wasAt geom.Point
	wasH := rest
	for frame := range 120 {
		switch frame {
		case 0:
			w.Input(input.PointerMove{Pos: geom.Pt(60, 20)})
		case 2:
			// The keyboard comes while the edge still lights for the pointer.
			click(w, 60, 20)
		case 6:
			// A problem comes while the focus still glides.
			problem("Enter a whole address.")
			u.Invalidate()
		case 40:
			w.Input(input.PointerMove{Pos: geom.Pt(290, 190)})
		case 44:
			problem("")
			u.Invalidate()
		}
		run(1)
		box := fieldBox(t, w.Offscreen().Ops())
		r, _ := u.Bounds(f)
		d := devRect(box, scale)
		whole := wholePx(d.Min.X) && wholePx(d.Min.Y) && wholePx(d.Max.X) && wholePx(d.Max.Y)
		if r.Size().H == wasH && !whole {
			t.Fatalf("%T, zoom %v, frame %d: the box covers %v, want whole device pixels", f, zoom, frame, d)
		}
		if frame > 0 && (math.Abs(float64(d.Min.X-wasAt.X)) >= 1 || math.Abs(float64(d.Min.Y-wasAt.Y)) >= 1) {
			t.Fatalf("%T, zoom %v, frame %d: the box jumps from %v to %v", f, zoom, frame, wasAt, d.Min)
		}
		wasAt = d.Min
		if h := box.Rect.Size().H; math.Abs(float64((h-rest)*scale)) >= 1 {
			t.Fatalf("%T, zoom %v, frame %d: the box is %v tall, want %v", f, zoom, frame, h, rest)
		}
		if was != nil {
			if step := apart(was.Inset[0].Color, box.Inset[0].Color); step > 0x60 {
				t.Fatalf("%T, zoom %v, frame %d: the edge jumps from %v to %v", f, zoom, frame, was.Inset[0].Color,
					box.Inset[0].Color)
			}
			if step := apart(was.Shadow.Color, box.Shadow.Color); step > 0x30 {
				t.Fatalf("%T, zoom %v, frame %d: the halo jumps from %v to %v", f, zoom, frame, was.Shadow.Color,
					box.Shadow.Color)
			}
		}
		was = box
		if h := r.Size().H; abs(int((h-wasH)*10)) > 60 {
			t.Fatalf("%T, zoom %v, frame %d: the field's height jumps from %v to %v", f, zoom, frame, wasH, h)
		}
		wasH = r.Size().H
		switch frame {
		case 39:
			if box.Inset[0].Color != FieldError.Get(th) || box.Shadow.Color != fieldColor(FieldErrorHalo, th, errorHalo) {
				t.Errorf("%T, zoom %v: with a problem and the keyboard, the edge is %v and the halo %v, want %v and %v",
					f, zoom, box.Inset[0].Color, box.Shadow.Color, FieldError.Get(th), fieldColor(FieldErrorHalo, th, errorHalo))
			}
			if h, room := r.Size().H, words(); room < 10 || h < rest+room-1 || h > rest+room+1 {
				t.Errorf("%T, zoom %v: with a problem the field is %v tall, want %v and the words' %v", f, zoom, h,
					rest, room)
			}
		case 119:
			if box.Inset[0].Color != Accent.Get(th) || box.Shadow.Color != fieldColor(FieldFocusHalo, th, focusHalo) {
				t.Errorf("%T, zoom %v: focused, the edge is %v and the halo %v, want %v and %v", f, zoom,
					box.Inset[0].Color, box.Shadow.Color, Accent.Get(th), fieldColor(FieldFocusHalo, th, focusHalo))
			}
			if h := r.Size().H; h != rest {
				t.Errorf("%T, zoom %v: with the problem gone the field is %v tall, want %v", f, zoom, h, rest)
			}
		}
	}
}

// The pointer over a field lights its edge with FieldBorderHover, and the edge fades back as it leaves. A text area
// does the same.
func TestTheEdgeLightsUnderThePointer(t *testing.T) {
	for _, n := range []gunim.Node{NewTextField(), NewTextArea()} {
		w, run := stage(t, &frame{child: Column(n), size: geom.Sz(300, 200)})
		th := stageUI(t, w, run).Theme()
		w.Input(input.PointerMove{Pos: geom.Pt(40, 10)})
		run(60)
		if got := fieldBox(t, w.Offscreen().Ops()).Inset[0].Color; got != fieldColor(FieldBorderHover, th, hoverEdge) {
			t.Errorf("%T: under the pointer the edge is %v, want %v", n, got, fieldColor(FieldBorderHover, th, hoverEdge))
		}
		w.Input(input.PointerMove{Pos: geom.Pt(290, 190)})
		run(60)
		if got := fieldBox(t, w.Offscreen().Ops()).Inset[0].Color; got != FieldBorder.Get(th) {
			t.Errorf("%T: with the pointer gone the edge is %v, want %v", n, got, FieldBorder.Get(th))
		}
	}
}

// A field's problem shows at once when set before the first layout: a red edge, an alert at its end and the words
// under it, which a screen reader reads as the description. Held to its own height, the field keeps the edge and
// leaves the words out.
func TestAProblemShowsUnderTheField(t *testing.T) {
	f := NewTextField()
	f.Problem = "Enter a whole address."
	w, run := stage(t, &frame{child: Column(f), size: geom.Sz(300, 200)})
	u := stageUI(t, w, run)
	th := u.Theme()
	r, _ := u.Bounds(f)
	words := FieldErrorGap.Get(th) + f.trouble.run(th).Height()
	if h := r.Size().H; abs(int(h-FieldHeight.Get(th)-words+0.5)) > 0 {
		t.Fatalf("the field is %v tall on its first frame, want %v and the words' %v", h, FieldHeight.Get(th), words)
	}
	ops := w.Offscreen().Ops()
	if got := fieldBox(t, ops).Inset[0].Color; got != FieldError.Get(th) {
		t.Errorf("the edge is %v, want %v", got, FieldError.Get(th))
	}
	said := false
	for _, op := range ops {
		if tx, ok := op.(*paint.TextOp); ok && tx.Color == FieldErrorInk.Get(th) &&
			len(tx.Glyphs) >= len("Enter a whole address.")-3 {
			said = true
		}
	}
	if !said {
		t.Error("the words of the problem are not drawn")
	}
	if len(masksIn(ops)) == 0 {
		t.Error("no alert drawn")
	}
	if d := f.Access().Description; d != f.Problem {
		t.Errorf("a screen reader hears %q, want the problem", d)
	}

	held := NewTextField()
	held.Problem = "Enter a whole address."
	w, run = stage(t, &frame{child: held, size: geom.Sz(300, 36)})
	run(2)
	for _, op := range w.Offscreen().Ops() {
		if tx, ok := op.(*paint.TextOp); ok && tx.Color == FieldErrorInk.Get(th) {
			t.Fatal("a field held to its own height draws the words of its problem past its box")
		}
	}
	if got := fieldBox(t, w.Offscreen().Ops()).Rect.Size().H; got != 36 {
		t.Errorf("a field held to 36 tall draws its box %v tall", got)
	}
}

// A disabled field keeps its box whole in FieldDisabledFill and FieldDisabledEdge, outside the faint that fades its
// text.
func TestADisabledFieldKeepsItsBoxWhole(t *testing.T) {
	var th *theme.Live
	for _, n := range []interface {
		gunim.Node
		ctl() *Control
	}{fieldCtl{NewTextField()}, areaCtl{NewTextArea()}} {
		c := n.ctl()
		c.Disabled = true
		c.dim.Jump(1)
		ops := painted(n, geom.Sz(200, 60))
		box := fieldBox(t, ops)
		if box.Fill.Solid != fieldColor(FieldDisabledFill, th, disabledFill) || box.Inset[0].Color != fieldColor(FieldDisabledEdge, th, quietEdge) {
			t.Errorf("%T: disabled, the box is %v edged %v, want %v and %v", n, box.Fill.Solid, box.Inset[0].Color,
				fieldColor(FieldDisabledFill, th, disabledFill), fieldColor(FieldDisabledEdge, th, quietEdge))
		}
		for _, op := range ops {
			if _, ok := op.(*paint.LayerOp); ok {
				t.Errorf("%T: the box is drawn inside the faint layer", n)
				break
			}
			if op == paint.Op(box) {
				break
			}
		}
	}
}

type fieldCtl struct{ *TextField }

func (f fieldCtl) ctl() *Control { return &f.Control }

type areaCtl struct{ *TextArea }

func (a areaCtl) ctl() *Control { return &a.Control }

// A field's placeholder and an area's are shaped once and kept, not shaped on every paint.
func TestPlaceholdersAreShapedOnce(t *testing.T) {
	f := NewTextField()
	f.Placeholder = "Display name"
	a := NewTextArea()
	a.Placeholder = "Write a note"
	kept := func() (*paint.Glyph, *paint.Glyph) {
		fg, ag := f.phRun.run.Glyphs, []paint.Glyph(nil)
		if len(a.phLaid) == 1 && len(a.phLaid[0].p.Lines) > 0 {
			ag = a.phLaid[0].p.Lines[0].Run.Glyphs
		}
		if len(fg) == 0 || len(ag) == 0 {
			t.Fatal("a placeholder is not kept")
		}
		return &fg[0], &ag[0]
	}
	for _, n := range []gunim.Node{f, a} {
		stage(t, &frame{child: Column(n), size: geom.Sz(300, 200)})
	}
	f1, a1 := kept()
	painted(f, geom.Sz(300, 36))
	painted(a, geom.Sz(300, 120))
	if f2, a2 := kept(); f2 != f1 || a2 != a1 {
		t.Errorf("painted again, the field kept its placeholder: %v, the area: %v", f2 == f1, a2 == a1)
	}
}

// A number's unit stands apart from what is typed: the text holds the number alone, the caret keeps to it, the unit
// shows in the placeholder's ink, and a screen reader hears both.
func TestANumbersUnitStandsApart(t *testing.T) {
	n := NewNumberField(0, 100)
	n.Suffix = " ms"
	n.SetValue(48, nil)
	if got := n.Text(); got != "48" {
		t.Fatalf("the text is %q, want the number alone", got)
	}
	n.SetText("250 ms", nil)
	if got := n.Text(); got != "250" {
		t.Fatalf("SetText(\"250 ms\") leaves %q, want the unit left off", got)
	}
	n.SetValue(48, nil)
	w, run := stage(t, &frame{child: Column(n), size: geom.Sz(160, 100)})
	click(w, 40, 18)
	run(2)
	w.Input(input.KeyPress{Key: input.KeyEnd})
	run(30)
	if n.caret != 2 {
		t.Errorf("End puts the caret at %d, want 2, after the number", n.caret)
	}
	unit := false
	for _, op := range w.Offscreen().Ops() {
		if tx, ok := op.(*paint.TextOp); ok && tx.Color == Placeholder.Default() && len(tx.Glyphs) >= 2 {
			unit = true
		}
	}
	if !unit {
		t.Error("no unit drawn in the placeholder's ink")
	}
	if v := n.Access().Value; v != "48 ms" {
		t.Errorf("a screen reader hears %q, want \"48 ms\"", v)
	}
}

// A click on a stepper steps the value, up on the upper and down on the lower. A press dragged off one steps
// nothing, and a disabled field's steppers do nothing. The pointer lights the stepper it is over.
func TestStepperClicksStepTheValue(t *testing.T) {
	n := NewNumberField(0, 100)
	n.Steppers = true
	n.SetValue(48, nil)
	w, run := stage(t, &frame{child: Column(n), size: geom.Sz(160, 100)})
	run(2)
	up, down := geom.Pt(150, 6), geom.Pt(150, 30)
	click(w, up.X, up.Y)
	run(2)
	if n.Value() != 49 {
		t.Fatalf("a click on the upper stepper leaves %v, want 49", n.Value())
	}
	click(w, down.X, down.Y)
	click(w, down.X, down.Y)
	run(2)
	if n.Value() != 47 {
		t.Fatalf("two clicks on the lower stepper leave %v, want 47", n.Value())
	}
	w.Input(input.PointerMove{Pos: up})
	run(60)
	if h := n.stepper.hot[0].Value(); h < 0.99 || n.stepper.hot[1].Value() > 0.01 {
		t.Errorf("over the upper stepper, the steppers are lit %v and %v", h, n.stepper.hot[1].Value())
	}
	w.Input(input.PointerDown{Pos: up, Button: input.ButtonPrimary, Clicks: 1})
	w.Input(input.PointerMove{Pos: geom.Pt(40, 18)})
	w.Input(input.PointerUp{Pos: geom.Pt(40, 18), Button: input.ButtonPrimary})
	run(2)
	if n.Value() != 47 {
		t.Errorf("a press dragged off the stepper leaves %v, want 47", n.Value())
	}
	n.Disabled = true
	run(2)
	click(w, up.X, up.Y)
	run(2)
	if n.Value() != 47 {
		t.Errorf("a disabled field's stepper stepped to %v", n.Value())
	}
}

// Pressed to drag, a number field turns its edge the accent colour over a faint tint, which stays fainter than
// focus's fill and halo.
func TestAPressedNumberLightsItsEdge(t *testing.T) {
	n := NewNumberField(0, 100)
	w, run := stage(t, &frame{child: Column(n), size: geom.Sz(160, 100)})
	th := stageUI(t, w, run).Theme()
	w.Input(input.PointerDown{Pos: geom.Pt(60, 18), Button: input.ButtonPrimary, Clicks: 1})
	run(60)
	box := fieldBox(t, w.Offscreen().Ops())
	if box.Inset[0].Color != Accent.Get(th) {
		t.Errorf("pressed, the edge is %v, want the accent", box.Inset[0].Color)
	}
	tint := FieldPressed.Get(th)
	a := float32(tint.A) / 0xff
	tint.A = 0xff
	if want := anim.Mix(anim.ColorCodec, FieldFill.Get(th), tint, a); box.Fill.Solid != want {
		t.Errorf("pressed, the fill is %v, want %v", box.Fill.Solid, want)
	}
	if a > 0.1 {
		t.Errorf("the pressed tint is %v strong, want a faint one", a)
	}
}

// An area's lines stand LineHeight apart, or FieldLine's where it has none.
func TestAnAreasLinesStandLineHeightApart(t *testing.T) {
	a := NewTextArea()
	a.SetText("one\ntwo", nil)
	a.LineHeight = 18
	_, run := stage(t, &frame{child: Column(a), size: geom.Sz(300, 200)})
	run(1)
	if lh := a.para.LineHeight; lh != 18 {
		t.Errorf("the lines stand %v apart, want 18", lh)
	}
	b := NewTextArea()
	b.SetText("one\ntwo", nil)
	w, run := stage(t, &frame{child: Column(b), size: geom.Sz(300, 200)})
	do(t, w, func(u *gunim.UI) { u.UseTheme(Dark().With(theme.Set(FieldLine, 21))) })
	run(60)
	if lh := b.para.LineHeight; lh != 21 {
		t.Errorf("with FieldLine 21 the lines stand %v apart", lh)
	}
}

// The caret's width and the selection's corners come from the theme.
func TestTheCaretAndSelectionTakeTheirTokens(t *testing.T) {
	th := theme.NewLive(theme.Make("t", theme.Set(FieldCaretWidth, 2.5), theme.Set(FieldSelectionRadius, 1.5)))
	f := NewTextField()
	f.SetText("Anna Berg", nil)
	_, run := stage(t, &frame{child: Column(f), size: geom.Sz(300, 200)})
	f.Select(5, 9)
	f.focus.Jump(1)
	run(30)
	f.focus.Jump(1)
	caret, sel := false, false
	for _, op := range rrects(paintedIn(f, geom.Sz(300, 36), th)) {
		if op.Rect.Size().W == 2.5 {
			caret = true
		}
		if op.Fill.Solid.A > 0 && op.Fill.Solid.A < 0xff && op.Radius == 1.5 {
			sel = true
		}
	}
	if !caret || !sel {
		t.Errorf("caret %v wide: %v; selection rounded 1.5: %v", 2.5, caret, sel)
	}
}

// An app's theme that sets only a field's fill, edge and accent, dark on light, gets a hover edge, a halo, a disabled
// look and a stepper line made from those, not the dark theme's.
func TestAFieldsLookFollowsTheAppsTheme(t *testing.T) {
	fill := color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	border := color.NRGBA{R: 0xc4, G: 0xc8, B: 0xd0, A: 0xff}
	accent := color.NRGBA{R: 0x1f, G: 0x6f, B: 0x3a, A: 0xff}
	th := theme.NewLive(theme.Make("app", theme.Set(FieldFill, fill), theme.Set(FieldBorder, border),
		theme.Set(Accent, accent)))
	box := func(l fieldLook) *paint.RRectOp {
		var p paint.Painter
		paintFieldBox(&p, th, geom.Rc(0, 0, 200, 36), l)
		return fieldBox(t, p.Ops())
	}
	near := func(what string, got, want color.NRGBA, by int) {
		t.Helper()
		if d := apart(got, want); d > by {
			t.Errorf("%s is %v, %d from %v, want within %d", what, got, d, want, by)
		}
	}
	hover := box(fieldLook{hover: 1}).Inset[0].Color
	near("the hover edge", hover, border, 0x20)
	if hover == border {
		t.Errorf("the hover edge is the edge at rest, %v", hover)
	}
	halo := box(fieldLook{focus: 1}).Shadow.Color
	if c := alpha(halo, 0xff); c != accent || halo.A < 0x30 || halo.A > 0x60 {
		t.Errorf("the focus halo is %v, want the accent %v, faint", halo, accent)
	}
	off := box(fieldLook{dim: 1})
	near("the disabled fill", off.Fill.Solid, fill, 0x10)
	near("the disabled edge", off.Inset[0].Color, anim.Mix(anim.ColorCodec, border, fill, 0.5), 0x18)

	n := NewNumberField(0, 100)
	n.Steppers = true
	n.SetValue(48, nil)
	n.Layout(gunim.Loose(geom.Sz(160, 36)), gunim.Frame{Scale: 1, Theme: th}, gunim.Children{})
	lines := 0
	for _, op := range rrects(paintedIn(n, n.size, th)) {
		if op.Rect.Size().W <= 1 || op.Rect.Size().H <= 1 {
			lines++
			near("the stepper line", op.Fill.Solid, anim.Mix(anim.ColorCodec, border, fill, 0.5), 0x18)
		}
	}
	if lines != 2 {
		t.Errorf("the steppers draw %d lines, want 2", lines)
	}
}

// Clicks quick enough to count as a double, triple or fourth click each step the value, as a button counts each.
func TestQuickStepperClicksEachStep(t *testing.T) {
	n := NewNumberField(0, 100)
	n.Steppers = true
	n.SetValue(48, nil)
	w, run := stage(t, &frame{child: Column(n), size: geom.Sz(160, 100)})
	run(2)
	up := geom.Pt(150, 6)
	for clicks := 1; clicks <= 4; clicks++ {
		w.Input(input.PointerDown{Pos: up, Button: input.ButtonPrimary, Clicks: clicks})
		w.Input(input.PointerUp{Pos: up, Button: input.ButtonPrimary})
		run(1)
		if want := float64(48 + clicks); n.Value() != want {
			t.Fatalf("click %d on the upper stepper leaves %v, want %v", clicks, n.Value(), want)
		}
	}
}

// A problem that comes or goes moves a field's text aside for its alert over a few frames, not in one: a number
// field, aligned to its end, and a field centred.
func TestTextMakesRoomForTheAlertOnEveryFrame(t *testing.T) {
	n := NewNumberField(0, 100)
	n.SetValue(48, nil)
	f := NewTextField()
	f.Align = text.AlignCenter
	f.SetText("anna", nil)
	for _, sub := range []struct {
		node    gunim.Node
		problem func(string)
		share   float32
	}{
		{n, func(s string) { n.Problem = s }, 1},
		{f, func(s string) { f.Problem = s }, 0.5},
	} {
		w, run := stage(t, &frame{child: Column(sub.node), size: geom.Sz(300, 200)})
		u := stageUI(t, w, run)
		ink := Ink.Get(u.Theme())
		x := func() float32 {
			for _, op := range w.Offscreen().Ops() {
				if tx, ok := op.(*paint.TextOp); ok && tx.Color == ink && len(tx.Glyphs) > 0 {
					return tx.Transform.C + tx.Glyphs[0].At.X
				}
			}
			t.Fatalf("%T: no text drawn", sub.node)
			return 0
		}
		run(2)
		rest := x()
		move := func(to string, want float32) {
			sub.problem(to)
			u.Invalidate()
			was, most := x(), float32(0)
			for range 60 {
				run(1)
				now := x()
				most = max(most, float32(math.Abs(float64(now-was))))
				was = now
			}
			if most >= 8 {
				t.Errorf("%T: the text steps %v px in a frame as the problem %q comes", sub.node, most, to)
			}
			if math.Abs(float64(was-want)) > 0.5 {
				t.Errorf("%T: the text lands at %v, want %v", sub.node, was, want)
			}
		}
		room := (IconSize.Get(u.Theme()) + IconGap.Get(u.Theme())) * sub.share
		move("Out of range.", rest-room)
		move("", rest)
	}
}

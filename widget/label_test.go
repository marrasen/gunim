package widget

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
)

// labelPair places two labels 300 wide, one at the top and one 100 below.
type labelPair struct{ a, b *Label }

func (p *labelPair) Children() []gunim.Node { return []gunim.Node{p.a, p.b} }

func (p *labelPair) Layout(c gunim.Constraints, _ gunim.Frame, kids gunim.Children) geom.Size {
	for i := range 2 {
		kid := kids.At(i)
		kid.Layout(gunim.Constraints{Max: geom.Sz(300, 100)})
		kid.Place(geom.Pt(0, float32(i)*100))
	}
	return c.Max
}

func (p *labelPair) Paint(pt *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	kids.At(0).Paint(pt)
	kids.At(1).Paint(pt)
}

// runeAt returns where, in the label's space, the caret before rune i
// sits, halfway down its line.
func runeAt(l *Label, i int) geom.Point {
	_, at := l.laid.p.Caret(i)
	return at.Add(geom.Pt(l.sel.x, l.laid.p.LineHeight/2))
}

func dragSelect(w *gunim.Window, run func(int), from, to geom.Point) {
	w.Input(input.PointerDown{Pos: from, Clicks: 1})
	w.Input(input.PointerMove{Pos: geom.Pt((from.X+to.X)/2, (from.Y+to.Y)/2)})
	w.Input(input.PointerMove{Pos: to})
	w.Input(input.PointerUp{Pos: to})
	run(1)
}

func TestASelectableLabelSelectsAcrossLinesAndCopies(t *testing.T) {
	l := NewLabel("alpha beta gamma delta epsilon zeta")
	l.Selectable = true
	w, run := stage(t, &frame{child: l, size: geom.Sz(120, 200)})
	if len(l.laid.p.Lines) < 2 {
		t.Fatalf("the text took %d lines, want it wrapped", len(l.laid.p.Lines))
	}
	w.Input(input.PointerMove{Pos: runeAt(l, 3)})
	run(1)
	if c := w.Offscreen().Cursor(); c != input.CursorText {
		t.Fatalf("cursor %v over a selectable label, want the I-beam", c)
	}
	end := l.laid.p.Lines[1].Run.Start + 2
	dragSelect(w, run, runeAt(l, 2), runeAt(l, end))
	want := string([]rune(l.Text)[2:end])
	if got := l.SelectedText(); got != want {
		t.Fatalf("selected %q, want %q", got, want)
	}
	// Ctrl with Shift is another shortcut, which the label leaves.
	w.Input(input.KeyPress{Key: input.KeyC, Mods: input.ModControl | input.ModShift})
	w.Input(input.KeyPress{Key: input.KeyA, Mods: input.ModControl | input.ModShift})
	run(1)
	if c, _ := w.Offscreen().Clipboard(); c != "" {
		t.Fatalf("Ctrl+Shift+C copied %q, want nothing", c)
	}
	if got := l.SelectedText(); got != want {
		t.Fatalf("after Ctrl+Shift+A %q is selected, want %q kept", got, want)
	}
	w.Input(input.KeyPress{Key: input.KeyC, Mods: input.ModControl})
	run(1)
	if c, _ := w.Offscreen().Clipboard(); c != want {
		t.Fatalf("clipboard %q, want %q", c, want)
	}
}

func TestADoubleClickSelectsAWordAndATripleClickAll(t *testing.T) {
	l := NewLabel("error in frame parser")
	l.Selectable = true
	w, run := stage(t, &frame{child: l, size: geom.Sz(300, 100)})
	at := runeAt(l, 10)
	w.Input(input.PointerDown{Pos: at, Clicks: 1})
	w.Input(input.PointerUp{Pos: at})
	w.Input(input.PointerDown{Pos: at, Clicks: 2})
	w.Input(input.PointerUp{Pos: at})
	run(1)
	if got := l.SelectedText(); got != "frame" {
		t.Fatalf("a double click selected %q, want frame", got)
	}
	w.Input(input.PointerDown{Pos: at, Clicks: 3})
	w.Input(input.PointerUp{Pos: at})
	run(1)
	if got := l.SelectedText(); got != l.Text {
		t.Fatalf("a triple click selected %q, want all of it", got)
	}
}

func TestAClickElsewhereClearsTheSelection(t *testing.T) {
	a, b := NewLabel("first label"), NewLabel("second label")
	a.Selectable, b.Selectable = true, true
	w, run := stage(t, &frame{child: &labelPair{a, b}, size: geom.Sz(300, 400)})
	dragSelect(w, run, runeAt(a, 0), runeAt(a, 5))
	if got := a.SelectedText(); got != "first" {
		t.Fatalf("selected %q, want first", got)
	}
	w.Input(input.PointerDown{Pos: runeAt(b, 2).Add(geom.Pt(0, 100)), Clicks: 1})
	w.Input(input.PointerUp{Pos: runeAt(b, 2).Add(geom.Pt(0, 100))})
	run(1)
	if s, e := a.Selection(); s != e {
		t.Fatalf("a press in another label left %d..%d selected", s, e)
	}
	dragSelect(w, run, runeAt(b, 0).Add(geom.Pt(0, 100)), runeAt(b, 6).Add(geom.Pt(0, 100)))
	if got := b.SelectedText(); got != "second" {
		t.Fatalf("selected %q, want second", got)
	}
	w.Input(input.PointerDown{Pos: geom.Pt(150, 300), Clicks: 1})
	w.Input(input.PointerUp{Pos: geom.Pt(150, 300)})
	run(1)
	if s, e := b.Selection(); s != e {
		t.Fatalf("a press outside the labels left %d..%d selected", s, e)
	}
}

func TestALabelThatIsNotSelectableIgnoresDrags(t *testing.T) {
	l := NewLabel("plain text")
	w, run := stage(t, &frame{child: l, size: geom.Sz(300, 100)})
	if err := w.Offscreen().SetClipboard("before"); err != nil {
		t.Fatal(err)
	}
	w.Input(input.PointerMove{Pos: runeAt(l, 1)})
	dragSelect(w, run, runeAt(l, 0), runeAt(l, 5))
	w.Input(input.KeyPress{Key: input.KeyA, Mods: input.ModControl})
	w.Input(input.KeyPress{Key: input.KeyC, Mods: input.ModControl})
	run(1)
	if s, e := l.Selection(); s != e {
		t.Fatalf("a drag selected %d..%d", s, e)
	}
	if c, _ := w.Offscreen().Clipboard(); c != "before" {
		t.Fatalf("clipboard %q, want it untouched", c)
	}
	if c := w.Offscreen().Cursor(); c != input.CursorArrow {
		t.Fatalf("cursor %v, want the arrow", c)
	}
}

// A NoWrap label keeps a long line whole, and scrolls sideways to show
// the rest of it.
func TestANoWrapLabelKeepsItsLinesAndScrollsAcross(t *testing.T) {
	long := "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIGx0bG9uZ2tleWxvbmdrZXlsb25na2V5bG9uZ2tleQ me@desk"
	wrapped, whole := NewLabel(long), NewLabel(long)
	whole.NoWrap = true
	f := gunim.Frame{Scale: 1}
	a := wrapped.Layout(gunim.Constraints{Max: geom.Sz(150, 400)}, f, gunim.Children{})
	b := whole.Layout(gunim.Constraints{Max: geom.Sz(150, 400)}, f, gunim.Children{})
	if b.H >= a.H {
		t.Fatalf("unwrapped, the label is %v high, and %v wrapped", b.H, a.H)
	}
	w, run := stage(t, &frame{child: whole, size: geom.Sz(150, 100)})
	run(1)
	if whole.over <= 0 {
		t.Fatal("the long line left nothing to scroll to")
	}
	// Cut at its end, it fades out there, and not at its start.
	if fd := noWrapFade(w.Offscreen().Ops()); fd.Left != 0 || fd.Right != TextFade.Default() {
		t.Fatalf("cut at its end, the label fades %+v", fd)
	}
	w.Input(input.Scroll{Pos: geom.Pt(20, 5), Delta: geom.Pt(0, -40), Mods: input.ModShift})
	run(1)
	if whole.across <= 0 {
		t.Fatal("Shift and the wheel did not scroll the label sideways")
	}
	if fd := noWrapFade(w.Offscreen().Ops()); fd.Left != min(whole.across, TextFade.Default()) {
		t.Fatalf("scrolled %v across, the label fades %+v", whole.across, fd)
	}
	// From the keyboard too, with the label focused.
	whole.Selectable = true
	w.Input(input.PointerDown{Pos: geom.Pt(20, 5), Button: input.ButtonPrimary, Clicks: 1})
	w.Input(input.PointerUp{Pos: geom.Pt(20, 5), Button: input.ButtonPrimary})
	w.Input(input.KeyPress{Key: input.KeyEnd})
	run(1)
	if whole.across != whole.over {
		t.Fatalf("End scrolled to %v, want the end at %v", whole.across, whole.over)
	}
	w.Input(input.KeyPress{Key: input.KeyHome})
	run(1)
	if whole.across != 0 {
		t.Fatalf("Home scrolled to %v", whole.across)
	}
}

// textAlphas are how strong the texts in ops are drawn, from 0 to 1: one
// for each strength, however many runs it is drawn in.
func textAlphas(ops []paint.Op) []float32 {
	var out []float32
	for _, op := range ops {
		if tx, ok := op.(*paint.TextOp); ok {
			if a := float32(tx.Color.A) / 255; !slices.Contains(out, a) {
				out = append(out, a)
			}
		}
	}
	return out
}

// A label with Fades fades its new text in as the old fades out, its
// size gliding from one to the other and its colour fading, on every
// frame, and rests; one without shows a new text at once.
func TestLabelFades(t *testing.T) {
	l := NewLabel("Nobody is in")
	l.Fades = true
	plain := NewLabel("Nobody is in")
	after := newSpot(20, 10)
	w, run := stage(t, &frame{child: Column(Row(l, after), plain), size: geom.Sz(600, 200)})
	u := stageUI(t, w, run)
	th := u.Theme()
	box := func(n gunim.Node) geom.Rect { r, _ := u.Bounds(n); return r }
	from := box(l).Size()
	l.Text, l.Color = "Anna and Kim are in, through the relay", SideFaint
	plain.Text = l.Text
	u.Invalidate()
	run(1)
	if got, want := box(plain).Size().W, box(l).Size().W; got <= want+10 {
		t.Fatalf("the label without Fades is %v wide on the frame after, want its new width at once, past %v", got, want)
	}
	if a := textAlphas(paintedIn(plain, box(plain).Size(), th)); len(a) != 1 || a[0] < 0.99 {
		t.Fatalf("the label without Fades paints %v, want its new text whole", a)
	}
	to := box(plain).Size()
	was, two := box(l).Size().W, false
	for i := range 90 {
		run(1)
		s := box(l).Size()
		if s.W < was-0.5 || s.W-was > 0.3*(to.W-from.W) {
			t.Fatalf("frame %d: the label %v wide, from %v", i, s.W, was)
		}
		// Within half a pixel, as one may stand still on whole pixels and the other glide.
		if d := after.at.X - (box(l).Max.X + Gap.Get(th)); abs32(d) > 0.5 {
			t.Fatalf("frame %d: what stands after the label is %v from its end", i, d)
		}
		was = s.W
		a := textAlphas(paintedIn(l, s, th))
		switch {
		case len(a) > 2:
			t.Fatalf("frame %d: %d texts drawn, want two at most", i, len(a))
		case len(a) == 2:
			two = true
		}
		if c := l.swap.drawn; i == 2 && (c == Ink.Get(th) || c == SideFaint.Get(th)) {
			t.Fatalf("frame 2: drawn in %v, want on its way between the colours", c)
		}
	}
	if !two {
		t.Fatal("the old text never faded out under the new")
	}
	if abs32(was-to.W) > 0.01 {
		t.Fatalf("the label rests %v wide, want %v", was, to.W)
	}
	if a := textAlphas(paintedIn(l, box(l).Size(), th)); len(a) != 1 || a[0] < 0.99 {
		t.Fatalf("at rest the label paints %v, want its new text whole", a)
	}
	run(30)
	if !w.Still() {
		t.Fatal("still asking for frames at rest")
	}
}

// A NoWrap label cut short and scrolled sideways keeps its scroll and
// its soft edges while a new text fades in over the old: on every frame
// of the fade each text starts where the scroll puts it, and fades out
// where it is cut, as it does at rest.
func TestACutLabelKeepsItsEdgesAndScrollWhileItFades(t *testing.T) {
	l := NewLabel("Synced · SHA256:mSpdUgWJFCZfN7RyHDwUnfZY1Sv2zgT3YPtyhmjZgjk")
	l.NoWrap, l.Fades = true, true
	w, run := stage(t, &frame{child: l, size: geom.Sz(150, 100)})
	u := stageUI(t, w, run)
	th := u.Theme()
	run(1)
	w.Input(input.Scroll{Pos: geom.Pt(20, 5), Delta: geom.Pt(0, -40), Mods: input.ModShift})
	run(1)
	across := l.across
	if across <= 0 {
		t.Fatal("Shift and the wheel did not scroll the label sideways")
	}
	fade := TextFade.Get(th)
	want := geom.Insets{Left: min(across, fade), Right: fade}
	// look checks one frame's paint: every text in a layer that clips and
	// fades as the scroll says, and starting where it puts it. It
	// returns how many texts it found.
	look := func(when string) int {
		r, _ := u.Bounds(l)
		var layers []*paint.LayerOp
		texts := 0
		for _, op := range paintedIn(l, r.Size(), th) {
			switch op := op.(type) {
			case *paint.LayerOp:
				layers = append(layers, op)
			case *paint.LayerEndOp:
				layers = layers[:len(layers)-1]
			case *paint.TextOp:
				texts++
				if len(layers) == 0 {
					t.Fatalf("%s: a text is drawn in no layer", when)
				}
				in := layers[len(layers)-1].Opts
				if !in.Clip || in.Fade != want {
					t.Fatalf("%s: a text is drawn in a layer that clips %v and fades %+v, want it to clip and fade %+v",
						when, in.Clip, in.Fade, want)
				}
				if x := op.Transform.Apply(op.Glyphs[0].At).X; abs32(x+across) > 0.5 {
					t.Fatalf("%s: a text starts at %v, want %v, as scrolled", when, x, -across)
				}
			}
		}
		return texts
	}
	look("at rest")
	l.Text = "Waiting · SHA256:cW+WhP8D9Jeb5mxnguxKUplx6qjS+L3l7dRf/xE1RWc"
	u.Invalidate()
	two := false
	for i := range 60 {
		run(1)
		if look(fmt.Sprintf("frame %d", i)) == 2 {
			two = true
		}
	}
	if !two {
		t.Fatal("the old text never faded out under the new")
	}
	if !w.Still() {
		t.Fatal("still asking for frames 60 frames on")
	}
	look("rested again")
	if l.across != across {
		t.Fatalf("the fade left the label scrolled %v across, from %v", l.across, across)
	}
}

// noWrapFade is the fade of the first layer in ops that clips.
func noWrapFade(ops []paint.Op) geom.Insets {
	for _, op := range ops {
		if l, ok := op.(*paint.LayerOp); ok && l.Opts.Clip {
			return l.Opts.Fade
		}
	}
	return geom.Insets{}
}

// A flashed label lights its text from behind in its own colour, inside
// its box, and the light fades out steadily on every frame until the
// label looks as it did and rests.
func TestAFlashedLabelLightsAndFadesBack(t *testing.T) {
	l := NewLabel("Couldn't add the key")
	l.Color = FieldErrorInk
	w, run := stage(t, &frame{child: l, size: geom.Sz(300, 40)})
	// The light is measured where the text left the window bare, so
	// the text's own edges, drawn over it, don't count.
	before := gunimtest.Pixels(t, w)
	bg := before.RGBAAt(299, 39)
	// lit is how much colour the light shows, and spread over how many
	// pixels: the renderer may round a faint light a step either way on
	// each, which is not the light growing.
	spread := 0
	lit := func() int {
		img := gunimtest.Pixels(t, w)
		n, on := 0, 0
		for y := range 40 {
			for x := range 300 {
				if before.RGBAAt(x, y) != bg {
					continue
				}
				c := img.RGBAAt(x, y)
				d := absDiff(c.R, bg.R) + absDiff(c.G, bg.G) + absDiff(c.B, bg.B)
				n += d
				if d > 0 {
					on++
				}
			}
		}
		spread = max(spread, on)
		return n
	}
	still := lit()
	l.Flash(nil)
	run(1)
	last := lit()
	if last <= still {
		t.Fatalf("flashed, the label shows %d of colour, as much as before (%d)", last, still)
	}
	for i := range 60 {
		run(1)
		now := lit()
		if now > last+spread {
			t.Fatalf("frame %d: the light grew from %d to %d", i, last, now)
		}
		last = now
	}
	if last != still {
		t.Fatalf("a second on, the label shows %d of colour, before the flash %d", last, still)
	}
	if l.Step(time.Second / 60) {
		t.Fatal("the flash done, the label still moves")
	}
	// Paint stays inside the box: the window outside the label's box is
	// untouched at the flash's height.
	l.Flash(nil)
	run(2)
	img := gunimtest.Pixels(t, w)
	if c, bg := img.RGBAAt(305, 10), img.RGBAAt(500, 10); c != bg {
		t.Fatalf("flashing, the label drew %v past its box, the window is %v", c, bg)
	}
}

func absDiff(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

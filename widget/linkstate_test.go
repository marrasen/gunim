package widget

import (
	"image/color"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// colorGap is how far apart two colours are, channel by channel.
func colorGap(a, b color.NRGBA) int {
	d := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return d(a.R, b.R) + d(a.G, b.G) + d(a.B, b.B) + d(a.A, b.A)
}

// linkLook is what a link paints: its text's colour, and its underline's alpha, 0 with none.
func linkLook(t *testing.T, ops []paint.Op) (ink color.NRGBA, under uint8) {
	t.Helper()
	found := false
	for _, op := range ops {
		switch op := op.(type) {
		case *paint.TextOp:
			ink, found = op.Color, true
		case *paint.LayerOp:
			if !op.Opts.Clip && op.Opts.Opacity < 1 {
				t.Fatalf("the link paints in a layer at opacity %v", op.Opts.Opacity)
			}
		}
	}
	if !found {
		t.Fatal("the link painted no text")
	}
	for _, r := range rrects(ops) {
		if r.Stroke.Width == 0 && r.Rect.Size().H == LinkUnderlineWidth.Default() {
			under = r.Fill.Solid.A
		}
	}
	return ink, under
}

// A link lights toward its hover ink as the pointer comes, its underline fading in, darkens toward its press ink
// as it is pressed with the underline kept, and goes back as it is let go: on every frame each moves one way,
// starting from a hover cut short.
func TestALinkLightsAndPressesFrameByFrame(t *testing.T) {
	l := NewLink("Show 12 more")
	w, run := stage(t, &frame{child: topRow(l), size: geom.Sz(400, 40)})
	look := func() (color.NRGBA, uint8) { return linkLook(t, painted(l, l.box)) }
	if ink, under := look(); ink != LinkInk.Default() || under != 0 {
		t.Fatalf("at rest the link is %v with an underline of %d, want %v and none", ink, under, LinkInk.Default())
	}
	at := geom.Pt(10, l.box.H/2)
	w.Input(input.PointerMove{Pos: at, Time: time.Now()})
	// Two frames into the hover, the pointer presses.
	gap, lastUnder := colorGap(LinkInk.Default(), LinkColor(nil, false, 1, 0)), uint8(0)
	for range 2 {
		run(1)
		ink, under := look()
		g := colorGap(ink, LinkColor(nil, false, 1, 0))
		if g > gap || under < lastUnder {
			t.Fatalf("under the pointer the link went to %v and an underline of %d, back from %d and %d", ink, under, gap, lastUnder)
		}
		gap, lastUnder = g, under
	}
	if gap == 0 || lastUnder == 0 {
		t.Fatalf("two frames in, the hover is done (%d) or unshown (%d): the test wants it part way", gap, lastUnder)
	}
	w.Input(input.PointerDown{Pos: at, Button: input.ButtonPrimary, Clicks: 1, Time: time.Now()})
	gap = 1 << 20
	for f := range 40 {
		run(1)
		ink, under := look()
		g := colorGap(ink, LinkColor(nil, false, 0, 1))
		if g > gap+2 {
			t.Fatalf("frame %d of the press, the link went from %d to %d off its press ink", f+1, gap, g)
		}
		if under == 0 {
			t.Fatalf("frame %d of the press, the underline is gone", f+1)
		}
		gap = g
	}
	if ink, _ := look(); colorGap(ink, LinkColor(nil, false, 0, 1)) > 3 {
		t.Fatalf("held down, the link is %v, want %v", ink, LinkColor(nil, false, 0, 1))
	}
	w.Input(input.PointerUp{Pos: at, Button: input.ButtonPrimary, Time: time.Now()})
	gap = 1 << 20
	for f := range 60 {
		run(1)
		ink, under := look()
		g := colorGap(ink, LinkColor(nil, false, 1, 0))
		if g > gap+2 || under == 0 {
			t.Fatalf("frame %d after the release, the link went from %d to %d off its hover ink, underline %d", f+1, gap, g, under)
		}
		gap = g
	}
	if gap > 3 {
		t.Fatalf("let go under the pointer, the link is %d off its hover ink", gap)
	}
}

// A disabled link glides its ink to the disabled ink, frame by frame, with no faint layer, and back as it is
// enabled.
func TestADisabledLinkGlidesToItsDisabledInk(t *testing.T) {
	l := NewLink("Show 12 more")
	ms := []member{{"link", l, &l.Control}}
	_, run, disable := familyStage(t, ms)
	look := func() color.NRGBA { ink, _ := linkLook(t, painted(l, l.box)); return ink }
	for _, on := range []bool{true, false} {
		to := map[bool]color.NRGBA{true: linkDisabledInk(nil), false: LinkInk.Default()}[on]
		disable(on)
		gap := 1 << 20
		for f := range 40 {
			run(1)
			g := colorGap(look(), to)
			if g > gap+2 {
				t.Fatalf("frame %d after Disabled=%v, the link went from %d to %d off %v", f+1, on, gap, g, to)
			}
			if f == 1 && g == 0 {
				t.Fatalf("two frames after Disabled=%v, the link is there already: it jumped", on)
			}
			gap = g
		}
		if gap > 3 {
			t.Fatalf("settled with Disabled=%v, the link is %d off %v", on, gap, to)
		}
	}
}

// A link's icon goes after its words with IconAfter, as an external link's mark is read.
func TestALinksIconGoesAfterItsWords(t *testing.T) {
	l := NewLink("Open in browser")
	l.Icon, l.IconAfter = icon.ExternalLink, true
	_, _ = stage(t, &frame{child: topRow(l), size: geom.Sz(400, 40)})
	ops := painted(l, l.box)
	ms := masksIn(ops)
	if len(ms) != 1 {
		t.Fatalf("the link drew %d masks, want its icon", len(ms))
	}
	run := l.line(gunim.Frame{Scale: 1}).Lines[0].Run
	if x, want := ms[0].Rect.Min.X, run.Advance+IconGap.Default(); x != want {
		t.Fatalf("the icon starts at %v, want %v, after the words", x, want)
	}
	for _, op := range ops {
		if tx, ok := op.(*paint.TextOp); ok && tx.Transform.Apply(tx.Glyphs[0].At).X > 1 {
			t.Fatalf("the words start at %v, want them first", tx.Transform.Apply(tx.Glyphs[0].At).X)
		}
	}
	if w := l.box.W; w != run.Advance+IconGap.Default()+TextSize.Default() {
		t.Fatalf("the link is %v wide, want room for its words, the gap and the icon", w)
	}
}

// Inline code in rich text sits on one chip: a rounded rectangle with an edge inside it, as wide as the code and
// its padding, reaching the padding's top and bottom past the code's letters. The padding takes room beside the
// code and none above or below.
func TestRichTextCodeSitsOnAChip(t *testing.T) {
	spans := []RichSpan{{Text: "Run "}, {Text: "kakel share --relay", Code: true}, {Text: " to open a share."}}
	r := NewRichText(spans...)
	f := gunim.Frame{Scale: 1}
	para := r.paragraph(f, 400)
	var code text.Piece
	for _, pc := range para.Lines[0].Pieces {
		if pc.Span == 1 {
			code = pc
		}
	}
	pad := InlineCodePadding.Default()
	if code.Lead != pad.Left || code.Trail != pad.Right {
		t.Fatalf("the code has padding %v and %v, want %v and %v", code.Lead, code.Trail, pad.Left, pad.Right)
	}
	var chips []*paint.RRectOp
	for _, rr := range rrects(painted(r, para.Size)) {
		if rr.Inset[0].Spread > 0 {
			chips = append(chips, rr)
		}
	}
	if len(chips) != 1 {
		t.Fatalf("the code drew %d chips, want one", len(chips))
	}
	want := geom.Rc(code.At.X-pad.Left, code.At.Y-pad.Top, code.Run.Advance+pad.Left+pad.Right,
		code.Run.Height()+pad.Top+pad.Bottom)
	if c := chips[0]; c.Rect != want || c.Radius != InlineCodeRadius.Default() || c.Inset[0].Color != InlineCodeEdge.Default() {
		t.Fatalf("the chip is %v rounded %v in %v, want %v rounded %v in %v", c.Rect, c.Radius, c.Inset[0].Color, want,
			InlineCodeRadius.Default(), InlineCodeEdge.Default())
	}

	plain := append([]RichSpan(nil), spans...)
	plain[1] = RichSpan{Text: plain[1].Text, Face: MonoFont, Size: theme.Fixed(code.Run.Size)}
	if h := NewRichText(plain...).paragraph(f, 1000).Size.H; para.Size.H != h {
		t.Fatalf("on its chip the code's line is %v tall, and %v without it", para.Size.H, h)
	}
}

// Rich text lays its spans out again when its line height, line scale, alignment or scale change, at the same
// width with the same spans.
func TestRichTextLaysOutAgainForItsStyle(t *testing.T) {
	r := NewRichText(RichSpan{Text: "Anyone with the code gets in until you make a new one."})
	f := gunim.Frame{Scale: 1}
	before := r.paragraph(f, 200)
	if len(before.Lines) < 2 {
		t.Fatalf("the text took %d lines, the test wants two or more", len(before.Lines))
	}
	h, x := before.Size.H, before.Lines[1].Pieces[0].At.X
	r.LineScale = 2
	if got := r.paragraph(f, 200).Size.H; got <= h {
		t.Errorf("with LineScale 2 the text is %v tall, from %v", got, h)
	}
	r.LineScale, r.LineHeight = 0, 40
	if got := r.paragraph(f, 200).Lines[0].Height; got != 40 {
		t.Errorf("with LineHeight 40 a line is %v tall", got)
	}
	r.LineHeight, r.Align = 0, text.AlignEnd
	if got := r.paragraph(f, 200).Lines[1].Pieces[0].At.X; got == x {
		t.Errorf("aligned to its end the second line still starts at %v", got)
	}
	r.Align = text.AlignStart
	h2 := r.paragraph(gunim.Frame{Scale: 1.5}, 200).Lines[0].Height
	if h2*1.5 != float32(int(h2*1.5)) {
		t.Errorf("at a scale of 1.5 a line steps %v, %v device pixels", h2, h2*1.5)
	}
}

// Rich text builds its spans each frame into lists it keeps: a frame with nothing changed allocates nothing.
func TestRichTextAllocatesNothingPerFrame(t *testing.T) {
	r := NewRichText(RichSpan{Text: "Run "}, RichSpan{Text: "make", Code: true},
		RichSpan{Text: " now", OnClick: Sends(openedLink{"x"}), Icon: icon.ExternalLink, IconAfter: true})
	f := gunim.Frame{Scale: 1}
	r.paragraph(f, 300)
	if n := testing.AllocsPerRun(50, func() { r.paragraph(f, 300) }); n != 0 {
		t.Fatalf("a frame lays the spans out with %v allocations, want none", n)
	}
}

// A link in rich text lights as the pointer comes over it and fades as it leaves for another link, which lights
// in its turn: on every frame each moves one way, from a hover cut short. A press darkens it with the underline
// shown, and lets go.
func TestRichTextLinksLightAndPressFrameByFrame(t *testing.T) {
	r := NewRichText(RichSpan{Text: "Read "}, RichSpan{Text: "the manual", OnClick: Sends(openedLink{"a"})},
		RichSpan{Text: " or "}, RichSpan{Text: "the guide", OnClick: Sends(openedLink{"b"})})
	w, run := stage(t, &frame{child: r, size: geom.Sz(400, 100)})
	a, b := linkIn(r, 1), linkIn(r, 3)
	w.Input(input.PointerMove{Pos: a, Time: time.Now()})
	run(2)
	litA, _ := r.lightOf(1)
	if litA <= 0 || litA >= 1 {
		t.Fatalf("two frames in, the first link is lit %v, want part way", litA)
	}
	w.Input(input.PointerMove{Pos: b, Time: time.Now()})
	litB := float32(0)
	for f := range 40 {
		run(1)
		na, _ := r.lightOf(1)
		nb, _ := r.lightOf(3)
		if na > litA+1e-4 || nb < litB-1e-4 {
			t.Fatalf("frame %d after moving on, the first link went %v to %v and the second %v to %v", f+1, litA, na, litB, nb)
		}
		if f == 0 && litA-na > 0.5 {
			t.Fatalf("the first link jumped from %v to %v as the pointer left", litA, na)
		}
		litA, litB = na, nb
	}
	if litA > 0.01 || litB < 0.99 {
		t.Fatalf("settled, the links are lit %v and %v, want 0 and 1", litA, litB)
	}
	w.Input(input.PointerDown{Pos: b, Button: input.ButtonPrimary, Clicks: 1, Time: time.Now()})
	last := float32(0)
	for f := range 30 {
		run(1)
		_, p := r.lightOf(3)
		if p < last-0.02 {
			t.Fatalf("frame %d of the press, it went back from %v to %v", f+1, last, p)
		}
		last = p
	}
	if last < 0.99 {
		t.Fatalf("held down, the link is pressed %v", last)
	}
	w.Input(input.PointerUp{Pos: b, Button: input.ButtonPrimary, Time: time.Now()})
	for f := range 60 {
		run(1)
		_, p := r.lightOf(3)
		if p > last+0.02 {
			t.Fatalf("frame %d after the release, it went from %v to %v", f+1, last, p)
		}
		last = p
	}
	if last > 0.01 {
		t.Fatalf("let go, the link is still pressed %v", last)
	}
	if got := sent(w); len(got) != 1 || got[0] != (openedLink{"b"}) {
		t.Fatalf("the click sent %v", got)
	}
}

// A selection over three lines is rounded at its two ends and square where it runs on: the first line's box is
// clipped at its right, past which its rounded end reaches, the middle one square, and the last clipped at its
// left.
func TestASelectionIsSquareWhereItRunsOn(t *testing.T) {
	var p paint.Painter
	s := NewSelectionShape(&p, nil, Selection.Default())
	lines := []geom.Rect{geom.Rc(40, 0, 100, 16), geom.Rc(0, 18, 200, 16), geom.Rc(0, 36, 60, 16)}
	for _, l := range lines {
		s.Line(l)
	}
	s.Done()
	radius := SelectionRadius.Default()
	var clips []geom.Rect
	for _, op := range p.Ops() {
		if l, ok := op.(*paint.LayerOp); ok && l.Opts.Clip {
			clips = append(clips, l.Opts.Bounds)
		}
	}
	rs := rrects(p.Ops())
	if len(rs) != 3 || len(clips) != 2 {
		t.Fatalf("the selection drew %d boxes and %d clips, want 3 and 2", len(rs), len(clips))
	}
	if rs[0].Radius != radius || rs[0].Rect.Max.X != lines[0].Max.X+radius || clips[0] != lines[0] {
		t.Errorf("the first line is %v rounded %v clipped to %v", rs[0].Rect, rs[0].Radius, clips[0])
	}
	if rs[1].Radius != 0 || rs[1].Rect != lines[1] {
		t.Errorf("the middle line is %v rounded %v", rs[1].Rect, rs[1].Radius)
	}
	if rs[2].Radius != radius || rs[2].Rect.Min.X != lines[2].Min.X-radius || clips[1] != lines[2] {
		t.Errorf("the last line is %v rounded %v clipped to %v", rs[2].Rect, rs[2].Radius, clips[1])
	}

	var one paint.Painter
	s = NewSelectionShape(&one, nil, Selection.Default())
	s.Line(lines[0])
	s.Done()
	if rs := rrects(one.Ops()); len(rs) != 1 || rs[0].Radius != radius || rs[0].Rect != lines[0] || len(one.Ops()) != 1 {
		t.Errorf("a selection on one line drew %d ops", len(one.Ops()))
	}
}

// A label's selection carried past a line that wraps ends with the line's letters, where it once took in a stub
// standing for a line break.
func TestALabelsSelectionEndsWithAWrappedLine(t *testing.T) {
	face := Font.Default()
	para := face.Layout("Anyone with the code gets in until you make a new one.", text.Style{Size: 13}, 150)
	if len(para.Lines) < 2 {
		t.Fatal("the test wants the text wrapped")
	}
	var boxes []geom.Rect
	paraSpans(para, 0, para.Lines[1].Run.End, func(r geom.Rect) { boxes = append(boxes, r) })
	l := para.Lines[0]
	if got, want := boxes[0].Max.X, l.At.X+l.Run.CaretX(l.Run.End); got != want {
		t.Fatalf("past the wrapped line the selection reaches %v, want %v", got, want)
	}
}

// Enter or Space presses a link as a click does: its ink darkens toward the press ink over the first frames, with
// the underline shown, and then lets go back to rest. A key held down follows the link once.
func TestAKeyPressesALinkFrameByFrame(t *testing.T) {
	l := NewLink("Show 12 more")
	l.OnClick = Sends(followed{})
	w, run := stage(t, &frame{child: topRow(l), size: geom.Sz(400, 40)})
	tab(w, run, 0)
	run(30)
	look := func() (color.NRGBA, uint8) { return linkLook(t, painted(l, l.box)) }
	press := LinkColor(nil, false, 0, 1)
	w.Input(input.KeyPress{Key: input.KeyEnter})
	w.Input(input.KeyPress{Key: input.KeyEnter, Repeat: true})
	gap, deepest, darkening := colorGap(LinkInk.Default(), press), 1<<20, true
	for f := range 60 {
		run(1)
		ink, under := look()
		g := colorGap(ink, press)
		switch {
		case darkening && g <= gap:
			if under == 0 {
				t.Fatalf("frame %d of the key's press, the link shows no underline", f+1)
			}
		case darkening:
			darkening = false
		case g < gap-2:
			t.Fatalf("frame %d after the key let go, the link went back toward its press ink, %d to %d", f+1, gap, g)
		}
		deepest = min(deepest, g)
		gap = g
	}
	if full := colorGap(LinkInk.Default(), press); deepest > full/2 {
		t.Fatalf("the key pressed the link at most to %d of %d off its press ink: it barely showed", deepest, full)
	}
	if ink, under := look(); ink != LinkInk.Default() || under != 0 {
		t.Fatalf("after the key's press the link rests at %v with an underline of %d", ink, under)
	}
	if got := sent(w); len(got) != 1 {
		t.Fatalf("Enter, held, sent %v, want the link's intent once", got)
	}
}

package widget

import (
	"image/color"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// faceOf returns the face index op's glyphs were shaped with.
func faceOf(op *paint.TextOp) uint32 {
	if len(op.Glyphs) == 0 {
		return 0
	}
	return op.Glyphs[0].Face
}

// shownIn reports whether ops hold the words s, whole, shaped in tok's default face at size, drawn strongly: past
// half their colour's strength, as a fade between two faces shows the one it ends on.
func shownIn(ops []paint.Op, tok theme.Token[*text.Face], s string, size float32) bool {
	want := tok.Default().Shape(s, size)
	for _, op := range textOps(ops) {
		if len(op.Glyphs) == len(want.Glyphs) && len(op.Glyphs) > 0 && op.Glyphs[0].ID == want.Glyphs[0].ID &&
			faceOf(op) == want.Glyphs[0].Face && op.Color.A > 0x80 {
			return true
		}
	}
	return false
}

// The chosen tab's title is set in the selected face and the others in the
// plain one. Each title keeps the room of the wider face, so as the choice
// moves no title moves, on any frame.
func TestTheChosenTabTitleTakesTheSelectedFace(t *testing.T) {
	tabs := NewTabBar("Access", "People", "Activity")
	w, run := stage(t, &frame{child: tabs, size: geom.Sz(500, 60)})
	run(2)
	size := TextSize.Default()
	ops := w.Offscreen().Ops()
	if !shownIn(ops, TabSelectedFont, "Access", size) || !shownIn(ops, Font, "People", size) {
		t.Fatal("want Access in the selected face and People in the plain one")
	}
	if shownIn(ops, TabSelectedFont, "People", size) {
		t.Fatal("People, not chosen, is drawn in the selected face")
	}
	spans := append([][2]float32(nil), tabs.spans...)
	click(w, (spans[1][0]+spans[1][1])/2, tabs.head/2)
	for frame := range 60 {
		run(1)
		for i := range spans {
			if tabs.spans[i] != spans[i] {
				t.Fatalf("frame %d: tab %d moved from %v to %v as the choice moved", frame, i, spans[i], tabs.spans[i])
			}
		}
	}
	ops = w.Offscreen().Ops()
	if !shownIn(ops, TabSelectedFont, "People", size) || !shownIn(ops, Font, "Access", size) {
		t.Fatal("after the move, want People in the selected face and Access in the plain one")
	}
}

// A tab's padding takes its left and right apart: tabs sit Right and Left
// apart, the first title starts at the inset, and the line spans the icon,
// title and count inside the padding. The rule runs the whole width unless
// RuleInset keeps it in, in the tab.rule colour.
func TestTabsTakePaddingPerSideAndARuleOfTheirOwn(t *testing.T) {
	rule := color.NRGBA{R: 1, G: 2, B: 3, A: 0xff}
	tabs := NewTabBar("One", "Two")
	tabs.Inset = theme.Fixed[float32](28)
	scope := NewThemed(tabs, theme.Make("tabs",
		theme.Set(TabPadding, geom.Insets{Left: 4, Right: 18}), theme.Set(TabRule, rule)))
	w, run := stage(t, &frame{child: scope, size: geom.Sz(400, 60)})
	run(2)
	if tabs.inner[0][0] != 28 || tabs.spans[0][0] != 24 {
		t.Fatalf("the first title starts at %v in a tab from %v, want 28 and 24", tabs.inner[0][0], tabs.spans[0][0])
	}
	if tabs.spans[0][1]-tabs.inner[0][1] != 18 || tabs.inner[1][0]-tabs.spans[1][0] != 4 {
		t.Fatalf("the tabs are %v with insides %v, want 18 after a title and 4 before one", tabs.spans, tabs.inner)
	}
	if l := tabs.line.Value(); l.X != tabs.inner[0][0] || l.Y != tabs.inner[0][1] {
		t.Fatalf("the line runs %v to %v, want the first title's insides %v", l.X, l.Y, tabs.inner[0])
	}
	ruleAt := func() geom.Rect {
		for _, op := range rrects(w.Offscreen().Ops()) {
			if op.Fill.Solid == rule {
				return op.Rect
			}
		}
		t.Fatal("no rule in the tab.rule colour")
		return geom.Rect{}
	}
	if r := ruleAt(); r.Min.X != 0 || r.Max.X != 400 {
		t.Fatalf("the rule runs %v to %v, want the whole width", r.Min.X, r.Max.X)
	}
	tabs.RuleInset = theme.Fixed[float32](10)
	run(1)
	if r := ruleAt(); r.Min.X != 10 || r.Max.X != 390 {
		t.Fatalf("with RuleInset 10 the rule runs %v to %v, want 10 to 390", r.Min.X, r.Max.X)
	}
}

// A count shows in a badge after its title. As a count comes, its badge
// opens and the titles after it glide aside, never jumping, and the line
// under a chosen title after it keeps under it on every frame; as the
// count goes, it closes back.
func TestATabCountOpensAndTheTitlesAfterItGlide(t *testing.T) {
	tabs := NewTabBar("Access", "People", "Activity")
	tabs.SetSelected(2, nil)
	w, run := stage(t, &frame{child: tabs, size: geom.Sz(500, 60)})
	run(2)
	was := tabs.spans[2][0]
	tabs.Counts = []int{0, 12}
	last := was
	moved, most := 0, float32(0)
	for frame := range 90 {
		run(1)
		at := tabs.spans[2][0]
		if at < last-0.01 {
			t.Fatalf("frame %d: the third title went back from %v to %v", frame, last, at)
		}
		if at != last {
			moved++
		}
		most = max(most, at-last)
		last = at
		if l := tabs.line.Value(); l.X != tabs.inner[2][0] || l.Y != tabs.inner[2][1] {
			t.Fatalf("frame %d: the line runs %v to %v, the chosen title %v", frame, l.X, l.Y, tabs.inner[2])
		}
	}
	full, _ := tabs.badge(1, nil)
	room := full + IconGap.Default()
	if last-was != room || moved < 5 || most > room/3 {
		t.Fatalf("the third title moved %v in %d frames, at most %v in one, want %v over several", last-was, moved, most, room)
	}
	counted := false
	for _, op := range textOps(w.Offscreen().Ops()) {
		if op.Color == TabCountInk.Default() && len(op.Glyphs) == 2 {
			counted = true
		}
	}
	if !counted {
		t.Fatal("the count 12 is not drawn in tab.count.ink")
	}
	if d := tabs.bar.Access().Parts[1].Description; d != "12" {
		t.Fatalf("the second tab reads its count as %q", d)
	}
	tabs.Counts = nil
	run(90)
	if tabs.spans[2][0] != was {
		t.Fatalf("with the count gone the third title is at %v, want back at %v", tabs.spans[2][0], was)
	}
}

// A row of titles made with no pages is as tall as the titles, and every
// title can be chosen by a click or a key, which tells the application.
func TestATabBarChoosesWithNoPages(t *testing.T) {
	tabs := NewTabBar("One", "Two", "Three")
	var got []int
	tabs.OnChange = func(i int, _ *gunim.UI) gunim.Intent { got = append(got, i); return nil }
	w, run := stage(t, topRow(tabs))
	run(1)
	if h := tabs.bar.t.head; h != TabHeight.Default() {
		t.Fatalf("the bar's titles are %v tall", h)
	}
	if s := tabs.spans; len(s) != 3 {
		t.Fatalf("the bar has %d titles", len(s))
	}
	click(w, (tabs.spans[1][0]+tabs.spans[1][1])/2, tabs.head/2)
	run(1)
	u := stageUI(t, w, run)
	u.Focus(tabs.bar)
	w.Input(input.KeyPress{Key: input.KeyEnd})
	run(30)
	if tabs.Selected() != 2 || len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Fatalf("chose %d, told %v, want 2 after 1 and 2", tabs.Selected(), got)
	}
	var tall float32
	for _, op := range rrects(w.Offscreen().Ops()) {
		tall = max(tall, op.Transform.Apply(op.Rect.Max).Y)
	}
	if tall > TabHeight.Default() {
		t.Fatalf("the bar drew down to %v, past its titles' %v", tall, TabHeight.Default())
	}
}

// A segmented control's tokens make a quiet desktop segment: a grey pill
// rounded by its own radius, inset from a track of another radius, with a
// ring inside each and a small shadow under the pill, and the chosen
// option in the selected face and ink.
func TestASegmentedControlCanBeAQuietDesktopSegment(t *testing.T) {
	pill, pillEdge, edge := color.NRGBA{R: 0x34, G: 0x39, B: 0x44, A: 0xff}, color.NRGBA{R: 0x45, G: 0x4b, B: 0x58, A: 0xff},
		color.NRGBA{R: 0x26, G: 0x2a, B: 0x33, A: 0xff}
	shadow, ink, on := color.NRGBA{A: 0x66}, color.NRGBA{R: 0xa2, G: 0xa8, B: 0xb5, A: 0xff}, color.NRGBA{R: 0xf2, G: 0xf3, B: 0xf5, A: 0xff}
	s := NewSegmented("Everything", "Pick windows")
	scope := NewThemed(s, theme.Make("quiet",
		theme.Set(SegmentedPill, pill), theme.Set(SegmentedPillRadius, 6), theme.Set(SegmentedTrackRadius, 9),
		theme.Set(SegmentedInset, 3), theme.Set(SegmentedPillEdge, pillEdge), theme.Set(SegmentedEdge, edge),
		theme.Set(SegmentedPillShadow, shadow), theme.Set(SegmentedInk, ink), theme.Set(SegmentedSelectedInk, on),
		theme.Set(SegmentedHeight, 32)))
	w, run := stage(t, topRow(scope))
	run(2)
	var trackOp, pillOp *paint.RRectOp
	for _, op := range rrects(w.Offscreen().Ops()) {
		switch op.Fill.Solid {
		case SegmentedTrack.Default():
			trackOp = op
		case pill:
			pillOp = op
		}
	}
	if trackOp == nil || pillOp == nil {
		t.Fatal("want a track and a grey pill")
	}
	if trackOp.Radius != 9 || trackOp.Inset[0].Color != edge || trackOp.Inset[0].Spread != 1 {
		t.Fatalf("the track is rounded %v with a ring %+v, want 9 and a 1 px ring", trackOp.Radius, trackOp.Inset[0])
	}
	if pillOp.Radius != 6 || pillOp.Inset[0].Color != pillEdge || pillOp.Shadow.Color != shadow {
		t.Fatalf("the pill is rounded %v with a ring %+v and a shadow %+v", pillOp.Radius, pillOp.Inset[0], pillOp.Shadow)
	}
	// At rest the pill's ends land on whole pixels.
	if r := pillOp.Rect; r.Min.Y != 3 || r.Max.Y != 29 || r.Min.X != 3 || abs32(r.Max.X-(s.lefts0()+s.width)) > 0.5 {
		t.Fatalf("the pill is at %v, want 3 in from the track and as wide as the first option, %v from %v", r, s.width, s.lefts0())
	}
	ops := w.Offscreen().Ops()
	size := TextSize.Default()
	if !shownIn(ops, SegmentedSelectedFont, "Everything", size) || !shownIn(ops, Font, "Pick windows", size) {
		t.Fatal("want the chosen option in the selected face and the other in the plain one")
	}
	for _, op := range textOps(ops) {
		if op.Color.A > 0x80 && op.Color != ink && op.Color != on {
			t.Fatalf("an option is drawn in %v, want segmented.ink or segmented.ink.selected", op.Color)
		}
	}
}

// lefts0 is where the first option starts.
func (s *Segmented) lefts0() float32 { x, _ := s.span(0); return x }

// Unset, the pill is the accent and round, and the track round, as before.
func TestASegmentedControlIsAnAccentPillByDefault(t *testing.T) {
	s := NewSegmented("A", "B")
	w, run := stage(t, topRow(s))
	run(2)
	for _, op := range rrects(w.Offscreen().Ops()) {
		if op.Fill.Solid == Accent.Default() {
			if h := op.Rect.Size().H; op.Radius != h/2 || op.Inset[0] != (paint.Shadow{}) || op.Shadow != (paint.Shadow{}) {
				t.Fatalf("the pill is rounded %v at %v tall, with %+v and %+v", op.Radius, h, op.Inset[0], op.Shadow)
			}
			return
		}
	}
	t.Fatal("no accent pill")
}

// switch.inset sets the room round a switch's knob: a 16 px knob 2 px in
// from a 20 px track.
func TestASwitchKnobTakesItsInset(t *testing.T) {
	s := NewSwitch("")
	scope := NewThemed(s, theme.Make("sw", theme.Set(SwitchInset, 2), theme.Set(SwitchHeight, 20), theme.Set(SwitchWidth, 36)))
	w, run := stage(t, topRow(scope))
	run(2)
	for _, op := range rrects(w.Offscreen().Ops()) {
		if op.Fill.Solid == Knob.Default() {
			if r := op.Rect; r.Size() != geom.Sz(16, 16) || r.Min.X != 2 {
				t.Fatalf("the knob is %v, want 16 px across, 2 px in", r)
			}
			return
		}
	}
	t.Fatal("no knob")
}

// With slider.inset 0 the track spans the slider and the knob's middle
// sits at the value's share of the whole width, with a halo round it; a
// click lands the value under the pointer.
func TestASliderTrackCanSpanItsWidth(t *testing.T) {
	s := NewSlider(0, 1)
	s.SetValue(0.34, nil)
	scope := NewThemed(s, theme.Make("full", theme.Set(SliderInset, 0), theme.Set(KnobHalo, 4)))
	w, run := stage(t, &frame{child: scope, size: geom.Sz(400, 28)})
	run(2)
	var track, knob, halo *paint.RRectOp
	for _, op := range rrects(w.Offscreen().Ops()) {
		switch {
		case op.Fill.Solid == SwitchOff.Default():
			track = op
		case op.Fill.Solid == Knob.Default():
			knob = op
		case op.Fill.Solid == fadedBy(Accent.Default(), KnobHaloTint.Default()):
			halo = op
		}
	}
	if track == nil || knob == nil || halo == nil {
		t.Fatal("want a track, a knob and a halo")
	}
	if track.Rect.Min.X != 0 || track.Rect.Max.X != 400 {
		t.Fatalf("the track runs %v to %v, want 0 to 400", track.Rect.Min.X, track.Rect.Max.X)
	}
	if c := knob.Rect.Center().X; c < 135.5 || c > 136.5 {
		t.Fatalf("the knob's middle is at %v, want 136, 34%% of 400", c)
	}
	if halo.Rect.Size().W != knob.Rect.Size().W+8 {
		t.Fatalf("the halo is %v across round a %v knob, want 4 px each side", halo.Rect.Size().W, knob.Rect.Size().W)
	}
	click(w, 300, 14)
	run(30)
	if v := s.Value(); v < 0.749 || v > 0.751 {
		t.Fatalf("a click at 300 of 400 set %v, want 0.75", v)
	}
}

// A slider's ticks mark the track between its ends, and their labels sit
// under its row, each centred on its tick and kept inside the slider, so
// the first starts at the left and the last ends at the right. The slider
// grows by the labels' room.
func TestASliderShowsItsTicks(t *testing.T) {
	s := NewSlider(0, 100)
	plain := NewSlider(0, 100)
	s.Ticks = []SliderTick{{At: 0, Label: "1 min"}, {At: 34, Label: "15 min"}, {At: 67, Label: "1 hour"},
		{At: 100, Label: "1 day"}, {At: 140, Label: "never"}}
	w, run := stage(t, Column(&frame{child: plain, size: geom.Sz(400, 28)}, &frame{child: s, size: geom.Sz(400, 80)}))
	run(2)
	if s.size.H <= plain.size.H || s.size.H-plain.size.H < SliderTickGap.Default() {
		t.Fatalf("with labels the slider is %v tall, without %v", s.size.H, plain.size.H)
	}
	var marks int
	for _, op := range rrects(w.Offscreen().Ops()) {
		if op.Fill.Solid == SliderTickMark.Default() {
			marks++
		}
	}
	if marks != 2 {
		t.Fatalf("drew %d tick marks, want 2: at 34 and 67, none at the ends or past them", marks)
	}
	lefts := map[int]float32{}
	rights := map[int]float32{}
	n := 0
	for _, op := range textOps(w.Offscreen().Ops()) {
		if op.Color != SliderTickInk.Default() {
			continue
		}
		at := op.Transform.Apply(geom.Point{})
		lefts[n], rights[n] = at.X, at.X+s.tickRuns[n].run.Advance
		n++
	}
	if n != 4 {
		t.Fatalf("drew %d labels, want 4", n)
	}
	k := KnobSize.Default() / 2
	mid := k + (400-2*k)*0.34
	if lefts[0] != 0 || rights[3] != 400 {
		t.Fatalf("the labels run from %v to %v, want 0 to 400", lefts[0], rights[3])
	}
	if c := (lefts[1] + rights[1]) / 2; c < mid-0.5 || c > mid+0.5 {
		t.Fatalf("the 15 min label is centred on %v, its tick at %v", c, mid)
	}
}

// A theme that sets only FieldBorder, as kakel's does, colours the rule
// under the tabs with it.
func TestTheTabRuleFollowsFieldBorder(t *testing.T) {
	border := color.NRGBA{R: 9, G: 8, B: 7, A: 0xff}
	tabs := NewTabBar("One", "Two")
	w, run := stage(t, &frame{child: NewThemed(tabs, theme.Make("app", theme.Set(FieldBorder, border))), size: geom.Sz(300, 60)})
	run(2)
	for _, op := range rrects(w.Offscreen().Ops()) {
		if op.Fill.Solid == border && op.Rect.Size().H == 1 {
			return
		}
	}
	t.Fatal("no rule in the theme's FieldBorder")
}

// An app's own medium face carries through to the chosen tab and option,
// and to a checkbox's and a switch's label, where the theme leaves their
// face tokens unset.
func TestAChosenTabAndOptionTakeTheAppsMediumFace(t *testing.T) {
	tabs := NewTabBar("Access", "People")
	seg := NewSegmented("Everything", "Read only")
	check, sw := NewCheckbox("Pinned"), NewSwitch("Sync")
	w, run := stage(t, NewThemed(Column(tabs, seg, check, sw), theme.Make("app", theme.Set(MediumFont, BoldFont.Default()))))
	run(2)
	ops, size := w.Offscreen().Ops(), TextSize.Default()
	if !shownIn(ops, BoldFont, "Access", size) || !shownIn(ops, BoldFont, "Everything", size) {
		t.Fatal("want the chosen tab and option in the app's medium face")
	}
	if !shownIn(ops, BoldFont, "Pinned", size) || !shownIn(ops, BoldFont, "Sync", size) {
		t.Fatal("want the checkbox's and the switch's labels in the app's medium face")
	}
}

// Where the chosen face is the plain one, every frame of a move draws each
// title once, at full strength: no fade between two runs of one face.
func TestOneFaceDrawsOneRunAsTheChoiceMoves(t *testing.T) {
	tabs := NewTabBar("Access", "People", "Activity")
	seg := NewSegmented("Everything", "Pick windows")
	same := theme.Make("plain", theme.Set(TabSelectedFont, Font.Default()), theme.Set(SegmentedSelectedFont, Font.Default()))
	w, run := stage(t, NewThemed(Column(tabs, seg), same))
	run(2)
	u := stageUI(t, w, run)
	tabs.SetSelected(2, u)
	seg.SetSelected(1, u)
	for frame := range 40 {
		run(1)
		texts := textOps(w.Offscreen().Ops())
		if len(texts) != 5 {
			t.Fatalf("frame %d: drew %d runs, want one per title and option, 5", frame, len(texts))
		}
		for _, op := range texts {
			if op.Color.A != 0xff {
				t.Fatalf("frame %d: a run is drawn at alpha %d, want whole", frame, op.Color.A)
			}
		}
	}
}

// As a count's badge opens and closes, no frame records a layer of
// negative width for it.
func TestACountBadgeNeverDrawsInsideOut(t *testing.T) {
	tabs := NewTabBar("Access", "People", "Activity")
	w, run := stage(t, &frame{child: tabs, size: geom.Sz(500, 60)})
	run(2)
	check := func(when string) {
		for frame := range 60 {
			run(1)
			for _, op := range w.Offscreen().Ops() {
				if l, ok := op.(*paint.LayerOp); ok && (l.Opts.Bounds.Size().W < 0 || l.Opts.Bounds.Size().H < 0) {
					t.Fatalf("%s, frame %d: a layer over %v", when, frame, l.Opts.Bounds)
				}
			}
		}
	}
	tabs.Counts = []int{0, 7}
	check("opening")
	tabs.Counts = nil
	check("closing")
}

package widget

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
)

// segKeyed returns options with each label as its key too.
func segKeyed(labels ...string) []SegmentedItem {
	items := SegmentedLabels(labels...)
	for i := range items {
		items[i].Key = Key(items[i].Label)
	}
	return items
}

// segText names a label of an option, as it shows now or fading out.
type segText struct {
	o     *segOption
	label string
}

// segShot is a segmented control as one frame draws it: each option's edges, how strong each label of each option
// is, the pill's edges and the control's width.
type segShot struct {
	edges  map[*segOption][2]float32
	strong map[segText]float32
	pill   [2]float32
	width  float32
}

func shotOf(s *Segmented) segShot {
	sh := segShot{edges: map[*segOption][2]float32{}, strong: map[segText]float32{}, width: s.size.W}
	s.place(s.size.W)
	for k, o := range s.opts {
		sh.edges[o] = [2]float32{s.lefts[k], s.lefts[k+1]}
		note := func(label string, v float32) {
			key := segText{o, label}
			sh.strong[key] = max(sh.strong[key], min(max(v, 0), 1))
		}
		note(o.item.Label, o.swap.Value())
		for _, g := range o.gone {
			note(g.item.Label, g.shown.Value())
		}
	}
	x, w := s.pillBox()
	sh.pill = [2]float32{x, x + w}
	return sh
}

// optNamed returns the option drawn with label, the one still in where two are.
func optNamed(s *Segmented, label string) *segOption {
	var out *segOption
	for _, o := range s.opts {
		if o.item.Label == label && (out == nil || out.index < 0) {
			out = o
		}
	}
	return out
}

// coversOf returns how far the pill covers each option.
func coversOf(s *Segmented) map[*segOption]float32 {
	s.place(s.size.W)
	px, pw := s.pillBox()
	out := map[*segOption]float32{}
	for k, o := range s.opts {
		out[o] = s.cover(k, px, pw)
	}
	return out
}

// instant fails where a change moved anything at once, from was to now with no frame between: an option's edges, a
// label's strength or the pill. A new option starts with no width, and a new label with no strength.
func instant(t *testing.T, was, now segShot) {
	t.Helper()
	for o, e := range now.edges {
		p, ok := was.edges[o]
		switch {
		case !ok && e[1]-e[0] > 1e-3:
			t.Fatalf("%s came in %v wide at once, want from nothing", o.item.Label, e[1]-e[0])
		case ok && (abs32(e[0]-p[0]) > 1e-3 || abs32(e[1]-p[1]) > 1e-3):
			t.Fatalf("the change moved %s from %v to %v at once", o.item.Label, p, e)
		}
	}
	for k, v := range now.strong {
		if _, ok := was.edges[k.o]; !ok {
			// A new option's words come in with its width.
			continue
		}
		if p := was.strong[k]; abs32(v-p) > 1e-3 {
			t.Fatalf("the change took %s's label %q from %v strong to %v at once", k.o.item.Label, k.label, p, v)
		}
	}
	for k, p := range was.strong {
		if _, ok := now.strong[k]; !ok && p > 1e-3 && now.edges[k.o] != ([2]float32{}) {
			t.Fatalf("the change dropped %s's label %q, %v strong, at once", k.o.item.Label, k.label, p)
		}
	}
	if abs32(now.pill[0]-was.pill[0]) > 1e-3 || abs32(now.pill[1]-was.pill[1]) > 1e-3 {
		t.Fatalf("the change moved the pill from %v to %v at once", was.pill, now.pill)
	}
}

// segSteady fails where, in a run of frames, anything moved in one frame more than three times as far as in the frames
// either side, give or take slack: a pop in a glide. It looks at every edge of every option and of the pill, and at
// every label's strength.
func segSteady(t *testing.T, shots []segShot) {
	t.Helper()
	type series struct {
		what  string
		at    []float32
		slack float32
	}
	var all []*series
	byName := map[any]*series{}
	add := func(key any, what string, i int, v, slack float32) {
		sr := byName[key]
		if sr == nil {
			sr = &series{what: what, at: make([]float32, len(shots)), slack: slack}
			for j := range sr.at {
				sr.at[j] = float32(math.NaN())
			}
			byName[key] = sr
			all = append(all, sr)
		}
		sr.at[i] = v
	}
	type edge struct {
		o    *segOption
		side int
	}
	for i, sh := range shots {
		for o, e := range sh.edges {
			add(edge{o, 0}, o.item.Label+"'s left edge", i, e[0], 1)
			add(edge{o, 1}, o.item.Label+"'s right edge", i, e[1], 1)
		}
		for k, v := range sh.strong {
			add(k, fmt.Sprintf("%s's label %q", k.o.item.Label, k.label), i, v, 0.05)
		}
		add("pill0", "the pill's left edge", i, sh.pill[0], 1)
		add("pill1", "the pill's right edge", i, sh.pill[1], 1)
	}
	for _, sr := range all {
		d := make([]float32, len(sr.at))
		for i := 1; i < len(sr.at); i++ {
			d[i] = abs32(sr.at[i] - sr.at[i-1])
			if d[i] != d[i] {
				d[i] = 0
			}
		}
		for i := 1; i < len(d); i++ {
			side := d[i-1]
			if i+1 < len(d) {
				side = max(side, d[i+1])
			}
			if d[i] > 3*side+sr.slack {
				t.Fatalf("frame %d: %s moved %v, against %v and %v in the frames either side", i, sr.what, d[i], d[i-1],
					func() float32 {
						if i+1 < len(d) {
							return d[i+1]
						}
						return 0
					}())
			}
		}
	}
}

// segStage mounts s at the window's top left, at zoom, and returns the window, the frame round s, what runs a frame,
// and the UI.
func segStage(t *testing.T, s *Segmented, zoom float32) (*gunim.Window, *frame, func(int), *gunim.UI) {
	t.Helper()
	fr := &frame{child: topRow(s), size: geom.Sz(600, 40)}
	w, run := stage(t, fr)
	w.Offscreen().SetZoom(zoom)
	u := stageUI(t, w, run)
	run(2)
	return w, fr, run, u
}

// glideThrough runs frames until the control rests, at most two seconds, and check on each. was is the frame before
// the change: the change moves nothing at once, and nothing pops on the way.
func glideThrough(t *testing.T, s *Segmented, run func(int), was segShot, check func(i int, sh segShot)) {
	t.Helper()
	now := shotOf(s)
	instant(t, was, now)
	shots := []segShot{now}
	for i := range 120 {
		run(1)
		now := shotOf(s)
		shots = append(shots, now)
		if check != nil {
			check(i, now)
		}
		if !s.moving() {
			segSteady(t, shots)
			return
		}
	}
	t.Fatal("the control still moves after two seconds")
}

// segFilm is a run of frames of a segmented control, changed along the way, to check for pops once it rests.
type segFilm struct {
	t     *testing.T
	s     *Segmented
	run   func(int)
	shots []segShot
}

func filmOf(t *testing.T, s *Segmented, run func(int)) *segFilm {
	return &segFilm{t: t, s: s, run: run, shots: []segShot{shotOf(s)}}
}

// change runs fn, which changes the control, and checks it moved nothing at once.
func (f *segFilm) change(fn func()) {
	f.t.Helper()
	fn()
	now := shotOf(f.s)
	instant(f.t, f.shots[len(f.shots)-1], now)
	f.shots[len(f.shots)-1] = now
}

// frames runs n frames.
func (f *segFilm) frames(n int) {
	for range n {
		f.run(1)
		f.shots = append(f.shots, shotOf(f.s))
	}
}

// rest runs frames until the control rests, at most two seconds, and checks nothing popped on the way.
func (f *segFilm) rest() {
	f.t.Helper()
	for range 120 {
		f.frames(1)
		if !f.s.moving() {
			segSteady(f.t, f.shots)
			return
		}
	}
	f.t.Fatal("the control still moves after two seconds")
}

// moving reports whether any of the control's springs moves.
func (s *Segmented) moving() bool {
	if s.pill.Active() || s.mend.Active() {
		return true
	}
	for _, o := range s.opts {
		if o.shown.Active() || o.swap.Active() || o.glow.Active() || o.wide.Active() || len(o.gone) > 0 {
			return true
		}
	}
	return false
}

// labels returns the options' labels.
func (s *Segmented) labels() []string {
	out := make([]string, 0, len(s.items))
	for _, it := range s.items {
		out = append(out, it.Label)
	}
	return out
}

// pillOn fails unless the pill covers item i exactly.
func pillOn(t *testing.T, i int, s *Segmented, sh segShot, frame int) {
	t.Helper()
	x, w := s.box(i)
	if abs32(sh.pill[0]-x) > 1e-3 || abs32(sh.pill[1]-(x+w)) > 1e-3 {
		t.Fatalf("frame %d: the pill spans %v, want on %s at %v", frame, sh.pill, s.items[i].Label, [2]float32{x, x + w})
	}
}

// settled fails unless the control rests with labels, the choice on chosen, the pill on it, and every option whole.
func settled(t *testing.T, s *Segmented, chosen string, labels ...string) {
	t.Helper()
	if got := s.labels(); !slices.Equal(got, labels) {
		t.Fatalf("the options are %q, want %q", got, labels)
	}
	if len(s.opts) != len(labels) {
		t.Fatalf("%d options drawn, want %d: those that left are let go", len(s.opts), len(labels))
	}
	if got := s.items[s.Selected()].Label; got != chosen {
		t.Fatalf("%s is chosen, want %s", got, chosen)
	}
	if v, m := s.pill.Value(), s.mend.Value(); v != float32(s.Selected()) || m != 0 {
		t.Fatalf("the pill rests at %v, %v off, want on %d", v, m, s.Selected())
	}
	for _, o := range s.opts {
		if o.weight() != 1 || o.swap.Value() != 1 {
			t.Fatalf("%s rests %v in, its label %v faded in, want whole", o.item.Label, o.weight(), o.swap.Value())
		}
	}
	if s.Step(time.Second/60) || s.SizeMoved() != (geom.Size{}) {
		t.Fatal("at rest the control still asks for frames")
	}
}

// zooms runs f at zoom 1 and 1.5.
func zooms(t *testing.T, f func(t *testing.T, zoom float32)) {
	for _, z := range []float32{1, 1.5} {
		t.Run(fmt.Sprintf("zoom %v", z), func(t *testing.T) { f(t, z) })
	}
}

func TestASegmentedOptionThatComesGrowsInAndThePillStaysOnItsOption(t *testing.T) {
	zooms(t, func(t *testing.T, zoom float32) {
		s := NewSegmented()
		s.SetItems(segKeyed("Day", "Week", "Month"), nil)
		s.SetSelected(1, nil)
		w, _, run, u := segStage(t, s, zoom)
		width, before := s.size.W, shotOf(s)
		s.SetItems(segKeyed("Day", "Hour", "Week", "Month"), u)
		if s.Selected() != 2 {
			t.Fatalf("Week is at %d, want the choice on it, at 2", s.Selected())
		}
		grew := false
		glideThrough(t, s, run, before, func(i int, sh segShot) {
			pillOn(t, 2, s, sh, i)
			e := sh.edges[optNamed(s, "Hour")]
			if i == 0 && (e[1]-e[0] <= 0 || e[1]-e[0] >= s.full[1]/2) {
				t.Fatalf("frame 0: Hour is %v wide, want on its way in", e[1]-e[0])
			}
			grew = grew || s.SizeMoved().W > 0
		})
		if !grew {
			t.Fatal("the control grew with no SizeMoved, so a row would trail it")
		}
		if s.size.W <= width {
			t.Fatalf("with four options the control is %v wide, want more than %v", s.size.W, width)
		}
		settled(t, s, "Week", "Day", "Hour", "Week", "Month")
		quiet(t, w, "SetItems")
	})
}

func TestASegmentedOptionThatGoesShrinksAwayAndThePillStaysOnItsOption(t *testing.T) {
	zooms(t, func(t *testing.T, zoom float32) {
		s := NewSegmented()
		s.SetItems(segKeyed("Day", "Week", "Month", "Year"), nil)
		s.SetSelected(2, nil)
		w, _, run, u := segStage(t, s, zoom)
		before := shotOf(s)
		s.SetItems(segKeyed("Day", "Month", "Year"), u)
		if s.Selected() != 1 {
			t.Fatalf("Month is at %d, want the choice on it, at 1", s.Selected())
		}
		if parts := s.Access().Parts; len(parts) != 3 || parts[1].Name != "Month" {
			t.Fatalf("a screen reader hears %d options, want the three left, Month second", len(parts))
		}
		glideThrough(t, s, run, before, func(i int, sh segShot) {
			pillOn(t, 1, s, sh, i)
			if o := optNamed(s, "Week"); i == 0 && (o == nil || o.index >= 0 || sh.edges[o][1]-sh.edges[o][0] <= 0) {
				t.Fatalf("frame 0: Week is gone at once, want shrinking away")
			}
		})
		settled(t, s, "Month", "Day", "Month", "Year")
		if got := w.Offscreen().Announced(); len(got) != 0 {
			t.Fatalf("a screen reader heard %q as an option the choice was not on went", got)
		}
		quiet(t, w, "SetItems")
	})
}

func TestASegmentedOptionsComeAndGoInOneFrame(t *testing.T) {
	zooms(t, func(t *testing.T, zoom float32) {
		s := NewSegmented()
		s.SetItems(segKeyed("A", "B", "C", "D"), nil)
		s.SetSelected(3, nil)
		_, _, run, u := segStage(t, s, zoom)
		// One call that adds and removes, and then two calls before a frame.
		before := shotOf(s)
		s.SetItems(segKeyed("X", "A", "C", "D"), u)
		s.SetItems(segKeyed("X", "A", "C", "Y", "D"), u)
		s.SetItems(segKeyed("A", "C", "Y", "D"), u)
		glideThrough(t, s, run, before, func(i int, sh segShot) { pillOn(t, 3, s, sh, i) })
		settled(t, s, "D", "A", "C", "Y", "D")
	})
}

func TestASegmentedOptionThatGoesWhileComingShrinksFromWhereItIs(t *testing.T) {
	zooms(t, func(t *testing.T, zoom float32) {
		s := NewSegmented()
		s.SetItems(segKeyed("A", "B"), nil)
		_, _, run, u := segStage(t, s, zoom)
		s.SetItems(segKeyed("A", "X", "B"), u)
		run(4)
		x := s.opts[1]
		was := x.weight()
		if was <= 0 || was >= 1 {
			t.Fatalf("four frames in, X is %v in, want on its way", was)
		}
		before := shotOf(s)
		s.SetItems(segKeyed("A", "B"), u)
		// It turns round on its way in, and never reaches whole.
		glideThrough(t, s, run, before, func(i int, _ segShot) {
			if i == 0 && abs32(x.weight()-was) > 0.2 || x.weight() >= 1 {
				t.Fatalf("frame %d: X went from %v in to %v, want turning round from where it was", i, was, x.weight())
			}
		})
		settled(t, s, "A", "A", "B")

		// One that comes back while going grows from where it is.
		s.SetItems(segKeyed("B"), u)
		run(4)
		a := s.opts[0]
		was = a.weight()
		before = shotOf(s)
		s.SetItems(segKeyed("A", "B"), u)
		if s.opts[0] != a {
			t.Fatal("A came back as a new option, want the one going")
		}
		glideThrough(t, s, run, before, func(i int, _ segShot) {
			if i == 0 && (abs32(a.weight()-was) > 0.2 || a.weight() >= 1) {
				t.Fatalf("frame 0: A went from %v in to %v, want growing from where it was", was, a.weight())
			}
		})
		settled(t, s, "B", "A", "B")
	})
}

func TestTheChosenSegmentedOptionGoingMovesTheChoiceAndSaysSo(t *testing.T) {
	zooms(t, func(t *testing.T, zoom float32) {
		s := NewSegmented()
		s.SetItems(segKeyed("Window 1", "Window 2", "Window 3"), nil)
		s.SetSelected(1, nil)
		w, _, run, u := segStage(t, s, zoom)
		// The keyboard is on the control.
		w.Input(input.KeyPress{Key: input.KeyTab})
		run(1)
		before, was := shotOf(s), coversOf(s)
		s.SetItems(segKeyed("Window 1", "Window 3"), u)
		if s.Selected() != 1 {
			t.Fatalf("with Window 2 gone, %d is chosen, want Window 3, now in its place", s.Selected())
		}
		if got := w.Offscreen().Announced(); len(got) != 0 {
			t.Fatalf("a screen reader heard %q before the next layout, want it after the application has had its say", got)
		}
		if parts := s.Access().Parts; len(parts) != 2 || parts[1].Name != "Window 3" || !parts[1].State.Has(access.StateChecked) {
			t.Fatalf("a screen reader sees %+v, want two options, Window 3 checked", parts)
		}
		// Each label reads on the pill as far as the pill covers it, so none turns at once.
		glideThrough(t, s, run, before, func(i int, _ segShot) {
			if got := w.Offscreen().Announced(); !slices.Equal(got, []string{"Window 3 chosen"}) {
				t.Fatalf("frame %d: a screen reader heard %q, want once that Window 3 is chosen", i, got)
			}
			now := coversOf(s)
			for o, c := range now {
				if p, ok := was[o]; ok && abs32(c-p) > 0.4 {
					t.Fatalf("frame %d: %s went from %v on the pill to %v", i, o.item.Label, p, c)
				}
			}
			was = now
		})
		settled(t, s, "Window 3", "Window 1", "Window 3")
		quiet(t, w, "SetItems")

		// The last option going leaves the choice on the one before it, and the keys go on from there.
		before = shotOf(s)
		s.SetItems(segKeyed("Window 1"), u)
		glideThrough(t, s, run, before, nil)
		settled(t, s, "Window 1", "Window 1")
		before = shotOf(s)
		s.SetItems(segKeyed("Window 1", "Window 4"), u)
		glideThrough(t, s, run, before, nil)
		w.Input(input.KeyPress{Key: input.KeyRight})
		run(1)
		if s.Selected() != 1 {
			t.Fatalf("Right from Window 1 chose %d, want Window 4", s.Selected())
		}
	})
}

func TestASegmentedLabelThatChangesFades(t *testing.T) {
	zooms(t, func(t *testing.T, zoom float32) {
		s := NewSegmented()
		items := []SegmentedItem{{Key: "w1", Label: "Window 1"}, {Key: "w2", Label: "Window 2"}, {Key: "w3", Label: "Window 3"}}
		s.SetItems(items, nil)
		s.SetSelected(2, nil)
		_, _, run, u := segStage(t, s, zoom)
		// Window 2 closes, and the one after it takes its number.
		before := shotOf(s)
		s.SetItems([]SegmentedItem{{Key: "w1", Label: "Window 1"}, {Key: "w3", Label: "Window 2"}}, u)
		w3 := s.opts[2]
		if w3.item.Key != "w3" || len(w3.gone) != 1 || w3.gone[0].item.Label != "Window 3" {
			t.Fatalf("the third option is %+v, want w3 fading from Window 3", w3.item)
		}
		prev := float32(0)
		glideThrough(t, s, run, before, func(i int, sh segShot) {
			pillOn(t, 1, s, sh, i)
			v := w3.swap.Value()
			if i == 0 && (v <= 0 || v >= 1) {
				t.Fatalf("frame 0: the new label has faded in %v, want part way", v)
			}
			if v < prev && prev < 1 {
				t.Fatalf("frame %d: the new label went from %v back to %v", i, prev, v)
			}
			prev = v
		})
		settled(t, s, "Window 2", "Window 1", "Window 2")
	})
}

func TestASegmentedControlResizedMidGlideFillsItsBox(t *testing.T) {
	zooms(t, func(t *testing.T, zoom float32) {
		s := NewSegmented()
		s.SetItems(segKeyed("Day", "Week", "Month"), nil)
		s.SetSelected(2, nil)
		fr := &frame{child: s, size: geom.Sz(300, 28)}
		w, run := stage(t, fr)
		w.Offscreen().SetZoom(zoom)
		u := stageUI(t, w, run)
		run(2)
		s.SetItems(segKeyed("Day", "Hour", "Week", "Month"), u)
		run(3)
		fr.size = geom.Sz(220, 28)
		u.Invalidate()
		for i := range 120 {
			run(1)
			sh := shotOf(s)
			if s.size.W != 220 {
				t.Fatalf("frame %d: the control is %v wide, want the 220 it is given", i, s.size.W)
			}
			if first, last := s.lefts[0], s.lefts[len(s.lefts)-1]; abs32(first-s.inset) > 1e-3 || abs32(last-(220-s.inset)) > 1e-3 {
				t.Fatalf("frame %d: the options run from %v to %v, want across the track", i, first, last)
			}
			pillOn(t, 3, s, sh, i)
			if !s.moving() {
				break
			}
		}
		settled(t, s, "Month", "Day", "Hour", "Week", "Month")
	})
}

func TestTheLightFollowsASegmentedOptionSlidingUnderAStillPointer(t *testing.T) {
	s := NewSegmented()
	s.SetItems(segKeyed("One", "Two", "Three"), nil)
	w, _, run, u := segStage(t, s, 1)
	x := s.lefts[1] + 4
	w.Input(input.PointerMove{Pos: geom.Pt(x, 14)})
	run(30)
	if s.hot != 1 {
		t.Fatalf("the pointer over Two lights %d", s.hot)
	}
	// One goes: Two slides left from under the pointer, and Three slides under it.
	before := shotOf(s)
	s.SetItems(segKeyed("Two", "Three"), u)
	glideThrough(t, s, run, before, func(i int, _ segShot) {
		if want := s.at(x); s.hot != want {
			t.Fatalf("frame %d: %d is lit, want %d, under the pointer", i, s.hot, want)
		}
	})
	if s.hot != 1 || s.opts[1].glow.Value() < 0.99 || s.opts[0].glow.Value() > 0.01 {
		t.Fatalf("at rest %d is lit, want Three, under the pointer", s.hot)
	}
}

func TestASegmentedOptionMovedGoesAndComesAgainAndTheChoiceFollowsIt(t *testing.T) {
	s := NewSegmented()
	s.SetItems(segKeyed("A", "B", "C", "D"), nil)
	s.SetSelected(0, nil)
	_, _, run, u := segStage(t, s, 1)
	b, c, d := s.opts[1], s.opts[2], s.opts[3]
	before := shotOf(s)
	s.SetItems(segKeyed("B", "C", "D", "A"), u)
	if s.Selected() != 3 {
		t.Fatalf("A moved to the end, and %d is chosen, want A", s.Selected())
	}
	if len(s.opts) != 5 || s.opts[0].index >= 0 || s.opts[1] != b || s.opts[2] != c || s.opts[3] != d {
		t.Fatal("want A leaving at the start, B, C and D on their own options, and A coming at the end")
	}
	glideThrough(t, s, run, before, nil)
	settled(t, s, "A", "B", "C", "D", "A")
}

func TestASegmentedControlWithoutAUITakesItsOptionsAtOnce(t *testing.T) {
	s := NewSegmented()
	s.SetItems(segKeyed("A", "B", "C"), nil)
	s.SetSelected(1, nil)
	_, _, run, u := segStage(t, s, 1)
	s.SetItems(segKeyed("A", "X", "B"), u)
	run(3)
	s.SetItems(segKeyed("B", "C"), nil)
	if len(s.opts) != 2 || s.Selected() != 0 {
		t.Fatalf("set with no UI, %d options are drawn and %d chosen, want B and C, B chosen", len(s.opts), s.Selected())
	}
	run(1)
	settled(t, s, "B", "B", "C")
}

func TestTheSegmentedPillGlidesOnAsOptionsGoUnderIt(t *testing.T) {
	zooms(t, func(t *testing.T, zoom float32) {
		s := NewSegmented()
		s.SetItems(segKeyed("A", "B", "C", "D", "E"), nil)
		_, _, run, u := segStage(t, s, zoom)
		s.SetSelected(3, u)
		run(3)
		if v := s.pill.Value(); v <= 0 || v >= 3 {
			t.Fatalf("three frames on, the pill is at %v, want on its way to D", v)
		}
		// B and C go from under the pill, and then D, where it is heading, goes too.
		f := filmOf(t, s, run)
		f.change(func() { s.SetItems(segKeyed("A", "D", "E"), u) })
		f.frames(2)
		f.change(func() { s.SetItems(segKeyed("A", "E"), u) })
		if s.Selected() != 1 {
			t.Fatalf("with D gone, %d is chosen, want E, now in its place", s.Selected())
		}
		f.rest()
		settled(t, s, "E", "A", "E")
	})
}

func TestAFittedSegmentedControlsChosenOptionGoesSmoothly(t *testing.T) {
	zooms(t, func(t *testing.T, zoom float32) {
		s := NewSegmented()
		s.Fit = true
		s.SetItems(segKeyed("All 280", "Changed 2", "A much longer filter 5"), nil)
		s.SetSelected(1, nil)
		_, _, run, u := segStage(t, s, zoom)
		before := shotOf(s)
		s.SetItems(segKeyed("All 280", "A much longer filter 5"), u)
		glideThrough(t, s, run, before, nil)
		settled(t, s, "A much longer filter 5", "All 280", "A much longer filter 5")

		// Every option going takes the pill with it.
		before = shotOf(s)
		s.SetItems(nil, u)
		glideThrough(t, s, run, before, nil)
		if len(s.opts) != 0 || s.size.W != 2*s.inset {
			t.Fatalf("with no options, %d are drawn and the track is %v wide, want none and only its inset", len(s.opts), s.size.W)
		}
		if _, w := s.pillBox(); w != 0 {
			t.Fatalf("with no options the pill is %v wide", w)
		}
		before = shotOf(s)
		s.SetItems(segKeyed("Again"), u)
		glideThrough(t, s, run, before, nil)
		settled(t, s, "Again", "Again")
	})
}

func TestTheMovedChoiceIsSaidOnlyWithTheKeyboardAndOnlyWhereItStands(t *testing.T) {
	s := NewSegmented()
	s.SetItems(segKeyed("W1", "W2", "W3"), nil)
	s.SetSelected(1, nil)
	b := NewButton("Elsewhere")
	w, run := stage(t, &frame{child: topRow(b, s), size: geom.Sz(600, 40)})
	u := stageUI(t, w, run)
	run(2)

	// The keyboard is elsewhere: the reader is busy there, and hears nothing of the control.
	s.SetItems(segKeyed("W1", "W3"), u)
	run(30)
	if got := w.Offscreen().Announced(); len(got) != 0 {
		t.Fatalf("with the keyboard elsewhere, a screen reader heard %q", got)
	}

	// The keyboard on the control, the application chooses another option itself as the chosen one goes.
	u.Focus(s)
	run(1)
	s.SetItems(segKeyed("W1"), u)
	s.SetItems(segKeyed("W1", "W4"), u)
	s.SetSelected(1, u)
	run(30)
	if got := w.Offscreen().Announced(); len(got) != 0 {
		t.Fatalf("with the application choosing W4 itself, a screen reader heard %q", got)
	}

	// The keyboard on the control and the application silent: the reader hears where the choice went, once.
	s.SetItems(segKeyed("W1"), u)
	run(30)
	if got := w.Offscreen().Announced(); !slices.Equal(got, []string{"W1 chosen"}) {
		t.Fatalf("a screen reader heard %q, want once that W1 is chosen", got)
	}
}

func TestAFittedSegmentedLabelChangedEveryFewFramesGlides(t *testing.T) {
	zooms(t, func(t *testing.T, zoom float32) {
		s := NewSegmented()
		s.Fit = true
		counts := func(i int) []SegmentedItem {
			n := []int{2, 31, 7, 1204, 15, 9, 880, 3, 46, 5}[i%10]
			return []SegmentedItem{{Key: "all", Label: fmt.Sprintf("All %d", 280+n)},
				{Key: "changed", Label: fmt.Sprintf("Changed %d", n)}, {Key: "other", Label: "Other 5"}}
		}
		s.SetItems(counts(0), nil)
		s.SetSelected(1, nil)
		_, _, run, u := segStage(t, s, zoom)
		f := filmOf(t, s, run)
		for i := 1; i <= 12; i++ {
			f.change(func() { s.SetItems(counts(i), u) })
			f.frames(3)
		}
		f.rest()
		last := counts(12)
		settled(t, s, last[1].Label, last[0].Label, last[1].Label, last[2].Label)
	})
}

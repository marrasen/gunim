package widget

import (
	"fmt"
	"slices"
	"strings"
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

// segShot is a segmented control as one frame draws it: each option's edges by its key, those leaving marked with a
// trailing ~, the pill's edges and the control's width.
type segShot struct {
	edges map[Key][2]float32
	pill  [2]float32
	width float32
}

func shotOf(s *Segmented) segShot {
	sh := segShot{edges: map[Key][2]float32{}, width: s.size.W}
	s.place(s.size.W)
	for k, o := range s.opts {
		key := o.item.Key
		if o.index < 0 {
			key += "~"
		}
		sh.edges[key] = [2]float32{s.lefts[k], s.lefts[k+1]}
	}
	x, w := s.pillBox()
	sh.pill = [2]float32{x, x + w}
	return sh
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

// has reports whether the shot holds an option of key k.
func (sh segShot) has(k Key) bool { _, ok := sh.edges[k]; return ok }

// smooth fails where anything moved more than limit between two frames: an edge of an option or of the pill. An
// option that comes or goes does so at less than limit wide.
func smooth(t *testing.T, i int, was, now segShot, limit float32) {
	t.Helper()
	for k, e := range now.edges {
		p, ok := was.edges[k]
		if now.has(k+"~") && !was.has(k+"~") {
			// A new option for an item that moved: the old one set off since was.
			ok = false
		}
		switch {
		case !ok && strings.HasSuffix(string(k), "~"):
			// An option that set off since was.
			p, ok = was.edges[k[:len(k)-1]]
		case !ok && !now.has(k+"~"):
			// An option that came back since was.
			p, ok = was.edges[k+"~"]
		}
		if !ok {
			if e[1]-e[0] > limit {
				t.Fatalf("frame %d: %s came in %v wide, want from nothing", i, k, e[1]-e[0])
			}
			continue
		}
		if abs32(e[0]-p[0]) > limit || abs32(e[1]-p[1]) > limit {
			t.Fatalf("frame %d: %s jumped from %v to %v", i, k, p, e)
		}
	}
	for k, p := range was.edges {
		back := strings.HasSuffix(string(k), "~") && now.has(k[:len(k)-1])
		if _, ok := now.edges[k]; !ok && !back && !now.has(k+"~") && p[1]-p[0] > limit {
			t.Fatalf("frame %d: %s went at %v wide, want at nothing", i, k, p[1]-p[0])
		}
	}
	if abs32(now.pill[0]-was.pill[0]) > limit || abs32(now.pill[1]-was.pill[1]) > limit {
		t.Fatalf("frame %d: the pill jumped from %v to %v", i, was.pill, now.pill)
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

// glideThrough runs frames until the control rests, at most two seconds, asserting on every frame that nothing
// jumped since was, the frame before the change, and check on each. It fails if the control still moves after two
// seconds.
func glideThrough(t *testing.T, s *Segmented, run func(int), was segShot, check func(i int, sh segShot)) {
	t.Helper()
	// A change moves nothing at once: the pill stays where it is drawn until the next frame.
	if now := shotOf(s); abs32(now.pill[0]-was.pill[0]) > 1e-3 || abs32(now.pill[1]-was.pill[1]) > 1e-3 {
		t.Fatalf("the change moved the pill from %v to %v at once", was.pill, now.pill)
	}
	// An option's whole width; nothing may move half of that in one frame.
	limit := s.unit() / 2
	for i := range 120 {
		run(1)
		now := shotOf(s)
		smooth(t, i, was, now, limit)
		if check != nil {
			check(i, now)
		}
		was = now
		if !s.moving() {
			return
		}
	}
	t.Fatal("the control still moves after two seconds")
}

// moving reports whether any of the control's springs moves.
func (s *Segmented) moving() bool {
	if s.pill.Active() || s.mend.Active() {
		return true
	}
	for _, o := range s.opts {
		if o.shown.Active() || o.swap.Active() || o.glow.Active() {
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
			e := sh.edges["Hour"]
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
			if e, ok := sh.edges["Week~"]; i == 0 && (!ok || e[1]-e[0] <= 0) {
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
		if got := w.Offscreen().Announced(); !slices.Equal(got, []string{"Window 3 chosen"}) {
			t.Fatalf("a screen reader heard %q, want that Window 3 is chosen", got)
		}
		if parts := s.Access().Parts; len(parts) != 2 || parts[1].Name != "Window 3" || !parts[1].State.Has(access.StateChecked) {
			t.Fatalf("a screen reader sees %+v, want two options, Window 3 checked", parts)
		}
		// Each label reads on the pill as far as the pill covers it, so none turns at once.
		glideThrough(t, s, run, before, func(i int, _ segShot) {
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
		if w3.item.Key != "w3" || w3.was.Label != "Window 3" {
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
		before := shotOf(s)
		s.SetItems(segKeyed("A", "D", "E"), u)
		run(1)
		smooth(t, 0, before, shotOf(s), s.unit()/2)
		run(1)
		before = shotOf(s)
		s.SetItems(segKeyed("A", "E"), u)
		if s.Selected() != 1 {
			t.Fatalf("with D gone, %d is chosen, want E, now in its place", s.Selected())
		}
		glideThrough(t, s, run, before, nil)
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

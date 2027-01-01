package gunim

import (
	"fmt"
	"slices"
	"testing"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
)

// releases takes the presses of the buttons in takes, and records the presses and releases it hears, those at
// [input.Away] as "off".
type releases struct {
	listener
	takes []input.Button
	heard []string
	// onDown, where set, runs as it takes a press.
	onDown func(u *UI)
}

func (r *releases) Handle(e input.Event, u *UI) bool {
	switch e := e.(type) {
	case input.PointerDown:
		if slices.Contains(r.takes, e.Button) {
			r.heard = append(r.heard, fmt.Sprint("down ", e.Button))
			if r.onDown != nil {
				r.onDown(u)
			}
			return true
		}
	case input.PointerUp:
		word := "up "
		if e.Pos == input.Away {
			word = "off "
		}
		r.heard = append(r.heard, fmt.Sprint(word, e.Button))
		return true
	}
	return false
}

// A node pressed keeps the pointer until the buttons it took are let go, and hears each of them once: where they come
// up, or at Away as another node takes a press. It hears nothing of a button it didn't take.
func TestANodeHearsTheReleaseOfWhatItTookOnce(t *testing.T) {
	const l, r = input.ButtonPrimary, input.ButtonSecondary
	a, b, none := geom.Pt(5, 5), geom.Pt(5, 45), geom.Pt(5, 300)
	down := func(at geom.Point, k input.Button) input.Event {
		return input.PointerDown{Pos: at, Button: k, Clicks: 1}
	}
	up := func(k input.Button) input.Event { return input.PointerUp{Pos: none, Button: k} }
	for _, c := range []struct {
		name         string
		aTakes       []input.Button
		events       []input.Event
		wantA, wantB []string
	}{
		{"the other button was down first", []input.Button{l},
			[]input.Event{down(none, r), down(a, l), up(r), up(l)}, []string{"down 0", "up 0"}, nil},
		{"nothing takes the other button", []input.Button{l},
			[]input.Event{down(a, l), down(a, r), down(none, input.ButtonMiddle), up(r), up(l)}, []string{"down 0", "up 0"}, nil},
		{"another node takes the other button", []input.Button{l},
			[]input.Event{down(a, l), down(b, r), up(l), up(r)}, []string{"down 0", "off 0"}, []string{"down 1", "up 1"}},
		{"the first button comes up last, over the first node", []input.Button{l},
			[]input.Event{down(a, l), down(b, r), up(r), input.PointerUp{Pos: a, Button: l}}, []string{"down 0", "off 0"}, []string{"down 1", "up 1"}},
		{"the first button comes up last, over the other node", []input.Button{l},
			[]input.Event{down(a, l), down(b, r), up(r), input.PointerUp{Pos: b, Button: l}}, []string{"down 0", "off 0"}, []string{"down 1", "up 1"}},
		{"the node takes both", []input.Button{l, r},
			[]input.Event{down(a, l), down(a, r), up(l), up(r)}, []string{"down 0", "down 1", "up 0", "up 1"}, nil},
		{"the first release was lost", []input.Button{l},
			[]input.Event{down(a, l), down(none, l), up(l)}, []string{"down 0", "off 0"}, nil},
		{"the first release was lost with two buttons down", []input.Button{l, r},
			[]input.Event{down(a, l), down(a, r), down(a, l), up(r), up(l)},
			[]string{"down 0", "down 1", "off 0", "off 1", "down 0", "up 0"}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newTestWindow()
			na, nb := &releases{takes: c.aTakes}, &releases{takes: []input.Button{r}}
			st := &twoBoxes{}
			w.ui.Insert(w.ui.Root(), st)
			w.ui.Insert(st, na)
			w.ui.Insert(st, nb)
			run(w, 1)
			for _, e := range c.events {
				w.ui.handlePlatform(e)
			}
			if !slices.Equal(na.heard, c.wantA) || !slices.Equal(nb.heard, c.wantB) {
				t.Errorf("the nodes heard %q and %q, want %q and %q", na.heard, nb.heard, c.wantA, c.wantB)
			}
			if w.ui.capture != nil {
				t.Error("the pointer is still held after the releases")
			}
		})
	}
}

// A node removed while it is pressed hears its press called off, and the node under it hears nothing of the release.
func TestANodeRemovedWhilePressedHearsItsPressEnd(t *testing.T) {
	w := newTestWindow()
	under := &releases{}
	over := &releases{takes: []input.Button{input.ButtonPrimary}}
	w.ui.Insert(w.ui.Root(), under)
	w.ui.Insert(w.ui.Root(), over)
	run(w, 1)
	at := geom.Pt(5, 5)
	w.ui.handlePlatform(input.PointerDown{Pos: at, Clicks: 1})
	w.ui.Remove(over)
	run(w, 1)
	w.ui.handlePlatform(input.PointerUp{Pos: at})
	if want := []string{"down 0", "off 0"}; !slices.Equal(over.heard, want) || len(under.heard) != 0 {
		t.Fatalf("the node removed heard %q and the one under it %q, want %q and nothing", over.heard, under.heard, want)
	}
}

// The same holds for a node that removes itself as it hears the press, and for one under a finger.
func TestANodeRemovedByItsPressOrUnderAFingerHearsItsPressEnd(t *testing.T) {
	for _, touch := range []bool{false, true} {
		for _, itself := range []bool{false, true} {
			w := newTestWindow()
			under := &releases{}
			over := &releases{takes: []input.Button{input.ButtonPrimary}}
			if itself {
				over.onDown = func(u *UI) { u.Remove(over) }
			}
			w.ui.Insert(w.ui.Root(), under)
			w.ui.Insert(w.ui.Root(), over)
			run(w, 1)
			at := geom.Pt(5, 5)
			w.ui.handlePlatform(input.PointerDown{Pos: at, Clicks: 1, Touch: touch})
			w.ui.Remove(over)
			run(w, 2)
			w.ui.handlePlatform(input.PointerUp{Pos: at, Touch: touch})
			if want := []string{"down 0", "off 0"}; !slices.Equal(over.heard, want) || len(under.heard) != 0 {
				t.Errorf("touch %v, removed by its own press %v: the node heard %q and the one under it %q, want %q and nothing",
					touch, itself, over.heard, under.heard, want)
			}
		}
	}
}

// twoBoxes lays its children out 20 by 20, 40 apart, one under the other.
type twoBoxes struct{ _ byte }

func (*twoBoxes) Layout(cs Constraints, _ Frame, kids Children) geom.Size {
	y := float32(0)
	for k := range kids.All {
		k.Layout(Tight(geom.Sz(20, 20)))
		k.Place(geom.Pt(0, y))
		y += 40
	}
	return cs.Max
}

func (*twoBoxes) Paint(p *paint.Painter, _ Frame, _ geom.Size, kids Children) {
	for k := range kids.All {
		k.Paint(p)
	}
}

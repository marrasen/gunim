package widget

import (
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/theme"
)

var labelBody = theme.FontSize("test.label.body", 13)

// A label with a line height in pixels steps its lines by it, each line's
// box where Chrome puts it: 13 px Inter in 18 px lines starts each box
// 1 px down its line.
func TestALabelStepsItsLinesByItsLineHeight(t *testing.T) {
	l := NewLabel("One-time links expire after twenty four hours, and a new one is made on the next share.")
	l.Size, l.LineHeight = labelBody, 18
	_, _ = stage(t, &frame{child: l, size: geom.Sz(200, 200)})
	p := l.laid.p
	if len(p.Lines) != 3 || p.LineHeight != 18 || p.Size.H != 54 {
		t.Fatalf("the label set %d lines %v apart, %v tall, want 3 lines 18 apart, 54 tall", len(p.Lines), p.LineHeight, p.Size.H)
	}
	for i, ln := range p.Lines {
		if want := float32(18*i + 1); ln.At.Y != want {
			t.Errorf("line %d's box starts at %v, want %v as in Chrome", i, ln.At.Y, want)
		}
	}
}

// A tracked label measures, wraps and hit-tests by its spaced letters: a
// drag between two carets selects the letters between them, and its
// narrowest width is its widest word with the spacing.
func TestATrackedLabelSelectsBetweenItsSpacedLetters(t *testing.T) {
	l := NewLabel("SHARES WINDOWS")
	l.Selectable, l.Tracking = true, 0.2
	w, run := stage(t, &frame{child: l, size: geom.Sz(400, 100)})
	dragSelect(w, run, runeAt(l, 1), runeAt(l, 5))
	if got := l.SelectedText(); got != "HARE" {
		t.Fatalf("a drag over the spaced letters selected %q, want HARE", got)
	}
	f := gunim.Frame{Scale: 1}
	face, size := faceIn(l.Face, f.Theme), l.Size.Get(f.Theme)
	plain := face.Shape("WINDOWS", size).Advance
	if got, want := l.MinWidth(f), plain+7*0.2*size; got < want-0.1 || got > want+0.1 {
		t.Fatalf("the tracked label's narrowest width is %v, want WINDOWS with its spacing, %v", got, want)
	}
}

// An upper-case label shows and copies capitals and keeps its text in its
// own case for a screen reader. Its capitals are made once for each text.
func TestAnUpperLabelShowsCapitals(t *testing.T) {
	l := NewLabel("Shares straße")
	l.Selectable, l.Upper = true, true
	w, run := stage(t, &frame{child: l, size: geom.Sz(400, 100)})
	at := runeAt(l, 2)
	w.Input(input.PointerDown{Pos: at, Clicks: 3})
	w.Input(input.PointerUp{Pos: at})
	run(1)
	if got := l.SelectedText(); got != "SHARES STRASSE" {
		t.Fatalf("a triple click selected %q, want the capitals shown", got)
	}
	if got := l.Access().Name; got != "Shares straße" {
		t.Fatalf("a screen reader reads %q, want the text in its own case", got)
	}
	if n := testing.AllocsPerRun(10, func() { _ = l.shown() }); n != 0 {
		t.Fatalf("showing the same text in capitals allocates %v times, want none", n)
	}
	l.Text = "Window links"
	stageUI(t, w, run).Invalidate()
	run(1)
	if got := l.shown(); got != "WINDOW LINKS" {
		t.Fatalf("after a new text the label shows %q", got)
	}
}

// A label with tabular figures keeps its width as its digits change.
func TestATabularLabelKeepsItsWidth(t *testing.T) {
	l := NewLabel("15 min")
	l.Features = "tnum"
	w, run := stage(t, &frame{child: l, size: geom.Sz(400, 100)})
	was := l.laid.p.Size.W
	l.Text = "18 min"
	stageUI(t, w, run).Invalidate()
	run(1)
	if got := l.laid.p.Size.W; got != was {
		t.Fatalf("18 min is %v wide and 15 min was %v, want one width", got, was)
	}
}

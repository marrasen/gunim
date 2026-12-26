package widget

import (
	"image/color"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// markGlyph is a glyph as it was painted: where it stands, and its colour.
type markGlyph struct {
	g paint.Glyph
	c color.NRGBA
}

// markGlyphs returns the glyphs ops draw, in order, each where it stands and in its op's colour.
func markGlyphs(ops []paint.Op) []markGlyph {
	var out []markGlyph
	for _, t := range textOps(ops) {
		for _, g := range t.Glyphs {
			g.At = t.Transform.Apply(g.At)
			out = append(out, markGlyph{g, t.Color})
		}
	}
	return out
}

// markInks returns the colours of glyphs, a letter each: a for the mark's colour and p for any other.
func markInks(glyphs []markGlyph, mark color.NRGBA) string {
	var b strings.Builder
	for _, g := range glyphs {
		if g.c == mark {
			b.WriteByte('a')
		} else {
			b.WriteByte('p')
		}
	}
	return b.String()
}

// samePlace reports whether a and b draw the same glyphs in the same places.
func samePlace(a, b []markGlyph) bool {
	return slices.EqualFunc(a, b, func(x, y markGlyph) bool { return x.g == y.g })
}

// defaultMark is the colour of a mark with none of its own in th.
func defaultMark(th *theme.Live) color.NRGBA {
	var ink markInk
	return ink.mark(th)
}

// laidAndPainted lays n out in c and paints it, and returns its size and what it painted.
func laidAndPainted(n gunim.Node, c gunim.Constraints, f gunim.Frame) (geom.Size, []paint.Op) {
	size := n.Layout(c, f, gunim.Children{})
	var p paint.Painter
	n.Paint(&p, f, size, gunim.Children{})
	return size, p.Ops()
}

// A label with marks is laid out, cut and read out as one without: the same size, the same lines and every glyph
// in the same place, only some of them in the mark's colour.
func TestMarksLeaveALabelLaidOutAsWithout(t *testing.T) {
	live := theme.NewLive(Dark())
	f := gunim.Frame{Scale: 1, Theme: live}
	mark := defaultMark(live)
	long := "Seed trays and seedling pots for the greenhouse, sorted by the week they were sown"
	for _, tc := range []struct {
		name     string
		text     string
		marks    []TextMark
		width    float32
		maxLines int
		upper    bool
		// some is set where some glyph should take the mark's colour.
		some bool
	}{
		{name: "a word", text: "Seed tray", marks: []TextMark{{Start: 0, End: 4}}, width: 400, some: true},
		{name: "a ligature", text: "a->b", marks: []TextMark{{Start: 1, End: 2}}, width: 400, some: true},
		{name: "a combining accent", text: "cafe\u0301 seeds", marks: []TextMark{{Start: 3, End: 4}}, width: 400, some: true},
		{name: "right to left", text: "seed שלום seed", marks: []TextMark{{Start: 5, End: 13}}, width: 400, some: true},
		{name: "several lines", text: long, marks: []TextMark{{Start: 24, End: 28}, {Start: 60, End: 70}}, width: 120,
			some: true},
		{name: "cut short", text: long, marks: []TextMark{{Start: 0, End: len(long)}}, width: 120, maxLines: 2,
			some: true},
		{name: "out of bounds", text: "Seed tray", marks: []TextMark{{Start: -9, End: 2}, {Start: 7, End: 900},
			{Start: 900, End: 990}, {Start: 5, End: 3}}, width: 400, some: true},
		{name: "overlapping", text: "Seed tray", marks: []TextMark{{Start: 0, End: 6}, {Start: 2, End: 9,
			Color: CaptionInk}}, width: 400, some: true},
		{name: "inside a character", text: "Fröer", marks: []TextMark{{Start: 3, End: 4}}, width: 400, some: true},
		{name: "in capitals", text: "Straße seeds", marks: []TextMark{{Start: 8, End: 13}}, width: 400, upper: true,
			some: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plain, marked := NewLabel(tc.text), NewLabel(tc.text)
			for _, l := range []*Label{plain, marked} {
				l.MaxLines, l.Upper = tc.maxLines, tc.upper
			}
			marked.Marks = tc.marks
			c := gunim.Constraints{Max: geom.Sz(tc.width, 1000)}
			plainSize, plainOps := laidAndPainted(plain, c, f)
			markedSize, markedOps := laidAndPainted(marked, c, f)
			if plainSize != markedSize {
				t.Fatalf("with marks the label is %v, without %v", markedSize, plainSize)
			}
			if len(plain.laid.p.Lines) != len(marked.laid.p.Lines) {
				t.Fatalf("with marks it took %d lines, without %d", len(marked.laid.p.Lines), len(plain.laid.p.Lines))
			}
			a, b := markGlyphs(markedOps), markGlyphs(plainOps)
			if !samePlace(a, b) {
				t.Fatalf("with marks the glyphs stand elsewhere:\n%v\nwithout:\n%v", a, b)
			}
			if inks := markInks(a, mark); tc.some != strings.Contains(inks, "a") {
				t.Fatalf("colours %s, want a glyph in the mark's colour: %v", inks, tc.some)
			}
			if !reflect.DeepEqual(plain.Access(), marked.Access()) {
				t.Fatalf("with marks it reads %+v, without %+v", marked.Access(), plain.Access())
			}
		})
	}
}

// A mark colours the bytes it names, and the "…" of a cut text stays in the text's colour.
func TestAMarkColoursTheBytesItNames(t *testing.T) {
	live := theme.NewLive(Dark())
	f := gunim.Frame{Scale: 1, Theme: live}
	mark := defaultMark(live)
	inks := func(l *Label, width float32) string {
		_, ops := laidAndPainted(l, gunim.Constraints{Max: geom.Sz(width, 1000)}, f)
		return markInks(markGlyphs(ops), mark)
	}

	l := NewLabel("Seed tray")
	l.Marks = []TextMark{{Start: 0, End: 4}}
	if got := inks(l, 400); got != "aaaappppp" {
		t.Fatalf("Seed tray marked at its first word: colours %s, want aaaappppp", got)
	}
	// Overlapping, the first colours the part they share.
	l.Marks = []TextMark{{Start: 5, End: 9, Color: CaptionInk}, {Start: 0, End: 7}}
	if got := markInks(markGlyphs(paintedIn(l, geom.Sz(400, 100), live)), CaptionInk.Get(live)); got != "pppppaaaa" {
		t.Fatalf("a caption mark first over tray: colours %s, want pppppaaaa", got)
	}
	if got := inks(l, 400); got != "aaaaapppp" {
		t.Fatalf("the default mark second over Seed tr: colours %s, want aaaaapppp", got)
	}

	// An offset inside a character counts from its start: byte 3 is the second of ö's two.
	l = NewLabel("Fröer")
	l.Marks = []TextMark{{Start: 3, End: 4}}
	if got := inks(l, 400); got != "ppapp" {
		t.Fatalf("Fröer marked from inside ö: colours %s, want ppapp", got)
	}

	// The marks count the bytes of Text, and land on the capitals they show as.
	l = NewLabel("Straße map")
	l.Upper, l.Marks = true, []TextMark{{Start: 8, End: 11}}
	if got := inks(l, 400); got != "ppppppppaaa" {
		t.Fatalf("STRASSE MAP marked at map: colours %s, want ppppppppaaa", got)
	}

	// Text changed after the marks were set: they keep to its bytes, cut at its end.
	l = NewLabel("Seed tray")
	l.Marks = []TextMark{{Start: 5, End: 9}}
	if got := inks(l, 400); got != "pppppaaaa" {
		t.Fatalf("Seed tray marked at tray: colours %s, want pppppaaaa", got)
	}
	l.Text = "Seed trays"
	if got := inks(l, 400); got != "pppppaaaap" {
		t.Fatalf("Seed trays with the mark of tray: colours %s, want pppppaaaap", got)
	}
	l.Text = "Seeds"
	if got := inks(l, 400); got != "ppppp" {
		t.Fatalf("Seeds with the mark of tray, past its end: colours %s, want ppppp", got)
	}

	// A cut text's "…" stays in the text's colour, however much of the text is marked.
	l = NewLabel(strings.Repeat("seed ", 30))
	l.MaxLines, l.Marks = 1, []TextMark{{Start: 0, End: 150}}
	got := inks(l, 120)
	if !strings.HasSuffix(got, "ap") || strings.Count(got, "p") != 1 {
		t.Fatalf("a cut line marked whole: colours %s, want every glyph marked but the last, the ellipsis", got)
	}
}

// A label without marks paints as before: the same ops, and making its marks costs nothing.
func TestALabelWithoutMarksPaintsAsBefore(t *testing.T) {
	live := theme.NewLive(Dark())
	f := gunim.Frame{Scale: 1, Theme: live}
	l := NewLabel("Seed tray")
	_, ops := laidAndPainted(l, gunim.Constraints{Max: geom.Sz(400, 100)}, f)
	if n := len(textOps(ops)); n != 1 {
		t.Fatalf("a plain label drew %d text ops, want 1", n)
	}
	if allocs := testing.AllocsPerRun(100, func() { runeMarks(&l.marked, live, l.Text, false, nil) }); allocs != 0 ||
		l.marked != nil {
		t.Fatalf("no marks allocated %v times and kept %v, want none", allocs, l.marked)
	}
	l.Marks = []TextMark{{Start: 0, End: 4}}
	_, ops = laidAndPainted(l, gunim.Constraints{Max: geom.Sz(400, 100)}, f)
	if n := len(textOps(ops)); n != 2 {
		t.Fatalf("a label with one mark at its start drew %d text ops, want 2: the mark's run and the rest", n)
	}
	if allocs := testing.AllocsPerRun(100, func() { runeMarks(&l.marked, live, l.Text, false, l.Marks) }); allocs != 0 {
		t.Fatalf("marks that stay the same allocated %v times a paint, want 0", allocs)
	}
}

// A list row's title takes marks as a label does: the row laid out as without, the marked letters in the mark's
// colour.
func TestAListRowsTitleTakesMarks(t *testing.T) {
	live := theme.NewLive(Dark())
	f := gunim.Frame{Scale: 1, Theme: live}
	mark := defaultMark(live)
	ink := Ink.Get(live)
	for _, width := range []float32{400, 150} {
		plain, marked := NewListRow("Seed trays", "Shed"), NewListRow("Seed trays", "Shed")
		marked.TitleMarks = []TextMark{{Start: 0, End: 4}}
		c := gunim.Constraints{Max: geom.Sz(width, 1000)}
		plainSize, plainOps := laidAndPainted(plain, c, f)
		markedSize, markedOps := laidAndPainted(marked, c, f)
		if plainSize != markedSize {
			t.Fatalf("%v wide, with marks the row is %v, without %v", width, markedSize, plainSize)
		}
		a, b := markGlyphs(markedOps), markGlyphs(plainOps)
		if !samePlace(a, b) {
			t.Fatalf("%v wide, with marks the glyphs stand elsewhere", width)
		}
		var title []markGlyph
		for _, g := range a {
			if g.c == mark || g.c == ink {
				title = append(title, g)
			}
		}
		if got := markInks(title, mark); !strings.HasPrefix(got, "aaaap") || strings.Count(got, "a") != 4 {
			t.Fatalf("%v wide, the title's colours are %s, want Seed in the mark's colour and the rest in ink", width,
				got)
		}
		if !reflect.DeepEqual(plain.Access(), marked.Access()) {
			t.Fatalf("with marks the row reads %+v, without %+v", marked.Access(), plain.Access())
		}
	}
}

// The mark's colour, unset, reads at 4.5:1 or more on the window, a card, a dialog and a list row at rest, under
// the pointer, pressed and picked, in the dark theme and the light.
func TestTheMarksColourReads(t *testing.T) {
	for name, th := range map[string]theme.Theme{"dark": Dark(), "light": Light()} {
		live := theme.NewLive(th)
		var ink markInk
		mark := ink.mark(live)
		window := Background.Get(live)
		for on, ground := range map[string]color.NRGBA{
			"the window":       window,
			"a card":           overColor(window, CardFill.Get(live)),
			"a dialog":         overColor(window, DialogFill.Get(live)),
			"a panel":          overColor(window, PanelFill.Get(live)),
			"a row hovered":    overColor(window, RowInk(RowHover, live)),
			"a row pressed":    overColor(window, RowInk(RowPress, live)),
			"a row picked":     overColor(window, RowInk(RowSelect, live)),
			"a card's row lit": overColor(overColor(window, CardFill.Get(live)), RowInk(RowSelect, live)),
		} {
			if r := paint.ContrastRatio(mark, ground); r < 4.5 {
				t.Errorf("%s: the mark %v on %s %v reads at %.2f:1, want 4.5:1", name, mark, on, ground, r)
			}
		}
	}
}

// A new text with marks fades in with them, and the text before fades out with its own: each text's marked letters
// at the alpha the rest of that text is at.
func TestMarksFadeWithTheirTexts(t *testing.T) {
	l := NewLabel("Seed tray")
	l.Fades, l.Marks = true, []TextMark{{Start: 0, End: 4}}
	w, run := stage(t, &frame{child: l, size: geom.Sz(600, 200)})
	u := stageUI(t, w, run)
	th := u.Theme()
	mark := defaultMark(th)
	l.Text, l.Marks = "Nobody seeds at noon", []TextMark{{Start: 7, End: 11}}
	u.Invalidate()
	run(4)
	r, _ := u.Bounds(l)
	// In the order painted: the text before, its mark and then its rest, and the new text, its rest, mark, rest.
	var got []string
	var marked, rest []float32
	for _, op := range textOps(paintedIn(l, r.Size(), th)) {
		c := op.Color
		alpha := float32(c.A) / 0xff
		c.A = 0xff
		switch c {
		case mark:
			marked, got = append(marked, alpha), append(got, "mark")
		case Ink.Get(th):
			rest, got = append(rest, alpha), append(got, "ink")
		}
	}
	if want := []string{"mark", "ink", "ink", "mark", "ink"}; !slices.Equal(got, want) {
		t.Fatalf("mid fade, runs %v, want %v: the text before, marked at Seed, and the new, marked at seed", got, want)
	}
	out, in := marked[0], marked[1]
	if out <= 0.02 || out >= 0.98 || in <= 0.02 || in >= 0.98 || abs32(out-rest[0]) > 0.01 ||
		abs32(in-rest[1]) > 0.01 || abs32(in-rest[2]) > 0.01 {
		t.Fatalf("mid fade, the marks at alphas %v and the rest at %v, want each mark partway, at its own text's", marked,
			rest)
	}
}

// A theme that sets the mark's colour gets it, and the colour of a mark's own is not worked out for it.
func TestAThemesMarkColourIsTakenAsItIs(t *testing.T) {
	set := color.NRGBA{R: 0xc0, G: 0x30, B: 0x80, A: 0xff}
	live := theme.NewLive(Dark().With(theme.Set(TextMarkInk, set)))
	var ink markInk
	if got := ink.mark(live); got != set || ink.made {
		t.Fatalf("a theme setting the mark's colour: got %v, worked out %v, want %v and nothing worked out", got,
			ink.made, set)
	}
	if got := ink.mark(theme.NewLive(Dark())); got == set || !ink.made {
		t.Fatalf("a theme leaving it unset: got %v, worked out %v, want a colour of its own", got, ink.made)
	}
}

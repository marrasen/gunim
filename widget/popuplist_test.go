package widget

import (
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/match"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// runPopup runs n frames, the popup open drawing each.
func runPopup(run func(int), popup func() *gunim.Popup, n int) {
	for range n {
		tickPopup(popup())
		run(1)
	}
}

// faceIndex is the index of the face f's glyphs are drawn from.
func faceIndex(f *text.Face) uint32 { return f.Shape("x", 13).Glyphs[0].Face }

func TestAShortcutsKeysAreItsWordsAndTheKeysAPlusJoins(t *testing.T) {
	for s, want := range map[string][]string{
		"Ctrl O":       {"Ctrl", "O"},
		"Ctrl+Shift+W": {"Ctrl", "Shift", "W"},
		"Ctrl++":       {"Ctrl", "+"},
		"Ctrl ,":       {"Ctrl", ","},
		"+":            {"+"},
		"":             nil,
	} {
		if got := keysOf(s); !slices.Equal(got, want) {
			t.Errorf("the keys of %q are %q, want %q", s, got, want)
		}
	}
}

// A palette's row sets the letters the query matched in PaletteMarkInk and BoldFont, with no box behind them, and its
// hint as a keycap for each key, each a box with an edge inside it.
func TestAPaletteRowMarksMatchesInInkAndWeightAndShowsKeycaps(t *testing.T) {
	w, o, run := newPaletteStage(t)
	focusOpener(w, run)
	w.Input(input.KeyPress{Key: input.KeyF1})
	run(5)
	w.Input(input.TextInput{Text: "spl"})
	run(20)
	c := o.p.card
	if len(c.found) != 2 || !slices.ContainsFunc(c.found, func(f match.Found) bool { return f.Index == 1 }) {
		t.Fatalf("spl found %v, want the two splits", c.found)
	}
	ops := paintPaletteRow(c, 1)
	texts := textOps(ops)
	if len(texts) != 5 {
		t.Fatalf("the row drew %d texts, want the matched letters, the rest of the title and three keys", len(texts))
	}
	if m := texts[0]; faceOf(m) != faceIndex(BoldFont.Default()) || m.Color != PaletteMarkInk.Default() || len(m.Glyphs) != 3 {
		t.Fatalf("the matched letters are %d glyphs of face %d in %v, want Spl in BoldFont in PaletteMarkInk",
			len(m.Glyphs), faceOf(m), m.Color)
	}
	if r := texts[1]; faceOf(r) != faceIndex(Font.Default()) || r.Color != Ink.Default() {
		t.Fatalf("the rest of the title is in face %d in %v, want Font in Ink", faceOf(r), r.Color)
	}
	for _, k := range texts[2:] {
		if k.Color != PaletteKeyInk.Default() {
			t.Fatalf("a key is in %v, want PaletteKeyInk", k.Color)
		}
	}
	boxes := rrects(ops)
	if len(boxes) != 3 {
		t.Fatalf("the row drew %d boxes, want a keycap each for Ctrl, Shift and D and no marks", len(boxes))
	}
	for _, b := range boxes {
		if b.Inset[0].Spread != 1 || b.Inset[0].Color != PaletteKeyEdge.Default() || b.Rect.Size().H != PaletteKeyHeight.Default() {
			t.Fatalf("a keycap is %v with an edge of %v, want %v high with a 1 px edge of PaletteKeyEdge",
				b.Rect, b.Inset[0], PaletteKeyHeight.Default())
		}
	}
	if end := boxes[2].Rect.Max.X; math.Abs(float64(end-(500-MenuRowPadding.Default()))) > 0.01 {
		t.Fatalf("the keycaps end at %v, want at the row's padding from its end", end)
	}
}

// A theme that sets PaletteMark gets its fill behind the marked letters; cut short, a marked line ends in an ellipsis
// inside its room.
func TestAMarkedLineFillsWhereAThemeAsksAndCutsToItsRoom(t *testing.T) {
	var m markedText
	face, bold := Font.Default(), BoldFont.Default()
	m.shape(face, bold, "Settings", []int{0, 1, 2}, 13)
	if len(m.runs) != 2 || !m.runs[0].marked || m.runs[1].marked {
		t.Fatalf("Settings with Set marked is %d runs, want Set and tings", len(m.runs))
	}
	fill := color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0x40}
	var p paint.Painter
	m.paint(&p, geom.Pt(0, 0), 500, Ink.Default(), Ink.Default(), fill)
	if got := fills(p.Ops()); len(got) != 1 || got[0] != fill {
		t.Fatalf("the line drew boxes of %v, want one of the mark's fill", got)
	}
	ellOf := func(f *text.Face) uint32 { return f.Shape("…", 13).Glyphs[0].ID }
	for _, c := range []struct {
		room float32
		ell  *text.Face
	}{
		// Cut in the plain stretch.
		{m.advance - 4, face},
		// Too little room after the marked stretch for the ellipsis: it cuts into the marked stretch.
		{m.runs[1].x + 2, bold},
	} {
		var cut paint.Painter
		drawn := m.paint(&cut, geom.Pt(0, 0), c.room, Ink.Default(), Ink.Default(), color.NRGBA{})
		if drawn > c.room || drawn == 0 {
			t.Fatalf("cut to %v the line drew %v wide", c.room, drawn)
		}
		texts := textOps(cut.Ops())
		if last := texts[len(texts)-1].Glyphs; last[len(last)-1].ID != ellOf(c.ell) {
			t.Fatalf("cut to %v, the line ends in no ellipsis in the face of the stretch it is cut in", c.room)
		}
	}
}

// A palette's query row draws no field of its own: on every frame of its opening, with the query typed half way, the
// card draws a rule under the row and the Esc keycap at its end, stays inside its window, and grows or shrinks by
// less than a row a frame.
func TestAPalettesQueryRowIsBareWithARuleAndAnEscKeyOnEveryFrame(t *testing.T) {
	w, o, run := newPaletteStage(t)
	o.p.Esc = "Esc"
	focusOpener(w, run)
	w.Input(input.KeyPress{Key: input.KeyF1})
	was := float32(-1)
	for f := range 40 {
		if f == 4 {
			w.Input(input.TextInput{Text: "split"})
		}
		tickPopup(o.p.popup)
		run(1)
		pw := o.p.popup.Offscreen()
		if pw == nil {
			continue
		}
		c := o.p.card
		ops := pw.Ops()
		rule := false
		for _, r := range rrects(ops) {
			if r.Fill.Solid == FieldFill.Default() {
				t.Fatalf("frame %d: the query row draws a field's fill", f)
			}
			rule = rule || r.Rect == geom.Rc(c.card.Min.X, c.card.Min.Y+c.queryH, c.card.Size().W, 1)
		}
		if !rule && c.card.Size().H > c.queryH+1 {
			t.Fatalf("frame %d: no rule under the query row", f)
		}
		esc := false
		for _, op := range textOps(ops) {
			esc = esc || op.Color == PaletteKeyInk.Default() && len(op.Glyphs) == 3
		}
		if !esc {
			t.Fatalf("frame %d: no Esc keycap", f)
		}
		if s := spills(ops, pw.Size(), 0); len(s) > 0 {
			t.Fatalf("frame %d: the palette draws outside its window: %v", f, s)
		}
		if h := c.card.Size().H; was >= 0 && math.Abs(float64(h-was)) >= float64(PaletteRowHeight.Default()) {
			t.Fatalf("frame %d: the card went from %v to %v tall", f, was, h)
		}
		was = c.card.Size().H
	}
	c := o.p.card
	if len(c.found) != 2 {
		t.Fatalf("split found %v, want the two splits", c.found)
	}
	step := PaletteRowHeight.Default() + PaletteSpacing.Default()
	if h, want := c.card.Size().H, c.queryH+2*c.pad+2*step; math.Abs(float64(h-want)) > 0.5 {
		t.Fatalf("settled, the card is %v tall, want %v for the query row and two rows", h, want)
	}
}

// A bare field draws its text, and no fill and no edge.
func TestABareFieldDrawsNoBox(t *testing.T) {
	f := NewTextField()
	f.Bare = true
	f.SetText("query", nil)
	w, run := stage(t, &frame{child: Column(f), size: geom.Sz(300, 100)})
	run(5)
	for _, r := range rrects(w.Offscreen().Ops()) {
		if r.Rect.Size().H > 2 {
			t.Fatalf("a bare field drew a box %v", r.Rect)
		}
	}
	if len(textOps(w.Offscreen().Ops())) == 0 {
		t.Fatal("a bare field drew no text")
	}
}

// mentions is a text area that offers people after an @, each with an avatar 20 wide, the letters typed marked.
func mentions(t *testing.T) (wr *writer, avatars map[string]*Avatar) {
	t.Helper()
	wr = newWriter(t, 400)
	wr.area.Triggers = "@"
	avatars = map[string]*Avatar{}
	for _, p := range people {
		a := NewAvatar(p)
		a.Size = theme.Fixed[float32](20)
		avatars[p] = a
	}
	wr.area.Complete = func(_ rune, q string) []Completion {
		var out []Completion
		for _, p := range people {
			if strings.HasPrefix(strings.ToLower(p), strings.ToLower(q)) {
				at := make([]int, len([]rune(q)))
				for i := range at {
					at[i] = i
				}
				out = append(out, Completion{Text: "@" + p, Label: p, Hint: "laptop", Lead: avatars[p], At: at})
			}
		}
		return out
	}
	return wr, avatars
}

// avatarRounds returns the rounds 20 wide that avatars drew among ops, in the window's space.
func avatarRounds(ops []paint.Op) []geom.Rect {
	var out []geom.Rect
	for _, r := range rrects(ops) {
		if r.Radius == 10 && r.Rect.Size() == geom.Sz(20, 20) {
			out = append(out, geom.Rect{Min: r.Transform.Apply(r.Rect.Min), Max: r.Transform.Apply(r.Rect.Max)})
		}
	}
	return out
}

// On every frame of a list of suggestions arriving, and as what is typed changes its suggestions while it arrives,
// each suggestion shows its avatar in the middle of its row, before its label, and its label's typed letters set in
// MenuMarkFont's fallback, BoldFont.
func TestASuggestionLeadsWithItsAvatarAndMarksWhatWasTypedOnEveryFrame(t *testing.T) {
	wr, _ := mentions(t)
	wr.w.Input(input.TextInput{Text: "Ask @"})
	bold := faceIndex(BoldFont.Default())
	// shown is the first op of the frame the list's window shows, and checked counts the frames checked.
	var shown *paint.Op
	checked := 0
	for f := range 40 {
		if f == 3 {
			// Erik goes while the list arrives.
			wr.w.Input(input.TextInput{Text: "a"})
		}
		if c := wr.area.completing; c != nil {
			tickPopup(c.popup)
		}
		wr.run(1)
		c := wr.area.completing
		if c == nil {
			t.Fatalf("frame %d: no list open", f)
		}
		pw := c.popup.Offscreen()
		if pw == nil {
			continue
		}
		ops := pw.Ops()
		// Each frame the window is given is checked against what it was drawn from, in the frame it came. On a tick
		// with no new frame, the window still shows the one checked before.
		if len(ops) == 0 || &ops[0] == shown {
			continue
		}
		shown = &ops[0]
		checked++
		l := lookOf(ops)
		if l.card == nil {
			continue
		}
		rounds := avatarRounds(ops)
		if len(rounds) != len(c.items) {
			t.Fatalf("frame %d: %d avatars for %d suggestions", f, len(rounds), len(c.items))
		}
		m := c.menu
		for i, r := range rounds {
			row := m.RowRect(i)
			want := l.card.Transform.Apply(geom.Pt(0, row.Center().Y)).Y
			if got := r.Center().Y; math.Abs(float64(got-want)) > 0.75 {
				t.Fatalf("frame %d: avatar %d is centred at y %v, its row at %v", f, i, got, want)
			}
			label := l.card.Transform.Apply(geom.Pt(m.card.Min.X+MenuRowPadding.Default()+m.gut+m.iconSpace, 0)).X
			if r.Min.X < l.card.Transform.Apply(m.card.Min).X || r.Max.X > label {
				t.Fatalf("frame %d: avatar %d runs %v to %v, outside the room before the label at %v", f, i, r.Min.X, r.Max.X, label)
			}
		}
		if f > 3 {
			marked := 0
			for _, op := range textOps(ops) {
				if faceOf(op) == bold && len(op.Glyphs) == 1 {
					marked++
				}
			}
			if marked != len(c.items) {
				t.Fatalf("frame %d: %d labels mark the A typed, want %d", f, marked, len(c.items))
			}
		}
	}
	if checked < 15 {
		t.Fatalf("the list's window was given %d frames in 40, want one at least every other", checked)
	}
	if len(wr.area.completing.items) != 2 {
		t.Fatalf("@a offers %d, want Anna and Anders", len(wr.area.completing.items))
	}
}

// A click on a suggestion's avatar picks the suggestion.
func TestAClickOnASuggestionsAvatarPicksIt(t *testing.T) {
	wr, _ := mentions(t)
	wr.typeText("Ask @an")
	c := wr.area.completing
	runPopup(wr.run, func() *gunim.Popup { return c.popup }, 30)
	rounds := avatarRounds(c.popup.Offscreen().Ops())
	if len(rounds) != 2 {
		t.Fatalf("%d avatars for Anna and Anders", len(rounds))
	}
	at := rounds[1].Center()
	c.popup.Input(input.PointerMove{Pos: at})
	c.popup.Input(input.PointerDown{Pos: at, Button: input.ButtonPrimary, Clicks: 1})
	c.popup.Input(input.PointerUp{Pos: at, Button: input.ButtonPrimary})
	runPopup(wr.run, func() *gunim.Popup { return c.popup }, 3)
	if got := wr.area.Text(); got != "Ask @Anders Ek " {
		t.Fatalf("a click on Anders' avatar left %q", got)
	}
}

// A search hides the emoji picker's tabs, and the rule and the accent's bar under them.
func TestASearchHidesTheEmojiTabsBar(t *testing.T) {
	picker, w, run, _ := openPicker(t)
	w.Input(input.TextInput{Text: "heart"})
	run(5)
	tabs := picker.card.tabs
	if len(tabs.groups) != 0 {
		t.Fatal("the tabs show while searching")
	}
	if ops := painted(tabs, geom.Sz(300, 0)); len(ops) != 0 {
		t.Fatalf("the hidden tabs draw %d ops", len(ops))
	}
}

// While searching, the picker's foot shows the first emoji found, which Enter picks, its name in sentence case; and
// the foot's text is shaped once for each emoji it shows, never on each frame.
func TestTheEmojiFootShowsTheFirstFoundAndIsShapedOnce(t *testing.T) {
	picker, w, run, _ := openPicker(t)
	w.Input(input.TextInput{Text: "thumbs"})
	// The popup draws the search in a frame or two of the test's pacing; the
	// every-frame test below holds what shows on the frames between.
	runPopup(run, func() *gunim.Popup { return picker.popup }, 3)
	c := picker.card
	var first *paint.Glyph
	for f := range 20 {
		tickPopup(picker.popup)
		run(1)
		ops := picker.popup.Offscreen().Ops()
		if !shownIn(ops, MediumFont, "Thumbs up", TextSize.Default()) {
			t.Fatalf("frame %d: the foot does not name the thumbs up", f)
		}
		g := &c.name.run.Glyphs[0]
		if first != nil && g != first {
			t.Fatalf("frame %d: the foot's name was shaped again", f)
		}
		first = g
	}
}

// At zoom 1 and 2, the pointer on an emoji lights it and shows it at the foot.
func TestThePointerLightsAnEmojiAtEveryZoom(t *testing.T) {
	for _, zoom := range []float32{1, 2} {
		picker, w, run, _ := openPicker(t)
		w.Input(input.KeyPress{Key: input.KeyEscape})
		run(30)
		if err := w.Client().SetZoom(zoom); err != nil {
			t.Fatal(err)
		}
		run(2)
		w.Input(input.PointerDown{Pos: geom.Pt(20, 18), Button: input.ButtonPrimary, Clicks: 1})
		w.Input(input.PointerUp{Pos: geom.Pt(20, 18), Button: input.ButtonPrimary})
		run(30)
		c := picker.card
		if s := picker.popup.Offscreen().Scale(); s != zoom {
			t.Fatalf("the picker's window is at scale %v, want %v", s, zoom)
		}
		top, _, ok := c.list.RowRect("g:0:0")
		if !ok {
			t.Fatal("the first row of smileys is not drawn")
		}
		listY := c.margin + c.queryH + c.pad/2 + c.cell + c.pad/2
		for _, col := range []int{0, 2, 7} {
			at := geom.Pt(c.margin+c.pad+c.cell*(float32(col)+0.5), listY+top+c.cell/2)
			picker.popup.Input(input.PointerMove{Pos: at})
			runPopup(run, func() *gunim.Popup { return picker.popup }, 2)
			want := c.rows["g:0:0"].emoji[col]
			if c.hot != want {
				t.Fatalf("zoom %v: the pointer on emoji %d lit %q, want %q", zoom, col, c.hot.Text, want.Text)
			}
			if !shownIn(picker.popup.Offscreen().Ops(), MediumFont, sentenceCase(want.Name), TextSize.Default()) {
				t.Fatalf("zoom %v: the foot does not name %q", zoom, want.Name)
			}
		}
		w.Input(input.KeyPress{Key: input.KeyEscape})
		run(30)
	}
}

// On every frame of the picker's opening, with a search typed half way through it and the pointer then moving along
// a row of results, the foot names an emoji, the tabs draw nothing once the search hides them, and the card stays
// inside its window. Before the pointer comes, the foot names the first emoji found; after it moves, the one under it.
func TestTheEmojiPickerKeepsItsFootOnEveryFrameOfASearch(t *testing.T) {
	picker, w, run, _ := openPicker(t)
	picker.Close(stageUI(t, w, run))
	runPopup(run, func() *gunim.Popup { return picker.popup }, 30)
	w.Input(input.PointerDown{Pos: geom.Pt(20, 18), Button: input.ButtonPrimary, Clicks: 1})
	w.Input(input.PointerUp{Pos: geom.Pt(20, 18), Button: input.ButtonPrimary})
	c := picker.card
	medium := faceIndex(MediumFont.Default())
	for f := range 50 {
		// From frame 30 the pointer moves to the next result every other frame.
		col := (f - 30) / 2
		switch {
		case f == 3:
			w.Input(input.TextInput{Text: "heart"})
		case f >= 30 && col < emojiColumns && f%2 == 0:
			listY := c.margin + c.queryH + c.pad/2 + c.pad/2
			top, _, ok := c.list.RowRect(c.list.order[0])
			if !ok {
				t.Fatalf("frame %d: the first row of results is not drawn", f)
			}
			picker.popup.Input(input.PointerMove{Pos: geom.Pt(c.margin+c.pad+c.cell*(float32(col)+0.5), listY+top+c.cell/2)})
		}
		tickPopup(picker.popup)
		run(1)
		pw := picker.popup.Offscreen()
		if pw == nil {
			continue
		}
		ops := pw.Ops()
		named := false
		for _, op := range textOps(ops) {
			named = named || faceOf(op) == medium && op.Color.A > 0x80
		}
		if !named {
			t.Fatalf("frame %d: the foot names no emoji", f)
		}
		want := c.first
		if f >= 30 {
			want = c.rows[c.list.order[0]].emoji[min(col, emojiColumns-1)]
		}
		if f > 3 && (f < 30 || f%2 == 1) && !shownIn(ops, MediumFont, sentenceCase(want.Name), TextSize.Default()) {
			t.Fatalf("frame %d: the foot does not name %q", f, want.Name)
		}
		if f > 3 && len(painted(c.tabs, geom.Sz(300, 40))) > 0 {
			t.Fatalf("frame %d: the hidden tabs draw", f)
		}
		if s := spills(ops, pw.Size(), 0); len(s) > 0 {
			t.Fatalf("frame %d: the picker draws outside its window: %v", f, s)
		}
	}
}

// A list of 100 000 suggestions, each with an avatar and its typed letters marked, costs per frame what a short list
// does, as the highlight moves down it and back.
func BenchmarkCompleteFrame(b *testing.B) {
	const n = 100_000
	items := make([]Completion, n)
	for i := range items {
		name := "Anna " + strconv.Itoa(i)
		items[i] = Completion{Text: "@anna" + strconv.Itoa(i), Label: name, Hint: "laptop", Lead: NewAvatar(name), At: []int{0}}
	}
	area := NewTextArea()
	area.Triggers = "@"
	area.Complete = func(rune, string) []Completion { return items }
	w, run := stage(b, &frame{child: area, size: geom.Sz(400, 400)})
	w.Input(input.PointerDown{Pos: geom.Pt(20, 20), Clicks: 1})
	w.Input(input.PointerUp{Pos: geom.Pt(20, 20)})
	run(1)
	w.Input(input.TextInput{Text: "@a"})
	c := area.completing
	if c == nil {
		b.Fatal("no list of suggestions")
	}
	runPopup(run, func() *gunim.Popup { return c.popup }, 30)
	b.ResetTimer()
	for i := range b.N {
		key := input.KeyDown
		if i%40 >= 20 {
			key = input.KeyUp
		}
		w.Input(input.KeyPress{Key: key})
		tickPopup(c.popup)
		run(1)
	}
}

// Under a contrast theme, the hot palette row's matched letters take the highlight's ink, as the rest of its text
// does, so they read on the highlight's fill.
func TestAHotPaletteRowsMarksTakeTheHighlightsInkUnderContrast(t *testing.T) {
	w, o, run := newPaletteStage(t)
	focusOpener(w, run)
	w.Input(input.KeyPress{Key: input.KeyF1})
	run(5)
	w.Input(input.TextInput{Text: "spl"})
	run(20)
	live := theme.NewLive(contrastThemes()["Night sky"])
	r := newPaletteRow(o.p.card, o.p.keyOf(1))
	r.hot.Jump(1)
	var p paint.Painter
	r.Paint(&p, gunim.Frame{Theme: live}, geom.Sz(500, PaletteRowHeight.Default()), gunim.Children{})
	texts := textOps(p.Ops())
	if len(texts) == 0 || len(texts[0].Glyphs) != 3 {
		t.Fatal("the hot row drew no marked letters")
	}
	if got := texts[0].Color; got != blackContrast.HighlightText {
		t.Fatalf("the hot row's matched letters are in %v, want the highlight's ink %v", got, blackContrast.HighlightText)
	}
}

// A theme that sets both MenuMarkInk and MenuHotInk has the hot suggestion's typed letters in the hot ink, and the
// others in the mark ink.
func TestAHotSuggestionsMarksTakeTheHotInk(t *testing.T) {
	wr, _ := mentions(t)
	markInk, hotInk := color.NRGBA{R: 0x40, G: 0x80, B: 0xff, A: 0xff}, color.NRGBA{R: 0xff, G: 0xff, B: 0x00, A: 0xff}
	wr.w.RegisterTheme(theme.Make("marks", theme.Set(MenuMarkInk, markInk), theme.Set(MenuHotInk, hotInk),
		theme.Set(MenuHot, color.NRGBA{B: 0x80, A: 0xff})))
	if err := wr.w.Client().SetTheme("marks"); err != nil {
		t.Fatal(err)
	}
	wr.run(120)
	wr.w.Input(input.TextInput{Text: "Ask @a"})
	bold := faceIndex(BoldFont.Default())
	var hot, marked int
	for range 40 {
		if c := wr.area.completing; c != nil {
			tickPopup(c.popup)
		}
		wr.run(1)
		c := wr.area.completing
		if c == nil || c.popup.Offscreen() == nil {
			continue
		}
		hot, marked = 0, 0
		for _, op := range textOps(c.popup.Offscreen().Ops()) {
			if faceOf(op) != bold {
				continue
			}
			switch op.Color {
			case hotInk:
				hot++
			case markInk:
				marked++
			}
		}
	}
	if hot != 1 || marked < 1 {
		t.Fatalf("%d suggestions' typed letters are in the hot ink and %d in the mark ink, want one and the rest", hot, marked)
	}
}

// A menu taken out of the tree and put back draws its items' leads again.
func TestAMenuPutBackDrawsItsLeadsAgain(t *testing.T) {
	names := []string{"Anna Berg", "Erik Ek"}
	items := make([]MenuItem, 0, len(names))
	for _, name := range names {
		a := NewAvatar(name)
		a.Size = theme.Fixed[float32](20)
		items = append(items, MenuItem{Label: name, Lead: a})
	}
	m := NewMenu(items)
	col := Column(m)
	w, run := stage(t, &frame{child: col, size: geom.Sz(800, 600)})
	u := stageUI(t, w, run)
	run(40)
	if n := len(avatarRounds(w.Offscreen().Ops())); n != 2 {
		t.Fatalf("the menu draws %d avatars, want 2", n)
	}
	u.Remove(m)
	run(60)
	if n := len(avatarRounds(w.Offscreen().Ops())); n != 0 {
		t.Fatalf("taken out, the menu still draws %d avatars", n)
	}
	u.Insert(col, m)
	run(40)
	if n := len(avatarRounds(w.Offscreen().Ops())); n != 2 {
		t.Fatalf("put back, the menu draws %d avatars, want 2", n)
	}
}

// wholeGlyphs are the glyphs a marked line draws, each at its x in the line, and the glyphs of its marked stretches.
func wholeGlyphs(m *markedText) (all, marked []paint.Glyph) {
	for _, r := range m.runs {
		for _, g := range r.run.Glyphs {
			g.At.X += r.x
			all = append(all, g)
			if r.marked {
				marked = append(marked, g)
			}
		}
	}
	return all, marked
}

// sameGlyphs reports whether a and b are the same glyphs at the same places, to a hundredth of a pixel.
func sameGlyphs(a, b []paint.Glyph) bool {
	return slices.EqualFunc(a, b, func(x, y paint.Glyph) bool {
		return x.ID == y.ID && x.Face == y.Face && nearPx(x.At.X, y.At.X) && nearPx(x.At.Y, y.At.Y)
	})
}

// A right-to-left title with a letter marked is set as it is set whole, its words in their order, and the marked
// letter is drawn in the mark's ink.
func TestARightToLeftTitleKeepsItsOrderWithALetterMarked(t *testing.T) {
	const title = "שלום עולם"
	face, bold := Font.Default(), BoldFont.Default()
	var m markedText
	m.shape(face, bold, title, []int{0}, 13)
	whole := face.Shape(title, 13)
	all, marked := wholeGlyphs(&m)
	if !sameGlyphs(all, whole.Glyphs) {
		t.Fatalf("the marked title draws %v, want it as set whole, %v", all, whole.Glyphs)
	}
	// The first letter is at the right end.
	if last := whole.Glyphs[len(whole.Glyphs)-1]; len(marked) != 1 || marked[0].ID != last.ID {
		t.Fatalf("the marked glyphs are %v, want the first letter, %v", marked, last)
	}
	ink, markInk := color.NRGBA{A: 0xff}, color.NRGBA{R: 0xff, A: 0xff}
	var p paint.Painter
	m.paint(&p, geom.Pt(0, 0), 500, ink, markInk, color.NRGBA{})
	inMark := 0
	for _, op := range textOps(p.Ops()) {
		if op.Color == markInk {
			inMark += len(op.Glyphs)
		}
	}
	if inMark != 1 {
		t.Fatalf("%d glyphs are drawn in the mark's ink, want the one letter", inMark)
	}
}

// A mark that ends inside a character, as an e marked and its combining accent not, marks the whole character in the
// plain face, with the line set as it is whole.
func TestAMarkInsideACharacterMarksItWhole(t *testing.T) {
	const title = "Café au lait"
	face, bold := Font.Default(), BoldFont.Default()
	var m markedText
	m.shape(face, bold, title, []int{3}, 13)
	whole := face.Shape(title, 13)
	all, marked := wholeGlyphs(&m)
	if !sameGlyphs(all, whole.Glyphs) {
		t.Fatalf("the marked title draws %v, want it as set whole, %v", all, whole.Glyphs)
	}
	// The glyphs of é, the fourth character, and no more.
	var want []paint.Glyph
	from, to := whole.CaretX(3), whole.CaretX(5)
	for _, g := range whole.Glyphs {
		if g.At.X >= from-0.01 && g.At.X < to-0.01 {
			want = append(want, g)
		}
	}
	if len(want) == 0 || !sameGlyphs(marked, want) {
		t.Fatalf("the marked glyphs are %v, want those of é, %v", marked, want)
	}
	// A line that marks whole characters keeps its marks in their own face.
	m.shape(face, bold, title, []int{3, 4}, 13)
	if m.whole || len(m.runs) != 3 || !m.runs[1].marked {
		t.Fatalf("with é marked whole the line is %d stretches, shaped whole %v, want three in their faces", len(m.runs), m.whole)
	}
}

// The palette's query row is bare: on every frame of the palette's arrival, its field has the keyboard and draws no
// box and no focus halo, as the card's rule under it marks the row.
func TestAPalettesFocusedQueryRowShowsNoHalo(t *testing.T) {
	w, o, run := newPaletteStage(t)
	focusOpener(w, run)
	w.Input(input.KeyPress{Key: input.KeyF1})
	c := o.p.card
	drawn := 0
	for f := range 40 {
		runPopup(run, func() *gunim.Popup { return o.p.popup }, 1)
		if o.p.popup == nil || o.p.popup.Offscreen() == nil {
			continue
		}
		for _, r := range rrects(o.p.popup.Offscreen().Ops()) {
			if r.Shadow.Outside && r.Shadow.Spread > 0 {
				t.Fatalf("frame %d: the query row draws a focus halo of %v round %v", f, r.Shadow.Spread, r.Rect)
			}
			if c.queryH > 0 && nearPx(r.Rect.Size().H, c.queryH) {
				t.Fatalf("frame %d: the query row draws a box %v", f, r.Rect)
			}
		}
		drawn++
	}
	if drawn == 0 {
		t.Fatal("the palette never drew")
	}
	if c.field.focus.Value() < 0.99 {
		t.Fatalf("the query row's focus is at %v, want it to have the keyboard", c.field.focus.Value())
	}
}

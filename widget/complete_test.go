package widget

import (
	"image/color"
	"math"
	"strings"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// people are who the completion tests can mention.
var people = []string{"Anna Berg", "Anders Ek", "Erik Lund"}

func newMentioner(t *testing.T) *writer {
	t.Helper()
	wr := newWriter(t, 400)
	wr.area.Triggers = "@"
	wr.area.Complete = func(trigger rune, query string) []Completion {
		var out []Completion
		for _, p := range people {
			if strings.HasPrefix(strings.ToLower(p), strings.ToLower(query)) {
				out = append(out, Completion{Text: "@" + p, Label: p})
			}
		}
		return out
	}
	return wr
}

func TestTypingAfterATriggerOffersCompletionsAtTheCaret(t *testing.T) {
	wr := newMentioner(t)
	wr.typeText("Ask @an")
	c := wr.area.completing
	if c == nil || len(c.items) != 2 {
		t.Fatalf("after @an the list offers %v, want Anna and Anders", c)
	}
	wr.w.Input(input.KeyPress{Key: input.KeyDown})
	wr.run(1)
	wr.w.Input(input.KeyPress{Key: input.KeyEnter})
	wr.run(1)
	if got := wr.area.Text(); got != "Ask @Anders Ek " {
		t.Fatalf("Down and Enter left %q, want the second name put in", got)
	}
	if wr.area.completing != nil {
		t.Fatal("the list stayed open after a pick")
	}
}

func TestEscapeClosesTheListForTheWordAndATriggerInAWordBeginsNothing(t *testing.T) {
	wr := newMentioner(t)
	wr.typeText("@e")
	if wr.area.completing == nil {
		t.Fatal("no list after @e")
	}
	wr.w.Input(input.KeyPress{Key: input.KeyEscape})
	wr.run(1)
	wr.typeText("r")
	if wr.area.completing != nil {
		t.Fatal("the list opened again for the word Escape closed it for")
	}
	wr.typeText(" mail me at a@an")
	if wr.area.completing != nil {
		t.Fatal("an @ inside a word opened the list")
	}
	wr.typeText(" @")
	if wr.area.completing == nil || len(wr.area.completing.items) != 3 {
		t.Fatal("a new @ after a space did not offer everyone")
	}
}

func TestNewTextClosesTheListAndEnterSends(t *testing.T) {
	wr := newMentioner(t)
	sent := ""
	wr.area.OnCommit = func(s string, u *gunim.UI) gunim.Intent { sent = s; return nil }
	wr.typeText("Ask @an")
	wr.area.SetText("hi", nil)
	wr.run(1)
	if wr.area.completing != nil {
		t.Fatal("the list stayed open over new text")
	}
	wr.w.Input(input.KeyPress{Key: input.KeyEnter})
	wr.run(1)
	if sent != "hi" {
		t.Fatalf("Enter sent %q, want the new text", sent)
	}
}

func TestEscapeIsForgottenWithTheText(t *testing.T) {
	wr := newMentioner(t)
	wr.typeText("@xy")
	wr.w.Input(input.KeyPress{Key: input.KeyEscape})
	wr.run(1)
	wr.area.SetText("", nil)
	wr.run(1)
	wr.typeText("@")
	if wr.area.completing == nil {
		t.Fatal("a new @ at the start of new text opened no list")
	}
}

func TestTheListHangsFromItsTriggerAndShiftEnterIsANewLine(t *testing.T) {
	wr := newMentioner(t)
	wr.typeText("Hello there @an")
	wr.run(5)
	c := wr.area.completing
	if c == nil {
		t.Fatal("no list")
	}
	if got, want := wr.area.triggerBox(c.start, stageUI(t, wr.w, wr.run).Theme()).Min.X, wr.area.TextCaret().Min.X; got >= want {
		t.Fatalf("the list hangs at x=%v, want at the @, left of the caret at %v", got, want)
	}
	wr.w.Input(input.KeyPress{Key: input.KeyEnter, Mods: input.ModShift})
	wr.run(1)
	if got := wr.area.Text(); got != "Hello there @an\n" {
		t.Fatalf("Shift+Enter left %q, want a new line", got)
	}
}

// mentionStage mounts an area that mentions people, ringed by room, at zoom, with the keyboard in it.
func mentionStage(t *testing.T, zoom, top float32) (*TextArea, *gunim.Window, func(int), *gunim.UI) {
	t.Helper()
	a := NewTextArea()
	a.Rows, a.Triggers = 2, "@"
	a.Complete = func(_ rune, query string) []Completion {
		var out []Completion
		for _, p := range people {
			if strings.HasPrefix(strings.ToLower(p), strings.ToLower(query)) {
				out = append(out, Completion{Text: "@" + strings.Fields(p)[0], Label: p})
			}
		}
		return out
	}
	pad := NewPad(a)
	pad.Padding = theme.Fixed(geom.Insets{Top: top, Left: 3.7})
	w, run := stage(t, &frame{child: Column(pad), size: geom.Sz(400, 400)})
	w.Offscreen().SetZoom(zoom)
	run(3)
	u := stageUI(t, w, run)
	do(t, w, func(u *gunim.UI) { u.Focus(a) })
	run(5)
	return a, w, run, u
}

// inkOf returns the colour the glyph that starts at x in the window is drawn in, and whether one is.
func inkOf(ops []paint.Op, x float32) (color.NRGBA, bool) {
	for _, op := range textOps(ops) {
		for _, g := range op.Glyphs {
			if math.Abs(float64(op.Transform.Apply(g.At).X-x)) < 0.05 {
				return op.Color, true
			}
		}
	}
	return color.NRGBA{}, false
}

// While its list is open, the word being completed, its trigger included, takes CompleteTriggerInk, Accent where
// the theme leaves it, and the words before it keep their ink. The ink fades in as the list opens while the word is
// typed, out as Escape closes it, and out over the word put in as a suggestion is taken: on every frame, with no
// step.
func TestTheWordBeingCompletedTakesTheTriggerInk(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		a, w, run, u := mentionStage(t, zoom, 20)
		th := u.Theme()
		ink, mark := Ink.Get(th), Accent.Get(th)
		r, _ := u.Bounds(a)
		at := func(i int) float32 {
			_, p := a.para.Caret(i)
			return r.Min.X + a.origin().X + p.X
		}
		var was color.NRGBA
		seen := false
		for frame := range 200 {
			switch frame {
			case 0:
				w.Input(input.TextInput{Text: "Thanks "})
			case 1:
				w.Input(input.TextInput{Text: "@"})
			case 2:
				w.Input(input.TextInput{Text: "a"})
			case 4:
				w.Input(input.TextInput{Text: "n"})
			case 60:
				w.Input(input.KeyPress{Key: input.KeyEscape})
			case 100:
				w.Input(input.TextInput{Text: " @e"})
			case 130:
				w.Input(input.KeyPress{Key: input.KeyEnter})
			}
			run(1)
			ops := w.Offscreen().Ops()
			if frame == 0 {
				continue
			}
			if c, ok := inkOf(ops, at(0)); !ok || c != ink {
				t.Fatalf("zoom %v, frame %d: Thanks is drawn in %v, want the ink %v", zoom, frame, c, ink)
			}
			trigger := 7
			if frame >= 100 {
				trigger = 11
			}
			c, ok := inkOf(ops, at(trigger))
			if !ok {
				t.Fatalf("zoom %v, frame %d: no @ drawn in %q", zoom, frame, a.Text())
			}
			if seen && apart(was, c) > 0x30 {
				t.Fatalf("zoom %v, frame %d: the @ steps from %v to %v", zoom, frame, was, c)
			}
			was, seen = c, true
			if frame == 100 {
				seen = false // the @ looked at moves to the new word
			}
			switch frame {
			case 59, 129:
				if c != mark {
					t.Errorf("zoom %v, frame %d: with the list open the @ is %v, want %v", zoom, frame, c, mark)
				}
				if e, _ := inkOf(ops, at(trigger+1)); e != mark {
					t.Errorf("zoom %v, frame %d: with the list open the letter after the @ is %v, want %v", zoom,
						frame, e, mark)
				}
			case 99, 199:
				if c != ink {
					t.Errorf("zoom %v, frame %d: with the list closed the @ is %v, want %v", zoom, frame, c, ink)
				}
			}
		}
		if got := a.Text(); got != "Thanks @an @Erik " {
			t.Errorf("zoom %v: the text is %q", zoom, got)
		}
	}
}

// The list hangs CompleteGap clear of the word's line, below it and above it, so near the window's bottom edge,
// where it opens above the line, it keeps clear of the line too. The room it is told it has leaves the gap out.
func TestTheListKeepsClearOfTheLine(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		a, w, run, u := mentionStage(t, zoom, 300)
		th := u.Theme()
		r, _ := u.Bounds(a)
		// The screen ends a little under the area, so the list has room only above.
		w.Offscreen().SetWorkArea(geom.Rect{Max: geom.Pt(400, r.Max.Y+8)})
		gap := CompleteGap.Get(th)
		for frame, s := range []string{"@", "a", "n", "d"} {
			w.Input(input.TextInput{Text: s})
			run(1)
			c := a.completing
			if c == nil || c.popup == nil || !c.popup.Open() {
				t.Fatalf("zoom %v, frame %d: no list for %q", zoom, frame, a.Text())
			}
			box := a.triggerBox(c.start, th)
			_, line := a.para.Caret(c.start)
			top := a.origin().Y + line.Y
			if box.Min.Y != top-gap || box.Max.Y != top+a.para.lineHeight()+gap {
				t.Fatalf("zoom %v, frame %d: the list hangs from %v, want the line %v to %v with %v round it", zoom,
					frame, box, top, top+a.para.lineHeight(), gap)
			}
			run(1)
			m := c.menu
			if m.room <= 0 {
				t.Fatalf("zoom %v, frame %d: the list was told no room", zoom, frame)
			}
			if most := r.Min.Y + top - gap + m.margin; m.room > most+0.01 {
				t.Fatalf("zoom %v, frame %d: the list may reach %v down from the screen's top, past the gap above "+
					"the line at %v", zoom, frame, m.room, most)
			}
		}
	}
}

// glyphInks counts the glyphs drawn in each colour.
func glyphInks(ops []paint.Op) map[color.NRGBA]int {
	n := map[color.NRGBA]int{}
	for _, op := range textOps(ops) {
		n[op.Color] += len(op.Glyphs)
	}
	return n
}

// A mention written right to left in a line that runs left to right takes the trigger's ink whole: its letters stand
// apart from its @ on screen, and each takes the ink.
func TestARightToLeftMentionIsMarkedWhole(t *testing.T) {
	a, w, run, u := mentionStage(t, 1, 20)
	a.Complete = func(rune, string) []Completion { return []Completion{{Text: "@דנה", Label: "דנה"}} }
	th := u.Theme()
	w.Input(input.TextInput{Text: "hi @דנה"})
	run(60)
	if a.completing == nil {
		t.Fatal("no list for the mention")
	}
	f := faceIn(a.Face, th)
	word := f.Shape("@דנה", TextSize.Get(th))
	words := f.Shape("hi ", TextSize.Get(th))
	got := glyphInks(w.Offscreen().Ops())
	if n := got[Accent.Get(th)]; n != len(word.Glyphs) {
		t.Errorf("%d glyphs take the trigger's ink, want the mention's %d: %v", n, len(word.Glyphs), got)
	}
	if n := got[Ink.Get(th)]; n != len(words.Glyphs) {
		t.Errorf("%d glyphs keep the ink, want the %d of the words before the mention: %v", n, len(words.Glyphs), got)
	}
}

// A list opened for a new word while the last word's ink still fades leaves that word fading on its own as the new
// one's ink fades in: neither steps on any frame.
func TestANewMentionLeavesTheLastOneFading(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		a, w, run, u := mentionStage(t, zoom, 20)
		th := u.Theme()
		r, _ := u.Bounds(a)
		at := func(i int) float32 {
			_, p := a.para.Caret(i)
			return r.Min.X + a.origin().X + p.X
		}
		w.Input(input.TextInput{Text: "@an"})
		run(60)
		var was [2]color.NRGBA
		was[0], _ = inkOf(w.Offscreen().Ops(), at(0))
		w.Input(input.KeyPress{Key: input.KeyEnter})
		for frame := range 90 {
			if frame == 3 {
				w.Input(input.TextInput{Text: "@"})
			}
			run(1)
			ops := w.Offscreen().Ops()
			// The word taken, "@Anna ", starts at 0 and the new @ at 6.
			for k, i := range []int{0, 6} {
				if k == 1 && frame < 3 {
					continue
				}
				c, ok := inkOf(ops, at(i))
				if !ok {
					t.Fatalf("zoom %v, frame %d: nothing drawn at rune %d of %q", zoom, frame, i, a.Text())
				}
				if (k == 0 || frame > 3) && apart(was[k], c) > 0x30 {
					t.Fatalf("zoom %v, frame %d: the @ at %d steps from %v to %v", zoom, frame, i, was[k], c)
				}
				was[k] = c
			}
		}
		if was[0] != Ink.Get(th) || was[1] != Accent.Get(th) {
			t.Errorf("zoom %v: at rest the word taken is %v and the new @ %v, want %v and %v", zoom, was[0], was[1],
				Ink.Get(th), Accent.Get(th))
		}
	}
}

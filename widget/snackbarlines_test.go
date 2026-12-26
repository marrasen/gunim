package widget

import (
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/theme"
)

// At twice the text size in a phone's narrow window, a notice takes up to four lines and reads whole, and its Undo
// stays whole at the card's end, inside it, under the words where they would be cut beside it; at the theme's own
// size it takes two at most.
func TestASnackbarTakesMoreLinesAtLargeText(t *testing.T) {
	const words = "Deleted Lease agreement 2026.pdf from Contracts"
	for _, c := range []struct {
		scale float32
		most  int
	}{{1, 2}, {1.5, 3}, {2, 4}, {3, 4}} {
		s := NewSnackbars(NewLabel("page"))
		g := &grab{child: s}
		th := theme.ScaleText(Light().With(Touch()...), c.scale)
		w := gunimtest.NewWith(t, gunim.WindowOptions{Size: geom.Sz(360, 760), Root: NewSurface(), Theme: th})
		w.PaintWhenLooked(false)
		gunim.RegisterView(w, "phone", func(struct{}) gunim.Node { return g }, nil)
		if err := w.Client().Mount(gunim.Root, "phone", "phone", struct{}{}); err != nil {
			t.Fatal(err)
		}
		w.TimeByFrames(true)
		w.Frame(time.Second / 60)
		s.Show(Snack{Text: words, Action: "Undo", For: time.Minute}, g.ui)
		for range 60 {
			w.Frame(time.Second / 60)
		}
		card := s.card
		if card.words.MaxLines != c.most {
			t.Errorf("at %v×, the words take %d lines at most, want %d", c.scale, card.words.MaxLines, c.most)
		}
		para := card.words.laid.p
		if c.scale == 2 && (para.Truncated || len(para.Lines) < 3) {
			t.Errorf("at %v×, the notice takes %d lines, cut %v; want it whole on more than two", c.scale,
				len(para.Lines), para.Truncated)
		}
		ar, _ := g.ui.Bounds(card.action)
		label, _ := card.action.Widths(g.ui.Theme())
		in := card.card.Inset(geom.Uniform(-0.5))
		if !in.Contains(ar.Min) || !in.Contains(ar.Max) || ar.Size().W < label-0.5 {
			t.Errorf("at %v×, Undo stands at %v, %v wide of %v, in the card %v", c.scale, ar, ar.Size().W, label,
				card.card)
		}
		wr, _ := g.ui.Bounds(card.words)
		apart := wr.Max.X <= ar.Min.X+0.5 || wr.Max.Y <= ar.Min.Y+0.5
		if wr.Max.Y > card.card.Max.Y+0.5 || !apart {
			t.Errorf("at %v×, the words at %v leave the card %v or run into Undo at %v", c.scale, wr, card.card, ar)
		}
	}
}

// A Whole notice stands its whole time though another waits behind it, so Undo can still be pressed; the next shows
// once it has gone.
func TestAWholeSnackStandsItsTimeThoughAnotherWaits(t *testing.T) {
	s, _, g, wait := snackStage(t, geom.Sz(390, 700))
	s.Show(Snack{Text: "Deleted Lease agreement.pdf", Action: "Undo", For: 5 * time.Second, Whole: true}, g.ui)
	wait(time.Second / 4)
	s.Show(Snack{Text: "Deleted Notes.txt", Action: "Undo", For: 5 * time.Second}, g.ui)
	wait(SnackMin.Get(g.ui.Theme()) + 2*time.Second)
	if s.card == nil || s.card.snack.Text != "Deleted Lease agreement.pdf" || s.card.going {
		t.Fatalf("after %v, showing %v; want the whole one still", SnackMin.Get(g.ui.Theme())+2*time.Second, s.card)
	}
	if !s.PressAction(g.ui) {
		t.Fatal("its Undo could not be pressed")
	}
	wait(time.Second)
	if s.card == nil || s.card.snack.Text != "Deleted Notes.txt" {
		t.Fatalf("showing %v, want the next once it went", s.card)
	}
	// One not Whole is cut by the next, as before.
	s.Show(Snack{Text: "three", For: time.Minute}, g.ui)
	wait(SnackMin.Get(g.ui.Theme()) + time.Second)
	if s.card == nil || s.card.snack.Text != "three" {
		t.Fatalf("showing %v, want three", s.card)
	}
	s.Show(Snack{Text: "four", For: 3 * time.Second, Whole: true}, g.ui)
	s.Show(Snack{Text: "five"}, g.ui)
	wait(time.Second + time.Second/2)
	if s.card == nil || s.card.snack.Text != "four" {
		t.Fatalf("showing %v, want four", s.card)
	}
	wait(3 * time.Second)
	if s.card == nil || s.card.snack.Text != "five" {
		t.Fatalf("showing %v, want five after four's whole time", s.card)
	}
}

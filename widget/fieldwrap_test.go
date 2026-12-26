package widget

import (
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// At twice the text size in a phone's field, a problem's words wrap under the field, whole, and the field grows to
// hold every line; the node under it stands below them. Cleared, the field is its own height again. A text area does
// the same.
func TestAProblemWrapsUnderTheField(t *testing.T) {
	const words = "Something here is can't be saved: the name holds a character the server refuses."
	f, a := NewTextField(), NewTextArea()
	f.Problem, a.Problem = words, words
	under := NewLabel("Field notes")
	g := &grab{child: NewPad(Column(f, a, under))}
	th := theme.ScaleText(Light().With(Touch()...), 2)
	w := gunimtest.NewWith(t, gunim.WindowOptions{Size: geom.Sz(360, 1400), Root: NewSurface(), Theme: th})
	w.PaintWhenLooked(false)
	gunim.RegisterView(w, "phone", func(struct{}) gunim.Node { return g }, nil)
	if err := w.Client().Mount(gunim.Root, "phone", "phone", struct{}{}); err != nil {
		t.Fatal(err)
	}
	w.TimeByFrames(true)
	run := func(n int) {
		for range n {
			w.Frame(time.Second / 60)
		}
	}
	run(3)
	u := g.ui
	live := u.Theme()
	fr, _ := u.Bounds(f)
	lines := len(f.trouble.para.p.Lines)
	if lines < 2 || f.trouble.cut() {
		t.Fatalf("at 200%% the problem takes %d lines, cut %v; want it wrapped whole", lines, f.trouble.cut())
	}
	want := f.size.H + FieldErrorGap.Get(live) + f.trouble.para.p.Size.H
	if h := fr.Size().H; h < want-0.5 {
		t.Fatalf("the field is %v tall, want %v for its box and %d lines", h, want, lines)
	}
	ar, _ := u.Bounds(a)
	if ar.Min.Y < fr.Max.Y || a.trouble.cut() || len(a.trouble.para.p.Lines) < 2 {
		t.Fatalf("the area stands at %v under the field ending %v, its problem in %d lines, cut %v", ar, fr.Max.Y,
			len(a.trouble.para.p.Lines), a.trouble.cut())
	}
	if lr, _ := u.Bounds(under); lr.Min.Y < ar.Max.Y {
		t.Fatalf("the label stands at %v, inside the area ending %v", lr, ar.Max.Y)
	}
	n := 0
	for _, op := range w.Offscreen().Ops() {
		if tx, ok := op.(*paint.TextOp); ok && tx.Color == FieldErrorInk.Get(live) && tx.Transform.F > fr.Min.Y &&
			tx.Transform.F < fr.Max.Y {
			n++
		}
	}
	if n != lines {
		t.Fatalf("the field draws its problem in %d runs, want its %d lines", n, lines)
	}
	f.Problem = ""
	run(60)
	if fr, _ := u.Bounds(f); fr.Size().H > f.size.H+0.5 {
		t.Fatalf("cleared, the field stays %v tall, want %v", fr.Size().H, f.size.H)
	}
}

// Words of another height that come while a problem shows glide the field to their height over several frames, as
// validating while the user types does, and SizeMoved tells of each step; with less motion the field takes it at
// once.
func TestAProblemsNewWordsGlideTheField(t *testing.T) {
	const long = "Something here can't be saved: the name holds a character the server refuses."
	for _, less := range []bool{false, true} {
		th := theme.ScaleText(Light().With(Touch()...), 2)
		if less {
			th = ForLook(Light().With(Touch()...), gunim.SystemLook{TextScale: 2, LessMotion: true})
			// The window sets the program's scale from its theme, for every window after it too.
			t.Cleanup(func() { anim.SetScale(1) })
		}
		f := NewTextField()
		f.Problem = "Too short."
		g := &grab{child: NewPad(Column(f, NewLabel("Field notes")))}
		w := gunimtest.NewWith(t, gunim.WindowOptions{Size: geom.Sz(360, 1400), Root: NewSurface(), Theme: th})
		w.PaintWhenLooked(false)
		gunim.RegisterView(w, "phone", func(struct{}) gunim.Node { return g }, nil)
		if err := w.Client().Mount(gunim.Root, "phone", "phone", struct{}{}); err != nil {
			t.Fatal(err)
		}
		w.TimeByFrames(true)
		height := func() float32 {
			w.Frame(time.Second / 60)
			r, _ := g.ui.Bounds(f)
			return r.Size().H
		}
		for range 30 {
			height()
		}
		short := height()
		f.Problem = long
		first := height()
		heights, moved := make([]float32, 0, 61), false
		heights = append(heights, first)
		for range 60 {
			heights = append(heights, height())
			if f.SizeMoved().H != 0 {
				moved = true
			}
		}
		tall := heights[len(heights)-1]
		if tall < short+10 {
			t.Fatalf("less motion %v: the long words leave the field %v tall, from %v", less, tall, short)
		}
		if less {
			if first != tall {
				t.Fatalf("with less motion, the field went %v, then %v; want %v at once", short, first, tall)
			}
			continue
		}
		if first > short+(tall-short)/2 || heights[5] <= first || !moved {
			t.Fatalf("the field went %v → %v, then %v; want it to glide, with SizeMoved telling (%v)", short, first,
				heights[:8], moved)
		}
	}
}

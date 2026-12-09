package themeedit

import (
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
	"github.com/marrasen/gunim/widget"
)

// drawn lays its child out and keeps the text size the window draws in, frame by frame.
type drawn struct {
	child gunim.Node
	sizes []float32
}

func (d *drawn) Children() []gunim.Node { return []gunim.Node{d.child} }

func (d *drawn) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	d.sizes = append(d.sizes, widget.TextSize.Get(f.Theme))
	s := kids.At(0).Layout(c)
	kids.At(0).Place(geom.Point{})
	return s
}

func (d *drawn) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	kids.At(0).Paint(p)
}

// now returns the text size the window drew in last.
func (d *drawn) now() float32 { return d.sizes[len(d.sizes)-1] }

// sizeStage is an editor with the text size field, in a window that takes every edit, as a program does.
type sizeStage struct {
	e   *Editor
	c   *numberControl
	w   *gunim.Window
	u   *gunim.UI
	run func(int)
	d   *drawn
	// commits counts the times OnCommit ran.
	commits *int
}

// textSizeStage mounts an editor on base with the text size field in a window that takes every edit, as a program
// does, and returns the editor, the field's control, the window, its UI, a way to run frames at 120 Hz, and the sizes
// the window drew in.
func textSizeStage(t *testing.T, base theme.Theme) sizeStage {
	t.Helper()
	commits := new(int)
	e := New(Options{Base: base, Sections: []Section{{Title: "Look", Fields: []Field{TextSizeField}}},
		OnChange: func(th theme.Theme, u *gunim.UI) gunim.Intent { u.UseTheme(th); return nil },
		OnCommit: func(theme.Theme, *gunim.UI) gunim.Intent { *commits++; return nil }})
	d := &drawn{child: e}
	w := gunimtest.New(t, geom.Sz(1200, 800), nil)
	w.PaintWhenLooked(false)
	gunim.RegisterView(w, "ed", func(struct{}) gunim.Node { return d }, nil)
	if err := w.Client().Mount(gunim.Root, "ed", "ed", nil); err != nil {
		t.Fatal(err)
	}
	run := func(n int) {
		for range n {
			w.Frame(time.Second / 120)
		}
	}
	var u *gunim.UI
	gunim.RegisterPatch(w, "ed", func(_ gunim.Node, _ probe, ui *gunim.UI) { u = ui })
	if err := w.Client().Patch("ed", probe{}); err != nil {
		t.Fatal(err)
	}
	run(1)
	u.UseTheme(e.Theme())
	run(240)
	rows := e.chosen[theme.TextScale.Key()]
	if len(rows) != 1 {
		t.Fatalf("the text size has %d rows", len(rows))
	}
	return sizeStage{e: e, c: ctlOf[*numberControl](t, rows[0]), w: w, u: u, run: run, d: d, commits: commits}
}

// Typing 16 over a text size of 15 stores the scale that draws 16, in a theme that shapes its text at 15 and in one
// that leaves the size at its default. The field reads 16 at every frame of the window's glide, the window passes
// no size outside 15 to 16 on the way, typing the 1 included, and lands on 16 exactly. So does 13 over 11, which no
// float32 scale draws through a float32 product.
func TestTheTextSizeFieldShowsPixelsAndStoresTheScale(t *testing.T) {
	for name, tc := range map[string]struct {
		base   theme.Theme
		typed  string
		want   float32
		before string
	}{
		"shaped at 15": {widget.Dark().With(theme.Set(widget.TextSize, 15)), "16", 16, "15"},
		"default 14":   {widget.Dark(), "16", 16, "14"},
		"shaped at 11": {widget.Dark().With(theme.Set(widget.TextSize, 11)), "13", 13, "11"},
	} {
		t.Run(name, func(t *testing.T) {
			st := textSizeStage(t, tc.base)
			e, c, w, u, run, d := st.e, st.c, st.w, st.u, st.run, st.d
			was, want := widget.TextSize.In(tc.base), tc.want
			if d.now() != was {
				t.Fatalf("the window starts at %v, want %v", d.now(), was)
			}
			if c.field.Value() != float64(was) || c.field.Suffix != " px" || c.slider.Value() != was {
				t.Fatalf("the field reads %v%q and the slider %v, want %v px", c.field.Value(), c.field.Suffix,
					c.slider.Value(), was)
			}
			if got := c.field.Text(); got != tc.before {
				t.Fatalf("the field writes %q, want %q", got, tc.before)
			}

			u.Focus(c.field)
			run(1)
			for range 2 {
				w.Input(input.KeyPress{Key: input.KeyBackspace})
			}
			run(1)
			from := len(d.sizes)
			for _, r := range tc.typed {
				w.Input(input.TextInput{Text: string(r)})
				run(1)
			}
			key(w, run, input.KeyEnter, 0)

			scale, ok := e.Overrides().Value(theme.TextScale.Key())
			if !ok || e.Overrides().Has(widget.TextSize.Key()) {
				t.Fatalf("the overrides are %v, want the text scale alone", e.Overrides().Keys())
			}
			if got := widget.TextSize.In(e.Theme()); got != want {
				t.Fatalf("a scale of %v draws %v, want %v", scale, got, want)
			}
			last := d.sizes[from]
			for i := range 240 {
				run(1)
				got := d.now()
				if got < last || got > want {
					t.Fatalf("frame %d: the window went from %v to %v", i, last, got)
				}
				last = got
				if c.field.Value() != float64(want) || c.field.Text() != tc.typed || c.slider.Value() != want {
					t.Fatalf("frame %d: the field reads %q, the slider %v", i, c.field.Text(), c.slider.Value())
				}
			}
			for i, s := range d.sizes[from:] {
				if s < was || s > want {
					t.Fatalf("frame %d after typing: the window drew %v", i, s)
				}
			}
			if last != want {
				t.Fatalf("the window lands on %v, want %v", last, want)
			}
		})
	}
}

// The field shows what the theme draws as the other values change: the size the theme shapes text at, a new base,
// and a reset. The token's own row in All values keeps its own name.
func TestTheTextSizeFieldFollowsTheTheme(t *testing.T) {
	st := textSizeStage(t, widget.Dark().With(theme.Set(widget.TextSize, 15)))
	e, c, u, run, d := st.e, st.c, st.u, st.run, st.d
	shows := func(want float32) {
		t.Helper()
		if got := widget.TextSize.In(e.Theme()); got != want {
			t.Fatalf("the theme draws %v, want %v", got, want)
		}
		if c.field.Value() != float64(want) || c.slider.Value() != want {
			t.Fatalf("the field reads %v and the slider %v, want %v", c.field.Value(), c.slider.Value(), want)
		}
	}
	c.slider.SetValue(17.5, u)
	c.slider.OnChange(17.5, u)
	c.slider.OnCommit(17.5, u)
	shows(17.5)
	if c.field.Text() != "17.5" {
		t.Fatalf("the field writes %q", c.field.Text())
	}
	run(240)
	if d.now() != 17.5 {
		t.Fatalf("the window draws %v", d.now())
	}

	// The size the theme shapes text at changes under the scale: 18 at 17.5/15 is 21.
	if err := e.Set(widget.TextSize.Key(), float32(18), true, u); err != nil {
		t.Fatal(err)
	}
	shows(21)
	if err := e.Set(widget.TextSize.Key(), float32(15), true, u); err != nil {
		t.Fatal(err)
	}
	shows(17.5)

	// A new base that shapes at 12: the same scale draws 14.
	e.SetBase(widget.Light().With(theme.Set(widget.TextSize, 12)), u)
	e.Reset(widget.TextSize.Key(), u)
	shows(14)

	e.Reset(theme.TextScale.Key(), u)
	shows(12)
	if e.chosen[theme.TextScale.Key()][0].changed {
		t.Fatal("a reset text size still shows as changed")
	}
	if got := e.label(theme.TextScale.Key()); got == TextSizeField.Label {
		t.Fatalf("the text scale's own row is named %q", got)
	}
}

// Going into the field and out again, Enter on it unchanged, and a number held past the range then taken back by
// Escape or by emptying the field all change nothing: the overrides stay empty and OnCommit never runs. The themes
// draw sizes the field writes rounded, as 14.984375 for "15".
func TestTheTextSizeFieldLeftUnchangedChangesNothing(t *testing.T) {
	for name, base := range map[string]theme.Theme{
		"scale 1.07":   theme.ScaleText(widget.Dark(), 1.07),
		"scale 1.15":   theme.ScaleText(widget.Dark(), 1.15),
		"shaped 14.98": widget.Dark().With(theme.Set(widget.TextSize, 14.98)),
	} {
		t.Run(name, func(t *testing.T) {
			st := textSizeStage(t, base)
			e, c, w, u, run := st.e, st.c, st.w, st.u, st.run
			drawn := widget.TextSize.In(base)
			unchanged := func(step string) {
				t.Helper()
				run(1)
				if e.Overrides().Len() != 0 || *st.commits != 0 {
					t.Fatalf("%s: the overrides are %v and OnCommit ran %d times", step, e.Overrides().Keys(), *st.commits)
				}
				if step != "typing 1" && c.field.Value() != float64(drawn) {
					t.Fatalf("%s: the field holds %v, want %v", step, c.field.Value(), drawn)
				}
			}
			u.Focus(c.field)
			unchanged("focus")
			if err := w.Client().Focus(""); err != nil {
				t.Fatal(err)
			}
			unchanged("leave")
			u.Focus(c.field)
			key(w, run, input.KeyEnter, 0)
			unchanged("Enter")

			for _, back := range []func(){
				func() { key(w, run, input.KeyEscape, 0) },
				func() {
					key(w, run, input.KeyBackspace, 0)
					if err := w.Client().Focus(""); err != nil {
						t.Fatal(err)
					}
				},
			} {
				u.Focus(c.field)
				run(1)
				// The 1 goes over the whole number, selected.
				key(w, run, input.KeyA, input.ModControl)
				w.Input(input.TextInput{Text: "1"})
				run(1)
				unchanged("typing 1")
				back()
				unchanged("taking the 1 back")
			}
		})
	}
}

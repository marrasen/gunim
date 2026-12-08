package widget

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// formTheme is an app's dark theme with a field 34 px high, taller than a control, as the audit's specimen sets.
func formTheme(entries ...theme.Entry) theme.Theme {
	return Dark().With(append([]theme.Entry{theme.Set(FieldHeight, 34), theme.Set(TextSize, 13)}, entries...)...)
}

// mid is the middle of n's box, down, as the last frame drew it.
func mid(t *testing.T, u *gunim.UI, n gunim.Node) float32 {
	t.Helper()
	r, ok := u.Bounds(n)
	if !ok {
		t.Fatalf("the %T does not show", n)
	}
	return r.Center().Y
}

// A label beside a field with a message under it stands at the middle of the field, not of a shorter control, and a
// label beside an area at the middle of a field's height from its top: level with the area's first line.
func TestAFormLabelStandsAtTheMiddleOfATallRowsField(t *testing.T) {
	email, port := NewTextField(), NewTextField()
	areaField := NewTextArea()
	areaField.Rows = 3
	why := NewLabel("Enter a whole address.")
	form := NewForm().
		Add("Name", NewTextField()).
		Add("Email", Column(email, why)).
		Add("Port", Column(port, NewLabel("Between 1024 and 65535."))).
		Add("Notes", areaField)
	w, run := stageLook(t, &frame{child: form, size: geom.Sz(470, 400)}, formTheme(), 1)
	run(10)
	u := stageUI(t, w, run)
	for i, f := range []gunim.Node{email, port} {
		if d := mid(t, u, form.rows[i+1].label) - mid(t, u, f); d < -0.5 || d > 0.5 {
			t.Errorf("row %d: the label stands %v off its field's middle", i+1, d)
		}
	}
	top, ok := u.Bounds(areaField)
	if !ok {
		t.Fatal("the area does not show")
	}
	if d := mid(t, u, form.rows[3].label) - (top.Min.Y + 17); d < -0.5 || d > 0.5 {
		t.Errorf("the label beside the area stands %v off the middle of its first field's height", d)
	}
}

// The labels' ink, face, size, alignment and the two gaps are tokens of their own, which follow the shared ones until
// a theme sets them.
func TestAFormsLabelsFollowTheirTokens(t *testing.T) {
	medium := MediumFont.Default()
	quiet := color.NRGBA{R: 0xa2, G: 0xa8, B: 0xb5, A: 0xff}
	cases := []struct {
		name      string
		th        theme.Theme
		ink       color.NRGBA
		face      *text.Face
		size      float32
		end       bool
		row, side float32
	}{
		{"default", formTheme(), Ink.Default(), Font.Default(), 13, false, 12, 12},
		{"one gap", formTheme(theme.Set(FormGap, 20)), Ink.Default(), Font.Default(), 13, false, 20, 20},
		{"own", formTheme(theme.Set(FormGap, 20), theme.Set(FormRowGap, 14), theme.Set(FormLabelGap, 16),
			theme.Set(FormLabelInk, quiet), theme.Set(FormLabelFont, medium), theme.Set(FormLabelSize, 12),
			theme.Set(FormLabelAlign, text.AlignEnd)), quiet, medium, 12, true, 14, 16},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a, b := NewTextField(), NewTextField()
			form := NewForm().Add("Name", a).Add("Email address", b)
			w, run := stageLook(t, &frame{child: form, size: geom.Sz(470, 400)}, c.th, 1)
			run(10)
			u := stageUI(t, w, run)
			th := theme.NewLive(c.th)
			fr := gunim.Frame{Theme: th, Scale: 1}
			for _, r := range form.rows {
				if got := r.label.color(th); got != c.ink {
					t.Errorf("%q is in %v, want %v", r.label.Text, got, c.ink)
				}
				if got := r.label.faceIn(th); got != c.face {
					t.Errorf("%q is set in face %p, want %p", r.label.Text, got, c.face)
				}
				if got := r.label.style(fr).Size; got != c.size {
					t.Errorf("%q is %v px, want %v", r.label.Text, got, c.size)
				}
			}
			name, long := form.rows[0], form.rows[1]
			if c.end && name.labelRight != long.labelRight || !c.end && name.labelLeft != 0 {
				t.Errorf("the labels stand from %v to %v and %v to %v, want aligned at the %s",
					name.labelLeft, name.labelRight, long.labelLeft, long.labelRight, map[bool]string{true: "end", false: "start"}[c.end])
			}
			if side := name.fieldLeft - long.labelRight; abs32(side-c.side) > 0.01 {
				t.Errorf("the label gap is %v, want %v", side, c.side)
			}
			ra, _ := u.Bounds(a)
			rb, _ := u.Bounds(b)
			if row := rb.Min.Y - ra.Max.Y; abs32(row-c.row) > 0.01 {
				t.Errorf("the row gap is %v, want %v", row, c.row)
			}
		})
	}
}

// In an app's light theme that sets only the base colours, the labels are in its Ink: none of the dark theme's
// shows.
func TestAFormsLabelsFollowALightThemesInk(t *testing.T) {
	th := cream()
	if th.Has(FormLabelInk.Key()) {
		t.Fatal("the cream theme sets the label's ink")
	}
	form := NewForm().Add("Name", NewTextField())
	w, run := stageLook(t, &frame{child: form, size: geom.Sz(470, 200)}, th, 1)
	run(10)
	_, inks, _ := colorsIn(w.Offscreen().Ops())
	if want := Ink.Get(theme.NewLive(th)); !inks[want] || inks[FormLabelInk.Default()] {
		t.Fatalf("the form drew text in %v, want its label in the theme's ink %v", inks, want)
	}
}

// The labels' size follows the user's text size, with an app theme that sets TextSize, and with one that sets the
// labels' own size.
func TestAFormsLabelsScaleWithTheText(t *testing.T) {
	for _, c := range []struct {
		name string
		th   theme.Theme
		want float32
	}{
		{"text size", formTheme(), 13 * 1.5},
		{"own size", formTheme(theme.Set(FormLabelSize, 12)), 12 * 1.5},
	} {
		th := theme.NewLive(theme.ScaleText(c.th, 1.5))
		l := NewForm().Add("Name", NewTextField()).rows[0].label
		if got := l.style(gunim.Frame{Theme: th, Scale: 1}).Size; abs32(got-c.want) > 0.01 {
			t.Errorf("%s at text 1.5: the label is %v px, want %v", c.name, got, c.want)
		}
	}
}

// A field in the middle of a form that removes itself keeps every other label beside its own field on every frame:
// through its exit, the frame it leaves and the rows' glide up. Its label goes with it, and the rows under it glide
// into its place, never jumping there.
func TestAFormsMiddleFieldLeavesAndTheOthersKeepTheirLabels(t *testing.T) {
	name, port, notes := NewTextField(), NewTextField(), NewTextField()
	l := newLeaver()
	form := NewForm().Add("Name", name).Add("Leaves", l).Add("Port", port).Add("Notes", notes)
	gone := form.rows[1].label
	w, run := stageLook(t, &frame{child: form, size: geom.Sz(470, 400)}, formTheme(), 1)
	run(30)
	u := stageUI(t, w, run)
	type pair struct {
		label *Label
		field gunim.Node
	}
	pairs := []pair{{form.rows[0].label, name}, {form.rows[2].label, port}, {form.rows[3].label, notes}}
	// The offset of each label from its field, settled.
	offset := map[gunim.Node]geom.Point{}
	for _, p := range pairs {
		lr, _ := u.Bounds(p.label)
		fr, _ := u.Bounds(p.field)
		offset[p.field] = lr.Min.Sub(fr.Min)
	}
	portTop, _ := u.Bounds(port)
	leaverTop, _ := u.Bounds(l)
	labelX := func() float32 { r, _ := u.Bounds(pairs[0].label); return r.Min.X }()
	fieldX := func() float32 { r, _ := u.Bounds(name); return r.Min.X }()
	check := func(when string) {
		t.Helper()
		first, _ := u.Bounds(name)
		defer func() { fieldX = first.Min.X }()
		for _, p := range pairs {
			lr, lok := u.Bounds(p.label)
			fr, fok := u.Bounds(p.field)
			if !lok || !fok {
				t.Fatalf("%s: %q or its field does not show", when, p.label.Text)
			}
			if d := lr.Min.Sub(fr.Min).Sub(offset[p.field]); abs32(d.Y) > 0.01 || lr.Min.X != labelX {
				t.Fatalf("%s: %q stands %v off its field, at x %v", when, p.label.Text, d.Y, lr.Min.X)
			}
			// The column narrows as the widest label leaves: the fields glide left with its edge, all in one line.
			if fr.Min.X > fieldX+0.5 || fr.Min.X < fieldX-3 || fr.Min.X != first.Min.X {
				t.Fatalf("%s: the field of %q went from x %v to %v, beside the first field at %v", when, p.label.Text,
					fieldX, fr.Min.X, first.Min.X)
			}
			if got := form.AccessName(p.field); got != p.label.Text {
				t.Fatalf("%s: the field of %q is called %q", when, p.label.Text, got)
			}
		}
	}
	if !u.Focus(l) {
		t.Fatal("the leaver takes no focus")
	}
	run(1)
	w.Input(input.KeyPress{Key: input.KeyEnter})
	last, left := portTop.Min.Y, -1
	for i := range 120 {
		run(1)
		check(fmt.Sprintf("frame %d", i))
		at, _ := u.Bounds(port)
		// It rises, past its place by no more than a spring's settle.
		if at.Min.Y > last+0.5 || at.Min.Y > portTop.Min.Y || at.Min.Y < leaverTop.Min.Y-1 {
			t.Fatalf("frame %d: the port row went from %v to %v, out of %v to %v", i, last, at.Min.Y,
				portTop.Min.Y, leaverTop.Min.Y)
		}
		if _, ok := u.Bounds(l); !ok && left < 0 {
			left = i
			if _, ok := u.Bounds(gone); ok {
				t.Fatalf("frame %d: the leaver has left and its label still shows", i)
			}
			if at.Min.Y != portTop.Min.Y {
				t.Fatalf("frame %d: the port row moved to %v the frame the leaver left, want it at %v first", i,
					at.Min.Y, portTop.Min.Y)
			}
		}
		if left >= 0 && i == left+2 && (at.Min.Y >= portTop.Min.Y || at.Min.Y <= leaverTop.Min.Y) {
			t.Fatalf("two frames after the leaver left, the port row is at %v, want on its way from %v to %v",
				at.Min.Y, portTop.Min.Y, leaverTop.Min.Y)
		}
		last = at.Min.Y
	}
	if left < 0 {
		t.Fatal("two seconds after Enter the leaver is still drawn")
	}
	if at, _ := u.Bounds(port); abs32(at.Min.Y-leaverTop.Min.Y) > 0.01 {
		t.Fatalf("settled, the port row is at %v, want at the leaver's place %v", at.Min.Y, leaverTop.Min.Y)
	}
	if len(form.rows) != 3 || len(form.Focusables()) != 3 {
		t.Fatalf("the form keeps %d rows and %d fields, want 3 and 3", len(form.rows), len(form.Focusables()))
	}
	if _, ok := u.Bounds(gone); ok {
		t.Fatal("settled, the leaver's label still shows")
	}
}

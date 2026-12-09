package widget

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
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
		if d := mid(t, u, form.allRows()[i+1].label) - mid(t, u, f); d < -0.5 || d > 0.5 {
			t.Errorf("row %d: the label stands %v off its field's middle", i+1, d)
		}
	}
	top, ok := u.Bounds(areaField)
	if !ok {
		t.Fatal("the area does not show")
	}
	if d := mid(t, u, form.allRows()[3].label) - (top.Min.Y + 17); d < -0.5 || d > 0.5 {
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
			for _, r := range form.allRows() {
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
			name, long := form.allRows()[0], form.allRows()[1]
			// Labels stand on whole pixels, so their ends line up to within half of one.
			if c.end && abs32(name.labelRight-long.labelRight) > 0.5 || !c.end && name.labelLeft != 0 {
				t.Errorf("the labels stand from %v to %v and %v to %v, want aligned at the %s",
					name.labelLeft, name.labelRight, long.labelLeft, long.labelRight, map[bool]string{true: "end", false: "start"}[c.end])
			}
			// The fields stand on whole pixels, so the gap is the token rounded.
			if side := name.fieldLeft - long.labelRight; abs32(side-c.side) > 0.5 {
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
		l := NewForm().Add("Name", NewTextField()).allRows()[0].label
		if got := l.style(gunim.Frame{Theme: th, Scale: 1}).Size; abs32(got-c.want) > 0.01 {
			t.Errorf("%s at text 1.5: the label is %v px, want %v", c.name, got, c.want)
		}
	}
}

// Fields in the middle of a form that remove themselves keep every other label beside its own field on every frame,
// at zoom 1 and 1.5: through their exit, the frame they leave and the rows' glide up. Each leaving label fades with
// its field and goes with it, and the rows under them glide into their places, never jumping there, to where a form
// built without them stands them.
func TestAFormsMiddleFieldsLeaveAndTheOthersKeepTheirLabels(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		for _, two := range []bool{false, true} {
			t.Run(fmt.Sprintf("zoom %v, two %v", zoom, two), func(t *testing.T) { formRowsLeave(t, zoom, two) })
		}
	}
}

func formRowsLeave(t *testing.T, zoom float32, two bool) {
	name, port, notes := NewTextField(), NewTextField(), NewTextField()
	l1, l2 := newLeaver(), newLeaver()
	form := NewForm().Add("Name", name).Add("Leaves", l1).Add("Port", port).Add("Goes too", l2).Add("Notes", notes)
	leavers := []*leaver{l1}
	if two {
		leavers = append(leavers, l2)
	}
	gone := []*Label{form.allRows()[1].label, form.allRows()[3].label}[:len(leavers)]
	w, run := stageLook(t, &frame{child: form, size: geom.Sz(470, 400)}, formTheme(), zoom)
	run(30)
	u := stageUI(t, w, run)
	th := theme.NewLive(formTheme())
	type pair struct {
		label *Label
		field gunim.Node
	}
	pairs := []pair{{form.allRows()[0].label, name}, {form.allRows()[2].label, port}, {form.allRows()[4].label, notes}}
	if !two {
		pairs = append(pairs, pair{form.allRows()[3].label, l2})
	}
	// The offset of each label from its field, settled.
	offset := map[gunim.Node]geom.Point{}
	for _, p := range pairs {
		lr, _ := u.Bounds(p.label)
		fr, _ := u.Bounds(p.field)
		offset[p.field] = lr.Min.Sub(fr.Min)
	}
	// Where the rows end: where a form built without the leavers stands them.
	want := map[gunim.Node]float32{}
	var wantX float32
	{
		stand := map[gunim.Node]gunim.Node{}
		for _, p := range pairs {
			stand[p.field] = NewTextField()
			if p.field == gunim.Node(l2) {
				stand[p.field] = newLeaver()
			}
		}
		// The rows in the form's order: Name, Port, Goes too where it stays, and Notes.
		rest := NewForm()
		for _, r := range form.allRows() {
			if s, ok := stand[r.field]; ok {
				rest.Add(r.label.Text, s)
			}
		}
		rw, rrun := stageLook(t, &frame{child: rest, size: geom.Sz(470, 400)}, formTheme(), zoom)
		rrun(30)
		ru := stageUI(t, rw, rrun)
		for field, s := range stand {
			r, _ := ru.Bounds(s)
			want[field] = r.Min.Y
			wantX = r.Min.X
		}
	}
	portTop, _ := u.Bounds(port)
	labelX := func() float32 { r, _ := u.Bounds(pairs[0].label); return r.Min.X }()
	fieldX := func() float32 { r, _ := u.Bounds(name); return r.Min.X }()
	// The column's edge glides there, no more than half the way in a frame.
	step := max((fieldX-wantX)/2, 0.5)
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
			if fr.Min.X > fieldX+0.5 || fr.Min.X < fieldX-step || fr.Min.X != first.Min.X {
				t.Fatalf("%s: the field of %q went from x %v to %v, beside the first field at %v", when, p.label.Text,
					fieldX, fr.Min.X, first.Min.X)
			}
			if got := form.parts[0].AccessName(p.field); got != p.label.Text {
				t.Fatalf("%s: the field of %q is called %q", when, p.label.Text, got)
			}
			if a := p.label.color(th).A; a != 0xff {
				t.Fatalf("%s: %q fades to alpha %d", when, p.label.Text, a)
			}
		}
	}
	do(t, w, func(u *gunim.UI) {
		for _, l := range leavers {
			u.Remove(l)
		}
	})
	last, left, ink := portTop.Min.Y, -1, uint8(0xff)
	for i := range 120 {
		run(1)
		check(fmt.Sprintf("frame %d", i))
		at, _ := u.Bounds(port)
		// It rises, past its place by no more than a spring's settle.
		if at.Min.Y > last+0.5 || at.Min.Y > portTop.Min.Y || at.Min.Y < want[port]-1 {
			t.Fatalf("frame %d: the port row went from %v to %v, out of %v to %v", i, last, at.Min.Y,
				portTop.Min.Y, want[port])
		}
		_, there := u.Bounds(l1)
		if there {
			// The leaving label fades with its field.
			a := gone[0].color(th).A
			if a > ink {
				t.Fatalf("frame %d: the leaving label went from alpha %d to %d", i, ink, a)
			}
			ink = a
		}
		if !there && left < 0 {
			left = i
			if ink == 0xff {
				t.Fatalf("frame %d: the leaving label stayed whole through its field's exit", i)
			}
			for _, g := range gone {
				if _, ok := u.Bounds(g); ok {
					t.Fatalf("frame %d: the leaver has left and %q still shows", i, g.Text)
				}
			}
			if at.Min.Y != portTop.Min.Y {
				t.Fatalf("frame %d: the port row moved to %v the frame the leaver left, want it at %v first", i,
					at.Min.Y, portTop.Min.Y)
			}
		}
		if left >= 0 && i == left+2 && (at.Min.Y >= portTop.Min.Y || at.Min.Y <= want[port]) {
			t.Fatalf("two frames after the leaver left, the port row is at %v, want on its way from %v to %v",
				at.Min.Y, portTop.Min.Y, want[port])
		}
		last = at.Min.Y
	}
	if left < 0 {
		t.Fatal("two seconds after the leavers went, they are still drawn")
	}
	for _, p := range pairs {
		if at, _ := u.Bounds(p.field); abs32(at.Min.Y-want[p.field]) > 0.01 {
			t.Fatalf("settled, the %q row is at %v, want %v as a form without the leavers stands it", p.label.Text,
				at.Min.Y, want[p.field])
		}
	}
	if len(form.allRows()) != len(pairs) || len(form.Focusables()) != len(pairs) {
		t.Fatalf("the form keeps %d rows and %d fields, want %d", len(form.allRows()), len(form.Focusables()), len(pairs))
	}
	for _, g := range gone {
		if _, ok := u.Bounds(g); ok {
			t.Fatalf("settled, %q still shows", g.Text)
		}
	}
}

// A row added once the form is laid out would never show: Add says so at once.
func TestAFormRefusesARowAfterItIsMounted(t *testing.T) {
	form := NewForm().Add("Name", NewTextField())
	_, run := stage(t, &frame{child: form, size: geom.Sz(470, 200)})
	run(2)
	defer func() {
		if recover() == nil {
			t.Fatal("Add after the form was mounted went by quietly")
		}
	}()
	form.Add("Late", NewTextField())
}

// A contrast theme turns the labels' ink to its window text, over an app's own label ink.
func TestAFormsLabelsTakeAContrastThemesText(t *testing.T) {
	app := formTheme(theme.Set(FormLabelInk, color.NRGBA{R: 0x70, G: 0x70, B: 0x70, A: 0xff}))
	th := theme.NewLive(ForLook(app, gunim.SystemLook{TextScale: 1, Contrast: &desertContrast}))
	l := NewForm().Add("Name", NewTextField()).allRows()[0].label
	if got := l.color(th); got != desertContrast.WindowText {
		t.Fatalf("under a contrast theme the label is in %v, want the window text %v", got, desertContrast.WindowText)
	}
}

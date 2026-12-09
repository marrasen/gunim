package widget

import (
	"fmt"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
)

// partsStage is marrdaw's General settings as one form of two parts, between two buttons, in an offscreen window.
type partsStage struct {
	w             *gunim.Window
	run           func(int)
	u             *gunim.UI
	form          *Form
	sharing       *FormPart
	start         *FormPart
	name          *TextField
	colour        *Checkbox
	open          *Dropdown
	quiet, splash *Checkbox
	before, after *Button
}

func stageParts(t *testing.T, shut bool) *partsStage {
	t.Helper()
	st := &partsStage{name: NewTextField(), colour: NewCheckbox("Teal"), open: NewDropdown(Labels("The demo song", "A new song")),
		quiet: NewCheckbox("Quiet logo"), splash: NewCheckbox("Splash on start"),
		before: NewButton("Before"), after: NewButton("After")}
	st.quiet.Detail = "The logo at the top left doesn't animate: no wave, no thumbs up."
	st.form = NewForm()
	st.sharing = st.form.Part("Sharing").Add("Your name", st.name).Add("Your colour", st.colour)
	st.start = st.form.Part("Start").Add("On start, open", st.open).Add("Logo", Column(st.quiet, st.splash))
	if shut {
		st.sharing.SetOpen(false, nil)
	}
	st.w, st.run = stage(t, &frame{child: Column(st.before, st.form, st.after), size: geom.Sz(560, 560)})
	st.run(2)
	st.u = stageUI(t, st.w, st.run)
	return st
}

// at is where n was last drawn.
func (st *partsStage) at(t *testing.T, n gunim.Node) geom.Rect {
	t.Helper()
	r, ok := st.u.Bounds(n)
	if !ok {
		t.Fatalf("%T is not drawn", n)
	}
	return r
}

type partOpen struct{ open bool }

// setOpen opens or shuts the sharing part as the program does.
func (st *partsStage) setOpen(t *testing.T, open bool) {
	t.Helper()
	gunim.RegisterPatch(st.w, "stage", func(_ gunim.Node, p partOpen, u *gunim.UI) { st.sharing.SetOpen(p.open, u) })
	if err := st.w.Client().Patch("stage", partOpen{open}); err != nil {
		t.Fatal(err)
	}
}

// Two headed parts of one form share one column of labels: every label starts at the form's left, and every field
// one label gap past the widest label of either part. Each heading stands across the form in bold, the second under a
// 1 px rule, with the part gap above and below the rule and the heading gap under each heading (gunim#723).
func TestAFormsPartsShareOneLabelColumn(t *testing.T) {
	st := stageParts(t, false)
	formBox := st.at(t, st.form)
	rows := st.form.allRows()
	widest := float32(0)
	for _, r := range rows {
		widest = max(widest, r.labelRight)
	}
	fieldX := st.at(t, rows[0].field).Min.X
	for _, r := range rows {
		if lx := st.at(t, r.label).Min.X; lx != formBox.Min.X {
			t.Errorf("%q starts at x %v, want the form's left %v", r.label.Text, lx, formBox.Min.X)
		}
		if fx := st.at(t, r.field).Min.X; fx != fieldX {
			t.Errorf("the field of %q starts at x %v, want %v as the first part's", r.label.Text, fx, fieldX)
		}
	}
	if gap := fieldX - formBox.Min.X - widest; abs32(gap-FormLabelGap.Default()) > 0.5 {
		t.Errorf("the fields start %v past the widest label, want the label gap %v", gap, FormLabelGap.Default())
	}
	sharing, start := st.sharing.heading, st.start.heading
	if top := st.at(t, sharing).Min.Y; top != formBox.Min.Y {
		t.Errorf("the first heading stands at %v, want the form's top %v", top, formBox.Min.Y)
	}
	if st.sharing.rule != 0 || st.start.rule != 1 {
		t.Errorf("rules over the headings: %v and %v, want only over the second", st.sharing.rule, st.start.rule)
	}
	if face := sharing.faceIn(nil); face != boldIn(nil) {
		t.Error("a heading is set in another face than the bold")
	}
	gap := FormHeadingGap.Default()
	if d := st.at(t, st.name).Min.Y - st.at(t, sharing).Max.Y; abs32(d-gap) > 1 {
		t.Errorf("the first row stands %v under its heading, want the heading gap %v", d, gap)
	}
	startBox := st.at(t, st.start)
	var rule *paint.RRectOp
	for _, r := range rrects(painted(st.start, startBox.Size())) {
		if r.Rect.Size().H == 1 && r.Rect.Size().W == formBox.Size().W {
			rule = r
		}
	}
	if rule == nil {
		t.Fatal("the second part paints no rule across the form")
	}
	ruleY := startBox.Min.Y + rule.Rect.Min.Y
	part := FormPartGap.Default()
	lastBottom := st.at(t, rows[1].field).Max.Y
	if d := ruleY - lastBottom; abs32(d-part) > 1 {
		t.Errorf("the rule stands %v under the first part's last row, want the part gap %v", d, part)
	}
	if d := st.at(t, start).Min.Y - (ruleY + 1); abs32(d-part) > 1 {
		t.Errorf("the second heading stands %v under the rule, want the part gap %v", d, part)
	}
	if got := st.form.Parts(); len(got) != 2 || got[0] != st.sharing || got[0].Title() != "Sharing" {
		t.Errorf("the form's parts are %v, want Sharing and Start", got)
	}
}

// startRule returns the rule the second part paints over its heading, in the window, and false where it paints none.
func (st *partsStage) startRule(t *testing.T) (*paint.RRectOp, bool) {
	t.Helper()
	box := st.at(t, st.start)
	for _, r := range rrects(painted(st.start, box.Size())) {
		if r.Rect.Size().H == 1 && r.Rect.Size().W == box.Size().W {
			out := *r
			out.Rect = out.Rect.Add(box.Min)
			return &out, true
		}
	}
	return nil, false
}

// A part shut glides shut and open again: on every frame the part under it, the form's end and the button after the
// form move with it, by no more than a share of the way, and a turn mid-glide starts from where it stands. The rule
// over the second heading and its gaps glide away with the first part, so the second heading ends at the form's top
// with no rule, and they glide back as it opens.
func TestAFormPartGlidesShutAndOpenAndWhatIsUnderMovesWithIt(t *testing.T) {
	st := stageParts(t, false)
	top := st.at(t, st.form).Min.Y
	full := st.sharing.full
	band := 2*FormPartGap.Default() + 1
	afterGap := st.at(t, st.after).Min.Y - st.at(t, st.form).Max.Y
	base := st.start.base
	check := func(when string, last float32) float32 {
		t.Helper()
		shown := st.sharing.shown()
		form := st.at(t, st.form)
		if d := st.at(t, st.after).Min.Y - form.Max.Y; abs32(d-afterGap) > 0.01 {
			t.Fatalf("%s: the button after stands %v under the form, want %v", when, d, afterGap)
		}
		if d := st.at(t, st.start).Min.Y - (top + full*shown); abs32(d) > 1 {
			t.Fatalf("%s: the second part stands %v off the first's end, %v shown", when, d, shown)
		}
		if d := st.at(t, st.start.heading).Min.Y - (top + (full+band)*shown); abs32(d) > 1 {
			t.Fatalf("%s: the second heading stands %v off the first part's end and the rule's band, %v shown", when,
				d, shown)
		}
		rule, ok := st.startRule(t)
		switch {
		case shown > 0.001 && !ok:
			t.Fatalf("%s: the rule is gone with the first part %v shown", when, shown)
		case shown <= 0.001 && ok:
			t.Fatalf("%s: the first part is shut and the rule still shows, at %v", when, rule.Rect.Min.Y)
		case ok:
			if d := rule.Rect.Min.Y - (top + (full+FormPartGap.Default())*shown); abs32(d) > 1 {
				t.Fatalf("%s: the rule stands %v off its place, %v shown", when, d, shown)
			}
			if a, want := float32(rule.Fill.Solid.A), float32(FormRule.Default().A)*shown; abs32(a-want) > 1 {
				t.Fatalf("%s: the rule's alpha is %v, %v shown, want %v", when, a, shown, want)
			}
		}
		if h, want := form.Size().H, (full+band)*shown+base; abs32(h-want) > 1 {
			t.Fatalf("%s: the form is %v high, %v shown, want %v", when, h, shown, want)
		}
		if last >= 0 && abs32(form.Size().H-last) > 0.35*full {
			t.Fatalf("%s: the form jumped from %v to %v high", when, last, form.Size().H)
		}
		return form.Size().H
	}
	st.setOpen(t, false)
	last := check("before the shut", -1)
	between := false
	for i := range 90 {
		st.run(1)
		last = check(fmt.Sprintf("frame %d of the shut", i), last)
		if s := st.sharing.shown(); s > 0.05 && s < 0.95 {
			between = true
		}
	}
	if !between || st.sharing.shown() != 0 {
		t.Fatalf("the part never stood half shut, or ended %v shown", st.sharing.shown())
	}
	if _, ok := st.u.Bounds(st.name); ok {
		t.Fatal("a field of the part shut is still drawn")
	}
	st.setOpen(t, true)
	for i := range 6 {
		st.run(1)
		last = check(fmt.Sprintf("frame %d of the opening", i), last)
	}
	st.setOpen(t, false)
	for i := range 90 {
		st.run(1)
		last = check(fmt.Sprintf("frame %d of the shut that turned it", i), last)
	}
	st.setOpen(t, true)
	for i := range 90 {
		st.run(1)
		last = check(fmt.Sprintf("frame %d of the opening", i), last)
	}
	if formH := full + band + base; st.sharing.shown() != 1 || last != formH {
		t.Fatalf("open again, the part is %v shown and the form %v high, want 1 and %v", st.sharing.shown(), last, formH)
	}
}

// A part shut before the form is mounted takes no room from the first frame: the second part's heading stands at the
// form's top, with no rule and no gaps over it, and the form is as tall as the second part alone.
func TestAFormPartMadeShutTakesNoRoom(t *testing.T) {
	st := stageParts(t, true)
	form := st.at(t, st.form)
	if top := st.at(t, st.start).Min.Y; top != form.Min.Y {
		t.Fatalf("the second part stands at %v, want the form's top %v", top, form.Min.Y)
	}
	if top := st.at(t, st.start.heading).Min.Y; top != form.Min.Y {
		t.Fatalf("the second heading stands %v under the form's top, want at it", top-form.Min.Y)
	}
	if rule, ok := st.startRule(t); ok {
		t.Fatalf("a rule stands at %v over the second heading, with nothing above it", rule.Rect.Min.Y-form.Min.Y)
	}
	if h := form.Size().H; h != st.start.full || st.start.full != st.start.base {
		t.Fatalf("the form is %v high, want the second part's %v alone", h, st.start.base)
	}
	if _, ok := st.u.Bounds(st.name); ok {
		t.Fatal("a field of the part made shut is drawn")
	}
	if st.sharing.Open() || !st.start.Open() {
		t.Fatal("the parts say they are open the wrong way round")
	}
}

// Tab goes through the fields in the order they read, part by part; a part shut is passed by, and the keyboard in a
// part as it shuts goes to the control before it.
func TestTabGoesThroughAFormsPartsInOrderAndPassesAShutPartBy(t *testing.T) {
	st := stageParts(t, false)
	st.u.Focus(st.before)
	st.run(1)
	for _, want := range []gunim.Node{st.name, st.colour, st.open, st.quiet, st.splash, st.after} {
		tab(st.w, st.run, 0)
		if got := st.u.Focused(); got != want {
			t.Fatalf("Tab went to %T, want %T", got, want)
		}
	}
	st.u.Focus(st.name)
	st.run(1)
	st.setOpen(t, false)
	for i := range 40 {
		st.run(1)
		if got := st.u.Focused(); got != gunim.Node(st.before) {
			t.Fatalf("frame %d of the shut: the keyboard is on %T, want the button before the form", i, got)
		}
	}
	tab(st.w, st.run, 0)
	if got := st.u.Focused(); got != gunim.Node(st.open) {
		t.Fatalf("Tab past a part shut went to %T, want the second part's dropdown", got)
	}
	// The fields that take the keyboard themselves: the dropdown, and not the column of checkboxes.
	if got := st.form.Focusables(); len(got) != 1 || got[0] != gunim.Node(st.open) {
		t.Fatalf("the form offers a dialog %d fields, want the second part's dropdown alone", len(got))
	}
}

// A screen reader hears each part's heading as a heading, then the part's fields by their labels; a part shut, it
// hears nothing of.
func TestAScreenReaderHearsAFormsPartHeadings(t *testing.T) {
	st := stageParts(t, false)
	st.w.Offscreen().ListenForAccess()
	st.run(1)
	type said struct {
		role access.Role
		name string
	}
	hear := func() []said {
		var got []said
		var walk func(n *access.Node)
		walk = func(n *access.Node) {
			if n.Role == access.RoleHeading || n.Role == access.RoleTextField || n.Role == access.RoleCheckbox ||
				n.Role == access.RoleComboBox {
				got = append(got, said{n.Role, n.Name})
			}
			for _, c := range n.Children {
				walk(c)
			}
		}
		walk(st.w.Offscreen().AccessTree().Root)
		return got
	}
	want := []said{{access.RoleHeading, "Sharing"}, {access.RoleTextField, "Your name"}, {access.RoleCheckbox, "Teal"},
		{access.RoleHeading, "Start"}, {access.RoleComboBox, "On start, open"}, {access.RoleCheckbox, "Quiet logo"},
		{access.RoleCheckbox, "Splash on start"}}
	if got := hear(); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("a screen reader hears %v, want %v", got, want)
	}
	st.setOpen(t, false)
	st.run(90)
	if got := hear(); fmt.Sprint(got) != fmt.Sprint(want[3:]) {
		t.Fatalf("with the first part shut, a screen reader hears %v, want %v", got, want[3:])
	}
}

// A part made once the form is laid out would never show: Part says so at once, as Add does, and so does a part's Add.
func TestAFormRefusesAPartAfterItIsMounted(t *testing.T) {
	st := stageParts(t, false)
	for name, fn := range map[string]func(){
		"Part":         func() { st.form.Part("Late") },
		"FormPart.Add": func() { st.start.Add("Late", NewTextField()) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s after the form was mounted did not panic", name)
				}
			}()
			fn()
		}()
	}
}

// A headed part with no rows stands apart from the part after it, by the gaps and the rule, as a part with rows does:
// so made, and once the last of its rows leaves.
func TestAnEmptyFormPartStandsApartFromTheNext(t *testing.T) {
	band := 2*FormPartGap.Default() + 1
	apart := func(t *testing.T, form *Form, u *gunim.UI, first, next *FormPart) {
		t.Helper()
		a, _ := u.Bounds(first.heading)
		b, ok := u.Bounds(next.heading)
		if !ok {
			t.Fatal("the second heading is not drawn")
		}
		if d := b.Min.Y - a.Max.Y; abs32(d-band) > 1 {
			t.Fatalf("the second heading stands %v under the first, want the gaps and the rule, %v", d, band)
		}
		if next.rule != 1 {
			t.Fatalf("the rule over the second heading shows %v, want whole", next.rule)
		}
	}
	t.Run("made empty", func(t *testing.T) {
		form := NewForm()
		empty := form.Part("Nothing yet")
		next := form.Part("Next").Add("Name", NewTextField())
		w, run := stage(t, &frame{child: form, size: geom.Sz(500, 300)})
		run(2)
		apart(t, form, stageUI(t, w, run), empty, next)
	})
	t.Run("emptied", func(t *testing.T) {
		form := NewForm()
		leaving := NewTextField()
		first := form.Part("First").Add("Goes", leaving)
		next := form.Part("Next").Add("Name", NewTextField())
		w, run := stage(t, &frame{child: form, size: geom.Sz(500, 300)})
		run(2)
		u := stageUI(t, w, run)
		do(t, w, func(u *gunim.UI) { u.Remove(leaving) })
		run(120)
		if len(first.rows) != 0 {
			t.Fatalf("the first part keeps %d rows, want none", len(first.rows))
		}
		apart(t, form, u, first, next)
	})
}

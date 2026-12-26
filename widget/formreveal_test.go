package widget

import (
	"fmt"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
)

type formSubmitted struct{}

// revealStage is a form of many fields in a scroll view, in a window shorter than the form, as on a small touch
// screen.
type revealStage struct {
	w      *gunim.Window
	run    func(int)
	u      *gunim.UI
	form   *Form
	fields []*TextField
	keys   *Keyboard
	scroll *Scroll
	frame  *frame
}

// stageReveal mounts a form of n fields in a scroll view 400 by 600, the whole window's height, under an on-screen
// keyboard where onScreen is set.
func stageReveal(t *testing.T, n int, onScreen bool) *revealStage {
	t.Helper()
	return stageFormIn(t, n, geom.Sz(400, 600), func(st *revealStage) gunim.Node {
		st.scroll = NewScroll(st.form)
		if onScreen {
			st.keys = NewKeyboard(st.scroll)
			return st.keys
		}
		return st.scroll
	})
}

// stageFormIn mounts a form of n fields, in what wrap puts it in, in a frame of size.
func stageFormIn(t *testing.T, n int, size geom.Size, wrap func(st *revealStage) gunim.Node) *revealStage {
	t.Helper()
	st := &revealStage{form: NewForm()}
	for i := range n {
		f := NewTextField()
		st.fields = append(st.fields, f)
		st.form.Add(fmt.Sprintf("Field %d", i+1), f)
	}
	st.form.OnSubmit = func(*gunim.UI) gunim.Intent { return formSubmitted{} }
	st.frame = &frame{child: wrap(st), size: size}
	st.w, st.run = stage(t, st.frame)
	st.run(2)
	st.u = stageUI(t, st.w, st.run)
	return st
}

// keyboardUp has a keyboard the system draws cover the bottom h of the window.
func (st *revealStage) keyboardUp(h float32) {
	st.w.Offscreen().SetKeyboardCover(h)
	st.w.Input(driver.Redraw{})
	st.run(60)
}

// shown is the part of the window the keyboard leaves in sight.
func (st *revealStage) shown() float32 {
	if st.keys != nil {
		return st.keys.top
	}
	return 600 - st.w.Offscreen().KeyboardCover()
}

// row is the box of field i's row, its label and the field, in the window.
func (st *revealStage) row(t *testing.T, i int) geom.Rect {
	t.Helper()
	field, ok := st.u.Bounds(st.fields[i])
	if !ok {
		t.Fatalf("field %d is not drawn", i+1)
	}
	label, ok := st.u.Bounds(st.form.parts[0].rows[i].label)
	if !ok {
		t.Fatalf("the label of field %d is not drawn", i+1)
	}
	return field.Union(label)
}

// inView fails where field i's row is not whole between the window's top and the keyboard.
func (st *revealStage) inView(t *testing.T, i int, how string) {
	t.Helper()
	if r := st.row(t, i); r.Min.Y < 0 || r.Max.Y > st.shown()+0.5 {
		t.Fatalf("%s: field %d's row spans y %v to %v, want it whole between 0 and the keyboard at %v",
			how, i+1, r.Min.Y, r.Max.Y, st.shown())
	}
}

// tap presses and lets go at the middle of what shows of field i above the keyboard.
func (st *revealStage) tap(t *testing.T, i int) {
	t.Helper()
	r, ok := st.u.Bounds(st.fields[i])
	if !ok || r.Min.Y > st.shown()-4 {
		t.Fatalf("field %d does not show to be tapped", i+1)
	}
	click(st.w, r.Center().X, (r.Min.Y+min(r.Max.Y, st.shown()))/2)
	st.run(60)
}

func (st *revealStage) enter() {
	st.w.Input(input.KeyPress{Key: input.KeyEnter})
	st.w.Input(input.KeyRelease{Key: input.KeyEnter})
	st.run(60)
}

// focusedField is the index of the field with the keyboard, or -1.
func (st *revealStage) focusedField() int {
	for i, f := range st.fields {
		if st.u.Focused() == f {
			return i
		}
	}
	return -1
}

// Enter walks a form taller than the room above the system's keyboard field by field. Each field it comes to scrolls
// up with its label whole above the keyboard, and only Enter in the last field submits.
func TestEnterWalksAFormAboveTheSystemKeyboard(t *testing.T) {
	st := stageReveal(t, 12, false)
	st.keyboardUp(320)
	st.tap(t, 0)
	if st.focusedField() != 0 {
		t.Fatal("a tap on the first field left it without the keyboard")
	}
	for i := 1; i < len(st.fields); i++ {
		st.enter()
		if got := st.focusedField(); got != i {
			t.Fatalf("Enter in field %d took the keyboard to field %d, want %d", i, got+1, i+1)
		}
		st.inView(t, i, "after Enter")
		if got := sent(st.w); len(got) != 0 {
			t.Fatalf("Enter in field %d sent %v before the last field", i, got)
		}
	}
	st.enter()
	if got := sent(st.w); len(got) != 1 || got[0] != (formSubmitted{}) {
		t.Fatalf("Enter in the last field sent %v, want one submit", got)
	}
}

// The same with the keyboard gunim draws on the screen, which leaves the content the room above it.
func TestEnterWalksAFormAboveTheOnScreenKeyboard(t *testing.T) {
	st := stageReveal(t, 12, true)
	st.tap(t, 0)
	if !st.keys.Shown() {
		t.Fatal("a tap on a field left the keyboard down")
	}
	for i := 1; i < len(st.fields); i++ {
		st.enter()
		if got := st.focusedField(); got != i {
			t.Fatalf("Enter in field %d took the keyboard to field %d, want %d", i, got+1, i+1)
		}
		st.inView(t, i, "after Enter")
	}
	st.enter()
	if got := sent(st.w); len(got) != 1 {
		t.Fatalf("Enter in the last field sent %v, want one submit", got)
	}
}

// A tap on a field the keyboard half covers scrolls its whole row above the keyboard.
func TestATappedFieldScrollsAboveTheKeyboard(t *testing.T) {
	st := stageReveal(t, 12, false)
	// The keyboard's top crosses the sixth row.
	st.keyboardUp(342)
	for i := range st.fields {
		r, _ := st.u.Bounds(st.fields[i])
		if r.Min.Y < st.shown()-4 && r.Max.Y > st.shown() {
			st.tap(t, i)
			st.inView(t, i, "after a tap")
			return
		}
	}
	t.Fatal("setup: no field lies across the keyboard's top")
}

// Tab scrolls each field's row, its label too, into view above the keyboard.
func TestTabBringsTheRowAboveTheKeyboard(t *testing.T) {
	st := stageReveal(t, 12, false)
	st.keyboardUp(320)
	st.tap(t, 0)
	for i := 1; i < len(st.fields); i++ {
		st.w.Input(input.KeyPress{Key: input.KeyTab})
		st.run(60)
		st.inView(t, i, "after Tab")
	}
}

// The system's keyboard rising over the focused field scrolls it up above the keyboard.
func TestTheKeyboardRisingKeepsTheFocusedRowInView(t *testing.T) {
	st := stageReveal(t, 12, false)
	st.tap(t, 6)
	st.keyboardUp(320)
	st.inView(t, 6, "after the keyboard rose")
}

// Enter in the last field, with rows never in view, goes to the first of them rather than submit.
func TestEnterSubmitsOnlyOnceEveryRowHasShown(t *testing.T) {
	st := stageReveal(t, 24, false)
	st.keyboardUp(320)
	st.scroll.JumpTo(1e6)
	st.run(10)
	last := len(st.fields) - 1
	st.tap(t, last)
	first := -1
	for i, r := range st.form.parts[0].rows {
		if !r.seen {
			first = i
			break
		}
	}
	if first < 0 {
		t.Fatal("setup: every row has been in view")
	}
	st.enter()
	if got := sent(st.w); len(got) != 0 {
		t.Fatalf("Enter in the last field sent %v with rows never in view", got)
	}
	if got := st.focusedField(); got != first {
		t.Fatalf("Enter took the keyboard to field %d, want the first never in view, %d", got+1, first+1)
	}
	st.inView(t, first, "after Enter to a row never in view")
	for range len(st.fields) {
		st.enter()
		if got := sent(st.w); len(got) > 0 {
			if st.focusedField() != last {
				t.Fatalf("submitted from field %d, want the last", st.focusedField()+1)
			}
			return
		}
	}
	t.Fatal("Enter never submitted, with every row walked")
}

// A form with no scroll view round it, taller than the window, submits at the first Enter in its last field: no
// scroll could bring the rows cut off into view.
func TestEnterSubmitsAFormNoScrollCanShow(t *testing.T) {
	st := stageFormIn(t, 30, geom.Sz(400, 600), func(st *revealStage) gunim.Node { return st.form })
	st.u.Focus(st.fields[29])
	st.run(2)
	st.enter()
	if got := sent(st.w); len(got) != 1 {
		t.Fatalf("Enter in the last field sent %v, want one submit", got)
	}
}

// A scroll view laid out taller than the window scrolls rows it shows past the window's edge, where no scroll brings
// them. Enter still submits after a bounded walk, rather than going round for ever.
func TestEnterEndsWhereTheWindowCutsTheFormOff(t *testing.T) {
	st := stageFormIn(t, 40, geom.Sz(400, 1200), func(st *revealStage) gunim.Node {
		st.scroll = NewScroll(st.form)
		return st.scroll
	})
	st.scroll.JumpTo(1e6)
	st.run(10)
	st.u.Focus(st.fields[39])
	st.run(10)
	for range 3 * len(st.fields) {
		st.enter()
		if got := sent(st.w); len(got) > 0 {
			return
		}
	}
	t.Fatal("Enter never submitted")
}

// Enter in the last field that takes typing submits, though a check box follows it.
func TestEnterInTheLastTextFieldSubmitsPastACheckBox(t *testing.T) {
	st := stageFormIn(t, 2, geom.Sz(400, 600), func(st *revealStage) gunim.Node {
		st.form.Add("", NewCheckbox("Remember"))
		st.scroll = NewScroll(st.form)
		return st.scroll
	})
	st.tap(t, 0)
	st.enter()
	if st.focusedField() != 1 {
		t.Fatalf("Enter in the first field went to field %d, want the second", st.focusedField()+1)
	}
	st.enter()
	if got := sent(st.w); len(got) != 1 {
		t.Fatalf("Enter in the last text field sent %v, want one submit", got)
	}
}

// A held Enter moves once, and submits once.
func TestAHeldEnterActsOnce(t *testing.T) {
	st := stageReveal(t, 3, false)
	st.tap(t, 0)
	for range 5 {
		st.w.Input(input.KeyPress{Key: input.KeyEnter, Repeat: st.focusedField() != 0})
	}
	st.run(10)
	if st.focusedField() != 1 {
		t.Fatalf("a held Enter took the keyboard to field %d, want the second", st.focusedField()+1)
	}
	st.enter()
	for range 5 {
		st.w.Input(input.KeyPress{Key: input.KeyEnter, Repeat: true})
	}
	st.run(2)
	if got := sent(st.w); len(got) != 0 {
		t.Fatalf("a held Enter in the last field sent %v before it was let go and pressed again", got)
	}
	st.enter()
	if got := sent(st.w); len(got) != 1 {
		t.Fatalf("Enter in the last field sent %v, want one submit", got)
	}
}

// A held Enter in the last field of a form with no OnSubmit goes on to what is round the form.
func TestAHeldEnterGoesOnWhereTheFormDoesNotSubmit(t *testing.T) {
	st := stageReveal(t, 2, false)
	st.form.OnSubmit = nil
	var heard []bool
	st.frame.handle = func(e input.Event, _ *gunim.UI) bool {
		if k, ok := e.(input.KeyPress); ok && k.Key == input.KeyEnter {
			heard = append(heard, k.Repeat)
		}
		return false
	}
	st.tap(t, 1)
	st.w.Input(input.KeyPress{Key: input.KeyEnter})
	st.w.Input(input.KeyPress{Key: input.KeyEnter, Repeat: true})
	st.run(2)
	if len(heard) != 2 {
		t.Fatalf("what is round the form heard Enter %v, want it pressed and held", heard)
	}
}

// Coming to a part's first field, back up the form by Shift+Tab, brings the part's heading into view with it.
func TestComingToAPartShowsItsHeading(t *testing.T) {
	st := stageFormIn(t, 0, geom.Sz(400, 600), func(st *revealStage) gunim.Node {
		for part := range 3 {
			p := st.form.Part(fmt.Sprintf("Group %d", part+1))
			for i := range 4 {
				f := NewTextField()
				st.fields = append(st.fields, f)
				p.Add(fmt.Sprintf("Field %d.%d", part+1, i+1), f)
			}
		}
		st.scroll = NewScroll(st.form)
		return st.scroll
	})
	st.keyboardUp(320)
	st.tap(t, 0)
	for range len(st.fields) - 1 {
		st.enter()
	}
	for i := len(st.fields) - 2; i >= 0; i-- {
		st.w.Input(input.KeyPress{Key: input.KeyTab, Mods: input.ModShift})
		st.run(60)
		if st.focusedField() != i {
			t.Fatalf("Shift+Tab took the keyboard to field %d, want %d", st.focusedField()+1, i+1)
		}
		if i%4 != 0 {
			continue
		}
		p := st.form.parts[1+i/4]
		r, ok := st.u.Bounds(p.heading)
		if !ok || r.Min.Y < 0 || r.Max.Y > st.shown() {
			t.Fatalf("coming to %q left its heading at %v, want it between 0 and the keyboard at %v",
				p.Title(), r, st.shown())
		}
	}
}

// A form in a scroll view near the bottom of an outer one: Enter walks it with the keyboard up, and each field's row
// lands whole above the keyboard though both views scroll.
func TestEnterWalksAFormInAScrollInAScroll(t *testing.T) {
	st := stageFormIn(t, 12, geom.Sz(400, 600), func(st *revealStage) gunim.Node {
		st.scroll = NewScroll(st.form)
		return NewScroll(Column(newSpot(400, 500), NewSized(st.scroll, 0, 360), newSpot(400, 40)))
	})
	st.keyboardUp(320)
	r, _ := st.u.Bounds(st.fields[0])
	if r.Min.Y < st.shown() {
		t.Fatal("setup: the first field shows above the keyboard already")
	}
	st.u.Focus(st.fields[0])
	st.run(60)
	st.inView(t, 0, "after the focus came")
	for i := 1; i < len(st.fields); i++ {
		st.enter()
		st.inView(t, i, "after Enter")
	}
}

// A phone's keyboard labels Enter Next in every field but the last, where Enter submits.
func TestAFormsFieldsTellTheKeyboardWhereEnterGoes(t *testing.T) {
	st := stageReveal(t, 3, false)
	for i, f := range st.fields {
		if got, want := f.TextState().Next, i < 2; got != want {
			t.Errorf("field %d tells the keyboard Next %v, want %v", i+1, got, want)
		}
	}
}

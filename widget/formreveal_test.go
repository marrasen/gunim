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
}

// stageReveal mounts a form of n fields in a scroll view 400 by 600, the whole window's height, under an on-screen keyboard where onScreen is
// set.
func stageReveal(t *testing.T, n int, onScreen bool) *revealStage {
	t.Helper()
	st := &revealStage{form: NewForm()}
	for i := range n {
		f := NewTextField()
		st.fields = append(st.fields, f)
		st.form.Add(fmt.Sprintf("Field %d", i+1), f)
	}
	st.form.OnSubmit = func(*gunim.UI) gunim.Intent { return formSubmitted{} }
	st.scroll = NewScroll(st.form)
	var root gunim.Node = st.scroll
	if onScreen {
		st.keys = NewKeyboard(root)
		root = st.keys
	}
	st.w, st.run = stage(t, &frame{child: root, size: geom.Sz(400, 600)})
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

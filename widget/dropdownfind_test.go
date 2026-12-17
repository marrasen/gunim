package widget

import (
	"fmt"
	"slices"
	"strconv"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/input"
)

// places are some choices with accents and several words, as a list of countries has.
var places = []string{"Choose one", "Åland Islands", "American Samoa", "Austria", "Côte d’Ivoire", "Curaçao", "Finland",
	"New Caledonia", "New Zealand", "Österland", "Samoa", "Sweden", "Switzerland", "United Kingdom"}

// newFinder returns a focused drop-down of places that finds what is typed, with Finland chosen and the list closed,
// and what it sends.
func newFinder(t *testing.T) (w *gunim.Window, d *Dropdown, run func(int), changed *[]int) {
	t.Helper()
	items := Labels(places...)
	items[0].Disabled = true
	d = NewDropdown(items)
	d.TypeToFind = true
	d.SetSelected(6, nil)
	changed = &[]int{}
	d.OnChange = func(i int, _ *gunim.UI) gunim.Intent { *changed = append(*changed, i); return nil }
	w, run = stage(t, &frame{child: d, size: geom.Sz(220, 36)})
	w.Input(input.KeyPress{Key: input.KeyTab})
	run(1)
	return w, d, run, changed
}

// typeIn types s a letter at a time, each with its key press where it is a space, as a keyboard sends them.
func typeIn(w *gunim.Window, run func(int), s string) {
	for _, r := range s {
		if r == ' ' {
			strike(w, input.KeySpace)
			w.Input(input.TextInput{Text: " "})
			w.Input(input.KeyRelease{Key: input.KeySpace})
		} else {
			w.Input(input.TextInput{Text: string(r)})
		}
		run(1)
	}
}

func strike(w *gunim.Window, k input.Key) { w.Input(input.KeyPress{Key: k}) }

// listed are the labels the open list shows.
func listed(d *Dropdown) []string {
	out := make([]string, 0, len(d.menu.Items()))
	for _, it := range d.menu.Items() {
		out = append(out, it.Label)
	}
	return out
}

func TestTypingFindsAChoice(t *testing.T) {
	for _, c := range []struct {
		typed string
		want  []string
	}{
		{"swe", []string{"Sweden"}},
		{"SW", []string{"Sweden", "Switzerland"}},
		{"aland", []string{"Åland Islands"}},
		{"åland", []string{"Åland Islands"}},
		{"å", []string{"Åland Islands"}},
		{"a\u030a", []string{"Åland Islands"}},
		{"ö", []string{"Österland"}},
		{"o", []string{"Österland"}},
		{"curac", []string{"Curaçao"}},
		{"king", []string{"United Kingdom"}},
		{"new z", []string{"New Zealand"}},
		{"cote d'iv", []string{"Côte d’Ivoire"}},
		{"ivoire", []string{"Côte d’Ivoire"}},
		// A label that starts with the text comes before one with a later word that does.
		{"samoa", []string{"Samoa", "American Samoa"}},
		// Inside a word finds nothing, nor does a disabled choice.
		{"weden", []string{DropdownNone.Default()}},
		{"choose", []string{DropdownNone.Default()}},
	} {
		t.Run(c.typed, func(t *testing.T) {
			w, d, run, _ := newFinder(t)
			typeIn(w, run, c.typed)
			if !d.IsOpen() {
				t.Fatal("typing left the list closed")
			}
			if got := listed(d); !slices.Equal(got, c.want) {
				t.Fatalf("found %q, want %q", got, c.want)
			}
		})
	}
}

func TestALetterOfTwoIsFoundByBoth(t *testing.T) {
	for typed, label := range map[string]string{"a": "Ærø", "ae": "Ærø", "aero": "Ærø", "ærø": "Ærø", "strass": "Straße", "lodz": "Łódź"} {
		if _, n := findWord([]rune(typed), []rune(label)); n == 0 {
			t.Errorf("%q does not find %q", typed, label)
		}
	}
	for typed, label := range map[string]string{"ø": "Oslo", "ax": "Ærø", "strasser": "Straße"} {
		if _, n := findWord([]rune(typed), []rune(label)); n != 0 {
			t.Errorf("%q finds %q", typed, label)
		}
	}
}

func TestEnterPicksTheChoiceFound(t *testing.T) {
	w, d, run, changed := newFinder(t)
	typeIn(w, run, "new z")
	if !d.IsOpen() || d.Selected() != 6 {
		t.Fatal("Space picked while it was part of the text")
	}
	strike(w, input.KeyEnter)
	run(1)
	if d.IsOpen() || d.Selected() != 8 || !slices.Equal(*changed, []int{8}) {
		t.Fatalf("open %v, selected %d, sent %v; want New Zealand, 8", d.IsOpen(), d.Selected(), *changed)
	}
	// Opened again, the list starts over, and the arrows walk what is found.
	typeIn(w, run, "sw")
	strike(w, input.KeyDown)
	strike(w, input.KeyEnter)
	run(1)
	if d.Selected() != 12 {
		t.Fatalf("selected %d, want Switzerland, 12", d.Selected())
	}
}

func TestAClickPicksTheChoiceFound(t *testing.T) {
	w, d, run, _ := newFinder(t)
	typeIn(w, run, "sw")
	run(1)
	at := d.menu.RowRect(1).Center()
	d.popup.Input(input.PointerMove{Pos: at})
	d.popup.Input(input.PointerDown{Pos: at, Clicks: 1})
	d.popup.Input(input.PointerUp{Pos: at})
	run(1)
	if d.Selected() != 12 {
		t.Fatalf("selected %d, want Switzerland, 12", d.Selected())
	}
}

func TestBackspaceTakesALetterAway(t *testing.T) {
	w, d, run, _ := newFinder(t)
	typeIn(w, run, "swå")
	if got := listed(d); got[0] != DropdownNone.Default() || d.menu.Highlighted() != -1 {
		t.Fatalf("swå found %q", got)
	}
	// Enter with nothing found picks nothing.
	strike(w, input.KeyEnter)
	run(1)
	if !d.IsOpen() || d.Selected() != 6 {
		t.Fatal("Enter picked with nothing found")
	}
	strike(w, input.KeyBackspace)
	run(1)
	if got := listed(d); !slices.Equal(got, []string{"Sweden", "Switzerland"}) || d.menu.Highlighted() != 0 {
		t.Fatalf("after Backspace: %q, %d highlighted", got, d.menu.Highlighted())
	}
	strike(w, input.KeyBackspace)
	strike(w, input.KeyBackspace)
	run(1)
	if !d.IsOpen() || len(listed(d)) != len(places) || d.menu.Highlighted() != 6 {
		t.Fatalf("with the text gone: %q, %d highlighted; want every choice, with the chosen one highlighted",
			listed(d), d.menu.Highlighted())
	}
	// With nothing typed, Space picks, as it does where nothing was.
	strike(w, input.KeySpace)
	w.Input(input.TextInput{Text: " "})
	w.Input(input.KeyRelease{Key: input.KeySpace})
	run(1)
	if d.IsOpen() {
		t.Fatal("Space left the list open")
	}
}

func TestEscapeClosesTheListAndForgetsTheText(t *testing.T) {
	w, d, run, changed := newFinder(t)
	typeIn(w, run, "swe")
	strike(w, input.KeyEscape)
	run(1)
	if d.IsOpen() || d.Selected() != 6 || len(*changed) != 0 {
		t.Fatalf("open %v, selected %d, sent %v", d.IsOpen(), d.Selected(), *changed)
	}
	strike(w, input.KeyDown)
	run(1)
	if len(listed(d)) != len(places) {
		t.Fatalf("opened again, the list shows %q", listed(d))
	}
}

func TestADropdownLeavesTypedTextAloneUnlessAsked(t *testing.T) {
	w, d, run, _ := newFinder(t)
	d.TypeToFind = false
	typeIn(w, run, "swe")
	if d.IsOpen() {
		t.Fatal("typing opened the list")
	}
	strike(w, input.KeyDown)
	run(1)
	typeIn(w, run, "swe")
	if len(listed(d)) != len(places) || d.menu.Highlighted() != 6 {
		t.Fatalf("typing changed the list to %q, %d highlighted", listed(d), d.menu.Highlighted())
	}
}

// The chosen item set and the items changed while the user types keep to the choices found.
func TestChangesWhileTypingKeepToWhatIsFound(t *testing.T) {
	w, d, run, _ := newFinder(t)
	typeIn(w, run, "sw")
	strike(w, input.KeyDown)
	run(1)
	d.SetItems(Labels("Swan", "Sweden", "Switzerland", "Finland"))
	run(1)
	if got := listed(d); !slices.Equal(got, []string{"Swan", "Sweden", "Switzerland"}) {
		t.Fatalf("new items show %q", got)
	}
	d.SetSelected(2, nil)
	run(1)
	if d.menu.Highlighted() != 2 {
		t.Fatalf("%d highlighted, want Switzerland", d.menu.Highlighted())
	}
}

func TestASubmenuOfAChoiceFoundGivesItsPath(t *testing.T) {
	d := NewDropdown([]MenuItem{{Label: "Pop"}, {Label: "Rock", Sub: &Submenu{Items: Labels("One", "Two")}}})
	d.TypeToFind = true
	var got []int
	d.OnChangeSub = func(path []int, _ *gunim.UI) gunim.Intent { got = path; return nil }
	w, run := stage(t, &frame{child: d, size: geom.Sz(220, 36)})
	strike(w, input.KeyTab)
	run(1)
	typeIn(w, run, "ro")
	strike(w, input.KeyRight)
	run(1)
	strike(w, input.KeyDown)
	strike(w, input.KeyEnter)
	run(1)
	if !slices.Equal(got, []int{1, 1}) {
		t.Fatalf("picked %v, want Rock's Two, [1 1]", got)
	}
}

// The list keeps its width, its rows and its highlight in place on every frame, as it finds fewer choices and all again.
func TestTheListStaysSteadyAsItFindsChoices(t *testing.T) {
	items := make([]string, 300)
	for i := range items {
		items[i] = fmt.Sprintf("Item %d", i)
	}
	items[200] = "Sweden"
	d := NewDropdown(Labels(items...))
	d.TypeToFind = true
	d.SetSelected(150, nil)
	w, run := stage(t, &frame{child: d, size: geom.Sz(200, 36)})
	strike(w, input.KeyTab)
	strike(w, input.KeyDown)
	run(30)
	m := d.menu
	wide := m.card.Size().W
	check := func(when string) {
		t.Helper()
		for f := range 20 {
			run(1)
			if got := m.card.Size().W; got != wide {
				t.Fatalf("%s, frame %d: the list is %v wide, want %v", when, f, got, wide)
			}
			rowShown(t, m, m.Highlighted(), fmt.Sprintf("%s, frame %d", when, f))
			if got, want := m.hotY.Value(), m.rowTop(m.Highlighted()); got != want {
				t.Fatalf("%s, frame %d: the highlight is at %v, want %v", when, f, got, want)
			}
		}
	}
	typeIn(w, run, "s")
	check("after s")
	if m.card.Size().H > 100 {
		t.Fatalf("the list of one choice is %v tall", m.card.Size().H)
	}
	strike(w, input.KeyBackspace)
	check("after Backspace")
	if m.Highlighted() != 150 {
		t.Fatalf("%d highlighted, want the chosen 150", m.Highlighted())
	}
}

// A list that opened above its drop-down, for want of room below, stays there as it finds fewer choices.
func TestAListAboveStaysAboveAsItFindsChoices(t *testing.T) {
	m := NewMenu(Labels(places...))
	m.room, m.below, m.margin = 400, 90, 10
	m.card = geom.Rc(10, 10, 100, 300)
	m.hold()
	if m.held != geom.Sz(100, 91) {
		t.Fatalf("held at %v, want too tall for the 90 below", m.held)
	}
	m = NewMenu(Labels(places...))
	m.room, m.below, m.margin = 400, 400, 10
	m.card = geom.Rc(10, 10, 100, 300)
	m.hold()
	if m.held != geom.Sz(100, 0) {
		t.Fatalf("held at %v, want free to get shorter", m.held)
	}
}

// The list found marks the letters typed, and the drop-down shows them with a caret after.
func TestTheChoicesFoundDraw(t *testing.T) {
	w, d, run, _ := newFinder(t)
	typeIn(w, run, "sw")
	for range 60 {
		d.popup.Tick()
		run(1)
	}
	gunimtest.GoldenOps(t, "testdata/dropdownfind.txt", w.Offscreen().Ops())
	gunimtest.GoldenOps(t, "testdata/dropdownfindlist.txt", d.popup.Offscreen().Ops())
}

func TestAScreenReaderHearsWhatIsFound(t *testing.T) {
	w, d, run, _ := newFinder(t)
	typeIn(w, run, "sw")
	info := d.Access()
	if info.Value != "Sweden" || info.Description != "sw" {
		t.Fatalf("reads %q, %q; want the choice highlighted and the text typed", info.Value, info.Description)
	}
	typeIn(w, run, "x")
	if got, want := d.Access().Value, "Finland"; got != want {
		t.Fatalf("with nothing found it reads %q, want the choice it keeps, %q", got, want)
	}
	want := []string{"Matches: 4", "Matches: 2", DropdownNone.Default()}
	if got := w.Offscreen().Announced(); !slices.Equal(got, want) {
		t.Fatalf("said %q, want %q", got, want)
	}
}

func BenchmarkDropdownFind100000(b *testing.B) {
	items := make([]string, 100_000)
	for i := range items {
		items[i] = "Item " + strconv.Itoa(i)
	}
	l := newMenuList(Labels(items...))
	f := finding{typed: "item 9999"}
	b.ReportAllocs()
	for b.Loop() {
		f.search(l, "none")
	}
}

package widget

import (
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/theme"
)

// tapRow is a row 40 high that takes a finger's or the mouse's primary press as its own, as a button does, and
// counts them, but leaves a long press to what holds it.
type tapRow struct {
	block
	presses *int
}

func (r *tapRow) Handle(e input.Event, _ *gunim.UI) bool {
	switch e := e.(type) {
	case input.PointerDown:
		if e.Button != input.ButtonPrimary {
			return false
		}
		*r.presses++
		return true
	case input.PointerUp:
		return e.Button == input.ButtonPrimary
	}
	return false
}

// selectList is a list of n rows 40 high in a view 300 by 400, rows that take their own presses, with TouchSelect.
func selectList(t *testing.T, n int) (w *gunim.Window, l *VirtualList, run func(int), presses *int) {
	t.Helper()
	presses = new(int)
	l = NewVirtualList(func(k Key) gunim.Node { return &tapRow{block: block{key: k, h: 40}, presses: presses} })
	l.TouchSelect = true
	l.OnSelecting = func(on bool, u *gunim.UI) gunim.Intent { return selectingNow{on} }
	l.OnSelect = func(keys []Key, u *gunim.UI) gunim.Intent { return slices.Clone(keys) }
	w = gunimtest.NewWith(t, gunim.WindowOptions{Size: geom.Sz(300, 400), LeaveOnBack: true})
	gunim.RegisterView(w, "v", func(shownKeys) gunim.Node { return l },
		func(_ gunim.Node, s shownKeys, u *gunim.UI) { l.SetKeys(s.Keys, u) })
	if err := w.Client().Mount(gunim.Root, "v", "v", shownKeys{keys(n)}); err != nil {
		t.Fatal(err)
	}
	run = func(n int) {
		for range n {
			w.Frame(time.Second / 60)
		}
	}
	run(2)
	return w, l, run, presses
}

// middleOfRow is the middle of row i on screen, with the list at its top.
func middleOfRow(l *VirtualList, i int) float32 {
	top, h, _ := l.RowRect(Key(strconv.Itoa(i)))
	return top + h/2
}

// fingerTap taps a finger at p.
func fingerTap(w *gunim.Window, run func(int), p geom.Point) {
	w.Input(input.PointerDown{Pos: p, Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: time.Now()})
	run(2)
	liftFinger(w, run, p)
}

// A long press on a row starts selecting and picks it, even on a row that takes its own presses; then a tap adds a
// row or takes it away, and opens nothing; taking the last away stops selecting.
func TestALongPressOnAVirtualRowStartsSelecting(t *testing.T) {
	w, l, run, presses := selectList(t, 200)
	fingerTap(w, run, geom.Pt(100, middleOfRow(l, 2)))
	if *presses != 1 || l.Selecting() {
		t.Fatalf("a tap pressed the row %d times and left selecting %v; want 1, not selecting", *presses, l.Selecting())
	}
	holdFinger(w, run, geom.Pt(100, middleOfRow(l, 5)))
	liftFinger(w, run, geom.Pt(100, middleOfRow(l, 5)))
	got := sent(w)
	if !l.Selecting() || !l.IsPicked("5") || !slices.Contains(got, gunim.Intent(selectingNow{true})) {
		t.Fatalf("a long press left selecting %v, row 5 picked %v, and sent %v", l.Selecting(), l.IsPicked("5"), got)
	}
	run(30)
	at := *presses
	fingerTap(w, run, geom.Pt(100, middleOfRow(l, 6)))
	fingerTap(w, run, geom.Pt(100, middleOfRow(l, 7)))
	if want := []Key{"5", "6", "7"}; !slices.Equal(l.SelectedKeys(), want) || *presses != at {
		t.Fatalf("taps while selecting picked %v and pressed rows %d times; want %v, none", l.SelectedKeys(), *presses-at,
			want)
	}
	if got := sent(w); len(got) == 0 || !slices.Equal(got[len(got)-1].([]Key), []Key{"5", "6", "7"}) {
		t.Fatalf("OnSelect sent %v, want the rows picked last", got)
	}
	for _, i := range []int{5, 6, 7} {
		fingerTap(w, run, geom.Pt(100, middleOfRow(l, i)))
	}
	if l.Selecting() || !slices.Contains(sent(w), gunim.Intent(selectingNow{false})) {
		t.Fatal("taking the last row away left the list selecting")
	}
}

// While selecting the rows stand aside for their check boxes, and Back lets every row go and stops.
func TestBackStopsAVirtualListSelecting(t *testing.T) {
	w, l, run, _ := selectList(t, 200)
	holdFinger(w, run, geom.Pt(100, middleOfRow(l, 1)))
	liftFinger(w, run, geom.Pt(100, middleOfRow(l, 1)))
	run(30)
	if g := l.gutter(l.th); g < SelectCheckSize.Default() {
		t.Fatalf("selecting, the rows stand aside %v, want room for the check box", g)
	}
	sent(w)
	back(w)
	run(30)
	if l.Selecting() || l.PickedCount() != 0 || l.gutter(l.th) > 0.5 {
		t.Fatalf("Back left selecting %v, %d picked, the rows aside %v", l.Selecting(), l.PickedCount(), l.gutter(l.th))
	}
	if got := sent(w); !slices.Contains(got, gunim.Intent(selectingNow{false})) {
		t.Fatalf("Back sent %v, want selecting off", got)
	}
}

// A drag on from a long press picks the run to the finger, back as well as on, and held near the foot it scrolls the
// list and picks on with it.
func TestADragFromALongPressPicksAVirtualRun(t *testing.T) {
	w, l, run, _ := selectList(t, 200)
	holdFinger(w, run, geom.Pt(100, middleOfRow(l, 2)))
	moveFinger(w, run, geom.Pt(100, middleOfRow(l, 5)))
	if got := len(l.SelectedKeys()); got != 4 {
		t.Fatalf("a drag from row 2 to row 5 picked %d rows, want 4", got)
	}
	moveFinger(w, run, geom.Pt(100, middleOfRow(l, 3)))
	if want := []Key{"2", "3"}; !slices.Equal(l.SelectedKeys(), want) {
		t.Fatalf("back to row 3, the run is %v, want %v", l.SelectedKeys(), want)
	}
	moveFinger(w, run, geom.Pt(100, 396))
	run(60)
	if l.Offset() < 100 || l.PickedCount() < 12 {
		t.Fatalf("held at the foot, the list scrolled to %v and picked %d rows; want it scrolled, more picked",
			l.Offset(), l.PickedCount())
	}
	liftFinger(w, run, geom.Pt(100, 396))
	if l.DragHeld() {
		t.Fatal("the run still holds the drag after the finger lifted")
	}
}

// The rows picked stay picked as the list scrolls far and back and rows are built again, and a row taken away
// leaves them; with all taken away selecting ends. SelectAll picks every row of a long list.
func TestVirtualRowsPickedStayAsTheListMoves(t *testing.T) {
	w, l, run, _ := selectList(t, 200)
	holdFinger(w, run, geom.Pt(100, middleOfRow(l, 1)))
	liftFinger(w, run, geom.Pt(100, middleOfRow(l, 1)))
	fingerTap(w, run, geom.Pt(100, middleOfRow(l, 3)))
	l.JumpTo(5000)
	run(5)
	l.JumpTo(0)
	run(5)
	if want := []Key{"1", "3"}; !slices.Equal(l.SelectedKeys(), want) {
		t.Fatalf("scrolled away and back, %v are picked, want %v", l.SelectedKeys(), want)
	}
	ks := keys(200)
	ks = slices.DeleteFunc(ks, func(k Key) bool { return k == "3" })
	if err := w.Client().Update("v", shownKeys{ks}); err != nil {
		t.Fatal(err)
	}
	run(30)
	if want := []Key{"1"}; !slices.Equal(l.SelectedKeys(), want) || !l.Selecting() {
		t.Fatalf("row 3 taken away, %v are picked, selecting %v; want %v, selecting", l.SelectedKeys(), l.Selecting(), want)
	}
	if err := w.Client().Update("v", shownKeys{keys(0)}); err != nil {
		t.Fatal(err)
	}
	run(30)
	if l.Selecting() || l.PickedCount() != 0 {
		t.Fatalf("every row taken away left selecting %v with %d picked", l.Selecting(), l.PickedCount())
	}
	if err := w.Client().Update("v", shownKeys{keys(5000)}); err != nil {
		t.Fatal(err)
	}
	run(2)
	l.SelectAll(nil)
	run(2)
	if l.PickedCount() != 5000 || !l.Selecting() {
		t.Fatalf("SelectAll picked %d of 5000, selecting %v", l.PickedCount(), l.Selecting())
	}
}

// The real renderer draws a list selecting: the rows aside, a check box at each, ticked on a fill for a row picked.
// GUNIM_SHOTS=dir saves the pictures.
func TestAVirtualListSelectingDrawsItsChecks(t *testing.T) {
	for _, light := range []bool{false, true} {
		look, th := "dark", Dark().With(Touch()...)
		if light {
			look, th = "light", Light().With(Touch()...)
		}
		t.Run(look, func(t *testing.T) {
			w := gunimtest.NewWith(t, gunim.WindowOptions{Size: geom.Sz(412, 600), Root: NewSurface(), Theme: th})
			l := NewVirtualList(func(k Key) gunim.Node { return NewPad(NewLabel("File " + string(k) + ".pdf")) })
			l.TouchSelect = true
			g := &grab{child: l}
			gunim.RegisterView(w, "list", func(struct{}) gunim.Node { return g }, func(gunim.Node, struct{}, *gunim.UI) {})
			if err := w.Client().Mount(gunim.Root, "list", "list", struct{}{}); err != nil {
				t.Fatal(err)
			}
			w.TimeByFrames(true)
			run := func(n int) {
				for range n {
					w.Frame(time.Second / 60)
				}
			}
			run(1)
			l.SetKeys(keys(500), g.ui)
			run(2)
			l.SetSelecting(true, g.ui)
			l.SetSelectedKeys([]Key{"1", "2", "4"}, g.ui)
			run(30)
			img := gunimtest.Pixels(t, w)
			phoneShot(t, "listselect-"+look+".png", img)
			top, h, _ := l.RowRect("2")
			live := theme.NewLive(th)
			gap := SelectCheckGap.Get(live)
			if c := img.At(int(gap+3), int(top+h/2)); !colourNear(c, Accent.Get(live), 12) {
				t.Fatalf("the check box of a row picked is %v, want %v", c, Accent.Get(live))
			}
		})
	}
}

// A row Pickable refuses takes no long press, keeps its own presses while selecting, stands where it is, and neither
// a run nor SelectAll picks it.
func TestARowNotPickableStaysOutOfTheSelection(t *testing.T) {
	w, l, run, presses := selectList(t, 200)
	l.Pickable = func(k Key) bool { return k != "0" && k != "3" }
	holdFinger(w, run, geom.Pt(100, middleOfRow(l, 0)))
	liftFinger(w, run, geom.Pt(100, middleOfRow(l, 0)))
	if l.Selecting() {
		t.Fatal("a long press on a row not pickable started selecting")
	}
	holdFinger(w, run, geom.Pt(100, middleOfRow(l, 1)))
	moveFinger(w, run, geom.Pt(100, middleOfRow(l, 5)))
	liftFinger(w, run, geom.Pt(100, middleOfRow(l, 5)))
	if want := []Key{"1", "2", "4", "5"}; !slices.Equal(l.SelectedKeys(), want) {
		t.Fatalf("a run from row 1 to row 5 picked %v, want %v", l.SelectedKeys(), want)
	}
	run(30)
	at := *presses
	fingerTap(w, run, geom.Pt(100, middleOfRow(l, 0)))
	if *presses != at+1 {
		t.Fatalf("a tap on a row not pickable while selecting pressed it %d times, want once", *presses-at)
	}
	l.SelectAll(nil)
	if l.IsPicked("0") || l.IsPicked("3") || l.PickedCount() != 198 {
		t.Fatalf("SelectAll picked rows 0 %v and 3 %v, %d in all; want 198", l.IsPicked("0"), l.IsPicked("3"), l.PickedCount())
	}
}

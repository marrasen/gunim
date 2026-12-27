package widget

import (
	"fmt"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/theme"
)

// fileRow is a folder's row for a file: an icon, a name, a date under it and a size at its end.
func fileRow(name string) *ListRow {
	r := NewListRow(name, "Changed 3 May 2026")
	r.Lead = icon.FileText
	r.End = "2.4 MB"
	return r
}

// rowsStage stands rows in a column in a phone window w wide, its text scaled by scale, as the phone's text size
// setting scales it: in the window's theme.
func rowsStage(t *testing.T, w, scale float32, rows ...*ListRow) (*gunim.Window, *grab, func(int)) {
	t.Helper()
	kids := make([]gunim.Node, 0, len(rows))
	for _, r := range rows {
		kids = append(kids, r)
	}
	g := &grab{child: NewScroll(Column(kids...))}
	th := theme.ScaleText(Dark().With(Touch()...), scale)
	win := gunimtest.NewWith(t, gunim.WindowOptions{Size: geom.Sz(w, 700), Root: NewSurface(), Theme: th})
	win.PaintWhenLooked(false)
	gunim.RegisterView(win, "phone", func(struct{}) gunim.Node { return g }, nil)
	if err := win.Client().Mount(gunim.Root, "phone", "phone", struct{}{}); err != nil {
		t.Fatal(err)
	}
	win.TimeByFrames(true)
	run := func(n int) {
		for range n {
			win.Frame(time.Second / 60)
		}
	}
	run(3)
	return win, g, run
}

// checkForm fails where a part of r stands outside its box, the words run into the end, or the contents stand off
// the middle of the row's height.
func checkForm(t *testing.T, r *ListRow, when string) {
	t.Helper()
	l := r.laid
	box := geom.Rect{Max: l.size.Point()}
	if l.leadShows {
		if !box.Contains(l.lead.Min) || l.lead.Max.X > box.Max.X || l.lead.Max.Y > box.Max.Y {
			t.Fatalf("%s: the lead %v stands outside the row %v", when, l.lead, box)
		}
		if mid := l.lead.Center().Y; abs32(mid-l.size.H/2) > 0.5 {
			t.Fatalf("%s: the lead's middle is at %v in a row %v high", when, mid, l.size.H)
		}
		if l.textX < l.lead.Max.X {
			t.Fatalf("%s: the words start at %v, over the lead to %v", when, l.textX, l.lead.Max.X)
		}
	}
	if l.textX+l.textW > l.size.W+0.5 || l.textW <= 0 {
		t.Fatalf("%s: the words run from %v for %v in a row %v wide", when, l.textX, l.textW, l.size.W)
	}
	if !l.under && l.endW > 0 && l.textX+l.textW > l.endX+0.5 {
		t.Fatalf("%s: the words run to %v, past the end's at %v", when, l.textX+l.textW, l.endX)
	}
	last := l.titleY + r.titleRun.run.Height()
	if l.under {
		last = l.endY + r.endRun.run.Height()
	} else if r.Detail != "" {
		last = l.detailY + r.detailRun.run.Height()
	}
	if above, below := l.titleY, l.size.H-last; abs32(above-below) > 0.5 || above < 0 {
		t.Fatalf("%s: the lines stand %v from the top and %v from the foot", when, above, below)
	}
}

// A tap on a row runs its OnClick, and a tap on the next row runs that one's. The row lights as it is pressed and
// glows from the finger. A disabled row takes the tap and runs nothing.
func TestAListRowRunsOnClick(t *testing.T) {
	var got []string
	rows := make([]*ListRow, 0, 3)
	for i := range 3 {
		r := fileRow(fmt.Sprintf("Report %d.pdf", i))
		r.OnClick = func(*gunim.UI) gunim.Intent { got = append(got, r.Title); return nil }
		rows = append(rows, r)
	}
	rows[2].Disabled = true
	w, g, run := rowsStage(t, 412, 1, rows...)
	for i, r := range rows {
		checkForm(t, r, fmt.Sprintf("row %d", i))
	}
	b, _ := g.ui.Bounds(rows[1])
	touchDown(w, b.Center())
	run(12)
	if rows[1].squash.Value() < 0.5 || rows[1].touch.shine.Value() < 0.5 {
		t.Fatalf("a held row shows its press at %v and its glow at %v", rows[1].squash.Value(), rows[1].touch.shine.Value())
	}
	touchUp(w, b.Center())
	run(1)
	b0, _ := g.ui.Bounds(rows[0])
	tap(w, run, b0.Center())
	b2, _ := g.ui.Bounds(rows[2])
	tap(w, run, b2.Center())
	if fmt.Sprint(got) != "[Report 1.pdf Report 0.pdf]" {
		t.Fatalf("the taps ran %v", got)
	}
}

// Space and Enter on the row with the keyboard run its OnClick, and the row shows the keyboard's ring inside its
// band.
func TestAListRowsKeys(t *testing.T) {
	clicks := 0
	r := fileRow("Notes.txt")
	r.OnClick = func(*gunim.UI) gunim.Intent { clicks++; return nil }
	w, g, run := rowsStage(t, 412, 1, r)
	w.Input(input.KeyPress{Key: input.KeyTab})
	w.Input(input.KeyRelease{Key: input.KeyTab})
	run(20)
	if g.ui.Focused() != r || r.ring.Value() < 0.99 {
		t.Fatalf("Tab gave the keyboard to %T, the row's ring at %v", g.ui.Focused(), r.ring.Value())
	}
	key(w, run, input.KeyEnter, 0)
	key(w, run, input.KeySpace, 0)
	if clicks != 2 {
		t.Fatalf("Enter and Space ran OnClick %d times", clicks)
	}
}

// With large text in a narrow window, the end's words go under the title, and where the title would still have no
// room, the lead goes. The row grows to hold its lines, with them in the middle, and a wide window takes the row back
// to one line of words beside its end.
func TestAListRowMakesRoomForLargeText(t *testing.T) {
	for _, tc := range []struct {
		width, scale     float32
		under, leadShows bool
	}{
		{412, 1, false, true},
		{412, 2, true, true},
		{200, 2, true, false},
		// The most common phone width: with the chevron, the title would keep 236 of the 256 it asks for.
		{360, 2, true, false},
		{360, 1.3, true, true},
		{1100, 2, false, true},
	} {
		r := fileRow("Insurance papers for the house.pdf")
		r.EndIcon = icon.ChevronRight
		_, _, run := rowsStage(t, tc.width, tc.scale, r)
		when := fmt.Sprintf("%v wide at %v×", tc.width, tc.scale)
		for range 3 {
			run(1)
			checkForm(t, r, when)
		}
		l := r.laid
		if l.under != tc.under || l.leadShows != tc.leadShows {
			t.Errorf("%s: the end's words under %v, the lead shows %v; want %v and %v", when, l.under, l.leadShows,
				tc.under, tc.leadShows)
		}
		if l.size.H < ListRowHeight.Default()*tc.scale-0.5 {
			t.Errorf("%s: the row is %v high", when, l.size.H)
		}
	}
}

// A row with no lead, no detail and no end keeps its title in the middle of its height, and its least height.
func TestABareListRowKeepsItsTitleInTheMiddle(t *testing.T) {
	r := NewListRow("Shares", "")
	_, _, run := rowsStage(t, 412, 1, r)
	run(1)
	checkForm(t, r, "bare")
	if r.laid.size.H != ListRowHeight.Default() {
		t.Fatalf("a bare row is %v high", r.laid.size.H)
	}
}

// A screen reader hears a list item named by its title, described by its detail and its size, which it presses.
func TestAScreenReaderHearsAListRow(t *testing.T) {
	r := fileRow("Report.pdf")
	pressed := 0
	r.OnClick = func(*gunim.UI) gunim.Intent { pressed++; return nil }
	_, g, _ := rowsStage(t, 412, 1, r)
	info := r.Access()
	if info.Role != access.RoleListItem || info.Name != "Report.pdf" || info.Description != "Changed 3 May 2026, 2.4 MB" {
		t.Fatalf("a screen reader hears %+v", info)
	}
	if !r.AccessAct(access.Request{Action: access.ActionPress}, g.ui) || pressed != 1 {
		t.Fatalf("a screen reader's press ran OnClick %d times", pressed)
	}
	r.Disabled = true
	if info := r.Access(); info.State&access.StateDisabled == 0 || len(info.Actions) != 0 {
		t.Fatalf("a disabled row reads %+v", info)
	}
}

// listRows mounts a virtual list of n file rows, 412 by 700, and returns the rows it built, by key, and the keys
// their OnClick ran for.
func listRows(tb testing.TB, n int) (*gunim.Window, *VirtualList, map[Key]*ListRow, *[]Key) {
	rows := map[Key]*ListRow{}
	var ran []Key
	l := NewVirtualList(func(k Key) gunim.Node {
		r := fileRow("File " + string(k) + ".pdf")
		r.OnClick = func(*gunim.UI) gunim.Intent { ran = append(ran, k); return nil }
		rows[k] = r
		return r
	})
	l.SetKeys(keys(n), nil)
	w, _ := stage(tb, &frame{child: NewThemed(l, Dark().With(Touch()...)), size: geom.Sz(412, 700)})
	w.Frame(time.Second / 60)
	return w, l, rows, &ran
}

// In a virtual list of 100 000 rows, a click on a row runs that row's OnClick, and the row the list picks and the
// one under its cursor glide to show it: the picked row filled and heard as selected, the cursor's row ringed. The
// picked row's fill is brighter while the keyboard is in the list.
func TestAListRowShowsWhatAVirtualListTellsIt(t *testing.T) {
	w, l, rows, ran := listRows(t, 100_000)
	if b := l.Built(); b > 30 {
		t.Fatalf("the list built %d rows", b)
	}
	h := rows["0"].laid.size.H
	click(w, 200, h*2+h/2)
	w.Frame(time.Second / 60)
	if fmt.Sprint(*ran) != "[2]" {
		t.Fatalf("a click ran %v", *ran)
	}
	do(t, w, func(u *gunim.UI) {
		l.Picked = func(k Key) bool { return k == "3" }
		l.Cursor = "4"
		u.Invalidate()
	})
	for range 30 {
		w.Frame(time.Second / 60)
	}
	if v := rows["3"].picked.Value(); v < 0.99 || rows["3"].Access().State&access.StateSelected == 0 {
		t.Fatalf("the picked row shows its pick at %v and reads %+v", v, rows["3"].Access())
	}
	if v := rows["4"].cursor.Value(); v < 0.99 || rows["5"].picked.Value() > 0 || rows["5"].cursor.Value() > 0 {
		t.Fatalf("the cursor's row shows it at %v; row 5 at %v and %v", v, rows["5"].picked.Value(),
			rows["5"].cursor.Value())
	}
	// The picked row's fill is brighter while the keyboard is on a row of the list, and pale while it is elsewhere.
	keyed := func(want float32, when string) {
		t.Helper()
		for range 30 {
			w.Frame(time.Second / 60)
		}
		if v := rows["3"].keyed.Value(); abs32(v-want) > 0.01 {
			t.Fatalf("%s, the picked row's fill is %v of the way to the keyboard's", when, v)
		}
	}
	keyed(1, "with the keyboard on row 2, which the click gave it")
	do(t, w, func(u *gunim.UI) { u.Focus(nil) })
	keyed(0, "with the keyboard gone")
	do(t, w, func(u *gunim.UI) { u.Focus(rows["6"]) })
	keyed(1, "with the keyboard on row 6")
}

func BenchmarkListRow100000Scroll(b *testing.B) {
	w, _, _, _ := listRows(b, 100_000)
	scrollFrames(b, w)
}

func BenchmarkListRow100000Hover(b *testing.B) {
	w, _, _, _ := listRows(b, 100_000)
	hoverFrames(b, w)
}

// A row with Fades fades a new title and new words at its end in as the ones before fade out, on every frame, also
// to and from no words at the end, and rests with the new ones whole. One without shows the new ones at once.
func TestAListRowFades(t *testing.T) {
	r := NewListRow("~/src", "")
	r.Fades = true
	plain := NewListRow("~/src", "")
	w, run := stage(t, &frame{child: Column(r, plain), size: geom.Sz(360, 200)})
	u := stageUI(t, w, run)
	th := u.Theme()
	size := func(n gunim.Node) geom.Size { b, _ := u.Bounds(n); return b.Size() }
	for _, change := range []struct{ title, end string }{
		{"htop", ""}, {"htop", "ended"}, {"vim notes.md", "ended"}, {"vim notes.md", ""},
	} {
		r.Title, r.End = change.title, change.end
		plain.Title, plain.End = change.title, change.end
		u.Invalidate()
		run(1)
		if a := textAlphas(paintedIn(plain, size(plain), th)); len(a) != 1 || a[0] < 0.99 {
			t.Fatalf("%v: the row without Fades paints %v, want its new words whole", change, a)
		}
		two := false
		for i := range 60 {
			run(1)
			a := textAlphas(paintedIn(r, size(r), th))
			switch {
			case len(a) > 3:
				t.Fatalf("%v, frame %d: words drawn at %v, want the old and the new at most", change, i, a)
			case len(a) > 1:
				two = true
			}
		}
		if !two {
			t.Fatalf("%v: the words before never faded out under the new", change)
		}
		if a := textAlphas(paintedIn(r, size(r), th)); len(a) != 1 || a[0] < 0.99 {
			t.Fatalf("%v: at rest the row paints %v, want its new words whole", change, a)
		}
	}
	run(30)
	if !w.Still() {
		t.Fatal("still asking for frames at rest")
	}
}

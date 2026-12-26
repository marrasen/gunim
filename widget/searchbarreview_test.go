package widget

import (
	"slices"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
)

// openSearch opens b's page by the program and lets it grow.
func openSearch(b *SearchBar, g *grab, run func(int)) {
	b.Open(g.ui)
	run(60)
}

// Opened again while it is still shrinking back into the pill, by a tap or by the program, the page comes back
// open, its field with the keyboard; the tap runs OnOpen. While it shrinks, the bar says it is not open.
func TestASearchPageOpenedAgainWhileItClosesComesBack(t *testing.T) {
	for _, byTap := range []bool{true, false} {
		var log searchLog
		b := searchSample(&log)
		w, g, run := searchStage(t, b, Light().With(Touch()...), geom.Sz(412, 800))
		u := g.ui
		openSearch(b, g, run)
		w.Input(driver.BackAsked{Time: time.Now()})
		run(3)
		if b.IsOpen() || b.Access().State.Has(access.StateExpanded) {
			t.Fatalf("tap %v: shrinking after Back, the bar says it is open", byTap)
		}
		if byTap {
			pill := b.pill.Add(inWindow(t, u, b).Min)
			tap(w, run, pill.Center())
		} else {
			b.Open(u)
		}
		run(60)
		page := b.Page()
		if !b.IsOpen() || u.Presence(page) != gunim.Present || page.in.Value() < 0.99 {
			t.Fatalf("tap %v: opened again while it closed, the page is open %v, %v, grown %v", byTap, b.IsOpen(),
				u.Presence(page), page.in.Value())
		}
		if u.Focused() != gunim.Node(page.Field()) {
			t.Fatalf("tap %v: opened again, the keyboard is on %T, want the field", byTap, u.Focused())
		}
		if want := map[bool]int{true: 1, false: 0}[byTap]; log.opened != want || log.closed != 1 {
			t.Fatalf("tap %v: OnOpen ran %d times and OnClose %d; want %d and 1", byTap, log.opened, log.closed, want)
		}
	}
}

// buttonNames lists the names of the buttons in the open dialog under n, or under n where none is open, in order.
func buttonNames(n *access.Node, out *[]string) {
	if d := dialogIn(n); d != nil {
		n = d
	}
	buttonsIn(n, out)
}

// dialogIn is the first dialog under n, or nil.
func dialogIn(n *access.Node) *access.Node {
	if n == nil || n.Role == access.RoleDialog {
		return n
	}
	for _, c := range n.Children {
		if d := dialogIn(c); d != nil {
			return d
		}
	}
	return nil
}

// buttonsIn lists the names of the buttons under n, in order.
func buttonsIn(n *access.Node, out *[]string) {
	if n.Role == access.RoleButton {
		*out = append(*out, n.Name)
	}
	for _, c := range n.Children {
		buttonsIn(c, out)
	}
}

// A screen reader hears only the buttons that show: none for a bar with no lead and no action, no × while the field
// is empty, and each as it comes, in its place.
func TestASearchBarsScreenReaderHearsOnlyWhatShows(t *testing.T) {
	var log searchLog
	b := searchSample(&log)
	b.Lead, b.Action = LeadNone, BarAction{}
	w, g, run := searchStage(t, b, Light().With(Touch()...), geom.Sz(412, 800))
	names := func() []string {
		var out []string
		buttonNames(w.Access().Root, &out)
		return out
	}
	if got := names(); !slices.Equal(got, []string{"Search Field notes"}) {
		t.Fatalf("a bar with no lead and no action reads %q", got)
	}
	b.Lead = LeadMenu
	b.Action = BarAction{Key: "voice", Icon: icon.Mic, Label: "Search by voice"}
	run(3)
	if got := names(); !slices.Equal(got, []string{"Search Field notes", "Open navigation", "Search by voice"}) {
		t.Fatalf("with a lead and an action the bar reads %q", got)
	}
	b.Lead, b.Action = LeadNone, BarAction{}
	run(3)
	openSearch(b, g, run)
	if got := names(); !slices.Equal(got, []string{"Back"}) {
		t.Fatalf("the open page with an empty field reads %q", got)
	}
	w.Input(input.TextInput{Text: "seed"})
	run(3)
	if got := names(); !slices.Equal(got, []string{"Back", "Clear search"}) {
		t.Fatalf("with text in the field the page reads %q", got)
	}
}

// A search under way shows a bar of work and the page reads busy; the count found is told to a screen reader as it
// changes, and with none the page says so in place of the results, until a search runs again.
func TestASearchPageTellsWhatItFound(t *testing.T) {
	var log searchLog
	b := searchSample(&log)
	w, g, run := searchStage(t, b, Light().With(Touch()...), geom.Sz(412, 800))
	u := g.ui
	openSearch(b, g, run)
	page := b.Page()
	page.SetSearching(true, u)
	run(3)
	if _, in := u.Bounds(page.busy); !in || !page.Access().State.Has(access.StateBusy) {
		t.Fatalf("searching, the bar of work is in the tree %v and the page reads %+v", in, page.Access().State)
	}
	page.SetFound(5, u)
	page.SetFound(5, u)
	page.SetSearching(false, u)
	page.SetFound(0, u)
	run(3)
	if _, in := u.Bounds(page.busy); in || page.Access().State.Has(access.StateBusy) {
		t.Fatal("done searching, the page still shows its bar of work")
	}
	nothing, in := u.Bounds(page.nothing)
	head := inWindow(t, u, page.Field())
	if !in || page.nothing.Text != SearchBarNothing.Default() || nothing.Min.Y < head.Max.Y {
		t.Fatalf("with nothing found the words %q are in the tree %v at %v", page.nothing.Text, in, nothing)
	}
	if got, want := w.Offscreen().Announced(), []string{"Results: 5", "No results"}; !slices.Equal(got, want) {
		t.Fatalf("a screen reader heard %q, want %q", got, want)
	}
	page.SetSearching(true, u)
	run(3)
	if _, in := u.Bounds(page.nothing); in {
		t.Fatal("searching again, the page still says nothing was found")
	}
	page.SetFound(-1, u)
	page.SetSearching(false, u)
	run(3)
	if _, in := u.Bounds(page.nothing); in || len(w.Offscreen().Announced()) != 2 {
		t.Fatalf("with the count unsaid, the words show %v and a screen reader heard %q", in, w.Offscreen().Announced())
	}
}

// The field asks a phone's keyboard for a Search key, whose Enter runs OnCommit with the query.
func TestASearchPagesEnterSearches(t *testing.T) {
	var log searchLog
	b := searchSample(&log)
	var committed []string
	b.Page().OnCommit = func(q string, _ *gunim.UI) gunim.Intent { committed = append(committed, q); return nil }
	w, g, run := searchStage(t, b, Light().With(Touch()...), geom.Sz(412, 800))
	openSearch(b, g, run)
	if st := b.Page().Field().TextState(); !st.Search || st.Multiline {
		t.Fatalf("the field tells the keyboard %+v; want Search", st)
	}
	w.Input(input.TextInput{Text: "seed"})
	w.Input(input.KeyPress{Key: input.KeyEnter})
	run(3)
	if !slices.Equal(committed, []string{"seed"}) || !b.IsOpen() {
		t.Fatalf("Enter committed %q and left the page open %v", committed, b.IsOpen())
	}
}

// A bar made with no page opens an empty one, which shows the results the program gives it, and changes them.
func TestASearchPageTakesItsResultsLater(t *testing.T) {
	b := NewSearchBar("Search Field notes", nil)
	_, g, run := searchStage(t, b, Light().With(Touch()...), geom.Sz(412, 800))
	u := g.ui
	openSearch(b, g, run)
	first, second := NewLabel("Seed order.ods"), NewLabel("Seeds 2026")
	b.Page().SetResults(first, u)
	run(3)
	r := inWindow(t, u, first)
	if r.Min.Y < inWindow(t, u, b.Page().Field()).Max.Y {
		t.Fatalf("the results stand at %v, over the field", r)
	}
	b.Page().SetResults(second, u)
	run(3)
	if _, in := u.Bounds(first); in || b.Page().Results() != gunim.Node(second) {
		t.Fatal("the results given before stay in the page")
	}
	inWindow(t, u, second)
}

// A bar the program takes out of the tree takes its open page with it: the page goes, the keyboard lands on a node
// still in the window, and nothing strays.
func TestASearchBarTakenAwayTakesItsPage(t *testing.T) {
	var log searchLog
	b := searchSample(&log)
	other := NewButton("Field notes")
	g := &grab{child: Column(b, other)}
	w := gunimtest.NewWith(t, gunim.WindowOptions{Size: geom.Sz(412, 800), Root: NewSurface(),
		Theme: Light().With(Touch()...)})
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
	u.Focus(other)
	run(2)
	openSearch(b, g, run)
	u.Remove(b)
	run(60)
	if _, in := u.Bounds(b.Page()); in || b.IsOpen() {
		t.Fatalf("with its bar gone the page is in the tree %v, open %v", in, b.IsOpen())
	}
	if f := u.Focused(); f != gunim.Node(other) {
		t.Fatalf("with the bar and its page gone the keyboard is on %T, want the button it was on before", f)
	}
	if f := u.Focused(); f != nil {
		if _, in := u.Bounds(f); !in {
			t.Fatalf("the keyboard is on %T %p (other %p, presence %v), which is not in the window", f, f, other, u.Presence(f))
		}
	}
	w.Input(driver.BackAsked{Time: time.Now()})
	run(5)
	if s := w.Strays(); len(s) > 0 {
		t.Fatalf("strays: %v", s)
	}
}

// The page shrinks back to where the pill stands as it closes, after the phone turned, and fills the window as it
// is now while it is open; the results follow the keyboard as it grows and shrinks.
func TestASearchPageFollowsTheWindowAndTheKeyboard(t *testing.T) {
	var log searchLog
	b := searchSample(&log)
	w, g, run := searchStage(t, b, Light().With(Touch()...), geom.Sz(412, 800))
	u := g.ui
	openSearch(b, g, run)
	page := b.Page()
	w.Offscreen().SetKeyboardCover(300)
	run(10)
	if r := inWindow(t, u, page.Results()); r.Max.Y > 500.5 {
		t.Fatalf("with the keyboard 300 high the results end at %v", r.Max.Y)
	}
	w.Offscreen().SetKeyboardCover(200)
	run(10)
	if r := inWindow(t, u, page.Results()); r.Max.Y < 599.5 || r.Max.Y > 600.5 {
		t.Fatalf("with the keyboard 200 high the results end at %v, want 600", r.Max.Y)
	}
	w.Offscreen().SetKeyboardCover(0)
	w.Offscreen().Resize(geom.Sz(800, 412))
	run(10)
	if r := inWindow(t, u, page); r.Max.X < 800 || r.Max.Y < 412 {
		t.Fatalf("turned to 800×412 the page stands at %v", r)
	}
	if r := inWindow(t, u, page.Results()); r.Max.X < 800 || r.Max.Y > 412.5 {
		t.Fatalf("turned to 800×412 the results stand at %v", r)
	}
	w.Input(driver.BackAsked{Time: time.Now()})
	run(1)
	want := b.pill.Add(inWindow(t, u, b).Min)
	if page.from != want || want.Size().W < 700 {
		t.Fatalf("closing after the turn, the page shrinks to %v; the pill stands at %v", page.from, want)
	}
}

// Close and SetQuery act for the program: SetQuery runs no OnChange, the query stays for the next open, and Close
// closes with no OnClose. The bar gives the page its hint at each open, and a disabled bar opens nothing.
func TestASearchPageForTheProgram(t *testing.T) {
	var log searchLog
	b := searchSample(&log)
	_, g, run := searchStage(t, b, Light().With(Touch()...), geom.Sz(412, 800))
	u := g.ui
	page := b.Page()
	page.SetQuery("seed", u)
	openSearch(b, g, run)
	if page.Query() != "seed" || len(log.changes) != 0 {
		t.Fatalf("SetQuery left %q and OnChange heard %v", page.Query(), log.changes)
	}
	page.Close(u)
	run(60)
	if b.IsOpen() || log.closed != 0 {
		t.Fatalf("after Close the page is open %v, OnClose ran %d times", b.IsOpen(), log.closed)
	}
	b.Hint = "Search Cabin 2026"
	openSearch(b, g, run)
	if page.Hint != "Search Cabin 2026" || page.Access().Name != "Search Cabin 2026" || page.Query() != "seed" {
		t.Fatalf("opened again the page's hint is %q and its query %q", page.Hint, page.Query())
	}
	page.Close(u)
	run(60)
	b.Disabled = true
	run(3)
	b.Open(u)
	run(30)
	if b.IsOpen() {
		t.Fatal("a disabled bar opened its page")
	}
}

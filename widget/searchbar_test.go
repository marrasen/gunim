package widget

import (
	"fmt"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/theme"
)

// searchLog is what a search bar's and its page's callbacks heard.
type searchLog struct {
	opened, closed, lead int
	actions, changes     []string
}

// searchSample is a bar with ☰ and a voice action, opening a page of a folder's rows, its callbacks noted in log.
func searchSample(log *searchLog) *SearchBar {
	rows := make([]gunim.Node, 0, 20)
	for i := range 20 {
		rows = append(rows, NewListRow(fmt.Sprintf("Seed order %d.ods", i+1), "Changed 2 May 2026"))
	}
	page := NewSearchPage(NewScroll(Column(rows...)))
	page.OnChange = func(q string, _ *gunim.UI) gunim.Intent { log.changes = append(log.changes, q); return nil }
	page.OnClose = func(*gunim.UI) gunim.Intent { log.closed++; return nil }
	b := NewSearchBar("Search Field notes", page)
	b.Lead = LeadMenu
	b.Action = BarAction{Key: "voice", Icon: icon.Mic, Label: "Search by voice"}
	b.OnLead = func(*gunim.UI) gunim.Intent { log.lead++; return nil }
	b.OnAction = func(k Key, _ *gunim.UI) gunim.Intent { log.actions = append(log.actions, string(k)); return nil }
	b.OnOpen = func(*gunim.UI) gunim.Intent { log.opened++; return nil }
	return b
}

// searchStage stands b at the top of a page of words in a phone window of size, in th, under a status bar 24 high.
func searchStage(t *testing.T, b *SearchBar, th theme.Theme, size geom.Size) (*gunim.Window, *grab, func(int)) {
	t.Helper()
	g := &grab{child: Column(b, NewLabel("Field notes"))}
	w := gunimtest.NewWith(t, gunim.WindowOptions{Size: size, Root: NewSurface(), Theme: th})
	w.PaintWhenLooked(false)
	w.Offscreen().SetSafeArea(geom.Insets{Top: 24})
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
	return w, g, run
}

// inWindow is n's place in the window.
func inWindow(t *testing.T, u *gunim.UI, n gunim.Node) geom.Rect {
	t.Helper()
	r, ok := u.Bounds(n)
	if !ok {
		t.Fatalf("%T has no place in the window", n)
	}
	return r
}

// A finger's tap on the pill opens the page over the whole window, its field with the keyboard, so a phone's keyboard
// comes up, and the results under the head row, down to the keyboard. Typing reaches OnChange, × empties the field,
// and a phone's Back closes the page, the keyboard going back to the bar.
func TestASearchBarOpensItsPageWithTheKeyboard(t *testing.T) {
	var log searchLog
	b := searchSample(&log)
	w, g, run := searchStage(t, b, Light().With(Touch()...), geom.Sz(412, 800))
	u := g.ui
	bar := inWindow(t, u, b)
	if bar.Min.Y < 24 {
		t.Fatalf("the bar stands at %v, under the status bar", bar)
	}
	pill := b.pill.Add(bar.Min)
	tap(w, run, geom.Pt(pill.Center().X, pill.Center().Y))
	run(60)
	page := b.Page()
	if !b.IsOpen() || log.opened != 1 || u.Presence(page) != gunim.Present {
		t.Fatalf("after a tap on the pill the page is open %v, %v, with OnOpen run %d times", b.IsOpen(),
			u.Presence(page), log.opened)
	}
	if u.Focused() != gunim.Node(page.Field()) || !u.FocusTakesText() {
		t.Fatalf("the open page's keyboard is on %T, want its field", u.Focused())
	}
	// The window's root keeps the page clear of the status bar, and its ground runs on up under it.
	if got := inWindow(t, u, page); got.Min.Y > 24 || got.Max.Y < 800 {
		t.Fatalf("the page stands at %v, not over the whole window", got)
	}
	w.Offscreen().SetKeyboardCover(300)
	run(10)
	res := inWindow(t, u, page.Results())
	field := inWindow(t, u, page.Field())
	if field.Min.Y < 24 || res.Min.Y < field.Max.Y || res.Max.Y > 500.5 || res.Size().H < 100 {
		t.Fatalf("the field stands at %v and the results at %v; want the field under the status bar and the "+
			"results under it, down to the keyboard at 500", field, res)
	}
	w.Input(input.TextInput{Text: "seed"})
	run(5)
	if page.Query() != "seed" || len(log.changes) == 0 || log.changes[len(log.changes)-1] != "seed" {
		t.Fatalf("typed seed, the query is %q and OnChange heard %v", page.Query(), log.changes)
	}
	cl := inWindow(t, u, page.clear)
	tap(w, run, cl.Center())
	run(5)
	if page.Query() != "" || log.changes[len(log.changes)-1] != "" || u.Focused() != gunim.Node(page.Field()) {
		t.Fatalf("after ×, the query is %q, OnChange heard %v and the keyboard is on %T", page.Query(), log.changes,
			u.Focused())
	}
	w.Input(input.TextInput{Text: "bird"})
	run(2)
	w.Input(driver.BackAsked{Time: time.Now()})
	run(60)
	if _, in := u.Bounds(page); b.IsOpen() || log.closed != 1 || in {
		t.Fatalf("after Back the page is open %v, in the tree %v, with OnClose run %d times", b.IsOpen(), in,
			log.closed)
	}
	if u.Focused() != gunim.Node(b) {
		t.Fatalf("the page closed, the keyboard is on %T, want the bar", u.Focused())
	}
	// It opens again, with what was typed still in it, and ← closes it too.
	b.Open(u)
	run(60)
	if !b.IsOpen() || page.Query() != "bird" || log.opened != 1 {
		t.Fatalf("opened again by the program, open %v with %q, OnOpen run %d times; want it open with bird and "+
			"OnOpen not run", b.IsOpen(), page.Query(), log.opened)
	}
	tap(w, run, inWindow(t, u, page.back).Center())
	run(60)
	if b.IsOpen() || log.closed != 2 {
		t.Fatalf("after ← the page is open %v, with OnClose run %d times", b.IsOpen(), log.closed)
	}
}

// The lead and the action are buttons of their own: their taps run OnLead and OnAction, and open no page, nor does a
// tap beside the pill. Without a lead, a magnifier stands in its place, and a tap there opens the page.
func TestASearchBarsButtonsAreTheirOwn(t *testing.T) {
	var log searchLog
	b := searchSample(&log)
	w, g, run := searchStage(t, b, Light().With(Touch()...), geom.Sz(412, 800))
	u := g.ui
	tap(w, run, inWindow(t, u, b.leadButton).Center())
	tap(w, run, inWindow(t, u, b.actionButton).Center())
	run(30)
	if log.lead != 1 || len(log.actions) != 1 || log.actions[0] != "voice" || b.IsOpen() || log.opened != 0 {
		t.Fatalf("tapped the lead and the action: OnLead %d, OnAction %v, open %v", log.lead, log.actions, b.IsOpen())
	}
	bar := inWindow(t, u, b)
	tap(w, run, geom.Pt(bar.Min.X+b.pill.Min.X/2, bar.Min.Y+b.pill.Center().Y))
	run(30)
	if b.IsOpen() {
		t.Fatal("a tap beside the pill, in the bar's margin, opened the page")
	}
	b.Lead = LeadNone
	run(3)
	tap(w, run, geom.Pt(bar.Min.X+b.pill.Min.X+30, bar.Min.Y+b.pill.Center().Y))
	run(30)
	if log.lead != 1 || !b.IsOpen() {
		t.Fatalf("with no lead, a tap where it stood ran OnLead %d times and opened the page %v", log.lead, b.IsOpen())
	}
}

// The keyboard opens the page from the pill, and a screen reader hears the pill as a button named by the hint, which
// opens a popup, expanded while open; its Press opens the page, a modal dialog named by the hint, whose Close closes it.
func TestASearchBarFromTheKeyboardAndAScreenReader(t *testing.T) {
	var log searchLog
	b := searchSample(&log)
	w, g, run := searchStage(t, b, Light().With(Touch()...), geom.Sz(412, 800))
	u := g.ui
	info := b.Access()
	if info.Role != access.RoleButton || info.Name != "Search Field notes" || !info.State.Has(access.StateHasPopup) ||
		info.State.Has(access.StateExpanded) {
		t.Fatalf("the pill reads as %+v", info)
	}
	u.Focus(b)
	run(2)
	w.Input(input.KeyPress{Key: input.KeyEnter})
	w.Input(input.KeyRelease{Key: input.KeyEnter})
	run(60)
	if !b.IsOpen() || log.opened != 1 || !b.Access().State.Has(access.StateExpanded) {
		t.Fatalf("Enter on the pill: open %v, OnOpen %d", b.IsOpen(), log.opened)
	}
	pi := b.Page().Access()
	if pi.Role != access.RoleDialog || pi.Name != "Search Field notes" || !pi.State.Has(access.StateModal) {
		t.Fatalf("the page reads as %+v", pi)
	}
	w.Input(input.KeyPress{Key: input.KeyEscape})
	run(60)
	if b.IsOpen() || log.closed != 1 {
		t.Fatalf("Escape in the page's field left it open %v, OnClose %d", b.IsOpen(), log.closed)
	}
	if !b.AccessAct(access.Request{Action: access.ActionPress}, u) {
		t.Fatal("the pill took no Press")
	}
	run(60)
	if !b.IsOpen() || log.opened != 2 {
		t.Fatalf("a screen reader's Press: open %v, OnOpen %d", b.IsOpen(), log.opened)
	}
	b.Page().AccessAct(access.Request{Action: access.ActionClose}, u)
	run(60)
	if b.IsOpen() || log.closed != 2 {
		t.Fatalf("a screen reader's Close left it open %v, OnClose %d", b.IsOpen(), log.closed)
	}
}

// At 360 wide with the text twice its size, the pill holds the hint, cut to fit, and its buttons stay inside
// it; the page's field grows likewise and its results stand under it.
func TestASearchBarHoldsLargeText(t *testing.T) {
	var log searchLog
	b := searchSample(&log)
	b.Hint = "Search all of Field notes and its shares"
	_, g, run := searchStage(t, b, theme.ScaleText(Light().With(Touch()...), 2), geom.Sz(360, 760))
	u := g.ui
	bar := inWindow(t, u, b)
	pill := b.pill.Add(bar.Min)
	// The hint at twice its size, with the pill's room above and below it.
	room := SearchBarRoom.Default()
	if hint := b.hintText.run.Height(); hint < 2*16 || b.pill.Size().H < hint+2*room-0.01 || bar.Size().H < b.pill.Size().H+2*room-0.01 {
		t.Fatalf("at 200%% the pill is %v high in a bar %v high", b.pill.Size().H, bar.Size().H)
	}
	if !b.HintCut() {
		t.Fatal("the long hint shows whole at 200% in 360")
	}
	for _, n := range []gunim.Node{b.leadButton, b.actionButton} {
		if r := inWindow(t, u, n); r.Min.X < pill.Min.X || r.Max.X > pill.Max.X || r.Min.Y < pill.Min.Y || r.Max.Y > pill.Max.Y {
			t.Fatalf("%T stands at %v, out of the pill at %v", n, r, pill)
		}
	}
	b.Open(u)
	run(60)
	f, r := inWindow(t, u, b.Page().Field()), inWindow(t, u, b.Page().Results())
	if f.Size().H <= FieldHeight.Default() || r.Min.Y < f.Max.Y {
		t.Fatalf("at 200%% the field stands at %v and the results at %v", f, r)
	}
}

// A screen reader finds the bar's button where the pill is, which alone takes a tap, not across the whole bar, with
// the lead and the action inside it.
func TestASearchBarsButtonIsItsPill(t *testing.T) {
	var log searchLog
	b := searchSample(&log)
	w, g, run := searchStage(t, b, Light().With(Touch()...), geom.Sz(412, 800))
	at, _ := g.ui.Bounds(b)
	node := find(w.Access().Root, access.RoleButton, "Search Field notes")
	if node == nil {
		t.Fatal("no button for the pill")
	}
	if want := b.pill.Add(at.Min); node.Bounds != want || node.Bounds.Size().W >= at.Size().W {
		t.Fatalf("the pill's button lies at %v, want the pill at %v, in the bar at %v", node.Bounds, want, at)
	}
	lead := find(w.Access().Root, access.RoleButton, "Open navigation")
	if lead == nil || !node.Bounds.Contains(lead.Bounds.Center()) {
		t.Fatalf("the lead at %v lies outside the pill at %v", lead, node.Bounds)
	}
	// Beside the pill, inside the bar, a tap opens nothing.
	tap(w, run, geom.Pt(at.Min.X+b.pill.Min.X/2, node.Bounds.Center().Y))
	run(30)
	if b.IsOpen() || log.opened != 0 {
		t.Fatal("a tap beside the pill opened the page")
	}
	tap(w, run, node.Bounds.Center())
	run(30)
	if !b.IsOpen() {
		t.Fatal("a tap in the middle of the pill's button left the page shut")
	}
}

package widget

import (
	"fmt"
	"slices"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// topBarStage mounts a bar with a folder page's actions over a page in a window w wide, and returns the bar.
func topBarStage(t *testing.T, w float32, th theme.Theme) (*TopBar, *gunim.Window, *grab, func(int)) {
	t.Helper()
	b := NewTopBar("Documents")
	b.Lead = LeadBack
	b.SetActions(topBarActions(), nil)
	win, g, run := phoneStage(t, geom.Sz(w, 600), Column(b, newSpot(10, 10)))
	if th.Name != "" {
		win.RegisterTheme(th)
		if err := win.Client().SetTheme(th.Name); err != nil {
			t.Fatal(err)
		}
		run(60)
	}
	return b, win, g, run
}

// onBar returns the actions whose buttons stand on the bar, in order, and whether the menu's button shows.
func onBar(b *TopBar, u *gunim.UI) (keys []Key, menu bool) {
	for i, ib := range b.buttons {
		if _, ok := u.Bounds(ib); ok && b.shown[i].Value() > 0.99 {
			keys = append(keys, b.actions[i].Key)
		}
	}
	_, menu = u.Bounds(b.more)
	return keys, menu && b.moreV.Value() > 0.99
}

// The actions that stand on the bar are the first that leave the title its room, and the rest are in the menu, at
// a narrow phone's width, a phone's, a tablet's and a desktop's, in each theme's text size.
func TestATopBarFoldsTheActionsThatHaveNoRoomIntoItsMenu(t *testing.T) {
	for _, th := range []theme.Theme{{}, Light().With(Touch()...), theme.ScaleText(Dark().With(Touch()...), 2)} {
		for _, width := range []float32{280, 360, 412, 600, 840, 1280} {
			t.Run(fmt.Sprintf("%s/%v", th.Name, width), func(t *testing.T) {
				b, _, g, run := topBarStage(t, width, th)
				run(30)
				keys, menu := onBar(b, g.ui)
				all := []Key{"search", "grid", "sort", "select"}
				if !slices.Equal(keys, all[:len(keys)]) {
					t.Fatalf("the bar shows %v, want the first of %v", keys, all)
				}
				if !menu {
					t.Fatal("the menu's button is missing, with Settings kept in the menu")
				}
				var inMenu []string
				for _, it := range b.more.Items() {
					inMenu = append(inMenu, it.Label)
				}
				if len(inMenu)+len(keys) != len(b.actions) || inMenu[len(inMenu)-1] != "Settings" {
					t.Fatalf("the menu holds %v beside %v on the bar", inMenu, keys)
				}
				live := g.ui.Theme()
				size := TopBarTitleSize.Get(live)
				want := min(b.titleText.run.Advance, TopBarTitleRoom.Get(live)*size)
				if b.titleRoom+0.5 < want && len(keys) > 0 {
					t.Fatalf("the title has %v, want %v with %d actions on the bar", b.titleRoom, want, len(keys))
				}
				// One more action would have cut into the title's room.
				if len(keys) < len(all) && b.titleRoom-TopBarButton.Get(live) >= want {
					t.Fatalf("the title has %v, room for another action past %v", b.titleRoom, want)
				}
				if width >= 840 && len(keys) != 4 {
					t.Fatalf("at %v the bar shows %v, want all four", width, keys)
				}
			})
		}
	}
}

// As the window narrows, an action folds into the menu: its button fades as the buttons before it slide up, on
// every frame, and the title's room only grows.
func TestATopBarsActionFoldsAway(t *testing.T) {
	b, w, g, run := topBarStage(t, 840, theme.Theme{})
	run(10)
	if keys, _ := onBar(b, g.ui); len(keys) != 4 {
		t.Fatalf("the bar shows %v at 840", keys)
	}
	// Each button's place from the window's end, which moves with the window at once.
	fromEnd := func(ib *IconButton, width float32) (float32, bool) {
		r, ok := g.ui.Bounds(ib)
		return width - r.Min.X, ok
	}
	prev := map[*IconButton]float32{}
	for _, ib := range b.buttons {
		prev[ib], _ = fromEnd(ib, 840)
	}
	w.Offscreen().Resize(geom.Sz(412, 600))
	var lastShown []float32
	for f := range 40 {
		run(1)
		shown := make([]float32, len(b.shown))
		for i, v := range b.shown {
			shown[i] = clamp01(v.Value())
			if i < len(lastShown) && shown[i] > lastShown[i]+1e-3 && v.Target() == 0 {
				t.Fatalf("frame %d: action %d went back from %v to %v as it folds", f, i, lastShown[i], shown[i])
			}
		}
		lastShown = shown
		for _, ib := range b.buttons {
			x, ok := fromEnd(ib, 412)
			if !ok {
				continue
			}
			if d := x - prev[ib]; d > 24 || d < -24 {
				t.Fatalf("frame %d: %s jumped from %v to %v from the end", f, ib.Tooltip, prev[ib], x)
			}
			prev[ib] = x
		}
	}
	keys, menu := onBar(b, g.ui)
	if len(keys) == 4 || !menu {
		t.Fatalf("at 412 the bar shows %v and the menu %v", keys, menu)
	}
	// The folded buttons have left the tree.
	for i, ib := range b.buttons {
		if _, ok := g.ui.Bounds(ib); ok && b.shown[i].Target() == 0 {
			t.Fatalf("%s is still in the tree once folded", b.actions[i].Key)
		}
	}
	// And they come back as it widens.
	w.Offscreen().Resize(geom.Sz(1280, 600))
	run(40)
	if keys, _ := onBar(b, g.ui); len(keys) != 4 {
		t.Fatalf("at 1280 the bar shows %v", keys)
	}
}

// Picked from the menu, a folded action runs OnAction with its key, as its button would.
func TestATopBarsMenuRunsTheFoldedAction(t *testing.T) {
	b, w, g, run := topBarStage(t, 360, theme.Theme{})
	var got []Key
	b.OnAction = func(k Key, _ *gunim.UI) gunim.Intent {
		got = append(got, k)
		return nil
	}
	led := 0
	b.OnLead = func(*gunim.UI) gunim.Intent {
		led++
		return nil
	}
	run(5)
	keys, _ := onBar(b, g.ui)
	r, _ := g.ui.Bounds(b.buttons[0])
	tap(w, run, r.Center())
	if !slices.Equal(got, []Key{"search"}) {
		t.Fatalf("a tap on Search ran %v", got)
	}
	r, _ = g.ui.Bounds(b.leadButton)
	tap(w, run, r.Center())
	if led != 1 {
		t.Fatalf("a tap on the lead ran OnLead %d times", led)
	}
	r, _ = g.ui.Bounds(b.more)
	click(w, r.Center().X, r.Center().Y)
	run(20)
	if !b.MenuOpen() {
		t.Fatal("the menu did not open")
	}
	m := b.more.menu()
	pick := len(m.Items()) - 1
	m.pick(pick, g.ui)
	run(20)
	if want := []Key{"search", "settings"}; !slices.Equal(got, want) {
		t.Fatalf("picks ran %v, want %v (on the bar: %v)", got, want, keys)
	}
}

// Tab goes to the lead, then each action on the bar, then the menu's button, and Enter presses.
func TestTabWalksATopBarsButtonsInOrder(t *testing.T) {
	b, w, g, run := topBarStage(t, 412, theme.Theme{})
	var got []Key
	b.OnAction = func(k Key, _ *gunim.UI) gunim.Intent {
		got = append(got, k)
		return nil
	}
	run(5)
	keys, _ := onBar(b, g.ui)
	want := make([]gunim.Node, 0, len(keys)+2)
	want = append(want, b.leadButton)
	for i := range keys {
		want = append(want, b.buttons[i])
	}
	want = append(want, b.more)
	for i, n := range want {
		w.Input(input.KeyPress{Key: input.KeyTab})
		w.Input(input.KeyRelease{Key: input.KeyTab})
		run(1)
		if g.ui.Focused() != n {
			t.Fatalf("Tab %d put the keyboard on %T, want %T", i+1, g.ui.Focused(), n)
		}
	}
	w.Input(input.KeyPress{Key: input.KeyTab, Mods: input.ModShift})
	w.Input(input.KeyRelease{Key: input.KeyTab, Mods: input.ModShift})
	run(1)
	w.Input(input.KeyPress{Key: input.KeyEnter})
	w.Input(input.KeyRelease{Key: input.KeyEnter})
	run(1)
	if len(got) != 1 || got[0] != keys[len(keys)-1] {
		t.Fatalf("Enter on the last action ran %v, want %v", got, keys[len(keys)-1])
	}
}

// A folding action that has the keyboard gives it to the menu's button, where the action went.
func TestAFoldingActionGivesTheKeyboardToTheMenu(t *testing.T) {
	b, w, g, run := topBarStage(t, 1280, theme.Theme{})
	run(5)
	g.ui.Focus(b.buttons[3])
	run(1)
	w.Offscreen().Resize(geom.Sz(412, 600))
	run(40)
	if g.ui.Focused() != gunim.Node(b.more) {
		t.Fatalf("the keyboard is on %T, want the menu's button", g.ui.Focused())
	}
}

// The bar lifts as the page scrolls from its top: its ground glides to the lifted ground and a hairline fades in,
// and both go as it scrolls back.
func TestATopBarLiftsAsThePageScrolls(t *testing.T) {
	b := NewTopBar("Long page")
	rows := make([]gunim.Node, 60)
	for i := range rows {
		rows[i] = NewLabel(fmt.Sprintf("Row %d", i))
	}
	s := NewScroll(Column(rows...))
	b.Lifts(s)
	page := NewOverlay(s)
	_, g, run := phoneStage(t, geom.Sz(412, 600), Column(b, page))
	run(5)
	if b.Lifted() || b.lift.Value() != 0 {
		t.Fatal("the bar is lifted over a page at its top")
	}
	s.JumpTo(200)
	last := float32(0)
	for f := range 30 {
		run(1)
		v := clamp01(b.lift.Value())
		if v < last-1e-4 {
			t.Fatalf("frame %d: the lift went back from %v to %v", f, last, v)
		}
		last = v
	}
	if !b.Lifted() || last < 0.99 {
		t.Fatalf("the bar is at %v once the page scrolled", last)
	}
	live := g.ui.Theme()
	if got := b.ground(live); got != colorOr(TopBarLifted, MenubarFill, live) {
		t.Fatalf("the lifted ground is %v", got)
	}
	ops := paintedIn(b, geom.Sz(412, 64), live)
	if !hasHairline(ops, 412) {
		t.Fatal("a lifted bar draws no hairline along its foot")
	}
	s.JumpTo(0)
	run(30)
	if b.Lifted() || b.lift.Value() > 0.01 {
		t.Fatalf("the bar is still lifted at %v over the page at its top", b.lift.Value())
	}
}

// hasHairline reports whether ops draw a rect across the whole width w, a pixel or two high.
func hasHairline(ops []paint.Op, w float32) bool {
	for _, op := range ops {
		if r, ok := op.(*paint.RRectOp); ok && r.Rect.Size().W >= w-0.5 && r.Rect.Size().H <= 2 {
			return true
		}
	}
	return false
}

// Tinted, the title and the icons read at 4.5:1 on the tinted ground, in each theme, and the tint glides in.
func TestATintedTopBarsWordsReadOnItsGround(t *testing.T) {
	for _, th := range []theme.Theme{Dark(), Light(), Dark().With(Touch()...), Light().With(Touch()...),
		ForLook(Dark(), contrastLook)} {
		live := theme.NewLive(th)
		b := NewTopBar("2 selected")
		b.SetTinted(true, nil)
		if r := paint.ContrastRatio(b.inkNow(live), b.ground(live)); r < 4.5 {
			t.Errorf("%s: the tinted ink reads at %.2f:1", th.Name, r)
		}
		b.SetTinted(false, nil)
		if r := paint.ContrastRatio(b.inkNow(live), b.ground(live)); r < 4.5 {
			t.Errorf("%s: the plain ink reads at %.2f:1", th.Name, r)
		}
		if r := paint.ContrastRatio(b.ground(live), TopBarTint.Get(live)); r < 1.05 {
			t.Errorf("%s: the tinted ground is the plain one, %.2f:1", th.Name, r)
		}
	}
	b, _, g, run := topBarStage(t, 412, theme.Theme{})
	b.SetTinted(true, g.ui)
	last := float32(0)
	for f := range 40 {
		run(1)
		v := b.tint.Value()
		if f == 0 && v >= 0.99 {
			t.Fatal("the tint jumped in")
		}
		if v < last-0.05 {
			t.Fatalf("frame %d: the tint went back from %v to %v", f, last, v)
		}
		last = v
	}
	if last < 0.99 {
		t.Fatalf("the tint stands at %v", last)
	}
}

// A screen reader hears the title as a heading, and names the lead, each action on the bar and the menu's button.
func TestAScreenReaderNamesATopBarsButtons(t *testing.T) {
	b, w, _, run := topBarStage(t, 412, theme.Theme{})
	w.Offscreen().ListenForAccess()
	run(3)
	tree := w.Offscreen().AccessTree()
	if find(tree.Root, access.RoleHeading, "Documents") == nil {
		t.Fatalf("no heading for the title:\n%s", treeText(tree.Root))
	}
	for _, name := range []string{"Back", "Search", "Show as grid", "More options"} {
		if find(tree.Root, access.RoleButton, name) == nil {
			t.Fatalf("no button named %q:\n%s", name, treeText(tree.Root))
		}
	}
	// A folded action reads only in the menu.
	if n := len(named(tree.Root, "Settings")); n != 0 {
		t.Fatalf("Settings, in the menu, reads %d times on the bar:\n%s", n, treeText(tree.Root))
	}
	_ = b
}

// SetActions keeps a button by its key, so the keyboard stays on it, and a new action fades in.
func TestATopBarKeepsAnActionsButtonByItsKey(t *testing.T) {
	b, _, g, run := topBarStage(t, 1280, theme.Theme{})
	run(5)
	search := b.buttons[0]
	g.ui.Focus(search)
	acts := topBarActions()
	acts = append([]BarAction{{Key: "new", Label: "New folder"}}, acts...)
	b.SetActions(acts, g.ui)
	if b.buttons[1] != search {
		t.Fatal("Search lost its button")
	}
	if v := b.shown[0].Value(); v != 0 {
		t.Fatalf("the new action shows at %v at once", v)
	}
	run(30)
	if g.ui.Focused() != gunim.Node(search) {
		t.Fatalf("the keyboard left Search for %T", g.ui.Focused())
	}
	if v := b.shown[0].Value(); v < 0.99 {
		t.Fatalf("the new action shows at %v", v)
	}
}

// The title is cut with "…" to the room the actions leave it, and the bar paints inside its box.
func TestATopBarCutsItsTitleAndKeepsInsideItsBox(t *testing.T) {
	b := NewTopBar("Receipts and statements from the summer of 2026")
	b.Lead = LeadBack
	b.SetActions(topBarActions(), nil)
	box := geom.Sz(360, 64)
	live := theme.NewLive(Dark())
	b.Layout(gunim.Tight(box), gunim.Frame{Scale: 1, Theme: live}, gunim.Children{})
	ops := paintedIn(b, box, live)
	if s := spills(ops, box, 3); len(s) > 0 {
		t.Fatalf("the bar paints outside its box: %v", s)
	}
	if !b.TitleCut() {
		t.Fatal("the long title was not cut")
	}
}

// Actions with no Key keep their buttons, and the keyboard, when the same actions are set again: the button at each
// place stays, still showing.
func TestATopBarKeepsTheButtonsOfActionsWithNoKey(t *testing.T) {
	b := NewTopBar("Notes")
	acts := []BarAction{{Icon: icon.Search, Label: "Search"}, {Icon: icon.Share2, Label: "Share"}}
	b.SetActions(acts, nil)
	_, g, run := phoneStage(t, geom.Sz(412, 600), Column(b, newSpot(10, 10)))
	run(10)
	first := b.buttons[0]
	g.ui.Focus(first)
	run(1)
	b.SetActions(slices.Clone(acts), g.ui)
	for range 20 {
		run(1)
		if b.buttons[0] != first || b.shown[0].Value() < 0.999 {
			t.Fatalf("the first button changed, or shows %v, as the same actions were set again", b.shown[0].Value())
		}
	}
	if g.ui.Focused() != gunim.Node(first) {
		t.Errorf("the keyboard went to %v", g.ui.Focused())
	}
}

// A disabled action folded into the menu keeps its reason, for a screen reader.
func TestAFoldedActionKeepsItsWhy(t *testing.T) {
	b := NewTopBar("Documents")
	b.SetActions([]BarAction{{Key: "share", Icon: icon.Share2, Label: "Share", InMenu: true, Disabled: true,
		Why: "Pick a file to share"}}, nil)
	_, _, run := phoneStage(t, geom.Sz(412, 600), Column(b, newSpot(10, 10)))
	run(5)
	items := b.more.Items()
	if len(items) != 1 || items[0].Why != "Pick a file to share" || !items[0].Disabled {
		t.Fatalf("the menu holds %+v", items)
	}
	m := NewMenu(items)
	if info := m.Access(); len(info.Parts) != 1 || info.Parts[0].Description != "Pick a file to share" {
		t.Errorf("a screen reader hears %+v", info.Parts)
	}
}

// A bar whose actions and fold stay the same allocates nothing to fill its menu or keep its buttons, as on every
// frame a page under it scrolls.
func TestATopBarAtRestAllocatesNothingInItsLayout(t *testing.T) {
	b, _, _, run := topBarStage(t, 360, theme.Theme{})
	run(30)
	if n := testing.AllocsPerRun(50, b.fillMenu); n != 0 {
		t.Errorf("filling the menu allocates %v times", n)
	}
	if n := testing.AllocsPerRun(50, func() { _ = b.wanted() }); n != 0 {
		t.Errorf("counting the buttons the bar holds allocates %v times", n)
	}
}

// An action set once the bar is laid out that the bar has no room for goes straight into the menu: on no frame does
// its button show on the bar, whether the program set it with the UI or without, and whether it is new or takes over
// the button of an action with no Key at its place.
func TestANewActionWithNoRoomNeverShowsOnTheBar(t *testing.T) {
	for _, withUI := range []bool{true, false} {
		b, _, g, run := topBarStage(t, 360, theme.Theme{})
		run(10)
		u := g.ui
		if !withUI {
			u = nil
		}
		// Two keyless actions that fit, and then five, the last three keyless too.
		b.SetActions([]BarAction{{Icon: icon.Search, Label: "Search"}, {Icon: icon.Grid2x2, Label: "Grid"}}, u)
		run(30)
		b.SetActions([]BarAction{{Key: "a", Icon: icon.Star, Label: "Star"}, {Key: "b", Icon: icon.Share2, Label: "Share"},
			{Icon: icon.Trash, Label: "Delete"}, {Icon: icon.Copy, Label: "Copy"}, {Icon: icon.Pencil, Label: "Rename"}}, u)
		on, _ := b.fold(360, g.ui.Theme())
		for frame := range 30 {
			run(1)
			for i := on; i < len(b.actions); i++ {
				if v := b.shown[i].Value(); v > 0.001 {
					t.Fatalf("with UI %v, frame %d: %q, with no room, shows %v on the bar", withUI, frame, b.actions[i].Label, v)
				}
			}
		}
	}
}

package widget

import (
	"fmt"
	"image/color"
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

// navDo runs fn on the UI goroutine of a staged list.
type navDo struct{ fn func(u *gunim.UI) }

// stageSidebar stages n, and returns a function that runs fn in the window and then a frame.
func stageSidebar(t *testing.T, n *NavList) (w *gunim.Window, run func(int), on func(func(*gunim.UI))) {
	t.Helper()
	w, run = stageNav(t, n)
	gunim.RegisterPatch(w, "stage", func(_ gunim.Node, d navDo, u *gunim.UI) { d.fn(u) })
	on = func(fn func(*gunim.UI)) {
		t.Helper()
		if err := w.Client().Patch("stage", navDo{fn}); err != nil {
			t.Fatal(err)
		}
		run(1)
	}
	return w, run, on
}

// navNode is a row's own node: h high, as wide as it is given, filled so it shows.
type navNode struct{ h float32 }

func (z *navNode) Layout(c gunim.Constraints, _ gunim.Frame, _ gunim.Children) geom.Size {
	return c.Constrain(geom.Sz(c.Min.W, z.h))
}

func (z *navNode) Paint(p *paint.Painter, _ gunim.Frame, box geom.Size, _ gunim.Children) {
	p.RRect(geom.Rect{Max: box.Point()}, 0, paint.Solid(color.NRGBA{R: 0xb4, G: 0x58, B: 0x8c, A: 0xff}))
}

var (
	navGreen = color.NRGBA{R: 0x3f, G: 0xbf, B: 0x7f, A: 0xff}
	navGrey  = color.NRGBA{R: 0x7b, G: 0x82, B: 0x91, A: 0xff}
)

// navRuns returns the text ops among ops whose lines start between top and bottom.
func navRuns(ops []paint.Op, top, bottom float32) []*paint.TextOp {
	var out []*paint.TextOp
	for _, op := range ops {
		if o, ok := op.(*paint.TextOp); ok && o.Transform.F >= top && o.Transform.F < bottom {
			out = append(out, o)
		}
	}
	return out
}

// navIcons returns the colours of the icons among ops that start between top and bottom.
func navIcons(ops []paint.Op, top, bottom float32) []color.NRGBA {
	var out []color.NRGBA
	for _, op := range ops {
		if o, ok := op.(*paint.MaskOp); ok && o.Rect.Min.Y+o.Transform.F >= top && o.Rect.Min.Y+o.Transform.F < bottom {
			out = append(out, o.Color)
		}
	}
	return out
}

// A row shows a badge of words in its tone, with a dot before them where it asks for one, and reads it out.
func TestANavListShowsABadgeOfWordsWithADot(t *testing.T) {
	n := NewNavList(
		NavItem{Label: "Everything", Icon: icon.Monitor, Badge: "1 in", BadgeDot: true, BadgeInk: theme.Fixed(navGreen),
			BadgeFace: BoldFont},
		NavItem{Label: "Demo for Kim", Icon: icon.Share2, Badge: "Off", BadgeInk: theme.Fixed(navGrey)},
		NavItem{Label: "Relays", Icon: icon.Server, Count: 2, BadgeLabel: "2 relays"},
	)
	live := laidNav(n, Dark())
	ops := paintedIn(n, n.size, live)
	words := func(i int, ink color.NRGBA) *paint.TextOp {
		t.Helper()
		for _, o := range navRuns(ops, n.top(i), n.top(i)+n.height(i)) {
			if o.Color == ink {
				return o
			}
		}
		t.Fatalf("row %d draws no words in %v", i, ink)
		return nil
	}
	if got, want := words(0, navGreen).Glyphs, faceIn(BoldFont, live).Shape("1 in", BadgeSize.Get(live)).Glyphs; !slices.Equal(got, want) {
		t.Fatalf("the first badge draws %d glyphs, want \"1 in\" in the bold face", len(got))
	}
	if got, want := words(1, navGrey).Glyphs, faceIn(Font, live).Shape("Off", BadgeSize.Get(live)).Glyphs; !slices.Equal(got, want) {
		t.Fatalf("the second badge draws %d glyphs, want \"Off\"", len(got))
	}
	words(2, Accent.Get(live))
	d := NavBadgeDot.Get(live)
	var dots int
	for _, r := range rrects(ops) {
		if r.Fill.Solid == navGreen && r.Rect.Size() == geom.Sz(d, d) && r.Radius == d/2 {
			dots++
			if mid := r.Rect.Min.Y + d/2; mid < n.top(0) || mid > n.top(0)+n.height(0) {
				t.Fatalf("the dot is at %v, outside its row", r.Rect)
			}
		}
	}
	if dots != 1 {
		t.Fatalf("%d dots in the badges' green, want one, before \"1 in\"", dots)
	}
	parts := n.Access().Parts
	if parts[0].Description != "1 in" || parts[1].Description != "Off" || parts[2].Description != "2 relays" {
		t.Fatalf("the badges read as %q, %q and %q", parts[0].Description, parts[1].Description, parts[2].Description)
	}
	if out := spills(ops, n.size, 3); len(out) > 0 {
		t.Fatalf("the list draws outside its box: %v", out)
	}
}

// A badge of words that comes and goes grows and shrinks on every frame, keeping its words while it goes.
func TestANavListsBadgeOfWordsGrowsInAndOut(t *testing.T) {
	items := navPages()
	n := NewNavList(items...)
	w, run := stageNav(t, n)
	run(1)
	with := slices.Clone(items)
	with[1].Badge = "Anna in"
	if err := w.Client().Patch("stage", setNavItems{with}); err != nil {
		t.Fatal(err)
	}
	last := float32(-1)
	for f := range 40 {
		run(1)
		b := n.badges[1]
		if b == nil {
			if last < 0.99 {
				t.Fatalf("frame %d: the badge settled at %v, want grown in", f, last)
			}
			break
		}
		// Paint holds it to 1 through the spring's overshoot.
		if v := min(b.shown.Value(), 1); v < last-0.001 {
			t.Fatalf("frame %d: the badge shrank from %v to %v as it grew in", f, last, v)
		} else {
			last = v
		}
	}
	if err := w.Client().Patch("stage", setNavItems{items}); err != nil {
		t.Fatal(err)
	}
	last = 2
	for f := range 60 {
		run(1)
		b := n.badges[1]
		if b == nil {
			break
		}
		if b.text != "Anna in" {
			t.Fatalf("frame %d: the badge going out says %q, want its words", f, b.text)
		}
		if v := b.shown.Value(); v > last+0.001 {
			t.Fatalf("frame %d: the badge grew from %v to %v as it went", f, last, v)
		} else {
			last = v
		}
	}
	if n.badges[1] != nil {
		t.Fatal("the badge never went")
	}
}

// pillOps returns the pill's fills among ops.
func pillOps(ops []paint.Op, th *theme.Live) []*paint.RRectOp {
	var out []*paint.RRectOp
	sel := NavSelected.Get(th)
	for _, r := range rrects(ops) {
		if c := r.Fill.Solid; c.R == sel.R && c.G == sel.G && c.B == sel.B && c.A > 0 {
			out = append(out, r)
		}
	}
	return out
}

// A list can have no row chosen: the pill fades out where it was, and fades in on the row chosen next, without
// gliding there from where it went.
func TestANavListCanHaveNoRowChosen(t *testing.T) {
	n := NewNavList(navPages()...)
	n.SetSelected(1, nil)
	w, run := stageNav(t, n)
	run(1)
	if err := w.Client().Patch("stage", chooseNav{-1}); err != nil {
		t.Fatal(err)
	}
	if n.Selected() != 1 {
		t.Fatal("the patch ran before its frame")
	}
	last := float32(2)
	run(1)
	if n.Selected() != -1 {
		t.Fatalf("SetSelected(-1) left row %d chosen", n.Selected())
	}
	for f := range 60 {
		run(1)
		if got := n.pillRect(n.size).Min.Y; got != n.top(1) {
			t.Fatalf("frame %d: the pill fading out is at %v, want on its row at %v", f, got, n.top(1))
		}
		v := max(n.shown.Value(), 0)
		if v > last+0.001 {
			t.Fatalf("frame %d: the pill came back from %v to %v as it faded out", f, last, v)
		}
		last = v
	}
	if last > 0.001 {
		t.Fatalf("the pill rests at %v, want gone", last)
	}
	th := theme.NewLive(Dark())
	if got := pillOps(paintedIn(n, n.size, th), th); len(got) != 0 {
		t.Fatalf("with none chosen the list paints a pill: %v", got[0].Rect)
	}
	// With none chosen, new rows leave none chosen.
	if err := w.Client().Patch("stage", setNavItems{navPages()}); err != nil {
		t.Fatal(err)
	}
	run(1)
	if n.Selected() != -1 || n.shown.Value() > 0.001 {
		t.Fatalf("new rows chose row %d", n.Selected())
	}
	if err := w.Client().Patch("stage", chooseNav{3}); err != nil {
		t.Fatal(err)
	}
	last = -1
	for f := range 60 {
		run(1)
		if got := n.pillRect(n.size).Min.Y; got != n.top(3) {
			t.Fatalf("frame %d: the pill fading in is at %v, want on row 3 at %v", f, got, n.top(3))
		}
		// Paint holds it to 1 through the spring's overshoot.
		v := min(n.shown.Value(), 1)
		if v < last-0.001 {
			t.Fatalf("frame %d: the pill faded from %v to %v as it came in", f, last, v)
		}
		last = v
	}
	if last < 0.999 {
		t.Fatalf("the pill rests at %v, want whole", last)
	}
}

// The mark at the pill's left takes its width from a token, and goes at 0.
func TestANavListsMarkHidesAtZeroWidth(t *testing.T) {
	marks := func(th theme.Theme) int {
		n := NewNavList(navPages()...)
		live := laidNav(n, th)
		var got int
		for _, r := range rrects(paintedIn(n, n.size, live)) {
			if r.Fill.Solid == Accent.Get(live) {
				got++
			}
		}
		return got
	}
	if got := marks(Dark()); got != 1 {
		t.Fatalf("the dark theme draws %d marks, want one", got)
	}
	if got := marks(Dark().With(theme.Set(NavMarkWidth, 0))); got != 0 {
		t.Fatalf("at a width of 0 the list draws %d marks, want none", got)
	}
}

// Bold for the chosen row is a token: off, the chosen label is set as the others are.
func TestTheChosenRowsBoldIsAToken(t *testing.T) {
	label := func(th theme.Theme) []paint.Glyph {
		n := NewNavList(navPages()...)
		n.SetSelected(1, nil)
		live := laidNav(n, th)
		for _, o := range navRuns(paintedIn(n, n.size, live), n.top(1), n.top(1)+n.height(1)) {
			return o.Glyphs
		}
		t.Fatal("the chosen row draws no label")
		return nil
	}
	live := theme.NewLive(Dark())
	bold, plain := faceIn(BoldFont, live).Shape("Storage", TextSize.Get(live)).Glyphs,
		faceIn(Font, live).Shape("Storage", TextSize.Get(live)).Glyphs
	if got := label(Dark()); !slices.Equal(got, bold) {
		t.Fatal("by default the chosen label is set in another face than the bold one")
	}
	if got := label(Dark().With(theme.Set(NavSelectedBold, false))); !slices.Equal(got, plain) {
		t.Fatal("with nav.selected.bold off, the chosen label is set in another face than the plain one")
	}
}

// A row's icon takes an ink of its own, dimmer than the label, and the chosen row's icon another.
func TestANavListsIconsTakeTheirOwnInks(t *testing.T) {
	label, icn := color.NRGBA{R: 0xa2, G: 0xa8, B: 0xb5, A: 0xff}, color.NRGBA{R: 0x7b, G: 0x82, B: 0x91, A: 0xff}
	sel, selIcon := color.NRGBA{R: 0xe8, G: 0xea, B: 0xef, A: 0xff}, color.NRGBA{R: 0x9d, G: 0xbb, B: 0xff, A: 0xff}
	n := NewNavList(navPages()...)
	n.SetSelected(1, nil)
	live := laidNav(n, Dark().With(theme.Set(NavInk, label), theme.Set(NavIconInk, icn),
		theme.Set(NavSelectedInk, sel), theme.Set(NavSelectedIconInk, selIcon)))
	ops := paintedIn(n, n.size, live)
	row := func(i int) (texts, icons []color.NRGBA) {
		return navTexts(ops, n.top(i), n.top(i)+n.height(i)), navIcons(ops, n.top(i), n.top(i)+n.height(i))
	}
	if texts, icons := row(0); !slices.Equal(texts, []color.NRGBA{label}) || !slices.Equal(icons, []color.NRGBA{icn}) {
		t.Fatalf("a row is drawn in %v with its icon in %v, want %v and %v", texts, icons, label, icn)
	}
	if texts, icons := row(1); !slices.Equal(texts, []color.NRGBA{sel}) || !slices.Equal(icons, []color.NRGBA{selIcon}) {
		t.Fatalf("the chosen row is drawn in %v with its icon in %v, want %v and %v", texts, icons, sel, selIcon)
	}
	// Unset, the icon follows its label.
	live = laidNav(n, Dark())
	ops = paintedIn(n, n.size, live)
	if _, icons := row(0); !slices.Equal(icons, []color.NRGBA{Ink.Get(live)}) {
		t.Fatalf("in the dark theme a row's icon is drawn in %v, want the ink", icons)
	}
}

// Rows are as tall as nav.row.height says, 32 px for a sidebar of 13 px text.
func TestANavListsRowsCanBeShort(t *testing.T) {
	n := NewNavList(navPages()...)
	laidNav(n, Dark().With(theme.Set(TextSize, 13), theme.Set(NavRowHeight, 32), theme.Set(NavGap, 0)))
	if n.rowH != 32 || n.top(1) != 32 || n.top(2) != 64 {
		t.Fatalf("rows are %v high and the second and third start at %v and %v, want 32, 32 and 64", n.rowH, n.top(1),
			n.top(2))
	}
	// The user's text size makes them taller.
	laidNav(n, theme.ScaleText(Dark().With(theme.Set(TextSize, 13), theme.Set(NavRowHeight, 32)), 1.5))
	if n.rowH != 48 {
		t.Fatalf("at 150%% text a row is %v high, want 48", n.rowH)
	}
}

// sidebar is a sidebar's rows: two groups, each under a caption, the first caption with an add button that acts.
func sidebar() []NavItem {
	return []NavItem{
		{Label: "Shares", Caption: true, Trail: icon.Plus},
		{Label: "Everything", Icon: icon.Monitor},
		{Label: "Pair work", Icon: icon.Share2},
		{Label: "People", Caption: true},
		{Label: "marcus@laptop", Icon: icon.KeyRound},
		{Label: "Anna Berg", Icon: icon.User},
	}
}

// Captions head groups of rows: they are never chosen, the ring passes them by, and they read as headings.
func TestCaptionsHeadGroupsAndAreNeverChosen(t *testing.T) {
	n := NewNavList(sidebar()...)
	n.OnSelect = func(i int, _ *gunim.UI) gunim.Intent { return pageChosen{i} }
	w, run, on := stageSidebar(t, n)
	run(1)
	if n.Selected() != 1 || n.Cursor() != 1 {
		t.Fatalf("a new sidebar chose row %d with the ring on %d, want both on the first row under its caption",
			n.Selected(), n.Cursor())
	}
	if n.height(0) != n.capH || n.capH != NavCaptionHeight.Default() {
		t.Fatalf("a caption is %v high, want %v", n.height(0), NavCaptionHeight.Default())
	}
	if want := n.top(2) + n.rowH + n.gap + n.capGap; n.top(3) != want {
		t.Fatalf("the second caption starts at %v, want %v: after the row above, the gap and the caption's room", n.top(3),
			want)
	}
	// A click on a caption chooses nothing, and lights nothing.
	w.Input(input.PointerMove{Pos: geom.Pt(100, n.top(3)+4)})
	click(w, 100, n.top(3)+4)
	run(1)
	if got := sent(w); n.Selected() != 1 || len(got) != 0 || n.hot != -1 {
		t.Fatalf("a click on a caption chose %d, lit %d and sent %v", n.Selected(), n.hot, got)
	}
	on(func(u *gunim.UI) { n.SetSelected(3, u) })
	if n.Selected() != 1 {
		t.Fatalf("SetSelected chose the caption, row %d", n.Selected())
	}
	// The ring steps over the caption both ways, and Home stops on the first row it takes.
	on(func(u *gunim.UI) { u.Focus(n) })
	for _, step := range []struct {
		key  input.Key
		want int
	}{{input.KeyDown, 2}, {input.KeyDown, 4}, {input.KeyUp, 2}, {input.KeyEnd, 5}, {input.KeyHome, 1}} {
		w.Input(input.KeyPress{Key: step.key})
		run(1)
		if n.Cursor() != step.want {
			t.Fatalf("%v put the ring on row %d, want %d", step.key, n.Cursor(), step.want)
		}
	}
	// The caption shows in capitals, small and quiet.
	live := theme.NewLive(Dark())
	ops := paintedIn(n, n.size, live)
	head := navRuns(ops, n.top(0), n.top(0)+n.height(0))
	st := NavCaptionSize.Default()
	if len(head) != 1 || head[0].Size != st || head[0].Color != Placeholder.Get(live) {
		t.Fatalf("the caption draws %d runs, want one at %v in the placeholder's ink", len(head), st)
	}
	if got := len(head[0].Glyphs); got != len("SHARES") {
		t.Fatalf("the caption draws %d glyphs, want SHARES", got)
	}
	if masks := navIcons(ops, n.top(0), n.top(0)+n.height(0)); len(masks) != 1 {
		t.Fatalf("the caption draws %d icons, want its add button", len(masks))
	}
	parts := n.Access().Parts
	if parts[0].Role != access.RoleHeading || len(parts[0].Actions) != 0 || parts[1].Role != access.RoleListItem {
		t.Fatalf("the caption reads as %v with actions %v", parts[0].Role, parts[0].Actions)
	}
}

// A caption that acts is reached by the ring and activates, as an add button does.
func TestACaptionThatActsActivates(t *testing.T) {
	items := sidebar()
	items[3].Acts = true
	n := NewNavList(items...)
	n.OnActivate = func(i int, _ *gunim.UI) gunim.Intent { return windowOpened{i} }
	w, run, on := stageSidebar(t, n)
	run(1)
	click(w, 100, n.top(3)+4)
	run(1)
	if got := sent(w); n.Selected() != 1 || len(got) != 1 || got[0] != (windowOpened{3}) {
		t.Fatalf("a click on the caption chose %d and sent %v", n.Selected(), got)
	}
	on(func(u *gunim.UI) { u.Focus(n); n.SetCursor(2, u) })
	w.Input(input.KeyPress{Key: input.KeyDown})
	run(1)
	if n.Cursor() != 3 {
		t.Fatalf("Down from row 2 put the ring on %d, want the caption that acts", n.Cursor())
	}
}

// A row can be drawn by a node of its own, laid out the row's width and placed in its row, which is as tall as the
// node; the rows after it follow its height, and it leaves the tree with its row.
func TestANodeRowIsLaidOutInItsPlace(t *testing.T) {
	node := &navNode{h: 44}
	items := sidebar()
	items = slices.Insert(items, 3, NavItem{Label: "Anna Berg, since 15:23", Node: node, Caption: true})
	n := NewNavList(items...)
	n.OnSelect = func(i int, _ *gunim.UI) gunim.Intent { return pageChosen{i} }
	w, run, on := stageSidebar(t, n)
	run(1)
	var at geom.Rect
	bounds := func() geom.Rect {
		on(func(u *gunim.UI) { at, _ = u.Bounds(node) })
		return at
	}
	if got, want := bounds(), geom.Rc(0, n.top(3), 220, 44); got != want {
		t.Fatalf("the node is drawn at %v, want %v", got, want)
	}
	if want := n.top(3) + 44 + n.gap + n.capGap; n.top(4) != want {
		t.Fatalf("the caption after the node starts at %v, want %v", n.top(4), want)
	}
	click(w, 100, n.top(3)+10)
	run(1)
	if got := sent(w); n.Selected() != 1 || len(got) != 0 {
		t.Fatalf("a click on a still node row chose %d and sent %v", n.Selected(), got)
	}
	// A node that grows moves the rows after it.
	on(func(u *gunim.UI) { node.h = 60; u.Invalidate() })
	run(1)
	if want := n.top(3) + 60 + n.gap + n.capGap; n.top(4) != want || bounds().Size().H != 60 {
		t.Fatalf("after the node grew the caption after it starts at %v, want %v", n.top(4), want)
	}
	// Its row gone, the node leaves the tree.
	on(func(u *gunim.UI) { n.SetItems(sidebar(), u) })
	run(10)
	var gone bool
	on(func(u *gunim.UI) { _, ok := u.Bounds(node); gone = !ok })
	if !gone || len(n.nodeH) != 0 {
		t.Fatal("the node stays in the tree after its row went")
	}
}

// A node row that is no caption is chosen as any row is, and the pill glides to it, growing to its height on every
// frame.
func TestThePillGlidesToANodeRowOfItsOwnHeight(t *testing.T) {
	node := &navNode{h: 52}
	items := sidebar()
	items = append(items, NavItem{Label: "Kim Ek", Node: node})
	n := NewNavList(items...)
	n.OnSelect = func(i int, _ *gunim.UI) gunim.Intent { return pageChosen{i} }
	w, run := stageNav(t, n)
	run(1)
	from := n.pillRect(n.size)
	click(w, 100, n.top(6)+30)
	run(1)
	if got := sent(w); n.Selected() != 6 || len(got) != 1 || got[0] != (pageChosen{6}) {
		t.Fatalf("a click on the node row chose %d and sent %v", n.Selected(), got)
	}
	last := from
	for f := range 60 {
		run(1)
		r := n.pillRect(n.size)
		if r.Min.Y < last.Min.Y-0.01 || r.Min.Y > n.top(6)+0.01 {
			t.Fatalf("frame %d: the pill is at %v, after %v; want it gliding down to %v", f, r.Min.Y, last.Min.Y, n.top(6))
		}
		if h := r.Size().H; h < last.Size().H-0.01 || h > 52.01 {
			t.Fatalf("frame %d: the pill is %v high, after %v; want it growing to 52", f, h, last.Size().H)
		}
		last = r
	}
	if last.Min.Y != n.top(6) || last.Size().H != 52 {
		t.Fatalf("the pill rests at %v, want on the node row %v high", last, 52)
	}
}

// sidebarPages are n rows, a caption over each ten.
func sidebarPages(n int) []NavItem {
	items := make([]NavItem, n)
	for i := range items {
		items[i] = NavItem{Label: fmt.Sprintf("Page %d", i), Icon: icon.Folder, Badge: []string{"", "1 in", "Off"}[i%3]}
		if i%10 == 0 {
			items[i] = NavItem{Label: fmt.Sprintf("Group %d", i/10), Caption: true}
		}
	}
	return items
}

func TestAHugeSidebarPaintsOnlyTheRowsInView(t *testing.T) {
	count := func(items []NavItem, top float32) (int, int) {
		n := NewNavList(items...)
		n.Layout(gunim.Loose(geom.Sz(220, 400)), gunim.Frame{Scale: 1}, gunim.Children{})
		var p paint.Painter
		end := p.Layer(paint.LayerOpts{Bounds: geom.Rc(0, top, 220, 400), Opacity: 1, Clip: true})
		n.Paint(&p, gunim.Frame{Scale: 1}, n.size, gunim.Children{})
		end()
		return len(p.Ops()), n.at(top + 1)
	}
	few, _ := count(sidebarPages(100), 0)
	many, _ := count(sidebarPages(100_000), 0)
	if few != many {
		t.Fatalf("100 rows paint %d ops and 100 000 paint %d, want the same: only the rows in view", few, many)
	}
	// Far down, the row under a point is found by search.
	n := NewNavList(sidebarPages(100_000)...)
	n.Layout(gunim.Loose(geom.Sz(220, 400)), gunim.Frame{Scale: 1}, gunim.Children{})
	for _, i := range []int{1, 99_990, 99_991, 54_321} {
		if got := n.at(n.top(i) + 1); got != i {
			t.Fatalf("the row at the top of row %d is %d", i, got)
		}
	}
}

func BenchmarkNavListSidebar100000(b *testing.B) {
	n := NewNavList(sidebarPages(100_000)...)
	var p paint.Painter
	b.ReportAllocs()
	for range b.N {
		n.Layout(gunim.Loose(geom.Sz(220, 0)), gunim.Frame{Scale: 1}, gunim.Children{})
		p.Reset()
		// A window far down the list.
		end := p.Layer(paint.LayerOpts{Bounds: geom.Rc(0, 50_000, 220, 400), Opacity: 1, Clip: true})
		n.Paint(&p, gunim.Frame{Scale: 1}, n.size, gunim.Children{})
		end()
	}
}

// A badge on the chosen row keeps its tone where the theme sets the chosen row's ink for a design, and takes the
// chosen badge ink where a theme sets that, as a contrast theme does.
func TestAChosenRowsBadgeKeepsItsTone(t *testing.T) {
	amber := color.NRGBA{R: 0xe5, G: 0xa5, B: 0x4b, A: 0xff}
	n := NewNavList(NavItem{Label: "Pair work", Badge: "Anna in", BadgeInk: theme.Fixed(amber)})
	badge := func(th theme.Theme) []color.NRGBA {
		live := laidNav(n, th)
		var out []color.NRGBA
		for _, o := range navRuns(paintedIn(n, n.size, live), 0, n.height(0)) {
			if o.Size == BadgeSize.Get(live) {
				out = append(out, o.Color)
			}
		}
		return out
	}
	white := color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	if got := badge(Dark().With(theme.Set(NavSelectedInk, white))); !slices.Equal(got, []color.NRGBA{amber}) {
		t.Fatalf("with nav.selected.ink set the chosen row's badge is drawn in %v, want its tone %v", got, amber)
	}
	if got := badge(Dark().With(theme.Set(NavSelectedBadgeInk, white))); !slices.Equal(got, []color.NRGBA{white}) {
		t.Fatalf("with nav.selected.badge.ink set the chosen row's badge is drawn in %v, want %v", got, white)
	}
}

// New rows that put a caption where the ring and the chosen row were move them to the nearest rows that take them.
func TestNewRowsMoveTheRingAndTheChoiceOffACaption(t *testing.T) {
	n := NewNavList(navPages()...)
	n.SetSelected(1, nil)
	n.SetCursor(1, nil)
	n.SetItems(sidebar(), nil)
	if n.Selected() != 1 || n.Cursor() != 1 {
		t.Fatalf("on the sidebar the chosen row is %d and the ring on %d, want both on row 1", n.Selected(), n.Cursor())
	}
	n.SetSelected(2, nil)
	n.SetCursor(2, nil)
	items := sidebar()
	items[2] = NavItem{Label: "Later", Caption: true}
	n.SetItems(items, nil)
	if !n.choosable(n.Selected()) || !n.reachable(n.Cursor()) {
		t.Fatalf("with a caption on row 2 the chosen row is %d and the ring on %d", n.Selected(), n.Cursor())
	}
}

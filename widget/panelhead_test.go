package widget

import (
	"image/color"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// filled returns the drawn rectangles of the ops in ops filled with c.
func filled(ops []paint.Op, c theme.Token[color.NRGBA]) []geom.Rect {
	var out []geom.Rect
	for _, op := range ops {
		if r, ok := op.(*paint.RRectOp); ok && r.Fill.Solid == c.Default() && r.Fill.Gradient == nil {
			out = append(out, geom.Rect{Min: r.Transform.Apply(r.Rect.Min), Max: r.Transform.Apply(r.Rect.Max)})
		}
	}
	return out
}

// A titled sheet's header holds the title at the start, in the heading's face, and a close button at the end, with
// a rule under them; the body lines up with the title. The sheet draws its own fill, a hairline along its top and a
// shadow up over the page. The close button closes the sheet as Escape does.
func TestASheetsHeaderHasATitleACloseButtonAndARule(t *testing.T) {
	body := newSpot(390, 100)
	s, _, w, g, run := sheetStage(t, geom.Sz(390, 800), body)
	sheetRests(t, s, run)
	ops := w.Offscreen().Ops()
	panel := s.panel
	var ground *paint.RRectOp
	for _, op := range ops {
		if r, ok := op.(*paint.RRectOp); ok && r.Fill.Solid == SheetFill.Default() {
			ground = r
		}
	}
	if ground == nil || ground.Shadow != SheetShadow.Default() || ground.Inset[0].Color != SheetEdge.Default() ||
		ground.Inset[0].Offset != geom.Pt(0, 1) || ground.Radius != SheetRadius.Default() {
		t.Fatalf("the sheet's ground is drawn %+v", ground)
	}
	pad, inset := SheetPadding.Default(), DialogCloseInset.Default()
	title := titleOp(t, ops, panel.Min.Y, body.at.Y)
	if near(title.Transform.C, panel.Min.X+pad) != nil || title.Size != SheetTitleSize.Default() ||
		s.head.run.face != BoldFont.Default() {
		t.Fatalf("the title is set %v at %v in %v, want %v at %v in the bold face", title.Size, title.Transform.C,
			s.head.run.face, SheetTitleSize.Default(), panel.Min.X+pad)
	}
	shut, ok := g.ui.Bounds(s.head.close)
	if !ok || near(shut.Max.X, panel.Max.X-inset) != nil {
		t.Fatalf("the close button stands at %v, want %v in from the panel's end %v", shut, inset, panel.Max.X)
	}
	if title.Transform.F < shut.Min.Y || title.Transform.F > shut.Max.Y {
		t.Fatalf("the title stands at %v, off the close button's row %v", title.Transform.F, shut)
	}
	rules := filled(ops, DividerInk)
	if len(rules) != 1 || rules[0].Min.Y < shut.Max.Y || rules[0].Size().W != panel.Size().W {
		t.Fatalf("the rule under the header is drawn at %v, want across the panel under the close button %v", rules, shut)
	}
	in := SheetBodyPadding.Default()
	if near(body.at.X, panel.Min.X+in.Left) != nil || near(body.at.Y, rules[0].Max.Y+in.Top) != nil {
		t.Fatalf("the body stands at %v, want %v in from the panel's side and %v under the rule %v", body.at, in.Left,
			in.Top, rules[0])
	}
	c := shut.Center()
	click(w, c.X, c.Y)
	run(1)
	if got := sent(w); len(got) != 1 || got[0] != (sheetShut{}) || g.ui.Presence(s) != gunim.Exiting {
		t.Fatalf("the close button sent %v, and the sheet is %v", got, g.ui.Presence(s))
	}
}

// A sheet with no title has the handle alone along its top: no close button and no rule, and the body under the
// handle.
func TestAnUntitledSheetHasTheHandleAlone(t *testing.T) {
	body := newSpot(390, 100)
	b := NewButton("Open")
	w, g, run := phoneStage(t, geom.Sz(390, 800), Column(b))
	s := NewBottomSheet("", body)
	g.ui.Insert(g.ui.Root(), s)
	sheetRests(t, s, run)
	if _, ok := g.ui.Bounds(s.head.close); ok || len(iconOps(t, w.Offscreen().Ops(), icon.X)) != 0 {
		t.Fatal("an untitled sheet shows a close button")
	}
	if rules := filled(w.Offscreen().Ops(), DividerInk); len(rules) != 0 {
		t.Fatalf("an untitled sheet draws a rule at %v", rules)
	}
	want := s.panel.Min.Y + SheetHandleTop.Default() + SheetHandleHeight.Default() + SheetBodyPadding.Default().Top
	if err := near(body.at.Y, want); err != nil {
		t.Fatalf("the body starts at %v, want %v: %v", body.at.Y, want, err)
	}
}

// As a sheet slides up, and down again from part way, the header's title and close button ride with the panel on
// every frame, at zoom 1 and 1.5, and at rest the close button stands on whole device pixels.
func TestASheetsHeaderRidesWithIt(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		for _, closeAt := range []int{3, -1} {
			b := NewButton("Open")
			w, g, run := phoneStage(t, geom.Sz(390, 800), Column(b))
			if zoom != 1 {
				w.Offscreen().SetZoom(zoom)
			}
			s := NewBottomSheet("Share kakel", newSpot(390, 100))
			g.ui.Insert(g.ui.Root(), s)
			check := func(phase string, f int) {
				t.Helper()
				ops := w.Offscreen().Ops()
				for _, r := range iconOps(t, ops, icon.X) {
					if r.Min.Y < s.panel.Min.Y-0.5 || r.Max.X > s.panel.Max.X+0.5 {
						t.Fatalf("zoom %v, %s frame %d: the × at %v lies off the panel %v", zoom, phase, f, r, s.panel)
					}
				}
				for _, op := range ops {
					if tx, ok := op.(*paint.TextOp); ok && tx.Size == SheetTitleSize.Default() && tx.Transform.F < s.panel.Min.Y {
						t.Fatalf("zoom %v, %s frame %d: the title at %v lies above the panel %v", zoom, phase, f,
							tx.Transform.F, s.panel)
					}
				}
			}
			for f := range 90 {
				if f == closeAt {
					break
				}
				run(1)
				check("arriving", f)
			}
			if closeAt < 0 {
				r, _ := g.ui.Bounds(s.head.close)
				if !wholeRect(device(r, zoom)) {
					t.Fatalf("zoom %v: at rest the close button stands at %v, off whole device pixels", zoom, device(r, zoom))
				}
			}
			s.Close(g.ui)
			for f := range 90 {
				run(1)
				check("leaving", f)
			}
		}
	}
}

// drawerStage stands a drawer titled Members, with a count, over a page 800 by 400 at zoom, open where open says.
func drawerStage(t *testing.T, zoom float32, open bool) (*Drawer, *spot, *gunim.Window, *gunim.UI, func(int)) {
	t.Helper()
	panel := newSpot(10, 10)
	d := NewDrawer(newSpot(10, 10), panel)
	d.Title, d.Count = "Members", "3"
	if open {
		d.SetOpen(true, nil)
	}
	w, run := stageLook(t, &frame{child: d, size: geom.Sz(800, 400)}, Dark(), zoom)
	run(2)
	return d, panel, w, stageUI(t, w, run), run
}

// A drawer draws its panel's ground, and a header over the panel's content: the title at the start, the count on
// its pill after it, and a close button at the end, with a rule under them. The close button closes the drawer and
// runs OnClose.
func TestADrawersHeaderHasATitleACountAndACloseButton(t *testing.T) {
	d, panel, w, u, run := drawerStage(t, 1, true)
	closed := 0
	d.OnClose = func(*gunim.UI) gunim.Intent { closed++; return nil }
	run(2)
	ops := w.Offscreen().Ops()
	edge := 800 - DrawerWidth.Default()
	h := DrawerHeaderHeight.Default()
	if grounds := filled(ops, DrawerFill); len(grounds) != 1 || grounds[0].Min.X != edge || grounds[0].Max.Y != 400 {
		t.Fatalf("the drawer's ground is drawn at %v, want from %v down the whole height", grounds, edge)
	}
	if near(panel.at.X, edge) != nil || near(panel.at.Y, h) != nil {
		t.Fatalf("the panel's content stands at %v, want at %v, %v under the header", panel.at, edge, h)
	}
	var title *paint.TextOp
	for _, op := range ops {
		if tx, ok := op.(*paint.TextOp); ok && tx.Size == TextSize.Default() && tx.Transform.F < h {
			title = tx
		}
	}
	if title == nil {
		t.Fatal("the drawer's header shows no title")
	}
	if near(title.Transform.C, edge+DrawerPadding.Default()) != nil || d.head.run.face != BoldFont.Default() {
		t.Fatalf("the title stands at %v in %v, want at %v in the bold face", title.Transform.C, d.head.run.face,
			edge+DrawerPadding.Default())
	}
	pills := filled(ops, DrawerCountFill)
	if len(pills) != 1 || pills[0].Min.X < title.Transform.C || pills[0].Center().Y < 0 || pills[0].Max.Y > h {
		t.Fatalf("the count's pill is drawn at %v, want after the title in the header", pills)
	}
	shut, ok := u.Bounds(d.head.close)
	if !ok || near(shut.Max.X, 800-DialogCloseInset.Default()) != nil || shut.Max.Y > h || shut.Min.X < pills[0].Max.X {
		t.Fatalf("the close button stands at %v, want at the header's end, after the pill %v", shut, pills)
	}
	rules := filled(ops, DrawerEdge)
	if len(rules) != 2 {
		t.Fatalf("the drawer draws %d lines in its edge's colour, want the rule under the header and the edge", len(rules))
	}
	c := shut.Center()
	click(w, c.X, c.Y)
	run(1)
	if d.Open() || closed != 1 {
		t.Fatalf("after a click on the close button the drawer is open %v, and OnClose ran %d times", d.Open(), closed)
	}
}

// As a drawer opens, and closes from part way, the header's title, count and close button stay inside the panel's
// part in view on every frame, at zoom 1 and 1.5; at rest the close button stands on whole device pixels.
func TestADrawersHeaderSlidesWithItsPanel(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		for _, closeAt := range []int{4, -1} {
			d, _, w, u, run := drawerStage(t, zoom, false)
			check := func(phase string, f int) {
				t.Helper()
				ops := w.Offscreen().Ops()
				grounds := filled(ops, DrawerFill)
				if len(grounds) == 0 {
					return
				}
				edge := grounds[0].Min.X
				for _, r := range append(iconOps(t, ops, icon.X), filled(ops, DrawerCountFill)...) {
					if r.Min.X < edge-0.5 {
						t.Fatalf("zoom %v, %s frame %d: a part of the header at %v lies past the panel's edge %v", zoom,
							phase, f, r, edge)
					}
				}
			}
			do(t, w, func(u *gunim.UI) { d.SetOpen(true, u) })
			for f := range 90 {
				if f == closeAt {
					break
				}
				run(1)
				check("opening", f)
			}
			if closeAt < 0 {
				r, _ := u.Bounds(d.head.close)
				if !wholeRect(device(r, zoom)) {
					t.Fatalf("zoom %v: at rest the close button stands at %v, off whole device pixels", zoom, device(r, zoom))
				}
			}
			do(t, w, func(u *gunim.UI) { d.SetOpen(false, u) })
			for f := range 90 {
				run(1)
				check("closing", f)
			}
			if len(filled(w.Offscreen().Ops(), DrawerFill)) != 0 {
				t.Fatalf("zoom %v: closed, the drawer still draws its panel", zoom)
			}
		}
	}
}

// A drawer without a title has no header: its panel's content starts at the top, and no close button shows.
func TestADrawerWithoutATitleHasNoHeader(t *testing.T) {
	panel := newSpot(10, 10)
	d := NewDrawer(newSpot(10, 10), panel)
	d.SetOpen(true, nil)
	w, run := stageLook(t, &frame{child: d, size: geom.Sz(800, 400)}, Dark(), 1)
	run(2)
	u := stageUI(t, w, run)
	if _, ok := u.Bounds(d.head.close); ok || panel.at.Y != 0 {
		t.Fatalf("an untitled drawer shows a close button, or stands its content at %v", panel.at)
	}
}

// cream is a light theme of an app's own that sets only the base colours, as one made with theme.Make does.
func cream() theme.Theme {
	return theme.Make("cream",
		theme.Set(Background, color.NRGBA{R: 0xfb, G: 0xf7, B: 0xee, A: 0xff}),
		theme.Set(Ink, color.NRGBA{R: 0x2a, G: 0x25, B: 0x1c, A: 0xff}),
		theme.Set(DialogFill, color.NRGBA{R: 0xff, G: 0xfc, B: 0xf5, A: 0xff}),
		theme.Set(DialogBorder, color.NRGBA{R: 0xe0, G: 0xd8, B: 0xc8, A: 0xff}),
		theme.Set(PanelFill, color.NRGBA{R: 0xf4, G: 0xee, B: 0xe0, A: 0xff}),
		theme.Set(MenuBorder, color.NRGBA{R: 0xd8, G: 0xcf, B: 0xbc, A: 0xff}),
		theme.Set(Placeholder, color.NRGBA{R: 0x8c, G: 0x82, B: 0x70, A: 0xff}),
		theme.Set(TabCountFill, color.NRGBA{A: 0x14}),
		theme.Set(TabCountInk, color.NRGBA{R: 0x5c, G: 0x54, B: 0x46, A: 0xff}),
		theme.Set(DialogDangerInk, color.NRGBA{R: 0xc0, G: 0x30, B: 0x28, A: 0xff}),
		theme.Set(DialogShadow, color.NRGBA{}),
	)
}

// colorsIn returns the ops' fills, the inks of their texts and icons, and the shadows they cast.
func colorsIn(ops []paint.Op) (fills, inks map[color.NRGBA]bool, shadows int) {
	fills, inks = map[color.NRGBA]bool{}, map[color.NRGBA]bool{}
	for _, op := range ops {
		switch o := op.(type) {
		case *paint.RRectOp:
			fills[o.Fill.Solid] = true
			fills[o.Inset[0].Color] = true
			if o.Shadow.Color.A > 0 {
				shadows++
			}
		case *paint.TextOp:
			inks[o.Color] = true
		case *paint.MaskOp:
			inks[o.Color] = true
		}
	}
	return fills, inks, shadows
}

// In an app's light theme that sets only the base colours, the header, the sheet and the drawer take their colours
// from those: none of their own dark defaults shows, and a theme with no dialog shadow draws a flat sheet.
func TestTheHeaderSheetAndDrawerFollowAThemesBaseColours(t *testing.T) {
	th := cream()
	live := theme.NewLive(th)
	for _, dark := range []theme.Token[color.NRGBA]{SheetFill, SheetEdge, SheetHandle, DrawerFill, DrawerEdge,
		DrawerCountFill, DrawerCountInk, DialogCloseInk} {
		if th.Has(dark.Key()) {
			t.Fatalf("the cream theme sets %q", dark.Key())
		}
	}

	// A danger dialog: its × in Placeholder, its mark's tile a tint of the danger ink.
	_, _, w, run := headWindow(t, th, 1, "Delete?", func(d *Dialog) { d.Danger = true })
	run(120)
	fills, inks, _ := colorsIn(w.Offscreen().Ops())
	tint := DialogDangerInk.Get(live)
	tint.A = uint8(uint16(tint.A) * uint16(DialogDangerTint.Default().A) / 0xff)
	if !inks[Placeholder.Get(live)] || !fills[tint] || fills[DialogDangerTint.Default()] {
		t.Fatalf("the dialog's × and danger tile are drawn in %v and %v, want Placeholder and a tint of the danger ink",
			inks, fills)
	}

	// A sheet: its ground, hairline and handle in the dialog's colours and Placeholder, with no shadow.
	sw, srun := stageLook(t, &frame{child: Column(NewButton("Open")), size: geom.Sz(390, 800)}, th, 1)
	srun(2)
	s := NewBottomSheet("Share", newSpot(390, 100))
	do(t, sw, func(u *gunim.UI) { u.Insert(u.Root(), s) })
	srun(120)
	fills, inks, shadows := colorsIn(sw.Offscreen().Ops())
	for _, want := range []theme.Token[color.NRGBA]{DialogFill, DialogBorder, Placeholder} {
		if !fills[want.Get(live)] {
			t.Errorf("the sheet draws no %q, %v: it draws %v", want.Key(), want.Get(live), fills)
		}
	}
	if fills[SheetFill.Default()] || fills[SheetHandle.Default()] || shadows != 0 || !inks[Placeholder.Get(live)] {
		t.Fatalf("the sheet draws a dark default, %d shadows, or its × off Placeholder: %v, %v", shadows, fills, inks)
	}

	// A drawer: its ground, its edges and its count in the panel's, the menu's and the tab count's colours.
	d := NewDrawer(newSpot(10, 10), newSpot(10, 10))
	d.Title, d.Count = "Members", "3"
	d.SetOpen(true, nil)
	dw, drun := stageLook(t, &frame{child: d, size: geom.Sz(800, 400)}, th, 1)
	drun(4)
	fills, inks, _ = colorsIn(dw.Offscreen().Ops())
	for _, want := range []theme.Token[color.NRGBA]{PanelFill, MenuBorder, TabCountFill} {
		if !fills[want.Get(live)] {
			t.Errorf("the drawer draws no %q, %v: it draws %v", want.Key(), want.Get(live), fills)
		}
	}
	if !inks[TabCountInk.Get(live)] || !inks[Placeholder.Get(live)] || fills[DrawerFill.Default()] {
		t.Fatalf("the drawer's count, × or ground is off the theme's colours: %v, %v", inks, fills)
	}
}

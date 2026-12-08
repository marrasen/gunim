package widget

import (
	"image/color"
	"slices"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// headWindow mounts a dialog titled title over a page, with a spot for its body and set up by set, in a window 800
// by 600 at zoom, in th. It returns the dialog, the spot, the window and a function that runs n frames.
func headWindow(t *testing.T, th theme.Theme, zoom float32, title string, set func(*Dialog)) (*Dialog, *spot, *gunim.Window, func(int)) {
	t.Helper()
	w := gunimtest.NewWith(t, gunim.WindowOptions{Size: geom.Sz(800, 600), Theme: th})
	w.PaintWhenLooked(false)
	if zoom != 1 {
		w.Offscreen().SetZoom(zoom)
	}
	var d *Dialog
	body := newSpot(100, 40)
	gunim.RegisterView(w, "dialog", func(title string) *Dialog {
		d = NewDialog(title)
		d.Body = body
		set(d)
		return d
	}, func(d *Dialog, title string, _ *gunim.UI) { d.Title = title })
	if err := w.Client().Mount(gunim.Root, "dialog", "dialog", title); err != nil {
		t.Fatal(err)
	}
	run := func(n int) {
		for range n {
			w.Frame(time.Second / 60)
		}
	}
	run(1)
	return d, body, w, run
}

// panelOp returns the op that fills the dialog's panel, and its rectangle as drawn, or nil.
func panelOp(ops []paint.Op, fill color.NRGBA) (*paint.RRectOp, geom.Rect) {
	for _, op := range ops {
		if r, ok := op.(*paint.RRectOp); ok && r.Fill.Solid == fill && r.Fill.Gradient == nil && r.Rect.Size().W > 200 {
			return r, geom.Rect{Min: r.Transform.Apply(r.Rect.Min), Max: r.Transform.Apply(r.Rect.Max)}
		}
	}
	return nil, geom.Rect{}
}

// iconOps returns the drawn rectangles of the icons ic in ops.
func iconOps(t *testing.T, ops []paint.Op, ic *icon.Icon) []geom.Rect {
	t.Helper()
	var out []geom.Rect
	for _, m := range maskOps(opList(ops)) {
		if strokeOf(t, m).Icon == ic {
			out = append(out, geom.Rect{Min: m.Transform.Apply(m.Rect.Min), Max: m.Transform.Apply(m.Rect.Max)})
		}
	}
	return out
}

// A dialog's title stands at the start of its header in the heading's face and size, on the panel's own fill, with
// a close button at the end, the inset in from the panel's top and end, and the body a short gap under the header.
func TestADialogsHeaderSetsTheTitleAtTheStartWithACloseButton(t *testing.T) {
	d, body, w, run := headWindow(t, Dark(), 1, "Rename the file", func(*Dialog) {})
	run(120)
	ops := w.Offscreen().Ops()
	_, panel := panelOp(ops, DialogFill.Default())
	if fills := barFills(ops); len(fills) != 0 {
		t.Fatalf("the dialog painted a title strip at %v", fills)
	}
	pad, inset := DialogPadding.Default(), DialogCloseInset.Default()
	title := titleOp(t, ops, panel.Min.Y, body.at.Y)
	if err := near(title.Transform.C, panel.Min.X+pad); err != nil {
		t.Fatalf("the title starts at %v, want at the panel's padding, %v: %v", title.Transform.C, panel.Min.X+pad, err)
	}
	if title.Size != DialogTitleSize.Default() || d.head.run.face != BoldFont.Default() {
		t.Fatalf("the title is set %v in %v, want %v in the bold face", title.Size, d.head.run.face, DialogTitleSize.Default())
	}
	u := viewUI(t, w, "dialog", run)
	shut, ok := u.Bounds(d.head.close)
	if !ok {
		t.Fatal("the dialog's header has no close button")
	}
	if near(shut.Max.X, panel.Max.X-inset) != nil || near(shut.Min.Y, panel.Min.Y+inset) != nil {
		t.Fatalf("the close button stands at %v in the panel %v, want %v in from its top right", shut, panel, inset)
	}
	if xs := iconOps(t, ops, icon.X); len(xs) != 1 || !shut.Contains(xs[0].Center()) {
		t.Fatalf("the × is drawn at %v, want in the close button %v", xs, shut)
	}
	if err := near(body.at.Y, shut.Max.Y+DialogBodyGap.Default()); err != nil {
		t.Fatalf("the body starts at %v, want %v under the header, at %v: %v", body.at.Y, DialogBodyGap.Default(),
			shut.Max.Y+DialogBodyGap.Default(), err)
	}
	if title.Transform.F < shut.Min.Y || title.Transform.F > shut.Max.Y {
		t.Fatalf("the title stands at %v, off the close button's row %v", title.Transform.F, shut)
	}
}

// The close button does as Cancel does: it runs OnDismiss and the dialog goes. Tab leaves it out, as Escape does
// what it does.
func TestADialogsCloseButtonDismisses(t *testing.T) {
	dismissed := 0
	d, _, w, run := headWindow(t, Dark(), 1, "Rename the file", func(d *Dialog) {
		d.OnDismiss = func(*gunim.UI) gunim.Intent { dismissed++; return nil }
	})
	run(60)
	if f := d.focusables(); slices.Contains(f, gunim.Node(d.head.close)) {
		t.Fatalf("Tab goes through %v, the close button among them", f)
	}
	u := viewUI(t, w, "dialog", run)
	r, _ := u.Bounds(d.head.close)
	c := r.Center()
	click(w, c.X, c.Y)
	run(1)
	if dismissed != 1 || u.Presence(d) != gunim.Exiting {
		t.Fatalf("after a click on the close button OnDismiss ran %d times, and the dialog is %v", dismissed, u.Presence(d))
	}
}

// A press on the header, off the close button, still drags the panel.
func TestADialogsHeaderDragsThePanel(t *testing.T) {
	d, _, w, run := headWindow(t, Dark(), 1, "Rename the file", func(*Dialog) {})
	run(60)
	_, panel := panelOp(w.Offscreen().Ops(), DialogFill.Default())
	at := geom.Pt(panel.Center().X, panel.Min.Y+DialogCloseInset.Default()+4)
	w.Input(input.PointerDown{Pos: at, Clicks: 1, Time: time.Now()})
	w.Input(input.PointerMove{Pos: at.Add(geom.Pt(30, 20)), Time: time.Now()})
	w.Input(input.PointerUp{Pos: at.Add(geom.Pt(30, 20)), Time: time.Now()})
	run(1)
	if got := d.moved(d.box); near(got.X, 30) != nil || near(got.Y, 20) != nil {
		t.Fatalf("a drag of the header by 30, 20 moved the panel %v", got)
	}
}

// A title set to nothing takes the header and its close button away, and one set again brings them back, on the
// frame it is set, with the keyboard the button had given to the dialog.
func TestADialogsCloseButtonFollowsTheTitle(t *testing.T) {
	d, body, w, run := headWindow(t, Dark(), 1, "One", func(*Dialog) {})
	run(60)
	u := viewUI(t, w, "dialog", run)
	do := func(fn func(*gunim.UI)) {
		gunim.RegisterPatch(w, "dialog", func(_ gunim.Node, p doPatch, u *gunim.UI) { p.fn(u) })
		if err := w.Client().Patch("dialog", doPatch{fn}); err != nil {
			t.Fatal(err)
		}
	}
	do(func(u *gunim.UI) { u.Focus(d.head.close) })
	run(1)
	set := func(title string) {
		if err := w.Client().Update("dialog", title); err != nil {
			t.Fatal(err)
		}
		run(1)
	}
	set("")
	_, panel := panelOp(w.Offscreen().Ops(), DialogFill.Default())
	if _, ok := u.Bounds(d.head.close); ok || len(iconOps(t, w.Offscreen().Ops(), icon.X)) != 0 {
		t.Fatal("with the title gone, the close button stays")
	}
	if u.Focused() != gunim.Node(d) {
		t.Fatalf("the keyboard went to %v as the close button went, want the dialog", u.Focused())
	}
	if err := near(body.at.Y, panel.Min.Y+DialogPadding.Default()); err != nil {
		t.Fatalf("with the title gone, the body starts at %v: %v", body.at.Y, err)
	}
	set("Two")
	if _, ok := u.Bounds(d.head.close); !ok || len(iconOps(t, w.Offscreen().Ops(), icon.X)) != 1 {
		t.Fatal("with a title again, the close button is missing")
	}
	run(30)
}

// NoClose and Strip leave the close button out.
func TestADialogCanLeaveItsCloseButtonOut(t *testing.T) {
	for _, set := range []func(*Dialog){func(d *Dialog) { d.NoClose = true }, func(d *Dialog) { d.Strip = true }} {
		d, _, w, run := headWindow(t, Dark(), 1, "Saving", set)
		run(60)
		u := viewUI(t, w, "dialog", run)
		if _, ok := u.Bounds(d.head.close); ok || len(iconOps(t, w.Offscreen().Ops(), icon.X)) != 0 {
			t.Fatalf("the dialog shows a close button with NoClose %v and Strip %v", d.NoClose, d.Strip)
		}
	}
}

// A danger dialog shows its mark on a tinted tile, centred on the title's row, and the body lines up with the
// title after it.
func TestADangerDialogsMarkStandsOnATile(t *testing.T) {
	d, body, w, run := headWindow(t, Dark(), 1, "Delete 3 shares?", func(d *Dialog) { d.Danger = true })
	run(120)
	ops := w.Offscreen().Ops()
	_, panel := panelOp(ops, DialogFill.Default())
	var tile geom.Rect
	for _, op := range ops {
		if r, ok := op.(*paint.RRectOp); ok && r.Fill.Solid == DialogDangerTint.Default() {
			tile = geom.Rect{Min: r.Transform.Apply(r.Rect.Min), Max: r.Transform.Apply(r.Rect.Max)}
		}
	}
	size := DialogMarkSize.Default()
	if near(tile.Size().W, size) != nil || near(tile.Min.X, panel.Min.X+DialogPadding.Default()) != nil {
		t.Fatalf("the danger tile is %v in the panel %v, want %v wide at the padding", tile, panel, size)
	}
	if marks := iconOps(t, ops, icon.TriangleAlert); len(marks) != 1 || near(marks[0].Center().Y, tile.Center().Y) != nil {
		t.Fatalf("the mark is drawn at %v, want centred on the tile %v", marks, tile)
	}
	u := viewUI(t, w, "dialog", run)
	shut, _ := u.Bounds(d.head.close)
	if err := near(tile.Center().Y, shut.Center().Y); err != nil {
		t.Fatalf("the tile stands centred at %v, the close button at %v: %v", tile.Center().Y, shut.Center().Y, err)
	}
	title := titleOp(t, ops, panel.Min.Y, body.at.Y)
	if near(title.Transform.C, tile.Max.X+DialogGap.Default()) != nil || near(body.at.X, title.Transform.C) != nil {
		t.Fatalf("the title starts at %v and the body at %v, want both after the tile, at %v", title.Transform.C, body.at.X,
			tile.Max.X+DialogGap.Default())
	}
}

// A dialog casts its two shadows, the wide one under the tight one, which the panel's own fill carries. A theme that
// sets DialogShadow alone casts them in its colour, and one that clears it casts none.
func TestADialogCastsItsShadows(t *testing.T) {
	shadows := func(th theme.Theme) []paint.Shadow {
		_, _, w, run := headWindow(t, th, 1, "Rename", func(*Dialog) {})
		run(120)
		var out []paint.Shadow
		for _, op := range w.Offscreen().Ops() {
			if r, ok := op.(*paint.RRectOp); ok && r.Shadow.Color.A > 0 && r.Rect.Size().W > 200 {
				out = append(out, r.Shadow)
			}
		}
		return out
	}
	want := DialogShadows.Default()
	if got := shadows(Dark()); len(got) != 2 || got[0] != want[1] || got[1] != want[0] {
		t.Fatalf("the dialog casts %v, want %v, the wide one first", got, want)
	}
	half := Dark().With(theme.Set(DialogShadow, color.NRGBA{R: 0x10, A: 0x40}))
	if got := shadows(half); len(got) != 2 || got[1].Color != (color.NRGBA{R: 0x10, A: want[0].Color.A / 2}) ||
		got[0].Blur != want[1].Blur {
		t.Fatalf("with DialogShadow at half, the dialog casts %v", got)
	}
	if got := shadows(Dark().With(theme.Set(DialogShadow, color.NRGBA{}))); len(got) != 0 {
		t.Fatalf("with DialogShadow clear, the dialog casts %v", got)
	}
}

// A failed check's words come led by an alert icon, on their first line.
func TestADialogsProblemIsLedByAnAlertIcon(t *testing.T) {
	d, _, w, run := headWindow(t, Dark(), 1, "Rename", func(d *Dialog) { d.Check = func() string { return "Taken." } })
	run(60)
	if n := len(iconOps(t, w.Offscreen().Ops(), icon.CircleAlert)); n != 0 {
		t.Fatalf("before a check, the dialog draws %d alert icons", n)
	}
	w.Input(input.KeyPress{Key: input.KeyEnter, Time: time.Now()})
	run(120)
	u := viewUI(t, w, "dialog", run)
	words, _ := u.Bounds(d.problem)
	marks := iconOps(t, w.Offscreen().Ops(), icon.CircleAlert)
	if len(marks) != 1 || near(marks[0].Max.X+IconGap.Default(), words.Min.X) != nil ||
		marks[0].Center().Y < words.Min.Y || marks[0].Center().Y > words.Max.Y {
		t.Fatalf("the alert icon is drawn at %v, want just before the words at %v", marks, words)
	}
}

// The panel grows in and fades in on every frame of its arrival, and shrinks and fades out from wherever it was when
// it is closed part way in: the header's title, the close button and the mark stay inside the panel all the way. At
// rest it is drawn in no layer, and stands on whole device pixels, at zoom 1 and 1.5.
func TestADialogGlidesInAndOutWithItsHeader(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		for _, closeAt := range []int{4, -1} {
			d, _, w, run := headWindow(t, Dark(), zoom, "Delete 3 shares?", func(d *Dialog) { d.Danger = true })
			u := viewUI(t, w, "dialog", run)
			check := func(phase string, f int) (float32, float32) {
				t.Helper()
				ops := w.Offscreen().Ops()
				op, panel := panelOp(ops, DialogFill.Default())
				if op == nil {
					return 0, 0
				}
				opacity := float32(1)
				for _, o := range ops {
					if l, ok := o.(*paint.LayerOp); ok && l.Opts.Bounds.Size().W < 790 {
						opacity = min(opacity, l.Opts.Opacity)
					}
				}
				inside := panel.Inset(geom.Uniform(-0.5))
				for _, r := range append(iconOps(t, ops, icon.X), iconOps(t, ops, icon.TriangleAlert)...) {
					if !inside.Contains(r.Min) || !inside.Contains(r.Max) {
						t.Fatalf("zoom %v, %s frame %d: an icon at %v lies outside the panel %v", zoom, phase, f, r, panel)
					}
				}
				for _, o := range ops {
					if tx, ok := o.(*paint.TextOp); ok && (tx.Transform.C < panel.Min.X || tx.Transform.F < panel.Min.Y-1) {
						t.Fatalf("zoom %v, %s frame %d: text at %v, %v lies outside the panel %v", zoom, phase, f,
							tx.Transform.C, tx.Transform.F, panel)
					}
				}
				return opacity, panel.Size().W
			}
			was, wide := float32(0), float32(0)
			for f := range 90 {
				if f == closeAt {
					break
				}
				run(1)
				o, w := check("arriving", f)
				// The arrival bounces: past its size and back, the fade dips a hair as it rings down.
				if o < was-0.02 {
					t.Fatalf("zoom %v, arriving frame %d: the panel faded back from %v to %v", zoom, f, was, o)
				}
				if wide > 0 && (w-wide) > 0.06*wide {
					t.Fatalf("zoom %v, arriving frame %d: the panel jumped from %v to %v wide", zoom, f, wide, w)
				}
				was, wide = o, w
			}
			if closeAt < 0 {
				ops := w.Offscreen().Ops()
				_, panel := panelOp(ops, DialogFill.Default())
				for _, o := range ops {
					if l, ok := o.(*paint.LayerOp); ok && l.Opts.Bounds.Size().W < 790 && l.Opts.Opacity < 1 {
						t.Fatalf("zoom %v: at rest the panel is drawn in a layer %v", zoom, l.Opts.Bounds)
					}
				}
				if !wholeRect(device(panel, zoom)) {
					t.Fatalf("zoom %v: at rest the panel stands at %v, off whole device pixels", zoom, device(panel, zoom))
				}
				r, _ := u.Bounds(d.head.close)
				if !wholeRect(device(r, zoom)) {
					t.Fatalf("zoom %v: at rest the close button stands at %v, off whole device pixels", zoom, device(r, zoom))
				}
			}
			gunim.RegisterPatch(w, "dialog", func(_ gunim.Node, p doPatch, u *gunim.UI) { p.fn(u) })
			if err := w.Client().Patch("dialog", doPatch{func(u *gunim.UI) { d.Close(u) }}); err != nil {
				t.Fatal(err)
			}
			turned := false
			for f := 0; ; f++ {
				run(1)
				o, w := check("leaving", f)
				if w == 0 {
					break
				}
				// Closed part way in, the spring carries on a little the way it was going, and then turns, once.
				if turned && (o > was+1e-4 || w > wide+0.5) || w > wide*1.06 || w < wide*0.9 {
					t.Fatalf("zoom %v, closed at %d, leaving frame %d: the panel went from %v to %v faded in, %v to %v wide",
						zoom, closeAt, f, was, o, wide, w)
				}
				turned = turned || w < wide-0.01
				was, wide = o, w
				if f > 120 {
					t.Fatalf("zoom %v: two seconds after it closed, the dialog still shows", zoom)
				}
			}
		}
	}
}

// On a switch from the dark theme to the light, a dialog's shadows glide as a toast's do: part way through, each is
// between its dark and its light value, and at the end it is the light one.
func TestADialogsShadowsGlideOnAThemeSwitch(t *testing.T) {
	live := theme.NewLive(Dark())
	from, to := DialogShadows.Get(live), DialogShadows.Get(theme.NewLive(Light()))
	live.Use(Light())
	live.Step(16 * time.Millisecond)
	live.Step(16 * time.Millisecond)
	mid := DialogShadows.Get(live)
	if len(mid) != 2 {
		t.Fatalf("part way through the switch, the dialog casts %v", mid)
	}
	for i, sh := range mid {
		lo, hi := min(from[i].Color.A, to[i].Color.A), max(from[i].Color.A, to[i].Color.A)
		if sh.Color.A <= lo || sh.Color.A >= hi {
			t.Fatalf("part way through the switch, shadow %d has alpha %d, want between %d and %d", i, sh.Color.A, lo, hi)
		}
	}
	for range 200 {
		live.Step(16 * time.Millisecond)
	}
	if got := DialogShadows.Get(live); !slices.Equal(got, to) {
		t.Fatalf("after the switch, the dialog casts %v, want %v", got, to)
	}
}

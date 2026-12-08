package widget

import (
	"image/color"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// iconInkOf returns the colour ic is drawn in, failing where it is drawn none or more than once.
func iconInkOf(t *testing.T, ops []paint.Op, ic *icon.Icon) color.NRGBA {
	t.Helper()
	var found *paint.MaskOp
	for _, m := range masksIn(ops) {
		if s, ok := m.Shape.(icon.Stroke); ok && s.Icon == ic {
			if found != nil {
				t.Fatalf("the icon is drawn twice")
			}
			found = m
		}
	}
	if found == nil {
		t.Fatal("the icon is not drawn")
	}
	return found.Color
}

// stepFor is the most an ink may change in a frame: a little, and more through a theme switch from frame 60 to 120,
// whose text fades through clear and back, as every Foreground token does.
func stepFor(frame int) int {
	if frame >= 60 && frame < 120 {
		return 0x50
	}
	return 0x30
}

// nearInk fails where got is more than 2 apart from want.
func nearInk(t *testing.T, what string, got, want color.NRGBA) {
	t.Helper()
	if apart(got, want) > 2 {
		t.Errorf("%s is %v, want %v", what, got, want)
	}
}

// A toolbar's icon rests in the quieter icon ink and brightens to the label's ink under the pointer, on every frame,
// at zooms 1 and 1.5. The pointer leaves part way in and comes back, the theme switches to the light one while the
// icon is lit, the button turns Active under the pointer, and the pointer leaves. The icon's ink never jumps, it
// lands on each state's ink, the button lights by its fill alone throughout, and the window rests once all has
// landed.
func TestAToolbarIconBrightensUnderThePointerOnEveryFrame(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		b := NewIconButton(icon.Reply, "Reply")
		bar := NewToolbar(NewIconButton(icon.Smile, "React"), b, NewIconButton(icon.Pencil, "Edit"))
		w, run := stage(t, &frame{child: offAt(Column(bar)), size: geom.Sz(400, 200)})
		w.Offscreen().SetZoom(zoom)
		u := stageUI(t, w, run)
		run(60)
		scale := w.Offscreen().Scale()
		th := u.Theme()
		r, _ := u.Bounds(b)
		mid, away := r.Center(), geom.Pt(390, 190)
		ink := func() color.NRGBA { return iconInkOf(t, w.Offscreen().Ops(), icon.Reply) }
		nearInk(t, "at rest the icon", ink(), fadedBy(Ink.Get(th), iconQuiet))
		was := ink()
		for frame := range 300 {
			switch frame {
			case 0, 9:
				w.Input(input.PointerMove{Pos: mid})
			case 4:
				// Part way in, the pointer leaves.
				w.Input(input.PointerMove{Pos: away})
			case 60:
				u.UseTheme(Light())
			case 70:
				// Mid-way through the switch, the button turns on under the pointer.
				b.Active = true
				u.Invalidate()
			case 150:
				w.Input(input.PointerMove{Pos: away})
			case 210:
				b.Active = false
				u.Invalidate()
			}
			run(1)
			got := ink()
			if d := apart(was, got); d > stepFor(frame) {
				t.Fatalf("zoom %v, frame %d: the icon's ink jumps from %v to %v", zoom, frame, was, got)
			}
			was = got
			op := toolFill(t, w.Offscreen().Ops(), u, b, scale)
			if op.Inset[0].Color.A > 0 && op.Inset[0].Spread > 0 {
				t.Fatalf("zoom %v, frame %d: the toolbar's button draws an edge in %v", zoom, frame, op.Inset[0].Color)
			}
			switch frame {
			case 59:
				nearInk(t, "under the pointer the icon", got, Ink.Get(th))
			case 149:
				nearInk(t, "on under the pointer in the light theme, the icon", got, Accent.Get(th))
				nearInk(t, "on under the pointer, the fill", op.Fill.Solid, activeHover(th))
			case 209:
				nearInk(t, "on at rest, the icon", got, Accent.Get(th))
				nearInk(t, "on at rest, the fill", op.Fill.Solid, activeFill(th))
			case 299:
				nearInk(t, "back at rest in the light theme, the icon", got, fadedBy(Ink.Get(th), iconQuiet))
				if op.Fill.Solid.A > 0 {
					t.Errorf("zoom %v: back at rest the fill is %v, want clear", zoom, op.Fill.Solid)
				}
			}
		}
		run(30)
		if !w.Still() {
			t.Errorf("zoom %v: the window asks for frames once everything has landed", zoom)
		}
	}
}

// An Active menu button is tinted, edged and inked in the accent, its label, icon and chevron alike. Turned on and
// off under the pointer, and through a theme switch, at zooms 1 and 1.5, its fill, edge and inks glide on every frame
// and land on the active tokens a theme sets.
func TestAnActiveButtonIsTintedAndEdgedOnEveryFrame(t *testing.T) {
	fill, hover := color.NRGBA{R: 0x5b, G: 0x8c, B: 0xff, A: 0x24}, color.NRGBA{R: 0x5b, G: 0x8c, B: 0xff, A: 0x40}
	edge, ink := color.NRGBA{R: 0x5b, G: 0x8c, B: 0xff, A: 0x8c}, color.NRGBA{R: 0x9d, G: 0xbb, B: 0xff, A: 0xff}
	set := func(th theme.Theme) theme.Theme {
		return th.With(theme.Set(ButtonActiveFill, fill), theme.Set(ButtonActiveHover, hover),
			theme.Set(ButtonActiveEdge, edge), theme.Set(ButtonActiveInk, ink))
	}
	for _, zoom := range []float32{1, 1.5} {
		b := NewMenuButton("2 kinds", nil)
		b.Icon = icon.ListFilter
		w, run := stage(t, &frame{child: offAt(Column(b)), size: geom.Sz(400, 300)})
		w.Offscreen().SetZoom(zoom)
		u := stageUI(t, w, run)
		u.UseTheme(Dark())
		run(60)
		scale := w.Offscreen().Scale()
		r, _ := u.Bounds(b)
		mid, away := r.Center(), geom.Pt(390, 290)
		type look struct{ fill, edge, icon, chev, label color.NRGBA }
		now := func() look {
			ops := w.Offscreen().Ops()
			op := toolFill(t, ops, u, b, scale)
			l := look{fill: op.Fill.Solid, icon: iconInkOf(t, ops, icon.ListFilter), chev: iconInkOf(t, ops, icon.ChevronDown)}
			if op.Inset[0].Spread > 0 {
				l.edge = op.Inset[0].Color
			}
			for _, o := range ops {
				if tx, ok := o.(*paint.TextOp); ok {
					l.label = tx.Color
				}
			}
			return l
		}
		was := now()
		for frame := range 300 {
			switch frame {
			case 0:
				w.Input(input.PointerMove{Pos: mid})
			case 4:
				// Part way into the hover, the button turns on.
				b.Active = true
				u.Invalidate()
			case 60:
				u.UseTheme(set(Dark()))
			case 64:
				// Mid-way through the switch, the pointer leaves.
				w.Input(input.PointerMove{Pos: away})
			case 150:
				w.Input(input.PointerMove{Pos: mid})
			case 154:
				// Part way into the hover, the button turns off.
				b.Active = false
				u.Invalidate()
			}
			run(1)
			got := now()
			for _, c := range []struct {
				what     string
				was, got color.NRGBA
				most     int
			}{{"fill", was.fill, got.fill, 0x30}, {"edge", was.edge, got.edge, 0x30}, {"icon", was.icon, got.icon, stepFor(frame)},
				{"chevron", was.chev, got.chev, stepFor(frame)}, {"label", was.label, got.label, stepFor(frame)}} {
				if d := apart(c.was, c.got); d > c.most {
					t.Fatalf("zoom %v, frame %d: the %s jumps from %v to %v", zoom, frame, c.what, c.was, c.got)
				}
			}
			was = got
			switch frame {
			case 59:
				th := u.Theme()
				nearInk(t, "on under the pointer, the fill", got.fill, activeHover(th))
				nearInk(t, "on under the pointer, the edge", got.edge, activeEdge(th))
				nearInk(t, "on under the pointer, the label", got.label, Accent.Get(th))
			case 149:
				nearInk(t, "on at rest, the fill", got.fill, fill)
				nearInk(t, "on at rest, the edge", got.edge, edge)
				for _, c := range []struct {
					what string
					got  color.NRGBA
				}{{"label", got.label}, {"icon", got.icon}, {"chevron", got.chev}} {
					nearInk(t, "on at rest, the "+c.what, c.got, ink)
				}
			case 299:
				th := u.Theme()
				nearInk(t, "off under the pointer, the fill", got.fill, ButtonHover.Get(th))
				nearInk(t, "off under the pointer, the label", got.label, Ink.Get(th))
				if got.edge.A > 0 {
					t.Errorf("zoom %v: off, the button keeps an edge in %v", zoom, got.edge)
				}
			}
		}
	}
}

// A button with a label keeps its icon in the label's ink under the pointer, and an icon in IconInk glides to the
// label's ink there. An IconButton the program inks keeps that ink, and a danger one keeps its red, at rest quieter.
func TestAButtonsIconInkFollowsItsLabelAndItsOwnInk(t *testing.T) {
	quiet := color.NRGBA{R: 0x80, G: 0x80, B: 0x80, A: 0xff}
	red := color.NRGBA{R: 0xff, G: 0x40, B: 0x40, A: 0xff}
	themed := Dark().With(theme.Set(ButtonIconInk, quiet), theme.Set(ButtonIconHover, Ink.Default()))
	for _, c := range []struct {
		name      string
		build     func() *Button
		rest, hot func(th *theme.Live) color.NRGBA
	}{
		{"labelled", func() *Button { b := NewButton("Save"); b.Icon = icon.Check; return b },
			Ink.Get, Ink.Get},
		{"labelled, a dimmed icon", func() *Button {
			b := NewButton("Save")
			b.Icon, b.IconInk = icon.Check, theme.Fixed(quiet)
			return b
		}, func(*theme.Live) color.NRGBA { return quiet }, Ink.Get},
		{"an icon alone, inked", func() *Button {
			b := &NewIconButton(icon.Check, "Done").Button
			b.Ink = theme.Fixed(red)
			return b
		}, func(*theme.Live) color.NRGBA { return red }, func(*theme.Live) color.NRGBA { return red }},
		{"an icon alone, danger", func() *Button {
			b := &NewIconButton(icon.Check, "Done").Button
			b.Kind = ButtonDanger
			return b
		}, func(th *theme.Live) color.NRGBA { return fadedBy(ButtonStrongInk.Get(th), iconQuiet) },
			ButtonStrongInk.Get},
		{"an icon alone, plain", func() *Button { return &NewIconButton(icon.Check, "Done").Button },
			func(*theme.Live) color.NRGBA { return quiet }, Ink.Get},
	} {
		b := c.build()
		w, run := stageLook(t, &frame{child: topRow(b), size: geom.Sz(400, 100)}, themed, 1)
		run(30)
		th := theme.NewLive(themed)
		nearInk(t, c.name+": at rest the icon", iconInkOf(t, w.Offscreen().Ops(), icon.Check), c.rest(th))
		w.Input(input.PointerMove{Pos: geom.Pt(b.size.W/2, b.size.H/2)})
		run(60)
		nearInk(t, c.name+": under the pointer the icon", iconInkOf(t, w.Offscreen().Ops(), icon.Check), c.hot(th))
	}
}

// A menu button's chevron stands ButtonChevronGap past its label, apart from ButtonGap between its icon and label.
func TestAChevronTakesItsOwnGap(t *testing.T) {
	size := func(th theme.Theme) (w, chev float32) {
		b := NewMenuButton("Newest first", nil)
		live := theme.NewLive(th)
		s := b.Layout(gunim.Loose(geom.Sz(600, 100)), gunim.Frame{Scale: 1, Theme: live}, gunim.Children{})
		for _, m := range masksIn(paintedIn(b, s, live)) {
			if st, ok := m.Shape.(icon.Stroke); ok && st.Icon == icon.ChevronDown {
				chev = m.Rect.Center().X
			}
		}
		return s.W, s.W - chev
	}
	w0, c0 := size(Dark())
	w1, c1 := size(Dark().With(theme.Set(ButtonChevronGap, 14)))
	w2, c2 := size(Dark().With(theme.Set(ButtonGap, 2)))
	if abs32(w1-w0-(14-ButtonChevronGap.Default())) > 0.01 || abs32(c1-c0) > 0.01 {
		t.Errorf("a chevron gap of 14 makes the button %v wide with its chevron %v from the end, want %v and %v",
			w1, c1, w0+14-ButtonChevronGap.Default(), c0)
	}
	if w2 != w0 || c2 != c0 {
		t.Errorf("ButtonGap moves the chevron of a button with no icon: %v wide, chevron %v from the end, want %v, %v",
			w2, c2, w0, c0)
	}
	pad := ButtonPadding.Default()
	if want := pad + chevron/2; abs32(c0-want) > 0.01 {
		t.Errorf("the chevron's centre is %v from the end, want %v", c0, want)
	}
}

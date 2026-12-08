package widget

import (
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// stageLook mounts root in an offscreen window 800 by 600 with th, at zoom, and returns the window and a function
// that runs n frames.
func stageLook(t *testing.T, root gunim.Node, th theme.Theme, zoom float32) (w *gunim.Window, run func(int)) {
	t.Helper()
	w = gunimtest.NewWith(t, gunim.WindowOptions{Size: geom.Sz(800, 600), Theme: th})
	w.PaintWhenLooked(false)
	if zoom != 1 {
		w.Offscreen().SetZoom(zoom)
	}
	gunim.RegisterView(w, "stage", func(struct{}) gunim.Node { return root }, nil)
	if err := w.Client().Mount(gunim.Root, "stage", "stage", nil); err != nil {
		t.Fatal(err)
	}
	run = func(n int) {
		for range n {
			w.Frame(time.Second / 60)
		}
	}
	return w, run
}

// look is what a frame drew of a card: the card with its shadow, the opacity of the layer it fades in, or 1, the
// scale it unfolds by, or 1, and the ribbons and text drawn.
type look struct {
	card     *paint.RRectOp
	opacity  float32
	scale    float32
	ribbons  []*paint.RibbonOp
	texts    []*paint.TextOp
	masks    []*paint.MaskOp
	layers   int
	cardRect geom.Rect // the card in device pixels
}

// lookOf reads ops for the first card drawn with a shadow.
func lookOf(ops []paint.Op) look {
	l := look{opacity: 1, scale: 1}
	for _, op := range ops {
		switch op := op.(type) {
		case *paint.RRectOp:
			if l.card == nil && op.Shadow.Blur > 0 {
				l.card = op
				l.cardRect = geom.Rect{Min: op.Transform.Apply(op.Rect.Min), Max: op.Transform.Apply(op.Rect.Max)}
				// The transform's scale across, over the window's own
				l.scale = op.Transform.A
			}
		case *paint.LayerOp:
			l.layers++
			if l.card == nil && op.Opts.Opacity < l.opacity {
				l.opacity = op.Opts.Opacity
			}
		case *paint.RibbonOp:
			l.ribbons = append(l.ribbons, op)
		case *paint.TextOp:
			l.texts = append(l.texts, op)
		case *paint.MaskOp:
			l.masks = append(l.masks, op)
		}
	}
	return l
}

// whole reports whether v is a whole number, to a little either side.
func whole(v float32) bool { return math.Abs(float64(v)-math.Round(float64(v))) < 0.01 }

// wholeRect reports whether r's edges are on whole device pixels.
func wholeRect(r geom.Rect) bool {
	return whole(r.Min.X) && whole(r.Min.Y) && whole(r.Max.X) && whole(r.Max.Y)
}

// tickPopup has p's window report its last frame shown, so it takes the next, as a window on a display does.
func tickPopup(p *gunim.Popup) {
	if p != nil && p.Offscreen() != nil {
		p.Offscreen().Tick()
	}
}

// nearPx reports whether a and b are the same to a hundredth of a pixel.
func nearPx(a, b float32) bool { return math.Abs(float64(a-b)) < 0.01 }

// device returns r, in logical pixels, in device pixels at zoom.
func device(r geom.Rect, zoom float32) geom.Rect {
	return geom.Rect{Min: r.Min.Mul(zoom), Max: r.Max.Mul(zoom)}
}

// A Menu in the window's tree draws its card round, with its shadow and border, inside its box, as one in a popup
// does: it fades in and unfolds on every frame of its arrival, stands crisp on whole pixels at rest, at zoom 1 and
// 1.5, and fades out as it leaves.
func TestAMenuInTheTreeDrawsItsRoundCardWithAShadow(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		m := NewMenu([]MenuItem{{Label: "Rename", Hint: "F2"}, {Label: "Duplicate"}, {Label: "Delete", Break: true}})
		m.MinWidth = 201.3 // a card that ends on a fraction of a pixel
		w, run := stageLook(t, &frame{child: Column(m), size: geom.Sz(800, 600)}, Dark(), zoom)
		u := stageUI(t, w, run)
		was := float32(-1)
		for f := range 40 {
			run(1)
			l := lookOf(w.Offscreen().Ops())
			if l.card == nil {
				t.Fatalf("zoom %v, frame %d of the arrival: the menu draws no card with a shadow", zoom, f)
			}
			if l.card.Radius != MenuRadius.Default() {
				t.Fatalf("zoom %v, frame %d: the card's radius is %v, want %v", zoom, f, l.card.Radius, MenuRadius.Default())
			}
			if l.opacity < was-1e-4 {
				t.Fatalf("zoom %v, frame %d of the arrival: the menu faded from %v back to %v", zoom, f, was, l.opacity)
			}
			if l.scale < 0.96-1e-3 || l.scale > 1+1e-3 {
				t.Fatalf("zoom %v, frame %d: the card is scaled %v", zoom, f, l.scale)
			}
			was = l.opacity
			box, _ := u.Bounds(m)
			if s := spills(w.Offscreen().Ops(), box.Size(), 3); len(s) > 0 {
				t.Fatalf("zoom %v, frame %d: the menu draws outside its box %v: %v", zoom, f, box, s)
			}
		}
		l := lookOf(w.Offscreen().Ops())
		if was != 1 || l.layers != 0 || l.scale != 1 {
			t.Fatalf("zoom %v, at rest the menu is %v faded in, in %d layers, scaled %v", zoom, was, l.layers, l.scale)
		}
		if !wholeRect(device(l.cardRect, zoom)) {
			t.Fatalf("zoom %v, at rest the card stands at %v, off whole device pixels", zoom, l.cardRect)
		}
		do(t, w, func(u *gunim.UI) { u.Remove(m) })
		was = 1
		for f := 0; ; f++ {
			run(1)
			l := lookOf(w.Offscreen().Ops())
			if l.card == nil {
				if was > 0.1 {
					t.Fatalf("zoom %v, frame %d of leaving: the menu went at once from %v faded in", zoom, f, was)
				}
				break
			}
			if l.opacity > was+1e-4 {
				t.Fatalf("zoom %v, frame %d of leaving: the menu came back from %v to %v", zoom, f, was, l.opacity)
			}
			was = l.opacity
			if f > 60 {
				t.Fatalf("zoom %v, a second after it was removed, the menu still shows", zoom)
			}
		}
	}
}

// A menu's captions take their size, font, spacing and case from the theme, and an item with Danger draws its text
// and icon in MenuDanger.
func TestAMenusCaptionsAndDangerItemsTakeTheirLook(t *testing.T) {
	bold := text.Inter(text.SemiBold, false)
	th := Dark().With(theme.Set(MenuCaptionSize, 11), theme.Set(MenuCaptionFont, bold),
		theme.Set(MenuCaptionTracking, 0.06), theme.Set(MenuCaptionUpper, true))
	m := NewMenu([]MenuItem{{Label: "Pair work", Caption: true}, {Label: "Rename"},
		{Label: "Delete share", Icon: icon.Trash2, Danger: true}})
	w, run := stageLook(t, &frame{child: Column(m), size: geom.Sz(800, 600)}, th, 1)
	run(30)
	l := lookOf(w.Offscreen().Ops())
	st := text.Style{Size: 11, Tracking: 0.06}
	want := bold.ShapeStyle("PAIR WORK", st)
	head, ok := textAt(w.Offscreen().Ops(), want)
	if !ok {
		t.Fatal("the caption is not drawn in capitals in the caption's font")
	}
	if head.Size != 11 || len(head.Glyphs) != len(want.Glyphs) || head.Glyphs[len(want.Glyphs)-1].At.X != want.Glyphs[len(want.Glyphs)-1].At.X {
		t.Fatalf("the caption is drawn at %v px with its last letter at %v, want 11 px, spaced to %v", head.Size,
			head.Glyphs[len(head.Glyphs)-1].At.X, want.Glyphs[len(want.Glyphs)-1].At.X)
	}
	danger := MenuDanger.Default()
	tx, ok := textAt(w.Offscreen().Ops(), faceIn(Font, nil).Shape("Delete share", TextSize.Default()))
	if !ok || tx.Color != danger {
		t.Fatalf("the danger item's text is drawn in %v, want %v", tx.Color, danger)
	}
	iconInk := color.NRGBA{}
	for _, mk := range l.masks {
		iconInk = mk.Color
	}
	if iconInk != danger {
		t.Fatalf("the danger item's icon is drawn in %v, want %v", iconInk, danger)
	}
	plain, _ := textAt(w.Offscreen().Ops(), faceIn(Font, nil).Shape("Rename", TextSize.Default()))
	if plain == nil || plain.Color == danger {
		t.Fatal("a plain item is drawn in the danger colour")
	}
}

// arrowOf returns the base and the point of the arrow drawn, in device pixels: the last ribbon, over the border's
// where tooltip.border is set.
func arrowOf(t *testing.T, l look) (base, point geom.Point) {
	t.Helper()
	if n := len(l.ribbons); n < 1 || n > 2 || len(l.ribbons[n-1].Points) != 2 {
		t.Fatalf("the tip draws %d ribbons, want one arrow of two points, and the border's under it", n)
	}
	r := l.ribbons[len(l.ribbons)-1]
	return r.Transform.Apply(r.Points[0].At), r.Transform.Apply(r.Points[1].At)
}

// A tip in the tree, with tooltip.arrow set, draws its arrow as one ribbon out from the edge it is asked for, at the
// place along it asked for, inside its box; the card and the arrow's base meet on whole device pixels at rest, at
// zoom 1 and 1.5.
func TestATipInTheTreeDrawsItsArrowWhereAsked(t *testing.T) {
	th := Dark().With(theme.Set(TooltipArrow, 5), theme.Set(TooltipBorder, color.NRGBA{R: 0x3d, G: 0x44, B: 0x52, A: 0xff}))
	for _, zoom := range []float32{1, 1.5} {
		tp := NewTip("Works once, for 15 minutes")
		tp.Arrow, tp.ArrowAt = TipArrowDown, -27
		w, run := stageLook(t, &frame{child: Column(tp), size: geom.Sz(800, 600)}, th, zoom)
		u := stageUI(t, w, run)
		was := float32(-1)
		for f := range 30 {
			run(1)
			l := lookOf(w.Offscreen().Ops())
			if l.card == nil {
				t.Fatalf("zoom %v, frame %d: the tip draws no card with a shadow", zoom, f)
			}
			if l.opacity < was-1e-4 {
				t.Fatalf("zoom %v, frame %d of the arrival: the tip faded from %v back to %v", zoom, f, was, l.opacity)
			}
			was = l.opacity
			box, _ := u.Bounds(tp)
			if s := spills(w.Offscreen().Ops(), box.Size(), 0); len(s) > 0 {
				t.Fatalf("zoom %v, frame %d: the tip draws outside its box %v: %v", zoom, f, box, s)
			}
			base, point := arrowOf(t, l)
			if !nearPx(base.Y, l.cardRect.Max.Y) || !nearPx(point.Y, base.Y+5) || point.X != base.X {
				t.Fatalf("zoom %v, frame %d: the arrow runs from %v to %v, want down 5 px from the card's bottom %v",
					zoom, f, base, point, l.cardRect.Max.Y)
			}
			if want := l.cardRect.Max.X - 27; math.Abs(float64(base.X-want)) > 0.01 {
				t.Fatalf("zoom %v, frame %d: the arrow stands at %v, want 27 px in from the right, at %v", zoom, f,
					base.X, want)
			}
			arrow := l.ribbons[len(l.ribbons)-1].Points
			if arrow[0].Width != 10 || arrow[1].Width != 0 {
				t.Fatalf("zoom %v: the arrow tapers from %v to %v, want 10 to 0", zoom, arrow[0].Width, arrow[1].Width)
			}
		}
		l := lookOf(w.Offscreen().Ops())
		if was != 1 || l.layers != 0 || !wholeRect(device(l.cardRect, zoom)) {
			t.Fatalf("zoom %v, at rest the tip is %v faded in, in %d layers, its card at %v", zoom, was, l.layers,
				l.cardRect)
		}
	}
}

// A tip with no arrow token draws no arrow, whatever edge it is given.
func TestATipDrawsNoArrowWithoutTheToken(t *testing.T) {
	tp := NewTip("Words")
	tp.Arrow = TipArrowUp
	w, run := stageLook(t, &frame{child: Column(tp), size: geom.Sz(800, 600)}, Dark(), 1)
	run(30)
	if l := lookOf(w.Offscreen().Ops()); len(l.ribbons) != 0 {
		t.Fatalf("with no tooltip.arrow, the tip draws %d ribbons", len(l.ribbons))
	}
}

// A tooltip opened by the pointer draws its arrow at the pointer: up from the card's top where it opens below, and
// down from its bottom where the screen runs out below. It fades in on every frame of its arrival, rests crisp, and
// fades out as the pointer leaves.
func TestATooltipsArrowPointsAtThePointer(t *testing.T) {
	th := Dark().With(theme.Set(TooltipArrow, 5))
	for _, low := range []bool{false, true} {
		b := NewButton("Hover me")
		tip := NewTooltip(b, "Works once")
		w, run := stageLook(t, &frame{child: Column(Row(NewSpacer(), tip)), size: geom.Sz(800, 600)}, th, 1)
		if low {
			// Room for nothing below the button
			w.Offscreen().SetWorkArea(geom.Rc(0, 0, 800, 40))
		} else {
			w.Offscreen().SetWorkArea(geom.Rc(0, 0, 800, 600))
		}
		run(2)
		u := stageUI(t, w, run)
		r, _ := u.Bounds(b)
		at := r.Center()
		w.Input(input.PointerMove{Pos: at, Time: time.Now()})
		pointer := w.Offscreen().ToScreen(at)
		was := float32(-1)
		shown := 0
		for f := range 90 {
			tickPopup(tip.tip.popup)
			run(1)
			if tip.tip.popup == nil || tip.tip.popup.Offscreen() == nil {
				continue
			}
			pw := tip.tip.popup.Offscreen()
			l := lookOf(pw.Ops())
			if l.card == nil {
				continue
			}
			shown++
			if l.opacity < was-1e-4 {
				t.Fatalf("low %v, frame %d of the arrival: the tooltip faded from %v back to %v", low, f, was, l.opacity)
			}
			was = l.opacity
			base, point := arrowOf(t, l)
			base, point = pw.ToScreen(base), pw.ToScreen(point)
			if math.Abs(float64(point.X-pointer.X)) > 0.5 {
				t.Fatalf("low %v, frame %d: the arrow points at x %v, the pointer is at %v", low, f, point.X, pointer.X)
			}
			if up := point.Y < base.Y; up == low {
				t.Fatalf("low %v, frame %d: the arrow points up %v, from %v to %v", low, f, up, base, point)
			}
		}
		if shown == 0 || was != 1 {
			t.Fatalf("low %v: the tooltip showed on %d frames and ended %v faded in", low, shown, was)
		}
		w.Input(input.PointerLeave{Time: time.Now()})
		for f := range 60 {
			run(1)
			if tip.tip.popup != nil {
				t.Fatalf("frame %d: the tooltip stays open as the pointer leaves", f)
			}
		}
	}
}

// A closed drop-down shows its choice's hint at the right, before the chevron, in the hint's colour, and is wide
// enough for both. Its fill and chevron take dropdown.fill and dropdown.chevron where the theme sets them.
func TestAClosedDropdownShowsItsHint(t *testing.T) {
	fill, chev := color.NRGBA{R: 0x0f, G: 0x11, B: 0x15, A: 0xff}, color.NRGBA{R: 0x7b, G: 0x82, B: 0x91, A: 0xff}
	th := Dark().With(theme.Set(DropdownFill, fill), theme.Set(DropdownChevron, chev))
	d := NewDropdown([]MenuItem{{Label: "relay.example.com", Hint: "12 ms · Stockholm"}, {Label: "other"}})
	w, run := stageLook(t, &frame{child: Column(d), size: geom.Sz(800, 600)}, th, 1)
	run(30)
	ops := w.Offscreen().Ops()
	face, size := faceIn(Font, nil), TextSize.Default()
	label, ok := textAt(ops, face.Shape("relay.example.com", size))
	if !ok {
		t.Fatal("the choice is not drawn whole")
	}
	hint, ok := textAt(ops, face.Shape("12 ms · Stockholm", size))
	if !ok {
		t.Fatal("the hint is not drawn whole")
	}
	if hint.Color != MenuHint.Default() {
		t.Fatalf("the hint is drawn in %v, want %v", hint.Color, MenuHint.Default())
	}
	pad := FieldPadding.Default()
	if gap := hint.Transform.C - (label.Transform.C + face.Shape("relay.example.com", size).Advance); gap < pad-0.01 {
		t.Fatalf("the hint stands %v after the choice, want at least %v", gap, pad)
	}
	if end := hint.Transform.C + face.Shape("12 ms · Stockholm", size).Advance; end > d.size.W-pad-chevron-pad+0.01 {
		t.Fatalf("the hint ends at %v, over the chevron's room in a drop-down %v wide", end, d.size.W)
	}
	var box *paint.RRectOp
	var mark *paint.MaskOp
	for _, op := range ops {
		switch op := op.(type) {
		case *paint.RRectOp:
			if box == nil && op.Stroke.Width > 0 {
				box = op
			}
		case *paint.MaskOp:
			mark = op
		}
	}
	if box == nil || box.Fill.Solid != fill {
		t.Fatalf("the drop-down is filled %v, want dropdown.fill %v", box, fill)
	}
	if mark == nil || mark.Color != chev {
		t.Fatalf("the chevron is drawn in %v, want dropdown.chevron %v", mark, chev)
	}
	// Choosing the item with no hint shows no hint.
	do(t, w, func(u *gunim.UI) { d.SetSelected(1, u) })
	run(2)
	if _, ok := textAt(w.Offscreen().Ops(), face.Shape("12 ms · Stockholm", size)); ok {
		t.Fatal("the hint of the item no longer chosen still shows")
	}
}

// A drop-down too narrow for its choice and hint cuts the hint short first, and leaves it out where little of it
// would show, so the choice stays whole as long as it can.
func TestANarrowDropdownCutsItsHintFirst(t *testing.T) {
	face, size := faceIn(Font, nil), TextSize.Default()
	label := face.Shape("relay.example.com", size).Advance
	pad := FieldPadding.Default()
	frameOf := func(w float32) float32 { return pad + label + pad + w + pad + chevron + pad }
	for _, c := range []struct {
		hint      float32
		cut, gone bool
	}{{hint: 60, cut: true}, {hint: 8, gone: true}} {
		d := NewDropdown([]MenuItem{{Label: "relay.example.com", Hint: "12 ms · Stockholm"}})
		d.MaxWidth = frameOf(c.hint)
		w, run := stageLook(t, &frame{child: Column(d), size: geom.Sz(800, 600)}, Dark(), 1)
		run(2)
		ops := w.Offscreen().Ops()
		if _, ok := textAt(ops, face.Shape("relay.example.com", size)); !ok {
			t.Fatalf("with %v px for the hint, the choice is not drawn whole", c.hint)
		}
		hints := 0
		for _, op := range ops {
			if tx, ok := op.(*paint.TextOp); ok && tx.Color == MenuHint.Default() {
				hints++
				if end := tx.Transform.C + tx.Glyphs[len(tx.Glyphs)-1].At.X; end > d.MaxWidth-pad-chevron-pad {
					t.Fatalf("with %v px for the hint, the hint runs to %v, past its room", c.hint, end)
				}
			}
		}
		if c.gone && hints != 0 || c.cut && hints != 1 {
			t.Fatalf("with %v px for the hint, %d hints are drawn", c.hint, hints)
		}
	}
}

// A drop-down's list in a popup fades in and unfolds on every frame as it opens, rests crisp with no layer, and
// fades out on every frame as it closes, at zoom 1 and 1.5.
func TestADropdownsListGlidesInAndOutAndRestsCrisp(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		d := NewDropdown(Labels("Low", "Medium", "High"))
		w, run := stageLook(t, &frame{child: Column(d), size: geom.Sz(800, 600)}, Dark(), zoom)
		run(2)
		click(w, 20, 10)
		var pw interface {
			Ops() []paint.Op
			Scale() float32
		}
		was := float32(-1)
		var l look
		for f := range 40 {
			tickPopup(d.popup)
			run(1)
			if d.popup == nil || d.popup.Offscreen() == nil {
				continue
			}
			pw = d.popup.Offscreen()
			if l = lookOf(pw.Ops()); l.card == nil {
				continue
			}
			if l.card.Radius != MenuRadius.Default() {
				t.Fatalf("zoom %v, frame %d: the list's card is drawn with radius %v", zoom, f, l.card.Radius)
			}
			if l.opacity < was-1e-4 || l.scale < 0.96-1e-3 || l.scale > 1+1e-3 {
				t.Fatalf("zoom %v, frame %d of opening: the list is %v faded in, from %v, scaled %v", zoom, f,
					l.opacity, was, l.scale)
			}
			was = l.opacity
		}
		if pw == nil || was != 1 || l.layers != 0 || !wholeRect(device(l.cardRect, pw.Scale())) {
			t.Fatalf("zoom %v, at rest the list is %v faded in, in %d layers, its card at %v", zoom, was, l.layers,
				l.cardRect)
		}
		// A closing popup's window takes no ticks: the menu's own fade, and what it paints, show the glide.
		m := d.menu
		w.Input(input.KeyPress{Key: input.KeyEscape, Time: time.Now()})
		for f := range 40 {
			run(1)
			in := m.in.Value()
			l := lookOf(painted(m, geom.Sz(400, 300)))
			if l.opacity > was+1e-4 || !nearPx(l.opacity, min(max(in, 0), 1)) {
				t.Fatalf("zoom %v, frame %d of closing: the list is %v faded in, from %v, its fade at %v", zoom, f,
					l.opacity, was, in)
			}
			was = l.opacity
			if !m.in.Active() {
				break
			}
		}
		if was > 0.5 {
			t.Fatalf("zoom %v: the list closed from %v faded in, at once", zoom, was)
		}
	}
}

// edgeOf returns the alpha of the ring a button draws inside its edge, where it is the accent's colour or on its
// way to it from none, or 0 where it draws none: the button's open look.
func edgeOf(ops []paint.Op, accent color.NRGBA) uint8 {
	for _, op := range ops {
		if r, ok := op.(*paint.RRectOp); ok && r.Inset[0].Spread > 0 {
			c := r.Inset[0].Color
			if c.A == accent.A && (c.R != accent.R || c.G != accent.G || c.B != accent.B) {
				// A full ring of a colour other than the accent's
				return 0
			}
			return c.A
		}
	}
	return 0
}

// An IconButton set open before its first layout shows its open look on its first frame: lit, with its edge in the
// accent, and a screen reader hears it expanded.
func TestAButtonSetOpenEarlyShowsOpenAtOnce(t *testing.T) {
	b := NewIconButton(icon.Ellipsis, "More")
	b.SetOpen(true, nil)
	w, run := stageLook(t, &frame{child: Column(b), size: geom.Sz(800, 600)}, Dark(), 1)
	run(1)
	if a := edgeOf(w.Offscreen().Ops(), Accent.Default()); a != Accent.Default().A {
		t.Fatalf("set open before its first layout, the button's first frame draws its accent line at alpha %d", a)
	}
	if st := b.Access().State; st&access.StateExpanded == 0 {
		t.Fatal("an open button does not say it is expanded")
	}
}

// A button opened from a context menu by ToggleBy holds its open look while the menu shows, gliding in and out on
// every frame, and lets go as the menu closes by Escape, by a pick, or by ToggleBy again.
func TestAButtonThatOpensAMenuStaysOpenWhileItShows(t *testing.T) {
	for _, how := range []string{"escape", "pick", "again"} {
		b := NewIconButton(icon.Ellipsis, "More")
		b.KeepFocus = true
		var c *ContextMenu
		b.OnClick = func(u *gunim.UI) gunim.Intent { c.ToggleBy(b, u); return nil }
		c = NewContextMenu(Column(b), Labels("Rename", "Duplicate"))
		w, run := stageLook(t, &frame{child: Column(c), size: geom.Sz(800, 600)}, Dark(), 1)
		run(2)
		u := stageUI(t, w, run)
		r, _ := u.Bounds(b)
		click(w, r.Center().X, r.Center().Y)
		was := uint8(0)
		for f := range 30 {
			run(1)
			a := edgeOf(w.Offscreen().Ops(), Accent.Default())
			if a < was {
				t.Fatalf("%s: frame %d of opening, the open look faded from %d to %d", how, f, was, a)
			}
			was = a
		}
		if !b.Open() || was != Accent.Default().A || c.popup == nil {
			t.Fatalf("%s: with its menu open, the button is open %v, its line at %d", how, b.Open(), was)
		}
		switch how {
		case "escape":
			w.Input(input.KeyPress{Key: input.KeyEscape, Time: time.Now()})
		case "pick":
			w.Input(input.KeyPress{Key: input.KeyDown, Time: time.Now()})
			w.Input(input.KeyPress{Key: input.KeyEnter, Time: time.Now()})
		case "again":
			click(w, r.Center().X, r.Center().Y)
		}
		for f := range 30 {
			run(1)
			a := edgeOf(w.Offscreen().Ops(), Accent.Default())
			if a > was {
				t.Fatalf("%s: frame %d of closing, the open look came back from %d to %d", how, f, was, a)
			}
			was = a
		}
		if b.Open() || was != 0 || c.popup != nil {
			t.Fatalf("%s: with its menu closed, the button is open %v, its line at %d, the menu open %v", how,
				b.Open(), was, c.popup != nil)
		}
	}
}

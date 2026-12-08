package widget

import (
	"image/color"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// Drawer tokens.
var (
	// DrawerWidth is how wide a [Drawer]'s panel is when open.
	DrawerWidth = theme.Length("drawer.width", 280)
	// DrawerFill fills the panel, DrawerEdge draws a line along its inner edge, and DrawerShadow is the shadow it
	// casts over the main child, none by default. Where a theme leaves them unset, the fill is [PanelFill] and the
	// edge [MenuBorder].
	DrawerFill   = theme.Color("drawer.fill", color.NRGBA{R: 0x1d, G: 0x20, B: 0x28, A: 0xff})
	DrawerEdge   = theme.Color("drawer.edge", color.NRGBA{R: 0x3a, G: 0x40, B: 0x50, A: 0xff})
	DrawerShadow = theme.Choice("drawer.shadow", paint.Shadow{})
	// DrawerHeaderHeight is the height of the header over the panel's content, with the rule under it, and
	// DrawerPadding the room before the title.
	DrawerHeaderHeight = theme.TextRow("drawer.header.height", 48)
	DrawerPadding      = theme.Length("drawer.padding", 16)
	// DrawerTitleFont sets the title, in [TextSize]. Unset, it is [BoldFont], or [Font] where a theme sets Font and
	// leaves BoldFont.
	DrawerTitleFont = theme.Choice[*text.Face]("drawer.title.font", nil)
	// DrawerCountFill and DrawerCountInk are the pill a count stands on after the title and its words, set as a
	// [Badge] is, in [BadgeHeight], [BadgePadding], [BadgeSize] and [BadgeFont]. Where a theme leaves them unset,
	// they are a tab's count's, [TabCountFill] and [TabCountInk].
	DrawerCountFill = theme.Color("drawer.count.fill", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x10})
	DrawerCountInk  = theme.Foreground("drawer.count.ink", color.NRGBA{R: 0xa2, G: 0xa8, B: 0xb5, A: 0xff})
)

// Drawer holds a main child and a panel at its end that slides in and out, such as a list of a conversation's
// members. The main child narrows as the panel comes, so the panel covers nothing, and the panel's content slides
// in with it from the edge and fades in. A closed panel is not drawn and takes no input, and closing it takes the
// keyboard from inside it to the main child.
//
// The drawer draws the panel's ground, in [DrawerFill] with a line along its inner edge, and, given a Title, a
// header over the panel's content: the title at the start, a count after it, and a close button at the end, with a
// rule under them. The close button closes the drawer and runs OnClose.
type Drawer struct {
	anim.Group
	main, panel gunim.Node
	// Width is the open panel's width. NewDrawer sets it to [DrawerWidth].
	Width theme.Token[float32]
	// Title, when set, shows in the header over the panel's content.
	Title string
	// Count, when set, shows on a pill after the title, as the number of members a list holds.
	Count string
	// NoClose leaves the close button out of the header.
	NoClose bool
	// OnClose runs on the UI goroutine as the user closes the drawer with its close button; a non-nil result is
	// sent to the application as the drawer's intent. The drawer closes itself.
	OnClose func(u *gunim.UI) gunim.Intent

	open *anim.Float
	// laid is set by the first layout. A drawer opened before it shows
	// open at once.
	laid bool
	head panelHead
	// counted is the count shaped, and closeRoom the room the close button took from the header's end at the last
	// layout.
	counted   shapedText
	closeRoom float32
}

// NewDrawer returns main with panel closed beside it.
func NewDrawer(main, panel gunim.Node) *Drawer {
	d := &Drawer{main: main, panel: panel, open: anim.NewFloat(0), Width: DrawerWidth}
	d.Add(d.open)
	d.head = newPanelHead(func(u *gunim.UI) gunim.Intent {
		d.SetOpen(false, u)
		if d.OnClose != nil {
			send(u, d, d.OnClose(u))
		}
		return nil
	})
	return d
}

// SetOpen slides the panel in, or out, and sends no intent. Before the
// drawer is laid out, or with a nil u, the panel jumps there.
func (d *Drawer) SetOpen(on bool, u *gunim.UI) {
	if on == d.Open() {
		return
	}
	if u == nil {
		d.open.Jump(map[bool]float32{false: 0, true: 1}[on])
		return
	}
	if on {
		u.Cue(gunim.CueOpen, d.panel)
	} else {
		u.Cue(gunim.CueClose, d.panel)
	}
	// No overshoot: the main child reflows as the panel slides, and should do so once each way.
	if to := map[bool]float32{false: 0, true: 1}[on]; d.laid {
		d.open.Animate(to, Settle.Get(u.Theme()))
	} else {
		d.open.Jump(to)
	}
	if !on && (u.HasFocus(d.panel) || u.Focused() == gunim.Node(d.head.close)) {
		u.FocusFirst(d.main)
	}
	u.Invalidate()
}

// Open reports whether the panel is open, or opening.
func (d *Drawer) Open() bool { return d.open.Target() > 0.5 }

// Children implements [gunim.Composite].
func (d *Drawer) Children() []gunim.Node {
	return append([]gunim.Node{d.main, d.panel}, d.head.kids(d.closes())...)
}

// closes reports whether the header shows a close button.
func (d *Drawer) closes() bool { return d.Title != "" && !d.NoClose }

// shown returns how much of the panel shows, from 0 to 1.
func (d *Drawer) shown() float32 { return min(max(d.open.Value(), 0), 1) }

// headerHeight is the height of the header, or 0 without a title.
func (d *Drawer) headerHeight(th *theme.Live) float32 {
	if d.Title == "" {
		return 0
	}
	return DrawerHeaderHeight.Get(th)
}

// Layout implements [gunim.Node]: the main child in what the panel leaves, and the panel at its full width, only
// the part in view showing, under its header.
func (d *Drawer) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	th := f.Theme
	d.laid = true
	d.head.keep(d.closes(), d, f, kids)
	w := min(d.Width.Get(th), c.Max.W)
	in := w * d.shown()
	head := min(d.headerHeight(th), c.Max.H)
	main, panel := kids.At(0), kids.At(1)
	main.Layout(gunim.Tight(geom.Sz(max(c.Max.W-in, 0), c.Max.H)))
	main.Place(geom.Point{})
	panel.Layout(gunim.Tight(geom.Sz(w, c.Max.H-head)))
	edge := c.Max.W - in
	panel.Place(geom.Pt(edge, head))
	// The close button at the end of the header, centred down it above the rule.
	d.closeRoom = d.head.placeClose(kids, th, edge+w-DialogCloseInset.Get(th), 0, head-1)
	return c.Max
}

// Paint implements [gunim.Node].
func (d *Drawer) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	th := f.Theme
	for k := range kids.All {
		if k.Node() == d.main {
			k.Paint(p)
		}
	}
	t := d.shown()
	if t <= 0.01 {
		return
	}
	w := min(d.Width.Get(th), box.W)
	edge := max(box.W-w*t, 0)
	area := geom.Rect{Min: geom.Pt(edge, 0), Max: box.Point()}
	if sh := DrawerShadow.Get(th); sh.Color.A > 0 {
		sh.Color.A = uint8(float32(sh.Color.A) * t)
		p.ShadowRRect(area, 0, paint.Fill{}, sh)
	}
	defer p.Layer(paint.LayerOpts{Bounds: area, Opacity: t, Clip: true})()
	p.RRect(geom.Rect{Min: area.Min, Max: geom.Pt(edge+w, box.H)}, 0, paint.Solid(colorOr(DrawerFill, PanelFill, th)))
	d.paintHead(p, th, edge, w)
	for k := range kids.All {
		if n := k.Node(); n == d.panel || d.head.is(k) && d.head.in {
			k.Paint(p)
		}
	}
	// The line along the panel's edge, over it.
	p.RRect(geom.Rc(edge, 0, devicePixels(p, 1), box.H), 0, paint.Solid(colorOr(DrawerEdge, MenuBorder, th)))
}

// paintHead paints the header across the panel, which starts at x and is w wide: the title, the count on its pill
// and the rule under them. The close button paints itself.
func (d *Drawer) paintHead(p *paint.Painter, th *theme.Live, x, w float32) {
	h := d.headerHeight(th)
	if h <= 0 {
		return
	}
	pad := DrawerPadding.Get(th)
	rowH := h - 1
	end := x + w - pad
	if d.closeRoom > 0 {
		end = x + w - DialogCloseInset.Get(th) - d.closeRoom
	}
	// The count stands right after the title, which gives way to it where the row runs short.
	var count text.Run
	var countW float32
	if d.Count != "" {
		count = d.counted.shape(widgetFace(theme.Token[*text.Face]{}, BadgeFont, th), d.Count, BadgeSize.Get(th))
		countW = max(count.Advance+2*BadgePadding.Get(th), BadgeHeight.Get(th))
	}
	gap := IconGap.Get(th)
	room := end - x - pad
	if countW > 0 {
		room -= countW + gap
	}
	face, size := headFace(DrawerTitleFont, th), TextSize.Get(th)
	title := d.head.run.shape(face, d.Title, size)
	d.head.paintTitle(p, face, d.Title, size, x+pad, 0, rowH, room, Ink.Get(th))
	if countW > 0 {
		bh := BadgeHeight.Get(th)
		cx := x + pad + min(title.Advance, max(room, 0)) + gap
		pill := geom.Rc(cx, (rowH-bh)/2, countW, bh)
		p.RRect(pill, bh/2, paint.Solid(colorOr(DrawerCountFill, TabCountFill, th)))
		count.Paint(p, geom.Pt(pill.Min.X+(countW-count.Advance)/2, pill.Min.Y+(bh-count.Height())/2), colorOr(DrawerCountInk, TabCountInk, th))
	}
	p.RRect(geom.Rc(x, rowH, w, devicePixels(p, 1)), 0, paint.Solid(colorOr(DrawerEdge, MenuBorder, th)))
}

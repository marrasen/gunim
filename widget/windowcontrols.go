package widget

import (
	"image/color"
	"math"
	"slices"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// Theme tokens for a chromeless window's buttons.
var (
	// WindowButtonHot lights the minimize and maximize buttons under
	// the pointer, and WindowCloseHot the close button, red as Windows
	// makes it.
	WindowButtonHot = theme.Color("window.button.hot", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x16})
	WindowCloseHot  = theme.Color("window.close.hot", color.NRGBA{R: 0xc4, G: 0x2b, B: 0x1c, A: 0xff})
	// WindowButtonPressed fills a minimize or maximize button while it is held, and WindowClosePressed the close
	// button. Unset, the first is WindowButtonHot at 60%, quieter than the hover as Windows 11 has it, and the second
	// WindowCloseHot with 15% of [MenubarFill] in it, a deeper red.
	WindowButtonPressed = theme.Color("window.button.pressed", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x0d})
	WindowClosePressed  = theme.Color("window.close.pressed", color.NRGBA{R: 0xaa, G: 0x28, B: 0x1d, A: 0xff})
	// WindowButtonInk draws the buttons' glyphs at rest, and WindowButtonHotInk under the pointer. Unset, the first
	// is [Ink] faded towards [MenubarFill] by 30%, or less where that would leave it under 3:1 against the bar, and
	// the second is Ink. WindowCloseHotInk draws the close glyph on WindowCloseHot.
	WindowButtonInk    = theme.Foreground("window.button.ink", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0xb3})
	WindowButtonHotInk = theme.Foreground("window.button.hot.ink", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0xff})
	WindowCloseHotInk  = theme.Foreground("window.close.hot.ink", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
	// WindowButtonWidth is each button's width, as Windows 11 has it, and WindowButtonCompactWidth a compact title
	// bar's.
	WindowButtonWidth        = theme.Length("window.button.width", 46)
	WindowButtonCompactWidth = theme.Length("window.button.compact.width", 36)
)

// heldGlyph is a held button's glyph: its lit glyph, hot, a touch dimmer, as Windows 11 dims it, and still at 3:1 or
// more against the held fill, ground.
func heldGlyph(hot, ground color.NRGBA) color.NRGBA { return quietInk(hot, ground, 0.15, 3) }

// The window buttons' colours, made from the theme's own where it leaves their tokens unset.
func windowButtonInk(th *theme.Live) color.NRGBA {
	return quietInk(Ink.Get(th), MenubarFill.Get(th), 0.3, 3)
}

func windowButtonPressed(th *theme.Live) color.NRGBA {
	c := WindowButtonHot.Get(th)
	c.A = uint8(float32(c.A)*0.6 + 0.5)
	return c
}

func windowClosePressed(th *theme.Live) color.NRGBA {
	return anim.Mix(anim.ColorCodec, WindowCloseHot.Get(th), opaque(MenubarFill.Get(th)), 0.15)
}

// TitleBarCompactHeight is the height of a compact title bar, such as a small window's kept beside others.
var TitleBarCompactHeight = theme.TextRow("titlebar.compact.height", 26)

// windowButton is one of the buttons at the end of a title bar.
type windowButton int

const (
	pinButton windowButton = iota
	minimizeButton
	maximizeButton
	closeButton
	noButton windowButton = -1
)

// WindowControls are a chromeless window's minimize, maximize and close
// buttons, for the end of its title bar, drawn as Windows 11 draws them.
// Maximize shows restore while the window is maximized. It is the
// window's [gunim.MaximizeButton], for the snap layouts Windows 11 hangs
// on it. Close does what the system's does: see [gunim.UI.AskToClose].
//
// NoMinimize, NoMaximize and NoClose leave buttons out, for a small
// window such as one that asks a question. With all three left out, and
// no Pin, the controls take no room. Without maximize, the window tells
// the system it has no maximize button, so Windows 11 shows no snap
// layouts, and a double click on the title bar leaves the window as it
// is.
type WindowControls struct {
	anim.Group
	// Pin adds a button before minimize that keeps the window above other windows; see [gunim.UI.SetPinned].
	Pin bool
	// NoMinimize, NoMaximize and NoClose leave out the minimize, maximize and close buttons.
	NoMinimize, NoMaximize, NoClose bool
	// Compact makes the buttons narrower, and as tall as [TitleBarCompactHeight] when nothing sets their height.
	Compact bool
	// hot lights each button under the pointer, and press each button held down with the pointer on it.
	hot   [4]*anim.Float
	press [4]*anim.Float
	over  windowButton
	down  windowButton
	click Clicker
	// size, bw, maxed and pinned are the buttons' size, each button's width, and whether the window was maximized
	// and pinned, at the last layout.
	size   geom.Size
	bw     float32
	maxed  bool
	pinned bool
}

// NewWindowControls returns the three buttons. Set NoMinimize,
// NoMaximize or NoClose to leave some out.
func NewWindowControls() *WindowControls {
	c := &WindowControls{over: noButton, down: noButton}
	for i := range c.hot {
		c.hot[i], c.press[i] = anim.NewFloat(0), anim.NewFloat(0)
		c.Add(c.hot[i], c.press[i])
	}
	return c
}

// buttons returns the buttons shown, in order.
func (c *WindowControls) buttons() []windowButton {
	out := make([]windowButton, 0, 4)
	for _, b := range []struct {
		b  windowButton
		on bool
	}{{pinButton, c.Pin}, {minimizeButton, !c.NoMinimize}, {maximizeButton, !c.NoMaximize}, {closeButton, !c.NoClose}} {
		if b.on {
			out = append(out, b.b)
		}
	}
	return out
}

// width returns each button's width in th.
func (c *WindowControls) width(th *theme.Live) float32 {
	if c.Compact {
		return WindowButtonCompactWidth.Get(th)
	}
	return WindowButtonWidth.Get(th)
}

// laidWidth returns each button's width at the last layout, or the default's before one.
func (c *WindowControls) laidWidth() float32 {
	if c.bw > 0 {
		return c.bw
	}
	return c.width(nil)
}

// height returns the title bar's height, for buttons not told it.
func (c *WindowControls) height(th *theme.Live) float32 {
	if c.Compact {
		return TitleBarCompactHeight.Get(th)
	}
	return MenubarHeight.Get(th)
}

// Layout implements [gunim.Node]: the buttons as tall as the title
// bar.
func (c *WindowControls) Layout(cs gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	c.size, c.maxed, c.pinned, c.bw = geom.Size{}, f.Maximized(), f.Pinned(), c.width(f.Theme)
	if !f.Chromeless() {
		// The system's title bar has its own.
		return cs.Constrain(geom.Size{})
	}
	h := cs.Max.H
	if h <= 0 {
		h = c.height(f.Theme)
	}
	c.size = cs.Constrain(geom.Sz(float32(len(c.buttons()))*c.bw, h))
	return c.size
}

// MaximizeRect implements [gunim.MaximizeButton]. It is empty without a
// maximize button, which tells the system there is none.
func (c *WindowControls) MaximizeRect(size geom.Size) geom.Rect {
	i := slices.Index(c.buttons(), maximizeButton)
	if i < 0 {
		return geom.Rect{}
	}
	bw := c.laidWidth()
	return geom.Rc(float32(i)*bw, 0, bw, size.H)
}

// buttonAt is the button under p, or noButton.
func (c *WindowControls) buttonAt(p geom.Point, size geom.Size) windowButton {
	if p.Y < 0 || p.Y >= size.H || p.X < 0 {
		return noButton
	}
	if i, bs := int(p.X/c.laidWidth()), c.buttons(); i < len(bs) {
		return bs[i]
	}
	return noButton
}

// act does what button b does.
func (c *WindowControls) act(b windowButton, u *gunim.UI) {
	switch b {
	case pinButton:
		// A window the system cannot pin stays as it is, and the button shows so.
		_ = u.SetPinned(!u.Pinned())
	case minimizeButton:
		u.Minimize()
	case maximizeButton:
		u.ToggleMaximize()
	case closeButton:
		u.AskToClose()
	default:
		// No button is no button.
	}
}

// Handle implements [gunim.Handler]: a button lights under the pointer, deepens while it is held with the pointer
// on it, and acts when the button pressed on it is let go on it.
func (c *WindowControls) Handle(e input.Event, u *gunim.UI) bool {
	size := geom.Sz(float32(len(c.buttons()))*c.laidWidth(), c.height(u.Theme()))
	if b, ok := u.Bounds(c); ok {
		size = b.Size()
	}
	switch e := e.(type) {
	case input.PointerEnter:
		c.light(c.buttonAt(e.Pos, size), u)
	case input.PointerMove:
		c.light(c.buttonAt(e.Pos, size), u)
	case input.PointerLeave:
		c.light(noButton, u)
	case input.PointerDown:
		if e.Button != input.ButtonPrimary {
			return false
		}
		c.down = c.buttonAt(e.Pos, size)
		c.click.Press(e, int(c.down))
		// A finger has no hover: the press lights the button it lands on.
		c.light(c.down, u)
		c.held(u)
	case input.PointerUp:
		at := c.buttonAt(e.Pos, size)
		c.down = noButton
		c.held(u)
		if at != noButton && c.click.Release(e, int(at)) {
			c.act(at, u)
		}
	default:
		return false
	}
	return true
}

// light lights button b, and dims the rest.
func (c *WindowControls) light(b windowButton, u *gunim.UI) {
	if b == c.over {
		return
	}
	c.over = b
	for k, h := range c.hot {
		to := float32(0)
		if windowButton(k) == b {
			to = 1
		}
		h.Animate(to, Quick.Get(u.Theme()))
	}
	c.held(u)
	u.Invalidate()
}

// held deepens the button held down while the pointer is on it, and lets the rest go: a press dragged off its button
// shows it let go, as the release there will do nothing.
func (c *WindowControls) held(u *gunim.UI) {
	for k, h := range c.press {
		to := float32(0)
		if b := windowButton(k); b == c.down && c.down == c.over {
			to = 1
		}
		if h.Target() != to {
			h.Animate(to, Quick.Get(u.Theme()))
			u.Invalidate()
		}
	}
}

// Paint implements [gunim.Node].
func (c *WindowControls) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	th := f.Theme
	// The title bar's colour, for the row they end to read as one, or the application's own drawing under them.
	if !f.UnderTitleBar() {
		p.RRect(geom.Rect{Max: box.Point()}, 0, paint.Solid(MenubarFill.Get(th)))
	}
	ink := fieldColor(WindowButtonInk, th, windowButtonInk)
	bw := c.bw
	for i, b := range c.buttons() {
		r := geom.Rc(float32(i)*bw, 0, bw, box.H)
		glyph := c.paintLight(p, th, b, r, ink)
		mid := geom.Pt(float32(math.Round(float64(r.Center().X))), float32(math.Round(float64(r.Center().Y))))
		const g, w = 10, 1
		switch b {
		case pinButton:
			// The pin stands upright in the accent while pinned, and leans over in the ink while not.
			const s = 14
			at := geom.Rc(mid.X-s/2, mid.Y-s/2, s, s)
			if c.pinned {
				drawIcon(p, th, icon.Pin, at, Accent.Get(th), 1)
			} else {
				func() {
					defer p.Push(paint.Rotate(math.Pi/4, mid))()
					drawIcon(p, th, icon.Pin, at, glyph, 1)
				}()
			}
		case minimizeButton:
			p.RRect(geom.Rc(mid.X-g/2, mid.Y, g, w), 0, paint.Solid(glyph))
		case maximizeButton:
			if f.Maximized() {
				// Restore: a square with another behind it.
				p.RRect(geom.Rc(mid.X-g/2+2, mid.Y-g/2, g-2, w), 0, paint.Solid(glyph))
				p.RRect(geom.Rc(mid.X+g/2-w, mid.Y-g/2, w, g-2), 0, paint.Solid(glyph))
				p.RRectStroke(geom.Rc(mid.X-g/2, mid.Y-g/2+2, g-2, g-2), 1, paint.Fill{}, paint.Stroke{Width: w, Color: glyph})
			} else {
				p.RRectStroke(geom.Rc(mid.X-g/2, mid.Y-g/2, g, g), 1, paint.Fill{}, paint.Stroke{Width: w, Color: glyph})
			}
		case closeButton:
			// Two strokes crossed.
			for _, a := range []float32{math.Pi / 4, -math.Pi / 4} {
				func() {
					defer p.Push(paint.Rotate(a, mid))()
					p.RRect(geom.Rc(mid.X-g*0.7, mid.Y-w/2, g*1.4, w), 0, paint.Solid(glyph))
				}()
			}
		default:
			// No button under the pointer is nothing to draw.
		}
	}
}

// paintLight draws button b's light over r, lit under the pointer and deeper while held, and returns the ink its
// glyph takes, from ink at rest.
func (c *WindowControls) paintLight(p *paint.Painter, th *theme.Live, b windowButton, r geom.Rect, ink color.NRGBA) color.NRGBA {
	t := min(max(c.hot[b].Value(), 0), 1)
	q := min(max(c.press[b].Value(), 0), 1)
	if max(t, q) <= 0.01 {
		return ink
	}
	hot, held, hotInk := WindowButtonHot.Get(th), fieldColor(WindowButtonPressed, th, windowButtonPressed), inkOr(WindowButtonHotInk, th)
	if b == closeButton {
		hot, held, hotInk = WindowCloseHot.Get(th), fieldColor(WindowClosePressed, th, windowClosePressed), WindowCloseHotInk.Get(th)
	}
	hot.A = uint8(float32(hot.A)*max(t, q) + 0.5)
	fill := anim.Mix(anim.ColorCodec, hot, held, q)
	heldInk := heldGlyph(hotInk, overGround(opaque(held), opaque(MenubarFill.Get(th)), float64(held.A)/255))
	// Only the fill's colour fades, so the light stays on whole pixels.
	func() {
		defer p.Still()()
		p.RRect(r, 0, paint.Solid(fill))
	}()
	return anim.Mix(anim.ColorCodec, anim.Mix(anim.ColorCodec, ink, hotInk, max(t, q)), heldInk, q)
}

// WindowTitle is a chromeless window's title, centred in the room it is
// given, or at its start with AtStart. All of the room is title bar: a
// press on it moves the window, and a double click maximizes it.
type WindowTitle struct {
	// Text is the title.
	Text string
	// AtStart puts the title at the start of its room, left in a
	// left-to-right language, [WindowTitleInset] in from the edge.
	AtStart bool

	label *Label
	// size and ink are the title's size and ink worked out from the theme, held as tokens for the label while the
	// theme leaves the title's own unset.
	size fixedOf[float32]
	ink  fixedOf[color.NRGBA]
	// shown says the window is chromeless, so the title is the
	// window's to show.
	shown bool
	// bar is the width of the whole title bar the title's room starts
	// at, which a [TitleBar] gives it, so the title is centred on the
	// bar and not on the room the buttons leave; 0 centres it on its
	// room.
	bar float32
}

// WindowTitleInset is how far in from the start of its room a title
// with [WindowTitle.AtStart] begins, in logical pixels.
const WindowTitleInset = 14

// NewWindowTitle returns a title showing text.
func NewWindowTitle(text string) *WindowTitle {
	l := NewLabel(text)
	l.MaxLines = 1
	return &WindowTitle{Text: text, label: l}
}

// Label is the label showing the title, to style. Its Face, Size and Color follow [TitleBarTitleFont],
// [TitleBarTitleSize] and [TitleBarTitleInk], set on each layout.
func (t *WindowTitle) Label() *Label { return t.label }

// style gives the label the title's face, size and ink in th.
func (t *WindowTitle) style(th *theme.Live) {
	l := t.label
	l.Face = Font
	if TitleBarTitleFont.Get(th) != nil {
		l.Face = TitleBarTitleFont
	}
	l.Size = TitleBarTitleSize
	if !th.Sets(TitleBarTitleSize.Key()) {
		l.Size = t.size.of(titleSize(th))
	}
	l.Color = TitleBarTitleInk
	if !th.Sets(TitleBarTitleInk.Key()) {
		l.Color = t.ink.of(titleInk(th))
	}
}

// Children implements [gunim.Composite].
func (t *WindowTitle) Children() []gunim.Node { return []gunim.Node{t.label} }

// Layout implements [gunim.Node]: the title is centred, or at the
// start with AtStart, and cut short when the room runs out.
func (t *WindowTitle) Layout(cs gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	own := cs.Max
	k := kids.At(0)
	t.label.Text = t.Text
	t.style(f.Theme)
	t.shown = f.Chromeless()
	if !t.shown {
		// The system's title bar says it, or on a phone the system's
		// own bar names the application.
		k.Layout(gunim.Tight(geom.Size{}))
		return cs.Constrain(geom.Sz(own.W, 0))
	}
	if t.AtStart {
		size := k.Layout(gunim.Constraints{Max: geom.Sz(max(0, own.W-WindowTitleInset), own.H)})
		k.Place(geom.Pt(WindowTitleInset, max(0, (own.H-size.H)/2)))
		return own
	}
	size := k.Layout(gunim.Constraints{Max: own})
	x := (own.W - size.W) / 2
	if t.bar > 0 {
		// Centred on the whole bar, as the eye measures it, and moved
		// towards the start only as far as the buttons ask.
		x = min((t.bar-size.W)/2, own.W-size.W)
	}
	k.Place(geom.Pt(max(0, x), max(0, (own.H-size.H)/2)))
	return own
}

// Paint implements [gunim.Node].
func (t *WindowTitle) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	if t.shown {
		kids.At(0).Paint(p)
	}
}

// CaptionRects implements [gunim.Caption]: all of it.
//
// It is room left over, so a row holding it should let it grow.
func (t *WindowTitle) CaptionRects(size geom.Size) []geom.Rect {
	return []geom.Rect{{Max: size.Point()}}
}

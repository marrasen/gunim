package widget

import (
	"cmp"
	"image/color"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// Title bar tokens.
var (
	// TitleBarTitleSize is the size of a window's title in its title bar. Zero, the default, is 13/14 of [TextSize], a
	// little smaller than the content's text, as title bars set it.
	TitleBarTitleSize = theme.FontSize("titlebar.title.size", 0)
	// TitleBarTitleInk is the title's ink. Unset, it is [Ink] faded towards [MenubarFill] by 30%, or less where that
	// would leave it under 4.5:1 against the bar.
	TitleBarTitleInk = theme.Foreground("titlebar.title.ink", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0xb3})
	// TitleBarTitleFont is the title's face. Unset, it is [Font].
	TitleBarTitleFont = theme.Choice[*text.Face]("titlebar.title.font", nil)
	// TitleBarRule is the line under a title bar, [DividerWidth] wide, inside its bottom edge, so the bar stands
	// apart from the content below it. Unset, it is [DividerInk]; clear draws none.
	TitleBarRule = theme.Color("titlebar.rule", color.NRGBA{R: 0x3a, G: 0x40, B: 0x50, A: 0xff})
)

// titleSize is a window title's size: [TitleBarTitleSize], or 13/14 of [TextSize] where that is zero. A theme's text
// size scales both, and a zero stays zero.
//
// A theme switch to or from a theme that leaves the size zero glides the token through the small sizes on the way to
// or from zero. The title keeps above them: to a set size, above the lesser of it and the derived size, and to zero,
// above the derived size, which it glides to.
func titleSize(th *theme.Live) float32 {
	derived := TextSize.Get(th) * 13 / 14
	s := TitleBarTitleSize.Get(th)
	if th == nil {
		return cmp.Or(max(s, 0), derived)
	}
	switch to := TitleBarTitleSize.In(th.Active()); {
	case to > 0:
		return max(s, min(derived, to))
	case s > 0:
		return max(s, derived)
	}
	return derived
}

// titleInk is a window title's ink, made from the theme's own where it leaves TitleBarTitleInk unset.

func titleInk(th *theme.Live) color.NRGBA {
	return quietInk(Ink.Get(th), MenubarFill.Get(th), 0.3, 4.5)
}

// titleFace is the face of a window's title.
func titleFace(th *theme.Live) *text.Face {
	if f := TitleBarTitleFont.Get(th); f != nil {
		return f
	}
	return faceIn(Font, th)
}

// paintRule draws a bar's rule, in rule, across the bottom of box: [DividerWidth] wide, inside the bar.
func paintRule(p *paint.Painter, th *theme.Live, box geom.Size, rule color.NRGBA) {
	w := DividerWidth.Get(th)
	if rule.A == 0 || w <= 0 {
		return
	}
	p.RRect(geom.Rc(0, box.H-w, box.W, w), 0, paint.Solid(rule))
}

// fixedOf holds a value worked out from the theme as a fixed token, made anew only when the value changes, for a
// child node that reads a token.
type fixedOf[T comparable] struct {
	v   T
	tok theme.Token[T]
	ok  bool
}

// of returns a token that holds v.
func (c *fixedOf[T]) of(v T) theme.Token[T] {
	if !c.ok || c.v != v {
		c.v, c.tok, c.ok = v, theme.Fixed(v), true
	}
	return c.tok
}

func init() {
	gunim.RegisterTitleBar(func() gunim.TitleBar { return NewTitleBar("") })
}

// TitleBar is the title bar the engine gives a chromeless window: the title, centred on the whole bar, and the
// window's buttons at its end. A title too long for that moves towards the start, clear of the buttons. An application that puts [WindowControls] in its own tree draws its own title bar instead.
//
// NoMinimize, NoMaximize and NoClose leave buttons out, as [WindowControls] has them. With none left, the bar is the
// title alone: a press on it still moves the window, and a double click no longer maximizes it.
type TitleBar struct {
	// Compact makes the bar [TitleBarCompactHeight] tall, with narrower buttons.
	Compact bool
	// Pin adds a button that keeps the window above other windows; see [WindowControls.Pin].
	Pin bool
	// NoMinimize, NoMaximize and NoClose leave out the minimize, maximize and close buttons.
	NoMinimize, NoMaximize, NoClose bool
	// Name, when set, is what the bar shows, whatever the window's title says. The window's title is what the taskbar
	// and the window switcher show, so it can say more, such as the song playing, while the bar names the application.
	Name string
	// TitleAtStart puts the title at the bar's start, as Windows does; see [WindowTitle.AtStart].
	TitleAtStart bool

	title    *WindowTitle
	controls *WindowControls
}

// NewTitleBar returns a title bar showing title.
func NewTitleBar(title string) *TitleBar {
	return &TitleBar{title: NewWindowTitle(title), controls: NewWindowControls()}
}

// SetTitle implements [gunim.TitleBar]. A bar with a Name goes on showing the Name.
func (t *TitleBar) SetTitle(title string) {
	if t.Name == "" {
		t.title.Text = title
	}
}

// Children implements [gunim.Composite].
func (t *TitleBar) Children() []gunim.Node { return []gunim.Node{t.title, t.controls} }

// Layout implements [gunim.Node]: the buttons at the end, and the title in the rest of the row, centred on the whole
// of it.
func (t *TitleBar) Layout(cs gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	if !f.Chromeless() {
		for k := range kids.All {
			k.Layout(gunim.Tight(geom.Size{}))
		}
		return cs.Constrain(geom.Size{})
	}
	t.controls.Compact, t.controls.Pin = t.Compact, t.Pin
	t.controls.NoMinimize, t.controls.NoMaximize, t.controls.NoClose = t.NoMinimize, t.NoMaximize, t.NoClose
	t.title.AtStart = t.TitleAtStart
	if t.Name != "" {
		t.title.Text = t.Name
	}
	h := t.controls.height(f.Theme)
	w := cs.Max.W
	ctl := kids.At(1).Layout(gunim.Constraints{Max: geom.Sz(w, h)})
	kids.At(1).Place(geom.Pt(w-ctl.W, 0))
	t.title.bar = w
	kids.At(0).Layout(gunim.Tight(geom.Sz(max(0, w-ctl.W), h)))
	kids.At(0).Place(geom.Point{})
	return cs.Constrain(geom.Sz(w, h))
}

// Paint implements [gunim.Node]: the bar's fill, then the title and buttons, and the rule under them. Over an
// application that draws under the bar, the application shows through in place of the fill and the rule; see
// [gunim.WindowOptions.UnderTitleBar].
func (t *TitleBar) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	under := f.UnderTitleBar()
	if !under {
		p.RRect(geom.Rect{Max: box.Point()}, 0, paint.Solid(MenubarFill.Get(f.Theme)))
	}
	for k := range kids.All {
		k.Paint(p)
	}
	PaintTitleRule(p, f, box)
}

// PaintTitleRule draws a title bar's rule ([TitleBarRule]) across the bottom of box, as [TitleBar] does, for a title
// bar the application builds from [WindowTitle] and [WindowControls]. Paint it after the bar's parts. Over an
// application that draws under the bar it draws nothing; see [gunim.WindowOptions.UnderTitleBar].
func PaintTitleRule(p *paint.Painter, f gunim.Frame, box geom.Size) {
	if !f.UnderTitleBar() {
		paintRule(p, f.Theme, box, colorOr(TitleBarRule, DividerInk, f.Theme))
	}
}

package widget

import (
	"image/color"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// Link tokens, for a [Link] and a link in a [RichText] or a markdown view.
var (
	// LinkInk is the colour of a link's text, LinkHover its colour under the pointer and LinkPress its colour
	// while pressed. LinkVisited is the colour of a link the program marks visited, and LinkDisabled of a
	// disabled link. Each of the four follows LinkInk unless a theme sets it: hover mixes it
	// 30% toward [Ink], press 20% toward [Background], visited is LinkInk, and disabled is [Placeholder]. So a
	// theme that sets LinkInk alone keeps its links in its own colour.
	LinkInk      = theme.Foreground("link.ink", color.NRGBA{R: 0x7c, G: 0x9c, B: 0xff, A: 0xff})
	LinkHover    = theme.Foreground("link.ink.hover", color.NRGBA{})
	LinkPress    = theme.Foreground("link.ink.press", color.NRGBA{})
	LinkVisited  = theme.Foreground("link.ink.visited", color.NRGBA{})
	LinkDisabled = theme.Foreground("link.ink.disabled", color.NRGBA{})
	// LinkUnderlineWidth is the underline's thickness, and LinkUnderlineGap how far below the baseline its top
	// sits, as CSS's text-underline-offset.
	LinkUnderlineWidth = theme.Length("link.underline.width", 1)
	LinkUnderlineGap   = theme.Length("link.underline.gap", 3)
	// LinkUnderlineAlpha is how much of the link's ink its underline shows under the pointer, from 0 to 1.
	LinkUnderlineAlpha = theme.Number("link.underline.alpha", 0.6)
)

// LinkColor is a link's ink in th: visited's or the rest ink, lit toward [LinkHover] by hover and toward [LinkPress] by
// press, each from 0 to 1.
func LinkColor(th *theme.Live, visited bool, hover, press float32) color.NRGBA {
	base := LinkInk.Get(th)
	ink := base
	if visited {
		ink = setOr(LinkVisited, th, base)
	}
	ink = mixColor(ink, setOr(LinkHover, th, mixColor(base, Ink.Get(th), 0.3)), min(max(hover, 0), 1))
	return mixColor(ink, setOr(LinkPress, th, mixColor(base, Background.Get(th), 0.2)), min(max(press, 0), 1))
}

// linkDisabledInk is a disabled link's ink in th.
func linkDisabledInk(th *theme.Live) color.NRGBA {
	return colorOr(LinkDisabled, Placeholder, th)
}

// LinkUnderline draws a link's underline under text that starts at x and is w wide, with its baseline at y, in ink
// shown by t from 0 to 1.
func LinkUnderline(p *paint.Painter, th *theme.Live, x, y, w float32, ink color.NRGBA, t float32) {
	if t <= 0.01 || w <= 0 {
		return
	}
	ink.A = uint8(float32(ink.A)*min(t, 1) + 0.5)
	p.RRect(geom.Rc(x, y+LinkUnderlineGap.Get(th), w, LinkUnderlineWidth.Get(th)), 0, paint.Solid(ink))
}

// Link is text that does something when clicked: a small action among
// other text, where a button would be too big, such as "show 12 more".
// Under the pointer it lightens to [LinkHover] as its underline fades
// in, and pressed it darkens to [LinkPress] with the underline still
// shown, both on [Quick]. Disabled, its ink glides to [LinkDisabled], as
// a browser greys a link, and it takes no clicks, keys or focus. It takes
// focus, shows a ring as a [Button] does, and Enter or Space activates
// it.
type Link struct {
	Control
	Text string
	// Icon shows beside the text, as tall as the text and in its colour: before it, or after it with IconAfter,
	// as an external link's mark is read after the words.
	Icon      *icon.Icon
	IconAfter bool
	// Visited shows the link in [LinkVisited], for a link the program knows was followed.
	Visited bool
	// Size and Face default to the theme's [TextSize] and [Font].
	Size theme.Token[float32]
	Face theme.Token[*text.Face]
	// OnClick runs on the UI goroutine when the link is clicked, or
	// pressed by Enter or Space. It may act in the window through u; a
	// non-nil result is sent to the application as the link's intent.
	OnClick func(u *gunim.UI) gunim.Intent

	// whole is the text on one line, as a [Label] sets it.
	whole laidText
	// laid is the text cut to its box, ending in an ellipsis, for a link
	// given less room than its text takes.
	laid laidText
	// box is the link's size at its last layout, for telling a release
	// over it from one outside.
	box   geom.Size
	click Clicker
	// letGo stops the timer that lets go of a press by a key.
	letGo func()
}

// NewLink returns a link showing s.
func NewLink(s string) *Link {
	l := &Link{Control: newControl(), Text: s, Size: TextSize}
	return l
}

// line returns the link's text set on one line in f, uncut.
func (l *Link) line(f gunim.Frame) text.Paragraph {
	return l.whole.layout(faceIn(l.Face, f.Theme), l.Text, l.style(f), 0)
}

// textSize is the link's text size in th.
func (l *Link) textSize(th *theme.Live) float32 {
	if l.Size.Key() != "" {
		return l.Size.Get(th)
	}
	return TextSize.Get(th)
}

// style is how the link sets its text in f, on one line.
func (l *Link) style(f gunim.Frame) text.Style {
	st := f.TextStyle(l.textSize(f.Theme))
	st.MaxLines = 1
	return st
}

// Layout implements [gunim.Node].
func (l *Link) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	if l.Disabled {
		l.click.Cancel()
	}
	s := l.line(f).Size
	s.W += l.iconWidth(f.Theme)
	l.box = c.Constrain(s)
	l.follow(f.Theme)
	return l.box
}

// iconWidth is the room the link's icon takes beside its text, with the gap.
func (l *Link) iconWidth(th *theme.Live) float32 {
	if l.Icon == nil {
		return 0
	}
	return l.textSize(th) + IconGap.Get(th)
}

// Paint implements [gunim.Node].
// Given less room than its text takes, it ends the text in an ellipsis
// within its box.
func (l *Link) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	th := f.Theme
	// The link's springs only fade its ink, its underline and its ring, so it stays on whole pixels.
	defer p.Still()()
	// The ring stands FocusPad out from the words, as round a box of their own.
	pad := FocusPad.Get(th)
	l.paintRing(p, geom.Rect{Max: box.Point()}.Inset(geom.Uniform(-pad)), FocusRadius.Get(th), th)
	para := l.line(f)
	dim := min(max(l.dim.Value(), 0), 1)
	ink := mixColor(LinkColor(th, l.Visited, l.hover.Value(), l.squash.Value()), linkDisabledInk(th), dim)
	gap := l.iconWidth(th)
	x := gap
	if l.IconAfter {
		x = 0
	}
	h := para.Size.H
	if para.Size.W > box.W-gap+0.5 {
		para = l.laid.layout(faceIn(l.Face, th), l.Text, l.style(f), max(box.W-gap, 0))
	}
	para.Paint(p, geom.Pt(x, 0), ink)
	wide := para.Size.W
	if l.Icon != nil {
		s, at := l.textSize(th), float32(0)
		if l.IconAfter {
			at = wide + IconGap.Get(th)
		}
		drawIcon(p, th, l.Icon, geom.Rc(at, (h-s)/2, s, s), ink, 1)
	}
	if len(para.Lines) > 0 {
		ln := para.Lines[0]
		LinkUnderline(p, th, x, ln.At.Y+ln.Run.Ascent, wide, ink,
			LinkUnderlineAlpha.Get(th)*max(l.hover.Value(), l.squash.Value())*(1-dim))
	}
}

// Cursor implements [gunim.CursorShaper].
func (l *Link) Cursor(geom.Point) input.Cursor {
	if l.Disabled {
		return input.CursorArrow
	}
	return input.CursorHand
}

// Handle implements [gunim.Handler].
func (l *Link) Handle(e input.Event, u *gunim.UI) bool {
	l.showTip(e, u, l)
	if l.Disabled {
		return l.handleDisabled(e, u, nil)
	}
	switch e := e.(type) {
	case input.PointerEnter:
		l.hover.Animate(1, Quick.Get(u.Theme()))
		// Coming back while still held presses it again.
		if l.held {
			l.squash.Animate(1, Quick.Get(u.Theme()))
		}
	case input.PointerLeave:
		l.hover.Animate(0, Settle.Get(u.Theme()))
		l.squash.Animate(0, Settle.Get(u.Theme()))
	case input.PointerDown:
		if e.Button != input.ButtonPrimary {
			return false
		}
		l.click.Press(e, 0)
		l.held = true
		l.squashIn(u.Theme())
		return true
	case input.PointerUp:
		l.held = false
		l.squash.Animate(0, Settle.Get(u.Theme()))
		if l.click.Release(e, over(e.Pos, l.box)) {
			l.fire(u)
		}
		return true
	case input.KeyPress:
		if e.Key != input.KeyEnter && e.Key != input.KeyKPEnter && e.Key != input.KeySpace {
			return false
		}
		if e.Repeat {
			// Held down, the key follows the link once.
			return true
		}
		// A key presses the link as the pointer does, for as long as a quick tap shows, and lets it go.
		l.squash.Animate(1, Quick.Get(u.Theme()))
		if l.letGo != nil {
			l.letGo()
		}
		l.letGo = u.After(flash, func(u *gunim.UI) {
			l.letGo = nil
			if !l.held {
				l.squash.Animate(0, Settle.Get(u.Theme()))
			}
		})
		l.fire(u)
		return true
	}
	return l.ringFollows(e, u.Theme())
}

func (l *Link) fire(u *gunim.UI) {
	act0(u, l, gunim.CuePress, l.OnClick)
}

// Access implements [gunim.Accessible].
func (l *Link) Access() access.Info {
	return l.accessHeld(access.Info{Role: access.RoleLink, Name: l.accessName(l.Text), State: l.accessState(),
		Actions: []string{access.ActionPress}})
}

// AccessAct implements [gunim.AccessActor].
func (l *Link) AccessAct(r access.Request, u *gunim.UI) bool {
	if r.Action != access.ActionPress || l.Disabled {
		return false
	}
	l.fire(u)
	return true
}

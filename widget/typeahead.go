package widget

import (
	"image/color"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// TypeAheadPause is how long a pause in typing at a list starts the search again, as in Windows' lists.
const TypeAheadPause = time.Second

// The tokens of the chip that shows what was typed at a list, [TypeAhead.Chip]: a search icon and TypeAheadLabel in
// TypeAheadHint, then the text typed in TypeAheadInk and TypeAheadFont, on a small card in the menu's fill and edge.
var (
	// TypeAheadFill and TypeAheadEdge are the chip's fill and its edge, [MenuFill] and [MenuBorder] where a theme
	// leaves them unset.
	TypeAheadFill = theme.Color("typeahead.fill", color.NRGBA{R: 0x24, G: 0x28, B: 0x33, A: 0xff})
	TypeAheadEdge = theme.Color("typeahead.edge", color.NRGBA{R: 0x3a, G: 0x40, B: 0x50, A: 0xff})
	// TypeAheadHint is the icon and the label, [MenuHint] where a theme leaves it unset.
	TypeAheadHint = theme.Foreground("typeahead.hint", color.NRGBA{R: 0x8a, G: 0x93, B: 0xa6, A: 0xff})
	// TypeAheadInk is the text typed, [Ink] where a theme leaves it unset.
	TypeAheadInk = theme.Foreground("typeahead.ink", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0xff})
	// TypeAheadFont is the text typed's face; unset, [BoldFont], or the theme's [Font] where it sets only that.
	TypeAheadFont = theme.Choice[*text.Face]("typeahead.font", nil)
	// TypeAheadLabel comes before the text typed, as "Find pa"; empty shows the icon and the text alone.
	TypeAheadLabel = theme.Choice("typeahead.label", "Find")
	// TypeAheadSize is the chip's text size, and the icon's a little larger.
	TypeAheadSize = theme.FontSize("typeahead.size", 12)
	// TypeAheadHeight is the chip's height, TypeAheadPadding the room at its ends, TypeAheadGap the room after the
	// icon, and TypeAheadRadius rounds it.
	TypeAheadHeight  = theme.TextRow("typeahead.height", 26)
	TypeAheadPadding = theme.Length("typeahead.padding", 10)
	TypeAheadGap     = theme.Length("typeahead.gap", 6)
	TypeAheadRadius  = theme.Length("typeahead.radius", 7)
	// TypeAheadInset is how far the chip stands in from the list's bottom right corner.
	TypeAheadInset = theme.Length("typeahead.inset", 10)
)

// TypeAhead gathers the text typed at a list into what to find, as a file manager does: text typed close together
// adds up, and a pause of TypeAheadPause starts again. Its [TypeAhead.Chip] shows the text while it gathers.
type TypeAhead struct {
	text string
	last time.Time
	// eat says a Space press was taken for something else, so the space it types is not searched for.
	eat bool
	// chip shows the text, made by Chip.
	chip *typeChip
}

// Chip returns the node that shows what was typed, the same node each call: a small card, "Find pa", that fades in
// as text is typed and out once a pause of TypeAheadPause ends the search, or [TypeAhead.Reset] does. A screen
// reader hears it as a status. [DataGrid] and [TileGrid] place it at their bottom right themselves; a list of an
// app's own lays it out loose and places it there, TypeAheadInset in from the corner, over its rows, and lets it
// step as any node does.
func (a *TypeAhead) Chip() gunim.Node {
	if a.chip == nil {
		a.chip = &typeChip{a: a, in: anim.NewFloat(0)}
	}
	return a.chip
}

// tookSpace says the list took the Space just pressed for something else, such as selecting: the space it types
// is not part of a search. The next key pressed forgets it, for a platform that types none.
func (a *TypeAhead) tookSpace() { a.eat = true }

// Type adds s, typed at t, and returns the text to find.
func (a *TypeAhead) Type(s string, t time.Time) string {
	if !a.Typing(t) {
		a.text = ""
	}
	a.text += s
	a.last = t
	return a.text
}

// Typing reports whether a search is under way at t, so a Space typed then is part of it.
func (a *TypeAhead) Typing(t time.Time) bool { return a.text != "" && t.Sub(a.last) < TypeAheadPause }

// Reset forgets the text typed.
func (a *TypeAhead) Reset() { a.text = "" }

// keeps reports whether a list that finds what is typed, as on says, keeps press e from the window's keys: a Space
// while the search is under way, which goes into it.
func (a *TypeAhead) keeps(e input.KeyPress, u *gunim.UI, on func(text string, u *gunim.UI) gunim.Intent) bool {
	return on != nil && e.Key == input.KeySpace && e.Mods == 0 && a.Typing(u.Now())
}

// take works e for a list at from that sends on(text) with the text to find, and reports whether it took e: text
// typed, and a Space while the search is under way, which the text that follows carries. A press of the pointer
// starts the search again.
func (a *TypeAhead) take(e input.Event, u *gunim.UI, from gunim.Node, on func(text string, u *gunim.UI) gunim.Intent) bool {
	if on == nil {
		return false
	}
	switch e := e.(type) {
	case input.TextInput:
		if a.eat {
			a.eat = false
			if e.Text == " " {
				return true
			}
		}
		if v := on(a.Type(e.Text, u.Now()), u); v != nil {
			u.Send(from, v)
		}
		// The chip shows the text from this frame.
		u.Invalidate()
		return true
	case input.KeyPress:
		a.eat = false
		return e.Key == input.KeySpace && e.Mods == 0 && a.Typing(u.Now())
	case input.PointerDown:
		a.Reset()
	}
	return false
}

// FindTyped returns the item typed finds among n items named by name, or -1: the first whose name starts with typed,
// ignoring case, from the item at from on and round to the start. One letter typed over and over steps from item to
// item that starts with it, beginning after from.
func FindTyped(typed string, n, from int, name func(i int) string) int {
	if typed == "" || n == 0 {
		return -1
	}
	want := strings.ToLower(typed)
	start := from
	if r, _ := utf8.DecodeRuneInString(want); strings.Count(want, string(r)) == utf8.RuneCountInString(want) {
		want = string(r)
		start = from + 1
	}
	start = max(start, 0)
	for k := range n {
		i := (start + k) % n
		if strings.HasPrefix(strings.ToLower(name(i)), want) {
			return i
		}
	}
	return -1
}

// typeChip shows the text typed at a list: it fades in while a search is under way, and out after it.
type typeChip struct {
	a *TypeAhead
	// u is the window's, kept from Layout for Step and WakeIn to read the time by.
	u  *gunim.UI
	in *anim.Float
	// shown is the text drawn, kept while the chip fades out, and label and typed are their shapes.
	shown         string
	label, typed  shapedText
	labelW, textW float32
}

// on reports whether a search is under way.
func (c *typeChip) on() bool { return c.u != nil && c.a.Typing(c.u.Now()) }

// aim fades the chip in while a search is under way, with the text it gathers, and out after.
func (c *typeChip) aim(th *theme.Live) {
	to := float32(0)
	if c.on() {
		to, c.shown = 1, c.a.text
	}
	if c.in.Target() == to || th == nil {
		return
	}
	if to == 1 {
		c.in.Animate(1, Quick.Get(th))
	} else {
		c.in.Animate(0, Settle.Get(th))
	}
}

// Step implements [gunim.Animator].
func (c *typeChip) Step(dt time.Duration) bool {
	if c.u != nil {
		c.aim(c.u.Theme())
	}
	return c.in.Step(dt)
}

// WakeIn implements [gunim.Waker]: the frame the search ends in, which fades the chip.
func (c *typeChip) WakeIn() time.Duration {
	if c.in.Target() <= 0 || c.u == nil {
		return 0
	}
	return max(c.a.last.Add(TypeAheadPause).Sub(c.u.Now()), time.Millisecond)
}

// Layout implements [gunim.Node]: as wide as its icon, label and text, up to the room it is given.
func (c *typeChip) Layout(cs gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	th := f.Theme
	c.u = f.UI()
	c.aim(th)
	size := TypeAheadSize.Get(th)
	c.labelW = 0
	if l := TypeAheadLabel.Get(th); l != "" {
		c.labelW = c.label.shape(faceIn(Font, th), l+" ", size).Advance
	}
	c.textW = c.typed.shape(markFace(TypeAheadFont, th), c.shown, size).Advance
	pad := TypeAheadPadding.Get(th)
	w := 2*pad + chipIcon(size) + TypeAheadGap.Get(th) + c.labelW + c.textW
	return cs.Constrain(geom.Sz(min(w, cs.Max.W), TypeAheadHeight.Get(th)))
}

// chipIcon is the search icon's size beside text of size.
func chipIcon(size float32) float32 { return size * 7 / 6 }

// Paint implements [gunim.Node].
func (c *typeChip) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	v := min(max(c.in.Value(), 0), 1)
	if v < 0.005 || box.W <= 0 {
		return
	}
	th := f.Theme
	card := geom.Rect{Max: box.Point()}
	if v < 0.995 {
		defer p.Layer(paint.LayerOpts{Bounds: card.Inset(geom.Uniform(-16)), Opacity: v})()
		defer p.Push(paint.Translate(geom.Pt(0, 4*(1-v))))()
	} else {
		// At rest, though it waits for the pause and so counts as moving: on whole pixels.
		defer p.Still()()
	}
	radius := min(TypeAheadRadius.Get(th), box.H/2)
	fill := colorOr(TypeAheadFill, MenuFill, th)
	p.ShadowRRect(card, radius, paint.Solid(fill), paint.Shadow{Offset: geom.Pt(0, 4), Blur: 12, Color: MenuShadow.Get(th)})
	p.RRectStroke(card, radius, paint.Fill{}, paint.Stroke{Width: 1, Color: colorOr(TypeAheadEdge, MenuBorder, th)})
	size := TypeAheadSize.Get(th)
	hint, ink := colorOr(TypeAheadHint, MenuHint, th), colorOr(TypeAheadInk, Ink, th)
	pad := TypeAheadPadding.Get(th)
	x := pad
	is := chipIcon(size)
	drawIcon(p, th, icon.Search, geom.Rc(x, (box.H-is)/2, is, is), hint, 1)
	x += is + TypeAheadGap.Get(th)
	room := box.W - pad - x
	if c.labelW > 0 {
		run := c.label.run
		run.PaintFaded(p, geom.Pt(x, (box.H-run.Height())/2), hint, min(run.Advance, room), TextFade.Get(th))
		x += run.Advance
		room -= run.Advance
	}
	if room > 0 {
		run := c.typed.run
		run.PaintFaded(p, geom.Pt(x, (box.H-run.Height())/2), ink, min(run.Advance, room), TextFade.Get(th))
	}
}

// Access implements [gunim.Accessible]: a status that says what is being found while it shows, as "Find pa".
func (c *typeChip) Access() access.Info {
	if c.in.Target() <= 0 || c.shown == "" {
		return access.Info{Role: access.RoleNone}
	}
	name := c.shown
	if c.labelW > 0 {
		name = c.label.s + c.shown
	}
	return access.Info{Role: access.RoleStatus, Name: name}
}

// placeChip lays chip out and places it at the bottom right of a list box big, TypeAheadInset in from the corner and
// right more from its right edge, as for a scroll bar.
func placeChip(chip gunim.Child, box geom.Size, right float32, th *theme.Live) {
	in := TypeAheadInset.Get(th)
	s := chip.Layout(gunim.Loose(geom.Sz(max(0, box.W-right-2*in), max(0, box.H-2*in))))
	chip.Place(geom.Pt(box.W-right-in-s.W, box.H-in-s.H))
}

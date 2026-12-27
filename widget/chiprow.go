package widget

import (
	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// ChipRow tokens.
var (
	// ChipRowGap is the room between a chip row's chips, and ChipRowPadding the room before the first and after the
	// last, which slides with them, so the first lines up with the page's words.
	ChipRowGap     = theme.Length("chiprow.gap", 8)
	ChipRowPadding = theme.Length("chiprow.padding", 16)
)

// ChipRow sets chips, or any nodes, in one row, as a phone's row of places under a search bar. Each is as wide as it
// asks, up to the row's width inside its padding: that holds for every child, a chip or any other node, so one that
// would be wider is laid out at that width, as a long chip ends its words in an ellipsis. Where they are wider than the row, it slides sideways: with a finger's drag that is mostly sideways, which leaves a drag up or down to
// the page round it, with the wheel either way, and to bring the chip with the keyboard into view. The row fades
// where more chips lie past an edge.
//
// It arrives with the chips it was built with, and more come and go with [gunim.UI.Insert] and [gunim.UI.Remove].
// Tab reaches each chip in turn. A screen reader hears a group named Label.
type ChipRow struct {
	anim.Group
	// Label names the row for a screen reader, such as "Places".
	Label string

	kids []gunim.Node
	// shift is how far the chips have slid left, and most how far they can, at the last layout; size is the row's.
	shift *anim.Float
	most  float32
	size  geom.Size
}

// NewChipRow returns a row of kids.
func NewChipRow(kids ...gunim.Node) *ChipRow {
	r := &ChipRow{kids: kids, shift: anim.NewFloat(0)}
	r.Add(r.shift)
	return r
}

// Children implements [gunim.Composite].
func (r *ChipRow) Children() []gunim.Node { return r.kids }

// Layout implements [gunim.Node]: as wide as it is given, and as tall as its tallest chip, each chip as wide as it
// asks and in the middle of the row's height.
func (r *ChipRow) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	th := f.Theme
	gap, pad := ChipRowGap.Get(th), ChipRowPadding.Get(th)
	free := gunim.Loose(geom.Sz(1e6, max(c.Max.H, 0)))
	if !bounded(c.Max.H) {
		free.Max.H = 0
	}
	// No child, a chip or any other node, is given more than the row's width inside its padding: a longer chip ends
	// its words in an ellipsis, as large text makes one.
	if bounded(c.Max.W) {
		free.Max.W = max(c.Max.W-2*pad, 0)
	}
	h, total, n := float32(0), 2*pad, 0
	for k := range kids.All {
		if k.Presence() == gunim.Exiting {
			continue
		}
		s := k.Layout(free)
		h = max(h, s.H)
		if n > 0 {
			total += gap
		}
		total += s.W
		n++
	}
	w := c.Max.W
	if !bounded(w) {
		w = total
	}
	r.size = c.Constrain(geom.Sz(w, h))
	r.most = max(total-r.size.W, 0)
	if r.shift.Target() > r.most {
		r.shift.Jump(min(r.shift.Value(), r.most))
	}
	x := pad - onPixels(min(max(r.shift.Value(), 0), r.most), f.Scale)
	for k := range kids.All {
		s := k.Layout(free)
		k.Place(geom.Pt(x, (r.size.H-s.H)/2))
		if k.Presence() != gunim.Exiting {
			x += s.W + gap
		}
	}
	return r.size
}

// Paint implements [gunim.Node]: the chips, cut at the row's ends and fading where more lie past one.
func (r *ChipRow) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	at, fade := min(max(r.shift.Value(), 0), r.most), ScrollFade.Get(f.Theme)
	if r.most > 0 {
		defer p.Layer(paint.LayerOpts{Bounds: geom.Rect{Max: box.Point()}, Opacity: 1, Clip: true,
			Fade: geom.Insets{Left: fadeFor(at, fade), Right: fadeFor(r.most-at, fade)}})()
	}
	for k := range kids.All {
		k.Paint(p)
	}
}

// Reveal implements [gunim.Revealer]: the chips slide to bring rect, a chip given the keyboard, into view, with the
// row's padding round it.
func (r *ChipRow) Reveal(rect geom.Rect, u *gunim.UI) {
	pad := ChipRowPadding.Get(u.Theme())
	to := r.shift.Target()
	switch {
	case rect.Min.X < pad:
		to -= pad - rect.Min.X
	case rect.Max.X > r.size.W-pad:
		to += rect.Max.X - (r.size.W - pad)
	default:
		return
	}
	r.slide(to, u)
}

// slide sends the chips to to, kept between their ends.
func (r *ChipRow) slide(to float32, u *gunim.UI) bool {
	to = min(max(to, 0), r.most)
	if to == r.shift.Target() {
		return false
	}
	r.shift.Animate(to, Quick.Get(u.Theme()))
	u.Invalidate()
	return true
}

// ScrollsAlong implements [gunim.WheelScroller]: true for the wheel turned either way while the chips are wider than
// the row.
func (r *ChipRow) ScrollsAlong(delta geom.Point) bool { return delta != geom.Point{} && r.most > 0 }

// Handle implements [gunim.Handler]: a wheel turned either way slides the chips, and a finger's drag that is mostly
// sideways; one mostly up or down passes on to the page round the row.
func (r *ChipRow) Handle(e input.Event, u *gunim.UI) bool {
	s, ok := e.(input.Scroll)
	if !ok || r.most <= 0 {
		return false
	}
	d := s.Delta.X
	switch {
	case s.Touch && abs32(s.Delta.X) <= abs32(s.Delta.Y):
		return false
	case d == 0:
		d = s.Delta.Y
	}
	// The chips follow the finger, as a page does: a move left slides them left.
	return r.slide(r.shift.Target()-d, u)
}

// Access implements [gunim.Accessible]: a group of the chips, named Label.
func (r *ChipRow) Access() access.Info { return access.Info{Role: access.RoleGroup, Name: r.Label} }

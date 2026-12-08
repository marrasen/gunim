package widget

import (
	"image/color"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// CodeChip draws the chip behind inline code whose letters and padding fill r: [CodeFill], rounded by
// [InlineCodeRadius], with a [InlineCodeEdge] line inside it, reaching [InlineCodePadding]'s Top above r and its Bottom below. It is
// one rounded rectangle, however long the code. [RichText] and the markdown view draw one for each line a piece of
// code sits on.
func CodeChip(p *paint.Painter, th *theme.Live, r geom.Rect) {
	pad := InlineCodePadding.Get(th)
	r.Min.Y -= pad.Top
	r.Max.Y += pad.Bottom
	edged(p, r, min(InlineCodeRadius.Get(th), r.Size().H/2), CodeFill.Get(th), InlineCodeEdge.Get(th), InlineCodeEdgeWidth.Get(th))
}

// SelectionShape draws a selection over the lines it covers, one box for each line, as a browser draws a span's
// background over lines: rounded by [SelectionRadius] at the selection's start and end, and square where it runs
// on to the next line or comes from the one before. Give it each line's box in order with Line, then call Done.
type SelectionShape struct {
	p      *paint.Painter
	fill   paint.Fill
	radius float32
	held   geom.Rect
	// n counts the boxes given so far.
	n int
}

// NewSelectionShape returns a shape that draws a selection with p in c.
func NewSelectionShape(p *paint.Painter, th *theme.Live, c color.NRGBA) SelectionShape {
	return SelectionShape{p: p, fill: paint.Solid(c), radius: SelectionRadius.Get(th)}
}

// Line adds the box the selection covers on its next line. The box before it is drawn now that it is known to run
// on.
func (s *SelectionShape) Line(r geom.Rect) {
	if s.n > 0 {
		s.draw(s.held, s.n == 1, false)
	}
	s.held = r
	s.n++
}

// Done draws the last line's box.
func (s *SelectionShape) Done() {
	if s.n > 0 {
		s.draw(s.held, s.n == 1, true)
	}
	s.n = 0
}

// draw draws r, rounded on its left where first and on its right where last. A box rounded on one side alone is
// drawn reaching past its square side, clipped there.
func (s *SelectionShape) draw(r geom.Rect, first, last bool) {
	size := r.Size()
	radius := min(s.radius, size.H/2, size.W/2)
	switch {
	case radius <= 0 || !first && !last:
		s.p.RRect(r, 0, s.fill)
	case first && last:
		s.p.RRect(r, radius, s.fill)
	default:
		defer s.p.Layer(paint.LayerOpts{Bounds: r, Opacity: 1, Clip: true})()
		wide := r
		if first {
			wide.Max.X += radius
		} else {
			wide.Min.X -= radius
		}
		s.p.RRect(wide, radius, s.fill)
	}
}

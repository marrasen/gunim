package widget

import (
	"image/color"
	"math"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// The histogram's tokens.
var (
	HistogramFill   = theme.Color("histogram.fill", color.NRGBA{R: 0x12, G: 0x14, B: 0x19, A: 0xff})
	HistogramHeight = theme.Length("histogram.height", 64)
	// HistogramRadius rounds the histogram's corners.
	HistogramRadius = theme.Length("histogram.radius", 6)
	// HistogramEdge is a ring inside the histogram's edge, HistogramEdgeWidth wide, under the channels. It is clear
	// unless a theme sets it.
	HistogramEdge      = theme.Color("histogram.edge", color.NRGBA{})
	HistogramEdgeWidth = theme.Length("histogram.edge.width", 1)
	// HistogramInset is the room round the channels: Top is the room over the tallest count, and Bottom lifts a
	// count of zero off the floor.
	HistogramInset = theme.Insets("histogram.inset", geom.Insets{Top: 8})
	// HistogramMotion carries the channels to new counts, and the Empty node in and out.
	HistogramMotion = theme.Spring("motion.histogram", anim.Spring{Response: 0.22, Damping: 1})
	// HistogramRed, HistogramGreen and HistogramBlue are the channels' colours. Each covers the well under it as
	// far as its alpha, as a colour laid over it does, and adds its colour, times its alpha, as light does: where two
	// overlap they brighten toward the colour they make together, and each shows as itself over the well where it
	// shows alone. So they mix as a canvas's "lighter" mixes them in a layer of their own, laid over the well.
	HistogramRed   = theme.Color("histogram.red", color.NRGBA{R: 0xef, G: 0x5b, B: 0x52, A: 0x8c})
	HistogramGreen = theme.Color("histogram.green", color.NRGBA{R: 0x3f, G: 0xbf, B: 0x7f, A: 0x8c})
	HistogramBlue  = theme.Color("histogram.blue", color.NRGBA{R: 0x5b, G: 0x8c, B: 0xff, A: 0x99})
	// HistogramFoot is how much of a channel's colour shows at the floor, from 0 to 1: below 1 the channels fade
	// toward their foot.
	HistogramFoot = theme.Number("histogram.foot", 1)
	// HistogramLine is the width of a line along each channel's top, in the channel's colour at full strength. Zero
	// draws none.
	HistogramLine = theme.Length("histogram.line.width", 0)
)

// histogramStep is how far apart the channels' points are, in logical pixels.
const histogramStep = 3

// pooled is the height of a point that stands for the counts from bin lo to bin hi, each a place along the bins
// that need not be whole: the tallest the line through the counts' tops reaches there. Each point's window is the
// same width, and its ends move smoothly with the point, so on a slope the points rise and fall as the counts do,
// with no step where a window takes in one bin more than its neighbour. A peak narrower than the window keeps its
// height.
func pooled(bins *[256]float32, lo, hi float32) float32 {
	lo, hi = min(max(lo, 0), 255), min(max(hi, 0), 255)
	at := func(x float32) float32 {
		i := min(int(x), 254)
		t := x - float32(i)
		return bins[i] + (bins[i+1]-bins[i])*t
	}
	v := max(at(lo), at(hi))
	for i := int(math.Ceil(float64(lo))); float32(i) < hi; i++ {
		v = max(v, bins[i])
	}
	return v
}

// Histogram shows how a picture's red, green and blue spread from dark
// to light, as three overlapping areas that add up as light where they
// overlap, as a photo editor shows it. The counts are scaled by their
// square root against the tallest count away from the very ends, so a
// clipped highlight or shadow does not flatten the rest.
//
// New counts morph in from the last, and the first rise from the floor.
// Until it has counts, or after Clear, it shows its Empty node, which
// fades out as counts arrive and back in as they go.
type Histogram struct {
	anim.Group
	// Empty is shown, centred, while the histogram has no counts, such as an icon and "No photo". Nil shows the
	// bare box.
	Empty gunim.Node

	from, to [3][256]float32
	t        *anim.Float
	// blank runs from 0, with counts, to 1, empty.
	blank   *anim.Float
	cleared bool
	laid    bool
	// area and line are the points of the channel being drawn, and tops the heights of each channel's points, kept
	// from frame to frame.
	area []paint.AreaPoint
	line []paint.RibbonPoint
	tops [3][]float32
}

// NewHistogram returns an empty histogram.
func NewHistogram() *Histogram {
	h := &Histogram{t: anim.NewFloat(1), blank: anim.NewFloat(1), cleared: true}
	h.Add(h.t, h.blank)
	return h
}

// Children implements [gunim.Composite].
func (h *Histogram) Children() []gunim.Node {
	if h.Empty == nil {
		return nil
	}
	return []gunim.Node{h.Empty}
}

// SetCounts shows counts of red, green and blue, 256 of each, from dark
// to light; the channels glide to them. Call it from a view's update or
// patch function.
func (h *Histogram) SetCounts(counts [3][256]uint32, u *gunim.UI) {
	var top uint32
	for c := range counts {
		for i := 1; i < 255; i++ {
			top = max(top, counts[c][i])
		}
	}
	var next [3][256]float32
	if top > 0 {
		for c := range counts {
			for i, n := range &counts[c] {
				next[c][i] = min(1, float32(math.Sqrt(float64(n)/float64(top))))
			}
		}
	}
	h.glide(next, false, u)
}

// Clear takes the counts away: the channels sink to the floor, and the
// Empty node fades back in.
func (h *Histogram) Clear(u *gunim.UI) { h.glide([3][256]float32{}, true, u) }

// IsEmpty reports whether the histogram has no counts.
func (h *Histogram) IsEmpty() bool { return h.cleared }

// glide moves the channels to next, and the Empty node in or out for empty.
func (h *Histogram) glide(next [3][256]float32, empty bool, u *gunim.UI) {
	h.from = h.shown()
	h.to = next
	h.cleared = empty
	th := u.Theme()
	h.t.Jump(0)
	h.t.Animate(1, HistogramMotion.Get(th))
	if h.laid {
		h.blank.Animate(anim.OnOff(empty), HistogramMotion.Get(th))
	} else {
		h.blank.Jump(anim.OnOff(empty))
	}
	u.Invalidate()
}

// shown returns the channels' heights now, 0 to 1.
func (h *Histogram) shown() [3][256]float32 {
	t := h.t.Value()
	var out [3][256]float32
	for c := range out {
		for i := range out[c] {
			out[c][i] = h.from[c][i] + (h.to[c][i]-h.from[c][i])*t
		}
	}
	return out
}

// Layout implements [gunim.Node]: as wide as it is given, and the
// theme's [HistogramHeight] tall, with the Empty node centred in it.
func (h *Histogram) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	h.laid = true
	w := c.Max.W
	if w <= 0 {
		w = FieldWidth.Get(f.Theme)
	}
	box := c.Constrain(geom.Sz(w, HistogramHeight.Get(f.Theme)))
	if kids.Len() > 0 {
		k := kids.At(0)
		s := k.Layout(gunim.Loose(box))
		k.Place(geom.Pt((box.W-s.W)/2, (box.H-s.H)/2))
	}
	return box
}

// Paint implements [gunim.Node]: the box, each channel as one area
// that covers the well as far as its alpha, then each again as one area
// added over it, and the Empty node while there are no counts.
func (h *Histogram) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	th := f.Theme
	r := geom.Rect{Max: box.Point()}
	radius := min(HistogramRadius.Get(th), box.W/2, box.H/2)
	edged(p, r, radius, HistogramFill.Get(th), HistogramEdge.Get(th), HistogramEdgeWidth.Get(th))
	if blank := min(max(h.blank.Value(), 0), 1); kids.Len() > 0 && blank > 0.001 {
		if blank < 0.999 {
			end := p.Layer(paint.LayerOpts{Bounds: r, Opacity: blank})
			kids.At(0).Paint(p)
			end()
		} else {
			kids.At(0).Paint(p)
		}
	}
	bars := h.shown()
	var tallest [3]float32
	some := false
	for c := range bars {
		for _, v := range &bars[c] {
			tallest[c] = max(tallest[c], v)
		}
		some = some || tallest[c] > 0.001
	}
	if !some {
		return
	}
	defer p.Layer(paint.LayerOpts{Bounds: r, Opacity: 1, Clip: true, Radius: radius})()
	in := HistogramInset.Get(th)
	left, right := in.Left, box.W-in.Right
	floor, room := box.H-in.Bottom, max(box.H-in.Bottom-in.Top, 0)
	foot, lineW := min(max(HistogramFoot.Get(th), 0), 1), HistogramLine.Get(th)
	// About a point each 3 px, each standing for a window of bins as wide as the room between two points.
	n := max(2, int(math.Ceil(float64((right-left)/histogramStep)))+1)
	half := 255 / float32(n-1) / 2
	inks := [3]color.NRGBA{HistogramRed.Get(th), HistogramGreen.Get(th), HistogramBlue.Get(th)}
	shows := func(c int) bool { return tallest[c] > 0.001 && inks[c].A > 0 }
	x := func(k int) float32 { return left + (right-left)*float32(k)/float32(n-1) }
	for c := range inks {
		h.tops[c] = h.tops[c][:0]
		if !shows(c) {
			continue
		}
		for k := range n {
			mid := float32(k) * 255 / float32(n-1)
			h.tops[c] = append(h.tops[c], floor-pooled(&bars[c], mid-half, mid+half)*room)
		}
	}
	// area fills channel c between its line and the floor, top in ink fading to base at the floor.
	area := func(c int, top, base color.NRGBA) {
		h.area = h.area[:0]
		for k, y := range h.tops[c] {
			h.area = append(h.area, paint.AreaPoint{At: geom.Pt(x(k), y), Base: geom.Pt(x(k), box.H), Color: top,
				BaseColor: base})
		}
		p.Area(h.area)
	}
	// First each channel covers the well as far as its alpha, so the well shows through it as through a colour laid
	// over it; then each adds its light.
	for c, ink := range inks {
		if shows(c) {
			cover := color.NRGBA{A: ink.A}
			area(c, cover, paint.Faded(cover, foot))
		}
	}
	defer p.Blend(paint.BlendAdd)()
	for c, ink := range inks {
		if !shows(c) {
			continue
		}
		area(c, ink, paint.Faded(ink, foot))
		if lineW > 0 {
			strong := ink
			strong.A = 0xff
			h.line = h.line[:0]
			for k, y := range h.tops[c] {
				h.line = append(h.line, paint.RibbonPoint{At: geom.Pt(x(k), y), Width: lineW, Color: strong})
			}
			p.Ribbon(h.line)
		}
	}
}

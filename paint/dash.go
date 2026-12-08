package paint

import (
	"math"
	"slices"

	"github.com/marrasen/gunim/geom"
)

// dashed records the dashed outline s of the rounded rectangle r, its
// corners radius round, as one ribbon along r's edge in blend: each
// dash a stretch of s's colour that fades in and out over a short ramp
// at its ends, and each gap a stretch of no colour, which a renderer
// skips. The outline starts and ends in the middle of a gap halfway
// along r's top, so the seam never shows.
func (p *Painter) dashed(r geom.Rect, radius float32, s Stroke, blend Blend) {
	w, h := r.Max.X-r.Min.X, r.Max.Y-r.Min.Y
	if w <= 0 || h <= 0 || s.Width <= 0 || s.Color.A == 0 {
		return
	}
	rad := min(max(radius, 0), w/2, h/2)
	arc := float32(math.Pi) / 2 * rad
	// The outline's stretches, clockwise from the middle of the top:
	// straight, a corner, straight, and so on round to where it began.
	lens := [9]float32{w/2 - rad, arc, h - 2*rad, arc, w - 2*rad, arc, h - 2*rad, arc, w/2 - rad}
	var total float32
	for _, l := range lens {
		total += l
	}
	dash, gap := s.Dash, s.Gap
	if gap <= 0 {
		gap = dash
	}
	// A dash and its gap are minDashPeriod device pixels or more, both
	// grown alike, so a tiny dash costs no more than a fine one; and no
	// longer than the outline, so a huge one is one dash.
	if least := minDashPeriod / p.deviceScale(); dash+gap < least {
		k := least / (dash + gap)
		dash, gap = dash*k, gap*k
	}
	dash, gap = min(dash, total), min(gap, total)
	// A whole number of dashes fits round it, stretched alike.
	n := max(1, float32(math.Round(float64(total/(dash+gap)))))
	k := total / (n * (dash + gap))
	dash, period := dash*k, (dash+gap)*k
	gap = period - dash
	// ramp is half the length a dash's end fades over: about a pixel in
	// all, and short enough to leave each dash and gap its middle.
	ramp := min(0.5, dash/4, gap/4)
	at := p.dashAt[:0]
	// The ramps' ends, where the colour bends.
	for i := range int(n) {
		a := gap/2 + float32(i)*period
		at = append(at, a-ramp, a+ramp, a+dash-ramp, a+dash+ramp)
	}
	// The stretches' ends, and points along each corner about 3 px apart.
	var from float32
	for i, l := range lens {
		at = append(at, from)
		if i%2 == 1 && l > 0 {
			steps := max(2, int(math.Ceil(float64(l/3))))
			for j := 1; j < steps; j++ {
				at = append(at, from+l*float32(j)/float32(steps))
			}
		}
		from += l
	}
	at = append(at, total)
	slices.Sort(at)
	pts := p.dashPts[:0]
	last := float32(-1)
	for _, d := range at {
		if d-last < 1e-4 {
			continue
		}
		last = d
		pts = append(pts, RibbonPoint{
			At:    dashPoint(r, rad, lens, d),
			Width: s.Width,
			Color: Faded(s.Color, dashAlpha(d-gap/2, dash, period, ramp)),
		})
	}
	p.dashAt, p.dashPts = at, pts
	if len(pts) < 2 {
		return
	}
	op := p.ribbons.take()
	*op = RibbonOp{Points: p.copyPoints(pts), Transform: p.at(), Blend: blend}
	p.record(op, ribbonBounds(pts, op.Transform))
}

// minDashPeriod is the shortest a dash and its gap together are drawn,
// in device pixels.
const minDashPeriod = 2

// deviceScale is how many device pixels a unit of the op space in force
// spans: the transform's mean scale times the scale the painter snaps
// to, or the transform's alone where the painter has none.
func (p *Painter) deviceScale() float32 {
	t := p.at()
	sc := float32(math.Sqrt(math.Abs(float64(t.A*t.E - t.B*t.D))))
	if p.snap.Scale > 0 {
		sc *= p.snap.Scale
	}
	if sc <= 0 || math.IsNaN(float64(sc)) || math.IsInf(float64(sc), 0) {
		return 1
	}
	return sc
}

// dashAlpha is how much of the colour shows at u along a dashed line
// whose first dash starts at 0: all of it inside a dash, none in a gap,
// and in between over ramp either side of each dash's ends.
func dashAlpha(u, dash, period, ramp float32) float32 {
	u -= period * float32(math.Floor(float64(u/period)))
	switch {
	case u >= period-ramp:
		u -= period
	case u > dash+ramp:
		return 0
	}
	if ramp <= 0 {
		return 1
	}
	return min(max((u+ramp)/(2*ramp), 0), 1, (dash+ramp-u)/(2*ramp))
}

// dashPoint is the point d along the middle line of r's edge, its
// corners rad round, from the middle of its top, clockwise, lens being
// the lengths of its stretches as dashed lays them out.
func dashPoint(r geom.Rect, rad float32, lens [9]float32, d float32) geom.Point {
	mid := (r.Min.X + r.Max.X) / 2
	// Each corner's centre and the angle its arc starts at.
	corner := func(i int) (geom.Point, float64) {
		switch i {
		case 1:
			return geom.Pt(r.Max.X-rad, r.Min.Y+rad), -math.Pi / 2
		case 3:
			return geom.Pt(r.Max.X-rad, r.Max.Y-rad), 0
		case 5:
			return geom.Pt(r.Min.X+rad, r.Max.Y-rad), math.Pi / 2
		default:
			return geom.Pt(r.Min.X+rad, r.Min.Y+rad), math.Pi
		}
	}
	for i, l := range lens {
		if d > l && i < len(lens)-1 {
			d -= l
			continue
		}
		d = min(max(d, 0), l)
		switch i {
		case 0:
			return geom.Pt(mid+d, r.Min.Y)
		case 2:
			return geom.Pt(r.Max.X, r.Min.Y+rad+d)
		case 4:
			return geom.Pt(r.Max.X-rad-d, r.Max.Y)
		case 6:
			return geom.Pt(r.Min.X, r.Max.Y-rad-d)
		case 8:
			return geom.Pt(r.Min.X+rad+d, r.Min.Y)
		}
		c, a := corner(i)
		if l > 0 {
			a += math.Pi / 2 * float64(d/l)
		}
		return geom.Pt(c.X+rad*float32(math.Cos(a)), c.Y+rad*float32(math.Sin(a)))
	}
	return geom.Pt(mid, r.Min.Y)
}

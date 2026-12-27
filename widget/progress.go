package widget

import (
	"image/color"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// Progress bar tokens.
var (
	ProgressTrack  = theme.Color("progress.track", color.NRGBA{R: 0x3a, G: 0x40, B: 0x50, A: 0xff})
	ProgressHeight = theme.Length("progress.height", 6)
	// ProgressFill is the fill's colour where a theme sets it, and [Accent] where it does not.
	ProgressFill = theme.Color("progress.fill", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0xff})
	// ProgressFillDisabled is the fill's colour while the bar is disabled, as for paused work.
	ProgressFillDisabled = theme.Color("progress.fill.disabled", color.NRGBA{R: 0x7b, G: 0x82, B: 0x91, A: 0xff})
	// ProgressRadius rounds the track and the fill where a theme sets it, up to half the bar's height. Unset, the
	// bar is a pill.
	ProgressRadius = theme.Length("progress.radius", 3)
	// ProgressStripe is the share of the track the indeterminate stripe covers, from end to faded end.
	ProgressStripe = theme.Number("progress.stripe", 0.3)
)

// progressSweep is how long the indeterminate stripe takes to cross the track.
const progressSweep = 1400 * time.Millisecond

// ProgressBar shows how far some work has got, as a fill along a
// track, in the theme's [ProgressFill], or in Fill for this bar alone.
//
// Each new value glides the fill there, so progress that arrives in
// bursts still reads as steady movement. Until the work knows how much
// there is, the bar is Indeterminate: a stripe that fades in and out at
// its ends slides along it, to say the work is alive. A Disabled bar,
// as for paused work, fades and turns grey, and its stripe stands still.
//
// A screen reader hears a progress bar named by its Label, with its share as the value.
type ProgressBar struct {
	anim.Group
	// Indeterminate is set while the amount of work is unknown.
	Indeterminate bool
	// Disabled shows work that is stopped: the bar fades as a disabled control does, and its fill turns
	// [ProgressFillDisabled].
	Disabled bool
	// Fill colours this bar's fill, as green for work done. Unset, it is [ProgressFill].
	Fill theme.Token[color.NRGBA]
	// Label names the work for a screen reader, as "Uploading 3 photos", so a person hears what is in progress
	// and not only how far it has got: "Uploading 3 photos, 40 percent". Unset, a label beside the bar in a [Form]
	// names it.
	Label string

	value *anim.Float
	// dim runs from 0 to 1 as Disabled turns on.
	dim *anim.Float
	// since is when the stripe began, so its place follows the frame
	// clock, and phase is where it was last drawn, from 0 to 1, so a
	// stripe stopped while disabled starts again from there.
	since time.Time
	phase float32
	// painted says the bar was painted since the last step; see Step.
	painted bool
	// laid is set by the first layout. A value set before it shows at
	// once, with no glide from empty.
	laid bool
	// runTo and runFor are a run of SetValueOver asked for before the first layout, which starts it; runFor is 0
	// for none.
	runTo  float32
	runFor time.Duration
	// grads are the stripe's two gradients, drawn in turn, so a new one
	// never overwrites the one the frame before drew.
	grads [2]stripeGradient
	cur   int
}

// stripeGradient is a gradient with room for its own stops.
type stripeGradient struct {
	g     paint.Gradient
	stops [2]paint.Stop
}

// NewProgressBar returns an empty bar.
func NewProgressBar() *ProgressBar {
	b := &ProgressBar{value: anim.NewFloat(0), dim: anim.NewFloat(0)}
	b.Add(b.value, b.dim)
	return b
}

// SetValue moves the fill to v, from 0 to 1, and sends no intent. Once
// the bar is laid out the fill glides there; before that, or with a nil
// u, it jumps.
func (b *ProgressBar) SetValue(v float32, u *gunim.UI) {
	v = min(max(v, 0), 1)
	if v == b.value.Target() {
		return
	}
	if !b.laid || u == nil {
		b.value.Jump(v)
		return
	}
	b.value.Animate(v, Settle.Get(u.Theme()))
}

// SetValueOver moves the fill to v, from 0 to 1, at an even pace over d, as a line that runs for a set time before
// something goes on by itself. Set before the bar is laid out, the run starts at its first layout, so it is seen
// whole.
func (b *ProgressBar) SetValueOver(v float32, d time.Duration, u *gunim.UI) {
	v = min(max(v, 0), 1)
	if !b.laid {
		b.runTo, b.runFor = v, d
		return
	}
	b.value.Animate(v, anim.Tween{Duration: d, Ease: anim.Linear})
	u.Invalidate()
}

// Value returns the value the fill is heading for, from 0 to 1.
func (b *ProgressBar) Value() float32 { return min(max(b.value.Target(), 0), 1) }

// Shown returns where the fill is now, on its way to Value.
func (b *ProgressBar) Shown() float32 { return min(max(b.value.Value(), 0), 1) }

// Step implements [anim.Animator]. An indeterminate bar keeps drawing
// while it is painted and enabled, as its stripe is always moving. One
// out of sight lets the window rest.
func (b *ProgressBar) Step(dt time.Duration) bool {
	moving := b.Indeterminate && !b.Disabled && b.painted
	if dt > 0 {
		b.painted = false
	}
	return b.Group.Step(dt) || moving
}

// Layout implements [gunim.Node]: as wide as it may be, and as tall as
// the theme says.
func (b *ProgressBar) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	off := anim.OnOff(b.Disabled)
	if !b.laid {
		b.dim.Jump(off)
	} else if b.dim.Target() != off {
		b.dim.Animate(off, Quick.Get(f.Theme))
	}
	b.laid = true
	if b.runFor > 0 {
		b.value.Animate(b.runTo, anim.Tween{Duration: b.runFor, Ease: anim.Linear})
		b.runFor = 0
	}
	return c.Constrain(geom.Sz(c.Max.W, ProgressHeight.Get(f.Theme)))
}

// fill is the fill's colour, before it turns grey and fades.
func (b *ProgressBar) fill(th *theme.Live) color.NRGBA {
	if b.Fill.Key() != "" {
		return b.Fill.Get(th)
	}
	return ProgressFill.GetOr(th, Accent.Get(th))
}

// Paint implements [gunim.Node].
func (b *ProgressBar) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	b.painted = true
	th := f.Theme
	r := geom.Rect{Max: box.Point()}
	radius := min(max(ProgressRadius.GetOr(th, box.H/2), 0), box.H/2)
	dim := min(max(b.dim.Value(), 0), 1)
	shows := faintShows(th, dim)
	p.RRect(r, radius, paint.Solid(paint.Faded(ProgressTrack.Get(th), shows)))
	fill := paint.Faded(anim.Mix(anim.ColorCodec, b.fill(th), ProgressFillDisabled.Get(th), dim), shows)
	if b.Indeterminate {
		b.paintStripe(p, f, r, radius, fill)
		return
	}
	b.since = time.Time{}
	if w := b.Shown() * box.W; w > 0 {
		p.RRect(geom.Rect{Max: geom.Pt(max(w, 2*radius), box.H)}, radius, paint.Solid(fill))
	}
}

// paintStripe draws the indeterminate stripe in r: a band ProgressStripe
// of the track long, clear at its ends and fill in its middle fifth,
// that enters at the left and leaves at the right. Where it overlaps the
// track's ends it takes their rounding.
func (b *ProgressBar) paintStripe(p *paint.Painter, f gunim.Frame, r geom.Rect, radius float32, fill color.NRGBA) {
	if !b.Disabled {
		if b.since.IsZero() {
			b.since = f.Now.Add(-time.Duration(b.phase * float32(progressSweep)))
		}
		b.phase = float32(f.Now.Sub(b.since)%progressSweep) / float32(progressSweep)
	} else {
		b.since = time.Time{}
	}
	w := r.Size().W
	share := min(max(ProgressStripe.Get(f.Theme), 0.05), 1)
	x := (b.phase*(1+share) - share) * w
	lo, hi := max(x, 0), min(x+share*w, w)
	if hi-lo <= 0 {
		return
	}
	none := paint.Faded(fill, 0)
	from, to := geom.Pt(x, 0), geom.Pt(x+share*w, 0)
	stops := [2]paint.Stop{{At: 0.4, Color: fill}, {At: 0.6, Color: fill}}
	g := &b.grads[b.cur]
	if g.g.From != from || g.g.To != to || g.g.Start != none || g.stops != stops {
		b.cur = 1 - b.cur
		g = &b.grads[b.cur]
		g.g = paint.Gradient{From: from, To: to, Start: none, End: none}
		g.stops = stops
		g.g.Stops = g.stops[:]
	}
	p.RRect(geom.Rect{Min: geom.Pt(lo, 0), Max: geom.Pt(hi, r.Max.Y)}, radius, paint.Fill{Gradient: &g.g})
}

package widget

import (
	"image/color"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// The drop zone's tokens.
var (
	// DropZoneFill, DropZoneEdge and DropZoneRadius are an Outlined zone's look at rest: its fill, and a dashed
	// ring DropZoneEdgeWidth wide inside its edge, of dashes DropZoneDash long with gaps DropZoneGap long. A zero
	// DropZoneDash draws the ring whole.
	DropZoneFill      = theme.Color("dropzone.fill", color.NRGBA{R: 0x1a, G: 0x1d, B: 0x24, A: 0xff})
	DropZoneEdge      = theme.Color("dropzone.edge", color.NRGBA{R: 0x3a, G: 0x40, B: 0x4d, A: 0xff})
	DropZoneEdgeWidth = theme.Length("dropzone.edge.width", 1.5)
	DropZoneDash      = theme.Length("dropzone.edge.dash", 5)
	DropZoneGap       = theme.Length("dropzone.edge.gap", 3.5)
	DropZoneRadius    = theme.Length("dropzone.radius", 10)
	// DropZoneWash is how strongly a lit spot is washed in the accent, or in DropRefusedInk, from 0 to 1, and
	// DropZoneDwellFill how strongly the fill that opens a spot covers it. DropZoneLitWidth is the width of the
	// lit spot's ring, and DropZoneSwell how far the light swells out as a drop lands.
	DropZoneWash      = theme.Number("dropzone.lit.wash", 0.14)
	DropZoneDwellFill = theme.Number("dropzone.lit.fill", 0.22)
	DropZoneLitWidth  = theme.Length("dropzone.lit.edge.width", 1.5)
	DropZoneSwell     = theme.Length("dropzone.swell", 6)
)

// DropDwell is how long a drag rests on a spot of a [DropZone] before
// the spot springs open.
const DropDwell = time.Second

// DropSpot is a place inside a [DropZone] that a drag can land on, such
// as a row of a list.
type DropSpot struct {
	// Key names the spot. It must be comparable.
	Key any
	// Rect is where the spot is, in the zone's space, and Radius rounds
	// its corners.
	Rect   geom.Rect
	Radius float32
	// Hint says what a drop on the spot does, for the picture the drag
	// carries, such as a [DropHint].
	Hint any
	// Refused marks a spot that takes no drop. It lights up in
	// DropRefusedInk, and a drop on it is not taken.
	Refused bool
	// Opens says a drag resting on the spot for the zone's Dwell opens
	// it, as a folder springs open.
	Opens bool
}

// DropZone takes drags on spots inside its child: the spot under a drag
// lights up, the light gliding from spot to spot, and a drag resting on
// a spot that opens fills it and then springs it open.
//
// An Outlined zone is a drop target of its own, as an upload box: at rest
// it shows a fill and a dashed ring round its whole box, and the ring
// takes the light's colour while a drag is over it. OnOver tells the
// child what is over it, so it can say so in its own words and icon, as
// "Drop to upload" or "PDFs only".
type DropZone struct {
	anim.Group
	// Outlined draws the zone's look at rest round its whole box: DropZoneFill under the child and a dashed ring
	// of DropZoneEdge inside its edge. A zone whose spots are the rows of a list or the tiles of a grid leaves it
	// off.
	Outlined bool
	// Spot returns the spot a drop d would land on, and false where the
	// zone takes none. It hears a drag inside the application as a drop
	// with Data and no Paths, before it is let go, and files from
	// another program with Paths, while they are dragged over it as far
	// as the system has told them, and as they are let go.
	Spot func(d input.Drop, u *gunim.UI) (DropSpot, bool)
	// OnDrop runs on the UI goroutine with a drop on a spot, and OnOpen with
	// a drag resting on a spot that opens; a non-nil result is sent to the
	// application as the zone's intent.
	OnDrop func(spot DropSpot, d input.Drop, u *gunim.UI) gunim.Intent
	OnOpen func(spot DropSpot, u *gunim.UI) gunim.Intent
	// OnOver runs as a drag comes over a spot, moves to another, or turns refused or taken, with over true, and
	// as it leaves the zone or is let go, with over false. The child can change its words and icon in it, as to
	// say a drop there is refused.
	OnOver func(spot DropSpot, over bool, u *gunim.UI) gunim.Intent
	// Dwell is how long a drag rests on a spot before it opens; zero is
	// DropDwell.
	Dwell time.Duration

	child gunim.Node
	lit   DropSpot
	over  bool
	// opened is the key of the spot opened last, which opens again only
	// once the drag has gone elsewhere.
	opened any
	stop   func()
	rect   *anim.Rect
	on     *anim.Float
	red    *anim.Float
	fill   *anim.Float
	pop    *anim.Float
}

// NewDropZone returns child, taking drags on the spots Spot finds.
func NewDropZone(child gunim.Node) *DropZone {
	z := &DropZone{child: child, rect: anim.NewRect(geom.Rect{}), on: anim.NewFloat(0), red: anim.NewFloat(0),
		fill: anim.NewFloat(0), pop: anim.NewFloat(0)}
	z.Add(z.rect, z.on, z.red, z.fill, z.pop)
	return z
}

// Children implements [gunim.Composite].
func (z *DropZone) Children() []gunim.Node { return []gunim.Node{z.child} }

// Over returns the spot a drag is over, and false when there is none.
func (z *DropZone) Over() (DropSpot, bool) { return z.lit, z.over }

// Handle implements [gunim.Handler].
func (z *DropZone) Handle(e input.Event, u *gunim.UI) bool {
	switch e := e.(type) {
	case input.DragOver:
		spot, ok := z.find(input.Drop{Pos: e.Pos, Data: e.Data, Paths: filesOf(e.Data), Mods: e.Mods, Time: e.Time}, u)
		if !ok {
			z.leave(u)
			return false
		}
		z.hover(spot, u)
		u.AnswerDrag(spot.Hint)
		return true
	case input.DragLeave:
		z.leave(u)
	case input.Drop:
		spot, ok := z.find(e, u)
		z.leave(u)
		if !ok || spot.Refused {
			return false
		}
		z.land(spot, u)
		if z.OnDrop != nil {
			send(u, z, z.OnDrop(spot, e, u))
		}
	default:
		return false
	}
	u.Invalidate()
	return true
}

func (z *DropZone) find(d input.Drop, u *gunim.UI) (DropSpot, bool) {
	if z.Spot == nil {
		return DropSpot{}, false
	}
	return z.Spot(d, u)
}

// hover lights spot, and starts the wait for it to open.
func (z *DropZone) hover(spot DropSpot, u *gunim.UI) {
	th := u.Theme()
	was, same := z.over, z.over && spot.Key == z.lit.Key
	tell := !same || spot.Refused != z.lit.Refused
	z.lit, z.over = spot, true
	if tell && z.OnOver != nil {
		send(u, z, z.OnOver(spot, true, u))
	}
	if !was {
		z.rect.Jump(spot.Rect)
		z.pop.Jump(0)
	} else {
		z.rect.Animate(spot.Rect, Quick.Get(th))
	}
	z.on.Animate(1, Quick.Get(th))
	z.red.Animate(map[bool]float32{false: 0, true: 1}[spot.Refused], Quick.Get(th))
	if same {
		return
	}
	z.opened = nil
	z.wait(spot, u)
}

// wait starts the fill that opens spot once it is full.
func (z *DropZone) wait(spot DropSpot, u *gunim.UI) {
	if z.stop != nil {
		z.stop()
		z.stop = nil
	}
	z.fill.Jump(0)
	if !spot.Opens || spot.Refused || z.OnOpen == nil {
		return
	}
	dwell := z.Dwell
	if dwell <= 0 {
		dwell = DropDwell
	}
	z.fill.Animate(1, anim.Tween{Duration: dwell, Ease: anim.Linear})
	key := spot.Key
	z.stop = u.After(dwell, func(u *gunim.UI) {
		z.stop = nil
		if !z.over || z.lit.Key != key || z.opened == key {
			return
		}
		z.opened = key
		z.fill.Animate(0, Settle.Get(u.Theme()))
		z.land(z.lit, u)
		send(u, z, z.OnOpen(z.lit, u))
	})
}

// land flashes the light, for a drop taken or a spot opened.
func (z *DropZone) land(spot DropSpot, u *gunim.UI) {
	z.rect.Jump(spot.Rect)
	z.pop.Jump(1)
	z.pop.Animate(0, anim.Tween{Duration: 450 * time.Millisecond})
	u.Invalidate()
}

// leave puts the light out.
func (z *DropZone) leave(u *gunim.UI) {
	if z.stop != nil {
		z.stop()
		z.stop = nil
	}
	was := z.over
	z.over, z.opened = false, nil
	if was && z.OnOver != nil {
		send(u, z, z.OnOver(z.lit, false, u))
	}
	z.on.Animate(0, Settle.Get(u.Theme()))
	z.fill.Animate(0, Settle.Get(u.Theme()))
}

// Layout implements [gunim.Node].
func (z *DropZone) Layout(c gunim.Constraints, _ gunim.Frame, kids gunim.Children) geom.Size {
	k := kids.At(0)
	s := k.Layout(c)
	k.Place(geom.Point{})
	return s
}

// Paint implements [gunim.Node]: the look at rest of an Outlined zone,
// the child, and the light over it.
func (z *DropZone) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	th := f.Theme
	on := min(max(z.on.Value(), 0), 1)
	ink := anim.Mix(anim.ColorCodec, Accent.Get(th), DropRefusedInk.Get(th), min(max(z.red.Value(), 0), 1))
	if z.Outlined {
		r := geom.Rect{Max: box.Point()}
		radius := min(DropZoneRadius.Get(th), box.W/2, box.H/2)
		p.RRect(r, radius, paint.Solid(DropZoneFill.Get(th)))
		// The ring takes the light's colour as far as the light covers the whole box.
		cover := on * z.covers(box)
		edge := anim.Mix(anim.ColorCodec, DropZoneEdge.Get(th), ink, cover)
		w := DropZoneEdgeWidth.Get(th)
		if cover > 0 {
			w += (DropZoneLitWidth.Get(th) - w) * cover
		}
		dropRing(p, r, radius, w, edge, DropZoneDash.Get(th), DropZoneGap.Get(th))
	}
	kids.At(0).Paint(p)
	pop := min(max(z.pop.Value(), 0), 1)
	if on <= 0.01 && pop <= 0.01 {
		return
	}
	r := z.rect.Value()
	radius := z.lit.Radius
	if pop > 0 {
		// A drop taken swells the light and lets it go.
		grow := DropZoneSwell.Get(th) * (1 - pop)
		p.RRect(r.Inset(geom.Uniform(-grow)), radius+grow, paint.Solid(paint.Faded(ink, 0.45*pop)))
	}
	if on <= 0.01 {
		return
	}
	p.RRect(r, radius, paint.Solid(paint.Faded(ink, DropZoneWash.Get(th)*on)))
	if t := min(max(z.fill.Value(), 0), 1); t > 0.001 {
		func() {
			defer p.Layer(paint.LayerOpts{Bounds: r, Opacity: 1, Clip: true, Radius: radius})()
			p.RRect(geom.Rect{Min: r.Min, Max: geom.Pt(r.Min.X+r.Size().W*t, r.Max.Y)}, 0,
				paint.Solid(paint.Faded(ink, DropZoneDwellFill.Get(th)*on)))
		}()
	}
	if z.Outlined && z.covers(box) == 1 {
		// The zone's own ring has taken the light.
		return
	}
	dropRing(p, r, radius, DropZoneLitWidth.Get(th), paint.Faded(ink, on), 0, 0)
}

// covers is 1 where the lit spot is the zone's whole box, near enough, and else 0.
func (z *DropZone) covers(box geom.Size) float32 {
	r := z.rect.Target()
	near := func(a, b float32) bool { return a-b < 1 && b-a < 1 }
	if near(r.Min.X, 0) && near(r.Min.Y, 0) && near(r.Max.X, box.W) && near(r.Max.Y, box.H) {
		return 1
	}
	return 0
}

// dropRing draws a ring w wide in c just inside r, its corners radius round on the outside, dashed where dash is above
// zero.
func dropRing(p *paint.Painter, r geom.Rect, radius, w float32, c color.NRGBA, dash, gap float32) {
	if w <= 0 || c.A == 0 {
		return
	}
	in := r.Inset(geom.Uniform(w / 2))
	p.RRectStroke(in, max(radius-w/2, 0), paint.Fill{}, paint.Stroke{Width: w, Color: c, Dash: dash, Gap: gap})
}

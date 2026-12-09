package widget

import (
	"math"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// PageSlide is how far a page shown by [Pages] slides as it comes in.
var PageSlide = theme.Length("pages.slide", 24)

// PageTurn is the motion of each half of a change of [Pages] with
// InTurn set: the page going out, and then the page coming in. Each
// half takes about half the time of a cross-fade on [Quick].
var PageTurn = theme.Spring("motion.pages.turn", anim.Spring{Response: 0.1, Damping: 1})

// PageHandover is how faint a page going out is, as a share of its ink,
// when the next is let in, with InTurn set. The page coming is first
// drawn a frame later, when the page going is fainter still, a third of
// this at 60 Hz, so the words going are all but gone under the words
// coming. Fainter, and the change shows near-empty frames between the
// two; less faint, and the words of the two show over each other.
var PageHandover = theme.Number("pages.handover", 0.15)

// Pages shows one page at a time, as the right side of a settings
// sidebar does, and animates each change: the page coming slides in
// from the side it was asked to come from as it fades in, and the page
// going fades out where it stood, taking none of the room.
//
// With InTurn set, a change goes in two steps instead: the page going
// fades and slides out first, away from the side the next comes from,
// and the next slides and fades in as it has all but gone, at
// [PageHandover]. The words of the two are never read over each other.
//
// With GlideHeight set, the pages' height glides from the page going out
// to the page coming in while they cross-fade, so what stands under the
// pages moves with them in place of jumping.
//
// Show changes the page. A page asked for again while it is shown stays
// as it is, with what was typed in it. A page asked for again while it
// is going out turns and comes back from where it is.
type Pages struct {
	anim.Group
	// InTurn has the page going out fade and slide out before the next
	// comes in, so their words never show over each other. Set it for
	// pages laid out alike, as a caption and an editor in the same places
	// on each, which a cross-fade would show as one garbled page. A
	// change takes about as long as the cross-fade.
	InTurn bool
	// GlideHeight has the height glide from the page going out to the page
	// coming in, on the motion the pages cross-fade with, for pages of
	// different heights over content that should move with them: the steps
	// of a wizard, settings that change with a choice, an empty state
	// filling. While it glides the pages are clipped to it, the page going
	// out lying under the page coming in. Between changes the height
	// follows the page shown at once, as it grows or shrinks.
	GlideHeight bool

	cur *pageFrame
	// height is the height laid out with GlideHeight, gliding while
	// gliding is set, made at the first layout that asks for it; grew is
	// how far the last step moved it, and laid says the pages have been
	// laid out, so a first layout jumps.
	height  *anim.Float
	gliding bool
	grew    float32
	laid    bool
	// gone are the pages shown before, fading out, which the engine
	// holds until they have.
	gone []*pageFrame
}

// NewPages returns pages showing first, which arrives with no motion.
func NewPages(first gunim.Node) *Pages {
	p := &Pages{}
	if first != nil {
		p.cur = newPageFrame(p, first, geom.Point{})
		p.cur.shown.Jump(1)
	}
	return p
}

// Page returns the page shown, or nil.
func (p *Pages) Page() gunim.Node {
	if p.cur == nil {
		return nil
	}
	return p.cur.child
}

// Show shows page in place of the one shown, coming from the side from
// points to: (0, 1) from below, as for a row picked further down a
// sidebar; (0, -1) from above; (1, 0) from the right. A zero from fades
// it in where it stands. Before the pages are mounted, u may be nil.
// Pages out of the tree, not yet mounted or gone, take page at once, and
// show it as they are mounted.
func (p *Pages) Show(page gunim.Node, from geom.Point, u *gunim.UI) {
	if p.cur != nil && p.cur.child == page {
		return
	}
	old := p.cur
	if !u.Holds(p) {
		p.cur = newPageFrame(p, page, from)
		p.cur.shown.Jump(1)
		return
	}
	if old != nil {
		// Going, it moves on the way it was moving: on, away from the
		// next page, once it has come to rest, and back the way it came
		// while it is still coming in.
		old.out = geom.Point{}
		if p.InTurn {
			old.out = old.from
			if !old.shown.Active() {
				old.out = from.Mul(-1)
			}
		}
		// Not yet seen falling.
		old.lastInk = -1
		p.gone = append(p.gone, old)
		u.Remove(old)
	}
	p.cur = p.back(page)
	if p.cur == nil {
		p.cur = newPageFrame(p, page, from)
	}
	p.gliding = p.laid
	u.Insert(p, p.cur)
	u.Invalidate()
}

// back takes the frame of page off those going, to turn it round, or
// returns nil when page is not among them. It comes back the way it
// was going, from where it stands.
func (p *Pages) back(page gunim.Node) *pageFrame {
	for i, g := range p.gone {
		if g.child != page {
			continue
		}
		p.gone = append(p.gone[:i], p.gone[i+1:]...)
		g.leaving = false
		g.from = g.out
		return g
	}
	return nil
}

// clear reports whether every page going out has faded far enough, to
// PageHandover in th, for the next to come in over it. A page turned
// back as it was coming in may still rise a little before it falls; it
// is clear only once it falls.
func (p *Pages) clear(th *theme.Live) bool {
	gone, ok := PageHandover.Get(th), true
	for _, g := range p.gone {
		ink := g.ink()
		if ink > gone || ink > g.lastInk {
			ok = false
		}
		g.lastInk = ink
	}
	return ok
}

// Children implements [gunim.Composite]: the page shown.
func (p *Pages) Children() []gunim.Node {
	if p.cur == nil {
		return nil
	}
	return []gunim.Node{p.cur}
}

// Step implements [gunim.Animator].
func (p *Pages) Step(dt time.Duration) bool {
	if p.height == nil {
		return p.Group.Step(dt)
	}
	was := p.height.Value()
	moving := p.Group.Step(dt)
	p.grew = p.height.Value() - was
	return moving
}

// SizeMoved implements [gunim.SizeMover]: how far the last step glid the
// height, with GlideHeight.
func (p *Pages) SizeMoved() geom.Size {
	if !p.GlideHeight {
		return geom.Size{}
	}
	return geom.Sz(0, p.grew)
}

// Layout implements [gunim.Node]: every page laid out the same, the
// one shown taking the room, those going drawn where they stood. With
// GlideHeight, the height glides to the page shown after a change.
func (p *Pages) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	var size geom.Size
	live := map[*pageFrame]bool{}
	for k := range kids.All {
		frame, ok := k.Node().(*pageFrame)
		if !ok {
			continue
		}
		live[frame] = true
		s := k.Layout(c)
		k.Place(geom.Point{})
		if frame == p.cur {
			size = s
		}
	}
	// Those the engine has let go of are gone for good.
	kept := p.gone[:0]
	for _, g := range p.gone {
		if live[g] {
			kept = append(kept, g)
		}
	}
	clear(p.gone[len(kept):])
	p.gone = kept
	if p.GlideHeight {
		size.H = p.glide(size.H, f.Theme)
	}
	p.laid = true
	return c.Constrain(size)
}

// glide moves the height laid out with GlideHeight toward h, the page
// shown's, and returns it: on the pages' motion after a change, and at
// once at the first layout and between changes.
func (p *Pages) glide(h float32, th *theme.Live) float32 {
	if p.height == nil {
		p.height = anim.NewFloat(h)
		p.Add(p.height)
	}
	switch {
	case !p.laid || !p.gliding || p.cur == nil:
		p.gliding = false
		p.height.Jump(h)
	default:
		p.height.Animate(h, p.cur.motion(th))
		if !p.height.Active() {
			p.gliding = false
		}
	}
	return max(p.height.Value(), 0)
}

// Paint implements [gunim.Node]: those going first, under the one
// coming, clipped to the height while it glides.
func (p *Pages) Paint(pt *paint.Painter, _ gunim.Frame, box geom.Size, kids gunim.Children) {
	if p.GlideHeight && p.gliding {
		defer pt.Layer(paint.LayerOpts{Bounds: geom.Rect{Max: box.Point()}, Clip: true, Opacity: 1})()
	}
	var cur gunim.Child
	found := false
	for k := range kids.All {
		if k.Node() == gunim.Node(p.cur) {
			cur, found = k, true
			continue
		}
		k.Paint(pt)
	}
	if found {
		cur.Paint(pt)
	}
}

// pageFrame holds one page, sliding and fading it in and out.
type pageFrame struct {
	anim.Group
	pages *Pages
	child gunim.Node
	// from is the side it comes in from, and out the side it goes out
	// to; a zero one stays where it stands.
	from, out geom.Point
	shown     *anim.Float
	size      geom.Size
	// leaving says it is on its way out, and lastInk is how solid it was
	// last asked, going, to tell whether it still rises.
	leaving bool
	lastInk float32
}

func newPageFrame(pages *Pages, child gunim.Node, from geom.Point) *pageFrame {
	f := &pageFrame{pages: pages, child: child, from: from, shown: anim.NewFloat(0)}
	f.Add(f.shown)
	return f
}

// motion is how the frame comes and goes: quickly, so the one going is
// out of the way of the one coming, or in turn, each in half the time.
func (f *pageFrame) motion(th *theme.Live) anim.Spring {
	if f.pages.InTurn {
		return PageTurn.Get(th)
	}
	return Quick.Get(th)
}

// Transition implements [gunim.Transitioner]. With InTurn set, a page
// coming waits until those going have faded, and it is not settled
// while it waits.
func (f *pageFrame) Transition(p gunim.Presence, fr gunim.Frame) bool {
	switch p {
	case gunim.Entering, gunim.Present:
		if f.pages.InTurn && f.shown.Target() < 1 && !f.pages.clear(fr.Theme) {
			return false
		}
		f.shown.Animate(1, f.motion(fr.Theme))
	case gunim.Exiting:
		f.leaving = true
		f.shown.Animate(0, f.motion(fr.Theme))
	}
	return !f.shown.Active()
}

// Children implements [gunim.Composite].
func (f *pageFrame) Children() []gunim.Node { return []gunim.Node{f.child} }

// Layout implements [gunim.Node]: the page, offset towards where it
// comes from while it arrives, and towards where it goes as it leaves.
func (f *pageFrame) Layout(c gunim.Constraints, fr gunim.Frame, kids gunim.Children) geom.Size {
	k := kids.At(0)
	f.size = k.Layout(c)
	away := (1 - min(max(f.shown.Value(), 0), 1)) * PageSlide.Get(fr.Theme)
	side := f.from
	if f.leaving {
		side = f.out
	}
	k.Place(geom.Pt(side.X*away, side.Y*away))
	return f.size
}

// ink is how solid the frame is drawn, from 0 to 1. Going, it fades
// sooner than it moves: while the next comes in at once, so its words
// are mostly gone before the next page's settle over them; in turn, a
// little sooner, so the next is not kept waiting on its last faint
// frames.
func (f *pageFrame) ink() float32 {
	t := min(max(f.shown.Value(), 0), 1)
	switch {
	case !f.leaving:
	case f.pages.InTurn:
		t *= float32(math.Sqrt(float64(t)))
	default:
		t *= t
	}
	return t
}

// Paint implements [gunim.Node].
func (f *pageFrame) Paint(p *paint.Painter, _ gunim.Frame, box geom.Size, kids gunim.Children) {
	if t := f.ink(); t < 0.999 {
		defer p.Layer(paint.LayerOpts{Bounds: geom.Rect{Max: box.Point()}, Opacity: t})()
	}
	kids.At(0).Paint(p)
}

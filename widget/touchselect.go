package widget

import (
	"fmt"
	"image/color"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// The tokens of selecting by touch, in a [List] or a [TileGrid] with TouchSelect.
var (
	// SelectCheckSize is how big the round check box is that each row and each tile shows while selecting. It grows
	// with the text. SelectCheckGap is the room either side of it, in the strip a List's rows move aside for, and
	// SelectCheckWidth the width of the ring of a check box not ticked.
	SelectCheckSize  = theme.TextRow("select.check.size", 22)
	SelectCheckGap   = theme.Length("select.check.gap", 12)
	SelectCheckWidth = theme.Length("select.check.width", 2)
	// SelectCheckOff fills the check box of a row not selected, inside a ring of SelectCheckEdge; unset, they are
	// [FieldFill] and [FieldBorder], as a [Checkbox]'s. A row's check box ticked is [Accent] with a tick of
	// [CheckMark].
	SelectCheckOff  = theme.Color("select.check.off", color.NRGBA{R: 0x12, G: 0x14, B: 0x19, A: 0xff})
	SelectCheckEdge = theme.Color("select.check.edge", color.NRGBA{R: 0x3a, G: 0x40, B: 0x50, A: 0xff})
	// TileCheckOff shades the check box of a tile not selected, inside a ring of TileCheckOffEdge, so it reads on any
	// picture. A tile's check box ticked is [TileCheck] with a tick of [TileCheckInk].
	TileCheckOff     = theme.Color("tiles.check.off", color.NRGBA{A: 0x48})
	TileCheckOffEdge = theme.Color("tiles.check.off.edge", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xf0})
	// SelectCount is what a screen reader hears as the items selected change while selecting, with their count.
	SelectCount = theme.Choice("select.count", "%d selected")
)

// checkLook is how a check box shown while selecting is drawn: off and edge for one not ticked, on and tick for one
// ticked.
type checkLook struct {
	off, edge, on, tick color.NRGBA
}

// rowCheckLook is the look of a [List]'s row's check box, on the list's ground.
func rowCheckLook(th *theme.Live) checkLook {
	return checkLook{
		off:  setOr(SelectCheckOff, th, FieldFill.Get(th)),
		edge: setOr(SelectCheckEdge, th, FieldBorder.Get(th)),
		on:   Accent.Get(th),
		tick: CheckMark.Get(th),
	}
}

// tileCheckLook is the look of a [TileGrid]'s tile's check box, over its picture.
func tileCheckLook(th *theme.Live) checkLook {
	return checkLook{
		off:  TileCheckOff.Get(th),
		edge: TileCheckOffEdge.Get(th),
		on:   colorOr(TileCheck, Accent, th),
		tick: colorOr(TileCheckInk, CheckMark, th),
	}
}

// paintSelectCheck draws a round check box in the square r: shown is how far it has faded in, and on how far it is
// ticked. Not ticked it is a ring, and ticked a disc with a tick drawn on as on rises: two quads at most.
func paintSelectCheck(p *paint.Painter, r geom.Rect, shown, on float32, look checkLook, th *theme.Live) {
	shown, on = min(max(shown, 0), 1), min(max(on, 0), 1)
	if shown <= 0.01 {
		return
	}
	s := r.Size().W
	if off := shown * (1 - on); off > 0.01 {
		w := SelectCheckWidth.Get(th)
		p.RRectStroke(r.Inset(geom.Uniform(w/2)), max(s/2-w/2, 0), paint.Solid(paint.Faded(look.off, off)),
			paint.Stroke{Width: w, Color: paint.Faded(look.edge, off)})
	}
	if on <= 0.01 {
		return
	}
	p.RRect(r, s/2, paint.Solid(paint.Faded(look.on, shown*min(1, on*2))))
	tick := s * 0.62
	drawIcon(p, th, icon.Check, geom.Rc(r.Min.X+(s-tick)/2, r.Min.Y+(s-tick)/2, tick, tick),
		paint.Faded(look.tick, shown), on)
}

// sayCount has a screen reader hear how many items are selected, as the count changes while selecting.
func sayCount(u *gunim.UI, n int, said *int) {
	if n == *said {
		return
	}
	*said = n
	if u != nil {
		u.Announce(fmt.Sprintf(SelectCount.Get(u.Theme()), n))
	}
}

// backHook takes a phone's Back for the view that holds it, as a [gunim.BackTaker]. A view that takes Back only at
// times, as a list while selecting, holds one only then, so the engine walks the tree for Back only while some
// view may take it.
type backHook struct {
	back func(u *gunim.UI) bool
}

// TakesBack implements [gunim.BackTaker].
func (*backHook) TakesBack() bool { return true }

// Handle implements [gunim.Handler]: Back runs back.
func (h *backHook) Handle(e input.Event, u *gunim.UI) bool {
	if _, ok := e.(input.HistoryStep); ok && h.back != nil {
		return h.back(u)
	}
	return false
}

// Layout implements [gunim.Node]: it takes no room.
func (*backHook) Layout(gunim.Constraints, gunim.Frame, gunim.Children) geom.Size { return geom.Size{} }

// Paint implements [gunim.Node]: it draws nothing.
func (*backHook) Paint(*paint.Painter, gunim.Frame, geom.Size, gunim.Children) {}

// holdHook builds hook among kids while on, and drops it while off, from a view's Layout; it lays it out at nothing.
func holdHook(hook *backHook, on bool, kids gunim.Children) {
	kid := kids.Of(hook)
	there := kid.Node() != nil && kid.Presence() != gunim.Exiting
	switch {
	case on && !there:
		kid = kids.Build(hook)
	case !on && there:
		kids.Drop(hook)
		return
	case !on:
		return
	}
	kid.Layout(gunim.Constraints{})
	kid.Place(geom.Point{})
}

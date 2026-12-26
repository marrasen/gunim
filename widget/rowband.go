package widget

import (
	"image/color"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// RowInk returns the colour a view of rows draws row token t in: t where th sets it, and else the colour the widgets
// make from the theme's own, as [Ink] at 6% for [RowHover]. An app that draws rows of its own beside Table, DataGrid
// or Tree reads their inks through it, so its rows match in any theme.
func RowInk(t theme.Token[color.NRGBA], th *theme.Live) color.NRGBA {
	switch t.Key() {
	case RowHover.Key():
		return rowHoverInk(th)
	case RowPress.Key():
		return rowPressInk(th)
	case RowSelect.Key():
		return rowSelectInk(th)
	case RowSelectIdle.Key():
		return rowIdleInk(th)
	case RowCursor.Key():
		return rowCursorInk(th)
	case RowMarkInk.Key():
		return rowMarkInk(th)
	}
	return t.Get(th)
}

// RowBand is the band a row of a view w wide draws its hover, selection and cursor in, from top, h tall: [RowInset]
// in from either side. [PaintRow] draws a row's states in it.
func RowBand(w, top, h float32, th *theme.Live) geom.Rect {
	in := RowInset.Get(th)
	return geom.Rc(in, top, max(0, w-2*in), h)
}

// RowLook is how far a row shows each of its states, each from 0, off, to 1, on, so an app can glide them on its own
// springs. [PaintRow] draws it.
type RowLook struct {
	// Hover lights the row under the pointer, in [RowHover].
	Hover float32
	// Press lights the row deeper while the pointer holds it down, in [RowPress], for a row that acts as it is let
	// go. It glides the hover's fill to the press's, so the two are one quad.
	Press float32
	// Select fills a selected row. Focus glides that fill from [RowSelectIdle], the view without the keyboard, at 0,
	// to [RowSelect], with it, at 1.
	Select, Focus float32
	// Cursor is the ring inside the band of the row the keys are on, [FocusWidth] wide in [RowCursor].
	Cursor float32
	// Bar is the accent mark that grows from the middle of the band's left side, [RowMark] tall and [RowMarkWidth]
	// wide, as a sidebar marks its chosen row. A selected row draws it at the strength of its selection, so Bar is
	// for a row marked with no fill under it.
	Bar float32
	// HoverFill and SelectFill take the place of the hover's and the selection's fills where a theme sets them, as a
	// Tree's rows take [TreeHover] and a Table's marked rows [TableMark]. Left zero, the row tokens fill.
	HoverFill, SelectFill theme.Token[color.NRGBA]
}

// PaintRow draws a row's states in band, as List, Table and Tree draw theirs: the hover and the press, the selection
// with its edge where a theme draws one, the cursor's ring and the mark, in that order, each faded by its strength in l and rounded by [RowRadius]. The
// colours are those [RowInk] gives, so an app's own rows, which hold widgets of their own, look as gunim's rows do in
// every theme.
// [RowBand] makes the band. Draw the row's parts over it. A row whose springs only fade its states draws it under
// [paint.Painter.Still], so the band stays on whole pixels. Each state that shows is one quad.
func PaintRow(p *paint.Painter, band geom.Rect, l RowLook, th *theme.Live) {
	if band.Size().H <= 0 || band.Size().W <= 0 {
		return
	}
	radius := RowRadius.Get(th)
	hover, press := min(max(l.Hover, 0), 1), min(max(l.Press, 0), 1)
	if max(hover, press) > 0.01 {
		lit := paint.Faded(l.HoverFill.GetOr(th, rowHoverInk(th)), hover)
		if press > 0 {
			lit = anim.MixColor(lit, rowPressInk(th), press)
		}
		p.RRect(band, radius, paint.Solid(lit))
	}
	if v := min(l.Select, 1); v > 0.01 {
		p.RRect(band, radius, paint.Solid(paint.Faded(l.SelectFill.GetOr(th, selectInk(l.Focus, th)), v)))
		paintSelectEdge(p, band, radius, v, th)
	}
	paintRowCursor(p, band, radius, l.Cursor, th)
	paintRowMark(p, band, max(l.Bar, l.Select), th)
}

// paintSelectEdge draws the line round a selected row's band, [RowSelectEdge], at strength t from 0 to 1, where a
// theme sets it.
func paintSelectEdge(p *paint.Painter, band geom.Rect, radius, t float32, th *theme.Live) {
	c := paint.Faded(RowSelectEdge.Get(th), min(t, 1))
	w := RowSelectEdgeWidth.Get(th)
	if t <= 0.01 || c.A == 0 || w <= 0 || band.Size().H < w || band.Size().W < w {
		return
	}
	p.RRectStroke(band.Inset(geom.Uniform(w/2)), max(radius-w/2, 0), paint.Fill{}, paint.Stroke{Width: w, Color: c})
}

// paintRowMark draws the accent mark at the middle of band's left side at strength t, from 0 to 1: [RowMark] tall,
// held to the band's height, and [RowMarkWidth] wide, in [RowMarkInk]. It grows from the middle and fades in as t
// rises.
func paintRowMark(p *paint.Painter, band geom.Rect, t float32, th *theme.Live) {
	t = min(t, 1)
	w := RowMarkWidth.Get(th)
	if t <= 0.01 || w <= 0 || band.Size().W < w {
		return
	}
	h := band.Size().H
	edge := min(RowMark.Get(th), h) * t
	if edge <= 0 {
		return
	}
	p.RRect(geom.Rc(band.Min.X, band.Min.Y+h/2-edge/2, w, edge), w/2, paint.Solid(paint.Faded(rowMarkInk(th), t)))
}

// selectInk is the selection's fill at focus from 0, the view without the keyboard, to 1, with it.
func selectInk(focus float32, th *theme.Live) color.NRGBA {
	return anim.Mix(anim.ColorCodec, rowIdleInk(th), rowSelectInk(th), min(max(focus, 0), 1))
}

// paintRowCursor draws the cursor's ring inside band, its corners radius round, at strength t from 0 to 1: a line
// [FocusWidth] wide in the row cursor's ink.
func paintRowCursor(p *paint.Painter, band geom.Rect, radius, t float32, th *theme.Live) {
	if t <= 0.01 {
		return
	}
	w := FocusWidth.Get(th)
	c := paint.Faded(rowCursorInk(th), min(t, 1))
	if w <= 0 || c.A == 0 || band.Size().H < w || band.Size().W < w {
		return
	}
	p.RRectStroke(band.Inset(geom.Uniform(w/2)), max(radius-w/2, 0), paint.Fill{}, paint.Stroke{Width: w, Color: c})
}

// rowFade is a fade from 0 to 1 that jumps on its first aim, as a row built as the view scrolls shows its state at
// once.
type rowFade struct {
	*anim.Float
	aimed bool
}

func newRowFade() rowFade { return rowFade{Float: anim.NewFloat(0)} }

// aim fades to on, on the theme's Quick, or jumps there on the first aim.
func (r *rowFade) aim(on bool, th *theme.Live) {
	to := float32(0)
	if on {
		to = 1
	}
	if !r.aimed {
		r.aimed = true
		r.Jump(to)
		return
	}
	if r.Target() != to {
		r.Animate(to, Quick.Get(th))
	}
}

// at is the fade's value, kept from 0 to 1.
func (r *rowFade) at() float32 { return min(max(r.Value(), 0), 1) }

// rowPress lights a row while the primary button or a finger holds it down, for [RowLook.Press], on a row that acts
// as it is let go. A finger's press inside something that scrolls waits [pressWait] to show, so a scroll lights no row
// it starts on, and a tap quicker than that lights the row for [flash], as a control's does.
type rowPress struct {
	rowFade
	// down says the press is held, and waiting that a finger's light waits to show. stop ends what waits.
	down, waiting bool
	stop          func()
}

func newRowPress() rowPress {
	r := rowPress{rowFade: newRowFade()}
	r.aimed = true
	return r
}

// follow lights the row n for e, a press or a release of the primary button.
func (r *rowPress) follow(e input.Event, u *gunim.UI, n gunim.Node) {
	switch e := e.(type) {
	case input.PointerDown:
		if e.Button != input.ButtonPrimary {
			return
		}
		r.end()
		r.down = true
		if e.Touch && scrollsAround(u, n) {
			r.waiting = true
			r.stop = u.After(pressWait, func(u *gunim.UI) {
				r.waiting, r.stop = false, nil
				r.aim(true, u.Theme())
			})
			return
		}
		r.aim(true, u.Theme())
	case input.PointerUp:
		if e.Button != input.ButtonPrimary || !r.down {
			return
		}
		r.down = false
		if !r.waiting {
			r.aim(false, u.Theme())
			return
		}
		r.end()
		if away(e.Pos) {
			// The finger went on to scroll.
			return
		}
		r.aim(true, u.Theme())
		r.stop = u.After(flash, func(u *gunim.UI) {
			r.stop = nil
			r.aim(false, u.Theme())
		})
	}
}

// end stops a light waiting to show, or a tap's light waiting to go.
func (r *rowPress) end() {
	if r.stop != nil {
		r.stop()
		r.stop = nil
	}
	r.waiting = false
}

// emptyNote holds a view's Empty node, centred in the room it is given. It fades in while the view has no rows and
// out as rows come, and the view holds it only while it shows ([emptyNote.held]).
type emptyNote struct {
	anim.Group
	child gunim.Node
	in    *anim.Float
}

// note returns the note for child, kept in *n across calls while child stays the same; nil for a nil child.
func note(n **emptyNote, child gunim.Node) *emptyNote {
	if child == nil {
		*n = nil
		return nil
	}
	if *n == nil || (*n).child != child {
		e := &emptyNote{child: child, in: anim.NewFloat(0)}
		e.Add(e.in)
		*n = e
	}
	return *n
}

// show fades the note toward on, or jumps there before the view's first layout, as jump says.
func (e *emptyNote) show(on, jump bool, th *theme.Live) {
	to := float32(0)
	if on {
		to = 1
	}
	if jump {
		e.in.Jump(to)
		return
	}
	if e.in.Target() != to {
		e.in.Animate(to, Quick.Get(th))
	}
}

// held reports whether the view holds the note: while it shows, or fades.
func (e *emptyNote) held() bool { return e != nil && (e.in.Target() > 0 || e.in.Value() > 0.005) }

// Covers implements [gunim.Shaped]: the note takes the pointer only while it is on its way in or shown. Hidden, or
// fading out as rows come, it lets the pointer through to the rows under it, so the wheel scrolls them. A view whose
// note was in its children when its rows came keeps it there, hidden.
func (e *emptyNote) Covers(geom.Point) bool { return e.in.Target() > 0 }

// Children implements [gunim.Composite].
func (e *emptyNote) Children() []gunim.Node { return []gunim.Node{e.child} }

// Layout implements [gunim.Node]: the room it is given, its child centred in it.
func (e *emptyNote) Layout(c gunim.Constraints, _ gunim.Frame, kids gunim.Children) geom.Size {
	box := c.Max
	k := kids.At(0)
	s := k.Layout(gunim.Loose(box))
	k.Place(geom.Pt((box.W-s.W)/2, (box.H-s.H)/2))
	return box
}

// Paint implements [gunim.Node].
func (e *emptyNote) Paint(p *paint.Painter, _ gunim.Frame, box geom.Size, kids gunim.Children) {
	v := min(max(e.in.Value(), 0), 1)
	if v < 0.005 {
		return
	}
	if v < 0.995 {
		defer p.Layer(paint.LayerOpts{Bounds: geom.Rect{Max: box.Point()}, Opacity: v})()
	}
	kids.At(0).Paint(p)
}

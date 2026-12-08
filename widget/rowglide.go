package widget

import (
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// RowGlide is a selection band that glides to the row picked, as a Tree's does, for an app's own view of rows. It
// holds the band's place and how far it shows; [PaintRow] draws it, through [RowGlide.Paint].
//
// The view calls Pick from its Layout on every frame a row is picked, with the row's key and place down its content,
// and Drop while none is. It calls Pick from its input handler too, as a key or a click picks a row, so the glide
// starts on the next frame's step rather than a frame after it. A pick of another row glides the band there on
// [Quick], from where it is drawn, its height too. While the same row stays picked, the band keeps to it at once as
// it moves or grows, as when a row above it opens. The first pick, and a pick while the band has faded out, puts the
// band there at once and fades it in.
//
// Its springs go in the view's group: add it with the view's own, as v.Add(glide). A [gunim.Steady] view puts a
// count of the frames they moved in its key ([anim.Moves]).
type RowGlide struct {
	anim.Group
	key        any
	top, h     float32
	lagY, lagH *anim.Float
	shown      *anim.Float
	laid, snap bool
}

// NewRowGlide returns a band with no row picked.
func NewRowGlide() *RowGlide {
	g := &RowGlide{lagY: anim.NewFloat(0), lagH: anim.NewFloat(0), shown: anim.NewFloat(0)}
	g.Add(g.lagY, g.lagH, g.shown)
	return g
}

// Pick puts the band on the row key, top down the view's content and h tall. key is any comparable value that names
// the row, as its index or its [Key].
func (g *RowGlide) Pick(key any, top, h float32, th *theme.Live) {
	switch {
	case !g.laid || g.snap || g.shown.Value() < 0.05:
		g.lagY.Jump(0)
		g.lagH.Jump(0)
	case key != g.key:
		// From where it is drawn now, part way through a glide too.
		g.lagY.Jump(g.top + g.lagY.Value() - top)
		g.lagH.Jump(g.h + g.lagH.Value() - h)
		g.lagY.Animate(0, Quick.Get(th))
		g.lagH.Animate(0, Quick.Get(th))
	}
	g.key, g.top, g.h, g.snap = key, top, h, false
	if !g.laid {
		g.shown.Jump(1)
	} else if g.shown.Target() != 1 {
		g.shown.Animate(1, Quick.Get(th))
	}
	g.laid = true
}

// Drop fades the band out where it stands, as when no row is picked or the picked row has scrolled out of the
// built rows.
func (g *RowGlide) Drop(th *theme.Live) {
	if !g.laid {
		g.shown.Jump(0)
	} else if g.shown.Target() != 0 {
		g.shown.Animate(0, Quick.Get(th))
	}
	g.laid = true
}

// Snap has the next Pick put the band on its row at once, as a setter given a nil UI does. Until then the band
// stays where it is drawn.
func (g *RowGlide) Snap() { g.snap = true }

// Place is where the band is drawn now: its top down the view's content, and its height.
func (g *RowGlide) Place() (top, h float32) {
	return g.top + g.lagY.Value(), max(g.h+g.lagH.Value(), 0)
}

// Shown is how far the band shows, from 0 to 1.
func (g *RowGlide) Shown() float32 { return min(max(g.shown.Value(), 0), 1) }

// Gliding reports whether the band moves now, from one row to another.
func (g *RowGlide) Gliding() bool { return g.lagY.Active() || g.lagH.Active() }

// Band is the band as drawn now, in a view w wide, [RowInset] in from its sides, down the view's content.
func (g *RowGlide) Band(w float32, th *theme.Live) geom.Rect {
	top, h := g.Place()
	return RowBand(w, top, h, th)
}

// Paint draws the band in a view w wide with [PaintRow], each of l's strengths times how far the band shows. dy
// moves it from the content's place to the view's, as minus how far the view has scrolled. A view whose band may
// slide past its edge clips it there.
func (g *RowGlide) Paint(p *paint.Painter, w, dy float32, l RowLook, th *theme.Live) {
	v := g.Shown()
	if v <= 0.01 {
		return
	}
	l.Hover, l.Select, l.Cursor, l.Bar = l.Hover*v, l.Select*v, l.Cursor*v, l.Bar*v
	PaintRow(p, g.Band(w, th).Add(geom.Pt(0, dy)), l, th)
}

package widget

import (
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// Track is the size of one column or row of a [Grid]: a length in pixels
// ([Px]), a share of the room left ([Fr]), or as large as its largest
// child ([Auto]).
type Track struct {
	px, fr float32
}

// Px is a track px logical pixels long, as CSS's 220px.
func Px(px float32) Track { return Track{px: px} }

// Fr is a track that takes a share of the room the other tracks leave, in
// proportion to weight, as CSS's 1fr. Where the Grid has no bound that
// way, every Fr track is as long as its largest child needs at its weight,
// so 1fr 1fr columns come out equal.
func Fr(weight float32) Track { return Track{fr: weight} }

// Auto is a track as long as its largest child, as CSS's auto.
func Auto() Track { return Track{} }

// Grid lays its children out in columns and rows, filling each row from
// the left before the next, as CSS grid places them.
//
// Each column and row is a [Track]: fixed, a share of the room left, or as
// large as its largest child. Rows past those [Grid.Rows] names are Auto,
// so a row is as tall as its tallest child. Each child fills its cell, so
// two cards side by side get the height of the taller.
//
// When a child arrives or leaves, the others spring to their new places
// with the theme's [Reflow] motion. A child whose size moves by itself, as
// a [Fold] opening, takes the others along on every frame. When the Grid
// itself changes size, they move with it at once.
type Grid struct {
	// Columns are the grid's columns, one track each; none is one Fr(1)
	// column.
	Columns []Track
	// Rows are the first rows' tracks. Rows past them are Auto.
	Rows []Track
	// ColumnGap and RowGap are the space between columns and between
	// rows. They default to the theme's [Gap]; [theme.Fixed] gives a
	// length in pixels.
	ColumnGap, RowGap theme.Token[float32]

	kids []gunim.Node
	at   map[gunim.Node]*gridSpot
	last gunim.Constraints
	laid bool
	gen  uint32
	// The working space of a layout, kept so a frame allocates nothing.
	widths, heights []float32
	sizes           []geom.Size
}

// gridSpot is a child's place, springing to its cell.
type gridSpot struct {
	*anim.Point
	seen uint32
}

// NewGrid returns a Grid with the columns given, holding kids row by row.
//
//	cards := widget.NewGrid([]widget.Track{widget.Fr(1), widget.Fr(1)}, relay, port)
func NewGrid(columns []Track, kids ...gunim.Node) *Grid {
	return &Grid{
		Columns:   columns,
		ColumnGap: Gap,
		RowGap:    Gap,
		kids:      kids,
		at:        map[gunim.Node]*gridSpot{},
	}
}

// Children implements [gunim.Composite], so a Grid arrives with the
// children it was built with. More can be added with UI.Insert.
func (g *Grid) Children() []gunim.Node { return g.kids }

// Step implements [gunim.Animator].
func (g *Grid) Step(dt time.Duration) bool {
	moving := false
	for _, p := range g.at {
		if p.Step(dt) {
			moving = true
		}
	}
	return moving
}

// column is the track of column j, and row that of row i.
func (g *Grid) column(j int) Track {
	if len(g.Columns) == 0 {
		return Fr(1)
	}
	return g.Columns[j]
}

func (g *Grid) row(i int) Track {
	if i < len(g.Rows) {
		return g.Rows[i]
	}
	return Auto()
}

// Layout implements [gunim.Node].
//
// A zero maximum means unbounded that way, as inside a scroll view: Fr
// tracks then size to their children, as Auto ones do.
func (g *Grid) Layout(c gunim.Constraints, fr gunim.Frame, kids gunim.Children) geom.Size {
	cgap, rgap := g.ColumnGap.Get(fr.Theme), g.RowGap.Get(fr.Theme)
	n := kids.Len()
	nc := max(1, len(g.Columns))
	nr := (n + nc - 1) / nc
	g.widths, g.heights = scratch(g.widths, nc), scratch(g.heights, nr)
	g.sizes = scratch(g.sizes, n)
	cols, rows, sizes := g.widths, g.heights, g.sizes

	// Columns: fixed ones at their length, the rest as wide as their
	// widest child, and then Fr ones share the room left.
	for j := range cols {
		cols[j] = g.column(j).px
	}
	for i := range n {
		j := i % nc
		// A bounded Fr column's width comes from the room, not its children.
		if t := g.column(j); t.px == 0 && (t.fr == 0 || c.Max.W <= 0) {
			cols[j] = max(cols[j], kids.At(i).Layout(gunim.Constraints{Max: geom.Sz(0, c.Max.H)}).W)
		}
	}
	share(cols, g.column, c.Max.W-gaps(cgap, nc))

	// Rows: each child at its column's width, the row as tall as the
	// tallest child where it is not fixed, then Fr rows share the room.
	for i := range rows {
		rows[i] = g.row(i).px
	}
	for i := range n {
		r := i / nc
		cs := gunim.Constraints{Min: geom.Sz(cols[i%nc], 0), Max: geom.Sz(cols[i%nc], 0)}
		if t := g.row(r); t.px > 0 {
			cs.Min.H, cs.Max.H = t.px, t.px
		}
		sizes[i] = kids.At(i).Layout(cs)
		if g.row(r).px == 0 {
			rows[r] = max(rows[r], sizes[i].H)
		}
	}
	share(rows, g.row, c.Max.H-gaps(rgap, nr))

	// Each child fills its cell: one shorter than its row is laid out
	// again at the row's height.
	for i := range n {
		cell := geom.Sz(cols[i%nc], rows[i/nc])
		if abs32(sizes[i].W-cell.W) > sameSpot || abs32(sizes[i].H-cell.H) > sameSpot {
			sizes[i] = kids.At(i).Layout(gunim.Tight(cell))
		}
	}

	own := c.Constrain(geom.Sz(sum32(cols)+gaps(cgap, nc), sum32(rows)+gaps(rgap, nr)))
	g.place(fr, kids, cgap, rgap, c != g.last || !g.laid)
	g.last, g.laid = c, true
	return own
}

// gaps is the room n tracks take between them.
func gaps(gap float32, n int) float32 { return gap * float32(max(0, n-1)) }

// share gives each Fr track among sizes its share of room, beyond the
// tracks that are not Fr, where room is bounded (above 0). Unbounded, Fr
// tracks are as long as the largest of them needs per weight, times their
// weight.
func share(sizes []float32, track func(int) Track, room float32) {
	var weight, fixed, unit float32
	for i, s := range sizes {
		if t := track(i); t.fr > 0 {
			weight += t.fr
			unit = max(unit, s/t.fr)
		} else {
			fixed += s
		}
	}
	if weight == 0 {
		return
	}
	if room > 0 {
		unit = max(0, room-fixed) / weight
	}
	for i := range sizes {
		if t := track(i); t.fr > 0 {
			sizes[i] = unit * t.fr
		}
	}
}

// place puts each child at its cell, springing it there when the Grid kept
// its size, and at once when it was resized or a child's own motion moved
// the cells.
func (g *Grid) place(fr gunim.Frame, kids gunim.Children, cgap, rgap float32, resized bool) {
	motion := Reflow.Get(fr.Theme)
	nc := len(g.widths)
	// A child whose size moves by itself moves the cells after it: the
	// others follow it at once.
	follow := false
	for kid := range kids.All {
		if grew, shrank := kid.SizeMoved(); grew != (geom.Size{}) || shrank != (geom.Size{}) {
			follow = true
			break
		}
	}
	g.gen++
	var y float32
	for r, h := range g.heights {
		var x float32
		for j := range nc {
			i := r*nc + j
			if i >= kids.Len() {
				break
			}
			kid := kids.At(i)
			target := geom.Pt(x, y)
			p, ok := g.at[kid.Node()]
			switch {
			case !ok:
				p = &gridSpot{Point: anim.NewPoint(target)}
				g.at[kid.Node()] = p
			case resized:
				p.Jump(target)
			case follow:
				anim.Shift(p.Point, target.Sub(p.Target()))
			case p.Target() != target:
				// Only a new target: handing the spring over allocates.
				p.Animate(target, motion)
			}
			p.seen = g.gen
			kid.Place(p.Value())
			x += g.widths[j] + cgap
		}
		y += h + rgap
	}
	for node, p := range g.at {
		if p.seen != g.gen {
			delete(g.at, node)
		}
	}
}

// Paint implements [gunim.Node].
func (g *Grid) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	for kid := range kids.All {
		kid.Paint(p)
	}
}

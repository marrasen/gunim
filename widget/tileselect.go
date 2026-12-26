package widget

import (
	"slices"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/theme"
)

// Selecting reports whether the grid is selecting, as a long press with TouchSelect starts.
func (g *TileGrid) Selecting() bool { return g.selecting }

// SetSelecting starts selecting, with the tiles selected as they are, as a program's own Select asks, or stops,
// letting every tile go. It sends no intent. Once laid out the check boxes fade in and out; before, they are there at
// once. Without TouchSelect it does nothing: a grid that shows no check boxes doesn't select by them. Selecting
// started with none selected goes on until the user lets the last one they selected go. u may be nil.
func (g *TileGrid) SetSelecting(on bool, u *gunim.UI) {
	if on == g.selecting || on && !g.TouchSelect {
		return
	}
	g.selecting = on
	if !on {
		g.runs, g.run, g.tap, g.said = nil, tileRun{}, tileTap{}, 0
	}
	u.Invalidate()
}

// SelectAll selects every tile, and with TouchSelect starts selecting. It sends no intent. u may be nil.
func (g *TileGrid) SelectAll(u *gunim.UI) {
	g.runs = nil
	if g.n > 0 {
		g.runs = [][2]int{{0, g.n}}
	}
	if g.TouchSelect {
		g.selecting = true
	}
	u.Invalidate()
}

// ClearSelection lets every tile go, and stops selecting. It sends no intent. u may be nil.
func (g *TileGrid) ClearSelection(u *gunim.UI) {
	g.runs, g.run, g.tap = nil, tileRun{}, tileTap{}
	g.selecting, g.said = false, 0
	u.Invalidate()
}

// pressTap arms a tap on tile i for a press that acts as it is let go: a finger's, any press while selecting, and the
// mouse's on the tile's check box. It reports whether it did.
func (g *TileGrid) pressTap(e input.PointerDown, i int, u *gunim.UI) bool {
	check := !e.Touch && !g.selecting && e.Mods == 0 && g.hover == i && g.checkRect(i, g.TileRect(i), g.th).
		Inset(geom.Uniform(-4)).Contains(e.Pos)
	switch {
	case g.selecting && !e.Mods.Has(input.ModShift):
	case e.Touch && !g.selecting && e.Clicks == 1:
	case check:
	case e.Touch && !g.selecting:
		// The second tap of a double tap opened the tile already with the first.
		return true
	default:
		return false
	}
	g.tap = tileTap{tile: i, armed: true, check: check}
	g.lift = tileLift{}
	u.Invalidate()
	return true
}

// tapped acts for a tap let go on its tile: it adds the tile or takes it away while selecting, starts selecting with
// it from its check box, and opens it otherwise.
func (g *TileGrid) tapped(t tileTap, u *gunim.UI) {
	switch {
	case g.selecting:
		// Taking the last one away ends selecting, in setRuns.
		g.toggle(t.tile, u)
	case t.check:
		g.startSelecting(u)
		g.toggle(t.tile, u)
	case g.OnActivate != nil:
		act(u, g, gunim.CuePress, g.OnActivate, t.tile)
	}
}

// holdToSelect starts selecting for a long press on tile i, selects it, and starts a run from it for the finger to
// drag.
func (g *TileGrid) holdToSelect(i int, u *gunim.UI) {
	g.tap = tileTap{}
	g.startSelecting(u)
	runs := g.runs
	if !hasRun(runs, i) {
		runs = addRun(slices.Clone(runs), i, i+1)
	}
	g.run = tileRun{active: true, from: i, base: slices.Clone(runs)}
	g.anchor = i
	g.setCursor(i, u)
	g.setRuns(runs, u)
	u.Invalidate()
}

// runTo selects the run from the tile the long press was on to the one at p, in the grid's space, with the tiles
// selected as it started. Over no tile the run stays as it was.
func (g *TileGrid) runTo(p geom.Point, u *gunim.UI) {
	j := g.at(p)
	if j < 0 {
		return
	}
	runs := addRun(slices.Clone(g.run.base), min(g.run.from, j), max(g.run.from, j)+1)
	g.setCursor(j, u)
	g.setRuns(runs, u)
}

// startSelecting starts selecting, for the user, and tells OnSelecting.
func (g *TileGrid) startSelecting(u *gunim.UI) {
	if g.selecting {
		return
	}
	g.selecting, g.said = true, 0
	act(u, g, gunim.CueOpen, g.OnSelecting, true)
	u.Invalidate()
}

// stopSelecting stops selecting, for the user, and tells OnSelecting.
func (g *TileGrid) stopSelecting(u *gunim.UI) {
	if !g.selecting {
		return
	}
	g.selecting, g.run, g.tap, g.said = false, tileRun{}, tileTap{}, 0
	act(u, g, gunim.CueClose, g.OnSelecting, false)
	u.Invalidate()
}

// endRun ends a finger's drag of a selection, as the tiles it was over change under it.
func (g *TileGrid) endRun() { g.run = tileRun{} }

// endSelecting stops selecting for a setter that let every tile go, without OnSelecting, as setters send nothing.
func (g *TileGrid) endSelecting() {
	if len(g.runs) == 0 {
		g.selecting, g.said = false, 0
	}
}

// back stops selecting for a phone's Back, letting every tile go.
func (g *TileGrid) back(u *gunim.UI) bool {
	if !g.selecting {
		return false
	}
	g.setCursor(-1, u)
	g.setRuns(nil, u)
	g.stopSelecting(u)
	return true
}

// checkRect returns where tile i's check box goes while selecting, for the tile drawn at tile: at the top left of its
// picture, [TileCheckInset] in.
func (g *TileGrid) checkRect(i int, tile geom.Rect, th *theme.Live) geom.Rect {
	if th == nil {
		return geom.Rect{}
	}
	pic := tile
	if g.Picture != nil {
		r, _ := g.Picture(i, tile.Size())
		pic = r.Add(tile.Min)
	}
	s, in := SelectCheckSize.Get(th), TileCheckInset.Get(th)
	return geom.Rc(pic.Min.X+in, pic.Min.Y+in, s, s)
}

// checkShown is how far the tile's check box shows: while selecting, and with the mouse on the tile under the
// pointer.
func (c *tileCell) checkShown() float32 {
	if c.g == nil || !c.g.TouchSelect {
		return 0
	}
	return max(c.g.checksIn.Value(), c.hot.Value())
}

// runsLen returns how many items runs hold.
func runsLen(runs [][2]int) int {
	n := 0
	for _, r := range runs {
		n += r[1] - r[0]
	}
	return n
}

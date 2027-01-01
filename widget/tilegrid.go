package widget

import (
	"image/color"
	"math"
	"slices"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// The tile grid's tokens.
var (
	TileGap     = theme.Length("tiles.gap", 8)
	TilePadding = theme.Length("tiles.padding", 14)
	TileRadius  = theme.Length("tiles.radius", 8)
	// TileSelected fills a tile selected, under it; unset, it is [RowSelect]. TileHover fills the tile under the
	// pointer; unset, it is [RowHover]. TileCursor is the ring inside the tile the keyboard is on, [FocusWidth]
	// wide, while the grid shows it has the keyboard; unset, it is [RowCursor].
	TileSelected = theme.Color("tiles.selected", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0x24})
	TileHover    = theme.Color("tiles.hover", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0x0f})
	TileCursor   = theme.Color("tiles.cursor", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0xff})
	// TileRing is the ring drawn over a tile selected, TileRingWidth wide: round its picture, outside it, where
	// [TileGrid.Picture] names one, and else inside the tile's edge. Unset, it is [Accent].
	TileRing      = theme.Color("tiles.ring", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0xff})
	TileRingWidth = theme.Length("tiles.ring.width", 2)
	// TileCheck fills the round check mark on a tile selected, with [TileGrid.Checks], and TileCheckInk draws
	// the tick on it. The mark is TileCheckSize across, TileCheckInset in from the top left of the picture, or
	// of the tile. Unset, TileCheck is [Accent] and TileCheckInk [CheckMark].
	TileCheck      = theme.Color("tiles.check", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0xff})
	TileCheckInk   = theme.Foreground("tiles.check.ink", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
	TileCheckSize  = theme.Length("tiles.check.size", 18)
	TileCheckInset = theme.Length("tiles.check.inset", 6)
	BandFill       = theme.Color("tiles.band", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0x2a})
	BandEdge       = theme.Color("tiles.band.edge", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0xd0})
	// TileMotion carries tiles to new places and sizes.
	TileMotion = theme.Spring("motion.tiles", anim.Spring{Response: 0.42, Damping: 0.78})
)

// TileGrid shows a long run of items as tiles of one size in rows, such as pictures in a folder, and scrolls
// through them. It builds only the tiles in view and a row beyond, so a hundred thousand items cost what the few
// dozen on screen do. With Aspect set it lays the tiles out in justified rows instead, each tile its own shape.
//
// It selects as a [DataGrid] with Multi does: a click, Ctrl and Shift with a click, the arrow keys in two
// directions, Page Up and Page Down, Home and End, and Ctrl+A. The arrows, Home and End with Ctrl move the keyboard
// and leave the selection as it is; Ctrl+Space then adds the tile the keyboard is on or takes it away, and Space adds it when it
// is not selected. A drag from empty space draws a band that selects
// the tiles it touches. When the tiles change size or the grid its width, the tiles spring to their new places.
//
// The tile under the pointer sits on [TileHover]. A tile selected sits on [TileSelected], with a ring of [TileRing]
// over it, and with Checks a check mark. A tile whose node is a [RowStater] learns whether it is selected, under the
// pointer and under the keyboard, to light its own caption. The grid shows it has the keyboard with one mark: a
// ring of [TileCursor] inside the tile the keyboard is on, and a [GroupRing] round the grid only while no tile has
// it. With SetEmpty, a node stands in the grid while it holds no tiles.
//
// With SetTop, a block of the page's own stands above the tiles and scrolls with them, as a folder's sort line
// and rows over its photos: the grid is the page's one scroll, and still builds only the tiles in view. TilesOffset
// reads where the view is, past the top of the tiles, and JumpToTilesOffset puts a page built again back there, its
// tiles where they were whatever the new block's height.
type TileGrid struct {
	scrolling

	// Tile builds the node that draws tile i, laid out at the tile's size.
	Tile func(i int) gunim.Node
	// The On callbacks run on the UI goroutine and may act in the window through u; a non-nil result is sent to
	// the application as the grid's intent.
	//
	// OnView reports the tiles built, when they change. It runs from the grid's layout, with the window's UI.
	OnView func(first, count int, u *gunim.UI) gunim.Intent
	// Index, when set, says what a tile is in a word or two, as its day or its month, for the tag beside the handle
	// of a grid with FastScroll while a finger holds it, or the mouse drags the bar. It is asked for the first tile
	// of the row at the top of the view, as the view moves while the thumb is held.
	Index func(i int) string
	// OnSelect reports the selection, as runs of tiles, and the tile the keyboard is on.
	OnSelect func(sel [][2]int, cursor int, u *gunim.UI) gunim.Intent
	// OnActivate reports a double click on a tile, or Enter, and with TouchSelect a finger's tap while not selecting.
	OnActivate func(i int, u *gunim.UI) gunim.Intent
	// OnSelecting reports, with TouchSelect, that the user started selecting or stopped, as to show a bar of what to
	// do with the tiles selected while selecting.
	OnSelecting func(on bool, u *gunim.UI) gunim.Intent
	// OnType, when set, turns the text typed at the grid into an intent, to find the tile it names: text typed close
	// together adds up, as [TypeAhead] gathers it, and [FindTyped] finds it.
	OnType func(text string, u *gunim.UI) gunim.Intent
	typed  TypeAhead
	// OnZoom, when set, takes Ctrl with the wheel over the grid, in notches up, from the window's zoom.
	OnZoom func(notches float32, u *gunim.UI) gunim.Intent
	// DragTiles, when set, lets the tiles selected be dragged, as [DataGrid.DragRows] does for rows.
	DragTiles func(sel [][2]int, at geom.Point) (data any, ghost gunim.Node, grab geom.Point)
	// OnDragEnd, when set, hears how a drag of the tiles ended.
	OnDragEnd func(e input.DragEnd, u *gunim.UI) gunim.Intent

	n int
	// Size is the size of each tile. Change it and the tiles spring to their new places and sizes. In justified
	// rows, with Aspect set, it is a tile's size at the rows' target height.
	Size geom.Size
	// Aspect, when set, lays the tiles out in justified rows, as a photo library does: each tile i as wide as Aspect(i)
	// times its picture's height, in rows of one height that each fill the grid's width exactly, between the
	// padding. Aspect gives a picture's width over its height; nought, less or NaN gives a tile Size's picture
	// shape, Size.W over Size.H less Caption. Aspects are kept between 1/20 and 20.
	//
	// A row gathers tiles at the target height, Size.H, until the next would pass the right edge, then shrinks to
	// take that tile too or grows to fill the width without it, whichever changes it less; a row of several tiles
	// stays between 0.6 and 1.5 times the target, and one that would grow further stops short of the right edge. A
	// tile too wide for a row alone takes a row alone, shrunk to fit. A group's last row is not stretched: it keeps
	// the target height, from the left. Each group, from SetGroups, starts a new row.
	//
	// The rows are laid out again only when what they depend on changes: the width, Size, Caption, the gap, the
	// padding, SetLen, SetGroups, Reorder, Rebuild or Reshape. Call Reshape when Aspect gives new answers, and the
	// tiles glide to their new places. Nil, the default, lays the tiles out in columns of Size, as before; setting
	// or clearing Aspect has the tiles spring from one layout to the other.
	//
	// In justified rows Up and Down go to the tile in the row above or below whose middle is nearest the tile's,
	// Left and Right to the tile before or after, and Page Up and Page Down by about a page of rows.
	Aspect func(i int) float32
	// Caption, in justified rows, is the height of a band under each tile's picture, such as for its name, that
	// is part of Size.H but not scaled with the row: a tile is as tall as its row's picture height plus Caption,
	// and as wide as Aspect times the picture height alone. Tile lays out its picture in the top of the tile and
	// its caption in the Caption tall band at the bottom. It does nothing to tiles of one size.
	Caption float32
	// Header builds the header of group k, from SetGroups, laid out across the grid HeaderHeight tall above the
	// group's first row. Zero HeaderHeight is 40. It is held to whole device pixels.
	Header       func(group int) gunim.Node
	HeaderHeight float32
	// StickyHeaders holds the header of the group at the top of the view there while its tiles scroll under it, on
	// [StickyFill], and the next group's header pushes it up and out. A tile the keys or JumpToTile bring into view
	// comes to rest under it, and a screen reader reads each header before its group's tiles.
	StickyHeaders bool
	// Picture, when set, names where tile i's picture lies in the tile, size big, and how round its corners are,
	// so the ring of a tile selected goes round the picture and its check mark sits on it.
	Picture func(i int, size geom.Size) (r geom.Rect, radius float32)
	// Checks shows a check mark on each tile selected, at the top left of its picture.
	Checks bool
	// TouchSelect works the grid as a phone's gallery does. A finger's tap opens a tile, through OnActivate, and a
	// long press starts selecting and selects its tile. A drag on from the long press selects the run of tiles from
	// there to the finger, across rows and groups, and scrolls the grid near its ends. While selecting, each tile
	// shows a round check box, [SelectCheckSize] across, and a tap or a click adds a tile or takes it away. Taking the
	// last one away, Escape and Back stop selecting. With the mouse, the check box shows on the tile under the
	// pointer, and a click on it starts selecting, as does a click with Ctrl or Shift that selects. A screen reader
	// hears how many are selected as that changes. Unset, a long press goes on to what holds the grid, as a right
	// click does.
	TouchSelect bool
	// PerRow, more than 0, lays the tiles out PerRow to a row, as a phone's photo page shows four, filling the
	// width between the padding exactly: the tiles' width comes from the grid's, Size's width is not used, and a
	// tile is as tall as its width times Size.H over Size.W, so a grid made with a square Size has square tiles. Each
	// column's edges, the padding and the gap fall on whole device pixels: the pixels left over go one each to
	// columns spread across the row, so the row ends at the padding with no seam, no column drops for rounding, and
	// the rows stand on the same pixels as they scroll. A width too narrow for PerRow tiles of a device pixel each,
	// with their gaps, lays out as many as it holds, one at the least. Zero lays out as many columns of Size as fit,
	// in the middle. It does nothing in justified rows, with Aspect set.
	PerRow int
	// Gap is the room between tiles and Padding the room round them all, for this grid alone, over the theme's
	// [TileGap] and [TilePadding] where they are set: theme.Fixed(0) for tiles edge to edge, as a phone's photo page
	// sets them, or theme.Fixed(2) for a hairline between them. Unset, they are the theme's.
	Gap, Padding theme.Token[float32]
	// Below is room under the last row, past Padding, that scrolls with the tiles, on whole device pixels: a page with
	// a floating button over its foot sets it to the button's height and the room round it, so the last row can
	// scroll out from under the button, while tiles edge to edge keep no Padding at their sides. Unset, there is none.
	Below theme.Token[float32]
	// Pace is how fast the tiles arrive and depart, from Arrive and Depart, and fade in and out, from Reorder, as a
	// multiple of their usual pace: 2 is twice as fast. Zero is 1.
	Pace float32

	// cols, left and step are the columns, the left edge of the first and the room from one tile to the next, as
	// last laid out.
	cols      int
	left, pad float32
	step      geom.Size
	live      map[int]*tileCell
	built     [2]int
	runs      [][2]int
	cursor    int
	anchor    int
	focused   bool
	cue       ringCue
	// keyed is set from when Ctrl moves the keyboard until a press of the pointer, and outlines the tile the
	// keyboard is on though the focus rings do not show.
	keyed      bool
	hover      int
	banding    bool
	bandFrom   geom.Point
	bandBase   [][2]int
	band       *anim.Rect
	bandIn     *anim.Float
	arrive     func(i int) (geom.Rect, bool)
	depart     func(i int) (geom.Rect, bool)
	departing  bool
	revealNext int
	moved      bool
	jumpRow    int
	// rebuild drops the tiles built at the next layout.
	rebuild bool
	// waitAt, less one, is the tile the keyboard waits at with no tile
	// selected, as SetGap puts it; 0 for none.
	waitAt int
	lift   tileLift
	// reorder is where each tile was, for the next layout to carry the tiles from there, as Reorder sets it; leaving
	// holds the tiles of items gone, fading out, and of items that moved out of view, gliding there.
	reorder []int
	leaving []*tileCell
	// lay is where the tiles go, as last laid out, and was where they went before a Reorder. groups is each
	// group's first tile, from SetGroups, regroup says they changed, and headers holds the headers built.
	lay, was tileLayout
	groups   []int
	regroup  bool
	headers  map[int]*headerCell
	// shapes counts the times the tiles may have changed their aspects, so that justified rows are laid out again.
	shapes int
	// empty stands in the grid while it holds no tiles, faded in by emptyIn; gone is the node it took over from,
	// for the next layout to drop.
	empty, gone gunim.Node
	emptyIn     *anim.Float
	// top is the block above the tiles, from SetTop, and topBuilt the node built for it, in the tree.
	top, topBuilt gunim.Node
	// tilesAt is where JumpToTilesOffset puts the view at the next layout, past the top of the tiles, while
	// tilesJump says it waits to.
	tilesAt   float32
	tilesJump bool
	laid      bool
	// selecting says the grid is selecting, with TouchSelect, and checksIn carries the check boxes in and out. run
	// is the drag after a long press, tap a tap on a tile waiting to be let go, and hook takes Back while selecting.
	// said is the count a screen reader heard last.
	selecting bool
	checksIn  *anim.Float
	run       tileRun
	tap       tileTap
	hook      *backHook
	said      int
	// stuck is the header held at the top, nil for none, and stuckK its group.
	stuck  *headerCell
	stuckK int
	stuckY float32
	// builtCells says this layout built tiles or headers, which stand after the children it began with.
	builtCells bool
	// layShapes is shapes as the rows of one size were last laid out.
	layShapes int
	// edges holds where the columns start with PerRow set, as perRowEdges makes them, kept to spare a slice a layout.
	edges []float32
}

// tileRun is a finger's drag after a long press, which selects the run of tiles from the one pressed, from, to the
// one under it, as well as base, the tiles selected as it started.
type tileRun struct {
	active bool
	from   int
	base   [][2]int
}

// tileTap is a press on a tile that acts as it is let go on it: it adds the tile or takes it away while selecting,
// starts selecting from its check box, and opens it as a finger's tap otherwise.
type tileTap struct {
	tile         int
	armed, check bool
}

// tileLift is a press on a tile that may become a drag of the tiles selected.
type tileLift struct {
	tile  int
	at    geom.Point
	mods  input.Mods
	armed bool
	// later leaves the selection's change to the release, and dragging says the press became a drag.
	later, dragging bool
}

// NewTileGrid returns an empty grid of tiles of size.
func NewTileGrid(size geom.Size) *TileGrid {
	g := &TileGrid{scrolling: newScrolling(), Size: size, live: map[int]*tileCell{}, headers: map[int]*headerCell{},
		cursor: -1, anchor: -1, hover: -1, band: anim.NewRect(geom.Rect{}), bandIn: anim.NewFloat(0), revealNext: -1,
		jumpRow: -1, emptyIn: anim.NewFloat(0), checksIn: anim.NewFloat(0)}
	g.claims = g.barClaims
	g.tagOf = g.indexAt
	return g
}

// barClaims reports whether the bar takes the pointer at p, by a finger or not: where the bar takes it in any view
// that scrolls; over the block above the tiles, whose presses are its own, only a finger on the thumb.
func (g *TileGrid) barClaims(p geom.Point, finger bool) bool {
	if p.Y+g.offset.Value() < g.lay.lead {
		// Over the block, the thumb alone takes a finger: a handle is a target aimed at, wherever it stands.
		return finger && g.barTakes(p, true)
	}
	return g.barTakes(p, finger)
}

// indexAt is what Index says of the first tile of the row at offset at, or "".
func (g *TileGrid) indexAt(at float32) string {
	if g.Index == nil || g.n == 0 || !g.lay.laid() {
		return ""
	}
	r, _ := g.lay.rowAt(at)
	if i := g.lay.rowFirst(r); i >= 0 && i < g.n {
		return g.Index(i)
	}
	return ""
}

// Len returns how many tiles the grid holds.
func (g *TileGrid) Len() int { return g.n }

// SetLen makes the grid hold n tiles, keeping the selection that is still inside. A finger dragging a selection
// stops there, and selecting ends where no tile it held is left.
func (g *TileGrid) SetLen(n int, u *gunim.UI) {
	g.n = max(0, n)
	g.shapes++
	had := len(g.runs) > 0
	g.runs = clipRuns(g.runs, g.n)
	g.endRun()
	if g.tap.tile >= g.n {
		g.tap = tileTap{}
	}
	if had && len(g.runs) == 0 {
		g.endSelecting()
	}
	if g.cursor >= g.n {
		g.cursor = -1
	}
	if g.anchor >= g.n {
		g.anchor = -1
	}
	u.Invalidate()
}

// Rebuild drops every tile built, for a new set of items in the same grid, such as another folder's pictures: the
// next layout builds those in view anew from Tile, and tells OnView again. Pair it with Arrive for the new tiles to
// come in, and with Depart before it for the old ones to leave first.
func (g *TileGrid) Rebuild(u *gunim.UI) {
	// The tiles are other items now: a finger's drag or tap on one stops.
	g.endRun()
	g.tap = tileTap{}
	g.rebuild = true
	g.shapes++
	u.Invalidate()
}

// Reorder shows the items in a new order, some of them gone and others new, as a sort or a filter of them changes:
// from[j] is where item j was before, or -1 for an item new to the grid. The tiles of items that stay glide from
// where they were to their new places, those of items gone fade out where they are, and those of new items fade in
// at theirs as the others make room. The grid then holds len(from) tiles, tells OnView again, and lets the
// selection go, ending a finger's drag and selecting. Tile builds the new items' tiles; the tiles that stay are kept, so the application must know them
// by their new places.
func (g *TileGrid) Reorder(from []int, u *gunim.UI) {
	if g.reorder != nil {
		// A reorder not laid out yet: from is over its order, so each item
		// is carried back to where it was at the last layout.
		composed := make([]int, len(from))
		for j, i := range from {
			composed[j] = -1
			if i >= 0 && i < len(g.reorder) {
				composed[j] = g.reorder[i]
			}
		}
		g.reorder = composed
	} else {
		g.reorder, g.was = slices.Clone(from), g.lay
	}
	if g.reorder == nil {
		g.reorder = []int{}
	}
	g.n = len(from)
	g.shapes++
	g.runs, g.cursor, g.anchor, g.hover = nil, -1, -1, -1
	g.endRun()
	g.tap = tileTap{}
	g.endSelecting()
	g.built = [2]int{}
	u.Invalidate()
}

// JumpToTile puts the row of tile i at the top of the view at once, as near as the end allows.
func (g *TileGrid) JumpToTile(i int, u *gunim.UI) {
	g.jumpRow = i
	u.Invalidate()
}

// Built returns how many tiles are built right now.
func (g *TileGrid) Built() int { return len(g.live) }

// Columns returns how many tiles each row held at the last layout, or 0 in justified rows, with Aspect set, where
// each row holds as many as fit.
func (g *TileGrid) Columns() int { return g.cols }

// Selected returns the runs of tiles selected and the tile the keyboard is on, or -1.
func (g *TileGrid) Selected() (sel [][2]int, cursor int) { return slices.Clone(g.runs), g.cursor }

// IsSelected reports whether tile i is selected.
func (g *TileGrid) IsSelected(i int) bool { return hasRun(g.runs, i) }

// SetSelected selects runs, with the keyboard on cursor, without telling OnSelect. Letting every tile go ends
// selecting, without OnSelecting. Call it from a view's update function.
func (g *TileGrid) SetSelected(runs [][2]int, cursor int, u *gunim.UI) {
	had := len(g.runs) > 0
	g.runs = clipRuns(slices.Clone(runs), g.n)
	if had && len(g.runs) == 0 {
		g.endRun()
		g.endSelecting()
	}
	g.cursor = cursor
	if cursor >= g.n {
		g.cursor = -1
	}
	// As in [DataGrid.SetSelectedRows], the selection sent again keeps
	// the tile Shift extends from.
	if !anchorsRuns(g.anchor, g.cursor, g.runs) {
		g.anchor = g.cursor
	}
	u.Invalidate()
}

// SetGap puts the keyboard, while no tile is selected, at tile i, which
// has taken the place of a tile taken away: Right goes to tile i, and the
// other arrows from its place, as they would have from the tile gone. -1
// takes it away, and so does any tile selected.
func (g *TileGrid) SetGap(i int) {
	g.waitAt = 0
	if i >= 0 {
		g.waitAt = i + 1
	}
}

// ShowTile scrolls tile i into view, at the next layout.
func (g *TileGrid) ShowTile(i int, u *gunim.UI) {
	g.revealNext = i
	u.Invalidate()
}

// TileRect returns where tile i is drawn, in the grid's own space: where it is on its way while the tiles spring
// to new places, and its place for a tile not built.
func (g *TileGrid) TileRect(i int) geom.Rect {
	r := g.target(i)
	if tc, ok := g.live[i]; ok {
		r = tc.rect()
	}
	return r.Add(geom.Pt(0, -g.offset.Value()))
}

// Arrive has the tiles of the next layout fly in, one after another, each from the place from gives it in the
// grid's space, or grow in where from gives none.
func (g *TileGrid) Arrive(from func(i int) (geom.Rect, bool), u *gunim.UI) {
	g.arrive, g.depart, g.departing = from, nil, false
	u.Invalidate()
}

// Depart has the tiles built fly to the places to gives them in the grid's space, fading as they go; the grid
// builds no more until Arrive. Departed reports when they have got there.
func (g *TileGrid) Depart(to func(i int) (geom.Rect, bool), u *gunim.UI) {
	g.depart, g.departing, g.arrive = to, true, nil
	u.Invalidate()
}

// Departed reports whether the tiles sent off by Depart have all arrived.
func (g *TileGrid) Departed() bool {
	if !g.departing {
		return false
	}
	for _, c := range g.live {
		if c.moving() {
			return false
		}
	}
	return g.depart == nil
}

// Focusable implements [gunim.Focusable].
func (g *TileGrid) Focusable() bool { return !g.departing }

// ZoomsWithWheel implements [gunim.WheelZoomer].
func (g *TileGrid) ZoomsWithWheel() bool { return g.OnZoom != nil }

// DragHeld implements [gunim.DragHolder]: a band held near an edge scrolls the grid.
func (g *TileGrid) DragHeld() bool { return g.banding || g.run.active }

// EdgeScroll implements [gunim.EdgeScroller].
func (g *TileGrid) EdgeScroll(p geom.Point, dt time.Duration, u *gunim.UI) geom.Point {
	return g.edgeScroll(p, dt, u)
}

// Reveal implements [gunim.Revealer].
func (g *TileGrid) Reveal(r geom.Rect, u *gunim.UI) { g.reveal(g.underHeld(r, u), u) }

// Step implements [gunim.Animator].
func (g *TileGrid) Step(dt time.Duration) bool {
	a := g.scrolling.Step(dt)
	b := g.band.Step(dt)
	c := g.bandIn.Step(dt)
	d := g.emptyIn.Step(dt)
	e := g.checksIn.Step(dt)
	return a || b || c || d || e
}

// SetEmpty has n stand in the grid while it holds no tiles, centred in it, or nil for none. It fades in as the
// grid empties, and out as tiles come.
func (g *TileGrid) SetEmpty(n gunim.Node, u *gunim.UI) {
	if n == g.empty {
		return
	}
	if g.gone == nil {
		g.gone = g.empty
	}
	g.empty = n
	u.Invalidate()
}

// SetTop has n stand above the tiles, across the grid's whole width and as tall as it lays out, scrolling with them,
// or nil for none. It is laid out on every layout of the grid, so a block that grows or shrinks moves the tiles with
// it at once; where it is out of view above, the view moves with it, so what shows stays still. Its presses are its
// own: the grid starts no band over it, nor takes the selection away. A screen reader reads it before the tiles.
// A new n takes the place of the one before at once, for a page built again on each change of its state.
func (g *TileGrid) SetTop(n gunim.Node, u *gunim.UI) {
	if n == g.top {
		return
	}
	g.top = n
	u.Invalidate()
}

// Top returns the block above the tiles, from SetTop.
func (g *TileGrid) Top() gunim.Node { return g.top }

// TilesOffset returns how far the view is scrolled past the top of the tiles, under the block above them: less than
// nought while the block shows.
func (g *TileGrid) TilesOffset() float32 { return g.offset.Value() - g.lay.lead }

// JumpToTilesOffset puts the view y past the top of the tiles at once, at the next layout, once the block above them
// has been laid out, as TilesOffset read it: a page built again whose block has grown or shrunk keeps its tiles where
// they were. Less than nought shows that much of the block.
func (g *TileGrid) JumpToTilesOffset(y float32) { g.tilesAt, g.tilesJump = y, true }

// target returns where tile i belongs, in the content's space, as last laid out.
func (g *TileGrid) target(i int) geom.Rect { return g.lay.target(i) }

// TileAt returns the tile drawn at p, in the grid's own space, or -1 for none.
func (g *TileGrid) TileAt(p geom.Point) int { return g.at(p) }

// at returns the tile drawn at p, in the grid's space, or -1 over empty space. While the tiles spring to new places,
// or fly in, a tile is found where it is drawn now.
func (g *TileGrid) at(p geom.Point) int {
	if g.onStuck(p) {
		return -1
	}
	// Where two tiles cross on their way, the later one is found.
	in, hit := p.Add(geom.Pt(0, g.offset.Value())), -1
	for i, tc := range g.live {
		if i > hit && tc.fade.Value() > 0.001 && tc.rect().Contains(in) {
			hit = i
		}
	}
	if hit >= 0 {
		return hit
	}
	// A tile not built is where its place is; one built and drawn elsewhere is not here.
	if i := g.placeAt(p); i >= 0 && g.live[i] == nil {
		return i
	}
	return -1
}

// placeAt returns the tile whose place is at p, in the grid's space, or -1.
func (g *TileGrid) placeAt(p geom.Point) int {
	l := g.lay
	if !l.laid() || l.just == nil && (l.step.W <= 0 || l.step.H <= 0) {
		return -1
	}
	r, in := l.rowAt(p.Y + g.offset.Value())
	if !in {
		return -1
	}
	return l.atX(r, p.X)
}

// inBand returns the runs of tiles band touches, in the content's space.
func (g *TileGrid) inBand(band geom.Rect) [][2]int {
	l := g.lay
	if !l.laid() || g.n == 0 {
		return nil
	}
	row := func(y float32, end bool) int {
		r, _ := l.rowAt(y)
		top := l.rowY(r)
		if end {
			// Above a row, in its gap or its group's header, the band has not reached it.
			if y < top {
				r--
			}
			return r
		}
		// Past a row's tiles, into the gap, the band has not reached the next.
		if y > top+l.rowH(r) {
			r++
		}
		return max(0, r)
	}
	r0, r1 := row(band.Min.Y, false), min(row(band.Max.Y, true), l.rows()-1)
	var runs [][2]int
	for r := r0; r <= r1; r++ {
		if a, b := l.touched(r, band.Min.X, band.Max.X); a < b {
			runs = addRun(runs, a, b)
		}
	}
	return runs
}

// KeepsKey implements [gunim.KeyKeeper]: a Space while a search is under way goes into it.
func (g *TileGrid) KeepsKey(e input.KeyPress, u *gunim.UI) bool { return g.typed.keeps(e, u, g.OnType) }

// Handle implements [gunim.Handler].
func (g *TileGrid) Handle(e input.Event, u *gunim.UI) bool {
	if g.barEvent(e, u) {
		return true
	}
	if g.typed.take(e, u, g, g.OnType) {
		return true
	}
	switch e := e.(type) {
	case input.FocusGained:
		g.focused = true
		u.Invalidate()
		return true
	case input.FocusRing:
		g.cue.follow(e)
		u.Invalidate()
		return true
	case input.FocusLost:
		g.focused = false
		u.Invalidate()
		return true
	case input.Scroll:
		if e.Mods.Has(input.ModControl) && g.OnZoom != nil {
			send(u, g, g.OnZoom(e.Turns().Y, u))
			return true
		}
		return g.handle(e, u)
	case input.PointerDown:
		g.keyed = false
		return g.press(e, u)
	case input.PointerMove:
		if g.run.active {
			g.runTo(e.Pos, u)
			return true
		}
		if g.banding {
			g.drawBand(e.Pos, u)
			return true
		}
		if l := g.lift; l.armed && !l.dragging {
			if d := e.Pos.Sub(l.at); d.X*d.X+d.Y*d.Y >= pickUp*pickUp && g.IsSelected(l.tile) {
				g.startDrag(u)
			}
			return true
		}
		i := g.at(e.Pos)
		if g.ybar.on {
			i = -1
		}
		if i != g.hover {
			g.hover = i
			u.Invalidate()
		}
		return false
	case input.PointerUp:
		if g.run.active && e.Button == input.ButtonSecondary {
			g.run = tileRun{}
			u.Invalidate()
			return true
		}
		if g.tap.armed && e.Button == input.ButtonPrimary {
			t := g.tap
			g.tap = tileTap{}
			if g.at(e.Pos) == t.tile {
				g.tapped(t, u)
			}
			return true
		}
		if g.lift.armed {
			l := g.lift
			g.lift = tileLift{}
			if l.later && !l.dragging && !away(e.Pos) {
				g.pick(l.tile, l.mods, u)
			}
			return true
		}
		if !g.banding {
			return false
		}
		g.banding = false
		g.bandIn.Animate(0, Settle.Get(u.Theme()))
		u.Invalidate()
		return true
	case input.PointerLeave:
		if g.hover >= 0 && !g.banding {
			g.hover = -1
			u.Invalidate()
		}
		return false
	case input.DragEnd:
		g.lift = tileLift{}
		if g.OnDragEnd != nil {
			if in := g.OnDragEnd(e, u); in != nil {
				u.Send(g, in)
			}
		}
		return true
	case input.KeyPress:
		return g.key(e, u)
	}
	return false
}

// startDrag drags the tiles selected, for a press that moved far enough.
func (g *TileGrid) startDrag(u *gunim.UI) {
	data, ghost, grab := g.DragTiles(slices.Clone(g.runs), g.lift.at)
	if data == nil {
		g.lift = tileLift{}
		return
	}
	g.lift.dragging, g.lift.later = true, false
	u.StartDrag(g, data, ghost, grab)
}

func (g *TileGrid) press(e input.PointerDown, u *gunim.UI) bool {
	if g.onStuck(e.Pos) || e.Pos.Y+g.offset.Value() < g.lay.lead {
		// The header held at the top takes its own presses, as does the block above the tiles.
		return false
	}
	i := g.at(e.Pos)
	if e.Button == input.ButtonSecondary {
		if g.TouchSelect && e.Touch && i >= 0 && !g.departing {
			g.holdToSelect(i, u)
			return true
		}
		// A context menu around the grid acts on the tile pressed.
		if i >= 0 && !g.IsSelected(i) {
			g.pick(i, 0, u)
		}
		return false
	}
	if e.Button != input.ButtonPrimary || g.departing {
		return false
	}
	if g.TouchSelect && i >= 0 && g.pressTap(e, i, u) {
		return true
	}
	mods := e.Mods
	if g.selecting && mods.Has(input.ModShift) {
		// While selecting, Shift adds the run to the tiles selected.
		mods |= input.ModControl
	}
	if i < 0 {
		ctrl := e.Mods.Has(input.ModControl) || e.Mods.Has(input.ModShift) || g.selecting
		g.bandBase = nil
		if ctrl {
			g.bandBase = slices.Clone(g.runs)
		} else {
			g.setCursor(-1, u)
			g.setRuns(nil, u)
		}
		g.banding = true
		g.bandFrom = e.Pos.Add(geom.Pt(0, g.offset.Value()))
		g.band.Jump(geom.Rect{Min: g.bandFrom, Max: g.bandFrom})
		g.bandIn.Animate(1, Quick.Get(u.Theme()))
		u.Invalidate()
		return true
	}
	if e.Clicks == 2 {
		if g.OnActivate != nil {
			act(u, g, gunim.CuePress, g.OnActivate, i)
		}
		return true
	}
	if g.DragTiles != nil {
		// A press on a tile selected may start a drag of the selection, so the release changes the selection instead
		g.lift = tileLift{tile: i, at: e.Pos, mods: mods, armed: true}
		if g.IsSelected(i) && !e.Mods.Has(input.ModShift) {
			g.lift.later = true
			return true
		}
	}
	g.pick(i, mods, u)
	return true
}

// drawBand stretches the band to p, in the grid's space, and selects what it touches.
func (g *TileGrid) drawBand(p geom.Point, u *gunim.UI) {
	to := p.Add(geom.Pt(0, g.offset.Value()))
	r := geom.Rect{Min: g.bandFrom, Max: to}.Normalized()
	g.band.Animate(r, Caret.Get(u.Theme()))
	runs := slices.Clone(g.bandBase)
	for _, run := range g.inBand(r) {
		runs = addRun(runs, run[0], run[1])
	}
	if len(runs) == 0 {
		runs = nil
	}
	g.setRuns(runs, u)
	u.Invalidate()
}

// TakesEscape implements [gunim.EscapeTaker]: while Escape lets go of a selection.
func (g *TileGrid) TakesEscape(*gunim.UI) bool {
	return g.cursor >= 0 || len(g.runs) > 0 || g.selecting
}

func (g *TileGrid) key(e input.KeyPress, u *gunim.UI) bool {
	if e.Mods.Has(input.ModAlt) {
		return false
	}
	if e.Mods.Has(input.ModControl) {
		if e.Key == input.KeyA && e.Mods == input.ModControl && g.n > 0 {
			g.setRuns([][2]int{{0, g.n}}, u)
			return true
		}
		if e.Mods == input.ModControl {
			return g.cursorKey(e, u)
		}
		return false
	}
	if e.Key == input.KeySpace && e.Mods == 0 && g.cursor >= 0 && !hasRun(g.runs, g.cursor) {
		// Space selects the tile the keyboard was moved to with Ctrl, once however long it is held.
		g.keyed = true
		g.typed.tookSpace()
		if !e.Repeat {
			g.toggle(g.cursor, u)
		}
		return true
	}
	at, gap := g.keyFrom()
	to, moves := g.keyTo(e.Key, at, gap)
	switch {
	case moves:
	case e.Key == input.KeyEnter, e.Key == input.KeyKPEnter:
		if g.cursor < 0 || g.OnActivate == nil {
			return false
		}
		// Held down, the key opens the tile once.
		if !e.Repeat {
			act(u, g, gunim.CuePress, g.OnActivate, g.cursor)
		}
		return true
	case e.Key == input.KeyEscape:
		if !g.TakesEscape(u) {
			return false
		}
		g.setCursor(-1, u)
		g.setRuns(nil, u)
		g.stopSelecting(u)
		return true
	default:
		return false
	}
	if g.n == 0 {
		return true
	}
	g.setCursor(to, u)
	if e.Mods.Has(input.ModShift) {
		if g.anchor < 0 && gap {
			g.anchor = to
		} else if g.anchor < 0 {
			g.anchor = max(at, 0)
		}
		g.setRuns([][2]int{{min(g.anchor, to), max(g.anchor, to) + 1}}, u)
	} else {
		g.anchor = to
		g.setRuns([][2]int{{to, to + 1}}, u)
	}
	g.revealNext = to
	u.Invalidate()
	return true
}

// keyFrom returns the tile a key that moves the keyboard moves from, -1 for none, and whether that is the gap where
// a tile was taken away.
func (g *TileGrid) keyFrom() (at int, gap bool) {
	at = g.cursor
	gap = at < 0 && g.waitAt > 0 && g.waitAt-1 <= g.n
	if gap {
		at = min(g.waitAt-1, g.n-1)
		// Shift selects from the tile the keys reach.
		g.anchor = -1
	}
	return at, gap
}

// keyTo returns the tile key k moves the keyboard to from at, inside the tiles, and false for a key that does not
// move it.
func (g *TileGrid) keyTo(k input.Key, at int, gap bool) (int, bool) {
	l := g.lay
	pageRows := max(1, int(g.viewport/max(l.rowStep(), 1)))
	// rowsBy is the tile rows away from the keyboard's, no further than the first or last row.
	rowsBy := func(d int) int {
		if at < 0 || l.rows() == 0 {
			return 0
		}
		return l.rowsAway(at, d)
	}
	var to int
	switch k {
	case input.KeyLeft:
		to = at - 1
	case input.KeyRight:
		to = at + 1
		if gap {
			to = g.waitAt - 1
		}
	case input.KeyUp:
		to = rowsBy(-1)
	case input.KeyDown:
		to = rowsBy(1)
	case input.KeyPageUp:
		to = rowsBy(-pageRows)
	case input.KeyPageDown:
		to = rowsBy(pageRows)
	case input.KeyHome:
		to = 0
	case input.KeyEnd:
		to = g.n - 1
	default:
		return 0, false
	}
	if at < 0 {
		to = 0
	}
	return min(max(to, 0), max(g.n-1, 0)), true
}

// cursorKey works a key pressed with Ctrl alone: an arrow, Home or End moves the keyboard and leaves the tiles
// selected as they are, and Space adds the tile it is on to the selection or takes it away.
func (g *TileGrid) cursorKey(e input.KeyPress, u *gunim.UI) bool {
	if e.Key == input.KeySpace {
		if g.cursor < 0 {
			return false
		}
		g.keyed = true
		if !e.Repeat {
			g.toggle(g.cursor, u)
		}
		return true
	}
	if e.Key == input.KeyPageUp || e.Key == input.KeyPageDown || g.n == 0 {
		// Ctrl+Page Up and Down are left to the keys around the grid, which switch tabs with them.
		return false
	}
	at, gap := g.keyFrom()
	to, ok := g.keyTo(e.Key, at, gap)
	if !ok {
		return false
	}
	g.keyed = true
	g.setCursor(to, u)
	// The selection is the same: this tells OnSelect the keyboard moved.
	g.setRuns(g.runs, u)
	g.revealNext = to
	u.Invalidate()
	return true
}

// toggle adds tile i to the selection or takes it away, as Ctrl with a click does, and puts the keyboard on it.
func (g *TileGrid) toggle(i int, u *gunim.UI) {
	g.setCursor(i, u)
	g.anchor = i
	if hasRun(g.runs, i) {
		g.setRuns(removeRun(g.runs, i), u)
	} else {
		g.setRuns(addRun(slices.Clone(g.runs), i, i+1), u)
	}
	g.revealNext = i
	u.Invalidate()
}

// pick changes the selection for a click on tile i.
func (g *TileGrid) pick(i int, mods input.Mods, u *gunim.UI) {
	g.setCursor(i, u)
	switch {
	case mods.Has(input.ModShift):
		if g.anchor < 0 {
			g.anchor = i
		}
		from, to := min(g.anchor, i), max(g.anchor, i)+1
		if mods.Has(input.ModControl) {
			g.setRuns(addRun(slices.Clone(g.runs), from, to), u)
		} else {
			g.setRuns([][2]int{{from, to}}, u)
		}
	case mods.Has(input.ModControl):
		g.anchor = i
		if hasRun(g.runs, i) {
			g.setRuns(removeRun(g.runs, i), u)
		} else {
			g.setRuns(addRun(slices.Clone(g.runs), i, i+1), u)
		}
	default:
		g.anchor = i
		g.setRuns([][2]int{{i, i + 1}}, u)
	}
	if g.TouchSelect && (mods.Has(input.ModControl) || mods.Has(input.ModShift)) && len(g.runs) > 0 {
		g.startSelecting(u)
	}
	u.Invalidate()
}

// setCursor puts the keyboard on tile i; the setRuns that follows tells OnSelect.
func (g *TileGrid) setCursor(i int, _ *gunim.UI) {
	if i >= 0 {
		g.waitAt = 0
	}
	if i != g.cursor {
		g.cursor, g.moved = i, true
	}
}

// setRuns selects runs, and tells OnSelect when that or the cursor changed.
func (g *TileGrid) setRuns(runs [][2]int, u *gunim.UI) {
	if slices.Equal(runs, g.runs) && !g.moved {
		return
	}
	had := len(g.runs) > 0
	g.runs, g.moved = runs, false
	if g.selecting && len(runs) > 0 {
		sayCount(u, runsLen(g.runs), &g.said)
	}
	if g.OnSelect != nil {
		send(u, g, g.OnSelect(slices.Clone(g.runs), g.cursor, u))
	}
	if g.selecting && had && len(runs) == 0 {
		// The last one let go, however: selecting ends.
		g.stopSelecting(u)
	}
	u.Invalidate()
}

// Layout implements [gunim.Node].
func (g *TileGrid) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	keys := holdsKeys(f.UI(), g)
	g.builtCells = false
	own := c.Max
	th := f.Theme
	g.th, g.viewport = th, own.H
	gap, pad := lengthOr(g.Gap, TileGap, th), lengthOr(g.Padding, TilePadding, th)
	size := g.Size
	var xs []float32
	if g.PerRow > 0 && g.Aspect == nil {
		xs, size, gap, pad = g.perRowEdges(own.W, gap, pad, f.Scale)
	}
	motion := TileMotion.Get(th)
	lead, topKid := g.layTop(own.W, f.Scale, kids)
	// A grid put somewhere before its first layout, as a page built again, shows its headers there at once.
	putBack := g.jumped || g.jumpRow >= 0 || g.tilesJump

	old := g.lay
	g.pad = pad
	g.step = geom.Sz(size.W+gap, size.H+gap)
	head := g.HeaderHeight
	if head <= 0 {
		head = 40
	}
	// On device pixels, so the rows under a header stand on whole pixels.
	head = onPixels(head, f.Scale)
	regrouped := g.regroup
	if g.Aspect != nil {
		g.cols, g.left = 0, pad
		key := rowsKey{n: g.n, shapes: g.shapes, width: own.W - 2*pad, pad: pad, gap: gap, head: head,
			caption: g.Caption, size: g.Size, starts: g.groups}
		if old.just == nil || !old.just.key.same(key) {
			key.starts = slices.Clone(key.starts)
			g.lay = newJustifiedLayout(key, g.Aspect)
		}
	} else {
		g.cols = max(1, int((own.W-2*pad+gap)/g.step.W))
		g.left = max(pad, (own.W-float32(g.cols)*g.step.W+gap)/2)
		if xs != nil {
			g.cols, g.left = len(xs)-1, pad
		}
		// The rows of many groups take time in their count to lay out: they are laid out again only as what they
		// depend on changes.
		if !old.laid() || old.just != nil || regrouped || g.layShapes != g.shapes || old.n != g.n || old.cols != g.cols ||
			old.left != g.left || old.pad != pad || old.gap != gap || old.step != g.step || old.size != size ||
			old.head != head && len(g.groups) > 0 || !slices.Equal(old.xs, xs) {
			g.lay = newTileLayout(g.n, g.cols, g.left, g.pad, gap, g.step, size, g.groups, head)
			if xs != nil {
				g.lay.xs = slices.Clone(xs)
				g.lay.span = xs[len(xs)-1] - gap - xs[0]
			}
			g.layShapes = g.shapes
		}
	}
	g.lay.lead = lead
	if d := lead - old.lead; old.laid() && d != 0 {
		g.moveLead(old.lead, d)
		old.lead = lead
	}
	if g.tilesJump {
		g.tilesJump = false
		g.jumpToY(max(0, lead+g.tilesAt))
	}
	content := g.lay.content(gap) + max(onPixels(g.Below.GetOr(th, 0), f.Scale), 0)
	relaid := old.laid() && (!old.same(g.lay) || regrouped)
	if relaid && g.reorder == nil {
		g.hold(old)
	}
	if i := min(g.jumpRow, g.n-1); i >= 0 {
		y := g.target(i).Min.Y - pad
		if r, c := g.lay.rowCol(i); r == 0 && g.lay.lead > 0 {
			// The first row shows the block above the tiles too, and the first header.
			y = 0
		} else if c == 0 && r == g.lay.rowBase[g.lay.groupOf(i)] {
			// The first row of a group shows its header too.
			y -= g.lay.head
		} else if g.sticks() {
			// The header held at the top would cover it: it comes to rest under it.
			y = g.target(i).Min.Y - gap - g.lay.head
		}
		g.jumpToY(max(0, y))
	}
	g.jumpRow = -1
	g.fit(max(content, 0), own, f)
	if i := g.revealNext; i >= 0 && i < g.n {
		g.revealNext = -1
		r := g.target(i)
		under := float32(0)
		if g.sticks() {
			under = g.lay.head
		}
		top := r.Min.Y - gap - under
		if row, _ := g.lay.rowCol(i); row == 0 && g.lay.lead > 0 {
			// The first row brings the block above the tiles into view with it, and the first header.
			top = 0
		}
		switch at := g.offset.Value(); {
		case top < at:
			g.ScrollTo(top, Quick.Get(th))
		case r.Max.Y+gap > at+own.H:
			g.ScrollTo(r.Max.Y+gap-own.H, Quick.Get(th))
		}
	}

	children := make(map[*tileCell]gunim.Child, kids.Len())
	var empty *gunim.Child
	for kid := range kids.All {
		switch n := kid.Node(); {
		case n == g.gone && n != g.empty:
			kids.Drop(n)
		case n == g.empty:
			found := kid
			empty = &found
		default:
			if tc, ok := n.(*tileCell); ok {
				children[tc] = kid
			}
		}
	}
	g.gone = nil
	g.checksIn.Animate(oneIf(g.selecting), Quick.Get(th))
	if !g.laid {
		g.checksIn.Jump(g.checksIn.Target())
	}
	if g.hook == nil && g.selecting {
		g.hook = &backHook{back: g.back}
	}
	if g.hook != nil {
		holdHook(g.hook, g.selecting, kids)
	}
	g.layEmpty(empty, own, kids, th)
	for i, tc := range g.live {
		if _, ok := children[tc]; !ok {
			delete(g.live, i)
		}
	}
	if g.rebuild {
		g.rebuild = false
		for i, tc := range g.live {
			kids.Drop(tc)
			delete(g.live, i)
			delete(children, tc)
		}
		for _, tc := range g.leaving {
			kids.Drop(tc)
			delete(children, tc)
		}
		g.leaving = nil
		g.built = [2]int{}
		g.depart, g.departing = nil, false
		g.regroup = true
	}
	offset := g.offset.Value()
	first, last := 0, -1
	if g.n > 0 && g.lay.rows() > 0 {
		r0, _ := g.lay.rowAt(offset)
		r1, _ := g.lay.rowAt(offset + own.H)
		first = g.lay.rowFirst(max(0, r0-1))
		last = g.lay.rowLast(min(g.lay.rows()-1, r1+2))
	}
	// What scrolls is placed by whole device pixels; which rows are in
	// view goes by the offset itself.
	placed := onPixels(offset, f.Scale)
	if g.topBuilt != nil {
		topKid.Place(geom.Pt(0, -placed))
	}
	g.placeHeaders(first, last, placed, !old.laid() && putBack && g.arrive == nil, kids, motion, Settle.Get(th))
	from := g.reorder
	g.reorder = nil
	if from != nil {
		g.reordered(from, first, last, th)
	}
	g.placeLeaving(children, placed, kids)
	if !g.departing {
		for i, tc := range g.live {
			if i < first || i > last {
				kids.Drop(tc)
				delete(g.live, i)
			}
		}
	}
	arrive := g.arrive
	g.arrive = nil
	var order int
	place := func(i int, tc *tileCell) {
		kid := children[tc]
		to := g.target(i)
		switch {
		case g.departing:
			if g.depart != nil {
				tc.fade.Animate(0, g.pacedSpring(Settle.Get(th)))
				if r, ok := g.depart(i); ok {
					tc.moveTo(r.Add(geom.Pt(0, offset)), g.pacedSpring(motion))
				}
			}
		case tc.wait <= 0:
			m, settle := motion, Settle.Get(th)
			if tc.paced {
				m, settle = g.pacedSpring(m), g.pacedSpring(settle)
			}
			tc.moveTo(to, m)
			tc.fade.Animate(1, settle)
			if !tc.moving() {
				tc.paced = false
			}
		}
		tc.g, tc.i = g, i
		tc.selected = hasRun(g.runs, i)
		tc.sel.Animate(oneIf(tc.selected), Quick.Get(th))
		tc.hot.Animate(oneIf(i == g.hover && !g.banding), Quick.Get(th))
		tc.cursor = (g.cue.on || g.keyed) && i == g.cursor
		tc.cur.Animate(oneIf(tc.cursor), Quick.Get(th))
		tc.tell(RowState{Selected: tc.selected, Hot: i == g.hover && !g.banding, Cursor: tc.cursor, Focused: keys})
		r := tc.rect()
		kid.Layout(gunim.Tight(geom.Sz(max(r.Size().W, 0), max(r.Size().H, 0))))
		kid.Place(geom.Pt(r.Min.X, r.Min.Y-placed))
		order++
	}
	if g.departing {
		for i, tc := range g.live {
			place(i, tc)
		}
		if g.depart != nil {
			// The flight is set once; the tiles carry on to where they were sent.
			g.depart = nil
		}
	} else {
		for i := first; i <= last; i++ {
			tc, ok := g.live[i]
			if !ok {
				if g.Tile == nil {
					continue
				}
				tc = newTileCell(g.Tile(i))
				tc.jump(g.target(i))
				switch {
				case from != nil && i < len(from) && from[i] >= 0 && from[i] < g.was.n:
					// It comes from where it was, out of view.
					tc.jump(g.was.target(from[i]))
				case from != nil:
					// It is new: it fades in as the tiles gone fade out.
					tc.fade.Jump(0)
					tc.paced = true
					tc.wait = g.paced(reorderWait)
				case relaid || arrive != nil:
					tc.growIn()
				}
				g.live[i] = tc
				children[tc] = kids.Build(tc)
				g.builtCells = true
			}
			if arrive != nil {
				if r, ok := arrive(i); ok {
					tc.jump(r.Add(geom.Pt(0, offset)))
					tc.fade.Jump(1)
				} else {
					tc.growIn()
				}
				tc.paced = true
				tc.wait = g.paced(time.Duration(min(i-first, 24)) * 14 * time.Millisecond)
			}
			place(i, tc)
		}
	}
	g.raiseStuck(kids, f.UI())
	if g.OnType != nil {
		chip := g.typed.Chip()
		kid := kids.Of(chip)
		if kid.Node() == nil {
			kid = kids.Build(chip)
		}
		right := float32(0)
		if g.scrollable() {
			right = scrollStrip(th)
		}
		placeChip(kid, own, right, th)
	}
	if span := [2]int{first, last - first + 1}; span != g.built && !g.departing && g.OnView != nil && g.n > 0 {
		g.built = span
		if v := g.OnView(first, last-first+1, f.UI()); v != nil {
			f.Send(g, v)
		}
	}
	return own
}

// perRowEdges lays out PerRow columns across a grid w wide, at scale device pixels to a logical one: where each column
// starts and where the last ends past a gap, all on device pixels, the size of a tile of the average width, and the
// gap and the padding, held to device pixels too.
func (g *TileGrid) perRowEdges(w, gap, pad, scale float32) (xs []float32, size geom.Size, gapOut, padOut float32) {
	gap, pad = max(onPixels(gap, scale), 0), max(onPixels(pad, scale), 0)
	// Each column keeps a device pixel at least: a width too narrow for PerRow of them lays out as many as it
	// holds, and one at the least, so no tile is laid out less than nought wide.
	px := float32(1)
	if scale > 0 {
		px = 1 / scale
	}
	room := max(w-2*pad+gap, gap)
	n := max(1, min(g.PerRow, int(room/(gap+px)+1e-3)))
	xs = g.edges[:0]
	for c := range n + 1 {
		xs = append(xs, pad+onPixels(room*float32(c)/float32(n), scale))
	}
	g.edges = xs
	tw := max(room/float32(n)-gap, 0)
	shape := float32(1)
	if g.Size.W > 0 && g.Size.H > 0 {
		shape = g.Size.H / g.Size.W
	}
	return xs, geom.Sz(tw, onPixels(tw*shape, scale)), gap, pad
}

// layTop builds the block above the tiles where SetTop changed it, in place of the one before, and lays it out across
// the grid's width w, as tall as it is, on device pixels at scale. It returns that height, nought for none, and the
// block's child, for the layout to place: one built in this layout is not yet among kids.
func (g *TileGrid) layTop(w, scale float32, kids gunim.Children) (float32, gunim.Child) {
	var kid gunim.Child
	if g.topBuilt != g.top {
		// The new block is built before the old one goes, so the nodes it takes over from it, as a field with the
		// keyboard, move to it and keep their focus.
		old := g.topBuilt
		g.topBuilt = nil
		if g.top != nil {
			kid = kids.Build(g.top)
			g.topBuilt = g.top
		}
		if old != nil {
			kids.Drop(old)
		}
	} else if g.topBuilt != nil {
		kid = kids.Of(g.topBuilt)
	}
	if g.topBuilt == nil {
		return 0, kid
	}
	size := kid.Layout(gunim.Constraints{Min: geom.Sz(w, 0), Max: geom.Sz(w, float32(math.Inf(1)))})
	return max(onPixels(size.H, scale), 0), kid
}

// moveLead moves what the grid built by d, at once, as the block above the tiles, was tall, grows or shrinks by
// d: the tiles and headers stand under it as they did, with no glide. Where the block was out of view above, the
// view moves by d too, so what shows stays still.
func (g *TileGrid) moveLead(was, d float32) {
	for _, tc := range g.live {
		anim.Shift(tc.y, d)
	}
	for _, tc := range g.leaving {
		anim.Shift(tc.y, d)
	}
	for _, h := range g.headers {
		anim.Shift(h.y, d)
	}
	if g.was.laid() {
		g.was.lead += d
	}
	// A band under way stays on the tiles it was drawn from.
	g.bandFrom.Y += d
	anim.Shift(g.band, geom.Rect{Min: geom.Pt(0, d), Max: geom.Pt(0, d)})
	if at := g.offset.Value(); at > 0 && at >= was {
		g.shift(d)
	}
}

// layEmpty lays out the node that stands in an empty grid, building it the first time, centred in own, and fades it
// in while the grid holds no tiles.
func (g *TileGrid) layEmpty(kid *gunim.Child, own geom.Size, kids gunim.Children, th *theme.Live) {
	if g.n == 0 {
		g.emptyIn.Animate(1, Quick.Get(th))
	} else {
		g.emptyIn.Animate(0, Settle.Get(th))
	}
	if !g.laid {
		g.emptyIn.Jump(g.emptyIn.Target())
	}
	g.laid = true
	if g.empty == nil {
		return
	}
	if kid == nil {
		built := kids.Build(g.empty)
		kid = &built
	}
	// Under the block above the tiles, in the room left of the view, scrolling with it.
	lead := g.lay.lead
	room := geom.Sz(own.W, max(own.H-lead, 0))
	size := kid.Layout(gunim.Constraints{Max: room})
	kid.Place(geom.Pt((own.W-size.W)/2, lead+(room.H-size.H)/2-g.offset.Value()))
}

// oneIf returns 1 for true and 0 for false, where a spring goes for a state that is on or off.
func oneIf(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// reorderWait is how long a new tile waits, from Reorder, before it fades in: the tiles gone are fading by then.
const reorderWait = 140 * time.Millisecond

// paced returns d at the grid's Pace.
func (g *TileGrid) paced(d time.Duration) time.Duration {
	if g.Pace <= 0 {
		return d
	}
	return time.Duration(float32(d) / g.Pace)
}

// pacedSpring returns s at the grid's Pace.
func (g *TileGrid) pacedSpring(s anim.Spring) anim.Spring {
	if g.Pace > 0 {
		s.Response /= g.Pace
	}
	return s
}

// reordered carries the tiles built to the places from gives them, as Reorder asks: a tile whose item stays takes
// its new place, and glides there at its next placing, or out of view, and the tile of an item gone fades out.
func (g *TileGrid) reordered(from []int, first, last int, th *theme.Live) {
	to := make(map[int]int, len(from))
	for j, i := range from {
		if i >= 0 {
			to[i] = j
		}
	}
	was := g.live
	g.live = make(map[int]*tileCell, len(was))
	for i, tc := range was {
		tc.wait, tc.paced = 0, false
		j, ok := to[i]
		switch {
		case !ok:
			tc.fade.Animate(0, g.pacedSpring(Quick.Get(th)))
			g.leaving = append(g.leaving, tc)
		case j < first || j > last:
			tc.moveTo(g.target(j), TileMotion.Get(th))
			g.leaving = append(g.leaving, tc)
		default:
			g.live[j] = tc
		}
	}
}

// placeLeaving lays the tiles leaving out where they are on their way, and drops those that have got there.
func (g *TileGrid) placeLeaving(children map[*tileCell]gunim.Child, offset float32, kids gunim.Children) {
	keep := g.leaving[:0]
	for _, tc := range g.leaving {
		kid, ok := children[tc]
		if !ok {
			continue
		}
		if !tc.moving() {
			kids.Drop(tc)
			continue
		}
		r := tc.rect()
		kid.Layout(gunim.Tight(geom.Sz(max(r.Size().W, 0), max(r.Size().H, 0))))
		kid.Place(geom.Pt(r.Min.X, r.Min.Y-offset))
		keep = append(keep, tc)
	}
	clear(g.leaving[len(keep):])
	g.leaving = keep
}

// hold keeps the tile the keyboard is on, or the first in view, where it is on screen as the tiles move to a new
// layout, and moves the tiles built by as much as the view moves, so each springs from where it was. A view at the
// top stays there.
func (g *TileGrid) hold(old tileLayout) {
	offset := g.offset.Value()
	if offset <= 0 {
		// At the top it stays at the top, a first group's header with it.
		return
	}
	i := g.cursor
	oldY := func(i int) float32 { return old.target(i).Min.Y }
	if i < 0 || i >= old.n || old.target(i).Max.Y+old.gap < offset || oldY(i) > offset+g.viewport {
		r, _ := old.rowAt(offset)
		i = max(0, old.rowFirst(r))
	}
	if i >= g.n {
		return
	}
	d := g.target(i).Min.Y - oldY(i)
	if d == 0 {
		return
	}
	g.shift(d)
	for _, tc := range g.live {
		anim.Shift(tc.y, d)
	}
	for _, tc := range g.leaving {
		anim.Shift(tc.y, d)
	}
}

// Paint implements [gunim.Node].
func (g *TileGrid) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	th := f.Theme
	// Drawn last, over the rest
	defer func() {
		if g.cue.whole && (g.cursor < 0 || g.cursor >= g.n) {
			GroupRing(p, geom.Rect{Max: box.Point()}, 0, 1, th)
		}
	}()
	func() {
		defer g.layerUnder(p, geom.Rect{Max: box.Point()}, f.Theme, g.stuck != nil)()
		offset := g.offset.Value()
		if g.topBuilt != nil && g.lay.lead-offset > 0 {
			kids.Of(g.topBuilt).Paint(p)
		}
		for kid := range kids.All {
			if h, ok := kid.Node().(*headerCell); ok && h != g.stuck {
				kid.Paint(p)
			}
			if kid.Node() == g.empty {
				g.paintEmpty(p, box, kid)
			}
			if g.hook != nil && kid.Node() == g.hook {
				kid.Paint(p)
			}
		}
		for kid := range kids.All {
			tc, ok := kid.Node().(*tileCell)
			if !ok || kid.Presence() == gunim.Exiting {
				continue
			}
			r := tc.rect()
			if r.Max.Y-offset < 0 || r.Min.Y-offset > box.H {
				continue
			}
			kid.Paint(p)
		}
		g.paintStuck(p, f, box, kids)
		if t := g.bandIn.Value(); t > 0.01 {
			b := g.band.Value().Add(geom.Pt(0, -offset))
			fill, edge := BandFill.Get(th), BandEdge.Get(th)
			p.RRectStroke(b, 3, paint.Solid(paint.Faded(fill, t)), paint.Stroke{Width: 1, Color: paint.Faded(edge, t)})
		}
	}()
	g.paintBar(p, f)
	if g.OnType != nil {
		kids.Of(g.typed.Chip()).Paint(p)
	}
}

// paintEmpty draws the node that stands in an empty grid, faded as it comes and goes.
func (g *TileGrid) paintEmpty(p *paint.Painter, box geom.Size, kid gunim.Child) {
	t := min(max(g.emptyIn.Value(), 0), 1)
	switch {
	case t <= 0.001:
	case t >= 0.999:
		kid.Paint(p)
	default:
		defer p.Layer(paint.LayerOpts{Bounds: geom.Rect{Max: box.Point()}, Opacity: t})()
		kid.Paint(p)
	}
}

// tileCell holds one tile in a grid, springing to its place and size, with its selection drawn behind it.
type tileCell struct {
	anim.Group
	// g is the grid the tile is in, and i the tile's place in it, as last laid out.
	g              *TileGrid
	i              int
	child          gunim.Node
	x, y, w, h     *anim.Float
	fade, sel, hot *anim.Float
	// cur is how far the outline of the tile the keyboard is on has faded in.
	cur      *anim.Float
	selected bool
	cursor   bool
	// wait holds the tile where it is for a moment, so tiles arriving together go one after another.
	wait time.Duration
	// paced says the tile is arriving at the grid's Pace.
	paced bool
	// state is what the tile was last told, and told says it was.
	state RowState
	told  bool
}

// tell tells the tile its state when it changes, where it shows its state itself.
func (c *tileCell) tell(s RowState) {
	if s == c.state && c.told {
		return
	}
	c.state, c.told = s, true
	if st, ok := c.child.(RowStater); ok {
		st.RowState(s)
	}
}

func newTileCell(child gunim.Node) *tileCell {
	c := &tileCell{child: child, x: anim.NewFloat(0), y: anim.NewFloat(0), w: anim.NewFloat(0), h: anim.NewFloat(0),
		fade: anim.NewFloat(1), sel: anim.NewFloat(0), hot: anim.NewFloat(0), cur: anim.NewFloat(0)}
	c.Add(c.x, c.y, c.w, c.h, c.fade, c.sel, c.hot, c.cur)
	return c
}

// Step implements [gunim.Animator].
func (c *tileCell) Step(dt time.Duration) bool {
	if c.wait > 0 {
		c.wait -= dt
		return true
	}
	return c.Group.Step(dt)
}

func (c *tileCell) jump(r geom.Rect) {
	c.x.Jump(r.Min.X)
	c.y.Jump(r.Min.Y)
	c.w.Jump(r.Size().W)
	c.h.Jump(r.Size().H)
}

// growIn has the tile grow and fade in from a little smaller, about its middle.
func (c *tileCell) growIn() {
	w, h := c.w.Target(), c.h.Target()
	c.x.Jump(c.x.Target() + w*0.15)
	c.y.Jump(c.y.Target() + h*0.15)
	c.w.Jump(w * 0.7)
	c.h.Jump(h * 0.7)
	c.fade.Jump(0)
}

func (c *tileCell) moveTo(r geom.Rect, m anim.Motion) {
	c.x.Animate(r.Min.X, m)
	c.y.Animate(r.Min.Y, m)
	c.w.Animate(r.Size().W, m)
	c.h.Animate(r.Size().H, m)
}

func (c *tileCell) moving() bool {
	return c.wait > 0 || c.x.Active() || c.y.Active() || c.w.Active() || c.h.Active() || c.fade.Active()
}

// rect returns where the tile is now, in the content's space.
func (c *tileCell) rect() geom.Rect {
	return geom.Rc(c.x.Value(), c.y.Value(), c.w.Value(), c.h.Value())
}

// Children implements [gunim.Composite].
func (c *tileCell) Children() []gunim.Node { return []gunim.Node{c.child} }

// Layout implements [gunim.Node].
func (c *tileCell) Layout(cs gunim.Constraints, _ gunim.Frame, kids gunim.Children) geom.Size {
	kid := kids.At(0)
	kid.Layout(cs)
	kid.Place(geom.Point{})
	return cs.Max
}

// Paint implements [gunim.Node].
func (c *tileCell) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	fade := min(max(c.fade.Value(), 0), 1)
	if fade <= 0.001 {
		return
	}
	if fade < 0.999 {
		defer p.Layer(paint.LayerOpts{Bounds: geom.Rect{Max: box.Point()}.Inset(geom.Uniform(-8)), Opacity: fade})()
	}
	th := f.Theme
	r := geom.Rect{Max: box.Point()}
	radius := TileRadius.Get(th)
	sel := min(c.sel.Value(), 1)
	if hot := c.hot.Value() * (1 - sel); hot > 0.01 {
		p.RRect(r, radius, paint.Solid(paint.Faded(setOr(TileHover, th, rowHoverInk(th)), hot)))
	}
	if sel > 0.01 {
		p.RRect(r, radius, paint.Solid(paint.Faded(setOr(TileSelected, th, rowSelectInk(th)), sel)))
		paintSelectEdge(p, r, radius, sel, th)
	}
	kids.At(0).Paint(p)
	if sel > 0.01 {
		c.paintPicked(p, r, sel, th)
	}
	if shown := c.checkShown(); shown > 0.01 {
		paintSelectCheck(p, c.g.checkRect(c.i, r, th), shown, sel, tileCheckLook(th), th)
	}
	if cur := min(c.cur.Value(), 1); cur > 0.01 {
		w := FocusWidth.Get(th)
		p.RRectStroke(r.Inset(geom.Uniform(w/2)), max(radius-w/2, 0), paint.Fill{},
			paint.Stroke{Width: w, Color: paint.Faded(setOr(TileCursor, th, rowCursorInk(th)), cur)})
	}
}

// paintPicked draws what marks a tile selected over it, at strength t: the ring round its picture, or inside its
// edge, and with Checks the check mark.
func (c *tileCell) paintPicked(p *paint.Painter, tile geom.Rect, t float32, th *theme.Live) {
	pic, radius, named := tile, TileRadius.Get(th), false
	if c.g != nil && c.g.Picture != nil {
		pic, radius = c.g.Picture(c.i, tile.Size())
		named = true
	}
	if w := TileRingWidth.Get(th); w > 0 {
		ring := paint.Faded(colorOr(TileRing, Accent, th), t)
		out := -w / 2
		if !named {
			out = w / 2
		}
		p.RRectStroke(pic.Inset(geom.Uniform(out)), max(radius-out, 0), paint.Fill{}, paint.Stroke{Width: w, Color: ring})
	}
	if c.g == nil || !c.g.Checks || c.checkShown() > 0.01 {
		return
	}
	s, in := TileCheckSize.Get(th), TileCheckInset.Get(th)
	mark := geom.Rc(pic.Min.X+in, pic.Min.Y+in, s, s)
	p.RRect(mark, s/2, paint.Solid(paint.Faded(colorOr(TileCheck, Accent, th), t)))
	tick := s * 2 / 3
	drawIcon(p, th, icon.Check, geom.Rc(mark.Min.X+(s-tick)/2, mark.Min.Y+(s-tick)/2, tick, tick),
		colorOr(TileCheckInk, CheckMark, th), t)
}

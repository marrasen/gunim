package widget

import (
	"image/color"
	"math"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
	"unsafe"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// CellGrid shows characters in a grid of equal cells, each with its own
// colours and style, as a terminal does. It fills the space it is given
// and reports, through Fit, how many cells fit there.
//
// The grid keeps its cells; the application sets them a row at a time
// with SetRow, from a view's update function. Each row keeps what it
// drew, and draws again only once it changes, so a screen where one
// line changed costs one line. A screen that changes whole, as a
// scrolling one does, stays cheap: characters take their font's glyphs
// directly, placed at their cells, without the shaping a paragraph
// needs. Only a character with marks is shaped, once, with a few
// milliseconds a frame for new ones: a screenful of those shows its
// letters first, and its marks over the frames after.
//
// Box-drawing and block characters and the Powerline separators are
// drawn in code, to the cell, so lines meet and join from cell to cell.
// A letter and its marks are one character, composed where a font has it
// so. A character no font has shows the face's box for it, unless it is
// for private use. In a browser, the browser draws it, within its cell.
//
// The cursor glides to a new cell along its row, and jumps to another
// row. A cell takes the colours it is set to at once, and glides to them
// after FadeColors, as through a switch of theme.
type CellGrid struct {
	anim.Group
	// Faces are the faces for regular, bold, italic and bold italic
	// text, in that order. They default to DejaVu Sans Mono's regular,
	// bold, oblique and bold oblique, from [text.DejaVuMono].
	Faces [4]*text.Face
	// Size is the font size in logical pixels; zero takes the theme's
	// [TextSize].
	Size float32
	// Background fills the grid where a cell's own background is
	// clear. It defaults to the theme's [Background].
	Background theme.Token[color.NRGBA]
	// Foreground colours a cell whose own colour is clear. It defaults
	// to the theme's [Ink].
	Foreground theme.Token[color.NRGBA]
	// Pointer names the pointer's shape at p, in the grid's space, in
	// place of the I-beam: a hand over a link, say. CursorInherit
	// leaves it to the nodes around the grid.
	Pointer func(p geom.Point) input.Cursor

	cols, rows int
	lines      []cellRow
	// ink is the colour the rows were drawn with for cells that name none.
	ink    color.NRGBA
	cursor Cursor
	at     *anim.Point
	// lit fades the cursor through a blink.
	lit *anim.Float
	// fade runs from 0 to 1 as the colours glide from those in from, each row's as it showed, nil where it showed none; see
	// FadeColors. fadedTo is how far the rows were last drawn, mixes the blends made there, and tinted a row in them.
	fade    *anim.Float
	from    [][]cellTint
	fadedTo float32
	mixes   map[cellMix]color.NRGBA
	tinted  []Cell
	// cursorInk is the colour the cursor was last drawn in, and cursorFrom the one it glides from with the cells.
	cursorInk, cursorFrom color.NRGBA

	// metrics are what the last layout measured the cells by.
	metrics cellMetrics
	// fitCols and fitRows are how many cells fit the last layout's box.
	fitCols, fitRows int
	// glyphs are what draws each character without marks, and clusters each with them, found once for the cells' size.
	glyphs   cellCache[glyphKey]
	clusters cellCache[clusterKey]
	// glyphsAt is the [text.CellGeneration] they were found in.
	glyphsAt uint64
	// finding is how long the frame being painted has spent on finding characters with marks, found how many it has,
	// and unfinished says it left rows with letters drawn without theirs, for the frame after. clock is the time it
	// goes by, or nil for the system's.
	finding    time.Duration
	found      int
	unfinished bool
	clock      func() time.Time
	// marks is a row's lines under and through characters, kept for the next row.
	marks []cellFill
	// pats are the masks of the characters drawn in code, at the cells'
	// size, and patOf each one's number among them, or 0 for a character
	// the font draws. A wide character's halves have masks of their own,
	// at the character plus leftHalf and rightHalf.
	pats  *paint.Patterns
	patOf map[rune]uint16
	// patRunes are the characters of pats' masks, in their order, for
	// making them again at another size.
	patRunes *[]rune
	// run is what the grid drew last frame, and painted what it drew it
	// from, so a frame in which nothing of the grid changed hands the
	// drawing on rather than drawing thousands of cells again.
	run     paint.Run
	painted paintKey
}

// paintKey is everything outside the rows that goes into drawing the
// grid.
type paintKey struct {
	t       paint.Transform
	scale   float32
	box     geom.Size
	bg, ink color.NRGBA
	cursor  Cursor
	lit     float32
	fade    float32
	at      geom.Point
	metrics cellMetrics
	// set is true in every key made, so the zero key, before the first
	// frame, matches none.
	set bool
}

// What is added to a wide character drawn in code to name the mask of each half of it. No character is as high.
const (
	leftHalf  rune = 1 << 24
	rightHalf rune = 2 << 24
)

// Cell is one character cell of a [CellGrid]. The zero Cell is blank.
type Cell struct {
	// Rune is the character, and Marks the combining marks drawn over
	// it, such as an accent. Zero and a space draw nothing.
	Rune  rune
	Marks string
	// FG and BG are the character's colour and the cell's. A clear FG
	// takes the grid's Foreground, and a clear BG shows the grid's
	// Background.
	FG, BG color.NRGBA
	Style  CellStyle
	// Wide marks a character two cells wide, such as a Chinese one. It
	// covers the cell after it, whose content is left undrawn.
	Wide bool
}

// CellStyle is a set of styles for a cell's character.
type CellStyle uint8

// The styles a cell can have.
const (
	CellBold CellStyle = 1 << iota
	CellItalic
	CellUnderline
	CellStrike
)

// CursorShape is how a [CellGrid] draws its cursor.
type CursorShape uint8

// The cursor's shapes.
const (
	// CursorBlock fills the cell, and shows the character in it in the
	// cell's background colour.
	CursorBlock CursorShape = iota
	// CursorBar is a thin line at the cell's left edge.
	CursorBar
	// CursorUnderline is a thin line along the cell's bottom.
	CursorUnderline
	// CursorOutline is the cell's outline, as terminals draw the cursor
	// while their window is in the background.
	CursorOutline
)

// Cursor is where a [CellGrid] shows its cursor, and how.
type Cursor struct {
	Col, Row int
	Shape    CursorShape
	Visible  bool
	// Blinked marks the off half of a blink: the cursor fades out, and
	// back in once Blinked clears, where Visible hides it at once.
	Blinked bool
	// Color is the cursor's colour; clear takes the colour of the
	// character under it.
	Color color.NRGBA
}

// cellRow is one row of cells, and what it drew.
type cellRow struct {
	cells []Cell
	drawn rowPaint
	// paint is how the row's cells are drawn in the cells' pass, and
	// spare the slice the frame before drew from, which a new drawing
	// takes, so the frame's last ops keep theirs to compare with.
	paint, spare []paint.CellPaint
	stale        bool
}

// rowPaint is a row's drawing, in the row's own space: backgrounds,
// glyphs grouped by colour, and lines under and through characters.
type rowPaint struct {
	fills []cellFill
	runs  []glyphRun
}

type cellFill struct {
	r geom.Rect
	c color.NRGBA
}

type glyphRun struct {
	c      color.NRGBA
	glyphs []paint.Glyph
	// lo and hi are the run's left and right edges.
	lo, hi float32
}

type cellMetrics struct {
	size, scale    float32
	faces          [4]*text.Face
	w, h, ascent   float32
	line, strikeAt float32
}

type glyphKey struct {
	r     rune
	style CellStyle
	wide  bool
}

// clusterKey is a character with marks.
type clusterKey struct {
	glyphKey
	marks string
}

// NewCellGrid returns an empty grid.
func NewCellGrid() *CellGrid {
	cellFacesWarm.Do(func() {
		loads := make([]func() *text.Face, 4)
		for i := range loads {
			loads[i] = func() *text.Face { return defaultCellFace(i) }
		}
		text.WarmLater(loads...)
	})
	g := &CellGrid{Background: Background, Foreground: Ink, at: anim.NewPoint(geom.Point{})}
	g.lit, g.fade = anim.NewFloat(1), anim.NewFloat(1)
	g.Add(g.at, g.lit, g.fade)
	return g
}

// Resize sets how many columns and rows the grid holds, keeping the
// cells that still fit.
func (g *CellGrid) Resize(cols, rows int) {
	if cols == g.cols && rows == g.rows {
		return
	}
	lines := make([]cellRow, rows)
	for y := range lines {
		lines[y].cells = make([]Cell, cols)
		lines[y].stale = true
		if y < len(g.lines) {
			copy(lines[y].cells, g.lines[y].cells)
		}
	}
	g.cols, g.rows, g.lines = cols, rows, lines
}

// GridSize returns how many columns and rows the grid holds.
func (g *CellGrid) GridSize() (cols, rows int) { return g.cols, g.rows }

// SetRow sets row y's cells from cells, as far as the row reaches, and
// clears the rest of it. A row whose cells stay the same keeps what it
// drew.
func (g *CellGrid) SetRow(y int, cells []Cell) {
	if y < 0 || y >= g.rows {
		return
	}
	line := &g.lines[y]
	n := min(len(cells), g.cols)
	if slices.Equal(line.cells[:n], cells[:n]) && isBlank(line.cells[n:]) {
		return
	}
	copy(line.cells, cells[:n])
	clear(line.cells[n:])
	line.stale = true
}

func isBlank(cells []Cell) bool {
	for _, c := range cells {
		if c != (Cell{}) {
			return false
		}
	}
	return true
}

// FadeColors has the cells' colours, and the cursor's, glide from what shows now to what they are set to, in step with
// a switch of theme made in the same update, as [theme.Switch] says. Call it before or after the rows are set in their
// new colours, and before Resize. Characters change at once, and each place in the grid glides from the colours it
// showed, so a screen that scrolls meanwhile stays sharp. Called again, it glides on from there.
//
// Before the grid has been drawn, or with a nil u, the colours jump. While it lasts, every row is drawn anew on every
// frame, as when a program draws its whole screen; a grid that does not fade pays nothing.
func (g *CellGrid) FadeColors(u *gunim.UI) {
	g.from, g.cursorFrom = nil, color.NRGBA{}
	g.fade.Jump(1)
	if u == nil || !g.painted.set {
		return
	}
	g.from = make([][]cellTint, len(g.lines))
	for y := range g.lines {
		cells := g.lines[y].paint
		if len(cells) != g.cols {
			continue
		}
		row := make([]cellTint, len(cells))
		for x, c := range cells {
			row[x] = cellTint{c.BG, c.FG}
		}
		g.from[y] = row
	}
	g.cursorFrom = g.cursorInk
	g.fade.Jump(0)
	g.fade.Animate(1, theme.Switch.In(u.Theme().Active()))
	g.fadedTo = -1
	u.Invalidate()
}

// cellTint is the colours a cell showed.
type cellTint struct{ bg, fg color.NRGBA }

// cellMix is two colours to blend.
type cellMix struct{ a, b color.NRGBA }

// mixesMax is how many blends a frame of a fade keeps. A screen of a program's palette has a few dozen.
const mixesMax = 4096

// followFade has every row drawn anew where a fade has moved since they were, and ends it once it is over.
func (g *CellGrid) followFade() {
	if g.from == nil {
		return
	}
	v := min(max(g.fade.Value(), 0), 1)
	if !g.fade.Active() {
		g.from, g.mixes, g.tinted, g.cursorFrom = nil, nil, nil, color.NRGBA{}
	} else if v == g.fadedTo {
		return
	}
	g.fadedTo = v
	clear(g.mixes)
	for y := range g.lines {
		g.lines[y].stale = true
	}
}

// shownRow is row y's cells as they show: in colours on their way, through a fade.
func (g *CellGrid) shownRow(y int, ink color.NRGBA) []Cell {
	cells := g.lines[y].cells
	if y >= len(g.from) || len(g.from[y]) != len(cells) {
		return cells
	}
	g.tinted = append(g.tinted[:0], cells...)
	for x := range g.tinted {
		c := &g.tinted[x]
		if c.FG.A == 0 {
			c.FG = ink
		}
		t := g.tint(g.from[y][x], cellTint{c.BG, c.FG})
		c.BG, c.FG = t.bg, t.fg
	}
	return g.tinted
}

// tint is the colours of a cell on its way from what it showed, was, to what it is set to, now. A clear background is
// the grid's own, which glides with the theme: what a cell's fades in over, and out.
func (g *CellGrid) tint(was, now cellTint) cellTint {
	bg := now.bg
	switch {
	case was.bg.A == 0:
		bg.A = uint8(float32(bg.A)*g.fadedTo + 0.5)
	case bg.A == 0:
		bg = was.bg
		bg.A = uint8(float32(bg.A)*(1-g.fadedTo) + 0.5)
	default:
		bg = g.mix(was.bg, bg)
	}
	return cellTint{bg, g.mix(was.fg, now.fg)}
}

// mix is as far from a to b as the fade has come, blended as a theme's colours are.
func (g *CellGrid) mix(a, b color.NRGBA) color.NRGBA {
	if a == b {
		return b
	}
	key := cellMix{a, b}
	if c, ok := g.mixes[key]; ok {
		return c
	}
	c := anim.MixColor(a, b, g.fadedTo)
	if len(g.mixes) < mixesMax {
		if g.mixes == nil {
			g.mixes = map[cellMix]color.NRGBA{}
		}
		g.mixes[key] = c
	}
	return c
}

// SetCursor places the cursor.
func (g *CellGrid) SetCursor(c Cursor) { g.cursor = c }

// Fit returns how many columns and rows fit the space the grid was last
// laid out in.
func (g *CellGrid) Fit() (cols, rows int) { return g.fitCols, g.fitRows }

// CellSize returns the size of one cell, as last laid out.
func (g *CellGrid) CellSize() geom.Size { return geom.Sz(g.metrics.w, g.metrics.h) }

// CellAt returns the cell under p, in the grid's space, clamped to the
// grid.
func (g *CellGrid) CellAt(p geom.Point) (col, row int) {
	if g.metrics.w <= 0 || g.metrics.h <= 0 {
		return 0, 0
	}
	col = max(0, min(int(p.X/g.metrics.w), g.cols-1))
	row = max(0, min(int(p.Y/g.metrics.h), g.rows-1))
	return col, row
}

func (g *CellGrid) face(s CellStyle) *text.Face {
	i := 0
	if s&CellBold != 0 {
		i |= 1
	}
	if s&CellItalic != 0 {
		i |= 2
	}
	if g.Faces[i] != nil {
		return g.Faces[i]
	}
	if g.Faces[0] != nil {
		return g.Faces[0]
	}
	return defaultCellFace(i)
}

// cellFacesWarm gives [text.WarmLater] a grid's default faces, once, so a browser parses them after the first frame.
var cellFacesWarm sync.Once

// defaultCellFace is the face a grid draws style i in where it sets none: i is 1 for bold, 2 for italic and 3 for both.
func defaultCellFace(i int) *text.Face { return text.DejaVuMono(i&1 != 0, i&2 != 0) }

// measure sets the cells' size for a font size and a display scale.
// Sizes snap to whole device pixels, so every cell's edge falls on a
// pixel and each glyph lands on the same place in its cell.
func (g *CellGrid) measure(size, scale float32) {
	if g.metrics.size == size && g.metrics.scale == scale && g.metrics.faces == g.Faces {
		return
	}
	snap := func(v float32) float32 { return float32(math.Round(float64(v*scale))) / scale }
	face := g.face(0)
	ascent, descent, gap := face.Metrics(size)
	_, advance, ok := face.Glyph('M', size)
	if !ok {
		advance = size * 0.6
	}
	m := cellMetrics{size: size, scale: scale, faces: g.Faces}
	m.w = max(snap(advance), 1/scale)
	m.ascent = snap(ascent + gap/2)
	m.h = max(snap(ascent+descent+gap), 1/scale)
	m.line = max(snap(size/14), 1/scale)
	m.strikeAt = snap(m.ascent - ascent*0.3)
	g.metrics = m
	g.forget()
	for y := range g.lines {
		g.lines[y].stale = true
	}
}

// forget drops the glyphs found.
func (g *CellGrid) forget() {
	g.glyphs, g.clusters = cellCache[glyphKey]{}, cellCache[clusterKey]{}
	g.glyphsAt = text.CellGeneration()
}

// Layout implements [gunim.Node]. The grid fills the space it is given,
// or, given none, the space its cells need.
func (g *CellGrid) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	size := g.Size
	if size <= 0 {
		size = TextSize.Get(f.Theme)
	}
	g.measure(size, max(f.Scale, 1))
	m := g.metrics
	own := c.Max
	if own.W <= 0 {
		own.W = float32(g.cols) * m.w
	}
	if own.H <= 0 {
		own.H = float32(g.rows) * m.h
	}
	own = c.Constrain(own)
	g.fitCols, g.fitRows = max(1, int(own.W/m.w)), max(1, int(own.H/m.h))

	// A blink fades the cursor out and back.
	lit := float32(1)
	if g.cursor.Blinked {
		lit = 0
	}
	to := geom.Pt(float32(g.cursor.Col)*m.w, float32(g.cursor.Row)*m.h)
	// A hidden cursor has nothing to show moving: it takes its place and
	// its light at once, so a program that hides it, as an animation
	// does, draws no frames for a cursor nobody sees.
	if !g.cursor.Visible {
		if g.lit.Target() != lit || g.lit.Active() {
			g.lit.Jump(lit)
		}
		if g.at.Target() != to || g.at.Active() {
			g.at.Jump(to)
		}
		return own
	}
	// A tween, which never overshoots, so the fade never flickers back.
	g.lit.Animate(lit, anim.Tween{Duration: 150 * time.Millisecond})

	// The cursor glides along its row and jumps to another.
	if to.Y == g.at.Target().Y && to != g.at.Target() {
		g.at.Animate(to, Caret.Get(f.Theme))
	} else if to.Y != g.at.Target().Y {
		g.at.Jump(to)
	}
	return own
}

// Paint implements [gunim.Node].
func (g *CellGrid) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	m := g.metrics
	if g.glyphsAt != text.CellGeneration() {
		g.forget()
		for y := range g.lines {
			g.lines[y].stale = true
		}
	}
	g.followFade()
	bg, ink := g.Background.Get(f.Theme), g.Foreground.Get(f.Theme)
	key := paintKey{
		t: p.Transform(), scale: f.Scale, box: box, bg: bg, ink: ink,
		cursor: g.cursor, lit: g.lit.Value(), fade: g.fadedTo, at: g.at.Value(), metrics: m, set: true,
	}
	mark := p.Mark()
	if key == g.painted && !g.staleIn(box) && p.Again(g.run) {
		g.run = p.RunFrom(mark)
		return
	}
	defer func() { g.run, g.painted = p.RunFrom(mark), key }()
	// The cells keep to the box: a grid squeezed before its program has
	// answered the new size, or one whose program keeps its own width,
	// cuts off the columns and the row that do not fit. An opaque layer
	// that clips to a rectangle clips in place, with no offscreen pass.
	defer p.Layer(paint.LayerOpts{Bounds: geom.Rect{Max: box.Point()}, Opacity: 1, Clip: true})()
	p.RRect(geom.Rect{Max: box.Point()}, 0, paint.Solid(bg))
	defer p.Push(paint.Translate(pixelSnap(p.Transform(), f.Scale)))()
	// Redraw every row when the ink changes, as it does through a theme switch
	if ink != g.ink {
		g.ink = ink
		for y := range g.lines {
			g.lines[y].stale = true
		}
	}
	g.finding, g.found, g.unfinished = 0, 0, false
	for y := range g.lines {
		top := float32(y) * m.h
		if top >= box.H {
			break
		}
		line := &g.lines[y]
		if line.stale {
			line.paint, line.spare = line.spare[:0], line.paint
			short := g.unfinished
			g.unfinished = false
			line.drawn, line.paint = g.drawRow(g.shownRow(y, ink), ink, line.drawn, line.paint)
			line.stale = g.unfinished
			g.unfinished = g.unfinished || short
		}
	}
	if g.unfinished {
		f.RedrawAt(f.Now.Add(time.Millisecond))
	}
	// Every row's cells first, in one pass, so the rows go to the GPU
	// together; then what is drawn over them.
	id := uintptr(unsafe.Pointer(g))
	for y := range g.lines {
		top := float32(y) * m.h
		if top >= box.H {
			break
		}
		p.Cells(geom.Pt(0, top), geom.Sz(m.w, m.h), g.lines[y].paint, g.pats, id, y, m.size, m.ascent)
	}
	for y := range g.lines {
		top := float32(y) * m.h
		if top >= box.H {
			break
		}
		g.paintRow(p, g.lines[y].drawn, top)
	}
	g.paintCursor(p, ink, bg)
}

// staleIn reports whether a row the grid draws in box has changed since
// it was last drawn.
func (g *CellGrid) staleIn(box geom.Size) bool {
	for y := range g.lines {
		if float32(y)*g.metrics.h >= box.H {
			break
		}
		if g.lines[y].stale {
			return true
		}
	}
	return false
}

// drawRow works out what a row of cells draws, reusing the room of the
// row's last drawing, was.
func (g *CellGrid) drawRow(cells []Cell, ink color.NRGBA, was rowPaint, cp []paint.CellPaint) (rowPaint, []paint.CellPaint) {
	m := g.metrics
	g.readyPatterns()
	out := rowPaint{fills: was.fills[:0], runs: was.runs[:0]}
	put := func(x0, x1, y0, y1 float32, c color.NRGBA) {
		if n := len(out.fills); n > 0 {
			last := &out.fills[n-1]
			if last.c == c && last.r.Max.X == x0 && last.r.Min.Y == y0 && last.r.Max.Y == y1 {
				last.r.Max.X = x1
				return
			}
		}
		out.fills = append(out.fills, cellFill{r: geom.Rect{Min: geom.Pt(x0, y0), Max: geom.Pt(x1, y1)}, c: c})
	}
	lines := g.marks[:0]
	for x := 0; x < len(cells); x++ {
		c := cells[x]
		span := 1
		if c.Wide {
			span = 2
		}
		x0 := float32(x) * m.w
		x1 := x0 + float32(span)*m.w
		fg := c.FG
		if fg.A == 0 {
			fg = ink
		}
		cell := paint.CellPaint{BG: c.BG, FG: fg}
		// A character with a pattern is drawn in the cells' pass.
		if span == 1 {
			cell.Pattern = g.pattern(c.Rune)
		} else {
			cell.Pattern = g.pattern(c.Rune + leftHalf)
		}
		if cell.Pattern == 0 && c.Rune != 0 && c.Rune != ' ' {
			if glyphs := g.character(&cells[x]); len(glyphs) == 1 && glyphs[0].At.Y == 0 {
				// Drawn with the cells.
				cell.Text, cell.Glyph = true, glyphs[0]
			} else {
				out.place(glyphs, fg, x0, x1)
			}
		}
		cp = append(cp, cell)
		if span == 2 {
			cp = append(cp, paint.CellPaint{BG: c.BG, FG: fg, Pattern: g.pattern(c.Rune + rightHalf)})
		}
		if c.Style&CellUnderline != 0 {
			lines = append(lines, cellFill{r: geom.Rect{Min: geom.Pt(x0, m.ascent+m.line), Max: geom.Pt(x1, m.ascent+2*m.line)}, c: fg})
		}
		if c.Style&CellStrike != 0 {
			lines = append(lines, cellFill{r: geom.Rect{Min: geom.Pt(x0, m.strikeAt), Max: geom.Pt(x1, m.strikeAt+m.line)}, c: fg})
		}
		x += span - 1
	}
	for _, l := range lines {
		put(l.r.Min.X, l.r.Max.X, l.r.Min.Y, l.r.Max.Y, l.c)
	}
	g.marks = lines
	for len(cp) < g.cols {
		cp = append(cp, paint.CellPaint{})
	}
	return out, cp[:g.cols]
}

// readyPatterns makes new patterns when the cells have changed size.
func (g *CellGrid) readyPatterns() {
	m := g.metrics
	w, h := int(math.Round(float64(m.w*m.scale))), int(math.Round(float64(m.h*m.scale)))
	if g.pats != nil && g.pats.W == w && g.pats.H == h {
		return
	}
	// The characters of these patterns, apart from the grid's, so the
	// patterns go on making masks after the grid makes new ones.
	runes := new([]rune)
	g.pats = &paint.Patterns{W: w, H: h, MaskAt: func(i, w, h int) []byte {
		if i < 0 || i >= len(*runes) {
			return nil
		}
		return patternMask((*runes)[i], w, h)
	}}
	g.patOf = map[rune]uint16{}
	g.patRunes = runes
}

// pattern is the number of r's mask among the grid's patterns, made
// the first time r is met, or 0 for a character drawn otherwise. r is a
// character, or one plus leftHalf or rightHalf.
func (g *CellGrid) pattern(r rune) uint16 {
	if r < firstDrawn || !drawnInCode(r&^(leftHalf|rightHalf)) {
		return 0
	}
	if n, ok := g.patOf[r]; ok {
		return n
	}
	mask := patternMask(r, g.pats.W, g.pats.H)
	var n uint16
	if mask != nil && len(g.pats.Masks) < 0xffff {
		g.pats.Masks = append(g.pats.Masks, mask)
		*g.patRunes = append(*g.patRunes, r)
		n = uint16(len(g.pats.Masks))
	}
	g.patOf[r] = n
	return n
}

// patternMask draws r, a character or one plus leftHalf or rightHalf, in
// a cell of w by h device pixels, or returns nil for one drawn
// otherwise.
func patternMask(r rune, w, h int) []byte {
	half := r & (leftHalf | rightHalf)
	if half == 0 {
		return boxDrawing(r, w, h)
	}
	both := boxDrawing(r-half, 2*w, h)
	if both == nil {
		return nil
	}
	from := 0
	if half == rightHalf {
		from = w
	}
	var mask []byte
	for y := range h {
		mask = append(mask, both[y*2*w+from:y*2*w+from+w]...)
	}
	return mask
}

// character returns the glyphs that draw c's character and its marks, from its cell's left edge.
func (g *CellGrid) character(c *Cell) []paint.Glyph {
	key := glyphKey{c.Rune, c.Style & (CellBold | CellItalic), c.Wide}
	if c.Marks == "" {
		return g.letter(key)
	}
	cluster := clusterKey{key, cutMarks(c.Marks)}
	glyphs, seen := g.clusters.get(cluster, g.cacheRoom())
	if !seen {
		if g.finding >= findTime || g.found >= findMost {
			g.unfinished = true
			return g.letter(key)
		}
		start := g.now()
		glyphs = g.find(key, string(c.Rune)+cluster.marks)
		g.finding += g.now().Sub(start)
		g.found++
		// A copy, as the marks may be a piece of a much longer string.
		cluster.marks = strings.Clone(cluster.marks)
		g.clusters.put(cluster, glyphs, g.cacheRoom())
	}
	return glyphs
}

// letter returns the glyphs that draw key's character.
func (g *CellGrid) letter(key glyphKey) []paint.Glyph {
	glyphs, seen := g.glyphs.get(key, g.cacheRoom())
	if !seen {
		glyphs = g.find(key, string(key.r))
		g.glyphs.put(key, glyphs, g.cacheRoom())
	}
	return glyphs
}

// findTime is how long a frame spends on finding characters with marks, which take a font some twenty microseconds
// each. A page of text in a script with marks takes a frame or two, and one of random marks shows its letters meanwhile.
const findTime = 3 * time.Millisecond

// findMost is how many a frame finds, whatever the time: a clock that ticks every few milliseconds, as Windows' does,
// may see none of it go by.
const findMost = 200

// now is the time finding goes by.
func (g *CellGrid) now() time.Time {
	if g.clock != nil {
		return g.clock()
	}
	return time.Now()
}

// marksMax is the most bytes of marks a cell draws. Any more than a few show nothing more.
const marksMax = 96

// cutMarks returns marks, as far as a cell draws them.
func cutMarks(marks string) string {
	if len(marks) <= marksMax {
		return marks
	}
	cut := marksMax
	for cut > 0 && !utf8.RuneStart(marks[cut]) {
		cut--
	}
	return marks[:cut]
}

// cacheRoom is how many characters a cache of the grid takes in a turn: as many as it shows at once, or more.
func (g *CellGrid) cacheRoom() int { return max(4096, g.cols*g.rows) }

// cellCache keeps the glyphs of characters. It holds those asked for since its last turn, and those of the turn before,
// and turns as it fills, so it stays in bounds whatever it is asked for, and keeps all that shows.
type cellCache[K comparable] struct {
	now, old map[K][]paint.Glyph
}

// get returns the glyphs kept for k. room is how many are kept to a turn.
func (c *cellCache[K]) get(k K, room int) ([]paint.Glyph, bool) {
	if glyphs, ok := c.now[k]; ok {
		return glyphs, true
	}
	glyphs, ok := c.old[k]
	if ok {
		c.put(k, glyphs, room)
	}
	return glyphs, ok
}

// put keeps glyphs for k.
func (c *cellCache[K]) put(k K, glyphs []paint.Glyph, room int) {
	if c.now == nil || len(c.now) >= room {
		c.now, c.old = map[K][]paint.Glyph{}, c.now
	}
	c.now[k] = glyphs
}

// find returns the glyphs that draw s, a character with key's style and width.
func (g *CellGrid) find(key glyphKey, s string) []paint.Glyph {
	m := g.metrics
	w := m.w
	if key.wide {
		w *= 2
	}
	return g.face(key.style).Cell(s, m.size, w, m.ascent, m.h-m.ascent)
}

// place adds glyphs, placed in the cells from x0 to x1, to the run of their colour.
func (d *rowPaint) place(glyphs []paint.Glyph, c color.NRGBA, x0, x1 float32) {
	if len(glyphs) == 0 {
		return
	}
	i := slices.IndexFunc(d.runs, func(run glyphRun) bool { return run.c == c })
	if i < 0 {
		d.runs = append(d.runs, glyphRun{c: c, lo: x0, hi: x1})
		i = len(d.runs) - 1
	}
	run := &d.runs[i]
	for _, glyph := range glyphs {
		glyph.At.X += x0
		run.glyphs = append(run.glyphs, glyph)
	}
	run.lo, run.hi = min(run.lo, x0), max(run.hi, x1)
}

// paintRow draws a row's drawing with its top at top.
func (g *CellGrid) paintRow(p *paint.Painter, d rowPaint, top float32) {
	m := g.metrics
	defer p.Push(paint.Translate(geom.Pt(0, top)))()
	for _, fill := range d.fills {
		p.RRect(fill.r, 0, paint.Solid(fill.c))
	}
	if len(d.runs) == 0 {
		return
	}
	defer p.Push(paint.Translate(geom.Pt(0, m.ascent)))()
	for _, run := range d.runs {
		p.Text(run.glyphs, m.size, run.c, geom.Rect{
			Min: geom.Pt(run.lo, -m.ascent),
			Max: geom.Pt(run.hi, m.h-m.ascent),
		})
	}
}

// paintCursor draws the cursor where it has glided to.
func (g *CellGrid) paintCursor(p *paint.Painter, ink, background color.NRGBA) {
	cur := g.cursor
	if !cur.Visible || cur.Row < 0 || cur.Row >= g.rows || cur.Col < 0 || cur.Col >= g.cols {
		return
	}
	lit := min(max(g.lit.Value(), 0), 1)
	if lit < 0.01 {
		return
	}
	m := g.metrics
	under := g.lines[cur.Row].cells[cur.Col]
	if under.FG.A == 0 {
		under.FG = ink
	}
	if shown := g.lines[cur.Row].paint; cur.Col < len(shown) {
		// As it glides.
		under.BG, under.FG = shown[cur.Col].BG, shown[cur.Col].FG
	}
	col := cur.Color
	switch {
	case col.A == 0:
		col = under.FG
	case g.from != nil && g.cursorFrom.A != 0:
		col = g.mix(g.cursorFrom, col)
	}
	g.cursorInk = col
	w := m.w
	if under.Wide {
		w *= 2
	}
	at := g.at.Value()
	box := geom.Rect{Min: at, Max: geom.Pt(at.X+w, at.Y+m.h)}
	if lit < 1 {
		defer p.Layer(paint.LayerOpts{Bounds: box, Opacity: lit})()
	}
	switch cur.Shape {
	case CursorBar:
		box.Max.X = box.Min.X + 2*m.line
		p.RRect(box, 0, paint.Solid(col))
	case CursorUnderline:
		box.Min.Y = box.Max.Y - 2*m.line
		p.RRect(box, 0, paint.Solid(col))
	case CursorOutline:
		// The outline runs inside the cell, half a line in from its edge.
		half := m.line / 2
		box = geom.Rect{Min: geom.Pt(box.Min.X+half, box.Min.Y+half), Max: geom.Pt(box.Max.X-half, box.Max.Y-half)}
		p.RRectStroke(box, 0, paint.Fill{}, paint.Stroke{Width: m.line, Color: col})
	case CursorBlock:
		p.RRect(box, 0, paint.Solid(col))
		// The character under a block shows in the cell's background.
		if under.Rune == 0 || under.Rune == ' ' {
			return
		}
		bg := under.BG
		if bg.A == 0 {
			bg = background
		}
		drawn := []rune{under.Rune}
		if under.Wide {
			drawn = []rune{under.Rune + leftHalf, under.Rune + rightHalf}
		}
		if g.pattern(drawn[0]) != 0 {
			cells := make([]paint.CellPaint, len(drawn))
			for i, r := range drawn {
				cells[i] = paint.CellPaint{FG: bg, Pattern: g.pattern(r)}
			}
			p.Cells(at, geom.Sz(m.w, m.h), cells, g.pats, uintptr(unsafe.Pointer(g)), g.rows, m.size, m.ascent)
			return
		}
		var d rowPaint
		d.place(g.character(&under), bg, 0, w)
		defer p.Push(paint.Translate(geom.Pt(at.X, at.Y+m.ascent)))()
		for _, run := range d.runs {
			p.Text(run.glyphs, m.size, run.c, geom.Rect{Min: geom.Pt(0, -m.ascent), Max: geom.Pt(w, m.h-m.ascent)})
		}
	}
}

// onPixels is the scroll offset v rounded to whole device pixels at
// scale device pixels to a logical one, for placing what scrolls. Moved
// by a whole number of pixels, everything scrolled moves alike: text,
// which the renderer puts on whole pixels, and icons and pictures, which
// it puts where they are. Moved by fractions, the text stepped on
// different frames from the pictures beside it, and the gap between
// them wavered by a pixel as the view slid.
func onPixels(v, scale float32) float32 {
	if scale <= 0 {
		return v
	}
	return float32(math.Round(float64(v*scale))) / scale
}

// pixelSnap is how far to move the grid for its corner to sit on a
// device pixel, under transform t at scale device pixels to a logical
// one. Every cell is a whole number of device pixels, so with the corner
// on one, every cell's edge is too. With the corner between pixels,
// the two cells either side of each edge would each cover part of the
// same pixel, and the background would show through the seam: a grid
// of faint lines across a picture drawn in half blocks.
//
// A grid drawn scaled, as while it zooms, keeps its place.
func pixelSnap(t paint.Transform, scale float32) geom.Point {
	if scale <= 0 || t.A != 1 || t.E != 1 || t.B != 0 || t.D != 0 {
		return geom.Point{}
	}
	snap := func(v float32) float32 { return float32(math.Round(float64(v*scale)))/scale - v }
	return geom.Pt(snap(t.C), snap(t.F))
}

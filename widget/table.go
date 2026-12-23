package widget

import (
	"image/color"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// Table tokens. A row's hover, selection and cursor take the row tokens ([RowHover], [RowSelect], [RowSelectIdle],
// [RowCursor], [RowInset] and [RowRadius]).
var (
	TableRowHeight = theme.TextRow("table.row", 26)
	// TableMark fills the rows marked. Unset, it is the selection's fill, [RowSelect], or [RowSelectIdle] while the
	// table is without the keyboard.
	TableMark = theme.Color("table.mark", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0x24})
	// TableStrong colours a strong row's text, such as a folder's.
	TableStrong = theme.Color("table.strong", color.NRGBA{R: 0x8c, G: 0xb8, B: 0xff, A: 0xff})
	// TableCellPadding is the room at either side of a cell's text, and TableIconGap the room between a row's icon
	// and its text.
	TableCellPadding = theme.Length("table.cell.padding", 8)
	TableIconGap     = theme.Length("table.icon.gap", 8)
	tableNoGap       = theme.Length("table.gap", 0)
)

// Header tokens, shared by the column titles of [Table] and [DataGrid].
var (
	// TableHeaderHeight is how tall the row of titles is.
	TableHeaderHeight = theme.TextRow("table.header.height", 30)
	// TableHeaderFill fills the row of titles. Unset, it is [Ink] at 3%.
	TableHeaderFill = theme.Color("table.header.fill", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0x08})
	// TableHeaderRule is the 1 px line under the titles, and between a grid's titles. Unset, it is [Ink] at 9%.
	TableHeaderRule = theme.Color("table.header.rule", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0x17})
	// TableHeaderFont is the titles' face. Unset, it is [MediumFont], or [Font] where a theme sets Font and leaves
	// MediumFont. TableHeaderSize is their size.
	TableHeaderFont = theme.Choice[*text.Face]("table.header.font", nil)
	TableHeaderSize = theme.FontSize("table.header.size", 12)
	// TableHeaderTracking spaces the titles' letters, in ems, as CSS's letter-spacing does, and TableHeaderUpper
	// shows them in capitals, as CSS's text-transform: uppercase does. A design that heads its columns in small
	// capitals sets both, with a size a little under the rows'. A screen reader reads each title in its own case.
	TableHeaderTracking = theme.Number("table.header.tracking", 0)
	TableHeaderUpper    = theme.Choice("table.header.upper", false)
	// TableHeader is the titles' ink. Unset, it is [Placeholder].
	TableHeader = theme.Foreground("table.header", color.NRGBA{R: 0x8a, G: 0x90, B: 0x9c, A: 0xff})
	// TableHeaderSorted is the ink of the title the rows are sorted by. Unset, it is [Ink]. Its chevron is [Accent].
	TableHeaderSorted = theme.Foreground("table.header.sorted", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0xff})
)

// headerLook is how a row of column titles is drawn, read from the theme once a paint.
type headerLook struct {
	fill, rule, ink, sorted, chevron color.NRGBA
	face                             *text.Face
	style                            text.Style
	upper                            bool
}

func headerLookIn(th *theme.Live) headerLook {
	return headerLook{
		fill:    fieldColor(TableHeaderFill, th, func(th *theme.Live) color.NRGBA { return alpha(Ink.Get(th), 0x08) }),
		rule:    fieldColor(TableHeaderRule, th, func(th *theme.Live) color.NRGBA { return alpha(Ink.Get(th), 0x17) }),
		ink:     colorOr(TableHeader, Placeholder, th),
		sorted:  colorOr(TableHeaderSorted, Ink, th),
		chevron: Accent.Get(th),
		face:    widgetFace(theme.Token[*text.Face]{}, TableHeaderFont, th),
		style:   lineStyle(TableHeaderSize.Get(th), TableHeaderTracking.Get(th)),
		upper:   TableHeaderUpper.Get(th),
	}
}

// TableColumn is one column of a [Table].
type TableColumn struct {
	Title string
	// Width is the column's width in logical pixels. Zero shares out
	// what the other columns leave.
	Width float32
	// End lines the column's text up at its right edge, as numbers are.
	End bool
	// Face is the face the column's cells are set in, and the theme's [Font] when unset.
	Face theme.Token[*text.Face]
}

// TableRow is what a [Table] shows for one row: a line of text for each
// column. A strong row is set apart, as a folder is among files; a
// faint row is dimmed, as a hidden file is.
type TableRow struct {
	Cells  []string
	Strong bool
	Faint  bool
	// Accent draws the row in the theme's accent colour, as for a link.
	Accent bool
	// Icon, when set, is drawn before the first cell's text, in IconInk
	// or else the row's ink, as a file's kind is.
	Icon    *icon.Icon
	IconInk *theme.Token[color.NRGBA]
}

// Table shows rows of cells under a header of column titles, and
// scrolls through them, building only the rows in view, so a table of
// a hundred thousand rows costs what the rows on screen do.
//
// The rows ask Row for their cells as they draw, so the data can change
// under the same keys. A row at rest is carried from frame to frame
// until input, a command or [gunim.UI.Invalidate] reaches the window,
// so data that changes under a key shows on the next such frame.
//
// A cursor row follows the arrow keys, Page Up and Page Down, Home and
// End, and the pointer; Enter or a double click activates it. Space
// marks it and moves on. The marked rows are the selection, and with
// none marked the cursor's row is: it sits on the selection's fill,
// which turns a quiet grey while the table is without the keyboard.
// While the table has the keyboard by Tab, or has it with rows marked,
// a ring inside the cursor's row shows where the keys are, and fades
// as it moves. The row under the pointer lights. Typing a row's first letters moves the cursor to it; see
// [Table.SetKeys] for when the table reads the names. A click on a column's title asks for the rows sorted by
// it, and again for the other way round. Columns wider than the table
// scroll sideways, the header with them, by a sideways wheel, the wheel
// with Shift held, or Left and Right.
type Table struct {
	Columns []TableColumn
	Row     func(Key) TableRow
	// OnActivate runs on the UI goroutine with the row Enter or a double
	// click activates, and OnSort with the column clicked and the
	// direction asked for. A non-nil result is sent to the application as
	// the table's intent, as with OnDragEnd.
	OnActivate func(key Key, u *gunim.UI) gunim.Intent
	OnSort     func(column int, descending bool, u *gunim.UI) gunim.Intent
	// DragRows, when set, lets rows be dragged: a press on a row and a
	// move of a few pixels drags the data it returns, with ghost under
	// the pointer, held grab from its top left. keys are the rows
	// marked when the row pressed is one of them, and that row alone
	// otherwise; at is where the press was, in the table's space. A nil
	// data drags nothing. OnDragEnd hears how the drag ended.
	DragRows  func(keys []Key, at geom.Point) (data any, ghost gunim.Node, grab geom.Point)
	OnDragEnd func(e input.DragEnd, u *gunim.UI) gunim.Intent
	// Empty is shown in the middle of the rows' room while the table has no rows, under the titles, such as an icon
	// and "This folder is empty". It fades in and out. Nil shows nothing.
	Empty gunim.Node
	// HoldCursor keeps the cursor's row where it is on screen while rows come, go and grow above it, for a table that
	// fills by itself as records arrive: the user still sees the row that Enter acts on. Rows that arrive above the
	// view then stay out of sight, so leave it off for a table whose newest rows come first.
	HoldCursor bool

	blank  *emptyNote
	laid   bool
	list   *VirtualList
	header *tableHeader
	// keys is the table's own copy of the keys, a duplicate left out, so the next SetKeys finds what changed. cursor
	// is the cursor's place in it.
	keys   []Key
	cursor int
	marked map[Key]bool
	// sorted is the column sorted by, or -1, and descending its
	// direction, as the header shows them.
	sorted     int
	descending bool
	// xs holds each column's left edge and width, from the last layout.
	xs      [][2]float32
	focused bool
	cue     ringCue
	// typed is what has been typed to find a row, and typedAt when the
	// last of it was.
	typed   string
	typedAt time.Time
	// rowH and headH are a row's height and the header's, from the last
	// layout. lift is a press on a row that may become a drag.
	rowH, headH, width float32
	lift               tableLift
	// left is how far the columns are scrolled sideways, and wide how wide they are, from the last layout.
	left, wide float32
	// names holds each row's first cell in lower case, for finding a row by typing, and named says it is made for
	// the keys set last.
	names []string
	named bool
	// viewH is the height the rows show in, from the last layout, and parts the row and column of each part a screen
	// reader was last told of, -1 for the titles.
	viewH float32
	parts [][2]int
	// folds holds how far each column shows, from 1, all of it, to 0, gone (SetColumnShown), nil for one never
	// folded; folded counts the frames they moved, for the rows to draw anew on each.
	folds  []*anim.Float
	folded uint32
	// whole holds, for each column, how strong its text is drawn as it comes back whole: while columns fold, one
	// that runs past the table's edge is drawn not at all, and fades in once it is inside, so no word shows cut.
	whole []*anim.Float
}

// tableLift is a press on a row, at, in the table's space, which a move
// far enough makes a drag; dragging says it has.
type tableLift struct {
	key      Key
	at       geom.Point
	armed    bool
	dragging bool
}

// RowAt returns the row drawn at p, in the table's space. While rows
// come, go or move, it is the row drawn there now, and none in the room
// a leaving row still takes.
func (t *Table) RowAt(p geom.Point) (Key, bool) {
	if t.rowH <= 0 || p.Y < t.headH {
		return "", false
	}
	k, ok := t.list.drawnAt(p.Y - t.headH)
	if !ok || !t.list.holds(k) {
		return "", false
	}
	return k, true
}

// RowRect returns where row key is drawn, in the table's space, which
// may be outside the part in view. For a row that is not built, it walks
// the rows between the cursor and key's row, once.
func (t *Table) RowRect(key Key) (geom.Rect, bool) {
	i := t.place(key)
	if i < 0 || t.rowH <= 0 {
		return geom.Rect{}, false
	}
	// The list looks for the row out from where place found it, and finds it at once while no row leaves.
	if top, h, ok := t.list.drawnNear(key, i); ok {
		return geom.Rc(0, t.headH+top, t.width, h), true
	}
	y := t.headH + float32(i)*t.rowH - t.list.Offset()
	return geom.Rc(0, y, t.width, t.rowH), true
}

// Header returns the height of the column titles, as last laid out.
func (t *Table) Header() float32 { return t.headH }

// HeightFor returns how tall the table is in th to show that many rows whole under its titles, for a view that sizes
// it to its rows.
func (t *Table) HeightFor(rows int, th *theme.Live) float32 {
	return TableHeaderHeight.Get(th) + float32(max(rows, 0))*TableRowHeight.Get(th)
}

// NewTable returns an empty table of columns.
func NewTable(columns ...TableColumn) *Table {
	t := &Table{Columns: columns, marked: map[Key]bool{}, sorted: -1}
	t.list = NewVirtualList(func(k Key) gunim.Node { return newTableRow(t, k) })
	// The table reads its rows itself, as parts.
	t.list.voice = listSilent
	t.list.Spacing = tableNoGap
	t.header = &tableHeader{t: t}
	return t
}

// SetKeys makes keys the table's rows, in order. The cursor stays on
// its row while the row stays, and marks on theirs. A repeated key
// follows the first row with it.
//
// It costs time in the length of the part of keys that changed, and
// only a walk of the rest, so a row renamed in a table of a hundred
// thousand rows costs what the row does. A sort changes all of them.
//
// Finding a row by typing reads each row's first cell through Row once
// for the keys set last, as the first letter is typed. Where the first
// cells change under the same keys, as a file renamed in place, call
// SetKeys again, with the same keys, for typing to find the new names.
//
// u may be nil, on a table in a window too: a row in view that goes
// then collapses from the table's next layout.
func (t *Table) SetKeys(keys []Key, u *gunim.UI) {
	lo, tail := keySpan(t.keys, keys)
	hi, khi := len(t.keys)-tail, len(keys)-tail
	known, staying, next, ok := takeSpan(t.keys[lo:hi], keys[lo:khi], t.list.holds)
	if !ok {
		// A key from the part that stays comes again in the part that changes: all of it changes.
		lo, hi = 0, len(t.keys)
		known, staying, next, _ = takeSpan(t.keys, keys, t.list.holds)
	}
	// The marks of rows gone go with them.
	if len(t.marked) > 0 {
		for k := range known {
			if !staying[k] {
				delete(t.marked, k)
			}
		}
	}
	// The cursor follows its row: rows before lo keep their places, and rows from hi move with the change.
	switch c := t.cursor; {
	case c < 0 || c >= len(t.keys) || c < lo:
	case c >= hi:
		t.cursor += len(next) - (hi - lo)
	default:
		if j := slices.Index(next, t.keys[c]); j >= 0 {
			t.cursor = lo + j
		}
	}
	t.keys = reroom(t.keys, lo, hi, len(next))
	copy(t.keys[lo:], next)
	t.named = false
	t.cursor = max(min(t.cursor, len(t.keys)-1), 0)
	if len(t.list.gone) == 0 {
		// With no row leaving, the list's order is the keys as they were, so it changes where they do.
		t.list.takeKeys(t.keys, lo, hi, lo+len(next), u)
	} else {
		t.list.SetKeys(t.keys, u)
	}
	if e := note(&t.blank, t.Empty); e != nil {
		e.show(len(t.keys) == 0, u == nil || !t.laid, u.Theme())
	}
}

// place returns key's index in the keys, or -1, looking out from where its row stands in the list while it is built,
// and from the cursor otherwise: at once for a key the table does not hold.
func (t *Table) place(key Key) int {
	if !t.list.holds(key) {
		return -1
	}
	hint := t.cursor
	if r, ok := t.list.live[key]; ok {
		hint = r.at
	}
	return seek(t.keys, key, hint)
}

// on says key is the cursor's row.
func (t *Table) on(key Key) bool {
	return t.cursor >= 0 && t.cursor < len(t.keys) && t.keys[t.cursor] == key
}

// SetSorted shows the header's arrow on column, pointing the way the
// rows run; -1 shows none.
func (t *Table) SetSorted(column int, descending bool) {
	t.sorted, t.descending = column, descending
}

// Cursor returns the cursor's row, and false for an empty table.
func (t *Table) Cursor() (Key, bool) {
	if t.cursor < 0 || t.cursor >= len(t.keys) {
		return "", false
	}
	return t.keys[t.cursor], true
}

// SetCursor puts the cursor on key's row, scrolling it into view. It
// walks the rows between the cursor and key's row when that row is not
// built.
func (t *Table) SetCursor(key Key, u *gunim.UI) {
	if i := t.place(key); i >= 0 {
		t.move(i, u)
	}
}

// JumpTo puts the cursor on key and the view on it at once, at the top
// when it is in the first screenful. It is for a table showing rows that
// are new rather than moved, as a file list does for a folder just
// opened: its rows appear in place instead of gliding in from wherever
// the rows before were scrolled to. It walks the rows between the cursor
// and key's row when that row is not built.
func (t *Table) JumpTo(key Key, u *gunim.UI) {
	t.cursor = max(t.place(key), 0)
	if len(t.keys) == 0 {
		t.cursor = 0
	}
	h := TableRowHeight.Get(u.Theme())
	y := float32(t.cursor) * h
	page := t.list.viewport
	if y+h <= page || page <= 0 {
		y = 0
	} else {
		y -= (page - h) / 2
	}
	t.list.jumpToY(y)
	u.Invalidate()
}

// Offset is how far the table is scrolled, for putting it back later
// with ShowAt.
func (t *Table) Offset() float32 { return t.list.Offset() }

// ShowAt is JumpTo with the view put back where it was, offset down,
// as a file list does going back to a folder: the rows are where the
// user left them. The cursor's row is kept in view. It walks the rows
// between the cursor and key's row when that row is not built, as
// JumpTo does.
func (t *Table) ShowAt(key Key, offset float32, u *gunim.UI) {
	t.JumpTo(key, u)
	h := TableRowHeight.Get(u.Theme())
	y := float32(t.cursor) * h
	page := t.list.viewport
	if page > 0 {
		offset = min(max(offset, y+h-page), y)
	}
	t.list.jumpToY(max(0, offset))
	// Put back as it was, the rows come at once, rather than growing
	// in as a folder new to the list does.
	t.list.still = true
}

// Marked returns the marked rows, in the table's order.
func (t *Table) Marked() []Key {
	var out []Key
	for _, k := range t.keys {
		if t.marked[k] {
			out = append(out, k)
		}
	}
	return out
}

// ClearMarks unmarks every row.
func (t *Table) ClearMarks() { clear(t.marked) }

// SetMarked marks the rows keys, and no others; a key the table does
// not hold is left out.
func (t *Table) SetMarked(keys []Key) {
	clear(t.marked)
	for _, k := range keys {
		if t.list.holds(k) {
			t.marked[k] = true
		}
	}
}

func (t *Table) move(i int, u *gunim.UI) {
	if len(t.keys) == 0 {
		return
	}
	t.cursor = min(max(i, 0), len(t.keys)-1)
	// Where the row stands, which differs from its place in the order while rows move.
	t.list.RevealKey(t.keys[t.cursor], u)
}

// SetColumnShown shows column i, or takes it away, for a table that fits its columns to the room it has. A column
// going fades its titles and cells out where they stand, and then narrows to nothing, the columns after it gliding
// over, so no part of a word shows cut on the way; one coming widens first and its text fades in after. The rest
// share out its room as it goes, as they share all room. A column taken away is left out of what a screen reader
// is told. u may be nil, and before the first layout the column is shown or gone at once.
func (t *Table) SetColumnShown(i int, shown bool, u *gunim.UI) {
	if i < 0 || i >= len(t.Columns) || shown == t.ColumnShown(i) {
		return
	}
	if len(t.folds) < len(t.Columns) {
		t.folds = append(t.folds, make([]*anim.Float, len(t.Columns)-len(t.folds))...)
	}
	if t.folds[i] == nil {
		t.folds[i] = anim.NewFloat(1)
	}
	to := anim.OnOff(shown)
	if !t.laid || u == nil {
		t.folds[i].Jump(to)
		return
	}
	t.folds[i].Animate(to, Settle.Get(u.Theme()))
	u.Invalidate()
}

// ColumnShown reports whether column i is shown (SetColumnShown).
func (t *Table) ColumnShown(i int) bool {
	return i >= len(t.folds) || t.folds[i] == nil || t.folds[i].Target() > 0
}

// columnShows is how much of column i shows: how much of its width it takes, and how strong its text is drawn.
// Going, the text fades in the first half of the way, at the column's full width, and the width goes in the second.
func (t *Table) columnShows(i int) (width, ink float32) {
	if i >= len(t.folds) || t.folds[i] == nil {
		return 1, t.wholeShows(i)
	}
	v := t.folds[i].Value()
	return clamp01(2 * v), clamp01(2*v-1) * t.wholeShows(i)
}

// wholeShows is how strong column i's text is drawn as it comes back whole (whole).
func (t *Table) wholeShows(i int) float32 {
	if i >= len(t.whole) || t.whole[i] == nil {
		return 1
	}
	return clamp01(t.whole[i].Value())
}

// folding reports whether a column is folding now.
func (t *Table) folding() bool {
	for _, f := range t.folds {
		if f != nil && f.Value() != f.Target() {
			return true
		}
	}
	return false
}

// fitWhole hides, while columns fold, the text of each column that runs past the table's edge, as a column going
// leaves the others wider than the table for a moment; one inside again, or any once the columns rest, fades back.
func (t *Table) fitWhole(width float32, th *theme.Live) {
	folding := t.folding()
	for i, xw := range t.xs {
		past := folding && t.left == 0 && xw[0]+xw[1] > width+0.5 && xw[1] > 0
		if len(t.whole) <= i {
			if !past {
				continue
			}
			t.whole = append(t.whole, make([]*anim.Float, i+1-len(t.whole))...)
		}
		w := t.whole[i]
		switch {
		case past && w == nil:
			t.whole[i] = anim.NewFloat(0)
		case past:
			w.Jump(0)
		case w != nil && w.Target() < 1:
			w.Animate(1, Quick.Get(th))
		}
	}
}

// Step implements [gunim.Animator]: the columns folding (SetColumnShown).
func (t *Table) Step(dt time.Duration) bool {
	moving := false
	for _, f := range t.folds {
		if f != nil && f.Step(dt) {
			moving = true
		}
	}
	for _, f := range t.whole {
		if f != nil && f.Step(dt) {
			moving = true
		}
	}
	if moving {
		t.folded++
	}
	return moving
}

// Children implements [gunim.Composite]: the titles, the rows, and the Empty node while it shows.
func (t *Table) Children() []gunim.Node {
	e := note(&t.blank, t.Empty)
	if e != nil && !t.laid {
		e.show(len(t.keys) == 0, true, nil)
	}
	if e.held() {
		return []gunim.Node{t.header, t.list, e}
	}
	return []gunim.Node{t.header, t.list}
}

// selects reports whether row k is selected: marked, or the cursor's row while none is.
func (t *Table) selects(k Key) bool {
	if len(t.marked) > 0 {
		return t.marked[k]
	}
	return t.on(k)
}

// ringShown reports whether the cursor's ring shows: while the table has the keyboard by Tab, or has it
// with rows marked, where the fill no longer shows the cursor.
func (t *Table) ringShown() bool {
	return t.focused && (t.cue.on || len(t.marked) > 0) && len(t.keys) > 0
}

// Focusable implements [gunim.Focusable].
func (t *Table) Focusable() bool { return true }

// Handle implements [gunim.Handler]: the keys that move the cursor,
// mark and activate. Other keys go on, to the application's shortcuts.
func (t *Table) Handle(e input.Event, u *gunim.UI) bool {
	switch e := e.(type) {
	case input.DragEnd:
		t.lift = tableLift{}
		u.Invalidate()
		if t.OnDragEnd != nil {
			send(u, t, t.OnDragEnd(e, u))
		}
		return true
	case input.FocusGained:
		t.focused = true
		u.Invalidate()
		return true
	case input.FocusRing:
		t.cue.follow(e)
		u.Invalidate()
		return true
	case input.FocusLost:
		t.focused = false
		u.Invalidate()
		return true
	case input.TextInput:
		t.find(e, u)
		return true
	case input.Scroll:
		// A wheel turned sideways under no row, such as below the last; a row has had one turned both ways.
		if e.Delta.Y != 0 && !e.Mods.Has(input.ModShift) {
			return false
		}
		return t.wheel(e, u)
	case input.KeyPress:
		if e.Mods.Has(input.ModControl) || e.Mods.Has(input.ModAlt) {
			return false
		}
		// A typed press leaves it to the text, which finds a row; Space
		// while finding goes into the name.
		if e.Typed && (e.Key != input.KeySpace || t.finding(e.Time)) {
			return true
		}
		page := max(1, int(t.pageRows(u)))
		switch e.Key {
		case input.KeyUp:
			t.move(t.cursor-1, u)
		case input.KeyDown:
			t.move(t.cursor+1, u)
		case input.KeyPageUp:
			t.move(t.cursor-page, u)
		case input.KeyPageDown:
			t.move(t.cursor+page, u)
		case input.KeyHome:
			t.move(0, u)
		case input.KeyEnd:
			t.move(len(t.keys)-1, u)
		case input.KeyLeft, input.KeyRight:
			// Scroll columns wider than the table sideways, and are left to the application otherwise.
			dx := ScrollLine.Get(u.Theme())
			if e.Key == input.KeyLeft {
				dx = -dx
			}
			return t.scrollBy(dx, u)
		case input.KeyEnter, input.KeyKPEnter:
			// Held down, the key opens the row once.
			if k, ok := t.Cursor(); ok && t.OnActivate != nil && !e.Repeat {
				act(u, t, gunim.CuePress, t.OnActivate, k)
			}
		case input.KeyBackspace:
			// Takes back a letter of a name being found, and is left to
			// the application otherwise.
			if !t.finding(when(e.Time, u)) {
				return false
			}
			typed := []rune(t.typed)
			t.typed = string(typed[:len(typed)-1])
			t.typedAt = when(e.Time, u)
			t.findTyped(u)
		case input.KeyEscape:
			// Gives up finding, and is left to the application when
			// nothing is being found.
			if !t.finding(when(e.Time, u)) {
				return false
			}
			t.typed = ""
		case input.KeySpace, input.KeyInsert:
			if k, ok := t.Cursor(); ok {
				t.marked[k] = !t.marked[k]
				if !t.marked[k] {
					delete(t.marked, k)
				}
				t.move(t.cursor+1, u)
			}
		default:
			return false
		}
		return true
	}
	return false
}

// when is an event's time, or now by u's clock for one that carries none.
func when(at time.Time, u *gunim.UI) time.Time {
	if at.IsZero() {
		return u.Clock()
	}
	return at
}

// findPause is how long typing rests before a new name starts.
const findPause = time.Second

// KeepsKey implements [gunim.KeyKeeper]: a Space while a name to find is typed goes into it.
func (t *Table) KeepsKey(e input.KeyPress, u *gunim.UI) bool {
	return e.Key == input.KeySpace && !e.Mods.Has(input.ModControl) && !e.Mods.Has(input.ModAlt) && t.finding(when(e.Time, u))
}

// TakesEscape implements [gunim.EscapeTaker]: while Escape gives up finding a name typed.
func (t *Table) TakesEscape(u *gunim.UI) bool { return t.finding(u.Clock()) }

func (t *Table) finding(now time.Time) bool {
	return t.typed != "" && now.Sub(t.typedAt) < findPause
}

// find moves the cursor to the first row whose first cell starts with
// what has been typed, whatever its case. Typing after a pause starts
// a new name.
func (t *Table) find(e input.TextInput, u *gunim.UI) {
	now := when(e.Time, u)
	if !t.finding(now) {
		t.typed = ""
		// A name never starts with a space: that one marked a row.
		if strings.TrimSpace(e.Text) == "" {
			return
		}
	}
	t.typed += strings.ToLower(e.Text)
	t.typedAt = now
	t.findTyped(u)
}

// findTyped moves the cursor to the first row whose first cell starts
// with what has been typed. The first cells are read once for the keys
// set last, as the first letter is typed.
func (t *Table) findTyped(u *gunim.UI) {
	if t.Row == nil || t.typed == "" {
		return
	}
	if !t.named {
		t.names = t.names[:0]
		for _, k := range t.keys {
			name := ""
			if row := t.Row(k); len(row.Cells) > 0 {
				name = strings.ToLower(row.Cells[0])
			}
			t.names = append(t.names, name)
		}
		t.named = true
	}
	for i, name := range t.names {
		if strings.HasPrefix(name, t.typed) {
			t.move(i, u)
			return
		}
	}
}

// ScrollsAlong implements [gunim.WheelScroller]: true for a sideways wheel while the columns are wider than the
// table. The rows' list answers for the wheel turned up and down.
func (t *Table) ScrollsAlong(delta geom.Point) bool { return delta.X != 0 && t.wide > t.width }

// wheel scrolls the columns sideways for a sideways wheel, or one turned with Shift held, where they are wider than
// the table. It leaves the rest to the rows.
func (t *Table) wheel(e input.Scroll, u *gunim.UI) bool {
	dx, dy := e.Delta.X, e.Delta.Y
	if e.Mods.Has(input.ModShift) && dx == 0 {
		dx, dy = dy, 0
	}
	if dx == 0 || t.wide <= t.width {
		return false
	}
	t.scrollBy(-dx, u)
	return dy == 0
}

// scrollBy scrolls the columns sideways by dx, and reports whether they moved.
func (t *Table) scrollBy(dx float32, u *gunim.UI) bool {
	to := max(0, min(t.left+dx, t.wide-t.width))
	if to == t.left {
		return false
	}
	t.left = to
	u.Invalidate()
	return true
}

// pageRows is how many rows the table shows at once.
func (t *Table) pageRows(u *gunim.UI) float32 {
	h := TableRowHeight.Get(u.Theme())
	if b, ok := u.Bounds(t.list); ok && h > 0 {
		return float32(math.Floor(float64(b.Size().H / h)))
	}
	return 10
}

// Layout implements [gunim.Node]. The table fills the space it is
// given: the header along the top, the rows under it.
func (t *Table) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	own := c.Max
	// Every row is as tall, so a row not laid out yet is where it will
	// be: a view put back far down a table stays on the rows it showed.
	t.list.Estimate = TableRowHeight.Get(f.Theme)
	t.list.Hold = ""
	if t.HoldCursor {
		t.list.Hold, _ = t.Cursor()
	}
	// The columns start where a row's band does, so a cell's text keeps its padding inside the band.
	pad := RowInset.Get(f.Theme)
	// Fixed columns take their widths; the rest share what is left.
	// A column folding takes the part of its width it shows; one sharing counts for that part of a share.
	fixed, shared := float32(0), float32(0)
	for i, col := range t.Columns {
		part, _ := t.columnShows(i)
		if col.Width > 0 {
			fixed += col.Width * part
		} else {
			shared += part
		}
	}
	// A shared column keeps a width to read, and the columns scroll sideways where that leaves them wider than the
	// table.
	share := max(0, own.W-fixed-2*pad) / max(shared, 1)
	share = max(share, tableShared)
	t.xs = t.xs[:0]
	x := pad
	for i, col := range t.Columns {
		w := col.Width
		if w <= 0 {
			w = share
		}
		part, _ := t.columnShows(i)
		w *= part
		t.xs = append(t.xs, [2]float32{x, w})
		x += w
	}
	t.fitWhole(own.W, f.Theme)
	hh := TableHeaderHeight.Get(f.Theme)
	t.rowH, t.headH, t.width, t.wide, t.viewH = TableRowHeight.Get(f.Theme), hh, own.W, x+pad, max(0, own.H-hh)
	t.left = max(0, min(t.left, t.wide-own.W))
	body := geom.Sz(own.W, max(0, own.H-hh))
	head, list := kids.Of(t.header), kids.Of(t.list)
	head.Layout(gunim.Tight(geom.Sz(own.W, hh)))
	head.Place(geom.Point{})
	list.Layout(gunim.Tight(body))
	list.Place(geom.Pt(0, hh))
	if t.blank != nil {
		e := kids.Of(t.blank)
		e.Layout(gunim.Tight(body))
		e.Place(geom.Pt(0, hh))
	}
	t.laid = true
	return own
}

// Paint implements [gunim.Node].
func (t *Table) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	th := f.Theme
	// Drawn last, over the rest: the group's ring, only while no row has the cursor to show the keyboard is here.
	defer func() {
		if t.cue.whole && len(t.keys) == 0 {
			GroupRing(p, geom.Rect{Max: box.Point()}, 0, 1, th)
		}
	}()
	// The columns scrolled sideways keep inside the table.
	defer p.Layer(paint.LayerOpts{Bounds: geom.Rect{Max: box.Point()}, Opacity: 1, Clip: true})()
	for k := range kids.All {
		k.Paint(p)
	}
}

// tableShared is the narrowest a column that shares the table's width becomes; past that the columns scroll
// sideways.
const tableShared = 64

// cellText shapes s for a cell width wide, as one line, and says how
// much of it shows there, and whether it fits: text that does not is
// cut where the cell ends, fading out before it, as [text.Run.PaintFaded]
// draws it.
func cellText(cache *shapedText, face *text.Face, s string, size, width float32) (run text.Run, shown float32, fits bool) {
	run = cache.shape(face, s, size)
	return run, min(run.Advance, max(width, 0)), run.Advance <= max(width, 0)+0.5
}

// tableHeader is a table's row of column titles.
type tableHeader struct {
	t      *Table
	titles []shapedText
	// shown holds each title as the header shows it, in capitals where the theme says so.
	shown []capitals
	click Clicker
}

// Layout implements [gunim.Node].
func (h *tableHeader) Layout(c gunim.Constraints, _ gunim.Frame, _ gunim.Children) geom.Size {
	return c.Max
}

// Paint implements [gunim.Node]: the titles on the header's fill, over its rule. The title the rows are sorted by
// takes the stronger ink, with a chevron in the accent pointing the way they run.
func (h *tableHeader) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	t := h.t
	th := f.Theme
	look := headerLookIn(th)
	if len(h.titles) != len(t.Columns) {
		h.titles = make([]shapedText, len(t.Columns))
		h.shown = make([]capitals, len(t.Columns))
	}
	if look.fill.A > 0 {
		p.RRect(geom.Rc(0, 0, box.W, box.H), 0, paint.Solid(look.fill))
	}
	pad := TableCellPadding.Get(th)
	arrow := sortArrowIn(th)
	for i, c := range t.Columns {
		if i >= len(t.xs) {
			break
		}
		x, w := t.xs[i][0]-t.left, t.xs[i][1]
		if x > box.W || x+w < 0 {
			continue
		}
		ink := look.ink
		// A sorted title leaves room in its column for its chevron.
		room := w - 2*pad
		if i == t.sorted {
			ink = look.sorted
			room -= arrow + sortGap
		}
		_, shows := t.columnShows(i)
		if room <= 0 || shows <= 0 {
			continue
		}
		ink.A = uint8(float32(ink.A)*shows + 0.5)
		run := h.titles[i].shapeStyle(look.face, h.shown[i].of(c.Title, look.upper), look.style)
		shown := min(run.Advance, room)
		at := x + pad
		if c.End {
			at = x + w - pad - shown
			if i == t.sorted {
				at -= arrow + sortGap
			}
		}
		run.PaintFaded(p, geom.Pt(at, (box.H-run.Height())/2), ink, room, TextFade.Get(th))
		if i == t.sorted {
			// The chevron after the title, pointing the way the rows run.
			chevron := look.chevron
			chevron.A = uint8(float32(chevron.A)*shows + 0.5)
			paintSort(p, th, geom.Pt(at+shown+sortGap+arrow/2, box.H/2), !t.descending, chevron)
		}
	}
	p.RRect(geom.Rc(0, box.H-1, box.W, 1), 0, paint.Solid(look.rule))
}

// Handle implements [gunim.Handler]: a click on a title sorts by it.
func (h *tableHeader) Handle(e input.Event, u *gunim.UI) bool {
	t := h.t
	switch e := e.(type) {
	case input.Scroll:
		return t.wheel(e, u)
	case input.PointerDown:
		i := h.titleAt(e.Pos)
		if i < 0 || e.Button != input.ButtonPrimary {
			return false
		}
		h.click.Press(e, i)
		return true
	case input.PointerUp:
		i := h.titleAt(e.Pos)
		if h.click.Release(e, i) {
			h.sort(i, u)
		}
		return true
	}
	return false
}

// sort asks for the rows sorted by column i, the other way round where they are already.
func (h *tableHeader) sort(i int, u *gunim.UI) {
	t := h.t
	desc := false
	if i == t.sorted {
		desc = !t.descending
	}
	t.SetSorted(i, desc)
	if t.OnSort != nil {
		send(u, t, t.OnSort(i, desc, u))
	}
	u.Invalidate()
}

// titleAt returns the column whose title is at p, or -1.
func (h *tableHeader) titleAt(p geom.Point) int {
	if p.Y < 0 || p.Y >= h.t.headH {
		return -1
	}
	for i, col := range h.t.xs {
		if x := col[0] - h.t.left; p.X >= x && p.X < x+col[1] {
			return i
		}
	}
	return -1
}

// tableRow is one row of a table, drawing its cells from the table's
// Row.
type tableRow struct {
	anim.Group
	t   *Table
	key Key
	// hot follows the pointer over the row, sel the row being selected, focus the table having the keyboard, which
	// turns the selection's fill from grey to the accent, and ring the cursor's ring.
	hot, sel, focus, ring rowFade
	cells                 []shapedText
	// key is the last SteadyKey, and keyed it boxed, handed out again while it holds so a frame allocates none.
	steady tableRowKey
	keyed  any
}

func newTableRow(t *Table, k Key) *tableRow {
	r := &tableRow{t: t, key: k, hot: newRowFade(), sel: newRowFade(), focus: newRowFade(), ring: newRowFade()}
	r.hot.aimed = true
	r.Add(r.hot.Float, r.sel.Float, r.focus.Float, r.ring.Float)
	return r
}

// tableRowKey is what a row draws, beside its data, which input, a command or an Invalidate brings: a row at rest
// is carried while it holds.
type tableRowKey struct {
	th                         *theme.Live
	left, width                float32
	sel, focus, ring, hot, dim bool
	columns                    int
	folded                     uint32
}

// SteadyKey implements [gunim.Steady]: a row at rest draws the same until its state, the theme or the columns'
// sideways scroll change, or the columns fold. Its springs moving draw it anew.
func (r *tableRow) SteadyKey(f gunim.Frame) (any, bool) {
	t := r.t
	k := tableRowKey{
		th: f.Theme, left: t.left, width: t.width,
		sel: t.selects(r.key), focus: t.focused, ring: t.on(r.key) && t.ringShown(),
		hot: r.hot.Target() > 0, dim: r.dimmed(), columns: len(t.xs), folded: t.folded,
	}
	if r.keyed == nil || k != r.steady {
		r.steady, r.keyed = k, k
	}
	return r.keyed, true
}

// dimmed reports whether the row is on its way elsewhere, dragged.
func (r *tableRow) dimmed() bool {
	t := r.t
	return t.lift.dragging && (t.lift.key == r.key || t.marked[t.lift.key] && t.marked[r.key])
}

// Layout implements [gunim.Node]. The selection's fill, its colour and the cursor's ring fade to the row's state.
func (r *tableRow) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	t := r.t
	r.sel.aim(t.selects(r.key), f.Theme)
	r.focus.aim(t.focused, f.Theme)
	r.ring.aim(t.on(r.key) && t.ringShown(), f.Theme)
	return c.Constrain(geom.Sz(c.Max.W, TableRowHeight.Get(f.Theme)))
}

// Paint implements [gunim.Node]: the band of its hover, its selection and its cursor, then its cells.
func (r *tableRow) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	t := r.t
	th := f.Theme
	look := RowLook{Hover: r.hot.at(), Select: r.sel.at(), Focus: r.focus.at(), Cursor: r.ring.at()}
	if t.marked[r.key] {
		look.SelectFill = TableMark
	}
	// Its springs only fade the band, so it stays on whole pixels.
	func() {
		defer p.Still()()
		PaintRow(p, RowBand(box.W, 0, box.H, th), look, th)
	}()
	if t.Row == nil {
		return
	}
	row := t.Row(r.key)
	if len(r.cells) != len(t.Columns) {
		r.cells = make([]shapedText, len(t.Columns))
	}
	ink := Ink.Get(th)
	switch {
	case row.Accent:
		ink = Accent.Get(th)
	case row.Strong:
		ink = TableStrong.Get(th)
	case row.Faint:
		ink.A /= 2
	}
	size := TextSize.Get(th)
	if r.dimmed() {
		// On its way elsewhere: dimmed while it is dragged.
		ink.A /= 2
	}
	pad, side, gap := TableCellPadding.Get(th), IconSize.Get(th), TableIconGap.Get(th)
	for i, s := range row.Cells {
		if i >= len(t.xs) {
			break
		}
		x, w := t.xs[i][0]-t.left, t.xs[i][1]
		_, shows := t.columnShows(i)
		if x > box.W || x+w < 0 || shows <= 0 {
			continue
		}
		ink := ink
		ink.A = uint8(float32(ink.A)*shows + 0.5)
		x, w = x+pad, w-2*pad
		if i == 0 && row.Icon != nil && w >= side {
			// The icon first, the text after it, where the column has room for it.
			c := ink
			if row.IconInk != nil {
				c = row.IconInk.Get(th)
				c.A = min(c.A, ink.A)
			}
			drawIcon(p, th, row.Icon, geom.Rc(x, (box.H-side)/2, side, side), c, 1)
			x, w = x+side+gap, w-side-gap
		}
		if w <= 0 {
			continue
		}
		run, shown, _ := cellText(&r.cells[i], faceIn(t.Columns[i].Face, th), s, size, w)
		at := x
		if t.Columns[i].End {
			at = x + w - shown
		}
		run.PaintFaded(p, geom.Pt(at, (box.H-run.Height())/2), ink, w, TextFade.Get(th))
	}
}

// Handle implements [gunim.Handler]: a press puts the cursor on the
// row, and a double click activates it.
//
// With DragRows set, a press and a move of a few pixels drags the row,
// or the rows marked when it is one of them.
func (r *tableRow) Handle(e input.Event, u *gunim.UI) bool {
	t := r.t
	switch e := e.(type) {
	case input.PointerEnter:
		r.hot.aim(true, u.Theme())
		return false
	case input.PointerLeave:
		r.hot.aim(false, u.Theme())
		return false
	case input.Scroll:
		// A sideways wheel scrolls the columns, before the list takes the wheel to scroll the rows.
		return t.wheel(e, u)
	case input.PointerMove:
		if !t.lift.armed || t.lift.dragging || t.lift.key != r.key {
			return false
		}
		if d := r.inTable(e.Pos, u).Sub(t.lift.at); d.X*d.X+d.Y*d.Y >= pickUp*pickUp {
			t.startDrag(u)
		}
		return true
	case input.PointerUp:
		armed := t.lift.armed
		if !t.lift.dragging {
			t.lift = tableLift{}
		}
		return armed
	case input.PointerDown:
		if e.Button != input.ButtonPrimary {
			return false
		}
		if i := t.place(r.key); i >= 0 {
			t.cursor = i
			u.Invalidate()
		}
		if e.Clicks == 2 && t.OnActivate != nil {
			t.lift = tableLift{}
			act(u, t, gunim.CuePress, t.OnActivate, r.key)
			return true
		}
		if t.DragRows != nil {
			t.lift = tableLift{key: r.key, at: r.inTable(e.Pos, u), armed: true}
		}
		return true
	}
	return false
}

// inTable returns p, in the row's space, in the table's.
func (r *tableRow) inTable(p geom.Point, u *gunim.UI) geom.Point {
	rb, ok1 := u.Bounds(r)
	tb, ok2 := u.Bounds(r.t)
	if !ok1 || !ok2 {
		return p
	}
	return p.Add(rb.Min.Sub(tb.Min))
}

// startDrag drags the row pressed, or the rows marked with it.
func (t *Table) startDrag(u *gunim.UI) {
	keys := []Key{t.lift.key}
	if t.marked[t.lift.key] {
		keys = t.Marked()
	}
	data, ghost, grab := t.DragRows(keys, t.lift.at)
	if data == nil {
		t.lift = tableLift{}
		return
	}
	t.lift.dragging = true
	u.StartDrag(t, data, ghost, grab)
	u.Invalidate()
}

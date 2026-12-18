package widget

import (
	"image/color"
	"math"
	"slices"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// Tree tokens. The cursor's pill takes the row tokens: [RowSelect], [RowSelectIdle], [RowCursor], [RowMark],
// [RowInset] and [RowRadius].
var (
	TreeRowHeight = theme.TextRow("tree.row", 26)
	// TreeIndent is how far each level sits in from the one above it.
	TreeIndent = theme.Length("tree.indent", 16)
	// TreeHover lights the row under the pointer. Unset, it is [RowHover], as [RowInk] makes it.
	TreeHover = theme.Color("tree.hover", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0x0d})
	// TreeGuide draws the lines that run down beside each open branch's rows.
	TreeGuide = theme.Color("tree.guide", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x12})
	// TreeBranch colours a branch's icon, as a folder's. Unset, it is [Accent].
	TreeBranch = theme.Color("tree.branch", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0xff})
	// TreePadding is the room at either end of a row, inside its band, TreeChevron the size of a branch's chevron,
	// and TreeIconGap the room after a row's icon.
	TreePadding = theme.Length("tree.padding", 8)
	TreeChevron = theme.Length("tree.chevron", 14)
	TreeIconGap = theme.Length("tree.icon.gap", 8)
	// TreeTextSize is the size of a row's text. Unset, it is [TextSize]. TreeDetailSize is the size of its quiet
	// detail at the right end; unset, it is TextSize at 92%.
	TreeTextSize   = theme.FontSize("tree.text.size", 14)
	TreeDetailSize = theme.FontSize("tree.detail.size", 12.9)
	// TreeMarkInk colours the line that shows where a drop between rows lands, or [Accent] unset. TreeMarkWidth is how
	// thick it is, and TreeMarkRing the size of the ring at its start.
	TreeMarkInk   = theme.Color("tree.mark.ink", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0xff})
	TreeMarkWidth = theme.Length("tree.mark.width", 2)
	TreeMarkRing  = theme.Length("tree.mark.ring", 8)
	treeNoGap     = theme.Length("tree.gap", 0)
)

// TreeItem is what a [Tree] shows for one row.
type TreeItem struct {
	Text string
	// Depth is how many branches the row sits under.
	Depth int
	// Branch says the row can open, as a folder can, and Open that it is.
	Branch, Open bool
	// Icon is drawn before the text, in IconInk or else the text's ink. A branch without one shows a folder.
	Icon    *icon.Icon
	IconInk *theme.Token[color.NRGBA]
	// Detail is quiet text at the row's right end, such as a file's size.
	Detail string
	// Faint dims the row, as for a note or a file that cannot be shown.
	Faint bool
	// Renames says the row's text can be changed in place, by a double click or F2, where the tree has an OnRename.
	// With the tree's DoubleClick, a double click opens the row instead, and F2 alone renames it.
	Renames bool
	// Face is the text's face, and the theme's [Font] when unset.
	Face theme.Token[*text.Face]
}

// Tree shows a hierarchy as rows, a branch's rows under it and set in, and scrolls through them, building only the
// rows in view.
//
// The application keeps the hierarchy and gives the tree the rows of the open branches, in order, with SetKeys. Rows
// that arrive grow into place and rows that go collapse, so a branch opens and shuts with motion, and its chevron
// turns as it does. The row under the pointer lights. The cursor's row sits on the selection's pill, which slides
// to it, with the row mark at its left, and turns a quiet grey while the tree is without the keyboard. While the tree has the keyboard by Tab, a
// ring inside the pill shows where the keys are. The arrow keys move the cursor, Right and Left open and
// shut branches, and Enter, Space or a click activates the row; with DoubleClick, a double click does, and a click only
// moves the cursor. A row cut short shows its whole text in a tooltip.
// A row that takes a drop rings in the accent while something it takes is dragged over it. With AcceptDropAt, a drop
// can also land between rows, where a line fades in and glides from place to place. With DragRow, the rows themselves
// can be dragged, each dimming while it is away.
//
// With OnRename, a double click or F2 on a row whose item Renames opens a field over its text, as [Tree.Rename] does,
// or F2 alone with DoubleClick:
// Enter or a click elsewhere keeps the name, and Escape leaves it as it was. With OnMenu, a right click, the Menu key
// or Shift+F10 asks for a row's menu.
// A row at rest is carried from frame to frame until input, a command or [gunim.UI.Invalidate] reaches the window.
type Tree struct {
	anim.Group
	Item func(Key) TreeItem
	// OnActivate runs on the UI goroutine with the row a click, Enter or Space activates, such as to open a branch
	// or show a file. A non-nil result is sent to the application as the tree's intent.
	OnActivate func(key Key, u *gunim.UI) gunim.Intent
	// DoubleClick has a click only put the cursor on its row, and a double click activate it, as in a file manager.
	// A click on a branch's chevron still opens and shuts it, Enter and Space still activate the cursor's row, and
	// F2 alone renames a row.
	DoubleClick bool
	// OnSelect runs on the UI goroutine as the user puts the cursor on another row: by a click, a key, a right click
	// or a screen reader. SetCursor sends nothing. A non-nil result is sent to the application as the tree's intent.
	OnSelect func(key Key, u *gunim.UI) gunim.Intent
	// AcceptDrop says whether the row key takes a drop of data: a value dragged in the application, or
	// [input.Files] from another program. Nil takes no drop.
	AcceptDrop func(key Key, data any) bool
	// OnDrop runs on the UI goroutine with a drop on a row AcceptDrop takes. A non-nil result is sent to the
	// application as the tree's intent.
	OnDrop func(key Key, d input.Drop, u *gunim.UI) gunim.Intent
	// HintDrop, when set, says what a drop on the row would do as the drag moves over it, for the picture the drag
	// carries to show, such as a [DropHint]. It is asked for rows AcceptDrop refuses too, to say why: such a row
	// answers a non-nil hint without ringing, and a drop on it is not taken.
	HintDrop func(key Key, e input.DragOver) any
	// AcceptDropAt, when set, has drops land between rows too, and it, HintDropAt and OnDropAt are asked in place of
	// AcceptDrop, HintDrop and OnDrop. The top of a row stands for the place before it, the bottom for the place after
	// it and the middle for the row itself; a row that takes nothing into it is split in two. The bottom of a row with
	// rows under it is the place before the first of those. The room under the last row has the key "".
	AcceptDropAt func(key Key, spot TreeSpot, data any) bool
	HintDropAt   func(key Key, spot TreeSpot, e input.DragOver) any
	OnDropAt     func(key Key, spot TreeSpot, d input.Drop, u *gunim.UI) gunim.Intent
	// DragRow, when set, lets rows be dragged: a press on a row and a move of a few pixels drags the data it returns,
	// with ghost under the pointer, held grab from its top left. at is where the press was, in the tree's space. A nil
	// data drags nothing, and the press stays a click. OnDragEnd hears how the drag ended.
	DragRow   func(key Key, at geom.Point) (data any, ghost gunim.Node, grab geom.Point)
	OnDragEnd func(e input.DragEnd, u *gunim.UI) gunim.Intent
	// OnMenu runs on the UI goroutine as a menu is asked for, at a place in the tree's space: on the row key, which the
	// cursor moves to, or with the key "" in the room under the rows. Open the menu with the [ContextMenu] round the
	// tree, by its Open.
	OnMenu func(key Key, at geom.Point, u *gunim.UI) gunim.Intent
	// OnRename runs on the UI goroutine with the new text of a row renamed in place, trimmed. The row shows it once
	// Item gives it. Nil turns renaming off.
	OnRename func(key Key, name string, u *gunim.UI) gunim.Intent
	// OnRenameCancel runs on the UI goroutine as a rename ends with the text as it was, such as to take away a row
	// added to be named.
	OnRenameCancel func(key Key, u *gunim.UI) gunim.Intent
	// CheckName, when set, says what is wrong with a name typed for key, such as "Name already used", or "" for
	// nothing. Enter does not keep a name with a problem: the field shows it.
	CheckName func(key Key, name string) string
	// Empty is shown in the middle of the tree while it has no rows, such as an icon and "No files". It fades in
	// and out. Nil shows nothing.
	Empty gunim.Node

	blank *emptyNote
	// focus turns the pill from grey to the selection's fill as the tree has the keyboard, and ring is the cursor's
	// ring.
	focus, ring rowFade
	laid        bool

	list *VirtualList
	// keys is the tree's own copy of the keys, so the next SetKeys finds what changed.
	keys   []Key
	cursor Key
	// at is the cursor's place, kept when its row goes so the keys carry on from there.
	at      int
	focused bool
	cue     ringCue
	// pill is the band on the cursor's row, which glides to it as it moves.
	pill *RowGlide
	tip  PartTip
	rowH float32
	// places is where each row stands among its branch's rows, by its place in keys, for a screen reader, counted
	// when placed is false and one asks. depths holds each row's depth, by its place in keys, -1 for one still to
	// read.
	places []treePlace
	placed bool
	depths []int32
	// asked is whether a screen reader asked each branch to be open, since the last SetKeys, which brings the
	// application's answer: a second ask for the same asks nothing more.
	asked map[Key]bool
	// edit is the field over the row being renamed, nil for none.
	edit *treeEdit
	// carry is a press on a row that may become a drag, and mark the line where a drop between rows lands.
	carry treeCarry
	mark  treeMark
}

// treePlace is where a row stands among the rows of its branch: its number there, from 1, and the branch's set of
// rows, an index into the sizes counted with it.
type treePlace struct{ pos, set int32 }

// NewTree returns an empty tree.
func NewTree() *Tree {
	t := &Tree{at: -1, pill: NewRowGlide(), focus: newRowFade(),
		ring: newRowFade(), mark: newTreeMark()}
	t.list = NewVirtualList(func(k Key) gunim.Node { return newTreeRow(t, k) })
	// Each row reads as an item of the tree.
	t.list.voice = listThrough
	t.list.Spacing = treeNoGap
	t.Add(t.pill, t.focus.Float, t.ring.Float, t.mark.show, t.mark.x, t.mark.y)
	return t
}

// SetKeys makes keys the tree's rows, in order: the rows of the open branches, each branch's rows after it.
//
// It costs time in the length of the part of keys that changed, and only a walk of the rest, so a branch opens and
// shuts quickly in a tree of a hundred thousand rows. For a screen reader the tree reads a row's Depth from Item
// again as the row arrives, as its key changes place and while the row is built, as rows in view and a little
// beyond are: a row indented or outdented there in place reads its new place. A row out of view whose Depth
// changes while it keeps its place in keys needs a new key.
func (t *Tree) SetKeys(keys []Key, u *gunim.UI) {
	lo, tail := keySpan(t.keys, keys)
	hi, khi := len(t.keys)-tail, len(keys)-tail
	d := khi - hi
	// Rows before lo and from hi keep their depths, and move by d.
	if len(t.depths) == len(t.keys) {
		t.depths = reroom(t.depths, lo, hi, khi-lo)
		for i := lo; i < khi; i++ {
			t.depths[i] = -1
		}
	} else {
		t.depths = slices.Grow(t.depths[:0], len(keys))[:len(keys)]
		for i := range t.depths {
			t.depths[i] = -1
		}
	}
	// The cursor and the rows built follow their keys.
	var mid map[Key]int
	follow := func(k Key, i int, on bool) int {
		switch {
		case on && i < lo:
			return i
		case on && i >= hi:
			return i + d
		}
		if mid == nil {
			mid = make(map[Key]int, khi-lo)
			for j := lo; j < khi; j++ {
				if _, ok := mid[keys[j]]; !ok {
					mid[keys[j]] = j
				}
			}
		}
		if j, ok := mid[k]; ok {
			return j
		}
		return -1
	}
	if i, on := t.on(); on || t.cursor != "" {
		if j := follow(t.cursor, i, on); j >= 0 {
			t.at = j
		}
	}
	for _, r := range t.list.live {
		if tr, ok := r.child.(*treeRow); ok {
			tr.at = follow(tr.key, tr.at, tr.at >= 0 && tr.at < len(t.keys) && t.keys[tr.at] == tr.key)
			// A row in view may have been indented or outdented in place: read its depth again.
			if tr.at >= 0 && tr.at < len(t.depths) {
				t.depths[tr.at] = -1
			}
		}
	}
	t.keys = append(t.keys[:0], keys...)
	t.placed = false
	clear(t.asked)
	t.list.SetKeys(keys, u)
	if t.edit != nil {
		t.edit.moved = t.edit.moved || hi > lo || khi > lo
		if seek(t.keys, t.edit.key, t.at) < 0 {
			// The row being renamed has gone.
			t.edit.end(u)
		}
	}
	if t.carry.armed && !t.carry.on && seek(t.keys, t.carry.key, t.at) < 0 {
		// The row pressed has gone, and with it the release.
		t.carry = treeCarry{}
	}
	if t.mark.key != "" && seek(t.keys, t.mark.key, t.at) < 0 {
		t.mark.hide(u.Theme())
	}
	if e := note(&t.blank, t.Empty); e != nil {
		e.show(len(keys) == 0, u == nil || !t.laid, u.Theme())
	}
}

// Cursor returns the cursor's row, and false when it is on none.
func (t *Tree) Cursor() (Key, bool) {
	_, ok := t.on()
	return t.cursor, ok
}

// on returns the cursor's place in keys, and whether it is on a row there.
func (t *Tree) on() (int, bool) {
	return t.at, t.at >= 0 && t.at < len(t.keys) && t.keys[t.at] == t.cursor
}

// keySpan returns how many keys a and b share at their start, head, and how many more at their end, tail. It
// compares each key once at most.
func keySpan(a, b []Key) (head, tail int) {
	n := min(len(a), len(b))
	for head < n && a[head] == b[head] {
		head++
	}
	for tail < n-head && a[len(a)-1-tail] == b[len(b)-1-tail] {
		tail++
	}
	return head, tail
}

// seek returns the index of k in keys, looking out from hint, where it was last, or -1.
func seek(keys []Key, k Key, hint int) int {
	n := len(keys)
	if n == 0 {
		return -1
	}
	hint = min(max(hint, 0), n-1)
	for d := 0; hint-d >= 0 || hint+d < n; d++ {
		if i := hint + d; i < n && keys[i] == k {
			return i
		}
		if i := hint - d; d > 0 && i >= 0 && keys[i] == k {
			return i
		}
	}
	return -1
}

// SetCursor puts the cursor on key's row and scrolls it into view, as for the file a tree's application shows, and
// sends no intent. The pill slides over from where it was; with a nil u it jumps, and the view stays.
func (t *Tree) SetCursor(key Key, u *gunim.UI) {
	if key == t.cursor {
		return
	}
	i := seek(t.keys, key, t.at)
	ok := i >= 0
	if u == nil {
		t.cursor = key
		if ok {
			t.at = i
		}
		t.pill.Snap()
		return
	}
	if ok {
		t.move(i, u)
		return
	}
	t.cursor = key
	u.Invalidate()
}

// move puts the cursor on row i, the pill sliding over from where it was.
func (t *Tree) move(i int, u *gunim.UI) {
	if len(t.keys) == 0 {
		return
	}
	i = min(max(i, 0), len(t.keys)-1)
	t.cursor, t.at = t.keys[i], i
	if y, ok := t.rowY(t.cursor); ok {
		// The glide starts with the key, on the next frame's step.
		t.pill.Pick(t.cursor, y, t.rowH, u.Theme())
	} else {
		// A row not built yet, far down the tree: the pill shows there at once as the view scrolls to it.
		t.pill.Snap()
	}
	// Where the row stands, which differs from its place in the order while rows move.
	t.list.RevealKey(t.keys[i], u)
}

// rowY is where key's row is in the list's content, while the row is built.
func (t *Tree) rowY(key Key) (float32, bool) {
	r, ok := t.list.live[key]
	if !ok || t.list.gone[key] {
		return 0, false
	}
	return r.y.Value(), true
}

// depthOf is how deep key's row, showing it, is drawn now: on its way to the item's Depth while it glides there.
func (t *Tree) depthOf(key Key, it TreeItem) float32 {
	if l, ok := t.list.live[key]; ok {
		if r, ok := l.child.(*treeRow); ok && r.laid {
			return max(r.depth.Value(), 0)
		}
	}
	return float32(it.Depth)
}

// pick puts the cursor on row i as the user asks, and tells OnSelect when it lands on another row.
func (t *Tree) pick(i int, u *gunim.UI) {
	was, on := t.Cursor()
	t.move(i, u)
	if now, _ := t.Cursor(); t.OnSelect != nil && (!on || now != was) && len(t.keys) > 0 {
		act(u, t, gunim.CueSelect, t.OnSelect, now)
	}
}

func (t *Tree) activate(key Key, u *gunim.UI) {
	if t.OnActivate != nil {
		act(u, t, gunim.CuePress, t.OnActivate, key)
	}
}

func (t *Tree) item(key Key) TreeItem {
	if t.Item == nil {
		return TreeItem{}
	}
	return t.Item(key)
}

// Children implements [gunim.Composite]: the rows, and the Empty node while it shows.
func (t *Tree) Children() []gunim.Node {
	e := note(&t.blank, t.Empty)
	if e != nil && !t.laid {
		e.show(len(t.keys) == 0, true, nil)
	}
	out := []gunim.Node{t.list}
	if e.held() {
		out = append(out, e)
	}
	if t.edit != nil {
		out = append(out, t.edit)
	}
	return out
}

// Focusable implements [gunim.Focusable].
func (t *Tree) Focusable() bool { return true }

// Handle implements [gunim.Handler]: the keys that move the cursor, open and shut branches and activate rows.
func (t *Tree) Handle(e input.Event, u *gunim.UI) bool {
	switch e := e.(type) {
	case input.FocusGained:
		t.focused = true
		if _, ok := t.on(); !ok && e.Keyed && len(t.keys) > 0 {
			t.pick(max(t.at, 0), u)
		}
		u.Invalidate()
		return true
	case input.FocusLost:
		t.focused = false
		u.Invalidate()
		return true
	case input.FocusRing:
		t.cue.follow(e)
		u.Invalidate()
		return true
	case input.DragOver, input.DragLeave, input.Drop:
		// The rows take a drag over them first: this is the room under the last.
		return t.dropUnder(e, u)
	case input.DragEnd:
		return t.dragEnded(e, u)
	case input.PointerDown:
		t.settleRename(u)
		if e.Button != input.ButtonSecondary || t.OnMenu == nil {
			return false
		}
		t.menu("", e.Pos, u)
		return true
	case input.KeyPress:
		if t.OnMenu != nil && (e.Key == input.KeyMenu && e.Mods == 0 || e.Key == input.KeyF10 && e.Mods == input.ModShift) {
			t.menuKey(u)
			return true
		}
		if e.Mods.Has(input.ModControl) || e.Mods.Has(input.ModAlt) || e.Mods.Has(input.ModSuper) {
			return false
		}
		return t.key(e, u)
	}
	return false
}

func (t *Tree) key(e input.KeyPress, u *gunim.UI) bool {
	k := e.Key
	i, on := t.on()
	if !on {
		i = min(t.at, len(t.keys)-1)
	}
	page := max(1, int(t.pageRows(u)))
	switch k {
	case input.KeyUp:
		if !on && i >= 0 {
			t.pick(i, u)
		} else {
			t.pick(i-1, u)
		}
	case input.KeyDown:
		t.pick(i+1, u)
	case input.KeyPageUp:
		t.pick(i-page, u)
	case input.KeyPageDown:
		t.pick(i+page, u)
	case input.KeyHome:
		t.pick(0, u)
	case input.KeyEnd:
		t.pick(len(t.keys)-1, u)
	case input.KeyRight:
		if !on {
			return false
		}
		switch it := t.item(t.cursor); {
		case it.Branch && !it.Open:
			t.activate(t.cursor, u)
		case it.Branch:
			t.pick(i+1, u)
		}
	case input.KeyLeft:
		if !on {
			return false
		}
		it := t.item(t.cursor)
		if it.Branch && it.Open {
			t.activate(t.cursor, u)
			break
		}
		for j := i - 1; j >= 0; j-- {
			if t.item(t.keys[j]).Depth < it.Depth {
				t.pick(j, u)
				break
			}
		}
	case input.KeyEnter, input.KeyKPEnter, input.KeySpace:
		if !on {
			return false
		}
		// Held down, the key opens the row once.
		if !e.Repeat {
			t.activate(t.cursor, u)
		}
	case input.KeyF2:
		return on && e.Mods == 0 && t.Rename(t.cursor, u)
	default:
		return false
	}
	return true
}

// pageRows is how many rows the tree shows at once.
func (t *Tree) pageRows(u *gunim.UI) float32 {
	h := TreeRowHeight.Get(u.Theme())
	if b, ok := u.Bounds(t.list); ok && h > 0 {
		return float32(math.Floor(float64(b.Size().H / h)))
	}
	return 10
}

// Layout implements [gunim.Node]. The tree fills the space it is given.
func (t *Tree) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	own := c.Max
	t.rowH = TreeRowHeight.Get(f.Theme)
	t.list.Estimate = t.rowH
	list := kids.Of(t.list)
	list.Layout(gunim.Tight(own))
	list.Place(geom.Point{})
	if t.blank != nil {
		e := kids.Of(t.blank)
		e.Layout(gunim.Tight(own))
		e.Place(geom.Point{})
	}
	for k := range kids.All {
		// The field of a rename, and one on its way out.
		if e, ok := k.Node().(*treeEdit); ok {
			e.lay(k, own, f)
		}
	}
	t.laid = true
	t.mark.follow(t, f.Theme)
	_, on := t.on()
	t.focus.aim(t.focused, f.Theme)
	t.ring.aim(t.focused && t.cue.on && on, f.Theme)
	if y, built := t.rowY(t.cursor); built {
		t.pill.Pick(t.cursor, y, t.rowH, f.Theme)
	} else {
		t.pill.Drop(f.Theme)
	}
	return own
}

// Paint implements [gunim.Node]: the pill, then the rows over it.
func (t *Tree) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	th := f.Theme
	if t.pill.Shown() > 0.01 {
		func() {
			defer p.Layer(paint.LayerOpts{Bounds: geom.Rect{Max: box.Point()}, Opacity: 1, Clip: true})()
			// The selection carries the row mark at the pill's left, as a sidebar marks its page.
			t.pill.Paint(p, box.W, -t.list.Offset(), RowLook{Select: 1, Focus: t.focus.at(), Cursor: t.ring.at()}, th)
		}()
	}
	for k := range kids.All {
		if _, ok := k.Node().(*treeEdit); !ok {
			k.Paint(p)
			continue
		}
		func() {
			// Over a row part way out of view, the field keeps inside the tree as the row does.
			defer p.Layer(paint.LayerOpts{Bounds: geom.Rect{Max: box.Point()}, Opacity: 1, Clip: true})()
			k.Paint(p)
		}()
	}
	t.mark.paint(p, t, box, th)
	// The group's ring, only while no row has the cursor to show the keyboard is here.
	if _, on := t.on(); t.cue.whole && !on {
		GroupRing(p, geom.Rect{Max: box.Point()}, 0, 1, th)
	}
}

// treeRow is one row of a tree, drawn from the tree's Item.
type treeRow struct {
	anim.Group
	t   *Tree
	key Key
	// hot follows the pointer over the row, press a press held on it, drop a drag it takes over it, and turn the
	// chevron, 1 open.
	hot   rowFade
	press rowPress
	drop  rowFade
	// away dims the row while it is dragged, and hide takes its text out while a field is over it.
	away, hide rowFade
	turn       *anim.Float
	// depth is how deep the row is drawn, which glides as its item's Depth changes.
	depth *anim.Float
	laid  bool
	click Clicker
	// twice says the press held is the second of a double click.
	twice  bool
	box    geom.Size
	name   shapedText
	detail shapedText
	// detailCut is the detail cut to fit.
	detailCut fitText
	// cut says the text was cut short at the last paint.
	cut bool
	// steady is the last SteadyKey, and keyed it boxed, handed out again while it holds so a frame allocates none.
	steady treeRowKey
	keyed  any
	// at is the row's place in the tree's keys, where it was last found.
	at int
}

func newTreeRow(t *Tree, k Key) *treeRow {
	r := &treeRow{t: t, key: k, hot: newRowFade(), press: newRowPress(), drop: newRowFade(),
		away: newRowFade(), hide: newRowFade(), turn: anim.NewFloat(0), depth: anim.NewFloat(0), at: -1}
	r.hot.aimed, r.drop.aimed, r.away.aimed, r.hide.aimed = true, true, true, true
	r.Add(r.hot.Float, r.press.Float, r.drop.Float, r.away.Float, r.hide.Float, r.turn, r.depth)
	return r
}

// treeRowKey is what a row draws, beside its item, which input, a command or an Invalidate brings: a row at rest is
// carried while it holds.
type treeRowKey struct {
	th                                        *theme.Live
	open, hot, pressed, dropped, away, hidden bool
}

// SteadyKey implements [gunim.Steady]: a row at rest draws the same until its item, the theme or the pointer over
// it change. Its springs moving, the hover fading or the chevron turning, draw it anew.
func (r *treeRow) SteadyKey(f gunim.Frame) (any, bool) {
	k := treeRowKey{th: f.Theme, open: r.turn.Target() > 0.5, hot: r.hot.Target() > 0, pressed: r.press.Target() > 0,
		dropped: r.drop.Target() > 0, away: r.t.carried(r.key), hidden: r.t.Renaming() == r.key}
	if r.keyed == nil || k != r.steady {
		r.steady, r.keyed = k, k
	}
	return r.keyed, true
}

// Layout implements [gunim.Node]. The chevron turns toward the branch being open, and the row glides in or out to its
// depth.
func (r *treeRow) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	it := r.t.item(r.key)
	open := float32(0)
	if it.Open {
		open = 1
	}
	if !r.laid {
		r.turn.Jump(open)
		r.depth.Jump(float32(it.Depth))
		r.laid = true
	}
	r.turn.Animate(open, Settle.Get(f.Theme))
	r.depth.Animate(float32(it.Depth), Quick.Get(f.Theme))
	r.away.aim(r.t.carried(r.key), f.Theme)
	r.hide.aim(r.t.Renaming() == r.key, f.Theme)
	r.box = c.Constrain(geom.Sz(c.Max.W, TreeRowHeight.Get(f.Theme)))
	return r.box
}

// Paint implements [gunim.Node].
func (r *treeRow) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	th := f.Theme
	it := r.t.item(r.key)
	if a := r.away.at(); a > 0.001 {
		defer p.Layer(paint.LayerOpts{Bounds: geom.Rect{Max: box.Point()}, Opacity: 1 - 0.65*a})()
	}
	// Its springs fade the hover and turn the chevron, which never snaps,
	// so the row stays on whole pixels.
	defer p.Still()()
	band := RowBand(box.W, 0, box.H, th)
	PaintRow(p, band, RowLook{Hover: r.hot.at(), Press: r.press.at(), HoverFill: TreeHover}, th)
	if g := r.drop.at(); g > 0.01 {
		c := Accent.Get(th)
		c.A = uint8(float32(c.A) * g)
		p.RRectStroke(band.Inset(geom.Uniform(1)), RowRadius.Get(th), paint.Fill{}, paint.Stroke{Width: 2, Color: c})
	}
	indent, pad, chev, gap := TreeIndent.Get(th), TreePadding.Get(th), TreeChevron.Get(th), TreeIconGap.Get(th)
	side := IconSize.Get(th)
	left := band.Min.X + pad
	mid := box.H / 2
	guide := TreeGuide.Get(th)
	depth := max(r.depth.Value(), 0)
	for d := float32(0); d < depth; d++ {
		// A line the row is on its way past comes in with it.
		c := guide
		c.A = uint8(float32(c.A) * min(depth-d, 1))
		p.RRect(geom.Rc(left+d*indent+chev/2, 0, 1, box.H), 0, paint.Solid(c))
	}
	x := left + depth*indent
	ink := Ink.Get(th)
	if it.Faint {
		ink = Placeholder.Get(th)
	}
	if it.Branch {
		c := Placeholder.Get(th)
		centre := geom.Pt(x+chev/2, mid)
		func() {
			turn := 1 - min(max(r.turn.Value(), 0), 1)
			defer p.Push(paint.Rotate(-math.Pi/2*turn, centre))()
			PaintIcon(p, th, icon.ChevronDown, geom.Rc(centre.X-chev/2, mid-chev/2, chev, chev), c)
		}()
	}
	x += chev + gap/2
	ic, icInk := it.Icon, ink
	if it.IconInk != nil {
		icInk = it.IconInk.Get(th)
	}
	if ic == nil && it.Branch {
		ic, icInk = icon.Folder, colorOr(TreeBranch, Accent, th)
		if r.turn.Value() > 0.5 {
			ic = icon.FolderOpen
		}
	}
	if ic != nil {
		PaintIcon(p, th, ic, geom.Rc(x, mid-side/2, side, side), icInk)
		x += side + gap
	}
	size := lengthOr(TreeTextSize, TextSize, th)
	right := band.Max.X - pad
	if it.Detail != "" {
		// The detail takes at most half the room the text has, cut short past that.
		face := faceIn(Font, th)
		run := r.detail.shape(face, it.Detail, setOr(TreeDetailSize, th, TextSize.Get(th)*0.92))
		if room := (right - x) / 2; run.Advance > room {
			run = r.detailCut.fit(&r.detail, room)
		}
		right -= run.Advance
		quiet := Placeholder.Get(th)
		run.Paint(p, geom.Pt(right, (box.H-run.Height())/2), quiet)
		right -= gap
	}
	run, _, fits := cellText(&r.name, faceIn(it.Face, th), it.Text, size, right-x)
	r.cut = !fits
	ink = paint.Faded(ink, 1-r.hide.at())
	if right > x {
		run.PaintFaded(p, geom.Pt(x, (box.H-run.Height())/2), ink, right-x, TextFade.Get(th))
	}
}

// takes reports whether the row takes a drop of data.
func (r *treeRow) takes(data any) bool {
	return r.t.AcceptDrop != nil && r.t.AcceptDrop(r.key, data)
}

// Handle implements [gunim.Handler]: the pointer lights the row, a click puts the cursor on it and activates it, and a
// drag it takes rings it.
func (r *treeRow) Handle(e input.Event, u *gunim.UI) bool {
	t := r.t
	switch e := e.(type) {
	case input.DragOver:
		if t.AcceptDropAt != nil {
			return t.dragOver(r, e, u)
		}
		takes := r.takes(e.Data)
		var hint any
		if t.HintDrop != nil {
			hint = t.HintDrop(r.key, e)
		}
		if !takes && hint == nil {
			return false
		}
		if hint != nil {
			u.AnswerDrag(hint)
		}
		r.drop.aim(takes, u.Theme())
		return true
	case input.DragLeave:
		r.drop.aim(false, u.Theme())
		if t.mark.by == r.key {
			t.mark.hide(u.Theme())
			u.Invalidate()
		}
		return true
	case input.Drop:
		if t.AcceptDropAt != nil {
			return t.dropped(r, e, u)
		}
		if !r.takes(e.Data) {
			return false
		}
		r.drop.aim(false, u.Theme())
		if t.OnDrop != nil {
			send(u, t, t.OnDrop(r.key, e, u))
		}
		return true
	case input.PointerEnter:
		r.hot.aim(true, u.Theme())
		t.tip.Handle(e, u, r, r.tipText())
		return false
	case input.PointerLeave:
		r.hot.aim(false, u.Theme())
		t.tip.Handle(e, u, r, "")
		return false
	case input.PointerMove:
		if t.carry.armed && t.carry.row == r && !t.carry.on {
			return t.pickUp(r, e, u)
		}
		t.tip.Handle(e, u, r, r.tipText())
		return false
	case input.Scroll:
		t.tip.Handle(e, u, r, "")
		return false
	case input.PointerDown:
		t.tip.Handle(e, u, r, "")
		if e.Button == input.ButtonSecondary && t.OnMenu != nil {
			t.settleRename(u)
			if i, ok := r.place(); ok && t.edit == nil {
				t.pick(i, u)
				t.menu(r.key, t.fromRow(r, e.Pos, u), u)
			}
			return true
		}
		if e.Button != input.ButtonPrimary {
			return false
		}
		r.twice = e.Clicks == 2
		t.carry = treeCarry{row: r, key: r.key, at: e.Pos, armed: t.DragRow != nil && !e.Touch}
		r.click.Press(e, 0)
		r.press.follow(e, u, r)
		return true
	case input.PointerUp:
		r.press.follow(e, u, r)
		if !t.carry.on {
			t.carry = treeCarry{}
		}
		if r.twice && e.Button == input.ButtonPrimary && (!t.DoubleClick || !r.onChevron(e.Pos, u)) {
			r.twice = false
			switch {
			case over(e.Pos, r.box) != 0:
			case t.DoubleClick: // the double click opens, and F2 renames
				if i, held := r.place(); held && t.edit == nil {
					t.pick(i, u)
					t.activate(r.key, u)
				}
			default:
				t.Rename(r.key, u)
			}
			return true
		}
		r.twice = false
		// A click lands on the row it lets go on, while the tree still holds it, so a finger that lands on a row to
		// scroll moves nothing.
		if r.click.Release(e, over(e.Pos, r.box)) {
			// A finger leaves the keyboard where it is, so the rename ends here. Its callback may change the rows.
			t.settleRename(u)
			if i, held := r.place(); held && t.edit == nil {
				t.pick(i, u)
				if !t.DoubleClick || r.onChevron(e.Pos, u) {
					t.activate(r.key, u)
				}
			}
		}
		return true
	}
	return false
}

// onChevron says whether p, in the row's space, is on the row's chevron, or beside it in the room the chevron's
// row is set in by.
func (r *treeRow) onChevron(p geom.Point, u *gunim.UI) bool {
	it := r.t.item(r.key)
	if !it.Branch {
		return false
	}
	th := u.Theme()
	band := RowBand(r.box.W, 0, r.box.H, th)
	x := band.Min.X + TreePadding.Get(th) + max(r.depth.Value(), 0)*TreeIndent.Get(th)
	gap := TreeIconGap.Get(th) / 2
	return p.X >= x-gap && p.X < x+TreeChevron.Get(th)+gap
}

// tipText is the row's whole text when it was cut short.
func (r *treeRow) tipText() string {
	if !r.cut {
		return ""
	}
	return r.t.item(r.key).Text
}

// Access implements [gunim.Accessible]: an item of the tree, read as the row's text, its level, where it stands among
// its branch's rows, and whether it opens, is open and is the cursor's.
func (r *treeRow) Access() access.Info {
	it := r.t.item(r.key)
	info := access.Info{Role: access.RoleTreeItem, Name: it.Text, Level: it.Depth + 1, Actions: treeRowActions}
	if i, ok := r.place(); ok {
		info.PosInSet, info.SetSize = r.t.placeOf(i)
	}
	if it.Branch {
		info.State |= access.StateExpandable
		info.Actions = treeOpenActions
		if it.Open {
			info.State |= access.StateExpanded
			info.Actions = treeCloseActions
		}
	}
	if r.key == r.t.cursor {
		info.State |= access.StateSelected
	}
	return info
}

// treeRowActions are what a screen reader can ask of a tree's row: a press, which activates it as a click does, and
// a select, which only puts the cursor on it. A shut branch offers an open beside them, and an open one a close.
var (
	treeRowActions   = []string{access.ActionPress, access.ActionSelect}
	treeOpenActions  = []string{access.ActionPress, access.ActionSelect, access.ActionOpen}
	treeCloseActions = []string{access.ActionPress, access.ActionSelect, access.ActionClose}
)

// AccessAct implements [gunim.AccessActor]: a press activates the row, and a select puts the cursor on it. An open
// on a shut branch, or a close on an open one, activates it, as Right and Left do with the cursor on it, and leaves the
// cursor where it is. Each sets the branch open or shut, so a second open asked before the application has opened it
// does nothing, as an open on an open branch does.
func (r *treeRow) AccessAct(req access.Request, u *gunim.UI) bool {
	switch req.Action {
	case access.ActionPress, access.ActionSelect:
		if i, ok := r.place(); ok {
			r.t.pick(i, u)
		}
		if req.Action == access.ActionPress {
			r.t.activate(r.key, u)
		}
		return true
	case access.ActionOpen, access.ActionClose:
		it := r.t.item(r.key)
		if !it.Branch {
			return false
		}
		open, want := it.Open, req.Action == access.ActionOpen
		if asked, ok := r.t.asked[r.key]; ok {
			open = asked
		}
		if open == want {
			return false
		}
		if r.t.asked == nil {
			r.t.asked = map[Key]bool{}
		}
		r.t.asked[r.key] = want
		r.t.activate(r.key, u)
		return true
	}
	return false
}

// place returns the row's place in the tree's keys, and false when the tree holds it no more. It looks first where
// the row was last, then where its list has it.
func (r *treeRow) place() (int, bool) {
	keys := r.t.keys
	if r.at >= 0 && r.at < len(keys) && keys[r.at] == r.key {
		return r.at, true
	}
	hint := r.at
	if lr, ok := r.t.list.live[r.key]; ok {
		hint = lr.at
	}
	r.at = seek(keys, r.key, hint)
	return r.at, r.at >= 0
}

// placeOf returns where row i of keys stands among the rows of its branch, from 1, and how many rows the branch
// has. The first ask after SetKeys counts every row's place, once, reading the Depth of each row whose key arrived
// or moved; a row deeper than one below the row before it counts as one level below.
func (t *Tree) placeOf(i int) (pos, size int) {
	if !t.placed {
		for j, d := range t.depths {
			if d < 0 {
				t.depths[j] = int32(max(t.item(t.keys[j]).Depth, 0))
			}
		}
		t.places, t.placed = treePlaces(t.places, t.depths), true
	}
	p := t.places[i]
	return int(p.pos), int(t.places[len(t.keys)+int(p.set)].pos)
}

// treePlaces counts where each row stands among its branch's rows, from each row's depth, into out: a place for
// each row, by its place in the tree, and after those, one for each branch's set of rows, whose pos is the set's
// size.
func treePlaces(out []treePlace, depths []int32) []treePlace {
	n := len(depths)
	out = slices.Grow(out[:0], n)[:n]
	// open holds, for each level from the top down to the row before, the set of rows being counted there.
	var open []int32
	for i, depth := range depths {
		d := min(int(depth), len(open))
		open = open[:min(d+1, len(open))]
		if d == len(open) {
			open = append(open, int32(len(out)-n))
			out = append(out, treePlace{})
		}
		set := open[d]
		out[n+int(set)].pos++
		out[i] = treePlace{pos: out[n+int(set)].pos, set: set}
	}
	return out
}

// Access implements [gunim.Accessible]: a tree of the rows in view, each an item.
func (t *Tree) Access() access.Info { return access.Info{Role: access.RoleTree} }

// AccessFocus implements [gunim.AccessFocusHolder]: while the tree has the keyboard, a screen reader hears the
// cursor's row has it, and follows the row as the keys move the cursor.
func (t *Tree) AccessFocus() gunim.Node {
	if n, ok := t.list.Row(t.cursor); ok {
		return n
	}
	return nil
}

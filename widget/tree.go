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

// Tree tokens. The cursor's pill takes the row tokens: [RowSelect], [RowSelectIdle], [RowCursor], [RowInset] and
// [RowRadius].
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
	treeNoGap      = theme.Length("tree.gap", 0)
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
	// Face is the text's face, and the theme's [Font] when unset.
	Face theme.Token[*text.Face]
}

// Tree shows a hierarchy as rows, a branch's rows under it and set in, and scrolls through them, building only the
// rows in view.
//
// The application keeps the hierarchy and gives the tree the rows of the open branches, in order, with SetKeys. Rows
// that arrive grow into place and rows that go collapse, so a branch opens and shuts with motion, and its chevron
// turns as it does. The row under the pointer lights. The cursor's row sits on the selection's pill, which slides
// to it, and turns a quiet grey while the tree is without the keyboard. While the tree has the keyboard by Tab, a
// ring inside the pill shows where the keys are. The arrow keys move the cursor, Right and Left open and
// shut branches, and Enter, Space or a click activates the row. A row cut short shows its whole text in a tooltip.
// A row at rest is carried from frame to frame until input, a command or [gunim.UI.Invalidate] reaches the window.
type Tree struct {
	anim.Group
	Item func(Key) TreeItem
	// OnActivate runs on the UI goroutine with the row a click, Enter or Space activates, such as to open a branch
	// or show a file. A non-nil result is sent to the application as the tree's intent.
	OnActivate func(key Key, u *gunim.UI) gunim.Intent
	// Bar draws an accent bar at the left of the cursor's pill, growing from its middle, as a sidebar marks its page,
	// [NavMark] tall and [NavMarkWidth] wide.
	Bar bool
	// Empty is shown in the middle of the tree while it has no rows, such as an icon and "No files". It fades in
	// and out. Nil shows nothing.
	Empty gunim.Node

	blank *emptyNote
	// focus turns the pill from grey to the selection's fill as the tree has the keyboard, and ring is the cursor's
	// ring.
	focus, ring rowFade
	laid        bool

	list   *VirtualList
	keys   []Key
	index  map[Key]int
	cursor Key
	// at is the cursor's place, kept when its row goes so the keys carry on from there.
	at      int
	focused bool
	cue     ringCue
	// lag is how far the pill trails the cursor's row, springing to nothing, and shown how present it is.
	lag, shown *anim.Float
	tip        PartTip
	rowH       float32
	// places is where each row stands among its branch's rows, by its place in keys, for a screen reader, counted
	// when placed is false and one asks.
	places []treePlace
	placed bool
	// asked is whether a screen reader asked each branch to be open, since the last SetKeys, which brings the
	// application's answer: a second ask for the same asks nothing more.
	asked map[Key]bool
}

// treePlace is where a row stands among the rows of its branch: its number there, from 1, and the branch's set of
// rows, an index into the sizes counted with it.
type treePlace struct{ pos, set int32 }

// NewTree returns an empty tree.
func NewTree() *Tree {
	t := &Tree{index: map[Key]int{}, at: -1, lag: anim.NewFloat(0), shown: anim.NewFloat(0), focus: newRowFade(),
		ring: newRowFade()}
	t.list = NewVirtualList(func(k Key) gunim.Node { return newTreeRow(t, k) })
	// Each row reads as an item of the tree.
	t.list.voice = listThrough
	t.list.Spacing = treeNoGap
	t.Add(t.lag, t.shown, t.focus.Float, t.ring.Float)
	return t
}

// SetKeys makes keys the tree's rows, in order: the rows of the open branches, each branch's rows after it.
func (t *Tree) SetKeys(keys []Key, u *gunim.UI) {
	t.keys = keys
	t.placed = false
	clear(t.asked)
	clear(t.index)
	for i, k := range keys {
		t.index[k] = i
	}
	if i, ok := t.index[t.cursor]; ok {
		t.at = i
	}
	t.list.SetKeys(keys, u)
	if e := note(&t.blank, t.Empty); e != nil {
		e.show(len(keys) == 0, u == nil || !t.laid, u.Theme())
	}
}

// Cursor returns the cursor's row, and false when it is on none.
func (t *Tree) Cursor() (Key, bool) {
	_, ok := t.index[t.cursor]
	return t.cursor, ok
}

// SetCursor puts the cursor on key's row and scrolls it into view, as for the file a tree's application shows, and
// sends no intent. The pill slides over from where it was; with a nil u it jumps, and the view stays.
func (t *Tree) SetCursor(key Key, u *gunim.UI) {
	if key == t.cursor {
		return
	}
	i, ok := t.index[key]
	if u == nil {
		t.cursor = key
		if ok {
			t.at = i
		}
		t.lag.Jump(0)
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
	from, had := t.pillY()
	t.cursor, t.at = t.keys[i], i
	if to, ok := t.rowY(t.cursor); ok && had {
		t.lag.Jump(from - to)
		t.lag.Animate(0, Quick.Get(u.Theme()))
	} else {
		t.lag.Jump(0)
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

// pillY is where the pill is in the list's content, while it shows.
func (t *Tree) pillY() (float32, bool) {
	y, ok := t.rowY(t.cursor)
	if !ok || t.shown.Value() < 0.05 {
		return 0, false
	}
	return y + t.lag.Value(), true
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
	if e.held() {
		return []gunim.Node{t.list, e}
	}
	return []gunim.Node{t.list}
}

// Focusable implements [gunim.Focusable].
func (t *Tree) Focusable() bool { return true }

// Handle implements [gunim.Handler]: the keys that move the cursor, open and shut branches and activate rows.
func (t *Tree) Handle(e input.Event, u *gunim.UI) bool {
	switch e := e.(type) {
	case input.FocusGained:
		t.focused = true
		if _, ok := t.index[t.cursor]; !ok && e.Keyed && len(t.keys) > 0 {
			t.move(max(t.at, 0), u)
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
	case input.KeyPress:
		if e.Mods.Has(input.ModControl) || e.Mods.Has(input.ModAlt) || e.Mods.Has(input.ModSuper) {
			return false
		}
		return t.key(e, u)
	}
	return false
}

func (t *Tree) key(e input.KeyPress, u *gunim.UI) bool {
	k := e.Key
	i, on := t.index[t.cursor]
	if !on {
		i = min(t.at, len(t.keys)-1)
	}
	page := max(1, int(t.pageRows(u)))
	switch k {
	case input.KeyUp:
		if !on && i >= 0 {
			t.move(i, u)
		} else {
			t.move(i-1, u)
		}
	case input.KeyDown:
		t.move(i+1, u)
	case input.KeyPageUp:
		t.move(i-page, u)
	case input.KeyPageDown:
		t.move(i+page, u)
	case input.KeyHome:
		t.move(0, u)
	case input.KeyEnd:
		t.move(len(t.keys)-1, u)
	case input.KeyRight:
		if !on {
			return false
		}
		switch it := t.item(t.cursor); {
		case it.Branch && !it.Open:
			t.activate(t.cursor, u)
		case it.Branch:
			t.move(i+1, u)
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
				t.move(j, u)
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
	t.laid = true
	_, on := t.index[t.cursor]
	t.focus.aim(t.focused, f.Theme)
	t.ring.aim(t.focused && t.cue.on && on, f.Theme)
	_, built := t.rowY(t.cursor)
	to := float32(0)
	if built {
		to = 1
	}
	if t.shown.Target() != to {
		if to == 1 && t.shown.Value() < 0.05 {
			t.lag.Jump(0)
		}
		t.shown.Animate(to, Quick.Get(f.Theme))
	}
	return own
}

// Paint implements [gunim.Node]: the pill, then the rows over it.
func (t *Tree) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	th := f.Theme
	if y, ok := t.rowY(t.cursor); ok {
		if v := min(max(t.shown.Value(), 0), 1); v > 0.01 {
			func() {
				defer p.Layer(paint.LayerOpts{Bounds: geom.Rect{Max: box.Point()}, Opacity: 1, Clip: true})()
				top := y + t.lag.Value() - t.list.Offset()
				pill := rowBand(box.W, top, t.rowH, th)
				radius := RowRadius.Get(th)
				p.RRect(pill, radius, paint.Solid(paint.Faded(selectInk(t.focus.at(), th), v)))
				paintRowCursor(p, pill, radius, t.ring.at()*v, th)
				if t.Bar {
					// An accent bar that grows from the middle of the pill's left side, as a sidebar's mark
					edge := min(NavMark.Get(th), t.rowH) * v
					w := NavMarkWidth.Get(th)
					p.RRect(geom.Rc(pill.Min.X, top+t.rowH/2-edge/2, w, edge), w/2, paint.Solid(paint.Faded(Accent.Get(th), v)))
				}
			}()
		}
	}
	for k := range kids.All {
		k.Paint(p)
	}
	// The group's ring, only while no row has the cursor to show the keyboard is here.
	if _, on := t.index[t.cursor]; t.cue.whole && !on {
		GroupRing(p, geom.Rect{Max: box.Point()}, 0, 1, th)
	}
}

// treeRow is one row of a tree, drawn from the tree's Item.
type treeRow struct {
	anim.Group
	t   *Tree
	key Key
	// hot follows the pointer over the row, and turn the chevron, 1 open.
	hot    rowFade
	turn   *anim.Float
	laid   bool
	click  Clicker
	box    geom.Size
	name   shapedText
	detail shapedText
	// cut says the text was cut short at the last paint.
	cut bool
	// steady is the last SteadyKey, and keyed it boxed, handed out again while it holds so a frame allocates none.
	steady treeRowKey
	keyed  any
}

func newTreeRow(t *Tree, k Key) *treeRow {
	r := &treeRow{t: t, key: k, hot: newRowFade(), turn: anim.NewFloat(0)}
	r.hot.aimed = true
	r.Add(r.hot.Float, r.turn)
	return r
}

// treeRowKey is what a row draws, beside its item, which input, a command or an Invalidate brings: a row at rest is
// carried while it holds.
type treeRowKey struct {
	th        *theme.Live
	open, hot bool
}

// SteadyKey implements [gunim.Steady]: a row at rest draws the same until its item, the theme or the pointer over
// it change. Its springs moving, the hover fading or the chevron turning, draw it anew.
func (r *treeRow) SteadyKey(f gunim.Frame) (any, bool) {
	k := treeRowKey{th: f.Theme, open: r.turn.Target() > 0.5, hot: r.hot.Target() > 0}
	if r.keyed == nil || k != r.steady {
		r.steady, r.keyed = k, k
	}
	return r.keyed, true
}

// Layout implements [gunim.Node]. The chevron turns toward the branch being open.
func (r *treeRow) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	open := float32(0)
	if r.t.item(r.key).Open {
		open = 1
	}
	if !r.laid {
		r.turn.Jump(open)
		r.laid = true
	}
	r.turn.Animate(open, Settle.Get(f.Theme))
	r.box = c.Constrain(geom.Sz(c.Max.W, TreeRowHeight.Get(f.Theme)))
	return r.box
}

// Paint implements [gunim.Node].
func (r *treeRow) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	th := f.Theme
	it := r.t.item(r.key)
	// Its springs fade the hover and turn the chevron, which never snaps,
	// so the row stays on whole pixels.
	defer p.Still()()
	band := rowBand(box.W, 0, box.H, th)
	if v := r.hot.at(); v > 0.01 {
		hover := fieldColor(TreeHover, th, rowHoverInk)
		p.RRect(band, RowRadius.Get(th), paint.Solid(paint.Faded(hover, v)))
	}
	indent, pad, chev, gap := TreeIndent.Get(th), TreePadding.Get(th), TreeChevron.Get(th), TreeIconGap.Get(th)
	side := IconSize.Get(th)
	left := band.Min.X + pad
	mid := box.H / 2
	guide := TreeGuide.Get(th)
	for d := range it.Depth {
		x := left + float32(d)*indent + chev/2
		p.RRect(geom.Rc(x, 0, 1, box.H), 0, paint.Solid(guide))
	}
	x := left + float32(it.Depth)*indent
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
			run = cutRunWith(run, face.Shape("…", run.Size), room)
		}
		right -= run.Advance
		quiet := Placeholder.Get(th)
		run.Paint(p, geom.Pt(right, (box.H-run.Height())/2), quiet)
		right -= gap
	}
	run, _, fits := cellText(&r.name, faceIn(it.Face, th), it.Text, size, right-x)
	r.cut = !fits
	if right > x {
		run.PaintFaded(p, geom.Pt(x, (box.H-run.Height())/2), ink, right-x, TextFade.Get(th))
	}
}

// Handle implements [gunim.Handler]: the pointer lights the row, and a click puts the cursor on it and activates it.
func (r *treeRow) Handle(e input.Event, u *gunim.UI) bool {
	t := r.t
	switch e := e.(type) {
	case input.PointerEnter:
		r.hot.aim(true, u.Theme())
		t.tip.Handle(e, u, r, r.tipText())
		return false
	case input.PointerLeave:
		r.hot.aim(false, u.Theme())
		t.tip.Handle(e, u, r, "")
		return false
	case input.PointerMove:
		t.tip.Handle(e, u, r, r.tipText())
		return false
	case input.Scroll:
		t.tip.Handle(e, u, r, "")
		return false
	case input.PointerDown:
		t.tip.Handle(e, u, r, "")
		if e.Button != input.ButtonPrimary {
			return false
		}
		r.click.Press(e, 0)
		return true
	case input.PointerUp:
		// A click lands on the row it lets go on, while the tree still holds it, so a finger that lands on a row to
		// scroll moves nothing.
		i, held := t.index[r.key]
		if r.click.Release(e, over(e.Pos, r.box)) && held {
			t.move(i, u)
			t.activate(r.key, u)
		}
		return true
	}
	return false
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
	if pos, size := r.t.place(r.key); pos > 0 {
		info.PosInSet, info.SetSize = pos, size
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
		if i, ok := r.t.index[r.key]; ok {
			r.t.move(i, u)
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

// place returns where key's row stands among the rows of its branch, from 1, and how many rows the branch has, or
// 0, 0 for a row the tree no longer holds. The first ask after SetKeys counts every row's place, once, reading each
// row's Depth; a row deeper than one below the row before it counts as one level below.
func (t *Tree) place(key Key) (pos, size int) {
	i, ok := t.index[key]
	if !ok {
		return 0, 0
	}
	if !t.placed {
		t.places, t.placed = treePlaces(t.places, t.keys, t.item), true
	}
	p := t.places[i]
	return int(p.pos), int(t.places[len(t.keys)+int(p.set)].pos)
}

// treePlaces counts where each of keys stands among its branch's rows, into out: a place for each key, by its
// place in keys, and after those, one for each branch's set of rows, whose pos is the set's size.
func treePlaces(out []treePlace, keys []Key, item func(Key) TreeItem) []treePlace {
	out = slices.Grow(out[:0], len(keys))[:len(keys)]
	// open holds, for each level from the top down to the row before, the set of rows being counted there.
	var open []int32
	for i, k := range keys {
		d := min(max(item(k).Depth, 0), len(open))
		open = open[:min(d+1, len(open))]
		if d == len(open) {
			open = append(open, int32(len(out)-len(keys)))
			out = append(out, treePlace{})
		}
		set := open[d]
		out[len(keys)+int(set)].pos++
		out[i] = treePlace{pos: out[len(keys)+int(set)].pos, set: set}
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

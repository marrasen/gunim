package widget

import (
	"hash/fnv"
	"image/color"
	"slices"
	"sort"
	"strconv"
	"time"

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

// NavList tokens.
var (
	// NavRowHeight is a row's height, which grows with the user's text size. NavRowRoom is the least room above and
	// below a row's line of text together, which makes a row taller than NavRowHeight under large text. NavGap is the
	// room between rows.
	NavRowHeight = theme.TextRow("nav.row.height", 40)
	NavRowRoom   = theme.Length("nav.row.room", 6)
	NavGap       = theme.Length("nav.gap", 2)
	// NavPadding is the room either end of a row, and NavRadius rounds its pill and hover.
	NavPadding = theme.Length("nav.padding", 12)
	NavRadius  = theme.Length("nav.radius", 6)
	// NavMark and NavMarkWidth are the height and width of the accent mark at the pill's left. A width of 0 hides it.
	NavMark      = theme.Length("nav.mark", 16)
	NavMarkWidth = theme.Length("nav.mark.width", 3)
	// NavWidth is the list's width where it is given no bound.
	NavWidth = theme.Length("nav.width", 220)
	// NavHover lights the row under the pointer, and NavSelected fills the pill behind the chosen row.
	NavHover    = theme.Color("nav.hover", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x0e})
	NavSelected = theme.Color("nav.selected", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x16})
	// NavInk colours a row's label where a theme sets it, and else [Ink]. NavIconInk colours a row's icon where a
	// theme sets it, and else the label's ink.
	NavInk     = theme.Foreground("nav.ink", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0xff})
	NavIconInk = theme.Foreground("nav.icon.ink", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0xff})
	// NavSelectedInk colours the chosen row's label, and its icon, where a theme sets it, as a contrast theme does,
	// and else the row keeps its ink. NavSelectedIconInk colours the chosen row's icon where a theme sets it.
	NavSelectedInk     = theme.Foreground("nav.selected.ink", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0xff})
	NavSelectedIconInk = theme.Foreground("nav.selected.icon.ink", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0xff})
	// NavSelectedBadgeInk colours the chosen row's badge where a theme sets it, as a contrast theme does, and else
	// the badge keeps its tone.
	NavSelectedBadgeInk = theme.Foreground("nav.selected.badge.ink", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0xff})
	// NavSelectedBold sets the chosen row's label in [BoldFont].
	NavSelectedBold = theme.Choice("nav.selected.bold", true)
	// NavCaptionHeight is a caption row's height, NavCaptionGap the room above a caption row that follows other rows,
	// and NavCaptionIcon the size of a caption's trailing icon.
	NavCaptionHeight = theme.TextRow("nav.caption.height", 28)
	NavCaptionGap    = theme.Length("nav.caption.gap", 8)
	NavCaptionIcon   = theme.Length("nav.caption.icon", 14)
	// NavCaptionSize is a caption's text size, NavCaptionTracking the room after each of its letters in ems, and
	// NavCaptionUpper shows it in capitals. Its words are set in [BoldFont].
	NavCaptionSize     = theme.FontSize("nav.caption.size", 11)
	NavCaptionTracking = theme.Number("nav.caption.tracking", 0.06)
	NavCaptionUpper    = theme.Choice("nav.caption.upper", true)
	// NavCaptionInk colours a caption's words and icon where a theme sets it, and else [Placeholder].
	NavCaptionInk = theme.Foreground("nav.caption.ink", color.NRGBA{R: 0x8a, G: 0x90, B: 0x9c, A: 0xff})
	// NavDividerRoom is the room above and below a divider's line, which is a device pixel thick, in [DividerInk].
	NavDividerRoom = theme.Length("nav.divider.room", 8)
	// NavBadgeDot is the size of the dot before a badge's words, and NavBadgeDotGap the room after it.
	NavBadgeDot    = theme.Length("nav.badge.dot", 6)
	NavBadgeDotGap = theme.Length("nav.badge.dot.gap", 5)
)

// NavItem is one row of a [NavList].
type NavItem struct {
	// Key names the row across SetItems, so the chosen row, the focus ring, a badge and a screen reader's hold stay
	// on it as rows move. A row with no Key keeps its place. Keys are meant to be unique: where one repeats, the first
	// row with it, old or new, is the one followed, and the others count as rows with no match.
	Key Key
	// Label is the row's words. A row drawn by its Node is still named by Label for a screen reader.
	Label string
	Icon  *icon.Icon
	// Badge is words in a badge at the row's end, as "1 in" or "Off". Count is a number shown there where Badge is
	// empty, as the number of problems on a page; zero shows none. BadgeLabel is what a screen reader says for the
	// badge, such as "4 files", and its words alone when empty.
	Badge      string
	Count      int
	BadgeLabel string
	// BadgeInk is the badge's tone: it colours the words and the dot, and faintly the fill. It is the theme's
	// [Accent] when unset. BadgeFace sets the words, and is [Font] when unset.
	BadgeInk  theme.Token[color.NRGBA]
	BadgeFace theme.Token[*text.Face]
	// BadgeDot puts a dot in the badge's ink before its words, as for something live.
	BadgeDot bool
	// Trail is a quiet icon at the row's end, as for a row that opens a window of its own, or a caption's add button.
	Trail *icon.Icon
	// Acts makes the row act without being chosen, as one that opens a window of its own does: a click, Enter or
	// Space sends OnActivate, and the pill stays where it is.
	Acts bool
	// Foot puts the row, and the rows after it, at the bottom of the list, when the list is taller than its rows.
	Foot bool
	// Caption makes the row a heading over the rows after it, or a line about the row before, never chosen. Its
	// Label shows small and quiet, in capitals, with Trail at its end. The focus ring passes it by, unless it Acts.
	Caption bool
	// Divider makes the row a thin line across the list with room above and below, between two groups of rows. Its
	// other fields go unused. It is never chosen, the pointer and the focus ring pass it by, and a screen reader does
	// not hear it.
	Divider bool
	// Node draws the row in place of its icon, label and badge, as a row with a person's avatar and two lines. It
	// gets the row's whole width and is as tall as it lays out. The pill and the hover show behind it as on any row,
	// so a Node row that is a Caption is still. The list lays every Node out on every frame: give them to a few rows.
	Node gunim.Node
}

// words is what the row's badge says: Badge, or Count where Badge is empty, or nothing.
func (it *NavItem) words() string {
	switch {
	case it.Badge != "":
		return it.Badge
	case it.Count > 0:
		return strconv.Itoa(it.Count)
	}
	return ""
}

// NavList is a column of icon-and-label rows for moving between an application's pages, one of them chosen or none.
//
// A pill glides behind the chosen row, with an accent mark at its left, and the chosen label turns bold; as the
// choice goes the pill fades out, and fades in where it comes back. Rows can carry a badge of words or a count,
// which grows in and out at the row's end. Caption rows head the groups of rows, and a row can be drawn by a node
// of its own. A click chooses a row. With focus, Up and Down move the focus ring between the rows that take it,
// Home and End go to the ends, and Enter or Space chooses the row with the ring. A row marked Acts acts in place of
// being chosen. Disabled, it fades faint and takes no clicks or keys. A label cut short shows whole in a tooltip.
// Rows grow with large text.
type NavList struct {
	Control
	// Label names the list for a screen reader, such as "Pages". It is not drawn, and shows no popup as Tooltip does;
	// the list takes Tooltip as its name where Label is empty.
	Label string
	// OnSelect runs on the UI goroutine when the user chooses a row; a non-nil result is sent to the application as
	// the list's intent.
	OnSelect func(i int, u *gunim.UI) gunim.Intent
	// OnActivate runs on the UI goroutine when the user activates a row marked Acts, as one that opens a window; a
	// non-nil result is sent to the application as the list's intent.
	OnActivate func(i int, u *gunim.UI) gunim.Intent

	items []NavItem
	// chosen, where set, runs after the user chooses a row or acts on one, as a [NavDrawer] closes over the page.
	chosen func(u *gunim.UI)
	// selected is the chosen row, or -1, and pill the row the pill fades out on while none is chosen.
	selected, pill int
	// foot is the first row at the bottom, or -1.
	foot int
	// cursor is the row the focus ring is on, and ringY and ringH where the ring is drawn and how tall, gliding
	// between rows.
	cursor       int
	ringY, ringH *anim.Float
	// lag and lagH are how far the pill's top and height trail the chosen row's, springing to nothing, and shown how
	// far the pill has faded in.
	lag, lagH, shown *anim.Float
	// hot is the row under the pointer, or -1; hotV lights it, and was is the row left, fading out with wasV.
	hot, was   int
	hotV, wasV *anim.Float
	// badges hold the badges growing in or out, by row, until they settle.
	badges map[int]*navBadge
	click  Clicker
	tip    PartTip
	shaped map[int]*navText
	// wraps holds each row's label laid out at its room, where it takes more than one line, kept across paints so the rows'
	// heights stay known for rows out of view.
	wraps []navWrap
	// size is the list's size from the last layout, and shown the rows painted last.
	size     geom.Size
	from, to int
	// rowH, capH, gap and capGap are a row's and a caption's height, the gap after a row and the room above a
	// caption, and divH a divider's height, from the last layout; line and capLine measure a line of each.
	rowH, capH, gap, capGap, divH float32
	line, capLine                 shapedText
	// tops holds where each row starts, without the room the foot rows are pushed down by, and end where the last
	// row ends. measured holds what tops was worked out from, and stale says the rows changed since.
	tops     []float32
	end      float32
	measured [5]float32
	stale    bool
	// nodes finds the row of each Node, nodeH holds each Node's height from its last layout, and placed and seen are
	// kept between layouts to place them with no allocation.
	nodes  map[gunim.Node]int
	nodeH  map[gunim.Node]float32
	placed []navPlaced
	seen   map[gunim.Node]bool
}

// navPlaced is a row's node, laid out, for placing once the rows' tops are known.
type navPlaced struct {
	kid gunim.Child
	row int
}

// navBadge is a badge growing in or shrinking out, keeping its words while it goes.
type navBadge struct {
	shown *anim.Float
	text  string
}

// navWrap is a row's label measured at the room the row gives it: shaped on one line, and where that is too long,
// laid out on two at most. lines is how many it takes, and h the row's height for them, with their room.
type navWrap struct {
	one   shapedText
	para  laidText
	lines int
	h     float32
}

// navText is a row's shaped words.
type navText struct {
	label, count shapedText
	ell          fitText
	cut          bool
	// upper is the label in capitals, for a caption, made from upperOf.
	upper, upperOf string
}

// NewNavList returns a list of items, the first that can be chosen chosen.
func NewNavList(items ...NavItem) *NavList {
	n := &NavList{Control: newControl(), hot: -1, was: -1, ringY: anim.NewFloat(0), ringH: anim.NewFloat(0),
		lag: anim.NewFloat(0), lagH: anim.NewFloat(0), shown: anim.NewFloat(1), hotV: anim.NewFloat(0),
		wasV: anim.NewFloat(0), badges: map[int]*navBadge{}, shaped: map[int]*navText{},
		nodes: map[gunim.Node]int{}, nodeH: map[gunim.Node]float32{}, seen: map[gunim.Node]bool{}}
	n.Add(n.ringY, n.ringH, n.lag, n.lagH, n.shown, n.hotV, n.wasV)
	n.selected, n.cursor = -1, 0
	n.SetItems(items, nil)
	n.selected = n.nearest(0, n.choosable)
	n.pill = max(n.selected, 0)
	n.shown.Jump(anim.OnOff(n.selected >= 0))
	return n
}

// Children implements [gunim.Composite]: the rows' nodes.
func (n *NavList) Children() []gunim.Node {
	var out []gunim.Node
	for _, it := range n.items {
		if it.Node != nil {
			out = append(out, it.Node)
		}
	}
	return out
}

// Items returns the rows.
func (n *NavList) Items() []NavItem { return n.items }

// SetItems makes items the rows, and sends no intent. The chosen row and the focus ring stay on their rows, found by
// Key, and the ring glides with its row. Where their row goes, they keep its place: the row now nearest it that can be
// chosen, or take the ring, is chosen, or has the ring. With none chosen, none stays chosen. Once laid out, a badge
// that comes or goes grows or shrinks.
func (n *NavList) SetItems(items []NavItem, u *gunim.UI) {
	from := n.oldRows(items)
	badges := map[int]*navBadge{}
	for i, was := range from {
		if b := n.badges[was]; was >= 0 && b != nil {
			badges[i] = b
		}
	}
	if n.laid && u != nil {
		for i, was := range from {
			if was < 0 {
				continue
			}
			before := n.items[was].words()
			if (before != "") == (items[i].words() != "") {
				continue
			}
			b := badges[i]
			if b == nil {
				b = &navBadge{shown: anim.NewFloat(anim.OnOff(before != ""))}
				badges[i] = b
				n.Add(b.shown)
			}
			if before != "" {
				b.text = before
				b.shown.Animate(0, Settle.Get(u.Theme()))
			} else {
				b.shown.Animate(1, Quick.Get(u.Theme()))
			}
		}
	}
	for i, b := range n.badges {
		if !slices.Contains(from, i) {
			n.Remove(b.shown)
		}
	}
	n.badges = badges
	selected, cursor, pill := n.selected, n.cursor, n.pill
	follow := func(was int) int {
		if was < 0 {
			return -1
		}
		if i := slices.Index(from, was); i >= 0 {
			return i
		}
		return -2 - was
	}
	n.items = items
	n.selected, n.cursor, n.pill = follow(selected), follow(cursor), follow(pill)
	// A row that went leaves its place to the row nearest it that can take its part.
	if n.selected < -1 {
		n.selected = n.nearest(-2-n.selected, n.choosable)
	} else if n.selected >= 0 && !n.choosable(n.selected) {
		n.selected = n.nearest(n.selected, n.choosable)
	}
	if n.cursor < 0 {
		n.cursor = max(n.nearest(max(-2-n.cursor, 0), n.reachable), 0)
	} else if !n.reachable(n.cursor) {
		n.cursor = max(n.nearest(n.cursor, n.reachable), 0)
	}
	if n.selected >= 0 {
		n.pill = n.selected
	} else if n.pill < 0 {
		// The pill's row went with none chosen: there is nothing to fade.
		n.pill = 0
		n.shown.Jump(0)
	}
	n.foot = -1
	for i, it := range items {
		if it.Foot {
			n.foot = i
			break
		}
	}
	clear(n.nodes)
	for i, it := range items {
		if it.Node != nil {
			if _, ok := n.nodes[it.Node]; !ok {
				n.nodes[it.Node] = i
			}
		}
	}
	clear(n.shaped)
	n.wraps = n.wraps[:0]
	n.stale = true
	n.measure()
	if n.laid {
		// The ring goes with its row, gliding on where it was gliding.
		if to := n.top(n.cursor); n.ringY.Active() && u != nil {
			n.ringY.Animate(to, Quick.Get(u.Theme()))
			n.ringH.Animate(n.height(n.cursor), Quick.Get(u.Theme()))
		} else {
			n.ringY.Jump(to)
			n.ringH.Jump(n.height(n.cursor))
		}
	}
	u.Invalidate()
}

// oldRows returns, for each of items, the row it was before: the row with its Key, or for a row with no Key the row in
// its place, or -1 for none.
func (n *NavList) oldRows(items []NavItem) []int {
	byKey := map[Key]int{}
	for i, it := range n.items {
		if _, seen := byKey[it.Key]; it.Key != "" && !seen {
			byKey[it.Key] = i
		}
	}
	from := make([]int, len(items))
	for i, it := range items {
		from[i] = -1
		switch was, ok := byKey[it.Key]; {
		case it.Key != "" && ok:
			from[i] = was
			// Only the first new row with a key follows the old one.
			delete(byKey, it.Key)
		case it.Key == "" && i < len(n.items) && n.items[i].Key == "":
			from[i] = i
		}
	}
	return from
}

// choosable reports whether row i can be chosen: it is neither a caption nor a row that acts.
func (n *NavList) choosable(i int) bool {
	return !n.items[i].Caption && !n.items[i].Acts && !n.items[i].Divider
}

// reachable reports whether the focus ring stops on row i: any row but a caption that does not act.
func (n *NavList) reachable(i int) bool {
	return !n.items[i].Divider && (!n.items[i].Caption || n.items[i].Acts)
}

// nearest returns the row nearest i that ok says yes to, or -1 for none. It looks at i first, and at each distance
// looks after i first.
func (n *NavList) nearest(i int, ok func(int) bool) int {
	i = min(max(i, 0), len(n.items)-1)
	for d := 0; i >= 0 && (i+d < len(n.items) || i-d >= 0); d++ {
		if j := i + d; j < len(n.items) && ok(j) {
			return j
		}
		if j := i - d; j >= 0 && ok(j) {
			return j
		}
	}
	return -1
}

// next returns the row the ring stops on after i going by step, or i where there is none.
func (n *NavList) next(i, step int) int {
	for j := i + step; j >= 0 && j < len(n.items); j += step {
		if n.reachable(j) {
			return j
		}
	}
	return i
}

// Cursor returns the row the focus ring is on.
func (n *NavList) Cursor() int { return n.cursor }

// SetCursor puts the focus ring on row i, where it shows with focus, and sends no intent. A caption that does not act
// takes no ring. Once laid out the ring glides there and the row scrolls into view; before that, or with a nil u, it
// jumps.
func (n *NavList) SetCursor(i int, u *gunim.UI) {
	if i < 0 || i >= len(n.items) || !n.reachable(i) {
		return
	}
	if !n.laid || u == nil {
		n.cursor = i
		n.ringY.Jump(n.top(i))
		n.ringH.Jump(n.height(i))
		return
	}
	n.moveCursor(i, u)
}

// Selected returns the chosen row, or -1 for none.
func (n *NavList) Selected() int { return n.selected }

// SetSelected chooses row i, or none for -1, and sends no intent; it brings the focus ring along where it was on the
// chosen row. A caption or a row that acts is never chosen. Once laid out the pill glides to the row, fades in where
// none was chosen and fades out for none; before that, or with a nil u, it jumps.
func (n *NavList) SetSelected(i int, u *gunim.UI) {
	if i < -1 || i >= len(n.items) || i == n.selected || i >= 0 && !n.choosable(i) {
		return
	}
	jump := !n.laid || u == nil
	if i < 0 {
		n.selected = -1
		if jump {
			n.shown.Jump(0)
			return
		}
		n.shown.Animate(0, Settle.Get(u.Theme()))
		u.Invalidate()
		return
	}
	from, fromH := n.top(n.pill)+n.lag.Value(), n.height(n.pill)+n.lagH.Value()
	// A ring left on the chosen row goes along with it.
	if n.selected >= 0 && n.cursor == n.selected {
		n.SetCursor(i, u)
	}
	was := n.selected
	n.selected, n.pill = i, i
	if jump {
		n.lag.Jump(0)
		n.lagH.Jump(0)
		n.shown.Jump(1)
		return
	}
	if was < 0 && n.shown.Value() < 0.01 {
		// From none, the pill fades in on its row.
		n.lag.Jump(0)
		n.lagH.Jump(0)
	} else {
		n.lag.Jump(from - n.top(i))
		n.lagH.Jump(fromH - n.height(i))
		n.lag.Animate(0, Settle.Get(u.Theme()))
		n.lagH.Animate(0, Settle.Get(u.Theme()))
	}
	n.shown.Animate(1, Quick.Get(u.Theme()))
	u.Invalidate()
}

// choose chooses row i, or acts for a row marked Acts, and tells the application.
func (n *NavList) choose(i int, u *gunim.UI) {
	if i < 0 || i >= len(n.items) || !n.reachable(i) {
		return
	}
	n.moveCursor(i, u)
	if n.chosen != nil {
		defer n.chosen(u)
	}
	if n.items[i].Acts {
		if n.OnActivate != nil {
			act(u, n, gunim.CuePress, n.OnActivate, i)
		}
		return
	}
	if i == n.selected {
		return
	}
	n.SetSelected(i, u)
	act(u, n, gunim.CueSelect, n.OnSelect, i)
}

// moveCursor puts the focus ring on row i, and scrolls the row into view.
func (n *NavList) moveCursor(i int, u *gunim.UI) {
	if len(n.items) == 0 {
		return
	}
	n.cursor = min(max(i, 0), len(n.items)-1)
	n.ringY.Animate(n.top(n.cursor), Quick.Get(u.Theme()))
	n.ringH.Animate(n.height(n.cursor), Quick.Get(u.Theme()))
	u.RevealRect(n, geom.Rc(0, n.top(n.cursor), n.size.W, n.height(n.cursor)))
	u.Invalidate()
}

// height is row i's height.
func (n *NavList) height(i int) float32 {
	if i < 0 || i >= len(n.items) {
		return n.rowH
	}
	switch it := &n.items[i]; {
	case it.Divider:
		return n.divH
	case it.Node != nil:
		if h, ok := n.nodeH[it.Node]; ok {
			return h
		}
		return n.rowH
	case it.Caption:
		return n.capH
	}
	if i < len(n.wraps) && n.wraps[i].lines > 1 {
		return max(n.rowH, n.wraps[i].h)
	}
	return n.rowH
}

// labelFace is the face row i's label is set in.
func (n *NavList) labelFace(i int, th *theme.Live) *text.Face {
	if i == n.selected && NavSelectedBold.Get(th) {
		return faceIn(BoldFont, th)
	}
	return faceIn(Font, th)
}

// wrapLabels measures each row's label at the room its row gives it, w wide: a label too long for one line takes up to three,
// and its row grows to hold them, so "Kept on this phone" at twice the text size reads whole.
func (n *NavList) wrapLabels(w float32, f gunim.Frame) {
	th := f.Theme
	if len(n.wraps) != len(n.items) {
		n.wraps = slices.Grow(n.wraps[:0], len(n.items))[:len(n.items)]
		clear(n.wraps)
		n.stale = true
	}
	ts, size, gap := TextSize.Get(th), IconSize.Get(th), ControlGap.Get(th)
	for i := range n.items {
		it, wr := &n.items[i], &n.wraps[i]
		lines, h := 1, float32(0)
		if it.Node == nil && !it.Caption && !it.Divider && it.Label != "" {
			room := w - 2*NavPadding.Get(th)
			if it.Icon != nil {
				room -= size + gap
			}
			switch words := it.words(); {
			case words != "":
				run := wr.one.shape(faceIn(it.BadgeFace, th), words, BadgeSize.Get(th))
				room -= run.Advance + 2*BadgePadding.Get(th) + gap
			case it.Trail != nil:
				room -= size + gap
			}
			face := n.labelFace(i, th)
			if room > 0 && wr.one.shape(face, it.Label, ts).Advance > room {
				st := f.TextStyle(ts)
				st.MaxLines = navLabelLines
				p := wr.para.layout(face, it.Label, st, room)
				lines, h = len(p.Lines), p.Size.H+NavRowRoom.Get(th)
			}
		}
		if lines != wr.lines || h != wr.h {
			wr.lines, wr.h = lines, h
			n.stale = true
		}
	}
}

// navLabelLines is the most lines a row's label takes: a phone's narrow drawer at twice the text size holds a label
// of three or four words on three.
const navLabelLines = 3

// measure works out where each row starts, where the rows or what sizes them changed.
func (n *NavList) measure() {
	key := [5]float32{n.rowH, n.capH, n.gap, n.capGap, n.divH}
	if !n.stale && key == n.measured && len(n.tops) == len(n.items) {
		return
	}
	n.stale, n.measured = false, key
	n.tops = slices.Grow(n.tops[:0], len(n.items))[:len(n.items)]
	y := float32(0)
	for i := range n.items {
		if i > 0 {
			y += n.gap
			if n.items[i].Caption && n.items[i].Node == nil {
				y += n.capGap
			}
		}
		n.tops[i] = y
		y += n.height(i)
	}
	n.end = y
}

// rows is the height the rows take, without the room the foot rows are pushed down by.
func (n *NavList) rows() float32 { return n.end }

// spare is how far the foot rows sit below the rows before them.
func (n *NavList) spare() float32 {
	if n.foot < 0 {
		return 0
	}
	return max(0, n.size.H-n.rows())
}

// top is where row i starts.
func (n *NavList) top(i int) float32 {
	if i < 0 || i >= len(n.tops) {
		return 0
	}
	y := n.tops[i]
	if n.foot >= 0 && i >= n.foot {
		y += n.spare()
	}
	return y
}

// before returns the last row that starts at or above y, with the foot rows where they stand, or -1 for none.
func (n *NavList) before(y float32) int {
	if n.foot >= 0 && y >= n.top(n.foot) {
		y -= n.spare()
	} else if n.foot >= 0 {
		// Above the foot rows, only the rows before them count.
		return sort.Search(n.foot, func(i int) bool { return n.tops[i] > y }) - 1
	}
	return sort.Search(len(n.tops), func(i int) bool { return n.tops[i] > y }) - 1
}

// at returns the row at y, or -1 for none, as in a gap or past the ends.
func (n *NavList) at(y float32) int {
	i := n.before(y)
	if i < 0 || y >= n.top(i)+n.height(i) {
		return -1
	}
	return i
}

// hit returns the row at y the pointer lights and chooses, or -1 where it is none or a still caption.
func (n *NavList) hit(y float32) int {
	if i := n.at(y); i >= 0 && n.reachable(i) {
		return i
	}
	return -1
}

// near returns the row at or just before y, kept to the rows there are.
func (n *NavList) near(y float32) int {
	if len(n.items) == 0 {
		return 0
	}
	return min(max(n.before(y), 0), len(n.items)-1)
}

// Handle implements [gunim.Handler].
func (n *NavList) Handle(e input.Event, u *gunim.UI) bool {
	n.showTip(e, u, n)
	th := u.Theme()
	if n.Disabled {
		n.setHot(-1, th)
		return n.handleDisabled(e, u, nil)
	}
	switch e := e.(type) {
	case input.PointerEnter:
		n.setHot(n.hit(e.Pos.Y), th)
		n.tip.Handle(e, u, n, n.tipText(n.hot))
		return false
	case input.PointerMove:
		n.setHot(n.hit(e.Pos.Y), th)
		n.tip.Handle(e, u, n, n.tipText(n.hot))
		return false
	case input.PointerLeave:
		n.setHot(-1, th)
		n.tip.Handle(e, u, n, "")
		return false
	case input.PointerDown:
		n.tip.Handle(e, u, n, "")
		if e.Button != input.ButtonPrimary {
			return false
		}
		n.click.Press(e, n.hit(e.Pos.Y))
	case input.PointerUp:
		if i := n.hit(e.Pos.Y); n.click.Release(e, i) && i >= 0 && e.Pos.X >= 0 && e.Pos.X < n.size.W {
			n.choose(i, u)
		}
	case input.FocusGained:
		// The ring comes back on the row it was left on.
		n.ringY.Jump(n.top(n.cursor))
		n.ringH.Jump(n.height(n.cursor))
	case input.KeyPress:
		if e.Mods.Has(input.ModControl) || e.Mods.Has(input.ModAlt) || e.Mods.Has(input.ModSuper) {
			return false
		}
		switch e.Key {
		case input.KeyUp:
			n.moveCursor(n.next(n.cursor, -1), u)
		case input.KeyDown:
			n.moveCursor(n.next(n.cursor, 1), u)
		case input.KeyHome:
			n.moveCursor(n.next(-1, 1), u)
		case input.KeyEnd:
			n.moveCursor(n.next(len(n.items), -1), u)
		case input.KeyEnter, input.KeyKPEnter, input.KeySpace:
			// Held down, the key chooses once.
			if !e.Repeat {
				n.choose(n.cursor, u)
			}
		default:
			return false
		}
	default:
		if !n.ringFollows(e, th) {
			return false
		}
	}
	u.Invalidate()
	return true
}

// setHot lights row i, under the pointer, or none for -1: it lights quickly, and the row left fades out more slowly.
func (n *NavList) setHot(i int, th *theme.Live) {
	if i == n.hot {
		return
	}
	if n.hot >= 0 {
		n.was = n.hot
		n.wasV.Jump(n.hotV.Value())
		n.wasV.Animate(0, Settle.Get(th))
	}
	n.hot = i
	n.hotV.Jump(0)
	if i >= 0 {
		n.hotV.Animate(1, Quick.Get(th))
	}
}

// tipText is row i's whole label where it was cut short.
func (n *NavList) tipText(i int) string {
	if t := n.shaped[i]; t != nil && t.cut && i < len(n.items) {
		return n.items[i].Label
	}
	return ""
}

// Step implements [anim.Stepper]: it drops the badges that have settled.
func (n *NavList) Step(dt time.Duration) bool {
	moving := n.Group.Step(dt)
	for i, b := range n.badges {
		if !b.shown.Active() {
			n.Remove(b.shown)
			delete(n.badges, i)
		}
	}
	return moving
}

// Layout implements [gunim.Node]: as tall as its rows, or as tall as it is given with foot rows, and as wide as it
// is given.
func (n *NavList) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	if n.Disabled {
		n.click.Cancel()
	}
	th := f.Theme
	line := n.line.shape(faceIn(Font, th), "Ag", TextSize.Get(th)).Height()
	n.rowH, n.gap = max(NavRowHeight.Get(th), line+NavRowRoom.Get(th)), NavGap.Get(th)
	capLine := n.capLine.shape(faceIn(BoldFont, th), "Ag", NavCaptionSize.Get(th)).Height()
	n.capH, n.capGap = max(NavCaptionHeight.Get(th), capLine), NavCaptionGap.Get(th)
	n.divH = 2*NavDividerRoom.Get(th) + 1
	w := c.Max.W
	if w <= 0 {
		w = NavWidth.Get(th)
	}
	w = max(w, c.Min.W)
	n.layoutNodes(kids, f, w)
	n.wrapLabels(w, f)
	n.measure()
	h := n.rows()
	if n.foot >= 0 && c.Max.H > 0 {
		h = max(h, c.Max.H)
	}
	if !n.laid {
		n.lag.Jump(0)
		n.lagH.Jump(0)
	}
	n.follow(th)
	n.size = c.Constrain(geom.Sz(w, h))
	for _, pl := range n.placed {
		pl.kid.Place(geom.Pt(0, n.top(pl.row)))
	}
	clear(n.placed)
	n.placed = n.placed[:0]
	if f.Measuring() {
		return n.size
	}
	// The ring keeps to its row as rows above it grow or shrink.
	if to, toH := n.top(n.cursor), n.height(n.cursor); n.ringY.Target() != to || n.ringH.Target() != toH {
		if n.ringY.Active() {
			n.ringY.Animate(to, Quick.Get(th))
			n.ringH.Animate(toH, Quick.Get(th))
		} else {
			n.ringY.Jump(to)
			n.ringH.Jump(toH)
		}
	}
	return n.size
}

// layoutNodes lays out the rows' nodes w wide, keeping their heights, adds the nodes of new rows to the tree and
// drops those whose rows have gone. They are placed once the rows' tops are known.
func (n *NavList) layoutNodes(kids gunim.Children, f gunim.Frame, w float32) {
	if len(n.nodes) == 0 && kids.Len() == 0 {
		return
	}
	u := f.UI()
	lay := func(kid gunim.Child, row int) {
		s := kid.Layout(gunim.Constraints{Min: geom.Sz(w, 0), Max: geom.Sz(w, 0)})
		if old, ok := n.nodeH[kid.Node()]; !ok || old != s.H {
			n.nodeH[kid.Node()] = s.H
			n.stale = true
		}
		n.placed = append(n.placed, navPlaced{kid, row})
	}
	clear(n.seen)
	for kid := range kids.All {
		node := kid.Node()
		row, ok := n.nodes[node]
		switch {
		case ok:
			n.seen[node] = true
			lay(kid, row)
		case u != nil && u.Presence(node) != gunim.Exiting:
			kids.Drop(node)
			delete(n.nodeH, node)
		}
	}
	if len(n.seen) == len(n.nodes) || u == nil {
		return
	}
	for node, row := range n.nodes {
		if !n.seen[node] {
			lay(kids.Build(node), row)
		}
	}
}

// Paint implements [gunim.Node]: the pill, then the rows in view over it.
func (n *NavList) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	defer n.faint(p, box)()
	th := f.Theme
	radius := NavRadius.Get(th)
	view := geom.Rect{Max: box.Point()}
	if v, ok := p.Visible(); ok {
		view.Min.Y, view.Max.Y = max(view.Min.Y, v.Min.Y), min(view.Max.Y, v.Max.Y)
	}
	pill, shown := n.pillRect(box), min(max(n.shown.Value(), 0), 1)
	if len(n.items) > 0 && shown > 0.001 {
		p.RRect(pill, radius, paint.Solid(paint.Faded(NavSelected.Get(th), shown)))
		if mw := NavMarkWidth.Get(th); mw > 0 {
			mark := min(NavMark.Get(th), pill.Size().H)
			p.RRect(geom.Rc(0, pill.Min.Y+(pill.Size().H-mark)/2, mw, mark), mw/2,
				paint.Solid(paint.Faded(Accent.Get(th), shown)))
		}
	}
	n.from, n.to = n.near(view.Min.Y), n.near(view.Max.Y)
	for i := range n.shaped {
		if i < n.from || i > n.to {
			delete(n.shaped, i)
		}
	}
	inks := n.inks(th)
	for i := n.from; i <= n.to && i < len(n.items); i++ {
		top := n.top(i)
		if top >= view.Max.Y || top+n.height(i) <= view.Min.Y {
			continue
		}
		n.paintRow(p, f, &inks, i, geom.Rc(0, top, box.W, n.height(i)), pill, shown)
	}
	for kid := range kids.All {
		if i, ok := n.nodes[kid.Node()]; ok && i >= n.from && i <= n.to {
			kid.Paint(p)
		}
	}
	if len(n.items) > 0 {
		n.paintRing(p, geom.Rc(0, n.ringY.Value(), box.W, n.ringH.Value()), radius, th)
	}
}

// pillRect is where the pill is drawn, gliding to its row.
func (n *NavList) pillRect(box geom.Size) geom.Rect {
	return geom.Rc(0, n.top(n.pill)+n.lag.Value(), box.W, max(n.height(n.pill)+n.lagH.Value(), 0))
}

// navInks are the colours rows are drawn in, read once a paint.
type navInks struct {
	ink, icon, quiet, caption color.NRGBA
	// sel, selIcon and selQuiet are the chosen row's label, icon and quiet trailing icon inks. The quiet one takes
	// the chosen icon's ink where a theme sets one, and keeps quiet's where none does.
	sel, selIcon, selQuiet color.NRGBA
}

// inks reads the rows' colours from th: each ink a theme leaves unset follows the one it falls back on.
func (n *NavList) inks(th *theme.Live) navInks {
	var k navInks
	k.ink, k.quiet = NavInk.GetOr(th, Ink.Get(th)), Placeholder.Get(th)
	k.icon, k.caption = NavIconInk.GetOr(th, k.ink), NavCaptionInk.GetOr(th, k.quiet)
	k.sel = NavSelectedInk.GetOr(th, k.ink)
	k.selIcon = NavSelectedIconInk.GetOr(th, NavSelectedInk.GetOr(th, k.icon))
	k.selQuiet = NavSelectedIconInk.GetOr(th, NavSelectedInk.GetOr(th, k.quiet))
	return k
}

// paintRow paints row i in r: its hover, icon, label and what sits at its end, or its caption.
func (n *NavList) paintRow(p *paint.Painter, f gunim.Frame, inks *navInks, i int, r geom.Rect, pill geom.Rect,
	shown float32) {
	th := f.Theme
	it := &n.items[i]
	if it.Divider {
		pad, hair := NavPadding.Get(th), devicePixels(p, 1)
		p.RRect(geom.Rc(r.Min.X+pad, r.Min.Y+(r.Size().H-hair)/2, max(r.Size().W-2*pad, 0), hair), 0,
			paint.Solid(DividerInk.Get(th)))
		return
	}
	radius := NavRadius.Get(th)
	lit := float32(0)
	switch i {
	case n.hot:
		lit = n.hotV.Value()
	case n.was:
		lit = n.wasV.Value()
	}
	if i == n.selected {
		lit = 0
	}
	if lit > 0.01 {
		// Only its colour fades, so the hover stays on whole pixels.
		still := p.Still()
		p.RRect(r, radius, paint.Solid(paint.Faded(NavHover.Get(th), min(lit, 1))))
		still()
	}
	if it.Node != nil {
		return
	}
	t := n.shaped[i]
	if t == nil {
		t = &navText{}
		n.shaped[i] = t
	}
	pad := NavPadding.Get(th)
	x, right := r.Min.X+pad, r.Max.X-pad
	mid := r.Min.Y + r.Size().H/2
	if it.Caption {
		n.paintCaption(p, f, inks, it, t, x, right, mid)
		return
	}
	// On the pill, the row takes the chosen inks as the pill covers it.
	on := max(0, min(r.Max.Y, pill.Max.Y)-max(r.Min.Y, pill.Min.Y)) / max(r.Size().H, 1) * shown
	ink, icn, quiet := inks.ink, inks.icon, inks.quiet
	if on > 0 {
		ink, icn = anim.Mix(anim.ColorCodec, ink, inks.sel, on), anim.Mix(anim.ColorCodec, icn, inks.selIcon, on)
		quiet = anim.Mix(anim.ColorCodec, quiet, inks.selQuiet, on)
	}
	size := IconSize.Get(th)
	if it.Icon != nil {
		PaintIcon(p, th, it.Icon, geom.Rc(x, mid-size/2, size, size), icn)
		x += size + ControlGap.Get(th)
	}
	words := it.words()
	grown := anim.OnOff(words != "")
	if b := n.badges[i]; b != nil {
		grown = min(max(b.shown.Value(), 0), 1)
		if words == "" {
			words = b.text
		}
	}
	switch {
	case grown > 0.001:
		bink := Accent.Get(th)
		if it.BadgeInk.Key() != "" {
			bink = it.BadgeInk.Get(th)
		}
		if on > 0 {
			bink = anim.Mix(anim.ColorCodec, bink, NavSelectedBadgeInk.GetOr(th, bink), on)
		}
		w := n.paintBadge(p, th, it, t, words, bink, right, mid, grown)
		right -= w + ControlGap.Get(th)
	case it.Trail != nil:
		PaintIcon(p, th, it.Trail, geom.Rc(right-size, mid-size/2, size, size), quiet)
		right -= size + ControlGap.Get(th)
	}
	if i < len(n.wraps) && n.wraps[i].lines > 1 {
		// A label too long for one line reads on two, laid out at the room the row gave it.
		para := n.wraps[i].para.p
		t.cut = para.Truncated
		para.Paint(p, geom.Pt(x, mid-para.Size.H/2), ink)
		return
	}
	face := n.labelFace(i, th)
	run := t.label.shape(face, it.Label, TextSize.Get(th))
	t.cut = run.Advance > right-x
	if right > x {
		run = t.ell.fit(&t.label, right-x)
		run.Paint(p, geom.Pt(x, mid-run.Height()/2), ink)
	}
}

// paintBadge paints row it's badge saying words in ink, ending at right and centred on mid, grown in that far, and
// returns its width.
func (n *NavList) paintBadge(p *paint.Painter, th *theme.Live, it *NavItem, t *navText, words string,
	ink color.NRGBA, right, mid, grown float32) float32 {
	run := t.count.shape(faceIn(it.BadgeFace, th), words, BadgeSize.Get(th))
	bh, bpad := BadgeHeight.Get(th), BadgePadding.Get(th)
	dot := float32(0)
	if it.BadgeDot {
		dot = NavBadgeDot.Get(th) + NavBadgeDotGap.Get(th)
	}
	w := (run.Advance + dot + 2*bpad) * grown
	badge := geom.Rc(right-w, mid-bh/2, w, bh)
	if grown < 1 {
		defer p.Layer(paint.LayerOpts{Bounds: badge, Opacity: grown})()
	}
	fill := ink
	fill.A = uint8(float32(fill.A) * min(max(BadgeTint.Get(th), 0), 1))
	p.RRect(badge, bh/2, paint.Solid(fill))
	x := badge.Min.X + bpad
	if it.BadgeDot {
		d := NavBadgeDot.Get(th)
		if x+d <= badge.Max.X {
			p.RRect(geom.Rc(x, mid-d/2, d, d), d/2, paint.Solid(ink))
		}
		x += dot
	}
	run.PaintFaded(p, geom.Pt(x, mid-run.Height()/2), ink, max(badge.Max.X-bpad-x, 0), TextFade.Get(th))
	return w
}

// paintCaption paints a caption's words in capitals from x, and its trailing icon ending at right, centred on mid.
func (n *NavList) paintCaption(p *paint.Painter, f gunim.Frame, inks *navInks, it *NavItem, t *navText, x, right,
	mid float32) {
	th := f.Theme
	if it.Trail != nil {
		size := NavCaptionIcon.Get(th)
		PaintIcon(p, th, it.Trail, geom.Rc(right-size, mid-size/2, size, size), inks.caption)
		right -= size + ControlGap.Get(th)
	}
	words := it.Label
	if NavCaptionUpper.Get(th) {
		if t.upperOf != it.Label || t.upper == "" {
			t.upper, t.upperOf = text.Upper(it.Label), it.Label
		}
		words = t.upper
	}
	st := f.TextStyle(NavCaptionSize.Get(th))
	st.Tracking = NavCaptionTracking.Get(th)
	run := t.label.shapeStyle(faceIn(BoldFont, th), words, st)
	t.cut = run.Advance > right-x
	if right > x {
		run = t.ell.fit(&t.label, right-x)
		run.Paint(p, geom.Pt(x, mid-run.Height()/2), inks.caption)
	}
}

// Access implements [gunim.Accessible]: a list with an item for each row in view, the chosen one selected, and a
// heading for each caption.
func (n *NavList) Access() access.Info {
	info := access.Info{Role: access.RoleList, Name: n.accessName(n.Label), State: n.accessState()}
	// Active counts the parts, which start at the first row in view and leave the dividers out.
	if n.cursor >= n.from && n.cursor <= n.to && n.cursor < len(n.items) && !n.items[n.cursor].Divider {
		info.Active = n.partOf(n.cursor) + 1
	}
	for i := n.from; i <= n.to && i < len(n.items); i++ {
		it := &n.items[i]
		if it.Divider {
			continue
		}
		part := access.Info{Role: access.RoleListItem, Name: it.Label, State: n.accessState(), Key: partKey(it.Key, i)}
		if it.Caption {
			part.Role = access.RoleHeading
		}
		if n.reachable(i) {
			part.Actions = []string{access.ActionPress}
		}
		part.Bounds = geom.Rc(0, n.top(i), n.size.W, n.height(i))
		switch words := it.words(); {
		case words != "" && it.BadgeLabel != "":
			part.Description = it.BadgeLabel
		case words != "":
			part.Description = words
		}
		if i == n.selected {
			part.State |= access.StateSelected
		}
		info.Parts = append(info.Parts, part)
	}
	return n.accessHeld(info)
}

// partKey is the key of row i's part for a screen reader: from the row's Key, so a hold on it follows the row, and
// from its place for a row with none.
func partKey(k Key, i int) uint64 {
	if k == "" {
		return uint64(i) + 1
	}
	h := fnv.New64a()
	h.Write([]byte(k))
	// The top bit keeps it apart from the keys of rows with none.
	return h.Sum64() | 1<<63
}

// partOf is row i's part for a screen reader: its place among the rows in view, the dividers left out.
func (n *NavList) partOf(i int) int {
	p := 0
	for j := n.from; j < i && j < len(n.items); j++ {
		if !n.items[j].Divider {
			p++
		}
	}
	return p
}

// rowOfPart is the row of part p for a screen reader, or past the rows in view where there is none.
func (n *NavList) rowOfPart(p int) int {
	i := n.from
	for ; i <= n.to && i < len(n.items); i++ {
		if n.items[i].Divider {
			continue
		}
		if p == 0 {
			return i
		}
		p--
	}
	return len(n.items)
}

// AccessAct implements [gunim.AccessActor]: pressing a row chooses it.
func (n *NavList) AccessAct(r access.Request, u *gunim.UI) bool {
	i := n.rowOfPart(r.Part)
	if r.Action != access.ActionPress || r.Part < 0 || i >= len(n.items) || i > n.to || n.Disabled ||
		!n.reachable(i) {
		return false
	}
	n.choose(i, u)
	return true
}

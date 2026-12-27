package widget

import (
	"image/color"
	"math"
	"slices"
	"sort"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// Menu is a list of items to pick from, shown in a popup: the list a
// [Dropdown] opens and the menu a [ContextMenu] opens.
//
// A highlight glides to the item under the pointer, or to the one the
// arrow keys reach. The menu fades and unfolds from its top as it
// opens, and fades as it closes. Its card is round, with a border and a
// shadow, in [MenuMargin] of room round it, in a popup and in the
// window's tree alike. Where the display server cannot blend windows,
// the menu fills its popup's window, square, and appears at once.
//
// A menu taller than the room it is given, or than the screen leaves
// it, scrolls: by the wheel, a finger, its bar, and the keys, which
// keep the highlight in view. It draws only the rows in view, so a
// list of many thousands costs about what a short one does a frame. A
// menu wider than its box or the screen cuts its items' text short.
//
// Its items are [MenuItem]s, given to [NewMenu] and changed with
// [Menu.SetItems]. The menu works out what it needs of them once, as they
// are set: its width, and where its lines and captions are.
//
// An item with a submenu shows a chevron at its right, and opens its
// submenu beside the menu once the pointer rests on it, or at once on a
// click, Enter or Right. Left and Escape close the submenu again. The
// submenu stays open while the pointer crosses other items on its way
// there. It opens on the menu's right, or on its left where the screen
// runs out, and moves up to stay on the screen.
type Menu struct {
	anim.Group

	// OnPick runs on the UI goroutine with the index of the item picked,
	// by a click, Enter, Space or its access key. It may act in the
	// window through u, as closing the popup the menu is in; a non-nil
	// result is sent to the application as the menu's intent.
	OnPick func(i int, u *gunim.UI) gunim.Intent
	// OnPickSub runs, in the same way, when an item of a submenu is
	// picked, with its path: the item of this menu whose submenu holds
	// it, then the item in that submenu, and on down for a submenu in a
	// submenu.
	OnPickSub func(path []int, u *gunim.UI) gunim.Intent
	// OnHighlight runs, in the same way, when the pointer or a key moves
	// the highlight, with the item it moved to, or -1.
	OnHighlight func(i int, u *gunim.UI) gunim.Intent
	// MinWidth is the narrowest the menu gets, so a drop-down's list is
	// at least as wide as the drop-down.
	MinWidth float32
	// AccessKeys has the items mark their access keys with a & before the letter, as "&Open", which is not drawn.
	// Without a mark an item's key is its first letter. Typing a key picks its item; see [Menu.Key].
	AccessKeys bool

	// cues underlines the access keys.
	cues bool

	// list is the items, with what the menu needs to know of them. fresh says they were set since the last layout.
	list  *menuList
	fresh bool

	hot int
	// picks counts the lines picked, so a highlight moved on the way to
	// a pick is not told of after it: the pick has closed the menu.
	picks int
	glide bool
	hotY  *anim.Float
	hotOn *anim.Float
	in    *anim.Float

	// shown holds the rows in view shaped, by item. Rows that leave the view are dropped.
	shown map[int]*menuRow
	// cutTip shows a row's text and hint whole while the pointer rests on a row that shows either cut short.
	cutTip PartTip
	// ell and hintEll are an ellipsis for an item's text and a hint's, to measure text cut short.
	ell, hintEll shapedText
	// widest is the widest item's text with its hint, measured once for what widthOf names, and widestHead the
	// widest caption's.
	widest, widestHead float32
	widthOf            menuWidth
	// gut and iconSpace are the room before the items' text for ticks and for icons, from the last layout.
	gut, iconSpace float32
	// card is where the menu is drawn in its box, row and pad the row
	// height and the space around the rows, all from the last layout.
	card     geom.Rect
	margin   float32
	row, pad float32
	// square says the menu fills its box with a square card, in a popup whose window cannot blend.
	square bool
	// bare draws only the highlight and the rows, fading, for a card drawn round them by something else: the menu
	// beside a compact menubar's list.
	bare bool
	// pointer and wasPointer are where the pointer last moved on the menu, and where it was the move before.
	pointer, wasPointer geom.Point
	// rest is where the pointer last was on the menu, and inside says it is on the menu now. follow has the highlight
	// follow the row under it while the wheel or the bar scrolls the rows.
	rest           geom.Point
	inside, follow bool
	// untold says the highlight followed the pointer in a layout, from toldFrom, and OnHighlight is yet to hear of it.
	untold   bool
	toldFrom int
	// scroll scrolls the rows when they are taller than the card, in the space whose top is the first row's.
	scroll scrolling
	// room and wide are how tall and how wide the screen lets the menu's window be, from FitPopup, or 0 where nothing
	// says.
	room, wide float32
	// below is the room the screen leaves below the anchor, from FitPopup.
	below float32
	// cover lets the menu cover its anchor, as a context menu covers the point pressed: it slides up the screen to fit,
	// and keeps to the screen's whole height rather than the taller side of its anchor.
	cover bool
	// button says the menu opened from a button: it is at least [MenuMinWidth] wide.
	button bool
	// held is the least the card gets, scroll bar and all, for a drop-down's list that finds fewer choices; see hold.
	held geom.Size

	// sub is the submenu open, or nil. parent is the menu this one is the submenu of, or nil, and side the room the
	// screen leaves beside the parent's item, from FitPopup.
	sub    *subMenu
	parent *Menu
	side   driver.Room
	// chosen is the path of a drop-down's chosen item, from this menu's items: the submenu of its first item opens with
	// the next highlighted.
	chosen []int
	// wait cancels a submenu waiting to open, or to close for another item, as the pointer rests; waitFor is the item
	// it waits on.
	wait    func()
	waitFor int
	// leaving says the menu is on its way out, and opens no submenu.
	leaving bool
	// leads are the leads of the rows in view, and built those of them among the menu's children at its last layout.
	// gone is a scratch list of the leads that go.
	leads, built, gone []gunim.Node
}

// menuRow is an item's text and hint, shaped. cut says the last paint cut the text or the hint short, so the row's
// tooltip gives them whole.
type menuRow struct {
	label, hint shapedText
	// labelCut and hintCut are the label and the hint cut to fit.
	labelCut, hintCut fitText
	// marked is the label with the letters typed marked, for an item the list marks.
	marked markedText
	cut    bool
	// capitals is a caption's text in capitals, made from capitalsOf, where the theme shows captions so.
	capitals, capitalsOf string
}

// upper returns s in capitals, made once for each text.
func (r *menuRow) upper(s string) string {
	if r.capitalsOf != s || r.capitals == "" && s != "" {
		r.capitals, r.capitalsOf = text.Upper(s), s
	}
	return r.capitals
}

// MenuItem is a line of a [Menu], and of the menus of a [Dropdown], a [MenuButton], a [ContextMenu] and a
// [BarMenu].
type MenuItem struct {
	// Label is the item's text. With [Menu.AccessKeys] it may mark its access key with a & before the letter.
	Label string
	// Hint shows at the right, such as the item's shortcut.
	Hint string
	// Icon shows before the label, in the label's colour.
	Icon *icon.Icon
	// Swatch shows a dot of a colour before the label, where there is no icon, as for a choice of calendars by
	// their colours. A colour with no alpha shows none.
	Swatch color.NRGBA
	// Lead is a node before the label in place of an icon, such as an [Avatar], laid out in a square of
	// [MenuLeadSize] while its row is in view. A node leads one item of one menu at a time; a [Dropdown]'s face
	// leaves it out.
	Lead gunim.Node
	// Checked puts a tick before the item.
	Checked bool
	// Disabled dims the item, and the pointer and the keys pass it by.
	Disabled bool
	// Why says why a disabled item can't be picked now: a screen reader hears it as the item's description, and a
	// tip shows it while the pointer rests on the row.
	Why string
	// Caption makes the item a caption over the group below it: drawn small and dim, and passed by as a disabled
	// item is. [MenuCaptionSize], [MenuCaptionFont], [MenuCaptionTracking] and [MenuCaptionUpper] set its look.
	Caption bool
	// Danger draws the item's text and icon in [MenuDanger], for an item that destroys something, as "Delete".
	Danger bool
	// Break draws a line above the item, grouping the menu. A line above the first item draws nothing.
	Break bool
	// Sub makes the item open a submenu of its items, beside the menu, in place of being picked. The item shows a
	// chevron at the right in place of a hint. A [Menu], a [ContextMenu] and a [Menubar] open it; a pick in it runs
	// their OnPickSub.
	//
	// A Sub with no items opens nothing: the item is a plain one, with no chevron, and a pick on it runs OnPick. So an
	// "Open recent" with no files yet is picked like any other line. To show such a line but have nothing happen, set
	// Disabled as well.
	Sub *Submenu
}

// Submenu is the items of a [MenuItem]'s submenu. It is held by pointer, so items stay comparable.
type Submenu struct {
	Items []MenuItem
}

// subItems returns the items of the item's submenu, or nil for an item with none.
func (it *MenuItem) subItems() []MenuItem {
	if it.Sub == nil {
		return nil
	}
	return it.Sub.Items
}

// Labels returns an item for each label, for a menu of plain lines.
func Labels(labels ...string) []MenuItem {
	items := make([]MenuItem, len(labels))
	for i, s := range labels {
		items[i].Label = s
	}
	return items
}

// menuList is a list of items with what a menu needs to know of them, worked out once as they are set: the lines
// and captions sorted for search, whether any item has a tick and any an icon, and the items that can be widest.
// A drop-down shares its list with the menu it opens.
type menuList struct {
	items []MenuItem
	// lines are the items a line goes above, past the first, and heads the captions, both in order.
	lines, heads []int
	ticks, icons bool
	// hinted are the items with a hint or a submenu, whose width it adds to.
	hinted []int
	// leads says an item has a lead. marks holds the letters to mark in each item's label, for a list of suggestions
	// for what was typed, or nil.
	leads bool
	marks [][]int
	// keys lists the items by their access keys, made on the first key typed.
	keys map[rune][]int
}

// newMenuList returns items with what a menu needs to know of them.
func newMenuList(items []MenuItem) *menuList {
	l := &menuList{items: items}
	// One pass: a long list is read from memory once.
	var ticks, icons bool
	for i := range items {
		it := &items[i]
		// Most items are plain lines, with none of these.
		if it.Hint != "" || it.Icon != nil || it.Swatch != (color.NRGBA{}) || it.Checked || it.Caption || it.Break ||
			len(it.subItems()) > 0 || it.Lead != nil {
			if it.Break && i > 0 {
				l.lines = append(l.lines, i)
			}
			if it.Caption {
				l.heads = append(l.heads, i)
			}
			if it.Hint != "" || len(it.subItems()) > 0 {
				l.hinted = append(l.hinted, i)
			}
			ticks = ticks || it.Checked
			icons = icons || it.Icon != nil || it.Swatch.A > 0
			l.leads = l.leads || it.Lead != nil
		}
	}
	l.ticks, l.icons = ticks, icons
	return l
}

// marked returns the letters to mark in item i's label, or nil.
func (l *menuList) marked(i int) []int {
	if i < len(l.marks) {
		return l.marks[i]
	}
	return nil
}

// menuWidth is what a list of items was measured from: the list, the face and size, whether the access keys' marks
// were left out, and whether the labels alone were, with no hints.
type menuWidth struct {
	list       *menuList
	face, mark *text.Face
	size       float32
	access     bool
	labelsOnly bool
	// caption is how the captions are set, where there are any.
	caption captionLook
}

// captionLook is how a menu sets its captions: the face, the style and whether in capitals.
type captionLook struct {
	face  *text.Face
	style text.Style
	upper bool
}

// captionLookIn returns how a menu whose items are set in face sets its captions in th.
func captionLookIn(th *theme.Live, face *text.Face) captionLook {
	c := captionLook{face: MenuCaptionFont.Get(th), upper: MenuCaptionUpper.Get(th)}
	if c.face == nil {
		c.face = face
	}
	c.style = text.Style{Size: MenuCaptionSize.Get(th), Tracking: MenuCaptionTracking.Get(th)}
	return c
}

// NewMenu returns a menu of items, with nothing highlighted.
func NewMenu(items []MenuItem) *Menu {
	m := &Menu{
		list:  newMenuList(items),
		fresh: true,
		hot:   -1,
		hotY:  anim.NewFloat(0),
		hotOn: anim.NewFloat(0),
		in:    anim.NewFloat(0),

		scroll: newScrolling(),
	}
	m.Add(m.hotY, m.hotOn, m.in, &m.scroll)
	return m
}

// Items returns the menu's items.
func (m *Menu) Items() []MenuItem { return m.list.items }

// SetItems makes items the menu's items. The menu keeps the slice: a change to it goes through SetItems again. The
// highlight stays on its item where that is still enabled, and the view and the highlight come back among the rows
// at once.
func (m *Menu) SetItems(items []MenuItem) { m.setList(newMenuList(items)) }

// setMarked makes items the menu's items, the letters in marks marked in each item's label, as a list of suggestions
// marks what was typed.
func (m *Menu) setMarked(items []MenuItem, marks [][]int) {
	l := newMenuList(items)
	l.marks = marks
	m.setList(l)
}

// Children implements [gunim.Composite]: the menu builds its items' leads as their rows come into view.
func (m *Menu) Children() []gunim.Node { return nil }

// setList makes l the menu's list.
func (m *Menu) setList(l *menuList) {
	if l != m.list {
		m.list, m.fresh = l, true
	}
}

// len returns how many items there are.
func (m *Menu) len() int { return len(m.list.items) }

func flag(list []bool, i int) bool { return i >= 0 && i < len(list) && list[i] }

// headOf returns the first element of s, or nil, so two slices of the same array and length compare equal.
func headOf[T any](s []T) *T {
	if len(s) == 0 {
		return nil
	}
	return &s[0]
}

// sameSlice reports whether a and b are the same elements of the same array.
func sameSlice[T any](a, b []T) bool { return len(a) == len(b) && headOf(a) == headOf(b) }

// isCaption reports whether item i is a caption.
func (m *Menu) isCaption(i int) bool { return i >= 0 && i < m.len() && m.list.items[i].Caption }

func (m *Menu) enabled(i int) bool {
	return i >= 0 && i < m.len() && !m.list.items[i].Disabled && !m.list.items[i].Caption
}

// step returns the enabled item from i on, going by dir, or from
// staying where it is when there is none.
func (m *Menu) step(from, i, dir int) int {
	for ; i >= 0 && i < m.len(); i += dir {
		if m.enabled(i) {
			return i
		}
	}
	return from
}

// around returns the next enabled item from the highlight, going dir, and round from one end to the other, as menus
// do on Windows. With nothing highlighted, Down starts at the first item and Up at the last.
func (m *Menu) around(dir int) int {
	n := m.len()
	at := m.hot
	if at < 0 && dir < 0 {
		at = n
	}
	for k := 1; k <= n; k++ {
		i := ((at+dir*k)%n + n) % n
		if m.enabled(i) {
			return i
		}
	}
	return m.hot
}

// Highlight moves the highlight to item i, gliding from where it was.
// A negative i, or a disabled item, takes it away.
func (m *Menu) Highlight(i int) {
	m.follow = false
	if i >= m.len() {
		i = m.len() - 1
	}
	if !m.enabled(i) {
		i = -1
	}
	m.hot = i
	if i < 0 {
		m.hotOn.Animate(0, anim.Snappy)
		return
	}
	m.hotOn.Animate(1, anim.Snappy)
	if !m.glide {
		// Before the first layout there is nowhere to glide from.
		return
	}
	m.hotY.Animate(m.rowTop(i), anim.Snappy)
	m.reveal(i)
}

// reveal scrolls just far enough to bring item i fully into view.
func (m *Menu) reveal(i int) {
	if !m.scroll.scrollable() || i < 0 || i >= m.len() {
		return
	}
	top, at := m.top(i), m.scroll.base()
	switch {
	case top < at:
		m.scroll.ScrollTo(top, Quick.Get(m.scroll.th))
	case top+m.row > at+m.scroll.viewport:
		m.scroll.ScrollTo(top+m.row-m.scroll.viewport, Quick.Get(m.scroll.th))
	}
}

// FitPopup implements [gunim.PopupFitter]: the menu keeps to the taller of the room below its anchor and above it,
// or, one that covers its anchor, to the screen's height, and scrolls what does not fit. It keeps to the screen's
// width, and cuts long items short.
func (m *Menu) FitPopup(r driver.Room) {
	m.room, m.wide, m.below = 0, 0, r.Below
	if m.parent != nil {
		m.fitBeside(r)
		return
	}
	room := max(r.Below, r.Above)
	if m.cover {
		room = r.Below + r.Above
	}
	if !math.IsInf(float64(room), 1) {
		m.room = room
	} else if m.cover {
		// Nothing says where the screen ends: the menu keeps to a height most screens have.
		m.room = coverRoom
	}
	if wide := r.Left + r.Right; !math.IsInf(float64(wide), 1) {
		m.wide = wide
	}
}

// hold keeps the card as wide as it is while its rows change. One that stands above its anchor, for want of room
// below, also stays too tall to fit below, so it doesn't change sides as its rows get fewer.
func (m *Menu) hold() {
	if m.held.W > 0 {
		return
	}
	m.held.W = m.card.Size().W
	if h := m.card.Size().H; m.room > m.below && h+2*m.margin > m.below {
		m.held.H = min(h, m.below+1)
	}
}

// coverRoom is the height a menu that covers its anchor keeps to where nothing says where the screen ends.
const coverRoom = 480

// DragsTouch implements [gunim.TouchDragger]: a finger on the bar's thumb drags it, and anywhere else scrolls the
// rows.
func (m *Menu) DragsTouch() bool { return m.scroll.DragsTouch() }

// scrolled returns e with its position moved into the scroll's space, whose top is the first row's.
func (m *Menu) scrolled(e input.Event) input.Event {
	d := geom.Pt(0, m.card.Min.Y+m.pad)
	switch e := e.(type) {
	case input.PointerEnter:
		e.Pos = e.Pos.Sub(d)
		return e
	case input.PointerMove:
		e.Pos = e.Pos.Sub(d)
		return e
	case input.PointerDown:
		e.Pos = e.Pos.Sub(d)
		return e
	case input.PointerUp:
		e.Pos = e.Pos.Sub(d)
		return e
	case input.Scroll:
		e.Pos = e.Pos.Sub(d)
		return e
	}
	return e
}

// Highlighted returns the highlighted item, or -1.
func (m *Menu) Highlighted() int { return m.hot }

// Key moves the highlight with the arrow keys, Home and End, and picks
// the highlighted item with Enter or Space. With AccessKeys, a letter
// picks the item whose key it is, or moves the highlight among several.
// It is for the node that opened the menu, which keeps the keyboard, to
// pass keys on. It reports whether it used the key.
//
// Right on an item with a submenu opens it and moves the keys there.
// Left and Escape close one submenu at a time: one open beside the menu
// that has the keys, as the pointer opens one, or else the submenu the
// keys are in, bringing them back. The menu passes the other keys on to
// the submenu that has the keys.
func (m *Menu) Key(k input.KeyPress, u *gunim.UI) bool {
	if m.subKey(k) {
		return true
	}
	if km := m.keyMenu(); km != m {
		return km.Key(k, u)
	}
	defer m.toldUnlessPicked(m.hot, m.picks, u)
	switch k.Key {
	case input.KeyDown:
		m.Highlight(m.around(1))
		m.keyedAway()
	case input.KeyUp:
		m.Highlight(m.around(-1))
		m.keyedAway()
	case input.KeyHome:
		m.Highlight(m.step(m.hot, 0, 1))
		m.keyedAway()
	case input.KeyEnd:
		m.Highlight(m.step(m.hot, m.len()-1, -1))
		m.keyedAway()
	case input.KeyRight:
		if !m.hasSub(m.hot) {
			return false
		}
		m.openSub(m.hot, true, u)
	case input.KeyEnter, input.KeyKPEnter, input.KeySpace:
		switch {
		case k.Repeat:
			// Held down, the key picks or opens once.
		case m.hasSub(m.hot):
			m.openSub(m.hot, true, u)
		case m.enabled(m.hot) && m.OnPick != nil:
			m.pick(m.hot, u)
		}
	default:
		return m.AccessKeys && m.pickByKey(k, u)
	}
	return true
}

// pickByKey picks the item whose access key k types. With several such items it moves the highlight to the next.
func (m *Menu) pickByKey(k input.KeyPress, u *gunim.UI) bool {
	r := keyRune(k)
	if r == 0 || k.Mods.Has(input.ModControl) || k.Mods.Has(input.ModAlt) {
		return false
	}
	hits := m.keyed(r)
	// The first two enabled items with the key after the highlight, going round
	var on []int
	from, _ := slices.BinarySearch(hits, m.hot+1)
	for n := range hits {
		if i := hits[(from+n)%len(hits)]; m.enabled(i) {
			if on = append(on, i); len(on) == 2 {
				break
			}
		}
	}
	if len(on) == 0 {
		return false
	}
	m.Highlight(on[0])
	m.keyedAway()
	switch {
	case len(on) > 1:
	case m.hasSub(on[0]):
		m.openSub(on[0], true, u)
	case m.OnPick != nil:
		m.pick(on[0], u)
	}
	return true
}

// keyed returns the items whose access key is r, in order, from a list of the items by their keys, made once for
// the items.
func (m *Menu) keyed(r rune) []int {
	l := m.list
	if l.keys == nil {
		l.keys = map[rune][]int{}
		for i := range l.items {
			if _, key, _ := accessKey(l.items[i].Label); key != 0 {
				l.keys[key] = append(l.keys[key], i)
			}
		}
	}
	return l.keys[r]
}

// label returns item i as it is drawn: without its access key's mark, with AccessKeys.
func (m *Menu) label(i int) string {
	if !m.AccessKeys {
		return m.list.items[i].Label
	}
	shown, _, _ := accessKey(m.list.items[i].Label)
	return shown
}

// Covers implements [gunim.Shaped]: the card takes the pointer, and the room round it for its shadow lets it through
// to what lies under it.
func (m *Menu) Covers(p geom.Point) bool { return m.card.Contains(p) }

// CoverRects implements [gunim.RegionShaped]: a menu's window takes the pointer on its card alone, so a menu bar under
// its margin keeps its hover and clicks.
func (m *Menu) CoverRects() []geom.Rect { return []geom.Rect{m.card} }

// PopupPadding implements [gunim.PopupPadder]: the room around the
// menu for its shadow.
func (m *Menu) PopupPadding() geom.Insets { return geom.Uniform(m.margin) }

// Transition implements [gunim.Transitioner].
func (m *Menu) Transition(p gunim.Presence, f gunim.Frame) bool {
	switch p {
	case gunim.Entering:
		m.in.Animate(1, Quick.Get(f.Theme))
	case gunim.Exiting:
		m.in.Animate(0, Quick.Get(f.Theme))
		m.leave()
	case gunim.Present:
	}
	return !m.in.Active()
}

// ScrollsAlong implements [gunim.WheelScroller]: true for a wheel turned up or down while the rows are taller than
// the card.
func (m *Menu) ScrollsAlong(delta geom.Point) bool { return m.scroll.ScrollsAlong(delta) }

// Handle implements [gunim.Handler].
func (m *Menu) Handle(e input.Event, u *gunim.UI) bool {
	defer m.toldUnlessPicked(m.hot, m.picks, u)
	switch e := e.(type) {
	case input.PointerEnter:
		m.rest, m.inside = e.Pos, true
	case input.PointerMove:
		m.rest, m.inside = e.Pos, true
	case input.PointerLeave:
		m.inside, m.follow = false, false
	}
	m.cutTip.Handle(e, u, m, m.tipWords())
	if m.scroll.scrollable() {
		in := m.scrolled(e)
		if m.scroll.barEvent(in, u) {
			// The bar scrolls the rows, and the highlight follows the row under the pointer.
			m.follow = true
			return true
		}
		switch e := e.(type) {
		case input.Scroll:
			m.scroll.handle(in, u)
			m.follow = true
			return true
		case input.PointerUp:
			if up, ok := in.(input.PointerUp); ok && m.scroll.onBar(up.Pos, e.Touch) {
				// The end of a press on the bar's track, which paged.
				return true
			}
		}
	}
	switch e := e.(type) {
	case input.PointerEnter:
		// The pointer arriving without moving, as when the menu opens
		// under it, leaves the highlight where the keys put it. A move
		// follows any real arrival.
		m.pointerIn(u)
	case input.PointerMove:
		m.wasPointer, m.pointer = m.pointer, e.Pos
		m.pointerIn(u)
		if i := m.rowAt(e.Pos); i >= 0 {
			m.Highlight(i)
			m.hover(i, u)
		}
	case input.PointerDown:
	case input.PointerUp:
		switch i := m.rowAt(e.Pos); {
		case m.hasSub(i):
			m.openSub(i, false, u)
		case m.enabled(i) && m.OnPick != nil:
			m.pick(i, u)
		}
	default:
		return false
	}
	u.Invalidate()
	return true
}

// followPointer moves the highlight to the row under the resting pointer, as the wheel or the bar scrolls the rows
// under it. The highlight lands on the row at once, as the rows move with it.
func (m *Menu) followPointer() {
	if !m.follow || !m.inside {
		return
	}
	i := m.rowAt(m.rest)
	if i < 0 {
		// Between two groups the highlight stays, as it does for a move.
		return
	}
	if !m.enabled(i) {
		i = -1
	}
	if i != m.hot {
		m.moveUntold(i)
	} else if i >= 0 {
		// A glide from a move before the scroll ends on the row, which the scroll carries on.
		m.hotY.Jump(m.rowTop(i))
	}
}

// moveUntold moves the highlight to i at once, from a layout, which has no UI to run OnHighlight with: the next
// event or key tells it.
func (m *Menu) moveUntold(i int) {
	if !m.untold {
		m.untold, m.toldFrom = true, m.hot
	}
	m.hot = i
	if i < 0 {
		m.hotOn.Animate(0, anim.Snappy)
		return
	}
	m.hotOn.Animate(1, anim.Snappy)
	m.hotY.Jump(m.rowTop(i))
}

// dismissed returns shut for a popup's Dismiss, with [gunim.CueClose]
// played first: the user sent the popup away without choosing in it.
func dismissed(n gunim.Node, shut func(*gunim.UI)) func(*gunim.UI) {
	return func(u *gunim.UI) {
		u.Cue(gunim.CueClose, n)
		shut(u)
	}
}

// pick picks item i, counting it.
func (m *Menu) pick(i int, u *gunim.UI) {
	m.picks++
	act(u, m, gunim.CuePress, m.OnPick, i)
}

// toldUnlessPicked runs OnHighlight when the highlight has moved from
// was, unless a line was picked since picks was counted: the owner is
// told of the pick, and whatever the pick closed is not asked about
// the highlight on the way to it. A highlight moved in a layout counts
// from where it was before that.
func (m *Menu) toldUnlessPicked(was, picks int, u *gunim.UI) {
	if m.untold {
		was, m.untold = m.toldFrom, false
	}
	if m.picks == picks {
		m.told(was, u)
	}
}

// told runs OnHighlight when the highlight has moved from was.
func (m *Menu) told(was int, u *gunim.UI) {
	if m.hot != was && m.OnHighlight != nil {
		send(u, m, m.OnHighlight(m.hot, u))
	}
}

// rowAt returns the item at p, in the menu's space, or -1.
func (m *Menu) rowAt(p geom.Point) int {
	if !m.card.Contains(p) || m.row <= 0 {
		return -1
	}
	y := p.Y - m.card.Min.Y - m.pad + m.scroll.Offset()
	if i := m.rowIn(y); i >= 0 && y < m.top(i)+m.row {
		return i
	}
	return -1
}

// rowIn returns the last item whose row starts at or above y, in the scroll's space, or -1.
func (m *Menu) rowIn(y float32) int {
	return sort.Search(m.len(), func(i int) bool { return m.top(i) > y }) - 1
}

// RowRect returns where item i is in the menu's space, from the last
// layout, as for a menu opening beside it.
func (m *Menu) RowRect(i int) geom.Rect {
	return geom.Rc(m.card.Min.X, m.rowY(i), m.card.Size().W, m.row)
}

// rowY returns the top of row i in the menu's space, where it is scrolled to now.
func (m *Menu) rowY(i int) float32 { return m.rowTop(i) - m.scroll.Offset() }

// rowTop returns the top of row i in the menu's space, as it is with the menu scrolled to its top.
func (m *Menu) rowTop(i int) float32 { return m.card.Min.Y + m.pad + m.top(i) }

// top returns the top of row i from the first row's: a row's height for each row above it, and a line's room for
// each break above it.
func (m *Menu) top(i int) float32 {
	breaks, _ := slices.BinarySearch(m.list.lines, i+1)
	return float32(i)*m.row + float32(breaks)*menuBreak
}

// content returns the height of the rows together.
func (m *Menu) content() float32 {
	if m.len() == 0 {
		return 0
	}
	return m.top(m.len()-1) + m.row
}

// menuBreak is the room a line between groups takes.
const menuBreak = 9

// menuTick is the room a tick takes before the items, when any has one. The tick stands in the middle of it, so
// with an icon 16 px across it has 4 px each side: 4 px more than the row's padding from the menu's edge, and 4 px
// before the item's icon or text.
const menuTick = 24

// menuHintGap is the room between an item's text and its hint.
const menuHintGap = 32

// hintRoom is the most room a hint may take in a row of room for its text and its hint, with the hint and the text
// as wide as hint and label. A hint that fits in half the row, as a shortcut, has all it needs, and a long label is
// cut short beside it. A longer hint is cut short to what the label leaves, but never to less than half the row for
// the label, so a hint never runs past the menu's edge or over the text.
func hintRoom(room, label, hint float32) float32 {
	if hint <= room/2 {
		return min(hint, max(room-menuHintGap, 0))
	}
	return max(room-menuHintGap-min(label, room/2), 0)
}

// hintLeast is the fewest glyphs of a hint cut short that show before its ellipsis. A hint that would show fewer
// shows not at all, and leaves its row to the text.
const hintLeast = 3

// tipWords is the tooltip of the row under the pointer: its text and its hint whole, where the last paint cut either
// short, and none where it cut neither.
func (m *Menu) tipWords() string {
	if !m.inside {
		return ""
	}
	i := m.rowAt(m.rest)
	if i < 0 {
		return ""
	}
	it := &m.list.items[i]
	if it.Disabled && it.Why != "" {
		return it.Why
	}
	if m.shown[i] == nil || !m.shown[i].cut {
		return ""
	}
	if it.Hint == "" || len(it.subItems()) > 0 || m.isCaption(i) {
		// A caption draws no hint, nor does an item with a submenu.
		return m.label(i)
	}
	return m.label(i) + " · " + it.Hint
}

// menuSubRoom is the room after an item's text for the chevron of its submenu.
const menuSubRoom = 28

// measure returns the width of the widest item's text with its hint, in face at size. It measures the items again
// only when they, the face or the size change.
func (m *Menu) measure(face, mark *text.Face, size float32, caption captionLook) float32 {
	l := m.list
	key := menuWidth{list: l, face: face, size: size, access: m.AccessKeys, labelsOnly: len(l.hinted) == 0}
	if l.marks != nil {
		key.mark = mark
	}
	if len(l.heads) > 0 {
		key.caption = caption
	}
	if key == m.widthOf {
		return m.widest
	}
	w := float32(0)
	m.widestHead = 0
	for _, i := range l.heads {
		m.widestHead = max(m.widestHead, caption.face.ShapeStyle(caption.text(m.label(i)), caption.style).Advance)
	}
	var marked markedText
	measure := func(i int) {
		line := face.Shape(m.label(i), size).Advance
		if at := l.marked(i); at != nil {
			// The marked letters are set heavier, and wider.
			marked.shape(face, mark, m.label(i), at, size)
			line = max(line, marked.advance)
		}
		if len(l.items[i].subItems()) > 0 {
			line += menuSubRoom
		} else if h := l.items[i].Hint; h != "" {
			line += menuHintGap + face.Shape(h, size*0.9).Advance
		}
		w = max(w, line)
	}
	// Only the items that can be widest are shaped: the widest by their characters' advances, and each with a hint,
	// whose width the hint adds to.
	for _, i := range widest(face, len(l.items), menuMeasured, m.label) {
		measure(i)
	}
	for _, i := range l.hinted {
		measure(i)
	}
	m.widest, m.widthOf = w, key
	return w
}

// menuMeasured is how many of the widest items, by their characters' advances, a menu or a drop-down shapes to find
// the widest.
const menuMeasured = 64

// Layout implements [gunim.Node].
func (m *Menu) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	th := f.Theme
	m.square = f.InPopup() && !f.Transparent
	m.margin = 0
	if !m.square && !m.bare {
		m.margin = wholePixels(MenuMargin.Get(th), f.Scale)
	}
	m.row, m.pad = MenuRowHeight.Get(th), MenuPadding.Get(th)
	m.gut, m.iconSpace = m.gutter(), m.iconRoom(th)
	if m.parent != nil && m.list.ticks {
		// A submenu with ticks keeps its parent's room between tick and text
		m.iconSpace = max(m.iconSpace, m.parent.iconSpace)
	}
	face := faceIn(Font, th)
	words := m.measure(face, markFace(MenuMarkFont, th), TextSize.Get(th), captionLookIn(th, face))
	// A caption runs from the row's edge, over the room for ticks and icons.
	w := max(m.MinWidth, max(m.gut+m.iconSpace+words, m.widestHead)+2*MenuRowPadding.Get(th))
	if m.button {
		w = max(w, MenuMinWidth.Get(th))
	}
	y := m.content()
	h := y + 2*m.pad
	limit := c.Max.H
	if m.room > 0 {
		room := m.room
		if m.cover {
			// The room counts the margin once, round the point covered; the window, margin and all, keeps to the screen.
			room -= 2 * m.margin
		}
		limit = min(limit, room)
	}
	if limit -= 2 * m.margin; limit > 0 && h > limit {
		// Too tall: the rows scroll, and the menu leaves room at the right for the bar.
		h = max(limit, m.row+2*m.pad)
		w += ScrollbarGrabWidth.Get(th)
	}
	w, h = max(w, m.held.W), max(h, m.held.H)
	// Too wide for its box or the screen, the menu keeps to them, and cuts its items' text short.
	wide := c.Max.W
	if m.wide > 0 {
		wide = min(wide, m.wide)
	}
	if wide -= 2 * m.margin; wide > 0 {
		w = min(w, wide)
	}
	m.card = geom.Rc(m.margin, m.margin, w, h)
	m.scroll.fit(y, geom.Sz(m.card.Max.X, h-2*m.pad), f)
	if m.fresh {
		m.newRows()
	}
	if m.hot >= 0 && !m.glide {
		m.hotY.Jump(m.rowTop(m.hot))
		// The menu opens with the highlighted row in its middle.
		m.scroll.jumpToY(m.scroll.clamp(m.top(m.hot) - (m.scroll.viewport-m.row)/2))
	}
	m.glide = true
	m.layLeads(kids, th)
	m.followPointer()
	m.placeSub()
	// A tooltip showing follows new items under the resting pointer, and closes where they are no longer cut.
	m.cutTip.Retext(m.tipWords())
	return c.Constrain(geom.Sz(w+2*m.margin, h+2*m.margin))
}

// layLeads builds the leads of the rows in view and drops those of rows gone from view. It lays out each in a square
// of MenuLeadSize, and places it in the middle of its room before its row's text.
func (m *Menu) layLeads(kids gunim.Children, th *theme.Live) {
	if !m.list.leads && len(m.leads) == 0 {
		return
	}
	from, to := m.inView()
	if !m.list.leads {
		from, to = 0, 0
	}
	m.leads = m.leads[:0]
	for i := from; i < to; i++ {
		if n := m.list.items[i].Lead; n != nil && !slices.Contains(m.leads, n) {
			m.leads = append(m.leads, n)
		}
	}
	// The children are what the tree holds, so a menu taken out and put back builds its leads again.
	size, x := MenuLeadSize.Get(th), m.card.Min.X+MenuRowPadding.Get(th)+m.gut
	m.built, m.gone = m.built[:0], m.gone[:0]
	for k := range kids.All {
		n, leaving := k.Node(), k.Presence() == gunim.Exiting
		switch {
		case !slices.Contains(m.leads, n):
			if !leaving {
				m.gone = append(m.gone, n)
			}
		case !leaving:
			m.built = append(m.built, n)
		}
		m.layLead(k, from, to, size, x)
	}
	for _, n := range m.gone {
		kids.Drop(n)
	}
	// A lead missing, or on its way out, is built: one leaving comes back.
	for _, n := range m.leads {
		if !slices.Contains(m.built, n) {
			m.layLead(kids.Build(n), from, to, size, x)
		}
	}
}

// layLead lays out the lead k in a square size wide, and places it by its row's text, from x. Its row is among the
// rows in view, which run from the row at index from up to the one before index to.
func (m *Menu) layLead(k gunim.Child, from, to int, size, x float32) {
	got := k.Layout(gunim.Loose(geom.Sz(size, size)))
	for i := from; i < to; i++ {
		if m.list.items[i].Lead == k.Node() {
			k.Place(geom.Pt(x+(size-got.W)/2, m.rowY(i)+(m.row-got.H)/2))
			return
		}
	}
}

// newRows takes new items. The highlight goes to the nearest enabled item at or above it, and the view back among
// the rows, both at once: the new rows show where they are, and never slide in from where the old were.
func (m *Menu) newRows() {
	m.fresh = false
	// What the rows showed cut short is for the old items, until the next paint.
	for _, r := range m.shown {
		r.cut = false
	}
	if m.hot >= 0 && !m.enabled(m.hot) {
		m.moveUntold(m.step(-1, min(m.hot, m.len()-1), -1))
	}
	m.newSubRows()
	if !m.glide {
		return
	}
	m.scroll.jumpToY(m.scroll.clamp(m.scroll.target))
	if m.hot >= 0 {
		m.hotY.Jump(m.rowTop(m.hot))
	}
}

// inView returns the first item whose row the card shows, and the item after the last.
func (m *Menu) inView() (from, to int) {
	at := m.scroll.Offset() - m.pad
	from = max(0, m.rowIn(at))
	to = min(m.len(), m.rowIn(at+m.card.Size().H)+1)
	return from, to
}

// rowText returns item i's shaped text, kept while its row is in view.
func (m *Menu) rowText(i int) *menuRow {
	r := m.shown[i]
	if r == nil {
		if m.shown == nil {
			m.shown = map[int]*menuRow{}
		}
		r = &menuRow{}
		m.shown[i] = r
	}
	return r
}

// Paint implements [gunim.Node].
func (m *Menu) Paint(p *paint.Painter, f gunim.Frame, _ geom.Size, kids gunim.Children) {
	th := f.Theme
	card := m.card
	radius := MenuRadius.Get(th)
	t := m.in.Value()
	// Where the menu neither unfolds nor scrolls, its springs fade only
	// colours, and what they leave in place stays on whole pixels.
	rest := !m.in.Active() && !m.scroll.offset.Active()
	unstill := func() {}
	if !m.in.Active() {
		unstill = p.Still()
	}
	// Settled in, the menu is drawn as it is, with no layer and no scale, so it stays crisp.
	moving := m.in.Active() || t < 1
	if m.square {
		radius = 0
	}
	if m.bare {
		if moving {
			defer p.Layer(paint.LayerOpts{Bounds: card, Opacity: min(1, max(0, t))})()
		}
	} else {
		// A popup's window that cannot blend shows the menu at once, filling it. Elsewhere the card fades in and
		// unfolds from the top edge, which is the edge that meets the anchor when the menu opens below it.
		defer paintCard(p, th, card, m.margin, t, moving, m.square)()
	}
	unstill()

	bar := float32(0)
	if m.scroll.scrollable() {
		// The rows fade where more of them lie past the card's edge.
		defer m.paintBar(p, f)
		defer m.scroll.layer(p, card, th)()
		bar = ScrollbarGrabWidth.Get(th)
	}
	hotY, hotOn := m.hotY.Value()-m.scroll.Offset(), min(max(m.hotOn.Value(), 0), 1)
	if hotOn > 0.01 {
		c := MenuHot.Get(th)
		c.A = uint8(float32(c.A) * hotOn)
		inset := m.pad
		unstill := func() {}
		if rest && !m.hotY.Active() {
			unstill = p.Still()
		}
		hot := geom.Rc(card.Min.X+inset, hotY, card.Size().W-2*inset, m.row)
		p.RRect(hot, max(0, radius-inset), paint.Solid(c))
		// The row mark shows the lit row at 3:1 or more, where the quiet fill alone may not.
		paintRowMark(p, hot, hotOn, th)
		unstill()
	}
	hotInk := inkOr(MenuHotInk, th)
	// onHot is how far the hot row's fill covers row i, from 0 to 1, for its ink to follow the fill as it glides
	onHot := func(i int) float32 { return hotOn * covered(m.rowY(i), m.row, hotY, m.row) }
	ink := Ink.Get(th)
	hint := MenuHint.Get(th)
	pad := MenuRowPadding.Get(th)
	face, size := faceIn(Font, th), TextSize.Get(th)
	look, danger := captionLookIn(th, face), MenuDanger.Get(th)
	// An icon is quieter than its words, and follows the hot row's ink where a theme sets one.
	icons := menuIconInk(th, ink)
	hotIcons := MenuHotInk.GetOr(th, icons)
	iconInk := func(i int, it *MenuItem) color.NRGBA {
		c := anim.Mix(anim.ColorCodec, icons, hotIcons, onHot(i))
		if it.Danger {
			c = danger
		}
		if !m.enabled(i) {
			c.A /= 3
		}
		return c
	}
	from, to := m.inView()
	at, _ := slices.BinarySearch(m.list.lines, from)
	unstill = func() {}
	if rest {
		unstill = p.Still()
	}
	for _, i := range m.list.lines[at:] {
		if i > to || i >= m.len() {
			break
		}
		y := m.rowY(i) - menuBreak/2
		p.RRect(geom.Rc(card.Min.X+pad, y, card.Size().W-2*pad, 1), 0, paint.Solid(MenuBorder.Get(th)))
	}
	unstill()
	// The leads of the rows in view, scrolled and faded with them. A lead whose row has gone shows no more.
	for k := range kids.All {
		if slices.Contains(m.leads, k.Node()) {
			k.Paint(p)
		}
	}
	// The letters typed take their own ink where the theme gives one, and on the theme's own hot fill its ink, as
	// the rest of the row does. Where it gives none, they take the row's.
	markFont, marks := markFace(MenuMarkFont, th), MenuMarkInk.Share(th)
	markInk := MenuMarkInk.GetOr(th, ink)
	hotMark, hotHint := MenuHotInk.GetOr(th, MenuMarkInk.GetOr(th, Ink.Get(th))), MenuHotInk.GetOr(th, hint)
	// The room for an item's text, less its hint's
	room := card.Size().W - 2*pad - m.gut - m.iconSpace - bar
	for i := from; i < to; i++ {
		r := m.rowText(i)
		lit := onHot(i)
		col := anim.Mix(anim.ColorCodec, ink, hotInk, lit)
		whole := col
		rowHint := anim.Mix(anim.ColorCodec, hint, hotHint, lit)
		if !m.enabled(i) {
			col.A /= 3
			rowHint.A /= 3
		}
		if m.isCaption(i) {
			words := m.label(i)
			if look.upper {
				words = r.upper(words)
			}
			caption := r.label.shapeStyle(look.face, words, look.style)
			r.cut = false
			if fits := room + m.gut + m.iconSpace; caption.Advance > fits {
				caption, r.cut = r.labelCut.fit(&r.label, fits), true
			}
			caption.Paint(p, geom.Pt(card.Min.X+pad, m.rowY(i)+(m.row-caption.Height())/2), hint)
			continue
		}
		it := &m.list.items[i]
		if it.Danger {
			col, whole = danger, danger
			if !m.enabled(i) {
				col.A /= 3
			}
		}
		if it.Checked {
			tick := MenuCheckInk.GetOr(th, whole)
			if !m.enabled(i) {
				tick.A /= 3
			}
			s := IconSize.Get(th)
			drawIcon(p, th, icon.Check, geom.Rc(card.Min.X+pad+(m.gut-s)/2, m.rowY(i)+(m.row-s)/2, s, s), tick, 1)
		}
		x := card.Min.X + pad + m.gut
		switch {
		case it.Lead != nil:
			// The lead is a child, drawn above with the others.
		case it.Icon != nil:
			s := IconSize.Get(th)
			drawIcon(p, th, it.Icon, geom.Rc(x, m.rowY(i)+(m.row-s)/2, s, s), iconInk(i, it), 1)
		case it.Swatch.A > 0:
			paintSwatch(p, th, it.Swatch, geom.Pt(x, m.rowY(i)+m.row/2))
		}
		fits := room
		if len(it.subItems()) > 0 {
			c := rowHint
			s := IconSize.Get(th)
			drawIcon(p, th, icon.ChevronRight, geom.Rc(card.Max.X-pad-bar-s+4, m.rowY(i)+(m.row-s)/2, s, s), c, 1)
			fits -= menuSubRoom
		}
		full := r.label.shape(face, m.label(i), size)
		r.cut = false
		if len(it.subItems()) == 0 && it.Hint != "" {
			h := r.hint.shape(face, it.Hint, size*0.9)
			if most := hintRoom(room, full.Advance, h.Advance); h.Advance > most {
				ell := m.hintEll.shape(face, "…", size*0.9)
				h, r.cut = r.hintCut.fit(&r.hint, most), true
				if len(h.Glyphs)-len(ell.Glyphs) < hintLeast {
					// So little of the hint would show that the text has the row.
					h.Advance = 0
				}
			}
			if h.Advance > 0 {
				h.Paint(p, geom.Pt(card.Max.X-pad-bar-h.Advance, m.rowY(i)+(m.row-h.Height())/2), rowHint)
				fits -= menuHintGap + h.Advance
			}
		}
		if at := m.list.marked(i); at != nil {
			// The letters typed, set in their own weight, and their own ink where the theme gives one.
			r.marked.shape(face, markFont, m.label(i), at, size)
			mark := anim.Mix(anim.ColorCodec, markInk, hotMark, lit)
			if it.Danger {
				mark = anim.Mix(anim.ColorCodec, danger, mark, marks)
			}
			if !m.enabled(i) {
				mark.A /= 3
			}
			r.cut = r.marked.advance > fits
			r.marked.paint(p, geom.Pt(x+m.iconSpace, m.rowY(i)+(m.row-r.marked.height())/2), fits, col, mark, color.NRGBA{})
			continue
		}
		run := full
		if run.Advance > fits {
			m.ell.shape(face, "…", size)
			run, r.cut = r.labelCut.fit(&r.label, fits), true
		}
		y := m.rowY(i) + (m.row-run.Height())/2
		run.Paint(p, geom.Pt(x+m.iconSpace, y), col)
		if m.cues && m.AccessKeys {
			// The key's line, where the key is in the part of the text shown
			_, _, key := accessKey(m.list.items[i].Label)
			if key >= 0 && (run.Advance == full.Advance || full.CaretX(key+1) <= run.Advance-m.ell.run.Advance) {
				underline(p, full, key, geom.Pt(x+m.iconSpace, y), col)
			}
		}
	}
	// The rows that have left the view let their text go
	for i := range m.shown {
		if i < from || i >= to {
			delete(m.shown, i)
		}
	}
}

// paintBar draws the scroll bar down the card's right edge.
func (m *Menu) paintBar(p *paint.Painter, f gunim.Frame) {
	defer p.Push(paint.Translate(geom.Pt(0, m.card.Min.Y+m.pad)))()
	m.scroll.paintBar(p, f)
}

// iconRoom is the room icons take before the items' text, when any item has one or a swatch.
func (m *Menu) iconRoom(th *theme.Live) float32 { return m.list.iconRoom(th) }

// iconRoom is the room icons take before the items' text, when any item has one or a swatch.
func (l *menuList) iconRoom(th *theme.Live) float32 {
	switch {
	case l.leads:
		return max(IconSize.Get(th), MenuLeadSize.Get(th)) + menuIconGap(th)
	case l.icons:
		return IconSize.Get(th) + menuIconGap(th)
	}
	return 0
}

// menuIconGap is the room between an item's icon and its words: [MenuIconGap], or [ControlGap] where that is 0.
func menuIconGap(th *theme.Live) float32 {
	if g := MenuIconGap.Get(th); g > 0 {
		return g
	}
	return ControlGap.Get(th)
}

// menuIconInk is the ink of an item's icon beside words in ink: [MenuIconInk] where a theme sets it, and else ink,
// quieter.
func menuIconInk(th *theme.Live, ink color.NRGBA) color.NRGBA {
	return quietOr(MenuIconInk, th, ink, iconQuiet)
}

// paintSwatch draws a dot of c in the room of an icon whose left edge's middle is at.
func paintSwatch(p *paint.Painter, th *theme.Live, c color.NRGBA, at geom.Point) {
	s := IconSize.Get(th)
	d := s * 0.62
	p.RRect(geom.Rc(at.X+(s-d)/2, at.Y-d/2, d, d), d/2, paint.Solid(c))
}

// gutter is the room before the items' titles: a tick's, when any item has one.
func (m *Menu) gutter() float32 {
	if m.list.ticks {
		return menuTick
	}
	return 0
}

// Dropdown shows one item of a list, and opens the list in a popup to
// pick another. The list opens below the drop-down, or above it where
// the screen runs out, with the chosen item highlighted.
//
// An item with a [MenuItem.Sub] opens its submenu beside the list, and
// an item picked there becomes the one chosen, as a song in a list of
// categories. The chosen item is then a path, as [Menu.OnPickSub] gives
// one: [Dropdown.SelectedPath] reads it and [Dropdown.OnChangeSub] hears
// it change. Its submenu opens with it highlighted.
//
// With focus, Space, Enter and the arrow keys open the list; the arrow
// keys, Home and End move through it; Enter or Space picks; Escape and
// Tab close it.
//
// With [Dropdown.TypeToFind], typing finds a choice in a long list. The
// list opens where it is closed, and shows only the choices with a word
// that starts with what was typed, those whose label starts so first. The
// first is highlighted, so Enter picks it. The drop-down shows the text
// typed, and the list marks its letters. Case does not matter, and a plain
// letter finds an accented one, as "aland" finds "Åland", while "å" finds
// only "å". Backspace takes a letter away, and Space is part of the text
// once there is some. Escape and Tab close the list as ever, and the text
// goes with it. A screen reader hears how many choices are found.
// Captions, disabled choices and the choices in submenus are left out.
type Dropdown struct {
	Control

	// selected is the chosen item's path: an item of the list, then of its submenu, and on down. It is never empty.
	selected []int
	// Label names the drop-down for a screen reader, as the label
	// beside it does on screen.
	Label string
	// MaxWidth caps the drop-down's width, cutting a longer item short with
	// an ellipsis. Zero leaves it as wide as its longest item.
	MaxWidth float32
	// TypeToFind lets the user find a choice by typing, for a long list
	// such as one of countries. It suits a list whose choices have names
	// the user knows.
	TypeToFind bool
	// OnChange runs on the UI goroutine when the user picks an item other
	// than the chosen one, with the new choice. It may act in the window
	// through u, such as filling in a form from a saved entry; a non-nil
	// result is sent to the application as the drop-down's intent.
	OnChange func(i int, u *gunim.UI) gunim.Intent
	// OnChangeSub runs in the same way when the user picks an item of a
	// submenu other than the chosen one, with its path; see
	// [Menu.OnPickSub].
	OnChangeSub func(path []int, u *gunim.UI) gunim.Intent

	turn *anim.Float

	popup *gunim.Popup
	menu  *Menu
	size  geom.Size
	shown shapedText
	ell   fitText
	// hint and hintEll are the chosen item's hint, and an ellipsis to measure it cut short; hintCut is it cut.
	hint, hintEll shapedText
	hintCut       fitText
	// list is the choices, which the drop-down's menu shares.
	list *menuList
	// find is what the user has typed to find a choice, with TypeToFind.
	find finding
	// widest is the widest item's width, measured once for what widthOf names, and icons the room for the icons.
	// paired is the widest item's text and hint together, with no gap, for the items with a hint.
	widest, paired float32
	widthOf        menuWidth
	iconSpace      float32
}

// NewDropdown returns a drop-down of items with the first chosen. An item's icon or swatch shows before it in the
// list, and before the chosen one on the drop-down itself.
func NewDropdown(items []MenuItem) *Dropdown {
	d := &Dropdown{
		Control:  newControl(),
		selected: []int{0},
		list:     newMenuList(items),
		turn:     anim.NewFloat(0),
	}
	d.Add(d.turn)
	return d
}

// Items returns the choices.
func (d *Dropdown) Items() []MenuItem { return d.list.items }

// SetItems makes items the choices. The drop-down keeps the slice: a change to it goes through SetItems again. The
// list open shows them at once.
func (d *Dropdown) SetItems(items []MenuItem) { d.list = newMenuList(items) }

// Selected returns the chosen item, or for an item of a submenu, the item of the list whose submenu holds it.
func (d *Dropdown) Selected() int { return d.selected[0] }

// SelectedPath returns the chosen item's path: the item of the list, then the item of its submenu, and on down. The
// drop-down keeps the slice; change a copy.
func (d *Dropdown) SelectedPath() []int { return d.selected }

// SetSelected chooses item i and sends no intent. The drop-down shows it at once, and the list open glides its
// highlight there; before the first layout, or with a nil u, the highlight jumps.
func (d *Dropdown) SetSelected(i int, u *gunim.UI) { d.SetSelectedPath([]int{i}, u) }

// SetSelectedPath chooses the item at path, as [Dropdown.SelectedPath] gives it, and sends no intent. It does as
// [Dropdown.SetSelected] does, and an empty path chooses the first item.
func (d *Dropdown) SetSelectedPath(path []int, u *gunim.UI) {
	if len(path) == 0 {
		path = []int{0}
	}
	if slices.Equal(path, d.selected) {
		return
	}
	d.selected = slices.Clone(path)
	if d.menu == nil || !d.IsOpen() {
		return
	}
	m := d.menu
	m.chosen = d.chosenRow()
	m.Highlight(d.find.row(d.selected[0]))
	if u == nil {
		m.hotY.Jump(m.hotY.Target())
		m.hotOn.Jump(m.hotOn.Target())
		return
	}
	u.Invalidate()
}

// IsOpen reports whether the list is open.
func (d *Dropdown) IsOpen() bool { return d.popup != nil && d.popup.Open() }

// Handle implements [gunim.Handler].
func (d *Dropdown) Handle(e input.Event, u *gunim.UI) bool {
	d.showTip(e, u, d)
	th := u.Theme()
	if d.Disabled {
		return d.handleDisabled(e, u, d.close)
	}
	switch e := e.(type) {
	case input.FocusLost:
		d.keys.Drop()
		d.ring.Animate(0, RingFade.Get(th))
		d.close(u)
	case input.WindowFocusLost:
		// The window's keys go with it, and Space held on the drop-down lets go with nothing opening.
		d.keys.Drop()
		return false
	case input.PointerEnter:
		d.hover.Animate(1, Quick.Get(th))
	case input.PointerLeave:
		d.hover.Animate(0, Settle.Get(th))
	case input.PointerDown:
		if e.Button != input.ButtonPrimary {
			return false
		}
		if d.IsOpen() {
			d.close(u)
		} else {
			d.open(u)
		}
	case input.PointerUp:
	case input.FocusRing:
		d.ring.Animate(ringTo(e), RingFade.Get(th))
	case input.KeyPress:
		return d.key(e, u)
	case input.TextInput:
		return d.typeText(e.Text, u)
	case input.KeyRelease:
		act, took := d.keys.Follow(e, true)
		if act && !d.IsOpen() {
			d.open(u)
		}
		return took
	default:
		return false
	}
	return true
}

func (d *Dropdown) key(k input.KeyPress, u *gunim.UI) bool {
	if !d.IsOpen() {
		switch k.Key {
		case input.KeySpace, input.KeyEnter, input.KeyKPEnter:
			// Enter opens the list as it goes down, and Space as it comes up; held down, either opens it once.
			if act, _ := d.keys.Follow(k, true); act {
				d.open(u)
			}
			return true
		case input.KeyDown, input.KeyUp:
			d.open(u)
			return true
		default:
			return false
		}
	}
	if d.typedKey(k, u) {
		return true
	}
	switch k.Key {
	case input.KeyEscape:
		u.Cue(gunim.CueClose, d)
		d.close(u)
		return true
	case input.KeyTab:
		d.close(u)
		return false // focus moves on
	default:
		return d.menu.Key(k, u)
	}
}

// listMenu returns the menu of the drop-down's items, with the chosen one highlighted.
func (d *Dropdown) listMenu() *Menu {
	m := NewMenu(nil)
	d.sync(m)
	m.chosen = d.selected
	m.Highlight(d.selected[0])
	return m
}

// chosen returns the chosen item, or nil where its path is past the items.
func (d *Dropdown) chosen() *MenuItem {
	items := d.list.items
	for n, i := range d.selected {
		if i < 0 || i >= len(items) {
			return nil
		}
		if n == len(d.selected)-1 {
			return &items[i]
		}
		items = items[i].subItems()
	}
	return nil
}

// sync gives the menu the drop-down's items as they are now, or those the text typed finds, with their width as the
// drop-down measured it.
func (d *Dropdown) sync(m *Menu) {
	m.MinWidth = d.size.W
	if d.find.list != nil {
		m.setList(d.find.list)
		return
	}
	m.setList(d.list)
	// The drop-down's width seeds a menu yet to measure the list. One that has measured it keeps its own, which takes
	// in what the drop-down's leaves out, as the captions.
	if m.widthOf.list != d.list && d.widthOf.list == d.list && d.widthOf.face != nil {
		m.widest, m.widestHead, m.widthOf = d.widest, 0, d.widthOf
	}
}

func (d *Dropdown) open(u *gunim.UI) {
	// The list opening ends a press by Space, so the gesture opens it once.
	d.keys.Drop()
	d.find = finding{}
	m := d.listMenu()
	m.OnPick = func(i int, u *gunim.UI) gunim.Intent {
		if i = d.find.item(i); i < 0 {
			// A screen reader pressed the line that says nothing is found.
			return nil
		}
		d.close(u)
		if !slices.Equal(d.selected, []int{i}) {
			d.selected = []int{i}
			if d.OnChange != nil {
				send(u, d, d.OnChange(i, u))
			}
		}
		return nil
	}
	m.OnPickSub = func(path []int, u *gunim.UI) gunim.Intent {
		path = append([]int{d.find.item(path[0])}, path[1:]...)
		d.close(u)
		if !slices.Equal(d.selected, path) {
			d.selected = path
			if d.OnChangeSub != nil {
				send(u, d, d.OnChangeSub(path, u))
			}
		}
		return nil
	}
	d.menu = m
	u.Cue(gunim.CueOpen, d)
	d.popup = u.OpenPopup(d, m, gunim.PopupOptions{
		Anchor:  geom.Rect{Max: d.size.Point()},
		Max:     geom.Sz(600, 480),
		Dismiss: dismissed(d, d.close),
	})
	d.turn.Animate(1, Quick.Get(u.Theme()))
}

func (d *Dropdown) close(u *gunim.UI) { d.shut(u.Theme()) }

// shut closes the list.
func (d *Dropdown) shut(th *theme.Live) {
	if d.popup != nil {
		d.menu.leave()
		d.popup.Close()
		d.popup = nil
	}
	d.find = finding{}
	d.turn.Animate(0, Quick.Get(th))
}

// Layout implements [gunim.Node]. The drop-down is as wide as its
// longest item. The list open keeps to the items as they are now, and
// closes as the drop-down is disabled.
func (d *Dropdown) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	th := f.Theme
	w := d.measure(faceIn(Font, th), TextSize.Get(th))
	pad := FieldPadding.Get(th)
	if d.paired > 0 {
		// An item's hint shows beside it, a field's padding after its text.
		w = max(w, d.paired+pad)
	}
	d.iconSpace = d.list.iconRoom(th)
	w += 2*pad + chevron + pad + d.iconSpace
	if d.MaxWidth > 0 {
		w = min(w, d.MaxWidth)
	}
	d.size = c.Constrain(geom.Sz(w, FieldHeight.Get(th)))
	d.follow(th)
	if d.Disabled && d.popup != nil {
		d.shut(th)
	}
	if d.menu != nil && d.IsOpen() {
		d.findAgain(th)
		d.sync(d.menu)
	}
	return d.size
}

// measure returns the widest item's width in face at size. It measures the items again only when they, the face or
// the size change.
func (d *Dropdown) measure(face *text.Face, size float32) float32 {
	l := d.list
	key := menuWidth{list: l, face: face, size: size, labelsOnly: true}
	if key != d.widthOf {
		w := float32(0)
		for _, i := range widest(face, len(l.items), menuMeasured, func(i int) string { return l.items[i].Label }) {
			w = max(w, face.Shape(l.items[i].Label, size).Advance)
		}
		// An item of a submenu shows on the drop-down once it is chosen.
		if leaves := subLabels(l.items, nil); len(leaves) > 0 {
			for _, i := range widest(face, len(leaves), menuMeasured, func(i int) string { return leaves[i] }) {
				w = max(w, face.Shape(leaves[i], size).Advance)
			}
		}
		paired := float32(0)
		for _, i := range l.hinted {
			if it := &l.items[i]; it.Hint != "" {
				paired = max(paired, face.Shape(it.Label, size).Advance+face.Shape(it.Hint, size).Advance)
			}
		}
		d.widest, d.paired, d.widthOf = w, paired, key
	}
	return d.widest
}

// subLabels appends to out the labels of the items in the submenus of items, and in theirs, on down.
func subLabels(items []MenuItem, out []string) []string {
	for i := range items {
		for _, it := range items[i].subItems() {
			out = append(out, it.Label)
		}
		out = subLabels(items[i].subItems(), out)
	}
	return out
}

// chevron is the width of the drop-down's arrow.
const chevron = 10

// Paint implements [gunim.Node].
func (d *Dropdown) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	defer d.faint(p, box)()
	th := f.Theme
	r := geom.Rect{Max: box.Point()}
	radius := FieldRadius.Get(th)
	d.paintRing(p, r, radius, th)
	fill := anim.Mix(anim.ColorCodec, colorOr(DropdownFill, ButtonFill, th), colorOr(DropdownHover, ButtonHover, th),
		d.hover.Value())
	// The border turns to the accent while the list is open.
	border := anim.Mix(anim.ColorCodec, FieldBorder.Get(th), Accent.Get(th), min(max(d.turn.Value(), 0), 1))
	p.RRectStroke(r, radius, paint.Solid(fill), paint.Stroke{Width: 1, Color: border})

	pad := FieldPadding.Get(th)
	if it := d.chosen(); d.find.typed != "" {
		d.paintTyped(p, th, box)
	} else if it != nil {
		x := pad
		// The room for an icon is the list's: an item of a submenu shows its icon where the list has icons.
		switch {
		case d.iconSpace == 0:
		case it.Icon != nil:
			s := IconSize.Get(th)
			drawIcon(p, th, it.Icon, geom.Rc(x, (box.H-s)/2, s, s), menuIconInk(th, Ink.Get(th)), 1)
		case it.Swatch.A > 0:
			paintSwatch(p, th, it.Swatch, geom.Pt(x, box.H/2))
		}
		x += d.iconSpace
		face, size := faceIn(Font, th), TextSize.Get(th)
		run := d.shown.shape(face, it.Label, size)
		room := box.W - x - pad - chevron - pad
		if it.Hint != "" {
			// The hint stands at the right, before the chevron, in what the text leaves of the room.
			h := d.hint.shape(face, it.Hint, size)
			if most := room - run.Advance - pad; h.Advance > most {
				ell := d.hintEll.shape(face, "…", size)
				if h = d.hintCut.fit(&d.hint, most); len(h.Glyphs)-len(ell.Glyphs) < hintLeast {
					// So little of the hint would show that the text has the room.
					h.Advance = 0
				}
			}
			if h.Advance > 0 {
				h.Paint(p, geom.Pt(x+room-h.Advance, (box.H-h.Height())/2), MenuHint.Get(th))
				room -= h.Advance + pad
			}
		}
		if run.Advance > room {
			run = d.ell.fit(&d.shown, room)
		}
		run.Paint(p, geom.Pt(x, (box.H-run.Height())/2), Ink.Get(th))
	}

	// The chevron turns over as the list opens.
	c := geom.Pt(box.W-pad-chevron/2, box.H/2)
	defer p.Push(paint.Rotate(math.Pi*d.turn.Value(), c))()
	paintChevron(p, th, c, inkOr(DropdownChevron, th))
}

// paintChevron draws icon.ChevronDown centred on c.
func paintChevron(p *paint.Painter, th *theme.Live, c geom.Point, ink color.NRGBA) {
	s := IconSize.Get(th)
	drawIcon(p, th, icon.ChevronDown, geom.Rc(c.X-s/2, c.Y-s/2, s, s), ink, 1)
}

// ContextMenu opens a menu at the pointer when its child is clicked
// with the secondary button, or at a point [ContextMenu.Open] gives, as
// for the Menu key. The menu fades and unfolds from its top as it opens,
// and its highlight glides from item to item, as a [Menu]'s does.
//
// While the menu is open, the context menu holds the keyboard: Up,
// Down, Home and End move the highlight, Enter or Space picks, and
// Escape or Tab closes the menu. It hands the keyboard back once the
// menu closes. An item with a submenu opens it on Right, Enter or Space,
// or as the pointer rests on it; Left and Escape close the submenu.
type ContextMenu struct {
	// Prepare, when set, runs as the secondary button goes down at at, in
	// the context menu's space, before the menu opens. It may set the items
	// for the place pressed, and returning false opens no menu.
	Prepare func(at geom.Point, u *gunim.UI) bool
	// OnPick runs on the UI goroutine with the item picked, once the menu
	// has closed. It may act in the window through u, such as copying to
	// the clipboard; a non-nil result is sent to the application as the
	// context menu's intent.
	OnPick func(i int, u *gunim.UI) gunim.Intent
	// OnPickSub runs in the same way with the path of an item picked in
	// a submenu: the item whose submenu holds it, then the item in that
	// submenu, and on down; see [Menu.OnPickSub].
	OnPickSub func(path []int, u *gunim.UI) gunim.Intent

	child gunim.Node
	popup *gunim.Popup
	menu  *Menu
	list  *menuList
	// back is what had focus before the menu opened.
	back gunim.Node
	// anchor is what the menu open stands by, in the context menu's space.
	anchor geom.Rect
	// size is the context menu's size, as it was laid out last.
	size geom.Size
	// by is the button the menu open was opened from, held in its open look, or nil.
	by Opener
	// stay keeps the menu open after a pick, and flips the item's tick, for a [MenuButton] with StayOpen.
	stay bool
}

// Opener is a control that holds an open look while a menu it opened shows: [Button], [IconButton] and
// [MenuButton].
type Opener interface {
	gunim.Node
	SetOpen(on bool, u *gunim.UI)
}

// NewContextMenu returns child with a context menu of items.
func NewContextMenu(child gunim.Node, items []MenuItem) *ContextMenu {
	return &ContextMenu{list: newMenuList(items), child: child}
}

// Items returns the menu's items.
func (c *ContextMenu) Items() []MenuItem { return c.list.items }

// SetItems makes items the menu's items, as Prepare may for the place pressed. The context menu keeps the slice: a
// change to it goes through SetItems again. The menu open shows them at once, and so does a submenu open, as for
// items that arrive after the menu opened.
func (c *ContextMenu) SetItems(items []MenuItem) {
	c.list = newMenuList(items)
	if c.menu != nil {
		c.menu.setList(c.list)
	}
}

// Children implements [gunim.Composite].
func (c *ContextMenu) Children() []gunim.Node { return []gunim.Node{c.child} }

// AccessFocus implements [gunim.AccessFocusHolder]: while a menu opened from a button by ToggleBy holds the keyboard,
// a screen reader hears the button has it.
func (c *ContextMenu) AccessFocus() gunim.Node {
	if c.by == nil {
		return nil
	}
	return c.by
}

// Focusable implements [gunim.Focusable]. The context menu takes focus
// only while its menu is open.
func (c *ContextMenu) Focusable() bool { return c.popup != nil && c.popup.Open() }

// Handle implements [gunim.Handler].
func (c *ContextMenu) Handle(e input.Event, u *gunim.UI) bool {
	switch e := e.(type) {
	case input.PointerDown:
		if e.Button != input.ButtonSecondary {
			return false
		}
		if c.Prepare != nil && !c.Prepare(e.Pos, u) {
			return false
		}
		c.show(geom.Rect{Min: e.Pos, Max: e.Pos}, nil, u)
	case input.KeyPress:
		if !c.Focusable() {
			return false
		}
		switch e.Key {
		case input.KeyEscape:
			if c.menu.Key(e, u) {
				// A submenu closed, and the menu stays.
				break
			}
			u.Cue(gunim.CueClose, c)
			c.close(u)
		case input.KeyTab:
			// The menu closes, giving the keyboard back, and Tab moves it on from there.
			u.Cue(gunim.CueClose, c)
			c.close(u)
			return false
		default:
			c.menu.Key(e, u)
		}
	case input.FocusRing:
		// The button the menu was opened from shows the ring for it: the keyboard is still the button's.
		if r, ok := c.by.(ringShower); ok {
			r.ringFor(e, u.Theme())
		}
	case input.FocusLost:
		if c.by == nil {
			c.close(u)
			break
		}
		// A press on the button the menu was opened from takes the focus to it, as most buttons do, and its click
		// closes the menu through ToggleBy. The focus moves after this event, so what took it is read as the press
		// is done, and the menu closes there for anything else.
		pop := c.popup
		u.After(0, func(u *gunim.UI) {
			if c.popup == pop && u.Focused() != gunim.Node(c.by) {
				c.close(u)
			}
		})
	default:
		return false
	}
	return true
}

// Open opens the menu at at, in the context menu's space, as a press of the
// secondary button there does, for a key such as the Menu key.
func (c *ContextMenu) Open(at geom.Point, u *gunim.UI) {
	if c.Prepare != nil && !c.Prepare(at, u) {
		return
	}
	c.show(geom.Rect{Min: at, Max: at}, nil, u)
}

// Toggle closes the menu where it is open, and opens it otherwise, as a
// drop-down's button does. The menu opens at at, in the context menu's
// space, below the context menu; a press on the context menu is left to
// the button, so a second press closes the menu. The button must leave
// the focus where it is as it is pressed, as [Control.KeepFocus] does:
// the menu closes as it loses the focus.
func (c *ContextMenu) Toggle(at geom.Point, u *gunim.UI) {
	if c.popup != nil && c.popup.Open() {
		c.close(u)
		return
	}
	if c.Prepare != nil && !c.Prepare(at, u) {
		return
	}
	c.show(geom.Rect{Min: geom.Pt(at.X, 0), Max: geom.Pt(max(at.X, c.size.W), at.Y)}, nil, u)
}

// ToggleFrom closes the menu where anchor opened it, and otherwise opens it below anchor, in the context menu's space,
// for one of several buttons inside the context menu. A press on anchor is left to the button, so a second press
// closes the menu.
func (c *ContextMenu) ToggleFrom(anchor geom.Rect, u *gunim.UI) {
	if c.popup != nil && c.popup.Open() && c.anchor == anchor {
		c.close(u)
		return
	}
	if c.Prepare != nil && !c.Prepare(geom.Pt(anchor.Min.X, anchor.Max.Y), u) {
		return
	}
	c.show(anchor, nil, u)
	c.fromButton(anchor)
}

// ToggleBy closes the menu where o opened it, and otherwise opens it below o, a button inside the context menu, as
// [ContextMenu.ToggleFrom] does with o's box. o holds its open look, as [Button.SetOpen] gives it, for as long as the
// menu shows. A press on o is left to it, so a second press closes the menu, whether o takes the focus as it is
// pressed or keeps it where it is. To open, it does nothing where o or the context menu was not drawn in the last
// frame.
func (c *ContextMenu) ToggleBy(o Opener, u *gunim.UI) {
	r, ok := u.Bounds(o)
	at, in := u.Bounds(c)
	if !ok || !in {
		return
	}
	if c.popup != nil && c.popup.Open() && c.by == o {
		c.close(u)
		return
	}
	anchor := geom.Rect{Min: r.Min.Sub(at.Min), Max: r.Max.Sub(at.Min)}
	if c.Prepare != nil && !c.Prepare(geom.Pt(anchor.Min.X, anchor.Max.Y), u) {
		return
	}
	c.show(anchor, o, u)
	c.fromButton(anchor)
	o.SetOpen(true, u)
}

// ringShower is a control that shows the focus ring for a menu it opened, while the menu holds the keyboard.
type ringShower interface {
	ringFor(e input.FocusRing, th *theme.Live)
}

// fromButton makes the menu open, opened from a button at anchor, at least as wide as the button and as
// [MenuMinWidth].
func (c *ContextMenu) fromButton(anchor geom.Rect) {
	c.menu.MinWidth, c.menu.button = anchor.Size().W, true
}

// show opens the menu at anchor, from the button by, or nil.
func (c *ContextMenu) show(anchor geom.Rect, by Opener, u *gunim.UI) {
	c.close(u)
	c.by = by
	m := NewMenu(nil)
	m.setList(c.list)
	m.cover = true
	m.OnPick = func(i int, u *gunim.UI) gunim.Intent {
		if c.stay {
			c.list.items[i].Checked = !c.list.items[i].Checked
			c.SetItems(c.list.items)
		} else {
			c.close(u)
		}
		if c.OnPick != nil {
			send(u, c, c.OnPick(i, u))
		}
		return nil
	}
	m.OnPickSub = func(path []int, u *gunim.UI) gunim.Intent {
		c.close(u)
		if c.OnPickSub != nil {
			send(u, c, c.OnPickSub(path, u))
		}
		return nil
	}
	c.menu, c.anchor = m, anchor
	u.Cue(gunim.CueOpen, c)
	c.popup = u.OpenPopup(c, m, gunim.PopupOptions{
		Anchor: anchor,
		// As tall as the screen lets it be: the menu slides up to show all its items, and scrolls only past that.
		Max:     geom.Sz(600, 4096),
		Dismiss: dismissed(c, c.close),
	})
	if f := u.Focused(); f != c {
		c.back = f
	}
	u.Focus(c)
}

func (c *ContextMenu) close(u *gunim.UI) {
	if c.by != nil {
		c.by.SetOpen(false, u)
		c.by = nil
	}
	if c.popup == nil {
		return
	}
	c.menu.leave()
	c.popup.Close()
	c.popup = nil
	if u.Focused() == c {
		back := c.back
		c.back = nil
		u.Focus(back)
	}
}

// Layout implements [gunim.Node].
func (c *ContextMenu) Layout(cs gunim.Constraints, _ gunim.Frame, kids gunim.Children) geom.Size {
	k := kids.At(0)
	s := k.Layout(cs)
	k.Place(geom.Point{})
	c.size = s
	return s
}

// Paint implements [gunim.Node].
func (c *ContextMenu) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	kids.At(0).Paint(p)
}

// Tooltip shows a line of text in a popup below the pointer once it
// has rested on the tooltip's child for Delay, and hides it when the
// pointer leaves. Its card is a [Tip]: where the theme sets
// [TooltipArrow], an arrow points at the pointer, up from the card, or
// down from it where the screen runs out below and the tooltip opens
// above. Text changed while it shows turns over in place: the
// words before slide up and away as the new come up under them, and the
// popup glides to their width.
type Tooltip struct {
	Text  string
	Delay time.Duration

	child gunim.Node
	tip   tipper
}

// NewTooltip returns child with a tooltip of s.
func NewTooltip(child gunim.Node, s string) *Tooltip {
	return &Tooltip{Text: s, Delay: tipDelay, child: child}
}

// pointerTall is how far the pointer's arrow reaches down from its tip, which a tooltip that opens under it clears.
const pointerTall = 18

// tipDelay is how long the pointer rests on a node before its tooltip shows.
const tipDelay = 600 * time.Millisecond

// tipLines is how many lines a wrapped tooltip shows before it ends with an ellipsis.
const tipLines = 12

// Children implements [gunim.Composite].
func (t *Tooltip) Children() []gunim.Node { return []gunim.Node{t.child} }

// Handle implements [gunim.Handler].
func (t *Tooltip) Handle(e input.Event, u *gunim.UI) bool {
	t.tip.handle(e, u, t, t.Text, t.Delay)
	return false
}

// Hide hides the tooltip, waiting or shown, until the pointer leaves
// and comes back, as a press does: for a child that opens something in
// the tooltip's place, such as a menu, from a press it takes itself.
func (t *Tooltip) Hide(u *gunim.UI) {
	t.tip.quiet = true
	t.tip.hide(u)
}

// PartTip shows a tooltip about the part of a node under the pointer, such as an event in a calendar, once the
// pointer rests on it. The node passes each pointer event to Handle with the text for the part under the pointer,
// or an empty text where there is none. Moving to another part hides the tooltip and waits again.
type PartTip struct {
	tip tipper
}

// Handle follows the pointer event e over owner, with words the tooltip of the part under it.
func (p *PartTip) Handle(e input.Event, u *gunim.UI, owner gunim.Node, words string) {
	if !Tooltips.Get(u.Theme()) {
		// A theme for a finger shows none: nothing rests on a touch screen to ask for one.
		p.tip.hide(u)
		return
	}
	p.tip.note(e, u, owner, tipDelay)
	if words != p.tip.text {
		p.tip.hide(u)
		p.tip.text = words
	}
	if words == "" {
		if _, left := e.(input.PointerLeave); left {
			p.tip.quiet = false
		}
		return
	}
	if move, moved := e.(input.PointerMove); moved && p.tip.popup == nil && p.tip.stop == nil && !p.tip.quiet {
		p.tip.owner, p.tip.delay, p.tip.at = owner, tipDelay, move.Pos
		p.tip.wait(u)
		return
	}
	p.tip.handle(e, u, owner, words, tipDelay)
}

// Hide hides the tooltip, such as while the part under the pointer is dragged. u may be nil, as from a Step.
func (p *PartTip) Hide(u *gunim.UI) { p.tip.hide(u) }

// Retext turns the words of the tooltip showing over to words, from Layout, as the part's text changes under a
// resting pointer. Words that come back while the pointer rests show after the delay.
func (p *PartTip) Retext(words string) {
	if p.tip.card != nil || p.tip.stop != nil || p.tip.resting {
		p.tip.retext(words)
	}
}

// tipper shows a tooltip for the node it serves.
type tipper struct {
	text  string
	delay time.Duration
	at    geom.Point
	stop  func()
	popup *gunim.Popup
	// owner is the node the popup opens from.
	owner gunim.Node
	// quiet keeps the tooltip down after a press or a scroll, until the pointer leaves.
	quiet bool
	// card is the popup's card while it shows, whose words turn over as the text changes.
	card *Tip
	// resting says the pointer is on the owner, in the window of u.
	resting bool
	u       *gunim.UI
}

// note follows the pointer coming over owner, resting on it and leaving it, for a tooltip that waits delay.
func (t *tipper) note(e input.Event, u *gunim.UI, owner gunim.Node, delay time.Duration) {
	switch e := e.(type) {
	case input.PointerEnter:
		t.resting, t.u, t.owner, t.delay, t.at = true, u, owner, delay, e.Pos
	case input.PointerMove:
		t.resting, t.u, t.owner, t.delay, t.at = true, u, owner, delay, e.Pos
	case input.PointerLeave:
		t.resting = false
	}
}

// retext turns the words of the tooltip showing over to words, where they differ. A tooltip showing closes for no
// words, and words that come back while the pointer rests show after the delay.
func (t *tipper) retext(words string) {
	was := t.text
	t.text = words
	switch {
	case words == "":
		if t.popup != nil {
			t.popup.Close()
			t.popup, t.card = nil, nil
		}
	case t.card != nil:
		if t.card.words != words {
			t.card.turnTo(words)
		}
	case was == "" && t.popup == nil && t.stop == nil && t.resting && !t.quiet && t.u != nil &&
		Tooltips.Get(t.u.Theme()):
		t.wait(t.u)
	}
}

// handle shows the tooltip words for owner once the pointer rests on it for delay, and hides it when the pointer
// leaves, presses or scrolls. After a press or a scroll it stays down until the pointer leaves and comes back.
func (t *tipper) handle(e input.Event, u *gunim.UI, owner gunim.Node, words string, delay time.Duration) {
	if !Tooltips.Get(u.Theme()) {
		// A theme for a finger shows none: nothing rests on a touch screen to ask for one.
		t.hide(u)
		return
	}
	t.note(e, u, owner, delay)
	t.retext(words)
	switch e := e.(type) {
	case input.PointerEnter:
		t.at, t.quiet = e.Pos, false
		t.wait(u)
	case input.PointerMove:
		t.at = e.Pos
		if t.popup == nil && !t.quiet {
			t.wait(u) // the delay starts again while the pointer moves
		}
	case input.PointerLeave:
		t.quiet = false
		t.hide(u)
	case input.PointerDown, input.Scroll:
		t.quiet = true
		t.hide(u)
	}
}

func (t *tipper) wait(u *gunim.UI) {
	if t.stop != nil {
		t.stop()
	}
	t.stop = u.After(t.delay, t.show)
}

func (t *tipper) show(u *gunim.UI) {
	t.stop = nil
	// The owner may have left the tree while the delay ran, as a button
	// on a panel closed while it was held.
	if t.popup != nil || t.text == "" || u.Presence(t.owner) == gunim.Exiting {
		return
	}
	// Below the pointer, clear of it, or above it where the screen runs
	// out.
	t.card = newPoppedTip(t.text)
	// The card keeps the gap and its arrow's length clear of the pointer's tip above, and of its arrow below.
	th := u.Theme()
	room := TooltipGap.Get(th) + TooltipArrow.Get(th)
	anchor := geom.Rect{Min: t.at.Sub(geom.Pt(0, room)), Max: t.at.Add(geom.Pt(0, pointerTall+room))}
	if TooltipArrow.Get(th) > 0 {
		// The card's arrow stands over the pointer.
		anchor.Min.X -= arrowIn(th)
	}
	t.popup = u.OpenPopup(t.owner, t.card, gunim.PopupOptions{Anchor: anchor})
}

func (t *tipper) hide(*gunim.UI) {
	if t.stop != nil {
		t.stop()
		t.stop = nil
	}
	if t.popup != nil {
		t.popup.Close()
		t.popup, t.card = nil, nil
	}
}

// Layout implements [gunim.Node]. The text set since the last layout
// turns over in the tooltip showing.
func (t *Tooltip) Layout(cs gunim.Constraints, _ gunim.Frame, kids gunim.Children) geom.Size {
	t.tip.retext(t.Text)
	k := kids.At(0)
	s := k.Layout(cs)
	k.Place(geom.Point{})
	return s
}

// Paint implements [gunim.Node].
func (t *Tooltip) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	kids.At(0).Paint(p)
}

// text returns s as a caption shows it: in capitals where the look says so. It is for measuring, once for the items;
// a row keeps its own capitals for painting.
func (c captionLook) text(s string) string {
	if c.upper {
		return text.Upper(s)
	}
	return s
}

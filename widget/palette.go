package widget

import (
	"image/color"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/match"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// Palette tokens.
var (
	PaletteWidth     = theme.Length("palette.width", 560)
	PaletteRowHeight = theme.TextRow("palette.row", 32)
	// PaletteSpacing is the room between rows. Rows touch by default, as a menu's do.
	PaletteSpacing = theme.Length("palette.spacing", 0)
	// PaletteQueryHeight is the height of the row the query is typed in, across the top of the card, with a rule
	// under it.
	PaletteQueryHeight = theme.TextRow("palette.query.height", 44)
	// PaletteMarkInk and PaletteMarkFont set the letters a query matched. The face falls back to [BoldFont].
	PaletteMarkInk  = theme.Foreground("palette.mark.ink", color.NRGBA{R: 0x9d, G: 0xbb, B: 0xff, A: 0xff})
	PaletteMarkFont = theme.Choice[*text.Face]("palette.mark.font", nil)
	// PaletteMark fills behind the letters a query matched, for a theme that wants them on a mark. It is clear by
	// default.
	PaletteMark = theme.Color("palette.mark", color.NRGBA{})
	// PaletteIconInk colours an item's icon where a theme sets it, as an icon quieter than its title. Unset, the icon
	// takes its row's ink. On the hot row it glides to [MenuHotInk] where a theme sets that, as the hint and the
	// keycaps do. A problem item's icon keeps [DialogProblem].
	PaletteIconInk = theme.Foreground("palette.icon.ink", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0xff})
	// PaletteChipFill fills the chip lit on the lit row, and PaletteChipInk colours its words. Unset, the fill is
	// [Accent], at 3:1 or more against the lit row. The chips not lit are outlined, their words in [MenuHotInk] where
	// a theme sets it, and else [PaletteHint].
	PaletteChipFill = theme.Color("palette.chip.fill", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0xff})
	PaletteChipInk  = theme.Foreground("palette.chip.ink", color.NRGBA{R: 0x16, G: 0x18, B: 0x1e, A: 0xff})
	// PaletteHint colours an item's detail, and the line under the query.
	PaletteHint = theme.Foreground("palette.hint", color.NRGBA{R: 0x8a, G: 0x93, B: 0xa6, A: 0xff})
	// The keycaps a hint such as "Ctrl O" shows as, one for each word: their words' ink and size, their height,
	// least width, the room inside each and between them, their radius, and their fill and the edge drawn inside
	// them.
	PaletteKeyInk     = theme.Foreground("palette.key.ink", color.NRGBA{R: 0x8a, G: 0x93, B: 0xa6, A: 0xff})
	PaletteKeySize    = theme.FontSize("palette.key.size", 11)
	PaletteKeyHeight  = theme.TextRow("palette.key.height", 18)
	PaletteKeyWidth   = theme.Length("palette.key.width", 20)
	PaletteKeyPadding = theme.Length("palette.key.padding", 5)
	PaletteKeyGap     = theme.Length("palette.key.gap", 4)
	PaletteKeyRadius  = theme.Length("palette.key.radius", 4)
	PaletteKeyFill    = theme.Color("palette.key.fill", color.NRGBA{})
	PaletteKeyEdge    = theme.Color("palette.key.edge", color.NRGBA{R: 0x3a, G: 0x40, B: 0x50, A: 0xff})
)

// paletteRows is how many items show before the list scrolls, where the screen has room for them.
const paletteRows = 10

// PaletteItem is one thing a [Palette] offers: its title, a hint shown
// beside it, such as its shortcut, and other words it answers to.
type PaletteItem struct {
	Title string
	// Icon shows before the title, in its colour. Titles line up after a column for icons when any item has one.
	Icon *icon.Icon
	Hint string
	Also []string
	// Detail is said faintly after the title, such as the folder a file
	// is in.
	Detail string
	// Key keeps an item's row from one [Palette.SetItems] to the next, so
	// it moves to its new place; unset, the item's index is its key.
	Key Key
	// At holds the runes of Title to mark, for items ranked by the caller.
	At []int
	// Problem draws the title in the colour of something wrong.
	Problem bool
	// Checked draws a tick at the row's end, before the hint, as a menu
	// ticks an item: for a command that switches something, such as
	// Show Sidebar, to say which way it stands.
	Checked bool
	// Chips are what the item can open, shown at the end of its row while
	// it is highlighted, and Chip the one lit at first: for an item such
	// as a machine, with a terminal or its files to open on it. Tab and
	// Shift+Tab move the light round them, and Right and Left along them
	// once the field's caret has gone as far as it goes. A pick says
	// which is lit, to OnChip.
	Chips []string
	Chip  int
}

// Palette finds one of a list of items as the user types part of its
// name, the way a command palette does. It opens in a popup with a
// field and the items, best match first, the matched letters marked.
// The list reorders as the query changes, items folding away and
// growing back, and the card grows and shrinks with it. With OnSearch set,
// the caller ranks the items, as for a search run in the background, and
// hands them over with SetItems.
//
// The field has the keyboard while the palette is open. Up and Down,
// Page Up and Page Down move the highlight, Enter picks, and Escape, a
// click outside or the window losing the keyboard closes it. Focus goes
// back where it was.
type Palette struct {
	Items       []PaletteItem
	Placeholder string
	// OnPick runs on the UI goroutine with the index of the item chosen,
	// once the palette has closed. An index past Items is Typed's item at
	// i-len(Items). A non-nil result is sent to the application as an
	// intent from the node that opened the palette, as are those of the
	// palette's other callbacks.
	OnPick func(i int, u *gunim.UI) gunim.Intent
	// Typed, when set, returns items made from what has been typed, such
	// as a value to match exactly; they show first, in the order given.
	Typed func(query string) []PaletteItem
	// OnSearch, when set, hears each query in place of the palette ranking
	// Items itself; the answer comes back through SetItems.
	OnSearch func(query string, u *gunim.UI) gunim.Intent
	// OnCtrlPick, when set, runs in place of OnPick for Ctrl+Enter.
	OnCtrlPick func(i int, u *gunim.UI) gunim.Intent
	// OnChip, when set, runs in place of OnPick and OnCtrlPick for an
	// item with chips, with the index of the chip lit.
	OnChip func(i, chip int, u *gunim.UI) gunim.Intent
	// Status is a line under the field, such as how far a search has got.
	Status string
	// OnHighlight, when set, hears the item the highlight has moved to, by
	// the keys, the pointer or the list narrowing, as OnPick would be given
	// it, and -1 when no item is highlighted: for a palette that shows what
	// an item would do before it is picked, such as a theme.
	OnHighlight func(i int, u *gunim.UI) gunim.Intent
	// OnCancel, when set, runs as the palette closes with nothing picked:
	// Escape, a click outside, or Close. It undoes what OnHighlight showed.
	OnCancel func(u *gunim.UI) gunim.Intent
	// Key, when set, hears a key the palette and its field do not use,
	// such as a shortcut of the application's, and reports whether it
	// took it. A popup's keys reach only the popup, so this is how the
	// shortcut that opened the palette can close it again.
	Key func(k input.KeyPress, u *gunim.UI) bool
	// Esc, when set, shows at the end of the query row as a keycap, such as "Esc": the key that closes the palette.
	Esc string

	popup *gunim.Popup
	card  *paletteCard
	back  gunim.Node
	// opener is the node the palette was opened from, which its intents come from.
	opener gunim.Node
	// typedItems holds Typed's items for the query last typed.
	typedItems []PaletteItem
	// told is the item OnHighlight was last told of, and picking says a pick
	// is closing the palette, which is no cancel.
	told    int
	picking bool
}

// NewPalette returns a closed palette of items.
func NewPalette(items ...PaletteItem) *Palette { return &Palette{Items: items} }

// Open opens the palette in a popup attached to anchor, a rectangle in
// opener's space: centred on it, just below its top edge.
func (p *Palette) Open(opener gunim.Node, anchor geom.Rect, u *gunim.UI) {
	if p.IsOpen() {
		return
	}
	p.back, p.opener = u.Focused(), opener
	p.told = -2
	p.card = newPaletteCard(p)
	w := PaletteWidth.Get(u.Theme())
	x := anchor.Center().X - w/2
	p.card.centre, p.card.at = anchor.Center().X, geom.Pt(x, anchor.Min.Y)
	p.popup = u.OpenPopup(opener, p.card, gunim.PopupOptions{
		Anchor:  geom.Rect{Min: geom.Pt(x, anchor.Min.Y), Max: geom.Pt(x+w, anchor.Min.Y)},
		Max:     geom.Sz(w+200, 800),
		Dismiss: p.Close,
	})
	p.card.filter("", u)
	u.Focus(p.card.field)
	u.Cue(gunim.CueOpen, opener)
}

// Close closes the palette, and gives the keyboard back.
func (p *Palette) Close(u *gunim.UI) {
	if p.popup == nil {
		return
	}
	p.popup.Close()
	p.popup = nil
	if p.back != nil {
		u.Focus(p.back)
	}
	if !p.picking {
		act0(u, p.opener, gunim.CueClose, p.OnCancel)
	}
}

// IsOpen reports whether the palette is open.
func (p *Palette) IsOpen() bool { return p.popup != nil && p.popup.Open() }

// SetItems makes items the palette's items, in the order given, for a
// palette whose OnSearch ranks them. Rows move to their new places.
func (p *Palette) SetItems(items []PaletteItem, u *gunim.UI) {
	was := Key("")
	if p.IsOpen() && p.card.hot > 0 {
		if i := p.card.hotIndex(); i >= 0 {
			was = p.keyOf(i)
		}
	}
	p.Items = items
	if p.IsOpen() {
		p.card.show(was, u)
	}
}

// SetStatus sets the line under the field.
func (p *Palette) SetStatus(s string, u *gunim.UI) {
	p.Status = s
	u.Invalidate()
}

// Query returns what is typed in the palette's field.
func (p *Palette) Query() string {
	if p.card == nil {
		return ""
	}
	return p.card.field.Text()
}

// SetQuery puts q in the palette's field, as if it were typed.
func (p *Palette) SetQuery(q string, u *gunim.UI) {
	if !p.IsOpen() {
		return
	}
	p.card.field.SetText(q, u)
	p.card.field.Select(len(q), len(q))
	p.card.filter(q, u)
}

func (p *Palette) choose(i, chip int, ctrl bool, u *gunim.UI) {
	p.picking = true
	p.Close(u)
	p.picking = false
	if p.OnChip != nil && len(p.item(i).Chips) > 0 {
		u.Cue(gunim.CuePress, p.opener)
		send(u, p.opener, p.OnChip(i, chip, u))
		return
	}
	pick := p.OnPick
	if ctrl && p.OnCtrlPick != nil {
		pick = p.OnCtrlPick
	}
	act(u, p.opener, gunim.CuePress, pick, i)
}

// paletteCard is the palette's popup: the field over the list.
type paletteCard struct {
	anim.Group
	p     *Palette
	field *TextField
	// list builds only the rows in view: a palette holds hundreds of
	// commands, and each letter typed ranks them all again.
	list  *VirtualList
	found []match.Found
	// place is each item's place in found, by its key.
	place map[Key]int
	hot   int
	// ranked is the Items the matcher's items, keys and icons were taken from: items as the matcher takes them, keys
	// their keys, numbered which keys are made from the index, and icons0 whether any has an icon. pool is the
	// indices found by last, the query typed last, in order: a query that extends it finds only items among them.
	ranked   []PaletteItem
	items    []match.Item
	keys     []Key
	numbered []bool
	icons0   bool
	pool     []int
	last     string
	in       *anim.Float
	// height is the list's height, gliding as the list changes.
	height *anim.Float

	margin, pad, rowH, spacing float32
	// queryH is the height of the query row, and escW the room its Esc keycap takes at its end.
	queryH, escW float32
	esc          keycaps
	card         geom.Rect
	status       shapedText
	statusCut    fitText
	// square says the card fills a popup's window that cannot blend, and tallest that the window is kept at the
	// palette's tallest, as a popup's that blends is.
	square, tallest bool
	// icons says an item has an icon, found as the items change rather than for each row every frame.
	icons bool
	// room and wide are how tall and how wide the screen lets the palette's window be, from FitPopup, or 0 where
	// nothing says, and edge the screen's left edge in the opener's space. shown is how many rows the list shows
	// before it scrolls.
	room, wide, edge float32
	shown            int
	// centre is the middle of the anchor the palette opened on, and at the top left of the card's anchor now, in the
	// opener's space: the card keeps centred on centre, on the screen.
	centre float32
	at     geom.Point
	// chip is the chip lit on the item highlighted, chipKey that item's key and chipSet whether one was lit there.
	// chipAt and chipW carry the light, and chipOff how far the chips are scrolled to show it; chipJump has them go
	// there at once, for an item lit anew.
	chip     int
	chipKey  Key
	chipSet  bool
	chipAt   *anim.Float
	chipW    *anim.Float
	chipOff  *anim.Float
	chipJump bool
}

func newPaletteCard(p *Palette) *paletteCard {
	c := &paletteCard{p: p, field: NewTextField(), in: anim.NewFloat(0), height: anim.NewFloat(0), shown: paletteRows,
		chipAt: anim.NewFloat(0), chipW: anim.NewFloat(0), chipOff: anim.NewFloat(0)}
	c.list = NewVirtualList(func(k Key) gunim.Node { return newPaletteRow(c, k) })
	c.list.Spacing = PaletteSpacing
	c.field.Placeholder = p.Placeholder
	// The query row: a field with no edge of its own, after a search icon, and a rule under it.
	c.field.Bare, c.field.Icon = true, icon.Search
	c.field.OnChange = func(q string, u *gunim.UI) gunim.Intent {
		c.filter(q, u)
		return nil
	}
	c.field.Keys = c.chipKeys
	c.Add(c.in, c.height, c.chipAt, c.chipW, c.chipOff)
	return c
}

// chips are the chips of the item highlighted, and the one lit among them, lit afresh for an item lit anew.
func (c *paletteCard) chips() (chips []string, lit int) {
	i := c.hotIndex()
	if i < 0 {
		return nil, 0
	}
	it := c.p.item(i)
	if len(it.Chips) == 0 {
		return nil, 0
	}
	if k := c.p.keyOf(i); !c.chipSet || c.chipKey != k {
		c.chipKey, c.chipSet, c.chipJump = k, true, true
		c.chip = it.Chip
	}
	c.chip = min(max(c.chip, 0), len(it.Chips)-1)
	return it.Chips, c.chip
}

// chipKeys takes the keys that move along the chips of the item highlighted from the field: Tab and Shift+Tab
// round them, and Right with the caret at the end and Left with it at the start along them, as far as the last or
// the first.
func (c *paletteCard) chipKeys(e input.KeyPress, u *gunim.UI) bool {
	chips, _ := c.chips()
	if len(chips) == 0 {
		return false
	}
	switch {
	case e.Key == input.KeyTab && e.Mods&^input.ModShift == 0:
		step := 1
		if e.Mods.Has(input.ModShift) {
			step = len(chips) - 1
		}
		c.chip = (c.chip + step) % len(chips)
	case e.Mods == 0 && (e.Key == input.KeyRight || e.Key == input.KeyLeft):
		start, end := c.field.Selection()
		at, to := 0, c.chip-1
		if e.Key == input.KeyRight {
			at, to = utf8.RuneCountInString(c.field.Text()), c.chip+1
		}
		if start != end || end != at || to < 0 || to >= len(chips) {
			return false
		}
		c.chip = to
	default:
		return false
	}
	u.Invalidate()
	return true
}

// Children implements [gunim.Composite].
func (c *paletteCard) Children() []gunim.Node { return []gunim.Node{c.field, c.list} }

// PopupPadding implements [gunim.PopupPadder].
func (c *paletteCard) PopupPadding() geom.Insets { return geom.Uniform(c.margin) }

// FitPopup implements [gunim.PopupFitter]: the palette keeps to the taller of the room below its anchor and above
// it, and to the screen's width.
func (c *paletteCard) FitPopup(r driver.Room) {
	c.room, c.wide = 0, 0
	if room := max(r.Below, r.Above); !math.IsInf(float64(room), 1) {
		c.room = room
	}
	if wide := r.Left + r.Right; !math.IsInf(float64(wide), 1) {
		// The room was measured from the window's edge, the card's less its padding as it was then.
		c.wide, c.edge = wide, c.at.X-c.margin-r.Left
	}
}

// Transition implements [gunim.Transitioner].
func (c *paletteCard) Transition(p gunim.Presence, f gunim.Frame) bool {
	switch p {
	case gunim.Entering:
		c.in.Animate(1, Bounce.Get(f.Theme))
	case gunim.Exiting:
		c.in.Animate(0, Quick.Get(f.Theme))
	case gunim.Present:
	}
	return !c.in.Active()
}

// filter shows the items the query finds, keeping the highlight on the
// best.
func (c *paletteCard) filter(q string, u *gunim.UI) {
	if c.p.OnSearch != nil {
		send(u, c.p.opener, c.p.OnSearch(q, u))
		return
	}
	c.found = c.rank(q)
	c.p.typedItems = nil
	if c.p.Typed != nil {
		c.p.typedItems = c.p.Typed(q)
	}
	if n := len(c.p.typedItems); n > 0 {
		first := make([]match.Found, n, n+len(c.found))
		for k := range first {
			first[k] = match.Found{Index: len(c.p.Items) + k}
		}
		c.found = append(first, c.found...)
	}
	c.list.ScrollTo(0, Quick.Get(u.Theme()))
	c.refill(u)
}

// show shows the items as given, for a palette whose OnSearch ranks them.
// The highlight stays on the item under key was while the items hold it.
func (c *paletteCard) show(was Key, u *gunim.UI) {
	c.take()
	c.found = make([]match.Found, len(c.p.Items))
	for i, it := range c.p.Items {
		c.found[i] = match.Found{Index: i, At: it.At}
	}
	c.refill(u)
	if k, ok := c.place[was]; ok && was != "" {
		c.hot = k
		c.light(u)
		return
	}
	c.list.ScrollTo(0, Quick.Get(u.Theme()))
}

// rank ranks the items for q. A query that extends the one before it ranks only what that one found: each letter
// added can only lose items.
func (c *paletteCard) rank(q string) []match.Found {
	c.take()
	var found []match.Found
	if c.last != "" && strings.HasPrefix(q, c.last) {
		some := make([]match.Item, len(c.pool))
		for k, i := range c.pool {
			some[k] = c.items[i]
		}
		found = match.Rank(some, q)
		for k := range found {
			found[k].Index = c.pool[found[k].Index]
		}
	} else {
		found = match.Rank(c.items, q)
	}
	// The pool keeps the order of Items, so ties rank as they would among all of them.
	in := make([]bool, len(c.items))
	for _, f := range found {
		in[f.Index] = true
	}
	c.pool = c.pool[:0]
	for i, ok := range in {
		if ok {
			c.pool = append(c.pool, i)
		}
	}
	c.last = q
	return found
}

// take reads Items again, as they may have changed in place: as the matcher takes them, their keys, and whether any
// has an icon. An item whose words have changed ranks the next query among all of them.
func (c *paletteCard) take() {
	same := c.items != nil && sameSlice(c.ranked, c.p.Items)
	if !same {
		c.items = make([]match.Item, len(c.p.Items))
		c.keys = make([]Key, len(c.p.Items))
		c.numbered = make([]bool, len(c.p.Items))
	}
	c.ranked = c.p.Items
	c.icons0 = false
	for i, it := range c.p.Items {
		if m := &c.items[i]; m.Title != it.Title || !sameSlice(m.Also, it.Also) {
			*m = match.Item{Title: it.Title, Also: it.Also}
			same = false
		}
		switch {
		case it.Key != "":
			c.keys[i], c.numbered[i] = it.Key, false
		case !c.numbered[i]:
			// Made once: a key for each item each letter typed is a lot of garbage.
			c.keys[i], c.numbered[i] = Key(strconv.Itoa(i)), true
		}
		c.icons0 = c.icons0 || it.Icon != nil
	}
	if !same {
		c.last, c.pool = "", nil
	}
}

// refill puts the items found in the list, the highlight on the first.
func (c *paletteCard) refill(u *gunim.UI) {
	c.hot = 0
	c.icons = c.icons0 || hasIcons(c.p.typedItems)
	c.place = make(map[Key]int, len(c.found))
	keys := make([]Key, len(c.found))
	for k, f := range c.found {
		if f.Index < len(c.keys) {
			keys[k] = c.keys[f.Index]
		} else {
			keys[k] = c.p.keyOf(f.Index)
		}
		c.place[keys[k]] = k
	}
	c.list.SetKeys(keys, u)
	// The callers scroll to the top, so the first row shows.
	c.tell(u)
	rows := float32(min(len(c.found), paletteRows))
	c.height.Animate(rows*(c.rowOr(u)+PaletteSpacing.Get(u.Theme())), Settle.Get(u.Theme()))
}

// keyOf is item i's key in the list.
func (p *Palette) keyOf(i int) Key {
	if it := p.item(i); it.Key != "" {
		return it.Key
	}
	return Key(strconv.Itoa(i))
}

// hotIndex is the item highlighted, or -1.
func (c *paletteCard) hotIndex() int {
	if c.hot < 0 || c.hot >= len(c.found) {
		return -1
	}
	return c.found[c.hot].Index
}

func (c *paletteCard) rowOr(u *gunim.UI) float32 {
	if c.rowH > 0 {
		return c.rowH
	}
	return PaletteRowHeight.Get(u.Theme())
}

// light scrolls the highlighted row into view; each row lights itself
// as it is laid out.
func (c *paletteCard) light(u *gunim.UI) {
	if c.hot >= 0 && c.hot < len(c.found) {
		step := c.rowOr(u) + PaletteSpacing.Get(u.Theme())
		y := float32(c.hot) * step
		c.list.revealContent(geom.Rc(0, y, 1, step), u)
	}
	c.tell(u)
}

// tell tells OnHighlight where the highlight is, when it has moved.
func (c *paletteCard) tell(u *gunim.UI) {
	if i := c.hotIndex(); c.p.OnHighlight != nil && i != c.p.told {
		c.p.told = i
		send(u, c.p.opener, c.p.OnHighlight(i, u))
	}
	u.Invalidate()
}

func (c *paletteCard) move(by int, u *gunim.UI) {
	if len(c.found) == 0 {
		return
	}
	c.hot = min(max(c.hot+by, 0), len(c.found)-1)
	c.light(u)
}

func (c *paletteCard) pick(ctrl bool, u *gunim.UI) {
	if c.hot >= 0 && c.hot < len(c.found) {
		_, chip := c.chips()
		c.p.choose(c.found[c.hot].Index, chip, ctrl, u)
	}
}

// Handle implements [gunim.Handler]: the keys the field passes on.
func (c *paletteCard) Handle(e input.Event, u *gunim.UI) bool {
	k, ok := e.(input.KeyPress)
	if !ok {
		return false
	}
	switch k.Key {
	case input.KeyUp:
		c.move(-1, u)
	case input.KeyDown:
		c.move(1, u)
	case input.KeyPageUp:
		c.move(-c.shown, u)
	case input.KeyPageDown:
		c.move(c.shown, u)
	case input.KeyEnter, input.KeyKPEnter:
		// Held down, Enter picks once.
		if !k.Repeat {
			c.pick(k.Mods.Has(input.ModControl), u)
		}
	case input.KeyEscape:
		c.p.Close(u)
	default:
		return c.p.Key != nil && c.p.Key(k, u)
	}
	u.Invalidate()
	return true
}

// Layout implements [gunim.Node]: the query row across the top of the card, the status line under it, and the list.
func (c *paletteCard) Layout(cs gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	th := f.Theme
	c.square = f.InPopup() && !f.Transparent
	c.tallest = f.InPopup() && f.Transparent
	c.margin = 0
	if !c.square {
		c.margin = wholePixels(MenuMargin.Get(th), f.Scale)
	}
	c.pad, c.rowH, c.spacing = MenuPadding.Get(th)*2, PaletteRowHeight.Get(th), PaletteSpacing.Get(th)
	// Too wide for its box or the screen, the palette keeps to them, and cuts its items' text short.
	wide := cs.Max.W
	if c.wide > 0 {
		wide = min(wide, c.wide)
	}
	w := max(min(PaletteWidth.Get(th), wide-2*c.margin), 2*c.pad+1)
	c.centreOn(w)
	inner := w - 2*c.pad
	c.escW = 0
	if c.p.Esc != "" {
		c.escW = keycapsWidth(th, c.esc.shape(keycapFace(th), c.p.Esc, PaletteKeySize.Get(th))) + FieldPadding.Get(th)
	}
	field, list := kids.Of(c.field), kids.Of(c.list)
	c.queryH = field.Layout(gunim.Tight(geom.Sz(max(inner-c.escW, 1), PaletteQueryHeight.Get(th)))).H
	field.Place(geom.Pt(c.margin+c.pad, c.margin))
	top := c.queryH
	if c.p.Status != "" {
		// The status line sits under the query row.
		top += paletteStatus(th)
	}
	// Too tall for its box or the screen, the list shows fewer rows and scrolls the rest. It counts on room for the
	// status line, so the rows shown stay the same as the line comes and goes.
	tall := cs.Max.H
	if c.room > 0 {
		tall = min(tall, c.room)
	}
	step := c.rowH + c.spacing
	c.shown = int(min(paletteRows, max(1, (tall-2*c.margin-2*c.pad-c.queryH-paletteStatus(th))/step)))
	lh := min(max(0, c.height.Value()), float32(c.shown)*step)
	list.Layout(gunim.Tight(geom.Sz(inner, lh)))
	// The room round the list grows with it, so a palette that finds nothing is its query row alone.
	gap := min(c.pad, lh)
	list.Place(geom.Pt(c.margin+c.pad, c.margin+top+gap))
	h := top + gap + lh + gap
	c.card = geom.Rc(c.margin, c.margin, w, h)
	// Where the window can show what is behind it, it is kept at the
	// palette's tallest and the card grows and shrinks inside it: a
	// window resized every frame of the card's motion is slow, and on
	// Windows very slow. Below the card, the pointer passes through.
	if c.tallest {
		h = max(h, c.queryH+paletteStatus(th)+2*c.pad+float32(c.shown)*step)
	}
	return cs.Constrain(geom.Sz(w+2*c.margin, h+2*c.margin))
}

// centreOn moves the popup so a card w wide is centred where the palette opened, and on the screen.
func (c *paletteCard) centreOn(w float32) {
	x := c.centre - w/2
	if c.wide > 0 {
		x = max(min(x, c.edge+c.wide-c.margin-w), c.edge+c.margin)
	}
	if x != c.at.X && c.p.popup != nil {
		c.at.X = x
		c.p.popup.Move(geom.Rect{Min: c.at, Max: geom.Pt(x+w, c.at.Y)})
	}
}

// Covers implements [gunim.Shaped]: the card is the palette's, and the
// rest of a window kept at its tallest is not.
func (c *paletteCard) Covers(p geom.Point) bool {
	return c.square || c.card.Contains(p)
}

// CoverRects implements [gunim.RegionShaped].
func (c *paletteCard) CoverRects() []geom.Rect { return coverCard(!c.square, c.card) }

// Paint implements [gunim.Node]: a card like a menu's, fading in and unfolding from its top edge, with a rule under
// the query row.
func (c *paletteCard) Paint(p *paint.Painter, f gunim.Frame, _ geom.Size, kids gunim.Children) {
	th := f.Theme
	t := c.in.Value()
	defer paintCard(p, th, c.card, c.margin, t, !c.square && (c.in.Active() || t < 1), c.square)()
	if c.card.Size().H > c.queryH+1 {
		p.RRect(geom.Rc(c.card.Min.X, c.card.Min.Y+c.queryH, c.card.Size().W, 1), 0, paint.Solid(MenuBorder.Get(th)))
	}
	for k := range kids.All {
		k.Paint(p)
	}
	if c.p.Esc != "" {
		keys := c.esc.shape(keycapFace(th), c.p.Esc, PaletteKeySize.Get(th))
		paintKeycaps(p, th, keys, c.card.Max.X-c.pad-FieldPadding.Get(th), c.card.Min.Y+c.queryH/2, PaletteKeyInk.Get(th))
	}
	if c.p.Status != "" {
		face := faceIn(Font, th)
		run := c.status.shape(face, c.p.Status, TextSize.Get(th)*0.85)
		room := c.card.Size().W - 2*c.pad - MenuRowPadding.Get(th)
		if run.Advance > room {
			run = c.statusCut.fit(&c.status, room)
		}
		y := c.card.Min.Y + c.queryH + (paletteStatus(th)-run.Height())/2
		run.Paint(p, geom.Pt(c.card.Min.X+c.pad+MenuRowPadding.Get(th), y), PaletteHint.Get(th))
	}
}

// paletteStatus is the height of the line under a palette's field.
func paletteStatus(th *theme.Live) float32 { return TextSize.Get(th) * 1.6 }

// paletteRow is one item in a palette's list.
type paletteRow struct {
	anim.Group
	c   *paletteCard
	key Key
	// index is the item's index, place its place in the list, and item and at the item and its marks as last laid
	// out, which the row keeps drawing as it leaves.
	index  int
	place  int
	item   PaletteItem
	at     []int
	hot    *anim.Float
	on     bool
	title  markedText
	detail shapedText
	// detailCut is the detail cut to fit.
	detailCut fitText
	hint      keycaps
	// chipText are the chips shaped, and chipHits where they were drawn, for a click, while the row is lit.
	chipText []shapedText
	chipHits []geom.Rect
	// size is the row's size at its last layout, for telling a release
	// on it from one off it.
	size  geom.Size
	click Clicker
}

func newPaletteRow(c *paletteCard, key Key) *paletteRow {
	r := &paletteRow{c: c, key: key, index: -1, hot: anim.NewFloat(0)}
	r.Add(r.hot)
	r.refresh()
	return r
}

// refresh takes the row's item afresh, while the palette still holds it, and reports whether it does.
func (r *paletteRow) refresh() bool {
	k, ok := r.c.place[r.key]
	if ok {
		f := r.c.found[k]
		r.place, r.index, r.item, r.at = k, f.Index, r.c.p.item(f.Index), f.At
	}
	return ok
}

// Layout implements [gunim.Node]. The row lights as it is laid out, when
// it has become the one highlighted, or dims when it has stopped being.
func (r *paletteRow) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	r.refresh()
	if on := r.index >= 0 && r.c.hotIndex() == r.index; on != r.on {
		r.on = on
		to := float32(0)
		if on {
			to = 1
		}
		r.hot.Animate(to, Quick.Get(f.Theme))
	}
	r.size = c.Constrain(geom.Sz(c.Max.W, PaletteRowHeight.Get(f.Theme)))
	return r.size
}

// Paint implements [gunim.Node]: the icon, the title with the letters the query matched set in their own ink and
// weight, the detail, and at the end the tick and the hint as keycaps.
func (r *paletteRow) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	th := f.Theme
	if t := min(max(r.hot.Value(), 0), 1); t > 0.01 {
		hot := MenuHot.Get(th)
		hot.A = uint8(float32(hot.A) * t)
		p.RRect(geom.Rect{Max: box.Point()}, MenuRadius.Get(th)/2, paint.Solid(hot))
		// The row mark shows the lit row at 3:1 or more, where the quiet fill alone may not.
		paintRowMark(p, geom.Rect{Max: box.Point()}, t, th)
	}
	pad := MenuRowPadding.Get(th)
	size := TextSize.Get(th)
	item := r.item
	face := faceIn(Font, th)
	r.title.shape(face, markFace(PaletteMarkFont, th), item.Title, r.at, size)
	top := (box.H - r.title.height()) / 2
	lead := pad
	if r.c.icons {
		lead += IconSize.Get(th) + IconGap.Get(th)
	}
	// The hint and the tick keep their places at the end, and a title too long for the rest is cut short.
	end := box.W - pad
	var keys []text.Run
	if item.Hint != "" {
		keys = r.hint.shape(keycapFace(th), item.Hint, PaletteKeySize.Get(th))
		end -= keycapsWidth(th, keys) + pad
	}
	if item.Checked {
		end -= IconSize.Get(th) + pad
	}
	r.chipHits = r.chipHits[:0]
	if r.index >= 0 && r.index == r.c.hotIndex() {
		if chips, lit := r.c.chips(); len(chips) > 0 {
			// The chips take the end of the row, as far as the title leaves room, and scroll where they need more.
			end = r.paintChips(p, th, chips, lit, min(lead+r.title.advance, end/2)+pad, end, box.H)
		}
	}
	lit := min(max(r.hot.Value(), 0), 1)
	ink := anim.Mix(anim.ColorCodec, Ink.Get(th), inkOr(MenuHotInk, th), lit)
	quiet, keyInk, markInk := PaletteHint.Get(th), PaletteKeyInk.Get(th), PaletteMarkInk.Get(th)
	// Unset, the icon's ink is the row's: Ink, gliding to MenuHotInk on the hot row.
	iconInk := PaletteIconInk.GetOr(th, Ink.Get(th))
	if lit > 0 {
		// On a hot fill of the theme's own, as a contrast theme's highlight, all the row's text takes its ink.
		quiet = anim.Mix(anim.ColorCodec, quiet, MenuHotInk.GetOr(th, quiet), lit)
		keyInk = anim.Mix(anim.ColorCodec, keyInk, MenuHotInk.GetOr(th, keyInk), lit)
		markInk = anim.Mix(anim.ColorCodec, markInk, MenuHotInk.GetOr(th, markInk), lit)
		iconInk = anim.Mix(anim.ColorCodec, iconInk, MenuHotInk.GetOr(th, iconInk), lit)
	}
	if item.Problem {
		ink = DialogProblem.Get(th)
		markInk, iconInk = ink, ink
	}
	if item.Icon != nil {
		s := IconSize.Get(th)
		drawIcon(p, th, item.Icon, geom.Rc(pad, (box.H-s)/2, s, s), iconInk, 1)
	}
	drawn := r.title.paint(p, geom.Pt(lead, top), end-lead, ink, markInk, PaletteMark.Get(th))
	if len(keys) > 0 {
		paintKeycaps(p, th, keys, box.W-pad, box.H/2, keyInk)
	}
	if item.Checked {
		s := IconSize.Get(th)
		drawIcon(p, th, icon.Check, geom.Rc(end+pad, (box.H-s)/2, s, s), ink, 1)
	}
	if x := lead + drawn + size*0.8; item.Detail != "" && end-x > size {
		detail := r.detail.shape(face, item.Detail, size*0.85)
		if detail.Advance > end-x {
			detail = r.detailCut.fit(&r.detail, end-x)
		}
		detail.Paint(p, geom.Pt(x, (box.H-detail.Height())/2), quiet)
	}
}

// Chips: the room inside each, and between them.
const (
	paletteChipPad = 8
	paletteChipGap = 4
)

// paintChips draws the chips of the row lit between from and to, against to, or where they are too many to fit,
// from its start and scrolled to show the one lit. The light slides from chip to chip. It returns where the room left
// for the title and its detail ends.
func (r *paletteRow) paintChips(p *paint.Painter, th *theme.Live, chips []string, lit int, from, to, rowH float32) float32 {
	c := r.c
	room := to - from
	if room <= 0 {
		return to
	}
	face := faceIn(Font, th)
	size := TextSize.Get(th) * 0.85
	if len(r.chipText) < len(chips) {
		r.chipText = append(r.chipText, make([]shapedText, len(chips)-len(r.chipText))...)
	}
	runs := make([]text.Run, len(chips))
	xs := make([]float32, len(chips))
	ws := make([]float32, len(chips))
	var all float32
	for i, s := range chips {
		runs[i] = r.chipText[i].shape(face, s, size)
		if i > 0 {
			all += paletteChipGap
		}
		xs[i], ws[i] = all, runs[i].Advance+2*paletteChipPad
		all += ws[i]
	}
	start := from
	if all < room {
		start, room = to-all, all
	}
	// Scrolled as little as shows the chip lit whole.
	off := c.chipOff.Target()
	off = min(off, xs[lit])
	off = max(off, xs[lit]+ws[lit]-room)
	off = min(max(off, 0), max(all-room, 0))
	if c.chipJump {
		c.chipJump = false
		c.chipOff.Jump(off)
		c.chipAt.Jump(xs[lit])
		c.chipW.Jump(ws[lit])
	} else {
		spring := Quick.Get(th)
		c.chipOff.Animate(off, spring)
		c.chipAt.Animate(xs[lit], spring)
		c.chipW.Animate(ws[lit], spring)
	}
	h := min(22, rowH-6)
	top := (rowH - h) / 2
	o := start - c.chipOff.Value()
	area := geom.Rc(start, 0, room, rowH)
	defer p.Layer(paint.LayerOpts{Bounds: area, Opacity: 1, Clip: true})()
	p.RRect(geom.Rc(o+c.chipAt.Value(), top, c.chipW.Value(), h), h/2, paint.Solid(colorOr(PaletteChipFill, Accent, th)))
	faint, onLit := MenuHotInk.GetOr(th, PaletteHint.Get(th)), PaletteChipInk.Get(th)
	edge := faint
	edge.A = uint8(float32(edge.A) * 0.35)
	at, upto := c.chipAt.Value(), c.chipAt.Value()+c.chipW.Value()
	for i, run := range runs {
		cr := geom.Rc(o+xs[i], top, ws[i], h)
		// Clicked only where it shows.
		r.chipHits = append(r.chipHits, geom.Rect{Min: geom.Pt(max(cr.Min.X, area.Min.X), cr.Min.Y), Max: geom.Pt(min(cr.Max.X, area.Max.X), cr.Max.Y)})
		// As lit as the light covers it, so its text brightens and its edge fades as the light slides onto it, and
		// back as it leaves.
		on := min(max((min(upto, xs[i]+ws[i])-max(at, xs[i]))/ws[i], 0), 1)
		if on < 1 {
			e := edge
			e.A = uint8(float32(e.A) * (1 - on))
			p.RRectStroke(cr.Inset(geom.Uniform(0.5)), h/2, paint.Fill{}, paint.Stroke{Width: 1, Color: e})
		}
		run.Paint(p, geom.Pt(cr.Min.X+paletteChipPad, top+(h-run.Height())/2), anim.Mix(anim.ColorCodec, faint, onLit, on))
	}
	return start - paletteChipGap
}

// Handle implements [gunim.Handler]: the pointer highlights and picks.
func (r *paletteRow) Handle(e input.Event, u *gunim.UI) bool {
	switch e := e.(type) {
	case input.PointerMove:
		// A move alone: the palette opening under a pointer at rest, or
		// the rows shifting under it as the query narrows, leaves the
		// highlight on the best match, where Enter picks it.
		if r.refresh() && r.c.hot != r.place {
			r.c.hot = r.place
			r.c.light(u)
		}
		return false
	case input.PointerDown:
		r.click.Press(e, 0)
		return true
	case input.PointerUp:
		// A click picks this row's own item, while the palette still
		// holds it.
		_, held := r.c.place[r.key]
		if r.click.Release(e, over(e.Pos, r.size)) && held {
			// A click on a chip of the row lit picks that chip, and on the rest of a row its chip lit.
			chip := r.c.p.item(r.index).Chip
			if r.index == r.c.hotIndex() {
				_, chip = r.c.chips()
				for i, h := range r.chipHits {
					if h.Contains(e.Pos) {
						chip = i
					}
				}
			}
			r.c.p.choose(r.index, chip, e.Mods.Has(input.ModControl), u)
		}
		return true
	}
	return false
}

// item returns item i, counting Typed's items after Items.
func (p *Palette) item(i int) PaletteItem {
	if i < len(p.Items) {
		return p.Items[i]
	}
	if k := i - len(p.Items); k < len(p.typedItems) {
		return p.typedItems[k]
	}
	return PaletteItem{}
}

// hasIcons reports whether any of items has an icon, so the titles leave room for them.
func hasIcons(items []PaletteItem) bool {
	for _, it := range items {
		if it.Icon != nil {
			return true
		}
	}
	return false
}

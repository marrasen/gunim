package widget

import (
	"fmt"
	"image/color"
	"slices"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// SearchBar tokens. The bar's ground follows a [TopBar]'s, and the page's head row is TopBarHeight high.
var (
	// SearchBarHeight is the least height of the pill, which grows where large text makes the hint taller, and
	// SearchBarMargin the room between the pill and the bar's ends. SearchBarRoom is the room above and below it.
	SearchBarHeight = theme.Length("searchbar.height", 56)
	SearchBarMargin = theme.Length("searchbar.margin", 16)
	SearchBarRoom   = theme.Length("searchbar.room", 8)
	// SearchBarFill is the pill's fill, SearchBarHover its fill under the pointer and SearchBarPress its fill as it
	// is pressed.
	SearchBarFill  = theme.Color("searchbar.fill", color.NRGBA{R: 0x23, G: 0x27, B: 0x31, A: 0xff})
	SearchBarHover = theme.Color("searchbar.hover", color.NRGBA{R: 0x2c, G: 0x31, B: 0x3d, A: 0xff})
	SearchBarPress = theme.Color("searchbar.press", color.NRGBA{R: 0x37, G: 0x3d, B: 0x4b, A: 0xff})
	// SearchBarHintInk colours the hint and the magnifier in the pill, and SearchBarHintSize sets the hint. The page's
	// empty field shows the hint as any field's placeholder, in [Placeholder].
	SearchBarHintInk  = theme.Foreground("searchbar.hint.ink", color.NRGBA{R: 0xa2, G: 0xa8, B: 0xb5, A: 0xff})
	SearchBarHintSize = theme.FontSize("searchbar.hint.size", 16)
	// SearchBarClearName names the page's button that empties the field.
	SearchBarClearName = theme.Choice("searchbar.clear", "Clear search")
	// SearchBarSearching names the page's bar of work under way for a screen reader. SearchBarFound is what a screen
	// reader hears as the results change, with their count, and SearchBarNothing what it hears and the page shows
	// where there are none.
	SearchBarSearching = theme.Choice("searchbar.searching", "Searching")
	SearchBarFound     = theme.Choice("searchbar.found", "Results: %d")
	SearchBarNothing   = theme.Choice("searchbar.nothing", "No results")
	// SearchBarNothingRoom is the room above the words that say nothing was found.
	SearchBarNothingRoom = theme.Length("searchbar.nothing.room", 32)
)

// SearchBar is a rounded field in a page's top bar's place, as a phone's own search bar: a pill holding a lead button
// such as ☰ or ←, a hint such as "Search Field notes", and an action at its end. A press on the pill opens its
// [SearchPage] over the whole window: the page grows from the pill, its field takes the keyboard, so a phone's
// keyboard comes up, and the results show under it. A phone's Back, Escape and the page's ← close it, back into the
// pill.
//
// Its ground runs on up under the system's status bar, as a TopBar's does. The pill lights under the pointer,
// deepens as it is pressed and glows from a finger; Enter and Space open the page, and the ring goes round the pill.
// Tab reaches the lead, the pill and the action in turn, those that show. A screen reader hears the pill as a button
// named by the hint, which opens a popup, and the lead and the action where they show.
//
// Taken out of the tree with its page open, the bar takes the page with it.
type SearchBar struct {
	Control
	// built are the buttons this layout brought into the tree.
	built builtKids
	// Hint shows in the pill, faint, and names the pill for a screen reader. Each time the bar opens its page, the page
	// takes it as its own Hint, for its empty field and its name.
	Hint string
	// Lead is the button at the pill's start: LeadNone shows a magnifier there, which does nothing of its own.
	Lead Lead
	// Action is the button at the pill's end, as a voice search or an account's picture; one with no Icon shows none.
	Action BarAction
	// OnLead runs on the UI goroutine as the user presses the lead button, and OnAction as they press the action; a
	// non-nil result is sent to the application as the bar's intent.
	OnLead   func(u *gunim.UI) gunim.Intent
	OnAction func(key Key, u *gunim.UI) gunim.Intent
	// OnOpen runs on the UI goroutine as the user opens the page; a non-nil result is sent to the application as the
	// bar's intent.
	OnOpen func(u *gunim.UI) gunim.Intent

	page         *SearchPage
	click        Clicker
	leadButton   *IconButton
	actionButton *IconButton
	hintText     shapedText
	ell          fitText
	// pill is the pill's place in the bar, and hintX and hintRoom where the hint stands, from the last layout.
	pill            geom.Rect
	hintX, hintRoom float32
	place           windowPlace
}

// NewSearchBar returns a bar with hint, which opens page; a nil page opens an empty one, whose results the program
// gives with [SearchPage.SetResults].
func NewSearchBar(hint string, page *SearchPage) *SearchBar {
	if page == nil {
		page = NewSearchPage(nil)
	}
	b := &SearchBar{Control: newControl(), Hint: hint, page: page}
	b.leadButton = NewIconButton(icon.Menu, "")
	b.leadButton.OnClick = func(u *gunim.UI) gunim.Intent {
		if b.OnLead != nil {
			return b.OnLead(u)
		}
		return nil
	}
	b.actionButton = NewIconButton(nil, "")
	b.actionButton.OnClick = func(u *gunim.UI) gunim.Intent {
		if b.OnAction != nil {
			return b.OnAction(b.Action.Key, u)
		}
		return nil
	}
	for _, ib := range []*IconButton{b.leadButton, b.actionButton} {
		ib.IconSize = TopBarIcon
	}
	return b
}

// Page returns the page the bar opens.
func (b *SearchBar) Page() *SearchPage { return b.page }

// IsOpen reports whether the bar's page is open.
func (b *SearchBar) IsOpen() bool { return b.page.open }

// Open opens the bar's page over the window's root, growing from the pill, and sends no intent. While the page is
// closing it comes back from where it has shrunk to. It does nothing where the page is open already, on a disabled
// bar, or with a nil UI.
func (b *SearchBar) Open(u *gunim.UI) {
	if u == nil || b.page.open || b.Disabled {
		return
	}
	pg := b.page
	pg.Hint = b.Hint
	pg.from, _ = b.pillInWindow(u)
	pg.bar, pg.open, pg.asked = b, true, false
	u.Insert(u.Root(), pg)
}

// pillInWindow is the pill's place in the window, as the bar stood at the last frame, and whether the bar is in the
// tree to tell it.
func (b *SearchBar) pillInWindow(u *gunim.UI) (geom.Rect, bool) {
	if u.Presence(b) != gunim.Present {
		return geom.Rect{}, false
	}
	at, ok := u.Bounds(b)
	win, okWin := u.Bounds(u.Root())
	if !ok || !okWin {
		return geom.Rect{}, false
	}
	return b.pill.Add(geom.Pt(at.Min.X-win.Min.X, at.Min.Y-win.Min.Y)), true
}

// openByUser opens the page for the user.
func (b *SearchBar) openByUser(u *gunim.UI) {
	if b.page.open || b.Disabled {
		return
	}
	b.Open(u)
	act0(u, b, gunim.CueOpen, b.OnOpen)
}

// Children implements [gunim.Composite]: the lead button where there is one, and the action where it has an icon.
// A button that does not show is not in the tree, so a screen reader does not hear it.
func (b *SearchBar) Children() []gunim.Node { return b.shown() }

// shown is the buttons the bar shows, in order.
func (b *SearchBar) shown() []gunim.Node {
	out := make([]gunim.Node, 0, 2)
	if b.Lead != LeadNone {
		out = append(out, b.leadButton)
	}
	if b.Action.Icon != nil {
		out = append(out, b.actionButton)
	}
	return out
}

// Transition implements [gunim.Transitioner]: a bar taken out of the tree closes its page, which goes with it.
func (b *SearchBar) Transition(p gunim.Presence, f gunim.Frame) bool {
	if u := f.UI(); p == gunim.Exiting && u != nil && b.page.open && b.page.bar == b {
		b.page.leave(u)
	}
	return true
}

// Step implements [anim.Stepper].
func (b *SearchBar) Step(dt time.Duration) bool { return b.Control.Step(dt) }

// pillHeight is the pill's height in th: SearchBarHeight, or as tall as the hint needs.
func (b *SearchBar) pillHeight(th *theme.Live) float32 {
	run := b.hintText.shape(faceIn(Font, th), b.Hint, SearchBarHintSize.Get(th))
	return max(SearchBarHeight.Get(th), run.Height()+2*SearchBarRoom.Get(th))
}

// Layout implements [gunim.Node]: the pill across the bar inside its margins, with the lead at its start and the
// action at its end.
func (b *SearchBar) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	th := f.Theme
	b.follow(th)
	w := c.Max.W
	if !bounded(w) {
		w = 390
	}
	room, margin := SearchBarRoom.Get(th), SearchBarMargin.Get(th)
	ph := b.pillHeight(th)
	h := max(TopBarHeight.Get(th), ph+2*room)
	margin = min(margin, max(w/8, 0))
	b.pill = geom.Rc(margin, (h-ph)/2, max(w-2*margin, 0), ph)
	b.dress(th)
	keepKids(f.UI(), kids, &b.built, b.shown(), b)
	bw := TopBarButton.Get(th)
	inset := (SearchBarHeight.Get(th) - bw) / 2
	top := b.pill.Min.Y + (ph-bw)/2
	tight := gunim.Tight(geom.Sz(bw, bw))
	b.hintX = b.pill.Min.X + inset + bw
	if lk := b.built.of(kids, b.leadButton); lk.Node() != nil {
		lk.Layout(tight)
		lk.Place(geom.Pt(b.pill.Min.X+inset, top))
	}
	end := b.pill.Max.X - inset
	if b.Action.Icon != nil {
		end -= bw
		if ak := b.built.of(kids, b.actionButton); ak.Node() != nil {
			ak.Layout(tight)
			ak.Place(geom.Pt(end, top))
		}
	} else {
		end -= IconGap.Get(th)
	}
	b.hintRoom = max(end-b.hintX, 0)
	return c.Constrain(geom.Sz(w, h))
}

// dress gives the buttons their icons and names.
func (b *SearchBar) dress(th *theme.Live) {
	switch b.Lead {
	case LeadBack:
		b.leadButton.Icon, b.leadButton.Tooltip = icon.ArrowLeft, TopBarBackName.Get(th)
	case LeadClose:
		b.leadButton.Icon, b.leadButton.Tooltip = icon.X, TopBarCloseName.Get(th)
	default:
		b.leadButton.Icon, b.leadButton.Tooltip = icon.Menu, TopBarMenuName.Get(th)
	}
	b.leadButton.Disabled = b.Disabled
	a := b.Action
	b.actionButton.Icon, b.actionButton.Tooltip, b.actionButton.Why = a.Icon, a.Label, a.Why
	b.actionButton.Disabled = a.Disabled || b.Disabled
	ink := theme.Fixed(Ink.Get(th))
	b.leadButton.IconInk, b.actionButton.IconInk = ink, ink
}

// fill is the pill's fill, as far as the pointer and a press have come.
func (b *SearchBar) fill(th *theme.Live) color.NRGBA {
	c := anim.Mix(anim.ColorCodec, SearchBarFill.Get(th), SearchBarHover.Get(th), clamp01(b.hover.Value()))
	return anim.Mix(anim.ColorCodec, c, SearchBarPress.Get(th), clamp01(b.squash.Value()))
}

// Paint implements [gunim.Node]: the ground, run on up under the status bar, the pill with its glow, the magnifier
// where there is no lead, the hint, the buttons and the ring.
func (b *SearchBar) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	th := f.Theme
	b.place.note(f, b)
	ground := geom.Rect{Max: box.Point()}
	ground.Min.Y -= b.place.runsOver(f)
	p.RRect(ground, 0, paint.Solid(colorOr(TopBarFill, Background, th)))
	defer b.faint(p, box)()
	pill, r := b.pill, b.pill.Size().H/2
	p.RRect(pill, r, paint.Solid(b.fill(th)))
	b.paintGlow(p, pill, r, th)
	ink := colorOr(SearchBarHintInk, CaptionInk, th)
	if b.Lead == LeadNone {
		s := TopBarIcon.Get(th)
		bw := TopBarButton.Get(th)
		x := b.hintX - bw + (bw-s)/2
		PaintIcon(p, th, icon.Search, geom.Rc(x, pill.Min.Y+(pill.Size().H-s)/2, s, s), ink)
	}
	if b.Hint != "" && b.hintRoom > 0 {
		b.hintText.shape(faceIn(Font, th), b.Hint, SearchBarHintSize.Get(th))
		run := b.ell.fit(&b.hintText, b.hintRoom)
		run.Paint(p, geom.Pt(b.hintX, pill.Min.Y+(pill.Size().H-run.Height())/2), ink)
	}
	for k := range kids.All {
		k.Paint(p)
	}
	b.paintRing(p, pill, r, th)
}

// HintCut reports whether the hint was cut short with "…" at the last paint.
func (b *SearchBar) HintCut() bool { return b.hintText.ok && b.hintText.run.Advance > b.hintRoom }

// onPill is the pill's target: 0 for pos on it, and -1 elsewhere.
func (b *SearchBar) onPill(pos geom.Point) int {
	if b.pill.Contains(pos) {
		return 0
	}
	return -1
}

// Handle implements [gunim.Handler]: a press on the pill opens the page, and so do Enter and Space.
func (b *SearchBar) Handle(e input.Event, u *gunim.UI) bool {
	b.showTip(e, u, b)
	th := u.Theme()
	if b.Disabled {
		return b.handleDisabled(e, u, nil)
	}
	switch e := e.(type) {
	case input.PointerMove:
		b.hover.Animate(anim.OnOff(b.onPill(e.Pos) == 0), Quick.Get(th))
	case input.PointerLeave:
		b.hover.Animate(0, Settle.Get(th))
		b.squash.Animate(0, Settle.Get(th))
	case input.PointerDown:
		if e.Button != input.ButtonPrimary || b.onPill(e.Pos) < 0 {
			return false
		}
		b.held = true
		b.click.Press(e, 0)
		b.squashIn(th)
		return true
	case input.PointerUp:
		held := b.held
		b.held = false
		b.squash.Animate(0, Settle.Get(th))
		if b.click.Release(e, b.onPill(e.Pos)) && held {
			b.openByUser(u)
		}
		return held
	case input.KeyPress, input.KeyRelease:
		act, took := b.keyAct(e, u, true, Settle)
		if act {
			b.openByUser(u)
		}
		return took
	case input.FocusLost, input.WindowFocusLost:
		b.keyAct(e, u, true, Settle)
	}
	return b.ringFollows(e, th)
}

// Access implements [gunim.Accessible]: the pill, a button named by the hint, which opens the page as a popup and says
// whether it is open.
func (b *SearchBar) Access() access.Info {
	state := b.accessState() | access.StateHasPopup | access.StateExpandable
	if b.page.open {
		state |= access.StateExpanded
	}
	name := b.Hint
	if name == "" {
		name = iconName(icon.Search)
	}
	return b.accessHeld(access.Info{Role: access.RoleButton, Name: b.accessName(name), State: state,
		Actions: []string{access.ActionPress}, Bounds: b.pill})
}

// AccessAct implements [gunim.AccessActor]: Press opens the page.
func (b *SearchBar) AccessAct(r access.Request, u *gunim.UI) bool {
	if b.Disabled || r.Action != access.ActionPress {
		return false
	}
	b.keyPress(u, Settle)
	b.openByUser(u)
	return true
}

// keepKids brings parent's children in line with want, in its order, from parent's Layout: a node wanted and not
// there goes in after the wanted one before it, and one there and not wanted leaves, the keyboard on it going to
// back. What it brings goes in built, so the layout that brings it places it. Without a UI, as a node painted alone, the
// tree stays as it was.
func keepKids(u *gunim.UI, kids gunim.Children, built *builtKids, want []gunim.Node, back gunim.Node) {
	built.reset()
	if u == nil {
		return
	}
	var here []gunim.Node
	for k := range kids.All {
		if u.Presence(k.Node()) != gunim.Exiting {
			here = append(here, k.Node())
		}
	}
	if slices.Equal(here, want) {
		return
	}
	// list is the children as they stand, those leaving among them, kept in step with each node brought in, so each
	// goes in right after the wanted one before it. A leaving node wanted again moves out of its place first, as
	// BuildAt counts.
	list := make([]gunim.Node, 0, kids.Len()+len(want))
	for k := range kids.All {
		list = append(list, k.Node())
	}
	after := -1
	for _, n := range want {
		j := slices.Index(list, n)
		if slices.Contains(here, n) {
			after = j
			continue
		}
		if j >= 0 {
			list = slices.Delete(list, j, j+1)
			if j <= after {
				after--
			}
		}
		after++
		built.buildAt(kids, after, n)
		list = slices.Insert(list, after, n)
	}
	for _, n := range here {
		if slices.Contains(want, n) {
			continue
		}
		if u.HasFocus(n) && back != nil {
			u.Focus(back)
		}
		kids.Drop(n)
	}
}

// SearchPage is a page of search over the whole window, as a [SearchBar] opens it: a head row with ← to close, a
// field with the bar's hint that takes the keyboard as the page opens, and an × that empties it, and under a hairline
// the results, any node, laid out in the room left above the keyboard. The program fills the results as the query
// changes, from OnChange, and they scroll where they are taller than the room, inside a [Scroll] the program gives.
// SetSearching shows a search under way, and SetFound how many results it found: a screen reader hears the count as
// it changes, and with none the page says so in place of the results. A phone's keyboard labels its Enter key Search,
// which runs OnCommit.
//
// Opened from a bar, it grows from the pill to the whole window, and shrinks back into it as it closes. Mounted alone
// over the window's root, as with [gunim.UI.Insert], it fades in. A phone's Back, Escape and ← close it, and the
// keyboard goes back to the bar, where it is still in the tree. A screen reader hears a modal dialog named by the hint,
// with Close, busy while a search is under way.
type SearchPage struct {
	anim.Group
	// built are the parts this layout brought into the tree.
	built builtKids
	// Hint shows faint in the empty field, and names the page for a screen reader. A bar sets its own as it opens it.
	Hint string
	// OnChange runs on the UI goroutine each time the user changes the query, × emptying it included, and OnCommit
	// as they press Enter or a phone keyboard's search key; OnClose runs as they close the page. A non-nil result is
	// sent to the application as the page's intent.
	OnChange func(query string, u *gunim.UI) gunim.Intent
	OnCommit func(query string, u *gunim.UI) gunim.Intent
	OnClose  func(u *gunim.UI) gunim.Intent

	results gunim.Node
	back    *IconButton
	clear   *IconButton
	field   *TextField
	busy    *ProgressBar
	nothing *Label
	in      *anim.Float
	// searching says a search is under way, and found how many results it found, or -1 for none told.
	searching bool
	found     int
	// from is where the page grows from and shrinks back to, in the window, or empty to fade; bar is the bar that
	// opened it, and open says it is in the tree and not on its way out.
	from geom.Rect
	bar  *SearchBar
	open bool
	// asked says the field has been given the keyboard.
	asked bool
	// head is the head row's place, from the last layout.
	head  geom.Rect
	place windowPlace
}

// NewSearchPage returns a page that shows results, which may be nil, under its field.
func NewSearchPage(results gunim.Node) *SearchPage {
	s := &SearchPage{results: results, in: anim.NewFloat(0), found: -1}
	s.Add(s.in)
	s.field = NewTextField()
	s.field.Bare, s.field.AsTyped = true, true
	s.field.search = true
	s.busy = NewProgressBar()
	s.busy.Indeterminate = true
	s.nothing = NewLabel("")
	s.nothing.Color = Placeholder
	s.field.OnChange = func(q string, u *gunim.UI) gunim.Intent {
		if s.OnChange != nil {
			return s.OnChange(q, u)
		}
		return nil
	}
	s.field.OnCommit = func(q string, u *gunim.UI) gunim.Intent {
		if s.OnCommit != nil {
			return s.OnCommit(q, u)
		}
		return nil
	}
	s.back = NewIconButton(icon.ArrowLeft, "")
	s.back.OnClick = func(u *gunim.UI) gunim.Intent {
		s.dismiss(u)
		return nil
	}
	s.clear = NewIconButton(icon.X, "")
	s.clear.OnClick = func(u *gunim.UI) gunim.Intent {
		s.field.SetText("", u)
		u.Focus(s.field)
		if s.OnChange != nil {
			send(u, s, s.OnChange("", u))
		}
		return nil
	}
	for _, ib := range []*IconButton{s.back, s.clear} {
		ib.IconSize = TopBarIcon
	}
	return s
}

// Results returns the node the page shows under its field, or nil.
func (s *SearchPage) Results() gunim.Node { return s.results }

// SetResults makes n the node the page shows under its field, and sends no intent. Nil shows none.
func (s *SearchPage) SetResults(n gunim.Node, u *gunim.UI) {
	if n == s.results {
		return
	}
	s.results = n
	u.Invalidate()
}

// Searching reports whether the page shows a search under way.
func (s *SearchPage) Searching() bool { return s.searching }

// SetSearching shows a search under way, as a bar of work along the foot of the head row, or ends it, and sends no
// intent. A screen reader hears the page busy while it shows.
func (s *SearchPage) SetSearching(on bool, u *gunim.UI) {
	if on == s.searching {
		return
	}
	s.searching = on
	u.Invalidate()
}

// Found returns how many results the program said the query found, or -1 where it said none.
func (s *SearchPage) Found() int { return s.found }

// SetFound tells the page how many results the query found, as the results change, and sends no intent. A screen
// reader hears the count as it changes, as "Results: 5", or "No results" with none, which then shows in place of the
// results while no search is under way. -1 says nothing, as for an empty query, and hides the words.
func (s *SearchPage) SetFound(n int, u *gunim.UI) {
	n = max(n, -1)
	if n == s.found {
		return
	}
	s.found = n
	if u == nil {
		return
	}
	th := u.Theme()
	switch {
	case n > 0:
		u.Announce(fmt.Sprintf(SearchBarFound.Get(th), n))
	case n == 0:
		u.Announce(SearchBarNothing.Get(th))
	}
	u.Invalidate()
}

// Field returns the page's field, for what a program sets on it, such as a Ghost.
func (s *SearchPage) Field() *TextField { return s.field }

// Query returns what the field holds.
func (s *SearchPage) Query() string { return s.field.Text() }

// SetQuery puts q in the field, and sends no intent and runs no OnChange.
func (s *SearchPage) SetQuery(q string, u *gunim.UI) { s.field.SetText(q, u) }

// Close closes the page, and sends no intent.
func (s *SearchPage) Close(u *gunim.UI) {
	if u != nil && s.open {
		s.leave(u)
	}
}

// dismiss closes the page for the user.
func (s *SearchPage) dismiss(u *gunim.UI) {
	if !s.open {
		return
	}
	s.leave(u)
	act0(u, s, gunim.CueClose, s.OnClose)
}

// leave takes the page out of the tree, shrinking to the pill where it stands now, as after a turn of the phone. The
// keyboard goes back to the bar that opened it, as a screen reader's focus does, even where nothing had it as a finger
// opened the page. Where the bar has left the tree, the page fades, and the keyboard goes where it was before the page
// opened, or to the window's first node that takes it.
func (s *SearchPage) leave(u *gunim.UI) {
	s.open = false
	if s.bar != nil {
		if pill, ok := s.bar.pillInWindow(u); ok {
			s.from = pill
			u.Focus(s.bar)
		} else {
			s.from = geom.Rect{}
		}
	}
	u.Remove(s)
}

// Children implements [gunim.Composite]: the back button, the field, the clear button while there is text, the bar
// of a search under way, the results, and the words that say nothing was found, those that show.
func (s *SearchPage) Children() []gunim.Node { return s.shown() }

// shown is the parts the page shows, in order.
func (s *SearchPage) shown() []gunim.Node {
	out := make([]gunim.Node, 0, 6)
	out = append(out, s.back, s.field)
	if s.field.Text() != "" {
		out = append(out, s.clear)
	}
	if s.searching {
		out = append(out, s.busy)
	}
	if s.results != nil {
		out = append(out, s.results)
	}
	if s.found == 0 && !s.searching {
		out = append(out, s.nothing)
	}
	return out
}

// Modal implements [gunim.Modal].
func (s *SearchPage) Modal() bool { return true }

// Focusable implements [gunim.Focusable]: the page takes the keyboard as it opens, and hands it to the field.
func (s *SearchPage) Focusable() bool { return true }

// TakesEscape implements [gunim.EscapeTaker]: Escape and Back close the page.
func (s *SearchPage) TakesEscape(*gunim.UI) bool { return true }

// Transition implements [gunim.Transitioner]: the page grows from the bar, or fades in, and goes back the same way.
func (s *SearchPage) Transition(p gunim.Presence, f gunim.Frame) bool {
	switch p {
	case gunim.Entering:
		if !s.open {
			// Mounted by the program, not by a bar.
			s.open, s.bar, s.from = true, nil, geom.Rect{}
		}
		if s.in.Target() != 1 {
			s.in.Animate(1, Settle.Get(f.Theme))
		}
	case gunim.Exiting:
		if s.in.Target() != 0 {
			s.in.Animate(0, Settle.Get(f.Theme))
		}
		if !s.in.Active() || s.in.Value() <= 0.01 {
			s.gone()
			return true
		}
		return false
	case gunim.Present:
	}
	return !s.in.Active()
}

// gone notes the page out of the tree, for it to open afresh.
func (s *SearchPage) gone() {
	s.open, s.asked, s.bar = false, false, nil
}

// Step implements [anim.Stepper].
func (s *SearchPage) Step(dt time.Duration) bool { return s.Group.Step(dt) }

// Handle implements [gunim.Handler]: Escape closes the page, and the page keeps presses, scrolls and keys off what is
// under it.
func (s *SearchPage) Handle(e input.Event, u *gunim.UI) bool {
	switch e := e.(type) {
	case input.PointerDown, input.PointerUp, input.Scroll, input.AltTapped:
		return true
	case input.KeyPress:
		if e.Key == input.KeyEscape && e.Mods == 0 {
			s.dismiss(u)
			return true
		}
		// A modal keeps the keys pressed in it, and the window's menus shut.
		return e.Key == input.KeyF10 || e.Mods.Has(input.ModAlt)
	}
	return false
}

// Layout implements [gunim.Node]: the head row under the status bar, the field between ← and ×, and the results
// under the hairline, down to the keyboard.
func (s *SearchPage) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	th := f.Theme
	size := fillOr(c, geom.Sz(390, 700))
	top := s.place.over(f)
	_, kb := s.place.under(f)
	u := f.UI()
	if u != nil && s.open && s.bar != nil && u.Presence(s.bar) != gunim.Present {
		// The bar left the tree with no word to the page.
		s.leave(u)
	}
	s.field.Placeholder = s.Hint
	s.back.Tooltip, s.clear.Tooltip = TopBarBackName.Get(th), SearchBarClearName.Get(th)
	s.busy.Label = SearchBarSearching.Get(th)
	s.nothing.Text = SearchBarNothing.Get(th)
	keepKids(u, kids, &s.built, s.shown(), s.field)
	bw, pad := TopBarButton.Get(th), TopBarPadding.Get(th)
	fk := s.built.of(kids, s.field)
	fw := max(size.W-2*pad-2*bw-IconGap.Get(th), 0)
	fs := fk.Layout(gunim.Loose(geom.Sz(fw, size.H)))
	row := max(TopBarHeight.Get(th), fs.H+2*pad)
	s.head = geom.Rc(0, top, size.W, row)
	by := top + (row-bw)/2
	tight := gunim.Tight(geom.Sz(bw, bw))
	bk := s.built.of(kids, s.back)
	bk.Layout(tight)
	bk.Place(geom.Pt(pad, by))
	fk.Layout(gunim.Tight(geom.Sz(fw, fs.H)))
	fk.Place(geom.Pt(pad+bw+IconGap.Get(th)/2, top+(row-fs.H)/2))
	if ck := s.built.of(kids, s.clear); ck.Node() != nil {
		ck.Layout(tight)
		ck.Place(geom.Pt(size.W-pad-bw, by))
	}
	if pk := s.built.of(kids, s.busy); pk.Node() != nil {
		ps := pk.Layout(gunim.Loose(geom.Sz(size.W, size.H)))
		pk.Place(geom.Pt(0, s.head.Max.Y-ps.H))
	}
	rt := s.head.Max.Y
	room := max(size.H-kb-rt, 0)
	if rk := s.built.of(kids, s.results); s.results != nil && rk.Node() != nil {
		rk.Layout(gunim.Tight(geom.Sz(size.W, room)))
		rk.Place(geom.Pt(0, rt))
	}
	if nk := s.built.of(kids, s.nothing); nk.Node() != nil {
		ns := nk.Layout(gunim.Loose(geom.Sz(max(size.W-2*SheetPadding.Get(th), 0), room)))
		nk.Place(geom.Pt((size.W-ns.W)/2, rt+min(SearchBarNothingRoom.Get(th), max(room-ns.H, 0))))
	}
	s.focusField(u)
	return size
}

// focusField hands the keyboard to the field as the page opens, which brings a phone's keyboard up.
func (s *SearchPage) focusField(u *gunim.UI) {
	if s.asked || u == nil || u.Focused() != gunim.Node(s) {
		return
	}
	s.asked = true
	u.Focus(s.field)
}

// Paint implements [gunim.Node]: the page's ground growing from the bar's pill, or fading in, then the head row, its
// hairline and the results, fading in as it grows.
func (s *SearchPage) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	th := f.Theme
	s.place.note(f, s)
	t := s.in.Value()
	if t <= 0 {
		return
	}
	win := geom.Rect{Max: box.Point()}.Union(s.place.window(box))
	ground := colorOr(TopBarFill, Background, th)
	grown := t >= 0.999
	if s.from.Empty() {
		if !grown {
			defer p.Layer(paint.LayerOpts{Bounds: win, Opacity: clamp01(t)})()
		}
		p.RRect(win, 0, paint.Solid(ground))
	} else {
		// From the pill's fill and corners to the page's, the parts fading in over the second half of the way.
		g := clamp01(t)
		// from is in the window; the window stands at its Min in the page.
		from := s.from.Add(s.place.window(box).Min)
		r := lerpRect(from, win, g)
		fill := anim.Mix(anim.ColorCodec, SearchBarFill.Get(th), ground, clamp01(2*g))
		p.RRect(r, from.Size().H/2*(1-g), paint.Solid(fill))
		if !grown {
			defer p.Layer(paint.LayerOpts{Bounds: r, Opacity: clamp01(2*g - 1), Clip: true})()
		}
	}
	hair := devicePixels(p, 1)
	p.RRect(geom.Rc(0, s.head.Max.Y-hair, box.W, hair), 0, paint.Solid(DividerInk.Get(th)))
	for k := range kids.All {
		k.Paint(p)
	}
}

// Access implements [gunim.Accessible]: a modal dialog named by the hint, with Close.
func (s *SearchPage) Access() access.Info {
	state := access.StateModal
	if s.searching {
		state |= access.StateBusy
	}
	return access.Info{Role: access.RoleDialog, Name: s.Hint, State: state, Actions: []string{access.ActionClose}}
}

// AccessAct implements [gunim.AccessActor]: Close closes the page.
func (s *SearchPage) AccessAct(r access.Request, u *gunim.UI) bool {
	if r.Action != access.ActionClose {
		return false
	}
	s.dismiss(u)
	return true
}

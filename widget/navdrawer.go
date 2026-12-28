package widget

import (
	"image/color"
	"math"
	"slices"
	"strings"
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

// NavDrawer tokens.
var (
	// NavDrawerWidth is the widest the drawer's panel grows, and NavDrawerGap the least room it leaves the page
	// beside it as it opens over the page, so a tap there closes it.
	NavDrawerWidth = theme.Length("navdrawer.width", 320)
	NavDrawerGap   = theme.Length("navdrawer.gap", 56)
	// NavDrawerRailFrom is the least window width at which the drawer stands as a rail beside the page, and
	// NavDrawerStayFrom the least at which it stays open beside it.
	NavDrawerRailFrom = theme.Length("navdrawer.rail.from", 600)
	NavDrawerStayFrom = theme.Length("navdrawer.stay.from", 840)
	// NavDrawerRailWidth is the rail's width. Its places are drawn as a [BottomBar]'s rail draws its places, from the
	// bar's tokens.
	NavDrawerRailWidth = theme.Length("navdrawer.rail.width", 80)
	// NavDrawerButton is the square the rail's ☰ takes.
	NavDrawerButton = theme.Length("navdrawer.button", 48)
	// NavDrawerEdge is how far in from the start edge a finger starts the swipe that opens the drawer, and
	// NavDrawerSwipeHeight how much of that edge, centred down it, the drawer keeps from the system's back gesture.
	NavDrawerEdge        = theme.Length("navdrawer.edge", 20)
	NavDrawerSwipeHeight = theme.Length("navdrawer.swipe.height", 200)
	// NavDrawerPadding is the room round the header and the list inside the panel.
	NavDrawerPadding = theme.Insets("navdrawer.padding", geom.Insets{Top: 12, Left: 12, Right: 12, Bottom: 12})
	// NavDrawerFill fills the panel, and NavDrawerShadow is the shadow it casts over the page as it opens over it.
	// Where a theme leaves the fill unset, it is [DialogFill].
	NavDrawerFill   = theme.Color("navdrawer.fill", color.NRGBA{R: 0x1d, G: 0x20, B: 0x28, A: 0xff})
	NavDrawerShadow = theme.Blended("navdrawer.shadow", paint.Shadow{Offset: geom.Pt(4, 0), Blur: 24, Color: color.NRGBA{A: 0x55}},
		mixShadow)
	// NavDrawerMenuName names the rail's button that opens the drawer, for its tooltip and a screen reader.
	NavDrawerMenuName = theme.Choice("navdrawer.menu", "Open navigation")
	// NavDrawerBackFollow is how far, as a share of its width, the drawer open over the page goes out as a phone's back
	// gesture goes, before the Back shuts it from there.
	NavDrawerBackFollow = theme.Number("navdrawer.back.follow", 0.2)
)

// navFling is the speed, in panel widths a second, past which a drawer let go goes on the way it was flung.
const navFling = 1.5

// NavForm is the form a [NavDrawer] stands in, chosen by the window's width.
type NavForm int

const (
	// NavOver hides the drawer until it is opened, and then slides it in over the page with a shade.
	NavOver NavForm = iota
	// NavRail stands a rail of a few places beside the page, with a button that opens the whole drawer over it.
	NavRail
	// NavStand stands the drawer open beside the page.
	NavStand
)

// NavDrawer holds a page and a drawer of places at its start edge, the navigation drawer of a phone. The drawer
// holds a Header, such as the program's mark and name, over a [NavList] of the places, which scrolls where it is
// taller than the window.
//
// In a window narrower than RailFrom the drawer hides. It slides in over the page with a shade behind it as it is
// opened, by SetOpen, as from a [TopBar]'s ☰, or by a finger's swipe in from the start edge, which it follows. A swipe
// back, a tap on the shade, Escape and a phone's Back close it, and so does choosing a place. In a window from RailFrom
// wide the drawer stands as a rail of the places named in Rail, with ☰ over them that opens the whole drawer over
// the page. From StayFrom wide it stays open beside the page. As the window changes width, the forms slide from one
// to the next.
//
// Opened over the page, the drawer holds the keyboard as a modal does, and gives it back to the page as it closes.
// On the rail the arrow keys move the focus ring between places, and Enter or Space goes to one.
type NavDrawer struct {
	anim.Group
	// Header shows at the top of the drawer, over the list, as wide as the drawer.
	Header gunim.Node
	// Rail names the places the rail shows, by their [NavItem] Keys, in the rail's order.
	Rail []Key
	// RailFrom and StayFrom are the least window widths at which the drawer stands as a rail and stays open.
	// NewNavDrawer sets them to [NavDrawerRailFrom] and [NavDrawerStayFrom].
	RailFrom, StayFrom theme.Token[float32]
	// Label names the drawer for a screen reader, such as "Places".
	Label string

	page gunim.Node
	nav  *NavList
	// panel holds the header and the list, rail the rail's places and menu its ☰.
	panel    *navPanel
	railNode *navRail
	menu     *IconButton
	// open runs from 0, closed, to 1, open over the page. side is the room the drawer takes beside the page:
	// nothing, the rail's width or the panel's.
	open, side *anim.Float
	// built are the children keep built in this layout, ready to lay out and place in it.
	built []gunim.Child
	// lead is how far out a panel that came to stand from open over the page stands, while the page slides over to
	// it; the standing panel stands as far out as the page or lead, whichever is further.
	lead *anim.Float
	// shade is how deep the shade still lies over the page, fading, after a drawer open over the page came to stand
	// beside it as the window widened.
	shade *anim.Float
	form  NavForm
	laid  bool
	// opened says the drawer is open over the page, or on its way there.
	opened bool
	// size is the drawer's size, and panelW the panel's width, from the last layout.
	size   geom.Size
	panelW float32
	// railW is the rail's width: NavDrawerRailWidth, or as wide as its widest word needs with large text.
	railW float32
	// edgeWidth and swipeHeight are NavDrawerEdge and NavDrawerSwipeHeight from the last layout.
	edgeWidth, swipeHeight float32
	// drag follows a finger's swipe in from the edge: armed while a finger that landed in the band has yet to move,
	// claimed once its first move went sideways, and on once the drawer follows it, moved as far as it has.
	drag struct {
		armed, claimed, on bool
		moved              float32
		// first is the time of the last scroll followed, which the drawer may hear twice: overheard as it claims
		// the finger, and handled.
		first time.Time
		trail anim.Trail
	}
}

// NewNavDrawer returns page with nav in a drawer at its start edge, closed. A nil nav is an empty [NavList].
func NewNavDrawer(page gunim.Node, nav *NavList) *NavDrawer {
	if nav == nil {
		nav = NewNavList()
	}
	d := &NavDrawer{page: page, nav: nav, open: anim.NewFloat(0), side: anim.NewFloat(0), shade: anim.NewFloat(0), lead: anim.NewFloat(0),
		RailFrom: NavDrawerRailFrom, StayFrom: NavDrawerStayFrom}
	d.Add(d.open, d.side, d.shade, d.lead)
	d.panel = &navPanel{d: d, scroll: NewScroll(nav), ring: anim.NewFloat(0)}
	d.panel.Add(d.panel.ring)
	d.railNode = newNavRail(d)
	d.menu = NewIconButton(icon.Menu, NavDrawerMenuName.Default())
	d.menu.IconSize = BarIconSize
	d.menu.OnClick = func(u *gunim.UI) gunim.Intent {
		d.SetOpen(true, u)
		return nil
	}
	nav.chosen = func(u *gunim.UI) {
		if d.form != NavStand {
			d.SetOpen(false, u)
		}
	}
	return d
}

// Page returns the page the drawer stands beside.
func (d *NavDrawer) Page() gunim.Node { return d.page }

// Nav returns the drawer's list of places.
func (d *NavDrawer) Nav() *NavList { return d.nav }

// Form returns the form the drawer stands in, from the last layout.
func (d *NavDrawer) Form() NavForm { return d.form }

// Open reports whether the drawer is open over the page, or on its way there. A drawer that stands open beside the
// page reports false.
func (d *NavDrawer) Open() bool { return d.opened }

// SetOpen slides the drawer in over the page, or out, and sends no intent. Once laid out it slides; before, or with a
// nil u, it jumps. A drawer that stays open beside the page ignores it.
func (d *NavDrawer) SetOpen(on bool, u *gunim.UI) {
	if on == d.opened || on && d.form == NavStand && d.laid {
		return
	}
	d.opened = on
	d.drag.armed, d.drag.claimed, d.drag.on = false, false, false
	if !d.laid || u == nil {
		d.open.Jump(anim.OnOff(on))
		return
	}
	if on {
		u.Cue(gunim.CueOpen, d.panel)
	} else {
		u.Cue(gunim.CueClose, d.panel)
	}
	d.open.Animate(anim.OnOff(on), Settle.Get(u.Theme()))
	u.Invalidate()
}

// shown is how far the drawer has come in over the page, from 0 to 1.
func (d *NavDrawer) shown() float32 { return clamp01(d.open.Value()) }

// Children implements [gunim.Composite]: the page, the rail and its ☰ where the drawer stands as a rail, and the
// panel where it shows.
func (d *NavDrawer) Children() []gunim.Node {
	out := []gunim.Node{d.page}
	if d.form == NavRail {
		out = append(out, d.railNode, d.menu)
	}
	if d.form == NavStand || d.opened {
		d.panel.modal = d.form != NavStand
		out = append(out, d.panel)
	}
	return out
}

// formAt is the form the drawer takes in a window w wide.
func (d *NavDrawer) formAt(w float32, th *theme.Live) NavForm {
	switch {
	case w >= d.StayFrom.Get(th):
		return NavStand
	case w >= d.RailFrom.Get(th):
		return NavRail
	}
	return NavOver
}

// sideFor is the room the drawer takes beside the page in form.
func (d *NavDrawer) sideFor(form NavForm) float32 {
	switch form {
	case NavRail:
		return d.railW
	case NavStand:
		return d.panelW
	case NavOver:
	}
	return 0
}

// Layout implements [gunim.Node]: the page in what the drawer leaves it, the rail or the panel beside it, and the
// panel over everything while it is open over the page.
func (d *NavDrawer) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	th := f.Theme
	size := fillOr(c, geom.Sz(390, 700))
	d.size = size
	d.panelW = max(min(NavDrawerWidth.Get(th), size.W-NavDrawerGap.Get(th)), 0)
	d.railW = min(d.railNode.width(f), max(d.panelW, NavDrawerRailWidth.Get(th)))
	d.edgeWidth, d.swipeHeight = NavDrawerEdge.Get(th), NavDrawerSwipeHeight.Get(th)
	d.menu.Tooltip = NavDrawerMenuName.Get(th)
	form := d.formAt(size.W, th)
	if form != d.form {
		d.form = form
		switch {
		case form == NavStand && (d.opened || d.open.Value() > 0.002 || d.drag.on):
			// Open over the page, or on its way in or out, it now stands beside it from where it is: the panel slides
			// on open from there, the page slides over from where it stood, and the shade fades from as deep as it
			// was.
			s := d.shown()
			d.opened = false
			d.shade.Jump(s)
			d.shade.Animate(0, Settle.Get(th))
			d.open.Jump(0)
			d.lead.Jump(s * d.panelW)
			d.lead.Animate(d.panelW, Settle.Get(th))
		case form != NavStand:
			d.lead.Jump(0)
		}
		if form != NavOver {
			d.drag.armed, d.drag.claimed, d.drag.on = false, false, false
		}
	}
	if !d.laid {
		d.laid = true
		d.side.Jump(d.sideFor(form))
	} else if want := d.sideFor(form); d.side.Target() != want {
		if d.side.Active() || d.side.Value() != want {
			d.side.Animate(want, Settle.Get(th))
		}
	}
	d.built = d.built[:0]
	d.keep(f, kids)
	side := max(d.side.Value(), 0)
	room := gunim.Tight(geom.Sz(max(size.W-side, 0), size.H))
	if k := kids.Of(d.page); k.Node() != nil {
		k.Layout(room)
		k.Place(geom.Pt(side, 0))
	}
	railW := d.railW
	if k := d.child(kids, d.railNode); k.Node() != nil {
		k.Layout(gunim.Tight(geom.Sz(railW, size.H)))
		k.Place(geom.Pt(min(side, railW)-railW, 0))
		if m := d.child(kids, d.menu); m.Node() != nil {
			bw := NavDrawerButton.Get(th)
			m.Layout(gunim.Tight(geom.Sz(bw, bw)))
			m.Place(geom.Pt(min(side, railW)-railW+(railW-bw)/2, BarPadding.Get(th)))
		}
	}
	if k := d.child(kids, d.panel); k.Node() != nil {
		if d.panel.modal {
			k.Layout(gunim.Tight(size))
			k.Place(geom.Point{})
		} else {
			k.Layout(gunim.Tight(geom.Sz(d.panelW, size.H)))
			k.Place(geom.Pt(min(max(side, d.lead.Value()), d.panelW)-d.panelW, 0))
		}
	}
	return size
}

// keep brings the rail and the panel into the tree, and takes them out, as the form and the drawer's opening
// change. The panel stands over the page as a modal, or beside it as a part of the page: going from one to the
// other, it leaves the tree for a frame and comes back as the other. Without a UI, as a drawer painted alone, the
// tree stays as it was.
func (d *NavDrawer) keep(f gunim.Frame, kids gunim.Children) {
	u := f.UI()
	if u == nil {
		return
	}
	railW := d.railW
	// The rail comes as soon as the page slides toward it, while a panel sliding away still covers it, so it has its
	// size by the time the panel goes.
	wantRail := d.form == NavRail || d.side.Active() && d.side.Value() > 0.5 && d.side.Value() < d.panelW-0.5 &&
		d.side.Target() < d.side.Value()
	wantPanel, modal := false, false
	switch {
	case d.form == NavStand:
		wantPanel = true
	case d.opened || d.open.Value() > 0.002 || d.drag.on:
		wantPanel, modal = true, true
	case d.side.Active() && max(d.side.Value(), d.lead.Value()) > railW+0.5:
		// A panel that stood beside the page stays as it slides away, with the page following its edge.
		wantPanel = true
	}
	inRail := kids.Of(d.railNode).Node() != nil
	switch {
	case wantRail && !inRail:
		d.built = append(d.built, kids.Build(d.railNode), kids.Build(d.menu))
	case !wantRail && inRail:
		d.dropAll(u, kids, d.railNode, d.menu)
	}
	in := kids.Of(d.panel).Node() != nil && u.Presence(d.panel) != gunim.Exiting
	switch {
	case in && wantPanel && d.panel.modal != modal:
		// Over the page or beside it: the panel leaves and comes back as the other in the same frame, so it never
		// leaves a gap, and the keyboard that was in it stays in the list.
		had := u.HasFocus(d.panel)
		kids.Drop(d.panel)
		d.panel.modal, d.panel.arrived = modal, !modal
		kids.Build(d.panel)
		if had {
			u.Focus(d.nav)
		}
	case in && d.panel.modal && !wantPanel:
		// A modal leaving gives the keyboard back to where it was before.
		kids.Drop(d.panel)
	case in && !wantPanel:
		d.dropAll(u, kids, d.panel)
	case !in && wantPanel:
		d.panel.modal = modal
		d.panel.arrived = false
		d.built = append(d.built, kids.Build(d.panel))
	}
}

// child is n among kids, or as keep built it in this layout, which kids leave out until the next.
func (d *NavDrawer) child(kids gunim.Children, n gunim.Node) gunim.Child {
	if k := kids.Of(n); k.Node() != nil {
		return k
	}
	for _, k := range d.built {
		if k.Node() == n {
			return k
		}
	}
	return gunim.Child{}
}

// dropAll takes nodes out of the tree, giving the keyboard that was in one of them to the page.
func (d *NavDrawer) dropAll(u *gunim.UI, kids gunim.Children, nodes ...gunim.Node) {
	had := false
	for _, n := range nodes {
		had = had || u.HasFocus(n)
		kids.Drop(n)
	}
	if had {
		u.FocusFirst(d.page)
	}
}

// Paint implements [gunim.Node]: the page, the shade where it still fades from it, the rail, the panel beside the
// page over the rail as it slides, then the panel over the page.
func (d *NavDrawer) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	if k := kids.Of(d.page); k.Node() != nil {
		k.Paint(p)
	}
	if t := clamp01(d.shade.Value()); t > 0.001 {
		side := max(d.side.Value(), 0)
		p.RRect(geom.Rc(side, 0, box.W-side, box.H), 0, paint.Solid(paint.Faded(Scrim.Get(f.Theme), t)))
	}
	rail, menu, panel := kids.Of(d.railNode), kids.Of(d.menu), kids.Of(d.panel)
	if rail.Node() != nil {
		rail.Paint(p)
		if menu.Node() != nil {
			menu.Paint(p)
		}
	}
	if panel.Node() != nil {
		panel.Paint(p)
	}
}

// band is the width of the band along the start edge that the swipe starts in.
func (d *NavDrawer) band() float32 { return min(d.edgeWidth, d.size.W/4) }

// EdgeSwipes implements [gunim.EdgeSwipeKeeper]: while the drawer hides, a band of the start edge is its own, not
// the system's back gesture's.
func (d *NavDrawer) EdgeSwipes(size geom.Size) []geom.Rect {
	if d.form != NavOver || d.opened || d.edgeWidth <= 0 {
		return nil
	}
	h := min(d.swipeHeight, size.H)
	return []geom.Rect{geom.Rc(0, (size.H-h)/2, d.band(), h)}
}

// Overhear implements [gunim.Overhearer]: a finger that lands in the band along the start edge, while the drawer
// hides, may begin the swipe that opens it. The finger stays the page's: a tap there presses what lies under it, and
// a move up or down scrolls the page. Only a first move mostly sideways, away from the edge, makes it the drawer's.
func (d *NavDrawer) Overhear(e input.Event, u *gunim.UI) {
	switch e := e.(type) {
	case input.PointerDown:
		d.drag.armed, d.drag.claimed = false, false
		if !e.Touch || e.Button != input.ButtonPrimary || d.form != NavOver || d.opened || !d.laid {
			return
		}
		r, ok := u.Bounds(d)
		if !ok {
			return
		}
		x := e.Pos.X - r.Min.X
		d.drag.armed = x >= 0 && x < d.band() && e.Pos.Y >= r.Min.Y && e.Pos.Y < r.Max.Y
	case input.Scroll:
		if !e.Touch || e.Fling || !d.drag.armed || d.drag.claimed {
			return
		}
		// The first move decides: sideways away from the edge is the drawer's, and anything else the page's.
		d.drag.armed = false
		if e.Delta.X > 0 && e.Delta.X > 1.2*abs32(e.Delta.Y) {
			// The claim takes the moves after this one; this one counts too.
			d.drag.claimed, d.drag.on, d.drag.moved = true, true, 0
			d.drag.trail = anim.Trail{}
			d.follow(e, u)
		}
	}
}

// follow moves the drawer out with the finger's scroll e, as a finger scrolls anything: from where it left the slop,
// with no jump for the slop.
func (d *NavDrawer) follow(e input.Scroll, u *gunim.UI) {
	d.drag.first = e.Time
	d.drag.moved += e.Delta.X
	d.drag.trail.Add(geom.Pt(d.drag.moved, 0), e.Time)
	d.open.Jump(clamp01(d.drag.moved / max(d.panelW, 1)))
	u.Invalidate()
}

// ClaimsPointer implements [gunim.PointerClaimer]: once a finger's swipe in from the edge has begun, its scrolls move
// the drawer before anything on the page scrolls.
func (d *NavDrawer) ClaimsPointer(geom.Point) bool { return d.drag.claimed }

// Handle implements [gunim.Handler]: a finger's swipe in from the start edge, which the drawer follows.
func (d *NavDrawer) Handle(e input.Event, u *gunim.UI) bool {
	switch e := e.(type) {
	case input.Scroll:
		if !e.Touch || e.Fling || !d.drag.claimed || d.panelW <= 0 {
			return false
		}
		if !e.Time.Equal(d.drag.first) {
			d.follow(e, u)
		}
		return true
	case input.ScrollEnd:
		if !d.drag.claimed {
			return false
		}
		d.drag.claimed = false
		if !d.drag.on {
			return false
		}
		d.drag.on = false
		v := d.drag.trail.Velocity(e.Time).X / max(d.panelW, 1)
		at := d.open.Value()
		d.settle((at >= 0.5 || v > navFling) && v > -navFling, v, u)
		return true
	}
	return false
}

// settle lets a drawer dragged by a finger go: it springs on with the finger's speed v, in widths a second, open
// or shut, and runs the open's cue where it opens.
func (d *NavDrawer) settle(open bool, v float32, u *gunim.UI) {
	anim.Fling(d.open, v, anim.Decay{})
	if open != d.opened {
		if open {
			u.Cue(gunim.CueOpen, d.panel)
		} else {
			u.Cue(gunim.CueClose, d.panel)
		}
	}
	d.opened = open
	d.open.Retarget(anim.OnOff(open), Settle.Get(u.Theme()))
	u.Invalidate()
}

// Access implements [gunim.Accessible]: a group named by Label.
func (d *NavDrawer) Access() access.Info { return access.Info{Role: access.RoleGroup, Name: d.Label} }

// navPanel is a [NavDrawer]'s panel: the header over the list. Over the page it fills the drawer, with the shade
// over the page and the panel at its start, and holds the keyboard as a modal; beside the page it is the panel
// alone.
type navPanel struct {
	anim.Group
	d      *NavDrawer
	scroll *Scroll
	// modal says the panel stands over the page, from when it last came into the tree, and arrived that it has
	// given the list the keyboard since.
	modal, arrived bool
	// box is the panel's place in the node, from the last layout.
	box     geom.Rect
	outside Clicker
	ring    *anim.Float
	// swipe follows a finger's swipe back on the panel: whether the panel claims the finger's scrolls, how far the
	// panel was open as it began, how far the finger has moved and the trail for its speed.
	swipe struct {
		on, claimed bool
		from, moved float32
		trail       anim.Trail
	}
	// following says the panel follows a phone's back gesture.
	following bool
	place     windowPlace
}

// Modal implements [gunim.Modal]: over the page, the panel holds the keyboard.
func (p *navPanel) Modal() bool { return p.modal }

// Focusable implements [gunim.Focusable]: over the page, the panel takes the keyboard as it opens, and hands it to
// the list.
func (p *navPanel) Focusable() bool { return p.modal }

// TakesEscape implements [gunim.EscapeTaker]: over the page, Escape and Back close the drawer.
func (p *navPanel) TakesEscape(*gunim.UI) bool { return p.modal && p.d.opened }

// Children implements [gunim.Composite]: the header, where there is one, and the list in its scroll.
func (p *navPanel) Children() []gunim.Node {
	if p.d.Header != nil {
		return []gunim.Node{p.d.Header, p.scroll}
	}
	return []gunim.Node{p.scroll}
}

// ClaimsPointer implements [gunim.PointerClaimer]: once a finger's swipe back has begun, its scrolls move the panel
// before the list scrolls.
func (p *navPanel) ClaimsPointer(geom.Point) bool { return p.swipe.claimed }

// Overhear implements [gunim.Overhearer]: a finger's scroll mostly toward the start edge on a panel over the page
// is the start of a swipe back.
func (p *navPanel) Overhear(e input.Event, _ *gunim.UI) {
	s, ok := e.(input.Scroll)
	if !ok || !p.modal || !s.Touch || s.Fling || p.swipe.claimed {
		return
	}
	if s.Delta.X < 0 && -s.Delta.X > 1.2*abs32(s.Delta.Y) {
		p.swipe.claimed = true
	}
}

// Handle implements [gunim.Handler]: a tap on the shade, the swipe back, and Escape.
func (p *navPanel) Handle(e input.Event, u *gunim.UI) bool {
	if !p.modal {
		return false
	}
	d := p.d
	switch e := e.(type) {
	case input.PointerDown:
		if e.Button == input.ButtonPrimary && p.outsideAt(e.Pos) > 0 {
			p.outside.Press(e, 1)
		}
		return true
	case input.PointerUp:
		if p.outside.Release(e, p.outsideAt(e.Pos)) {
			d.SetOpen(false, u)
		}
		return true
	case input.Scroll:
		if !e.Touch || e.Fling || !p.swipe.claimed && !p.swipe.on {
			return e.Touch && p.outsideAt(e.Pos) > 0
		}
		if !p.swipe.on {
			p.swipe.on, p.swipe.from, p.swipe.moved = true, d.open.Value(), 0
			p.swipe.trail = anim.Trail{}
		}
		p.swipe.moved += e.Delta.X
		p.swipe.trail.Add(geom.Pt(p.swipe.moved, 0), e.Time)
		d.open.Jump(clamp01(p.swipe.from + p.swipe.moved/max(d.panelW, 1)))
		u.Invalidate()
		return true
	case input.ScrollEnd:
		if p.swipe.on {
			v := p.swipe.trail.Velocity(e.Time).X / max(d.panelW, 1)
			open := (d.open.Value() >= 0.5 || v > navFling) && v > -navFling
			p.swipe.on, p.swipe.claimed = false, false
			d.settle(open, v, u)
		}
		p.swipe.claimed = false
		return false
	case input.KeyPress:
		switch {
		case e.Key == input.KeyEscape && e.Mods == 0:
			d.SetOpen(false, u)
		default:
			// A modal keeps the keys pressed in it, and the window's menus shut.
			return e.Key == input.KeyF10 || e.Mods.Has(input.ModAlt)
		}
		return true
	case input.AltTapped:
		return true
	case input.BackGesture:
		return p.followBack(e, u)
	case input.FocusRing:
		p.ring.Animate(ringTo(e), RingFade.Get(u.Theme()))
		u.Invalidate()
		return true
	}
	return false
}

// followBack takes the drawer open over the page out a little as a phone's back gesture goes, and back where it is
// called off, and reports whether it follows it. The Back, as Escape, shuts it from where it stands.
func (p *navPanel) followBack(e input.BackGesture, u *gunim.UI) bool {
	d := p.d
	switch e.Phase {
	case input.BackStarted:
		if !d.opened || p.swipe.on || d.drag.on || d.open.Value() < 0.999 {
			return false
		}
		p.following = true
	case input.BackMoved:
		if !p.following {
			return false
		}
	case input.BackCancelled:
		if p.following {
			p.following = false
			if d.opened {
				d.open.Animate(1, Settle.Get(u.Theme()))
			}
			u.Invalidate()
		}
		return true
	}
	if !d.opened {
		// Shut by something else meanwhile: it goes on shutting.
		p.following = false
		return true
	}
	d.open.Jump(1 - clamp01(e.Progress)*NavDrawerBackFollow.Get(u.Theme()))
	u.Invalidate()
	return true
}

// outsideAt is 1 where p lies on the shade, off the panel, and -1 on the panel, or at [input.Away].
func (p *navPanel) outsideAt(pt geom.Point) int {
	if away(pt) || pt.X < p.box.Max.X {
		return -1
	}
	return 1
}

// Layout implements [gunim.Node]: the header at the top of the panel and the list under it, in the panel's place.
func (p *navPanel) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	th := f.Theme
	d := p.d
	size := c.Max
	w := d.panelW
	x := float32(0)
	if p.modal {
		x = -w * (1 - d.shown())
	}
	p.box = geom.Rc(x, 0, w, size.H)
	pad := NavDrawerPadding.Get(th)
	inner := p.box.Inset(geom.Insets{Top: pad.Top + f.Safe.Top*anim.OnOff(p.modal), Left: pad.Left, Right: pad.Right,
		Bottom: pad.Bottom + f.Safe.Bottom*anim.OnOff(p.modal)})
	top := inner.Min.Y
	if d.Header != nil {
		if k := kids.Of(d.Header); k.Node() != nil {
			s := k.Layout(gunim.Constraints{Min: geom.Sz(inner.Size().W, 0), Max: geom.Sz(inner.Size().W, inner.Size().H)})
			k.Place(geom.Pt(inner.Min.X, top))
			top += s.H
		}
	}
	if k := kids.Of(p.scroll); k.Node() != nil {
		k.Layout(gunim.Tight(geom.Sz(inner.Size().W, max(inner.Max.Y-top, 0))))
		k.Place(geom.Pt(inner.Min.X, top))
	}
	if p.modal && !p.arrived {
		if u := f.UI(); u != nil && u.Focused() == gunim.Node(p) {
			// The keyboard goes on into the list, on its chosen place.
			p.arrived = true
			u.Focus(d.nav)
		}
	}
	return size
}

// Paint implements [gunim.Node]: over the page, the shade as deep as the panel has come in and the panel with its
// shadow; beside it, the panel with a line along its end; then the header and the list.
func (p *navPanel) Paint(pt *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	th := f.Theme
	p.place.note(f, p)
	fill := colorOr(NavDrawerFill, DialogFill, th)
	if p.modal {
		t := p.d.shown()
		if t <= 0.001 {
			return
		}
		win := p.place.window(box)
		pt.RRect(geom.Rect{Max: box.Point()}.Union(win), 0, paint.Solid(paint.Faded(Scrim.Get(th), t)))
		ground := p.box
		ground.Min.Y, ground.Max.Y = win.Min.Y, win.Max.Y
		sh := NavDrawerShadow.Get(th)
		sh.Color = paint.Faded(sh.Color, t)
		pt.DrawRRect(paint.RRectOp{Rect: ground, Fill: paint.Solid(fill), Shadow: sh})
	} else {
		ground := p.box
		ground.Max.Y += p.place.runsUnder(f)
		pt.RRect(ground, 0, paint.Solid(fill))
		pt.RRect(geom.Rc(p.box.Max.X-devicePixels(pt, 1), ground.Min.Y, devicePixels(pt, 1), ground.Size().H), 0,
			paint.Solid(DividerInk.Get(th)))
	}
	for k := range kids.All {
		k.Paint(pt)
	}
}

// Access implements [gunim.Accessible]: over the page, a modal dialog named by the drawer's Label, which Close
// closes.
func (p *navPanel) Access() access.Info {
	if !p.modal {
		return access.Info{Role: access.RoleGroup, Name: p.d.Label}
	}
	return access.Info{Role: access.RoleDialog, Name: p.d.Label, State: access.StateModal,
		Actions: []string{access.ActionClose}}
}

// AccessAct implements [gunim.AccessActor]: Close closes the drawer over the page.
func (p *navPanel) AccessAct(r access.Request, u *gunim.UI) bool {
	if r.Action != access.ActionClose || !p.modal {
		return false
	}
	p.d.SetOpen(false, u)
	return true
}

// Step implements [anim.Stepper].
func (p *navPanel) Step(dt time.Duration) bool { return p.Group.Step(dt) }

// navRail is a [NavDrawer]'s rail: the places Rail names, each an icon in a pill over its label, under the drawer's
// ☰. A pill marks the chosen place.
type navRail struct {
	Control
	d *NavDrawer
	// places are the list's rows the rail shows, by their place in the list, from the last layout.
	places []int
	// cursor is the place the focus ring is on, and ring where it is drawn, gliding between places. pill glides to
	// the chosen place, and pillOn fades it in and out where the chosen row is not on the rail.
	cursor       int
	ring, pill   *anim.Float
	pillOn, hotV *anim.Float
	hot          int
	click        Clicker
	labels       []laidText
	// word is the width of the labels' widest word, measured for wordOf.
	word   float32
	wordOf railWords
	size   geom.Size
	th     *theme.Live
	laid   bool
}

func newNavRail(d *NavDrawer) *navRail {
	r := &navRail{Control: newControl(), d: d, hot: -1, ring: anim.NewFloat(0), pill: anim.NewFloat(0),
		pillOn: anim.NewFloat(0), hotV: anim.NewFloat(0)}
	r.Add(r.ring, r.pill, r.pillOn, r.hotV)
	return r
}

// chosen is the place on the rail of the list's chosen row, or -1.
func (r *navRail) chosen() int { return slices.Index(r.places, r.d.nav.Selected()) }

// top is how far down the rail its places start: under the ☰.
func (r *navRail) top(th *theme.Live) float32 {
	return 2*BarPadding.Get(th) + NavDrawerButton.Get(th)
}

// labelStyle is the style a place's label is set in: centred, on two lines at most.
func (r *navRail) labelStyle(f gunim.Frame) text.Style {
	st := f.TextStyle(BarLabelSize.Get(f.Theme))
	st.Align, st.MaxLines = text.AlignCenter, 2
	return st
}

// railWords is the labels, face and style the widest word of a rail's labels was measured for.
type railWords struct {
	face   *text.Face
	labels string
	style  text.Style
}

// width is the rail's width: [NavDrawerRailWidth], or wider where large text would break a word of a label in the
// middle, so that each label breaks only between words.
func (r *navRail) width(f gunim.Frame) float32 {
	th := f.Theme
	face, st := faceIn(Font, th), r.labelStyle(f)
	items := r.d.nav.Items()
	var b strings.Builder
	for _, k := range r.d.Rail {
		if i := slices.IndexFunc(items, func(it NavItem) bool { return it.Key == k && k != "" }); i >= 0 {
			b.WriteString(items[i].Label)
			b.WriteByte('\n')
		}
	}
	if key := (railWords{face, b.String(), st}); key != r.wordOf {
		words := strings.Fields(key.labels)
		r.word = 0
		for _, i := range widest(face, len(words), 8, func(i int) string { return words[i] }) {
			r.word = max(r.word, face.ShapeStyle(words[i], st).Advance)
		}
		r.wordOf = key
	}
	return max(NavDrawerRailWidth.Get(th), float32(math.Ceil(float64(r.word)))+1+2*BarLabelGap.Get(th))
}

// slot is place i's box, its height from its label.
func (r *navRail) slot(i float32, th *theme.Live) geom.Rect {
	h := r.placeHeight(th)
	return geom.Rc(0, r.top(th)+i*h, r.size.W, h)
}

// placeHeight is a place's height: its pill and two lines of its label at most, with room above and below.
func (r *navRail) placeHeight(th *theme.Live) float32 {
	h := float32(0)
	for i := range r.labels {
		h = max(h, r.labels[i].p.Size.H)
	}
	return 2*BarPadding.Get(th) + BarPillHeight.Get(th) + BarLabelGap.Get(th) + h
}

// at returns the place at p, or -1.
func (r *navRail) at(p geom.Point, th *theme.Live) int {
	for i := range r.places {
		if r.slot(float32(i), th).Contains(p) {
			return i
		}
	}
	return -1
}

// Layout implements [gunim.Node]: the places, found by the keys Rail names, and their labels.
func (r *navRail) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	th := f.Theme
	r.follow(th)
	r.size, r.th = c.Max, th
	items := r.d.nav.Items()
	r.places = r.places[:0]
	for _, k := range r.d.Rail {
		if i := slices.IndexFunc(items, func(it NavItem) bool { return it.Key == k && k != "" }); i >= 0 {
			r.places = append(r.places, i)
		}
	}
	if len(r.labels) != len(r.places) {
		r.labels = make([]laidText, len(r.places))
	}
	st := r.labelStyle(f)
	room := max(r.size.W-2*BarLabelGap.Get(th), 1)
	for n, i := range r.places {
		r.labels[n].layout(faceIn(Font, th), items[i].Label, st, room)
	}
	r.cursor = min(max(r.cursor, 0), max(len(r.places)-1, 0))
	chosen := r.chosen()
	if !r.laid {
		r.laid = true
		r.pill.Jump(float32(max(chosen, 0)))
		r.pillOn.Jump(anim.OnOff(chosen >= 0))
		r.ring.Jump(float32(r.cursor))
	} else {
		if chosen >= 0 && r.pill.Target() != float32(chosen) {
			if r.pillOn.Value() < 0.01 {
				r.pill.Jump(float32(chosen))
			} else {
				r.pill.Animate(float32(chosen), Settle.Get(th))
			}
		}
		if on := anim.OnOff(chosen >= 0); r.pillOn.Target() != on {
			r.pillOn.Animate(on, Quick.Get(th))
		}
	}
	return r.size
}

// Handle implements [gunim.Handler]: a tap or a click goes to a place; the arrow keys move the focus ring, and
// Enter or Space goes to its place.
func (r *navRail) Handle(e input.Event, u *gunim.UI) bool {
	r.showTip(e, u, r)
	th := u.Theme()
	if r.Disabled {
		return r.handleDisabled(e, u, nil)
	}
	n := len(r.places)
	switch e := e.(type) {
	case input.PointerEnter:
		r.setHot(r.at(e.Pos, th), th)
		return false
	case input.PointerMove:
		r.setHot(r.at(e.Pos, th), th)
		return false
	case input.PointerLeave:
		r.setHot(-1, th)
		return false
	case input.PointerDown:
		if e.Button != input.ButtonPrimary {
			return false
		}
		i := r.at(e.Pos, th)
		r.click.Press(e, i)
		if e.Touch && i >= 0 {
			r.setHot(i, th)
			r.hotV.Jump(1)
		}
	case input.PointerUp:
		i := r.at(e.Pos, th)
		if e.Touch {
			r.setHot(-1, th)
		}
		if r.click.Release(e, i) && i >= 0 {
			r.choose(i, u)
		}
	case input.KeyPress:
		if e.Mods.Has(input.ModControl) || e.Mods.Has(input.ModAlt) || e.Mods.Has(input.ModSuper) || n == 0 {
			return false
		}
		switch e.Key {
		case input.KeyUp:
			r.moveCursor(r.cursor-1, u)
		case input.KeyDown:
			r.moveCursor(r.cursor+1, u)
		case input.KeyHome:
			r.moveCursor(0, u)
		case input.KeyEnd:
			r.moveCursor(n-1, u)
		case input.KeyEnter, input.KeyKPEnter, input.KeySpace:
			if act, _ := r.keys.Follow(e, true); act {
				r.choose(r.cursor, u)
			}
		default:
			return false
		}
	case input.KeyRelease:
		act, took := r.keys.Follow(e, true)
		if act {
			r.choose(r.cursor, u)
		}
		if !took {
			return false
		}
	case input.FocusGained:
		r.ring.Jump(float32(r.cursor))
	default:
		r.keys.Follow(e, true)
		if !r.ringFollows(e, th) {
			return false
		}
	}
	u.Invalidate()
	return true
}

// choose goes to place i for the user, as a tap on the list's row would.
func (r *navRail) choose(i int, u *gunim.UI) {
	r.keys.Drop()
	if i < 0 || i >= len(r.places) {
		return
	}
	r.moveCursor(i, u)
	r.d.nav.choose(r.places[i], u)
}

// moveCursor puts the focus ring on place i.
func (r *navRail) moveCursor(i int, u *gunim.UI) {
	if len(r.places) == 0 {
		return
	}
	r.cursor = min(max(i, 0), len(r.places)-1)
	r.ring.Animate(float32(r.cursor), Quick.Get(u.Theme()))
	u.Invalidate()
}

// setHot lights place i under the pointer, or none for -1.
func (r *navRail) setHot(i int, th *theme.Live) {
	if i == r.hot {
		return
	}
	r.hot = i
	r.hotV.Jump(0)
	if i >= 0 {
		r.hotV.Animate(1, Quick.Get(th))
	}
}

// Step implements [anim.Stepper].
func (r *navRail) Step(dt time.Duration) bool { return r.Group.Step(dt) }

// Paint implements [gunim.Node]: the ground and its line, the pill, and each place.
func (r *navRail) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	th := f.Theme
	defer r.faint(p, box)()
	p.RRect(geom.Rect{Max: box.Point()}, 0, paint.Solid(MenubarFill.Get(th)))
	p.RRect(geom.Rc(box.W-devicePixels(p, 1), 0, devicePixels(p, 1), box.H), 0, paint.Solid(MenuBorder.Get(th)))
	if len(r.places) == 0 {
		return
	}
	items := r.d.nav.Items()
	if on := clamp01(r.pillOn.Value()); on > 0.01 {
		pill := pillRect(r.slot(r.pill.Value(), th), th)
		p.RRect(pill, pill.Size().H/2, paint.Solid(paint.Faded(NavSelected.Get(th), on)))
	}
	chosen := r.chosen()
	mark := colorOr(NavSelectedInk, Accent, th)
	for n, i := range r.places {
		it := items[i]
		slot := r.slot(float32(n), th)
		pill := pillRect(slot, th)
		if n == r.hot && n != chosen {
			p.RRect(pill, pill.Size().H/2, paint.Solid(paint.Faded(NavHover.Get(th), clamp01(r.hotV.Value()))))
		}
		on := float32(0)
		if n == chosen {
			on = clamp01(r.pillOn.Value())
		}
		ink := anim.Mix(anim.ColorCodec, CaptionInk.Get(th), Ink.Get(th), on)
		size := min(BarIconSize.Get(th), pill.Size().H)
		ic := geom.Rc(pill.Min.X+(pill.Size().W-size)/2, pill.Min.Y+(pill.Size().H-size)/2, size, size)
		if it.Icon != nil {
			PaintIcon(p, th, it.Icon, ic, anim.Mix(anim.ColorCodec, CaptionInk.Get(th), mark, on))
		}
		if it.words() != "" {
			d := BarDot.Get(th)
			p.DrawRRect(paint.RRectOp{Rect: geom.Rc(ic.Max.X-d/2, ic.Min.Y, d, d), Radius: d / 2,
				Fill:   paint.Solid(colorOr(BarBadgeFill, ButtonDangerFill, th)),
				Shadow: paint.Shadow{Spread: BarBadgeRing.Get(th), Color: MenubarFill.Get(th), Outside: true}})
		}
		label := r.labels[n].p
		label.Paint(p, geom.Pt(slot.Min.X+(slot.Size().W-label.Size.W)/2, pill.Max.Y+BarLabelGap.Get(th)), ink)
	}
	ring := pillRect(r.slot(r.ring.Value(), th), th)
	r.paintRing(p, ring, ring.Size().H/2, th)
}

// Access implements [gunim.Accessible]: a list of the rail's places, the chosen one selected.
func (r *navRail) Access() access.Info {
	info := access.Info{Role: access.RoleList, Name: r.accessName(r.d.Label), State: r.accessState()}
	if r.cursor < len(r.places) {
		info.Active = r.cursor + 1
	}
	items := r.d.nav.Items()
	chosen := r.chosen()
	for n, i := range r.places {
		it := items[i]
		part := access.Info{Role: access.RoleListItem, Name: it.Label, State: r.accessState(), Key: partKey(it.Key, i),
			Actions: []string{access.ActionPress}}
		if r.th != nil {
			part.Bounds = r.slot(float32(n), r.th)
		}
		if w := it.words(); w != "" {
			part.Description = w
			if it.BadgeLabel != "" {
				part.Description = it.BadgeLabel
			}
		}
		if n == chosen {
			part.State |= access.StateSelected
		}
		info.Parts = append(info.Parts, part)
	}
	return r.accessHeld(info)
}

// AccessAct implements [gunim.AccessActor]: pressing a place goes there.
func (r *navRail) AccessAct(q access.Request, u *gunim.UI) bool {
	if q.Action != access.ActionPress || q.Part < 0 || q.Part >= len(r.places) || r.Disabled {
		return false
	}
	r.choose(q.Part, u)
	return true
}

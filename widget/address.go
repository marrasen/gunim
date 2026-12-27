package widget

import (
	"image/color"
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

// Theme tokens for an [AddressBar].
var (
	// AddressHeight is the bar's height.
	AddressHeight = theme.TextRow("address.height", 34)
	// AddressCrumbInk colours the places before the last, and AddressChevron the chevrons between them.
	AddressCrumbInk = theme.Foreground("address.crumb", color.NRGBA{R: 0x8a, G: 0x93, B: 0xa6, A: 0xff})
	AddressChevron  = theme.Foreground("address.chevron", color.NRGBA{R: 0x6b, G: 0x72, B: 0x80, A: 0xff})
)

// An AddressLead names where an [AddressBar]'s path is, before its places: the machine a file manager shows, say.
// It stays at the bar's start while the places scroll.
type AddressLead struct {
	Name    string
	Icon    *icon.Icon
	Tooltip string
}

// A Crumb is one place along an [AddressBar]'s path, or a [Crumbs] row: the name it shows and the path it goes to.
type Crumb struct {
	Name, Path string
	// Icon, where set, shows before the name, as a house on the first place. With IconOnly it shows in place of the
	// name, which still names the place to a screen reader. A [Crumbs] row's Home takes the place of the first place's
	// icon.
	Icon     *icon.Icon
	IconOnly bool
}

// AddressBar shows a path as the places along it, as a file manager's address bar does. A click on a place goes
// there, and a click beside them, or [AddressBar.Edit], turns the bar into a field holding the path. Tab visits the
// places as one stop, and the arrow keys, Home and End move between them.
type AddressBar struct {
	anim.Group
	// OnGo runs on the UI goroutine with the path of a place picked, or of the path typed in and entered; a non-nil
	// result is sent as the bar's intent.
	OnGo func(path string, u *gunim.UI) gunim.Intent
	// OnDone runs as the field gives the bar back to the places from the keyboard, with Enter or Escape, such as to
	// hand the keyboard to what the bar shows. A non-nil result is sent as the bar's intent.
	OnDone func(u *gunim.UI) gunim.Intent
	// OnLead runs on the UI goroutine as the lead is clicked; a non-nil result is sent as the bar's intent.
	OnLead func(u *gunim.UI) gunim.Intent

	crumbs *crumbBar
	themed gunim.Node
	field  *addressField
	path   string
	mix    *anim.Float
}

// NewAddressBar returns an empty address bar.
func NewAddressBar() *AddressBar {
	a := &AddressBar{mix: anim.NewFloat(0)}
	a.Add(a.mix)
	a.crumbs = newCrumbBar()
	a.crumbs.ground, a.crumbs.name = true, "Path"
	a.crumbs.ink, a.crumbs.lastInk, a.crumbs.chevron = AddressCrumbInk, Ink, AddressChevron
	a.crumbs.pick = func(_ int, n *crumb, u *gunim.UI) {
		switch {
		case n.last:
			a.Edit(u)
		case a.OnGo != nil:
			send(u, a, a.OnGo(n.path, u))
		}
	}
	a.crumbs.beside = a.Edit
	lead := a.crumbs.lead
	lead.Ghost, lead.KeepFocus, lead.Ink, lead.Disabled = true, true, Accent, true
	lead.OnClick = func(u *gunim.UI) gunim.Intent {
		if a.OnLead != nil {
			send(u, a, a.OnLead(u))
		}
		return nil
	}
	a.themed = NewThemed(a.crumbs, crumbTheme)
	a.field = &addressField{TextField: NewTextField(), a: a}
	return a
}

// SetPath shows the path full as the places along it, cs. The places both paths share stay, and the rest leave and
// arrive.
func (a *AddressBar) SetPath(full string, cs []Crumb, u *gunim.UI) {
	a.path = full
	a.crumbs.set(cs, u)
}

// SetLead shows l before the places, or nothing there when its Name is empty.
func (a *AddressBar) SetLead(l AddressLead, u *gunim.UI) {
	b := a.crumbs.lead
	if b.Label == l.Name && b.Icon == l.Icon && b.Tooltip == l.Tooltip {
		return
	}
	b.Label, b.Icon, b.Tooltip, b.Disabled = l.Name, l.Icon, l.Tooltip, l.Name == ""
	if u != nil {
		u.Invalidate()
	}
}

// Edit turns the places into a field holding the path, all selected, with the keyboard.
func (a *AddressBar) Edit(u *gunim.UI) {
	a.field.SetText(a.path, u)
	a.field.Select(0, len([]rune(a.path)))
	a.show(true, u)
	u.Focus(a.field)
}

// Text returns what the field holds, while the bar edits the path.
func (a *AddressBar) Text() string { return a.field.Text() }

// An AddressPlace is one place an [AddressBar] shows, as [AddressBar.Places] reports it.
type AddressPlace struct {
	Name, Path string
	// Last says it is the path's end, the place showing.
	Last bool
	// Rect is where its button is, in the window's space, and Focused says the button has the keyboard.
	Rect    geom.Rect
	Focused bool
}

// Places returns the places the bar shows, first to last, such as to find the one under a drop.
func (a *AddressBar) Places(u *gunim.UI) []AddressPlace {
	out := make([]AddressPlace, 0, len(a.crumbs.crumbs))
	for _, c := range a.crumbs.crumbs {
		pl := AddressPlace{Name: c.btn.Label, Path: c.path, Last: c.last, Focused: u.Focused() == gunim.Node(c.btn)}
		if r, ok := u.Bounds(c); ok {
			pl.Rect = geom.Rc(r.Min.X, r.Min.Y, c.pill, r.Size().H)
		}
		out = append(out, pl)
	}
	return out
}

// Editing reports whether the bar shows the field.
func (a *AddressBar) Editing() bool { return a.mix.Target() > 0.5 }

// show crossfades to the field, or back to the places.
func (a *AddressBar) show(editing bool, u *gunim.UI) {
	a.mix.Animate(map[bool]float32{false: 0, true: 1}[editing], Quick.Get(u.Theme()))
	u.Invalidate()
}

// stopEdit turns the field back into the places, and runs OnDone when the keyboard asked.
func (a *AddressBar) stopEdit(u *gunim.UI, done bool) {
	a.show(false, u)
	if done && a.OnDone != nil {
		send(u, a, a.OnDone(u))
	}
}

// Children implements [gunim.Composite].
func (a *AddressBar) Children() []gunim.Node {
	return []gunim.Node{a.themed, a.field}
}

// Layout implements [gunim.Node].
func (a *AddressBar) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	size := c.Constrain(geom.Sz(c.Max.W, AddressHeight.Get(f.Theme)))
	for k := range kids.All {
		k.Layout(gunim.Tight(size))
		k.Place(geom.Point{})
	}
	return size
}

// Paint implements [gunim.Node]. Only the side showing is painted at rest, so only it takes the pointer.
func (a *AddressBar) Paint(p *paint.Painter, _ gunim.Frame, box geom.Size, kids gunim.Children) {
	t := min(max(a.mix.Value(), 0), 1)
	r := geom.Rect{Max: box.Point()}
	if t < 0.999 {
		func() {
			defer p.Layer(paint.LayerOpts{Bounds: r, Opacity: 1 - t})()
			kids.Of(a.themed).Paint(p)
		}()
	}
	if t > 0.001 {
		defer p.Layer(paint.LayerOpts{Bounds: r.Inset(geom.Uniform(-4)), Opacity: t})()
		kids.Of(a.field).Paint(p)
	}
}

// addressField is the field that edits the path: Enter goes there, and Escape or a click elsewhere turns it back
// into the places.
type addressField struct {
	*TextField
	a *AddressBar
}

// TakesEscape implements [gunim.EscapeTaker]: while Escape ends the edit.
func (f *addressField) TakesEscape(*gunim.UI) bool { return f.a.Editing() }

// Handle implements [gunim.Handler].
func (f *addressField) Handle(e input.Event, u *gunim.UI) bool {
	switch e := e.(type) {
	case input.KeyPress:
		switch e.Key {
		case input.KeyEscape:
			f.a.stopEdit(u, true)
			return true
		case input.KeyEnter, input.KeyKPEnter:
			if f.a.OnGo != nil {
				send(u, f.a, f.a.OnGo(f.Text(), u))
			}
			f.a.stopEdit(u, true)
			return true
		default:
		}
	case input.FocusLost:
		f.TextField.Handle(e, u)
		f.a.show(false, u)
		return true
	}
	return f.TextField.Handle(e, u)
}

// crumbBar shows the lead and the places along the path, with the last one at the right edge when they do not all
// fit. The places slide along to bring the one with the keyboard into view, and with the wheel or a finger, and fade
// where more lie past an edge. A name too long for the bar ends in an ellipsis. An [AddressBar] and [Crumbs] each
// hold one.
type crumbBar struct {
	anim.Group
	lead   *Button
	crumbs []*crumb
	// gone are places taken away, for the next layout to take out of the tree.
	gone []*crumb
	// built are the places this layout brought into the tree.
	built builtKids
	// pick runs as the button of n, the i'th place, is pressed, and beside, where set, as a press beside the places
	// is let go.
	pick   func(i int, n *crumb, u *gunim.UI)
	beside func(u *gunim.UI)
	// ground fills the bar as a field is filled, and tall stretches each place's button to the bar's height. ink
	// colours the places before the last, lastInk the last, and name names the bar to a screen reader.
	ground, tall          bool
	ink, lastInk, chevron theme.Token[color.NRGBA]
	// lastFill, where set, fills a pill behind the last place, pillInset in from the bar's top and foot.
	lastFill  theme.Token[color.NRGBA]
	pillInset theme.Token[float32]
	name      string
	home      *icon.Icon
	// here makes the last place the one that shows, which takes no press and reads as the current place: a press on
	// it would go where the bar already is.
	here bool
	// from is where the places start, past the lead, at the last layout.
	from float32
	ring *anim.Float
	// shift is how far right of the last one at the right edge the places sit, to show the one with the keyboard;
	// most is how far they can go, and size the bar's size, at the last layout.
	shift *anim.Float
	most  float32
	size  geom.Size
	click Clicker
}

func newCrumbBar() *crumbBar {
	c := &crumbBar{ring: anim.NewFloat(0), shift: anim.NewFloat(0), lead: NewButton("")}
	c.Add(c.ring, c.shift)
	return c
}

func (c *crumbBar) set(cs []Crumb, u *gunim.UI) {
	keep := 0
	for keep < len(cs) && keep < len(c.crumbs) && c.crumbs[keep].path == cs[keep].Path {
		keep++
	}
	// The tree follows at the next layout: the places that went leave it, and the new ones arrive. Before the bar is
	// mounted, it mounts the places it holds then.
	// A place kept takes the new name, as a folder renamed; places with no path are kept by their place alone.
	for i, n := range c.crumbs[:keep] {
		n.btn.Label = cs[i].Name
		n.icon, n.iconOnly = cs[i].Icon, cs[i].IconOnly
	}
	c.gone = append(c.gone, c.crumbs[keep:]...)
	c.crumbs = c.crumbs[:keep]
	for i := keep; i < len(cs); i++ {
		c.crumbs = append(c.crumbs, newCrumb(cs[i], c))
	}
	for i, n := range c.crumbs {
		n.setLast(i == len(c.crumbs)-1, u)
		n.setIcon(i == 0 && c.home != nil)
	}
	if u == nil {
		c.shift.Jump(0)
		return
	}
	c.shift.Animate(0, Settle.Get(u.Theme()))
	u.Invalidate()
}

// keep brings the tree in line with the places: those that went leave it, and the new ones arrive, in order after
// those that stay. Without a UI, as a bar painted alone, the tree stays as it was.
func (c *crumbBar) keep(u *gunim.UI, kids gunim.Children) {
	c.built.reset()
	if u == nil {
		return
	}
	for _, n := range c.gone {
		if !slices.Contains(c.crumbs, n) {
			kids.Drop(n)
		}
	}
	c.gone = c.gone[:0]
	for _, n := range c.crumbs {
		if kids.Of(n).Node() == nil {
			c.built.build(kids, n)
		}
	}
}

// Children implements [gunim.Composite]: the lead, and the places set before the bar was mounted, which arrive with
// it.
func (c *crumbBar) Children() []gunim.Node {
	out := make([]gunim.Node, 0, len(c.crumbs)+1)
	out = append(out, c.lead)
	for _, n := range c.crumbs {
		out = append(out, n)
	}
	return out
}

// leadGap is the room between the lead and the places, where a line parts them.
const leadGap = 9

// crumbEdge is the room the places keep from either end of the bar.
const crumbEdge = 8

// Reveal implements [gunim.Revealer]: the places slide to bring r, a place given the keyboard, into view.
func (c *crumbBar) Reveal(r geom.Rect, u *gunim.UI) {
	to := c.shift.Value()
	switch {
	case r.Min.X < c.from+crumbEdge:
		to += c.from + crumbEdge - r.Min.X
	case r.Max.X > c.size.W-crumbEdge:
		to -= r.Max.X - (c.size.W - crumbEdge)
	default:
		return
	}
	c.shift.Animate(min(max(to, 0), c.most), Settle.Get(u.Theme()))
	u.Invalidate()
}

// TabGroup implements [gunim.TabGroup]: the places are one stop for Tab.
func (c *crumbBar) TabGroup() {}

// Layout implements [gunim.Node].
func (c *crumbBar) Layout(cs gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	c.keep(f.UI(), kids)
	size := cs.Max
	c.size = size
	// The lead takes up to a third of the bar, and the places start past it.
	c.from = 0
	if lead := kids.Of(c.lead); c.lead.Label == "" {
		lead.Layout(gunim.Tight(geom.Size{}))
		lead.Place(geom.Point{})
	} else {
		s := lead.Layout(gunim.Loose(geom.Sz(max(size.W/3, 1), size.H)))
		lead.Place(geom.Pt(crumbEdge/2, (size.H-s.H)/2))
		c.from = crumbEdge/2 + s.W + leadGap
	}
	// Each place fits in the bar, its name cut short where it is longer.
	room := gunim.Loose(geom.Sz(max(size.W-c.from-2*crumbEdge, 1), size.H))
	total := float32(0)
	for k := range c.built.all(kids) {
		if k.Node() == gunim.Node(c.lead) || k.Presence() == gunim.Exiting {
			continue
		}
		total += k.Layout(room).W
	}
	// When the places overflow, the last ones show, unless the keyboard or
	// the wheel has slid them along to show an earlier one.
	x := c.from + min(float32(crumbEdge), size.W-c.from-total-crumbEdge)
	c.most = c.from + crumbEdge - x
	x += min(max(c.shift.Value(), 0), c.most)
	for k := range c.built.all(kids) {
		if k.Node() == gunim.Node(c.lead) {
			continue
		}
		s := k.Layout(room)
		cr, _ := k.Node().(*crumb)
		if k.Presence() == gunim.Exiting {
			if cr != nil {
				k.Place(geom.Pt(cr.x, (size.H-s.H)/2))
			}
			continue
		}
		if cr != nil {
			cr.x = x
		}
		k.Place(geom.Pt(x, (size.H-s.H)/2))
		x += s.W
	}
	return size
}

// Paint implements [gunim.Node].
func (c *crumbBar) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	th := f.Theme
	r := geom.Rect{Max: box.Point()}
	radius := FieldRadius.Get(th)
	if c.ground {
		p.RRect(r, radius, paint.Solid(FieldFill.Get(th)))
	}
	if c.lead.Label != "" {
		kids.Of(c.lead).Paint(p)
		x := c.from - leadGap/2
		p.RRect(geom.Rc(x, box.H/4, 1, box.H/2), 0, paint.Solid(FieldBorder.Get(th)))
	}
	func() {
		// The places fade where more of them lie past an edge.
		places := geom.Rc(c.from, 0, box.W-c.from, box.H)
		at, fade := min(max(c.shift.Value(), 0), c.most), ScrollFade.Get(th)
		defer p.Layer(paint.LayerOpts{Bounds: places, Opacity: 1, Clip: true, Radius: radius,
			Fade: geom.Insets{Left: fadeFor(c.most-at, fade), Right: fadeFor(at, fade)}})()
		for k := range kids.All {
			if k.Node() != gunim.Node(c.lead) {
				k.Paint(p)
			}
		}
	}()
	GroupRing(p, r, radius, c.ring.Value(), th)
}

// ScrollsAlong implements [gunim.WheelScroller]: true for the wheel turned either way while the places are wider
// than the bar.
func (c *crumbBar) ScrollsAlong(delta geom.Point) bool { return delta != geom.Point{} && c.most > 0 }

// Handle implements [gunim.Handler]: the ring follows the keyboard, a press beside the places edits the path, and
// the arrow keys, Home and End move between the places.
func (c *crumbBar) Handle(e input.Event, u *gunim.UI) bool {
	switch e := e.(type) {
	case input.FocusRing:
		c.ring.Animate(ringTo(e), RingFade.Get(u.Theme()))
		return true
	case input.PointerDown:
		if e.Button != input.ButtonPrimary {
			return false
		}
		c.click.Press(e, over(e.Pos, c.size))
		return true
	case input.PointerUp:
		// A click beside the places, pressed and let go there, edits the path.
		if c.click.Release(e, over(e.Pos, c.size)) && c.beside != nil {
			c.beside(u)
		}
		return e.Button == input.ButtonPrimary
	case input.Scroll:
		// A wheel turns either way along the places, which overflow; a finger drags them only with a move mostly
		// sideways, and leaves one up or down to the page round them.
		d := e.Delta.X
		switch {
		case e.Touch && abs32(e.Delta.X) <= abs32(e.Delta.Y):
			return false
		case d == 0:
			d = e.Delta.Y
		}
		to := min(max(c.shift.Target()+d, 0), c.most)
		if c.most <= 0 || to == c.shift.Target() {
			return false
		}
		if e.Touch {
			// A finger's scroll moves the places with the finger, on this frame.
			c.shift.Jump(to)
		} else {
			c.shift.Animate(to, Quick.Get(u.Theme()))
		}
		u.Invalidate()
		return true
	case input.KeyPress:
		if e.Mods != 0 {
			return false
		}
		switch e.Key {
		case input.KeyLeft, input.KeyRight:
			u.FocusWithin(c, e.Key == input.KeyRight)
			return true
		case input.KeyHome, input.KeyEnd:
			for u.FocusWithin(c, e.Key == input.KeyEnd) {
			}
			return true
		default:
		}
	}
	return false
}

// Cursor implements [gunim.CursorShaper]: a text cursor where a press beside the places edits the path.
func (c *crumbBar) Cursor(geom.Point) input.Cursor {
	if c.beside == nil {
		return input.CursorArrow
	}
	return input.CursorText
}

// Access implements [gunim.Accessible]: the places along the path.
func (c *crumbBar) Access() access.Info { return access.Info{Role: access.RoleGroup, Name: c.name} }

// crumbTheme sizes the places' buttons to fit the bar.
var crumbTheme = theme.Make("address.crumbs",
	theme.Set(ButtonHeight, 26),
	theme.Set(ButtonPadding, 6),
	theme.Set(ButtonRadius, 6),
)

// crumb is one place along the path: a button that goes there, and a chevron after all but the last. The last one's
// button edits the path.
type crumb struct {
	anim.Group
	path string
	last bool
	btn  *Button
	// icon is the place's own icon, shown before its name, or in place of it where iconOnly is set.
	icon     *icon.Icon
	iconOnly bool
	// x is where the crumb was placed, and pill its button's width, at the last layout.
	x, pill float32
	in      *anim.Float
	sep     text.Run
	size    float32
	bar     *crumbBar
}

func newCrumb(c Crumb, bar *crumbBar) *crumb {
	n := &crumb{path: c.Path, btn: NewButton(c.Name), in: anim.NewFloat(0), bar: bar, icon: c.Icon, iconOnly: c.IconOnly}
	n.Add(n.in)
	n.btn.Ghost, n.btn.KeepFocus = true, true
	n.btn.OnClick = func(u *gunim.UI) gunim.Intent {
		if i := slices.Index(bar.crumbs, n); i >= 0 && bar.pick != nil {
			bar.pick(i, n, u)
		}
		return nil
	}
	return n
}

// setLast makes the crumb the last, the place showing, or one before it. On a bar whose last place is where it is,
// the last takes no press.
func (n *crumb) setLast(last bool, u *gunim.UI) {
	n.last = last
	n.btn.setStill(last && n.bar.here, u)
	n.btn.Ink = n.bar.lastInk
	if !last {
		n.btn.Ink = n.bar.ink
	}
}

// setIcon shows the bar's home icon in place of the crumb's name, which still names it to a screen reader, where home
// is set, and else the crumb's own icon before its name, or in place of it, or the name alone.
func (n *crumb) setIcon(home bool) {
	switch {
	case home:
		n.btn.Icon, n.btn.IconInk = n.bar.home, n.btn.Ink
		n.btn.SetLabelFolded(true, nil)
	case n.icon != nil:
		n.btn.Icon, n.btn.IconInk = n.icon, n.btn.Ink
		n.btn.SetLabelFolded(n.iconOnly, nil)
	case n.btn.Icon != nil:
		n.btn.Icon = nil
		n.btn.SetLabelFolded(false, nil)
	}
}

// Children implements [gunim.Composite].
func (n *crumb) Children() []gunim.Node { return []gunim.Node{n.btn} }

// Transition implements [gunim.Transitioner]: a crumb slides in from the left and fades up, and fades as it leaves.
func (n *crumb) Transition(p gunim.Presence, f gunim.Frame) bool {
	switch p {
	case gunim.Entering:
		n.in.Animate(1, Bounce.Get(f.Theme))
	case gunim.Exiting:
		n.in.Animate(0, Quick.Get(f.Theme))
	case gunim.Present:
	}
	return !n.in.Active()
}

// Layout implements [gunim.Node].
func (n *crumb) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	if n.btn.still {
		n.btn.about = CrumbsHere.Get(f.Theme)
	}
	if size := TextSize.Get(f.Theme); n.size != size || len(n.sep.Glyphs) == 0 {
		n.size, n.sep = size, text.Default().Shape("›", size)
	}
	kid := kids.At(0)
	sep := float32(0)
	if !n.last {
		sep = n.sep.Advance + 8
	}
	room := c.Max
	if room.W > 0 {
		room.W = max(room.W-sep, 1)
	}
	in := gunim.Loose(room)
	if n.bar.tall {
		in.Min.H = room.H
	}
	s := kid.Layout(in)
	kid.Place(geom.Point{})
	n.pill = s.W
	w := s.W + sep
	return c.Constrain(geom.Sz(w, s.H))
}

// Paint implements [gunim.Node].
func (n *crumb) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	t := min(max(n.in.Value(), 0), 1)
	if t <= 0.001 {
		return
	}
	defer p.Layer(paint.LayerOpts{Bounds: geom.Rect{Max: box.Point()}.Inset(geom.Uniform(-4)), Opacity: t})()
	defer p.Push(paint.Translate(geom.Pt(-10*(1-t), 0)))()
	if n.last && n.bar.lastFill.Key() != "" {
		th := f.Theme
		in := min(n.bar.pillInset.Get(th), box.H/4)
		h := box.H - 2*in
		p.RRect(geom.Rc(0, in, n.pill, h), min(ButtonRadius.Get(th), h/2), paint.Solid(n.bar.lastFill.Get(th)))
	}
	kids.At(0).Paint(p)
	if !n.last {
		n.sep.Paint(p, geom.Pt(n.pill+4, (box.H-n.sep.Height())/2), n.bar.chevron.Get(f.Theme))
	}
}

// Cursor implements [gunim.CursorShaper].
func (n *crumb) Cursor(p geom.Point) input.Cursor {
	if n.bar.beside == nil {
		if p.X > n.pill || n.btn.still {
			return input.CursorArrow
		}
		return input.CursorHand
	}
	if p.X > n.pill || n.last {
		return input.CursorText
	}
	return input.CursorHand
}

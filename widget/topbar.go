package widget

import (
	"image/color"
	"slices"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// TopBar tokens.
var (
	// TopBarHeight is the least height of the bar's row, which grows where large text makes the title taller.
	TopBarHeight = theme.Length("topbar.height", 64)
	// TopBarPadding is the room between the bar's ends and the buttons at them, and TopBarTitleGap the room before
	// the title: after the lead button, or after TopBarPadding where there is none.
	TopBarPadding  = theme.Length("topbar.padding", 4)
	TopBarTitleGap = theme.Length("topbar.title.gap", 12)
	// TopBarButton is the square each button takes, the lead, the actions and the menu of more, and TopBarIcon the
	// icon in it.
	TopBarButton = theme.Length("topbar.button", 48)
	TopBarIcon   = theme.Length("topbar.icon", 24)
	// TopBarTitleFont and TopBarTitleSize set the title. Unset, the font is [BoldFont], or [Font] where a theme sets
	// Font and leaves BoldFont.
	TopBarTitleFont = theme.Choice[*text.Face]("topbar.title.font", nil)
	TopBarTitleSize = theme.FontSize("topbar.title.size", 18)
	// TopBarTitleRoom is the room the actions leave the title before they fold into the menu, in ems of the title:
	// under large text they fold sooner.
	TopBarTitleRoom = theme.Number("topbar.title.room", 6)
	// TopBarFill is the bar's ground, and TopBarLifted its ground once the page under it has scrolled, with a
	// hairline in TopBarEdge along its foot. Where a theme leaves them unset, the ground is the window's
	// [Background], lifted it is [MenubarFill], as a [BottomBar]'s, and the edge is [DividerInk].
	TopBarFill   = theme.Color("topbar.fill", color.NRGBA{R: 0x10, G: 0x12, B: 0x16, A: 0xff})
	TopBarLifted = theme.Color("topbar.lifted", color.NRGBA{R: 0x17, G: 0x1a, B: 0x22, A: 0xff})
	TopBarEdge   = theme.Color("topbar.edge", color.NRGBA{R: 0x3a, G: 0x40, B: 0x50, A: 0xff})
	// TopBarShadow is the shadow a lifted bar casts down over the page: none, unless a theme casts one.
	TopBarShadow = theme.Choice("topbar.shadow", paint.Shadow{})
	// TopBarTint is the ground of a tinted bar, as for a selection, and TopBarTintInk its title and icons.
	TopBarTint    = theme.Color("topbar.tint", color.NRGBA{R: 0x1f, G: 0x2b, B: 0x44, A: 0xff})
	TopBarTintInk = theme.Foreground("topbar.tint.ink", color.NRGBA{R: 0xa9, G: 0xc7, B: 0xff, A: 0xff})
	// TopBarMenuName, TopBarBackName and TopBarCloseName name the lead button for its tooltip and a screen reader,
	// and TopBarMoreName the button that opens the actions folded into a menu.
	TopBarMenuName  = theme.Choice("topbar.menu", "Open navigation")
	TopBarBackName  = theme.Choice("topbar.back", "Back")
	TopBarCloseName = theme.Choice("topbar.close", "Close")
	TopBarMoreName  = theme.Choice("topbar.more", "More options")
)

// Lead is the button at the start of a [TopBar].
type Lead int

const (
	// LeadNone shows no button, and the title starts at the bar's edge.
	LeadNone Lead = iota
	// LeadMenu shows ☰, to open a navigation drawer.
	LeadMenu
	// LeadBack shows ←, to go back a page.
	LeadBack
	// LeadClose shows ×, to leave a mode such as a selection.
	LeadClose
)

// BarAction is one action of a [TopBar]: a button with an icon, or an item of the bar's menu where it has no room.
type BarAction struct {
	// Key names the action to OnAction, and keeps its button across SetActions.
	Key Key
	// Icon shows on the button, and beside the label in the menu.
	Icon *icon.Icon
	// Label names the button for its tooltip and a screen reader, and is the item's words in the menu.
	Label string
	// InMenu keeps the action in the menu, where it has room on the bar or not.
	InMenu bool
	// Disabled greys the action, and Why says why, as on a [Control].
	Disabled bool
	Why      string
}

// TopBar is a bar along the top of a page: a lead button at its start, such as ☰ or ←, a title, buttons for the
// page's actions at its end, and a row under them for any node, such as [Crumbs] or [Tabs]. Where the actions leave
// the title too little room, the last of them fold, one by one, into a menu behind ⋮ at the end, and come back as
// the room grows: a button folding fades and the buttons before it slide up. The title is cut with "…".
//
// Tinted, as for a selection, its ground glides to [TopBarTint] and its title and icons to [TopBarTintInk]. Given a
// view that scrolls with Lifts, the bar lifts once the view leaves its top: its ground glides to [TopBarLifted] and a
// hairline fades in along its foot. Its ground runs on up under the system's status bar where the bar stands right
// under it.
//
// Each button is a [IconButton], TopBarButton square, so Tab reaches the lead, then each action, then ⋮, and Enter
// or Space presses. The bar takes no Back of its own: the page's [gunim.BackTaker] decides what Back does.
type TopBar struct {
	anim.Group
	// Title shows after the lead button, and names the bar for a screen reader, which hears it as a heading.
	Title string
	// Lead is the button at the bar's start.
	Lead Lead
	// Under is a row under the bar's own, as wide as the bar and as tall as it asks, on the bar's ground.
	Under gunim.Node
	// OnLead runs on the UI goroutine as the user presses the lead button; a non-nil result is sent to the
	// application as the bar's intent.
	OnLead func(u *gunim.UI) gunim.Intent
	// OnAction runs on the UI goroutine as the user presses an action's button or picks it from the menu; a non-nil
	// result is sent to the application as the bar's intent.
	OnAction func(key Key, u *gunim.UI) gunim.Intent

	leadButton *IconButton
	actions    []BarAction
	buttons    []*IconButton
	// shown says how far each action's button shows, 0 folded into the menu and 1 on the bar.
	shown []*anim.Float
	// fresh marks the actions SetActions brought since the last layout, new or taking over another's button at its
	// place: one the bar has no room for goes straight into the menu, and never shows on the bar.
	fresh []bool
	more  *MenuButton
	moreV *anim.Float
	// folded are the actions in the menu, by their place in actions, as the menu was last filled, and items what
	// the menu was given for them.
	folded []int
	items  []menuLine
	// tint glides from 0, plain, to 1, tinted, and lift from 0, flat, to 1, lifted.
	tint, lift *anim.Float
	tinted     bool
	scroll     interface{ Offset() float32 }
	laid       bool
	built      builtKids
	// ink is the icons' colour as last handed to the buttons.
	ink       color.NRGBA
	inkOK     bool
	inkTok    theme.Token[color.NRGBA]
	titleText shapedText
	ell       fitText
	// row is the height of the bar's own row, and titleX and titleRoom where the title stands, from the last layout.
	row, titleX, titleRoom float32
	place                  windowPlace
}

// NewTopBar returns a bar titled title, with no lead button and no actions.
func NewTopBar(title string) *TopBar {
	b := &TopBar{Title: title, tint: anim.NewFloat(0), lift: anim.NewFloat(0), moreV: anim.NewFloat(0)}
	b.Add(b.tint, b.lift, b.moreV)
	b.leadButton = NewIconButton(icon.Menu, "")
	b.leadButton.OnClick = func(u *gunim.UI) gunim.Intent {
		if b.OnLead != nil {
			return b.OnLead(u)
		}
		return nil
	}
	b.more = NewMenuButton("", nil)
	b.more.Icon = icon.EllipsisVertical
	b.more.OnPick = func(i int, u *gunim.UI) gunim.Intent {
		if i < 0 || i >= len(b.folded) || b.OnAction == nil {
			return nil
		}
		return b.OnAction(b.actions[b.folded[i]].Key, u)
	}
	for _, ib := range []*Button{&b.leadButton.Button, &b.more.Button} {
		ib.IconSize = TopBarIcon
	}
	return b
}

// Actions returns a copy of the bar's actions.
func (b *TopBar) Actions() []BarAction { return slices.Clone(b.actions) }

// SetActions makes actions the bar's actions, and sends no intent. An action keeps its button by Key, so the
// keyboard stays on it, and one with no Key keeps the button of the one with no Key at its place; a new one fades in
// once the bar is laid out, and one that goes leaves.
func (b *TopBar) SetActions(actions []BarAction, u *gunim.UI) {
	old := map[Key]int{}
	for i, a := range b.actions {
		if _, seen := old[a.Key]; a.Key != "" && !seen {
			old[a.Key] = i
		}
	}
	buttons := make([]*IconButton, len(actions))
	shown := make([]*anim.Float, len(actions))
	fresh := make([]bool, len(actions))
	for i, a := range actions {
		if j, ok := old[a.Key]; ok && a.Key != "" {
			buttons[i], shown[i] = b.buttons[j], b.shown[j]
			fresh[i] = j < len(b.fresh) && b.fresh[j]
			delete(old, a.Key)
			continue
		}
		if a.Key == "" && i < len(b.actions) && b.actions[i].Key == "" {
			// An action with no key keeps the button of the one with no key at its place.
			buttons[i], shown[i] = b.buttons[i], b.shown[i]
			fresh[i] = i < len(b.fresh) && b.fresh[i] || a.Icon != b.actions[i].Icon || a.Label != b.actions[i].Label
			continue
		}
		fresh[i] = true
		buttons[i], shown[i] = b.newButton(), anim.NewFloat(0)
		if !b.laid || u == nil {
			shown[i].Jump(1)
		}
		b.Add(shown[i])
	}
	for _, j := range old {
		b.Remove(b.shown[j])
	}
	for i, a := range b.actions {
		if a.Key == "" && !slices.Contains(shown, b.shown[i]) {
			b.Remove(b.shown[i])
		}
	}
	b.actions, b.buttons, b.shown, b.fresh = slices.Clone(actions), buttons, shown, fresh
	u.Invalidate()
}

// newButton returns an action's button, which runs OnAction with the action's key.
func (b *TopBar) newButton() *IconButton {
	ib := NewIconButton(nil, "")
	ib.IconSize = TopBarIcon
	ib.OnClick = func(u *gunim.UI) gunim.Intent {
		i := slices.Index(b.buttons, ib)
		if i < 0 || b.OnAction == nil {
			return nil
		}
		return b.OnAction(b.actions[i].Key, u)
	}
	return ib
}

// Tinted reports whether the bar is tinted, or on its way there.
func (b *TopBar) Tinted() bool { return b.tinted }

// SetTinted tints the bar, as for a selection, or takes the tint away, and sends no intent. Once laid out it glides;
// before, or with a nil u, it jumps.
func (b *TopBar) SetTinted(on bool, u *gunim.UI) {
	if on == b.tinted {
		return
	}
	b.tinted = on
	if !b.laid || u == nil {
		b.tint.Jump(anim.OnOff(on))
		return
	}
	b.tint.Animate(anim.OnOff(on), Settle.Get(u.Theme()))
	u.Invalidate()
}

// Lifts has the bar lift once v, a view that scrolls such as a [Scroll], a [VirtualList] or a [Table], leaves its
// top, and settle again as it comes back. Nil stops it.
func (b *TopBar) Lifts(v interface{ Offset() float32 }) { b.scroll = v }

// Lifted reports whether the bar is lifted, or on its way there.
func (b *TopBar) Lifted() bool { return b.lift.Target() > 0.5 }

// MenuOpen reports whether the menu of the folded actions is open.
func (b *TopBar) MenuOpen() bool { return b.more.IsOpen() }

// Children implements [gunim.Composite]: the lead button, the actions' buttons, the menu's button and the row
// under, those that show.
func (b *TopBar) Children() []gunim.Node {
	var out []gunim.Node
	if b.Lead != LeadNone {
		out = append(out, b.leadButton)
	}
	for i, ib := range b.buttons {
		if b.shown[i].Value() > 0 || b.shown[i].Target() > 0 {
			out = append(out, ib)
		}
	}
	if b.moreV.Value() > 0 || b.moreV.Target() > 0 {
		out = append(out, b.more)
	}
	if b.Under != nil {
		out = append(out, b.Under)
	}
	return out
}

// Step implements [anim.Stepper].
func (b *TopBar) Step(dt time.Duration) bool { return b.Group.Step(dt) }

// fold works out how many of the actions stand on the bar in width w, and whether the menu shows: those the title's
// room leaves, in order, the menu taking a button's room where any action goes into it.
func (b *TopBar) fold(w float32, th *theme.Live) (on int, menu bool) {
	size := TopBarTitleSize.Get(th)
	run := b.titleText.shape(headFace(TopBarTitleFont, th), b.Title, size)
	titleMin := min(run.Advance, TopBarTitleRoom.Get(th)*size)
	bw := TopBarButton.Get(th)
	room := w - 2*TopBarPadding.Get(th) - 1.5*TopBarTitleGap.Get(th) - titleMin
	if b.Lead != LeadNone {
		room -= bw
	}
	bar := 0
	for _, a := range b.actions {
		if !a.InMenu {
			bar++
		}
	}
	if bar == len(b.actions) && float32(bar)*bw <= room {
		return bar, false
	}
	fits := int(max(room-bw, 0) / bw)
	return min(fits, bar), len(b.actions) > 0
}

// Layout implements [gunim.Node]: the row of buttons and the title, TopBarHeight high or as tall as the title
// needs, and the row under it.
func (b *TopBar) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	th := f.Theme
	w := c.Max.W
	if !bounded(w) {
		w = 390
	}
	size := TopBarTitleSize.Get(th)
	face := headFace(TopBarTitleFont, th)
	b.row = max(TopBarHeight.Get(th), b.titleText.shape(face, b.Title, size).Height()+2*TopBarPadding.Get(th))
	on, menu := b.fold(w, th)
	jump := !b.laid
	b.laid = true
	// Each action that stands on the bar, in order, up to on of them.
	put := 0
	for i, a := range b.actions {
		want := float32(0)
		if !a.InMenu && put < on {
			want, put = 1, put+1
		}
		if i < len(b.fresh) && b.fresh[i] && want == 0 {
			b.shown[i].Jump(0)
		}
		if i < len(b.fresh) {
			b.fresh[i] = false
		}
		b.glide(b.shown[i], want, jump, th)
	}
	b.glide(b.moreV, anim.OnOff(menu), jump, th)
	if b.scroll != nil {
		b.glide(b.lift, anim.OnOff(b.scroll.Offset() > 0.5), jump, th)
	}
	b.fillMenu()
	b.keep(f, kids)
	b.dress(th)

	bw := TopBarButton.Get(th)
	pad := TopBarPadding.Get(th)
	top := (b.row - bw) / 2
	tight := gunim.Tight(geom.Sz(bw, bw))
	x := pad
	if k := b.built.of(kids, b.leadButton); k.Node() != nil && b.Lead != LeadNone {
		k.Layout(tight)
		k.Place(geom.Pt(x, top))
		x += bw
	}
	b.titleX = x + TopBarTitleGap.Get(th)
	end := w - pad
	if k := b.built.of(kids, b.more); k.Node() != nil {
		end -= bw * clamp01(b.moreV.Value())
		k.Layout(tight)
		k.Place(geom.Pt(end, top))
	}
	for i := len(b.buttons) - 1; i >= 0; i-- {
		k := b.built.of(kids, b.buttons[i])
		if k.Node() == nil {
			continue
		}
		end -= bw * clamp01(b.shown[i].Value())
		k.Layout(tight)
		k.Place(geom.Pt(end, top))
	}
	b.titleRoom = max(end-b.titleX-TopBarTitleGap.Get(th)/2, 0)
	h := b.row
	if b.Under != nil {
		if k := b.built.of(kids, b.Under); k.Node() != nil {
			s := k.Layout(gunim.Constraints{Min: geom.Sz(w, 0), Max: geom.Sz(w, c.Max.H)})
			k.Place(geom.Pt(0, h))
			h += s.H
		}
	}
	return c.Constrain(geom.Sz(w, h))
}

// glide sends v to want: at once on the first layout, and else on [Quick].
func (b *TopBar) glide(v *anim.Float, want float32, jump bool, th *theme.Live) {
	switch {
	case jump:
		v.Jump(want)
	case v.Target() != want:
		v.Animate(want, Quick.Get(th))
	}
}

// fillMenu fills the menu with the actions that are not on the bar, where they changed.
func (b *TopBar) fillMenu() {
	b.folded = b.folded[:0]
	for i := range b.actions {
		if b.shown[i].Target() < 0.5 {
			b.folded = append(b.folded, i)
		}
	}
	same := len(b.items) == len(b.folded)
	for n := 0; same && n < len(b.folded); n++ {
		same = b.items[n] == b.menuItem(b.actions[b.folded[n]])
	}
	if same {
		return
	}
	b.items = b.items[:0]
	items := make([]MenuItem, 0, len(b.folded))
	for _, i := range b.folded {
		l := b.menuItem(b.actions[i])
		b.items = append(b.items, l)
		items = append(items, MenuItem{Label: l.label, Icon: l.icon, Disabled: l.disabled, Why: l.why})
	}
	b.more.SetItems(items)
}

// menuItem is the menu's item for a, folded into it.
func (b *TopBar) menuItem(a BarAction) menuLine {
	return menuLine{label: a.Label, icon: a.Icon, disabled: a.Disabled, why: a.Why}
}

// menuLine is what the bar gives the menu for a folded action, comparable to tell whether the menu needs filling
// again.
type menuLine struct {
	label, why string
	icon       *icon.Icon
	disabled   bool
}

// keep brings the buttons that show into the tree and takes those that have folded away out, and gives the bar's
// next button the keyboard a folding one had. What it brings goes in b.built, so the layout that brings it places it.
// Without a UI, as a bar painted alone, the tree stays as it was.
func (b *TopBar) keep(f gunim.Frame, kids gunim.Children) {
	b.built.reset()
	u := f.UI()
	if u == nil {
		return
	}
	// Where every node the bar wants is there, and none else, the tree stays as it is: as on every frame a list
	// under the bar scrolls.
	n := 0
	same := true
	for k := range kids.All {
		if u.Presence(k.Node()) == gunim.Exiting {
			continue
		}
		if !b.wants(k.Node()) {
			same = false
			break
		}
		n++
	}
	if same && n == b.wanted() {
		return
	}
	var had gunim.Node
	for k := range kids.All {
		n := k.Node()
		if b.wants(n) || u.Presence(n) == gunim.Exiting {
			continue
		}
		if u.HasFocus(n) {
			had = n
		}
		kids.Drop(n)
	}
	// Built in order, so Tab keeps to the order on screen.
	b.order(func(n gunim.Node) {
		if b.wants(n) && kids.Of(n).Node() == nil {
			b.built.build(kids, n)
		}
	})
	if had != nil {
		// The keyboard goes where the action went: to the menu's button.
		if b.built.of(kids, b.more).Node() != nil {
			u.Focus(b.more)
		} else {
			u.FocusFirst(b)
		}
	}
}

// order calls do with each node the bar can hold, in order on screen.
func (b *TopBar) order(do func(n gunim.Node)) {
	do(b.leadButton)
	for _, ib := range b.buttons {
		do(ib)
	}
	do(b.more)
	if b.Under != nil {
		do(b.Under)
	}
}

// wants reports whether the bar holds n now: the lead where it has one, an action's button that shows or fades, the
// menu's button likewise, and the row under.
func (b *TopBar) wants(n gunim.Node) bool {
	switch {
	case n == gunim.Node(b.leadButton):
		return b.Lead != LeadNone
	case n == gunim.Node(b.more):
		return b.moreV.Value() > 0.01 || b.moreV.Target() > 0.5
	case b.Under != nil && n == b.Under:
		return true
	}
	for i, ib := range b.buttons {
		if n == gunim.Node(ib) {
			return b.shown[i].Value() > 0.01 || b.shown[i].Target() > 0.5
		}
	}
	return false
}

// wanted is how many nodes the bar holds now.
func (b *TopBar) wanted() int {
	n := 0
	b.order(func(k gunim.Node) {
		if b.wants(k) {
			n++
		}
	})
	return n
}

// dress gives the buttons their icons, names and inks for the bar as it is now.
func (b *TopBar) dress(th *theme.Live) {
	switch b.Lead {
	case LeadBack:
		b.leadButton.Icon, b.leadButton.Tooltip = icon.ArrowLeft, TopBarBackName.Get(th)
	case LeadClose:
		b.leadButton.Icon, b.leadButton.Tooltip = icon.X, TopBarCloseName.Get(th)
	default:
		b.leadButton.Icon, b.leadButton.Tooltip = icon.Menu, TopBarMenuName.Get(th)
	}
	b.more.Tooltip = TopBarMoreName.Get(th)
	for i, a := range b.actions {
		ib := b.buttons[i]
		// A folding button stays while it fades, greyed out of the keyboard's way.
		ib.Icon, ib.Tooltip, ib.Why = a.Icon, a.Label, a.Why
		ib.Disabled = a.Disabled || b.shown[i].Target() < 0.5
	}
	b.more.Disabled = b.moreV.Target() < 0.5
	if ink := b.inkNow(th); !b.inkOK || ink != b.ink {
		b.ink, b.inkOK, b.inkTok = ink, true, theme.Fixed(ink)
	}
	b.leadButton.IconInk, b.more.IconInk = b.inkTok, b.inkTok
	for _, ib := range b.buttons {
		ib.IconInk = b.inkTok
	}
}

// inkNow is the colour of the title and the icons, as far as the tint has come.
func (b *TopBar) inkNow(th *theme.Live) color.NRGBA {
	return anim.Mix(anim.ColorCodec, Ink.Get(th), TopBarTintInk.Get(th), clamp01(b.tint.Value()))
}

// ground is the bar's ground, as far as the lift and the tint have come.
func (b *TopBar) ground(th *theme.Live) color.NRGBA {
	plain := colorOr(TopBarFill, Background, th)
	lifted := colorOr(TopBarLifted, MenubarFill, th)
	g := anim.Mix(anim.ColorCodec, plain, lifted, clamp01(b.lift.Value()))
	return anim.Mix(anim.ColorCodec, g, TopBarTint.Get(th), clamp01(b.tint.Value()))
}

// Paint implements [gunim.Node]: the ground, run on up under the status bar, the hairline of a lifted bar, the
// title, and the buttons, each folding one faded as far as it has folded.
func (b *TopBar) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	th := f.Theme
	b.place.note(f, b)
	ground := geom.Rect{Max: box.Point()}
	ground.Min.Y -= b.place.runsOver(f)
	lift := clamp01(b.lift.Value())
	op := paint.RRectOp{Rect: ground, Fill: paint.Solid(b.ground(th))}
	if sh := TopBarShadow.Get(th); lift > 0 && sh.Color.A > 0 {
		sh.Color = paint.Faded(sh.Color, lift)
		op.Shadow = sh
	}
	p.DrawRRect(op)
	if lift > 0.01 {
		hair := devicePixels(p, 1)
		edge := colorOr(TopBarEdge, DividerInk, th)
		p.RRect(geom.Rc(0, box.H-hair, box.W, hair), 0, paint.Solid(paint.Faded(edge, lift*(1-clamp01(b.tint.Value())))))
	}
	if b.Title != "" && b.titleRoom > 0 {
		b.titleText.shape(headFace(TopBarTitleFont, th), b.Title, TopBarTitleSize.Get(th))
		run := b.ell.fit(&b.titleText, b.titleRoom)
		run.Paint(p, geom.Pt(b.titleX, (b.row-run.Height())/2), b.inkNow(th))
	}
	for k := range kids.All {
		n := k.Node()
		t := float32(1)
		if n == gunim.Node(b.more) {
			t = clamp01(b.moreV.Value())
		} else if i := slices.Index(b.buttons, asIconButton(n)); i >= 0 {
			t = clamp01(b.shown[i].Value())
		}
		switch {
		case t <= 0.01:
		case t >= 0.99:
			k.Paint(p)
		default:
			func() {
				defer p.Layer(paint.LayerOpts{Bounds: geom.Rect{Max: box.Point()}, Opacity: t})()
				k.Paint(p)
			}()
		}
	}
}

// asIconButton is n as an [IconButton], or nil.
func asIconButton(n gunim.Node) *IconButton {
	ib, _ := n.(*IconButton)
	return ib
}

// TitleCut reports whether the title was cut short with "…" at the last paint.
func (b *TopBar) TitleCut() bool { return b.titleText.ok && b.titleText.run.Advance > b.titleRoom }

// Access implements [gunim.Accessible]: a group named by the title, which it holds as a heading, round the bar's
// buttons.
func (b *TopBar) Access() access.Info {
	info := access.Info{Role: access.RoleGroup, Name: b.Title}
	if b.Title != "" {
		h := b.titleText.run.Height()
		info.Parts = []access.Info{{Role: access.RoleHeading, Name: b.Title, Level: 1,
			Bounds: geom.Rc(b.titleX, (b.row-h)/2, min(b.titleText.run.Advance, b.titleRoom), h)}}
	}
	return info
}

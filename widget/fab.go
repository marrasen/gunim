package widget

import (
	"image/color"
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

// FloatingButton tokens.
var (
	// FabSize is the button's height, and its width with its icon alone; FabRadius rounds its corners, FabPadding is
	// the room at either side of its icon and label, and FabMargin the room it keeps from the page's end and bottom.
	FabSize    = theme.Length("fab.size", 56)
	FabRadius  = theme.Length("fab.radius", 16)
	FabPadding = theme.Length("fab.padding", 16)
	FabMargin  = theme.Length("fab.margin", 16)
	// FabShadow is the shadow the button and its small buttons cast.
	FabShadow = theme.Blended("fab.shadow", paint.Shadow{Offset: geom.Pt(0, 4), Blur: 12, Color: color.NRGBA{A: 0x48}},
		mixShadow)
	// FabItemSize is a small button's size, square, and FabItemGap the room between the small buttons, and between
	// the lowest and the button. FabLabelGap is the room between a small button and its label.
	FabItemSize = theme.Length("fab.item.size", 48)
	FabItemGap  = theme.Length("fab.item.gap", 16)
	FabLabelGap = theme.Length("fab.label.gap", 12)
	// FabItemFill and FabItemInk are a small button's ground and icon; FabLabelFill and FabLabelInk its label's pill
	// and words.
	FabItemFill  = theme.Color("fab.item.fill", color.NRGBA{R: 0x2a, G: 0x35, B: 0x52, A: 0xff})
	FabItemInk   = theme.Foreground("fab.item.ink", color.NRGBA{R: 0xb4, G: 0xc8, B: 0xff, A: 0xff})
	FabLabelFill = theme.Color("fab.label.fill", color.NRGBA{R: 0x2b, G: 0x2f, B: 0x3a, A: 0xff})
	FabLabelInk  = theme.Foreground("fab.label.ink", color.NRGBA{R: 0xe6, G: 0xe8, B: 0xee, A: 0xff})
	// FabCloseName names the button while its small buttons are open, for its tooltip and a screen reader.
	FabCloseName = theme.Choice("fab.close.name", "Close")
)

// FloatingButton is a raised button in the end corner of the page it stands over, with an icon and a label, as a
// phone's New. A press runs OnClick; where it has More, a press opens a few small buttons over a shade instead, each
// with its label beside it, and a press on one, or its label, runs OnAction with its Key.
//
// Stand it over the page in an [Overlay], at the zero Align, in the part of the window above any bar at the bottom:
// it fills that box, and takes the pointer only on its buttons, and on the shade while open. It keeps above the
// keyboard and the system's bars on the screen, and above a [Snackbars] card given to Clears. Shrinks folds the label
// away while a view scrolls down from its top, leaving the icon alone; open, the button folds to a cross that closes.
// The small buttons keep below the status bar: on a short screen, as a phone held sideways, they close up, and then
// stand in more columns side by side, their labels cut to share the width.
//
// Tab reaches the button, and Enter or Space presses it. Open, the arrow keys move between the button and the small
// buttons, and Escape, a phone's Back, a tap on the shade and the button itself close it. A screen reader hears the
// button as one that opens more, and, open, as [FabCloseName], expanded, and each small button by its label.
type FloatingButton struct {
	anim.Group
	// OnClick runs on the UI goroutine as the button is pressed with no More; a non-nil result is sent as the button's
	// intent.
	OnClick func(u *gunim.UI) gunim.Intent
	// OnAction runs on the UI goroutine as a small button is pressed, with its Key; a non-nil result is sent as the
	// button's intent. The small buttons close first.
	OnAction func(key Key, u *gunim.UI) gunim.Intent

	icon   *icon.Icon
	label  string
	main   *fabMain
	themed *Themed
	more   []BarAction
	items  []*fabItem
	// open runs from 0, shut, to 1, open, and fold from 0, the label showing, to 1, the icon alone.
	open     *anim.Float
	opened   bool
	scroll   interface{ Offset() float32 }
	clears   interface{ Lift() float32 }
	laid     bool
	shade    Clicker
	built    []gunim.Child
	gone     []gunim.Node
	mainRect geom.Rect
	place    windowPlace
	// sized is the size, radius and padding the button's theme holds.
	sized [3]float32
	// closeName is what the button is called while open, from the last layout.
	closeName string
	// sizes and spots are the small buttons' sizes and places at the last layout, kept for the next.
	sizes []geom.Size
	spots []geom.Point
}

// fabMain is the floating button's main button: a screen reader hears it as the button that opens the small
// buttons, and while they show as the one that closes them.
type fabMain struct {
	Button
	fab *FloatingButton
}

// Access implements [gunim.Accessible]: the button's own, named [FabCloseName] and expanded while open, and saying it
// opens something while it has More.
func (m *fabMain) Access() access.Info {
	info := m.Button.Access()
	if len(m.fab.more) == 0 {
		return info
	}
	info.State |= access.StateExpandable | access.StateHasPopup
	if m.fab.opened {
		info.Name, info.Description = m.fab.closeName, ""
		info.State |= access.StateExpanded
	}
	return info
}

// NewFloatingButton returns a button with ic and label, which may be empty for the icon alone.
func NewFloatingButton(ic *icon.Icon, label string) *FloatingButton {
	b := &FloatingButton{icon: ic, label: label, open: anim.NewFloat(0), closeName: FabCloseName.Default()}
	b.Add(b.open)
	b.main = &fabMain{Button: *NewButton(label), fab: b}
	b.main.self = b.main
	b.main.Icon, b.main.Kind, b.main.KeepFocus = ic, ButtonPrimary, true
	b.main.OnClick = func(u *gunim.UI) gunim.Intent {
		if len(b.more) > 0 {
			b.SetOpen(!b.opened, u)
			return nil
		}
		if b.OnClick != nil {
			return b.OnClick(u)
		}
		return nil
	}
	b.sized = [3]float32{FabSize.Default(), FabRadius.Default(), FabPadding.Default()}
	b.themed = NewThemed(b.main, fabTheme(b.sized[0], b.sized[1], b.sized[2]))
	return b
}

// fabTheme sizes the button: size high, its corners rounded radius, and pad at either side.
func fabTheme(size, radius, pad float32) theme.Theme {
	return theme.Make("fab.button", theme.Set(ButtonHeight, size), theme.Set(ButtonRadius, radius),
		theme.Set(ButtonPadding, pad))
}

// More returns a copy of the small buttons.
func (b *FloatingButton) More() []BarAction { return append([]BarAction(nil), b.more...) }

// SetMore makes actions the small buttons a press opens, the first nearest the button, and sends no intent. None
// leaves the button running OnClick. Set while open, the small buttons change in place, and with none it closes.
func (b *FloatingButton) SetMore(actions []BarAction, u *gunim.UI) {
	b.more = append([]BarAction(nil), actions...)
	for len(b.items) > len(b.more) {
		it := b.items[len(b.items)-1]
		b.gone = append(b.gone, it)
		b.items = b.items[:len(b.items)-1]
	}
	for len(b.items) < len(b.more) {
		b.items = append(b.items, newFabItem(b, len(b.items)))
	}
	for i, it := range b.items {
		it.dress(b.more[i])
	}
	if len(b.more) == 0 && b.opened {
		b.SetOpen(false, u)
	}
	u.Invalidate()
}

// Shrinks folds the label away once v, a view that scrolls such as a [Scroll] or a [VirtualList], leaves its top,
// and brings it back as v comes back. Nil stops it.
func (b *FloatingButton) Shrinks(v interface{ Offset() float32 }) { b.scroll = v }

// Clears keeps the button above s's card, as a [Snackbars] reports with Lift, as it slides in and out. Nil stops it.
func (b *FloatingButton) Clears(s interface{ Lift() float32 }) { b.clears = s }

// Open reports whether the small buttons are open, or on their way.
func (b *FloatingButton) Open() bool { return b.opened }

// SetOpen opens the small buttons over a shade, or closes them, and sends no intent. With no More it does nothing.
// Once laid out it glides; before, or with a nil u, it jumps.
func (b *FloatingButton) SetOpen(on bool, u *gunim.UI) {
	if on && len(b.more) == 0 || on == b.opened {
		return
	}
	b.opened = on
	if !b.laid || u == nil {
		b.open.Jump(anim.OnOff(on))
		return
	}
	if on {
		u.Cue(gunim.CueOpen, b)
	} else {
		u.Cue(gunim.CueClose, b)
		// The keyboard that was on a small button comes back to the button.
		for _, it := range b.items {
			if u.HasFocus(it) {
				u.Focus(b.main)
				break
			}
		}
	}
	b.open.Animate(anim.OnOff(on), Settle.Get(u.Theme()))
	u.Invalidate()
}

// shown is how far the small buttons have come out, from 0 to 1.
func (b *FloatingButton) shown() float32 { return clamp01(b.open.Value()) }

// Children implements [gunim.Composite]: the button, and the small buttons.
func (b *FloatingButton) Children() []gunim.Node {
	out := make([]gunim.Node, 0, 1+len(b.items))
	out = append(out, b.themed)
	for _, it := range b.items {
		out = append(out, it)
	}
	return out
}

// Covers implements [gunim.Shaped]: the button, and while open the whole box, the shade round the small buttons.
func (b *FloatingButton) Covers(p geom.Point) bool {
	return b.opened || b.shown() > 0.01 || b.mainRect.Contains(p)
}

// TakesEscape implements [gunim.EscapeTaker]: while open, Escape closes.
func (b *FloatingButton) TakesEscape(*gunim.UI) bool { return b.opened }

// TakesBack implements [gunim.BackTaker]: while open, a phone's Back closes, wherever the keyboard is.
func (b *FloatingButton) TakesBack() bool { return b.opened }

// CatchKey implements [gunim.KeyCatcher]: while open, Escape closes, wherever the keyboard is or isn't.
func (b *FloatingButton) CatchKey(e input.Event, u *gunim.UI) bool {
	k, ok := e.(input.KeyPress)
	if !ok || !b.opened || k.Key != input.KeyEscape || k.Mods != 0 {
		return false
	}
	b.SetOpen(false, u)
	return true
}

// Handle implements [gunim.Handler]: a tap on the shade, Escape and Back, and the arrow keys among the buttons.
func (b *FloatingButton) Handle(e input.Event, u *gunim.UI) bool {
	switch e := e.(type) {
	case input.PointerDown:
		if !b.opened || e.Button != input.ButtonPrimary {
			return false
		}
		b.shade.Press(e, 0)
		return true
	case input.PointerUp:
		if b.shade.Release(e, 0) {
			b.SetOpen(false, u)
		}
		return b.opened
	case input.KeyPress:
		if !b.opened || e.Mods != 0 {
			return false
		}
		switch e.Key {
		case input.KeyEscape:
			b.SetOpen(false, u)
			return true
		case input.KeyUp, input.KeyDown:
			b.moveFocus(e.Key == input.KeyUp, u)
			return true
		default:
		}
	}
	return false
}

// moveFocus moves the keyboard up the column, away from the button, or down toward it.
func (b *FloatingButton) moveFocus(up bool, u *gunim.UI) {
	at := -1
	for i, it := range b.items {
		if u.HasFocus(it) {
			at = i
		}
	}
	switch {
	case up && at < len(b.items)-1:
		u.Focus(b.items[at+1].icon)
	case !up && at == 0:
		u.Focus(b.main)
	case !up && at > 0:
		u.Focus(b.items[at-1].icon)
	}
}

// Layout implements [gunim.Node]: the button in the end corner, above the keyboard and a snackbar, and the small
// buttons stacked over it, their labels before them.
func (b *FloatingButton) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	th := f.Theme
	size := fillOr(c, geom.Sz(390, 700))
	if sz := [3]float32{FabSize.Get(th), FabRadius.Get(th), FabPadding.Get(th)}; sz != b.sized {
		b.sized = sz
		b.themed.Use(fabTheme(sz[0], sz[1], sz[2]))
	}
	if !b.laid {
		b.laid = true
		b.open.Jump(anim.OnOff(b.opened))
	}
	// The label folds away while the page is scrolled from its top, and while open, the cross alone closing.
	b.main.SetLabelFolded(b.opened || b.scroll != nil && b.scroll.Offset() > 0.5, f.UI())
	b.closeName = FabCloseName.Get(th)
	b.main.Icon, b.main.Tooltip = b.icon, ""
	if b.opened {
		b.main.Icon, b.main.Tooltip = icon.X, b.closeName
	}
	b.keep(f.UI(), kids)
	margin := FabMargin.Get(th)
	safe, kb := b.place.under(f)
	lift := float32(0)
	if b.clears != nil {
		lift = b.clears.Lift()
	}
	mk := kids.Of(b.themed)
	ms := mk.Layout(gunim.Loose(geom.Sz(max(size.W-2*margin, 0), FabSize.Get(th))))
	right := size.W - margin
	bottom := size.H - max(safe, kb) - margin - lift
	b.mainRect = geom.Rc(right-ms.W, bottom-ms.H, ms.W, ms.H)
	mk.Place(b.mainRect.Min)

	b.layItems(kids, size, b.place.over(f)+margin, th)
	return size
}

// layItems lays out the small buttons and places them over the button, centred on its end square, the first
// nearest it, each slid out as far as it has opened. They keep below top. Where the column would reach past it, the
// gap between them shrinks, to a quarter at least; then the buttons that still don't fit start a new column, before
// the last and down to the button's foot, and the labels are cut to share the width.
func (b *FloatingButton) layItems(kids gunim.Children, size geom.Size, top float32, th *theme.Live) {
	is, gap := FabItemSize.Get(th), FabItemGap.Get(th)
	margin := FabMargin.Get(th)
	b.sizes, b.spots = b.sizes[:0], b.spots[:0]
	lay := func(w float32) {
		b.sizes = b.sizes[:0]
		for _, it := range b.items {
			s := geom.Size{}
			if k := b.child(kids, it); k.Node() != nil {
				s = k.Layout(gunim.Loose(geom.Sz(max(w, is), size.H)))
			}
			b.sizes = append(b.sizes, s)
		}
	}
	lay(size.W - 2*margin)
	sum := float32(0)
	for _, s := range b.sizes {
		sum += max(is, s.H)
	}
	if n := float32(len(b.sizes)); n > 0 && sum+n*gap > b.mainRect.Min.Y-top {
		gap = max(gap/4, (b.mainRect.Min.Y-top-sum)/n)
	}
	right := b.mainRect.Max.X - FabSize.Get(th)/2 + is/2
	// stack places the buttons in columns, and returns how many it took and how far left they reach.
	stack := func() (cols int, left float32) {
		b.spots = b.spots[:0]
		colRight, left, y, in := right, right, b.mainRect.Min.Y, 0
		cols = 1
		for _, s := range b.sizes {
			h := max(is, s.H)
			if in > 0 && y-gap-h < top {
				colRight, y, in = left-gap, b.mainRect.Max.Y+gap, 0
				cols++
			}
			y -= gap + h
			in++
			b.spots = append(b.spots, geom.Pt(colRight-s.W, y+(h-s.H)/2))
			left = min(left, colRight-s.W)
		}
		return cols, left
	}
	if cols, left := stack(); left < margin && cols > 0 {
		// The columns share the width, their labels cut to fit.
		lay((right - margin - float32(cols-1)*gap) / float32(cols))
		stack()
	}
	t := b.shown()
	from := geom.Pt(right, b.mainRect.Min.Y)
	for i, it := range b.items {
		k := b.child(kids, it)
		if k.Node() == nil {
			continue
		}
		// Each slides out from behind the button as it opens, the nearer first.
		at := clamp01(t*float32(len(b.items)+1) - float32(i))
		it.t = at
		to := b.spots[i]
		start := geom.Pt(from.X-b.sizes[i].W, from.Y)
		k.Place(geom.Pt(start.X+(to.X-start.X)*at, start.Y+(to.Y-start.Y)*at))
	}
}

// keep brings the small buttons into the tree as they open, and takes them out once shut, and those taken away.
func (b *FloatingButton) keep(u *gunim.UI, kids gunim.Children) {
	b.built = b.built[:0]
	if u == nil {
		return
	}
	for _, n := range b.gone {
		kids.Drop(n)
	}
	b.gone = b.gone[:0]
	want := b.opened || b.shown() > 0.002
	for _, it := range b.items {
		in := kids.Of(it).Node() != nil && u.Presence(it) != gunim.Exiting
		switch {
		case want && !in:
			b.built = append(b.built, kids.Build(it))
		case !want && in:
			kids.Drop(it)
		}
	}
}

// child is n among kids, or as keep built it in this layout.
func (b *FloatingButton) child(kids gunim.Children, n gunim.Node) gunim.Child {
	if k := kids.Of(n); k.Node() != nil {
		return k
	}
	for _, k := range b.built {
		if k.Node() == n {
			return k
		}
	}
	return gunim.Child{}
}

// Step implements [anim.Stepper].
func (b *FloatingButton) Step(dt time.Duration) bool { return b.Group.Step(dt) }

// Paint implements [gunim.Node]: the shade as deep as the small buttons have come out, the small buttons, and the
// button with its shadow over all.
func (b *FloatingButton) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	th := f.Theme
	b.place.note(f, b)
	if t := b.shown(); t > 0.001 {
		win := geom.Rect{Max: box.Point()}.Union(b.place.window(box))
		p.RRect(win, 0, paint.Solid(paint.Faded(Scrim.Get(th), t)))
	}
	for _, it := range b.items {
		if k := kids.Of(it); k.Node() != nil {
			k.Paint(p)
		}
	}
	p.ShadowRRect(b.mainRect, min(FabRadius.Get(th), b.mainRect.Size().H/2), paint.Fill{}, FabShadow.Get(th))
	kids.Of(b.themed).Paint(p)
}

// Access implements [gunim.Accessible]: a group of the button and, open, its small buttons.
func (b *FloatingButton) Access() access.Info { return access.Info{Role: access.RoleGroup} }

// fabItem is one small button and its label, which a press on either runs.
type fabItem struct {
	b      *FloatingButton
	i      int
	key    Key
	icon   *Button
	label  *fabLabel
	t      float32
	iconAt geom.Rect
	pill   geom.Rect
}

// fabLabel is a small button's label: a press on it runs the small button, which a screen reader and the keyboard
// reach in its place.
type fabLabel struct{ *Button }

// Focusable implements [gunim.Focusable]: the keyboard goes to the small button.
func (l *fabLabel) Focusable() bool { return false }

// Access implements [gunim.Accessible]: nothing of its own; the small button says it.
func (l *fabLabel) Access() access.Info { return access.Info{Role: access.RoleNone} }

func newFabItem(b *FloatingButton, i int) *fabItem {
	it := &fabItem{b: b, i: i, icon: NewButton(""), label: &fabLabel{NewButton("")}}
	run := func(u *gunim.UI) gunim.Intent {
		if it.i >= len(b.more) || b.more[it.i].Disabled {
			return nil
		}
		b.SetOpen(false, u)
		if b.OnAction != nil {
			return b.OnAction(it.key, u)
		}
		return nil
	}
	it.icon.Ghost, it.icon.KeepFocus, it.icon.OnClick = true, true, run
	it.icon.IconInk = FabItemInk
	it.label.Ghost, it.label.KeepFocus, it.label.OnClick = true, true, run
	it.label.Ink = FabLabelInk
	return it
}

// dress gives the small button and its label a's icon, words and state.
func (it *fabItem) dress(a BarAction) {
	it.key = a.Key
	it.icon.Icon, it.icon.Label, it.icon.Why, it.icon.Disabled = a.Icon, a.Label, a.Why, a.Disabled
	it.icon.SetLabelFolded(true, nil)
	it.label.Label, it.label.Disabled = a.Label, a.Disabled
}

// Children implements [gunim.Composite]: the label, and the small button.
func (it *fabItem) Children() []gunim.Node { return []gunim.Node{it.label, it.icon} }

// Transition implements [gunim.Transitioner]: the small buttons come and go with the open spring.
func (it *fabItem) Transition(gunim.Presence, gunim.Frame) bool { return !it.b.open.Active() }

// Layout implements [gunim.Node]: the label, then the small button, square, at the end.
func (it *fabItem) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	th := f.Theme
	is, lg := FabItemSize.Get(th), FabLabelGap.Get(th)
	ik := kids.Of(it.icon)
	ik.Layout(gunim.Tight(geom.Sz(is, is)))
	lk := kids.Of(it.label)
	ls := lk.Layout(gunim.Loose(geom.Sz(max(c.Max.W-is-lg, 0), c.Max.H)))
	h := max(is, ls.H)
	w := ls.W + lg + is
	it.pill = geom.Rc(0, (h-ls.H)/2, ls.W, ls.H)
	it.iconAt = geom.Rc(w-is, (h-is)/2, is, is)
	lk.Place(it.pill.Min)
	ik.Place(it.iconAt.Min)
	return c.Constrain(geom.Sz(w, h))
}

// Paint implements [gunim.Node]: faded and slid as far as it has come out, the label on its pill and the small button
// on its ground, each with a shadow.
func (it *fabItem) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	th := f.Theme
	if it.t <= 0.01 {
		return
	}
	if it.t < 1 {
		defer p.Layer(paint.LayerOpts{Bounds: geom.Rect{Max: box.Point()}.Inset(geom.Uniform(-16)), Opacity: it.t})()
	}
	sh := FabShadow.Get(th)
	p.ShadowRRect(it.pill, min(ButtonRadius.Get(th), it.pill.Size().H/2), paint.Solid(FabLabelFill.Get(th)), sh)
	p.ShadowRRect(it.iconAt, min(FabRadius.Get(th), it.iconAt.Size().H/2), paint.Solid(FabItemFill.Get(th)), sh)
	for k := range kids.All {
		k.Paint(p)
	}
}

// Covers implements [gunim.Shaped]: the pill and the small button, not the room between.
func (it *fabItem) Covers(p geom.Point) bool { return it.pill.Contains(p) || it.iconAt.Contains(p) }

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
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// AlertDialog tokens. The panel's fill, radius, shadows and title follow a [Dialog]'s.
var (
	// AlertWidth is the widest the panel grows, and AlertMargin the least room it leaves round itself in the window,
	// above the keyboard.
	AlertWidth  = theme.Length("alert.width", 400)
	AlertMargin = theme.Length("alert.margin", 24)
	// AlertPadding is the room inside the panel's edge, and AlertGap the room between its parts: the icon, the
	// title, the words and the buttons.
	AlertPadding = theme.Length("alert.padding", 24)
	AlertGap     = theme.Length("alert.gap", 16)
	// AlertIconSize is the disc the icon stands on, AlertIconFill its fill and AlertIconInk the icon. A dialog with
	// a danger button shows its icon in [DialogDangerInk] on [DialogDangerTint]. Where a theme leaves them unset,
	// the fill is a tint of [Accent] and the ink is Accent.
	AlertIconSize = theme.Length("alert.icon.size", 40)
	AlertIconFill = theme.Color("alert.icon.fill", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0x24})
	AlertIconInk  = theme.Foreground("alert.icon.ink", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0xff})
	// AlertTextInk is the colour of the words under the title. Where a theme leaves it unset, it is [CaptionInk].
	AlertTextInk = theme.Foreground("alert.text.ink", color.NRGBA{R: 0x8a, G: 0x90, B: 0x9c, A: 0xff})
	// AlertTitleSize is the title's size, set in [DialogTitleFace].
	AlertTitleSize = theme.FontSize("alert.title.size", 20)
	// AlertButtonGap is the room between the buttons, side by side and stacked.
	AlertButtonGap = theme.Length("alert.button.gap", 8)
	// AlertBusyName names a busy button's spinner for a screen reader.
	AlertBusyName = theme.Choice("alert.busy", "Working")
)

// DialogButton is one button of an [AlertDialog].
type DialogButton struct {
	Label string
	// Main makes the button the one Enter presses, filled in [ButtonPrimaryFill]. Danger fills it in
	// [ButtonDangerFill], for what can't be taken back, and keeps the keyboard off it as the dialog opens. A button
	// that is neither shows its words alone, as a text button does.
	Main, Danger bool
	// Disabled greys the button, and Why says why, as on a [Control].
	Disabled bool
	Why      string
}

// AlertDialog is a small modal dialog in the middle of a phone's screen: an icon on a disc, a title, words under it,
// a node such as a field or a list where it needs one, and one to three buttons along the bottom at its end. A
// button for what can't be taken back is red. Mounted over the window's root, as with [gunim.UI.Insert], it fades
// and grows in over a shade, and out again as it closes.
//
// It stays above the keyboard on the screen. Where the words and the node are taller than the room, they scroll
// inside the dialog under the title. Where the buttons don't fit side by side, they stack, the main one on top.
//
// It takes the keyboard as it opens: the node's first field takes it, or else the main button, unless that is red.
// Enter presses the main button; Escape, a phone's Back and a tap on the shade cancel, unless NoCancel says no.
type AlertDialog struct {
	anim.Group
	// built are the buttons and spinners this layout brought into the tree.
	built builtKids
	// Title names the dialog, set as a [Dialog]'s title is.
	Title string
	// Icon shows on a disc over the title.
	Icon *icon.Icon
	// Text is words under the title, which wrap.
	Text string
	// NoCancel keeps a tap on the shade from cancelling. Escape and Back still cancel.
	NoCancel bool
	// StayOpen leaves the dialog open as a button is pressed, for one that goes on, as a rename that is checked
	// first: Close closes it.
	StayOpen bool
	// OnButton runs on the UI goroutine as the user presses button i, and OnDismiss as the user cancels; a non-nil
	// result is sent to the application as the dialog's intent. The dialog closes itself, unless StayOpen.
	OnButton  func(i int, u *gunim.UI) gunim.Intent
	OnDismiss func(u *gunim.UI) gunim.Intent

	body       gunim.Node
	words      *Label
	titleLabel *Label
	content    *Flex
	scroll     *Scroll
	specs      []DialogButton
	buttons    []*Button
	busy       []bool
	spin       []*Icon
	in         *anim.Float
	// stacked says the buttons stand one over the other, from the last layout.
	stacked bool
	// panel is the panel's place in the node, from the last layout.
	panel   geom.Rect
	outside Clicker
	focused bool
	// asked says the body has been asked to take the keyboard.
	asked bool
	cast  [4]paint.Shadow
	place windowPlace
	live  *theme.Live
	// wordsIn says the words are in the column.
	wordsIn bool
	// gone are buttons and spinners taken away, for the next layout to take out of the tree.
	gone []gunim.Node
	// widths and order are the buttons' widths and the order they stack in, kept from layout to layout.
	widths []float32
	order  []int
	// bare says the panel is shorter than its title and buttons: the icon goes, and the title is cut above the
	// buttons, which stand at the panel's foot; clip is where the title and the words show then.
	bare bool
	clip geom.Rect
}

// NewAlertDialog returns a dialog titled title holding body, which may be nil, with one button, OK.
func NewAlertDialog(title string, body gunim.Node) *AlertDialog {
	d := &AlertDialog{Title: title, body: body, in: anim.NewFloat(0)}
	d.Add(d.in)
	d.titleLabel = NewDialogTitle(title)
	d.titleLabel.Size = AlertTitleSize
	d.words = NewLabel("")
	d.words.Color = alertTextInk
	d.SetButtons([]DialogButton{{Label: "OK", Main: true}}, nil)
	return d
}

// alertTextInk is the words' colour: [AlertTextInk] where a theme sets it, and else [CaptionInk].
var alertTextInk = AlertTextInk.Or(CaptionInk)

// Body returns the node the dialog holds under its words, or nil.
func (d *AlertDialog) Body() gunim.Node { return d.body }

// Buttons returns a copy of the dialog's buttons.
func (d *AlertDialog) Buttons() []DialogButton { return slices.Clone(d.specs) }

// SetButtons makes buttons the dialog's buttons, from the start to the end of its row, and sends no intent. It may be
// called before the dialog is mounted or while it is open: a button keeps its place, and so the keyboard, as its
// words and state change, a new one arrives at the row's end, and one past the new count leaves.
func (d *AlertDialog) SetButtons(buttons []DialogButton, u *gunim.UI) {
	d.specs = slices.Clone(buttons)
	for len(d.buttons) < len(buttons) {
		i := len(d.buttons)
		b := NewButton("")
		b.OnClick = func(u *gunim.UI) gunim.Intent {
			d.press(i, u)
			return nil
		}
		d.buttons = append(d.buttons, b)
		d.busy = append(d.busy, false)
		sp := NewIcon(icon.LoaderCircle, "")
		sp.Spin = true
		d.spin = append(d.spin, sp)
	}
	if n := len(buttons); n < len(d.buttons) {
		// Those past the count leave the tree at the next layout, where they are in it.
		for i := n; i < len(d.buttons); i++ {
			d.gone = append(d.gone, d.buttons[i], d.spin[i])
		}
		d.buttons, d.busy, d.spin = d.buttons[:n], d.busy[:n], d.spin[:n]
	}
	d.dress()
	u.Invalidate()
}

// Busy reports whether button i is busy.
func (d *AlertDialog) Busy(i int) bool { return i >= 0 && i < len(d.busy) && d.busy[i] }

// SetBusy shows button i busy, with a spinner beside it, and takes no presses on it until it is done, and sends no
// intent: for a button whose work takes a moment, as a rename the program checks first, with StayOpen.
func (d *AlertDialog) SetBusy(i int, on bool, u *gunim.UI) {
	if i < 0 || i >= len(d.busy) || d.busy[i] == on {
		return
	}
	d.busy[i] = on
	d.dress()
	u.Invalidate()
}

// dress gives the buttons their words and looks from their specs.
func (d *AlertDialog) dress() {
	for i, s := range d.specs {
		if i >= len(d.buttons) {
			break
		}
		b := d.buttons[i]
		b.Label, b.Why = s.Label, s.Why
		b.Disabled = s.Disabled || d.busy[i]
		switch {
		case s.Danger:
			b.Kind, b.Ghost = ButtonDanger, false
		case s.Main:
			b.Kind, b.Ghost = ButtonPrimary, false
		default:
			b.Kind, b.Ghost = ButtonPlain, true
			b.Ink = Accent
		}
		if s.Danger || s.Main {
			b.Ink = theme.Token[color.NRGBA]{}
		}
		d.spin[i].Name = ""
		if d.busy[i] {
			d.spin[i].Name = AlertBusyName.Default()
			if d.live != nil {
				d.spin[i].Name = AlertBusyName.Get(d.live)
			}
		}
	}
}

// main is the button Enter presses: the first marked Main or Danger, or else the last, or -1 for none.
func (d *AlertDialog) main() int {
	for i, s := range d.specs {
		if s.Main || s.Danger {
			return i
		}
	}
	return len(d.specs) - 1
}

// press runs button i for the user, and closes the dialog unless StayOpen.
func (d *AlertDialog) press(i int, u *gunim.UI) {
	if i < 0 || i >= len(d.specs) || d.specs[i].Disabled || d.busy[i] || u.Presence(d) == gunim.Exiting {
		return
	}
	var what gunim.Intent
	if d.OnButton != nil {
		what = d.OnButton(i, u)
	}
	if !d.StayOpen {
		u.Remove(d)
	}
	send(u, d, what)
}

// dismiss cancels the dialog for the user.
func (d *AlertDialog) dismiss(u *gunim.UI) {
	if u.Presence(d) == gunim.Exiting {
		return
	}
	var what gunim.Intent
	if d.OnDismiss != nil {
		what = d.OnDismiss(u)
	}
	u.Cue(gunim.CueClose, d)
	u.Remove(d)
	send(u, d, what)
}

// Close closes the dialog, and sends no intent.
func (d *AlertDialog) Close(u *gunim.UI) {
	if u != nil {
		u.Remove(d)
	}
}

// Stacked reports whether the buttons stand one over the other, as laid out last.
func (d *AlertDialog) Stacked() bool { return d.stacked }

// keep brings the tree in line with the dialog: buttons set since the last layout arrive and those taken away
// leave, and the words come into the column as Text is set and leave as it empties. Without a UI, as a dialog painted
// alone, the tree stays as it was.
func (d *AlertDialog) keep(u *gunim.UI, kids gunim.Children) {
	d.built.reset()
	if u == nil {
		return
	}
	lost := false
	for _, n := range d.gone {
		if !slices.Contains(d.buttons, asButton(n)) && !slices.Contains(d.spin, asIcon(n)) {
			lost = lost || u.HasFocus(n)
			kids.Drop(n)
		}
	}
	d.gone = d.gone[:0]
	if lost {
		// The button with the keyboard left: the dialog holds it till focusFirst, at the end of this layout, hands
		// it to a button again.
		u.Focus(d)
		d.focused = false
	}
	for i, b := range d.buttons {
		if kids.Of(b).Node() == nil {
			d.built.build(kids, b)
			d.built.build(kids, d.spin[i])
		}
	}
	if want := d.Text != ""; want != d.wordsIn {
		d.wordsIn = want
		if want {
			u.InsertAt(d.content, 0, d.words)
		} else {
			u.Remove(d.words)
		}
	}
}

// asButton is n as a [Button], or nil.
func asButton(n gunim.Node) *Button {
	b, _ := n.(*Button)
	return b
}

// Children implements [gunim.Composite]: the title, the words and the body in their scroll, the buttons and their
// spinners.
func (d *AlertDialog) Children() []gunim.Node {
	if d.scroll == nil {
		// The words and the body, as the dialog is mounted: words set by then show, and none take no room.
		var kids []gunim.Node
		if d.Text != "" {
			kids = append(kids, d.words)
		}
		d.wordsIn = d.Text != ""
		if d.body != nil {
			kids = append(kids, d.body)
		}
		d.content = Column(kids...)
		d.content.Gap = AlertGap
		d.scroll = NewScroll(d.content)
	}
	out := make([]gunim.Node, 0, 2+len(d.buttons)+len(d.spin))
	out = append(out, d.titleLabel, d.scroll)
	for _, b := range d.buttons {
		out = append(out, b)
	}
	for _, s := range d.spin {
		out = append(out, s)
	}
	return out
}

// Modal implements [gunim.Modal].
func (d *AlertDialog) Modal() bool { return true }

// Focusable implements [gunim.Focusable]: the dialog takes the keyboard as it opens, and hands it on.
func (d *AlertDialog) Focusable() bool { return true }

// TakesEscape implements [gunim.EscapeTaker]: Escape and Back cancel.
func (d *AlertDialog) TakesEscape(*gunim.UI) bool { return true }

// Transition implements [gunim.Transitioner]: the dialog fades and grows in, and fades out.
func (d *AlertDialog) Transition(p gunim.Presence, f gunim.Frame) bool {
	switch p {
	case gunim.Entering:
		if d.in.Target() != 1 {
			d.in.Animate(1, Settle.Get(f.Theme))
		}
	case gunim.Exiting:
		if d.in.Target() != 0 {
			d.in.Animate(0, Settle.Get(f.Theme))
		}
		return !d.in.Active() || d.in.Value() <= 0.01
	case gunim.Present:
	}
	return !d.in.Active()
}

// Handle implements [gunim.Handler]: a tap on the shade, Enter and Escape.
func (d *AlertDialog) Handle(e input.Event, u *gunim.UI) bool {
	switch e := e.(type) {
	case input.PointerDown:
		if e.Button == input.ButtonPrimary && d.outsideAt(e.Pos) > 0 {
			d.outside.Press(e, 1)
		}
		return true
	case input.PointerUp:
		if d.outside.Release(e, d.outsideAt(e.Pos)) && !d.NoCancel {
			d.dismiss(u)
		}
		return true
	case input.Scroll:
		// The page under the shade stays where it is.
		return true
	case input.KeyPress:
		switch {
		case e.Key == input.KeyEscape && e.Mods == 0:
			d.dismiss(u)
		case (e.Key == input.KeyEnter || e.Key == input.KeyKPEnter) && e.Mods == 0:
			if !e.Repeat {
				d.press(d.main(), u)
			}
		default:
			// A modal keeps the keys pressed in it, and the window's menus shut.
			return e.Key == input.KeyF10 || e.Mods.Has(input.ModAlt)
		}
		return true
	case input.AltTapped:
		return true
	}
	return false
}

// outsideAt is 1 where p lies on the shade, off the panel, and -1 on the panel, or at [input.Away].
func (d *AlertDialog) outsideAt(p geom.Point) int {
	if away(p) || d.panel.Contains(p) {
		return -1
	}
	return 1
}

// Layout implements [gunim.Node]: the panel in the middle of the room above the keyboard, its words and body cut to
// what is left by the title and the buttons, and the buttons side by side at its end, or stacked.
func (d *AlertDialog) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	th := f.Theme
	d.live = th
	if d.scroll == nil {
		d.Children()
	}
	size := fillOr(c, geom.Sz(390, 700))
	_, kb := d.place.under(f)
	room := geom.Rc(0, 0, size.W, max(size.H-kb, 0))
	margin := AlertMargin.Get(th)
	pad, gap := AlertPadding.Get(th), AlertGap.Get(th)
	w := max(min(AlertWidth.Get(th), size.W-2*margin), 0)
	iw := max(w-2*pad, 0)
	d.words.Text = d.Text
	d.words.Size = TextSize
	d.titleLabel.Text = d.Title
	d.dress()
	d.keep(f.UI(), kids)

	// The buttons, at their own widths.
	bgap := AlertButtonGap.Get(th)
	d.widths = slices.Grow(d.widths[:0], len(d.buttons))[:len(d.buttons)]
	widths := d.widths
	total, bh := float32(0), float32(0)
	for i, b := range d.buttons {
		s := d.built.of(kids, b).Layout(gunim.Loose(geom.Sz(iw, size.H)))
		widths[i] = s.W
		total += s.W
		bh = max(bh, s.H)
		if d.busy[i] {
			total += bh + bgap
		}
	}
	total += bgap * float32(max(len(d.buttons)-1, 0))
	d.stacked = total > iw+0.5
	buttonsH := bh
	if d.stacked {
		buttonsH = float32(len(d.buttons))*bh + bgap*float32(max(len(d.buttons)-1, 0))
	}
	if len(d.buttons) == 0 {
		buttonsH = 0
	}

	head := float32(0)
	iconH := float32(0)
	if d.Icon != nil {
		iconH = AlertIconSize.Get(th) + gap
		head += iconH
	}
	tk := kids.Of(d.titleLabel)
	titleH := float32(0)
	if d.Title != "" {
		titleH = tk.Layout(gunim.Constraints{Min: geom.Sz(iw, 0), Max: geom.Sz(iw, size.H)}).H
		head += titleH
	}
	sk := kids.Of(d.scroll)
	natural := float32(0)
	if d.wordsIn || d.body != nil {
		natural = sk.Layout(gunim.Constraints{Max: geom.Sz(iw, 0)}).H
	}
	fixed := 2*pad + head + buttonsH
	if natural > 0 && d.Title != "" {
		fixed += gap / 2
	}
	if buttonsH > 0 {
		fixed += gap + gap/2
	}
	avail := max(room.Size().H-2*margin, 0)
	// Too short for the title and the buttons, the icon goes first.
	d.bare = fixed > avail
	if d.bare {
		fixed -= iconH
	}
	view := max(min(natural, avail-fixed), 0)
	h := fixed + view
	x := (size.W - w) / 2
	// Still too short, the panel fills the room, its buttons at its foot and its title cut above them. Where the
	// buttons alone are taller than the room, its top stays on the screen, with the main button, stacked first, under
	// it, and the rest run on under the keyboard.
	h = min(h, max(room.Size().H, 2*pad+buttonsH))
	y := max((room.Size().H-h)/2, min(margin, (room.Size().H-h)/2), 0)
	d.panel = geom.Rc(x, y, w, h)
	d.clip = d.panel

	at := y + pad
	if d.Icon != nil && !d.bare {
		at += iconH
	}
	if d.Title != "" {
		tk.Place(geom.Pt(x+pad, at))
		at += titleH
		if natural > 0 {
			at += gap / 2
		}
	}
	if natural > 0 {
		sk.Layout(gunim.Tight(geom.Sz(iw, view)))
		sk.Place(geom.Pt(x+pad, at))
		at += view
	} else {
		sk.Layout(gunim.Tight(geom.Size{}))
		sk.Place(geom.Pt(x+pad, at))
	}
	if buttonsH > 0 {
		at += gap + gap/2
	}
	if foot := d.panel.Max.Y - pad - buttonsH; at > foot {
		d.clip.Max.Y = max(foot-gap, d.panel.Min.Y)
		at = foot
	}
	d.placeButtons(kids, widths, bh, x+w-pad, at, th)
	d.focusFirst(f.UI())
	return size
}

// placeButtons stands the buttons in a row ending at right from top, the last at the end, or stacked with the main
// one on top, each at its own width against right. A busy button has its spinner before it.
func (d *AlertDialog) placeButtons(kids gunim.Children, widths []float32, bh, right, top float32, th *theme.Live) {
	bgap := AlertButtonGap.Get(th)
	spin := min(bh, IconSize.Get(th))
	order := d.order[:0]
	defer func() { d.order = order }()
	if d.stacked {
		if m := d.main(); m >= 0 {
			order = append(order, m)
		}
		for i := len(d.buttons) - 1; i >= 0; i-- {
			if i != d.main() {
				order = append(order, i)
			}
		}
	}
	x, y := right, top
	place := func(i int) {
		b := d.built.of(kids, d.buttons[i])
		b.Layout(gunim.Tight(geom.Sz(widths[i], bh)))
		bx := right - widths[i]
		if !d.stacked {
			bx = x - widths[i]
		}
		b.Place(geom.Pt(bx, y))
		sk := d.built.of(kids, d.spin[i])
		sk.Layout(gunim.Tight(geom.Sz(spin, spin)))
		if d.busy[i] {
			sk.Place(geom.Pt(bx-bgap-spin, y+(bh-spin)/2))
		} else {
			sk.Place(geom.Pt(-1e4, -1e4))
		}
		x = bx - bgap
		if d.busy[i] {
			x -= spin + bgap
		}
	}
	if d.stacked {
		for _, i := range order {
			place(i)
			y += bh + bgap
		}
		return
	}
	for i := len(d.buttons) - 1; i >= 0; i-- {
		place(i)
	}
}

// focusFirst hands the keyboard on as the dialog opens: to the body's first field, or else the main button unless
// it is red, or else the first button.
func (d *AlertDialog) focusFirst(u *gunim.UI) {
	if d.focused || u == nil || u.Focused() != gunim.Node(d) {
		return
	}
	if d.body != nil && !d.asked {
		// The body's first field takes it once laid out; where nothing in the body takes it, the next frame hands
		// it to a button.
		d.asked = true
		u.FocusFirstLaidOut(d.body)
		return
	}
	d.focused = true
	if m := d.main(); m >= 0 && !d.specs[m].Danger {
		u.Focus(d.buttons[m])
		return
	}
	for i, s := range d.specs {
		if !s.Danger && !s.Disabled {
			u.Focus(d.buttons[i])
			return
		}
	}
}

// Step implements [anim.Stepper].
func (d *AlertDialog) Step(dt time.Duration) bool { return d.Group.Step(dt) }

// Paint implements [gunim.Node]: the shade, then the panel growing and fading in with its shadows, its icon on its
// disc, and its parts.
func (d *AlertDialog) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	th := f.Theme
	d.place.note(f, d)
	t := d.in.Value()
	if t <= 0 {
		return
	}
	fade := clamp01(t)
	win := geom.Rect{Max: box.Point()}.Union(d.place.window(box))
	p.RRect(win, 0, paint.Solid(paint.Faded(Scrim.Get(th), fade)))
	panel := d.panel
	if fade < 1 {
		defer p.Layer(paint.LayerOpts{Bounds: panel.Inset(geom.Uniform(-48)), Opacity: fade})()
	}
	if from := DialogGrow.Get(th); t != 1 {
		defer p.Push(paint.Scale(from+(1-from)*t, panel.Center()))()
	}
	radius := DialogRadius.Get(th)
	shadows := DialogShadows.GetOr(th, recastDialog(th, d.cast[:0]))
	for i := len(shadows) - 1; i >= 1; i-- {
		if shadows[i].Color.A > 0 {
			p.ShadowRRect(panel, radius, paint.Fill{}, shadows[i])
		}
	}
	var top paint.Shadow
	if len(shadows) > 0 {
		top = shadows[0]
	}
	p.ShadowRRect(panel, radius, paint.Solid(DialogFill.Get(th)), top)
	if d.Icon != nil && !d.bare {
		s := AlertIconSize.Get(th)
		pad := AlertPadding.Get(th)
		disc := geom.Rc(panel.Min.X+pad, panel.Min.Y+pad, s, s)
		var fill color.NRGBA
		ink := colorOr(AlertIconInk, Accent, th)
		fill = AlertIconFill.GetOr(th, paint.Faded(ink, 0.14))
		if d.danger() {
			fill, ink = DialogDangerTint.Get(th), DialogDangerInk.Get(th)
		}
		p.RRect(disc, s/2, paint.Solid(fill))
		is := IconSize.Get(th)
		PaintIcon(p, th, d.Icon, geom.Rc(disc.Min.X+(s-is)/2, disc.Min.Y+(s-is)/2, is, is), ink)
	}
	for k := range kids.All {
		if i := slices.Index(d.spin, asIcon(k.Node())); i >= 0 && (i >= len(d.busy) || !d.busy[i]) {
			continue
		}
		if n := k.Node(); d.clip != d.panel && (n == gunim.Node(d.titleLabel) || n == gunim.Node(d.scroll)) {
			// Cut above the buttons, in a panel too short for its title.
			func() {
				defer p.Layer(paint.LayerOpts{Bounds: d.clip, Opacity: 1, Clip: true})()
				k.Paint(p)
			}()
			continue
		}
		k.Paint(p)
	}
}

// asIcon is n as an [Icon], or nil.
func asIcon(n gunim.Node) *Icon {
	i, _ := n.(*Icon)
	return i
}

// danger reports whether a button is red.
func (d *AlertDialog) danger() bool {
	return slices.ContainsFunc(d.specs, func(s DialogButton) bool { return s.Danger })
}

// Access implements [gunim.Accessible]: a modal alert dialog named by its title, described by its words.
func (d *AlertDialog) Access() access.Info {
	return access.Info{Role: access.RoleDialog, Name: d.Title, Description: d.Text, State: access.StateModal,
		Actions: []string{access.ActionClose}}
}

// AccessAct implements [gunim.AccessActor]: Close cancels.
func (d *AlertDialog) AccessAct(r access.Request, u *gunim.UI) bool {
	if r.Action != access.ActionClose {
		return false
	}
	d.dismiss(u)
	return true
}

package widget

import (
	"image/color"
	"math"
	"slices"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// Dialog is a modal panel that fades, scales and blurs its way in and
// out.
//
// With StayOpen, OK acts and the dialog stays, for one that goes on: its
// body turns to what comes next, as a column of [Fold]s shuts one and opens
// another, and SetButtonShown takes OK away and brings it back. The button
// shrinks and fades out, or grows in, and the others glide along.
//
// Its header holds the title, at the start in a heading's weight, and a
// close button at the end that acts as Cancel. A press on the header
// drags the panel about the window, and Alt with an arrow key moves it
// a step, or four with Shift. The panel stays whole inside the window.
//
// It is the worked example for the whole design. The application says
// "remove this dialog" and then stops thinking about it. The dialog
// stays in the tree, watches its own [gunim.Presence], animates itself
// away, and tells the engine when it is finished. How long that takes
// and what it looks like stay inside the dialog, which is what makes
// the animation easy to change later.
type Dialog struct {
	anim.Group

	// Title shows in the header along the top of the panel: at the start,
	// in [DialogTitleFont] at [DialogTitleSize], on the panel's own fill,
	// with a close button at the end that does as Cancel does. A dialog
	// without a title has no header.
	Title string
	// Icon shows before the title, in the ink. A danger dialog shows it in
	// [DialogDangerInk] on a tile of [DialogDangerTint], and without one
	// shows icon.TriangleAlert. The body then lines up with the title.
	Icon *icon.Icon
	// Strip shows the title in a strip across the top in place of the
	// header, as a compact window title bar does: [TitleBarCompactHeight]
	// tall, in [MenubarFill], the title centred in the text size, with no
	// close button. It is for a dialog that stands as a window of its own.
	Strip bool
	// NoClose leaves the close button out of the header, for a dialog
	// that must be answered by its buttons. Escape still does as Cancel
	// does.
	NoClose bool
	// NoHeader leaves the header out, title, icon and all, for a host
	// that names the dialog itself: a window of the dialog's own with a
	// title bar, say. The body then starts at the top of the panel.
	NoHeader bool
	// OnAccept runs on the UI goroutine when the user confirms, and
	// OnDismiss when they back out, by Cancel or Escape. Each may read
	// what the dialog holds, such as a form's fields; a non-nil result is
	// sent to the application as the dialog's intent.
	//
	// The dialog closes itself either way, unless it has StayOpen, on the
	// frame the button is released. Waiting for the application to say so would put a round
	// trip between the click and the animation, which is the thin
	// client feeling this design exists to avoid.
	OnAccept  func(u *gunim.UI) gunim.Intent
	OnDismiss func(u *gunim.UI) gunim.Intent
	// Danger marks the dialog's OK as an action that destroys, such as
	// Delete, and shows it in red; otherwise it shows as the action the
	// dialog expects. A danger dialog opens with Cancel focused, so
	// Enter cancels and the red button takes a deliberate press.
	Danger bool
	// Careful opens the dialog with Cancel focused, as Danger does, and
	// leaves OK its usual colour: for a question where yes by reflex is
	// the answer that cannot be taken back, such as trusting a server's
	// new key.
	Careful bool
	// DefaultFirst has Tab go from the fields to OK first, then along
	// the buttons to the left, for a dialog whose OK is the safe answer
	// and whose extra buttons are not, such as Leave It beside Replace:
	// Tab then Enter does what Enter alone does. Without it Tab goes
	// along the buttons from the left.
	DefaultFirst bool
	// Check, when set, runs as the user confirms, and says what stands
	// in the way, or nothing. With something in the way the dialog stays
	// open, gives a shake, and says it under the body.
	Check func() string
	// StayOpen has OK run OnAccept, after Check, and leave the dialog open.
	// Close closes it, and Cancel and Escape still do. A held Enter acts
	// once. It may be set while the dialog is open, in OnAccept too, for a
	// last step that closes it.
	StayOpen bool
	// Body is what the dialog shows under its title, such as a [Form].
	// Set it before mounting the dialog, which grows to fit it. Enter
	// in the body confirms, and Tab moves through the body's fields and
	// the buttons. A body taller than the window scrolls: the dialog
	// holds it in a [Scroll] of its own, unless it is one.
	Body gunim.Node
	// Keys, when set, hears the keys pressed and the text typed in the
	// dialog that its body and buttons leave, before the dialog's own
	// keys: a body that works the dialog from the keyboard in its own
	// way, as a list picked from with Up and Down whatever has the
	// keyboard. It reports whether it took the event.
	Keys func(e input.Event, u *gunim.UI) bool
	// Width, when set, is the panel's width in place of the theme's
	// [DialogWidth], for a body that needs the room: a table, or a bank
	// of faders. It is still capped at the window's width.
	Width float32
	// GrowDown keeps the panel's top where it first stood as the body grows or shrinks, as a part of it folds open,
	// so what stands above the change stays still and the panel grows down. It moves up only as far as keeps it in
	// the window, and stands anew, centred, where the window changes size.
	GrowDown bool

	// in runs from 0 (gone) to 1 (fully present) and drives every visual
	// property. One value for the whole transition keeps the fade, the
	// scale and the backdrop blur locked together through any retuning
	// of the motion.
	in *anim.Float

	ok        *Button
	cancel    *Button
	extra     []*Button
	titleText laidText
	// head is the header's title and close button, and closeRoom the room
	// the close button took from the header's end at the last layout.
	head      panelHead
	closeRoom float32
	// problemAt is where the words under the body stand, from the panel's
	// top left, and problemLine the height of their first line, at the
	// last layout.
	problemAt   geom.Point
	problemLine float32
	// cast holds the shadows made from [DialogShadow], kept to make no
	// garbage each frame.
	cast [4]paint.Shadow
	// laidWidth is the panel's width at the last layout.
	laidWidth float32
	// height is the panel's height, from the last layout, and focused
	// is set once the keyboard has gone to the body's first field.
	height  float32
	focused bool
	// lent says the dialog showed the focus rings itself, for Cancel,
	// where they were not showing: it hides them as it closes, so they
	// do not go round what takes the keyboard back, unless the keys
	// moved among its buttons since.
	lent bool
	// top is where the panel's top stands in a window of size topIn, with GrowDown, once it has been laid out.
	top   float32
	topIn geom.Size
	// problem shows what Check said, and shake is the shake it set off.
	// saying is what the problem should say: it differs from problem's text
	// while the last words fade out. problemIn fades the words, and
	// problemRoom is the height the panel has grown by to hold them.
	// problemClear is how far, 0 to 1, the words have cleared the buttons
	// below them, as the panel grows.
	problem      *Label
	shake        *anim.Float
	saying       string
	problemIn    *anim.Float
	problemRoom  *anim.Float
	problemClear float32
	// scroll holds the body, once mounted, so a long one scrolls.
	scroll *Scroll
	// moveX and moveY are how far the user has moved the panel from
	// rested, where the last layout put it in box, less safe. dragged is
	// set while the pointer drags the panel, grab being the pointer's place
	// less how far the panel had moved as it took hold.
	moveX, moveY *anim.Float
	rested       geom.Rect
	box          geom.Size
	safe         geom.Insets
	dragged      bool
	grab         geom.Point
	// cover is what CoversCaption returns.
	cover [1]geom.Rect
	// slots hold the buttons, each in one of its own.
	slots map[*Button]*dialogButton
	// self is the node the dialog is mounted as, where a widget embeds it,
	// as [ProgressDialog] does; nil for the dialog itself.
	self gunim.Node
}

// node is the node the dialog is mounted as.
func (d *Dialog) node() gunim.Node {
	if d.self != nil {
		return d.self
	}
	return d
}

// dialogProblemSize is the size of the words under a dialog's body: [DialogProblemSize] where a theme sets it, and
// else [FieldErrorSize].
var dialogProblemSize = DialogProblemSize.Or(FieldErrorSize)

// dialogStep is how far an arrow key with Alt moves the panel, in
// logical pixels.
const dialogStep = 24

// NewDialog returns a dialog with an OK and a Cancel button. Mount it
// from a view and it animates itself in.
func NewDialog(title string) *Dialog {
	d := &Dialog{Title: title, in: anim.NewFloat(0), shake: anim.NewFloat(0), problemIn: anim.NewFloat(0), problemRoom: anim.NewFloat(0),
		moveX: anim.NewFloat(0), moveY: anim.NewFloat(0)}
	d.problem = NewLabel("")
	d.problem.Color, d.problem.Size = DialogProblem, dialogProblemSize
	d.head = newPanelHead(func(u *gunim.UI) gunim.Intent {
		d.dismiss(u)
		return nil
	})
	d.Add(d.in, d.shake, d.problemIn, d.problemRoom, d.moveX, d.moveY)
	d.slots = map[*Button]*dialogButton{}

	d.ok = NewButton("OK")
	d.ok.OnClick = func(u *gunim.UI) gunim.Intent {
		d.accept(u)
		return nil
	}
	d.cancel = NewButton("Cancel")
	d.cancel.OnClick = func(u *gunim.UI) gunim.Intent {
		d.dismiss(u)
		return nil
	}
	d.slots[d.ok], d.slots[d.cancel] = newDialogButton(d.ok), newDialogButton(d.cancel)
	return d
}

// dismiss closes the dialog, sending what OnDismiss makes.
func (d *Dialog) dismiss(u *gunim.UI) {
	var what gunim.Intent
	if d.OnDismiss != nil {
		what = d.OnDismiss(u)
	}
	d.finish(u, what)
}

// OK returns the button that accepts, to give it an icon, or to disable it:
// Enter in the body presses it, so it does nothing while that is disabled.
func (d *Dialog) OK() *Button { return d.ok }

// Cancel returns the button that dismisses.
func (d *Dialog) Cancel() *Button { return d.cancel }

// SetButtonShown shows one of the dialog's buttons, or takes it away: OK in a
// dialog that has moved on, say, where Close is all there is left. Once the
// dialog is laid out, the button shrinks and fades out, or grows in, as the
// others glide to their new places; before, or with a nil u, it is there or
// not at once. The button going takes no press or key more, and leaves the
// keyboard it had to the dialog.
//
// With OK away, Enter in the body does as Cancel does.
func (d *Dialog) SetButtonShown(b *Button, shown bool, u *gunim.UI) {
	s, ok := d.slots[b]
	if !ok || s.away != shown {
		return
	}
	s.away = !shown
	to, motion := float32(0), Settle
	if shown {
		to, motion = 1, Bounce
	}
	if u == nil || d.laidWidth <= 0 {
		s.in.Jump(to)
	} else {
		s.in.Animate(to, motion.Get(u.Theme()))
	}
	if u == nil || u.Presence(d.node()) == gunim.Exiting {
		return
	}
	if shown {
		u.Insert(d.node(), s)
		// In the tree in the order they stand, for a screen reader.
		for _, b := range d.standing() {
			u.InsertAt(d.node(), math.MaxInt32, d.slots[b])
		}
		return
	}
	had := u.Focused() == gunim.Node(b)
	u.Remove(s)
	if had {
		u.Focus(d.node())
	}
}

// SetButtons names the dialog's buttons, such as "Connect" and
// "Cancel". An empty cancel leaves the dialog with OK alone, for one
// that only tells; Escape still closes it. A button named anew while the
// dialog is open glides to its new width.
func (d *Dialog) SetButtons(ok, cancel string) {
	d.ok.Label, d.cancel.Label = ok, cancel
}

// AddButton adds a button left of Cancel, which closes the dialog and
// sends the intent onClick makes, as a third answer to a question: Leave
// It beside Replace and Stop. It returns the button. Add buttons before
// mounting the dialog.
func (d *Dialog) AddButton(label string, onClick func(u *gunim.UI) gunim.Intent) *Button {
	return d.add(label, func(u *gunim.UI) gunim.Intent {
		d.finish(u, onClick(u))
		return nil
	})
}

// AddAction adds a button left of Cancel that runs onClick and leaves the
// dialog open, for help with the form, such as generating a password. A
// non-nil result is sent as the dialog's intent. It returns the button. Add
// buttons before mounting the dialog.
func (d *Dialog) AddAction(label string, onClick func(u *gunim.UI) gunim.Intent) *Button {
	return d.add(label, func(u *gunim.UI) gunim.Intent {
		send(u, d.node(), onClick(u))
		return nil
	})
}

// add adds a button left of Cancel.
func (d *Dialog) add(label string, onClick func(u *gunim.UI) gunim.Intent) *Button {
	b := NewButton(label)
	b.OnClick = onClick
	d.extra = append(d.extra, b)
	d.slots[b] = newDialogButton(b)
	return b
}

// Close closes the dialog and sends nothing, for an action that leads
// on to another dialog, such as a Remove button in a form that asks
// first.
func (d *Dialog) Close(u *gunim.UI) { d.finish(u, nil) }

func (d *Dialog) accept(u *gunim.UI) {
	if d.Check != nil {
		if msg := d.Check(); msg != "" {
			d.say(msg, u)
			// A kick sideways that a springy motion rings down to rest.
			d.shake.Jump(1)
			d.shake.Animate(0, anim.Spring{Response: 0.18, Damping: 0.12})
			u.Invalidate()
			return
		}
	}
	d.say("", u)
	var what gunim.Intent
	if d.OnAccept != nil {
		what = d.OnAccept(u)
	}
	if d.StayOpen {
		send(u, d.node(), what)
		return
	}
	d.finish(u, what)
}

// enter does what Enter in the body does: as OK where it is there, and else
// as Cancel.
func (d *Dialog) enter(u *gunim.UI) {
	for _, b := range []*Button{d.ok, d.cancel} {
		switch {
		case !d.shows(b):
			continue
		case b.Disabled:
		case b == d.ok:
			d.accept(u)
		default:
			d.dismiss(u)
		}
		return
	}
}

// focusables returns what Tab moves through: the body's fields, then
// the buttons, left to right. The header's close button is left out:
// Escape does what it does. With DefaultFirst, the buttons from the
// right instead, OK first.
func (d *Dialog) focusables() []gunim.Node {
	var out []gunim.Node
	if b, ok := d.Body.(interface{ Focusables() []gunim.Node }); ok {
		out = append(out, b.Focusables()...)
	}
	row := d.row()
	if d.DefaultFirst {
		slices.Reverse(row)
	}
	return append(out, row...)
}

// shows reports whether the dialog shows b, one of its buttons: it has not
// been taken away, and is no Cancel without a label.
func (d *Dialog) shows(b *Button) bool {
	return !d.slots[b].away && (b != d.cancel || b.Label != "")
}

// standing are the dialog's buttons it shows, left to right: the extra ones,
// Cancel and OK.
func (d *Dialog) standing() []*Button {
	all := append(slices.Clone(d.extra), d.cancel, d.ok)
	return slices.DeleteFunc(all, func(b *Button) bool { return !d.shows(b) })
}

// say has the dialog say msg under its body, or nothing for "". Words fade
// in as the panel grows to hold them, and fade out before other words take
// their place.
func (d *Dialog) say(msg string, u *gunim.UI) {
	d.saying = msg
	th := u.Theme()
	switch {
	case msg == "":
		d.problemIn.Animate(0, Settle.Get(th))
	case d.problem.Text == "" || d.problem.Text == msg:
		d.problem.Text = msg
		d.problemIn.Animate(1, Quick.Get(th))
	default:
		d.problemIn.Animate(0, Quick.Get(th))
	}
}

// settleProblem changes the words shown once the last ones have faded out.
// Words about to go stay until they have gone; words taking their place
// come in as the last ones are nearly gone.
func (d *Dialog) settleProblem(th *theme.Live) {
	if d.saying == d.problem.Text {
		return
	}
	if d.saying == "" {
		if !d.problemIn.Active() {
			d.problem.Text = ""
		}
		return
	}
	if d.problemIn.Value() < 0.05 {
		d.problem.Text = d.saying
		d.problemIn.Animate(1, Quick.Get(th))
	}
}

// Children implements [gunim.Composite], so mounting the dialog brings
// its buttons with it.
//
// Layout places them from the right, so the last one, OK, lands
// outermost.
func (d *Dialog) Children() []gunim.Node {
	var out []gunim.Node
	if d.Body != nil {
		out = append(out, d.held(), d.problem)
	}
	for _, b := range d.standing() {
		out = append(out, d.slots[b])
	}
	return append(out, d.head.kids(d.closes())...)
}

// held is the body as the dialog holds it: in a scroll, so a body too
// tall for the window scrolls within the room there is, rather than run
// over the buttons and off the panel.
func (d *Dialog) held() gunim.Node {
	if s, ok := d.Body.(*Scroll); ok {
		return s
	}
	if d.scroll == nil || d.scroll.child != d.Body {
		d.scroll = NewScroll(d.Body)
	}
	return d.scroll
}

// finish closes the dialog and tells the application what happened.
//
// The close lands first and locally, so the fade starts on this frame.
// The intent goes out behind it, and the application reads it whenever
// it is ready.
func (d *Dialog) finish(u *gunim.UI, what gunim.Intent) {
	if d.lent {
		d.lent = false
		u.HideFocusRing()
	}
	u.Remove(d.node())
	if what != nil {
		u.Send(d.node(), what)
	}
}

// Handle implements [gunim.Handler]. Escape dismisses.
func (d *Dialog) Handle(e input.Event, u *gunim.UI) bool {
	if d.Keys != nil {
		switch e.(type) {
		case input.KeyPress, input.TextInput:
			if d.Keys(e, u) {
				return true
			}
		}
	}
	if k, ok := e.(input.KeyPress); ok {
		switch k.Key {
		case input.KeyEscape:
			d.dismiss(u)
			return true
		case input.KeyEnter, input.KeyKPEnter:
			if !k.Repeat || !d.StayOpen && d.shows(d.ok) {
				d.enter(u)
			}
			return true
		case input.KeyTab:
			// A modal keeps focus among its own buttons.
			d.cycle(u, !k.Mods.Has(input.ModShift))
			return true
		case input.KeyLeft, input.KeyRight, input.KeyUp, input.KeyDown:
			if k.Mods.Has(input.ModAlt) && d.hasBar() {
				d.nudge(k, u)
				return true
			}
			// From a button, the arrows go along the row of buttons, as
			// in the system's own dialogs. A field keeps its arrows.
			if d.step(u, k.Key == input.KeyRight || k.Key == input.KeyDown) {
				return true
			}
		default:
		}
	}
	// Given the keyboard as it opens, the dialog hands it to its first
	// field, or to Cancel when it is a danger dialog.
	if _, ok := e.(input.FocusGained); ok && !d.focused {
		d.focused = true
		if d.Danger || d.Careful {
			// Cancel has the keyboard, and Enter presses it rather than
			// the action the dialog stands out with: its ring says so,
			// however the dialog was opened.
			for _, b := range []*Button{d.cancel, d.ok} {
				if d.shows(b) {
					u.Focus(b)
					d.lent = !u.FocusRingShown()
					u.ShowFocusRing()
					break
				}
			}
			return true
		}
		if b, ok := d.Body.(interface{ Focusables() []gunim.Node }); ok {
			if f := b.Focusables(); len(f) > 0 {
				u.Focus(f[0])
			}
		}
		return true
	}
	// A modal swallows the pointer events that reach it, keeping clicks
	// off whatever lies behind, and keeps the window's menus shut. A
	// press on the title bar drags the panel.
	switch e := e.(type) {
	case input.PointerDown:
		if e.Button == input.ButtonPrimary && d.onBar(e.Pos, u.Theme()) {
			at := d.moved(d.box)
			d.moveX.Jump(at.X)
			d.moveY.Jump(at.Y)
			d.dragged, d.grab = true, e.Pos.Sub(at)
		}
		return true
	case input.PointerMove:
		if !d.dragged {
			return false
		}
		to := d.kept(e.Pos.Sub(d.grab), d.box)
		d.moveX.Jump(to.X)
		d.moveY.Jump(to.Y)
		u.Invalidate()
		return true
	case input.PointerUp:
		d.dragged = false
		return true
	case input.Scroll, input.AltTapped:
		return true
	case input.KeyPress:
		return e.Key == input.KeyF10 || e.Mods.Has(input.ModAlt)
	}
	return false
}

// onBar reports whether p is on the header, or the strip, where it is drawn.
func (d *Dialog) onBar(p geom.Point, th *theme.Live) bool {
	r := d.rested.Add(d.moved(d.box))
	return r.Contains(p) && p.Y < r.Min.Y+d.barHeight(th)
}

// nudge glides the panel a step the way the arrow k points, or four
// with Shift.
func (d *Dialog) nudge(k input.KeyPress, u *gunim.UI) {
	step := float32(dialogStep)
	if k.Mods.Has(input.ModShift) {
		step *= 4
	}
	to := geom.Pt(d.moveX.Target(), d.moveY.Target())
	switch k.Key {
	case input.KeyLeft:
		to.X -= step
	case input.KeyRight:
		to.X += step
	case input.KeyUp:
		to.Y -= step
	default:
		to.Y += step
	}
	to = d.kept(to, d.box)
	th := u.Theme()
	d.moveX.Animate(to.X, Quick.Get(th))
	d.moveY.Animate(to.Y, Quick.Get(th))
	u.Invalidate()
}

// moved is how far the panel is drawn from where it is laid out in
// size.
func (d *Dialog) moved(size geom.Size) geom.Point {
	return d.kept(geom.Pt(d.moveX.Value(), d.moveY.Value()), size)
}

// kept returns by, a move of the panel from where it is laid out in
// size, held back to keep the panel whole inside size, less safe. A
// panel that reaches outside at rest stays there.
func (d *Dialog) kept(by geom.Point, size geom.Size) geom.Point {
	r, in := d.rested, d.safe
	return geom.Pt(
		min(max(by.X, min(in.Left-r.Min.X, 0)), max(size.W-in.Right-r.Max.X, 0)),
		min(max(by.Y, min(in.Top-r.Min.Y, 0)), max(size.H-in.Bottom-r.Max.Y, 0)))
}

// DragsTouch implements [gunim.TouchDragger]: a finger on the header
// drags the panel.
func (d *Dialog) DragsTouch() bool { return d.dragged }

// CoversCaption implements [gunim.CaptionCover]: the panel.
func (d *Dialog) CoversCaption(size geom.Size) []geom.Rect {
	d.cover[0] = d.rested.Add(d.moved(size))
	return d.cover[:]
}

// Modal implements [gunim.Modal]: the dialog holds the keyboard while it is open.
func (d *Dialog) Modal() bool { return true }

// Focusable implements [gunim.Focusable]. A click on the dialog's
// empty space focuses the dialog itself, so Escape and Tab still reach
// it.
func (d *Dialog) Focusable() bool { return true }

// Buttons are the buttons the dialog shows, left to right as they stand: its
// extra ones, then Cancel, then OK.
func (d *Dialog) Buttons() []gunim.Node { return d.row() }

// row is the dialog's buttons, left to right.
func (d *Dialog) row() []gunim.Node {
	bs := d.standing()
	out := make([]gunim.Node, 0, len(bs))
	for _, b := range bs {
		out = append(out, b)
	}
	return out
}

// step moves focus from the button that has it to the next along the
// row, or the one before, wrapping around, and shows the focus ring. It
// reports false while no button has the keyboard.
func (d *Dialog) step(u *gunim.UI, forward bool) bool {
	row := d.row()
	at := slices.Index(row, u.Focused())
	if at < 0 {
		return false
	}
	next := (at + 1) % len(row)
	if !forward {
		next = (at - 1 + len(row)) % len(row)
	}
	u.Focus(row[next])
	u.ShowFocusRing()
	d.lent = false
	return true
}

// cycle moves focus to the next of the dialog's buttons, or the
// previous, wrapping around. One that takes no focus, as a field in a
// fold that is shutting, is passed by for the one after it.
func (d *Dialog) cycle(u *gunim.UI, forward bool) {
	d.lent = false
	kids := d.focusables()
	if len(kids) == 0 {
		return
	}
	at := -1
	for i, k := range kids {
		if k == u.Focused() {
			at = i
		}
	}
	step := 1
	if !forward {
		step = -1
	}
	next := at + step
	if at < 0 {
		next = 0
		if !forward {
			next = len(kids) - 1
		}
	}
	for range kids {
		next = (next + len(kids)) % len(kids)
		if next == at {
			return
		}
		if u.Focus(kids[next]) {
			// A field out of sight in a body that scrolls, such as a long
			// form, is brought into view, as Tab does outside a dialog.
			u.Reveal(kids[next])
			return
		}
		next += step
	}
}

// Layout implements [gunim.Node]. The dialog fills the space it is
// given and centres a panel inside it, so the scrim covers the window
// while the panel keeps its own size.
func (d *Dialog) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	size := c.Max
	th := f.Theme
	pad := DialogPadding.Get(th)
	d.ok.Kind = ButtonPrimary
	if d.Danger {
		d.ok.Kind = ButtonDanger
	}
	d.head.keep(d.closes(), d.node(), f, kids)
	// As wide as the theme says, or as the buttons need in a row,
	// whichever is wider, and no wider than the window. Each child is
	// found by its node, so the rest keep their places once one leaves.
	var held gunim.Node
	if d.Body != nil {
		held = d.held()
	}
	gap := DialogGap.Get(th)
	row := -gap
	for kid := range kids.All {
		if d.head.is(kid) || held != nil && kid.Node() == held || kid.Node() == gunim.Node(d.problem) {
			continue
		}
		row += kid.Layout(gunim.Loose(size)).W + gap*gapOf(kid)
	}
	want := DialogWidth.Get(th)
	if d.Width > 0 {
		want = d.Width
	}
	width := min(max(want, row+2*pad), size.W)
	d.laidWidth = width
	// The panel grows to fit the header, the body and the buttons. The
	// body lines up with the title, after the mark.
	bar, top, indent := d.barHeight(th), d.bodyTop(th), d.indent(th)
	inner := max(width-2*pad-indent, 0)
	var body, problem gunim.Child
	hasBody := d.Body != nil
	var bs, ps geom.Size
	around := top + ButtonHeight.Get(th) + pad
	if hasBody {
		body, problem = kids.Of(held), kids.Of(d.problem)
		d.settleProblem(th)
		bs = body.Layout(gunim.Constraints{Max: geom.Sz(inner, 0)})
		mark := d.problemMark(th)
		ps = problem.Layout(gunim.Constraints{Max: geom.Sz(max(inner-mark, 0), 0)})
		d.problemLine = ps.H
		if lh := d.problem.laid.p.LineHeight; lh > 0 {
			d.problemLine = min(ps.H, lh)
		}
		around += pad
		var room float32
		if d.saying != "" {
			room = pad/2 + ps.H
		}
		if d.problemRoom.Target() != room {
			d.problemRoom.Animate(room, Settle.Get(th))
		}
		grown := max(d.problemRoom.Value(), 0)
		around += grown
		// The words start pad/2 under the body and the buttons pad+grown
		// under it: the words show only as they come clear.
		d.problemClear = min(max((grown+pad/2-ps.H)/pad, 0), 1)
		// A body too tall to leave the dialog its margin is measured
		// again with the room that is left, so a form that scrolls
		// fills it instead of running off both ends of the screen, or
		// up to the window's very edge, under a title bar drawn there.
		if room := size.H - DialogMargin.Get(th) - around; around+bs.H > size.H-DialogMargin.Get(th) && room > 0 {
			bs = body.Layout(gunim.Tight(geom.Sz(inner, room)))
		}
		d.problemAt = geom.Pt(pad+indent+mark, top+bs.H+pad/2)
	}
	d.height = around + bs.H
	if d.GrowDown && d.topIn != size {
		d.top, d.topIn = (size.H-d.height)/2, size
	}
	d.box, d.safe = size, f.Safe
	panel := d.panel(size, f)
	if hasBody {
		body.Place(panel.Min.Add(geom.Pt(pad+indent, top)))
		problem.Place(panel.Min.Add(d.problemAt))
	}
	// The close button stands at the header's end, the inset in from the
	// panel's top and end.
	inset := DialogCloseInset.Get(th)
	d.closeRoom = d.head.placeClose(kids, th, panel.Max.X-inset, panel.Min.Y+inset, bar-inset)

	// Buttons sit along the bottom right of the panel, laid out from the
	// right so the primary action lands outermost.
	x := panel.Max.X - pad
	y := panel.Max.Y - pad
	for _, b := range []*Button{d.ok, d.cancel} {
		x = d.placeButton(kids, b, x, y, panel, gap)
	}
	for _, b := range slices.Backward(d.extra) {
		x = d.placeButton(kids, b, x, y, panel, gap)
	}
	return size
}

// placeButton places b, where kids hold it, to end at x and y in panel, and
// returns where the next one ends. One on its way out or in takes the part
// of its room that shows, and of the gap.
func (d *Dialog) placeButton(kids gunim.Children, b *Button, x, y float32, panel geom.Rect, gap float32) float32 {
	slot, ok := d.slots[b]
	if !ok {
		return x
	}
	kid := kids.Of(slot)
	if kid.Node() == nil {
		return x
	}
	s := kid.Layout(gunim.Loose(panel.Size()))
	kid.Place(geom.Pt(x-s.W, y-s.H))
	return x - s.W - gap*gapOf(kid)
}

// gapOf is how much of the gap beside it a dialog's button takes, 0 to 1.
func gapOf(kid gunim.Child) float32 {
	if s, ok := kid.Node().(*dialogButton); ok {
		return s.shown()
	}
	return 1
}

// panel returns the dialog's own rectangle: centred in size, or with GrowDown its top where it first stood, and
// moved as far as the user moved it.
func (d *Dialog) panel(size geom.Size, f gunim.Frame) geom.Rect {
	d.rested = d.rest(size, f)
	return d.rested.Add(d.moved(size))
}

// rest returns the panel's rectangle where the user has not moved it.
func (d *Dialog) rest(size geom.Size, f gunim.Frame) geom.Rect {
	w, h := d.laidWidth, d.height
	if w <= 0 {
		w = DialogWidth.Get(f.Theme)
	}
	if h <= 0 {
		h = DialogHeight.Get(f.Theme)
	}
	y := (size.H - h) / 2
	if d.GrowDown && d.topIn == size {
		// Down from where it stood, up only as far as keeps its bottom the margin's half from the window's.
		y = max(min(d.top, size.H-h-DialogMargin.Get(f.Theme)/2), min(y, 0))
	}
	return geom.Rc((size.W-w)/2, y, w, h)
}

// Transition implements [gunim.Transitioner]. The dialog springs in
// with a slight overshoot, and settles out without one.
func (d *Dialog) Transition(p gunim.Presence, f gunim.Frame) bool {
	switch p {
	case gunim.Entering:
		d.in.Animate(1, Bounce.Get(f.Theme))
	case gunim.Exiting:
		d.in.Animate(0, Settle.Get(f.Theme))
	case gunim.Present:
		// Settled in.
	}
	return !d.in.Active()
}

// Paint implements [gunim.Node].
func (d *Dialog) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	th := f.Theme
	t := d.in.Value()
	if t <= 0 {
		return
	}
	// The spring overshoots on the way in. The scale takes the
	// overshoot, and everything that fades stops at fully opaque.
	fade := min(t, 1)

	// The scrim darkens whatever is behind the dialog and blurs it. The
	// blur radius is tied to the same value as the fade, so the
	// background comes back into focus as the dialog leaves.
	dim := Scrim.Get(th)
	dim.A = uint8(float32(dim.A) * fade)
	full := geom.Rect{Max: box.Point()}
	closeScrim := p.Layer(paint.LayerOpts{Bounds: full, Opacity: fade, Backdrop: DialogBackdrop.Get(th) * fade})
	p.RRect(full, 0, paint.Solid(dim))
	closeScrim()

	panel := d.panel(box, f)
	radius := DialogRadius.Get(th)
	// A shake swings the panel from side to side.
	defer p.Push(paint.Translate(geom.Pt(14*d.shake.Value(), 0)))()

	// The panel fades and grows into place together. Starting at
	// [DialogGrow], near its size, makes it read as arriving; starting
	// nearer 0 would make it read as being inflated.
	// At rest it is drawn as it is, in no layer, so it stands crisp.
	if fade < 1 {
		defer p.Layer(paint.LayerOpts{Bounds: panel, Opacity: fade})()
	}
	if from := DialogGrow.Get(th); t != 1 {
		defer p.Push(paint.Scale(from+(1-from)*t, panel.Center()))()
	}

	// The shadows, the widest first, under the panel's fill, which takes
	// the one on top. They grow from under the panel as it arrives.
	shadows := d.shadows(th)
	var top paint.Shadow
	for i := len(shadows) - 1; i >= 0; i-- {
		sh := shadows[i]
		sh.Offset, sh.Blur, sh.Spread = sh.Offset.Mul(fade), sh.Blur*fade, sh.Spread*fade
		sh.Color.A = uint8(float32(sh.Color.A) * fade)
		if i == 0 {
			top = sh
		} else if sh.Color.A > 0 {
			p.ShadowRRect(panel, radius, paint.Fill{}, sh)
		}
	}
	p.ShadowRRect(panel, radius, paint.Solid(DialogFill.Get(th)), top)
	if d.Strip {
		d.paintBar(p, f, panel, radius)
	} else {
		d.paintHead(p, th, panel)
	}
	p.RRectStroke(panel, radius, paint.Fill{}, paint.Stroke{Width: 1, Color: DialogBorder.Get(th)})
	if DialogBorderLines.Get(th) >= 2 {
		// A second rule just inside the first, as a double-line box.
		const gap = 3
		inner := geom.Rect{Min: geom.Pt(panel.Min.X+gap, panel.Min.Y+gap), Max: geom.Pt(panel.Max.X-gap, panel.Max.Y-gap)}
		p.RRectStroke(inner, max(radius-gap, 0), paint.Fill{}, paint.Stroke{Width: 1, Color: DialogBorder.Get(th)})
	}

	for kid := range kids.All {
		if kid.Node() == gunim.Node(d.problem) {
			d.paintProblem(p, th, panel, kid)
		} else if !d.head.is(kid) || d.head.in {
			kid.Paint(p)
		}
	}
}

// shadows are the shadows the panel casts: [DialogShadows], or where the
// theme leaves them, their default in [DialogShadow]'s colour, which is
// their default where the theme leaves that too.
func (d *Dialog) shadows(th *theme.Live) []paint.Shadow {
	return DialogShadows.GetOr(th, d.recast(th))
}

// recast is the default of [DialogShadows] in [DialogShadow]'s colour, each as much fainter as that colour is than
// its default, made in d.cast.
func (d *Dialog) recast(th *theme.Live) []paint.Shadow {
	c, was := DialogShadow.Get(th), DialogShadow.Default().A
	out := d.cast[:0]
	for _, sh := range DialogShadows.Default() {
		if len(out) == len(d.cast) {
			break
		}
		a := float32(sh.Color.A) * float32(c.A) / float32(max(was, 1))
		sh.Color = color.NRGBA{R: c.R, G: c.G, B: c.B, A: uint8(min(a, 255))}
		out = append(out, sh)
	}
	return out
}

// paintProblem paints the words under the body, led by an alert icon, as
// far as they have faded in.
func (d *Dialog) paintProblem(p *paint.Painter, th *theme.Live, panel geom.Rect, kid gunim.Child) {
	v := min(d.problemIn.Value(), 1) * d.problemClear
	if v <= 0 || d.problem.Text == "" {
		return
	}
	if v < 1 {
		defer p.Layer(paint.LayerOpts{Bounds: panel, Opacity: v})()
	}
	if s := DialogProblemIcon.Get(th); s > 0 {
		at := panel.Min.Add(d.problemAt)
		r := geom.Rc(at.X-d.problemMark(th), at.Y+(d.problemLine-s)/2, s, s)
		drawIcon(p, th, icon.CircleAlert, r, DialogProblem.Get(th), 1)
	}
	kid.Paint(p)
}

// problemMark is the room the alert icon takes before the words under
// the body, with its gap.
func (d *Dialog) problemMark(th *theme.Live) float32 {
	if s := DialogProblemIcon.Get(th); s > 0 {
		return s + IconGap.Get(th)
	}
	return 0
}

// mark returns the icon before the title and its colour, or nil.
func (d *Dialog) mark() (*icon.Icon, theme.Token[color.NRGBA]) {
	ic, ink := d.Icon, Ink
	if d.Danger {
		ink = DialogDangerInk
		if ic == nil {
			ic = icon.TriangleAlert
		}
	}
	return ic, ink
}

// iconRoom is the room the icon takes before the title in the strip, with
// its gap.
func (d *Dialog) iconRoom(th *theme.Live) float32 {
	if ic, _ := d.mark(); ic == nil {
		return 0
	}
	return IconSize.Get(th) + IconGap.Get(th)
}

// dangerTint is the danger mark's tile: [DialogDangerTint], or where the
// theme leaves it unset, [DialogDangerInk] at that tint's alpha.
func dangerTint(th *theme.Live) color.NRGBA {
	c := DialogDangerInk.Get(th)
	c.A = uint8(uint16(c.A) * uint16(DialogDangerTint.Default().A) / 0xff)
	return DialogDangerTint.GetOr(th, c)
}

// tiled reports whether the header shows its mark on a tile: a danger
// dialog's does.
func (d *Dialog) tiled() bool { return d.Danger }

// markRoom is the room the mark takes before the title in the header,
// with its gap, or 0 without one.
func (d *Dialog) markRoom(th *theme.Live) float32 {
	switch ic, _ := d.mark(); {
	case ic == nil:
		return 0
	case d.tiled():
		return DialogMarkSize.Get(th) + DialogGap.Get(th)
	}
	return IconSize.Get(th) + IconGap.Get(th)
}

// hasBar reports whether the dialog shows a header, or a strip: it has a
// title, and the host has not left the header out.
func (d *Dialog) hasBar() bool { return d.Title != "" && !d.NoHeader }

// closes reports whether the dialog's header shows a close button.
func (d *Dialog) closes() bool { return d.hasBar() && !d.Strip && !d.NoClose }

// titleFace and titleSize are the header's title's face and size.
func (d *Dialog) titleFace(th *theme.Live) *text.Face { return headFace(DialogTitleFont, th) }

// rowHeight is the height of the header's row: the close button's, the
// title's line or the mark's tile, whichever is tallest.
func (d *Dialog) rowHeight(th *theme.Live) float32 {
	h := d.head.rowHeight(th, d.titleFace(th), d.Title, DialogTitleSize.Get(th))
	if ic, _ := d.mark(); ic != nil && d.tiled() {
		h = max(h, DialogMarkSize.Get(th))
	}
	return h
}

// barHeight is the height of the header, or the strip, or 0 without one.
// The header is the close button's inset and its row. The strip is a
// compact window title bar's height, or four fifths of a button's where
// the theme's buttons stand taller, so the bar holds its own beside them.
func (d *Dialog) barHeight(th *theme.Live) float32 {
	switch {
	case !d.hasBar():
		return 0
	case d.Strip:
		return max(TitleBarCompactHeight.Get(th), 0.8*ButtonHeight.Get(th))
	}
	return DialogCloseInset.Get(th) + d.rowHeight(th)
}

// bodyTop is where the body starts, from the panel's top: [DialogBodyGap]
// under the header, or the padding under the strip or the panel's top.
func (d *Dialog) bodyTop(th *theme.Live) float32 {
	bar := d.barHeight(th)
	if bar > 0 && !d.Strip && d.Body != nil {
		return bar + DialogBodyGap.Get(th)
	}
	return bar + DialogPadding.Get(th)
}

// indent is how far in the body stands past the padding: under the
// header's title, past its mark.
func (d *Dialog) indent(th *theme.Live) float32 {
	if !d.hasBar() || d.Strip {
		return 0
	}
	return d.markRoom(th)
}

// paintHead paints the header along the top of panel: the mark, on its
// tile for a danger dialog, and the title after it, centred down the
// close button's row. The close button paints itself.
func (d *Dialog) paintHead(p *paint.Painter, th *theme.Live, panel geom.Rect) {
	if !d.hasBar() {
		return
	}
	pad, inset := DialogPadding.Get(th), DialogCloseInset.Get(th)
	top, rowH := panel.Min.Y+inset, d.rowHeight(th)
	x := panel.Min.X + pad
	if ic, ink := d.mark(); ic != nil {
		s := IconSize.Get(th)
		if d.tiled() {
			t := DialogMarkSize.Get(th)
			tile := geom.Rc(x, top+(rowH-t)/2, t, t)
			p.RRect(tile, DialogMarkRadius.Get(th), paint.Solid(dangerTint(th)))
			drawIcon(p, th, ic, geom.Rc(tile.Min.X+(t-s)/2, tile.Min.Y+(t-s)/2, s, s), ink.Get(th), 1)
		} else {
			drawIcon(p, th, ic, geom.Rc(x, top+(rowH-s)/2, s, s), ink.Get(th), 1)
		}
		x += d.markRoom(th)
	}
	end := panel.Max.X - pad
	if d.closeRoom > 0 {
		end = panel.Max.X - inset - d.closeRoom
	}
	d.head.paintTitle(p, d.titleFace(th), d.Title, DialogTitleSize.Get(th), x, top, rowH, end-x, Ink.Get(th))
}

// title lays the title out on one line, for a panel width wide, after
// the icon: the text a window's title bar shows, in its size.
func (d *Dialog) title(f gunim.Frame, width float32) text.Paragraph {
	th := f.Theme
	style := f.TextStyle(titleSize(th))
	style.MaxLines = 1
	return d.titleText.layout(titleFace(th), d.Title, style, max(0, width-2*DialogPadding.Get(th)-d.iconRoom(th)))
}

// paintBar paints the strip across the top of panel, whose corners
// are rounded by radius: the strip's fill, in the colour of a window's
// title bar, cut to the panel's round top corners, and the icon and
// title centred in it. No line sets it off: its fill, darker than the
// panel's, does.
func (d *Dialog) paintBar(p *paint.Painter, f gunim.Frame, panel geom.Rect, radius float32) {
	th := f.Theme
	if !d.hasBar() {
		return
	}
	h := d.barHeight(th)
	fill := DialogFill.Get(th)
	strip := geom.Rect{Min: panel.Min, Max: geom.Pt(panel.Max.X, panel.Min.Y+h)}
	if radius <= h && fill.A == 0xff {
		// The bar with every corner round, as tall again as the
		// corners, and the panel's fill painted back over the part
		// below the bar: the bottom corners go, and the top ones stay
		// round with the panel's.
		p.RRect(geom.Rect{Min: strip.Min, Max: geom.Pt(strip.Max.X, strip.Max.Y+radius)}, radius, paint.Solid(MenubarFill.Get(th)))
		p.RRect(geom.Rect{Min: geom.Pt(strip.Min.X, strip.Max.Y), Max: geom.Pt(strip.Max.X, strip.Max.Y+radius)}, 0, paint.Solid(fill))
	} else {
		// Corners rounder than the bar is tall: the bar cut to the
		// panel's shape.
		func() {
			defer p.Layer(paint.LayerOpts{Bounds: panel, Opacity: 1, Clip: true, Radius: radius})()
			p.RRect(strip, 0, paint.Solid(MenubarFill.Get(th)))
		}()
	}
	title := d.title(f, panel.Size().W)
	room := d.iconRoom(th)
	x := float32(math.Round(float64(strip.Min.X + (strip.Size().W-room-title.Size.W)/2)))
	y := float32(math.Round(float64(strip.Min.Y + (h-title.Size.H)/2)))
	if ic, ink := d.mark(); ic != nil {
		s := IconSize.Get(th)
		drawIcon(p, th, ic, geom.Rc(x, strip.Min.Y+(h-s)/2, s, s), ink.Get(th), 1)
	}
	title.Paint(p, geom.Pt(x+room, y), fieldColor(TitleBarTitleInk, th, titleInk))
}

// dialogButton holds one of a dialog's buttons. It grows the button in as it
// joins the tree and shrinks it out as it leaves, and has the room of one
// whose label changes glide to the new width.
type dialogButton struct {
	anim.Group
	b *Button
	// away says the dialog does not show the button.
	away bool
	// in is how far in the button is, and wider how much wider it is laid
	// out than its label asks.
	in, wider *anim.Float
	// label and width are the button's at the last layout.
	label string
	width float32
}

func newDialogButton(b *Button) *dialogButton {
	s := &dialogButton{b: b, in: anim.NewFloat(1), wider: anim.NewFloat(0)}
	s.Add(s.in, s.wider)
	return s
}

// shown is how much of the button's room it takes, 0 to 1.
func (s *dialogButton) shown() float32 { return min(max(s.in.Value(), 0), 1) }

// Children implements [gunim.Composite].
func (s *dialogButton) Children() []gunim.Node { return []gunim.Node{s.b} }

// Transition implements [gunim.Transitioner]: the dialog sets the button off,
// and it has come or gone once it rests. It stays as it is as the dialog
// itself goes.
func (s *dialogButton) Transition(gunim.Presence, gunim.Frame) bool { return !s.in.Active() }

// Layout implements [gunim.Node].
func (s *dialogButton) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	k := kids.At(0)
	size := k.Layout(c)
	if s.label != s.b.Label {
		if s.width > 0 {
			s.wider.Jump(s.width - size.W)
			s.wider.Animate(0, Reflow.Get(f.Theme))
		}
		s.label = s.b.Label
	}
	if by := s.wider.Value(); by != 0 {
		size = k.Layout(gunim.Tight(geom.Sz(max(size.W+by, 0), size.H)))
	}
	k.Place(geom.Point{})
	s.width = size.W
	return geom.Sz(size.W*s.shown(), size.H)
}

// Paint implements [gunim.Node]: on its way, the button is drawn as small as
// its room, faded.
func (s *dialogButton) Paint(p *paint.Painter, _ gunim.Frame, box geom.Size, kids gunim.Children) {
	t := s.in.Value()
	if t < 0.001 {
		return
	}
	if t == 1 {
		kids.At(0).Paint(p)
		return
	}
	// The layer is as large as the button whole, and its focus ring.
	whole := geom.Rect{Max: geom.Pt(kids.At(0).Size().W, box.H)}
	defer p.Layer(paint.LayerOpts{Bounds: whole.Inset(geom.Uniform(-8)), Opacity: min(t, 1)})()
	defer p.Push(paint.Scale(t, geom.Pt(0, box.H/2)))()
	kids.At(0).Paint(p)
}

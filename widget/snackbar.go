package widget

import (
	"image/color"
	"slices"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// Snackbar tokens.
var (
	// SnackWidth is the widest a snackbar grows, centred in a wider page, and SnackMargin the room it leaves at the
	// page's sides and under it.
	SnackWidth  = theme.Length("snack.width", 560)
	SnackMargin = theme.Length("snack.margin", 8)
	// SnackHeight is a snackbar's least height, and SnackPadding the room at its start and above and below its
	// words.
	SnackHeight  = theme.Length("snack.height", 48)
	SnackPadding = theme.Insets("snack.padding", geom.Insets{Top: 12, Bottom: 12, Left: 16, Right: 8})
	// SnackRadius rounds its corners.
	SnackRadius = theme.Length("snack.radius", 8)
	// SnackFill, SnackInk and SnackActionInk are its ground, its words and its action's words. They stand out from
	// the page as its opposite: light on a dark theme and dark on a light one.
	SnackFill      = theme.Color("snack.fill", color.NRGBA{R: 0xe4, G: 0xe7, B: 0xee, A: 0xff})
	SnackInk       = theme.Foreground("snack.ink", color.NRGBA{R: 0x1c, G: 0x20, B: 0x28, A: 0xff})
	SnackActionInk = theme.Foreground("snack.action.ink", color.NRGBA{R: 0x2a, G: 0x5c, B: 0xc4, A: 0xff})
	// SnackEdge is a line round the card, 1 px inside it, which none is drawn where it is clear, as it is but in a
	// contrast theme.
	SnackEdge = theme.Color("snack.edge", color.NRGBA{})
	// SnackShadow is the shadow it casts over the page.
	SnackShadow = theme.Blended("snack.shadow", paint.Shadow{Offset: geom.Pt(0, 3), Blur: 10, Color: color.NRGBA{A: 0x40}},
		mixShadow)
	// SnackFor is how long a snackbar stands where its Snack gives no time. It stands twice as long while a screen
	// reader reads the window, and one with an action stands until it is used or sent away then.
	SnackFor = theme.Choice("snack.for", 4*time.Second)
	// SnackMin is the least a snackbar stands once another waits to show: a new notice cuts the one showing to it,
	// unless the one showing is [Snack.Whole].
	SnackMin = theme.Choice("snack.min", time.Second)
	// SnackLines is how many lines a snackbar's words take at most at the theme's own text size. A larger text size
	// gives them as many more as it is larger, up to SnackMostLines: 3 at 150% and 4 at 200%, so a short notice reads
	// whole there too.
	SnackLines     = theme.Number("snack.lines", 2)
	SnackMostLines = theme.Number("snack.lines.most", 4)
)

// snackFling is the speed, in logical pixels a second, past which a snackbar let go goes on the way it was swiped.
const snackFling = 800

// snackHold is how long a snackbar stands on once a finger lets it go, or the keyboard leaves its action.
const snackHold = 2 * time.Second

// later returns the later of a and b.
func later(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}

// Snack is one short notice of [Snackbars]: a line of words and an action, such as Undo.
type Snack struct {
	// Text is the notice, which wraps to two lines at most, [SnackLines], and to more at a larger text size.
	Text string
	// Action names a button at the snackbar's end, such as Undo, and OnAction runs on the UI goroutine as it is
	// pressed; a non-nil result is sent to the application as the snackbars' intent. The snackbar goes once it is.
	Action   string
	OnAction func(u *gunim.UI) gunim.Intent
	// For is how long the snackbar stands, and [SnackFor] where it is zero.
	For time.Duration
	// Whole has the snackbar stand its whole time though others wait behind it, which a new one cuts to [SnackMin]
	// otherwise: for an Undo that a person must have the time to press. One shown while a screen reader reads the
	// window then stands until it is used or sent away.
	Whole bool
}

// Snackbars holds a page, and shows short notices at its bottom, one at a time: a line of words and an action, such
// as "Deleted 2 items" and Undo. A snackbar slides up and fades in, stands for a few seconds, and slides away by
// itself. A finger's swipe sideways sends it away. A snack shown while another stands waits, and cuts the one showing
// to [SnackMin], unless that one is [Snack.Whole]. Its words take more lines at a larger text size, and its action
// stays at its end, whole.
//
// Snackbars keeps them above the bottom of the page it holds, and above the keyboard on the screen: hold in it the
// part of the window above any bar at the bottom, as a [BottomBar]'s page or a player's bar. A floating button in the
// page stands [Snackbars.Lift] higher, so the card never covers it.
//
// A snackbar never takes the keyboard as it shows, and Tab still reaches its action; once it goes, the keyboard goes
// back to where it was. It stands on while a finger or the pointer presses it, or the keyboard is on its action, and a
// press that began while it stood counts. A program's key, such as Ctrl+Z for Undo, can press the action with
// PressAction. A screen reader hears it as a status, once. While one reads the window, a snackbar stands twice as
// long, and one with an action stands until it is used, swiped away, dismissed or cut by the next.
type Snackbars struct {
	page  gunim.Node
	queue []Snack
	card  *snackCard
	// now is the time of the last frame.
	now time.Time
	// outside is the node that last had the keyboard outside the card, to give it back to.
	outside gunim.Node
	// lift is how far up from the page's bottom the card reaches, from the last layout.
	lift float32
}

// Lift returns how far up the snackbar showing reaches now, as it slides in and out, from the page's bottom or the
// keyboard's top where the keyboard is up, and 0 with none: a floating button in the page stands that much higher,
// so the card never covers it. It is from the last layout, a frame behind at most.
func (s *Snackbars) Lift() float32 { return s.lift }

// NewSnackbars returns page with no notices over it.
func NewSnackbars(page gunim.Node) *Snackbars { return &Snackbars{page: page} }

// Page returns the page the snackbars stand over.
func (s *Snackbars) Page() gunim.Node { return s.page }

// Show shows snack once those before it have gone, and sends no intent.
func (s *Snackbars) Show(snack Snack, u *gunim.UI) {
	s.queue = append(s.queue, snack)
	u.Invalidate()
}

// Showing reports whether a snackbar stands, or is on its way in.
func (s *Snackbars) Showing() bool { return s.card != nil && !s.card.going }

// Waiting returns how many snacks wait for the one showing to go.
func (s *Snackbars) Waiting() int { return len(s.queue) }

// Dismiss sends the snackbar showing away at once, and sends no intent, even with a press held on its action. The
// next waiting shows once it has gone.
func (s *Snackbars) Dismiss(u *gunim.UI) {
	if s.card != nil {
		s.card.leave(0, u)
	}
}

// PressAction presses the action of the snackbar showing, as for a program's key such as Ctrl+Z, and reports
// whether there was one.
func (s *Snackbars) PressAction(u *gunim.UI) bool {
	if s.card == nil || s.card.going || s.card.snack.Action == "" {
		return false
	}
	s.card.press(u)
	return true
}

// Children implements [gunim.Composite]: the page, and the snackbar showing.
func (s *Snackbars) Children() []gunim.Node {
	if s.card != nil {
		return []gunim.Node{s.page, s.card}
	}
	return []gunim.Node{s.page}
}

// WakeIn implements [gunim.Waker]: the frame the snackbar showing is to go.
func (s *Snackbars) WakeIn() time.Duration {
	c := s.card
	if c == nil || c.going || c.until.IsZero() || c.forever {
		if c == nil && len(s.queue) > 0 {
			return time.Millisecond
		}
		return 0
	}
	return max(c.until.Sub(s.now), time.Millisecond)
}

// Layout implements [gunim.Node]: the page whole, and the snackbar at its bottom, above the keyboard.
func (s *Snackbars) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	size := fillOr(c, geom.Sz(390, 700))
	s.now = f.Now
	u := f.UI()
	if s.card != nil && kids.Of(s.card).Node() == nil {
		// The one before has gone.
		s.card = nil
	}
	if s.card == nil && len(s.queue) > 0 && u != nil {
		s.card = newSnackCard(s, s.queue[0])
		s.queue = slices.Delete(s.queue, 0, 1)
		k := kids.Build(s.card)
		k.Layout(gunim.Tight(size))
		k.Place(geom.Point{})
	}
	if u != nil {
		if fo := u.Focused(); fo != nil && (s.card == nil || !u.HasFocus(s.card)) {
			s.outside = fo
		}
	}
	// The card first, so the page lays out with its lift.
	s.lift = 0
	if s.card != nil {
		if k := kids.Of(s.card); k.Node() != nil {
			k.Layout(gunim.Tight(size))
			k.Place(geom.Point{})
			s.lift = s.card.lift
		}
		c := s.card
		if len(s.queue) > 0 && !c.going && !c.until.IsZero() && !c.snack.Whole {
			// Another waits: this one stands SnackMin from when it came, at most.
			if end := c.since.Add(SnackMin.Get(f.Theme)); c.forever || c.until.After(end) {
				c.until, c.forever = end, false
			}
		}
		if held := c.swipe.on || (c.action != nil && (c.action.held || u != nil && u.Focused() == gunim.Node(c.action))); held &&
			!c.going && !c.until.IsZero() {
			// A finger or the pointer on the card, or the keyboard on its action, holds it a moment past.
			c.until = later(c.until, f.Now.Add(snackHold))
		}
		if !c.going && !c.forever && !c.until.IsZero() && !f.Now.Before(c.until) && u != nil {
			c.leave(0, u)
		}
	}
	if k := kids.Of(s.page); k.Node() != nil {
		k.Layout(gunim.Tight(size))
		k.Place(geom.Point{})
	}
	return size
}

// giveBack gives the keyboard, which was on the card as it went, back to where it was before, or else to the page.
func (s *Snackbars) giveBack(u *gunim.UI) {
	if n := s.outside; n != nil && u.Presence(n) != gunim.Exiting {
		u.Focus(n)
		return
	}
	u.FocusFirst(s.page)
}

// Paint implements [gunim.Node].
func (s *Snackbars) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	for k := range kids.All {
		k.Paint(p)
	}
}

// snackCard is a snackbar: it fills the page's box, so it knows where the page's bottom is, and takes the pointer
// only on its card.
type snackCard struct {
	anim.Group
	s      *Snackbars
	snack  Snack
	words  *snackWords
	action *Button
	// in slides the card up and fades it in, from 0 to 1, and dx is how far it stands aside, swiped.
	in, dx *anim.Float
	// going says it is on its way out, until when it is to go, from since, when it first stood, and forever that
	// it stands until it is used or sent away.
	going, forever bool
	until, since   time.Time
	// lift is how far up from the box's bottom, or the keyboard's top, the card reaches, as far as it has come in.
	lift float32
	// card is the card's place, from the last layout.
	card geom.Rect
	// swipe follows a finger's swipe sideways.
	swipe struct {
		on    bool
		trail anim.Trail
	}
	place windowPlace
}

func newSnackCard(s *Snackbars, snack Snack) *snackCard {
	c := &snackCard{s: s, snack: snack, in: anim.NewFloat(0), dx: anim.NewFloat(0)}
	c.Add(c.in, c.dx)
	c.words = &snackWords{NewLabel(snack.Text)}
	c.words.Color = SnackInk
	if snack.Action != "" {
		c.action = NewButton(snack.Action)
		c.action.Ghost, c.action.Ink, c.action.KeepFocus = true, SnackActionInk, true
		c.action.OnClick = func(u *gunim.UI) gunim.Intent {
			c.press(u)
			return nil
		}
	}
	return c
}

// press runs the action and sends the card away. A card on its way out takes no press: its time waits for a press
// held on its action to be let go, but Dismiss and a swipe send it away at once, and a press held then runs nothing.
func (c *snackCard) press(u *gunim.UI) {
	if c.going {
		return
	}
	c.leave(0, u)
	if c.snack.OnAction != nil {
		send(u, c.s, c.snack.OnAction(u))
	}
}

// leave sends the card away: down where side is 0, and off to that side otherwise.
func (c *snackCard) leave(side float32, u *gunim.UI) {
	if c.going || u == nil {
		return
	}
	c.going = true
	th := u.Theme()
	if side != 0 {
		c.dx.Retarget(side*(c.card.Size().W+c.card.Min.X+SnackMargin.Get(th)), Settle.Get(th))
	}
	had := u.HasFocus(c)
	u.Remove(c)
	if had {
		c.s.giveBack(u)
	}
	u.Invalidate()
}

// snackWords are a snackbar's words, which a screen reader hears as the card's status, and not again.
type snackWords struct{ *Label }

// Access implements [gunim.Accessible]: nothing of its own.
func (w *snackWords) Access() access.Info { return access.Info{Role: access.RoleNone} }

// KeepsFocus implements [gunim.FocusKeeper]: a snackbar takes no keyboard as it is shown or pressed.
func (c *snackCard) KeepsFocus() {}

// Children implements [gunim.Composite]: the words, and the action.
func (c *snackCard) Children() []gunim.Node {
	if c.action != nil {
		return []gunim.Node{c.words, c.action}
	}
	return []gunim.Node{c.words}
}

// Covers implements [gunim.Shaped]: the card takes the pointer, and the page round it keeps it.
func (c *snackCard) Covers(p geom.Point) bool {
	r := c.card.Add(geom.Pt(c.dx.Value(), 0))
	return r.Contains(p)
}

// Transition implements [gunim.Transitioner]: the card slides up and fades in, and slides down, or aside, and fades
// out.
func (c *snackCard) Transition(p gunim.Presence, f gunim.Frame) bool {
	switch p {
	case gunim.Entering:
		if c.in.Target() != 1 {
			c.in.Animate(1, Settle.Get(f.Theme))
		}
	case gunim.Exiting:
		c.going = true
		if c.in.Target() != 0 && c.dx.Target() == 0 {
			c.in.Animate(0, Settle.Get(f.Theme))
		}
		if c.dx.Target() != 0 {
			return !c.dx.Active()
		}
		return !c.in.Active() || c.in.Value() <= 0.01
	case gunim.Present:
	}
	return !c.in.Active()
}

// Handle implements [gunim.Handler]: a finger's swipe sideways.
func (c *snackCard) Handle(e input.Event, u *gunim.UI) bool {
	switch e := e.(type) {
	case input.Scroll:
		if !e.Touch || e.Fling || c.going {
			return e.Touch && c.swipe.on
		}
		if !c.swipe.on {
			if abs32(e.Delta.X) <= abs32(e.Delta.Y) {
				return false
			}
			c.swipe.on = true
			c.swipe.trail = anim.Trail{}
		}
		c.dx.Jump(c.dx.Value() + e.Delta.X)
		c.swipe.trail.Add(geom.Pt(c.dx.Value(), 0), e.Time)
		u.Invalidate()
		return true
	case input.ScrollEnd:
		if !c.swipe.on {
			return false
		}
		c.swipe.on = false
		v := c.swipe.trail.Velocity(e.Time).X
		x := c.dx.Value()
		anim.Fling(c.dx, v, anim.Decay{})
		switch {
		case x > c.card.Size().W/3 && v > -snackFling, v > snackFling:
			c.leave(1, u)
		case x < -c.card.Size().W/3 && v < snackFling, v < -snackFling:
			c.leave(-1, u)
		default:
			c.dx.Retarget(0, Settle.Get(u.Theme()))
		}
		u.Invalidate()
		return true
	}
	return false
}

// DragsTouch implements [gunim.TouchDragger]: while a finger swipes the card, the swipe is the card's.
func (c *snackCard) DragsTouch() bool { return c.swipe.on }

// Layout implements [gunim.Node]: the card at the bottom of the page's box, above the keyboard, its words beside
// its action. The first layout starts its time.
func (c *snackCard) Layout(cs gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	th := f.Theme
	size := cs.Max
	_, kb := c.place.under(f)
	margin := SnackMargin.Get(th)
	pad := SnackPadding.Get(th)
	w := max(min(SnackWidth.Get(th), size.W-2*margin), 0)
	actionW, actionH := float32(0), float32(0)
	ak := gunim.Child{}
	lines := snackLines(th)
	c.words.MaxLines = lines
	wk := kids.Of(c.words)
	words := func(room float32) geom.Size {
		room = max(room, 0)
		return wk.Layout(gunim.Constraints{Min: geom.Sz(room, 0), Max: geom.Sz(room, size.H)})
	}
	var ws geom.Size
	stacked := false
	if c.action != nil {
		ak = kids.Of(c.action)
		label, _ := c.action.Widths(th)
		s := ak.Layout(gunim.Loose(geom.Sz(w/2, size.H)))
		actionW, actionH = s.W, max(s.H, SnackHeight.Get(th))
		ws = words(w - pad.Left - pad.Right - actionW)
		// With large text, words that need more lines beside the action than SnackLines, or an action wider than
		// half the card, take a line of their own: the words the card's width, and the action whole under them at
		// its end.
		least := int(SnackLines.Get(th) + 0.5)
		p := c.words.laid.p
		crowded := c.words.laid.ok && lines > least && (p.Truncated || len(p.Lines) > least)
		if stacked = crowded || label > w/2+0.5; stacked {
			s = ak.Layout(gunim.Loose(geom.Sz(w-pad.Left-pad.Right, size.H)))
			actionW, actionH = s.W, max(s.H, SnackHeight.Get(th))
			ws = words(w - 2*pad.Left)
		}
	} else {
		ws = words(w - pad.Left - pad.Right)
	}
	h := max(SnackHeight.Get(th), ws.H+pad.Top+pad.Bottom, actionH)
	if stacked {
		h = pad.Top + ws.H + actionH
	}
	t := clamp01(c.in.Value())
	y := size.H - kb - margin - h + (1-t)*(h+margin)
	c.lift = max(size.H-kb-y, 0)
	c.card = geom.Rc((size.W-w)/2, y, w, h)
	dx := c.dx.Value()
	if stacked {
		wk.Place(geom.Pt(c.card.Min.X+pad.Left+dx, y+pad.Top))
	} else {
		wk.Place(geom.Pt(c.card.Min.X+pad.Left+dx, y+(h-ws.H)/2))
	}
	if c.action != nil {
		ak.Layout(gunim.Tight(geom.Sz(actionW, actionH)))
		ay := y + (h-actionH)/2
		if stacked {
			ay = y + pad.Top + ws.H
		}
		ak.Place(geom.Pt(c.card.Max.X-pad.Right-actionW+dx, ay))
	}
	if c.until.IsZero() && f.UI() != nil {
		d := c.snack.For
		if d <= 0 {
			d = SnackFor.Get(th)
		}
		if f.UI().ScreenReader() {
			// A reader has to hear it and reach the action: one with an action waits for it.
			d *= 2
			c.forever = c.snack.Action != ""
		}
		c.since, c.until = f.Now, f.Now.Add(d)
	}
	return size
}

// snackLines is how many lines a snackbar's words take at most: SnackLines, and as many more as the text is larger, up
// to SnackMostLines.
func snackLines(th *theme.Live) int {
	least := max(int(SnackLines.Get(th)+0.5), 1)
	most := max(int(SnackMostLines.Get(th)+0.5), least)
	n := int(SnackLines.Get(th)*theme.TextScale.Get(th) + 0.5)
	return min(max(n, least), most)
}

// Paint implements [gunim.Node]: the card with its shadow, faded as far as it has come in, or as far aside as it
// has been swiped, then its words and action.
func (c *snackCard) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	th := f.Theme
	c.place.note(f, c)
	t := clamp01(c.in.Value())
	dx := c.dx.Value()
	if w := c.card.Size().W; w > 0 {
		t *= clamp01(1 - abs32(dx)/w)
	}
	if t <= 0.01 {
		return
	}
	card := c.card.Add(geom.Pt(dx, 0))
	if t < 1 {
		defer p.Layer(paint.LayerOpts{Bounds: card.Inset(geom.Uniform(-16)), Opacity: t})()
	}
	r := SnackRadius.Get(th)
	p.ShadowRRect(card, r, paint.Solid(SnackFill.Get(th)), SnackShadow.Get(th))
	if e := SnackEdge.Get(th); e.A > 0 {
		p.RRectStroke(card, r, paint.Fill{}, paint.Stroke{Width: devicePixels(p, 1), Color: e})
	}
	for k := range kids.All {
		k.Paint(p)
	}
}

// Access implements [gunim.Accessible]: a status, which a screen reader reads as it shows.
func (c *snackCard) Access() access.Info {
	return access.Info{Role: access.RoleStatus, Name: c.snack.Text, Bounds: c.card}
}

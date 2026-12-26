package widget

import (
	"image/color"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// BottomSheet tokens.
var (
	// SheetWidth is the widest a sheet grows, centred in a wider window, and SheetTop the room it leaves above
	// itself when full.
	SheetWidth = theme.Length("sheet.width", 640)
	SheetTop   = theme.Length("sheet.top", 24)
	// SheetHalf is the share of the window's height a sheet stands at when half open.
	SheetHalf = theme.Number("sheet.half", 0.5)
	// SheetBackFollow is how far, as a share of its height, a sheet sinks as a phone's back gesture goes, before the
	// Back takes it the rest of the way down.
	SheetBackFollow = theme.Number("sheet.back.follow", 0.2)
	// SheetPadding is the room before the title and under the body. Under a body the sheet holds in a scroll of its
	// own, the room is in the scroll, after the last row: a body taller than the sheet is cut at the panel's edge,
	// and scrolled to its end shows the room under it. A body that scrolls itself keeps the room outside it.
	SheetPadding = theme.Length("sheet.padding", 16)
	// SheetBodyPadding is the room round the body, inside the panel: at its sides as much as before the title, so
	// the body's rows line up with it.
	SheetBodyPadding = theme.Insets("sheet.body.padding", geom.Insets{Top: 8, Left: 16, Right: 16})
	// SheetHandleWidth and SheetHandleHeight size the handle along the top, in SheetHandle, or [Placeholder] where
	// a theme leaves SheetHandle unset, and SheetHandleTop is
	// the room above it, and between it and the title's row.
	SheetHandleWidth  = theme.Length("sheet.handle.width", 36)
	SheetHandleHeight = theme.Length("sheet.handle.height", 4)
	SheetHandleTop    = theme.Length("sheet.handle.top", 8)
	SheetHandle       = theme.Color("sheet.handle", color.NRGBA{R: 0x8a, G: 0x90, B: 0x9c, A: 0xff})
	// SheetTitleFont and SheetTitleSize set the title. Unset, the font is [BoldFont], or [Font] where a theme sets
	// Font and leaves BoldFont.
	SheetTitleFont = theme.Choice[*text.Face]("sheet.title.font", nil)
	SheetTitleSize = theme.FontSize("sheet.title.size", 15)
	// SheetCloseBox is the size of the close button's box, square, centred where the cross stands: what a press
	// lands on. Unset, 0, it is a small button's height. [Touch] sets it to 48, a finger's target.
	SheetCloseBox = theme.Length("sheet.close.box", 0)
	// SheetFill fills the sheet, SheetEdge draws a hairline along its top, and SheetShadow is the shadow it casts
	// up over the page. SheetRadius rounds its top corners. Where a theme leaves them unset, the fill and the edge
	// are [DialogFill] and [DialogBorder], and the shadow is cast in [DialogShadow]'s colour, as much fainter as that
	// is than its default.
	SheetFill   = theme.Color("sheet.fill", color.NRGBA{R: 0x1d, G: 0x20, B: 0x28, A: 0xff})
	SheetEdge   = theme.Color("sheet.edge", color.NRGBA{R: 0x3a, G: 0x40, B: 0x50, A: 0xff})
	SheetShadow = theme.Blended("sheet.shadow", paint.Shadow{Offset: geom.Pt(0, -8), Blur: 32, Color: color.NRGBA{A: 0x66}},
		mixShadow)
	SheetRadius = theme.Length("sheet.radius", 14)
	// SheetExpand and SheetCollapse name a screen reader's actions that open a sheet full and take it back to half.
	SheetExpand   = theme.Choice("sheet.expand", "Expand")
	SheetCollapse = theme.Choice("sheet.collapse", "Collapse")
)

// sheetFling is the speed, in logical pixels a second, past which a sheet let go goes on the way it was flung.
const sheetFling = 600

// BottomSheet is a modal panel that slides up over the page from the bottom of the window, with a handle along its
// top, a header under it with the title at the start and a close button at the end, and a body under a rule that
// scrolls. It stands half open, or full where its body is taller
// than that, and as tall as its body where that is shorter. In a window wider than SheetWidth it stands centred.
//
// A drag on the handle or the title moves the sheet with the finger or the mouse, and it springs on, as it is let
// go, to the nearer of half and full, or on the way it was flung. A drag up on the body of a sheet below full opens
// the sheet full first, and the body scrolls with the rest. A drag down scrolls the body back to its top first, and
// the rest takes the sheet down. A fling down closes it from half, and so do the close button, a tap on the page above it, Escape and a phone's Back. The
// sheet keeps itself and the field being typed in above the keyboard on the screen.
//
// Mounted, as with [gunim.UI.Insert] over the window's root, it slides up, takes the keyboard and holds it until it
// closes, and then gives it back. With the keyboard on the sheet itself, Up opens it full and Down takes it back to
// half. Tab goes into the body.
type BottomSheet struct {
	anim.Group
	// Title shows in the header, under the handle, with a close button at its end, and names the sheet for a
	// screen reader. A sheet without a title has the handle alone along its top.
	Title string
	// NoClose leaves the close button out of the header.
	NoClose bool
	// OnDismiss runs on the UI goroutine as the user closes the sheet; a non-nil result is sent to the application
	// as the sheet's intent. The sheet closes itself.
	OnDismiss func(u *gunim.UI) gunim.Intent

	body   gunim.Node
	scroll *Scroll
	// pos is how far up the sheet stands, from the bottom of the room it keeps above the keyboard.
	pos *anim.Float
	// full says it rests full rather than half, and arrive that it is to spring up once it knows its height;
	// following says it follows a phone's back gesture under way.
	full, arrive, laid, following bool
	// half and top are the heights it rests at, from the last layout, header the height of its handle and title,
	// and pad the room it keeps under its body.
	half, top, header, pad float32
	// box is the sheet's whole size, panel the panel's place in it, and keyboard how far up the keyboard
	// reaches into it, from the last layout.
	box      geom.Size
	panel    geom.Rect
	keyboard float32
	// drag follows the pointer dragging the sheet by its top, or a finger's scrolls the body left over: whether one
	// is under way, where the sheet and the pointer stood as it began, and the trail for its speed.
	drag struct {
		on, scrolls bool
		from, start float32
		trail       anim.Trail
		moved       float32
		// lift says a finger's drag up on the body opens the sheet full before the body scrolls.
		lift bool
	}
	// place is where the sheet stood in the window as it was last painted: the shade covers the whole window.
	place windowPlace
	// closeRoom is the room the close button took from the end of the title's row at the last layout.
	closeRoom float32
	// title is the title laid out on two lines at most at titleRoom, the room its row leaves it, and rowH the row's
	// height, from the last layout.
	titleText laidText
	titleRoom float32
	rowH      float32
	outside   Clicker
	ring      *anim.Float
	head      panelHead
	// live is the window's live theme, kept from Layout for Access, which has no frame.
	live *theme.Live
}

// th is the window's live theme, or nil before the first layout.
func (s *BottomSheet) th() *theme.Live { return s.live }

// NewBottomSheet returns a sheet titled title holding body, which may be nil. Mount it, and it slides up half
// open.
func NewBottomSheet(title string, body gunim.Node) *BottomSheet {
	s := &BottomSheet{Title: title, body: body, pos: anim.NewFloat(0), ring: anim.NewFloat(0)}
	s.Add(s.pos, s.ring)
	s.head = newPanelHead(func(u *gunim.UI) gunim.Intent {
		s.dismiss(u)
		return nil
	})
	return s
}

// Body returns what the sheet holds.
func (s *BottomSheet) Body() gunim.Node { return s.body }

// Expanded reports whether the sheet stands full, or is on its way there.
func (s *BottomSheet) Expanded() bool { return s.full }

// SetExpanded opens the sheet full, or takes it back to half, and sends no intent. Once laid out it springs there;
// before, it opens that way. A sheet whose body fits in half stays as tall as its body.
func (s *BottomSheet) SetExpanded(full bool, u *gunim.UI) {
	if s.full == full {
		return
	}
	s.full = full
	if !s.laid || u == nil || s.arrive {
		return
	}
	s.pos.Animate(s.rest(), Settle.Get(u.Theme()))
	u.Invalidate()
}

// Close slides the sheet away, and sends no intent.
func (s *BottomSheet) Close(u *gunim.UI) {
	if u != nil {
		u.Remove(s)
	}
}

// dismiss closes the sheet for the user, sending what OnDismiss makes.
func (s *BottomSheet) dismiss(u *gunim.UI) {
	if u.Presence(s) == gunim.Exiting {
		return
	}
	var what gunim.Intent
	if s.OnDismiss != nil {
		what = s.OnDismiss(u)
	}
	u.Remove(s)
	send(u, s, what)
}

// rest is the height the sheet rests at now.
func (s *BottomSheet) rest() float32 {
	if s.full {
		return s.top
	}
	return s.half
}

// held is the body as the sheet holds it: in a scroll, unless it scrolls itself.
func (s *BottomSheet) held() gunim.Node {
	switch b := s.body.(type) {
	case *Scroll:
		return b
	case interface{ Offset() float32 }:
		return s.body
	}
	if s.scroll == nil {
		s.scroll = NewScroll(s.body)
	}
	return s.scroll
}

// Children implements [gunim.Composite]: the body, and the close button.
func (s *BottomSheet) Children() []gunim.Node {
	var out []gunim.Node
	if s.body != nil {
		out = append(out, s.held())
	}
	return append(out, s.head.kids(s.closes())...)
}

// closes reports whether the header shows a close button.
func (s *BottomSheet) closes() bool { return s.Title != "" && !s.NoClose }

// bodyKid returns the body among kids, or false without one.
func (s *BottomSheet) bodyKid(kids gunim.Children) (gunim.Child, bool) {
	if s.body == nil {
		return gunim.Child{}, false
	}
	held := s.held()
	for k := range kids.All {
		if k.Node() == held {
			return k, true
		}
	}
	return gunim.Child{}, false
}

// Modal implements [gunim.Modal].
func (s *BottomSheet) Modal() bool { return true }

// Focusable implements [gunim.Focusable]: the sheet takes the keyboard as it opens.
func (s *BottomSheet) Focusable() bool { return true }

// TakesEscape implements [gunim.EscapeTaker]: Escape and Back close the sheet.
func (s *BottomSheet) TakesEscape(*gunim.UI) bool { return true }

// DragsTouch implements [gunim.TouchDragger]: a finger on the handle or the title drags the sheet.
func (s *BottomSheet) DragsTouch() bool { return s.drag.on && !s.drag.scrolls }

// ClaimsPointer implements [gunim.PointerClaimer]: while a finger has taken the sheet down from where it rests, or
// drags it up from half, its scrolls move the sheet before the body scrolls.
func (s *BottomSheet) ClaimsPointer(geom.Point) bool {
	return s.drag.lift || s.drag.on && s.drag.scrolls && s.pos.Value() < s.rest()-0.5
}

// Overhear implements [gunim.Overhearer]. A finger's scroll mostly up on the body of a sheet below full is the
// sheet's before the body's, so the sheet opens full first. A press, by a finger or the mouse, ends a drag whose end
// went unheard.
func (s *BottomSheet) Overhear(e input.Event, u *gunim.UI) {
	if s.drag.lift && !s.drag.on {
		// The scroll the sheet claimed went to a node drawn over it: the claim ends.
		s.drag.lift = false
	}
	switch e := e.(type) {
	case input.PointerDown:
		if s.drag.on && s.drag.scrolls {
			s.letGo(e.Time, true, u)
		}
	case input.Scroll:
		if !e.Touch || e.Fling || -e.Delta.Y <= abs32(e.Delta.X) || s.drag.lift || s.top <= s.half+0.5 ||
			s.pos.Target() >= s.top-0.5 {
			return
		}
		at, ok := u.Bounds(s)
		if !ok {
			return
		}
		p := e.Pos.Sub(at.Min)
		if s.outsideAt(p) < 0 && !s.onTop(p) && !away(p) {
			s.drag.lift = true
		}
	}
}

// Transition implements [gunim.Transitioner]: the sheet slides up as it arrives, with no overshoot, and down as it goes.
func (s *BottomSheet) Transition(p gunim.Presence, f gunim.Frame) bool {
	switch p {
	case gunim.Entering:
		if !s.laid {
			s.arrive = true
		}
		return !s.arrive && !s.pos.Active()
	case gunim.Exiting:
		s.endDrag()
		// A sheet closed in the middle of a back gesture, by its end or by the program, follows it no more.
		s.following = false
		if s.pos.Target() != 0 {
			s.pos.Retarget(0, Settle.Get(f.Theme))
		}
		return !s.pos.Active() || s.pos.Value() <= 0.5
	case gunim.Present:
	}
	return true
}

// onTop reports whether p lies on the sheet's handle or title.
func (s *BottomSheet) onTop(p geom.Point) bool {
	r := s.panel
	return p.X >= r.Min.X && p.X < r.Max.X && p.Y >= r.Min.Y && p.Y < r.Min.Y+s.header
}

// Handle implements [gunim.Handler].
func (s *BottomSheet) Handle(e input.Event, u *gunim.UI) bool {
	th := u.Theme()
	switch e := e.(type) {
	case input.PointerDown:
		if e.Button != input.ButtonPrimary {
			return true
		}
		switch {
		case s.outsideAt(e.Pos) > 0:
			s.outside.Press(e, 1)
		case s.onTop(e.Pos):
			s.startDrag(e.Pos.Y, e.Time, false)
		}
		return true
	case input.PointerMove:
		if s.drag.on && !s.drag.scrolls {
			s.drag.trail.Add(geom.Pt(0, e.Pos.Y), e.Time)
			s.moveTo(s.drag.from+s.drag.start-e.Pos.Y, u)
		}
		return true
	case input.PointerUp:
		if s.drag.on && !s.drag.scrolls {
			s.letGo(e.Time, away(e.Pos), u)
			return true
		}
		if s.outside.Release(e, s.outsideAt(e.Pos)) {
			s.dismiss(u)
		}
		return true
	case input.Scroll:
		// A finger on the page above the sheet moves nothing.
		if e.Touch && !e.Fling && e.Delta.Y != 0 && (s.drag.on || s.outsideAt(e.Pos) < 0) {
			if !s.drag.on {
				s.startDrag(0, e.Time, true)
			}
			s.drag.moved -= e.Delta.Y
			s.drag.trail.Add(geom.Pt(0, -s.drag.moved), e.Time)
			s.moveTo(s.drag.from+s.drag.moved, u)
			if s.drag.lift && s.pos.Value() >= s.top-0.5 {
				// Full: the body scrolls with the rest of the drag.
				s.drag.lift = false
			}
		}
		return true
	case input.ScrollEnd:
		if s.drag.on && s.drag.scrolls {
			s.letGo(e.Time, false, u)
		}
		return false
	case input.KeyPress:
		switch {
		case e.Key == input.KeyEscape && e.Mods == 0:
			s.dismiss(u)
		case e.Key == input.KeyUp && e.Mods == 0 && u.Focused() == gunim.Node(s):
			s.SetExpanded(true, u)
		case e.Key == input.KeyDown && e.Mods == 0 && u.Focused() == gunim.Node(s):
			s.SetExpanded(false, u)
		default:
			// A modal keeps the keys pressed in it, and the window's menus shut.
			return e.Key == input.KeyF10 || e.Mods.Has(input.ModAlt)
		}
		return true
	case input.AltTapped:
		return true
	case input.BackGesture:
		return s.follow(e, u)
	case input.FocusRing:
		s.ring.Animate(ringTo(e), RingFade.Get(th))
		u.Invalidate()
		return true
	case input.FocusLost:
		s.ring.Animate(0, RingFade.Get(th))
	}
	return false
}

// follow sinks the sheet as a phone's back gesture goes, and puts it back where it is called off, and reports
// whether it follows it. The Back, as Escape, closes it from where it stands.
func (s *BottomSheet) follow(e input.BackGesture, u *gunim.UI) bool {
	switch e.Phase {
	case input.BackStarted:
		if s.drag.on || s.arrive || !s.laid || u.Presence(s) == gunim.Exiting {
			return false
		}
		s.following = true
	case input.BackMoved:
		if !s.following {
			return false
		}
	case input.BackCancelled:
		if s.following {
			s.following = false
			s.pos.Animate(s.rest(), Settle.Get(u.Theme()))
			u.Invalidate()
		}
		return true
	}
	s.pos.Jump(s.rest() * (1 - clamp01(e.Progress)*SheetBackFollow.Get(u.Theme())))
	u.Invalidate()
	return true
}

// outsideAt is 1 where p lies off the panel, and -1 on it, or at [input.Away], where a finger that went on to
// scroll lets go.
func (s *BottomSheet) outsideAt(p geom.Point) int {
	if away(p) {
		return -1
	}
	if p.Y < s.panel.Min.Y || p.X < s.panel.Min.X || p.X >= s.panel.Max.X {
		return 1
	}
	return -1
}

// startDrag starts a drag of the sheet from where it stands, by the pointer at y, or by a finger's scrolls.
func (s *BottomSheet) startDrag(y float32, at time.Time, scrolls bool) {
	s.following = false
	s.drag.on, s.drag.scrolls = true, scrolls
	s.drag.from, s.drag.start, s.drag.moved = s.pos.Value(), y, 0
	s.drag.trail = anim.Trail{}
	s.drag.trail.Add(geom.Pt(0, y), at)
	s.pos.Jump(s.drag.from)
}

// endDrag forgets a drag under way.
func (s *BottomSheet) endDrag() { s.drag.on, s.drag.scrolls, s.drag.lift = false, false, false }

// moveTo puts the sheet at height h, as dragged: past full it gives less the further it goes.
func (s *BottomSheet) moveTo(h float32, u *gunim.UI) {
	if over := h - s.top; over > 0 {
		h = s.top + over/(1+over/40)
	}
	s.pos.Jump(max(h, 0))
	u.Invalidate()
}

// letGo ends a drag let go at t: the sheet springs on with the pointer's speed to the rest it is nearer, or on the
// way it was flung, or closes. A drag called off springs back.
func (s *BottomSheet) letGo(t time.Time, off bool, u *gunim.UI) {
	th := u.Theme()
	// Down the screen is positive, for the pointer and for a finger's scrolls alike.
	v := s.drag.trail.Velocity(t).Y
	s.endDrag()
	at := s.pos.Value()
	to := s.rest()
	switch {
	case off:
	case v > sheetFling && at <= s.half+1, at < s.half/2 && v >= -sheetFling:
		anim.Fling(s.pos, -v, anim.Decay{})
		s.dismiss(u)
		return
	case v > sheetFling:
		s.full = false
	case v < -sheetFling:
		s.full = s.top > s.half
	default:
		s.full = s.top > s.half && at > (s.half+s.top)/2
	}
	if !off {
		to = s.rest()
	}
	anim.Fling(s.pos, -v, anim.Decay{})
	s.pos.Retarget(to, Settle.Get(th))
	u.Invalidate()
}

// headerHeight is the height of the handle, and of the title's row and the rule under it where the sheet has a
// title.
func (s *BottomSheet) headerHeight(th *theme.Live) float32 {
	gap := SheetHandleTop.Get(th)
	h := gap + SheetHandleHeight.Get(th)
	if s.Title != "" {
		h += gap + s.rowH + gap + 1
	}
	return h
}

// rowHeight is the height of the title's row: the title on two lines at most, at the room the row leaves it, and
// at least the close button's box.
func (s *BottomSheet) rowHeight(f gunim.Frame) float32 {
	th := f.Theme
	h := s.head.rowHeight(th, headFace(SheetTitleFont, th), s.Title, SheetTitleSize.Get(th))
	if s.closes() {
		h = max(h, s.closeBox(th))
	}
	if s.Title == "" || s.titleRoom <= 0 {
		return h
	}
	st := f.TextStyle(SheetTitleSize.Get(th))
	st.MaxLines = 2
	p := s.titleText.layout(headFace(SheetTitleFont, th), s.Title, st, s.titleRoom)
	return max(h, p.Size.H)
}

// closeBox is the close button's box, square, in th.
func (s *BottomSheet) closeBox(th *theme.Live) float32 {
	if b := SheetCloseBox.Get(th); b > 0 {
		return b
	}
	return ButtonSmallHeight.Get(th)
}

// layTitle works out the room the title's row leaves the title in a panel w wide, and the row's height.
func (s *BottomSheet) layTitle(w float32, f gunim.Frame) {
	th := f.Theme
	pad := SheetPadding.Get(th)
	s.titleRoom = w - 2*pad
	if s.closes() {
		s.titleRoom = w - pad - DialogCloseInset.Get(th) - ButtonSmallHeight.Get(th) - IconGap.Get(th)
	}
	s.titleRoom = max(s.titleRoom, 0)
	s.rowH = s.rowHeight(f)
}

// Layout implements [gunim.Node]: the sheet fills the room it is given, for the shade over the page, and stands its
// panel at the bottom, above the keyboard.
func (s *BottomSheet) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	th := f.Theme
	size := fillOr(c, geom.Sz(390, 700))
	safe, kb := s.place.under(f)
	s.box, s.keyboard, s.live = size, kb, th
	room := max(size.H-kb, 0)
	w := min(size.W, SheetWidth.Get(th))
	x := (size.W - w) / 2
	s.layTitle(w, f)
	s.header = s.headerHeight(th)
	pad := SheetPadding.Get(th)
	// Under the keyboard the system's bars are covered already.
	s.pad = pad
	if kb <= 0 {
		s.pad += safe
	}
	s.head.keep(s.closes(), s, f, kids)
	in := SheetBodyPadding.Get(th)
	bodyW := max(w-in.Left-in.Right, 0)
	body, hasBody := s.bodyKid(kids)
	// The room under the body: inside the sheet's own scroll, which then runs to the panel's edge, and outside a
	// body that scrolls itself.
	under := in.Bottom + s.pad
	inside := hasBody && s.scroll != nil && s.held() == s.scroll
	if inside {
		if room := (geom.Insets{Bottom: under}); s.scroll.Padding.Key() == "" || s.scroll.Padding.Default() != room {
			s.scroll.Padding = theme.Fixed(room)
		}
		under = 0
	}
	natural := s.header + s.pad
	if hasBody {
		natural = s.header + body.Layout(gunim.Constraints{Max: geom.Sz(bodyW, 0)}).H + in.Top + under
	}
	s.top = max(min(natural, room-SheetTop.Get(th)), min(natural, s.header))
	s.half = min(s.top, max(room*SheetHalf.Get(th), s.header))
	rest := s.rest()
	switch {
	case s.arrive:
		s.arrive = false
		s.pos.Jump(0)
		s.pos.Animate(rest, Settle.Get(th))
	case !s.drag.on && !s.following && f.UI() != nil && f.UI().Presence(s) != gunim.Exiting && s.pos.Target() != rest &&
		s.laid:
		// The window, the keyboard or the body changed what it rests at.
		s.pos.Animate(rest, Settle.Get(th))
	case !s.laid:
		s.pos.Jump(rest)
	}
	s.laid = true
	h := max(s.pos.Value(), 0)
	s.panel = geom.Rc(x, room-h, w, h+(size.H-room))
	if hasBody {
		view := max(max(h, rest)-s.header-in.Top-under, 0)
		body.Layout(gunim.Tight(geom.Sz(bodyW, view)))
		body.Place(geom.Pt(x+in.Left, room-h+s.header+in.Top))
	}
	// The close button at the end of the title's row.
	gap := SheetHandleTop.Get(th)
	rowTop := room - h + gap + SheetHandleHeight.Get(th) + gap
	s.closeRoom = s.head.placeCloseBox(kids, th, x+w-DialogCloseInset.Get(th), rowTop, s.rowH, s.closeBox(th))
	return size
}

// Paint implements [gunim.Node]: the shade over the page, as deep as the sheet has come up, then the panel.
func (s *BottomSheet) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	th := f.Theme
	s.place.note(f, s)
	h := s.pos.Value()
	if h <= 0.5 {
		return
	}
	shade := min(h/max(s.half, 1), 1)
	dim := Scrim.Get(th)
	// The shade covers the system's bars too, which the root keeps the sheet clear of.
	p.RRect(geom.Rect{Max: box.Point()}.Union(s.place.window(box)), 0, paint.Solid(paint.Faded(dim, shade)))
	radius := SheetRadius.Get(th)
	panel := s.panel
	// The ground runs on under the system's bars and past the window's edge, so only the top corners round. It
	// casts its shadow up over the page, and a hairline runs along its top, round the corners.
	ground := panel
	ground.Max.Y = box.H + s.place.runsUnder(f) + radius
	op := paint.RRectOp{Rect: ground, Radius: radius, Fill: paint.Solid(colorOr(SheetFill, DialogFill, th)), Shadow: sheetShadow(th)}
	if edge := colorOr(SheetEdge, DialogBorder, th); edge.A > 0 {
		op.Inset[0] = paint.Shadow{Offset: geom.Pt(0, devicePixels(p, 1)), Color: edge}
	}
	p.DrawRRect(op)
	gap := SheetHandleTop.Get(th)
	hw, hh := SheetHandleWidth.Get(th), SheetHandleHeight.Get(th)
	handle := geom.Rc(panel.Min.X+(panel.Size().W-hw)/2, panel.Min.Y+gap, hw, hh)
	p.RRect(handle, hh/2, paint.Solid(colorOr(SheetHandle, Placeholder, th)))
	FocusRing(p, handle.Inset(geom.Uniform(-4)), hh/2+4, s.ring.Value(), th)
	if s.Title != "" {
		pad := SheetPadding.Get(th)
		top, rowH := handle.Max.Y+gap, s.rowH
		// The title on two lines at most, laid out at the room its row leaves it, in the middle of the row.
		if para := s.titleText.p; s.titleText.ok && s.titleRoom > 0 {
			para.Paint(p, geom.Pt(panel.Min.X+pad, top+(rowH-para.Size.H)/2), Ink.Get(th))
		}
		// The rule under the header, across the panel.
		rule := top + rowH + gap
		p.RRect(geom.Rc(panel.Min.X, rule, panel.Size().W, devicePixels(p, 1)), 0, paint.Solid(DividerInk.Get(th)))
	}
	for k := range kids.All {
		if !s.head.is(k) || s.head.in {
			k.Paint(p)
		}
	}
}

// sheetShadow is the shadow a sheet casts: [SheetShadow], or where the theme sets [DialogShadow] alone, its default
// in that colour, so a theme that clears DialogShadow draws a flat sheet.
func sheetShadow(th *theme.Live) paint.Shadow {
	sh, c := SheetShadow.Default(), DialogShadow.Get(th)
	a := float32(sh.Color.A) * float32(c.A) / float32(max(DialogShadow.Default().A, 1))
	sh.Color = color.NRGBA{R: c.R, G: c.G, B: c.B, A: uint8(min(a, 255))}
	return SheetShadow.GetOr(th, sh)
}

// Access implements [gunim.Accessible]: a modal dialog named by its title, expanded while full.
func (s *BottomSheet) Access() access.Info {
	info := access.Info{Role: access.RoleDialog, Name: s.Title, State: access.StateModal,
		Actions: []string{access.ActionClose}}
	if s.top > s.half+0.5 && s.th() != nil {
		info.State |= access.StateExpandable
		if s.full {
			info.State |= access.StateExpanded
			info.Actions = append(info.Actions, SheetCollapse.Get(s.th()))
		} else {
			info.Actions = append(info.Actions, access.ActionOpen, SheetExpand.Get(s.th()))
		}
	}
	return info
}

// AccessAct implements [gunim.AccessActor]: Close closes the sheet, and Open and Expand open it full, and Collapse
// takes it back to half.
func (s *BottomSheet) AccessAct(r access.Request, u *gunim.UI) bool {
	th := u.Theme()
	switch r.Action {
	case access.ActionClose:
		s.dismiss(u)
	case access.ActionOpen, SheetExpand.Get(th):
		s.SetExpanded(true, u)
	case SheetCollapse.Get(th):
		s.SetExpanded(false, u)
	default:
		return false
	}
	return true
}

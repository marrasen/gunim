package widget

import (
	"image/color"
	"slices"
	"strconv"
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

// Toast tokens.
var (
	ToastWidth = theme.Length("toast.width", 340)
	ToastGap   = theme.Length("toast.gap", 10)
	// ToastMoreHeight is the height of the card that stands for the toasts the stack has no room for.
	ToastMoreHeight = theme.TextRow("toast.more.height", 30)
	// ToastInfoInk, ToastSuccessInk, ToastWarningInk and ToastErrorInk colour the icon of each kind of toast.
	ToastInfoInk    = theme.Color("toast.info", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0xff})
	ToastSuccessInk = theme.Color("toast.success", color.NRGBA{R: 0x4c, G: 0xc3, B: 0x8a, A: 0xff})
	ToastWarningInk = theme.Color("toast.warning", color.NRGBA{R: 0xe8, G: 0xb3, B: 0x4a, A: 0xff})
	ToastErrorInk   = theme.Color("toast.error", color.NRGBA{R: 0xff, G: 0x6b, B: 0x66, A: 0xff})
	// ToastTitleFont is the face of a toast's title. Unset, it is [BoldFont], so the title heads the body under it,
	// or [Font] where the theme sets Font and leaves BoldFont.
	ToastTitleFont = theme.Choice[*text.Face]("toast.title.font", nil)
	// ToastActionFont is the face of a toast's action, such as Undo. Unset, it is the title's.
	ToastActionFont = theme.Choice[*text.Face]("toast.action.font", nil)
	// ToastBodySize is the size of a toast's body, which designs often set a little under the title. Unset, it is
	// [TextSize].
	ToastBodySize = theme.FontSize("toast.body.size", 0)
	// ToastBodyInk colours a toast's body. Unset, it is [Ink] a third of the way to the toast's fill, so it reads
	// as second to the title on any theme.
	ToastBodyInk = theme.Foreground("toast.body.ink", color.NRGBA{R: 0xa2, G: 0xa8, B: 0xb5, A: 0xff})
	// ToastFill fills a toast's card, and ToastHover fills it under the pointer. Unset, they are [DialogFill] and
	// [MenuFill].
	ToastFill  = theme.Color("toast.fill", color.NRGBA{R: 0x1d, G: 0x20, B: 0x28, A: 0xff})
	ToastHover = theme.Color("toast.hover", color.NRGBA{R: 0x24, G: 0x28, B: 0x33, A: 0xff})
	// ToastEdge is the line round a toast's card, 1 px inside it. Unset, it is [DialogBorder].
	ToastEdge = theme.Color("toast.edge", color.NRGBA{R: 0x3a, G: 0x40, B: 0x50, A: 0xff})
	// ToastRadius rounds a toast's corners. Unset, it is [CardRadius].
	ToastRadius = theme.Length("toast.radius", 10)
	// ToastShadows are the shadows under a toast and the card that counts the toasts with no room, the first on
	// top, as CSS lists them. Unset, they are a wide soft shadow and a close one, in [DialogShadow].
	ToastShadows = theme.Blended("toast.shadows", toastShadows(color.NRGBA{A: 0x80}), mixShadows)
	// ToastSlide is how far a toast slides in from the side as it arrives, and back as it goes.
	ToastSlide = theme.Length("toast.slide", 48)
	// ToastWarningEdge is the width of a stripe of [ToastWarningInk] down a warning toast's left, with its line
	// tinted toward it. Zero, the default, draws a warning as every other kind, its colour in its icon.
	ToastWarningEdge = theme.Length("toast.warning.edge", 0)
	// ToastButtonGap is the room between a toast's buttons, and ToastButtonsTop the room over them under the words.
	ToastButtonGap  = theme.Length("toast.button.gap", 8)
	ToastButtonsTop = theme.Length("toast.buttons.top", 10)
	// ToastButtonsSmall draws a toast's buttons at the small size, [ButtonSmallHeight] high. The touch kit turns it
	// off, so each button is a full [ButtonHeight] target.
	ToastButtonsSmall = theme.Choice("toast.buttons.small", true)
	// ToastCloseSize is the size of the cross on a toast's close button, and ToastCloseBox the size of the button,
	// which stands on the title's first line: 24, the least target WCAG 2.2 asks for, and 48 in the touch kit. The
	// card grows to hold it. ToastCloseInk colours the cross; unset, it is [Ink] half way to the toast's fill,
	// quieter than the title and the toast's icon.
	ToastCloseSize = theme.Length("toast.close.size", 14)
	ToastCloseBox  = theme.Length("toast.close.box", 24)
	ToastCloseInk  = theme.Foreground("toast.close.ink", color.NRGBA{R: 0x7b, G: 0x82, B: 0x91, A: 0xff})
)

// toastShadows is the shadows a toast casts where the theme leaves [ToastShadows], in shadow, a colour at the
// strength of [DialogShadow]'s default.
func toastShadows(shadow color.NRGBA) []paint.Shadow {
	wide, near := shadow, shadow
	wide.A = uint8(float32(shadow.A)*0.9 + 0.5)
	near.A = uint8(float32(shadow.A)*0.5 + 0.5)
	return []paint.Shadow{
		{Offset: geom.Pt(0, 10), Blur: 28, Color: wide},
		{Offset: geom.Pt(0, 2), Blur: 6, Color: near},
	}
}

// mixShadows is the list of shadows p of the way between the lists from and to: each shadow blends with the one
// at its place in the other list, and one with none there fades in or out.
func mixShadows(from, to []paint.Shadow, p float32) []paint.Shadow {
	if p >= 1 {
		return to
	}
	if p <= 0 {
		return from
	}
	out := make([]paint.Shadow, max(len(from), len(to)))
	for i := range out {
		var a, b paint.Shadow
		if i < len(from) {
			a = from[i]
		}
		if i < len(to) {
			b = to[i]
		}
		if i >= len(from) {
			a, a.Color.A = b, 0
		}
		if i >= len(to) {
			b, b.Color.A = a, 0
		}
		out[i] = paint.Shadow{
			Offset:  geom.Pt(a.Offset.X+(b.Offset.X-a.Offset.X)*p, a.Offset.Y+(b.Offset.Y-a.Offset.Y)*p),
			Blur:    a.Blur + (b.Blur-a.Blur)*p,
			Spread:  a.Spread + (b.Spread-a.Spread)*p,
			Color:   anim.Mix(anim.ColorCodec, a.Color, b.Color, p),
			Outside: halfway(a.Outside, b.Outside, p),
		}
	}
	return out
}

// halfway is from before the middle of a switch and to from there on, for a part of a look that cannot blend.
func halfway[T any](from, to T, p float32) T {
	if p < 0.5 {
		return from
	}
	return to
}

// toastLook is what a toast's card and the card that counts the rest are drawn with, from the theme.
type toastLook struct {
	fill, hover, edge color.NRGBA
	radius            float32
	shadows           []paint.Shadow
}

// toastLookIn returns the look of a toast's card in th: its own tokens where th sets them, and else the dialog's
// and the menu's, as before it had its own. kept holds the shadows made from [DialogShadow], so a frame makes none.
func toastLookIn(th *theme.Live, kept *shadowsKept) toastLook {
	l := toastLook{
		fill:   colorOr(ToastFill, DialogFill, th),
		hover:  colorOr(ToastHover, MenuFill, th),
		edge:   colorOr(ToastEdge, DialogBorder, th),
		radius: lengthOr(ToastRadius, CardRadius, th),
	}
	l.shadows = kept.or(th, ToastShadows, kept.of(DialogShadow.Get(th), toastShadows))
	return l
}

// shadowsKept keeps the default shadows made from one shadow colour, so a frame makes them only as the colour
// changes, and the list [shadowsKept.or] last mixed.
type shadowsKept struct {
	color   color.NRGBA
	shadows []paint.Shadow
	// mixed is the list or last mixed, share of the way from the list from to the token's own.
	mixed []paint.Shadow
	share float32
	from  []paint.Shadow
}

// of returns the shadows made of c, made by made where c differs from the colour they were last made of.
func (k *shadowsKept) of(c color.NRGBA, made func(color.NRGBA) []paint.Shadow) []paint.Shadow {
	if k.shadows == nil || k.color != c {
		k.color, k.shadows = c, made(c)
	}
	return k.shadows
}

// or is t.GetOr(th, fallback). Through a switch between a theme that sets t and one that leaves it, GetOr makes a
// new list on every read; or keeps it while the share and the fallback stay, so the cards of one frame share one.
// A share part way moves on every frame, so a list kept is never one from a frame before.
func (k *shadowsKept) or(th *theme.Live, t theme.Token[[]paint.Shadow], fallback []paint.Shadow) []paint.Shadow {
	share := t.Share(th)
	if share <= 0 || share >= 1 {
		return t.GetOr(th, fallback)
	}
	if k.mixed == nil || share != k.share || !sameList(fallback, k.from) {
		k.mixed, k.share, k.from = t.GetOr(th, fallback), share, fallback
	}
	return k.mixed
}

// sameList reports whether a and b are one list: the same length over the same array.
func sameList(a, b []paint.Shadow) bool { return len(a) == len(b) && (len(a) == 0 || &a[0] == &b[0]) }

// paintRaised draws a raised card in r: its shadows, the first on top, then its fill and its edge, w wide inside it,
// with the first shadow and the edge in the fill's op.
func paintRaised(p *paint.Painter, r geom.Rect, radius float32, fill, edge color.NRGBA, w float32, shadows []paint.Shadow) {
	for i := len(shadows) - 1; i >= 1; i-- {
		if shadows[i].Color.A > 0 {
			p.ShadowRRect(r, radius, paint.Fill{}, shadows[i])
		}
	}
	op := paint.RRectOp{Rect: r, Radius: radius, Fill: paint.Solid(fill)}
	if len(shadows) > 0 {
		op.Shadow = shadows[0]
	}
	if edge.A > 0 && w > 0 {
		op.Inset[0] = paint.Shadow{Spread: w, Color: edge}
	}
	p.DrawRRect(op)
}

// toastInk is a colour of a toast's that the theme may set, and else follows [Ink]: tok where the theme sets it, or
// Ink share of the way to fill. It keeps the token it last made, so a frame makes one only as the colour changes.
type toastInk struct {
	tok   theme.Token[color.NRGBA]
	share float32
	made  theme.Token[color.NRGBA]
	c     color.NRGBA
}

// in returns the token to draw with in th, over a card filled with fill.
func (k *toastInk) in(th *theme.Live, fill color.NRGBA) theme.Token[color.NRGBA] {
	if k.tok.Share(th) >= 1 {
		return k.tok
	}
	c := anim.Mix(anim.ColorCodec, Ink.Get(th), fill, k.share)
	// The fill is opaque behind the words; Ink's own alpha, which a theme switch fades, stays.
	c.A = Ink.Get(th).A
	c = k.tok.GetOr(th, c)
	if k.made.Key() == "" || c != k.c {
		k.c, k.made = c, theme.Fixed(c)
	}
	return k.made
}

// toastFaceIn returns the token of the face a toast's title, or its action, is set in, in th: own where th sets it,
// and else the bold face.
func toastFaceIn(own theme.Token[*text.Face], th *theme.Live) theme.Token[*text.Face] {
	switch {
	case own.Get(th) != nil:
		return own
	case own.Key() != ToastTitleFont.Key():
		return toastFaceIn(ToastTitleFont, th)
	}
	return boldFace
}

// toastBodySize is a toast's body's size: [ToastBodySize] where a theme sets it, and else [TextSize].
var toastBodySize = ToastBodySize.Or(TextSize)

// toastLife is how long a toast stays when the pointer leaves it alone.
const toastLife = 5 * time.Second

// toastDrawOn is how long a toast's icon takes to draw itself on.
const toastDrawOn = 600 * time.Millisecond

// toastBodyShare and toastCloseShare are how far toward the toast's fill [Ink] goes for the body and the close
// button's cross, where the theme sets no colour for them.
const (
	toastBodyShare  = 1.0 / 3
	toastCloseShare = 0.5
)

// toastBodyLines is how many lines of its body a toast shows. The pointer resting on it shows the whole body.
const toastBodyLines = 3

// Toast is a short notice: a title, and a line or two under it. A body
// longer than three lines ends in an ellipsis, and shows whole while the
// pointer rests on the toast.
//
// An error toast stays until its close button is clicked, and its text
// can be selected and copied, so it can be read in full and reported.
type Toast struct {
	Title string
	Body  string
	// Action names a link on the toast, such as Undo, and OnClick runs on
	// the UI goroutine when it is clicked; a non-nil result is sent as the
	// toast's intent. The toast goes once it is clicked.
	Action  string
	OnClick func(u *gunim.UI) gunim.Intent
	// Kind picks the icon before the title and its colour. The plain kind shows none.
	Kind ToastKind
	// Icon, when set, replaces the kind's icon. A plain toast shows it in the ink.
	Icon *icon.Icon
	// Width, above the stack's [ToastWidth], makes the toast that wide, as far as the stack's room goes: for one
	// whose line should not wrap. The narrower toasts keep to the stack's right edge.
	Width float32
	// Key names the toast, so [Toasts.Close] can take it away. A toast
	// shown with the key of one showing takes its place, on its card and
	// where it stands in the stack: the old words fade out as the new fade
	// in, the card glides to their size, and the toasts round it make
	// room. The keyboard on one of its buttons goes to the button of the
	// same name on the new toast, or to its close button.
	Key string
	// Buttons are the toast's buttons, the first the one the toast
	// expects, in the small size. They sit under the words, at their
	// start. A toast with buttons asks: it stays until one of them,
	// or its close button, is clicked, and a click elsewhere on it does
	// nothing. Neither it nor its buttons take the keyboard as they are
	// shown or clicked; Tab still reaches them.
	Buttons []ToastButton
	// Beside puts the buttons beside the words, at their right, where one row of them leaves the words room, and
	// under them otherwise: for a toast whose buttons answer a line or two, to keep it short.
	Beside bool
	// Check, when not empty, labels a tick box above the buttons. The
	// buttons' OnClick and OnDismiss hear whether it is ticked.
	Check string
	// OnDismiss runs on the UI goroutine when the close button of a toast
	// that asks is clicked, told whether the tick box is ticked; a non-nil
	// result is sent as the toast's intent.
	OnDismiss func(checked bool, u *gunim.UI) gunim.Intent
}

// ToastButton is a button of a [Toast] that asks.
type ToastButton struct {
	Label string
	// OnClick runs on the UI goroutine when the button is clicked, told
	// whether the toast's tick box is ticked; a non-nil result is sent as
	// the toast's intent. The toast goes once it is clicked.
	OnClick func(checked bool, u *gunim.UI) gunim.Intent
}

// ToastKind says what a [Toast] reports, and picks its icon and colour.
type ToastKind uint8

// The kinds of toast.
const (
	// ToastPlain shows no icon.
	ToastPlain ToastKind = iota
	// ToastInfo shows icon.Info in [ToastInfoInk].
	ToastInfo
	// ToastSuccess shows icon.CircleCheck in [ToastSuccessInk].
	ToastSuccess
	// ToastWarning shows icon.TriangleAlert in [ToastWarningInk]. [ToastWarningEdge] adds a stripe in it.
	ToastWarning
	// ToastError shows icon.CircleAlert in [ToastErrorInk]. It stays
	// until its close button is clicked.
	ToastError
)

// look returns the kind's icon and colour, or nil for the plain kind.
func (k ToastKind) look() (*icon.Icon, theme.Token[color.NRGBA]) {
	switch k {
	case ToastInfo:
		return icon.Info, ToastInfoInk
	case ToastSuccess:
		return icon.CircleCheck, ToastSuccessInk
	case ToastWarning:
		return icon.TriangleAlert, ToastWarningInk
	case ToastError:
		return icon.CircleAlert, ToastErrorInk
	case ToastPlain:
	}
	return nil, Ink
}

// name is what a screen reader calls the kind's icon, so an error reads as one.
func (k ToastKind) name() string {
	switch k {
	case ToastInfo:
		return "Information"
	case ToastSuccess:
		return "Success"
	case ToastWarning:
		return "Warning"
	case ToastError:
		return "Error"
	case ToastPlain:
	}
	return ""
}

// drawsOn reports whether the kind's icon draws its strokes on; an alert sign fades in whole instead.
func (k ToastKind) drawsOn() bool { return k != ToastWarning && k != ToastError }

// Toasts shows short notices in a stack, the newest nearest the corner
// it sits in. Each slides in from the side and fades up, stays a few
// seconds, and slides away; the pointer resting on one keeps it, and a
// click dismisses it. As one leaves, the rest glide together. A toast
// shown with the key of one showing takes its card, wherever in the
// stack it stands: the card stays, its words roll over to the new ones,
// it glides to their height, and the toasts over it glide to make room.
//
// It takes the size of its stack, and the pointer only where a toast
// stands, so the window behind it keeps its clicks: where one is on its way
// out, between two, and beside a narrow one. A toast that came under a
// pointer that stood still, or changed its words there, takes no press from
// it for a moment after it stands: a click already on its way was meant for
// what stood there before, and goes to the window where that was the window
// (see [Toasts.Covers]).
//
// Place it in a corner at the bottom, as the last child of a window's root.
// The stack stands on its foot: each toast keeps its place up from it, so
// the toasts over one that comes, goes or changes height glide, and the
// stack grows and shrinks at its top.
//
// The stack keeps within the height it is given. Toasts with no room
// fade out, and a card over the stack counts them, as "+3 more": a
// click on it shows the next older toasts in their place, and after the
// oldest, the newest again. A new toast brings the newest back.
type Toasts struct {
	// Life is how long a toast stays; zero takes five seconds.
	Life time.Duration

	cards []*toastCard
	// more is the card that counts the toasts with no room, and skip how
	// many of the newest a click on it has paged past.
	more *toastMore
	skip int
	// width and height are the stack's size at its last layout: the cards stand at its right edge.
	width, height float32
	// now is the time of the last frame or input, origin where the stack stood in the window at the last input, and
	// seen where the toasts stood in the window as the pointer last moved: the stack's own place moves as it grows
	// and shrinks.
	now    time.Time
	origin geom.Point
	seen   []geom.Rect
	// shadows keeps the cards' shadows where the theme leaves [ToastShadows].
	shadows shadowsKept
}

// NewToasts returns an empty stack of toasts, each staying five seconds.
func NewToasts() *Toasts { return &Toasts{} }

// Show adds a toast to the stack. One with the key of a toast showing
// takes its place on the same card, its words handing over to the new
// ones. Where the stack has no room for that card, and it is not the
// newest, the toast comes as a new card, the newest, so that it is seen.
// A toast that asks stays until it is answered, and an error until it is
// closed.
func (t *Toasts) Show(to Toast, u *gunim.UI) {
	if to.Key != "" {
		// The new toast takes the old one's place, and sounds once, as it arrives.
		for _, c := range slices.Clone(t.cards) {
			if c.key != to.Key {
				continue
			}
			newest := c == t.cards[len(t.cards)-1]
			if newest || c.shown.Target() == 1 {
				// The card keeps its place in the stack, and shows the new toast on it. The newest comes back
				// into view. An older one is in view, and the stack stays on the toasts it shows.
				c.swap(to, u)
				if newest {
					t.skip = 0
				}
				if !c.stays() {
					t.expire(c, u)
				}
				u.Cue(gunim.CueOpen, t)
				return
			}
			t.take(c, u)
		}
	}
	if t.more == nil {
		t.more = newToastMore(t)
		u.Insert(t, t.more)
	}
	c := newToastCard(t, to)
	t.cards = append(t.cards, c)
	t.skip = 0
	u.Insert(t, c)
	if !c.stays() {
		t.expire(c, u)
	}
	u.Cue(gunim.CueOpen, t)
	u.Invalidate()
}

// Close takes away the toast showing with key, if one is, as though its
// time were up: it sends nothing.
func (t *Toasts) Close(key string, u *gunim.UI) {
	if key == "" {
		return
	}
	for _, c := range slices.Clone(t.cards) {
		if c.key == key {
			t.dismiss(c, u)
		}
	}
}

// Len returns how many toasts are showing.
func (t *Toasts) Len() int { return len(t.cards) }

// expire takes c away once the time of the toast it shows is up, or later,
// while the pointer rests on it. A toast shown on the card since, the same
// one again too, has a time of its own.
func (t *Toasts) expire(c *toastCard, u *gunim.UI) {
	life := t.Life
	if life <= 0 {
		life = toastLife
	}
	c.lives++
	lives := c.lives
	u.After(life, func(u *gunim.UI) {
		if c.lives != lives {
			return
		}
		if c.hovered {
			t.expire(c, u)
			return
		}
		t.dismiss(c, u)
	})
}

// dismiss takes c away with the close cue.
func (t *Toasts) dismiss(c *toastCard, u *gunim.UI) {
	if t.take(c, u) {
		u.Cue(gunim.CueClose, t)
	}
}

// take takes c away, and reports whether it was showing.
func (t *Toasts) take(c *toastCard, u *gunim.UI) bool {
	i := slices.Index(t.cards, c)
	if i < 0 {
		return false
	}
	t.cards = slices.Delete(t.cards, i, i+1)
	u.Remove(c)
	u.Invalidate()
	return true
}

// Layout implements [gunim.Node]. The newest toast sits at the bottom,
// the rest above it; a toast on its way out keeps its place. Toasts past
// the height given fade out under the card that counts them.
func (t *Toasts) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	th := f.Theme
	most := max(c.Max.W, 1)
	base := min(ToastWidth.Get(th), most)
	// w is the stack's width: its widest toast's.
	w := base
	gap := ToastGap.Get(th)
	sizes := map[gunim.Node]geom.Size{}
	for k := range kids.All {
		cs := gunim.Constraints{Min: geom.Sz(base, 0), Max: geom.Sz(base, c.Max.H)}
		if k.Node() == gunim.Node(t.more) {
			cs = gunim.Tight(geom.Sz(base, ToastMoreHeight.Get(th)))
		}
		card, ok := k.Node().(*toastCard)
		if ok {
			// A toast may ask for more width than the stack's.
			wide := min(max(base, card.width), most)
			cs.Min.W, cs.Max.W = wide, wide
			w = max(w, wide)
		}
		sizes[k.Node()] = k.Layout(cs)
		if ok {
			// A card gliding to a new height is placed by that height, so it and its place move as one.
			sizes[k.Node()] = geom.Sz(cs.Max.W, card.want)
		}
	}
	from, to := t.fit(sizes, c.Max.H, gap, ToastMoreHeight.Get(th))
	hidden := len(t.cards) - (to - from)
	// Heights from the bottom up, for the toasts shown.
	total := float32(0)
	if hidden > 0 {
		total = ToastMoreHeight.Get(th) + gap
	}
	for i := from; i < to; i++ {
		total += sizes[t.cards[i]].H
		if i > from {
			total += gap
		}
	}
	// Each card's place is how far its foot stands above the stack's foot, so that in a corner at the bottom,
	// where the stack stands on its foot, the toasts over one that comes, goes or changes height glide to their
	// new places, and the stack grows and shrinks at its top.
	up := float32(0)
	motion := Settle.Get(th)
	for i := len(t.cards) - 1; i >= 0; i-- {
		card := t.cards[i]
		shown := i >= from && i < to
		card.shown.Animate(anim.OnOff(shown), motion)
		if !shown {
			continue
		}
		if !card.placed {
			card.up.Jump(up)
			card.placed = true
		}
		card.up.Animate(up, motion)
		up += sizes[card].H + gap
	}
	if t.more != nil {
		t.more.count = hidden
		t.more.in.Animate(anim.OnOff(hidden > 0), motion)
	}
	// The stack is as tall as its highest toast is drawn, and the card that counts the rest over it.
	height, some := float32(0), false
	for k := range kids.All {
		if n, ok := k.Node().(*toastCard); ok && n.shown.Target() == 1 {
			height, some = max(height, n.up.Value()+k.Size().H), true
		}
	}
	if !some {
		height = total
	} else if hidden > 0 {
		height += gap + ToastMoreHeight.Get(th)
	}
	if c.Max.H > 0 {
		height = min(height, c.Max.H)
	}
	height = max(height, 0)
	for k := range kids.All {
		switch n := k.Node().(type) {
		case *toastCard:
			// At the stack's right edge, where a toast slides in from.
			n.at = geom.Pt(w-k.Size().W, height-n.up.Value()-k.Size().H)
			k.Place(n.at)
		case *toastMore:
			k.Place(geom.Pt(w-base, 0))
		}
	}
	t.width, t.height = w, height
	t.now = f.Now
	t.stir(f.Now)
	return geom.Sz(w, height)
}

// toastAimHold is how long a toast that came under a still pointer, or changed its words there, stands before it
// takes a press from that pointer: past the time a click already on its way takes to land, and short enough that
// one aimed at the toast as it stands is not lost.
const toastAimHold = 600 * time.Millisecond

// Covers implements [gunim.Shaped]: the toasts that stand, and the card that
// counts the rest. One leaving, or fading out for want of room, lets the
// pointer through to what is under it.
//
// A toast that came under the pointer while the pointer stood still, as the
// toasts round it came or went, or that changed its words there, is not yet
// the pointer's: a press there was aimed at what stood there before. Where
// that was the window, the press goes through to it, as the user meant. Where
// it was another toast, which has gone from there, [Toasts.ClaimsPointer]
// takes it and it does nothing. Either way the toast stays to be read. Once it
// has stood still [toastAimHold], or the pointer moves, a press is its own.
func (t *Toasts) Covers(p geom.Point) bool {
	if t.covering(p) == nil {
		return false
	}
	return !t.unaimed(p) || t.aimedAtStack(p)
}

// ClaimsPointer implements [gunim.PointerClaimer]: a press on a toast that came under a still pointer, where the
// pointer stood on another toast, is the stack's, which does nothing with it.
func (t *Toasts) ClaimsPointer(p geom.Point) bool {
	return t.covering(p) != nil && t.unaimed(p) && t.aimedAtStack(p)
}

// KeepsFocus implements [gunim.FocusKeeper]: a press the stack takes leaves the keyboard where it is.
func (t *Toasts) KeepsFocus() {}

// aim is where a toast stood in the window as the pointer last moved, and the face it showed, and stood the last
// time it moved or changed its words.
type aim struct {
	seen  geom.Rect
	face  *toastFace
	stood time.Time
}

// covering returns the aim of the toast, or of the card that counts the rest, that stands at p, or nil.
func (t *Toasts) covering(p geom.Point) *aim {
	for _, c := range t.cards {
		if r, ok := t.standing(c); ok && r.Contains(p) {
			return &c.aim
		}
	}
	if r, ok := t.moreStanding(); ok && r.Contains(p) {
		return &t.more.aim
	}
	return nil
}

// standing returns where c stands in the stack, and whether it does: one leaving, or with no room, does not.
func (t *Toasts) standing(c *toastCard) (geom.Rect, bool) {
	if c.shown.Target() != 1 || !c.placed {
		return geom.Rect{}, false
	}
	return geom.Rc(t.width-c.size.W, c.at.Y, c.size.W, c.size.H), true
}

// moreStanding returns where the card that counts the rest stands, and whether it does.
func (t *Toasts) moreStanding() (geom.Rect, bool) {
	m := t.more
	if m == nil || m.in.Target() != 1 {
		return geom.Rect{}, false
	}
	return geom.Rc(t.width-m.size.W, 0, m.size.W, m.size.H), true
}

// unaimed reports whether the toast at p came there, or changed its words, under a pointer that has not moved
// since, less than [toastAimHold] ago.
func (t *Toasts) unaimed(p geom.Point) bool {
	a := t.covering(p)
	if a == nil || t.now.Sub(a.stood) >= toastAimHold {
		return false
	}
	var face *toastFace
	for _, c := range t.cards {
		if &c.aim == a {
			face = c.face
		}
	}
	return !a.seen.Contains(p.Add(t.origin)) || a.face != face
}

// aimedAtStack reports whether a toast, or the card that counts the rest, stood at p as the pointer last moved.
func (t *Toasts) aimedAtStack(p geom.Point) bool {
	for _, r := range t.seen {
		if r.Contains(p.Add(t.origin)) {
			return true
		}
	}
	return false
}

// Overhear implements [gunim.Overhearer]: as the pointer moves, the stack notes where each toast stands, which is
// where the pointer can aim at it. A finger moves only while it is down, so a tap aims where the toasts stood as
// the last finger or the mouse moved.
func (t *Toasts) Overhear(e input.Event, u *gunim.UI) {
	t.now = u.Now()
	if b, ok := u.Bounds(t); ok {
		t.origin = b.Min
	}
	if _, ok := e.(input.PointerMove); !ok {
		return
	}
	t.seen = t.seen[:0]
	for _, c := range t.cards {
		r, ok := t.standing(c)
		c.aim.seen, c.aim.face = r.Add(t.origin), c.face
		if ok {
			t.seen = append(t.seen, c.aim.seen)
		}
	}
	if t.more != nil {
		r, ok := t.moreStanding()
		t.more.aim.seen = r.Add(t.origin)
		if ok {
			t.seen = append(t.seen, t.more.aim.seen)
		}
	}
}

// stir notes the frame's time as the time each toast that moves, comes in or hands its words over last stood
// elsewhere.
func (t *Toasts) stir(now time.Time) {
	for _, c := range t.cards {
		if c.in.Active() || c.up.Active() || c.h.Active() || c.shown.Active() || c.faces > 1 {
			c.aim.stood = now
		}
	}
	if m := t.more; m != nil && m.in.Active() {
		m.aim.stood = now
	}
}

// Step implements [gunim.Animator]: the stack moves nothing of its own.
func (t *Toasts) Step(time.Duration) bool { return false }

// WakeIn implements [gunim.Waker]: a frame once the last toast that came under a still pointer has stood
// [toastAimHold], so the pointer resting on it lights it and keeps it.
func (t *Toasts) WakeIn() time.Duration {
	next := time.Duration(0)
	wake := func(a aim) {
		if left := toastAimHold - t.now.Sub(a.stood); left > 0 && (next == 0 || left < next) {
			next = left
		}
	}
	for _, c := range t.cards {
		wake(c.aim)
	}
	if t.more != nil {
		wake(t.more.aim)
	}
	return next
}

// fit returns the toasts shown, from and to in t.cards: the newest past
// t.skip, as many as fit in room with the card that counts the rest,
// and at least one. A room of zero holds them all.
func (t *Toasts) fit(sizes map[gunim.Node]geom.Size, room, gap, more float32) (from, to int) {
	n := len(t.cards)
	t.skip = min(t.skip, max(n-1, 0))
	height := func(from, to int) float32 {
		h := float32(0)
		for i := from; i < to; i++ {
			h += sizes[t.cards[i]].H
			if i > from {
				h += gap
			}
		}
		return h
	}
	if room <= 0 || t.skip == 0 && height(0, n) <= room {
		return 0, n
	}
	to = n - t.skip
	from = to - 1
	for from > 0 && height(from-1, to)+gap+more <= room {
		from--
	}
	return from, to
}

// page shows the toasts older than those shown, and the newest again
// after the oldest.
func (t *Toasts) page(u *gunim.UI) {
	shown := 0
	for _, c := range t.cards {
		if c.shown.Target() == 1 {
			shown++
		}
	}
	t.skip += max(shown, 1)
	if t.skip >= len(t.cards) {
		t.skip = 0
	}
	u.Invalidate()
}

// Paint implements [gunim.Node]. A toast with no room is drawn as it
// fades, and then left out, so it takes no clicks.
func (t *Toasts) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	// Where the stack stands in the window, for the hover found again in the frame just drawn.
	t.origin = p.Transform().Apply(geom.Point{})
	for k := range kids.All {
		switch n := k.Node().(type) {
		case *toastCard:
			if n.shown.Value() <= 0.01 && n.shown.Target() == 0 {
				continue
			}
		case *toastMore:
			if n.in.Value() <= 0.01 && n.in.Target() == 0 {
				continue
			}
		}
		k.Paint(p)
	}
}

// toastMore is the card over a stack of toasts that counts those with no
// room, and shows them on a click.
type toastMore struct {
	anim.Group
	owner *Toasts
	// count is how many toasts have no room, and in runs to 1 while any
	// do.
	count int
	in    *anim.Float
	hover *anim.Float
	text  shapedText
	size  geom.Size
	click Clicker
	// ink is the colour of its words, a toast's body's.
	ink toastInk
	// aim is where it stood as the pointer last moved, and when it last came in.
	aim aim
}

func newToastMore(t *Toasts) *toastMore {
	m := &toastMore{owner: t, in: anim.NewFloat(0), hover: anim.NewFloat(0), ink: toastInk{tok: ToastBodyInk, share: toastBodyShare}}
	m.Add(m.in, m.hover)
	return m
}

// label is what the card reads.
func (m *toastMore) label() string { return "+" + strconv.Itoa(m.count) + " more" }

// KeepsFocus implements [gunim.FocusKeeper].
func (m *toastMore) KeepsFocus() {}

// Layout implements [gunim.Node].
func (m *toastMore) Layout(c gunim.Constraints, _ gunim.Frame, _ gunim.Children) geom.Size {
	m.size = c.Constrain(c.Max)
	return m.size
}

// Paint implements [gunim.Node].
func (m *toastMore) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	th := f.Theme
	t := min(max(m.in.Value(), 0), 1)
	if t <= 0.001 {
		return
	}
	r := geom.Rect{Max: box.Point()}
	defer p.Layer(paint.LayerOpts{Bounds: r.Inset(geom.Uniform(-24)), Opacity: t})()
	look := toastLookIn(th, &m.owner.shadows)
	fill := anim.Mix(anim.ColorCodec, look.fill, look.hover, min(max(m.hover.Value(), 0), 1))
	paintRaised(p, r, box.H/2, fill, look.edge, devicePixels(p, 1), look.shadows)
	run := m.text.shape(faceIn(Font, th), m.label(), TextSize.Get(th))
	run.Paint(p, geom.Pt((box.W-run.Advance)/2, (box.H-run.Height())/2), m.ink.in(th, look.fill).Get(th))
}

// Handle implements [gunim.Handler]: a click shows the toasts with no room.
func (m *toastMore) Handle(e input.Event, u *gunim.UI) bool {
	switch e := e.(type) {
	case input.PointerEnter:
		m.hover.Animate(1, Quick.Get(u.Theme()))
	case input.PointerLeave:
		m.hover.Animate(0, Settle.Get(u.Theme()))
	case input.PointerDown:
		m.click.Press(e, over(e.Pos, m.size))
	case input.PointerUp:
		if m.click.Release(e, over(e.Pos, m.size)) {
			m.owner.page(u)
		}
	default:
		return false
	}
	return true
}

// Access implements [gunim.Accessible].
func (m *toastMore) Access() access.Info {
	return access.Info{Role: access.RoleButton, Name: m.label(), Actions: []string{access.ActionPress}}
}

// AccessAct implements [gunim.AccessActor].
func (m *toastMore) AccessAct(r access.Request, u *gunim.UI) bool {
	if r.Action != access.ActionPress {
		return false
	}
	m.owner.page(u)
	return true
}

// toastCard is one toast: the card, and on it a face, which holds the toast's words, icon and buttons. A toast shown
// in the card's place brings a new face, and the card stays.
type toastCard struct {
	anim.Group
	owner *Toasts
	// face is the toast the card shows. A face it showed before stays its child while it fades out.
	face *toastFace
	// faces is how many faces the card held at its last layout: more than one while one hands over to the next.
	faces int
	key   string
	in    *anim.Float
	// up is how far the card's foot stands above the stack's foot, and at where it stands in the stack.
	up    *anim.Float
	at    geom.Point
	hover *anim.Float
	// shown runs to 1 while the stack has room for the card.
	shown *anim.Float
	// h is the card's height, which glides to want, the height of its face.
	h    *anim.Float
	want float32
	// warn runs to 1 while the card shows a warning, for its stripe where [ToastWarningEdge] draws one.
	warn    *anim.Float
	hovered bool
	placed  bool
	// sized says the card has been laid out, so its height glides from here on.
	sized bool
	// lives counts the times a toast's time on the card began, so that only the last of them takes it away.
	lives int
	// width is the width the toast asked for, or zero for the stack's.
	width float32
	// size is the card's size at its last layout, for telling a release
	// on it from one off it.
	size  geom.Size
	click Clicker
	// aim is where the card stood as the pointer last moved, and when it last moved.
	aim aim
}

func newToastCard(t *Toasts, to Toast) *toastCard {
	c := &toastCard{owner: t, key: to.Key, width: to.Width, in: anim.NewFloat(0), up: anim.NewFloat(0), hover: anim.NewFloat(0),
		shown: anim.NewFloat(1), h: anim.NewFloat(0), warn: anim.NewFloat(anim.OnOff(to.Kind == ToastWarning))}
	c.Add(c.in, c.up, c.hover, c.shown, c.h, c.warn)
	c.face = newToastFace(c, to, true)
	return c
}

// swap shows to on the card in place of what it shows. The card stays as it is: the old face fades out as the new
// one fades in, and the card's height glides to the new one's. The same toast again keeps its face.
func (c *toastCard) swap(to Toast, u *gunim.UI) {
	old := c.face
	c.key, c.width = to.Key, to.Width
	if old.says(to) {
		// The same toast shown again stands as it stood, with what was ticked, pressed or lit on it: only what
		// its buttons do is the new toast's. One still rolling in rolls on.
		old.said = to
		u.Invalidate()
		return
	}
	c.face = newToastFace(c, to, false)
	// The keyboard on the old toast goes to the new one. The old face is leaving, and takes no keys.
	heir := c.face.heir(old, u)
	old.next = c.face
	c.face.fade.Jump(0)
	// A press held on the old toast is not a click on the new one.
	c.click = Clicker{}
	c.warn.Animate(anim.OnOff(to.Kind == ToastWarning), Settle.Get(u.Theme()))
	u.Insert(c, c.face)
	u.Remove(old)
	if heir != nil {
		u.Focus(heir)
	}
	u.Invalidate()
}

// spare is how much taller the card is drawn than a face of the height given, and less than zero where it is
// shorter: what the card has yet to glide.
func (c *toastCard) spare(height float32) float32 {
	if !c.sized {
		return 0
	}
	return max(c.h.Value(), 0) - height
}

// stays reports whether the card stays until it is closed: a toast that
// asks, or an error.
func (c *toastCard) stays() bool { return c.face.close != nil }

// KeepsFocus implements [gunim.FocusKeeper]: a click on a toast leaves
// the keyboard where it is.
func (c *toastCard) KeepsFocus() {}

// Children implements [gunim.Composite].
func (c *toastCard) Children() []gunim.Node { return []gunim.Node{c.face} }

// Transition implements [gunim.Transitioner]: in from the side and up
// from clear, and back the way it came.
func (c *toastCard) Transition(p gunim.Presence, f gunim.Frame) bool {
	switch p {
	case gunim.Entering:
		c.in.Animate(1, Settle.Get(f.Theme))
	case gunim.Exiting:
		c.in.Animate(0, Quick.Get(f.Theme))
	case gunim.Present:
	}
	return !c.in.Active()
}

// Layout implements [gunim.Node]. The card is as tall as its face, and glides there when the face changes or grows.
func (c *toastCard) Layout(cs gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	c.faces = kids.Len()
	for k := range kids.All {
		k.Layout(cs)
		k.Place(geom.Point{})
		if k.Node() == gunim.Node(c.face) {
			// The face's own height: its box is as tall as the card while the card is the taller.
			c.want = c.face.size.H
		}
	}
	if !c.sized {
		c.h.Jump(c.want)
		c.sized = true
	}
	c.h.Animate(c.want, Settle.Get(f.Theme))
	c.size = geom.Sz(cs.Max.W, max(c.h.Value(), 0))
	return c.size
}

// Paint implements [gunim.Node].
func (c *toastCard) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	th := f.Theme
	t := min(max(c.in.Value(), 0), 1)
	if t <= 0.001 {
		return
	}
	r := geom.Rect{Max: box.Point()}
	shown := min(max(c.shown.Value(), 0), 1)
	layer := paint.LayerOpts{Bounds: r.Inset(geom.Uniform(-24)), Opacity: t * shown}
	if t < 0.999 {
		// Keep the sliding card inside its stack's right edge
		layer.Bounds.Max.X, layer.Clip = box.W, true
	}
	defer p.Layer(layer)()
	defer p.Push(paint.Translate(geom.Pt(ToastSlide.Get(th)*(1-t), 0)))()
	look := toastLookIn(th, &c.owner.shadows)
	fill := anim.Mix(anim.ColorCodec, look.fill, look.hover, min(max(c.hover.Value(), 0), 1))
	radius := look.radius
	if warn, stripe := min(max(c.warn.Value(), 0), 1), ToastWarningEdge.Get(th); warn > 0.001 && stripe > 0 {
		// A stripe down the left in the warning's colour, and the line round the card tinted toward it
		amber := ToastWarningInk.Get(th)
		paintRaised(p, r, radius, fill, color.NRGBA{}, 0, look.shadows)
		edge := p.Layer(paint.LayerOpts{Bounds: r, Clip: true, Radius: radius, Opacity: warn})
		p.RRect(geom.Rect{Max: geom.Pt(stripe, r.Max.Y)}, 0, paint.Solid(amber))
		edge()
		line := anim.Mix(anim.ColorCodec, look.edge, amber, 0.45*warn)
		p.RRectStroke(r, radius, paint.Fill{}, paint.Stroke{Width: devicePixels(p, 1), Color: line})
	} else {
		paintRaised(p, r, radius, fill, look.edge, devicePixels(p, 1), look.shadows)
	}
	// The words and icon come in behind the card, never ahead of it: a dark card on a dark window shows less at
	// a low opacity than light words on it do, so they wait till it stands. While the card changes height, or one
	// face hands over to the next, they keep inside it.
	a := toastContent(t)
	if moving := c.faces > 1 || c.h.Active(); a < 0.999 || moving {
		defer p.Layer(paint.LayerOpts{Bounds: r, Opacity: a, Clip: moving, Radius: radius})()
	}
	for k := range kids.All {
		k.Paint(p)
	}
}

// toastContent is how far a toast's words and icon have come in, as the card has come t of the way: nothing till the
// card is four fifths in, then easing to all of it with the card.
func toastContent(t float32) float32 {
	x := min(max((t-0.8)/0.2, 0), 1)
	return x * x * (3 - 2*x)
}

// Handle implements [gunim.Handler]: the pointer resting keeps the
// toast, and a click dismisses it, unless it stays until closed.
func (c *toastCard) Handle(e input.Event, u *gunim.UI) bool {
	switch e := e.(type) {
	case input.PointerEnter:
		c.hovered = true
		c.hover.Animate(1, Quick.Get(u.Theme()))
		u.Invalidate()
	case input.PointerLeave:
		c.hovered = false
		c.hover.Animate(0, Settle.Get(u.Theme()))
		u.Invalidate()
	case input.PointerDown:
		c.click.Press(e, 0)
	case input.PointerUp:
		if c.click.Release(e, over(e.Pos, c.size)) && !c.stays() {
			c.owner.dismiss(c, u)
		}
	default:
		return false
	}
	return true
}

// toastSide is the most of a toast's width its buttons take beside its words. Wider, they sit under the words.
const toastSide = 0.45

// toastSideText is the least width the words keep with the buttons beside them.
const toastSideText = 120

// toastRise is how far a face moves as it hands over: the new one up and in, the old one up and out.
const toastRise = 14

// toastFace is what a toast card shows: the title and body, the icon before them, and the action, buttons, tick box
// and close button. The first face of a card arrives with it. One that takes another's place fades in as that one
// fades out.
type toastFace struct {
	anim.Group
	card *toastCard
	// said is the toast the face shows.
	said   Toast
	title  *Label
	body   *Label
	action *Link
	// mark is the kind's icon before the title, or nil.
	mark *Icon
	kind ToastKind
	// A toast that asks has buttons, a close button, and check, its tick box, or nil. An error has a close button.
	buttons *Wrap
	close   *IconButton
	check   *Checkbox
	// fade runs to 1 as the face comes in. next is the face that took this one's place, or nil: this one goes
	// out as far as that one has come in, so the faces of a card together are always as solid as one.
	fade *anim.Float
	next *toastFace
	// where is where the buttons sit, and beside says that is beside the words, not under them. It is worked out
	// once for a width and text size, which decided holds.
	where  toastButtons
	beside bool
	// cut is the part of the body that shows while the buttons under it stand higher than their place, or empty.
	cut     geom.Rect
	decided toastFit
	laid    bool
	size    geom.Size
	// bodyInk and closeInk are the colours of the body and the close button's cross.
	bodyInk, closeInk toastInk
}

// toastButtons is where a toast's buttons sit.
type toastButtons uint8

const (
	// toastUnder puts the buttons under the words, at the right.
	toastUnder toastButtons = iota
	// toastLeft puts them beside the words, left of the close button, at the words' middle.
	toastLeft
	// toastColumn puts them beside the words, under the close button, in its column.
	toastColumn
)

// toastColumnGap is the room between the close button and buttons under it.
const toastColumnGap = 2

// toastColumnOver is how much taller a toast may be with its buttons under the close button than with them left
// of it, and still put them there, for the room that gives the words.
const toastColumnOver = 8

// toastFit is what the place of a toast's buttons was worked out for: the width given, and what of the theme the
// layout measures with.
type toastFit struct {
	width, text float32
	face        *text.Face
	pad         geom.Insets
	gap, icon   float32
}

// newToastFace returns the face of to on c. arrives says it comes with its card, so its icon draws on as the card
// stands; one that takes another's place shows its icon whole, and fades in with its words.
func newToastFace(c *toastCard, to Toast, arrives bool) *toastFace {
	fc := &toastFace{card: c, said: to, title: NewLabel(to.Title), body: NewLabel(to.Body), kind: to.Kind, fade: anim.NewFloat(1),
		bodyInk: toastInk{tok: ToastBodyInk, share: toastBodyShare}, closeInk: toastInk{tok: ToastCloseInk, share: toastCloseShare}}
	fc.title.Face = BoldFont
	fc.body.Color = ToastBodyInk
	fc.body.MaxLines = toastBodyLines
	fc.Add(fc.fade)
	t := c.owner
	if to.Action != "" {
		fc.action = NewLink(to.Action)
		// What it does is read as it is clicked: the same toast shown again brings its own.
		fc.action.OnClick = func(u *gunim.UI) gunim.Intent {
			on := fc.said.OnClick
			t.dismiss(c, u)
			if on == nil {
				return nil
			}
			return on(u)
		}
	}
	if len(to.Buttons) > 0 {
		fc.ask(to)
	} else if to.Kind == ToastError {
		fc.closer(nil)
	}
	if to.Kind == ToastError {
		// An error is read with care, and reported: its text can be selected and copied.
		fc.title.Selectable = true
		fc.body.Selectable = true
	}
	ic, ink := to.Kind.look()
	if to.Icon != nil {
		ic = to.Icon
	}
	if ic != nil {
		fc.mark = NewIcon(ic, to.Kind.name())
		fc.mark.Color = ink
		if arrives && to.Kind.drawsOn() {
			fc.mark.DrawOn(toastDrawOn)
		}
	}
	return fc
}

// says reports whether the face shows what to would: the same words, icon and buttons.
func (fc *toastFace) says(to Toast) bool {
	was := fc.said
	return was.Title == to.Title && was.Body == to.Body && was.Action == to.Action && was.Kind == to.Kind &&
		was.Icon == to.Icon && was.Check == to.Check && was.Beside == to.Beside &&
		slices.EqualFunc(was.Buttons, to.Buttons, func(a, b ToastButton) bool { return a.Label == b.Label })
}

// heir returns the control of the face that takes the keyboard from old, the face it takes the place of, or nil
// where the keyboard is not on old. A button hands it to the button of the same name, the action, the tick box and
// the close button each to their like. Where the face has no such control its close button takes it, so Tab goes on
// from the toast. A face with none leaves the keyboard on nothing.
func (fc *toastFace) heir(old *toastFace, u *gunim.UI) gunim.Node {
	if !u.HasFocus(old) {
		return nil
	}
	switch {
	case old.action != nil && fc.action != nil && u.HasFocus(old.action) && old.said.Action == fc.said.Action:
		return fc.action
	case old.check != nil && fc.check != nil && u.HasFocus(old.check) && old.said.Check == fc.said.Check:
		return fc.check
	case old.buttons != nil && fc.buttons != nil && u.HasFocus(old.buttons):
		for i, b := range old.buttons.Children() {
			if !u.HasFocus(b) {
				continue
			}
			same := slices.IndexFunc(fc.said.Buttons, func(tb ToastButton) bool { return tb.Label == old.said.Buttons[i].Label })
			if same >= 0 {
				return fc.buttons.Children()[same]
			}
		}
	}
	if fc.close != nil {
		return fc.close
	}
	return nil
}

// ask gives the face the buttons, the close button and the tick box of
// a toast that asks. None of them takes the keyboard when clicked.
func (fc *toastFace) ask(to Toast) {
	c := fc.card
	checked := func() bool { return fc.check != nil && fc.check.Checked() }
	if to.Check != "" {
		fc.check = NewCheckbox(to.Check)
		fc.check.KeepFocus = true
	}
	kids := make([]gunim.Node, 0, len(to.Buttons))
	for i, tb := range to.Buttons {
		b := NewButton(tb.Label)
		b.KeepFocus = true
		// A label wider than the card still cuts, and this shows the whole of it.
		b.Tooltip = tb.Label
		if i == 0 {
			b.Kind = ButtonPrimary
		}
		b.OnClick = func(u *gunim.UI) gunim.Intent {
			if on := fc.said.Buttons[i].OnClick; on != nil {
				send(u, c, on(checked(), u))
			}
			c.owner.dismiss(c, u)
			return nil
		}
		kids = append(kids, b)
	}
	// They wrap: squeezed into a row, their words would clip. Under the words they keep to the words' start; a
	// toast that puts them beside its words puts them at the right where they go under.
	fc.buttons = NewWrap(kids...)
	fc.buttons.Gap = ToastButtonGap
	if to.Beside {
		fc.buttons.Justify = JustifyEnd
	}
	fc.closer(func(u *gunim.UI) gunim.Intent {
		dismiss := fc.said.OnDismiss
		if dismiss == nil {
			return nil
		}
		return dismiss(checked(), u)
	})
}

// closer gives the face a close button, which runs then, if not nil,
// and takes the card away. It does not take the keyboard when clicked.
func (fc *toastFace) closer(then func(u *gunim.UI) gunim.Intent) {
	c := fc.card
	fc.close = NewIconButton(icon.X, "Close")
	fc.close.IconSize = ToastCloseSize
	fc.close.Ink = ToastCloseInk
	fc.close.KeepFocus = true
	fc.close.OnClick = func(u *gunim.UI) gunim.Intent {
		if then != nil {
			send(u, c, then(u))
		}
		c.owner.dismiss(c, u)
		return nil
	}
}

// corner is what sits at the right of the title, from the right: the
// close button, then the action.
func (fc *toastFace) corner() []gunim.Node {
	var out []gunim.Node
	if fc.close != nil {
		out = append(out, fc.close)
	}
	if fc.action != nil {
		out = append(out, fc.action)
	}
	return out
}

// inCorner reports whether n is the close button or the action.
func (fc *toastFace) inCorner(n gunim.Node) bool {
	return fc.close != nil && n == gunim.Node(fc.close) || fc.action != nil && n == gunim.Node(fc.action)
}

// Children implements [gunim.Composite].
func (fc *toastFace) Children() []gunim.Node {
	out := []gunim.Node{fc.title}
	if fc.body.Text != "" {
		out = append(out, fc.body)
	}
	if fc.check != nil {
		out = append(out, fc.check)
	}
	if fc.buttons != nil {
		out = append(out, fc.buttons)
	}
	out = append(out, fc.corner()...)
	if fc.mark != nil {
		out = append(out, fc.mark)
	}
	return out
}

// Transition implements [gunim.Transitioner]: a face that takes another's place fades in, and the one it takes the
// place of goes out as far as that one has come, so the card is never bare. It leaves once the new one stands.
func (fc *toastFace) Transition(p gunim.Presence, f gunim.Frame) bool {
	if p == gunim.Entering {
		fc.fade.Animate(1, Settle.Get(f.Theme))
	}
	if p == gunim.Exiting && fc.next != nil {
		// Gone once a face after it stands whole, whichever that is: one shown and replaced within a frame never
		// comes in itself.
		_, left := fc.rolled()
		return left <= 0.001
	}
	return !fc.fade.Active()
}

// in is how far the face's words have come in, from 0 to 1. They change over in the middle of the roll, so the
// old words and the new are both half clear for a moment only.
func (fc *toastFace) in() float32 {
	a := min(max((fc.fade.Value()-0.25)/0.5, 0), 1)
	return a * a * (3 - 2*a)
}

// rolled is how far the faces that came after this one have rolled in, from 0 to 1, and left what they leave of
// this one to see.
func (fc *toastFace) rolled() (rolled, left float32) {
	left = 1
	for n := fc.next; n != nil; n = n.next {
		rolled = max(rolled, min(max(n.fade.Value(), 0), 1))
		left *= 1 - n.in()
	}
	return rolled, left
}

// alpha is how solid the face is drawn: as far as it has come in, less what the faces after it have taken.
func (fc *toastFace) alpha() float32 {
	_, left := fc.rolled()
	return fc.in() * left
}

// Layout implements [gunim.Node]. The icon sits before the title, and the text after it. The body shows three lines,
// and all of them while the pointer rests on the card, as many as fit in the height given. Buttons sit beside the
// words where that leaves the words room, and under them where it doesn't.
func (fc *toastFace) Layout(cs gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	// The face's box is as tall as its card while the card is the taller, as it is gliding down to a shorter
	// face: what keeps to the card's foot meanwhile is then inside the box, and takes the pointer.
	size := fc.natural(cs, f, kids)
	if fc.card.sized {
		size.H = max(size.H, fc.card.h.Value())
	}
	return size
}

// natural lays the face out and returns its own size, which fc.size keeps.
func (fc *toastFace) natural(cs gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	th := f.Theme
	fill := colorOr(ToastFill, DialogFill, th)
	fc.title.Face = toastFaceIn(ToastTitleFont, th)
	fc.body.Color = fc.bodyInk.in(th, fill)
	fc.body.Size = toastBodySize
	if fc.buttons != nil {
		small := ToastButtonsSmall.Get(th)
		for _, b := range fc.buttons.Children() {
			if b, ok := b.(*Button); ok {
				b.Small = small
			}
		}
	}
	if fc.action != nil {
		fc.action.Face = toastFaceIn(ToastActionFont, th)
	}
	if fc.close != nil {
		fc.close.Ink = fc.closeInk.in(th, fill)
	}
	fc.body.MaxLines = toastBodyLines
	size := fc.place(cs, f, kids)
	if !fc.card.hovered {
		return size
	}
	fc.body.MaxLines = 0
	size = fc.lay(cs, f, kids, fc.where)
	if cs.Max.H <= 0 || size.H <= cs.Max.H {
		return size
	}
	para := fc.body.laid.p
	if para.LineHeight <= 0 {
		return size
	}
	over := int((size.H - cs.Max.H + para.LineHeight - 1) / para.LineHeight)
	fc.body.MaxLines = max(toastBodyLines, len(para.Lines)-over)
	return fc.lay(cs, f, kids, fc.where)
}

// place lays the face out with its body at three lines, the buttons beside the words where they fit: in one row
// that takes no more than [toastSide] of the width, with every word of the body still showing.
func (fc *toastFace) place(cs gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	th := f.Theme
	fit := toastFit{cs.Max.W, TextSize.Get(th), faceIn(fc.title.Face, th), CardPadding.Get(th), Gap.Get(th), IconSize.Get(th) + IconGap.Get(th)}
	if fc.laid && fc.decided == fit {
		// Buttons that no longer fit beside the words, or cut the body there, are placed anew.
		size := fc.lay(cs, f, kids, fc.where)
		if fc.where == toastUnder || size.W > 0 && !fc.body.laid.p.Truncated {
			return size
		}
	}
	fc.laid, fc.decided, fc.where, fc.beside = true, fit, toastUnder, false
	if fc.buttons != nil && fc.check == nil && fc.said.Beside {
		// try lays the buttons out at where, and returns the face's height, or zero where that cuts the body or
		// doesn't fit.
		try := func(where toastButtons) float32 {
			if size := fc.lay(cs, f, kids, where); size.W > 0 && !fc.body.laid.p.Truncated {
				return size.H
			}
			return 0
		}
		column, left := try(toastColumn), try(toastLeft)
		switch {
		case column > 0 && (left == 0 || column <= left+toastColumnOver):
			// The corner's column leaves the words the most room, so it wins unless it makes a taller toast.
			fc.where = toastColumn
		case left > 0:
			fc.where = toastLeft
		}
		fc.beside = fc.where != toastUnder
	}
	return fc.lay(cs, f, kids, fc.where)
}

// lay lays the face out with the body as it stands, the buttons where it is told. Asked for buttons beside words
// they don't fit beside, it returns no size.
func (fc *toastFace) lay(cs gunim.Constraints, f gunim.Frame, kids gunim.Children, where toastButtons) geom.Size {
	th := f.Theme
	pad := CardPadding.Get(th)
	gap := Gap.Get(th)
	w := cs.Max.W
	left := pad.Left
	if fc.mark != nil {
		left += IconSize.Get(th) + IconGap.Get(th)
	}
	room := w - left - pad.Right
	// The close button, and the action before it, sit at the right of the title; act is the width they take.
	// The close button's box is larger than its cross, and stands out past the padding by the room round the cross,
	// so the cross keeps to the padding's edge.
	var act float32
	// corner is where each of the corner's nodes goes across, from the right, and how tall it is.
	var corner [2]struct {
		k    gunim.Child
		x, h float32
	}
	n := 0
	// Children lists the corner in its order, from the right.
	for k := range kids.All {
		if !fc.inCorner(k.Node()) {
			continue
		}
		if act > 0 {
			act += gap
		}
		var s geom.Size
		x := w - pad.Right - act
		if k.Node() == gunim.Node(fc.close) {
			box := ToastCloseBox.Get(th)
			s = k.Layout(gunim.Tight(geom.Sz(box, box)))
			// It stands out past the padding no further than the card's edge.
			out := min(max(0, (box-ToastCloseSize.Get(th))/2), pad.Right)
			x += out
			act += s.W - out
		} else {
			s = k.Layout(gunim.Constraints{Max: geom.Sz(max(0, room-act), 0)})
			act += s.W
		}
		corner[n].k, corner[n].x, corner[n].h = k, x-s.W, s.H
		n++
	}
	// taken is what the corner takes of the title's line, with the gap before it.
	var taken float32
	if act > 0 {
		taken = act + gap
	}
	// place puts the corner on the title's first line, laid out titleRoom wide, and returns how far down the face
	// the close button ends, or zero with none.
	place := func(titleRoom float32) (foot float32) {
		line := fc.title.paragraph(f, max(0, titleRoom)).LineHeight
		for _, c := range corner[:n] {
			top := max(0, pad.Top+(line-c.h)/2)
			if c.k.Node() == gunim.Node(fc.close) {
				foot = top + c.h
			} else {
				top = pad.Top
			}
			c.k.Place(geom.Pt(c.x, top))
		}
		return foot
	}
	// holds makes the face tall enough to hold the close button, which ends foot down it: a touch target may be
	// taller than the words beside it.
	holds := func(size geom.Size, foot float32) geom.Size {
		if size.W > 0 && foot > size.H {
			size.H = foot
			fc.size = size
		}
		return size
	}
	if where == toastUnder {
		foot := place(room - taken)
		return holds(fc.words(f, kids, w, left, room, room-taken, room, geom.Size{}, 0), foot)
	}
	var buttons geom.Size
	for k := range kids.All {
		if k.Node() != gunim.Node(fc.buttons) {
			continue
		}
		// Given the whole width, the buttons are as wide as their words want. Left of the corner, the corner's
		// width is not theirs to share.
		most := room
		if where == toastLeft {
			most = max(0, room-taken)
		}
		k.Layout(gunim.Constraints{Max: geom.Sz(most, 0)})
		if fc.buttons.lines != 1 || fc.buttons.wide > most*toastSide {
			return geom.Size{}
		}
		buttons = k.Layout(gunim.Tight(geom.Sz(fc.buttons.wide, fc.buttons.tall)))
	}
	if where == toastColumn {
		// In the corner's column, under the close button.
		if fc.close == nil {
			return geom.Size{}
		}
		r := room - max(buttons.W, act) - gap
		if r < toastSideText {
			return geom.Size{}
		}
		foot := place(r)
		return holds(fc.words(f, kids, w, left, room, r, r, buttons, foot+toastColumnGap), foot)
	}
	// Left of the corner, at the words' middle.
	r := room - taken - buttons.W - gap
	if r < toastSideText {
		return geom.Size{}
	}
	foot := place(r)
	return holds(fc.words(f, kids, w, left, room, r, r, buttons, 0), foot)
}

// words places the title in titleRoom and the rest in bodyRoom, from left, and the icon before the title. With
// buttons beside the words, of the size given, it places them at the right, at the words' middle. With from
// above zero they stand in the corner's column, from that far down the face, and the face is tall enough to hold
// them.
func (fc *toastFace) words(f gunim.Frame, kids gunim.Children, w, left, room, titleRoom, bodyRoom float32, buttons geom.Size, from float32) geom.Size {
	th := f.Theme
	pad := CardPadding.Get(th)
	beside := buttons.W > 0
	// The words go down from the top, each at its y from the first.
	type put struct {
		k gunim.Child
		y float32
		// foot says it stands at the foot of the face: the tick box and the buttons under the words.
		foot bool
	}
	// At the most the title, the body, the tick box and the buttons.
	var puts [4]put
	placed := 0
	var title, body geom.Size
	var bodyAt float32
	// line is the height of the title's first line, which the icon sits beside.
	var line float32
	var y float32
	for k := range kids.All {
		n := k.Node()
		if fc.inCorner(n) || n == gunim.Node(fc.mark) || beside && n == gunim.Node(fc.buttons) {
			continue
		}
		r := bodyRoom
		if n == gunim.Node(fc.title) {
			r = titleRoom
		}
		r = max(0, r)
		kc := gunim.Constraints{Max: geom.Sz(r, 0)}
		if n == gunim.Node(fc.buttons) {
			// The buttons sit under the words, under a little room.
			kc.Min.W = r
			y += max(0, ToastButtonsTop.Get(th)-4)
		}
		s := k.Layout(kc)
		puts[placed] = put{k, y, n == gunim.Node(fc.buttons) || n == gunim.Node(fc.check)}
		placed++
		switch n {
		case gunim.Node(fc.title):
			title = s
			line = fc.title.paragraph(f, r).LineHeight
		case gunim.Node(fc.body):
			body, bodyAt = s, y
		}
		y += s.H + 4
	}
	words := y - 4
	// Words shorter than the buttons beside them sit at the buttons' middle, and the buttons at the words'.
	block := max(words, buttons.H)
	x := w - pad.Right - buttons.W
	if from > 0 {
		block = max(block, from+buttons.H-pad.Top)
	} else if beside {
		x = left + bodyRoom + Gap.Get(th)
	}
	// While the card glides to the face's height, what stands at the face's foot keeps to the card's foot, so a
	// button stays under the pointer that made the toast grow. The body gives it the room, cut short meanwhile.
	spare := fc.card.spare(pad.Top + block + pad.Bottom)
	at := max(pad.Top+(block+spare-buttons.H)/2, from, min(pad.Top, pad.Top+(block-buttons.H)/2))
	top := pad.Top + (block-words)/2
	lift := max(spare, -body.H)
	fc.cut = geom.Rect{}
	for _, p := range puts[:placed] {
		y := top + p.y
		if p.foot {
			y += lift
			if lift < -0.5 {
				fc.cut = geom.Rect{Min: geom.Pt(left, top+bodyAt), Max: geom.Pt(left+body.W, top+bodyAt+body.H+lift)}
			}
		}
		p.k.Place(geom.Pt(left, y))
	}
	for k := range kids.All {
		switch k.Node() {
		case gunim.Node(fc.mark):
			if fc.mark == nil {
				continue
			}
			s := k.Layout(gunim.Constraints{Max: geom.Sz(room, 0)})
			k.Place(geom.Pt(pad.Left, top+(min(line, title.H)-s.H)/2))
		case gunim.Node(fc.buttons):
			if beside {
				k.Place(geom.Pt(x, at))
			}
		}
	}
	fc.size = geom.Sz(w, pad.Top+block+pad.Bottom)
	return fc.size
}

// Paint implements [gunim.Node]. A face handing over is drawn part clear, a little above or below its place.
func (fc *toastFace) Paint(p *paint.Painter, _ gunim.Frame, box geom.Size, kids gunim.Children) {
	a := fc.alpha()
	if a <= 0.001 && fc.next != nil {
		return
	}
	// A face on its way in is painted from its first frame, clear as it is, so its words are in the window to
	// find and to read out as soon as the toast is shown.
	x := min(max(fc.fade.Value(), 0), 1)
	if rolled, _ := fc.rolled(); x < 0.999 || rolled > 0.001 {
		// Coming in, it rises to its place. Going out, it rises on from it.
		rise := toastRise * (1 - x - rolled)
		r := geom.Rect{Max: box.Point()}
		defer p.Layer(paint.LayerOpts{Bounds: r.Inset(geom.Uniform(-2 * toastRise)), Opacity: a})()
		defer p.Push(paint.Translate(geom.Pt(0, rise)))()
	}
	for k := range kids.All {
		if k.Node() == gunim.Node(fc.body) && !fc.cut.Empty() {
			// The body ends where the buttons under it stand, while they keep to the card's foot.
			end := p.Layer(paint.LayerOpts{Bounds: fc.cut, Opacity: 1, Clip: true})
			k.Paint(p)
			end()
			continue
		}
		k.Paint(p)
	}
}

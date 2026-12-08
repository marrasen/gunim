package widget

import (
	"image/color"
	"math"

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

// A section's tokens. Its colours follow [Ink] where a theme leaves them unset, so a theme that sets only its base
// colours gets a header that matches it.
var (
	// SectionHeight is the least height of a section's header row. It grows with the text, and a taller title or
	// trailing node makes the row taller.
	SectionHeight = theme.TextRow("section.height", 36)
	// SectionPadding is the room inside the header row, round the chevron, the title and the trailing node.
	SectionPadding = theme.Insets("section.padding", geom.Insets{Left: 10, Right: 10})
	// SectionRadius rounds the header row's hover and press fills and its focus ring.
	SectionRadius = theme.Length("section.radius", 6)
	// SectionGap is the room between the header row and the body. It opens and shuts with the body.
	SectionGap = theme.Length("section.gap", 4)
	// SectionIndent is how far the body stands in from the section's start edge. At 0, the default, the body
	// stands under the title's words, past the chevron.
	SectionIndent = theme.Length("section.indent", 0)
	// SectionTitleSize is the size of the title's text. At 0, the default, it is [TextSize].
	SectionTitleSize = theme.FontSize("section.title.size", 0)
	// SectionFont is the title's face. Unset, it is [BoldFont], or [Font] where a theme sets Font and leaves
	// BoldFont.
	SectionFont = theme.Choice[*text.Face]("section.title.font", nil)
	// SectionChevronInk colours the chevron. Unset, it is [Ink] at 60%.
	SectionChevronInk = theme.Foreground("section.chevron.ink", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0x99})
	// SectionHover fills the header row under the pointer. Unset, it is [RowHover] as [RowInk] reads it, so a
	// section lights as a row of a list does.
	SectionHover = theme.Color("section.hover", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0x0d})
	// SectionPress fills the header row while it is pressed. Unset, it is [Ink] at 12%.
	SectionPress = theme.Color("section.press", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0x1f})
)

// Section is a part of a page with a header row that opens and shuts the body under it, as a settings panel's
// "Advanced" part.
//
// The header row holds a chevron, the title and an optional trailing node, such as a count. The body folds open and
// shut on a [Fold], and the chevron turns on the fold's own spring, from pointing at the title to pointing down at the
// body. What lies after the section in a [Flex] moves with it. The header row lights under the pointer, fills deeper
// while pressed, and rings when Tab brings the keyboard to it. A click on it, or Space or Enter while it has the
// keyboard, opens and shuts the body. A screen reader hears the header as a button that is expanded or collapsed.
//
// The section stretches across the room it is given. The body stands under the title's words, as
// [SectionIndent] says. A title cut short ends in "…" and shows whole in a tooltip.
type Section struct {
	// Control holds Disabled, Why, Tooltip and KeepFocus, and the header's springs. Disabled fades the header and
	// stops it opening and shutting; the body keeps its own look and input.
	Control
	// Title is the header's words, and the button's name for a screen reader.
	Title string
	// Face sets the title in a face of its own, over [SectionFont].
	Face theme.Token[*text.Face]
	// Trail is a node at the end of the header row, such as a count of what the body holds. It may be set or
	// changed at any time; the section puts it in the tree as it lays out. A click on it opens and shuts the body
	// where it takes no click of its own.
	Trail gunim.Node
	// OnChange runs as the user opens or shuts the body, with whether it is now open.
	OnChange func(open bool, u *gunim.UI) gunim.Intent

	head *sectionHead
	body gunim.Node
	fold *Fold
}

// NewSection returns a section titled title, whose header opens and shuts body, open or shut as open says, at once.
func NewSection(title string, body gunim.Node, open bool) *Section {
	s := &Section{Control: newControl(), Title: title, body: body, fold: NewFold(&sectionBody{child: body}, open)}
	s.head = &sectionHead{s: s, click: Clicker{Repeats: true}}
	return s
}

// Open reports whether the body is open, or opening.
func (s *Section) Open() bool { return s.fold.Open() }

// SetOpen opens or shuts the body and sends no intent. Once the section is laid out the body glides; before that, or
// with a nil u, it jumps. Shutting the body with the keyboard inside it moves the keyboard to the header.
func (s *Section) SetOpen(open bool, u *gunim.UI) {
	if !open && u != nil && u.HasFocus(s.fold) {
		u.Focus(s.head)
	}
	s.fold.SetOpen(open, u)
}

// Body returns the node the section opens and shuts.
func (s *Section) Body() gunim.Node { return s.body }

// Focusable implements [gunim.Focusable]: the keyboard goes to the header row, which is a node of its own.
func (s *Section) Focusable() bool { return false }

// flip opens or shuts the body for the user, and runs OnChange.
func (s *Section) flip(u *gunim.UI) {
	open := !s.fold.Open()
	s.SetOpen(open, u)
	if s.OnChange != nil {
		send(u, s, s.OnChange(open, u))
	}
}

// Children implements [gunim.Composite]: the header row and the fold that holds the body.
func (s *Section) Children() []gunim.Node { return []gunim.Node{s.head, s.fold} }

// Layout implements [gunim.Node]: the header row across the top, and the body under it, as far open as the fold is.
// Bounded, the section is as wide as the room. Unbounded, it is as wide as the header or the body, the wider. While
// the body is shut or shutting, the keyboard stays out of it: on any frame it is found inside, it goes to the header.
func (s *Section) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	th := f.Theme
	s.follow(th)
	if u := f.UI(); u != nil && !s.fold.Open() && u.HasFocus(s.fold) {
		u.Focus(s.head)
	}
	indent := SectionIndent.Get(th)
	if indent <= 0 {
		indent = s.head.lead(th)
	}
	hk, fk := kids.Of(s.head), kids.Of(s.fold)
	var hs, fs geom.Size
	var w float32
	if c.Max.W > 0 {
		hs = hk.Layout(gunim.Constraints{Min: geom.Sz(c.Min.W, 0), Max: geom.Sz(c.Max.W, 0)})
		w = max(hs.W, c.Min.W)
		indent = min(indent, w)
		fs = fk.Layout(gunim.Constraints{Min: geom.Sz(w-indent, 0), Max: geom.Sz(w-indent, 0)})
	} else {
		// With no limit, the body takes its own width, and the header stretches across the wider of the two.
		fs = fk.Layout(gunim.Constraints{Min: geom.Sz(max(c.Min.W-indent, 0), 0)})
		hs = hk.Layout(gunim.Constraints{Min: geom.Sz(c.Min.W, 0)})
		w = max(hs.W, indent+fs.W, c.Min.W)
		if hs.W < w {
			hs = hk.Layout(gunim.Constraints{Min: geom.Sz(w, 0), Max: geom.Sz(w, 0)})
		}
		if indent+fs.W < w {
			fs = fk.Layout(gunim.Constraints{Min: geom.Sz(w-indent, 0), Max: geom.Sz(w-indent, 0)})
		}
	}
	hk.Place(geom.Point{})
	fk.Place(geom.Pt(indent, hs.H))
	return c.Constrain(geom.Sz(w, hs.H+fs.H))
}

// Paint implements [gunim.Node].
func (s *Section) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	kids.Of(s.head).Paint(p)
	kids.Of(s.fold).Paint(p)
}

// sectionBody holds a [Section]'s body under the gap above it, inside the fold, so the gap opens and shuts with the
// body and what lies after the section follows both.
type sectionBody struct{ child gunim.Node }

// Children implements [gunim.Composite].
func (b *sectionBody) Children() []gunim.Node { return []gunim.Node{b.child} }

// Layout implements [gunim.Node]: the body as wide as the room, [SectionGap] down.
func (b *sectionBody) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	gap := SectionGap.Get(f.Theme)
	k := kids.Of(b.child)
	s := k.Layout(gunim.Constraints{Min: geom.Sz(c.Min.W, 0), Max: geom.Sz(c.Max.W, 0)})
	k.Place(geom.Pt(0, gap))
	return c.Constrain(geom.Sz(s.W, gap+s.H))
}

// Paint implements [gunim.Node].
func (b *sectionBody) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	kids.Of(b.child).Paint(p)
}

// sectionHead is a [Section]'s header row: the node that takes the pointer, the keys and the keyboard, and that a
// screen reader hears as a button. It holds the section's Trail.
type sectionHead struct {
	s     *Section
	click Clicker
	// built is the Trail in the tree.
	built gunim.Node
	// title and ell are the title shaped, and its ellipsis; full is how wide the row is with the title whole, and
	// trailW how wide the trailing node is, with the gap before it.
	title, ell shapedText
	full       float32
	trailW     float32
	size       geom.Size
}

// Children implements [gunim.Composite]: the trailing node.
func (h *sectionHead) Children() []gunim.Node {
	h.built = h.s.Trail
	if h.built == nil {
		return nil
	}
	return []gunim.Node{h.built}
}

// trail returns the Trail's child, putting it in the tree, and taking the one it replaces out, where Trail changed.
func (h *sectionHead) trail(kids gunim.Children, f gunim.Frame) (gunim.Child, bool) {
	if want := h.s.Trail; h.built != want && f.UI() != nil {
		if h.built != nil {
			kids.Drop(h.built)
		}
		h.built = want
		if want != nil {
			return kids.Build(want), true
		}
	}
	if h.s.Trail == nil {
		return gunim.Child{}, false
	}
	k := kids.Of(h.s.Trail)
	return k, k.Node() != nil
}

// Focusable implements [gunim.Focusable]: the header takes the keyboard while the section is enabled.
func (h *sectionHead) Focusable() bool { return !h.s.Disabled }

// FocusOnPress implements [gunim.PressFocuser].
func (h *sectionHead) FocusOnPress() bool { return !h.s.KeepFocus }

// face is the title's face.
func (h *sectionHead) face(th *theme.Live) *text.Face {
	if h.s.Face.Key() != "" {
		return faceIn(h.s.Face, th)
	}
	return headFace(SectionFont, th)
}

// style is the title's style.
func (h *sectionHead) style(f gunim.Frame) text.Style {
	size := SectionTitleSize.Get(f.Theme)
	if size <= 0 {
		size = TextSize.Get(f.Theme)
	}
	return text.Style{Size: size, Scale: f.Scale}
}

// lead is where the title starts: past the padding, the chevron and the gap after it.
func (h *sectionHead) lead(th *theme.Live) float32 {
	return SectionPadding.Get(th).Left + IconSize.Get(th) + ControlGap.Get(th)
}

// Layout implements [gunim.Node]: as wide as the room where it is bounded, and else as the row's parts; as tall as
// [SectionHeight], or the tallest part and the padding.
func (h *sectionHead) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	th := f.Theme
	pad := SectionPadding.Get(th)
	lead := h.lead(th)
	run := h.title.shapeStyle(h.face(th), h.s.Title, h.style(f))
	inner := max(IconSize.Get(th), run.Height())
	var ts geom.Size
	tk, ok := h.trail(kids, f)
	if ok {
		room := float32(0)
		if c.Max.W > 0 {
			room = max(1, c.Max.W-lead-pad.Right)
		}
		ts = tk.Layout(gunim.Constraints{Max: geom.Sz(room, 0)})
		inner = max(inner, ts.H)
	}
	hgt := max(SectionHeight.Get(th), pad.Top+inner+pad.Bottom)
	h.trailW = 0
	if ok {
		h.trailW = ControlGap.Get(th) + ts.W
	}
	h.full = lead + run.Advance + h.trailW + pad.Right
	w := h.full
	if c.Max.W > 0 {
		w = c.Max.W
	}
	h.size = c.Constrain(geom.Sz(w, hgt))
	if ok {
		tk.Place(geom.Pt(h.size.W-pad.Right-ts.W, pad.Top+(h.size.H-pad.Top-pad.Bottom-ts.H)/2))
	}
	// A title cut short shows whole in the tooltip.
	h.s.whole = ""
	if h.size.W < h.full-0.5 {
		h.s.whole = h.s.Title
	}
	return h.size
}

// Handle implements [gunim.Handler].
func (h *sectionHead) Handle(e input.Event, u *gunim.UI) bool {
	s := h.s
	s.showTip(e, u, h)
	th := u.Theme()
	if s.Disabled {
		return s.handleDisabled(e, u, nil)
	}
	switch e := e.(type) {
	case input.PointerEnter:
		s.hover.Animate(1, Quick.Get(th))
		// Coming back while still held presses it again.
		if s.held {
			s.squash.Animate(1, Quick.Get(th))
		}
	case input.PointerLeave:
		s.hover.Animate(0, Settle.Get(th))
		s.squash.Animate(0, Settle.Get(th))
	case input.PointerDown:
		if e.Button != input.ButtonPrimary {
			return false
		}
		s.held = true
		h.click.Press(e, 0)
		s.squashIn(th)
	case input.PointerUp:
		if !s.held {
			return false
		}
		s.held = false
		s.squash.Animate(0, Settle.Get(th))
		if h.click.Release(e, over(e.Pos, h.size)) {
			s.flip(u)
		}
	case input.KeyPress:
		if e.Key != input.KeySpace && e.Key != input.KeyEnter && e.Key != input.KeyKPEnter {
			return false
		}
		if e.Repeat {
			// Held down, the key opens or shuts the body once.
			return true
		}
		// The key presses the row as a click does, so it shows however it was reached.
		s.squash.Retarget(1, Quick.Get(th))
		s.squash.Animate(0, Settle.Get(th))
		s.flip(u)
	default:
		return s.ringFollows(e, th)
	}
	return true
}

// Paint implements [gunim.Node]: the row's fills and ring, the chevron turned as far as the body is open, the title
// and the trailing node, all faint while the section is disabled.
func (h *sectionHead) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	s := h.s
	th := f.Theme
	defer s.faint(p, box)()
	row := geom.Rect{Max: box.Point()}
	radius := SectionRadius.Get(th)
	// The fills and the ring only fade, so they stay on whole pixels.
	unstill := p.Still()
	if fill := sectionFill(th, s.hover.Value(), s.squash.Value()); fill.A > 0 {
		p.RRect(row, radius, paint.Solid(fill))
	}
	s.paintRing(p, row, radius, th)
	unstill()
	s.paintGlow(p, row, radius, th)

	pad := SectionPadding.Get(th)
	mid := pad.Top + (box.H-pad.Top-pad.Bottom)/2
	cs := IconSize.Get(th)
	chev := geom.Rc(pad.Left, mid-cs/2, cs, cs)
	func() {
		if turn := s.fold.Shown(); turn > 0 {
			defer p.Push(paint.Rotate(turn*math.Pi/2, chev.Center()))()
		}
		drawIcon(p, th, icon.ChevronRight, chev, colorOrInk(SectionChevronInk, th, 0x99), 1)
	}()

	x := h.lead(th)
	if room := box.W - x - h.trailW - pad.Right; room > 0 && s.Title != "" {
		run := fitRun(h.title.shapeStyle(h.face(th), s.Title, h.style(f)), &h.ell, room)
		run.Paint(p, geom.Pt(x, mid-run.Height()/2), Ink.Get(th))
	}
	if s.Trail != nil {
		if k := kids.Of(s.Trail); k.Node() != nil {
			k.Paint(p)
		}
	}
}

// sectionFill is the header row's fill, lit as far as hover and pressed as far as press, from 0 to 1.
func sectionFill(th *theme.Live, hover, press float32) color.NRGBA {
	hover, press = min(max(hover, 0), 1), min(max(press, 0), 1)
	lit := setOr(SectionHover, th, RowInk(RowHover, th))
	lit.A = uint8(float32(lit.A)*hover + 0.5)
	if press <= 0 {
		return lit
	}
	return anim.Mix(anim.ColorCodec, lit, colorOrInk(SectionPress, th, 0x1f), press)
}

// colorOrInk is t in th where the theme sets it, and else [Ink] at alpha a.
func colorOrInk(t theme.Token[color.NRGBA], th *theme.Live, a uint8) color.NRGBA {
	return setOr(t, th, alpha(Ink.Get(th), a))
}

// Access implements [gunim.Accessible]: a button, expanded while the body is open, and collapsed while it is shut.
func (h *sectionHead) Access() access.Info {
	s := h.s
	st := access.StateExpandable | s.accessState()
	if s.fold.Open() {
		st |= access.StateExpanded
	}
	return s.accessHeld(access.Info{Role: access.RoleButton, Name: s.accessName(s.Title), State: st,
		Actions: []string{access.ActionPress}})
}

// AccessAct implements [gunim.AccessActor]: a press opens or shuts the body, as a click does.
func (h *sectionHead) AccessAct(r access.Request, u *gunim.UI) bool {
	if r.Action != access.ActionPress || h.s.Disabled {
		return false
	}
	h.s.flip(u)
	return true
}

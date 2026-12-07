package widget

import (
	"hash/fnv"
	"image/color"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// Avatar tokens.
var (
	// AvatarSize is an avatar's width and height.
	AvatarSize = theme.TextRow("avatar.size", 24)
	// AvatarText is the size of an avatar's initials, as a share of its size.
	AvatarText = theme.Number("avatar.text", 0.45)
	// AvatarFont is the face of an avatar's initials. Unset, it is [BoldFont].
	AvatarFont = theme.Choice[*text.Face]("avatar.font", nil)
	// AvatarInk colours an avatar's initials.
	AvatarInk = theme.Foreground("avatar.ink", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
	// AvatarFills are the colours an avatar takes from its name, each deep enough for [AvatarInk] on it.
	AvatarFills = [...]theme.Token[color.NRGBA]{
		theme.Color("avatar.fill.1", color.NRGBA{R: 0xb4, G: 0x58, B: 0x8c, A: 0xff}),
		theme.Color("avatar.fill.2", color.NRGBA{R: 0x4f, G: 0x6f, B: 0xc8, A: 0xff}),
		theme.Color("avatar.fill.3", color.NRGBA{R: 0x2f, G: 0x8a, B: 0x6e, A: 0xff}),
		theme.Color("avatar.fill.4", color.NRGBA{R: 0xb0, G: 0x6a, B: 0x2c, A: 0xff}),
		theme.Color("avatar.fill.5", color.NRGBA{R: 0x7a, G: 0x5a, B: 0xc4, A: 0xff}),
		theme.Color("avatar.fill.6", color.NRGBA{R: 0xb8, G: 0x4a, B: 0x4a, A: 0xff}),
		theme.Color("avatar.fill.7", color.NRGBA{R: 0x2b, G: 0x84, B: 0xa8, A: 0xff}),
		theme.Color("avatar.fill.8", color.NRGBA{R: 0x6b, G: 0x76, B: 0x3a, A: 0xff}),
	}
)

// Avatar shows who someone is: their picture, or their initials on a round of colour. The colour comes from the
// name, so one name keeps one colour everywhere, or is given. It stands as a node of its own in a row, or at the
// start of a [Chip] as its Lead.
//
// Once laid out, new initials fade in as the ones before fade out, a new colour fades from the one before, and a new
// picture fades in over the one before, all on [Quick]. It takes no keys.
type Avatar struct {
	anim.Group
	// Name is whose it is. The initials and the colour come from it, and a screen reader reads it.
	Name string
	// Initials, when set, show in place of the ones from the name.
	Initials string
	// Image, when set, shows in place of the initials, cropped to the round from its middle.
	Image *paint.Image
	// Fill, when set, colours the round in place of the colour from the name.
	Fill theme.Token[color.NRGBA]
	// Ink, when set, colours the initials in place of [AvatarInk].
	Ink theme.Token[color.NRGBA]
	// Size, when set, is its width and height in place of [AvatarSize].
	Size theme.Token[float32]

	// named is the name the initials and colour were last worked out for, and fromName and pick what they came to.
	named    string
	fromName string
	pick     int
	learned  bool
	// swap fades the initials and the colour; shaped and wasRun are the initials now and before, shaped.
	swap   *textSwap
	shaped shapedText
	wasRun shapedText
	// pic is how far the picture has faded in over was, the one before.
	pic  *anim.Float
	shot *paint.Image
	was  *paint.Image
	laid bool
}

// NewAvatar returns an avatar for name, showing its initials.
func NewAvatar(name string) *Avatar {
	a := &Avatar{Name: name, swap: newTextSwap(), pic: anim.NewFloat(1)}
	a.Add(a.swap, a.pic)
	return a
}

// Initials returns the initials of name: the first letter of its first word and of its last, in upper case, or the
// first letter alone of a name of one word.
func Initials(name string) string {
	words := strings.Fields(name)
	if len(words) == 0 {
		return ""
	}
	first := func(w string) string {
		r, _ := utf8.DecodeRuneInString(w)
		return string(unicode.ToUpper(r))
	}
	if len(words) == 1 {
		return first(words[0])
	}
	return first(words[0]) + first(words[len(words)-1])
}

// fillIndex is the place in [AvatarFills] that name takes.
func fillIndex(name string) int {
	h := fnv.New32a()
	_, _ = h.Write([]byte(name))
	return int(h.Sum32() % uint32(len(AvatarFills)))
}

// learn works out the initials and the colour from the name, once for each name.
func (a *Avatar) learn() {
	if a.learned && a.named == a.Name {
		return
	}
	a.learned, a.named, a.fromName, a.pick = true, a.Name, Initials(a.Name), fillIndex(a.Name)
}

// initials is what the avatar spells.
func (a *Avatar) initials() string {
	if a.Initials != "" {
		return a.Initials
	}
	return a.fromName
}

// size is the avatar's width and height.
func (a *Avatar) size(th *theme.Live) float32 {
	if a.Size.Key() != "" {
		return a.Size.Get(th)
	}
	return AvatarSize.Get(th)
}

// fill is the round's colour, and colourKey the key of the token it comes from.
func (a *Avatar) fill(th *theme.Live) color.NRGBA {
	if a.Fill.Key() != "" {
		return a.Fill.Get(th)
	}
	return AvatarFills[a.pick].Get(th)
}

func (a *Avatar) colourKey() string {
	if a.Fill.Key() != "" {
		return a.Fill.Key()
	}
	return AvatarFills[a.pick].Key()
}

// face is the initials' face.
func (a *Avatar) face(th *theme.Live) *text.Face {
	if f := AvatarFont.Get(th); f != nil {
		return f
	}
	return faceIn(BoldFont, th)
}

// Layout implements [gunim.Node]: a square as wide as its size.
func (a *Avatar) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	th := f.Theme
	a.learn()
	d := a.size(th)
	a.swap.set(a.initials(), a.colourKey(), geom.Sz(d, d), th, !a.laid)
	if a.Image != a.shot {
		if a.laid {
			a.was = a.shot
			a.pic.Jump(0)
			a.pic.Animate(1, Quick.Get(th))
		}
		a.shot = a.Image
	}
	a.laid = true
	return c.Constrain(geom.Sz(d, d))
}

// Paint implements [gunim.Node].
func (a *Avatar) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	th := f.Theme
	// Only colours fade: the avatar stays where layout put it.
	defer p.Still()()
	d := min(box.W, box.H)
	if d <= 0 {
		return
	}
	r := geom.Rc((box.W-d)/2, (box.H-d)/2, d, d)
	t := clamp01(a.pic.Value())
	if t >= 1 {
		a.was = nil
	}
	if a.shot == nil || t < 1 {
		p.RRect(r, d/2, paint.Solid(a.swap.ink(a.fill(th))))
		a.paintInitials(p, th, r.Min, d)
	}
	if a.was != nil {
		under := float32(1)
		if a.shot == nil {
			under = 1 - t
		}
		p.Image(a.was, r, paint.ImageOpts{Src: squareOf(a.was), Radius: d / 2, Opacity: under})
	}
	if a.shot != nil {
		p.Image(a.shot, r, paint.ImageOpts{Src: squareOf(a.shot), Radius: d / 2, Opacity: t})
	}
}

// paintInitials draws the initials in the middle of the d wide square at at, and the ones before as they fade out.
func (a *Avatar) paintInitials(p *paint.Painter, th *theme.Live, at geom.Point, d float32) {
	ink := AvatarInk.Get(th)
	if a.Ink.Key() != "" {
		ink = a.Ink.Get(th)
	}
	size := d * AvatarText.Get(th)
	face := a.face(th)
	draw := func(run text.Run, c color.NRGBA) {
		run.Paint(p, geom.Pt(at.X+(d-run.Advance)/2, at.Y+(d-run.Height())/2), c)
	}
	if w := a.swap.wasShown(); w > 0 {
		draw(a.wasRun.shape(face, a.swap.was, size), faded(ink, w))
	}
	if a.swap.now != "" {
		draw(a.shaped.shape(face, a.swap.now, size), faded(ink, a.swap.nowShown()))
	}
}

// squareOf is the square in the middle of img, in its pixels.
func squareOf(img *paint.Image) geom.Rect {
	w, h := img.Size()
	s := float32(min(w, h))
	return geom.Rc((float32(w)-s)/2, (float32(h)-s)/2, s, s)
}

// Access implements [gunim.Accessible]: an avatar reads as the name of whose it is.
func (a *Avatar) Access() access.Info {
	return access.Info{Role: access.RoleImage, Name: a.Name}
}

// StatusDot tokens.
var (
	// StatusDotSize is a status dot's width and height, and StatusHalo how far its halo reaches past its edge.
	StatusDotSize = theme.Length("status.dot.size", 8)
	StatusHalo    = theme.Length("status.halo", 3)
	// StatusHaloTint is how much of the dot's colour fills its halo, from 0 to 1.
	StatusHaloTint = theme.Number("status.halo.tint", 0.16)
	// StatusOn is a status dot's colour where it is given none: green, for on or fine.
	StatusOn = theme.Foreground("status.on", color.NRGBA{R: 0x3f, G: 0xbf, B: 0x7f, A: 0xff})
)

// StatusDot is a small round of colour that says how something is, as on or off, beside words that say the same.
// With Halo set, a faint ring of its colour stands round it. The dot fills its box, and the halo lies past it, as CSS's
// box-shadow does, so the dot lines up with the words beside it; a halo of 3 px or less stays inside the room a focus
// ring takes. It stands as a node in a row, or at the start of a [Chip] as its Lead.
//
// Once laid out, a new colour fades from the one before, and the halo fades in and out, on [Quick]. It takes no keys.
type StatusDot struct {
	anim.Group
	// Ink colours the dot; unset, it is [StatusOn].
	Ink theme.Token[color.NRGBA]
	// Halo draws a faint ring of the dot's colour round it.
	Halo bool
	// Label says the status for a screen reader, as "Online", where no words beside the dot say it.
	Label string

	swap *textSwap
	// ring is how far the halo has faded in.
	ring *anim.Float
	laid bool
}

// NewStatusDot returns a status dot in ink, or in [StatusOn] where ink is the zero token.
func NewStatusDot(ink theme.Token[color.NRGBA]) *StatusDot {
	s := &StatusDot{Ink: ink, swap: newTextSwap(), ring: anim.NewFloat(0)}
	s.Add(s.swap, s.ring)
	return s
}

func (s *StatusDot) ink(th *theme.Live) color.NRGBA {
	if s.Ink.Key() != "" {
		return s.Ink.Get(th)
	}
	return StatusOn.Get(th)
}

// Layout implements [gunim.Node]: a square as wide as the dot.
func (s *StatusDot) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	th := f.Theme
	d := StatusDotSize.Get(th)
	key := s.Ink.Key()
	if key == "" {
		key = StatusOn.Key()
	}
	s.swap.set("", key, geom.Sz(d, d), th, !s.laid)
	to := float32(0)
	if s.Halo {
		to = 1
	}
	if !s.laid {
		s.ring.Jump(to)
	} else if s.ring.Target() != to {
		s.ring.Animate(to, Quick.Get(th))
	}
	s.laid = true
	return c.Constrain(geom.Sz(d, d))
}

// Paint implements [gunim.Node]: the dot and its halo, in one op.
func (s *StatusDot) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	th := f.Theme
	defer p.Still()()
	d := min(box.W, box.H)
	if d <= 0 {
		return
	}
	ink := s.swap.ink(s.ink(th))
	r := geom.Rc((box.W-d)/2, (box.H-d)/2, d, d)
	op := paint.RRectOp{Rect: r, Radius: d / 2, Fill: paint.Solid(ink)}
	if h := clamp01(s.ring.Value()); h > 0.001 {
		halo := paint.Faded(ink, clamp01(StatusHaloTint.Get(th))*h)
		op.Shadow = paint.Shadow{Spread: StatusHalo.Get(th), Color: halo, Outside: true}
	}
	p.DrawRRect(op)
}

// Access implements [gunim.Accessible]: the dot reads as its Label.
func (s *StatusDot) Access() access.Info {
	return access.Info{Role: access.RoleImage, Name: s.Label}
}

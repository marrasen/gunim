package widget

import (
	"image/color"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// Tint tokens.
var (
	// TintGap is the room between the colours of a bar split among several. A dot or an icon, too small to spare it,
	// takes 0.
	TintGap = theme.Length("tint.gap", 2)
	// TintBarWidth is a [TintBar]'s thickness, and TintBarRadius the rounding of its ends.
	TintBarWidth  = theme.Length("tintbar.width", 4)
	TintBarRadius = theme.Length("tintbar.radius", 2)
)

// A Tint is one of several colours that share a mark, as the tags of a mail, the calendars of an event or the
// labels of a track share the bar beside it, and the share of the mark it takes. Shares count against their sum, so
// two tints of share 1 each take half.
type Tint struct {
	// Color is the colour. It is the app's data, such as a tag's colour the user chose, so it is a value.
	Color color.NRGBA
	// Share is how much of the mark the colour takes, from 0. A share below 0, or one that is not a finite number,
	// counts as 0.
	Share float32
	// Label names the colour, as its tag's name, for a screen reader: colour is never the only sign.
	Label string
}

// share is t's share as it is drawn: 0 where it is below 0 or not a finite number, so a NaN or an infinity from
// the app neither blanks a bar nor keeps a glide moving for ever.
func (t Tint) share() float32 {
	if !(t.Share > 0) || math.IsInf(float64(t.Share), 1) {
		return 0
	}
	return t.Share
}

// EvenTints are colours cs, each with an even share.
func EvenTints(cs ...color.NRGBA) []Tint {
	out := make([]Tint, len(cs))
	for i, c := range cs {
		out[i] = Tint{Color: c, Share: 1}
	}
	return out
}

// tintLeast is the smallest part of the sum of shares worth drawing, and tintGapFull the part at which the gap
// beside a colour stands in full, so a colour growing in opens its gap as it comes.
const (
	tintLeast   = 0.002
	tintGapFull = 0.08
)

// EachTint calls each with the part of r each of tints takes, by its share: along r for [Horizontal], down it for
// [Vertical], with gap between the parts. A gap opens with the smaller of the colours beside it, so a colour that
// grows in from nothing pushes the others apart as it comes. The gaps give way where r is too short for them, and a
// part too small to see is skipped.
func EachTint(r geom.Rect, gap float32, axis Axis, tints []Tint, each func(part geom.Rect, c color.NRGBA)) {
	sum := float32(0)
	for _, t := range tints {
		sum += t.share()
	}
	if sum <= 0 {
		return
	}
	sz := r.Size()
	long := sz.W
	if axis == Vertical {
		long = sz.H
	}
	long = max(long, 0)
	gap = max(min(gap, long/(2*float32(len(tints)))), 0)
	gaps := float32(0)
	for i := 1; i < len(tints); i++ {
		gaps += gapBetween(gap, tints[i-1], tints[i], sum)
	}
	room := long - gaps
	at := float32(0)
	for i, t := range tints {
		if i > 0 {
			at += gapBetween(gap, tints[i-1], t, sum)
		}
		share := t.share() / sum
		part := room * share
		if share >= tintLeast {
			if axis == Vertical {
				each(geom.Rc(r.Min.X, r.Min.Y+at, sz.W, part), t.Color)
			} else {
				each(geom.Rc(r.Min.X+at, r.Min.Y, part, sz.H), t.Color)
			}
		}
		at += part
	}
}

// gapBetween is the gap between tints a and b, of shares that come to sum.
func gapBetween(gap float32, a, b Tint, sum float32) float32 {
	return gap * min(min(a.share(), b.share())/sum/tintGapFull, 1)
}

// PaintTintBar draws a bar at bar with corners of radius, split among tints along it or down it as axis says, with
// gap between the colours. Each part glows by shadow in its own colour, at shadow's alpha; a zero shadow draws
// none. One tint draws the bar whole, and none draws nothing.
func PaintTintBar(p *paint.Painter, bar geom.Rect, radius, gap float32, axis Axis, tints []Tint, shadow paint.Shadow) {
	EachTint(bar, gap, axis, tints, func(part geom.Rect, c color.NRGBA) {
		if shadow.Color.A == 0 {
			p.RRect(part, radius, paint.Solid(c))
			return
		}
		sh := shadow
		sh.Color = paint.Faded(c, float32(shadow.Color.A)/255)
		p.ShadowRRect(part, radius, paint.Solid(c), sh)
	})
}

// PaintSplit runs draw for what stands in r once for each of tints, in its colour, clipped to its part of r along
// it, with gap between the parts. So any shape splits, as an outlined chip, a dot or an icon. One tint draws once
// with no layer, so a mark of one colour costs nothing more.
func PaintSplit(p *paint.Painter, r geom.Rect, gap float32, tints []Tint, draw func(c color.NRGBA)) {
	switch len(tints) {
	case 0:
		return
	case 1:
		draw(tints[0].Color)
		return
	}
	EachTint(r, gap, Horizontal, tints, func(part geom.Rect, c color.NRGBA) {
		defer p.Layer(paint.LayerOpts{Bounds: part, Clip: true, Opacity: 1})()
		draw(c)
	})
}

// TintGlide is a list of tints on its way to another. Each colour turns into its new one, a colour that comes grows
// in from nothing, opening its gaps as it comes, and one that goes shrinks away in its own colour. A new list part
// way turns every spring toward it with the speed it has, so changes in a row, as undo held down, never stall it. A
// view that paints tints of its own keeps one for each mark, steps it in its Step and paints [TintGlide.Now].
type TintGlide struct {
	parts  []tintPart
	target []Tint
	now    []Tint
	// version counts the changes to now. moved says the springs moved in the last step, and set that a Set turned
	// them since, so a glide at rest steps none of them.
	version uint64
	moved   bool
	set     bool
}

// tintPart is one colour of a glide and its share, on their way.
type tintPart struct {
	c     *anim.Color
	share *anim.Float
	label string
}

// NewTintGlide returns a glide that stands at tints.
func NewTintGlide(tints ...Tint) *TintGlide {
	g := &TintGlide{}
	g.Jump(tints)
	return g
}

// Jump puts the glide at tints at once.
func (g *TintGlide) Jump(tints []Tint) {
	g.target = slices.Clone(tints)
	g.parts = g.parts[:0]
	for _, t := range tints {
		g.parts = append(g.parts, tintPart{c: anim.NewColor(t.Color), share: anim.NewFloat(t.share()), label: t.Label})
	}
	g.moved, g.set = false, false
	g.takeStock()
}

// Set turns the glide toward tints, moving by m.
func (g *TintGlide) Set(tints []Tint, m anim.Motion) {
	g.target = slices.Clone(tints)
	for i, t := range tints {
		if i >= len(g.parts) {
			g.parts = append(g.parts, tintPart{c: anim.NewColor(t.Color), share: anim.NewFloat(0)})
		}
		g.parts[i].c.Retarget(t.Color, m)
		g.parts[i].share.Retarget(t.share(), m)
		g.parts[i].label = t.Label
	}
	for _, s := range g.parts[len(tints):] {
		s.share.Retarget(0, m)
	}
	g.set = true
	g.takeStock()
}

// Step implements [anim.Stepper]: it moves the glide on by dt, and reports whether it still moves. Once it lands,
// the colours that went are dropped.
func (g *TintGlide) Step(dt time.Duration) bool {
	if !g.moved && !g.set {
		return false
	}
	g.set = false
	moving := false
	for _, s := range g.parts {
		if s.c.Step(dt) {
			moving = true
		}
		if s.share.Step(dt) {
			moving = true
		}
	}
	if !moving && len(g.parts) > len(g.target) {
		g.parts = g.parts[:len(g.target)]
	}
	// The step the springs land in moves them too, onto their targets.
	if moving || g.moved {
		g.takeStock()
	}
	g.moved = moving
	return moving
}

// Version changes each time [TintGlide.Now] does: on each frame the glide moves in, the frame it lands in, and a
// Set or a Jump. It belongs in the key of a view that paints the glide (see [Steady]).
func (g *TintGlide) Version() uint64 { return g.version }

// Now is the tints as they stand, for this frame's paint. The glide reuses the slice on its next step.
func (g *TintGlide) Now() []Tint { return g.now }

// Target is the list the glide is on its way to.
func (g *TintGlide) Target() []Tint { return g.target }

// takeStock works out the tints as they stand.
func (g *TintGlide) takeStock() {
	g.version++
	g.now = g.now[:0]
	for _, s := range g.parts {
		g.now = append(g.now, Tint{Color: s.c.Value(), Share: max(s.share.Value(), 0), Label: s.label})
	}
}

// TintBar is a thin bar of colour split among several tints, each by its share, as the bar beside a mail with
// several labels or a track with several tags. It runs along a row, or down a column with Axis [Vertical], as long
// as the room it is given and [TintBarWidth] thick. Once laid out, new tints glide on [Settle], as [TintGlide] says.
// It takes no keys, and a screen reader reads its tints' labels.
type TintBar struct {
	anim.Group
	// Axis is the way the bar runs.
	Axis Axis
	// Label names the bar for a screen reader, before its tints' labels.
	Label string

	glide *TintGlide
	// set is the tints set since the last layout, and pending says there are some.
	set     []Tint
	pending bool
	laid    bool
	// parts are the parts of the bar last worked out, for the key in partsFor, so a bar of many tints at rest
	// works nothing out.
	parts   []tintRect
	partsOf tintPartsKey
}

// tintRect is a part of a bar: where it stands and its colour.
type tintRect struct {
	r geom.Rect
	c color.NRGBA
}

// tintPartsKey is what a bar's parts depend on.
type tintPartsKey struct {
	box     geom.Size
	gap     float32
	axis    Axis
	version uint64
	ok      bool
}

// NewTintBar returns a bar split among tints.
func NewTintBar(tints ...Tint) *TintBar {
	b := &TintBar{glide: NewTintGlide(tints...)}
	b.Add(b.glide)
	return b
}

// Tints returns the tints the bar shows, or glides toward.
func (b *TintBar) Tints() []Tint {
	if b.pending {
		return slices.Clone(b.set)
	}
	return slices.Clone(b.glide.Target())
}

// SetTints sets the tints the bar shows, and sends no intent. Once laid out, the bar glides to them; before, it
// shows them at once. u may be nil.
func (b *TintBar) SetTints(tints []Tint, u *gunim.UI) {
	b.set, b.pending = slices.Clone(tints), true
	u.Invalidate()
}

// Layout implements [gunim.Node]: as long as the room along its axis, and [TintBarWidth] across.
func (b *TintBar) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	th := f.Theme
	if b.pending {
		if b.laid {
			b.glide.Set(b.set, Settle.Get(th))
		} else {
			b.glide.Jump(b.set)
		}
		b.set, b.pending = nil, false
	}
	b.laid = true
	w := TintBarWidth.Get(th)
	if b.Axis == Vertical {
		return c.Constrain(geom.Sz(w, along(c.Min.H, c.Max.H)))
	}
	return c.Constrain(geom.Sz(along(c.Min.W, c.Max.W), w))
}

// along is the length of a bar given least and most room: all of most where it is bounded.
func along(least, most float32) float32 {
	if most < 1e6 {
		return most
	}
	return least
}

// Paint implements [gunim.Node].
func (b *TintBar) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	th := f.Theme
	radius := TintBarRadius.Get(th)
	for _, part := range b.partsFor(box, TintGap.Get(th)) {
		p.RRect(part.r, radius, paint.Solid(part.c))
	}
}

// partsFor returns the bar's parts in box, with gap between them, worked out again only when the box, the gap or
// the tints change.
func (b *TintBar) partsFor(box geom.Size, gap float32) []tintRect {
	k := tintPartsKey{box: box, gap: gap, axis: b.Axis, version: b.glide.Version(), ok: true}
	if k == b.partsOf {
		return b.parts
	}
	b.partsOf = k
	b.parts = b.parts[:0]
	EachTint(geom.Rect{Max: box.Point()}, gap, b.Axis, b.glide.Now(), func(r geom.Rect, c color.NRGBA) {
		b.parts = append(b.parts, tintRect{r: r, c: c})
	})
	return b.parts
}

// Access implements [gunim.Accessible]: an image named by its Label and its tints' labels, as "Labels: Work, Home".
func (b *TintBar) Access() access.Info {
	var names []string
	for _, t := range b.Tints() {
		if t.Label != "" {
			names = append(names, t.Label)
		}
	}
	name := strings.Join(names, ", ")
	if b.Label != "" && name != "" {
		name = b.Label + ": " + name
	} else if b.Label != "" {
		name = b.Label
	}
	return access.Info{Role: access.RoleImage, Name: name}
}

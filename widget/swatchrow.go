package widget

import (
	"image/color"
	"math"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// SwatchRow tokens.
var (
	// SwatchSize is how wide a swatch is, and SwatchGap the room between two, and between the last and the name.
	SwatchSize = theme.Length("swatch.size", 24)
	SwatchGap  = theme.Length("swatch.gap", 8)
	// SwatchRing is the ring round the chosen swatch, SwatchRingWidth wide, SwatchRingGap out from its edge. It is
	// the ink, so it reads against the ground whatever the colour inside it.
	SwatchRing      = theme.Color("swatch.ring", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0xff})
	SwatchRingWidth = theme.Length("swatch.ring.width", 2)
	SwatchRingGap   = theme.Length("swatch.ring.gap", 2)
)

// swatchEdgeFrom is the contrast with the window's ground below which a swatch's edge strengthens toward the ring's
// ink, for it to show its round, and swatchEdgeMost how far toward the ink it goes, for a swatch of the ground's
// colour: far enough for the 3:1 a control's edge needs, and short of the ring round the chosen swatch.
const (
	swatchEdgeFrom = 3
	swatchEdgeMost = 0.55
)

// Swatch is one colour of a [SwatchRow].
type Swatch struct {
	// Color is the swatch's colour.
	Color color.NRGBA
	// Name says the colour, as "Coral": a screen reader reads it, and it shows after the row for the chosen
	// swatch. Unset, a screen reader reads the colour in hex.
	Name string
	// Key tells the swatch apart from the others, so the chosen one stays chosen as SetItems moves it. Unset, the
	// name is the key, and for a swatch with no name, the colour.
	Key Key
}

// key returns the key that tells the swatch apart: its Key, else its Name, else its colour in hex.
func (w Swatch) key() Key {
	switch {
	case w.Key != "":
		return w.Key
	case w.Name != "":
		return Key(w.Name)
	}
	return Key("#" + hexDigits(w.Color))
}

// SwatchRow is a row of round swatches of colour, one of them chosen, for a colour from a small fixed set, as a
// tag's, a calendar's or a label's.
//
// The chosen swatch is ringed in the ink, and its name follows the row. As the choice moves, the ring springs in round
// the new swatch as the old one's fades, and the name cross-fades. The swatch under the pointer lights on a round of
// [RowHover]. Every swatch has a thin edge inside it, as the [ColorPicker]'s, which strengthens toward the ring's ink as
// the colour nears the window's [Background], so a swatch of the ground's own colour still shows its round. A row
// too narrow for every swatch wraps onto more lines.
//
// A click chooses a swatch. With focus, Left and Right, or Up and Down, choose the swatch before or after, and Home and
// End the first and the last; the focus ring glides to the chosen swatch. A screen reader hears a group of radio
// buttons, each named by its swatch's Name.
type SwatchRow struct {
	Control
	// Label names the row for a screen reader, as "Colour". Unset, the Tooltip names it.
	Label string
	// NoName leaves the chosen swatch's name out of the row.
	NoName bool
	// OnChange runs on the UI goroutine when the user chooses a swatch; a non-nil result is sent to the application
	// as the row's intent.
	OnChange func(i int, u *gunim.UI) gunim.Intent

	items    []Swatch
	selected int
	// name shows the chosen swatch's name.
	name *Label
	// on rings the chosen swatch, and off fades the ring of the one left, was.
	was     int
	on, off *anim.Float
	// hot is the swatch under the pointer, or -1; hotV lights it, and cold is the swatch left, fading with coldV.
	hot, cold   int
	hotV, coldV *anim.Float
	// ringX and ringY place the focus ring, gliding to the chosen swatch.
	ringX, ringY *anim.Float
	click        Clicker
	// cell is how wide a swatch's cell is, with its ring's room round it, step from one cell to the next, and
	// perLine how many stand on a line, at the last layout. from and to are the swatches the last paint drew.
	cell, step float32
	perLine    int
	from, to   int
}

// NewSwatchRow returns a row of swatches, the first chosen.
func NewSwatchRow(swatches ...Swatch) *SwatchRow {
	s := &SwatchRow{Control: newControl(), items: swatches, name: NewLabel(""), was: -1, hot: -1, cold: -1,
		on: anim.NewFloat(1), off: anim.NewFloat(0), hotV: anim.NewFloat(0), coldV: anim.NewFloat(0),
		ringX: anim.NewFloat(0), ringY: anim.NewFloat(0), perLine: 1, to: -1}
	s.Add(s.on, s.off, s.hotV, s.coldV, s.ringX, s.ringY)
	s.name.MaxLines = 1
	s.name.Fades = true
	s.name.Text = s.nameOf(0)
	return s
}

// Items returns the swatches.
func (s *SwatchRow) Items() []Swatch { return s.items }

// SetItems makes items the swatches and sends no intent. The chosen swatch stays chosen where items holds its
// [Swatch.Key], and its rings glide to where it now stands once the row is laid out. Where items leaves it out, the
// swatch at its place is chosen, or the last where items are fewer.
func (s *SwatchRow) SetItems(items []Swatch, u *gunim.UI) {
	to := min(max(s.selected, 0), max(len(items)-1, 0))
	if s.selected >= 0 && s.selected < len(s.items) {
		k := s.items[s.selected].key()
		for i, w := range items {
			if w.key() == k {
				to = i
				break
			}
		}
	}
	s.items = items
	s.selected = to
	s.was, s.hot, s.cold = -1, -1, -1
	s.name.Text = s.nameOf(s.selected)
	if s.laid && u != nil {
		s.placeRing(u.Theme())
	} else {
		s.placeRing(nil)
	}
	u.Invalidate()
}

// Selected returns the chosen swatch.
func (s *SwatchRow) Selected() int { return s.selected }

// SetSelected chooses swatch i and sends no intent. Once laid out, its ring springs in as the old one's fades, and the
// focus ring glides to it; before that, or with a nil u, they jump.
func (s *SwatchRow) SetSelected(i int, u *gunim.UI) {
	if i < 0 || i >= len(s.items) || i == s.selected {
		return
	}
	s.was, s.selected = s.selected, i
	s.name.Text = s.nameOf(i)
	if !s.laid || u == nil {
		s.was = -1
		s.on.Jump(1)
		s.off.Jump(0)
		s.placeRing(nil)
		return
	}
	th := u.Theme()
	s.off.Jump(s.on.Value())
	s.off.Animate(0, Settle.Get(th))
	s.on.Jump(0)
	s.on.Animate(1, Bounce.Get(th))
	s.placeRing(th)
	u.Invalidate()
}

// choose chooses i and tells the application.
func (s *SwatchRow) choose(i int, u *gunim.UI) {
	if i < 0 || i >= len(s.items) || i == s.selected {
		return
	}
	s.SetSelected(i, u)
	act(u, s, gunim.CueSelect, s.OnChange, i)
}

// nameOf is the name swatch i shows after the row.
func (s *SwatchRow) nameOf(i int) string {
	if i < 0 || i >= len(s.items) {
		return ""
	}
	return s.items[i].Name
}

// spoken is what a screen reader calls swatch i: its name, or its colour in hex.
func (s *SwatchRow) spoken(i int) string {
	if n := s.items[i].Name; n != "" {
		return n
	}
	return "#" + hexDigits(s.items[i].Color)
}

// cellOf returns swatch i's cell: the swatch with the room for its ring round it.
func (s *SwatchRow) cellOf(i int) geom.Rect {
	line, col := i/s.perLine, i%s.perLine
	return geom.Rc(float32(col)*s.step, float32(line)*s.step, s.cell, s.cell)
}

// at returns the swatch at pt, or -1. The gaps between swatches go half to each side.
func (s *SwatchRow) at(pt geom.Point) int {
	if s.step <= 0 || len(s.items) == 0 {
		return -1
	}
	half := (s.step - s.cell) / 2
	col := int(math.Floor(float64((pt.X + half) / s.step)))
	line := int(math.Floor(float64((pt.Y + half) / s.step)))
	if col < 0 || col >= s.perLine || line < 0 {
		return -1
	}
	if i := line*s.perLine + col; i < len(s.items) {
		return i
	}
	return -1
}

// placeRing moves the focus ring to the chosen swatch, gliding with th's motion, or at once for a nil th.
func (s *SwatchRow) placeRing(th *theme.Live) {
	r := s.cellOf(s.selected)
	if th == nil {
		s.ringX.Jump(r.Min.X)
		s.ringY.Jump(r.Min.Y)
		return
	}
	s.ringX.Animate(r.Min.X, Quick.Get(th))
	s.ringY.Animate(r.Min.Y, Quick.Get(th))
}

// setHot lights swatch i under the pointer, or none for -1: it lights quickly, and the one left fades more slowly.
func (s *SwatchRow) setHot(i int, th *theme.Live) {
	if i == s.hot {
		return
	}
	if s.hot >= 0 {
		s.cold = s.hot
		s.coldV.Jump(s.hotV.Value())
		s.coldV.Animate(0, Settle.Get(th))
	}
	s.hot = i
	s.hotV.Jump(0)
	if i >= 0 {
		s.hotV.Animate(1, Quick.Get(th))
	}
}

// Children implements [gunim.Composite]: the chosen swatch's name.
func (s *SwatchRow) Children() []gunim.Node { return []gunim.Node{s.name} }

// Handle implements [gunim.Handler].
func (s *SwatchRow) Handle(e input.Event, u *gunim.UI) bool {
	s.showTip(e, u, s)
	th := u.Theme()
	if s.Disabled {
		s.setHot(-1, th)
		return s.handleDisabled(e, u, nil)
	}
	switch e := e.(type) {
	case input.PointerEnter:
		s.setHot(s.at(e.Pos), th)
	case input.PointerMove:
		s.setHot(s.at(e.Pos), th)
	case input.PointerLeave:
		s.setHot(-1, th)
	case input.PointerDown:
		i := s.at(e.Pos)
		if e.Button != input.ButtonPrimary || i < 0 {
			return false
		}
		s.click.Press(e, i)
	case input.PointerUp:
		if i := s.at(e.Pos); s.click.Release(e, i) {
			s.choose(i, u)
		}
	case input.KeyPress:
		if e.Mods.Has(input.ModControl) || e.Mods.Has(input.ModAlt) || e.Mods.Has(input.ModSuper) {
			return false
		}
		switch e.Key {
		case input.KeyLeft, input.KeyUp:
			s.choose(s.selected-1, u)
		case input.KeyRight, input.KeyDown:
			s.choose(s.selected+1, u)
		case input.KeyHome:
			s.choose(0, u)
		case input.KeyEnd:
			s.choose(len(s.items)-1, u)
		default:
			return false
		}
	default:
		if !s.ringFollows(e, th) {
			return false
		}
	}
	u.Invalidate()
	return true
}

// Cursor implements [gunim.CursorShaper]: a hand over a swatch.
func (s *SwatchRow) Cursor(pt geom.Point) input.Cursor {
	if !s.Disabled && s.at(pt) >= 0 {
		return input.CursorHand
	}
	return input.CursorArrow
}

// Layout implements [gunim.Node]: the swatches in a row, wrapping onto more lines where it is too narrow, and the
// chosen one's name after the last, or on a line of its own where it has too little room there.
func (s *SwatchRow) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	th := f.Theme
	gap := SwatchGap.Get(th)
	s.cell = SwatchSize.Get(th) + 2*(SwatchRingGap.Get(th)+SwatchRingWidth.Get(th))
	s.step = s.cell + gap
	n := len(s.items)
	all := float32(n)*s.step - gap
	w := c.Max.W
	if w <= 0 {
		w = max(all, 0)
	}
	s.perLine = max(1, min(n, int((w+gap)/s.step)))
	lines := max(1, (n+s.perLine-1)/s.perLine)
	h := float32(lines)*s.step - gap
	width := float32(min(n, s.perLine))*s.step - gap
	name := kids.At(0)
	if s.NoName || n == 0 {
		name.Layout(gunim.Tight(geom.Size{}))
		name.Place(geom.Point{})
	} else {
		last := n - (lines-1)*s.perLine
		x, y := float32(last)*s.step, float32(lines-1)*s.step
		room := w - x
		// The name takes a line of its own where what is left after the swatches would cut it to less than two
		// swatches' room.
		ns := name.Layout(gunim.Constraints{Max: geom.Sz(w, s.cell)})
		switch {
		case ns.W <= room:
		case room >= 2*s.cell:
			ns = name.Layout(gunim.Constraints{Max: geom.Sz(room, s.cell)})
		default:
			x, y = 0, h+gap
			h += gap + s.cell
		}
		name.Place(geom.Pt(x, y+(s.cell-ns.H)/2))
		width = max(width, x+ns.W)
	}
	first := !s.laid
	s.follow(th)
	if first || !s.ringX.Active() && !s.ringY.Active() {
		s.placeRing(nil)
	}
	return c.Constrain(geom.Sz(width, max(h, 0)))
}

// Paint implements [gunim.Node]: the swatches in view, each with its light and its ring, then the name and the focus
// ring.
func (s *SwatchRow) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	defer s.faint(p, box)()
	th := f.Theme
	n := len(s.items)
	s.from, s.to = 0, n-1
	if v, ok := p.Visible(); ok && s.step > 0 {
		s.from = max(0, int(math.Floor(float64(v.Min.Y/s.step)))*s.perLine)
		s.to = min(n-1, int(math.Ceil(float64(v.Max.Y/s.step)))*s.perLine-1)
	}
	size, reach := SwatchSize.Get(th), SwatchRingGap.Get(th)+SwatchRingWidth.Get(th)
	ringW, ground := SwatchRingWidth.Get(th), Background.Get(th)
	for i := s.from; i <= s.to; i++ {
		cell := s.cellOf(i)
		if light := s.light(i); light > 0 {
			func() {
				defer p.Still()()
				p.RRect(cell, s.cell/2, paint.Solid(paint.Faded(RowHover.Get(th), light)))
			}()
		}
		disc := cell.Inset(geom.Uniform(reach))
		col := s.items[i].Color
		p.DrawRRect(paint.RRectOp{Rect: disc, Radius: size / 2, Fill: paint.Solid(col),
			Inset: [2]paint.Shadow{swatchEdge(col, ground, th)}})
		if ring := s.ringOf(i); ring > 0.002 {
			out := (reach - ringW/2) * min(ring, 1.2)
			col := paint.Faded(SwatchRing.Get(th), min(ring, 1))
			p.RRectStroke(disc.Inset(geom.Uniform(-out)), size/2+out, paint.Fill{},
				paint.Stroke{Width: ringW, Color: col})
		}
	}
	kids.At(0).Paint(p)
	if n > 0 {
		s.paintRing(p, geom.Rc(s.ringX.Value(), s.ringY.Value(), s.cell, s.cell), s.cell/2, th)
	}
}

// swatchEdge is the edge inside a swatch of c on ground: the picker's quiet edge, strengthening toward the ring's ink
// as c's contrast with the ground falls from swatchEdgeFrom to none.
func swatchEdge(c, ground color.NRGBA, th *theme.Live) paint.Shadow {
	e := pickEdgeOf(th)
	if t := (swatchEdgeFrom - contrastRatio(c, ground)) / (swatchEdgeFrom - 1); t > 0 {
		e.Color = blendColor(e.Color, SwatchRing.Get(th), swatchEdgeMost*float32(min(t, 1)))
	}
	return e
}

// contrastRatio is the contrast of a and b, as WCAG measures it, from 1 to 21.
func contrastRatio(a, b color.NRGBA) float64 {
	la, lb := relLuminance(a), relLuminance(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}

// light is how lit swatch i is under the pointer, from 0 to 1.
func (s *SwatchRow) light(i int) float32 {
	switch i {
	case s.hot:
		return min(max(s.hotV.Value(), 0), 1)
	case s.cold:
		return min(max(s.coldV.Value(), 0), 1)
	}
	return 0
}

// ringOf is how far swatch i's ring has sprung in: the chosen one's may swing past 1, and the one left fades to 0.
func (s *SwatchRow) ringOf(i int) float32 {
	switch i {
	case s.selected:
		return max(s.on.Value(), 0)
	case s.was:
		return min(max(s.off.Value(), 0), 1)
	}
	return 0
}

// Access implements [gunim.Accessible]: a group of radio buttons, one per swatch in view, named by its swatch.
func (s *SwatchRow) Access() access.Info {
	info := access.Info{Role: access.RoleGroup, Name: s.accessName(s.Label), State: s.accessState()}
	if s.selected >= s.from && s.selected <= s.to {
		info.Active = s.selected - s.from + 1
	}
	for i := s.from; i <= s.to && i < len(s.items); i++ {
		part := access.Info{Role: access.RoleRadioButton, Name: s.spoken(i), Key: uint64(i) + 1,
			State: s.accessState(), Actions: []string{access.ActionPress}, Bounds: s.cellOf(i)}
		if i == s.selected {
			part.State |= access.StateChecked
		}
		info.Parts = append(info.Parts, part)
	}
	return s.accessHeld(info)
}

// AccessAct implements [gunim.AccessActor]: pressing a swatch chooses it.
func (s *SwatchRow) AccessAct(r access.Request, u *gunim.UI) bool {
	i := s.from + r.Part
	if r.Action != access.ActionPress || r.Part < 0 || i > s.to || i >= len(s.items) || s.Disabled {
		return false
	}
	s.choose(i, u)
	return true
}

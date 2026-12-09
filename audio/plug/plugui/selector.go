package plugui

import (
	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/audioui"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/widget"
)

// Selector picks one of a few options, as a synth's panel does: its
// lamps, the chosen one lit, where a knob's cap stands, and under them,
// as under a knob, its title and the chosen option's name, or the name
// of the one under the pointer. A press squashes a lamp, and its release
// over the same lamp picks the option; a press dragged away picks
// nothing. The arrow keys move through the lamps as they stand in the
// grid, and Home and End go to the first and the last. The wheel passes
// it by, to scroll the pane it is in.
// Lamps light and dim gliding, the name turns over as it changes, and
// each lamp's tooltip says what its option does. Tab brings the keyboard
// to it, and a focus ring fades in round it.
type Selector struct {
	anim.Group
	names, tips []string
	// sel is the option chosen, hot the one lit under the pointer, and under the one under the pointer, lit or not.
	sel, hot, under int
	// lit is how lit each lamp is, and shown the name shown, by option,
	// gliding as it changes.
	lit   []*anim.Float
	shown *anim.Float
	// ring is how far the focus ring shows, press how far the lamp at pressed is pushed in, and held says the press
	// is still down.
	ring, press *anim.Float
	pressed     int
	held        bool
	click       widget.Clicker
	// OnPick picks option i, as the user chose it.
	OnPick func(i int, u *gunim.UI)
	// Locked greys the selector, and it picks nothing.
	Locked bool
	// Why says why the selector is locked: while Locked, its tooltip says Why over every lamp, and a screen reader
	// reads it as the selector's description.
	Why string
	// Columns, where set, sets the lamps in rows of so many, as four
	// two by two, which takes less room across; else all in one row.
	Columns int
	// Title is what it picks, written under its lamps as a knob's name.
	Title string
	// Label, where set, names the selector for a screen reader in place of Title.
	Label string
	tip   widget.PartTip
	// grey is how far it has faded as Locked turns on.
	grey  greying
	cells []geom.Rect
	size  geom.Size
}

// SelectorH is how tall a selector is: as tall as a knob.
const SelectorH = KnobH

// NewSelector returns a selector titled title of the options names, each
// with its tooltip of tips, the first chosen.
func NewSelector(title string, names, tips []string) *Selector {
	s := &Selector{Title: title, names: names, tips: tips, hot: -1, under: -1, shown: anim.NewFloat(0), ring: anim.NewFloat(0),
		press: anim.NewFloat(0), grey: newGreying(), click: widget.Clicker{Repeats: true}}
	for i := range names {
		s.lit = append(s.lit, anim.NewFloat(float32(anim.OnOff(i == 0))))
		s.Add(s.lit[i])
	}
	s.Add(s.shown, s.ring, s.press, s.grey.dim)
	return s
}

// Cell is where option i's lamp stands, as last laid out.
func (s *Selector) Cell(i int) geom.Rect { return s.cells[i] }

// Selected returns the option chosen.
func (s *Selector) Selected() int { return s.sel }

// SetSelected chooses option i, as set elsewhere, its lamp gliding lit;
// with no UI, as a selector is made, it is lit at once.
func (s *Selector) SetSelected(i int, u *gunim.UI) {
	i = min(max(i, 0), len(s.names)-1)
	if i == s.sel {
		return
	}
	s.sel = i
	if u == nil {
		for k, l := range s.lit {
			l.Jump(anim.OnOff(k == s.sel))
		}
		s.shown.Jump(float32(s.sel))
		return
	}
	s.glide(u)
}

// glide moves each lamp, and the name, toward what is chosen and under
// the pointer.
func (s *Selector) glide(u *gunim.UI) {
	sp := widget.Quick.Get(u.Theme())
	for i, l := range s.lit {
		l.Animate(anim.OnOff(i == s.sel), sp)
	}
	show := s.sel
	if s.hot >= 0 {
		show = s.hot
	}
	s.shown.Animate(float32(show), sp)
	u.Invalidate()
}

// The lamps' grid: how far apart their rows and their columns stand, and
// where their middle is, as a knob's cap's.
const (
	lampRow = 16
	lampCol = 16
	lampMid = 4 + 17
)

// grid returns how many lamps stand across, and how many rows they
// take.
func (s *Selector) grid() (cols, rows int) {
	cols = len(s.names)
	if s.Columns > 0 && s.Columns < cols {
		cols = s.Columns
	}
	return cols, (len(s.names) + cols - 1) / cols
}

// lampsAt returns where the lamps' rows run, from their top to their
// foot.
func (s *Selector) lampsAt() (top, foot float32) {
	_, rows := s.grid()
	h := float32(rows) * lampRow
	return lampMid - h/2, lampMid + h/2
}

// Layout implements [gunim.Node]: a lamp each, evenly across, in rows
// of Columns where it is set, as tall as a knob, the title and the
// name under them. As it is locked it fades, lets go of a press, and
// lights no lamp under the pointer; freed under it, it lights the lamp there.
func (s *Selector) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	cols, _ := s.grid()
	s.size = c.Constrain(geom.Sz(max(float32(cols)*lampCol+16, 48), SelectorH))
	if s.grey.follow(s.Locked, f.Theme) {
		hot := s.under
		if s.Locked {
			hot = -1
		}
		if hot != s.hot {
			s.hot = hot
			s.glide(f.UI())
		}
	}
	if s.Locked && s.held {
		s.held = false
		s.press.Animate(0, widget.Bounce.Get(f.Theme))
	}
	if s.grey.over {
		s.tip.Retext(s.tipAt(s.under))
	}
	// The columns lampCol apart, about the middle.
	left := (s.size.W - float32(cols)*lampCol) / 2
	top, _ := s.lampsAt()
	s.cells = s.cells[:0]
	for i := range s.names {
		s.cells = append(s.cells, geom.Rc(left+float32(i%cols)*lampCol, top+float32(i/cols)*lampRow, lampCol, lampRow))
	}
	return s.size
}

// Paint implements [gunim.Node].
func (s *Selector) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	th := f.Theme
	ink, accent := widget.Ink.Get(th), widget.Accent.Get(th)
	defer s.grey.faint(p, th, box)()
	if len(s.cells) > 0 {
		// The ring runs round the lamps' grid, 6 out from the middle of the lamps at its corners.
		g := geom.Rect{Min: s.cells[0].Min, Max: s.cells[len(s.cells)-1].Max}
		for _, r := range s.cells {
			g = g.Union(r)
		}
		widget.FocusRing(p, g.Inset(geom.Uniform(lampCol/2-6)), 6, s.grey.ring(s.ring.Value()), th)
	}
	for i, r := range s.cells {
		lit := s.lit[i].Value()
		cx, cy := (r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2
		if lit > 0.01 {
			p.ShadowRRect(geom.Rc(cx-5, cy-5, 10, 10), 5, paint.Solid(paint.Faded(accent, 0.3*lit)),
				paint.Shadow{Blur: 8 * lit, Color: paint.Faded(accent, 0.4*lit)})
		}
		lamp := anim.MixColor(paint.Faded(ink, 0.16), accent, lit)
		if i == s.hot && i != s.sel {
			lamp = paint.Faded(ink, 0.4)
		}
		// The lamp pressed squashes and lights toward the accent.
		lr := float32(3.5)
		if i == s.pressed {
			pr := s.press.Value()
			lamp = anim.MixColor(lamp, accent, 0.5*pr)
			lr *= 1 - 0.25*pr
		}
		p.RRect(geom.Rc(cx-lr, cy-lr, 2*lr, 2*lr), lr, paint.Solid(lamp))
	}
	// The title, as a knob's name, and under it the name: the chosen
	// option's, or the one under the pointer, the words before sliding
	// away as the new come, as a knob's value.
	const text = selectorText
	fit := fitName(s.Title, text, box.W)
	title := fit.run(s.Title)
	title.Paint(p, geom.Pt((box.W-title.Advance)/2, fit.top(title, lampMid+17+4)), paint.Faded(ink, 0.6))
	at := s.shown.Value()
	for i := range s.names {
		d := at - float32(i)
		if d <= -1 || d >= 1 {
			continue
		}
		alpha := (1 - abs32(d)) * 0.9
		if i != s.sel {
			alpha *= 0.7
		}
		t := audioui.Shaped(s.names[i], text, false, true)
		t.Paint(p, geom.Pt((box.W-t.Advance)/2-d*20, lampMid+17+4+fit.height), paint.Faded(ink, alpha))
	}
}

// selectorText is the size of a selector's title and names, as a knob's.
const selectorText = 10.5

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// at returns the option at pos, or -1: the lamp's, or, under the
// lamps, the one of the last row's above.
func (s *Selector) at(pos geom.Point) int {
	if pos.Y < 0 || pos.Y >= s.size.H {
		return -1
	}
	top, foot := s.lampsAt()
	y := min(max(pos.Y, top), foot-1)
	for i, r := range s.cells {
		if pos.X >= r.Min.X && pos.X < r.Max.X && y >= r.Min.Y && y < r.Max.Y {
			return i
		}
	}
	return -1
}

// pick picks option i, as the user chose it.
func (s *Selector) pick(i int, u *gunim.UI) {
	if s.Locked || i < 0 || i >= len(s.names) || i == s.sel {
		return
	}
	s.sel = i
	u.Cue(gunim.CueSelect, s)
	s.glide(u)
	if s.OnPick != nil {
		s.OnPick(i, u)
	}
}

// Focusable implements [gunim.Focusable].
func (s *Selector) Focusable() bool { return !s.Locked }

// Handle implements [gunim.Handler].
func (s *Selector) Handle(e input.Event, u *gunim.UI) bool {
	tip := ""
	switch pe := e.(type) {
	case input.PointerMove:
		s.under = s.at(pe.Pos)
		tip = s.tipAt(s.under)
	case input.PointerLeave:
		s.under = -1
	}
	if _, ok := e.(input.PointerMove); ok || isLeave(e) {
		s.tip.Handle(e, u, s, tip)
	}
	s.grey.track(e)
	if followRing(s.ring, e, u) {
		return true
	}
	if s.Locked {
		return handleGreyed(e)
	}
	switch e := e.(type) {
	case input.PointerMove:
		if h := s.at(e.Pos); h != s.hot {
			s.hot = h
			s.glide(u)
		}
		if s.held {
			s.press.Animate(anim.OnOff(s.at(e.Pos) == s.pressed), widget.Quick.Get(u.Theme()))
		}
	case input.PointerLeave:
		s.hot = -1
		s.glide(u)
	case input.PointerDown:
		if e.Button != input.ButtonPrimary || s.Locked {
			return false
		}
		s.tip.Hide(u)
		i := s.at(e.Pos)
		s.click.Press(e, i)
		if i < 0 {
			return true
		}
		s.held, s.pressed = true, i
		s.press.Animate(1, widget.Quick.Get(u.Theme()))
		u.Invalidate()
	case input.PointerUp:
		if !s.held || e.Button != input.ButtonPrimary {
			return false
		}
		s.held = false
		s.press.Animate(0, widget.Bounce.Get(u.Theme()))
		u.Invalidate()
		// It acts on the release over the lamp pressed, so a press dragged away does nothing.
		if i := s.at(e.Pos); s.click.Release(e, i) {
			s.pick(i, u)
		}
	case input.KeyPress:
		// Ctrl, Alt or Super with a key is the window's shortcut, such as
		// Alt+Left to the loop's start: the selector leaves it be.
		if e.Mods.Has(input.ModControl) || e.Mods.Has(input.ModAlt) || e.Mods.Has(input.ModSuper) {
			return false
		}
		i, ok := s.move(e.Key)
		if !ok {
			return false
		}
		s.pick(i, u)
	default:
		return false
	}
	return true
}

// tipAt is what the tooltip says over lamp i: Why while locked with one, else what the option does.
func (s *Selector) tipAt(i int) string {
	if s.Locked && s.Why != "" {
		return s.Why
	}
	if i >= 0 && i < len(s.tips) {
		return s.names[i] + ": " + s.tips[i]
	}
	if s.size.W > 0 && fitName(s.Title, selectorText, s.size.W).cut != nil {
		// The title drawn is cut short: the tooltip says it whole.
		return s.Title
	}
	return ""
}

// move returns the option key moves to from the one chosen, and false for a key that moves nothing.
func (s *Selector) move(key input.Key) (int, bool) {
	cols, rows := s.grid()
	i, n := s.sel, len(s.names)
	switch key {
	case input.KeyLeft:
		i--
	case input.KeyRight:
		i++
	case input.KeyUp, input.KeyDown:
		d := 1
		if rows > 1 {
			d = cols
		}
		if key == input.KeyUp {
			d = -d
		}
		// A lamp past the grid's edge leaves the choice where it is.
		if i+d >= 0 && i+d < n {
			i += d
		}
	case input.KeyHome:
		i = 0
	case input.KeyEnd:
		i = n - 1
	default:
		return 0, false
	}
	return min(max(i, 0), n-1), true
}

func isLeave(e input.Event) bool {
	_, ok := e.(input.PointerLeave)
	return ok
}

// Access implements [gunim.Accessible]: a list of tabs named by its
// Label or its title, one an option, as a segmented control reads.
func (s *Selector) Access() access.Info {
	info := access.Info{Role: access.RoleTabList, Name: s.Title, Value: s.names[s.sel]}
	if s.Label != "" {
		info.Name = s.Label
	}
	if s.Locked {
		info.State, info.Description = access.StateDisabled, s.Why
	}
	for i, n := range s.names {
		part := access.Info{Role: access.RoleTab, Name: n, Actions: []string{access.ActionPress}}
		if s.Locked {
			part.Actions, part.State = nil, access.StateDisabled
		}
		if i < len(s.tips) {
			part.Description = s.tips[i]
		}
		if i == s.sel {
			part.State |= access.StateSelected
		}
		if i < len(s.cells) {
			part.Bounds = s.cells[i]
		}
		info.Parts = append(info.Parts, part)
	}
	return info
}

// AccessAct implements [gunim.AccessActor]: pressing an option picks
// it.
func (s *Selector) AccessAct(r access.Request, u *gunim.UI) bool {
	if r.Action != access.ActionPress || r.Part < 0 || r.Part >= len(s.names) || s.Locked {
		return false
	}
	s.pick(r.Part, u)
	return true
}

package widget

import (
	"image/color"
	"math"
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

// StatusSwitch tokens.
var (
	// StatusSwitchHeight is its height, StatusSwitchPadding the room at
	// its ends, and StatusSwitchGap the room between its words, its
	// Extra and its switch.
	StatusSwitchHeight  = theme.TextRow("statusswitch.height", 28)
	StatusSwitchPadding = theme.Length("statusswitch.padding", 10)
	StatusSwitchGap     = theme.Length("statusswitch.gap", 8)
	// StatusSwitchTrackWidth and StatusSwitchTrackHeight size its
	// switch's track.
	StatusSwitchTrackWidth  = theme.Length("statusswitch.track.width", 24)
	StatusSwitchTrackHeight = theme.Length("statusswitch.track.height", 14)
	// StatusSwitchSize is the size of its words, and StatusSwitchFont
	// their face. Unset, the face is [MediumFont], or [Font] where a theme
	// sets Font and leaves MediumFont.
	StatusSwitchSize = theme.FontSize("statusswitch.size", 12)
	StatusSwitchFont = theme.Choice[*text.Face]("statusswitch.font", nil)
	// StatusSwitchTint is how much of the state's colour fills the chip,
	// from 0 to 1. StatusSwitchTintHover is how much fills it under the
	// pointer and StatusSwitchTintPress while pressed, so the chip deepens
	// in its own colour.
	StatusSwitchTint      = theme.Length("statusswitch.tint", 0.11)
	StatusSwitchTintHover = theme.Length("statusswitch.tint.hover", 0.18)
	StatusSwitchTintPress = theme.Length("statusswitch.tint.press", 0.24)
	// StatusSwitchKnobInset is the room between the knob and its track's
	// edge.
	StatusSwitchKnobInset = theme.Length("statusswitch.knob.inset", 2)
	// StatusSwitchTrackEdge is how wide a line in the state's colour edges
	// the track while the switch is off. It fades out as the switch turns
	// on. Zero, the default, draws none.
	StatusSwitchTrackEdge = theme.Length("statusswitch.track.edge", 0)
	// StatusSwitchKnobOff is the knob's colour while the switch is off.
	// Unset, it is [Knob] a quarter of the way to [SwitchOff], quieter
	// than the knob of a switch that is on.
	StatusSwitchKnobOff = theme.Color("statusswitch.knob.off", color.NRGBA{R: 0xc2, G: 0xc5, B: 0xcd, A: 0xff})
	// StatusSwitchSpinner is the size of the ring that turns before the
	// words while busy, StatusSwitchSpinnerWidth its line's width, and
	// StatusSwitchSpinnerGap the room between it and the words.
	StatusSwitchSpinner      = theme.Length("statusswitch.spinner", 12)
	StatusSwitchSpinnerWidth = theme.Length("statusswitch.spinner.width", 1.5)
	StatusSwitchSpinnerGap   = theme.Length("statusswitch.spinner.gap", 5)
	// StatusSwitchSpinnerTrack is how much of the state's colour the
	// ring under the spinner's arc takes, from 0 to 1.
	StatusSwitchSpinnerTrack = theme.Number("statusswitch.spinner.track", 0.3)
	// StatusSwitchBusyKnob is how much of the knob shows while busy, from
	// 0 to 1.
	StatusSwitchBusyKnob = theme.Number("statusswitch.busy.knob", 0.6)
)

// statusTurn is how long the busy spinner takes to go round once, and
// statusArc how much of the ring its arc covers.
const (
	statusTurn = 800 * time.Millisecond
	statusArc  = 0.25
)

// StatusSwitch says how something is, in words in a rounded chip of the
// state's colour, with a switch at its end that changes it: a
// connection, a sync, a server. Its words say only the state, the same
// whatever a click will do.
//
// The knob slides as the state changes, and the chip's colour fades from
// one state's to the next. A press squashes the knob; under the pointer
// the chip lightens. While busy, as for something on its way on, a
// small ring turns before the words and the knob dims: the chip widens
// to make room for the ring as it fades in, and narrows as it fades
// out. With motion off the ring stands still.
//
// A click, or Space or Enter with the keyboard on it, runs OnChange
// with the state asked for; a key held down asks once. The app sets the
// state with SetChecked once it has changed.
type StatusSwitch struct {
	Control
	// Label is the state in words, as "connected" or "23 ms".
	Label string
	// Ink is the state's colour: of the words, the chip's fill and the
	// switch. Unset, it is the theme's [Ink].
	Ink theme.Token[color.NRGBA]
	// Face, when set, is its words' face in place of [StatusSwitchFont].
	Face theme.Token[*text.Face]
	// Bare leaves the words out, and the chip's fill shows only under
	// the pointer: the switch alone, its colour saying the state, for
	// where room is short.
	Bare bool
	// Extra, when set, is drawn between the words and the switch, such
	// as a compact [LiveGraph] of what goes over a connection.
	Extra gunim.Node
	// OnChange runs on the UI goroutine when the switch is flipped, with
	// the state asked for; a non-nil result is sent to the application
	// as the switch's intent.
	OnChange func(on bool, u *gunim.UI) gunim.Intent

	// checked and busy are the state; knob runs from off to on, and tone
	// from the last state's colour, was, to this one's, now.
	checked, busy bool
	knob, tone    *anim.Float
	now, was      color.NRGBA
	inked         bool
	click         Clicker
	size          geom.Size
	text          shapedText
	laid          bool
	// spin runs from 0 to 1 as the switch turns busy: the spinner fades
	// in and its room opens. room is the spinner's room with its gap, as
	// of the last layout, and grew how far the last step widened the chip.
	spin       *anim.Float
	room, grew float32
	// since is when the spinner began to turn, so its turn follows the
	// frame clock; turns says it turns, painted that the switch was
	// painted since the last step, and arc holds the spinner's points.
	since          time.Time
	turns, painted bool
	arc            []paint.RibbonPoint
}

// NewStatusSwitch returns a status switch saying label, off.
func NewStatusSwitch(label string) *StatusSwitch {
	s := &StatusSwitch{Control: newControl(), Label: label, knob: anim.NewFloat(0), tone: anim.NewFloat(1),
		spin: anim.NewFloat(0)}
	s.Add(s.knob, s.tone, s.spin)
	return s
}

// Checked reports whether the switch is on.
func (s *StatusSwitch) Checked() bool { return s.checked }

// SetChecked turns the switch on or off and sends no intent. Once laid
// out, the knob slides there; before, it is there at once. u may be nil.
func (s *StatusSwitch) SetChecked(on bool, u *gunim.UI) {
	if s.checked == on {
		return
	}
	s.checked = on
	u.Invalidate()
}

// CancelPress ends a press under way on the switch, by the pointer, a finger or Space, with nothing flipped and no
// sound: the release, or Space coming up, then does nothing, and the knob springs back. Call it where what the switch
// stands for changes by itself under a press, which was meant for what it said before. A press after acts as ever.
// u may be nil.
func (s *StatusSwitch) CancelPress(u *gunim.UI) {
	s.click.Cancel()
	s.cancelPress(u, Bounce)
}

// Busy reports whether the switch shows work under way.
func (s *StatusSwitch) Busy() bool { return s.busy }

// SetBusy shows work under way, as for something on its way, with a
// ring that turns before the words, or ends it, and sends no intent.
// Once laid out, the ring fades in or out; before, it is there at once.
// u may be nil.
func (s *StatusSwitch) SetBusy(busy bool, u *gunim.UI) {
	if s.busy == busy {
		return
	}
	s.busy = busy
	u.Invalidate()
}

// Step implements [gunim.Animator]: the spinner keeps drawing while it
// turns and is painted. One out of sight lets the window rest.
func (s *StatusSwitch) Step(dt time.Duration) bool {
	turning := s.turns && s.painted
	if dt > 0 {
		s.painted = false
	}
	was := s.spin.Value()
	moving := s.Control.Step(dt)
	s.grew = (s.spin.Value() - was) * s.room
	return moving || turning
}

// SizeMoved implements [gunim.SizeMover]: the chip widens as the spinner
// fades in, and narrows as it fades out.
func (s *StatusSwitch) SizeMoved() geom.Size { return geom.Sz(s.grew, 0) }

// spinShown is how far the spinner has faded in, from 0 to 1.
func (s *StatusSwitch) spinShown() float32 { return min(max(s.spin.Value(), 0), 1) }

// Children implements [gunim.Composite]: Extra, when set.
func (s *StatusSwitch) Children() []gunim.Node {
	if s.Extra == nil {
		return nil
	}
	return []gunim.Node{s.Extra}
}

// target is the state's colour.
func (s *StatusSwitch) target(th *theme.Live) color.NRGBA {
	if s.Ink.Key() != "" {
		return s.Ink.Get(th)
	}
	return Ink.Get(th)
}

// face is the face of its words.
func (s *StatusSwitch) face(th *theme.Live) *text.Face {
	return widgetFace(s.Face, StatusSwitchFont, th)
}

// words is its words, shaped.
func (s *StatusSwitch) words(th *theme.Live) text.Run {
	return s.text.shape(s.face(th), s.Label, StatusSwitchSize.Get(th))
}

// colour is the chip's colour now, fading from the state before's.
func (s *StatusSwitch) colour() color.NRGBA {
	return anim.Mix(anim.ColorCodec, s.was, s.now, min(max(s.tone.Value(), 0), 1))
}

// Layout implements [gunim.Node]: as wide as its words, Extra and
// switch, or as it is made wider; the switch at the end.
func (s *StatusSwitch) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	th := f.Theme
	s.follow(th)
	to := float32(0)
	if s.checked {
		to = 1
	}
	busy := anim.OnOff(s.busy)
	if !s.laid {
		s.knob.Jump(to)
		s.spin.Jump(busy)
	} else {
		s.knob.Animate(to, Settle.Get(th))
		if s.spin.Target() != busy {
			s.spin.Animate(busy, Settle.Get(th))
		}
	}
	// The colour fades from the last state's to this one's.
	if ink := s.target(th); !s.inked || ink != s.now {
		s.was = ink
		if s.inked {
			s.was = s.colour()
			s.tone.Jump(0)
			s.tone.Animate(1, Settle.Get(th))
		}
		s.now, s.inked = ink, true
	}
	s.laid = true
	pad, gap, tw := StatusSwitchPadding.Get(th), StatusSwitchGap.Get(th), StatusSwitchTrackWidth.Get(th)
	s.room = StatusSwitchSpinner.Get(th) + StatusSwitchSpinnerGap.Get(th)
	w := pad + tw + pad + s.room*s.spinShown()
	var extra geom.Size
	if s.Extra != nil {
		extra = kids.At(0).Layout(gunim.Constraints{Max: geom.Sz(c.Max.W, StatusSwitchHeight.Get(th))})
		if extra.W > 0 {
			w += extra.W + gap
		}
	}
	if !s.Bare {
		w += s.words(th).Advance + gap
	}
	s.size = c.Constrain(geom.Sz(w, StatusSwitchHeight.Get(th)))
	if s.Extra != nil {
		kids.At(0).Place(geom.Pt(s.size.W-pad-tw-gap-extra.W, (s.size.H-extra.H)/2))
	}
	return s.size
}

// Paint implements [gunim.Node].
func (s *StatusSwitch) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	defer s.faint(p, box)()
	th := f.Theme
	ink := s.colour()
	r := geom.Rect{Max: box.Point()}
	radius := box.H / 2
	p.RRect(r, radius, paint.Solid(s.fill(ink, th)))
	s.paintGlow(p, r, radius, th)
	s.paintRing(p, r, radius, th)
	pad, gap := StatusSwitchPadding.Get(th), StatusSwitchGap.Get(th)
	tw, tht := StatusSwitchTrackWidth.Get(th), StatusSwitchTrackHeight.Get(th)
	spin := s.spinShown()
	room := s.room * spin
	x, lead := box.W-pad-tw, pad
	if s.Bare && s.Extra == nil {
		lead = (box.W - tw - room) / 2
		x = lead + room
	}
	s.paintSpinner(p, f, geom.Pt(lead+StatusSwitchSpinner.Get(th)/2, box.H/2), ink, spin)
	lead += room
	if !s.Bare {
		run := s.words(th)
		run.PaintFaded(p, geom.Pt(lead, box.H/2-run.Height()/2), ink, max(x-lead-gap, 0), TextFade.Get(th))
	}
	if s.Extra != nil {
		kids.At(0).Paint(p)
	}
	s.paintSwitch(p, f, geom.Rc(x, box.H/2-tht/2, tw, tht), ink)
}

// fill is the chip's fill in ink: the state's colour at the chip's tint,
// deepening toward the hover tint under the pointer and the press tint
// as it is pressed. A bare chip is clear at rest.
func (s *StatusSwitch) fill(ink color.NRGBA, th *theme.Live) color.NRGBA {
	tint := StatusSwitchTint.Get(th)
	if s.Bare {
		tint = 0
	}
	tint += (StatusSwitchTintHover.Get(th) - tint) * min(max(s.hover.Value(), 0), 1)
	tint += (StatusSwitchTintPress.Get(th) - tint) * min(max(s.squash.Value(), 0), 1)
	ink.A = uint8(float32(ink.A)*min(max(tint, 0), 1) + 0.5)
	return ink
}

// paintSpinner draws the busy spinner centred on c, shown of the way
// faded in: a faint ring, and over it an arc of the ring in ink that
// turns once each statusTurn while motion is on. It counts as painted
// only where the clips round it let it show, so a busy switch scrolled
// out of sight lets the window rest.
func (s *StatusSwitch) paintSpinner(p *paint.Painter, f gunim.Frame, c geom.Point, ink color.NRGBA, shown float32) {
	th := f.Theme
	d := StatusSwitchSpinner.Get(th)
	seen, told := p.Visible()
	s.painted = !told || c.X+d/2 > seen.Min.X && c.X-d/2 < seen.Max.X && c.Y+d/2 > seen.Min.Y && c.Y-d/2 < seen.Max.Y
	s.turns = shown > 0.001 && theme.Scale.Get(th) > 0
	if !s.turns {
		s.since = time.Time{}
	}
	if shown <= 0.001 {
		return
	}
	w := StatusSwitchSpinnerWidth.Get(th)
	r := d/2 - w/2
	track := paint.Faded(ink, shown*min(max(StatusSwitchSpinnerTrack.Get(th), 0), 1))
	p.RRectStroke(geom.Rc(c.X-r, c.Y-r, 2*r, 2*r), r, paint.Fill{}, paint.Stroke{Width: w, Color: track})
	// At rest the arc is centred on the top, as a ring whose top border alone is coloured.
	turn := float32(-math.Pi * statusArc)
	if s.turns {
		if s.since.IsZero() {
			s.since = f.Now
		}
		turn += 2 * math.Pi * float32(f.Now.Sub(s.since)%statusTurn) / float32(statusTurn)
	}
	s.arc = arc(s.arc[:0], c, r, w, statusArc, paint.Faded(ink, shown))
	defer p.Push(paint.Rotate(turn, c))()
	p.Ribbon(s.arc)
}

// paintSwitch draws the switch in track, as a [Switch] draws its own:
// the track the state's colour while on and the switch's off colour
// while off, edged in the state's colour by [StatusSwitchTrackEdge]; the
// knob squashed by a press, [StatusSwitchKnobOff] while off, and dimmed
// while busy.
func (s *StatusSwitch) paintSwitch(p *paint.Painter, f gunim.Frame, track geom.Rect, ink color.NRGBA) {
	th := f.Theme
	on := min(max(s.knob.Value(), 0), 1)
	h := track.Size().H
	edge := ink
	edge.A = uint8(float32(edge.A)*(1-on) + 0.5)
	edged(p, track, h/2, anim.Mix(anim.ColorCodec, SwitchOff.Get(th), ink, on), edge, StatusSwitchTrackEdge.Get(th))
	inset := StatusSwitchKnobInset.Get(th)
	d := h - 2*inset
	stretch := d * 0.3 * s.squash.Value()
	kx := track.Min.X + inset + (track.Size().W-2*inset-d-stretch)*on
	knob := anim.Mix(anim.ColorCodec, knobOff(th), Knob.Get(th), on)
	knob = paint.Faded(knob, 1-(1-min(max(StatusSwitchBusyKnob.Get(th), 0), 1))*s.spinShown())
	p.ShadowRRect(geom.Rc(kx, track.Min.Y+inset, d+stretch, d), d/2, paint.Solid(knob),
		paint.Shadow{Offset: geom.Pt(0, 1), Blur: 2, Color: KnobShadow.Get(th)})
}

// knobOff is [StatusSwitchKnobOff], or [Knob] a quarter of the way to [SwitchOff].
func knobOff(th *theme.Live) color.NRGBA {
	return StatusSwitchKnobOff.GetOr(th, anim.Mix(anim.ColorCodec, Knob.Get(th), SwitchOff.Get(th), 0.25))
}

// Handle implements [gunim.Handler]: a click, or Space or Enter with
// the keyboard on it, asks for the other state.
func (s *StatusSwitch) Handle(e input.Event, u *gunim.UI) bool {
	s.showTip(e, u, s)
	th := u.Theme()
	if s.Disabled {
		return s.handleDisabled(e, u, nil)
	}
	if k, ok := e.(input.KeyPress); !ok || k.Mods == 0 {
		act, took := s.keyAct(e, u, true, Bounce)
		if act {
			s.flip(u)
		}
		if took {
			return true
		}
	}
	if s.ringFollows(e, th) {
		_, lost := e.(input.FocusLost)
		return !lost
	}
	switch e := e.(type) {
	case input.PointerEnter:
		s.hover.Animate(1, Quick.Get(th))
	case input.PointerLeave:
		s.hover.Animate(0, Settle.Get(th))
		s.squash.Animate(0, Bounce.Get(th))
	case input.PointerDown:
		if e.Button != input.ButtonPrimary {
			return false
		}
		s.held = true
		s.click.Press(e, 0)
		s.squashIn(th)
	case input.PointerUp:
		if !s.held {
			return false
		}
		s.held = false
		s.squash.Animate(0, Bounce.Get(th))
		if s.click.Release(e, over(e.Pos, s.size)) {
			s.flip(u)
		}
	default:
		return false
	}
	return true
}

// flip runs OnChange with the state asked for, sounding the toggle.
func (s *StatusSwitch) flip(u *gunim.UI) {
	s.keys.Drop()
	on := !s.checked
	cue := gunim.CueToggleOn
	if !on {
		cue = gunim.CueToggleOff
	}
	if s.OnChange == nil {
		u.Cue(cue, s)
		return
	}
	act0(u, s, cue, func(u *gunim.UI) gunim.Intent { return s.OnChange(on, u) })
}

// Access implements [gunim.Accessible]: a switch, named by its words, and busy while its spinner turns.
func (s *StatusSwitch) Access() access.Info {
	st := s.accessState() | access.StateCheckable
	if s.checked {
		st |= access.StateChecked
	}
	if s.busy {
		st |= access.StateBusy
	}
	return s.accessHeld(access.Info{Role: access.RoleSwitch, Name: s.accessName(s.Label), State: st,
		Actions: []string{access.ActionPress}})
}

// AccessAct implements [gunim.AccessActor]: a screen reader's press
// flips it.
func (s *StatusSwitch) AccessAct(r access.Request, u *gunim.UI) bool {
	if r.Action != access.ActionPress || s.Disabled {
		return false
	}
	s.keyPress(u, Bounce)
	s.flip(u)
	return true
}

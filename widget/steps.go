package widget

import (
	"fmt"
	"image/color"
	"slices"
	"strconv"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// Steps tokens.
var (
	// StepsHeight is the height of a [Steps].
	StepsHeight = theme.TextRow("steps.height", 24)
	// StepsDisc is the width of a step's round, which holds its number or its tick.
	StepsDisc = theme.Length("steps.disc", 22)
	// StepsGap is the room between a round and its label, and between a label and the line after it.
	StepsGap = theme.Length("steps.gap", 8)
	// StepsLine is the longest the line between two steps is, and StepsLineLeast the shortest.
	StepsLine      = theme.Length("steps.line", 40)
	StepsLineLeast = theme.Length("steps.line.least", 8)
	// StepsStroke is the width of the line, and of the ring round a step still to come.
	StepsStroke = theme.Length("steps.stroke", 2)
	// StepsSize is the size of the labels and the numbers.
	StepsSize = theme.FontSize("steps.size", 13)
	// StepsTick is the size of the tick on a step done, as a share of its round.
	StepsTick = theme.Number("steps.tick", 0.62)
	// StepsSaid is what a screen reader hears: the step's number, how many there are, and its label.
	StepsSaid = theme.Choice("steps.said", "Step %d of %d: %s")
	// StepsSaidDone follows that for a step that is done.
	StepsSaidDone = theme.Choice("steps.said.done", ", done")
)

// StepItem is one step of a [Steps].
type StepItem struct {
	// Label is what the step is called, in a word or two.
	Label string
	// Done puts a tick in the step's round in place of its number.
	Done bool
}

// Steps shows where a task of several pages is: a round for each step with its number and label, joined by lines, as
// over a wizard's [Pages]. It is there to look at: it takes no pointer and no keys, and the pages' own buttons move it.
//
// Once laid out, the fill glides from one step to the next: it shrinks away in the one, runs along the line between
// them and appears in the other, the labels' inks fading as it comes and goes. The tick of a step done springs in over
// its number. A step added at the end grows in and one taken off the end shrinks out, and a label that changes fades to
// its new words.
//
// Given less room, the lines shorten first and then the labels, each fading out where it is cut.
type Steps struct {
	anim.Group
	items   []StepItem
	current int
	// marks are the steps drawn: one for each item, and after them those still shrinking out.
	marks []*stepMark
	// at is where the task is, in steps from the first.
	at    *anim.Float
	moves anim.Moves
	// edits counts the changes of the items, for the steady key.
	edits uint64
	laid  bool
	// lead is the room a step takes beside its label, and link what one after the first takes more, from the last
	// layout; grew is how far the last step of the springs took the width.
	lead, link, grew float32
	// said and saidDone are the words for a screen reader, from the last layout's theme.
	said, saidDone string
}

// stepMark is one step drawn.
type stepMark struct {
	// shown is how far the step has grown in, and tick how far its tick has.
	shown, tick *anim.Float
	swap        *textSwap
	// label, was and number hold its words, those before them and its number, shaped.
	label, was, number shapedText
	// x is the left of its round and room the width its label has, from the last layout.
	x, room float32
}

// NewSteps returns steps called labels, at the first.
func NewSteps(labels ...string) *Steps {
	s := &Steps{at: anim.NewFloat(0), said: StepsSaid.Default(), saidDone: StepsSaidDone.Default()}
	s.Add(s.at)
	items := make([]StepItem, len(labels))
	for i, l := range labels {
		items[i].Label = l
	}
	s.SetItems(items, nil)
	return s
}

// Items returns the steps.
func (s *Steps) Items() []StepItem { return slices.Clone(s.items) }

// Current returns the step the task is at, from 0.
func (s *Steps) Current() int { return s.current }

// SetCurrent moves to step i, held to the steps there are. Once laid out the fill glides there; before that,
// or with a nil u, it jumps.
func (s *Steps) SetCurrent(i int, u *gunim.UI) {
	i = max(0, min(i, len(s.items)-1))
	if i == s.current {
		return
	}
	s.current = i
	if !s.laid || u == nil {
		s.at.Jump(float32(i))
	} else {
		s.at.Animate(float32(i), Settle.Get(u.Theme()))
	}
	s.edits++
	u.Invalidate()
}

// SetItems makes items the steps, each keeping its place. Once laid out a tick springs in or out, a step more grows in,
// one fewer shrinks out and a new label fades in; before that, or with a nil u, they are there at once.
func (s *Steps) SetItems(items []StepItem, u *gunim.UI) {
	if slices.Equal(items, s.items) {
		return
	}
	glide := s.laid && u != nil
	th := u.Theme()
	to := func(f *anim.Float, v float32, m theme.Token[anim.Spring]) {
		switch {
		case !glide:
			f.Jump(v)
		case f.Target() != v:
			f.Animate(v, m.Get(th))
		}
	}
	for len(s.marks) < len(items) {
		m := &stepMark{shown: anim.NewFloat(0), tick: anim.NewFloat(0), swap: newTextSwap()}
		s.Add(m.shown, m.tick, m.swap)
		s.marks = append(s.marks, m)
	}
	for i, m := range s.marks {
		if i >= len(items) {
			to(m.shown, 0, Settle)
			continue
		}
		to(m.shown, 1, Settle)
		if items[i].Done {
			to(m.tick, 1, Bounce)
		} else {
			to(m.tick, 0, Settle)
		}
	}
	s.items = slices.Clone(items)
	s.edits++
	s.SetCurrent(s.current, u)
	u.Invalidate()
}

// Step implements [gunim.Animator].
func (s *Steps) Step(dt time.Duration) bool {
	was := s.width()
	moving := s.moves.Note(s.Group.Step(dt))
	s.grew = s.width() - was
	return moving
}

// width is how wide the steps are, where nothing cuts them.
func (s *Steps) width() float32 {
	var w float32
	for i, m := range s.marks {
		step := s.lead + m.swap.size.Value().W
		if i > 0 {
			step += s.link
		}
		w += clamp01(m.shown.Value()) * step
	}
	return w
}

// SizeMoved implements [gunim.SizeMover]: what stands after the steps in a [Flex] moves with them as one grows in or
// shrinks out, or a label changes.
func (s *Steps) SizeMoved() geom.Size { return geom.Sz(s.grew, 0) }

// near is how far step i is filled, from 0 to 1. The fill has left one step by half way to the next, and grows in there
// over the other half, so it is never drawn over a label.
func (s *Steps) near(i int) float32 { return clamp01(1 - 2*abs32(s.at.Value()-float32(i))) }

// filled is how far the line before step i is filled, from 0 to 1: it runs while the one step's fill goes and the
// other's comes.
func (s *Steps) filled(i int) float32 { return clamp01((s.at.Value()-float32(i-1))*2 - 0.5) }

// prune lets go of the steps that have shrunk out.
func (s *Steps) prune() {
	for n := len(s.marks); n > len(s.items); n-- {
		m := s.marks[n-1]
		if m.shown.Active() || m.shown.Value() > 0.001 {
			return
		}
		s.Remove(m.shown, m.tick, m.swap)
		s.marks = s.marks[:n-1]
	}
}

// Layout implements [gunim.Node]: the steps in a row, the lines and then the labels cut to the room.
func (s *Steps) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	th := f.Theme
	s.prune()
	s.laid = true
	s.said, s.saidDone = StepsSaid.Get(th), StepsSaidDone.Get(th)
	disc, gap := StepsDisc.Get(th), StepsGap.Get(th)
	// fixed is the room the rounds and gaps take, words the labels', and links how many lines there are.
	var fixed, words, links float32
	for i, m := range s.marks {
		said := m.swap.now
		if i < len(s.items) {
			said = s.items[i].Label
		}
		run := m.label.shape(mediumIn(th), said, StepsSize.Get(th))
		m.room = m.swap.set(said, "", geom.Sz(run.Advance, 0), th, false).W
		t := clamp01(m.shown.Value())
		fixed += t * (disc + gap)
		words += t * m.room
		if i > 0 {
			fixed += t * 2 * gap
			links += t
		}
	}
	line, least := StepsLine.Get(th), StepsLineLeast.Get(th)
	// A most of 0 is no limit, as a Flex measures its children.
	most := c.Max.W
	if most <= 0 {
		most = fixed + words + links*line
	}
	if left := most - fixed - words; links > 0 && left < links*line {
		line = max(least, left/links)
	}
	if left := max(most-fixed-links*line, 0); words > left+0.01 && words > 0 {
		for _, m := range s.marks {
			m.room *= left / words
		}
	}
	s.lead, s.link = disc+gap, line+2*gap
	var x float32
	for i, m := range s.marks {
		t := clamp01(m.shown.Value())
		if i > 0 {
			x += t * (line + 2*gap)
		}
		m.x = x
		x += t * (disc + gap + m.room)
	}
	return c.Constrain(geom.Sz(x, max(StepsHeight.Get(th), disc)))
}

// MinWidth implements [Shrinker]: the rounds with no labels, joined by the shortest lines.
func (s *Steps) MinWidth(f gunim.Frame) float32 {
	th, n := f.Theme, float32(len(s.items))
	return n*(StepsDisc.Get(th)+StepsGap.Get(th)) + max(n-1, 0)*(StepsLineLeast.Get(th)+2*StepsGap.Get(th))
}

type stepsKey struct {
	edits, moves uint64
	theme        *theme.Live
}

// SteadyKey implements [gunim.Steady].
func (s *Steps) SteadyKey(f gunim.Frame) (any, bool) {
	return stepsKey{s.edits, s.moves.Count(), f.Theme}, true
}

// Paint implements [gunim.Node].
func (s *Steps) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	th := f.Theme
	accent, quiet, rest := Accent.Get(th), Placeholder.Get(th), DividerInk.Get(th)
	disc, gap, stroke := StepsDisc.Get(th), StepsGap.Get(th), StepsStroke.Get(th)
	size, face := StepsSize.Get(th), mediumIn(th)
	top, mid := (box.H-disc)/2, box.H/2
	at := s.at.Value()
	for i, m := range s.marks {
		t := clamp01(m.shown.Value())
		if t < 0.001 {
			continue
		}
		if i > 0 {
			from := s.marks[i-1]
			x0 := from.x + clamp01(from.shown.Value())*(disc+gap+from.room) + gap*t
			if w := m.x - gap*t - x0; w > 0 {
				y := mid - stroke/2
				p.RRect(geom.Rc(x0, y, w, stroke), stroke/2, paint.Solid(paint.Faded(rest, t)))
				if full := s.filled(i); full > 0 {
					p.RRect(geom.Rc(x0, y, w*full, stroke), stroke/2, paint.Solid(paint.Faded(accent, t)))
				}
			}
		}
		// The round waits as a ring, and is in the accent once the task has come to it.
		been := clamp01(at - float32(i) + 1)
		if s.tickOf(i) > 0 {
			been = max(been, s.tickOf(i))
		}
		still := p.Still()
		ring := mixColor(quiet, accent, been)
		p.DrawRRect(paint.RRectOp{Rect: geom.Rc(m.x, top, disc, disc), Radius: disc / 2, Fill: paint.Solid(color.NRGBA{}),
			Inset: [2]paint.Shadow{{Spread: stroke, Color: paint.Faded(ring, t)}}})
		still()
		// The fill of the step the task is at, shrinking away as the task leaves and growing in as it comes.
		if d := disc * s.near(i); d > 0.01 {
			p.RRect(geom.Rc(m.x+(disc-d)/2, mid-d/2, d, d), d/2, paint.Solid(paint.Faded(accent, t)))
		}
	}
	for i, m := range s.marks {
		t := clamp01(m.shown.Value())
		if t < 0.001 {
			continue
		}
		near, tick := s.near(i), m.tick.Value()
		on := ButtonStrongInk.Get(th)
		still := p.Still()
		if a := clamp01(1-tick) * t; a > 0.001 {
			run := m.number.shape(face, strconv.Itoa(i+1), size)
			run.Paint(p, geom.Pt(m.x+(disc-run.Advance)/2, mid-run.Height()/2), paint.Faded(mixColor(quiet, on, near), a))
		}
		ink := paint.Faded(mixColor(quiet, Ink.Get(th), near), t)
		x, fade := m.x+disc+gap, TextFade.Get(th)
		room := m.room * t
		if a := m.swap.wasShown(); a > 0 {
			was := m.was.shape(face, m.swap.was, size)
			was.PaintFaded(p, geom.Pt(x, mid-was.Height()/2), faded(ink, a), room, fade)
		}
		run := m.label.shape(face, m.swap.now, size)
		run.PaintFaded(p, geom.Pt(x, mid-run.Height()/2), faded(ink, m.swap.nowShown()), room, fade)
		still()
		if tick > 0.001 {
			d := disc * StepsTick.Get(th) * tick
			paintSmallIcon(p, th, icon.Check, geom.Rc(m.x+(disc-d)/2, mid-d/2, d, d),
				paint.Faded(mixColor(accent, on, near), clamp01(tick)*t))
		}
	}
}

// tickOf is how far the tick of step i has grown in, from 0 to 1.
func (s *Steps) tickOf(i int) float32 { return clamp01(s.marks[i].tick.Value()) }

// Access implements [gunim.Accessible]: it says the step the task is at, and reads the new one as it changes.
func (s *Steps) Access() access.Info {
	if s.current >= len(s.items) {
		return access.Info{Role: access.RoleNone}
	}
	it := s.items[s.current]
	said := fmt.Sprintf(s.said, s.current+1, len(s.items), it.Label)
	if it.Done {
		said += s.saidDone
	}
	return access.Info{Role: access.RoleStatus, Name: said}
}

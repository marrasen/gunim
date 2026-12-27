package widget

import (
	"fmt"
	"slices"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// StepBar tokens.
var (
	// StepBarHeight is how tall a [StepBar]'s bars are, and StepBarGap the room between two of them.
	StepBarHeight = theme.Length("stepbar.height", 4)
	StepBarGap    = theme.Length("stepbar.gap", 6)
	// StepBarWidth is how wide a StepBar is where its parent sets no width.
	StepBarWidth = theme.Length("stepbar.width", 160)
)

// StepBar shows where a task of several pages is as a row of short bars, one for each step, filled up to and with the
// step the task is at. It is a quieter [Steps], for the top of a narrow page, as on a phone, where rounds and labels
// don't fit. Like Steps it is there to look at: it takes no press and no keys, and a screen reader hears the step the
// task is at, as "Step 2 of 4: Code".
//
// Once laid out, the fill glides along the bars as the step changes.
type StepBar struct {
	anim.Group
	labels  []string
	current int
	// at is where the fill is, in steps from the first.
	at   *anim.Float
	laid bool
	// said is the words for a screen reader, from the last layout's theme.
	said string
}

// NewStepBar returns a bar with a step for each of labels, at the first.
func NewStepBar(labels ...string) *StepBar {
	b := &StepBar{labels: slices.Clone(labels), at: anim.NewFloat(0), said: StepsSaid.Default()}
	b.Add(b.at)
	return b
}

// Labels returns what the steps are called.
func (b *StepBar) Labels() []string { return slices.Clone(b.labels) }

// Current returns the step the task is at, from 0.
func (b *StepBar) Current() int { return b.current }

// SetCurrent moves to step i, held to the steps there are. Once laid out the fill glides there; before that, or with a
// nil u, it jumps.
func (b *StepBar) SetCurrent(i int, u *gunim.UI) {
	i = max(0, min(i, len(b.labels)-1))
	if i == b.current {
		return
	}
	b.current = i
	if !b.laid || u == nil {
		b.at.Jump(float32(i))
		return
	}
	b.at.Animate(float32(i), Settle.Get(u.Theme()))
	u.Invalidate()
}

// filled is how much of bar i the fill covers, from 0 to 1.
func (b *StepBar) filled(i int) float32 { return clamp01(b.at.Value() - float32(i) + 1) }

// Layout implements [gunim.Node]: as wide as it may be, and as tall as the theme says.
func (b *StepBar) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	b.laid = true
	b.said = StepsSaid.Get(f.Theme)
	w := c.Max.W
	if !bounded(w) {
		w = max(c.Min.W, StepBarWidth.Get(f.Theme))
	}
	return c.Constrain(geom.Sz(w, StepBarHeight.Get(f.Theme)))
}

// Paint implements [gunim.Node].
func (b *StepBar) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	n := len(b.labels)
	if n == 0 {
		return
	}
	th := f.Theme
	gap := StepBarGap.Get(th)
	w := (box.W - gap*float32(n-1)) / float32(n)
	if w <= 0 {
		return
	}
	accent, rest, r := Accent.Get(th), DividerInk.Get(th), box.H/2
	for i := range n {
		x := float32(i) * (w + gap)
		p.RRect(geom.Rc(x, 0, w, box.H), r, paint.Solid(rest))
		if full := b.filled(i); full > 0.001 {
			p.RRect(geom.Rc(x, 0, max(w*full, box.H), box.H), r, paint.Solid(accent))
		}
	}
}

// Access implements [gunim.Accessible]: it says the step the task is at, and reads the new one as it changes.
func (b *StepBar) Access() access.Info {
	if b.current >= len(b.labels) {
		return access.Info{Role: access.RoleNone}
	}
	return access.Info{Role: access.RoleStatus, Name: fmt.Sprintf(b.said, b.current+1, len(b.labels), b.labels[b.current])}
}

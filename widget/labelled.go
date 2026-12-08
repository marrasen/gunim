package widget

import (
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// Labelled tokens.
var (
	// LabelledRoom is the narrowest a [Labelled]'s lead may be beside its
	// control. With less room, the lead stands above the control.
	LabelledRoom = theme.Length("labelled.room", 160)
	// LabelledGap is the room between the lead and the control beside
	// it, and LabelledUnder the room between them when the lead stands
	// above.
	LabelledGap   = theme.Length("labelled.gap", 16)
	LabelledUnder = theme.Length("labelled.under", 6)
	// LabelledBody is the narrowest a [Labelled]'s control may be beside a
	// lead of a set width ([Labelled.LeadWidth]), unless BodyRoom says
	// otherwise. With less room, the lead stands above the control. It
	// grows with the text size, as the choices it holds do.
	LabelledBody = theme.TextRow("labelled.body", 320)
	// LabelledLead is the usual width for [Labelled.LeadWidth]: a settings
	// section's title and what it is for, beside its choices. It grows
	// with the text size, so a larger text wraps the lead no more.
	LabelledLead = theme.TextRow("labelled.lead", 220)
)

// Labelled is a lead, as a setting's name and what it does, with its
// control at the end of the row, as a field or a switch. Where the row
// would leave the lead narrower than Room, it stands above its control
// instead, the control at the start under it, so a name never breaks a
// letter to a line. With Whole, it stands above as soon as it would not
// fit beside on one line. With LeadWidth, it is a section of a settings page
// instead: the lead, as a title and what the part is for, is LeadWidth wide,
// and the control, as a column of choices, takes the rest of the row,
// both from its top. Once laid out, it moves from the one layout to the
// other on [Quick] as its width crosses that mark: the height glides, and
// what is under it in a [Flex] moves with it, while the control fades out
// where it stands and back in at its new place, so it never passes over
// the lead's words on the way. Laid out where it was not drawn the frame
// before, as a page arriving or a fold opening, it takes the layout its
// width gives at once, with no glide. It takes no keys of its own.
type Labelled struct {
	anim.Group
	// Room is the narrowest the lead may be beside the control; unset,
	// it is [LabelledRoom]. It has no say with LeadWidth, where the lead
	// is as wide as that. Gap is the room between them side by side,
	// and Under the room between them with the lead above; unset, they
	// are [LabelledGap] and [LabelledUnder].
	Room, Gap, Under theme.Token[float32]
	// Whole keeps the lead on one line: it stands above the control as
	// soon as its own width does not fit beside it, as a code or a word
	// that must not wrap, Room or not. It has no say with LeadWidth,
	// where the lead wraps in the width set.
	Whole bool
	// LeadWidth, where set, is how wide the lead stands beside the control.
	// The control then fills the rest of the row, and the whole width
	// with the lead above it, both standing from the row's top.
	LeadWidth theme.Token[float32]
	// BodyRoom is the narrowest the control may be beside a lead of
	// LeadWidth; unset, [LabelledBody]. It has no say without LeadWidth.
	BodyRoom theme.Token[float32]

	lead, control gunim.Node
	// stacked is how far the lead has gone to standing above the control,
	// from 0 to 1, and drawn the number of the frame it was last drawn
	// in, 0 for none yet. want is where the last layout has the lead
	// go, and quick the motion it glides there on, from the theme as it
	// was laid out.
	stacked *anim.Float
	drawn   uint64
	want    bool
	quick   anim.Motion
	// beside and above are the heights of the two layouts at the last
	// layout, and grew how far the last step took the height.
	beside, above, grew float32
	// fade is how much of the control shows this frame: it fades out
	// over the first half of a move and in over the second.
	fade float32
}

// NewLabelled returns lead with control at the end of its row.
func NewLabelled(lead, control gunim.Node) *Labelled {
	l := &Labelled{lead: lead, control: control, stacked: anim.NewFloat(0)}
	l.Add(l.stacked)
	return l
}

// Stacked reports whether the lead stands above the control, or is on its
// way there.
func (l *Labelled) Stacked() bool { return l.stacked.Target() > 0.5 }

// Children implements [gunim.Composite].
func (l *Labelled) Children() []gunim.Node { return []gunim.Node{l.lead, l.control} }

// Step implements [gunim.Animator]: it starts the glide the last layout
// asked for, and keeps how far the height moved.
func (l *Labelled) Step(dt time.Duration) bool {
	if l.quick != nil && l.Stacked() != l.want {
		l.stacked.Animate(anim.OnOff(l.want), l.quick)
	}
	was := l.stacked.Value()
	moving := l.Group.Step(dt)
	l.grew = (l.above - l.beside) * (l.stacked.Value() - was)
	return moving
}

// SizeMoved implements [gunim.SizeMover]: the height glides between the
// two layouts.
func (l *Labelled) SizeMoved() geom.Size { return geom.Sz(0, l.grew) }

// tok is t's value in th, or def's where t is unset.
func tok(t, def theme.Token[float32], th *theme.Live) float32 {
	if t.Key() != "" {
		return t.Get(th)
	}
	return def.Get(th)
}

// Layout implements [gunim.Node]: as wide as it is given, the control at
// its natural size. Side by side, the lead takes the rest and both are
// centred on the row; above, the lead takes the whole width and the
// control stands under it at the start. On the way, each part is where
// the glide has it.
func (l *Labelled) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	th := f.Theme
	gap, below := tok(l.Gap, LabelledGap, th), tok(l.Under, LabelledUnder, th)
	var lead, ctl gunim.Child
	for k := range kids.All {
		switch k.Node() {
		case l.lead:
			lead = k
		case l.control:
			ctl = k
		}
	}
	if l.LeadWidth.Key() != "" {
		return l.layoutLead(c, f, lead, ctl, gap, below)
	}
	cs := ctl.Layout(gunim.Constraints{Max: c.Max})
	w := c.Max.W
	if w <= 0 {
		// Unbounded: the lead as wide as it would be, beside.
		w = lead.Layout(gunim.Constraints{}).W + gap + cs.W
	}
	room := w - gap - cs.W
	need := tok(l.Room, LabelledRoom, th)
	if l.Whole {
		// The lead's own width, unbounded, is the least it takes.
		need = lead.Layout(gunim.Constraints{}).W
	}
	stack := room < need
	l.goTo(stack, f)
	t := clamp01(l.stacked.Value())
	// The lead is set as wide as the layout it goes to gives it, so it
	// never wraps narrower on the way; only the places glide.
	lw := max(room, 0)
	if stack {
		lw = w
	}
	end := w - cs.W
	if stack && t <= 0.5 {
		// On its way above, the lead is already the whole width, and
		// the control fades out past the lead's words, not over them.
		end = max(end, min(lead.Layout(gunim.Constraints{}).W, lw)+gap)
	}
	ls := lead.Layout(gunim.Constraints{Min: geom.Sz(lw, 0), Max: geom.Sz(lw, c.Max.H)})
	l.beside, l.above = max(ls.H, cs.H), ls.H+below+cs.H
	h := lerp(l.beside, l.above, t)
	lead.Place(geom.Pt(0, lerp((l.beside-ls.H)/2, 0, t)))
	if t > 0.5 {
		ctl.Place(geom.Pt(0, ls.H+below))
	} else {
		ctl.Place(geom.Pt(end, (l.beside-cs.H)/2))
	}
	l.fade = fadeAt(t)
	return c.Constrain(geom.Sz(w, h))
}

// layoutLead lays out a Labelled with LeadWidth set: the lead LeadWidth wide and
// the control taking the rest beside it, or both the whole width with
// the lead above, both from the top. On the way, the height glides from
// the one layout's to the other's, and the parts stand in the layout of
// the half of the way they are in, the control fading out and in so it
// is out of sight as they change over.
func (l *Labelled) layoutLead(c gunim.Constraints, f gunim.Frame, lead, ctl gunim.Child, gap, below float32) geom.Size {
	th := f.Theme
	w := c.Max.W
	lw := l.LeadWidth.Get(th)
	if w <= 0 {
		// Unbounded: the control as wide as it would be, beside. It is
		// laid out again below at the width it takes, so it is laid
		// out twice in this frame; a page gives a width, so this is
		// only for a Labelled measured on its own.
		w = lw + gap + ctl.Layout(gunim.Constraints{}).W
	}
	stack := w-lw-gap < tok(l.BodyRoom, LabelledBody, th)
	l.goTo(stack, f)
	t := clamp01(l.stacked.Value())
	at := func(n gunim.Child, width float32) geom.Size {
		width = max(width, 0)
		return n.Layout(gunim.Constraints{Min: geom.Sz(width, 0), Max: geom.Sz(width, c.Max.H)})
	}
	above := t > 0.5
	if (t > 0 && t < 1) || l.Stacked() != stack {
		// On the way, the other layout's height too, so the height
		// glides between the two. The half it is in is laid out last,
		// as the one drawn.
		if above {
			l.beside = max(at(lead, lw).H, at(ctl, w-lw-gap).H)
		} else {
			l.above = at(lead, w).H + below + at(ctl, w).H
		}
	}
	if above {
		ls, cs := at(lead, w), at(ctl, w)
		l.above = ls.H + below + cs.H
		lead.Place(geom.Pt(0, 0))
		ctl.Place(geom.Pt(0, ls.H+below))
	} else {
		ls, cs := at(lead, lw), at(ctl, w-lw-gap)
		l.beside = max(ls.H, cs.H)
		lead.Place(geom.Pt(0, 0))
		ctl.Place(geom.Pt(lw+gap, 0))
	}
	l.fade = fadeAt(t)
	return c.Constrain(geom.Sz(w, lerp(l.beside, l.above, t)))
}

// fadeAt is how much of the control shows at t on the way from beside
// (0) to above (1): all at either end, none half way.
func fadeAt(t float32) float32 {
	d := abs32(2*t - 1)
	return d * d
}

// goTo has the lead go to standing above the control, or beside it: a
// glide on [Quick] where it was drawn the frame before, at once where it
// was not, so it arrives in the layout its width gives. The glide starts
// in the next frame's Step, from where the frame's last layout has it go:
// a [Flex] lays a child out at its own width before it shrinks it to the
// room there is, and that first layout says nothing of where it goes.
// Measured, it leaves the glide be.
func (l *Labelled) goTo(stack bool, f gunim.Frame) {
	if f.Measuring() {
		return
	}
	l.want, l.quick = stack, Quick.Get(f.Theme)
	switch {
	case l.drawn == 0 || l.drawn+1 < f.Number():
		l.stacked.Jump(anim.OnOff(stack))
	case l.Stacked() != stack:
		// A frame to start the glide in.
		f.RedrawAt(f.Now)
	}
}

// Paint implements [gunim.Node], and keeps the frame it was drawn in.
func (l *Labelled) Paint(p *paint.Painter, f gunim.Frame, size geom.Size, kids gunim.Children) {
	l.drawn = max(f.Number(), 1)
	for k := range kids.All {
		if k.Node() == l.control && l.fade < 1 {
			// On the way, the control fades, kept to the box, as the
			// height it stands in is still growing to it.
			if l.fade > 0 {
				done := p.Layer(paint.LayerOpts{Bounds: geom.Rect{Max: size.Point()}, Opacity: l.fade, Clip: true})
				k.Paint(p)
				done()
			}
			continue
		}
		k.Paint(p)
	}
}

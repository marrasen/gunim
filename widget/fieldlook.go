package widget

import (
	"image/color"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// fieldLook is how far a text field's box is in each of its states, each from 0 to 1: the pointer over it, the
// keyboard on it, a problem shown, disabled, pressed to drag, and flashed.
type fieldLook struct {
	hover, focus, problem, dim, pressed, flash float32
}

// paintFieldBox draws a text field's box over r in one op: its fill, its edge inside it, and while it has the keyboard
// and no press holds it a halo outside it, as CSS's box-shadow: inset 0 0 0 1px, 0 0 0 3px. The states only fade the
// colours, so the box stays on whole pixels throughout.
func paintFieldBox(p *paint.Painter, th *theme.Live, r geom.Rect, l fieldLook) {
	unit := func(v float32) float32 { return min(max(v, 0), 1) }
	mix := func(a, b color.NRGBA, t float32) color.NRGBA { return anim.Mix(anim.ColorCodec, a, b, unit(t)) }
	accent := Accent.Get(th)
	fill := FieldFill.Get(th)
	edge := mix(FieldBorder.Get(th), fieldColor(FieldBorderHover, th, hoverEdge), l.hover)
	edge = mix(edge, accent, max(l.focus, l.pressed, l.flash))
	edge = mix(edge, FieldError.Get(th), l.problem)
	if lit := unit(l.pressed); lit > 0 {
		tint := FieldPressed.Get(th)
		a := float32(tint.A) / 0xff
		tint.A = 0xff
		fill = mix(fill, tint, a*lit)
	}
	if lit := unit(l.flash); lit > 0 {
		fill = mix(fill, accent, 0.35*lit)
	}
	fill = mix(fill, fieldColor(FieldDisabledFill, th, disabledFill), l.dim)
	edge = mix(edge, fieldColor(FieldDisabledEdge, th, quietEdge), l.dim)

	op := paint.RRectOp{Rect: r, Radius: FieldRadius.Get(th), Fill: paint.Solid(fill)}
	if w := FieldBorderWidth.Get(th); w > 0 && edge.A > 0 {
		op.Inset[0] = paint.Shadow{Spread: w, Color: edge}
	}
	halo := mix(fieldColor(FieldFocusHalo, th, focusHalo), fieldColor(FieldErrorHalo, th, errorHalo), l.problem)
	// A press to drag holds the halo back, so it reads apart from focus, and the halo comes in as the press ends.
	halo.A = uint8(float32(halo.A)*unit(l.focus)*(1-unit(l.pressed))*(1-unit(l.dim)) + 0.5)
	if w := FieldFocusWidth.Get(th); w > 0 && halo.A > 0 {
		op.Shadow = paint.Shadow{Spread: w, Color: halo, Outside: true}
	}
	defer p.Still()()
	p.DrawRRect(op)
}

// fieldColor is t where th sets it, and else what derive makes of the theme's own colours, so a field in an app's
// theme that sets only its fill, edge and accent still matches them.
func fieldColor(t theme.Token[color.NRGBA], th *theme.Live, derive func(*theme.Live) color.NRGBA) color.NRGBA {
	return t.GetOr(th, derive(th))
}

// alpha is c at alpha a, from 0 to 0xff.
func alpha(c color.NRGBA, a uint8) color.NRGBA {
	c.A = a
	return c
}

// The colours of a field's states, made from the theme's own where it leaves their tokens unset.
func hoverEdge(th *theme.Live) color.NRGBA {
	return anim.Mix(anim.ColorCodec, FieldBorder.Get(th), Ink.Get(th), 0.12)
}

func focusHalo(th *theme.Live) color.NRGBA { return alpha(Accent.Get(th), 0x47) }

func errorHalo(th *theme.Live) color.NRGBA { return alpha(FieldError.Get(th), 0x40) }

func disabledFill(th *theme.Live) color.NRGBA {
	return anim.Mix(anim.ColorCodec, FieldFill.Get(th), Ink.Get(th), 0.06)
}

func quietEdge(th *theme.Live) color.NRGBA {
	return anim.Mix(anim.ColorCodec, FieldBorder.Get(th), FieldFill.Get(th), 0.4)
}

// fieldProblem is the problem a text field shows: a red edge, and the words under the field, wrapped to its width on
// up to fieldProblemLines lines, and cut with "…" past them. It grows in as the problem is set and shrinks away as it
// is cleared, keeping the last words while they fade. Words of another height that come while it shows glide to it.
type fieldProblem struct {
	// on runs from 0 to 1 as the problem shows. words are the words shown, kept while they fade out.
	on    *anim.Float
	words string
	// tall is how tall the words' rows are, with the gap above them, gliding as the words change while they show.
	tall *anim.Float
	// room is tall's value, taken under the field as far as on shows, and grew how far the last step moved the field's
	// height on.
	room, grew float32
	para       laidText
}

// fieldProblemLines is the most lines a problem's words take under a field: enough for a sentence of help at twice
// the text size in a phone's narrow field.
const fieldProblemLines = 4

func newFieldProblem() fieldProblem {
	return fieldProblem{on: anim.NewFloat(0), tall: anim.NewFloat(0)}
}

// step moves the problem's springs and reports whether they moved.
func (f *fieldProblem) step(dt time.Duration) bool {
	was := f.below()
	moving := f.on.Step(dt)
	if f.tall.Step(dt) {
		moving = true
	}
	f.room = f.tall.Value()
	f.grew = f.below() - was
	return moving
}

// follow aims the problem at problem, from Layout, its words laid out w wide: at once on the first layout, and
// gliding after.
func (f *fieldProblem) follow(problem string, laid bool, fr gunim.Frame, w float32) {
	th := fr.Theme
	if problem != "" {
		f.words = problem
	}
	to := anim.OnOff(problem != "")
	switch {
	case !laid:
		f.on.Jump(to)
	case f.on.Target() != to:
		f.on.Animate(to, Quick.Get(th))
	}
	if f.on.Value() <= 0 && to == 0 {
		f.words = ""
	}
	if f.words == "" {
		f.tall.Jump(0)
		f.room = 0
		return
	}
	st := fr.TextStyle(FieldErrorSize.Get(th))
	st.MaxLines = fieldProblemLines
	tall := FieldErrorGap.Get(th) + f.para.layout(faceIn(Font, th), f.words, st, max(w, 1)).Size.H
	switch {
	case !laid || f.on.Value() <= 0:
		// The words come in with the height they have: on grows them in.
		f.tall.Jump(tall)
	case f.tall.Target() != tall:
		// Other words while they show: the field glides to their height, at once with less motion.
		f.tall.Animate(tall, Quick.Get(th))
	}
	f.room = f.tall.Value()
}

// below is how much room the words take under the field now.
func (f *fieldProblem) below() float32 { return f.room * min(max(f.on.Value(), 0), 1) }

// shown is how far the problem shows, from 0 to 1.
func (f *fieldProblem) shown() float32 { return min(max(f.on.Value(), 0), 1) }

// paint draws the words under a field top tall, in a node box tall, as far as it reaches.
func (f *fieldProblem) paint(p *paint.Painter, th *theme.Live, top float32, box geom.Size) {
	on := f.shown()
	if f.words == "" || on <= 0.01 || box.H-top < 1 {
		return
	}
	if !f.para.ok {
		return
	}
	para := f.para.p
	ink := FieldErrorInk.Get(th)
	ink.A = uint8(float32(ink.A)*on + 0.5)
	at := geom.Pt(0, top+FieldErrorGap.Get(th)*on)
	if at.Y+para.Size.H > box.H+0.5 {
		// Short of room, as while the row grows in: the words show as far as it reaches.
		defer p.Layer(paint.LayerOpts{Bounds: geom.Rect{Min: geom.Pt(0, top), Max: box.Point()}, Opacity: 1, Clip: true})()
	}
	para.Paint(p, at, ink)
}

// cut reports whether the words were cut with "…", past the lines they may take.
func (f *fieldProblem) cut() bool { return f.para.ok && f.para.p.Truncated }

// paintIcon draws the problem's icon in r, fading with it.
func (f *fieldProblem) paintIcon(p *paint.Painter, th *theme.Live, r geom.Rect) {
	on := f.shown()
	if on <= 0.01 {
		return
	}
	ink := FieldErrorInk.Get(th)
	ink.A = uint8(float32(ink.A)*on + 0.5)
	drawIcon(p, th, FieldErrorIcon.Get(th), r, ink, 1)
}

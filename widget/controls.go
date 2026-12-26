package widget

import (
	"cmp"
	"image/color"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// toggle is the behaviour a checkbox and a switch share: hover, press,
// focus, and flipping on a click or Space.
type toggle struct {
	Control
	Label string
	// OnChange runs on the UI goroutine when the user flips the control,
	// with the new state. It may act in the window through u, such as a
	// box that shows a password field's text; a non-nil result is sent
	// to the application as the control's intent.
	OnChange func(on bool, u *gunim.UI) gunim.Intent

	// lit runs from 0 to 1 as the control turns on.
	lit   *anim.Float
	click Clicker
	size  geom.Size
	// words and detail hold the label and the line under it, laid out.
	words, detail laidText
	// swap fades a new detail in as the one before, laid out in wasDetail, fades out, for a checkbox with DetailFades.
	// Its size takes in the gap above the detail. It is nil elsewhere. detailRoom is the width they are laid out in.
	swap       *textSwap
	wasDetail  laidText
	detailRoom float32
	// full is how wide the control is with its label whole.
	full float32
	// row is the height of the first row, the mark beside the label's first line, wordsH the height down to the
	// label's last line, and head the height of the rows a click flips the control in: the label and the detail.
	// bare says the control has neither detail nor anything under its label, so it centres in its box.
	row, wordsH, head float32
	bare              bool
	// end is the room what stands at the head's end takes, with its gap:
	// the label fades out and the detail wraps short of it.
	end float32
	// checked is the state: ticked, or on.
	checked bool
}

func newToggle(label string) toggle {
	t := toggle{
		Control: newControl(),
		Label:   label,
		lit:     anim.NewFloat(0),
		// Every click flips it, the fast second of a double click too.
		click: Clicker{Repeats: true},
	}
	t.Add(t.lit)
	return t
}

// Checked reports whether the control is ticked, or on.
func (t *toggle) Checked() bool { return t.checked }

// SetChecked sets the state and sends no intent. Once the control is laid out it animates there; before that, or
// with a nil u, it jumps.
func (t *toggle) SetChecked(on bool, u *gunim.UI) {
	if on == t.checked {
		return
	}
	t.checked = on
	if !t.laid || u == nil {
		t.lit.Jump(anim.OnOff(on))
		return
	}
	t.lit.Animate(anim.OnOff(on), Bounce.Get(u.Theme()))
}

func (t *toggle) flip(n gunim.Node, u *gunim.UI) {
	t.keys.Drop()
	t.checked = !t.checked
	if t.checked {
		u.Cue(gunim.CueToggleOn, n)
	} else {
		u.Cue(gunim.CueToggleOff, n)
	}
	t.lit.Animate(anim.OnOff(t.checked), Bounce.Get(u.Theme()))
	if t.OnChange != nil {
		send(u, n, t.OnChange(t.checked, u))
	}
}

// handle is the Handle both controls share; n is the control itself.
func (t *toggle) handle(n gunim.Node, e input.Event, u *gunim.UI) bool {
	// A label cut short where it is laid out shows whole in the tooltip.
	t.whole = ""
	if box, ok := u.Bounds(n); ok && box.Size().W < t.full-0.5 {
		t.whole = t.Label
	}
	t.showTip(e, u, n)
	th := u.Theme()
	if t.Disabled {
		return t.handleDisabled(e, u, nil)
	}
	switch e := e.(type) {
	case input.PointerEnter:
		t.lightAt(e.Pos, th)
	case input.PointerMove:
		t.lightAt(e.Pos, th)
		return false
	case input.PointerLeave:
		t.lightAt(geom.Pt(-1, -1), th)
	case input.PointerDown:
		// A press on what goes below the label is that content's, or nobody's.
		if e.Button != input.ButtonPrimary || !t.inHead(e.Pos) {
			return false
		}
		t.held = true
		t.click.Press(e, 0)
		t.squashIn(th)
	case input.PointerUp:
		if !t.held {
			return false
		}
		t.held = false
		t.squash.Animate(0, Bounce.Get(th))
		if t.click.Release(e, over(e.Pos, geom.Sz(t.size.W-t.end, t.head))) {
			t.flip(n, u)
		}
	case input.KeyPress, input.KeyRelease:
		// Space flips the control only while it holds the keyboard itself, so a Space that what goes below lets
		// pass on flips nothing.
		if u.Focused() != n {
			return false
		}
		act, took := t.keyAct(e, u, false, Bounce)
		if act {
			t.flip(n, u)
		}
		return took
	default:
		t.keyAct(e, u, false, Bounce)
		return t.ringFollows(e, th)
	}
	return true
}

// inHead reports whether pos is on the rows a click flips the control in: the mark, the label and the detail, and
// not what stands at their end.
func (t *toggle) inHead(pos geom.Point) bool { return over(pos, geom.Sz(t.size.W-t.end, t.head)) == 0 }

// lightAt lights the control while the pointer, at pos, is on its head, and lets it go out elsewhere, as over
// what goes below the label. A held control squashes again as the pointer comes back.
func (t *toggle) lightAt(pos geom.Point, th *theme.Live) {
	on := t.inHead(pos)
	if on == (t.hover.Target() == 1) {
		return
	}
	if on {
		t.hover.Animate(1, Quick.Get(th))
		if t.held {
			t.squash.Animate(1, Quick.Get(th))
		}
		return
	}
	t.hover.Animate(0, Settle.Get(th))
	t.squash.Animate(0, Bounce.Get(th))
}

// layout sizes the control: its mark, a gap, and its label in face, lines lh high, or at the font's own spacing
// for zero. A detail goes under the label in smaller text, wrapped to the room, and below under both. The mark
// stands beside the label's first line. A bare control, with neither, is at least [ControlHeight] high and centres
// in it, so a row of them lines up with buttons and fields.
//
// end, where there is one, stands at the end of the label and the detail, at its own size, from the top: they wrap
// and fade short of it, and what goes below has the whole width under them.
func (t *toggle) layout(c gunim.Constraints, f gunim.Frame, mark geom.Size, face *text.Face, lh float32, detail string,
	below, end *gunim.Child) geom.Size {
	if !t.laid {
		t.lit.Jump(anim.OnOff(t.checked))
	}
	th := f.Theme
	t.follow(th)
	size := TextSize.Get(th)
	x := mark.W + ControlGap.Get(th)
	w, row, wordsH := mark.W, mark.H, mark.H
	if t.Label != "" {
		// Each line of the label stays whole; a line break starts a line of its own.
		st := f.TextStyle(size)
		st.LineHeight = lh
		p := t.words.layout(face, t.Label, st, 0)
		w = x + p.Size.W
		row = max(row, p.LineHeight)
		wordsH = max(row, (row-p.LineHeight)/2+p.Size.H)
	}
	// The room the detail and what goes below have, or none for unbounded.
	room := float32(0)
	if c.Max.W > 0 {
		room = max(1, c.Max.W-x)
	}
	t.end = 0
	var es geom.Size
	if end != nil {
		es = end.Layout(gunim.Constraints{Max: geom.Sz(c.Max.W, 0)})
		t.end = es.W + CheckEndGap.Get(th)
		w += t.end
	}
	t.full, t.row, t.wordsH = w, row, wordsH
	h := wordsH
	t.detailRoom = room
	if room > 0 {
		t.detailRoom = max(1, room-t.end)
	}
	var ds geom.Size
	if detail != "" {
		ds = t.layDetail(&t.detail, f, detail, lh).Size
		ds.H += CheckDetailGap.Get(th)
	}
	if t.swap != nil {
		ds = t.swap.set(detail, Placeholder.Key(), ds, th, false)
	}
	if ds.W > 0 {
		h += ds.H
		w = max(w, x+ds.W+t.end)
	}
	h = max(h, es.H)
	t.head = h
	if below != nil {
		h += CheckBelowGap.Get(th)
		s := below.Layout(gunim.Constraints{Max: geom.Sz(room, 0)})
		below.Place(geom.Pt(x, h))
		h += s.H
		w = max(w, x+s.W)
	}
	t.bare = ds.H <= 0 && below == nil && end == nil
	if t.bare {
		h = max(h, ControlHeight.Get(th))
	}
	t.size = c.Constrain(geom.Sz(w, h))
	if t.bare {
		t.head = t.size.H
	}
	t.head = min(t.head, t.size.H)
	if end != nil {
		end.Place(geom.Pt(t.size.W-es.W, 0))
	}
	return t.size
}

// layDetail lays the detail s out in l, in smaller text than the label, lines lh high, wrapped to its room.
func (t *toggle) layDetail(l *laidText, f gunim.Frame, s string, lh float32) text.Paragraph {
	st := f.TextStyle(TextSize.Get(f.Theme) * CheckDetailScale.Get(f.Theme))
	st.LineHeight = lh
	return l.layout(faceIn(Font, f.Theme), s, st, t.detailRoom)
}

// top returns where the first row starts in box: at the top, or in the middle of a bare control.
func (t *toggle) top(box geom.Size) float32 {
	if t.bare {
		return (box.H - t.wordsH) / 2
	}
	return 0
}

// lead implements [leader]: a control with a detail, or content under its label or at its end, leads with its first
// row, the mark beside the label's first line, so a [Form] sets its label level with the control's own. A bare
// control centres in its box and has no lead.
func (t *toggle) lead() (geom.Rect, bool) {
	return geom.Rc(0, 0, t.size.W, t.row), !t.bare && t.row > 0
}

// markAt returns the top of a mark h high, in the middle of the first row.
func (t *toggle) markAt(box geom.Size, h float32) float32 { return t.top(box) + (t.row-h)/2 }

// paintLabel draws the label after the control's mark, which is mark wide, fading out over [TextFade] where the box
// is too narrow for it, and the detail under it.
func (t *toggle) paintLabel(p *paint.Painter, f gunim.Frame, box geom.Size, mark float32, detail string, lh float32) {
	th := f.Theme
	x := mark + ControlGap.Get(th)
	if x >= box.W-t.end {
		return
	}
	top := t.top(box)
	if lp := t.words.p; t.Label != "" {
		y := top + (t.row-lp.LineHeight)/2
		for _, l := range lp.Lines {
			l.Run.PaintFaded(p, geom.Pt(x, y+l.At.Y), Ink.Get(th), box.W-t.end-x, TextFade.Get(th))
		}
	}
	at := geom.Pt(x, top+t.wordsH+CheckDetailGap.Get(th))
	if t.swap != nil && t.swap.fading() {
		// The two are cut at the detail's box as it glides from the one's height to the other's.
		defer p.Layer(paint.LayerOpts{Bounds: geom.Rect{Min: geom.Pt(x, at.Y), Max: geom.Pt(box.W-t.end, t.head)}, Opacity: 1, Clip: true})()
		if a := t.swap.wasShown(); a > 0 {
			t.layDetail(&t.wasDetail, f, t.swap.was, lh).Paint(p, at, faded(Placeholder.Get(th), a))
		}
		if detail != "" {
			t.detail.p.Paint(p, at, faded(Placeholder.Get(th), t.swap.nowShown()))
		}
		return
	}
	if detail != "" {
		t.detail.p.Paint(p, at, Placeholder.Get(th))
	}
}

// Checkbox is a box that is ticked or not, with a label, and under it a line or two of detail and any content that
// goes with the choice, such as chips or buttons.
//
// The tick draws itself in, short stroke then long, as the box fills with the accent colour; hover warms the border,
// a press squashes the box, and focus fades a ring in around it. A click on the box, its label or its detail flips
// it, and so does Space while the checkbox has the keyboard. A press, a click or a key on the content below is that
// content's. The box stands beside the label's first line. A label cut short fades out where it is cut, and shows
// whole in a tooltip; the detail wraps.
type Checkbox struct {
	toggle
	// Detail explains the choice under the label, wrapped to the room, in [Placeholder]'s ink, as [RadioItem]'s
	// does. A screen reader reads it as the description.
	Detail string
	// DetailFades, once laid out, fades a new Detail in as the one before fades out, and glides what lies below to its
	// new height, as [Label]'s Fades does. It is for a detail that changes now and then while it shows.
	DetailFades bool
	// Below is content under the label and its detail, lined up with the label, such as chips or buttons that go
	// with the choice. It may be set or changed at any time; the checkbox puts it in the tree as it lays out. It
	// keeps its own look and input while the checkbox is disabled: disable its controls too where they go with it.
	Below gunim.Node
	// End stands at the end of the label and its detail, from the top, as a button that goes with the choice: the
	// label fades out and the detail wraps short of it, and Below has the whole width under them. A press on it is
	// its own. It may be set or changed at any time, and keeps its own look and input while the checkbox is disabled,
	// as Below does.
	End gunim.Node

	// built and builtEnd are the nodes of Below's and End's in the tree.
	built, builtEnd gunim.Node
}

// NewCheckbox returns an unticked checkbox.
func NewCheckbox(label string) *Checkbox { return &Checkbox{toggle: newToggle(label)} }

// Children implements [gunim.Composite]: what goes below the label, and what stands at its end.
func (c *Checkbox) Children() []gunim.Node {
	c.built, c.builtEnd = c.Below, c.End
	var kids []gunim.Node
	for _, n := range []gunim.Node{c.Below, c.End} {
		if n != nil {
			kids = append(kids, n)
		}
	}
	return kids
}

// slot returns the child of want, Below or End, and the node now in the tree for it: where want is not built, the
// one it replaces, put there before, goes, and want is put in its place.
func slot(kids gunim.Children, f gunim.Frame, built, want gunim.Node) (gunim.Child, bool, gunim.Node) {
	if built != want && f.UI() != nil {
		if built != nil {
			kids.Drop(built)
		}
		if want != nil {
			return kids.Build(want), true, want
		}
		return gunim.Child{}, false, nil
	}
	if want == nil {
		return gunim.Child{}, false, built
	}
	for k := range kids.All {
		if k.Node() == want {
			return k, true, built
		}
	}
	return gunim.Child{}, false, built
}

// Handle implements [gunim.Handler].
func (c *Checkbox) Handle(e input.Event, u *gunim.UI) bool { return c.handle(c, e, u) }

// Step implements [gunim.Animator].
func (c *Checkbox) Step(dt time.Duration) bool {
	moving := c.Control.Step(dt)
	if c.swap == nil {
		return moving
	}
	return c.swap.Step(dt) || moving
}

// SizeMoved implements [gunim.SizeMover]: with DetailFades the checkbox glides to the height of its new detail.
func (c *Checkbox) SizeMoved() geom.Size {
	if c.swap == nil {
		return geom.Size{}
	}
	return c.swap.grew
}

// Layout implements [gunim.Node].
func (c *Checkbox) Layout(cs gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	switch {
	case !c.DetailFades:
		c.swap = nil
	case c.swap == nil:
		c.swap = newTextSwap()
	}
	s := CheckSize.Get(f.Theme)
	var below, end *gunim.Child
	bk, ok, built := slot(kids, f, c.built, c.Below)
	c.built = built
	if ok {
		below = &bk
	}
	ek, ok, built := slot(kids, f, c.builtEnd, c.End)
	c.builtEnd = built
	if ok {
		end = &ek
	}
	return c.layout(cs, f, geom.Sz(s, s), widgetFace(noFace, CheckFont, f.Theme), CheckLineHeight.Get(f.Theme), c.Detail, below, end)
}

// Paint implements [gunim.Node]: the box, the label and the detail, faint while disabled, and what goes below and
// at the end as they draw themselves.
func (c *Checkbox) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	c.paintOwn(p, f, box)
	for k := range kids.All {
		if n := k.Node(); n != nil && (n == c.Below || n == c.End) {
			k.Paint(p)
		}
	}
}

// paintOwn paints the checkbox's own parts: the box, the label and the detail.
func (c *Checkbox) paintOwn(p *paint.Painter, f gunim.Frame, box geom.Size) {
	defer c.faint(p, box)()
	th := f.Theme
	c.paintGlow(p, geom.Rc(0, 0, box.W, c.head), ButtonRadius.Get(th), th)
	s := CheckSize.Get(th)
	r := geom.Rc(0, c.markAt(box, s), s, s)
	radius := CheckRadius.Get(th)
	on := c.lit.Value()

	func() {
		defer p.Push(paint.Scale(1-0.1*c.squash.Value(), r.Center()))()
		unstill := func() {}
		if !c.squash.Active() {
			// The ring and the border only fade, so they stay on whole pixels.
			unstill = p.Still()
		}
		c.paintRing(p, r, radius, th)
		border := anim.Mix(anim.ColorCodec, FieldBorder.Get(th), Ink.Get(th), 0.35*c.hover.Value())
		p.RRectStroke(r, radius, paint.Solid(FieldFill.Get(th)), paint.Stroke{Width: 1.5, Color: border})
		unstill()
		// The fill grows from the middle as the box turns on.
		if on > 0.01 {
			grow := min(on, 1)
			fill := Accent.Get(th)
			inner := geom.Rect{
				Min: r.Center().Sub(geom.Pt(s/2*grow, s/2*grow)),
				Max: r.Center().Add(geom.Pt(s/2*grow, s/2*grow)),
			}
			p.RRect(inner, radius*grow, paint.Solid(fill))
		}
		// The tick: a short stroke down, then a long one up.
		k := s / 18
		a := r.Min.Add(geom.Pt(4.5*k, 9.5*k))
		b := r.Min.Add(geom.Pt(7.5*k, 12.5*k))
		d := r.Min.Add(geom.Pt(13.5*k, 5.5*k))
		mark := CheckMark.Get(th)
		t := min(max(on, 0), 1)
		if short := min(t/0.35, 1); short > 0 {
			bar(p, a, lerpPt(a, b, short), 2*k, mark)
		}
		if long := (t - 0.35) / 0.65; long > 0 {
			bar(p, b, lerpPt(b, d, long), 2*k, mark)
		}
	}()
	c.paintLabel(p, f, box, s, c.Detail, CheckLineHeight.Get(th))
}

// Switch is a knob in a track that slides between off and on, with a
// label.
//
// The knob springs across and the track fills with the accent colour;
// pressing stretches the knob, the way a finger flattens it. A click or
// Space flips it. A label cut short fades out where it is cut, and
// shows whole in a tooltip.
type Switch struct{ toggle }

// NewSwitch returns a switch that is off.
func NewSwitch(label string) *Switch { return &Switch{newToggle(label)} }

// Handle implements [gunim.Handler].
func (s *Switch) Handle(e input.Event, u *gunim.UI) bool { return s.handle(s, e, u) }

// Layout implements [gunim.Node].
func (s *Switch) Layout(cs gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	return s.layout(cs, f, geom.Sz(SwitchWidth.Get(f.Theme), SwitchHeight.Get(f.Theme)), widgetFace(noFace, SwitchFont, f.Theme), 0,
		"", nil, nil)
}

// Paint implements [gunim.Node].
func (s *Switch) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	defer s.faint(p, box)()
	th := f.Theme
	s.paintGlow(p, geom.Rect{Max: box.Point()}, ButtonRadius.Get(th), th)
	w, h := SwitchWidth.Get(th), SwitchHeight.Get(th)
	track := geom.Rc(0, s.markAt(box, h), w, h)
	on := s.lit.Value()
	// The ring and the track only fade, so they stay on whole pixels.
	unstill := p.Still()
	s.paintRing(p, track, h/2, th)
	off := anim.Mix(anim.ColorCodec, SwitchOff.Get(th), Ink.Get(th), 0.15*s.hover.Value())
	p.RRect(track, h/2, paint.Solid(anim.Mix(anim.ColorCodec, off, Accent.Get(th), min(max(on, 0), 1))))
	unstill()

	// The knob, inset from the track, widens under a press toward the
	// side it is heading for.
	inset := SwitchInset.Get(th)
	d := max(0, h-2*inset)
	stretch := d * 0.3 * s.squash.Value()
	x := track.Min.X + inset + (w-2*inset-d-stretch)*on
	knob := geom.Rc(x, track.Min.Y+inset, d+stretch, d)
	p.ShadowRRect(knob, d/2, paint.Solid(Knob.Get(th)), paint.Shadow{Offset: geom.Pt(0, 1), Blur: 2, Color: KnobShadow.Get(th)})
	s.paintLabel(p, f, box, w, "", 0)
}

// Slider picks a number between Min and Max by dragging a knob along a
// track, or with the arrow keys, Page Up and Page Down, Home and End.
//
// A click on the track sends the knob gliding there; a drag carries it
// along with the pointer. The knob grows while the pointer is over it
// or it is held.
//
// A [Vertical] slider is a fader: Max is at the top, and it fills the
// height it is given rather than the width.
type Slider struct {
	Control
	// Axis lays the track along the width, which is the zero value, or
	// up the height as a fader.
	Axis     Axis
	Min, Max float32
	// Label names the slider for a screen reader, as the label beside it
	// does on screen. A [SliderRow] names its slider by its own label.
	Label string
	// Format writes the value as a screen reader reads it and a [SliderRow] shows it, as "72%" or "-3.0 dB". Nil
	// writes the number with the decimals that show a step of Snap exactly, or, with no Snap, a hundredth of the
	// range. A SliderRow's own Format comes first.
	Format func(v float32) string
	// Snap rounds the value to multiples of itself, counted from Min;
	// zero leaves it free.
	Snap float32
	// OnChange runs on the UI goroutine as the user moves the value, on
	// every step of a drag. It may act in the window through u, such as a
	// number beside the slider that follows it; a non-nil result is sent
	// to the application as the slider's intent.
	OnChange func(v float32, u *gunim.UI) gunim.Intent
	// OnCommit runs, in the same way, with the value a gesture ends on: as
	// a drag is let go, a double click returns to Rest, or a key steps. It
	// runs once per change made, for an application that saves, or keeps
	// undo history.
	OnCommit func(v float32, u *gunim.UI) gunim.Intent
	// Rest, with HasRest set, is the value the slider rests at, such as
	// nought on a scale from -100 to 100: the fill runs from it to the
	// knob, as FillFrom says, a small mark shows it on the track, and a
	// double click glides back to it.
	Rest    float32
	HasRest bool
	// FillFrom says where the fill starts on a slider with HasRest: at Rest,
	// the zero value, for a value either side of it such as a pan or a gain,
	// or at Min, for a level such as a volume, which reads empty at its rest
	// with no fill. A slider without HasRest fills from Min.
	FillFrom SliderFill
	// Gradient colours the track along its length, from Min to Max, as a
	// colour temperature runs from blue to amber; it takes the fill's
	// place. Two colours or more.
	Gradient []color.NRGBA
	// Fill, where set, colours the fill in place of [Accent].
	Fill color.NRGBA
	// Ticks marks values along the track: a short mark under the track at each tick between its ends, and the
	// tick's label, where it has one, under the slider's row, centred on the tick and kept inside the slider. A
	// fader shows them to the right of its track. A tick outside the range is left out.
	//
	// Labels keep [SliderTickGap] apart. Where the slider is too short for them all, every second label shows,
	// counted from Min, or every fourth, eighth and so on: the fewest skipped that keep the labels shown apart. The
	// label at Max shows too, and the one before it gives way where they would touch. Where even the labels at the
	// two ends would touch, the one at Min shows alone. A label that loses its room hides at once, and one that
	// gains it fades in, so a slider that widens only adds labels.
	Ticks []SliderTick

	value float32
	// drag is the value a drag has carried the knob to, unclamped, and
	// last where the pointer was, so a drag moves the knob by as much as
	// the pointer moves, a tenth as much with Shift. pressed is the value
	// as the drag began.
	drag, pressed float32
	last          geom.Point
	// at is the knob's place, 0 to 1 along the track.
	at   *anim.Float
	size geom.Size
	// row is the row the slider is in, whose label names it where Label is empty, and whose readout is its value
	// for a screen reader.
	row *SliderRow
	// tickRuns holds each tick's label, shaped, and tickShown how far each shows: 1 where it has room, and 0
	// where it would touch a label kept before it. tickKeep and tickOrder are scratch room for choosing them.
	tickRuns  []shapedText
	tickShown []*anim.Float
	tickKeep  []bool
	tickOrder []int
	// overhang is how far the knob, as last painted, reaches past each side of the slider's box.
	overhang geom.Insets
}

// SliderTick is a value marked on a [Slider]'s track: At, in the slider's units, and the Label shown at it, which may
// be empty.
type SliderTick struct {
	At    float32
	Label string
}

// NewSlider returns a slider from lo to hi, at lo.
func NewSlider(lo, hi float32) *Slider {
	s := &Slider{Control: newControl(), Min: lo, Max: hi, value: lo, at: anim.NewFloat(0)}
	s.Add(s.at)
	return s
}

// NewVerticalSlider returns a vertical slider from lo to hi, at lo, with hi at
// the top.
func NewVerticalSlider(lo, hi float32) *Slider {
	s := NewSlider(lo, hi)
	s.Axis = Vertical
	return s
}

// Value returns the slider's value.
func (s *Slider) Value() float32 { return s.value }

// Held reports whether the pointer holds the knob, for a view that leaves
// a slider being dragged alone as its state comes in.
func (s *Slider) Held() bool { return s.held }

// Shown returns the value where the knob shows now, on its way to Value,
// for a readout that counts along with it.
func (s *Slider) Shown() float32 { return s.Min + s.at.Value()*(s.Max-s.Min) }

// fracOf returns v as a fraction of the range.
func (s *Slider) fracOf(v float32) float32 {
	if s.Max <= s.Min {
		return 0
	}
	return max(0, min((v-s.Min)/(s.Max-s.Min), 1))
}

// commit tells the application the value a gesture ended on.
func (s *Slider) commit(u *gunim.UI) {
	if s.OnCommit != nil {
		send(u, s, s.OnCommit(s.value, u))
	}
}

// SetValue sets the value and sends no intent. Once the slider is laid
// out the knob glides to it; before that, or with a nil u, it jumps. It
// keeps the value as it is, within the range, off Snap's steps too: only
// the slider's own moves round to them, so a value stored with more
// precision shows as it is.
func (s *Slider) SetValue(v float32, u *gunim.UI) {
	s.value = max(s.Min, min(v, s.Max))
	if !s.laid || u == nil {
		s.at.Jump(s.frac())
		return
	}
	s.at.Animate(s.frac(), Quick.Get(u.Theme()))
}

func (s *Slider) clamp(v float32) float32 {
	if s.Snap > 0 {
		v = s.Min + float32(math.Round(float64((v-s.Min)/s.Snap)))*s.Snap
	}
	return max(s.Min, min(v, s.Max))
}

// frac returns the value as a fraction of the range.
func (s *Slider) frac() float32 {
	if s.Max <= s.Min {
		return 0
	}
	return (s.value - s.Min) / (s.Max - s.Min)
}

// format writes v as Format does, or with the decimals that show a step of Snap exactly, as 0.25 needs two. With no
// Snap, it shows a hundredth of the range: two decimals for a range of 1, none for 100, four for 0.01.
func (s *Slider) format(v float32) string {
	if s.Format != nil {
		return s.Format(v)
	}
	return strconv.FormatFloat(float64(v), 'f', s.decimals(), 32)
}

// decimals is how many decimals format writes: those Snap has, or those a hundredth of the range takes.
func (s *Slider) decimals() int {
	if s.Snap > 0 {
		step := float64(s.Snap)
		for d := range 7 {
			scaled := step * math.Pow10(d)
			if math.Abs(scaled-math.Round(scaled)) < 1e-4*scaled {
				return d
			}
		}
		return 6
	}
	span := math.Abs(float64(s.Max - s.Min))
	if span == 0 || math.IsInf(span, 0) || math.IsNaN(span) {
		return 2
	}
	return min(max(2-int(math.Floor(math.Log10(span)+1e-6)), 0), 6)
}

// valueText is the value as a screen reader reads it: as the readout of the row the slider is in shows it, or as
// format writes it.
func (s *Slider) valueText() string {
	if s.row != nil && s.row.Slider == s {
		return s.row.format(s.value)
	}
	return s.format(s.value)
}

// set moves to v, the knob following with m, and tells the
// application when the value changed.
func (s *Slider) set(v float32, m anim.Motion, u *gunim.UI) {
	v = s.clamp(v)
	if v == s.value {
		return
	}
	if s.passesStep(s.value, v) {
		u.Cue(gunim.CueTick, s)
	}
	s.value = v
	s.at.Animate(s.frac(), m)
	if s.OnChange != nil {
		send(u, s, s.OnChange(v, u))
	}
}

// passesStep reports whether a move from a to b passes a step: a snap,
// on a slider that snaps, or a tenth of the track on one that does not.
func (s *Slider) passesStep(a, b float32) bool {
	step := s.Snap
	if step <= 0 {
		step = (s.Max - s.Min) / 10
	}
	if step <= 0 {
		return false
	}
	at := func(v float32) float64 { return math.Floor(float64((v - s.Min) / step)) }
	return at(a) != at(b) || s.Snap > 0
}

// inset returns how far in from each end the track starts: [SliderInset] where the theme sets it, and else half the
// knob.
func (s *Slider) inset(th *theme.Live) float32 {
	return setOr(SliderInset, th, KnobSize.Get(th)/2)
}

// trackLength returns how far the knob travels from Min to Max.
func (s *Slider) trackLength(th *theme.Live) float32 {
	if s.Axis == Vertical {
		return max(s.size.H-2*s.inset(th), 1)
	}
	return max(s.size.W-2*s.inset(th), 1)
}

// Overhang implements [gunim.Overhanger]: the knob reaches past the slider's ends where its track spans the
// slider, as with [SliderInset] 0, and takes the pointer there.
func (s *Slider) Overhang() geom.Insets { return s.overhang }

// onKnob reports whether pos is on the knob, with a little room round it.
func (s *Slider) onKnob(pos geom.Point, th *theme.Live) bool {
	k := KnobSize.Get(th) / 2
	at := s.inset(th) + s.at.Value()*s.trackLength(th)
	d := pos.X - at
	if s.Axis == Vertical {
		d = pos.Y - (s.size.H - at)
	}
	return d >= -k-3 && d <= k+3
}

// valueAt returns the value at a point in the slider's space.
func (s *Slider) valueAt(pos geom.Point, th *theme.Live) float32 {
	e, length := s.inset(th), s.trackLength(th)
	if s.Axis == Vertical {
		// The track runs up the slider, so the top of it is Max.
		return s.Min + (1-max(0, min((pos.Y-e)/length, 1)))*(s.Max-s.Min)
	}
	return s.Min + max(0, min((pos.X-e)/length, 1))*(s.Max-s.Min)
}

// tickRoom returns the room the ticks' labels take beside the slider's row: under it, with the gap, or, on a
// fader, to its right. It is 0 where no tick has a label.
func (s *Slider) tickRoom(f gunim.Frame) float32 {
	th := f.Theme
	if len(s.tickRuns) != len(s.Ticks) {
		s.tickRuns = make([]shapedText, len(s.Ticks))
	}
	room := float32(0)
	st := f.TextStyle(SliderTickSize.Get(th))
	for i, tk := range s.Ticks {
		if tk.Label == "" {
			continue
		}
		run := s.tickRuns[i].shapeStyle(faceIn(Font, th), tk.Label, st)
		if s.Axis == Vertical {
			room = max(room, run.Advance)
		} else {
			room = max(room, run.Height())
		}
	}
	if room == 0 {
		return 0
	}
	return SliderTickGap.Get(th) + room
}

// tickSpan returns where tick i's label lies along the slider, in a box the slider's size: from its left to its
// right, or on a fader from its top to its bottom. It is centred on the tick, and moved inside the slider where it
// would pass an end.
func (s *Slider) tickSpan(i int, th *theme.Live) (lo, hi float32) {
	run := s.tickRuns[i].run
	e, at := s.inset(th), s.fracOf(s.Ticks[i].At)
	if s.Axis == Vertical {
		y := s.size.H - e - (s.size.H-2*e)*at
		lo = max(0, min(y-run.Height()/2, s.size.H-run.Height()))
		return lo, lo + run.Height()
	}
	x := e + (s.size.W-2*e)*at
	lo = max(0, min(x-run.Advance/2, s.size.W-run.Advance))
	return lo, lo + run.Advance
}

// thinTicks chooses the labels that show, from Layout, once tickRoom has shaped them. In order along the track, it
// shows every stride-th label from Min, and the last, for the least stride of 1, 2, 4 and on that keeps each label
// shown [SliderTickGap] clear of the next; the label before the last gives way where those two would touch, and the
// one at Min shows alone where it would touch the last. Each stride's labels hold the next stride's, so a wider
// slider only adds labels. One that loses its room hides at once, so no two touch on any frame, and one that gains
// it fades in. The first layout, and a new set of ticks, shows its labels at once.
func (s *Slider) thinTicks(th *theme.Live, first bool) {
	if len(s.tickShown) != len(s.Ticks) {
		for _, sp := range s.tickShown {
			s.Remove(sp)
		}
		s.tickShown = make([]*anim.Float, len(s.Ticks))
		for i := range s.tickShown {
			s.tickShown[i] = anim.NewFloat(0)
			s.Add(s.tickShown[i])
		}
		s.tickKeep = make([]bool, len(s.Ticks))
		first = true
	}
	order := s.tickOrder[:0]
	for i, tk := range s.Ticks {
		s.tickKeep[i] = false
		if tk.Label != "" && s.Max > s.Min && tk.At >= s.Min && tk.At <= s.Max {
			order = append(order, i)
		}
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(s.Ticks[a].At, s.Ticks[b].At) })
	s.tickOrder = order
	gap := SliderTickGap.Get(th)
	apart := func(a, b int) bool {
		alo, ahi := s.tickSpan(order[a], th)
		blo, bhi := s.tickSpan(order[b], th)
		return ahi+gap <= blo || bhi+gap <= alo
	}
	if n := len(order); n > 0 {
		s.tickKeep[order[0]] = true
		last := n - 1
		if last > 0 && apart(0, last) {
			for stride := 1; ; stride *= 2 {
				// The labels on the stride before the last, each apart from the next.
				end := (last - 1) / stride * stride
				fits := true
				for j := 0; j+stride <= end; j += stride {
					if !apart(j, j+stride) {
						fits = false
						break
					}
				}
				if !fits {
					continue
				}
				for j := stride; j <= end; j += stride {
					s.tickKeep[order[j]] = true
				}
				if end > 0 && !apart(end, last) {
					s.tickKeep[order[end]] = false
				}
				s.tickKeep[order[last]] = true
				break
			}
		}
	}
	for i, sp := range s.tickShown {
		switch {
		case first || !s.tickKeep[i]:
			sp.Jump(anim.OnOff(s.tickKeep[i]))
		case sp.Target() != 1:
			sp.Animate(1, Quick.Get(th))
		}
	}
}

// DragsTouch implements [gunim.TouchDragger]: a finger on the thumb
// drags it, where it would scroll the page round the slider.
func (s *Slider) DragsTouch() bool { return s.held }

// Handle implements [gunim.Handler].
func (s *Slider) Handle(e input.Event, u *gunim.UI) bool {
	s.showTip(e, u, s)
	th := u.Theme()
	if s.Disabled {
		return s.handleDisabled(e, u, nil)
	}
	step := s.Snap
	if step <= 0 {
		step = (s.Max - s.Min) / 100
	}
	switch e := e.(type) {
	case input.PointerEnter:
		s.hover.Animate(1, Quick.Get(th))
	case input.PointerLeave:
		if !s.held {
			s.hover.Animate(0, Settle.Get(th))
		}
	case input.PointerDown:
		if e.Button != input.ButtonPrimary {
			return false
		}
		if e.Clicks == 2 && s.HasRest {
			// Back to rest, gliding there.
			s.held = false
			s.set(s.Rest, Settle.Get(th), u)
			s.commit(u)
			break
		}
		s.held, s.pressed, s.last = true, s.value, e.Pos
		// A press on the knob takes hold of it where it is; one on the
		// track sends it gliding there.
		if !s.onKnob(e.Pos, th) {
			s.set(s.valueAt(e.Pos, th), Quick.Get(th), u)
		}
		s.drag = s.value
	case input.PointerMove:
		if !s.held {
			return false
		}
		// The knob moves as far as the pointer does, a tenth as far with
		// Shift held, for a fine adjustment; it keeps up with the pointer
		// while it glides in from a click, then follows it exactly.
		d := e.Pos.X - s.last.X
		if s.Axis == Vertical {
			d = s.last.Y - e.Pos.Y
		}
		if e.Mods.Has(input.ModShift) {
			d /= 10
		}
		s.last = e.Pos
		s.drag += d / s.trackLength(th) * (s.Max - s.Min)
		s.set(s.drag, Caret.Get(th), u)
	case input.PointerUp:
		if !s.held {
			return false
		}
		s.held = false
		o := s.overhang
		if !(geom.Rect{Max: s.size.Point()}).Inset(geom.Insets{Top: -o.Top, Right: -o.Right, Bottom: -o.Bottom, Left: -o.Left}).Contains(e.Pos) {
			s.hover.Animate(0, Settle.Get(th))
		}
		if s.value != s.pressed {
			s.commit(u)
		}
	case input.KeyPress:
		// Ctrl, Alt or Super with a key is the window's shortcut, such as
		// Alt+Left to the loop's start: the slider leaves it be.
		if e.Mods.Has(input.ModControl) || e.Mods.Has(input.ModAlt) || e.Mods.Has(input.ModSuper) {
			return false
		}
		// Shift steps ten times as far.
		if e.Mods.Has(input.ModShift) {
			step *= 10
		}
		was := s.value
		switch e.Key {
		case input.KeyLeft, input.KeyDown:
			s.set(s.value-step, Quick.Get(th), u)
		case input.KeyRight, input.KeyUp:
			s.set(s.value+step, Quick.Get(th), u)
		case input.KeyPageDown:
			s.set(s.value-(s.Max-s.Min)/10, Quick.Get(th), u)
		case input.KeyPageUp:
			s.set(s.value+(s.Max-s.Min)/10, Quick.Get(th), u)
		case input.KeyHome:
			s.set(s.Min, Quick.Get(th), u)
		case input.KeyEnd:
			s.set(s.Max, Quick.Get(th), u)
		default:
			return false
		}
		if s.value != was {
			s.commit(u)
		}
	default:
		if !s.ringFollows(e, th) {
			return false
		}
	}
	u.Invalidate()
	return true
}

// Layout implements [gunim.Node].
//
// A horizontal slider fills the width it is given, or the theme's
// [FieldWidth] where the width is unbounded. A vertical one fills the
// height, or [FieldWidth] where that is unbounded, and is as wide as
// the knob.
func (s *Slider) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	if s.Disabled && s.held {
		s.held = false
		if s.value != s.pressed {
			s.commit(f.UI())
		}
	}
	first := !s.laid
	s.follow(f.Theme)
	ticks := s.tickRoom(f)
	var size geom.Size
	if s.Axis == Vertical {
		h := c.Max.H
		if h <= 0 {
			h = FieldWidth.Get(f.Theme)
		}
		size = c.Constrain(geom.Sz(ControlHeight.Get(f.Theme)+ticks, h))
	} else {
		w := c.Max.W
		if w <= 0 {
			w = FieldWidth.Get(f.Theme)
		}
		size = c.Constrain(geom.Sz(w, ControlHeight.Get(f.Theme)+ticks))
	}
	// A parent measuring the slider, as a Grid's Auto column does, asks its size alone: the labels follow the size
	// the slider is laid out at.
	if !f.Measuring() {
		s.size = size
		s.thinTicks(f.Theme, first)
	}
	return size
}

// Paint implements [gunim.Node].
func (s *Slider) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	defer s.faint(p, box)()
	th := f.Theme
	k := KnobSize.Get(th)
	track := SliderTrack.Get(th)
	at := s.at.Value()
	accent := Accent.Get(th)
	if s.Fill != (color.NRGBA{}) {
		accent = s.Fill
	}

	var whole, filled geom.Rect
	var centre geom.Point
	e, ticks := s.inset(th), s.tickRoom(f)
	// The track and the fill keep their rows, or a fader's their columns, as the knob moves: only the fill's end
	// glides.
	unstill := p.StillY()
	if s.Axis == Vertical {
		unstill()
		unstill = p.StillX()
		x := (box.W - ticks) / 2
		y0, y1 := box.H-e, e // the bottom of the track is Min
		y := y0 + (y1-y0)*at
		whole = geom.Rect{Min: geom.Pt(x-track/2, y1), Max: geom.Pt(x+track/2, y0)}
		filled = geom.Rect{Min: geom.Pt(x-track/2, y), Max: geom.Pt(x+track/2, y0)}
		centre = geom.Pt(x, y)
	} else {
		y := (box.H - ticks) / 2
		x0, x1 := e, box.W-e
		x := x0 + (x1-x0)*at
		whole = geom.Rect{Min: geom.Pt(x0, y-track/2), Max: geom.Pt(x1, y+track/2)}
		filled = geom.Rect{Min: geom.Pt(x0, y-track/2), Max: geom.Pt(x, y+track/2)}
		centre = geom.Pt(x, y)
	}
	switch {
	case len(s.Gradient) >= 2:
		// The track in its colours, from Min to Max, and no fill.
		g := &paint.Gradient{Start: s.Gradient[0], End: s.Gradient[len(s.Gradient)-1]}
		if s.Axis == Vertical {
			g.From, g.To = geom.Pt(0, whole.Max.Y), geom.Pt(0, whole.Min.Y)
		} else {
			g.From, g.To = geom.Pt(whole.Min.X, 0), geom.Pt(whole.Max.X, 0)
		}
		for i := 1; i < len(s.Gradient)-1; i++ {
			g.Stops = append(g.Stops, paint.Stop{At: float32(i) / float32(len(s.Gradient)-1), Color: s.Gradient[i]})
		}
		p.RRect(whole.Inset(geom.Uniform(-0.5)), track/2+0.5, paint.Fill{Gradient: g})
	case s.HasRest && s.FillFrom == SliderFillFromMin:
		// The fill runs from Min to the knob, over the mark that shows rest.
		p.RRect(whole, track/2, paint.Solid(SwitchOff.Get(th)))
		s.paintRestMark(p, whole, track, th)
		p.RRect(filled, track/2, paint.Solid(accent))
	case s.HasRest:
		// The fill runs from rest to the knob, and a mark shows rest.
		p.RRect(whole, track/2, paint.Solid(SwitchOff.Get(th)))
		r := s.fracOf(s.Rest)
		if s.Axis == Vertical {
			y := whole.Max.Y + (whole.Min.Y-whole.Max.Y)*r
			p.RRect(geom.Rect{Min: geom.Pt(whole.Min.X, min(y, centre.Y)), Max: geom.Pt(whole.Max.X, max(y, centre.Y))}, track/2, paint.Solid(accent))
		} else {
			x := whole.Min.X + (whole.Max.X-whole.Min.X)*r
			p.RRect(geom.Rect{Min: geom.Pt(min(x, centre.X), whole.Min.Y), Max: geom.Pt(max(x, centre.X), whole.Max.Y)}, track/2, paint.Solid(accent))
		}
		s.paintRestMark(p, whole, track, th)
	default:
		p.RRect(whole, track/2, paint.Solid(SwitchOff.Get(th)))
		p.RRect(filled, track/2, paint.Solid(accent))
	}
	unstill()
	if len(s.Ticks) > 0 {
		s.paintTicks(p, box, whole, ticks, th)
	}

	grow := 1 + 0.2*max(s.hover.Value(), 0)
	d := k * grow
	knob := geom.Rc(centre.X-d/2, centre.Y-d/2, d, d)
	s.overhang = geom.Insets{Top: max(0, -knob.Min.Y), Right: max(0, knob.Max.X-box.W), Bottom: max(0, knob.Max.Y-box.H),
		Left: max(0, -knob.Min.X)}
	if halo := KnobHalo.Get(th); halo > 0 {
		p.RRect(knob.Inset(geom.Uniform(-halo)), d/2+halo, paint.Solid(fadedBy(accent, KnobHaloTint.Get(th))))
	}
	s.paintRing(p, knob, d/2, th)
	p.ShadowRRect(knob, d/2, paint.Solid(Knob.Get(th)), paint.Shadow{Offset: geom.Pt(0, 1), Blur: 3, Color: KnobShadow.Get(th)})
}

// paintRestMark draws the mark that shows Rest across the track whole, track thick, where rest lies between the ends.
func (s *Slider) paintRestMark(p *paint.Painter, whole geom.Rect, track float32, th *theme.Live) {
	r := s.fracOf(s.Rest)
	if r <= 0 || r >= 1 {
		return
	}
	if s.Axis == Vertical {
		y := whole.Max.Y + (whole.Min.Y-whole.Max.Y)*r
		p.RRect(geom.Rc(whole.Min.X-2, y-0.75, track+4, 1.5), 0.75, paint.Solid(SliderRestMark.Get(th)))
		return
	}
	x := whole.Min.X + (whole.Max.X-whole.Min.X)*r
	p.RRect(geom.Rc(x-0.75, whole.Min.Y-2, 1.5, track+4), 0.75, paint.Solid(SliderRestMark.Get(th)))
}

// SliderFill says where a [Slider]'s fill starts.
type SliderFill uint8

// The places a slider's fill starts.
const (
	// SliderFillFromRest starts the fill at the slider's Rest, where it has one, and else at Min.
	SliderFillFromRest SliderFill = iota
	// SliderFillFromMin starts the fill at Min.
	SliderFillFromMin
)

// paintTicks draws the ticks along the track whole: a mark under the track at each tick between its ends, and the
// labels thinTicks shows, in the room ticks beside the slider's row. A label sits centred on its tick, moved inside
// the slider where that would put it past an end, so the first and the last line up with the slider's ends.
func (s *Slider) paintTicks(p *paint.Painter, box geom.Size, whole geom.Rect, ticks float32, th *theme.Live) {
	// The ticks stand still as the knob moves.
	defer p.Still()()
	track := SliderTrack.Get(th)
	long, mark, ink := SliderTickLength.Get(th), SliderTickMark.Get(th), SliderTickInk.Get(th)
	for i, tk := range s.Ticks {
		if s.Max <= s.Min || tk.At < s.Min || tk.At > s.Max {
			continue
		}
		at := s.fracOf(tk.At)
		var run text.Run
		var shown float32
		if tk.Label != "" && i < len(s.tickRuns) && i < len(s.tickShown) {
			run, shown = s.tickRuns[i].run, s.tickShown[i].Value()
		}
		if shown <= 0 {
			run = text.Run{}
		}
		labelInk := fadedBy(ink, shown)
		if s.Axis == Vertical {
			y := whole.Max.Y + (whole.Min.Y-whole.Max.Y)*at
			if at > 0 && at < 1 {
				p.RRect(geom.Rc(whole.Max.X+track/2, y-track/4, long, track/2), track/4, paint.Solid(mark))
			}
			if run.Face != nil {
				ly, _ := s.tickSpan(i, th)
				run.Paint(p, geom.Pt(box.W-ticks+SliderTickGap.Get(th), ly), labelInk)
			}
			continue
		}
		x := whole.Min.X + (whole.Max.X-whole.Min.X)*at
		if at > 0 && at < 1 {
			p.RRect(geom.Rc(x-track/4, whole.Max.Y+track/2, track/2, long), track/4, paint.Solid(mark))
		}
		if run.Face != nil {
			lx, _ := s.tickSpan(i, th)
			run.Paint(p, geom.Pt(lx, box.H-ticks+SliderTickGap.Get(th)), labelInk)
		}
	}
}

// Tabs shows one of several pages under a row of titles. The line under
// the chosen title glides to the next one, lighting each title it
// reaches, and the new page slides in from the side it lies on while the
// old one fades. [NewTabBar] makes the row of titles alone, for an app
// that shows what goes with each tab itself.
//
// The row of titles takes focus, and then the arrow keys, Home and End
// choose a tab. A click on a title chooses it.
//
// Titles wider than the row scroll sideways, by the wheel or a finger,
// and the row brings a newly chosen title into view. A chevron fades in at
// an edge that more titles lie past, and a click on it scrolls to them.
type Tabs struct {
	anim.Group
	Titles []string
	// Icons shows an icon before each title, in the title's colour, and may be shorter than Titles.
	Icons []*icon.Icon
	// Counts shows a number in a small badge after each title, such as how many people are in; zero shows none. It
	// may be shorter than Titles. A badge that comes or goes opens or closes its room, and the titles after it glide.
	Counts []int
	// Disabled lists the tabs that cannot be chosen now, in order, and may
	// be shorter than Titles. They are drawn faint.
	Disabled []bool
	// OnChange runs on the UI goroutine when the user chooses a tab; a
	// non-nil result is sent to the application as the tabs' intent.
	OnChange func(i int, u *gunim.UI) gunim.Intent
	// Inset, when set, keeps the titles that far in from the left and the
	// right: the first title's words start at it, so they line up with a
	// page whose content is inset as far. The pages keep the whole width.
	Inset theme.Token[float32]
	// RuleInset, when set, keeps the rule along the bottom of the titles
	// that far in from the left and the right. Unset, the rule runs the
	// whole width.
	RuleInset theme.Token[float32]

	bar *tabBar
	// pages holds the pages in their slots, tab by tab: those given, then those inserted since, as the views mounted
	// under the tabs' view are. A page that has left leaves its slot empty, nil, so the pages after it stay under
	// their titles. A page inserted later takes the first empty slot, or a new one at the end.
	pages []gunim.Node
	// bare is set on a row of titles made with no pages: every title can
	// be chosen, and the tabs are as tall as the titles.
	bare bool
	// count is how many tabs there are: a row of titles alone has one for each title, and tabs with pages one for
	// each slot in pages.
	count    int
	selected int
	// prev is the page leaving, or -1, and from is the side the new
	// page comes from: 1 from the right, -1 from the left.
	prev int
	from float32
	// line is the indicator's place, left and right edges, and lineAt
	// the tab it last headed for; slide runs from 0 to 1 as the new page
	// arrives.
	line   *anim.Point
	lineAt int
	slide  *anim.Float
	ring   *anim.Float
	laid   bool

	// shaped and shapedOn hold each title in [Font] and in
	// [TabSelectedFont], and badges each title's count badge.
	shaped, shapedOn []shapedText
	badges           []tabCount
	// spans holds each title's left and right edge, and inner the edges
	// of its icon, words and count, inside the padding.
	spans, inner [][2]float32
	head         float32

	// off is how far the titles are scrolled left, and offTo where they are going. room is the row's width and
	// wide the titles', from the last layout. shown is the tab last brought into view, or -1.
	off        *anim.Float
	offTo      float32
	room, wide float32
	shown      int
}

// tabCount is the badge after a tab's title: shown runs from 0 to 1 as
// it opens, and n is the count it shows, kept while it closes.
type tabCount struct {
	shown *anim.Float
	n     int
	words string
	run   shapedText
}

// NewTabs returns tabs showing pages under titles, the first chosen.
// The two lists pair up in order.
func NewTabs(titles []string, pages ...gunim.Node) *Tabs {
	t := &Tabs{Titles: titles, pages: pages, count: len(pages), prev: -1, line: anim.NewPoint(geom.Point{}), slide: anim.NewFloat(1), ring: anim.NewFloat(0),
		off: anim.NewFloat(0), shown: -1}
	t.bar = &tabBar{t: t}
	t.Add(t.line, t.slide, t.ring, t.off)
	return t
}

// NewTabBar returns a row of titles with no pages, the first chosen, for
// an app that shows what goes with the chosen tab itself, from OnChange
// or Selected. It is as tall as the titles.
func NewTabBar(titles ...string) *Tabs {
	t := NewTabs(titles)
	t.bare = true
	t.count = len(titles)
	return t
}

// Children implements [gunim.Composite]: the row of titles, then the
// pages.
func (t *Tabs) Children() []gunim.Node {
	kids := []gunim.Node{t.bar}
	for _, p := range t.pages {
		if p != nil {
			kids = append(kids, p)
		}
	}
	return kids
}

// Selected returns the chosen tab.
func (t *Tabs) Selected() int { return t.selected }

// SetSelected chooses tab i and sends no intent. Once the tabs are laid
// out, the new page slides in and the line glides under its title;
// before that, or with a nil u, the tab shows at once.
func (t *Tabs) SetSelected(i int, u *gunim.UI) {
	if i < 0 || i >= max(t.count, len(t.Titles)) || i == t.selected {
		return
	}
	if !t.laid || u == nil {
		t.selected, t.prev, t.laid = i, -1, false
		t.slide.Jump(1)
		return
	}
	if t.bare {
		t.selected = i
		u.Invalidate()
		return
	}
	t.prev, t.from = t.selected, 1
	if i < t.selected {
		t.from = -1
	}
	old := t.page(t.selected)
	t.selected = i
	t.slide.Jump(0)
	t.slide.Animate(1, Settle.Get(u.Theme()))
	// The keyboard leaves a page as it hides.
	if old != nil && u.HasFocus(old) {
		t.refocus(i, u)
	}
	u.Invalidate()
}

// refocus puts the keyboard on the first place on page i that takes it,
// or on the titles where there is none. The titles hold it until the
// next frame lays the page out, and the page takes it before that frame
// paints.
func (t *Tabs) refocus(i int, u *gunim.UI) {
	u.Focus(t.bar)
	if p := t.page(i); p != nil {
		u.FocusFirstLaidOut(p)
	}
}

// page returns page i, or nil while it has not arrived and once it has left.
func (t *Tabs) page(i int) gunim.Node {
	if i < 0 || i >= len(t.pages) {
		return nil
	}
	return t.pages[i]
}

// slot keeps the pages' slots in step with the children: a page that has left empties its slot, and one that has
// come takes the first empty slot, or a new one at the end.
func (t *Tabs) slot(kids gunim.Children) {
	for i, p := range t.pages {
		if p != nil && kids.Of(p).Node() == nil {
			t.pages[i] = nil
		}
	}
	for k := range kids.All {
		n := k.Node()
		if n == gunim.Node(t.bar) || slices.Contains(t.pages, n) {
			continue
		}
		if i := slices.Index(t.pages, nil); i >= 0 {
			t.pages[i] = n
		} else {
			t.pages = append(t.pages, n)
		}
	}
}

func (t *Tabs) choose(i int, u *gunim.UI) {
	if i == t.selected || i < 0 || i >= t.count || flag(t.Disabled, i) {
		return
	}
	t.SetSelected(i, u)
	act(u, t, gunim.CueSelect, t.OnChange, i)
}

// icon returns tab i's icon, or nil.
func (t *Tabs) icon(i int) *icon.Icon {
	if i < 0 || i >= len(t.Icons) {
		return nil
	}
	return t.Icons[i]
}

// iconRoom is the room tab i's icon takes before its title, with the gap.
func (t *Tabs) iconRoom(i int, th *theme.Live) float32 {
	if t.icon(i) == nil {
		return 0
	}
	return IconSize.Get(th) + IconGap.Get(th)
}

// wordRoom is the room tab i's title takes: as wide as the wider of its
// two faces, so it keeps its place as it is chosen and left.
func (t *Tabs) wordRoom(i int, th *theme.Live) float32 {
	size := TextSize.Get(th)
	return max(t.shaped[i].shape(faceIn(Font, th), t.Titles[i], size).Advance,
		t.shapedOn[i].shape(widgetFace(noFace, TabSelectedFont, th), t.Titles[i], size).Advance)
}

// followCounts takes up Counts: a badge opens for a count that comes and
// closes for one that goes, and jumps there before the first layout.
func (t *Tabs) followCounts(th *theme.Live) {
	for len(t.badges) < len(t.Titles) {
		c := tabCount{shown: anim.NewFloat(0)}
		t.Add(c.shown)
		t.badges = append(t.badges, c)
	}
	for i := range t.Titles {
		c := &t.badges[i]
		n := 0
		if i < len(t.Counts) {
			n = t.Counts[i]
		}
		if n > 0 && n != c.n {
			c.n, c.words = n, strconv.Itoa(n)
		}
		on := anim.OnOff(n > 0)
		switch {
		case !t.laid:
			c.shown.Jump(on)
		case c.shown.Target() != on:
			c.shown.Animate(on, Settle.Get(th))
		}
	}
}

// badge returns how wide tab i's count badge is when open, with its run, or 0 where it has never had a count.
func (t *Tabs) badge(i int, th *theme.Live) (float32, text.Run) {
	if i >= len(t.badges) || t.badges[i].n <= 0 {
		return 0, text.Run{}
	}
	c := &t.badges[i]
	run := c.run.shape(faceIn(Font, th), c.words, BadgeSize.Get(th))
	return max(run.Advance+2*BadgePadding.Get(th), BadgeHeight.Get(th)), run
}

// countRoom is the room tab i's count badge takes after its title, with the gap, as far as it has opened.
func (t *Tabs) countRoom(i int, th *theme.Live) float32 {
	w, _ := t.badge(i, th)
	if w == 0 {
		return 0
	}
	return (w + IconGap.Get(th)) * min(max(t.badges[i].shown.Value(), 0), 1)
}

// tabBar is the row of titles.
type tabBar struct {
	t     *Tabs
	click Clicker
	// more is the side whose chevron is pressed, or 0.
	more int
}

// titleAt returns the title at pos in the row's space, or -1.
func (b *tabBar) titleAt(pos geom.Point) int {
	t := b.t
	if pos.Y < 0 || pos.Y >= t.head || b.moreAt(pos) != 0 {
		return -1
	}
	x := pos.X + t.off.Value()
	for i, s := range t.spans {
		if x >= s[0] && x < s[1] {
			return i
		}
	}
	return -1
}

// moreAt returns the side whose chevron is at pos in the row's space, -1 for the left and 1 for the right, or 0.
func (b *tabBar) moreAt(pos geom.Point) int {
	t := b.t
	if pos.Y < 0 || pos.Y >= t.head {
		return 0
	}
	switch left, right := t.more(); {
	case left > 0.5 && pos.X >= 0 && pos.X < tabsMore:
		return -1
	case right > 0.5 && pos.X >= t.room-tabsMore && pos.X < t.room:
		return 1
	}
	return 0
}

// Focusable implements [gunim.Focusable].
func (b *tabBar) Focusable() bool { return true }

// Step implements [gunim.Stepper]. The tabs step the springs the bar
// draws by; the bar says they move, so the underline, the scrolled
// titles and the badges that open glide, and land on whole pixels.
func (b *tabBar) Step(time.Duration) bool {
	t := b.t
	if t.line.Active() || t.off.Active() {
		return true
	}
	for i := range t.badges {
		if t.badges[i].shown.Active() {
			return true
		}
	}
	return false
}

// Handle implements [gunim.Handler]. It takes the clicks on the titles
// and the keys. A click chooses the title it lets go on, the one it
// pressed, so a finger that lands on a title to scroll the row chooses
// nothing.
func (b *tabBar) Handle(e input.Event, u *gunim.UI) bool {
	t := b.t
	th := u.Theme()
	switch e := e.(type) {
	case input.PointerDown:
		if e.Button != input.ButtonPrimary {
			return false
		}
		b.click.Press(e, b.titleAt(e.Pos))
		b.more = b.moreAt(e.Pos)
	case input.PointerUp:
		if e.Button != input.ButtonPrimary {
			return false
		}
		side := b.more
		b.more = 0
		if side != 0 && b.moreAt(e.Pos) == side {
			t.showMore(side, th)
			u.Invalidate()
		} else if i := b.titleAt(e.Pos); b.click.Release(e, i) {
			t.choose(i, u)
		}
	case input.Scroll:
		// A wheel turns either way along the row; a finger drags it.
		d := e.Delta.X
		if d == 0 {
			d = e.Delta.Y
		}
		to := t.clampOff(t.offTo - d)
		if to == t.offTo {
			return false
		}
		t.scrollTo(to, Quick.Get(th))
		u.Invalidate()
	case input.KeyPress:
		// Ctrl, Alt or Super with a key is the window's shortcut, such as
		// Alt+Left to the loop's start: the tab strip leaves it be.
		if e.Mods.Has(input.ModControl) || e.Mods.Has(input.ModAlt) || e.Mods.Has(input.ModSuper) {
			return false
		}
		switch e.Key {
		case input.KeyLeft:
			t.choose(t.enabled(t.selected-1, -1), u)
		case input.KeyRight:
			t.choose(t.enabled(t.selected+1, 1), u)
		case input.KeyHome:
			t.choose(t.enabled(0, 1), u)
		case input.KeyEnd:
			t.choose(t.enabled(t.count-1, -1), u)
		default:
			return false
		}
	case input.FocusRing:
		t.ring.Animate(ringTo(e), RingFade.Get(th))
	case input.FocusLost:
		t.ring.Animate(0, RingFade.Get(th))
	default:
		return false
	}
	return true
}

// Layout implements [gunim.Node].
func (b *tabBar) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	t := b.t
	th := f.Theme
	t.head = TabHeight.Get(th)
	pad := TabPadding.Get(th)
	if len(t.shaped) != len(t.Titles) {
		t.shaped = make([]shapedText, len(t.Titles))
		t.shapedOn = make([]shapedText, len(t.Titles))
	}
	t.followCounts(th)
	t.spans, t.inner = t.spans[:0], t.inner[:0]
	x := max(0, t.inset(th)-pad.Left)
	for i := range t.Titles {
		w := t.iconRoom(i, th) + t.wordRoom(i, th) + t.countRoom(i, th)
		t.spans = append(t.spans, [2]float32{x, x + pad.Left + w + pad.Right})
		t.inner = append(t.inner, [2]float32{x + pad.Left, x + pad.Left + w})
		x += pad.Left + w + pad.Right
	}
	// Titles cut short of the chosen tab leave the last of them chosen,
	// its line under it at once.
	cut := false
	if n := len(t.spans); n > 0 && t.selected >= n {
		t.selected, t.prev, t.shown, cut = n-1, -1, n-1, true
	}
	if t.selected < len(t.inner) {
		in := t.inner[t.selected]
		to := geom.Pt(in[0], in[1])
		switch {
		case !t.laid || cut:
			t.line.Jump(to)
		case t.selected == t.lineAt && !t.line.Active():
			// Landed, the line keeps to its title as a badge before it opens or closes.
			t.line.Jump(to)
		default:
			t.line.Animate(to, Bounce.Get(th))
		}
		t.lineAt = t.selected
	}
	w := c.Max.W
	if w <= 0 {
		w = x
	}
	t.room, t.wide = w, x
	t.fitOff(th)
	t.laid = true
	return geom.Sz(w, t.head)
}

// inset returns how far in the titles keep, or zero.
func (t *Tabs) inset(th *theme.Live) float32 {
	if t.Inset.Key() == "" {
		return 0
	}
	return t.Inset.Get(th)
}

// ruleInset returns how far in the rule under the titles keeps, or zero.
func (t *Tabs) ruleInset(th *theme.Live) float32 {
	if t.RuleInset.Key() == "" {
		return 0
	}
	return t.RuleInset.Get(th)
}

// tabsMore is the width of the chevron at an edge that more titles lie past.
const tabsMore = 24

// tabsRoom is the room the row leaves beside a title it brings into view: the chevron's, and the next title's edge
// fading beside it.
const tabsRoom = tabsMore + 24

// more returns how far the chevrons at the left and the right show, from 0 to 1. Each follows the scroll, so it fades
// as the row nears that end.
func (t *Tabs) more() (left, right float32) {
	if t.wide <= t.room {
		return 0, 0
	}
	at := t.off.Value()
	return fadeFor(at, tabsMore) / tabsMore, fadeFor(t.wide-t.room-at, tabsMore) / tabsMore
}

// showMore scrolls the row towards side until the title cut at that edge stands whole at the other one. Where that
// moves the row nowhere, as with a title wider than the row, it scrolls half the row along.
func (t *Tabs) showMore(side int, th *theme.Live) {
	at := t.offTo
	to := at
	if side > 0 {
		for _, sp := range t.spans {
			if sp[1] > at+t.room-tabsMore {
				to = sp[0] - tabsRoom
				break
			}
		}
	} else {
		for i := len(t.spans) - 1; i >= 0; i-- {
			if sp := t.spans[i]; sp[0] < at+tabsMore {
				to = sp[1] + tabsRoom - t.room
				break
			}
		}
	}
	if (to-at)*float32(side) < 1 {
		to = at + float32(side)*t.room/2
	}
	t.scrollTo(t.clampOff(to), Quick.Get(th))
}

// fitOff keeps the scroll inside the titles, and brings a newly chosen title into view. Only a newly chosen title
// glides into view: the scroll held inside titles or room that changed jumps there.
func (t *Tabs) fitOff(th *theme.Live) {
	to := t.clampOff(t.offTo)
	glide := false
	if t.selected != t.shown && t.selected < len(t.spans) {
		t.shown = t.selected
		sp := t.spans[t.selected]
		switch {
		case sp[0]-tabsRoom < to:
			to, glide = t.clampOff(sp[0]-tabsRoom), true
		case sp[1]+tabsRoom > to+t.room:
			to, glide = t.clampOff(sp[1]+tabsRoom-t.room), true
		}
	}
	if to == t.offTo {
		return
	}
	if t.laid && glide {
		t.scrollTo(to, Quick.Get(th))
	} else {
		t.offTo = to
		t.off.Jump(to)
	}
}

// clampOff returns x kept between the titles' ends.
func (t *Tabs) clampOff(x float32) float32 { return max(0, min(x, t.wide-t.room)) }

// scrollTo carries the titles to x with motion.
func (t *Tabs) scrollTo(x float32, motion anim.Motion) {
	t.offTo = x
	t.off.Retarget(x, motion)
}

// Paint implements [gunim.Node].
func (b *tabBar) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	t := b.t
	th := f.Theme
	pad := TabPadding.Get(th)
	in := t.ruleInset(th)
	unstill := p.Still()
	p.RRect(geom.Rc(in, t.head-1, max(0, box.W-2*in), 1), 0, paint.Solid(setOr(TabRule, th, FieldBorder.Get(th))))
	unstill()
	if t.wide > t.room {
		// The titles fade where more of them lie past the edge, short of the chevron that says so.
		at, fade := t.off.Value(), ScrollFade.Get(th)
		left, right := t.more()
		b.paintMore(p, icon.ChevronLeft, geom.Rc(0, 0, tabsMore, t.head), left, th)
		b.paintMore(p, icon.ChevronRight, geom.Rc(box.W-tabsMore, 0, tabsMore, t.head), right, th)
		defer p.Layer(paint.LayerOpts{Bounds: geom.Rc(left*tabsMore, 0, box.W-(left+right)*tabsMore, box.H), Opacity: 1, Clip: true,
			Fade: geom.Insets{Left: fadeFor(at, fade), Right: fadeFor(t.wide-t.room-at, fade)}})()
	}
	defer p.Push(paint.Translate(geom.Pt(-t.off.Value(), 0)))()
	line := t.line.Value()
	mid := pad.Top + (t.head-pad.Top-pad.Bottom)/2
	dim, strong := Placeholder.Get(th), Ink.Get(th)
	for i := range t.Titles {
		if i >= len(t.inner) {
			break
		}
		in := t.inner[i]
		// A title lights as the line comes under it, and dims as it leaves.
		lit := covered(in[0], in[1]-in[0], line.X, line.Y-line.X)
		ink := anim.Mix(anim.ColorCodec, dim, strong, lit)
		if flag(t.Disabled, i) {
			ink, lit = dim, 0
			ink.A /= 3
		}
		x := in[0]
		if ic := t.icon(i); ic != nil {
			s := IconSize.Get(th)
			drawIcon(p, th, ic, geom.Rc(x, mid-s/2, s, s), ink, 1)
			x += s + IconGap.Get(th)
		}
		room := t.wordRoom(i, th)
		// The title in its two faces, each where it is centred in the room of the wider: the chosen face fades in as
		// the title lights. Where the two are one face, it shows whole.
		off, on := 1-lit, lit
		if t.shaped[i].face == t.shapedOn[i].face {
			off, on = 1, 0
		}
		for _, r := range [2]struct {
			run  text.Run
			show float32
		}{{t.shaped[i].run, off}, {t.shapedOn[i].run, on}} {
			if c := fadedBy(ink, r.show); c.A > 0 {
				r.run.Paint(p, geom.Pt(x+(room-r.run.Advance)/2, mid-r.run.Height()/2), c)
			}
		}
		x += room
		// The badge shows once its room is past the gap before it.
		if open := t.countRoom(i, th); open > IconGap.Get(th) {
			t.paintCount(p, i, geom.Pt(x+IconGap.Get(th), mid), open-IconGap.Get(th), flag(t.Disabled, i), th)
		}
	}
	// The line slides along and keeps its rows: only its ends glide.
	thick := TabLine.Get(th)
	unstill = p.StillY()
	p.RRect(geom.Rect{Min: geom.Pt(line.X, t.head-thick), Max: geom.Pt(line.Y, t.head)}, thick/2, paint.Solid(Accent.Get(th)))
	unstill()
	if r := t.ring.Value(); r > 0.01 && t.selected < len(t.spans) {
		if !t.off.Active() {
			// The ring only fades, so it stays on whole pixels.
			defer p.Still()()
		}
		sp := t.spans[t.selected]
		FocusRing(p, geom.Rc(sp[0]+3, 5, sp[1]-sp[0]-6, t.head-13), FocusRadius.Get(th), r, th)
	}
}

// paintMore draws the chevron ic in the middle of r, shown from 0 to 1.
func (b *tabBar) paintMore(p *paint.Painter, ic *icon.Icon, r geom.Rect, shown float32, th *theme.Live) {
	if shown <= 0 {
		return
	}
	// The chevron only fades, so it stays on whole pixels.
	defer p.Still()()
	pad, s := TabPadding.Get(th), IconSize.Get(th)
	mid := pad.Top + (b.t.head-pad.Top-pad.Bottom)/2
	drawIcon(p, th, ic, geom.Rc(r.Min.X+(tabsMore-s)/2, mid-s/2, s, s), fadedBy(Ink.Get(th), shown), 1)
}

// paintCount draws tab i's count badge, its left end at the left of at and centred on its height, open px of it
// shown as it opens or closes.
func (t *Tabs) paintCount(p *paint.Painter, i int, at geom.Point, open float32, faint bool, th *theme.Live) {
	full, run := t.badge(i, th)
	h := BadgeHeight.Get(th)
	r := geom.Rc(at.X, at.Y-h/2, open, h)
	if open < full {
		defer p.Layer(paint.LayerOpts{Bounds: r, Opacity: min(max(open/full, 0), 1), Clip: true})()
	}
	fill, ink := TabCountFill.Get(th), TabCountInk.Get(th)
	if faint {
		ink.A /= 3
	}
	p.RRect(geom.Rc(at.X, at.Y-h/2, full, h), h/2, paint.Solid(fill))
	run.Paint(p, geom.Pt(at.X+(full-run.Advance)/2, at.Y-run.Height()/2), ink)
}

// Layout implements [gunim.Node]. The titles sit in a row across the
// top; the page shown, and the one sliding out, are laid out below them
// at the size left. The other pages stay mounted, unlaid, and so keep
// their state and their scroll.
func (t *Tabs) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	t.slot(kids)
	t.count = len(t.pages)
	if t.bare {
		t.count = len(t.Titles)
	}
	bar := kids.Of(t.bar)
	bs := bar.Layout(gunim.Constraints{Max: geom.Sz(c.Max.W, 0)})
	bar.Place(geom.Point{})
	if t.bare {
		return c.Constrain(bs)
	}
	size := c.Max
	if size.W <= 0 {
		size.W = bs.W
	}
	// The pages start a gap below the titles' line.
	top := t.head + TabGap.Get(f.Theme)
	page := geom.Sz(size.W, max(0, size.H-top))
	var tallest float32
	// Asked for no particular height, the tabs are as tall as their tallest page, so a dialog holding them keeps its
	// size from tab to tab; every page is measured for that. Given a height, only the pages showing are laid out.
	measure := size.H <= 0
	for i, pg := range t.pages {
		if !measure && i != t.selected && i != t.prev {
			continue
		}
		kid := kids.Of(pg)
		s := kid.Layout(gunim.Constraints{Min: geom.Sz(page.W, 0), Max: page})
		kid.Place(geom.Pt(0, top))
		tallest = max(tallest, s.H)
	}
	if size.H <= 0 {
		size.H = top + tallest
	}
	return c.Constrain(size)
}

// Paint implements [gunim.Node].
func (t *Tabs) Paint(p *paint.Painter, _ gunim.Frame, box geom.Size, kids gunim.Children) {
	kids.Of(t.bar).Paint(p)
	if t.bare {
		return
	}

	// The pages, clipped below the titles: the old one fading where it
	// was, the new one sliding in over it.
	body := geom.Rect{Min: geom.Pt(0, t.head), Max: box.Point()}
	defer p.Layer(paint.LayerOpts{Bounds: body, Opacity: 1, Clip: true})()
	s := min(max(t.slide.Value(), 0), 1)
	if old := t.page(t.prev); old != nil && s < 1 {
		closeOld := p.Layer(paint.LayerOpts{Bounds: body, Opacity: 1 - s})
		kids.Of(old).Paint(p)
		closeOld()
	}
	if s >= 1 {
		t.prev = -1
	}
	if shown := t.page(t.selected); shown != nil {
		shift := t.from * (1 - t.slide.Value()) * box.W * 0.15
		closeNew := p.Layer(paint.LayerOpts{Bounds: body, Opacity: s})
		defer closeNew()
		defer p.Push(paint.Translate(geom.Pt(shift, 0)))()
		kids.Of(shown).Paint(p)
	}
}

// FocusRing draws the ring a control shows around r, its corners radius round, as Tab brings the keyboard to it: a
// line [FocusWidth] wide in [FocusInk], [FocusGap] out from r, at strength t from 0, no ring, to 1. It stays in place
// and fades: animate t with the control's own value on [RingFade], as [Button] does, so an app's node rings the way
// the widgets do. It is one stroke, on whole pixels where r is.
func FocusRing(p *paint.Painter, r geom.Rect, radius, t float32, th *theme.Live) {
	if t <= 0.01 {
		return
	}
	ring := focusInk(th)
	ring.A = uint8(float32(ring.A)*min(t, 1) + 0.5)
	w := FocusWidth.Get(th)
	if w <= 0 || ring.A == 0 {
		return
	}
	out := FocusGap.Get(th) + w/2
	p.RRectStroke(r.Inset(geom.Uniform(-out)), max(radius+out, 0), paint.Fill{}, paint.Stroke{Width: w, Color: ring})
}

// FocusRings counts the focus rings in ops that [FocusRing] drew in full in th, for a test that checks one control
// at a time shows it has the keyboard. A ring still fading in or out is left out. With th nil, it counts the rings as
// the default theme draws them.
func FocusRings(ops []paint.Op, th *theme.Live) int {
	ring, w := focusInk(th), FocusWidth.Get(th)
	n := 0
	for _, op := range ops {
		if r, ok := op.(*paint.RRectOp); ok && r.Stroke.Width == w && r.Stroke.Color == ring && r.Fill == (paint.Fill{}) {
			n++
		}
	}
	return n
}

// focusInk is the focus ring's colour: [FocusInk] where the theme sets it, and else [Accent].
func focusInk(th *theme.Live) color.NRGBA { return colorOr(FocusInk, Accent, th) }

// ringTo is where a focus ring goes for e: 1 for an [input.FocusRing] that turns it on, and 0 otherwise.
func ringTo(e input.Event) float32 {
	if r, ok := e.(input.FocusRing); ok && r.On {
		return 1
	}
	return 0
}

// ringCue follows [input.FocusRing] for a widget with a cursor inside it: on says it shows it has the keyboard, and
// whole that it draws the ring round all of itself, as no group round it does.
type ringCue struct {
	on, whole bool
}

// follow takes e.
func (c *ringCue) follow(e input.FocusRing) { c.on, c.whole = e.On, e.On && !e.Grouped }

// GroupRing draws the ring round a whole group or list that has the keyboard: a line [FocusGroupWidth] wide in
// [FocusGroupInk], [FocusGroupGap] inside r, its corners radius round, or [FocusGroupRadius] for a radius of 0, at
// strength t from 0 to 1. It stays quieter than the [FocusRing] of the control inside it. A view with a cursor of its
// own, such as a calendar, draws it round itself when the keyboard comes by Tab.
func GroupRing(p *paint.Painter, r geom.Rect, radius, t float32, th *theme.Live) {
	if t <= 0.01 {
		return
	}
	c := focusInk(th)
	c.A = uint8(float32(c.A) * 0.4)
	c = FocusGroupInk.GetOr(th, c)
	c.A = uint8(float32(c.A)*min(t, 1) + 0.5)
	w := FocusGroupWidth.Get(th)
	if w <= 0 || c.A == 0 {
		return
	}
	if radius <= 0 {
		radius = FocusGroupRadius.Get(th)
	}
	in := FocusGroupGap.Get(th) + w/2
	p.RRectStroke(r.Inset(geom.Uniform(in)), max(radius-in, 0), paint.Fill{}, paint.Stroke{Width: w, Color: c})
}

// bar draws a straight stroke from a to b, thick wide, with round ends.
func bar(p *paint.Painter, a, b geom.Point, thick float32, c color.NRGBA) {
	d := b.Sub(a)
	length := float32(math.Hypot(float64(d.X), float64(d.Y)))
	mid := geom.Pt((a.X+b.X)/2, (a.Y+b.Y)/2)
	angle := float32(math.Atan2(float64(d.Y), float64(d.X)))
	defer p.Push(paint.Rotate(angle, mid))()
	half := (length + thick) / 2
	p.RRect(geom.Rect{Min: geom.Pt(mid.X-half, mid.Y-thick/2), Max: geom.Pt(mid.X+half, mid.Y+thick/2)}, thick/2, paint.Solid(c))
}

func lerpPt(a, b geom.Point, t float32) geom.Point {
	return geom.Pt(a.X+(b.X-a.X)*t, a.Y+(b.Y-a.Y)*t)
}

// enabled returns the first tab from i on, going by dir, that can be
// chosen, or -1.
func (t *Tabs) enabled(i, dir int) int {
	for ; i >= 0 && i < t.count; i += dir {
		if !flag(t.Disabled, i) {
			return i
		}
	}
	return -1
}

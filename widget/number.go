package widget

import (
	"image/color"
	"math"
	"strconv"
	"strings"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// Number field tokens.
var (
	// NumberStepWidth is how wide the column of a number field's steppers is, NumberStepIcon how large its chevrons
	// are, and NumberStepLine the colour of the lines that part the steppers from the number and from each other.
	// Unset, NumberStepLine is [FieldBorder] part way to [FieldFill].
	NumberStepWidth = theme.Length("number.step.width", 22)
	NumberStepIcon  = theme.Length("number.step.icon", 12)
	NumberStepLine  = theme.Color("number.step.line", color.NRGBA{R: 0x2a, G: 0x2f, B: 0x3a, A: 0xff})
)

// NumberField is a [TextField] that holds a number.
//
// It takes typing as a text field does, and adds what a number wants:
// the up and down arrows step the value, Page Up and Page Down step it
// ten times as far, the wheel turns it while the field has the
// keyboard and the pointer is over it, and anything typed is held to Min and Max when the field is left or
// Enter is pressed.
//
// Half-typed text is left alone while the field has focus, so a value
// can be cleared and retyped without the field fighting back. The
// application hears a value only when one can be read, through
// OnChange.
//
// The number sits against the field's right edge, and the field can be
// dragged, as in a design tool: press it and move the pointer up or
// right to raise the value, down or left to lower it, Shift held for a
// tenth of the speed and Ctrl for ten times. The value keeps to Min
// and Max and to steps of Increment, OnChange hears it as it goes,
// OnCommit when the button is let go, and OnDragEnd as any drag ends.
// Escape puts the value from before the drag back. Escape also takes
// back a number typed, where a Clearable field clears, and a field left
// empty goes back to the value it had. Left or Enter pressed with its text unchanged, the field keeps
// its value as it is, even one with more places than it writes. A click that does
// not move puts the caret in to type, and from then on presses select
// text, until the field is left. Over the field the pointer is an up and down arrow while a
// drag would change the value. While pressed, the field's edge turns the
// accent colour over a faint tint.
//
// With Steppers, an up and a down chevron at the field's end step the
// value by Increment on each click, and light as the pointer comes over
// them.
type NumberField struct {
	*TextField

	// Min and Max bound the value. Leave Max at zero for no ceiling.
	Min, Max float64
	// Increment is how far one arrow press moves the value; zero is one.
	Increment float64
	// Decimals is how many places the value is written with. Zero
	// writes whole numbers.
	Decimals int
	// TrimZeros leaves off the zeros at the end of the places, and the
	// point with them, so a field of one place writes 15 and 15.5.
	TrimZeros bool
	// Suffix is written after the number, such as " ms", in the
	// placeholder's colour. It stays apart from what the user types: the
	// caret keeps to the number, and Text holds the number alone.
	Suffix string
	// Steppers shows an up and a down chevron at the field's end, each of
	// which steps the value on a click.
	Steppers bool
	// OnChange runs on the UI goroutine with a new value: when the text
	// can be read as a number, and again when the field is left or Enter
	// is pressed and the value had to be held to the bounds. It may act
	// in the window through u, such as a slider beside the field that
	// follows it; a non-nil result is sent to the application as the
	// field's intent. It shadows the text field's own OnChange, which
	// takes a string and which the number field uses itself.
	OnChange func(v float64, u *gunim.UI) gunim.Intent
	// OnCommit runs on the UI goroutine with the value when an edit is
	// done: Enter is pressed, or a drag that changed the value is let
	// go. It shadows the text field's own OnCommit, which takes a
	// string. A non-nil result is sent to the application as the
	// field's intent.
	OnCommit func(v float64, u *gunim.UI) gunim.Intent
	// OnDragEnd runs on the UI goroutine each time a drag ends, with the
	// value it ends on: let go, called off by Escape, or cut short as the
	// keyboard leaves the field or another button is pressed. It runs
	// whether or not the value changed, after OnCommit, so a caller that
	// shows the value live while the drag runs always hears that it is
	// over. A non-nil result is sent to the application as the field's
	// intent.
	OnDragEnd func(v float64, u *gunim.UI) gunim.Intent
	// NoDrag keeps the field to typing, the arrows and the wheel, for a
	// number such as a port that has no sense of near and far.
	NoDrag bool
	// DragRate is how far the value moves for each pixel the pointer is
	// dragged. Zero picks a rate from Increment and the range: a step
	// every few pixels, quicker where that would make a short range a
	// long drag.
	DragRate float64

	value float64
	// kept is the value as last settled, by the program, a step, a drag
	// or the field left: what Escape and an emptied field go back to.
	kept float64
	// typing says a click put the caret in, or keys were typed, since
	// the field took the keyboard: presses then select text rather than
	// drag.
	typing bool
	drag   numberDrag
	// pressed runs from 0 to 1 as the field is pressed to drag it.
	pressed *anim.Float
	stepper numberSteps
}

// numberSteps are a number field's steppers: hot runs from 0 to 1 as the pointer comes over the upper and the lower,
// and down is the one a press is held on, or -1. The field's group steps the springs.
type numberSteps struct {
	hot   [2]*anim.Float
	click Clicker
	down  int
}

// paint draws the steppers in col, the column at the field's end: a line down its start and one across its middle,
// and a chevron in each half.
func (s *numberSteps) paint(p *paint.Painter, th *theme.Live, col geom.Rect) {
	edge := FieldBorderWidth.Get(th)
	line := paint.Solid(fieldColor(NumberStepLine, th, quietEdge))
	mid := (col.Min.Y + col.Max.Y) / 2
	defer p.Still()()
	p.RRect(geom.Rc(col.Min.X, col.Min.Y+edge, 1, col.Size().H-2*edge), 0, line)
	p.RRect(geom.Rc(col.Min.X+1, math32Round(mid-0.5), col.Size().W-1-edge, 1), 0, line)
	size := NumberStepIcon.Get(th)
	cx := (col.Min.X + 1 + col.Max.X - edge) / 2
	for i, ic := range []*icon.Icon{icon.ChevronUp, icon.ChevronDown} {
		top, bottom := col.Min.Y+edge, mid
		if i == 1 {
			top, bottom = mid, col.Max.Y-edge
		}
		ink := anim.Mix(anim.ColorCodec, Placeholder.Get(th), Ink.Get(th), min(max(s.hot[i].Value(), 0), 1))
		drawIcon(p, th, ic, geom.Rc(cx-size/2, (top+bottom-size)/2, size, size), ink, 1)
	}
}

// math32Round rounds v to the nearest whole number.
func math32Round(v float32) float32 { return float32(math.Round(float64(v))) }

// numberDrag is a press held on a number field, which becomes a drag
// once it moves far enough.
type numberDrag struct {
	// held says a primary press is down, moving says it has moved past
	// dragSlop and changes the value, and called says Escape called the
	// drag off, so the rest of the press does nothing.
	held, moving, called bool
	// down is the press, handed to the text field if it turns out a
	// click. last is where the pointer was at the last move.
	down input.PointerDown
	last geom.Point
	// vertical says the drag follows the pointer up and down, chosen by
	// which way it first moved further.
	vertical bool
	// was is the value before the press, and raw the value the pointer
	// has dragged to before it is held to a step.
	was, raw float64
}

// How a drag turns pixels into a value.
const (
	// dragSlop is how far, in pixels, a press moves before it is a
	// drag, not a click.
	dragSlop = 3
	// dragPixelsPerStep is how many pixels a drag takes to move one
	// Increment.
	dragPixelsPerStep = 4
	// dragAcross is how many pixels a drag takes, at most, to cross a
	// short range end to end. A range of more than dragLongRange steps
	// is not a range to cross, as a port's or a field with no real
	// bounds, and keeps to a step every dragPixelsPerStep.
	dragAcross    = 400
	dragLongRange = 10000
)

// NewNumberField returns a field holding lo, bounded by lo and hi.
func NewNumberField(lo, hi float64) *NumberField {
	n := &NumberField{TextField: NewTextField(), Min: lo, Max: hi, value: lo, kept: lo, pressed: anim.NewFloat(0)}
	n.Align = text.AlignEnd
	n.TextField.pressed = n.pressed
	// Every click on a stepper steps, the quick second of a double click too, as a button counts them.
	n.stepper = numberSteps{hot: [2]*anim.Float{anim.NewFloat(0), anim.NewFloat(0)}, down: -1,
		click: Clicker{Repeats: true}}
	n.Add(n.pressed, n.stepper.hot[0], n.stepper.hot[1])
	n.SetText(n.format(lo), nil)
	n.TextField.OnChange = func(s string, u *gunim.UI) gunim.Intent {
		v, ok := parseNumber(s)
		if !ok {
			return nil
		}
		// While typing, the value is taken as it reads. Holding it to
		// the bounds mid-word would fight the fingers: typing 1 on the
		// way to 12 would jump to the minimum.
		n.value = v
		if n.OnChange != nil {
			send(u, n, n.OnChange(v, u))
		}
		return nil
	}
	// The text field's own OnChange returns nothing to send, and its
	// OnCommit stays unset: they would send from a node that is not in
	// the tree. Everything this field reports goes out from the field
	// itself.
	return n
}

// Value returns the number the field holds.
func (n *NumberField) Value() float64 { return n.value }

// Dragging reports whether the field is being dragged, so an OnChange
// can tell a value on the way from one the user has settled on.
func (n *NumberField) Dragging() bool { return n.drag.moving }

// SetValue sets the value, held to Min and Max, rewrites the text, and
// sends no intent. u may be nil, as before the field is laid out.
func (n *NumberField) SetValue(v float64, u *gunim.UI) {
	n.value = n.clamp(v)
	n.kept = n.value
	n.SetText(n.format(n.value), u)
}

func (n *NumberField) clamp(v float64) float64 {
	if math.IsNaN(v) {
		return n.Min
	}
	v = max(n.Min, v)
	if n.Max > n.Min {
		v = min(n.Max, v)
	}
	return v
}

func (n *NumberField) format(v float64) string {
	s := strconv.FormatFloat(v, 'f', n.Decimals, 64)
	if n.TrimZeros && strings.Contains(s, ".") {
		s = strings.TrimSuffix(strings.TrimRight(s, "0"), ".")
		if s == "-0" {
			s = "0"
		}
	}
	return s
}

// SetText replaces the text as [TextField.SetText] does. A Suffix at the end of s is left off, since the field
// writes it apart from the text.
func (n *NumberField) SetText(s string, u *gunim.UI) {
	if unit := strings.TrimSpace(n.Suffix); unit != "" {
		if t := strings.TrimSpace(s); strings.HasSuffix(t, unit) {
			s = strings.TrimSpace(strings.TrimSuffix(t, unit))
		}
	}
	n.TextField.SetText(s, u)
}

func (n *NumberField) step() float64 {
	if n.Increment > 0 {
		return n.Increment
	}
	return 1
}

// nudge moves the value by delta steps and rewrites the text.
func (n *NumberField) nudge(delta float64, u *gunim.UI) {
	if n.clamp(n.value+delta) != n.value {
		u.Cue(gunim.CueTick, n)
	}
	n.commit(n.value+delta, u)
}

// settle holds the value to the bounds and rewrites the text, which is
// what leaving the field or pressing Enter does. A field whose text is
// still the settled value's keeps that value as it is, more places than
// it writes included, and an emptied field goes back to it.
func (n *NumberField) settle(u *gunim.UI) {
	if n.Text() == n.format(n.kept) && n.value == n.kept {
		return
	}
	v, ok := parseNumber(n.Text())
	if !ok {
		n.restore(u)
		return
	}
	n.commit(v, u)
}

// takesBack reports whether Escape takes back what was typed: whether
// the text was changed from the settled value's. A Clearable field
// leaves Escape to clear it.
func (n *NumberField) takesBack() bool {
	return !n.Clearable && (n.Text() != n.format(n.kept) || n.value != n.kept)
}

// restore puts the settled value back, as Escape does to what was
// typed. OnChange hears it where it heard another value on the way.
func (n *NumberField) restore(u *gunim.UI) {
	changed := n.value != n.kept
	n.value = n.kept
	n.SetText(n.format(n.kept), u)
	if changed && n.OnChange != nil {
		send(u, n, n.OnChange(n.kept, u))
	}
}

// snap returns v held to a whole number of steps from Min, and to the
// places the field writes, so a drag lands on values the arrows reach.
func (n *NumberField) snap(v float64) float64 {
	s := n.step()
	v = n.Min + math.Round((v-n.Min)/s)*s
	p := math.Pow(10, float64(max(n.Decimals, 0)))
	return n.clamp(math.Round(v*p) / p)
}

// dragRate returns how far the value moves for a pixel dragged with
// mods held: Shift a tenth as far, Ctrl ten times.
func (n *NumberField) dragRate(mods input.Mods) float64 {
	r := n.DragRate
	if r <= 0 {
		s := n.step()
		r = s / dragPixelsPerStep
		if span := n.Max - n.Min; span > 0 && span/s <= dragLongRange {
			r = max(r, span/dragAcross)
		}
	}
	if mods.Has(input.ModShift) {
		r /= 10
	}
	if mods.Has(input.ModControl) {
		r *= 10
	}
	return r
}

// commit takes v as the value, held to Min and Max and to the places the
// field writes, so the value is the one it shows.
func (n *NumberField) commit(v float64, u *gunim.UI) {
	if !math.IsNaN(v) && !math.IsInf(v, 0) {
		p := math.Pow(10, float64(max(n.Decimals, 0)))
		v = math.Round(v*p) / p
	}
	v = n.clamp(v)
	changed := v != n.value
	n.value, n.kept = v, v
	n.SetText(n.format(v), u)
	if !changed {
		return
	}
	if n.OnChange != nil {
		send(u, n, n.OnChange(v, u))
	}
}

// Handle implements [gunim.Handler]: the keys, the wheel and the drag
// a number wants, with everything else left to the text field
// underneath.
func (n *NumberField) Handle(e input.Event, u *gunim.UI) bool {
	// Keys hears each key before the field uses it, as in a text field,
	// and the text field underneath asks it no more.
	if k, ok := e.(input.KeyPress); ok && n.Keys != nil && !n.Disabled {
		if n.Keys(k, u) {
			return true
		}
		n.keysAsked = true
		defer func() { n.keysAsked = false }()
	}
	if n.handleSteps(e, u) || n.handleDrag(e, u) {
		return true
	}
	switch e.(type) {
	case input.TextInput, input.TextEdit, input.Composing:
		n.typing = true
	case input.FocusLost:
		n.typing = false
	}
	switch e := e.(type) {
	case input.KeyPress:
		if n.Disabled || e.Mods.Has(input.ModControl) || e.Mods.Has(input.ModAlt) {
			break
		}
		switch e.Key {
		case input.KeyUp:
			n.nudge(n.step(), u)
			return true
		case input.KeyDown:
			n.nudge(-n.step(), u)
			return true
		case input.KeyPageUp:
			n.nudge(10*n.step(), u)
			return true
		case input.KeyPageDown:
			n.nudge(-10*n.step(), u)
			return true
		case input.KeyEscape:
			// Escape takes back what was typed. A Clearable field
			// clears instead, as a text field does.
			if !n.takesBack() {
				break
			}
			n.restore(u)
			return true
		case input.KeyEnter:
			n.settle(u)
			// The field's own Handle never sees Enter, so the
			// submission is sent from here, where the node is the one
			// the tree knows.
			// Held down, Enter commits once.
			if n.OnCommit != nil && !e.Repeat {
				send(u, n, n.OnCommit(n.value, u))
			}
			return true
		}
	case input.Scroll:
		// Only while the field has the keyboard, so scrolling a panel
		// leaves every number the pointer passes over as it is. The
		// wheel turned up gives a positive Delta.Y, and turns the value
		// up.
		if n.Disabled || e.Delta.Y == 0 || !u.HasFocus(n) {
			break
		}
		n.nudge(math.Copysign(n.step(), float64(e.Delta.Y)), u)
		return true
	case input.FocusLost:
		n.settle(u)
	}
	return n.TextField.Handle(e, u)
}

// parseNumber reads what was typed, ignoring any suffix and taking a
// comma for a decimal point, as a European keyboard gives.
func parseNumber(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	cut := len(s)
	for i, r := range s {
		if !strings.ContainsRune("0123456789+-.,eE", r) {
			cut = i
			break
		}
	}
	s = strings.TrimSpace(strings.Replace(s[:cut], ",", ".", 1))
	if s == "" {
		return 0, false
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// stepAt returns which stepper p, in the field's space, is over: 0 the upper, 1 the lower, and -1 neither.
func (n *NumberField) stepAt(p geom.Point) int {
	if n.steps == nil || n.stepsW <= 0 || p.X < n.size.W-n.stepsW || p.X > n.size.W || p.Y < 0 ||
		p.Y > n.size.H {
		return -1
	}
	if p.Y < n.size.H/2 {
		return 0
	}
	return 1
}

// handleSteps takes the presses on the steppers, and lights the one under the pointer. A click on one steps the
// value up or down.
func (n *NumberField) handleSteps(e input.Event, u *gunim.UI) bool {
	s := &n.stepper
	light := func(at int) {
		for i, hot := range s.hot {
			if to := anim.OnOff(i == at && !n.Disabled); hot.Target() != to {
				hot.Animate(to, Quick.Get(u.Theme()))
			}
		}
	}
	switch e := e.(type) {
	case input.PointerMove:
		light(n.stepAt(e.Pos))
	case input.PointerLeave:
		light(-1)
	case input.PointerDown:
		at := n.stepAt(e.Pos)
		if at < 0 || n.Disabled || e.Button != input.ButtonPrimary {
			return false
		}
		n.showTip(e, u, n.TextField)
		s.click.Press(e, at)
		s.down = at
		u.Invalidate()
		return true
	case input.PointerUp:
		if s.down < 0 || e.Button != input.ButtonPrimary {
			return false
		}
		s.down = -1
		if at := n.stepAt(e.Pos); s.click.Release(e, at) && !n.Disabled {
			n.nudge([]float64{1, -1}[at]*n.step(), u)
		}
		u.Invalidate()
		return true
	case input.FocusLost:
		s.down = -1
		s.click.Cancel()
	}
	return false
}

// TakesEscape implements [gunim.EscapeTaker]: while Escape calls a drag off, takes back what was typed, or clears the
// text.
func (n *NumberField) TakesEscape(u *gunim.UI) bool {
	return n.drag.moving || n.takesBack() || n.TextField.TakesEscape(u)
}

// handleDrag takes the presses and moves of a drag, and reports whether
// it took e. A press is held back from the text field until it either
// moves past dragSlop, and drags, or is let go where it was, and is
// handed on as the click that puts the caret in.
func (n *NumberField) handleDrag(e input.Event, u *gunim.UI) bool {
	d := &n.drag
	if n.Disabled && d.held {
		n.endDrag(u)
	}
	switch e := e.(type) {
	case input.PointerDown:
		if !n.drags() || e.Button != input.ButtonPrimary || e.Touch || n.overClear(e.Pos) || e.Pos.Y > n.size.H {
			return false
		}
		if d.held {
			// The release of the press before was lost: its drag ends here.
			n.endDrag(u)
		}
		n.showTip(e, u, n.TextField)
		*d = numberDrag{held: true, down: e, last: e.Pos, was: n.value, raw: n.value}
		n.pressed.Animate(1, Quick.Get(u.Theme()))
		n.caretless = true
		u.Invalidate()
		return true
	case input.PointerMove:
		if !d.held {
			return false
		}
		if d.called {
			return true
		}
		if !d.moving {
			dx, dy := e.Pos.X-d.down.Pos.X, e.Pos.Y-d.down.Pos.Y
			if max(abs32(dx), abs32(dy)) < dragSlop {
				return true
			}
			d.moving, d.vertical = true, abs32(dy) > abs32(dx)
		}
		// Up and right raise the value; the screen's y runs down.
		px := e.Pos.X - d.last.X
		if d.vertical {
			px = d.last.Y - e.Pos.Y
		}
		d.last = e.Pos
		d.raw = n.clamp(d.raw + float64(px)*n.dragRate(e.Mods))
		if v := n.snap(d.raw); v != n.value {
			u.Cue(gunim.CueTick, n)
			n.commit(v, u)
		}
		return true
	case input.KeyPress:
		// Escape calls a drag off whatever else is held, as Shift or
		// Ctrl for its speed.
		if e.Key != input.KeyEscape || !d.moving {
			return false
		}
		n.callOff(u)
		return true
	case input.PointerUp:
		if !d.held || e.Button != input.ButtonPrimary {
			return false
		}
		moved, called, was, down := d.moving, d.called, d.was, d.down
		n.letGo(u)
		if called {
			return true
		}
		if moved {
			if n.value != was && n.OnCommit != nil {
				send(u, n, n.OnCommit(n.value, u))
			}
			n.dragEnded(u)
			return true
		}
		if away(e.Pos) {
			// The press was called off, as another button's press took the pointer.
			return true
		}
		// A click: the caret goes in where it landed, to type.
		n.typing = true
		n.TextField.Handle(down, u)
		n.TextField.Handle(e, u)
		return true
	case input.FocusLost:
		// The keyboard went elsewhere mid-drag, as when the window lost
		// it: the drag ends where it got to.
		if d.held {
			n.endDrag(u)
		}
	}
	return false
}

// Overhear implements [gunim.Overhearer]: another press while one is held ends its drag where it got to, as the press
// may take the pointer elsewhere, and the release with it. A side button presses nothing.
func (n *NumberField) Overhear(e input.Event, u *gunim.UI) {
	d, ok := e.(input.PointerDown)
	if ok && n.drag.held && d.Button != input.ButtonBack && d.Button != input.ButtonForward {
		n.endDrag(u)
	}
}

// endDrag ends a drag where it got to, committing the change it made.
func (n *NumberField) endDrag(u *gunim.UI) {
	moved, was := n.drag.moving, n.drag.was
	n.letGo(u)
	if moved && n.value != was && n.OnCommit != nil {
		send(u, n, n.OnCommit(n.value, u))
	}
	if moved {
		n.dragEnded(u)
	}
}

// Layout implements [gunim.Node]: the text field's, ending a drag as the field is disabled.
func (n *NumberField) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	if n.Disabled && n.drag.held {
		n.endDrag(f.UI())
	}
	if n.Disabled {
		n.stepper.down = -1
		n.stepper.click.Cancel()
	}
	n.unit = n.Suffix
	n.steps = nil
	if n.Steppers {
		n.steps = &n.stepper
	}
	return n.TextField.Layout(c, f, kids)
}

// drags reports whether a press on the field would start a drag.
func (n *NumberField) drags() bool { return !n.NoDrag && !n.Disabled && !n.typing }

// callOff puts the value from before the drag back, telling OnChange,
// and leaves the rest of the press doing nothing.
func (n *NumberField) callOff(u *gunim.UI) {
	n.commit(n.drag.was, u)
	n.drag.called = true
	n.drag.moving = false
	n.pressed.Animate(0, Settle.Get(u.Theme()))
	n.dragEnded(u)
	u.Invalidate()
}

// dragEnded tells OnDragEnd a drag is over.
func (n *NumberField) dragEnded(u *gunim.UI) {
	if n.OnDragEnd != nil {
		send(u, n, n.OnDragEnd(n.value, u))
	}
}

// letGo ends a press: the pressed look fades and the caret comes back.
func (n *NumberField) letGo(u *gunim.UI) {
	n.drag = numberDrag{}
	n.caretless = false
	n.pressed.Animate(0, Settle.Get(u.Theme()))
	u.Invalidate()
}

// Cursor implements [gunim.CursorShaper]: an up and down arrow while a
// press would drag the value, and the text field's I-beam once a click
// has put the caret in.
func (n *NumberField) Cursor(p geom.Point) input.Cursor {
	if !n.drag.held && n.stepAt(p) >= 0 {
		return input.CursorArrow
	}
	if n.drag.held || (n.drags() && !n.overClear(p)) {
		return input.CursorResizeV
	}
	return n.TextField.Cursor(p)
}

// Access implements [gunim.Accessible]: a text field that also holds a
// number in a range, so a screen reader can read and set the value.
func (n *NumberField) Access() access.Info {
	info := n.TextField.Access()
	if info.Value != "" {
		info.Value += n.Suffix
	}
	top := n.Max
	if top <= n.Min {
		top = math.MaxFloat64
	}
	info.Range = &access.Range{Min: n.Min, Max: top, Value: n.value, Step: n.step()}
	return n.accessHeld(info)
}

// AccessAct implements [gunim.AccessActor]: a screen reader setting the
// value sets it as Enter would, held to Min and Max.
func (n *NumberField) AccessAct(r access.Request, u *gunim.UI) bool {
	if !r.SetValue || n.Disabled {
		return false
	}
	n.commit(r.Value, u)
	if n.OnCommit != nil {
		send(u, n, n.OnCommit(n.value, u))
	}
	return true
}

package calendar

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/widget"
)

// DateField holds a day. A click, Enter or Space opens a small month under it to pick the day from, and the Up and
// Down keys move the day by one. Its border turns to the accent colour while it has the keyboard. Disabled, it fades
// faint and takes no clicks, keys or focus, and its tooltip says Why.
type DateField struct {
	anim.Group
	// Label names the field for a screen reader, as the label beside it does on screen.
	Label string
	// Disabled fades the field faint, and it then takes no clicks, keys or focus, for a day that cannot be set now.
	Disabled bool
	// Why says why the field is disabled: while Disabled, its tooltip says Why, and a screen reader reads it as the
	// field's description.
	Why string
	// OnChange runs on the UI goroutine when the user picks a day; a non-nil result is sent to the application as the
	// field's intent.
	OnChange func(day time.Time, u *gunim.UI) gunim.Intent

	value time.Time
	popup *gunim.Popup
	focus *anim.Float
	// dim runs from 0 to 1 as Disabled turns on, and laid says the field has been laid out once.
	dim  *anim.Float
	laid bool
	size geom.Size
	// tip shows Why, and over says the pointer is on the field.
	tip  widget.PartTip
	over bool
	// keys follows Space and Enter, which open the calendar.
	keys widget.ActKey
	// text is the day as last laid out, for key.
	text    text.Paragraph
	from    text.Stamp
	textKey textKey
}

// NewDateField returns a field holding day.
func NewDateField(day time.Time) *DateField {
	f := &DateField{value: Day(day), focus: anim.NewFloat(0), dim: anim.NewFloat(0)}
	f.Add(f.focus, f.dim)
	return f
}

// Value returns the day the field holds.
func (f *DateField) Value() time.Time { return f.value }

// SetValue puts day in the field and sends no intent. u may be nil, as before the field is laid out.
func (f *DateField) SetValue(day time.Time, u *gunim.UI) {
	f.value = Day(day)
	if u != nil {
		u.Invalidate()
	}
}

// set puts day in the field as the user picked it.
func (f *DateField) set(day time.Time, u *gunim.UI) {
	f.SetValue(day, u)
	if f.OnChange != nil {
		send(u, f, f.OnChange(f.value, u))
	}
}

// open shows the small month under the field.
func (f *DateField) open(u *gunim.UI) {
	// The calendar opening ends a press by Space, so the gesture opens it once.
	f.keys.Drop()
	if f.popup != nil && f.popup.Open() {
		return
	}
	m := NewMiniMonth(f.value)
	m.OnPick = func(day time.Time, u *gunim.UI) gunim.Intent {
		f.set(day, u)
		f.close(u)
		return nil
	}
	f.popup = u.OpenPopup(f, &fitted{child: widget.NewCard(widget.NewPad(m))}, gunim.PopupOptions{
		Anchor:  geom.Rc(0, 0, f.size.W, f.size.H+4),
		Dismiss: f.close,
	})
	u.Focus(m)
}

// close takes the small month away and gives the field the keyboard back.
func (f *DateField) close(u *gunim.UI) {
	if f.popup != nil {
		f.popup.Close()
		f.popup = nil
		u.Focus(f)
	}
}

// Layout implements [gunim.Node].
func (f *DateField) Layout(c gunim.Constraints, fr gunim.Frame, _ gunim.Children) geom.Size {
	f.size = c.Constrain(geom.Sz(170, widget.FieldHeight.Get(fr.Theme)))
	off := float32(0)
	if f.Disabled {
		off = 1
	}
	if !f.laid {
		f.dim.Jump(off)
	} else if f.dim.Target() != off {
		f.dim.Animate(off, widget.Quick.Get(fr.Theme))
	}
	f.laid = true
	if f.over {
		f.tip.Retext(f.tipText())
	}
	if f.Disabled && f.popup != nil {
		f.popup.Close()
		f.popup = nil
	}
	return f.size
}

// Paint implements [gunim.Node].
func (f *DateField) Paint(p *paint.Painter, fr gunim.Frame, box geom.Size, _ gunim.Children) {
	th := fr.Theme
	defer widget.Faint(p, th, box, f.dim.Value())()
	focus := min(max(f.focus.Value(), 0), 1)
	border := widget.FieldBorder.Get(th)
	if focus > 0.5 || (f.popup != nil && f.popup.Open()) {
		border = widget.Accent.Get(th)
	}
	p.RRectStroke(geom.Rect{Max: box.Point()}, widget.FieldRadius.Get(th), paint.Solid(widget.FieldFill.Get(th)),
		paint.Stroke{Width: 1 + focus, Color: border})
	s := float32(16)
	ic := geom.Rc(box.W-s-8, (box.H-s)/2, s, s)
	pad := widget.FieldPadding.Get(th)
	// The day keeps to one line in the room left of the icon, cut short with an ellipsis.
	if room := ic.Min.X - 6 - pad; room > 0 {
		k := textKey{s: f.value.Format("Mon 2 Jan 2006"), w: room, lines: 1, fontSize: widget.TextSize.Get(th), scale: fr.Scale}
		if f.from.Moved() || k != f.textKey {
			st := fr.TextStyle(k.fontSize)
			st.MaxLines = 1
			f.text = widget.Font.Get(th).Layout(k.s, st, room)
			f.textKey = k
		}
		f.text.Paint(p, geom.Pt(pad, (box.H-f.text.Size.H)/2), widget.Ink.Get(th))
	}
	widget.PaintIcon(p, th, icon.Calendar, ic, widget.PaletteHint.Get(th))
}

// fitted is popup content kept to the room the screen leaves round its anchor: no taller than the larger of the
// room below and the room above.
type fitted struct {
	child gunim.Node
	room  float32
}

// Children implements [gunim.Node].
func (f *fitted) Children() []gunim.Node { return []gunim.Node{f.child} }

// FitPopup implements [gunim.PopupFitter].
func (f *fitted) FitPopup(r driver.Room) {
	f.room = 0
	if room := max(r.Below, r.Above); !math.IsInf(float64(room), 1) {
		f.room = max(room, 1)
	}
}

// Layout implements [gunim.Node].
func (f *fitted) Layout(c gunim.Constraints, _ gunim.Frame, kids gunim.Children) geom.Size {
	if f.room > 0 && (c.Max.H <= 0 || c.Max.H > f.room) {
		c.Max.H = f.room
		c.Min.H = min(c.Min.H, f.room)
	}
	size := kids.At(0).Layout(c)
	kids.At(0).Place(geom.Point{})
	return size
}

// Paint implements [gunim.Node].
func (f *fitted) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	kids.At(0).Paint(p)
}

// Handle implements [gunim.Handler].
func (f *DateField) Handle(e input.Event, u *gunim.UI) bool {
	switch e.(type) {
	case input.PointerEnter:
		f.over = true
	case input.PointerLeave:
		f.over = false
	}
	f.tip.Handle(e, u, f, f.tipText())
	if f.Disabled {
		f.keys.Drop()
	}
	if _, lost := e.(input.FocusLost); f.Disabled && !lost {
		// A click on it reaches nothing round it; a right click passes to a context menu.
		if d, ok := e.(input.PointerDown); ok {
			return d.Button == input.ButtonPrimary
		}
		return false
	}
	switch e := e.(type) {
	case input.FocusGained:
		f.focus.Animate(1, widget.Quick.Get(u.Theme()))
	case input.FocusLost:
		f.keys.Drop()
		f.focus.Animate(0, widget.Quick.Get(u.Theme()))
	case input.WindowFocusLost:
		// The window's keys go with it, and Space held on the field lets go with nothing opening.
		f.keys.Drop()
		return false
	case input.PointerDown:
		if e.Button != input.ButtonPrimary {
			return false
		}
		if f.popup != nil && f.popup.Open() {
			f.close(u)
		} else {
			f.open(u)
		}
		return true
	case input.KeyPress:
		switch e.Key {
		case input.KeyEnter, input.KeyKPEnter, input.KeySpace:
			// Enter opens the calendar as it goes down, and Space as it comes up; held down, either opens it once.
			if act, _ := f.keys.Follow(e, true); act {
				f.open(u)
			}
		case input.KeyUp:
			f.set(AddDays(f.value, -1), u)
		case input.KeyDown:
			f.set(AddDays(f.value, 1), u)
		default:
			return false
		}
		return true
	case input.KeyRelease:
		act, took := f.keys.Follow(e, true)
		if act {
			f.open(u)
		}
		return took
	}
	return false
}

// tipText is what the field's tooltip says: Why while it is disabled, and nothing otherwise.
func (f *DateField) tipText() string {
	if f.Disabled {
		return f.Why
	}
	return ""
}

// Focusable implements [gunim.Focusable].
func (f *DateField) Focusable() bool { return !f.Disabled }

// Cursor implements [gunim.CursorShaper].
func (f *DateField) Cursor(geom.Point) input.Cursor {
	if f.Disabled {
		return input.CursorArrow
	}
	return input.CursorHand
}

// TimeField holds a time of day, typed as 9:30, 0930 or 9. The Up and Down keys move it by Step, and leaving the
// field writes what it holds out in full. A click opens a list of times near it to pick from; the keyboard stays in
// the field, so typing goes on as before and closes the list. Disabled, as a [widget.TextField] is, it fades faint and
// takes no clicks, keys or focus.
type TimeField struct {
	*widget.TextField
	// Increment is how far Up and Down move the time; zero is 15 minutes.
	Increment time.Duration
	// OnChange runs on the UI goroutine when the time changes by the keys, the list, or as the field is left; a
	// non-nil result is sent to the application as the field's intent.
	OnChange func(t time.Duration, u *gunim.UI) gunim.Intent
	// From, when set, makes the list start just after the time it returns, with each time's length from it, as for
	// the end of an event.
	From func() (time.Duration, bool)

	list  *gunim.Popup
	times []time.Duration
}

// listTimes is how many times the list offers, half an hour apart.
const listTimes = 12

// openList opens the list of times under the field: from half an hour after From, or around the time the field
// holds, half an hour apart.
func (f *TimeField) openList(u *gunim.UI) {
	if f.list != nil && f.list.Open() {
		return
	}
	now, ok := f.Value()
	if !ok {
		now = 9 * time.Hour
	}
	from, hasFrom := time.Duration(0), false
	if f.From != nil {
		from, hasFrom = f.From()
	}
	first := (now - time.Hour).Truncate(30 * time.Minute)
	if hasFrom {
		first = from + 30*time.Minute
	}
	f.times = f.times[:0]
	items := make([]widget.MenuItem, 0, listTimes)
	for i := range listTimes {
		t := first + time.Duration(i)*30*time.Minute
		if t < 0 || t >= 24*time.Hour {
			continue
		}
		label := clockOf(t)
		if hasFrom {
			label += "  (" + spanText(t-from) + ")"
		}
		f.times = append(f.times, t)
		items = append(items, widget.MenuItem{Label: label, Checked: t == now})
	}
	m := widget.NewMenu(items)
	m.OnPick = func(i int, u *gunim.UI) gunim.Intent {
		f.closeList()
		if i < len(f.times) {
			f.SetValue(f.times[i], u)
			if f.OnChange != nil {
				send(u, f, f.OnChange(f.times[i], u))
			}
		}
		return nil
	}
	f.list = u.OpenPopup(f, m, gunim.PopupOptions{Anchor: geom.Rc(0, 0, 90, widget.FieldHeight.Get(u.Theme())+2),
		Max: geom.Sz(240, 480), Dismiss: func(*gunim.UI) { f.closeList() }})
}

// closeList takes the list of times away.
func (f *TimeField) closeList() {
	if f.list != nil {
		f.list.Close()
		f.list = nil
	}
}

// spanText says how long d is, such as "1 h 30 min".
func spanText(d time.Duration) string {
	h, m := int(d.Hours()), int(d.Minutes())%60
	switch {
	case h == 0:
		return strconv.Itoa(m) + " min"
	case m == 0:
		return strconv.Itoa(h) + " h"
	}
	return strconv.Itoa(h) + " h " + strconv.Itoa(m) + " min"
}

// NewTimeField returns a field holding the time of day t, as a span from midnight.
func NewTimeField(t time.Duration) *TimeField {
	f := &TimeField{TextField: widget.NewTextField()}
	f.SetText(clockOf(t), nil)
	return f
}

// Value returns the time of day the field holds, and false when what it holds is not one.
func (f *TimeField) Value() (time.Duration, bool) { return ParseClock(f.Text()) }

// SetValue puts the time of day t in the field and sends no intent. u may be nil, as before the field is laid out.
func (f *TimeField) SetValue(t time.Duration, u *gunim.UI) { f.SetText(clockOf(t), u) }

// Layout implements [gunim.Node].
func (f *TimeField) Layout(c gunim.Constraints, fr gunim.Frame, kids gunim.Children) geom.Size {
	// No limit, or a wide one, still gets a field as wide as a time.
	if c.Max.W <= 0 || c.Max.W > 90 {
		c.Max.W = 90
	}
	c.Min.W = min(c.Min.W, c.Max.W)
	return f.TextField.Layout(c, fr, kids)
}

// Handle implements [gunim.Handler].
func (f *TimeField) Handle(e input.Event, u *gunim.UI) bool {
	if _, lost := e.(input.FocusLost); f.Disabled && !lost {
		f.closeList()
		return f.TextField.Handle(e, u)
	}
	step := f.Increment
	if step <= 0 {
		step = 15 * time.Minute
	}
	switch e := e.(type) {
	case input.PointerDown:
		if e.Button == input.ButtonPrimary {
			f.openList(u)
		}
	case input.TextInput:
		f.closeList()
	case input.KeyPress:
		if e.Key == input.KeyEscape && f.list != nil {
			f.closeList()
			return true
		}
		if e.Key == input.KeyTab {
			f.closeList()
		}
		if e.Key == input.KeyDown && e.Mods.Has(input.ModAlt) {
			f.openList(u)
			return true
		}
		by := map[input.Key]time.Duration{input.KeyUp: -step, input.KeyDown: step}[e.Key]
		if by == 0 {
			break
		}
		f.closeList()
		t, ok := f.Value()
		if !ok {
			return true
		}
		t = (t + by + 24*time.Hour) % (24 * time.Hour)
		f.SetValue(t.Truncate(step), u)
		if f.OnChange != nil {
			send(u, f, f.OnChange(t.Truncate(step), u))
		}
		return true
	case input.FocusLost:
		if t, ok := f.Value(); ok {
			f.SetText(clockOf(t), u)
			if f.OnChange != nil {
				send(u, f, f.OnChange(t, u))
			}
		}
	}
	return f.TextField.Handle(e, u)
}

// clockOf writes a time of day as 09:30.
func clockOf(t time.Duration) string {
	return clock(int(t/time.Hour)%24, int(t%time.Hour/time.Minute))
}

// ParseClock reads a time of day written as 9, 930, 0930, 9:30 or 9.30, and reports false for anything else.
func ParseClock(s string) (time.Duration, bool) {
	s = strings.TrimSpace(s)
	h, m, sep := s, "", false
	if i := strings.IndexAny(s, ":."); i >= 0 {
		h, m, sep = s[:i], s[i+1:], true
	} else if len(s) > 2 {
		h, m = s[:len(s)-2], s[len(s)-2:]
	}
	if h == "" || len(h) > 2 || (sep && len(m) != 2) || (m != "" && len(m) != 2) {
		return 0, false
	}
	hh, err := strconv.Atoi(h)
	if err != nil || hh < 0 || hh > 23 {
		return 0, false
	}
	mm := 0
	if m != "" {
		if mm, err = strconv.Atoi(m); err != nil || mm < 0 || mm > 59 {
			return 0, false
		}
	}
	return time.Duration(hh)*time.Hour + time.Duration(mm)*time.Minute, true
}

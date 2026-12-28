package calendar

import (
	"image/color"
	"math"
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
	"github.com/marrasen/gunim/widget"
)

// Sizes of a [MiniMonth]: its heading at the least, its week numbers' column at the least, and its arrows at the most,
// a finger's target.
const (
	miniHeadH     = 36
	miniWeekW     = 26
	miniArrowMost = 48
)

// The tokens of a [MiniMonth]'s marks.
var (
	// MiniCell is the most a [MiniMonth]'s day's cell grows to, as the room allows. A phone sets it larger, for a
	// finger.
	MiniCell = theme.Length("calendar.mini.cell", 34)
	// MiniMark is the dot under each day [MiniMonth.SetMarks] marks, where a theme sets it. Unset, the dot takes
	// [widget.Accent], and the value here is not used. MiniMarkSize is its size.
	MiniMark     = theme.Color("calendar.mini.mark", color.NRGBA{})
	MiniMarkSize = theme.Length("calendar.mini.mark.size", 4)
	// MiniMarked is what a screen reader hears after a marked day's name, such as "Tuesday 22 December 2026,
	// marked". A program names what its marks mean: "changes", "events".
	MiniMarked = theme.Choice("calendar.mini.marked", "marked")
)

// MiniMonth is a small month for picking a day: the month's name with arrows to the months either side, the days
// in weeks with the weeks' numbers, today ringed, and the days From to To marked, such as the week a calendar shows.
// A click picks a day. While it has the keyboard, the arrow keys, Page Up and Page Down move a cursor from day to day,
// as a list's keys move its cursor, and Enter or Space picks the day under it. The arrows to the months either side
// are as large as [widget.ControlHeight], a finger's target under [widget.Touch].
//
// With SetMarks, it puts a dot under each day that has something, such as events or changes, and dims the rest.
type MiniMonth struct {
	anim.Group
	// From and To are the first and last days marked.
	From, To time.Time
	// FirstWeekday is the day weeks start on.
	FirstWeekday time.Weekday
	// OnPick runs on the UI goroutine with a day picked. It may act in the window through u, such as for a field to
	// take the day; a non-nil result is sent to the application as the month's intent.
	OnPick func(day time.Time, u *gunim.UI) gunim.Intent
	// OnTurn runs on the UI goroutine with the first day of the month it turned to, by its arrows, the keys, a screen
	// reader, a pick in another month or SetMarked, such as for a program to fetch that month's marks. A non-nil
	// result is sent to the application as the month's intent.
	OnTurn func(month time.Time, u *gunim.UI) gunim.Intent

	// month is the month showing, which the arrows move without picking anything. cursor is the day the keys
	// stand on, zero for From.
	month  time.Time
	cursor time.Time
	hover  int
	// band is the marked days' band while they lie in one week, gliding from week to week; hot is the light under
	// the pointer, gliding from day to day, and hotIn how much of it shows.
	band  *anim.Rect
	laid  bool
	hot   *anim.Rect
	hotIn *anim.Float
	// slide eases the days in from the side the month came from.
	slide *anim.Float
	// side is a day's cell's side at the last layout, arrow an arrow's box's side, and head the heading's height.
	side, arrow, head float32
	// weekW is the week numbers' column's width at the last layout: wider with larger text, as the numbers grow with
	// the days'.
	weekW float32
	// tap is a press on an arrow or a day, which acts as the pointer lets go.
	tap tap
	// ring runs from 0 to 1 as the month shows that it has the keyboard.
	ring *anim.Float
	// marks says which days have something, from SetMarks, and marksV counts its calls. marked holds what it said
	// of the 42 days showing, from markedAt the first of them, at version markedV.
	marks    func(day time.Time) bool
	marksV   int
	marked   [42]bool
	markedAt time.Time
	markedV  int
	// th is the theme at the last layout, for the words a screen reader hears.
	th *theme.Live
}

// NewMiniMonth returns a small month showing day's month, with day marked, and weeks starting on Monday.
func NewMiniMonth(day time.Time) *MiniMonth {
	m := &MiniMonth{From: Day(day), To: Day(day), FirstWeekday: time.Monday, month: MonthStart(day), hover: -1, arrow: 28,
		head:  miniHeadH,
		slide: anim.NewFloat(0), band: anim.NewRect(geom.Rect{}), hot: anim.NewRect(geom.Rect{}), hotIn: anim.NewFloat(0), ring: anim.NewFloat(0)}
	m.Add(m.slide, m.band, m.hot, m.hotIn, m.ring)
	return m
}

// Month returns the first day of the month showing.
func (m *MiniMonth) Month() time.Time { return m.month }

// SetMarked marks the days from and to, puts the keys' cursor on from, and shows from's month when it is not showing
// already.
func (m *MiniMonth) SetMarked(from, to time.Time, u *gunim.UI) {
	m.From, m.To, m.cursor = Day(from), Day(to), time.Time{}
	if !SameDay(MonthStart(from), m.month) && !SameDay(MonthStart(to), m.month) {
		m.show(MonthStart(from), u)
	}
	u.Invalidate()
}

// SetMarks marks with a dot each day marks reports true for, such as each day that has events, and dims the days it
// reports false for; nil marks none and dims none, as before. The month asks marks about the days it shows, once
// for each month it turns to: call SetMarks again, with the same func, for it to ask again as what it reports
// changes. u may be nil.
func (m *MiniMonth) SetMarks(marks func(day time.Time) bool, u *gunim.UI) {
	m.marks = marks
	m.marksV++
	u.Invalidate()
}

// markedDays returns which of the 42 days showing are marked, asking marks again only for another month or after
// SetMarks.
func (m *MiniMonth) markedDays() *[42]bool {
	first := m.first()
	if m.marks == nil {
		m.marked = [42]bool{}
	} else if m.markedV != m.marksV || !m.markedAt.Equal(first) {
		for i := range 42 {
			m.marked[i] = m.marks(AddDays(first, i))
		}
	}
	m.markedAt, m.markedV = first, m.marksV
	return &m.marked
}

// show turns to the month starting at month, sliding the days in from the side it lies.
func (m *MiniMonth) show(month time.Time, u *gunim.UI) {
	if month.Before(m.month) {
		m.slide.Jump(-1)
	} else if month.After(m.month) {
		m.slide.Jump(1)
	}
	m.slide.Animate(0, widget.Quick.Get(u.Theme()))
	turned := !SameDay(month, m.month)
	m.month = month
	u.Invalidate()
	if turned && m.OnTurn != nil {
		send(u, m, m.OnTurn(month, u))
	}
}

// keyDay returns the day the keys' cursor stands on.
func (m *MiniMonth) keyDay() time.Time {
	if m.cursor.IsZero() {
		return m.From
	}
	return m.cursor
}

// moveTo puts the keys' cursor on day, turning to its month.
func (m *MiniMonth) moveTo(day time.Time, u *gunim.UI) {
	m.cursor = Day(day)
	if !SameDay(MonthStart(day), m.month) {
		m.show(MonthStart(day), u)
	}
	u.Invalidate()
}

func (m *MiniMonth) first() time.Time { return WeekStart(m.month, m.FirstWeekday) }
func (m *MiniMonth) day(i int) time.Time {
	return AddDays(m.first(), i)
}

// cell returns day i's box.
func (m *MiniMonth) cell(i int) geom.Rect {
	s := m.side
	return geom.Rc(m.weeks()+float32(i%7)*s, m.head+22+float32(i/7)*s, s, s)
}

// arrows returns the boxes of the arrows to the month before and after, at the right, and from the left edge on
// when the month is narrower than they are.
func (m *MiniMonth) arrows() (back, next geom.Rect) {
	a := m.arrow
	right := max(m.weeks()+7*m.side, 2*a)
	return geom.Rc(right-2*a, 4, a, a), geom.Rc(right-a, 4, a, a)
}

// Layout implements [gunim.Node]: cells as large as the width and the height allow, up to miniCell. The band over
// the marked days glides to them when they lie in one week.
func (m *MiniMonth) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	m.th = f.Theme
	// The arrows are a control's height, 28 as before unless a theme sets it, as a touch theme does for a finger,
	// and the heading grows to hold them. They stop at miniArrowMost: a control's height grows with the text, and
	// at twice the text, arrows of twice a finger left the month's name a few letters.
	m.arrow = min(max(28, widget.ControlHeight.Get(f.Theme)), miniArrowMost)
	m.head = max(miniHeadH, m.arrow+8)
	side := MiniCell.Get(f.Theme)
	if m.marks != nil {
		// With marks, a cell grows with the text, as far as the room allows, to hold a day's number and the dot
		// under it.
		side = max(side, m.markedSide(f.Theme))
	}
	m.weekW = max(miniWeekW, float32(math.Ceil(float64(widget.Font.Get(f.Theme).Shape("53", weekText(f.Theme)).Advance+10))))
	if c.Max.W > 0 {
		side = min(side, float32(int((c.Max.W-m.weekW)/7)))
	}
	if c.Max.H > 0 {
		side = min(side, float32(int((c.Max.H-m.head-22)/6)))
	}
	side = max(side, 0)
	resized := side != m.side
	m.side = side
	if b, ok := m.oneWeekBand(); ok {
		if !m.laid || resized || m.band.Target().Empty() {
			m.band.Jump(b)
		} else if m.band.Target() != b {
			m.band.Animate(b, widget.Settle.Get(f.Theme))
		}
	} else {
		m.band.Jump(geom.Rect{})
	}
	m.laid = true
	return c.Constrain(geom.Sz(max(m.weekW+7*m.side, 2*m.arrow), m.head+22+6*m.side))
}

// weeks is the week numbers' column's width: miniWeekW before the first layout.
func (m *MiniMonth) weeks() float32 {
	if m.weekW == 0 {
		return miniWeekW
	}
	return m.weekW
}

// weekText is the week numbers' size: a little under the days', and as they do, it grows with the text.
func weekText(th *theme.Live) float32 { return EventText.Get(th) * 11 / 12.5 }

// markedSide is the side a cell needs for a day's number in th with the dot under it, clear of the cell's edge: as
// Paint places them, the number raised by half the dot, and the dot three quarters of its size under it.
func (m *MiniMonth) markedSide(th *theme.Live) float32 {
	n := widget.Font.Get(th).Shape("28", EventText.Get(th))
	return float32(math.Ceil(float64(n.Height() + 2.5*MiniMarkSize.Get(th) + 8)))
}

// oneWeekBand returns the band over the marked days, and false unless they show and lie in one week.
func (m *MiniMonth) oneWeekBand() (geom.Rect, bool) {
	first, last := -1, -1
	for i := range 42 {
		if day := m.day(i); !day.Before(m.From) && !day.After(m.To) {
			if first < 0 {
				first = i
			}
			last = i
		}
	}
	if first < 0 || first/7 != last/7 {
		return geom.Rect{}, false
	}
	return m.bandOf(first, last), true
}

// bandOf returns the band over cells first to last, in one week.
func (m *MiniMonth) bandOf(first, last int) geom.Rect {
	a, b := m.cell(first), m.cell(last)
	return geom.Rect{Min: geom.Pt(a.Min.X+2, a.Min.Y+3), Max: geom.Pt(b.Max.X-2, b.Max.Y-3)}
}

// monthTitle lays out month's name and year in face and st on a line room wide: the whole name where it fits, else the
// short name, which keeps the year, cut short only where that doesn't fit either. It gives the words too.
func monthTitle(face *text.Face, st text.Style, room float32, month time.Time) (string, text.Paragraph) {
	words := month.Format("January 2006")
	title := face.Layout(words, st, room)
	if title.Truncated {
		words = month.Format("Jan 2006")
		title = face.Layout(words, st, room)
	}
	return words, title
}

// Paint implements [gunim.Node].
func (m *MiniMonth) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	th := f.Theme
	// The ring is drawn last, over the rest.
	defer widget.GroupRing(p, geom.Rect{Max: box.Point()}, 0, m.ring.Value(), th)
	ink, faint := widget.Ink.Get(th), widget.PaletteHint.Get(th)
	regular, bold := widget.Font.Get(th), widget.BoldFont.Get(th)
	now := f.Now.In(m.month.Location())
	back, next := m.arrows()
	// The month's name keeps to one line left of the arrows. Where it doesn't fit whole, as with large text on a small
	// screen, the month's short name keeps the year, and only then is it cut short with an ellipsis.
	if room := back.Min.X - 4 - 8; room > 0 {
		st := f.TextStyle(widget.TextSize.Get(th))
		st.MaxLines = 1
		_, title := monthTitle(bold, st, room, m.month)
		title.Paint(p, geom.Pt(8, 4+(m.arrow-title.Size.H)/2), ink)
	}
	// The chevrons keep their size in a larger box.
	in := geom.Uniform(6 + (m.arrow-28)/2)
	widget.PaintIcon(p, th, icon.ChevronLeft, back.Inset(in), ink)
	widget.PaintIcon(p, th, icon.ChevronRight, next.Inset(in), ink)
	size := EventText.Get(th)
	for dd := range 7 {
		n := regular.Shape(m.day(dd).Format("Mon")[:2], size)
		c := m.cell(dd)
		n.Paint(p, geom.Pt(c.Center().X-n.Advance/2, m.head), faint)
	}
	grid := geom.Rc(0, m.head+20, box.W, 6*m.side+4)
	defer p.Layer(paint.LayerOpts{Bounds: grid, Opacity: 1, Clip: true})()
	defer p.Push(paint.Translate(geom.Pt(m.slide.Value()*40, 0)))()
	for w := range 6 {
		_, wk := m.day(w * 7).ISOWeek()
		n := regular.Shape(strconv.Itoa(wk), weekText(th))
		c := m.cell(w * 7)
		n.Paint(p, geom.Pt(m.weeks()-6-n.Advance, c.Center().Y-n.Height()/2), faint)
	}
	// The marked days join into one band along each week.
	marked := hotFill(th)
	if b := m.band.Value(); !b.Empty() {
		p.RRect(b, b.Size().H/2, paint.Solid(marked))
	}
	if h := min(max(m.hotIn.Value(), 0), 1); h > 0.01 {
		hot := widget.WindowButtonHot.Get(th)
		hot.A = uint8(float32(hot.A) * h)
		r := m.hot.Value()
		p.RRect(r, r.Size().H/2, paint.Solid(hot))
	}
	for w := range 6 {
		if !m.band.Target().Empty() {
			break
		}
		first, last := -1, -1
		for dd := range 7 {
			if day := m.day(w*7 + dd); !day.Before(m.From) && !day.After(m.To) {
				if first < 0 {
					first = dd
				}
				last = dd
			}
		}
		if first >= 0 {
			band := m.bandOf(w*7+first, w*7+last)
			p.RRect(band, band.Size().H/2, paint.Solid(marked))
		}
	}
	marks := m.markedDays()
	dot := MiniMark.GetOr(th, widget.Accent.Get(th))
	dotSize := MiniMarkSize.Get(th)
	for i := range 42 {
		day, c := m.day(i), m.cell(i)
		dayInk := ink
		switch {
		case day.Month() != m.month.Month() && m.marks != nil:
			// With marks, the other months' days are fainter than this month's dimmed days, so the month's edge shows.
			dayInk = paint.Faded(faint, 0.55)
		case day.Month() != m.month.Month():
			dayInk = faint
		case m.marks != nil && !marks[i]:
			// With marks, a day of this month without one is dimmed.
			dayInk = faint
		}
		n := regular.Shape(strconv.Itoa(day.Day()), size)
		dayDot := dot
		if SameDay(day, now) {
			// Rounded 13, as before, and in a cell larger than 34 as much more as it grows.
			p.RRect(c.Inset(geom.Uniform(3)), max(13, 13*(m.side-6)/28), paint.Solid(widget.Accent.Get(th)))
			dayInk = widget.ButtonStrongInk.Get(th)
			dayDot = dayInk
		}
		top := c.Center().Y - n.Height()/2
		if marks[i] {
			// The number rises a little to make room for the dot under it.
			top -= dotSize / 2
			below := min(top+n.Height()+dotSize*0.75, c.Max.Y-3-dotSize*1.5)
			p.RRect(geom.Rc(c.Center().X-dotSize/2, below, dotSize, dotSize), dotSize/2, paint.Solid(dayDot))
		}
		n.Paint(p, geom.Pt(c.Center().X-n.Advance/2, top), dayInk)
		if SameDay(day, m.keyDay()) && day.Month() == m.month.Month() {
			// The keys' cursor: a ring round its day while the month shows it has the keyboard.
			widget.FocusRing(p, c.Inset(geom.Uniform(2)), max(13, 13*(m.side-6)/28), m.ring.Value(), th)
		}
	}
}

// at returns the day under pt, or -1.
func (m *MiniMonth) at(pt geom.Point) int {
	for i := range 42 {
		if m.cell(i).Contains(pt) {
			return i
		}
	}
	return -1
}

// lightCell moves the light under the pointer to cell i, gliding from the one before, or fades it for -1.
func (m *MiniMonth) lightCell(i int, u *gunim.UI) {
	th := u.Theme()
	if i >= 0 {
		r := m.cell(i).Inset(geom.Uniform(3))
		if m.hover < 0 || m.hotIn.Target() == 0 {
			m.hot.Jump(r)
		} else {
			m.hot.Animate(r, widget.Quick.Get(th))
		}
		m.hotIn.Animate(1, widget.Quick.Get(th))
	} else {
		m.hotIn.Animate(0, widget.Settle.Get(th))
	}
	m.hover = i
	u.Invalidate()
}

// pick picks day, turning to its month.
func (m *MiniMonth) pick(day time.Time, u *gunim.UI) {
	m.cursor = Day(day)
	if !SameDay(MonthStart(day), m.month) {
		m.show(MonthStart(day), u)
	}
	u.Cue(gunim.CueSelect, m)
	if m.OnPick != nil {
		send(u, m, m.OnPick(day, u))
	}
}

// Handle implements [gunim.Handler].
func (m *MiniMonth) Handle(e input.Event, u *gunim.UI) bool {
	switch e := e.(type) {
	case input.PointerMove:
		if i := m.at(e.Pos); i != m.hover {
			m.lightCell(i, u)
		}
	case input.PointerLeave:
		m.lightCell(-1, u)
	case input.FocusRing:
		to := float32(0)
		if ringShown(e) {
			to = 1
		}
		m.ring.Animate(to, widget.RingFade.Get(u.Theme()))
	case input.FocusLost:
		m.ring.Animate(0, widget.RingFade.Get(u.Theme()))
	case input.PointerDown:
		if e.Button != input.ButtonPrimary {
			return false
		}
		// Each click on an arrow turns a month; a day is picked once, by the first click of a double click.
		back, next := m.arrows()
		switch i := m.at(e.Pos); {
		case back.Contains(e.Pos):
			m.tap.press(back, func() { m.show(m.month.AddDate(0, -1, 0), u) })
		case next.Contains(e.Pos):
			m.tap.press(next, func() { m.show(m.month.AddDate(0, 1, 0), u) })
		case i >= 0 && e.Clicks <= 1:
			day := m.day(i)
			m.tap.press(m.cell(i), func() { m.pick(day, u) })
		}
		return true
	case input.PointerUp:
		return e.Button == input.ButtonPrimary && m.tap.release(e.Pos)
	case input.KeyPress:
		// The keys move the cursor, as a list's do, and Enter or Space picks the day under it.
		by := map[input.Key]int{input.KeyLeft: -1, input.KeyRight: 1, input.KeyUp: -7, input.KeyDown: 7}[e.Key]
		switch {
		case by != 0:
			m.moveTo(AddDays(m.keyDay(), by), u)
		case e.Key == input.KeyPageUp:
			m.moveTo(m.keyDay().AddDate(0, -1, 0), u)
		case e.Key == input.KeyPageDown:
			m.moveTo(m.keyDay().AddDate(0, 1, 0), u)
		case e.Key == input.KeyEnter || e.Key == input.KeyKPEnter || e.Key == input.KeySpace:
			// Held down, the key picks the day once.
			if !e.Repeat {
				m.pick(m.keyDay(), u)
			}
		default:
			return false
		}
		return true
	}
	return false
}

// Focusable implements [gunim.Focusable].
func (m *MiniMonth) Focusable() bool { return true }

// Cursor implements [gunim.CursorShaper].
func (m *MiniMonth) Cursor(pt geom.Point) input.Cursor {
	back, next := m.arrows()
	if m.at(pt) >= 0 || back.Contains(pt) || next.Contains(pt) {
		return input.CursorHand
	}
	return input.CursorArrow
}

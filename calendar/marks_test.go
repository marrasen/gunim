package calendar

import (
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
	"github.com/marrasen/gunim/widget"
)

// dayIndex returns the place of day among the 42 showing, or -1.
func (m *MiniMonth) dayIndex(day time.Time) int {
	i := int(Day(day).Sub(m.first()).Hours()/24 + 0.5)
	if i < 0 || i >= 42 {
		return -1
	}
	return i
}

// paintMini paints m as the window last laid it out, in th, and returns its ops.
func paintMini(m *MiniMonth, th *theme.Live) []paint.Op {
	var p paint.Painter
	m.Paint(&p, gunim.Frame{Scale: 1, Theme: th}, geom.Sz(300, 300), gunim.Children{})
	return p.Ops()
}

// dayInks returns the colour each of the 42 days' numbers is drawn in, and how many dots stand under them.
func dayInks(m *MiniMonth, ops []paint.Op, dotSize float32) (inks [42]color.NRGBA, dots [42]bool) {
	for _, op := range ops {
		switch o := op.(type) {
		case *paint.TextOp:
			if len(o.Glyphs) == 0 {
				continue
			}
			at := o.Transform.Apply(o.Glyphs[0].At)
			for i := range 42 {
				// The glyph's origin lies on its baseline, inside the cell.
				if m.cell(i).Contains(at) {
					inks[i] = o.Color
				}
			}
		case *paint.RRectOp:
			if s := o.Rect.Size(); s.W == dotSize && s.H == dotSize && o.Radius == dotSize/2 {
				for i := range 42 {
					if m.cell(i).Contains(o.Rect.Center()) {
						dots[i] = true
					}
				}
			}
		}
	}
	return inks, dots
}

// A small month puts a dot under each day it is told has something, in the month and in the days of the months either
// side, and dims the days without. It asks about each day once for each month it turns to, and again only after
// SetMarks. Without marks it draws as before.
func TestAMiniMonthMarksTheDaysThatHaveSomething(t *testing.T) {
	m := NewMiniMonth(monday)
	_, run, _ := stage(t, m)
	th := theme.NewLive(theme.Make("test"))
	ink, faint := widget.Ink.Get(th), widget.PaletteHint.Get(th)
	inks, dots := dayInks(m, paintMini(m, th), MiniMarkSize.Get(th))
	for i := range 42 {
		inMonth := m.day(i).Month() == m.month.Month()
		if dots[i] || inMonth && inks[i] != ink || !inMonth && inks[i] != faint {
			t.Fatalf("without marks, day %d is drawn in %v, with a dot %v", i, inks[i], dots[i])
		}
	}

	asked := map[string]int{}
	marks := func(day time.Time) bool {
		asked[day.Format(time.DateOnly)]++
		return day.Day()%5 == 0
	}
	m.SetMarks(marks, nil)
	run(1)
	for range 3 {
		inks, dots = dayInks(m, paintMini(m, th), MiniMarkSize.Get(th))
		_ = m.Access()
	}
	if len(asked) != 42 {
		t.Fatalf("the month asked about %d days, want the 42 it shows", len(asked))
	}
	for day, n := range asked {
		if n != 1 {
			t.Fatalf("the month asked about %s %d times over three paints, want once", day, n)
		}
	}
	marked := 0
	for i := range 42 {
		day := m.day(i)
		want := day.Day()%5 == 0
		wantInk := faint
		if want && day.Month() == m.month.Month() {
			wantInk = ink
		}
		if dots[i] != want || inks[i] != wantInk {
			t.Fatalf("%s is drawn in %v with a dot %v, want %v with a dot %v", day.Format(time.DateOnly), inks[i], dots[i],
				wantInk, want)
		}
		if want {
			marked++
		}
	}
	if marked != 8 {
		t.Fatalf("%d days are marked, want 8: six in September and two in October", marked)
	}

	// Turned to the next month, it asks about the days it shows then.
	m.show(m.month.AddDate(0, 1, 0), nil)
	_, dots = dayInks(m, paintMini(m, th), MiniMarkSize.Get(th))
	if !dots[m.dayIndex(time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC))] || asked["2026-10-20"] != 1 {
		t.Fatal("turned to October, the month did not mark 20 October")
	}
	// SetMarks again asks again.
	m.SetMarks(marks, nil)
	paintMini(m, th)
	if asked["2026-10-20"] != 2 {
		t.Fatalf("after SetMarks, 20 October was asked about %d times, want twice", asked["2026-10-20"])
	}
	m.SetMarks(nil, nil)
	_, dots = dayInks(m, paintMini(m, th), MiniMarkSize.Get(th))
	for i := range 42 {
		if dots[i] {
			t.Fatal("marks taken away, a dot stays")
		}
	}
}

// A screen reader hears a marked day's name with the program's word for what its marks mean.
func TestAScreenReaderHearsAMarkedDay(t *testing.T) {
	m := NewMiniMonth(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC))
	m.SetMarks(func(day time.Time) bool { return day.Day() == 22 }, nil)
	if name := m.Access().Parts[2+m.dayIndex(time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC))].Name; name !=
		"Tuesday 22 December 2026, marked" {
		t.Fatalf("before it is laid out, 22 December reads %q", name)
	}
	m.th = theme.NewLive(theme.Make("words", theme.Set(MiniMarked, "changes")))
	info := m.Access()
	for i, part := range info.Parts[2:] {
		day := m.day(i)
		want := day.Format("Monday 2 January 2006")
		if day.Day() == 22 {
			want += ", changes"
		}
		if part.Name != want {
			t.Fatalf("%s reads %q, want %q", day.Format(time.DateOnly), part.Name, want)
		}
	}
	if !strings.Contains(info.Parts[2+m.dayIndex(time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC))].Name, "22 December") {
		t.Fatal("22 December is not where it should be")
	}
}

// A theme for a phone grows the days' cells as far as it says, for a finger.
func TestAMiniMonthsCellsGrowAsFarAsTheThemeSays(t *testing.T) {
	for _, c := range []struct {
		cell, want float32
	}{{0, 34}, {48, 48}, {80, 55}} {
		m := NewMiniMonth(monday)
		th := theme.Make("plain")
		if c.cell > 0 {
			th = theme.Make("phone", theme.Set(MiniCell, c.cell))
		}
		m.Layout(gunim.Loose(geom.Sz(412, 900)), gunim.Frame{Scale: 1, Theme: theme.NewLive(th)}, gunim.Children{})
		if m.side != c.want {
			t.Errorf("with cells of %v, a month 412 wide has cells %v, want %v", c.cell, m.side, c.want)
		}
	}
}

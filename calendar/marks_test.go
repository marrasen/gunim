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
		// This month's days marked in ink and the rest dimmed; the other months' days fainter still, so the month's
		// edge shows.
		wantInk := faint
		switch {
		case day.Month() != m.month.Month():
			wantInk = paint.Faded(faint, 0.55)
		case want:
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

// Today's fill is rounded 13 in cells of 34 and smaller, as before marks, and rounder in larger cells; and with marks
// at large text a cell grows, as far as the room allows, for the dot to stand clear of the number and of the cell's
// edge.
func TestAMiniMonthsMarksHaveRoomAtLargeText(t *testing.T) {
	for _, c := range []struct {
		width, scale float32
		marks        bool
		wantSide     float32
	}{
		{412, 1, false, 34}, {412, 2, false, 34}, {222, 1, true, 28}, {412, 1.5, true, 0}, {412, 2, true, 0},
	} {
		th := theme.NewLive(theme.ScaleText(theme.Make("plain"), c.scale))
		m := NewMiniMonth(monday)
		if c.marks {
			m.SetMarks(func(time.Time) bool { return true }, nil)
		}
		m.Layout(gunim.Loose(geom.Sz(c.width, 900)), gunim.Frame{Scale: 1, Theme: th}, gunim.Children{})
		want := c.wantSide
		if want == 0 {
			want = max(34, m.markedSide(th))
		}
		if m.side != want {
			t.Errorf("%v wide at %v× text, marks %v: cells of %v, want %v", c.width, c.scale, c.marks, m.side, want)
			continue
		}
		var p paint.Painter
		m.Paint(&p, gunim.Frame{Scale: 1, Theme: th, Now: monday.Add(12 * time.Hour)}, geom.Sz(c.width, 400), gunim.Children{})
		ops := p.Ops()
		wantRadius := max(13, 13*(m.side-6)/28)
		today := false
		for _, op := range ops {
			if r, ok := op.(*paint.RRectOp); ok && r.Rect.Size().W == m.side-6 && r.Radius == wantRadius {
				today = true
			}
		}
		if !today || m.side <= 34 && wantRadius != 13 {
			t.Errorf("in cells of %v, today's fill is not rounded %v", m.side, wantRadius)
		}
		size := MiniMarkSize.Get(th)
		for _, op := range ops {
			r, ok := op.(*paint.RRectOp)
			if !ok {
				continue
			}
			if s := r.Rect.Size(); s.W == size && s.H == size && r.Radius == size/2 {
				// A dot: clear of the cell's edge, 3 in, as today's fill is.
				i := -1
				for j := range 42 {
					if m.cell(j).Contains(r.Rect.Center()) {
						i = j
					}
				}
				if i < 0 || r.Rect.Max.Y > m.cell(i).Max.Y-3+0.01 {
					t.Errorf("at %v× text a dot stands at %v, past its cell %v", c.scale, r.Rect, m.cell(i))
				}
			}
		}
		for _, op := range ops {
			txt, ok := op.(*paint.TextOp)
			if !ok || len(txt.Glyphs) == 0 || !c.marks {
				continue
			}
			at := txt.Transform.Apply(txt.Glyphs[0].At)
			for j := range 42 {
				// The number's baseline stands above its dot.
				if cell := m.cell(j); cell.Contains(at) && at.Y > cell.Center().Y+cell.Size().H/2-3-size*1.75+0.01 {
					t.Errorf("at %v× text the number of day %d stands on %.1f, into its dot", c.scale, j, at.Y)
				}
			}
		}
	}
}

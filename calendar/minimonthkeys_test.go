package calendar

import (
	"slices"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/theme"
	"github.com/marrasen/gunim/widget"
)

// The keys move a small month's cursor without picking, as a list's do, also into the next month, which it tells;
// Enter or Space picks the day under the cursor, and a screen reader hears that day as the active one.
func TestASmallMonthsKeysMoveAndEnterPicks(t *testing.T) {
	m := NewMiniMonth(monday)
	var turned []time.Time
	m.OnPick = func(day time.Time, _ *gunim.UI) gunim.Intent { return picked{day} }
	m.OnTurn = func(month time.Time, _ *gunim.UI) gunim.Intent { turned = append(turned, month); return nil }
	w, run, sent := stage(t, &frame{child: m, size: geom.Sz(300, 300)})
	w.Input(input.KeyPress{Key: input.KeyTab})
	run(1)
	for _, k := range []input.Key{input.KeyRight, input.KeyRight, input.KeyRight, input.KeyDown} {
		w.Input(input.KeyPress{Key: k})
	}
	run(1)
	if got := sent(); len(got) != 0 {
		t.Fatalf("the arrow keys picked %v", got)
	}
	// Monday 28 September, three days on and a week down: Saturday 8 October, in the next month.
	want := time.Date(2026, 10, 8, 0, 0, 0, 0, time.UTC)
	if !SameDay(m.keyDay(), want) || !SameDay(m.Month(), MonthStart(want)) {
		t.Fatalf("the cursor is on %v in %v, want %v", m.keyDay(), m.Month(), want)
	}
	if !slices.EqualFunc(turned, []time.Time{MonthStart(want)}, SameDay) {
		t.Fatalf("the month told turns %v", turned)
	}
	// Active counts from 1.
	if info := m.Access(); info.Active < 1 || info.Parts[info.Active-1].Name != want.Format("Monday 2 January 2006") {
		t.Fatalf("a screen reader hears the active day as part %d of %+v", info.Active, info.Parts)
	}
	if !SameDay(m.From, monday) {
		t.Fatalf("the keys marked %v", m.From)
	}
	w.Input(input.KeyPress{Key: input.KeySpace})
	run(1)
	if got := sent(); len(got) != 1 || got[0] != (picked{want}) {
		t.Fatalf("Space sent %v, want %v picked", got, want)
	}
	w.Input(input.KeyPress{Key: input.KeyEnter, Repeat: true})
	run(1)
	if got := sent(); len(got) != 0 {
		t.Fatalf("Enter held down picked again: %v", got)
	}
}

// The arrows tell the month they turn to; a turn to the month showing tells nothing.
func TestASmallMonthsArrowsTellTheTurn(t *testing.T) {
	m := NewMiniMonth(monday)
	var turned []time.Time
	m.OnTurn = func(month time.Time, _ *gunim.UI) gunim.Intent { turned = append(turned, month); return nil }
	w, run, _ := stage(t, &frame{child: m, size: geom.Sz(300, 300)})
	back, next := m.arrows()
	click(w, run, next.Center())
	click(w, run, next.Center())
	click(w, run, back.Center())
	m.SetMarked(time.Date(2026, 10, 5, 0, 0, 0, 0, time.UTC), time.Date(2026, 10, 5, 0, 0, 0, 0, time.UTC), nil)
	want := []time.Time{MonthStart(monday).AddDate(0, 1, 0), MonthStart(monday).AddDate(0, 2, 0), MonthStart(monday).AddDate(0, 1, 0)}
	if !slices.EqualFunc(turned, want, SameDay) {
		t.Fatalf("the arrows told %v, want %v", turned, want)
	}
}

// The arrows are a control's height: 28 as before by default, so the heading stays as it was, and 48 under the touch
// theme, a finger's target, with the heading grown to hold them; and no larger, also at twice the text.
func TestASmallMonthsArrowsTakeAFingerUnderTouch(t *testing.T) {
	for _, c := range []struct {
		name       string
		th         theme.Theme
		arrow, top float32
	}{
		{"plain", theme.Make("plain"), 28, miniHeadH + 22},
		{"touch", widget.Light().With(widget.Touch()...), 48, 48 + 8 + 22},
		// A control's height grows with the text; the arrows stop at a finger's, so the month's name keeps its room.
		{"touch-text200", theme.ScaleText(widget.Light().With(widget.Touch()...), 2), 48, 48 + 8 + 22},
		{"plain-text200", theme.ScaleText(theme.Make("plain"), 2), 48, 48 + 8 + 22},
	} {
		m := NewMiniMonth(monday)
		m.Layout(gunim.Loose(geom.Sz(412, 900)), gunim.Frame{Scale: 1, Theme: theme.NewLive(c.th)}, gunim.Children{})
		back, next := m.arrows()
		if back.Size() != geom.Sz(c.arrow, c.arrow) || next.Size() != back.Size() || back.Max.X > next.Min.X {
			t.Errorf("%s: the arrows are %v and %v, want %v square side by side", c.name, back, next, c.arrow)
		}
		if got := m.cell(0).Min.Y; got != c.top {
			t.Errorf("%s: the first week starts at %v, want %v", c.name, got, c.top)
		}
	}
}

// The month's name shows whole where it fits beside the arrows. Where it doesn't, as at twice the text on a small
// phone, the short name shows with its year, not a name cut off before the year.
func TestASmallMonthsNameKeepsItsYear(t *testing.T) {
	december := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	// A phone's touch theme, with cells of a finger's target that fill its page.
	phone := widget.Light().With(append(widget.Touch(), theme.Set(MiniCell, 48))...)
	for _, c := range []struct {
		name  string
		th    theme.Theme
		wide  float32
		words string
	}{
		{"touch", phone, 372, "December 2026"},
		{"touch-text200", theme.ScaleText(phone, 2), 320, "Dec 2026"},
	} {
		m := NewMiniMonth(december)
		f := gunim.Frame{Scale: 1, Theme: theme.NewLive(c.th)}
		// As wide as a phone's page gives it.
		m.Layout(gunim.Constraints{Min: geom.Sz(c.wide, 0), Max: geom.Sz(c.wide, 900)}, f, gunim.Children{})
		back, _ := m.arrows()
		st := f.TextStyle(widget.TextSize.Get(f.Theme))
		st.MaxLines = 1
		words, title := monthTitle(widget.BoldFont.Get(f.Theme), st, back.Min.X-4-8, m.Month())
		if words != c.words || title.Truncated {
			t.Errorf("%s: the month says %q, cut %v, want %q whole", c.name, words, title.Truncated, c.words)
		}
	}
}

// The week numbers grow with the text, as the days do, and their column widens to hold them: at twice the text they
// were left at 11 points beside days of 25.
func TestASmallMonthsWeekNumbersGrowWithTheText(t *testing.T) {
	phone := widget.Light().With(append(widget.Touch(), theme.Set(MiniCell, 48))...)
	cols, sizes := make([]float32, 0, 2), make([]float32, 0, 2)
	for _, th := range []theme.Theme{phone, theme.ScaleText(phone, 2)} {
		m := NewMiniMonth(monday)
		live := theme.NewLive(th)
		m.Layout(gunim.Constraints{Min: geom.Sz(372, 0), Max: geom.Sz(372, 900)}, gunim.Frame{Scale: 1, Theme: live}, gunim.Children{})
		if got := m.cell(0).Min.X; got != m.weekW {
			t.Fatalf("the first day starts at %v, not after the week numbers' %v", got, m.weekW)
		}
		if last := m.cell(41); last.Max.X > 372 {
			t.Fatalf("the last day ends at %v, past the month's 372", last.Max.X)
		}
		cols, sizes = append(cols, m.weekW), append(sizes, weekText(live))
	}
	if cols[0] != miniWeekW || cols[1] <= cols[0] || sizes[1] < 1.9*sizes[0] {
		t.Errorf("the week numbers' column is %v and their size %v, at 100%% and 200%% text", cols, sizes)
	}
}

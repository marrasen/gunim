package calendar

import (
	"image/color"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/theme"
	"github.com/marrasen/gunim/widget"
)

// markThemes are the themes gunim ships, with the calendar's own tokens, for a phone: the Touch overlay and cells
// of 48.
func markThemes() []struct {
	name string
	th   theme.Theme
} {
	c := gunim.ContrastColors{Window: color.NRGBA{A: 0xff}, WindowText: color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		Highlight: color.NRGBA{R: 0x8e, G: 0xe3, B: 0xf0, A: 0xff}, HighlightText: color.NRGBA{R: 0x26, G: 0x3b, B: 0x50, A: 0xff}}
	phone := append(widget.Touch(), theme.Set(MiniCell, 48))
	light := widget.Light().With(Light...).With(phone...)
	return []struct {
		name string
		th   theme.Theme
	}{
		{"dark", widget.Dark().With(phone...)},
		{"light", light},
		{"contrast", widget.ForLook(widget.Dark(), gunim.SystemLook{TextScale: 1, Contrast: &c}).With(Contrast(c)...).
			With(phone...)},
		{"light-text200", theme.ScaleText(light, 2)},
		// The default cells, as a desktop's, with the text larger.
		{"light-cell34-text150", theme.ScaleText(widget.Light().With(Light...), 1.5)},
		{"light-cell34-text200", theme.ScaleText(widget.Light().With(Light...), 2)},
	}
}

// The real renderer draws a dot under each marked day, in the accent, and the days without dimmed.
func TestAMiniMonthDrawsItsMarks(t *testing.T) {
	for _, c := range markThemes() {
		t.Run(c.name, func(t *testing.T) {
			day := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
			m := NewMiniMonth(day)
			m.SetMarks(func(d time.Time) bool { return d.Day()%3 == 1 || d.Day() == 22 }, nil)
			w := gunimtest.NewWith(t, gunim.WindowOptions{Size: geom.Sz(440, 480), Root: widget.NewSurface(), Theme: c.th})
			gunim.RegisterView(w, "v", func(struct{}) gunim.Node { return widget.NewPad(m) }, nil)
			if err := w.Client().Mount(gunim.Root, "v", "v", nil); err != nil {
				t.Fatal(err)
			}
			w.TimeByFrames(true)
			for range 30 {
				w.Frame(time.Second / 60)
			}
			img := gunimtest.Pixels(t, w)
			if dir := os.Getenv("GUNIM_SHOTS"); dir != "" {
				gunimtest.WritePNG(t, filepath.Join(dir, "marks-"+c.name+".png"), img)
			}
			live := theme.NewLive(c.th)
			if want := max(MiniCell.Get(live), m.markedSide(live)); m.side != want {
				t.Errorf("the cells are %v, want %v", m.side, want)
			}
			// 22 December's dot, in the month laid in the pad.
			pad := widget.Margin.Get(live)
			cell := m.cell(m.dayIndex(day)).Add(geom.Pt(pad.Left, pad.Top))
			want := MiniMark.GetOr(live, widget.Accent.Get(live))
			found := false
			for y := int(cell.Center().Y); y < int(cell.Max.Y); y++ {
				if near(img.At(int(cell.Center().X), y), want, 40) {
					found = true
				}
			}
			if !found {
				t.Errorf("no dot in %v under 22 December", want)
			}
		})
	}
}

// near reports whether a and b differ by no more than by in each channel.
func near(a, b color.Color, by int) bool {
	r1, g1, b1, _ := a.RGBA()
	r2, g2, b2, _ := b.RGBA()
	d := func(x, y uint32) int { return max(int(x>>8)-int(y>>8), int(y>>8)-int(x>>8)) }
	return d(r1, r2) <= by && d(g1, g2) <= by && d(b1, b2) <= by
}

package widget

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/theme"
)

// The real renderer draws labels with marks at 100% and 200% text, light and dark: a text over several lines, the
// same cut at two lines with "…", text from right to left, capitals, and an accent and a ligature, each with the
// letters a search for them matched in the mark's colour. With GUNIM_SHOTS set, it writes the pictures there.
func TestTextMarkPictures(t *testing.T) {
	long := "Seed trays, seedlings and the seed potatoes go in the shed until the frost is gone; sow the seeds of " +
		"the beans in May."
	hebrew := "Seeds · זרעים · seeds"
	accent := "Cafe\u0301 -> seed swap"
	for _, scale := range []float32{1, 2} {
		for _, dark := range []bool{false, true} {
			base, name := Light(), "light"
			if dark {
				base, name = Dark(), "dark"
			}
			th := theme.ScaleText(base.With(Touch()...), scale)
			name = fmt.Sprintf("textmark-%d-%s.png", int(scale*100), name)
			t.Run(name, func(t *testing.T) {
				var rows []gunim.Node
				add := func(caption string, l *Label) {
					c := NewLabel(caption)
					c.Color, c.Size = CaptionInk, CaptionSize
					rows = append(rows, NewPad(Column(c, l)))
				}
				l := NewLabel(long)
				l.Marks = matches(long, "seed")
				add("Several lines", l)
				l = NewLabel(long)
				l.MaxLines, l.Marks = 2, matches(long, "seed")
				add("Cut at two lines", l)
				l = NewLabel(hebrew)
				at := strings.Index(hebrew, "זרעים")
				l.Marks = []TextMark{{Start: at, End: at + len("זרעים")}}
				add("Right to left", l)
				l = NewLabel("Straße seeds")
				l.Upper, l.Marks = true, []TextMark{{Start: 4, End: 6}, {Start: 8, End: 13}}
				add("Capitals", l)
				l = NewLabel(accent)
				at = strings.Index(accent, "e\u0301")
				l.Marks = []TextMark{{Start: at, End: at + 1}, {Start: at + 4, End: at + 5}}
				add("An accent and a ligature", l)
				g := &grab{child: Column(rows...)}
				w := gunimtest.NewWith(t, gunim.WindowOptions{Size: geom.Sz(360, 520*scale), Root: NewSurface(), Theme: th})
				gunim.RegisterView(w, "page", func(struct{}) gunim.Node { return g }, nil)
				if err := w.Client().Mount(gunim.Root, "page", "page", struct{}{}); err != nil {
					t.Fatal(err)
				}
				w.TimeByFrames(true)
				for range 3 {
					w.Frame(time.Second / 60)
				}
				phoneShot(t, name, gunimtest.Pixels(t, w))
			})
		}
	}
}

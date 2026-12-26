package widget

import (
	"fmt"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/theme"
)

// stickyHeading is a header as a program might make one: a caption in its quiet ink, padded.
func stickyHeading(s string) gunim.Node {
	l := NewLabel(s)
	l.Size, l.Color = CaptionSize, CaptionInk
	b := NewBox(l)
	b.Padding = theme.Fixed(geom.Insets{Left: 16, Right: 16, Top: 12, Bottom: 8})
	return b
}

// The real renderer draws a header held at the top of a grid and of a list over what scrolls under it, on the
// window's ground, in every theme.
func TestStickyHeadersDrawOverWhatScrollsUnderThem(t *testing.T) {
	days := []string{"Today", "Yesterday", "Monday", "Sunday", "Saturday", "Friday", "Thursday", "Last week"}
	for _, c := range shotThemes() {
		t.Run(c.name, func(t *testing.T) {
			g := NewTileGrid(geom.Sz(128, 128))
			g.Tile = func(i int) gunim.Node { return &photo{i} }
			g.Header = func(k int) gunim.Node { return stickyHeading(days[k%len(days)]) }
			g.HeaderHeight = 44
			g.StickyHeaders = true
			g.SetLen(200, nil)
			g.SetGroups([]int{0, 9, 21, 30, 44, 60, 75, 90}, nil)
			w, _, run := stageShot(t, g, geom.Sz(412, 915), c.th)
			// Scrolled so the tiles of the second group pass under its header.
			w.Input(input.Scroll{Pos: geom.Pt(200, 400), Delta: geom.Pt(0, -(g.lay.headerY(1) + 150))})
			run(60)
			img := gunimtest.Pixels(t, w)
			phoneShot(t, "sticky-grid-"+c.name+".png", img)
			live := theme.NewLive(c.th)
			if g.stuck == nil {
				t.Fatal("no header is held")
			}
			if got := img.At(400, int(g.stuckY+g.lay.head)-3); !colourNear(got, stickyFill(live), 6) {
				t.Errorf("the ground under the held header is %v, want %v", got, stickyFill(live))
			}

			l := NewVirtualList(func(k Key) gunim.Node {
				var d, i int
				if _, err := fmt.Sscanf(string(k), "h%d", &d); err == nil {
					return stickyHeading(days[d%len(days)])
				}
				if _, err := fmt.Sscanf(string(k), "r%d-%d", &d, &i); err != nil {
					t.Errorf("a row's key %q: %v", k, err)
				}
				name := NewLabel(fmt.Sprintf("Scan %d.png", d*10+i))
				when := NewLabel(fmt.Sprintf("%d.%d MB", i+1, (d+i)%10))
				when.Size, when.Color = CaptionSize, CaptionInk
				return NewPad(Column(name, when))
			})
			l.Sticky = isHead
			l.SetKeys(stickyKeys(8, 6), nil)
			lw, _, lrun := stageShot(t, l, geom.Sz(412, 915), c.th)
			lw.Input(input.Scroll{Pos: geom.Pt(200, 400), Delta: geom.Pt(0, -600)})
			lrun(60)
			phoneShot(t, "sticky-list-"+c.name+".png", gunimtest.Pixels(t, lw))
			if l.pinned == nil {
				t.Fatal("the list holds no header")
			}
		})
	}
}

package widget

import (
	"image/color"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// photoTile stands in for a photo: a ground of its own colour with a lighter sky over it.
type photoTile struct{ i int }

func (t *photoTile) Layout(c gunim.Constraints, _ gunim.Frame, _ gunim.Children) geom.Size {
	return c.Max
}

func (t *photoTile) Paint(p *paint.Painter, _ gunim.Frame, box geom.Size, _ gunim.Children) {
	hues := []color.NRGBA{{R: 0x5b, G: 0x7f, B: 0x4a, A: 0xff}, {R: 0x3e, G: 0x6c, B: 0x9a, A: 0xff},
		{R: 0xa8, G: 0x6b, B: 0x3c, A: 0xff}, {R: 0x7a, G: 0x5a, B: 0x8c, A: 0xff}, {R: 0x4c, G: 0x8a, B: 0x86, A: 0xff},
		{R: 0x9c, G: 0x8a, B: 0x48, A: 0xff}, {R: 0x8c, G: 0x4e, B: 0x5a, A: 0xff}}
	ground := hues[(t.i*5+t.i/3)%len(hues)]
	sky := color.NRGBA{R: ground.R/2 + 0x70, G: ground.G/2 + 0x70, B: ground.B/2 + 0x78, A: 0xff}
	p.RRect(geom.Rect{Max: box.Point()}, 0, paint.Solid(ground))
	p.RRect(geom.Rc(0, 0, box.W, box.H*float32(40+t.i%3*10)/100), 0, paint.Solid(sky))
}

// dateHeader is a group's header: the day its photos were taken.
func dateHeader(k int) gunim.Node {
	days := []string{"Today", "Yesterday", "Monday 21 December", "Sunday 20 December", "Friday 18 December"}
	l := NewLabel(days[k%len(days)])
	return NewPad(l)
}

// The real renderer draws a phone's photo page four to a line, edge to edge but for a 2 px gap, under the day each
// group was taken, light and dark, and turned on its side, six to a line. With GUNIM_SHOTS set, it writes the
// pictures there.
func TestTilePerRowPictures(t *testing.T) {
	for _, c := range []struct {
		name   string
		th     theme.Theme
		size   geom.Size
		perRow int
	}{
		{"photos-light.png", Light().With(Touch()...), geom.Sz(360, 640), 4},
		{"photos-dark.png", Dark().With(Touch()...), geom.Sz(360, 640), 4},
		{"photos-turned-dark.png", Dark().With(Touch()...), geom.Sz(640, 360), 6},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := photoGrid(400, theme.Fixed[float32](2), theme.Fixed[float32](0))
			g.PerRow = c.perRow
			g.Tile = func(i int) gunim.Node { return &photoTile{i} }
			g.Header, g.HeaderHeight, g.StickyHeaders = dateHeader, 44, true
			g.groups, g.regroup = []int{0, 7, 19, 30, 52}, true
			root := &grab{child: g}
			w := gunimtest.NewWith(t, gunim.WindowOptions{Size: c.size, Root: NewSurface(), Theme: c.th})
			gunim.RegisterView(w, "page", func(struct{}) gunim.Node { return root }, nil)
			if err := w.Client().Mount(gunim.Root, "page", "page", struct{}{}); err != nil {
				t.Fatal(err)
			}
			w.TimeByFrames(true)
			for range 30 {
				w.Frame(time.Second / 60)
			}
			// Scrolled a little, the first day's header held at the top over its photos.
			g.jumpToY(120)
			root.ui.Invalidate()
			for range 30 {
				w.Frame(time.Second / 60)
			}
			phoneShot(t, c.name, gunimtest.Pixels(t, w))
		})
	}
}

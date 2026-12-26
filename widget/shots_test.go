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

// photo is a tile that draws a made-up picture: a gradient of two colours chosen by its place.
type photo struct{ i int }

func (*photo) Layout(c gunim.Constraints, _ gunim.Frame, _ gunim.Children) geom.Size { return c.Max }

func (ph *photo) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	hues := []color.NRGBA{
		{R: 0x2e, G: 0x6b, B: 0x8f, A: 0xff}, {R: 0xe0, G: 0xa4, B: 0x58, A: 0xff}, {R: 0x5c, G: 0x8a, B: 0x4f, A: 0xff},
		{R: 0xb8, G: 0x5c, B: 0x6e, A: 0xff}, {R: 0xf2, G: 0xe8, B: 0xd5, A: 0xff}, {R: 0x3b, G: 0x3f, B: 0x58, A: 0xff},
	}
	a, b := hues[ph.i%len(hues)], hues[(ph.i*7+3)%len(hues)]
	p.RRect(geom.Rect{Max: box.Point()}, TileRadius.Get(f.Theme), paint.Fill{Gradient: &paint.Gradient{
		From: geom.Pt(0, 0), To: geom.Pt(box.W, box.H), Start: a, End: b}})
}

// shotThemes are the themes gunim ships, and the light one with the text twice its size.
func shotThemes() []struct {
	name string
	th   theme.Theme
} {
	return []struct {
		name string
		th   theme.Theme
	}{
		{"dark", Dark().With(Touch()...)},
		{"light", Light().With(Touch()...)},
		{"contrast", contrastThemes()["Night sky"].With(Touch()...)},
		{"light-text200", theme.ScaleText(Light().With(Touch()...), 2)},
	}
}

// stageShot mounts root in a window of size in th, with its time kept by frames, and returns its UI.
func stageShot(t *testing.T, root gunim.Node, size geom.Size, th theme.Theme) (*gunim.Window, *grab, func(int)) {
	t.Helper()
	w := gunimtest.NewWith(t, gunim.WindowOptions{Size: size, Root: NewSurface(), Theme: th})
	g := &grab{child: root}
	gunim.RegisterView(w, "shot", func(struct{}) gunim.Node { return g }, nil)
	if err := w.Client().Mount(gunim.Root, "shot", "shot", struct{}{}); err != nil {
		t.Fatal(err)
	}
	w.TimeByFrames(true)
	run := func(n int) {
		for range n {
			w.Frame(time.Second / 60)
		}
	}
	run(2)
	return w, g, run
}

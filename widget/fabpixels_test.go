package widget

import (
	"fmt"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/theme"
)

// The real renderer draws the button at rest, shrunk and open, over a page of notes, in light, dark and a contrast
// theme, with the text twice its size, and in a desktop's wide window.
func TestFloatingButtonPictures(t *testing.T) {
	for _, c := range []struct {
		name   string
		th     theme.Theme
		size   geom.Size
		open   bool
		shrunk bool
	}{
		{"fab-light.png", Light().With(Touch()...), geom.Sz(412, 640), false, false},
		{"fab-open-light.png", Light().With(Touch()...), geom.Sz(412, 640), true, false},
		{"fab-open-dark.png", Dark().With(Touch()...), geom.Sz(412, 640), true, false},
		{"fab-shrunk-dark.png", Dark().With(Touch()...), geom.Sz(412, 640), false, true},
		{"fab-open-large-light.png", theme.ScaleText(Light().With(Touch()...), 2), geom.Sz(412, 640), true, false},
		{"fab-open-contrast.png", ForLook(Dark(), gunim.SystemLook{TextScale: 1, Contrast: &blackContrast}).With(Touch()...),
			geom.Sz(412, 640), true, false},
		{"fab-desktop.png", Light(), geom.Sz(1000, 560), true, false},
		{"fab-sideways-large-dark.png", theme.ScaleText(Dark().With(Touch()...), 2), geom.Sz(800, 360), true, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			rows := make([]gunim.Node, 0, 30)
			for i := range 30 {
				rows = append(rows, NewLabel(fmt.Sprintf("Field note %d", i+1)))
			}
			b := NewFloatingButton(icon.Plus, "New")
			b.SetMore(fabMore(), nil)
			if c.shrunk {
				b.Shrinks(&fixedOffset{v: 100})
			}
			g := &grab{child: NewOverlay(NewScroll(NewPad(Column(rows...)))).Add(b, Align{}, geom.Point{})}
			w := gunimtest.NewWith(t, gunim.WindowOptions{Size: c.size, Root: NewSurface(), Theme: c.th})
			gunim.RegisterView(w, "page", func(struct{}) gunim.Node { return g }, nil)
			if err := w.Client().Mount(gunim.Root, "page", "page", struct{}{}); err != nil {
				t.Fatal(err)
			}
			w.TimeByFrames(true)
			run := func(n int) {
				for range n {
					w.Frame(time.Second / 60)
				}
			}
			run(3)
			if c.open {
				b.SetOpen(true, g.ui)
			}
			run(60)
			phoneShot(t, c.name, gunimtest.Pixels(t, w))
		})
	}
}

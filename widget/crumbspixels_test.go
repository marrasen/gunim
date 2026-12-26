package widget

import (
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/theme"
)

// The real renderer draws a short path and a long one at the top of a phone's page, in light, dark and a contrast
// theme, with the text twice its size, and in a desktop's wide window.
func TestCrumbsPictures(t *testing.T) {
	for _, c := range []struct {
		name string
		th   theme.Theme
		size geom.Size
	}{
		{"crumbs-light.png", Light().With(Touch()...), geom.Sz(412, 240)},
		{"crumbs-dark.png", Dark().With(Touch()...), geom.Sz(412, 240)},
		{"crumbs-large-light.png", theme.ScaleText(Light().With(Touch()...), 2), geom.Sz(412, 320)},
		{"crumbs-contrast.png", ForLook(Dark(), gunim.SystemLook{TextScale: 1, Contrast: &blackContrast}).With(Touch()...),
			geom.Sz(412, 240)},
		{"crumbs-desktop.png", Light(), geom.Sz(900, 200)},
	} {
		t.Run(c.name, func(t *testing.T) {
			short := NewCrumbs(longPath()[:3])
			long := NewCrumbs(longPath())
			short.Home, long.Home = icon.House, icon.House
			g := &grab{child: NewPad(Column(short, NewLabel("Field trips: 12 items"), long, NewLabel("Raw: 48 photos")))}
			w := gunimtest.NewWith(t, gunim.WindowOptions{Size: c.size, Root: NewSurface(), Theme: c.th})
			gunim.RegisterView(w, "page", func(struct{}) gunim.Node { return g }, nil)
			if err := w.Client().Mount(gunim.Root, "page", "page", struct{}{}); err != nil {
				t.Fatal(err)
			}
			w.TimeByFrames(true)
			for range 60 {
				w.Frame(time.Second / 60)
			}
			phoneShot(t, c.name, gunimtest.Pixels(t, w))
		})
	}
}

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

// navPlaces are a phone program's places, in sections.
func navPlaces() []NavItem {
	return []NavItem{
		{Label: "Home", Caption: true},
		{Key: "shares", Label: "Shares", Icon: icon.Folder},
		{Key: "recent", Label: "Recent", Icon: icon.Clock},
		{Key: "kept", Label: "Kept on this phone", Icon: icon.Pin, Count: 214},
		{Key: "transfers", Label: "Transfers", Icon: icon.ArrowDownUp, Count: 3},
		{Key: "music", Label: "Music", Icon: icon.Music},
		{Key: "alerts", Label: "Alerts", Icon: icon.Bell, Count: 1},
		{Key: "storage", Label: "Storage", Icon: icon.HardDrive},
		{Label: "A friend's server", Caption: true},
		{Key: "cabin", Label: "Cabin 2026", Icon: icon.Image},
		{Key: "add", Label: "Add a server", Icon: icon.Plus, Acts: true},
		{Key: "settings", Label: "Settings", Icon: icon.Settings, Acts: true},
	}
}

// navSample is a drawer over a page of rows, for pictures and tests.
func navSample() *NavDrawer {
	rows := make([]gunim.Node, 0, 30)
	title := NewLabel("Shares")
	title.Size = HeadingSize
	rows = append(rows, title)
	for i := range 30 {
		rows = append(rows, NewLabel(fmt.Sprintf("Folder %d", i+1)))
	}
	page := NewScroll(NewPad(Column(rows...)))
	nav := NewNavList(navPlaces()...)
	nav.Label = "Places"
	nav.SetSelected(1, nil)
	d := NewNavDrawer(page, nav)
	d.Label = "Places"
	mark := NewIcon(icon.Sprout, "")
	name := NewLabel("Fieldnotes")
	name.Size, name.Face = HeadingSize, BoldFont
	d.Header = NewPad(Row(mark, name))
	d.Rail = []Key{"shares", "recent", "transfers", "music", "alerts"}
	return d
}

// The real renderer draws the drawer over a phone's page, as a rail on a small tablet and standing on a large one,
// for pictures in light and dark, and with the text twice its size.
func TestNavDrawerPictures(t *testing.T) {
	for _, c := range []struct {
		name string
		th   theme.Theme
		size geom.Size
		open bool
	}{
		{"navdrawer-open-light.png", Light().With(Touch()...), geom.Sz(412, 760), true},
		{"navdrawer-open-dark.png", Dark().With(Touch()...), geom.Sz(412, 760), true},
		{"navdrawer-large-light.png", theme.ScaleText(Light().With(Touch()...), 2), geom.Sz(412, 760), true},
		{"navdrawer-rail-light.png", Light().With(Touch()...), geom.Sz(700, 560), false},
		{"navdrawer-rail-dark.png", Dark().With(Touch()...), geom.Sz(700, 560), false},
		{"navdrawer-stand-light.png", Light().With(Touch()...), geom.Sz(1100, 640), false},
		{"navdrawer-stand-desktop.png", Light(), geom.Sz(1100, 640), false},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := navSample()
			g := &grab{child: d}
			w := gunimtest.NewWith(t, gunim.WindowOptions{Size: c.size, Root: NewSurface(), Theme: c.th})
			gunim.RegisterView(w, "nav", func(struct{}) gunim.Node { return g }, nil)
			if err := w.Client().Mount(gunim.Root, "nav", "nav", struct{}{}); err != nil {
				t.Fatal(err)
			}
			w.TimeByFrames(true)
			run := func(n int) {
				for range n {
					w.Frame(time.Second / 60)
				}
			}
			run(5)
			if c.open {
				d.SetOpen(true, g.ui)
			}
			run(60)
			phoneShot(t, c.name, gunimtest.Pixels(t, w))
		})
	}
}

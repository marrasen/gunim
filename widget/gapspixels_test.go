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

// gapsPage is a phone's page: a row of places as small chips, the one shown with a filled folder, over a folder's
// rows.
func gapsPage() gunim.Node {
	places := []struct {
		ic   *icon.Icon
		name string
	}{
		{icon.Folder.Filled(), "Field notes"}, {icon.Clock, "Recent"}, {icon.Pin, "Kept on this phone"},
		{icon.Music, "Music"}, {icon.Image, "Cabin 2026"},
	}
	chips := make([]gunim.Node, 0, len(places))
	for _, pl := range places {
		c := NewChip("", pl.name)
		c.Icon = pl.ic
		c.SetCross(false, nil)
		c.OnClick = func(*gunim.UI) gunim.Intent { return nil }
		chips = append(chips, c)
	}
	row := NewChipRow(chips...)
	row.Label = "Places"
	rows := folderRows()
	kids := make([]gunim.Node, 0, 1+len(rows))
	kids = append(kids, NewThemed(row, smallChips))
	kids = append(kids, rows...)
	return NewScroll(Column(kids...))
}

// The real renderer draws the gaps closed: a row of small chips that open places, a sheet's two-line title and its
// finger-sized close, and the drawer's long label on two lines, at 412 wide and at 360 with the text twice its size,
// light and dark.
func TestPhoneGapsPictures(t *testing.T) {
	large := func(th theme.Theme) theme.Theme { return theme.ScaleText(th.With(Touch()...), 2) }
	for _, c := range []struct {
		name  string
		th    theme.Theme
		size  geom.Size
		sheet bool
		node  func() gunim.Node
	}{
		{"chips-light.png", Light().With(Touch()...), geom.Sz(412, 560), false, gapsPage},
		{"chips-dark.png", Dark().With(Touch()...), geom.Sz(412, 560), false, gapsPage},
		{"sheet-light.png", Light().With(Touch()...), geom.Sz(412, 560), true, gapsPage},
		{"sheet-large-dark.png", large(Dark()), geom.Sz(360, 760), true, gapsPage},
		{"chips-large-light.png", large(Light()), geom.Sz(360, 560), false, gapsPage},
		{"nav-large-light.png", large(Light()), geom.Sz(360, 760), false, func() gunim.Node { return navSample() }},
		{"nav-large-dark.png", large(Dark()), geom.Sz(360, 760), false, func() gunim.Node { return navSample() }},
	} {
		t.Run(c.name, func(t *testing.T) {
			n := c.node()
			g := &grab{child: n}
			w := gunimtest.NewWith(t, gunim.WindowOptions{Size: c.size, Root: NewSurface(), Theme: c.th})
			gunim.RegisterView(w, "page", func(struct{}) gunim.Node { return g }, nil)
			if err := w.Client().Mount(gunim.Root, "page", "page", struct{}{}); err != nil {
				t.Fatal(err)
			}
			w.TimeByFrames(true)
			for range 30 {
				w.Frame(time.Second / 60)
			}
			if c.sheet {
				s := NewBottomSheet("Share “Insurance papers for the house.pdf”",
					Column(NewLabel("Copy link"), NewLabel("Send to the computer")))
				s.OnDismiss = func(*gunim.UI) gunim.Intent { return nil }
				g.ui.Insert(g.ui.Root(), s)
			}
			if d, ok := n.(*NavDrawer); ok {
				d.SetOpen(true, g.ui)
			}
			for range 60 {
				w.Frame(time.Second / 60)
			}
			phoneShot(t, c.name, gunimtest.Pixels(t, w))
		})
	}
}

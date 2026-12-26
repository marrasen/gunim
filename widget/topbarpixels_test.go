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

// topBarActions are a folder page's actions, as a phone program shows them.
func topBarActions() []BarAction {
	return []BarAction{
		{Key: "search", Icon: icon.Search, Label: "Search"},
		{Key: "grid", Icon: icon.LayoutGrid, Label: "Show as grid"},
		{Key: "sort", Icon: icon.ArrowDownUp, Label: "Sort"},
		{Key: "select", Icon: icon.SquareCheck, Label: "Select all"},
		{Key: "settings", Icon: icon.Settings, Label: "Settings", InMenu: true},
	}
}

// topBarSheet is a column of bars in each state: plain with a row under it, lifted, tinted for a selection, and
// with a long title, for pictures.
func topBarSheet() (gunim.Node, []*TopBar) {
	plain := NewTopBar("Documents")
	plain.Lead = LeadBack
	plain.SetActions(topBarActions(), nil)
	under := NewLabel("Home  ›  Documents")
	under.Size = CaptionSize
	plain.Under = NewPad(under)

	lifted := NewTopBar("Recent")
	lifted.Lead = LeadMenu
	lifted.SetActions(topBarActions()[:1], nil)
	lifted.Lifts(liftedScroll{})

	tinted := NewTopBar("2 selected")
	tinted.Lead = LeadClose
	tinted.SetActions([]BarAction{
		{Key: "share", Icon: icon.Share2, Label: "Share"},
		{Key: "keep", Icon: icon.Pin, Label: "Keep on this phone"},
		{Key: "delete", Icon: icon.Trash2, Label: "Delete"},
		{Key: "move", Icon: icon.Move, Label: "Move to…", InMenu: true},
	}, nil)
	tinted.SetTinted(true, nil)

	long := NewTopBar("Receipts and statements from the summer of 2026")
	long.Lead = LeadBack
	long.SetActions(topBarActions(), nil)

	bars := []*TopBar{plain, lifted, tinted, long}
	nodes := make([]gunim.Node, 0, 2*len(bars))
	for _, b := range bars {
		nodes = append(nodes, b, NewSpacer())
	}
	col := Column(nodes...)
	col.Gap = theme.Fixed[float32](12)
	return col, bars
}

// liftedScroll is a view scrolled away from its top.
type liftedScroll struct{}

func (liftedScroll) Offset() float32 { return 40 }

// The real renderer draws the bars, for pictures in light and dark, at a phone's width and a tablet's, and with the
// text twice its size.
func TestTopBarPictures(t *testing.T) {
	for _, c := range []struct {
		name string
		th   theme.Theme
		w    float32
	}{
		{"topbar-light.png", Light().With(Touch()...), 412},
		{"topbar-dark.png", Dark().With(Touch()...), 412},
		{"topbar-tablet-light.png", Light().With(Touch()...), 840},
		{"topbar-large-dark.png", theme.ScaleText(Dark().With(Touch()...), 2), 412},
		{"topbar-desktop-light.png", Light(), 412},
	} {
		t.Run(c.name, func(t *testing.T) {
			sheet, _ := topBarSheet()
			g := &grab{child: sheet}
			w := gunimtest.NewWith(t, gunim.WindowOptions{Size: geom.Sz(c.w, 520), Root: NewSurface(), Theme: c.th})
			gunim.RegisterView(w, "bars", func(struct{}) gunim.Node { return g }, nil)
			if err := w.Client().Mount(gunim.Root, "bars", "bars", struct{}{}); err != nil {
				t.Fatal(err)
			}
			w.TimeByFrames(true)
			for range 30 {
				w.Frame(time.Second / 60)
			}
			phoneShot(t, c.name, gunimtest.Pixels(t, w))
		})
	}
}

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

// The real renderer draws, at 360 wide with the text twice its size, a field's problem wrapped under it, and chips as
// pills and with chip.radius 8, light and dark.
func TestFieldGapsPictures(t *testing.T) {
	for _, c := range []struct {
		name string
		th   theme.Theme
	}{
		{"fieldgaps-light.png", Light().With(Touch()...)},
		{"fieldgaps-dark.png", Dark().With(Touch()...)},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := NewTextField()
			f.SetText("Field notes: 2026?", nil)
			f.Problem = "Something here is can't be saved: the name holds a character the server refuses."
			chips := func() gunim.Node {
				out := make([]gunim.Node, 0, 3)
				for _, l := range []string{"Folders", "Photos", "Kept"} {
					ch := NewChip("", l)
					ch.Icon = icon.Folder
					ch.SetCross(false, nil)
					out = append(out, ch)
				}
				return NewWrap(out...)
			}
			square := NewThemed(chips(), theme.Make("chips.square", theme.Set(ChipRadius, 8)))
			g := &grab{child: NewScroll(NewPad(Column(NewLabel("Name"), f, chips(), square)))}
			w := gunimtest.NewWith(t, gunim.WindowOptions{Size: geom.Sz(360, 760), Root: NewSurface(),
				Theme: theme.ScaleText(c.th, 2)})
			w.PaintWhenLooked(false)
			gunim.RegisterView(w, "page", func(struct{}) gunim.Node { return g }, nil)
			if err := w.Client().Mount(gunim.Root, "page", "page", struct{}{}); err != nil {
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

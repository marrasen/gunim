package widget

import (
	"fmt"
	"image/color"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/theme"
)

// snackPage is a page of notes for snackbars to stand over.
func snackPage() gunim.Node {
	rows := make([]gunim.Node, 0, 30)
	for i := range 30 {
		rows = append(rows, NewLabel(fmt.Sprintf("Field note %d", i+1)))
	}
	return NewPad(Column(rows...))
}

// The real renderer draws a snackbar with an action over a phone's page, in light, dark and a contrast theme, with
// the text twice its size, with long words that wrap, over the keyboard, and in a desktop's wide window.
func TestSnackbarPictures(t *testing.T) {
	const long = "Field note 12 moved to the archive with its 4 photos and its map, and leaves this list"
	for _, c := range []struct {
		name     string
		th       theme.Theme
		size     geom.Size
		text     string
		keyboard float32
	}{
		{"snack-light.png", Light().With(Touch()...), geom.Sz(412, 640), "Note archived", 0},
		{"snack-dark.png", Dark().With(Touch()...), geom.Sz(412, 640), "Note archived", 0},
		{"snack-long-light.png", Light().With(Touch()...), geom.Sz(412, 640), long, 0},
		{"snack-large-dark.png", theme.ScaleText(Dark().With(Touch()...), 2), geom.Sz(412, 640), "Note archived", 0},
		{"snack-keyboard-light.png", Light().With(Touch()...), geom.Sz(412, 640), "Draft saved", 300},
		{"snack-contrast.png", ForLook(Dark(), gunim.SystemLook{TextScale: 1, Contrast: &blackContrast}).With(Touch()...), geom.Sz(412, 640), "Note archived", 0},
		{"snack-desktop.png", Light(), geom.Sz(1000, 560), "Note archived", 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := NewSnackbars(snackPage())
			g := &grab{child: s}
			w := gunimtest.NewWith(t, gunim.WindowOptions{Size: c.size, Root: NewSurface(), Theme: c.th})
			gunim.RegisterView(w, "page", func(struct{}) gunim.Node { return g }, nil)
			if err := w.Client().Mount(gunim.Root, "page", "page", struct{}{}); err != nil {
				t.Fatal(err)
			}
			if c.keyboard > 0 {
				w.Offscreen().SetKeyboardCover(c.keyboard)
			}
			w.TimeByFrames(true)
			run := func(n int) {
				for range n {
					w.Frame(time.Second / 60)
				}
			}
			run(3)
			s.Show(Snack{Text: c.text, Action: "Undo", For: time.Minute}, g.ui)
			run(60)
			img := gunimtest.Pixels(t, w)
			phoneShot(t, c.name, img)
			// The card's ground shows in the middle of its words' line, left of the action.
			card := s.card.card
			at := img.At(int(card.Min.X+6), int(card.Center().Y))
			want := SnackFill.Get(g.ui.Theme())
			r, gg, b, _ := at.RGBA()
			got := color.NRGBA{R: uint8(r >> 8), G: uint8(gg >> 8), B: uint8(b >> 8), A: 0xff}
			if d := max(absDiff(got.R, want.R), absDiff(got.G, want.G), absDiff(got.B, want.B)); d > 6 {
				t.Errorf("the card's ground is %v, want %v", got, want)
			}
		})
	}
}

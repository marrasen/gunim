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

// The real renderer draws a phone's file page at 100% and 200% text, light and dark: a row of places whose first is a
// house and whose second has a folder before its name, and a notice with Undo over the page, which at 200% takes
// the card's width, its Undo under it. With GUNIM_SHOTS set, it writes the pictures there.
func TestSnackAndCrumbPictures(t *testing.T) {
	for _, scale := range []float32{1, 2} {
		for _, dark := range []bool{false, true} {
			base, name := Light(), "light"
			if dark {
				base, name = Dark(), "dark"
			}
			th := theme.ScaleText(base.With(Touch()...), scale)
			name = fmt.Sprintf("snackcrumb-%d-%s.png", int(scale*100), name)
			t.Run(name, func(t *testing.T) {
				crumbs := NewCrumbs([]Crumb{
					{Name: "Home", Path: "/", Icon: icon.House, IconOnly: true},
					{Name: "Files", Path: "/Files", Icon: icon.Folder},
					{Name: "2026", Path: "/Files/2026"},
				})
				rows := make([]gunim.Node, 0, 13)
				rows = append(rows, crumbs)
				for i := range 12 {
					rows = append(rows, NewPad(NewLabel(fmt.Sprintf("Field note %d.pdf", i+1))))
				}
				s := NewSnackbars(Column(rows...))
				g := &grab{child: s}
				w := gunimtest.NewWith(t, gunim.WindowOptions{Size: geom.Sz(360, 760), Root: NewSurface(), Theme: th})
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
				s.Show(Snack{Text: "Deleted Lease agreement.pdf", Action: "Undo", For: time.Minute}, g.ui)
				run(60)
				if s.card.words.laid.p.Truncated {
					t.Errorf("the notice is cut at %v×", scale)
				}
				phoneShot(t, name, gunimtest.Pixels(t, w))
			})
		}
	}
}

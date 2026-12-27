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

// The real renderer draws filter chips as a phone's search page shows them, at 100% and 200% text, light and dark:
// one not chosen and one that is, with an icon, with a ▾ for a menu, chosen with a cross, disabled, a Hebrew label, and one too
// long for the row, cut with an ellipsis. With GUNIM_SHOTS set, it writes the pictures there.
func TestFilterChipPictures(t *testing.T) {
	for _, scale := range []float32{1, 2} {
		for _, dark := range []bool{false, true} {
			base, name := Light(), "light"
			if dark {
				base, name = Dark(), "dark"
			}
			th := theme.ScaleText(phoneChips(base).With(theme.Set(ChipBox, 48)), scale)
			name = fmt.Sprintf("filterchip-%d-%s.png", int(scale*100), name)
			t.Run(name, func(t *testing.T) {
				chip := func(label string, ic *icon.Icon, chosen, menu, cross bool) *Chip {
					c := NewChip("", label)
					c.Filter, c.Icon, c.Chosen, c.Menu = true, ic, chosen, menu
					c.OnClick = func(*gunim.UI) gunim.Intent { return nil }
					if cross {
						c.OnRemove = func(*gunim.UI) gunim.Intent { return nil }
					}
					return c
				}
				off := chip("Large files", nil, false, false, false)
				off.Disabled = true
				caption := func(s string) gunim.Node {
					l := NewLabel(s)
					l.Color = CaptionInk
					return NewPad(l)
				}
				wrap := func(kids ...gunim.Node) gunim.Node { return NewPad(NewWrap(kids...)) }
				rows := []gunim.Node{
					caption("Not chosen, and chosen"),
					wrap(chip("Unread", nil, false, false, false), chip("Starred", nil, true, false, false),
						chip("Photos", icon.Image, false, false, false), chip("Videos", icon.Video, true, false, false)),
					caption("A menu, and a filter with a cross"),
					wrap(chip("Type", nil, false, true, false), chip("PDF", icon.FileText, true, true, false),
						chip("From Anna", nil, true, false, true), chip("Shared", nil, false, false, true)),
					caption("Disabled, and right to left"),
					wrap(off, chip("מסמכים", nil, true, false, true), chip("תמונות", nil, false, true, false)),
					caption("Too long for the row"),
					NewChipRow(chip("Shared with me by the people in my family", icon.Users, true, false, true)),
				}
				g := &grab{child: Column(rows...)}
				w := gunimtest.NewWith(t, gunim.WindowOptions{Size: geom.Sz(360, 470+770*(scale-1)), Root: NewSurface(), Theme: th})
				gunim.RegisterView(w, "page", func(struct{}) gunim.Node { return g }, nil)
				if err := w.Client().Mount(gunim.Root, "page", "page", struct{}{}); err != nil {
					t.Fatal(err)
				}
				w.TimeByFrames(true)
				for range 3 {
					w.Frame(time.Second / 60)
				}
				phoneShot(t, name, gunimtest.Pixels(t, w))
			})
		}
	}
}

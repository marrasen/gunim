package gallery

import (
	"slices"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/input"
)

// The form card shows two parts under their headings, and its switch shuts the second, which glides away.
func TestTheGallerysFormCardShutsItsStartPart(t *testing.T) {
	card := formParts()
	w := gunimtest.New(t, geom.Sz(640, 480), nil)
	w.PaintWhenLooked(false)
	w.Offscreen().ListenForAccess()
	gunim.RegisterView(w, "form", func(struct{}) gunim.Node { return card }, nil)
	if err := w.Client().Mount(gunim.Root, "form", "form", nil); err != nil {
		t.Fatal(err)
	}
	run := func(n int) {
		for range n {
			w.Frame(time.Second / 60)
		}
	}
	run(2)
	headings := func() []string {
		var out []string
		var walk func(n *access.Node)
		walk = func(n *access.Node) {
			if n.Role == access.RoleHeading {
				out = append(out, n.Name)
			}
			for _, c := range n.Children {
				walk(c)
			}
		}
		walk(w.Offscreen().AccessTree().Root)
		return out
	}
	if got := headings(); !slices.Equal(got, []string{"Sharing", "Start"}) {
		t.Fatalf("the card's headings are %v, want Sharing and Start", got)
	}
	// Tab to the switch, the first control, and flip it off.
	w.Input(input.KeyPress{Key: input.KeyTab})
	w.Input(input.KeyPress{Key: input.KeySpace})
	w.Input(input.KeyRelease{Key: input.KeySpace})
	run(90)
	if got := headings(); !slices.Equal(got, []string{"Sharing"}) {
		t.Fatalf("with the switch off, the card's headings are %v, want Sharing alone", got)
	}
}

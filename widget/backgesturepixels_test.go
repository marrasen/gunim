package widget

import (
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/theme"
)

// The real renderer draws a stack's top screen moved aside half way through a back gesture, the screen under it
// showing, and a sheet sunk as the gesture goes, in the dark and the light theme.
func TestABackGestureFollowedDraws(t *testing.T) {
	for _, c := range []struct {
		name string
		th   theme.Theme
	}{{"dark", Dark().With(Touch()...)}, {"light", Light().With(Touch()...)}} {
		t.Run(c.name, func(t *testing.T) {
			page := func(title string, n int) gunim.Node {
				rows := make([]gunim.Node, 0, 1+n)
				rows = append(rows, NewLabel(title))
				for i := range n {
					l := NewLabel("Row " + string(rune('A'+i)) + ", taken on a long walk by the sea")
					l.Color = CaptionInk
					rows = append(rows, l)
				}
				return NewPad(Column(rows...))
			}
			s := NewStack(page("Folders", 12))
			g := &grab{child: s}
			w := gunimtest.NewWith(t, gunim.WindowOptions{Size: geom.Sz(412, 600), Root: NewSurface(), Theme: c.th,
				LeaveOnBack: true})
			gunim.RegisterView(w, "v", func(struct{}) gunim.Node { return g }, nil)
			if err := w.Client().Mount(gunim.Root, "v", "v", nil); err != nil {
				t.Fatal(err)
			}
			w.TimeByFrames(true)
			run := func(n int) {
				for range n {
					w.Frame(time.Second / 60)
				}
			}
			run(2)
			s.Push(page("Holiday", 8), g.ui)
			run(60)
			w.Input(driver.BackProgress{Phase: input.BackStarted, Edge: input.BackEdgeLeft, Time: time.Now()})
			w.Input(driver.BackProgress{Progress: 0.8, Phase: input.BackMoved, Edge: input.BackEdgeLeft, Time: time.Now()})
			run(2)
			img := gunimtest.Pixels(t, w)
			phoneShot(t, "back-stack-"+c.name+".png", img)
			if off := s.front().off.Value(); abs32(off-0.8*StackBackFollow.Get(theme.NewLive(c.th))) > 0.001 {
				t.Fatalf("at 0.8 of the gesture the top screen stands %.3f aside", off)
			}
			if ink := img.At(20, 26); !colourNear(ink, img.At(20, 300), 2) {
				t.Fatalf("the top screen's title still shows at its old place, %v", ink)
			}
			w.Input(driver.BackProgress{Phase: input.BackCancelled, Edge: input.BackEdgeLeft, Time: time.Now()})
			run(60)
			// From the right edge, the screen moves to the left, and the one under it shows on the right.
			w.Input(driver.BackProgress{Phase: input.BackStarted, Edge: input.BackEdgeRight, Time: time.Now()})
			w.Input(driver.BackProgress{Progress: 0.8, Phase: input.BackMoved, Edge: input.BackEdgeRight, Time: time.Now()})
			run(2)
			img = gunimtest.Pixels(t, w)
			phoneShot(t, "back-stack-right-"+c.name+".png", img)
			if ink := img.At(20, 26); !colourNear(ink, img.At(20, 300), 2) {
				t.Fatalf("from the right edge, the top screen's title still shows at its old place, %v", ink)
			}
			w.Input(driver.BackProgress{Phase: input.BackCancelled, Edge: input.BackEdgeRight, Time: time.Now()})
			run(60)

			sheet := NewBottomSheet("Details", page("Size 2.4 MB", 3))
			g.ui.Insert(g.ui.Root(), sheet)
			run(60)
			w.Input(driver.BackProgress{Phase: input.BackStarted, Edge: input.BackEdgeLeft, Time: time.Now()})
			w.Input(driver.BackProgress{Progress: 0.8, Phase: input.BackMoved, Edge: input.BackEdgeLeft, Time: time.Now()})
			run(2)
			phoneShot(t, "back-sheet-"+c.name+".png", gunimtest.Pixels(t, w))
			if s.front().off.Value() != 0 {
				t.Fatal("with a sheet open, the stack under it followed the gesture")
			}
		})
	}
}

package inbox_test

import (
	"math"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/driver/internal/inbox"
	"github.com/marrasen/gunim/driver/internal/touch"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/internal/flicks"
	"github.com/marrasen/gunim/paint"
)

// flingNode fills the window and notes how far a finger's fling scrolls
// it, and up to which frame.
type flingNode struct {
	dist         float64
	frame, last  int
	moves, drags int
	fill         gunim.Node
}

func (n *flingNode) Handle(e input.Event, _ *gunim.UI) bool {
	if s, ok := e.(input.Scroll); ok {
		if s.Fling {
			n.dist += math.Abs(float64(s.Delta.Y))
			n.last = n.frame
		} else {
			n.drags++
		}
		return true
	}
	return false
}

// Children implements [gunim.Container]: a filler the finger lands on, as
// a window's root takes no press itself.
func (n *flingNode) Children() []gunim.Node { return []gunim.Node{n.fill} }

func (n *flingNode) Layout(c gunim.Constraints, _ gunim.Frame, kids gunim.Children) geom.Size {
	for k := range kids.All {
		k.Layout(gunim.Tight(c.Max))
	}
	return c.Max
}

func (n *flingNode) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	for k := range kids.All {
		k.Paint(p)
	}
}

// filler fills what it is given.
type filler struct{ _ int }

func (filler) Layout(c gunim.Constraints, _ gunim.Frame, _ gunim.Children) geom.Size { return c.Max }
func (filler) Paint(*paint.Painter, gunim.Frame, geom.Size, gunim.Children)          {}

// inboxWindow is a touch window whose input goes through an inbox.
type inboxWindow struct{ q *inbox.Inbox }

func (w inboxWindow) Push(ev any)        { w.q.Push(ev) }
func (w inboxWindow) Origin() geom.Point { return geom.Point{} }
func (w inboxWindow) TakesFingers() bool { return false }

// A phone's driver hands a frame's batch of samples over one by one, and
// the inbox, read once a frame, merges them into one move: the window
// scrolls once a frame, but reads the finger's speed from every sample,
// and flings as Android's formulas say.
func TestABatchThroughTheInboxFlingsAsAndroidDoes(t *testing.T) {
	for _, f := range []flicks.Flick{flicks.Slow, flicks.Medium, flicks.Fast} {
		quit := make(chan struct{})
		q := inbox.New(quit)
		n := &flingNode{fill: &filler{}}
		w := gunimtest.New(t, geom.Sz(400, 800), n)
		w.PaintWhenLooked(false)
		w.Frame(flicks.FramePeriod)
		g := &touch.Gestures{Hit: func(geom.Point) touch.Window { return inboxWindow{q} }}
		// read hands the window what the inbox holds, as the engine reads
		// it between frames, and counts the moves.
		read := func() {
			for {
				select {
				case ev := <-q.Out():
					if m, ok := ev.(input.PointerMove); ok && m.Touch {
						n.moves++
					}
					w.Input(ev)
					continue
				default:
				}
				if !q.Waiting() {
					return
				}
				time.Sleep(50 * time.Microsecond)
			}
		}
		frame := func() {
			n.frame++
			w.Frame(flicks.FramePeriod)
		}
		s, lift := f.Samples()
		base := time.Now()
		at := func(y float64) geom.Point { return geom.Pt(150, float32(600-y)) }
		g.Touch(touch.Down, 0, at(0), base)
		read()
		frame()
		next, frames := 1, 0
		for end := flicks.FramePeriod; ; end += flicks.FramePeriod {
			batch := 0
			for ; next < len(s) && s[next].At <= end; next++ {
				g.Touch(touch.Move, 0, at(s[next].Y), base.Add(s[next].At))
				batch++
			}
			if lift <= end {
				g.Touch(touch.Up, 0, at(s[len(s)-1].Y), base.Add(lift))
			}
			before := n.moves
			read()
			if batch > 0 {
				frames++
				if got := n.moves - before; got != 1 {
					t.Errorf("%s: a batch of %d samples reached the window as %d moves", f.Name, batch, got)
				}
			}
			if lift <= end {
				break
			}
			frame()
		}
		if n.drags > frames {
			t.Errorf("%s: %d frames of samples scrolled %d times", f.Name, frames, n.drags)
		}
		first := n.frame
		for range 1200 {
			frame()
		}
		want := flicks.Android(f, 1)
		took := time.Duration(n.last-first) * flicks.FramePeriod
		if math.Abs(n.dist-want.Dist) > 0.01*want.Dist || (took-want.Time).Abs() > 3*flicks.FramePeriod {
			t.Errorf("%s: flung %.0f px in %v; Android: %.0f px in %v", f.Name, n.dist, took, want.Dist, want.Time)
		}
		close(quit)
	}
}

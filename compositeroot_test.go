package gunim

import (
	"testing"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
)

// paintSpot is a leaf that notes the frames it was painted in.
type paintSpot struct{ painted int }

func (s *paintSpot) Layout(c Constraints, _ Frame, _ Children) geom.Size { return c.Max }
func (s *paintSpot) Paint(*paint.Painter, Frame, geom.Size, Children)    { s.painted++ }

// compositeRoot is a Box that owns its children, as a widget made of others does.
type compositeRoot struct {
	Box
	kids []Node
}

func (c *compositeRoot) Children() []Node { return c.kids }

// A Composite given as the window's root arrives whole: its children are in the tree and painted from the first
// frame, as an inserted Composite's are.
func TestACompositeRootArrivesWhole(t *testing.T) {
	for _, open := range []struct {
		name string
		open func(root Node) *Window
	}{
		{"NewOffscreen", func(root Node) *Window { return NewOffscreen(geom.Sz(200, 100), root) }},
		{"WindowOptions.Root", func(root Node) *Window { return NewOffscreenWith(WindowOptions{Root: root}) }},
	} {
		t.Run(open.name, func(t *testing.T) {
			a, b := &paintSpot{}, &paintSpot{}
			w := open.open(&compositeRoot{kids: []Node{a, b}})
			for _, k := range []*paintSpot{a, b} {
				if !inTree(w.ui, k) {
					t.Fatalf("a child of the composite root is not in the tree")
				}
			}
			for frame := 1; frame <= 3; frame++ {
				run(w, 1)
				if a.painted == 0 || b.painted == 0 {
					t.Fatalf("frame %d: the composite root's children were painted %d and %d times, want both", frame, a.painted, b.painted)
				}
			}
			if got := len(w.ui.appRoot().kids); got != 2 {
				t.Fatalf("the root holds %d children, want 2", got)
			}
		})
	}
}

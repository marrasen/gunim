package gunim

import (
	"testing"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
)

// popupSeer records whether the frames it is laid out in are a popup's.
type popupSeer struct {
	inPopup, transparent, laid bool
}

func (s *popupSeer) Layout(c Constraints, f Frame, _ Children) geom.Size {
	s.inPopup, s.transparent, s.laid = f.InPopup(), f.Transparent, true
	return c.Constrain(geom.Sz(100, 40))
}

func (s *popupSeer) Paint(*paint.Painter, Frame, geom.Size, Children) {}

// A node in a popup is told so by its frame, with whether the popup's window blends; a node in the window's tree is
// told it is in none.
func TestAPopupsFrameSaysItIsAPopups(t *testing.T) {
	tree, pop := &popupSeer{}, &popupSeer{}
	w := NewOffscreen(geom.Sz(400, 300), tree)
	defer w.Close()
	run(w, 1)
	w.ui.OpenPopup(tree, pop, PopupOptions{Anchor: geom.Rect{Max: geom.Pt(100, 40)}})
	run(w, 2)
	if !tree.laid || tree.inPopup {
		t.Fatalf("the node in the tree was laid out %v, and told it is in a popup %v", tree.laid, tree.inPopup)
	}
	if !pop.laid || !pop.inPopup || !pop.transparent {
		t.Fatalf("the popup's node was laid out %v, told it is in a popup %v, and that it blends %v", pop.laid,
			pop.inPopup, pop.transparent)
	}
}

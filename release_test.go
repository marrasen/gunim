package gunim

import (
	"testing"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
)

// releases takes the primary press and records the buttons it hears let go.
type releases struct {
	listener
	up []input.Button
}

func (r *releases) Handle(e input.Event, _ *UI) bool {
	switch e := e.(type) {
	case input.PointerDown:
		return e.Button == input.ButtonPrimary
	case input.PointerUp:
		r.up = append(r.up, e.Button)
		return true
	}
	return false
}

// A button held since before a press, let go during it, leaves the pointer with the node pressed, which hears its own
// button let go wherever the pointer is.
func TestAnotherButtonsReleaseLeavesThePointerHeld(t *testing.T) {
	w := newTestWindow()
	r := &releases{}
	w.ui.Insert(w.ui.Root(), r)
	run(w, 1)
	w.ui.handlePlatform(input.PointerDown{Pos: geom.Pt(5, 300), Button: input.ButtonSecondary, Clicks: 1})
	w.ui.handlePlatform(input.PointerDown{Pos: geom.Pt(5, 5), Button: input.ButtonPrimary, Clicks: 1})
	w.ui.handlePlatform(input.PointerMove{Pos: geom.Pt(5, 300)})
	w.ui.handlePlatform(input.PointerUp{Pos: geom.Pt(5, 300), Button: input.ButtonSecondary})
	w.ui.handlePlatform(input.PointerUp{Pos: geom.Pt(5, 300), Button: input.ButtonPrimary})
	if len(r.up) == 0 || r.up[len(r.up)-1] != input.ButtonPrimary {
		t.Fatalf("the node pressed heard %v let go, want its own button's release", r.up)
	}
	if w.ui.capture != nil {
		t.Fatal("the pointer is still held after both releases")
	}
}

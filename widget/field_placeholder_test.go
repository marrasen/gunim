package widget

import (
	"testing"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
)

// An empty field's new placeholder fades in as the one before fades
// out, on every frame, and the one before is gone once the fade is
// over.
func TestTextFieldPlaceholderFades(t *testing.T) {
	f := NewTextField()
	f.Placeholder = "Share 1"
	w, run := stage(t, &frame{child: f, size: geom.Sz(300, 100)})
	u := stageUI(t, w, run)
	th := u.Theme()
	alphas := func() (out []float32) {
		box, _ := u.Bounds(f)
		for _, op := range paintedIn(f, box.Size(), th) {
			if tx, ok := op.(*paint.TextOp); ok {
				out = append(out, float32(tx.Color.A)/float32(Placeholder.Get(th).A))
			}
		}
		return out
	}
	if a := alphas(); len(a) != 1 || a[0] < 0.99 {
		t.Fatalf("at rest the field paints %v, want one placeholder, whole", a)
	}
	f.Placeholder = `"make test" for Anna`
	u.Invalidate()
	wasOut, wasIn := float32(1), float32(0)
	for i := range 60 {
		run(1)
		a := alphas()
		if len(a) == 1 {
			if i < 2 {
				t.Fatalf("frame %d: the placeholder changed at once", i)
			}
			wasOut, wasIn = 0, a[0]
			continue
		}
		if len(a) != 2 {
			t.Fatalf("frame %d: the field paints %d texts, want the placeholder before and the new one", i, len(a))
		}
		if a[0] > wasOut+0.01 || a[1] < wasIn-0.01 {
			t.Fatalf("frame %d: the placeholder before at %v (was %v), the new at %v (was %v)", i, a[0], wasOut, a[1], wasIn)
		}
		wasOut, wasIn = a[0], a[1]
	}
	if wasOut > 0 || wasIn < 0.99 {
		t.Fatalf("after the fade the placeholder before is at %v, the new at %v", wasOut, wasIn)
	}
	// Typed text hides it, and nothing of it is painted.
	f.SetText("Pairing", u)
	run(1)
	box, _ := u.Bounds(f)
	n := 0
	for _, op := range paintedIn(f, box.Size(), th) {
		if _, ok := op.(*paint.TextOp); ok {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("with text typed the field paints %d texts, want the text alone", n)
	}
}

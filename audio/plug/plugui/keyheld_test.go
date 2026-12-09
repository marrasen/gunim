package plugui

import (
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/input"
)

// The power lamp and the action dial act on Enter as it goes down, and on Space as it comes back up, squashed while
// Space is held, once however long either key is held: on every frame the key is down they act no more.
func TestALampAndADialActOnceForAHeldKey(t *testing.T) {
	type part struct {
		name   string
		node   gunim.Node
		squash *anim.Float
		acts   *int
	}
	parts := func() []part {
		lamp, dial := NewPower("gate"), NewActionDial("Learn", nil)
		var lit, clicked int
		lamp.OnChange = func(bool, *gunim.UI) gunim.Intent { lit++; return nil }
		dial.OnClick = func(*gunim.UI) { clicked++ }
		return []part{{"power lamp", lamp, lamp.squash, &lit}, {"action dial", dial, dial.squash, &clicked}}
	}
	for i := range parts() {
		for _, k := range []input.Key{input.KeySpace, input.KeyEnter} {
			p := parts()[i]
			w := stageNode(t, p.node)
			w.Input(input.KeyPress{Key: input.KeyTab})
			frames(w, 2)
			w.Input(input.KeyPress{Key: k})
			frames(w, 1)
			for f := range 30 {
				want := 1
				if k == input.KeySpace {
					want = 0
					if s := p.squash.Value(); f > 4 && s < 0.5 {
						t.Fatalf("%s, Space held, frame %d: squashed %v, want it held in", p.name, f, s)
					}
				}
				if *p.acts != want {
					t.Fatalf("%s, %v held, frame %d: acted %d times, want %d", p.name, k, f, *p.acts, want)
				}
				w.Input(input.KeyPress{Key: k, Repeat: true})
				frames(w, 1)
			}
			w.Input(input.KeyRelease{Key: k})
			frames(w, 60)
			if *p.acts != 1 {
				t.Fatalf("%s, %v held and let go: acted %d times, want once", p.name, k, *p.acts)
			}
			if s := p.squash.Value(); s > 0.01 || p.squash.Active() {
				t.Fatalf("%s, %v let go: squashed %v, want it back at rest", p.name, k, s)
			}
		}
	}
}

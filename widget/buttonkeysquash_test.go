package widget

import (
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
)

// keyPressable is a control a key presses: the node to put on the stage and the control's springs.
type keyPressable struct {
	name string
	node func() (gunim.Node, *Control)
	keys []input.Key
}

var pressedByKeys = []keyPressable{
	{"button", func() (gunim.Node, *Control) { b := NewButton("Save"); return b, &b.Control }, []input.Key{input.KeySpace, input.KeyEnter, input.KeyKPEnter}},
	{"status switch", func() (gunim.Node, *Control) { s := NewStatusSwitch("Wi-Fi"); return s, &s.Control }, []input.Key{input.KeySpace, input.KeyEnter}},
	{"checkbox", func() (gunim.Node, *Control) { c := NewCheckbox("Remember"); return c, &c.Control }, []input.Key{input.KeySpace}},
	{"link", func() (gunim.Node, *Control) { l := NewLink("Read more"); return l, &l.Control }, []input.Key{input.KeySpace, input.KeyEnter}},
	{"section", func() (gunim.Node, *Control) {
		s := NewSection("Advanced", NewLabel("Body"), true)
		return s, &s.Control
	}, []input.Key{input.KeySpace, input.KeyEnter}},
}

// Space and Enter on a control with the keyboard squash it as a click does, and it springs back: at zoom 1 and 1.5,
// read on every frame from the key going down, with the key let go at once, with it held for a while, and with a
// second press while the first still shows.
func TestAKeyPressSquashesAControlAndItSpringsBack(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		for _, c := range pressedByKeys {
			for _, k := range c.keys {
				for _, how := range []string{"tapped", "held", "twice"} {
					node, ctl := c.node()
					w, run := stage(t, &frame{child: node, size: geom.Sz(240, 120)})
					w.Offscreen().SetZoom(zoom)
					run(1)
					tab(w, run, 0)
					run(30)
					if ctl.squash.Value() != 0 {
						t.Fatalf("zoom %v, %s: squashed %v before any key", zoom, c.name, ctl.squash.Value())
					}
					w.Input(input.KeyPress{Key: k})
					deepest, first := float32(0), -1
					for i := range 90 {
						switch {
						case how == "tapped" && i == 0, how == "held" && i == 20:
							w.Input(input.KeyRelease{Key: k})
						case how == "twice" && i == 3:
							w.Input(input.KeyRelease{Key: k})
							w.Input(input.KeyPress{Key: k})
							w.Input(input.KeyRelease{Key: k})
						}
						run(1)
						s := ctl.squash.Value()
						if s > 0.05 && first < 0 {
							first = i
						}
						deepest = max(deepest, s)
					}
					if first < 0 || first > 2 || deepest < 0.5 {
						t.Fatalf("zoom %v, %s, %v %s: the squash showed from frame %d and reached %v; want a press that shows at once",
							zoom, c.name, k, how, first, deepest)
					}
					if s := ctl.squash.Value(); s > 0.01 || ctl.squash.Active() {
						t.Fatalf("zoom %v, %s, %v %s: after 90 frames the squash is %v, moving %v; want it back at rest",
							zoom, c.name, k, how, s, ctl.squash.Active())
					}
				}
			}
		}
	}
}

// A button pressed by a key clicks once for each press, held or not.
func TestAKeyClicksAButtonOncePerPress(t *testing.T) {
	b := NewButton("Save")
	clicks := 0
	b.OnClick = func(*gunim.UI) gunim.Intent { clicks++; return nil }
	w, run := stage(t, &frame{child: b, size: geom.Sz(200, 40)})
	tab(w, run, 0)
	w.Input(input.KeyPress{Key: input.KeySpace})
	w.Input(input.KeyPress{Key: input.KeySpace, Repeat: true})
	run(10)
	w.Input(input.KeyRelease{Key: input.KeySpace})
	key(w, run, input.KeyEnter, 0)
	if clicks != 2 {
		t.Fatalf("a held Space and a tapped Enter clicked %d times, want 2", clicks)
	}
}

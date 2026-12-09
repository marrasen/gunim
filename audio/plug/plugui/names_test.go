package plugui_test

import (
	"strings"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/audio/plug"
	"github.com/marrasen/gunim/audio/plug/braid"
	"github.com/marrasen/gunim/audio/plug/dynamics"
	"github.com/marrasen/gunim/audio/plug/enhancer"
	"github.com/marrasen/gunim/audio/plug/eq"
	"github.com/marrasen/gunim/audio/plug/imager"
	"github.com/marrasen/gunim/audio/plug/impact"
	"github.com/marrasen/gunim/audio/plug/maximizer"
	"github.com/marrasen/gunim/audio/plug/plugtest"
	"github.com/marrasen/gunim/audio/plug/plugui"
	"github.com/marrasen/gunim/audio/plug/stabilizer"
	"github.com/marrasen/gunim/audio/plug/vocal"
	"github.com/marrasen/gunim/audioui"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
)

// Every name under a knob, a selector and a dial in every plug-in's views fits its control with nameGap to spare, so
// names side by side never touch. A name that runs wider is set smaller, and none in gunim's own plug-ins is so long
// it is cut short.
func TestEveryPlugInsControlNamesFitTheirControls(t *testing.T) {
	ds := []plug.Descriptor{braid.Descriptor, dynamics.Descriptor, enhancer.Descriptor, eq.Descriptor, imager.Descriptor,
		impact.Descriptor, maximizer.Descriptor, stabilizer.Descriptor, vocal.Descriptor}
	seen := 0
	for _, d := range ds {
		for _, size := range []plug.Size{plug.Panel, plug.Full} {
			h := plugtest.NewHost(&d)
			v, ok := d.New(h).(plug.Viewer)
			if !ok {
				continue
			}
			view := v.View(size, h)
			if view == nil {
				continue
			}
			room := d.ViewSize
			if room == (geom.Size{}) {
				room = geom.Sz(1000, 600)
			}
			w := gunimtest.New(t, room, nil)
			gunim.RegisterView(w, "v", func(struct{}) gunim.Node { return view }, nil)
			if err := w.Client().Mount(gunim.Root, "v", "v", nil); err != nil {
				t.Fatal(err)
			}
			for range 3 {
				w.Frame(time.Second / 60)
			}
			walk(view, func(n gunim.Node) {
				s, drawn, fit, cut, ok := plugui.DrawnName(n)
				if !ok {
					return
				}
				seen++
				if drawn > fit {
					t.Errorf("%s, view %d: %q is drawn %.1f px wide in %.1f px", d.Name, size, s, drawn, fit)
				}
				if cut {
					t.Errorf("%s, view %d: %q is cut short to fit %.1f px; give it a shorter name", d.Name, size, s, fit)
				}
			})
		}
	}
	if seen < 50 {
		t.Fatalf("found %d names in the plug-ins' views, want 50 or more", seen)
	}
}

// walk calls fn on n and every node under it.
func walk(n gunim.Node, fn func(gunim.Node)) {
	fn(n)
	if c, ok := n.(gunim.Composite); ok {
		for _, k := range c.Children() {
			if k != nil {
				walk(k, fn)
			}
		}
	}
}

// A knob's name wider than the knob less 2 px is set smaller, on its line's baseline, down to 1.5 px under its size;
// past that it is cut short with an ellipsis, and the knob's tooltip says the name whole. The value under it stays
// where a name of the full size puts it.
func TestAKnobsLongNameIsSetSmallerThenCutShort(t *testing.T) {
	for _, c := range []struct {
		name         string
		smaller, cut bool
	}{
		{"Gain", false, false},
		{"Ping-pong", true, false},
		{"Lock to kick", true, false},
		{"Lock the release to the kick", true, true},
	} {
		k := plugui.NewKnobFunc(plug.Param{ID: 1, Name: c.name, Max: 1}, 0.5, func(*gunim.UI) {},
			func(float64, *gunim.UI) {}, func(*gunim.UI) {})
		k.Tooltip = "How it sounds"
		k.Layout(gunim.Tight(geom.Sz(plugui.KnobW, plugui.KnobH)), gunim.Frame{Scale: 1}, gunim.Children{})
		_, drawn, room, cut, _ := plugui.DrawnName(k)
		full := audioui.Shaped(c.name, 10.5, false, false).Advance
		if drawn > room || cut != c.cut || (drawn < full) != c.smaller {
			t.Errorf("%q, %.1f px at full size, is drawn %.1f px in %.1f, cut %v; want smaller %v, cut %v", c.name, full,
				drawn, room, cut, c.smaller, c.cut)
		}
		if tip := plugui.KnobTooltip(k); c.cut != strings.HasPrefix(tip, c.name+": ") {
			t.Errorf("%q's tooltip reads %q; want the name whole only where it is cut", c.name, tip)
		}
	}
}

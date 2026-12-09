package main

import (
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/theme"
	"github.com/marrasen/gunim/widget"
)

// The screen lays out and steps in an offscreen window at both zooms, at the mockup's size and in rooms far too
// small for it, with no panic.
func TestScreenLaysOut(t *testing.T) {
	for _, zoom := range []float32{1, 2} {
		for _, size := range []geom.Size{geom.Sz(pageW, pageH), geom.Sz(480, 320), geom.Sz(1, 1)} {
			w := gunim.NewOffscreenWith(gunim.WindowOptions{Size: geom.Sz(size.W*zoom, size.H*zoom), Theme: appTheme(), Zoom: zoom})
			if err := mount(w, nil); err != nil {
				t.Fatal(err)
			}
			for range 30 {
				w.Frame(time.Second / 60)
			}
		}
	}
}

// Every node the screen is built of is one of gunim's stock widgets: the port stays a check of what gunim gives an
// app, and a part gunim lacks is left out of it.
func TestScreenIsStock(t *testing.T) {
	const stock = "github.com/marrasen/gunim/widget"
	var walk func(n gunim.Node, path string)
	walk = func(n gunim.Node, path string) {
		typ := reflect.TypeOf(n)
		for typ.Kind() == reflect.Pointer {
			typ = typ.Elem()
		}
		if typ.PkgPath() != stock {
			t.Errorf("%s%s is from %q, not %s", path, typ.Name(), typ.PkgPath(), stock)
		}
		if c, ok := n.(gunim.Composite); ok {
			for _, kid := range c.Children() {
				walk(kid, path+typ.Name()+" > ")
			}
		}
	}
	walk(screen().root, "")
}

// The tooltip stands over the "New link" button at both zooms once it has moved there, as the mockup's does: its
// card's right edge on the button's, and its arrow's point the theme's gap over the button's top.
func TestTheTipStandsOverItsButton(t *testing.T) {
	th := theme.NewLive(appTheme())
	gap, arrow := widget.TooltipGap.Get(th), widget.TooltipArrow.Get(th)
	for _, zoom := range []float32{1, 2} {
		w := gunim.NewOffscreenWith(gunim.WindowOptions{Size: geom.Sz(pageW*zoom, pageH*zoom), Theme: appTheme(), Zoom: zoom})
		var got struct {
			s  *sharing
			u  *gunim.UI
			ok bool
		}
		if err := mount(w, func(s *sharing, u *gunim.UI, ok bool) { got.s, got.u, got.ok = s, u, ok }); err != nil {
			t.Fatal(err)
		}
		for range 5 {
			w.Frame(time.Second / 60)
		}
		if err := w.Client().Update("screen", struct{}{}); err != nil {
			t.Fatal(err)
		}
		for range 120 {
			w.Frame(time.Second / 60)
		}
		if !got.ok {
			t.Fatalf("zoom %g: the tooltip found no button", zoom)
		}
		b, _ := got.u.Bounds(got.s.newLink)
		tip, _ := got.u.Bounds(got.s.tip)
		m := got.s.tip.PopupPadding().Left
		if d := b.Min.Y - (tip.Max.Y - m + arrow); math.Abs(float64(d-gap)) > 0.01 {
			t.Errorf("zoom %g: the arrow's point stands %g over the button, want %g", zoom, d, gap)
		}
		if d := b.Max.X - (tip.Max.X - m); math.Abs(float64(d)) > 0.01 {
			t.Errorf("zoom %g: the card's right edge stands %g from the button's", zoom, d)
		}
		view, _ := got.u.Bounds(got.s.scroll)
		content, _ := got.u.Bounds(got.s.content)
		t.Logf("zoom %g: the Access page is %g tall in a %g view", zoom, content.Size().H, view.Size().H)
	}
}

package desktop

import (
	"testing"
	"time"

	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
)

// An ordinary window that is Owned is a transient window of its parent's, which the window manager keeps in front
// of the parent; one that is not has no owner. A saved place still places it.
func TestAnOwnedWindowIsATransientOfItsParent(t *testing.T) {
	if display == nil {
		t.Skip("no display")
	}
	p, err := display.NewWindow(driver.Options{Title: "gunim test", Size: geom.Sz(200, 120)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = p.Close() }()
	parent, ok := p.(*Window)
	if !ok {
		t.Fatalf("the window is a %T", p)
	}
	var ph uintptr
	if err := display.call(func() (err error) { ph, err = parent.gw.GetX11Window(); return err }); err != nil {
		t.Fatal(err)
	}
	var work geom.Rect
	for _, m := range display.Monitors() {
		if m.Primary {
			work = m.WorkArea
		}
	}
	saved := geom.Rc(work.Min.X+90, work.Min.Y+110, 240, 160)
	for _, owned := range []bool{false, true} {
		dw, err := display.NewWindow(driver.Options{Title: "gunim owned", Parent: parent, Size: geom.Sz(160, 100), Owned: owned,
			Place: &driver.Placement{Bounds: saved}})
		if err != nil {
			t.Fatal(err)
		}
		w, ok := dw.(*Window)
		if !ok {
			t.Fatalf("the window is a %T", dw)
		}
		var owner uintptr
		if err := display.call(func() (err error) { owner, err = w.gw.Owner(); return err }); err != nil {
			t.Fatal(err)
		}
		var at driver.Placement
		if owned && work.Size().W >= 400 {
			r, _ := dw.(driver.PlacementReader)
			deadline := time.Now().Add(3 * time.Second)
			for {
				at, _ = r.Placement()
				if at.Bounds.Size() == saved.Size() || time.Now().After(deadline) {
					break
				}
				time.Sleep(20 * time.Millisecond)
			}
			if d := at.Bounds.Min.Sub(saved.Min); abs(d.X) > 2 || abs(d.Y) > 2 || at.Bounds.Size() != saved.Size() {
				t.Errorf("an owned window opened at %v, want its place %v", at.Bounds, saved)
			}
		}
		_ = dw.Close()
		switch {
		case owned && owner != ph:
			t.Errorf("an owned window is a transient of %#x, want %#x", owner, ph)
		case !owned && owner != 0:
			t.Errorf("a window is a transient of %#x, want none", owner)
		}
	}
}

// An owned popup belongs to its parent, so the window manager stacks it with the parent. One that must be seen past the
// screen's edge or over a menu belongs to none and stays above every window.
func TestAnOwnedPopupIsATransientOfItsParent(t *testing.T) {
	if display == nil {
		t.Skip("no display")
	}
	open := func(o driver.Options) *Window {
		dw, err := display.NewWindow(o)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = dw.Close() })
		w, ok := dw.(*Window)
		if !ok {
			t.Fatalf("the window is a %T", dw)
		}
		return w
	}
	parent := open(driver.Options{Title: "gunim test", Size: geom.Sz(200, 120)})
	popup := func(p *Window, owned, passthrough bool) *Window {
		return open(driver.Options{Kind: driver.KindPopup, Parent: p, Size: geom.Sz(90, 80), Over: true, Owned: owned,
			Passthrough: passthrough})
	}
	menu, owned := popup(parent, false, false), popup(parent, true, false)
	for _, tt := range []struct {
		name  string
		w     *Window
		owner *Window
	}{
		{"a menu", menu, nil},
		{"an owned popup", owned, parent},
		{"an owned popup of an owned one", popup(owned, true, false), owned},
		{"an owned popup of a menu", popup(menu, true, false), nil},
		{"an owned picture", popup(parent, true, true), nil},
	} {
		var got, want uintptr
		if err := display.call(func() (err error) {
			if tt.owner != nil {
				if want, err = tt.owner.gw.GetX11Window(); err != nil {
					return err
				}
			}
			got, err = tt.w.gw.Owner()
			return err
		}); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%s is a transient of %#x, want %#x", tt.name, got, want)
		}
	}
}

// An owned popup goes to the place and size asked, with a new shadow and size at once, and again after it was hidden.
// With a window manager running, that is up to it too.
func TestAnOwnedPopupTakesItsSizeAndPlace(t *testing.T) {
	if display == nil {
		t.Skip("no display")
	}
	dp, err := display.NewWindow(driver.Options{Title: "gunim test", Size: geom.Sz(300, 200)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = dp.Close() }()
	dw, err := display.NewWindow(driver.Options{Kind: driver.KindPopup, Parent: dp, Size: geom.Sz(120, 100), Over: true, Owned: true,
		Shadow: geom.Uniform(10), Anchor: geom.Rc(20, 20, 0, 0)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = dw.Close() }()
	p, w := dp.(*Window), dw.(*Window)
	bounds := func(at geom.Point, size geom.Size) (got, want [4]int) {
		if err := display.call(func() error {
			px, py, err := p.gw.GetPos()
			if err != nil {
				return err
			}
			f := p.coordsPerLogical()
			ww, wh := w.coords(size)
			want = [4]int{int(float32(px) + at.X*f), int(float32(py) + at.Y*f), ww, wh}
			if got[0], got[1], err = w.gw.GetPos(); err != nil {
				return err
			}
			got[2], got[3], err = w.gw.GetSize()
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return got, want
	}
	check := func(when string, at geom.Point, size geom.Size) {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
		for {
			got, want := bounds(at, size)
			if got == want {
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("%s the popup is at %v, want %v", when, got, want)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	check("opened,", geom.Pt(20, 20), geom.Sz(120, 100))
	place := func(at geom.Point, size geom.Size, shadow float32) {
		w.SetShadow(geom.Uniform(shadow))
		if err := w.Place(geom.Rect{Min: at, Max: at}, size); err != nil {
			t.Fatal(err)
		}
	}
	place(geom.Pt(40, 30), geom.Sz(180, 150), 25)
	check("grown,", geom.Pt(40, 30), geom.Sz(180, 150))
	if err := w.Hide(); err != nil {
		t.Fatal(err)
	}
	place(geom.Pt(10, 15), geom.Sz(140, 110), 5)
	if err := w.Show(); err != nil {
		t.Fatal(err)
	}
	check("shown again,", geom.Pt(10, 15), geom.Sz(140, 110))
}

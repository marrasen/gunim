package widget

import (
	"fmt"
	"image"
	"slices"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
)

// album is a program's pictures, by name, which it deletes from and inserts into; photo hands out the picture at a
// place as it stands now.
type album struct {
	names []string
	asks  []string
}

func newAlbum(n int) *album {
	a := &album{}
	for i := range n {
		a.names = append(a.names, fmt.Sprintf("Picture %d", i))
	}
	return a
}

func (a *album) photo(i int, want image.Point) Photo {
	a.asks = append(a.asks, a.names[i])
	return Photo{Size: image.Pt(800, 600), Alt: a.names[i], Image: paint.NewImage(image.NewRGBA(image.Rect(0, 0, 4, 3)))}
}

func (a *album) key(i int) Key { return Key(a.names[i]) }

// doubleTap taps twice at p, as a finger zooming.
func doubleTap(w *gunim.Window, p geom.Point) {
	w.Input(input.PointerDown{Pos: p, Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: time.Now()})
	w.Input(input.PointerUp{Pos: p, Button: input.ButtonPrimary, Touch: true, Time: time.Now()})
	w.Input(input.PointerDown{Pos: p, Button: input.ButtonPrimary, Clicks: 2, Touch: true, Time: time.Now()})
	w.Input(input.PointerUp{Pos: p, Button: input.ButtonPrimary, Touch: true, Time: time.Now()})
}

// Without Key, a picture deleted or inserted is asked for again at every place kept, so the place shown shows what is
// there now.
func TestAPhotoPagerWithoutKeysAsksAgainAfterADelete(t *testing.T) {
	a := newAlbum(10)
	p := NewPhotoPager(10, a.photo)
	w, run := stage(t, &frame{child: p, size: geom.Sz(400, 560)})
	run(2)
	do(t, w, func(u *gunim.UI) { p.SetPage(5, u) })
	run(60)
	a.names = slices.Delete(a.names, 5, 6)
	do(t, w, func(u *gunim.UI) { p.SetLen(9, u) })
	run(60)
	for i := 4; i <= 6; i++ {
		if got := p.kept[i].Alt; got != a.names[i] {
			t.Fatalf("after deleting picture 5, place %d shows %q, want %q", i, got, a.names[i])
		}
	}
}

// With Key, the picture shown stays shown, zoomed as it was, as pictures before it are deleted and inserted, and
// those kept beside it that are still there are not asked for again; where the picture shown is deleted, the one in
// its place shows, fitted.
func TestAPhotoPagerWithKeysKeepsThePictureShown(t *testing.T) {
	a := newAlbum(10)
	p := NewPhotoPager(10, a.photo)
	p.Key = a.key
	w, run := stage(t, &frame{child: p, size: geom.Sz(400, 560)})
	run(2)
	do(t, w, func(u *gunim.UI) { p.SetPage(5, u) })
	run(60)
	doubleTap(w, geom.Pt(200, 280))
	run(60)
	z := p.Zoom()

	// Two before it deleted.
	a.names = slices.Delete(a.names, 1, 3)
	a.asks = nil
	do(t, w, func(u *gunim.UI) { p.SetLen(8, u) })
	run(60)
	if p.Page() != 3 || p.kept[3].Alt != "Picture 5" || p.Zoom() != z {
		t.Fatalf("with two before it deleted, page %d shows %q zoomed %.2f, want page 3, Picture 5, zoomed %.2f",
			p.Page(), p.kept[3].Alt, p.Zoom(), z)
	}
	if slices.Contains(a.asks, "Picture 5") || slices.Contains(a.asks, "Picture 4") || slices.Contains(a.asks, "Picture 6") {
		t.Fatalf("the pictures kept were asked for again: %v", a.asks)
	}
	// One inserted before it, as a picture just taken.
	a.names = slices.Insert(a.names, 0, "New picture")
	do(t, w, func(u *gunim.UI) { p.SetLen(9, u) })
	run(60)
	if p.Page() != 4 || p.kept[4].Alt != "Picture 5" || p.Zoom() != z {
		t.Fatalf("with one inserted before it, page %d shows %q zoomed %.2f", p.Page(), p.kept[4].Alt, p.Zoom())
	}
	// The picture shown deleted: the next takes its place, fitted.
	a.names = slices.Delete(a.names, 4, 5)
	do(t, w, func(u *gunim.UI) { p.SetLen(8, u) })
	run(60)
	if p.Page() != 4 || p.kept[4].Alt != "Picture 6" || p.Zoom() != 1 {
		t.Fatalf("with it deleted, page %d shows %q zoomed %.2f, want page 4, Picture 6, fitted", p.Page(),
			p.kept[4].Alt, p.Zoom())
	}
	for i, k := range p.kept {
		if k.Alt != a.names[i] {
			t.Fatalf("place %d shows %q, want %q", i, k.Alt, a.names[i])
		}
	}
}

// Asked for again at a larger size, a picture the program is still decoding keeps showing the one decoded before,
// as it does through a Refresh that has no picture yet.
func TestAPhotoPagerKeepsItsPictureWhileALargerOneDecodes(t *testing.T) {
	decoded := map[int]image.Point{}
	ready := false
	pic := func(i int, want image.Point) Photo {
		ph := Photo{Size: image.Pt(8000, 6000)}
		if d, ok := decoded[i]; !ok || ready {
			decoded[i] = want
			ph.Image = paint.NewImage(image.NewRGBA(image.Rect(0, 0, want.X, want.Y)))
		} else if d.X >= want.X {
			ph.Image = paint.NewImage(image.NewRGBA(image.Rect(0, 0, d.X, d.Y)))
		}
		return ph
	}
	p := NewPhotoPager(10, pic)
	w, run := stage(t, &frame{child: p, size: geom.Sz(400, 560)})
	run(2)
	doubleTap(w, geom.Pt(200, 280))
	run(60)
	if p.kept[0].Image == nil {
		t.Fatal("zoomed in, the picture shown went blank while the larger one decodes")
	}
	do(t, w, func(u *gunim.UI) { p.Refresh(0, u) })
	run(1)
	if img := p.kept[0].Image; img == nil {
		t.Fatal("a Refresh with the larger picture still on its way blanked the picture")
	}
	ready = true
	do(t, w, func(u *gunim.UI) { p.Refresh(0, u) })
	run(1)
	if w, _ := p.kept[0].Image.Size(); w < 900 {
		t.Fatalf("the larger picture came, %d wide, want 1000", w)
	}
}

// Turned while zoomed in, the picture is held to its limits in the new view.
func TestAPhotoPagerTurnedWhileZoomedStaysWithinItsLimits(t *testing.T) {
	lab := &photoLab{ready: true}
	p := NewPhotoPager(10, lab.photo)
	fr := &frame{child: p, size: geom.Sz(560, 400)}
	w, run := stage(t, fr)
	run(2)
	doubleTap(w, geom.Pt(200, 280))
	run(60)
	pagerDrag(w, run, geom.Pt(100, 50), geom.Pt(400, 390), 10, true)
	run(30)
	do(t, w, func(u *gunim.UI) { fr.size = geom.Sz(400, 560); u.Invalidate() })
	run(60)
	lim := p.panLimit(p.fit(p.at), p.Zoom())
	if abs32(p.panX.Value()) > lim.X+0.5 || abs32(p.panY.Value()) > lim.Y+0.5 {
		t.Fatalf("turned, the picture stands at %v, past its limits %v", p.shown(), lim)
	}
}

// Zoomed in on one picture after another, the pager holds no picture larger than the screen but the one shown: one
// zoomed and left, or zoomed back out, is asked for again at the size it shows at.
func TestAPhotoPagerHoldsOnlyTheOneShownLargerThanTheScreen(t *testing.T) {
	lab := &photoLab{ready: true}
	p := NewPhotoPager(10, lab.photo)
	w, run := stage(t, &frame{child: p, size: geom.Sz(400, 560)})
	run(2)
	check := func(when string) {
		t.Helper()
		for i, k := range p.kept {
			fit := p.want(i, 1)
			w, h := k.Image.Size()
			if (i != p.at || p.Zoom() <= 1) && (w > fit.X*3/2 || h > fit.Y*3/2) {
				t.Fatalf("%s: picture %d holds %d by %d pixels, the screen's is %v", when, i, w, h, fit)
			}
		}
	}
	for i := range 4 {
		doubleTap(w, geom.Pt(200, 280))
		run(60)
		do(t, w, func(u *gunim.UI) { p.zoomTo(5, geom.Pt(200, 280), false, u) })
		run(30)
		if w, _ := p.kept[p.at].Image.Size(); w < 1900 {
			t.Fatalf("picture %d zoomed in five times holds %d pixels across, want 2000", p.at, w)
		}
		do(t, w, func(u *gunim.UI) { p.SetPage(i+1, u) })
		run(60)
		check(fmt.Sprintf("after zooming picture %d and going on", i))
	}
	doubleTap(w, geom.Pt(200, 280))
	run(60)
	doubleTap(w, geom.Pt(200, 280))
	run(60)
	check("zoomed in and back out")
}

// Without OnDismiss, Back and Escape pass on once there is nothing to zoom out or put away; a second finger coming
// down after a long drag down closes nothing; and with no photo func the pager shows its ground alone.
func TestAPhotoPagerPassesBackOnAndClosesOnlyForTheUser(t *testing.T) {
	lab := &photoLab{ready: true}
	p := NewPhotoPager(10, lab.photo)
	w, run := stage(t, &frame{child: p, size: geom.Sz(400, 560)})
	run(2)
	if p.TakesBack() || p.TakesEscape(nil) {
		t.Fatal("fitted, with no details and no OnDismiss, the pager takes Back")
	}
	doubleTap(w, geom.Pt(200, 280))
	run(60)
	if !p.TakesBack() {
		t.Fatal("zoomed in, the pager does not take Back to zoom out")
	}
	took := false
	do(t, w, func(u *gunim.UI) { took = p.Handle(input.HistoryStep{Time: time.Now()}, u) })
	run(60)
	if !took || p.Zoom() != 1 || p.TakesBack() {
		t.Fatalf("Back took %v, zoomed out to %.2f, and the pager still takes Back: %v", took, p.Zoom(), p.TakesBack())
	}
	do(t, w, func(u *gunim.UI) { took = p.Handle(input.HistoryStep{Time: time.Now()}, u) })
	run(1)
	if took {
		t.Fatal("with nothing to do and no OnDismiss, Back was taken")
	}

	closed := 0
	p.OnDismiss = func(*gunim.UI) gunim.Intent { closed++; return nil }
	at := time.Now()
	w.Input(input.PointerDown{Pos: geom.Pt(200, 200), Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: at})
	for i := 1; i <= 8; i++ {
		w.Input(input.PointerMove{Pos: geom.Pt(200, 200+float32(i)*40), Touch: true,
			Time: at.Add(time.Duration(i) * 16 * time.Millisecond)})
		run(1)
	}
	// A second finger: the engine lets the first go at Away, and a pinch starts.
	w.Input(input.PointerUp{Pos: input.Away, Button: input.ButtonPrimary, Touch: true, Time: at.Add(150 * time.Millisecond)})
	w.Input(input.Pinch{Pos: geom.Pt(200, 400), Scale: 1, Phase: input.PinchStart, Time: at.Add(150 * time.Millisecond)})
	w.Input(input.Pinch{Pos: geom.Pt(200, 400), Scale: 1, Phase: input.PinchEnd, Time: at.Add(300 * time.Millisecond)})
	run(60)
	if closed != 0 || p.drop.Value() != 0 {
		t.Fatalf("a second finger after a long drag down closed the pager %d times, the picture %.1f down", closed,
			p.drop.Value())
	}

	// With every picture deleted, Back and Escape still close the pager.
	p.SetLen(0, nil)
	run(2)
	if !p.TakesBack() || !p.TakesEscape(nil) {
		t.Fatal("with no pictures left and OnDismiss set, the pager does not take Back")
	}
	w.Input(driver.BackAsked{Time: time.Now()})
	run(1)
	do(t, w, func(u *gunim.UI) { u.Focus(p) })
	run(1)
	w.Input(input.KeyPress{Key: input.KeyEscape, Time: time.Now()})
	run(1)
	if closed != 2 {
		t.Fatalf("with no pictures left, Back and Escape closed the pager %d times, want 2", closed)
	}

	empty := NewPhotoPager(5, nil)
	w2, run2 := stage(t, &frame{child: empty, size: geom.Sz(400, 560)})
	run2(3)
	pagerDrag(w2, run2, geom.Pt(300, 280), geom.Pt(50, 280), 6, true)
	run2(30)
	var pt paint.Painter
	empty.Paint(&pt, gunim.Frame{Scale: 1, Theme: empty.th}, geom.Sz(400, 560), gunim.Children{})
	for _, op := range pt.Ops() {
		if r, ok := op.(*paint.RRectOp); ok && r.Rect.Size() != geom.Sz(400, 560) {
			t.Fatalf("with no photo func the pager drew %v, more than its ground", r.Rect)
		}
		if _, ok := op.(*paint.ImageOp); ok {
			t.Fatal("with no photo func the pager drew a picture")
		}
	}
}

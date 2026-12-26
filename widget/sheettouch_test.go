package widget

import (
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/theme"
)

// touchSheet mounts a sheet titled title over a page in a phone window 412 wide, in th, and counts its dismissals.
func touchSheet(t *testing.T, th theme.Theme, title string) (s *BottomSheet, w *gunim.Window, g *grab, run func(int), shut *int) {
	t.Helper()
	g = &grab{child: Column(NewLabel("Field notes"))}
	w = gunimtest.NewWith(t, gunim.WindowOptions{Size: geom.Sz(412, 800), Root: NewSurface(), Theme: th})
	w.PaintWhenLooked(false)
	gunim.RegisterView(w, "phone", func(struct{}) gunim.Node { return g }, nil)
	if err := w.Client().Mount(gunim.Root, "phone", "phone", struct{}{}); err != nil {
		t.Fatal(err)
	}
	w.TimeByFrames(true)
	run = func(n int) {
		for range n {
			w.Frame(time.Second / 60)
		}
	}
	run(2)
	s = NewBottomSheet(title, Column(NewLabel("Copy link"), NewLabel("Send to the computer")))
	shut = new(int)
	s.OnDismiss = func(*gunim.UI) gunim.Intent { *shut++; return nil }
	g.ui.Insert(g.ui.Root(), s)
	run(60)
	return s, w, g, run, shut
}

// On a phone the close button's box is a finger's target, 48 square, centred on the cross, and a tap near its edge
// closes the sheet. Elsewhere it stays a small button's size.
func TestASheetsCloseButtonIsAFingersTarget(t *testing.T) {
	s, w, g, run, shut := touchSheet(t, Light().With(Touch()...), "Share")
	r, _ := g.ui.Bounds(s.head.close)
	if abs32(r.Size().W-48) > 0.5 || abs32(r.Size().H-48) > 0.5 {
		t.Fatalf("on a phone the close button is %v", r.Size())
	}
	tap(w, run, geom.Pt(r.Min.X+3, r.Max.Y-3))
	run(30)
	if *shut != 1 {
		t.Fatalf("a tap near the box's corner closed the sheet %d times", *shut)
	}
	d, _, dg, _, _ := touchSheet(t, Light(), "Share")
	if r, _ := dg.ui.Bounds(d.head.close); abs32(r.Size().H-ButtonSmallHeight.Default()) > 0.5 {
		t.Fatalf("on a desktop the close button is %v", r.Size())
	}
}

// A title too long for its row takes two lines, the header grows to hold them, and the body starts under it.
func TestASheetsLongTitleTakesTwoLines(t *testing.T) {
	long := "Send the 214 field notes to the computer in the shed"
	s, _, g, _, _ := touchSheet(t, theme.ScaleText(Light().With(Touch()...), 2), long)
	short, _, _, _, _ := touchSheet(t, theme.ScaleText(Light().With(Touch()...), 2), "Share")
	if n := len(s.titleText.p.Lines); n != 2 || s.rowH <= short.rowH {
		t.Fatalf("the long title takes %d lines in a row %v high, the short one's being %v", n, s.rowH, short.rowH)
	}
	body, _ := g.ui.Bounds(s.body)
	if body.Min.Y < s.panel.Min.Y+s.header-0.5 {
		t.Fatalf("the body starts at %v, inside the header, which ends at %v", body.Min.Y, s.panel.Min.Y+s.header)
	}
}

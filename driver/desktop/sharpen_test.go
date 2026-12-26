//go:build !js

package desktop

import (
	"image/color"
	"testing"
	"time"

	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
)

// stripes is a settled Shape of one-pixel columns, covered and clear by turns: drawn stretched, its columns blur.
type stripes struct{}

func (stripes) Coverage(w, h int) []byte {
	b := make([]byte, w*h)
	for i := range b {
		if i%w%2 == 0 {
			b[i] = 255
		}
	}
	return b
}

func (stripes) Settled() bool { return true }

// A frame that resizes a big mask draws it stretched; the window then draws that frame again by itself, with the
// mask sharp, though the engine sends no frame more. The redraw reports no frame shown, since the engine waits for
// none.
func TestABigMaskDrawnStretchedSharpensWithNoNewFrame(t *testing.T) {
	if display == nil {
		t.Skip("no display")
	}
	// The display's profile is left out, so the stripes read pure red.
	dw, err := display.NewWindow(driver.Options{Title: "gunim sharpen", Size: geom.Sz(600, 400), NoColorManagement: true})
	if err != nil {
		t.Fatal(err)
	}
	w, ok := dw.(*Window)
	if !ok {
		t.Fatalf("NewWindow returned a %T", dw)
	}
	defer func() { _ = w.Close() }()

	type frame struct {
		pix  []byte
		w, h int
	}
	got := make(chan frame, 4)
	w.mu.Lock()
	w.readback = func(pix []byte, fw, fh int) {
		select {
		case got <- frame{pix, fw, fh}:
		default:
		}
	}
	w.mu.Unlock()
	// sharp reports whether the frame's row 100 from the top runs red, black, red for the mask's first 40 pixels.
	sharp := func(f frame) bool {
		row := (f.h - 1 - 100) * f.w * 4
		for x := range 40 {
			want := x%2 == 0
			if r := f.pix[row+x*4]; want && r != 0xff || !want && r != 0 {
				return false
			}
		}
		return true
	}
	ops := func(width float32) []paint.Op {
		return []paint.Op{
			&paint.RRectOp{Rect: geom.Rect{Max: w.Size().Point()}, Fill: paint.Solid(color.NRGBA{A: 0xff}),
				Transform: paint.Identity},
			&paint.MaskOp{Shape: stripes{}, Rect: geom.Rc(0, 0, width, 300), Color: color.NRGBA{R: 0xff, A: 0xff},
				Transform: paint.Identity},
		}
	}
	next := func() frame {
		t.Helper()
		select {
		case f := <-got:
			return f
		case <-time.After(5 * time.Second):
			t.Fatal("no frame drawn")
		}
		return frame{}
	}
	// draw draws the mask width wide, and returns the frame and when its Present was called.
	draw := func(width float32) (frame, time.Time) {
		t.Helper()
		at := time.Now()
		if err := w.Present(ops(width), []geom.Rect{paint.Everything}); err != nil {
			t.Fatal(err)
		}
		f := next()
		<-w.Presented()
		return f, at
	}
	f, made := draw(400)
	if !sharp(f) {
		t.Fatal("the mask's first frame drew stretched")
	}
	// A frame that resizes the mask draws its nearest size stretched, unless that was made bigMaskStale or more
	// before, in the render package: then the frame makes it at its own size, sharp. A busy machine can take that
	// long between two frames, so a frame drawn sharp that late tries again, at a new width.
	const stale = 250 * time.Millisecond
	for width := float32(420); ; width += 20 {
		f, at := draw(width)
		if !sharp(f) {
			break
		}
		if since := time.Since(made); since < stale {
			t.Fatalf("a frame %v after the mask was made, %v wide, drew it sharp, not stretched", since, width)
		}
		if width >= 800 {
			t.Fatal("every frame came too late to draw the mask stretched")
		}
		made = at
	}
	if !sharp(next()) {
		t.Error("the window drew the resized mask again, still stretched")
	}
	select {
	case <-w.Presented():
		t.Error("the window reported its own redraw as a frame shown")
	case <-time.After(100 * time.Millisecond):
	}
}

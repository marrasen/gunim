//go:build !js

package desktop

import (
	"image"
	"math"
	"slices"

	"github.com/marrasen/gunim/geom"
)

// SetPointerRegion implements [driver.PointerRegioner].
func (w *Window) SetPointerRegion(rects []geom.Rect) {
	rects = slices.Clone(rects)
	w.d.post(func() {
		if w.closed {
			return
		}
		w.region, w.regionSet = rects, rects != nil
		w.applyRegion()
	})
}

// applyRegion hands the window's pointer region to the system, in the window's own coordinates, each rectangle
// grown out to whole ones. It runs on the main thread.
func (w *Window) applyRegion() {
	if !w.regionSet {
		_ = w.gw.SetInputRegion(nil)
		w.tellMargin(nil)
		return
	}
	f := w.coordsPerLogical()
	px := make([]image.Rectangle, 0, len(w.region))
	for _, r := range w.region {
		if r.Empty() {
			continue
		}
		px = append(px, image.Rect(
			int(math.Floor(float64(r.Min.X*f))), int(math.Floor(float64(r.Min.Y*f))),
			int(math.Ceil(float64(r.Max.X*f))), int(math.Ceil(float64(r.Max.Y*f)))))
	}
	_ = w.gw.SetInputRegion(px)
	w.tellMargin(px)
}

// tellMargin tells the window manager of an owned popup's margin, the part round where it takes the pointer, in screen
// coordinates. The margin holds only a shadow, so it may lie past the screen's edge. Only on Linux is a popup marked
// owned.
func (w *Window) tellMargin(takes []image.Rectangle) {
	if !w.owned {
		return
	}
	var card image.Rectangle
	for _, r := range takes {
		card = card.Union(r)
	}
	if card.Empty() && w.regionSet {
		// Hidden, to open again: the margin stands until the next popup's is known
		return
	}
	var m [4]int
	if w.regionSet {
		m = [4]int{max(0, card.Min.X), max(0, card.Min.Y), max(0, w.askedW-card.Max.X), max(0, w.askedH-card.Max.Y)}
	}
	if m == w.margin {
		return
	}
	w.margin = m
	_ = setShadowMargin(w, m[0], m[1], m[2], m[3])
	// It may have been moved to bring the margin onto the screen
	_ = w.attachSized(w.anchor, w.askedW, w.askedH)
}

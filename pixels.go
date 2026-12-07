package gunim

import (
	"errors"
	"fmt"
	"image"
	"math"

	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
)

// Pixels draws the last frame of a window from [NewOffscreen] with the renderer a window on a display uses, and
// returns it, for a test that looks at what the window shows. Text draws as the system draws it in a window on a
// display. The popups open over the window, such as a menu, a tooltip or a picker, lie over it where they sit, as
// [Client.Shot] lays them for a window on a display. A popup that reaches past the window's edge makes the picture
// larger, and what lies outside every window is transparent. The window's own pixels keep their places: the
// picture's bounds start at 0, 0, or before it where a popup reaches past the window's left or top edge. It must be
// called from the goroutine calling [Window.Frame]. It opens a hidden window for its GL context the first time. It fails with [ErrNoPixels] for a
// window on a display, on macOS and Android, where no display or OpenGL is at hand, and in a process with a window
// on a display; any other failure is its own.
func (w *Window) Pixels() (*image.RGBA, error) {
	o := w.Offscreen()
	if o == nil {
		return nil, ErrNoPixels
	}
	defer w.drive()()
	img, err := o.Pixels()
	if errors.Is(err, driver.ErrCannotDraw) {
		return nil, fmt.Errorf("%w: %w", ErrNoPixels, err)
	}
	if err != nil {
		return nil, err
	}
	frames, at := []*image.RGBA{img}, []image.Point{screenPoint(o)}
	for i, p := range w.ui.offscreenPopups() {
		pimg, err := p.Pixels()
		if err != nil {
			return nil, fmt.Errorf("gunim: pixels: popup %d: %w", i+1, err)
		}
		frames, at = append(frames, pimg), append(at, screenPoint(p))
	}
	out := layFrames(frames, at)
	// The window's top-left corner stays at 0, 0.
	var least image.Point
	for i, f := range frames {
		m := f.Bounds().Min.Add(at[i].Sub(at[0]))
		least = image.Pt(min(least.X, m.X), min(least.Y, m.Y))
	}
	out.Rect = out.Rect.Add(least)
	return out, nil
}

// offscreenPopups returns the offscreen windows of the popups showing, in the order they opened, as [UI.shotParts]
// takes them: open, staying open, shown, and drawn at least once.
func (u *UI) offscreenPopups() []*driver.OffscreenWindow {
	var out []*driver.OffscreenWindow
	for _, s := range u.popups {
		ow, ok := s.dw.(*driver.OffscreenWindow)
		if !ok || s.closing || ow.Hidden() || ow.Ops() == nil {
			continue
		}
		out = append(out, ow)
	}
	return out
}

// screenPoint returns where w's top-left corner sits on its pretend screen, in whole pixels.
func screenPoint(w *driver.OffscreenWindow) image.Point {
	p := w.ToScreen(geom.Point{})
	return image.Pt(int(math.Round(float64(p.X))), int(math.Round(float64(p.Y))))
}

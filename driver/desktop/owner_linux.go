package desktop

import "github.com/marrasen/gunim/internal/glfw"

// own has popup w stay just above p, under any window in front of p. It runs on the main thread, before w is shown.
//
// The window manager then stacks w, and also keeps it on the screen. So a popup the pointer passes through, a picture
// such as a glow that may reach past the screen's edges, is left above every window. So is one opened from a popup that
// is above every window itself, as a menu: it would open under it.
func own(w, p *Window) error {
	if attrib(w.gw, glfw.MousePassthrough) || p.popup && !p.owned {
		return nil
	}
	if err := w.gw.SetOwner(p.gw); err != nil {
		return err
	}
	w.owned = true
	return nil
}

// setShadowMargin tells the window manager which part of popup w, inside its edges, is only shadow.
func setShadowMargin(w *Window, left, top, right, bottom int) error {
	return w.gw.SetShadowMargin(left, top, right, bottom)
}

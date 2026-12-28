package desktop

// own does nothing where a popup stays above every window.
func own(*Window, *Window) error { return nil }

// setShadowMargin does nothing where no window manager moves a popup.
func setShadowMargin(*Window, int, int, int, int) error { return nil }

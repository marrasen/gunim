package glfw

import "testing"

// A touchpad turns the wheel by a fraction of a notch at a time, up and down and sideways alike, and the fraction
// reaches the program: whole notches only made a sideways swipe jump and a slow one stand still.
func TestWheelKeepsAFractionOfANotch(t *testing.T) {
	for _, c := range []struct {
		delta int16
		want  float64
	}{
		{-7, -7.0 / 120},
		{4, 4.0 / 120},
		{120, 1},
		{-240, -2},
	} {
		wParam := _WPARAM(uint32(uint16(c.delta)) << 16)
		if got := wheelNotches(wParam); got != c.want {
			t.Errorf("a turn of %d: %v notches, want %v", c.delta, got, c.want)
		}
	}
}

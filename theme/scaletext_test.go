package theme

import (
	"testing"
	"time"
)

var (
	body  = FontSize("test.text.body", 14)
	title = FontSize("test.text.title", 20)
)

func TestScaleTextScalesEveryFontSize(t *testing.T) {
	th := Make("app", Set(title, 24), Set(pad, 10))
	big := ScaleText(th, 1.5)
	if got := body.In(big); got != 21 {
		t.Errorf("body = %v, want its default 14 scaled to 21", got)
	}
	if got := title.In(big); got != 36 {
		t.Errorf("title = %v, want the theme's 24 scaled to 36", got)
	}
	if got := pad.In(big); got != 10 {
		t.Errorf("pad = %v, want 10: a plain length keeps its size", got)
	}
	if got := title.In(th); got != 24 {
		t.Errorf("the theme scaled from has title %v, want 24 left as it was", got)
	}
	if big.Name != "app" {
		t.Errorf("the scaled theme is named %q, want app", big.Name)
	}
}

func TestAFontSizeIsALength(t *testing.T) {
	info, ok := Lookup("test.text.body")
	if !ok || info.Kind != KindLength {
		t.Fatalf("Lookup = %+v, %v; want a length", info, ok)
	}
}

// A size asked for in half pixels, at the scale px / size, draws at exactly that, through In, Get and a glide's end.
func TestAScaleForASizeInHalfPixelsDrawsItExactly(t *testing.T) {
	missed := 0
	for size := float32(8); size <= 32; size += 0.5 {
		shaped := Make("app", Set(body, size))
		for px := float32(6); px <= 64; px += 0.5 {
			th := ScaleText(shaped, px/size)
			if got := body.In(th); got != px {
				missed++
				if missed <= 5 {
					t.Errorf("shaped at %v, a scale of %v/%v draws %v", size, px, size, got)
				}
			}
		}
	}
	if missed > 0 {
		t.Fatalf("%d sizes missed", missed)
	}
	// Through a glide from 15 to 16 the size never passes 16, and ends on it.
	shaped := Make("app", Set(body, 15))
	l := NewLive(shaped)
	if got := body.Get(l); got != 15 {
		t.Fatalf("before the switch the size is %v", got)
	}
	l.Use(ScaleText(shaped, float32(16)/15))
	last := float32(15)
	for i := range 240 {
		l.Step(time.Second / 120)
		got := body.Get(l)
		if got < last || got > 16 {
			t.Fatalf("frame %d: the size went from %v to %v", i, last, got)
		}
		last = got
	}
	if last != 16 {
		t.Fatalf("the glide ends at %v, want 16", last)
	}
}

// A scale lands every size on a 64th of a pixel, as Chrome lays boxes out.
func TestAScaledSizeLandsOnA64thOfAPixel(t *testing.T) {
	for _, s := range []float32{1.07, 1.15, 1.25, 0.85, 16.0 / 15} {
		got := body.In(ScaleText(Make("app", Set(body, 15)), s))
		if v := got * 64; v != float32(int(v)) {
			t.Errorf("15 at %v draws %v, off the 64ths", s, got)
		}
		if d := got - 15*s; d > 1.0/128 || d < -1.0/128 {
			t.Errorf("15 at %v draws %v, %v from %v", s, got, d, 15*s)
		}
	}
}

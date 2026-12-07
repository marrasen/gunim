package widget

import (
	"image/color"
	"testing"
)

func TestInkOnKeepsWhiteOnBlue(t *testing.T) {
	white := color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	if got := InkOn(Accent.Default(), white); got != white {
		t.Errorf("white on the usual accent became %v", got)
	}
}

func TestInkOnTurnsDarkOnPaleBlue(t *testing.T) {
	white := color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	if got := InkOn(color.NRGBA{R: 0x84, G: 0xc5, B: 0xff, A: 0xff}, white); got == white {
		t.Fatal("white stayed on a pale blue")
	}
}

func TestInkOnTurnsDarkOnYellow(t *testing.T) {
	white := color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	yellow := color.NRGBA{R: 0xff, G: 0xd0, B: 0x74, A: 0xff}
	got := InkOn(yellow, white)
	if got == white {
		t.Fatal("white stayed on yellow")
	}
	if c := contrastOf(yellow, got); c < 4.5 {
		t.Errorf("the ink on yellow reads at %.1f:1", c)
	}
}

package audioui

import (
	"image/color"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
	"github.com/marrasen/gunim/widget"
)

// A light theme colours the audio pieces' text and guides, through widget's Ink alone.
func TestALightThemeColoursTheAudioPieces(t *testing.T) {
	light := theme.NewLive(widget.Light())
	ink := widget.Ink.Get(light)
	if ink == widget.Ink.Default() {
		t.Fatal("the light theme leaves widget.Ink at its dark default")
	}
	gain := float32(0)
	f := NewFader(func() float32 { return gain }, nil)
	var p paint.Painter
	f.Paint(&p, gunim.Frame{Scale: 1, Theme: light}, geom.Sz(24, 200), gunim.Children{})
	for _, op := range p.Ops() {
		if r, ok := op.(*paint.RRectOp); ok {
			c := r.Fill.Solid
			if c.R == ink.R && c.G == ink.G && c.B == ink.B && c.A > 0 {
				return
			}
		}
	}
	t.Fatalf("under the light theme the fader drew nothing in its ink %v", ink)
}

// Text in widget's Ink, and what plays, read on the ground behind them in the dark theme and in a light one made with
// Light.
func TestTheAudioPiecesReadOnTheirGroundInBothThemes(t *testing.T) {
	for name, th := range map[string]theme.Theme{
		"dark":  widget.Dark(),
		"light": widget.Light().With(Light...),
	} {
		live := theme.NewLive(th)
		ground := Ground.Get(live)
		if c := paint.ContrastRatio(widget.Ink.Get(live), ground); c < 4.5 {
			t.Errorf("%s: the ink reads at %.1f:1 on the ground, want 4.5:1 or more", name, c)
		}
		for _, tok := range []theme.Token[color.NRGBA]{Sound, Near, Over, Spread, Short} {
			if c := paint.ContrastRatio(tok.Get(live), ground); c < 3 {
				t.Errorf("%s: %s reads at %.1f:1 on the ground, want 3:1 or more", name, tok.Key(), c)
			}
		}
	}
}

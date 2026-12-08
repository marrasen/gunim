package dock

import (
	"image/color"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
	"github.com/marrasen/gunim/widget"
)

// barRects paints b in th, size big, and returns its filled rectangles.
func barRects(b *Bar, th theme.Theme, size geom.Size) []*paint.RRectOp {
	var p paint.Painter
	b.Paint(&p, gunim.Frame{Theme: theme.NewLive(th), Scale: 1}, size, gunim.Children{})
	var out []*paint.RRectOp
	for _, op := range p.Ops() {
		if r, ok := op.(*paint.RRectOp); ok {
			out = append(out, r)
		}
	}
	return out
}

// A bar draws BarRule across its bottom edge, DividerWidth thick, between its rounded corners, and none while the
// token is clear, as by default. A Plain bar, which stands in a title bar with a rule of its own, draws none.
func TestABarDrawsItsRule(t *testing.T) {
	size := geom.Sz(400, BarHeight.Default())
	rule := color.NRGBA{R: 0x3a, G: 0x40, B: 0x50, A: 0xff}
	if n := len(barRects(NewBar("g", 1), widget.Dark(), size)); n != 1 {
		t.Fatalf("with the rule clear the bar drew %d rectangles, want its fill alone", n)
	}
	for _, c := range []struct {
		name   string
		radius float32
	}{{"rounded", BarRadius.Default()}, {"square", 0}} {
		th := widget.Dark().With(theme.Set(BarRule, rule), theme.Set(BarRadius, c.radius))
		ops := barRects(NewBar("g", 1), th, size)
		if len(ops) != 2 {
			t.Fatalf("%s: with a rule the bar drew %d rectangles, want its fill and the rule", c.name, len(ops))
		}
		w := widget.DividerWidth.Default()
		if got, want := ops[1], geom.Rc(c.radius, size.H-w, size.W-2*c.radius, w); got.Rect != want || got.Fill.Solid != rule {
			t.Fatalf("%s: the rule is %v in %v, want %v in %v", c.name, got.Rect, got.Fill.Solid, want, rule)
		}
		plain := NewBar("g", 1)
		plain.Plain = true
		if n := len(barRects(plain, th, size)); n != 0 {
			t.Fatalf("%s: a plain bar drew %d rectangles, want none: its title bar draws the rule", c.name, n)
		}
	}
}

// The light and contrast themes: the rule stays clear in light, as in dark, and a contrast theme draws it in the
// window text, as it does a title bar's rule.
func TestABarsRuleInTheLightAndContrastThemes(t *testing.T) {
	light := theme.NewLive(widget.Light().With(Light...))
	if c := BarRule.Get(light); c.A != 0 {
		t.Fatalf("the light theme draws a bar's rule in %v, want it clear", c)
	}
	cc := gunim.ContrastColors{Window: color.NRGBA{A: 0xff}, WindowText: color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		Highlight: color.NRGBA{R: 0x8e, G: 0xe3, B: 0xf0, A: 0xff}}
	if c := BarRule.Get(theme.NewLive(theme.Make("contrast", Contrast(cc)...))); c != cc.WindowText {
		t.Fatalf("a contrast theme draws a bar's rule in %v, want the window text %v", c, cc.WindowText)
	}
}

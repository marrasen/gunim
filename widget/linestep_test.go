package widget_test

import (
	"math"
	"slices"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/markdown"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
	"github.com/marrasen/gunim/widget"
)

// paragraph wraps to three lines or more in 200 px at 13 px.
const paragraph = "One-time links expire after twenty four hours, and a new one is made on the next share."

// baselines paints n laid out in c at f and returns the baselines its text sits on, top to bottom.
func baselines(n gunim.Node, c gunim.Constraints, f gunim.Frame) []float32 {
	box := n.Layout(c, f, gunim.Children{})
	var p paint.Painter
	n.Paint(&p, f, box, gunim.Children{})
	var ys []float32
	for _, op := range p.Ops() {
		t, ok := op.(*paint.TextOp)
		if !ok || len(t.Glyphs) == 0 {
			continue
		}
		y := t.Transform.Apply(geom.Pt(0, t.Glyphs[0].At.Y)).Y
		if !slices.ContainsFunc(ys, func(v float32) bool { return math.Abs(float64(v-y)) < 1e-3 }) {
			ys = append(ys, y)
		}
	}
	slices.Sort(ys)
	return ys
}

// The same 13 px Inter paragraph steps the same in every widget that wraps text, at every scale: as a Label steps
// it, which is as Chrome steps `line-height: normal`. A link, on one line, is as tall as a label's line, its
// baseline where the label's first one is.
func TestTextStepsTheSameInEveryWidget(t *testing.T) {
	th := theme.NewLive(theme.Make("test", theme.Set(widget.TextSize, float32(13)), theme.Set(widget.Font, text.Default())))
	const width = 200
	for _, tc := range []struct{ scale, chrome float32 }{{1, 16}, {1.5, 0}, {2, 15.5}} {
		f := gunim.Frame{Scale: tc.scale, Theme: th}
		step := text.Default().LineStep(f.TextStyle(13))
		if tc.chrome != 0 && step != tc.chrome {
			t.Fatalf("at scale %v, 13 px Inter steps %v, and %v in Chrome", tc.scale, step, tc.chrome)
		}
		within := gunim.Constraints{Max: geom.Sz(width, 1000)}
		area := widget.NewTextArea()
		area.SetText(paragraph, nil)
		area.MaxRows = 10
		button := widget.NewButton(paragraph)
		button.Wrap = true
		md := markdown.New(paragraph)
		for name, ys := range map[string][]float32{
			"a label":     baselines(widget.NewLabel(paragraph), within, f),
			"a text area": baselines(area, gunim.Constraints{Max: geom.Sz(width+2*widget.FieldPadding.Get(th), 1000)}, f),
			"a button": baselines(button, gunim.Constraints{Max: geom.Sz(width+2*widget.ButtonPadding.Get(th), 1000)},
				f),
			"rich text": baselines(widget.NewRichText(widget.RichSpan{Text: paragraph}), within, f),
			"markdown":  baselines(md, within, f),
		} {
			if len(ys) < 3 {
				t.Errorf("at scale %v %s set the paragraph on %d lines, want 3 or more", tc.scale, name, len(ys))
				continue
			}
			for i := 1; i < len(ys); i++ {
				if d := ys[i] - ys[i-1]; math.Abs(float64(d-step)) > 1e-3 {
					t.Errorf("at scale %v %s steps %v from line %d to %d, want %v as a label", tc.scale, name, d, i-1, i,
						step)
				}
			}
		}
		label := widget.NewLabel("Show more")
		link := widget.NewLink("Show more")
		lb, kb := baselines(label, within, f), baselines(link, within, f)
		lh := link.Layout(within, f, gunim.Children{}).H
		if lh != step || len(kb) != 1 || len(lb) != 1 || kb[0] != lb[0] {
			t.Errorf("at scale %v a link is %v tall with its baseline at %v, want %v tall at %v as a label", tc.scale, lh,
				kb, step, lb)
		}
	}
}

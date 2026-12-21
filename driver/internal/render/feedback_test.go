//go:build linux || windows || darwin

package render

import (
	"testing"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/internal/gl"
	"github.com/marrasen/gunim/paint"
)

// glTextureBinding2D is GL_TEXTURE_BINDING_2D: the texture bound to the active unit.
const glTextureBinding2D = 0x8069

// A layer composited is no longer bound once its batch has drawn, so the next layer drawn into the same target
// doesn't read it as it draws: a feedback loop, which Mesa's D3D12 driver, as under WSL, fills with garbage.
func TestALayersTargetIsNotBoundWhileDrawnInto(t *testing.T) {
	r, done := hiddenGL(t)
	defer done()
	var p paint.Painter
	p.RRect(geom.Rect{Max: benchSize.Point()}, 0, paint.Solid(black))
	// Two layers side by side, each half see-through, draw into the same target in turn.
	for i := range 2 {
		b := geom.Rc(40+float32(i)*200, 40, 160, 120)
		end := p.Layer(paint.LayerOpts{Bounds: b, Clip: true, Opacity: 0.5})
		p.RRect(b, 0, paint.Solid(green))
		end()
	}
	r.canvasOK, r.direct = false, false
	before := r.Stats.Layers
	r.Draw(p.Ops(), paint.Everything, int(benchSize.W), int(benchSize.H), 1)
	if r.Stats.Layers-before < 2 {
		t.Fatalf("the layers drew %d offscreen passes, want 2: the test proves nothing", r.Stats.Layers-before)
	}
	g := r.GL
	g.ActiveTexture(glTexture1)
	bound := uint32(g.GetInteger(glTextureBinding2D))
	g.ActiveTexture(gl.TEXTURE0)
	for i, l := range r.layers {
		if l.tex != 0 && bound == l.tex {
			t.Errorf("layer target %d is still bound on unit 1 after the frame drew", i)
		}
	}
}

package widget

import (
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
)

// glideStage is pages with GlideHeight over a spot, in a column, and what drives them.
type glideStage struct {
	p                  *Pages
	short, tall, under *spot
	w                  *gunim.Window
	u                  *gunim.UI
	run                func(int)
	// gap is the room between the pages and the spot.
	gap float32
}

// stageGlide mounts pages with GlideHeight showing a page 100 tall, in a column over a spot.
func stageGlide(t *testing.T) *glideStage {
	t.Helper()
	g := &glideStage{short: newSpot(200, 100), tall: newSpot(200, 300), under: newSpot(200, 20)}
	g.p = NewPages(g.short)
	g.p.GlideHeight = true
	g.w, g.run = stage(t, &frame{child: Column(g.p, g.under), size: geom.Sz(400, 600)})
	g.u = stageUI(t, g.w, g.run)
	g.run(2)
	g.gap = g.under.at.Y - 100
	return g
}

// clipsIn reports whether ops open a clipping layer.
func clipsIn(ops []paint.Op) bool {
	for _, op := range ops {
		if l, ok := op.(*paint.LayerOp); ok && l.Opts.Clip {
			return true
		}
	}
	return false
}

// glide runs frames until the height lands, checking on every frame that it runs from the height it starts at toward
// to, swinging at most a little past it, that the spot under the pages follows it on the same frame, and that the
// pages are clipped while it moves.
func (g *glideStage) glide(t *testing.T, from, to float32) {
	t.Helper()
	prev := from
	up := to > from
	for frame := 0; frame == 0 || g.p.gliding; frame++ {
		if frame > 120 {
			t.Fatal("the height still glides two seconds on")
		}
		g.run(1)
		h := g.p.height.Value()
		if frame == 0 && h == to {
			t.Fatalf("the height jumped from %v to %v", from, to)
		}
		past := (h-to)*(to-from) > 0
		back := up && h < prev-0.01 || !up && h > prev+0.01
		if back && !past && (prev-to)*(to-from) <= 0 || past && max(h-to, to-h) > 0.05*max(to-from, from-to) {
			t.Fatalf("frame %d: the height went from %v to %v, gliding from %v to %v", frame, prev, h, from, to)
		}
		if d := g.under.at.Y - (max(h, 0) + g.gap); d > 0.5 || d < -0.5 {
			t.Fatalf("frame %d: the pages are %v tall and the spot under them at %v; want it following on the frame",
				frame, h, g.under.at.Y)
		}
		if g.p.gliding && !clipsIn(g.w.Offscreen().Ops()) {
			t.Fatalf("frame %d: the pages glide unclipped", frame)
		}
		prev = h
	}
	if prev != to {
		t.Fatalf("the height landed at %v; want %v", prev, to)
	}
	g.run(1)
	if clipsIn(g.w.Offscreen().Ops()) {
		t.Fatal("landed, the pages are still drawn in a clipping layer")
	}
}

// With GlideHeight, a change to a taller page glides the height on every frame from the short page's to the tall
// one's, the spot under the pages moving with it, and back again.
func TestPagesGlideTheirHeightToTheNextPage(t *testing.T) {
	g := stageGlide(t)
	if g.p.height.Value() != 100 || g.gap < 0 || g.gap > 40 {
		t.Fatalf("at first the pages are %v tall, the spot %v under them; want 100, and just under", g.p.height.Value(), g.gap)
	}
	g.p.Show(g.tall, geom.Pt(0, 1), g.u)
	g.glide(t, 100, 300)
	g.p.Show(g.short, geom.Pt(0, -1), g.u)
	g.glide(t, 300, 100)
}

// Turned back half way, the height glides back from where it stands, with no jump.
func TestPagesTurnedBackMidGlideGlideBackFromWhereTheyAre(t *testing.T) {
	g := stageGlide(t)
	g.p.Show(g.tall, geom.Pt(0, 1), g.u)
	was := g.p.height.Value()
	for g.p.height.Value() < 180 {
		was = g.p.height.Value()
		g.run(1)
	}
	at := g.p.height.Value()
	speed := at - was
	g.p.Show(g.short, geom.Pt(0, -1), g.u)
	g.run(1)
	// It carries its speed into the turn, and then slows: no frame moves it further than the frame before did.
	if h := g.p.height.Value(); h-at > speed+0.5 || at-h > speed+0.5 {
		t.Fatalf("turned back at %v, moving %v a frame, the height went to %v in a frame", at, speed, h)
	}
	for range 120 {
		g.run(1)
	}
	if h := g.p.height.Value(); h != 100 || g.p.gliding {
		t.Fatalf("turned back, the height came to %v, gliding %v; want 100", h, g.p.gliding)
	}
}

// Pages laid out the first time stand at their page's height at once, a page shown before that too, and between
// changes the height follows the page as it grows.
func TestPagesWithGlideHeightJumpAtFirstAndFollowThePageAtRest(t *testing.T) {
	short, tall := newSpot(200, 100), newSpot(200, 300)
	p := NewPages(short)
	p.GlideHeight = true
	p.Show(tall, geom.Pt(0, 1), nil)
	_, run := stage(t, &frame{child: Column(p), size: geom.Sz(400, 600)})
	if h := p.height.Value(); h != 300 || p.gliding {
		t.Fatalf("on the first frame the pages are %v tall, gliding %v; want 300 at once", h, p.gliding)
	}
	tall.size.H = 340
	run(1)
	if h := p.height.Value(); h != 340 {
		t.Fatalf("the page grew to 340 at rest, and the pages are %v tall; want it followed at once", h)
	}
}

// Without GlideHeight the pages take the page shown's height at once, as they always did.
func TestPagesWithoutGlideHeightJump(t *testing.T) {
	short, tall := newSpot(200, 100), newSpot(200, 300)
	p := NewPages(short)
	w, run := stage(t, &frame{child: Column(p, newSpot(200, 20)), size: geom.Sz(400, 600)})
	u := stageUI(t, w, run)
	p.Show(tall, geom.Pt(0, 1), u)
	run(1)
	if r, ok := u.Bounds(p); !ok || r.Size().H != 300 {
		t.Fatalf("without GlideHeight the pages are %v a frame after the change; want 300 tall", r)
	}
}

// Pages built as a struct literal work as NewPages's do: with no page, then shown one before they are mounted, and
// gliding to the next once mounted.
func TestPagesBuiltAsALiteralWork(t *testing.T) {
	for _, glide := range []bool{false, true} {
		g := &glideStage{short: newSpot(200, 100), tall: newSpot(200, 300), under: newSpot(200, 20)}
		g.p = &Pages{GlideHeight: glide}
		g.w, g.run = stage(t, &frame{child: Column(g.p, g.under), size: geom.Sz(400, 600)})
		g.u = stageUI(t, g.w, g.run)
		g.run(2)
		// Empty, the pages take no height, and the spot stands a column's gap down.
		g.gap = g.under.at.Y
		g.p.Show(g.short, geom.Point{}, g.u)
		g.run(60)
		if g.under.at.Y != g.gap+100 {
			t.Fatalf("glide %v: the spot under the pages stands at %v; want %v", glide, g.under.at.Y, g.gap+100)
		}
		g.p.Show(g.tall, geom.Point{}, g.u)
		if glide {
			g.glide(t, 100, 300)
		} else {
			g.run(60)
		}
		if g.p.Page() != gunim.Node(g.tall) {
			t.Fatalf("glide %v: the pages show %T; want the tall page", glide, g.p.Page())
		}
	}
}

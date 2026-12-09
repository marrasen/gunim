package widget

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// A theme sets how faint a disabled control is with FaintOpacity. Switched to a theme that sets it lower while the
// controls are disabled, each glides there over frames, never brighter on the way and never in a jump.
func TestTheFaintComesFromTheTheme(t *testing.T) {
	ms := slices.DeleteFunc(family(), func(m member) bool { return m.name == "link" })
	w, run, disable := familyStage(t, ms)
	u := stageUI(t, w, run)
	box := func(m member) geom.Size {
		r, _ := u.Bounds(m.node)
		return r.Size()
	}
	disable(true)
	run(40)
	last := map[string]float32{}
	for _, m := range ms {
		if o := opacity(m.node, box(m)); math.Abs(float64(o-0.6)) > 1e-3 {
			t.Fatalf("the disabled %s paints at %v, want the default 0.6", m.name, o)
		}
		last[m.name] = 0.6
	}
	u.UseTheme(Dark().With(theme.Set(FaintOpacity, 0.4)))
	for f := range 60 {
		run(1)
		for _, m := range ms {
			o := opacity(m.node, box(m))
			if o > last[m.name]+1e-4 || last[m.name]-o > 0.08 {
				t.Fatalf("frame %d of the theme switch: the %s went from opacity %v to %v", f, m.name, last[m.name], o)
			}
			last[m.name] = o
		}
	}
	for _, m := range ms {
		if o := last[m.name]; math.Abs(float64(o-0.4)) > 1e-3 {
			t.Fatalf("the disabled %s paints at %v, want the theme's 0.4", m.name, o)
		}
	}
	var p paint.Painter
	Faint(&p, nil, geom.Sz(10, 10), 1)()
	if l, ok := p.Ops()[0].(*paint.LayerOp); !ok || l.Opts.Opacity != FaintOpacity.Default() {
		t.Fatalf("Faint with no theme draws %+v, want a layer at the default", p.Ops()[0])
	}
}

// A PIN pad that waits after a wrong PIN fades its keys to the theme's FaintOpacity, and a disabled progress bar
// fades its track to it.
func TestAWaitingPadAndAPausedBarFadeToTheThemesFaint(t *testing.T) {
	th := Dark().With(theme.Set(FaintOpacity, 0.4))
	p, w, _, run := pinStage(t)
	u := stageUI(t, w, run)
	u.UseTheme(th)
	do(t, w, func(u *gunim.UI) { p.SetWaiting(30*time.Second, u) })
	run(60)
	found := false
	for _, op := range w.Offscreen().Ops() {
		if l, ok := op.(*paint.LayerOp); ok && !l.Opts.Clip {
			found = true
			if math.Abs(float64(l.Opts.Opacity-0.4)) > 1e-3 {
				t.Fatalf("a waiting pad's keys show at %v, want the theme's 0.4", l.Opts.Opacity)
			}
		}
	}
	if !found {
		t.Fatal("a waiting pad draws its keys unfaded")
	}

	b := NewProgressBar()
	b.SetValue(0.6, nil)
	b.Disabled = true
	bw, brun := stage(t, &frame{child: b, size: geom.Sz(300, 6)})
	stageUI(t, bw, brun).UseTheme(th)
	brun(60)
	rs := rrects(bw.Offscreen().Ops())
	if want := uint8(float32(ProgressTrack.Default().A)*0.4 + 0.5); rs[len(rs)-2].Fill.Solid.A != want {
		t.Fatalf("a paused bar's track has alpha %d, want %d", rs[len(rs)-2].Fill.Solid.A, want)
	}
}

// deleteIcon is the PIN pad's delete icon in the frame w drew last: the mask over the delete key.
func deleteIcon(t *testing.T, w *gunim.Window, p *PinPad) *paint.MaskOp {
	t.Helper()
	c := p.keys[pinDelete].Center()
	for _, op := range w.Offscreen().Ops() {
		if m, ok := op.(*paint.MaskOp); ok {
			if d := m.Rect.Center().Sub(c); d.X*d.X+d.Y*d.Y < 1 {
				return m
			}
		}
	}
	t.Fatal("the pad draws no delete icon")
	return nil
}

// The delete key's icon is PinIconSize, 22 by default, near the digits' size, and 24 under the touch kit, as its
// other icons, at zoom 1 and 1.5; a theme sets another size, and a key smaller than the icon holds it whole.
func TestAPinPadsDeleteIconTakesItsOwnSize(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		t.Run(fmt.Sprint(zoom), func(t *testing.T) {
			tp, tw, _, trun := pinStage(t)
			tw.Offscreen().SetZoom(zoom)
			trun(2)
			if s := deleteIcon(t, tw, tp).Rect.Size(); s != geom.Sz(24, 24) {
				t.Fatalf("under the touch kit, the delete icon is %v, want 24 by 24, as its other icons", s)
			}
			p := NewPinPad(4, "Unlock")
			w, run := stage(t, &frame{child: p, size: geom.Sz(360, 420)})
			w.Offscreen().SetZoom(zoom)
			u := stageUI(t, w, run)
			run(2)
			if s := deleteIcon(t, w, p).Rect.Size(); s != geom.Sz(22, 22) {
				t.Fatalf("the delete icon is %v, want 22 by 22", s)
			}
			u.UseTheme(Dark().With(theme.Set(PinIconSize, 30)))
			run(60)
			if s := deleteIcon(t, w, p).Rect.Size(); s != geom.Sz(30, 30) {
				t.Fatalf("with PinIconSize 30, the delete icon is %v", s)
			}
			u.UseTheme(Dark().With(theme.Set(PinIconSize, 200)))
			run(60)
			k := p.keys[pinDelete].Size()
			if s := deleteIcon(t, w, p).Rect.Size(); s.W > k.W || s.H > k.H {
				t.Fatalf("an icon of 200 on a key %v is drawn %v", k, s)
			}
		})
	}
}

// FaintRect fades one part of a view drawn by hand, as Faint fades a whole node: a layer round the part's rect, 8
// pixels out, at the theme's FaintOpacity, and no layer at all while the part is drawn as it is. It follows t on every
// frame of a fade, and a theme that sets FaintOpacity.
func TestFaintRectFadesOnePartAtTheThemesFaint(t *testing.T) {
	r := geom.Rc(40, 12, 60, 24)
	for _, th := range []*theme.Live{nil, theme.NewLive(Dark().With(theme.Set(FaintOpacity, 0.4)))} {
		want := FaintOpacity.Default()
		if th != nil {
			want = 0.4
		}
		var p paint.Painter
		FaintRect(&p, th, r, 0)()
		if n := len(p.Ops()); n != 0 {
			t.Fatalf("FaintRect at 0 draws %d ops, want none", n)
		}
		for i := 1; i <= 10; i++ {
			v := float32(i) / 10
			p.Reset()
			FaintRect(&p, th, r, v)()
			l, ok := p.Ops()[0].(*paint.LayerOp)
			if !ok {
				t.Fatalf("FaintRect at %v draws %T first, want a layer", v, p.Ops()[0])
			}
			if l.Opts.Bounds != r.Inset(geom.Uniform(-8)) {
				t.Fatalf("FaintRect at %v layers %v, want %v grown by 8", v, l.Opts.Bounds, r)
			}
			if o := 1 - (1-want)*v; math.Abs(float64(l.Opts.Opacity-o)) > 1e-5 {
				t.Fatalf("FaintRect at %v draws at %v, want %v", v, l.Opts.Opacity, o)
			}
		}
	}
}

package widget

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/theme"
)

// navStage mounts a sample drawer in a window of size, and returns it.
func navStage(t *testing.T, size geom.Size) (*NavDrawer, *gunim.Window, *grab, func(int)) {
	t.Helper()
	d := navSample()
	w, g, run := phoneStage(t, size, d)
	return d, w, g, run
}

// navPanelEdge is where the end edge of the drawer's panel stands in the window, and whether the panel is in the tree.
func navPanelEdge(d *NavDrawer, u *gunim.UI) (float32, bool) {
	r, ok := u.Bounds(d.panel)
	if !ok || u.Presence(d.panel) == gunim.Exiting {
		return 0, false
	}
	return r.Min.X + d.panel.box.Max.X, true
}

// shadeOver is how deep the shade over the page shows: the open panel's, or the drawer's own as it fades.
func shadeOver(d *NavDrawer, u *gunim.UI) float32 {
	if _, in := navPanelEdge(d, u); in && d.panel.modal {
		return max(d.shown(), d.shade.Value())
	}
	return d.shade.Value()
}

// besidePage reports whether something stands beside the page where it has moved over, the rail or the panel, so
// no empty strip shows.
func besidePage(d *NavDrawer, u *gunim.UI) bool {
	x := pageX(d, u)
	if x < 0.5 {
		return true
	}
	if e, ok := navPanelEdge(d, u); ok && e >= x-0.5 {
		return true
	}
	r, ok := u.Bounds(d.railNode)
	return ok && r.Max.X >= x-0.5
}

// pageX is where the drawer's page stands.
func pageX(d *NavDrawer, u *gunim.UI) float32 {
	r, _ := u.Bounds(d.page)
	return r.Min.X
}

// The drawer hides below RailFrom, stands as a rail from it and stays open from StayFrom, and slides from one
// form to the next as the window changes width, the page moving on every frame with no jump.
func TestANavDrawerTakesItsFormFromTheWidth(t *testing.T) {
	d, w, g, run := navStage(t, geom.Sz(412, 700))
	run(5)
	if d.Form() != NavOver || pageX(d, g.ui) != 0 {
		t.Fatalf("at 412 the form is %v with the page at %v", d.Form(), pageX(d, g.ui))
	}
	if _, ok := g.ui.Bounds(d.panel); ok {
		t.Fatal("the closed drawer's panel is in the tree")
	}
	for _, step := range []struct {
		width float32
		form  NavForm
		at    float32
	}{
		{700, NavRail, NavDrawerRailWidth.Default()},
		{1100, NavStand, NavDrawerWidth.Default()},
		{700, NavRail, NavDrawerRailWidth.Default()},
		{412, NavOver, 0},
		{1100, NavStand, NavDrawerWidth.Default()},
	} {
		w.Offscreen().Resize(geom.Sz(step.width, 700))
		last := pageX(d, g.ui)
		for f := range 60 {
			run(1)
			x := pageX(d, g.ui)
			if dx := x - last; dx > 80 || dx < -80 {
				t.Fatalf("to %v, frame %d: the page jumped from %v to %v", step.width, f, last, x)
			}
			if !besidePage(d, g.ui) {
				e, in := navPanelEdge(d, g.ui)
				t.Fatalf("to %v, frame %d: the page stands at %v with nothing beside it (panel in %v to %v)",
					step.width, f, x, in, e)
			}
			last = x
		}
		if d.Form() != step.form || abs32(last-step.at) > 0.5 {
			t.Fatalf("at %v the form is %v with the page at %v, want %v at %v", step.width, d.Form(), last, step.form, step.at)
		}
		_, rail := g.ui.Bounds(d.railNode)
		_, panel := g.ui.Bounds(d.panel)
		if rail != (step.form == NavRail) || panel != (step.form == NavStand) {
			t.Fatalf("at %v the rail is in the tree %v and the panel %v", step.width, rail, panel)
		}
	}
}

// Opened over the page, the drawer slides in, holds the keyboard in its list, and Escape closes it and gives the
// keyboard back to the page.
func TestANavDrawerOverThePageHoldsTheKeyboard(t *testing.T) {
	// A page with a field, so the keyboard has somewhere to come back to.
	field := NewTextField()
	d := navSample()
	d.page = Column(field)
	w, g, run := phoneStage(t, geom.Sz(412, 700), d)
	g.ui.Focus(field)
	run(1)
	d.SetOpen(true, g.ui)
	last := float32(0)
	for f := range 40 {
		run(1)
		v := d.shown()
		if f == 0 && v > 0.9 {
			t.Fatal("the drawer jumped open")
		}
		if v < last-1e-3 {
			t.Fatalf("frame %d: the drawer went back from %v to %v as it opens", f, last, v)
		}
		last = v
	}
	if !d.Open() || last < 0.99 {
		t.Fatalf("the drawer stands at %v", last)
	}
	if !g.ui.HasFocus(d.panel) {
		t.Fatalf("the keyboard is on %T, outside the drawer", g.ui.Focused())
	}
	w.Input(input.KeyPress{Key: input.KeyEscape})
	w.Input(input.KeyRelease{Key: input.KeyEscape})
	run(40)
	if d.Open() || d.shown() > 0.01 {
		t.Fatalf("Escape left the drawer at %v", d.shown())
	}
	if g.ui.Focused() != gunim.Node(field) {
		t.Fatalf("the keyboard went to %T, not back to the page's field", g.ui.Focused())
	}
}

// A tap on the shade closes the drawer; a tap on the panel's ground does not.
func TestATapOnTheShadeClosesTheNavDrawer(t *testing.T) {
	d, w, g, run := navStage(t, geom.Sz(412, 700))
	d.SetOpen(true, g.ui)
	run(40)
	tap(w, run, geom.Pt(d.panelW/2, 690))
	run(5)
	if !d.Open() {
		t.Fatal("a tap on the panel closed the drawer")
	}
	tap(w, run, geom.Pt(d.panelW+20, 300))
	run(40)
	if d.Open() || d.shown() > 0.01 {
		t.Fatal("a tap on the shade left the drawer open")
	}
}

// A finger's swipe in from the start edge pulls the drawer out with it, and let go past half it opens; a short pull
// springs back.
func TestASwipeFromTheEdgeOpensTheNavDrawer(t *testing.T) {
	d, w, g, run := navStage(t, geom.Sz(412, 700))
	run(3)
	if bands := d.EdgeSwipes(geom.Sz(412, 700)); len(bands) != 1 || bands[0].Min.X != 0 {
		t.Fatalf("the closed drawer keeps %v from the system's gesture", bands)
	}
	fingerDrag(w, run, geom.Pt(5, 350), geom.Pt(60, 350), 6, 600*time.Millisecond, 200*time.Millisecond)
	run(40)
	if d.Open() || d.shown() > 0.01 {
		t.Fatalf("a short slow pull left the drawer at %v", d.shown())
	}
	// Follow the finger on every frame, by as far as it went past the slop of 8, as anything a finger scrolls does.
	t0 := time.Now()
	w.Input(input.PointerMove{Pos: geom.Pt(5, 350), Touch: true, Time: t0})
	w.Input(input.PointerDown{Pos: geom.Pt(5, 350), Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: t0})
	run(1)
	for i := 1; i <= 10; i++ {
		x := 5 + float32(i)*25
		w.Input(input.PointerMove{Pos: geom.Pt(x, 350), Touch: true, Time: t0.Add(time.Duration(i) * 50 * time.Millisecond)})
		run(1)
		if want := (x - 5 - 8) / d.panelW; abs32(d.open.Value()-min(want, 1)) > 0.02 {
			t.Fatalf("the finger at %v has the drawer at %v, want %v", x, d.open.Value(), want)
		}
	}
	w.Input(input.PointerUp{Pos: geom.Pt(255, 350), Button: input.ButtonPrimary, Touch: true, Time: t0.Add(800 * time.Millisecond)})
	run(40)
	if !d.Open() || d.shown() < 0.99 {
		t.Fatalf("a long pull left the drawer at %v", d.shown())
	}
	if bands := d.EdgeSwipes(geom.Sz(412, 700)); len(bands) != 0 {
		t.Fatalf("the open drawer keeps %v from the system", bands)
	}
	_ = g
}

// A finger's swipe toward the start edge on the open drawer closes it.
func TestASwipeBackClosesTheNavDrawer(t *testing.T) {
	d, w, g, run := navStage(t, geom.Sz(412, 700))
	d.SetOpen(true, g.ui)
	run(40)
	fingerDrag(w, run, geom.Pt(250, 300), geom.Pt(40, 310), 8, 200*time.Millisecond, 0)
	run(60)
	if d.Open() || d.shown() > 0.01 {
		t.Fatalf("a swipe back left the drawer at %v", d.shown())
	}
}

// Choosing a place closes the drawer over the page, and leaves it standing beside a wide page.
func TestChoosingAPlaceClosesTheNavDrawer(t *testing.T) {
	d, w, g, run := navStage(t, geom.Sz(412, 700))
	chose := -1
	d.nav.OnSelect = func(i int, _ *gunim.UI) gunim.Intent {
		chose = i
		return nil
	}
	d.SetOpen(true, g.ui)
	run(40)
	r, _ := g.ui.Bounds(d.nav)
	tap(w, run, geom.Pt(r.Min.X+40, r.Min.Y+d.nav.top(2)+10))
	run(40)
	if chose != 2 || d.Open() {
		t.Fatalf("a tap on Recent chose %d and left the drawer open %v", chose, d.Open())
	}
	w.Offscreen().Resize(geom.Sz(1100, 700))
	run(40)
	r, _ = g.ui.Bounds(d.nav)
	tap(w, run, geom.Pt(r.Min.X+40, r.Min.Y+d.nav.top(3)+10))
	run(20)
	if chose != 3 {
		t.Fatalf("a tap on the standing drawer chose %d", chose)
	}
	if _, ok := g.ui.Bounds(d.panel); !ok || d.Form() != NavStand {
		t.Fatal("the standing drawer left as a place was chosen")
	}
}

// On the rail a tap goes to a place, ☰ opens the whole drawer over the page, and the arrow keys and Enter go too.
func TestANavDrawersRailGoesToItsPlaces(t *testing.T) {
	d, w, g, run := navStage(t, geom.Sz(700, 700))
	run(5)
	rail, _ := g.ui.Bounds(d.railNode)
	th := g.ui.Theme()
	slot := d.railNode.slot(1, th).Add(rail.Min)
	tap(w, run, slot.Center())
	run(10)
	if d.nav.Selected() != 2 {
		t.Fatalf("a tap on the rail's Recent chose row %d", d.nav.Selected())
	}
	g.ui.Focus(d.railNode)
	run(1)
	for _, k := range []input.Key{input.KeyDown, input.KeyEnter} {
		w.Input(input.KeyPress{Key: k})
		w.Input(input.KeyRelease{Key: k})
		run(1)
	}
	if d.nav.Selected() != 4 {
		t.Fatalf("Down and Enter chose row %d, want Transfers", d.nav.Selected())
	}
	m, _ := g.ui.Bounds(d.menu)
	tap(w, run, m.Center())
	run(40)
	if !d.Open() || !d.panel.modal {
		t.Fatal("☰ did not open the drawer over the page")
	}
	w.Offscreen().ListenForAccess()
	run(2)
	tree := w.Offscreen().AccessTree()
	if find(tree.Root, access.RoleDialog, "Places") == nil {
		t.Fatalf("the open drawer reads as no dialog:\n%s", treeText(tree.Root))
	}
}

// A screen reader hears the rail's places as a list, the chosen one selected.
func TestAScreenReaderHearsTheRailsPlaces(t *testing.T) {
	d, w, _, run := navStage(t, geom.Sz(700, 700))
	w.Offscreen().ListenForAccess()
	run(3)
	info := d.railNode.Access()
	if info.Role != access.RoleList || len(info.Parts) != 5 {
		t.Fatalf("the rail reads as %v with %d parts", info.Role, len(info.Parts))
	}
	if info.Parts[0].Name != "Shares" || info.Parts[0].State&access.StateSelected == 0 {
		t.Fatalf("the first place reads %q, selected %v", info.Parts[0].Name, info.Parts[0].State&access.StateSelected != 0)
	}
	if info.Parts[2].Description != "3" {
		t.Fatalf("Transfers' count reads %q", info.Parts[2].Description)
	}
}

// A drawer open over the page as the window widens past StayFrom stands beside the page, no longer a modal.
func TestAnOpenNavDrawerStandsAsTheWindowWidens(t *testing.T) {
	d, w, g, run := navStage(t, geom.Sz(700, 700))
	d.SetOpen(true, g.ui)
	run(40)
	w.Offscreen().Resize(geom.Sz(1100, 700))
	// On every frame the panel stays where it stood, the shade fades and never comes back, and the keyboard stays in
	// the drawer.
	shade := float32(1)
	for f := range 40 {
		run(1)
		e, in := navPanelEdge(d, g.ui)
		if !in || abs32(e-d.panelW) > 0.5 {
			t.Fatalf("frame %d: the panel is in the tree %v with its edge at %v, want it at %v", f, in, e, d.panelW)
		}
		if v := d.shade.Value(); v > shade+1e-3 {
			t.Fatalf("frame %d: the shade came back from %v to %v", f, shade, v)
		} else {
			shade = v
		}
		if !g.ui.HasFocus(d.panel) {
			t.Fatalf("frame %d: the keyboard went to %v", f, g.ui.Focused())
		}
	}
	if shade > 0.01 {
		t.Errorf("the shade still lies at %v", shade)
	}
	if d.Open() || d.Form() != NavStand || d.panel.modal {
		t.Fatalf("the drawer is open %v in form %v, modal %v", d.Open(), d.Form(), d.panel.modal)
	}
	if _, ok := g.ui.Bounds(d.panel); !ok {
		t.Fatal("the standing panel is not in the tree")
	}
	w.Offscreen().Resize(geom.Sz(412, 700))
	run(40)
	if _, ok := g.ui.Bounds(d.panel); ok || d.Open() {
		t.Fatal("the narrowed drawer is still shown")
	}
}

// A finger's tap in the band along the edge presses what lies there on the page, and a swipe up there scrolls the
// page; neither opens the drawer.
func TestTheNavDrawersEdgeLeavesTapsAndScrollsToThePage(t *testing.T) {
	clicks := 0
	b := NewButton("Menu")
	b.OnClick = func(*gunim.UI) gunim.Intent { clicks++; return nil }
	rows := make([]gunim.Node, 0, 41)
	rows = append(rows, b)
	for i := range 40 {
		rows = append(rows, NewLabel(fmt.Sprintf("Row %d", i)))
	}
	sc := NewScroll(Column(rows...))
	d := navSample()
	d.page = sc
	w, g, run := phoneStage(t, geom.Sz(412, 700), d)
	run(3)
	r, _ := g.ui.Bounds(b)
	if r.Min.X > 2 {
		t.Fatalf("the button starts at %v, want it at the edge", r.Min.X)
	}
	tap(w, run, geom.Pt(6, r.Center().Y))
	if clicks != 1 || d.Open() {
		t.Fatalf("a tap in the band clicked %d times, and the drawer is open %v", clicks, d.Open())
	}
	fingerDrag(w, run, geom.Pt(8, 500), geom.Pt(10, 200), 10, 300*time.Millisecond, 200*time.Millisecond)
	run(20)
	if sc.Offset() < 100 || d.Open() || d.shown() > 0.01 {
		t.Fatalf("a swipe up in the band scrolled the page %v, and the drawer is at %v", sc.Offset(), d.shown())
	}
}

// A drawer made with no list holds an empty one.
func TestANavDrawerWithNoListHoldsAnEmptyOne(t *testing.T) {
	d := NewNavDrawer(NewLabel("page"), nil)
	if d.Nav() == nil {
		t.Fatal("no list")
	}
	_, g, run := phoneStage(t, geom.Sz(412, 700), d)
	d.SetOpen(true, g.ui)
	run(30)
	if !d.Open() {
		t.Error("the drawer with an empty list did not open")
	}
}

// From each form straight to each other, both ways, with the drawer closed, open, and half way shut, the page and the
// panel move on every frame with no jump, nothing leaves an empty strip beside the page, and the shade only fades.
func TestANavDrawerGoesStraightBetweenEveryPairOfForms(t *testing.T) {
	widths := []float32{412, 700, 1100}
	for _, from := range widths {
		for _, to := range widths {
			if from == to {
				continue
			}
			for _, state := range []string{"closed", "open", "half"} {
				if from >= 1100 && state != "closed" {
					continue
				}
				t.Run(fmt.Sprintf("%v-%v-%s", from, to, state), func(t *testing.T) {
					d, w, g, run := navStage(t, geom.Sz(from, 700))
					run(5)
					switch state {
					case "open":
						d.SetOpen(true, g.ui)
						run(40)
					case "half":
						d.SetOpen(true, g.ui)
						run(40)
						d.SetOpen(false, g.ui)
						run(4)
						if s := d.shown(); s < 0.2 || s > 0.95 {
							t.Fatalf("half way shut, the drawer is at %v", s)
						}
					}
					w.Offscreen().Resize(geom.Sz(to, 700))
					page := pageX(d, g.ui)
					edge, inPanel := navPanelEdge(d, g.ui)
					shade := shadeOver(d, g.ui)
					for f := range 60 {
						run(1)
						x := pageX(d, g.ui)
						if abs32(x-page) > 80 {
							t.Fatalf("frame %d: the page jumped from %v to %v", f, page, x)
						}
						e, in := navPanelEdge(d, g.ui)
						if in && inPanel && abs32(e-edge) > 80 {
							t.Fatalf("frame %d: the panel's edge jumped from %v to %v", f, edge, e)
						}
						if v := shadeOver(d, g.ui); v > shade+1e-3 || shade-v > 0.2 {
							t.Fatalf("frame %d: the shade went from %v to %v", f, shade, v)
						}
						if !besidePage(d, g.ui) {
							t.Fatalf("frame %d: the page stands at %v with nothing beside it (panel in %v to %v)", f, x, in, e)
						}
						page, edge, inPanel, shade = x, e, in, shadeOver(d, g.ui)
					}
					if want := d.formAt(to, g.ui.Theme()); d.Form() != want {
						t.Errorf("the form is %v, want %v", d.Form(), want)
					}
				})
			}
		}
	}
}

// With large text the rail grows to the width of its widest word, so no label breaks inside a word, as "Transfers"
// did into "Transfe" and "rs"; at the usual size it keeps its width.
func TestTheRailsLabelsBreakOnlyBetweenWords(t *testing.T) {
	for _, scale := range []float32{1, 2} {
		d := navSample()
		th := theme.ScaleText(Light().With(Touch()...), scale)
		g := &grab{child: d}
		w := gunimtest.NewWith(t, gunim.WindowOptions{Size: geom.Sz(800, 400), Root: NewSurface(), Theme: th})
		w.PaintWhenLooked(false)
		gunim.RegisterView(w, "phone", func(struct{}) gunim.Node { return g }, nil)
		if err := w.Client().Mount(gunim.Root, "phone", "phone", struct{}{}); err != nil {
			t.Fatal(err)
		}
		w.TimeByFrames(true)
		for range 5 {
			w.Frame(time.Second / 60)
		}
		if d.form != NavRail {
			t.Fatalf("at %v the drawer stands as %v, want a rail", scale, d.form)
		}
		if scale == 1 && d.railW != NavDrawerRailWidth.Get(g.ui.Theme()) {
			t.Errorf("at the usual size the rail is %v wide, want %v", d.railW, NavDrawerRailWidth.Get(g.ui.Theme()))
		}
		for i, l := range d.railNode.labels {
			words := len(strings.Fields(l.s))
			if n := len(l.p.Lines); n > words {
				t.Errorf("at %v label %d, %q, takes %d lines for %d words: a word breaks inside", scale, i, l.s, n, words)
			}
		}
		page, _ := g.ui.Bounds(d.page)
		if page.Min.X < d.railW-0.5 {
			t.Errorf("at %v the page starts at %v, under a rail %v wide", scale, page.Min.X, d.railW)
		}
	}
}

package widget

import (
	"slices"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/paint"
)

// The parts a widget builds as it lays out show in the frame that brings them, where they stand: the engine paints
// nothing of a node not laid out, so a part laid out only from the next frame would show a frame late, and one placed
// a layout late would show at its parent's corner first.

// paintedAt returns where each of nodes painted in the last frame, failing where one painted nothing.
func paintedAt(t *testing.T, u *gunim.UI, what string, nodes ...gunim.Node) []geom.Rect {
	t.Helper()
	out := make([]geom.Rect, 0, len(nodes))
	for i, n := range nodes {
		r, ok := u.Bounds(n)
		if !ok {
			t.Fatalf("%s %d does not show in the frame that brings it", what, i)
		}
		out = append(out, r)
	}
	return out
}

// standsStill fails where a part painted elsewhere in the frame that brought it than once settled, by more than the
// pixel a frame that animates leaves unsnapped.
func standsStill(t *testing.T, what string, first, settled []geom.Rect) {
	t.Helper()
	off := len(first) != len(settled)
	for i := 0; !off && i < len(first); i++ {
		a, b := first[i], settled[i]
		off = max(abs32(a.Min.X-b.Min.X), abs32(a.Min.Y-b.Min.Y), abs32(a.Max.X-b.Max.X), abs32(a.Max.Y-b.Max.Y)) > 1
	}
	if off {
		t.Fatalf("%s painted at %v in the frame that brought them, and settled at %v", what, first, settled)
	}
}

// New places in an address bar show in the frame that brings them, where they stand.
func TestNewAddressPlacesShowInPlaceInTheirFirstFrame(t *testing.T) {
	_, g, run := phoneStage(t, geom.Sz(390, 700), NewLabel("page"))
	c := NewCrumbs(nil)
	c.SetItems(longPath()[:2], g.ui)
	g.ui.Insert(g.ui.Root(), NewThemed(Column(c), Dark().With(Touch()...)))
	run(30)
	c.SetItems(longPath()[:3], g.ui)
	run(1)
	nodes := func() []gunim.Node {
		out := make([]gunim.Node, 0, len(c.bar.crumbs))
		for _, n := range c.bar.crumbs {
			out = append(out, n)
		}
		return out
	}
	first := paintedAt(t, g.ui, "place", nodes()...)
	run(30)
	standsStill(t, "the places", first, paintedAt(t, g.ui, "place", nodes()...))
}

// An open alert's new buttons show in the frame that brings them, where they stand.
func TestAnAlertsNewButtonsShowInPlaceInTheirFirstFrame(t *testing.T) {
	d := deleteDialog()
	d.StayOpen = true
	_, g, run := alertStage(t, geom.Sz(412, 700), d)
	run(30)
	d.SetButtons([]DialogButton{{Label: "Cancel"}, {Label: "Keep"}, {Label: "Retry", Main: true}}, g.ui)
	run(1)
	nodes := func() []gunim.Node {
		out := make([]gunim.Node, 0, len(d.buttons))
		for _, b := range d.buttons {
			out = append(out, b)
		}
		return out
	}
	first := paintedAt(t, g.ui, "button", nodes()...)
	run(30)
	standsStill(t, "the buttons", first, paintedAt(t, g.ui, "button", nodes()...))
}

// A search bar's lead and action, given once it shows, show in the frame that brings them, where they stand, and so do
// the open page's bar of work and its words for nothing found.
func TestASearchBarsPartsShowInPlaceInTheirFirstFrame(t *testing.T) {
	var log searchLog
	b := searchSample(&log)
	b.Lead, b.Action = LeadNone, BarAction{}
	_, g, run := searchStage(t, b, Light().With(Touch()...), geom.Sz(412, 800))
	b.Lead = LeadMenu
	b.Action = BarAction{Key: "voice", Icon: icon.Mic, Label: "Search by voice"}
	run(1)
	first := paintedAt(t, g.ui, "bar button", b.leadButton, b.actionButton)
	run(30)
	standsStill(t, "the bar's lead and action", first, paintedAt(t, g.ui, "bar button", b.leadButton, b.actionButton))
	openSearch(b, g, run)
	page := b.Page()
	run(30)
	page.SetSearching(true, g.ui)
	run(1)
	first = paintedAt(t, g.ui, "bar of work", page.busy)
	run(30)
	standsStill(t, "the bar of work", first, paintedAt(t, g.ui, "bar of work", page.busy))
	page.SetSearching(false, g.ui)
	page.SetFound(0, g.ui)
	run(1)
	first = paintedAt(t, g.ui, "words for nothing found", page.nothing)
	run(30)
	standsStill(t, "the words for nothing found", first, paintedAt(t, g.ui, "words for nothing found", page.nothing))
}

// A search page that shows its bar of work in front of its results, and takes it away, lays the results out in
// every frame that does so: building a part before them leaves them among the page's children.
func TestASearchPagesResultsAreLaidOutAsItsBarOfWorkComesAndGoes(t *testing.T) {
	var log searchLog
	b := searchSample(&log)
	_, g, run := searchStage(t, b, Light().With(Touch()...), geom.Sz(412, 800))
	openSearch(b, g, run)
	page := b.Page()
	results := &layoutCounter{}
	page.SetResults(results, g.ui)
	run(30)
	for turn := range 6 {
		page.SetSearching(turn%2 == 0, g.ui)
		before := results.laid
		run(1)
		if results.laid == before {
			t.Fatalf("turn %d, searching %v: the results were not laid out in the frame that changed the page",
				turn, turn%2 == 0)
		}
	}
}

// A field made secret once it shows paints its eye in the next frame, where it stands.
func TestAFieldMadeSecretPaintsItsEyeInPlaceInTheNextFrame(t *testing.T) {
	ty := newTyper(t)
	ty.field.Secret = true
	ty.run(1)
	first := iconOps(t, ty.w.Offscreen().Ops(), icon.Eye)
	ty.run(30)
	settled := iconOps(t, ty.w.Offscreen().Ops(), icon.Eye)
	if len(first) != 1 || !slices.Equal(first, settled) {
		t.Fatalf("a field made secret painted its eye at %v in the next frame, and settled at %v", first, settled)
	}
}

// lingerer is a part that stays leaving once taken out, as one whose exit runs long.
type lingerer struct{ _ int }

func (*lingerer) Layout(c gunim.Constraints, _ gunim.Frame, _ gunim.Children) geom.Size {
	return c.Constrain(geom.Sz(10, 10))
}
func (*lingerer) Paint(*paint.Painter, gunim.Frame, geom.Size, gunim.Children) {}
func (*lingerer) Transition(p gunim.Presence, _ gunim.Frame) bool              { return p != gunim.Exiting }

// keeper keeps its children to want with keepKids, and notes their order as each layout finds them.
type keeper struct {
	start, want []gunim.Node
	built       builtKids
	seen        []gunim.Node
}

func (k *keeper) Children() []gunim.Node { return k.start }

func (k *keeper) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	k.seen = k.seen[:0]
	for kid := range kids.All {
		k.seen = append(k.seen, kid.Node())
	}
	keepKids(f.UI(), kids, &k.built, k.want, nil)
	for kid := range k.built.all(kids) {
		kid.Layout(gunim.Loose(c.Max))
	}
	return c.Max
}

func (k *keeper) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	for kid := range kids.All {
		kid.Paint(p)
	}
}

// A part that is leaving and wanted again comes back in its place in the order wanted, after the wanted one before
// it, wherever it stood as it left: keepKids counts the places as BuildAt does, with the part taken out first.
func TestALeavingPartWantedAgainComesBackInItsPlace(t *testing.T) {
	a, b, c, d := &lingerer{}, &lingerer{}, &lingerer{}, &lingerer{}
	k := &keeper{start: []gunim.Node{a, b, c}, want: []gunim.Node{a, b, c}}
	_, _, run := phoneStage(t, geom.Sz(200, 200), k)
	k.want = []gunim.Node{b, c}
	run(2)
	k.want = []gunim.Node{b, a, d, c}
	run(2)
	if want := []gunim.Node{b, a, d, c}; !slices.Equal(k.seen, want) {
		t.Fatalf("the parts stand %v, want %v", k.seen, want)
	}
}

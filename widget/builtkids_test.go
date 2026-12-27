package widget

import (
	"testing"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
)

// The parts a widget builds as it lays out show in the frame that brings them, in place: the engine paints nothing
// of a node not laid out, so a part laid out only from the next frame would show a frame late.

// New places in an address bar show in the frame that brings them.
func TestNewAddressPlacesShowInTheirFirstFrame(t *testing.T) {
	_, g, run := phoneStage(t, geom.Sz(390, 700), NewLabel("page"))
	c := NewCrumbs(nil)
	c.SetItems(longPath()[:2], g.ui)
	g.ui.Insert(g.ui.Root(), NewThemed(Column(c), Dark().With(Touch()...)))
	run(30)
	c.SetItems(longPath()[:4], g.ui)
	run(1)
	for i, n := range c.bar.crumbs {
		if _, ok := g.ui.Bounds(n); !ok {
			t.Fatalf("place %d does not show in the frame that brings it", i)
		}
	}
}

// An open alert's new button shows in the frame that brings it.
func TestAnAlertsNewButtonShowsInItsFirstFrame(t *testing.T) {
	d := deleteDialog()
	d.StayOpen = true
	_, g, run := alertStage(t, geom.Sz(412, 700), d)
	run(30)
	d.SetButtons([]DialogButton{{Label: "Cancel"}, {Label: "Keep"}, {Label: "Retry", Main: true}}, g.ui)
	run(1)
	for i, b := range d.buttons {
		if _, ok := g.ui.Bounds(b); !ok {
			t.Fatalf("button %d, %q, does not show in the frame that brings it", i, b.Label)
		}
	}
}

// A search bar's lead and action, given once it shows, show in the frame that brings them, and so do the open page's
// bar of work and its words for nothing found.
func TestASearchBarsPartsShowInTheirFirstFrame(t *testing.T) {
	var log searchLog
	b := searchSample(&log)
	b.Lead, b.Action = LeadNone, BarAction{}
	_, g, run := searchStage(t, b, Light().With(Touch()...), geom.Sz(412, 800))
	b.Lead = LeadMenu
	b.Action = BarAction{Key: "voice", Icon: icon.Mic, Label: "Search by voice"}
	run(1)
	if _, ok := g.ui.Bounds(b.leadButton); !ok {
		t.Fatal("the bar's lead does not show in the frame that brings it")
	}
	if _, ok := g.ui.Bounds(b.actionButton); !ok {
		t.Fatal("the bar's action does not show in the frame that brings it")
	}
	openSearch(b, g, run)
	page := b.Page()
	page.SetSearching(true, g.ui)
	run(1)
	if _, ok := g.ui.Bounds(page.busy); !ok {
		t.Fatal("the page's bar of work does not show in the frame that brings it")
	}
	page.SetSearching(false, g.ui)
	page.SetFound(0, g.ui)
	run(1)
	if _, ok := g.ui.Bounds(page.nothing); !ok {
		t.Fatal("the page's words for nothing found do not show in the frame that brings them")
	}
}

// A field made secret once it shows has its eye in the frame after.
func TestAFieldMadeSecretHasItsEyeInTheFirstFrame(t *testing.T) {
	ty := newTyper(t)
	ty.field.Secret = true
	ty.run(1)
	if !ty.field.eyeOn {
		t.Fatal("a field made secret shows no eye in the frame after")
	}
}

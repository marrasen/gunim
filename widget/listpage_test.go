package widget

import (
	"testing"
	"time"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
)

// Rows that came after the list first showed stand still as the page that
// holds the list goes, and the page waits for none of them. A row taken
// from the list still closes its gap.
func TestAListsRowsStandStillAsItsPageLeaves(t *testing.T) {
	list := NewList()
	page := NewPad(list)
	host := Column(page)
	w, u := gunimtest.Show(t, geom.Sz(300, 300), host)
	run := func(n int) {
		for range n {
			w.Frame(time.Second / 60)
		}
	}
	sync := func(items ...string) {
		Sync(list, u, items, func(s string) Key { return Key(s) }, NewLabel, nil)
	}
	run(5)
	sync("one", "two", "three")
	run(60)
	sync("one", "three")
	run(3)
	if h := list.rows["two"].height.Value(); h <= 0 || h >= list.rows["one"].height.Value() {
		t.Errorf("taken from the list, a row is %v tall, want closing", h)
	}
	run(60)
	tall := list.rows["one"].height.Value()
	u.Remove(page)
	run(1)
	if r := list.rows["one"]; r.height.Value() != tall || r.fade.Value() < 1 {
		t.Errorf("as its page leaves, a row is %v tall at %v, from %v", r.height.Value(), r.fade.Value(), tall)
	}
	run(1)
	if u.Holds(page) {
		t.Error("the page waits for its list's rows")
	}
}

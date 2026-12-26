package filemanager

import (
	"errors"
	"fmt"
	"os"
	"testing"

	"github.com/marrasen/gunim"
)

// A folder that can't be read any more, and then can again: its rows leave
// and come one after another, and the words that say why fade in and out.
func TestAFolderThatFailsFadesItsMessageInAndOut(t *testing.T) {
	h := newHarness(t, "a.txt", "b.txt")
	h.until("the rows arrive", func() bool { return len(h.shown()) == 2 })
	h.frames(60)
	pg := h.b.listing.cur
	away := h.dir + "-away"
	if err := os.Rename(h.dir, away); err != nil {
		t.Fatal(err)
	}
	h.a.poll()
	last, between := float32(0), 0
	left := false
	// smooth checks a frame's alpha against the one before.
	smooth := func() {
		a := pg.msgFade.alpha()
		if d := a - last; d > 0.5 || d < -0.5 {
			t.Fatalf("the message went from %v to %v in a frame", last, a)
		}
		if a > 0 && a < 1 {
			between++
		}
		last = a
	}
	h.until("the message shows", func() bool {
		smooth()
		left = left || pg.grid.Rows() == 2 && pg.veil.Value() > 0 && pg.veil.Value() < 1
		return pg.msg.Text != "" && pg.msgFade.alpha() == 1
	})
	if between == 0 || !left {
		t.Fatalf("the message came with %d frames between, the rows leaving: %v", between, left)
	}
	between = 0
	if err := os.Rename(away, h.dir); err != nil {
		t.Fatal(err)
	}
	h.a.poll()
	h.until("the rows are back and the message gone", func() bool {
		smooth()
		return len(h.shown()) == 2 && pg.msg.Text == ""
	})
	if between == 0 || pg.msgFade.alpha() != 0 {
		t.Fatalf("the message went with %d frames between, to %v", between, pg.msgFade.alpha())
	}
	if pg != h.b.listing.cur {
		t.Fatal("the folder came back on another page")
	}
}

// One message takes another's place by fading out first.
func TestAListingsMessageChangesByFading(t *testing.T) {
	h := newDndHarness(t, ".hidden")
	h.until("the folder says all is hidden", func() bool {
		pg := h.b.listing.cur
		return pg != nil && pg.msg.Text == "Everything here is hidden. Show hidden files with Ctrl+H." && pg.msgFade.alpha() == 1
	})
	pg := h.b.listing.cur
	h.ui(func(_ *browser, u *gunim.UI) { pg.set(Listing{Gen: pg.gen, Err: "Reconnecting…"}, u) })
	h.frames(2)
	if pg.msg.Text != "Everything here is hidden. Show hidden files with Ctrl+H." || pg.msgFade.alpha() >= 1 {
		t.Fatalf("a moment on, %q stands at %v, on its way to %q", pg.msg.Text, pg.msgFade.alpha(), pg.msgFade.to)
	}
	h.until("the new message shows", func() bool { return pg.msg.Text == "Reconnecting…" && pg.msgFade.alpha() == 1 })
	h.ui(func(_ *browser, u *gunim.UI) { pg.set(Listing{Gen: pg.gen, Loading: true}, u) })
	h.frames(2)
	if in := pg.barIn.Value(); in <= 0 || in >= 1 {
		t.Fatalf("a moment on, the bar stands at %v", in)
	}
	h.ui(func(_ *browser, u *gunim.UI) { pg.set(Listing{Gen: pg.gen}, u) })
	h.until("the bar rests, gone", func() bool { return pg.barIn.Value() == 0 && !pg.bar.Indeterminate })
}

// In the icon view the tiles of a folder that can't be read any more fade
// out where they are.
func TestAFolderThatFailsFadesItsTilesOut(t *testing.T) {
	h := newHarness(t, "a.txt", "b.txt")
	h.until("the rows arrive", func() bool { return len(h.shown()) == 2 })
	h.do(Command{Name: CmdViewIcons})
	pg := h.b.listing.cur
	h.until("the tiles show", func() bool { return pg.icons.grid.Built() == 2 })
	h.frames(90)
	away := h.dir + "-away"
	if err := os.Rename(h.dir, away); err != nil {
		t.Fatal(err)
	}
	h.a.poll()
	h.until("the folder fails", func() bool { return pg.failed })
	h.frames(2)
	if n := pg.icons.grid.Built(); n != 2 {
		t.Fatalf("a moment on, %d tiles show, want both on their way out", n)
	}
	h.until("the tiles are gone", func() bool { return pg.icons.grid.Built() == 0 })
	if err := os.Rename(away, h.dir); err != nil {
		t.Fatal(err)
	}
	h.a.poll()
	h.until("the tiles are back", func() bool { return pg.icons.grid.Built() == 2 && !pg.failed })
}

// Rows scrolled to and selected stay where they are, selected, as they fade
// out, and a folder read again before they are gone has them fade back.
func TestAScrolledFolderThatFailsFadesWhereItStands(t *testing.T) {
	names := make([]string, 300)
	for i := range names {
		names[i] = fmt.Sprintf("f%03d.txt", i)
	}
	h := newDndHarness(t, names...)
	h.until("the rows arrive", func() bool { return len(h.shown()) == 300 })
	pg := h.b.listing.cur
	h.ui(func(_ *browser, u *gunim.UI) {
		pg.grid.SetSelectedRows([][2]int{{205, 206}}, 205, u)
		pg.grid.ScrollTo(200, u)
	})
	h.frames(120)
	top := pg.grid.Top()
	if top < 100 {
		t.Fatalf("the view is at row %v", top)
	}
	fail := func(on bool) {
		l := Listing{Gen: pg.gen, Total: 300, All: 300, Sort: SortBy(pg.sorted[0])}
		if on {
			l = Listing{Gen: pg.gen, Err: "Reconnecting…", Sort: l.Sort}
		}
		h.ui(func(_ *browser, u *gunim.UI) { pg.set(l, u) })
	}
	fail(true)
	h.frames(3)
	if v := pg.veil.Value(); v <= 0 || v >= 1 || pg.grid.Top() != top || !pg.grid.IsSelected(205) {
		t.Fatalf("fading at %v, the view is at %v, was %v, with the row selected: %v", v, pg.grid.Top(), top, pg.grid.IsSelected(205))
	}
	fail(false)
	h.until("the rows fade back", func() bool { return pg.veil.Value() == 0 })
	if pg.grid.Rows() != 300 || pg.grid.Top() != top || !pg.grid.IsSelected(205) {
		t.Fatalf("back, there are %d rows at %v", pg.grid.Rows(), pg.grid.Top())
	}
	fail(true)
	h.frames(3)
	// Opened again as they fade, the rows stay until it is known how it went.
	h.ui(func(_ *browser, u *gunim.UI) {
		pg.set(Listing{Gen: pg.gen, Loading: true, Sort: SortBy(pg.sorted[0])}, u)
	})
	if pg.grid.Rows() != 300 || pg.grid.Top() != top {
		t.Fatalf("read again as they fade, there are %d rows at %v", pg.grid.Rows(), pg.grid.Top())
	}
	h.until("the rows are gone", func() bool { return pg.grid.Rows() == 0 })
	if pg.veil.Value() < 0.99 {
		t.Fatalf("the rows went with the veil at %v", pg.veil.Value())
	}
}

// Typing on in a filter that matches nothing changes the message where it
// is, with no fade at each letter.
func TestTheFiltersMessageFollowsTheTyping(t *testing.T) {
	h := newHarness(t, "a.txt")
	h.until("the rows arrive", func() bool { return len(h.shown()) == 1 })
	h.do(FilterChanged{Text: "z"})
	pg := h.b.listing.cur
	h.until("the message shows", func() bool { return pg.msg.Text == "Nothing here matches “z”." && pg.msgFade.alpha() == 1 })
	h.do(FilterChanged{Text: "zz"})
	if pg.msg.Text != "Nothing here matches “zz”." || pg.msgFade.alpha() != 1 {
		t.Fatalf("typed on, %q stands at %v", pg.msg.Text, pg.msgFade.alpha())
	}
}

// A click on a row on its way out doesn't let go of what was selected.
func TestARowClickedAsItsFolderFailsKeepsTheSelection(t *testing.T) {
	h := newHarness(t, "a.txt", "b.txt")
	h.until("the rows arrive", func() bool { return len(h.shown()) == 2 })
	h.pick("a.txt")
	h.a.nav.err = errors.New("gone")
	h.do(Selected{Gen: h.a.nav.gen, Runs: [][2]int{{1, 2}}, Cursor: 1})
	if !h.a.nav.sel["a.txt"] || len(h.a.nav.sel) != 1 {
		t.Fatalf("selected is %v", h.a.nav.sel)
	}
}

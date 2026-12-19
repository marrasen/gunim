package markdown

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/widget"
)

func TestHeadingsAreNamedAsLinksNameThem(t *testing.T) {
	v := New("# Getting *started*, fast!\n\n## Set-up & `run_it`\n\n> ## Quoted\n\n- # In a list\n\n## Över 2 öar\n\n## Quoted\n\n## Quoted")
	v.parse()
	want := []string{"getting-started-fast", "set-up-run_it", "quoted", "in-a-list", "över-2-öar", "quoted-1", "quoted-2"}
	if !slices.Equal(v.headings, want) {
		t.Errorf("named %q, want %q", v.headings, want)
	}
	for id, want := range map[string]int{"set-up--run_it": 1, "Quoted-1": 5, "%C3%B6ver-2-%C3%B6ar": 4, "user-content-quoted": 2, "": -1, "top": -1} {
		if got, ok := v.findHeading(id); !ok || got != want {
			t.Errorf("#%s is heading %d, %v, want %d", id, got, ok, want)
		}
	}
	if _, ok := v.findHeading("nowhere"); ok {
		t.Error("found a heading that isn't there")
	}
}

// A click on a link to a heading brings it to the top and sends nothing, and so does naming one of a text set just now.
func TestALinkToAHeadingScrollsThere(t *testing.T) {
	filler := strings.Repeat("Some words.\n\n", 60)
	v := New("[down](#the-end) [nowhere](#gone)\n\n" + filler + "## The end\n\n" + filler)
	w, ui := gunimtest.Show(t, geom.Sz(400, 300), widget.NewScroll(v))
	w.PaintWhenLooked(false)
	run := func(n int) {
		for range n {
			w.Frame(time.Second / 60)
		}
	}
	run(2)
	// top is where heading i shows in the window.
	top := func(i int) float32 {
		at, _ := ui.Bounds(v)
		return at.Min.Y + v.tops[i]
	}
	click := func(at geom.Point) {
		w.Input(input.PointerDown{Pos: at, Button: input.ButtonPrimary, Clicks: 1})
		w.Input(input.PointerUp{Pos: at, Button: input.ButtonPrimary})
	}
	click(centre(v, 0))
	last := top(0)
	for range 120 {
		run(1)
		now := top(0)
		if now < -40 { // the scroll's spring may go a little past
			t.Fatalf("the heading went past the top, to %v", now)
		}
		last = now
	}
	if last < 0 || last > 20 {
		t.Errorf("the heading is at %v, not at the top", last)
	}
	if got := sent(w); len(got) != 0 {
		t.Errorf("sent %v", got)
	}

	v.SetText("# Other\n\n" + filler + "# Last\n\n" + filler)
	if !v.ShowHeading("last", ui) || v.ShowHeading("gone", ui) {
		t.Error("found the wrong headings")
	}
	run(120)
	if at := top(1); at < 0 || at > 20 {
		t.Errorf("in the new text the heading is at %v, not at the top", at)
	}
	v.ShowHeading("", ui)
	run(120)
	if at := top(0); at < 0 || at > 20 {
		t.Errorf("the document's top is at %v", at)
	}
}

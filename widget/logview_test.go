package widget

import (
	"fmt"
	"strings"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
)

// stageLog shows a log view of n lines, each with a lead, in a window 600 by 300.
func stageLog(t *testing.T, n int, text func(i int) string) (v *LogView, w *gunim.Window, run func(int)) {
	t.Helper()
	v = NewLogView()
	lines := make([]LogLine, n)
	for i := range lines {
		lines[i] = LogLine{Lead: "09:00:00", Text: text(i)}
	}
	v.SetLines(lines, int64(n), nil)
	w, run = stage(t, &frame{child: v, size: geom.Sz(600, 300)})
	run(30)
	return v, w, run
}

// logPlace is where, in the view's space, the caret before rune i of line n sits, halfway down the line.
func logPlace(t *testing.T, v *LogView, n int64, i int) geom.Point {
	t.Helper()
	top, h, ok := v.list.RowRect(logKey(n))
	node, built := v.list.Row(logKey(n))
	if !ok || !built {
		t.Fatalf("line %d is not in view", n)
	}
	r := node.(*logRow)
	return v.listAt.Add(geom.Pt(r.x+r.text.run.CaretX(i), top+h/2))
}

func TestALogViewSelectsAcrossLinesAndCopies(t *testing.T) {
	v, w, run := stageLog(t, 5, func(i int) string { return fmt.Sprint("line number ", i) })
	from, to := logPlace(t, v, 1, 5), logPlace(t, v, 3, 4)
	w.Input(input.PointerMove{Pos: from})
	run(1)
	if c := w.Offscreen().Cursor(); c != input.CursorText {
		t.Fatalf("cursor %v over a log's lines, want the I-beam", c)
	}
	w.Input(input.PointerDown{Pos: from, Button: input.ButtonPrimary, Clicks: 1})
	for i, p := range []geom.Point{logPlace(t, v, 2, 3), to} {
		w.Input(input.PointerMove{Pos: p})
		run(1)
		if !v.held {
			t.Fatalf("move %d: the drag let go of the selection", i)
		}
	}
	w.Input(input.PointerUp{Pos: to, Button: input.ButtonPrimary})
	run(1)
	want := "number 1\n09:00:00 line number 2\n09:00:00 line"
	if got := v.SelectedText(); got != want {
		t.Fatalf("selected %q, want %q", got, want)
	}
	// Ctrl with Shift is another shortcut, which the log leaves.
	w.Input(input.KeyPress{Key: input.KeyC, Mods: input.ModControl | input.ModShift})
	run(1)
	if c, _ := w.Offscreen().Clipboard(); c != "" {
		t.Fatalf("Ctrl+Shift+C copied %q, want nothing", c)
	}
	w.Input(input.KeyPress{Key: input.KeyC, Mods: input.ModControl})
	run(1)
	if c, _ := w.Offscreen().Clipboard(); c != want {
		t.Fatalf("clipboard %q, want %q", c, want)
	}
}

func TestALogViewSelectsAWordALineAndEverything(t *testing.T) {
	v, w, run := stageLog(t, 3, func(i int) string { return fmt.Sprint("stream failed on ", i) })
	at := logPlace(t, v, 1, 9)
	w.Input(input.PointerDown{Pos: at, Button: input.ButtonPrimary, Clicks: 1})
	w.Input(input.PointerUp{Pos: at, Button: input.ButtonPrimary})
	w.Input(input.PointerDown{Pos: at, Button: input.ButtonPrimary, Clicks: 2})
	w.Input(input.PointerUp{Pos: at, Button: input.ButtonPrimary})
	run(1)
	if got := v.SelectedText(); got != "failed" {
		t.Fatalf("a double click selected %q, want failed", got)
	}
	w.Input(input.PointerDown{Pos: at, Button: input.ButtonPrimary, Clicks: 3})
	w.Input(input.PointerUp{Pos: at, Button: input.ButtonPrimary})
	run(1)
	if got := v.SelectedText(); got != "09:00:00 stream failed on 1" {
		t.Fatalf("a triple click selected %q, want the line", got)
	}
	w.Input(input.KeyPress{Key: input.KeyA, Mods: input.ModControl})
	run(1)
	want := "09:00:00 stream failed on 0\n09:00:00 stream failed on 1\n09:00:00 stream failed on 2"
	if got := v.SelectedText(); got != want {
		t.Fatalf("Ctrl+A selected %q, want %q", got, want)
	}
}

// A line too long to show is copied whole.
func TestALogViewCopiesALineCutShortWhole(t *testing.T) {
	long := strings.Repeat("a stream failed ", 40)
	v, w, run := stageLog(t, 1, func(int) string { return long })
	at := logPlace(t, v, 0, 2)
	w.Input(input.PointerDown{Pos: at, Button: input.ButtonPrimary, Clicks: 3})
	w.Input(input.PointerUp{Pos: at, Button: input.ButtonPrimary})
	w.Input(input.KeyPress{Key: input.KeyC, Mods: input.ModControl})
	run(1)
	if c, _ := w.Offscreen().Clipboard(); c != "09:00:00 "+long {
		t.Fatalf("clipboard %q, want the whole line", c)
	}
}

// A selection held below the lines scrolls them on every frame, and takes in the lines that come into view.
func TestALogViewSelectionHeldBelowScrollsOn(t *testing.T) {
	v, w, run := stageLog(t, 200, func(i int) string { return fmt.Sprint("line ", i) })
	w.Input(input.Scroll{Pos: geom.Pt(100, 100), Delta: geom.Pt(0, 2000)})
	run(60)
	if v.list.AtEnd() {
		t.Fatal("scrolled up, the log is still at its end")
	}
	key, ok := v.list.drawnAt(5)
	if !ok {
		t.Fatal("no line at the top of the view")
	}
	var first int64
	if _, err := fmt.Sscan(string(key), &first); err != nil {
		t.Fatalf("the top line's key %q is not a number: %v", key, err)
	}
	w.Input(input.PointerDown{Pos: logPlace(t, v, first, 0), Button: input.ButtonPrimary, Clicks: 1})
	w.Input(input.PointerMove{Pos: geom.Pt(100, 320)})
	last, off := v.caret.line, v.list.offset.Value()
	for i := range 30 {
		run(1)
		if got := v.list.offset.Value(); got < off {
			t.Fatalf("frame %d: the lines scrolled back, from %v to %v", i, off, got)
		}
		if v.caret.line < last {
			t.Fatalf("frame %d: the selection's end went back, from line %d to %d", i, last, v.caret.line)
		}
		off, last = v.list.offset.Value(), v.caret.line
	}
	w.Input(input.PointerUp{Pos: geom.Pt(100, 320), Button: input.ButtonPrimary})
	run(1)
	if v.caret.line <= first+15 {
		t.Fatalf("held below for half a second, the selection reaches line %d from %d", v.caret.line, first)
	}
	if got := strings.Count(v.SelectedText(), "\n"); int64(got) != v.caret.line-first {
		t.Fatalf("the selection holds %d breaks, want %d", got, v.caret.line-first)
	}
}

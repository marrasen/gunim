package widget

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
)

// tableModel is what a table holds, worked out the slow way: its keys, the first of each duplicate, the cursor's
// place in them, and the marks.
type tableModel struct {
	keys   []Key
	cursor int
	marked map[Key]bool
}

// set takes keys as the table's rows: the cursor stays on its row while the row stays, and keeps its place while it
// goes, and marks go with their rows.
func (m *tableModel) set(keys []Key) {
	var next []Key
	at := map[Key]int{}
	for _, k := range keys {
		if _, ok := at[k]; !ok {
			at[k] = len(next)
			next = append(next, k)
		}
	}
	c := m.cursor
	if c >= 0 && c < len(m.keys) {
		if i, ok := at[m.keys[c]]; ok {
			c = i
		}
	}
	m.keys, m.cursor = next, max(min(c, len(next)-1), 0)
	for k := range m.marked {
		if _, ok := at[k]; !ok {
			delete(m.marked, k)
		}
	}
}

// index returns k's place in the keys, or -1.
func (m *tableModel) index(k Key) int { return slices.Index(m.keys, k) }

// selects says row k is selected: marked, or the cursor's row while none is.
func (m *tableModel) selects(k Key) bool {
	if len(m.marked) > 0 {
		return m.marked[k]
	}
	return len(m.keys) > 0 && m.keys[m.cursor] == k
}

// tableChange returns keys changed at random from cur, which may hold duplicates.
func tableChange(rng *rand.Rand, cur []Key, fresh *int) []Key {
	next := slices.Clone(cur)
	at := rng.IntN(len(next) + 1)
	newKey := func() Key {
		*fresh++
		return Key(fmt.Sprint("n", *fresh))
	}
	switch rng.IntN(11) {
	case 0: // rows arrive
		for range 1 + rng.IntN(40) {
			next = slices.Insert(next, at, newKey())
		}
	case 1: // rows go
		next = slices.Delete(next, at, min(len(next), at+1+rng.IntN(40)))
	case 2: // a row moves
		if len(next) > 1 {
			i := rng.IntN(len(next))
			k := next[i]
			next = slices.Delete(next, i, i+1)
			next = slices.Insert(next, rng.IntN(len(next)+1), k)
		}
	case 3: // a few rows swap
		for range 1 + rng.IntN(5) {
			if len(next) > 0 {
				i, j := rng.IntN(len(next)), rng.IntN(len(next))
				next[i], next[j] = next[j], next[i]
			}
		}
	case 4: // a part, or all, turns round
		i, j := rng.IntN(len(next)+1), rng.IntN(len(next)+1)
		if rng.IntN(3) == 0 {
			i, j = 0, len(next)
		}
		slices.Reverse(next[min(i, j):max(i, j)])
	case 5: // a sort
		rng.Shuffle(len(next), func(i, j int) { next[i], next[j] = next[j], next[i] })
	case 6: // a key twice, or three times
		for range 1 + rng.IntN(2) {
			if len(next) > 0 {
				next = slices.Insert(next, rng.IntN(len(next)+1), next[rng.IntN(len(next))])
			}
		}
	case 7: // none
		next = nil
	case 8: // all new
		next = next[:0]
		for range rng.IntN(60) {
			next = append(next, newKey())
		}
	case 9: // a row renamed
		if len(next) > 0 {
			next[rng.IntN(len(next))] = newKey()
		}
	case 10: // the same again
	}
	if len(next) == 0 && rng.IntN(3) > 0 {
		next = keys(1 + rng.IntN(300))
	}
	return next
}

// A table's keys, cursor and marks follow changes at random, sent as one to three SetKeys before a frame, with the
// cursor and marks set between: rows arriving, going, moving, swapping and turning round, sorts, duplicates, no keys
// and all new keys. On every frame the table holds what a model worked out the slow way holds, finds each row's
// place, finds none for a row gone, and each built row shows its selection and the cursor as the model says. Some
// changes come while rows still arrive and leave, and some with the table at rest.
func TestATableKeepsItsKeysThroughChangesAtRandom(t *testing.T) {
	tb := NewTable(TableColumn{Title: "Name"})
	tb.Row = func(k Key) TableRow { return TableRow{Cells: []string{string(k)}} }
	tb.SetKeys(keys(300), nil)
	w, run := stage(t, &frame{child: tb, size: geom.Sz(400, 300)})
	gunim.RegisterPatch(w, "stage", func(_ gunim.Node, p doPatch, u *gunim.UI) { p.fn(u) })
	send := func(fn func(u *gunim.UI)) {
		t.Helper()
		if err := w.Client().Patch("stage", doPatch{fn}); err != nil {
			t.Fatal(err)
		}
	}
	run(1)
	m := &tableModel{keys: keys(300), marked: map[Key]bool{}}
	rng := rand.New(rand.NewPCG(70, 1))
	cur := keys(300)
	fresh := 0
	var gone []Key
	pick := func() Key {
		if len(cur) == 0 || rng.IntN(5) == 0 {
			return "none"
		}
		return cur[rng.IntN(len(cur))]
	}
	for step := range 400 {
		for range 1 + rng.IntN(3) {
			was := m.keys
			cur = tableChange(rng, cur, &fresh)
			next := slices.Clone(cur)
			send(func(u *gunim.UI) { tb.SetKeys(next, u) })
			m.set(next)
			for _, k := range was {
				if m.index(k) < 0 {
					gone = append(gone, k)
				}
			}
		}
		if len(gone) > 50 {
			gone = gone[len(gone)-50:]
		}
		switch rng.IntN(6) {
		case 0:
			k := pick()
			send(func(u *gunim.UI) { tb.SetCursor(k, u) })
			if i := m.index(k); i >= 0 {
				m.cursor = i
			}
		case 1:
			k := pick()
			send(func(u *gunim.UI) { tb.JumpTo(k, u) })
			m.cursor = max(m.index(k), 0)
		case 2:
			ks := make([]Key, 0, 20)
			for range rng.IntN(20) {
				ks = append(ks, pick())
			}
			send(func(*gunim.UI) { tb.SetMarked(ks) })
			clear(m.marked)
			for _, k := range ks {
				if m.index(k) >= 0 {
					m.marked[k] = true
				}
			}
		case 3:
			send(func(*gunim.UI) { tb.ClearMarks() })
			clear(m.marked)
		case 4:
			y := float32(rng.IntN(len(m.keys)*26 + 1))
			send(func(*gunim.UI) { tb.list.jumpToY(y) })
		}
		frames := 1 + rng.IntN(8)
		if rng.IntN(3) == 0 {
			// Long enough for every row to arrive and leave, so the next change finds the table at rest.
			frames = 40
		}
		for f := range frames {
			run(1)
			fail := func(format string, args ...any) {
				t.Helper()
				t.Fatalf("step %d frame %d: %s", step, f, fmt.Sprintf(format, args...))
			}
			if !slices.Equal(tb.keys, m.keys) {
				fail("the table holds %v, want %v", tb.keys, m.keys)
			}
			var shown []Key
			for i, k := range tb.list.order {
				if !tb.list.left[i] {
					shown = append(shown, k)
				}
			}
			if !slices.Equal(shown, m.keys) {
				fail("the list holds %v, want %v", shown, m.keys)
			}
			if k, ok := tb.Cursor(); ok != (len(m.keys) > 0) || ok && k != m.keys[m.cursor] {
				fail("the cursor is on %q (%v), want %d of %v", k, ok, m.cursor, m.keys)
			}
			var marked []Key
			for _, k := range m.keys {
				if m.marked[k] {
					marked = append(marked, k)
				}
			}
			if got := tb.Marked(); !slices.Equal(got, marked) {
				fail("marked %v, want %v", got, marked)
			}
			for i, k := range m.keys {
				if got := tb.place(k); got != i {
					fail("row %s is at %d, found at %d", k, i, got)
				}
			}
			for _, k := range gone {
				if m.index(k) < 0 && tb.place(k) != -1 {
					fail("row %s is gone, found at %d", k, tb.place(k))
				}
			}
			for k, r := range tb.list.live {
				if _, ok := r.child.(*tableRow); !ok {
					continue
				}
				want := m.index(k) >= 0 && m.selects(k)
				if got := tb.selects(k); got != want {
					fail("row %s selected %v, want %v", k, got, want)
				}
				cursor := len(m.keys) > 0 && m.keys[m.cursor] == k
				if got := tb.on(k); got != cursor {
					fail("row %s has the cursor %v, want %v", k, got, cursor)
				}
			}
		}
	}
}

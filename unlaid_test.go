package gunim

import (
	"bytes"
	"io"
	"log"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
)

// lateHolder puts kid in the tree in its first layout, as a node that builds a part as it lays out, but lays out only
// the children its Children hold, which leave kid out until the next layout.
type lateHolder struct {
	kid  Node
	into bool
}

func (h *lateHolder) Layout(c Constraints, f Frame, kids Children) geom.Size {
	if !h.into {
		h.into = true
		f.UI().Insert(h, h.kid)
	}
	for k := range kids.All {
		k.Layout(Loose(c.Max))
		k.Place(geom.Pt(40, 30))
	}
	return c.Max
}

func (h *lateHolder) Paint(p *paint.Painter, _ Frame, _ geom.Size, kids Children) {
	for k := range kids.All {
		k.Paint(p)
	}
}

// A node never laid out paints nothing: the frame that brings it without laying it out shows none of it, never at
// its parent's corner, and the next shows it where it is placed.
func TestANodeNeverLaidOutPaintsNothing(t *testing.T) {
	w := newWindow(driver.Offscreen(geom.Sz(200, 200)), nil)
	kid := &oneSpot{}
	h := &lateHolder{kid: kid}
	w.ui.Insert(w.ui.Root(), h)
	w.Frame(time.Second / 60)
	if r, ok := w.ui.Bounds(kid); ok {
		t.Fatalf("the frame that brought the node without laying it out painted it at %v", r)
	}
	w.ui.Invalidate()
	w.Frame(time.Second / 60)
	if r, ok := w.ui.Bounds(kid); !ok || r.Min != geom.Pt(40, 30) {
		t.Fatalf("laid out, the node painted at %v, %v; want at 40,30", r, ok)
	}
}

// oneSpot is a node 10 by 10.
type oneSpot struct{ _ int }

func (*oneSpot) Layout(c Constraints, _ Frame, _ Children) geom.Size {
	return c.Constrain(geom.Sz(10, 10))
}
func (*oneSpot) Paint(p *paint.Painter, _ Frame, s geom.Size, _ Children) {
	p.RRect(geom.Rect{Max: s.Point()}, 0, paint.Solid(paint.RGB(0, 0, 0)))
}

// midBuilder holds children placed 20 apart down its side, in the order its Children give them, and in one layout
// brings bring at 0 among them, by BuildAt or by InsertAt, after the rest. seen is the children that layout's
// Children gave, in order.
type midBuilder struct {
	bring  Node
	insert bool
	seen   []Node
}

func (m *midBuilder) Layout(c Constraints, f Frame, kids Children) geom.Size {
	var brought Child
	if m.bring != nil {
		if m.insert {
			f.UI().InsertAt(m, 0, m.bring)
		} else {
			brought = kids.BuildAt(0, m.bring)
		}
	}
	m.seen = m.seen[:0]
	y := float32(0)
	for k := range kids.All {
		m.seen = append(m.seen, k.Node())
		k.Layout(Loose(c.Max))
		k.Place(geom.Pt(0, y))
		y += 20
	}
	if brought.Node() != nil {
		brought.Layout(Loose(c.Max))
		brought.Place(geom.Pt(100, 0))
	}
	m.bring = nil
	return c.Max
}

func (m *midBuilder) Paint(p *paint.Painter, _ Frame, _ geom.Size, kids Children) {
	for k := range kids.All {
		k.Paint(p)
	}
}

// A child built in the middle of the children, with room in their array for it, leaves the layout that builds it
// every child it had, each in its place and laid out, and the new one laid out too; likewise one moved there, and
// one InsertAt puts there from inside a layout.
func TestBuildingInTheMiddleLeavesTheLayoutEveryChild(t *testing.T) {
	for _, c := range []struct {
		name   string
		insert bool
		move   bool
	}{{"BuildAt", false, false}, {"InsertAt", true, false}, {"BuildAt moving the last", false, true}} {
		w := newWindow(driver.Offscreen(geom.Sz(200, 200)), nil)
		m := &midBuilder{}
		w.ui.Insert(w.ui.Root(), m)
		a, b, last, d := &oneSpot{}, &oneSpot{}, &oneSpot{}, &oneSpot{}
		for _, n := range []Node{a, b, last} {
			w.ui.Insert(m, n)
		}
		w.Frame(time.Second / 60)
		if s := w.ui.index[m]; cap(s.kids) <= len(s.kids) {
			t.Fatalf("%s: the children's array has no room to shift in place: %d of %d", c.name, len(s.kids), cap(s.kids))
		}
		m.bring, m.insert = d, c.insert
		if c.move {
			m.bring = last
		}
		w.ui.Invalidate()
		w.Frame(time.Second / 60)
		if want := []Node{a, b, last}; !slices.Equal(m.seen, want) {
			t.Fatalf("%s: the layout that brought it saw %v, want %v", c.name, m.seen, want)
		}
		for i, n := range []Node{a, b, last} {
			r, ok := w.ui.Bounds(n)
			if c.move && n == last {
				if !ok || r.Min != geom.Pt(0, 40) && r.Min != geom.Pt(100, 0) {
					t.Fatalf("%s: the moved child painted %v at %v", c.name, ok, r)
				}
				continue
			}
			if !ok || r.Min != geom.Pt(0, float32(20*i)) {
				t.Fatalf("%s: child %d painted %v at %v, want at 0,%d", c.name, i, ok, r, 20*i)
			}
		}
		if !c.move && !c.insert {
			if r, ok := w.ui.Bounds(d); !ok || r.Min != geom.Pt(100, 0) {
				t.Fatalf("%s: the new child painted %v at %v, want at 100,0", c.name, ok, r)
			}
		}
	}
}

// GUNIM_DEBUG_UNLAID logs a node painted before it was ever laid out, once, with its parent.
func TestTheDebugSwitchLogsANodeNeverLaidOut(t *testing.T) {
	defer func(was bool) { unlaidDebug = was }(unlaidDebug)
	unlaidDebug = true
	var out bytes.Buffer
	defer func(w io.Writer, flags int) { log.SetOutput(w); log.SetFlags(flags) }(log.Writer(), log.Flags())
	log.SetOutput(&out)
	log.SetFlags(0)
	w := newWindow(driver.Offscreen(geom.Sz(200, 200)), nil)
	h := &lateHolder{kid: &oneSpot{}}
	w.ui.Insert(w.ui.Root(), h)
	w.Frame(time.Second / 60)
	w.ui.Invalidate()
	w.Frame(time.Second / 60)
	got := out.String()
	if strings.Count(got, "gunim: a *gunim.oneSpot in a *gunim.lateHolder was painted before it was ever laid out") != 1 {
		t.Fatalf("the switch logged %q", got)
	}
}

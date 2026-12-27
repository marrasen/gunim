package widget

import (
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// Scroll shows one child through a window it can scroll, vertically.
//
// The wheel sets a target and a spring carries the content there, so a
// fast flick of the wheel glides rather than jumps, and a new flick
// mid-glide carries on from the current speed. With DragScroll, the
// pointer drags the content and flings it, and it stretches past
// either end and springs back. A thin bar fades in while the content
// moves or the pointer is over it, and out once both stop; the pointer
// can drag the bar's thumb and press its track to page. At either end the wheel passes on to
// whatever scrolls outside, so scroll views nest. While a keyboard on the screen covers its bottom, it scrolls on
// far enough to bring the end of the content above the keyboard.
//
// The child is laid out with unbounded height and the width the Scroll
// is given, less its Padding at the sides, and less the bar's strip with
// Gutter where the right padding is narrower.
type Scroll struct {
	scrolling
	// Padding is the room round the child inside the scroll: the room
	// above and below it scrolls with it, and the bar runs down the right
	// side's room rather than inside it. Unset, there is none. A page in
	// a pane's whole width sets it, as to [SidePagePad] with
	// [SidePages.PagePad] set to none, so its margins are even and the
	// bar sits at the pane's edge.
	Padding theme.Token[geom.Insets]
	// Gutter keeps the strip along the right edge that the bar takes
	// clear of the content, whether it scrolls or not, so the bar never
	// lies over a control at the content's right edge and the content
	// never shifts as it comes to scroll. The strip lies in the right
	// Padding where that is as wide, adding to it only where it is not.
	// For a page of controls, as a settings page; a list or a text that
	// runs under the bar leaves it unset.
	Gutter bool
	// Index, when set, says what the content at the top of the view is in a word or two, as its letter or its day,
	// for the tag beside the handle of a Scroll with FastScroll while a finger holds it, or the mouse drags the bar.
	// at is how far down the child the view's top stands, in the child's space. It is asked as the view moves while
	// the thumb is held.
	Index func(at float32) string
	child gunim.Node
	// top is the room above the child at the last layout.
	top float32
	// place is where the Scroll stood in its window, for how far a keyboard on the screen covers it.
	place windowPlace
}

// NewScroll returns a Scroll showing child.
func NewScroll(child gunim.Node) *Scroll {
	s := &Scroll{scrolling: newScrolling(), child: child}
	s.tagOf = s.indexAt
	return s
}

// indexAt is what Index says of the content at offset at, or "".
func (s *Scroll) indexAt(at float32) string {
	if s.Index == nil {
		return ""
	}
	return s.Index(max(at-s.top, 0))
}

// Children implements [gunim.Composite].
func (s *Scroll) Children() []gunim.Node { return []gunim.Node{s.child} }

// Handle implements [gunim.Handler].
func (s *Scroll) Handle(e input.Event, u *gunim.UI) bool { return s.handle(e, u) }

// Reveal implements [gunim.Revealer]: it scrolls just far enough to
// bring inView fully into view, with a little room around it, and above
// a keyboard on the screen that covers the Scroll's bottom. Where that is
// past the end of the content as it is, as a fold opening at its end, the
// view follows the content down as it grows, until it gets there, the
// content stops growing or the user scrolls. inView is
// in the Scroll's own space: measured from the top of what shows, scrolled
// already, as [gunim.UI.Bounds] of a node inside less the Scroll's own
// gives it. For a box in the content, measured from the content's top,
// as a list's row is, use [Scroll.RevealContent]: passed here, it reads
// as further down than it is by how far the Scroll is scrolled, and the
// Scroll scrolls past it.
func (s *Scroll) Reveal(inView geom.Rect, u *gunim.UI) { s.reveal(inView, u) }

// RevealContent is [Scroll.Reveal] for inContent in the content's space,
// measured from the top of the child however far it is scrolled, as a
// list keeps its rows' boxes.
func (s *Scroll) RevealContent(inContent geom.Rect, u *gunim.UI) {
	s.revealContent(inContent.Add(geom.Pt(0, s.top)), u)
}

// EdgeScroll implements [gunim.EdgeScroller]: a drag held near the top
// or the bottom scrolls the view.
func (s *Scroll) EdgeScroll(p geom.Point, dt time.Duration, u *gunim.UI) geom.Point {
	return s.edgeScroll(p, dt, u)
}

// Layout implements [gunim.Node].
func (s *Scroll) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	own := c.Max
	kid := kids.At(0)
	pad := s.Padding.Get(f.Theme)
	right := pad.Right
	if s.Gutter {
		right = max(right, scrollStrip(f.Theme))
	}
	w := own.W
	if w > 0 {
		w = max(0, w-pad.Left-right)
	}
	s.top = pad.Top
	size := kid.Layout(gunim.Constraints{Min: geom.Sz(w, 0), Max: geom.Sz(w, 0)})
	size.H += pad.Top + pad.Bottom
	at := func() geom.Point { return geom.Pt(pad.Left, pad.Top-onPixels(s.offset.Value(), f.Scale)) }
	// Asked for no particular height, a scroll is as tall as what it
	// holds: there is nothing to scroll within. That is what lets a
	// parent measure the content first and then hand back the room it
	// can spare, as [Dialog] does with a long form.
	if own.H <= 0 {
		// Only measured: how far it is scrolled is left as it is, for
		// the layout with the room it is given, which follows. Fitted
		// to the whole of what it holds, it would scroll back to the
		// top every frame.
		kid.Place(at())
		return geom.Sz(own.W, max(size.H, c.Min.H))
	}
	_, kb := s.place.under(f)
	s.covered = min(kb, own.H)
	s.fit(size.H, own, f)
	kid.Place(at())
	return own
}

// Paint implements [gunim.Node].
func (s *Scroll) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	s.place.note(f, s)
	func() {
		defer s.layer(p, geom.Rect{Max: box.Point()}, f.Theme)()
		kids.At(0).Paint(p)
	}()
	s.paintBar(p, f)
}

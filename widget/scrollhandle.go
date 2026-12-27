package widget

import (
	"image/color"
	"time"

	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// Scroll handle tokens: the handle a finger drags down a long list, and the tag beside it that says where the list
// is. See [Scroll.FastScroll].
var (
	// ScrollHandleLength is how long the handle is, whatever the length of the content, and ScrollHandleWidth how
	// wide it is drawn. While a finger holds it, it grows as wide again as the bar grows under the pointer.
	ScrollHandleLength = theme.Length("scroll.handle.length", 48)
	ScrollHandleWidth  = theme.Length("scroll.handle.width", 8)
	// ScrollHandleReach is how far in from the view's right edge a finger takes the handle: a finger's width, though
	// the handle is drawn narrow.
	ScrollHandleReach = theme.Length("scroll.handle.reach", 48)
	// ScrollTagHeight is the height of the tag beside the handle, and ScrollTagSize the size of its words. The tag is
	// at least as wide as it is high, and ScrollTagPadding either side of longer words.
	ScrollTagHeight  = theme.TextRow("scroll.tag.height", 56)
	ScrollTagSize    = theme.FontSize("scroll.tag.size", 24)
	ScrollTagPadding = theme.Length("scroll.tag.padding", 16)
	// ScrollTagGap is the room between the tag and the handle.
	ScrollTagGap = theme.Length("scroll.tag.gap", 16)
	// ScrollTagFill fills the tag, and ScrollTagInk colours its words.
	ScrollTagFill = theme.Color("scroll.tag.fill", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0xff})
	ScrollTagInk  = theme.Foreground("scroll.tag.ink", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
	// ScrollTagFont is the face of the tag's words; nil takes the theme's.
	ScrollTagFont = theme.Choice[*text.Face]("scroll.tag.font", nil)
)

// handleFrom is how many views long the content is when the bar turns into a handle, and handleUntil how many views
// long it is when the handle turns back. The gap between keeps a list whose length is still counted, as rows come and
// are measured, from turning back and forth.
const (
	handleFrom  = 4
	handleUntil = 3
)

// scrollTag is the tag beside a held handle that says where the content is, as the letter or the day of the rows at
// the top of the view.
type scrollTag struct {
	shown *anim.Float
	// words is what the tag says, kept as it fades out, of the view at offset at, which asked says was asked.
	words  string
	at     float32
	asked  bool
	shaped shapedText
}

func newScrollTag() scrollTag { return scrollTag{shown: anim.NewFloat(0)} }

// wantsHandle reports whether the bar should be a handle: for a view that asks for one, by a finger, with content
// long enough.
func (s *scrolling) wantsHandle() bool {
	if !s.FastScroll || !s.finger || s.viewport <= 0 {
		return false
	}
	pages := s.content / s.viewport
	if s.ybar.fast.Target() > 0 {
		return pages >= handleUntil
	}
	return pages >= handleFrom
}

// fitHandle turns the bar into a handle, or back, as wantsHandle says. While the bar is hidden it turns at once;
// while it shows, it grows or shrinks to the other, so it never changes size from one frame to the next. A handle
// held stays a handle.
func (s *scrolling) fitHandle() {
	if s.ybar.gripped || s.ybar.fast == nil {
		return
	}
	var to float32
	if s.wantsHandle() {
		to = 1
	}
	if s.ybar.fast.Target() == to {
		return
	}
	if s.bars.value() < 0.001 {
		s.ybar.fast.Jump(to)
		return
	}
	s.ybar.fast.Animate(to, Quick.Get(s.th))
}

// stepTag shows the tag while the thumb of a view with FastScroll and an index is held, by a finger on its handle or
// the mouse on the plain bar, and steps its fade.
func (s *scrolling) stepTag(dt time.Duration) bool {
	on := s.ybar.gripped && s.tagOf != nil && s.FastScroll
	switch {
	case on && s.tag.shown.Target() != 1:
		s.tag.shown.Animate(1, Quick.Get(s.th))
	case !on && s.tag.shown.Target() != 0:
		s.tag.shown.Animate(0, Settle.Get(s.th))
	}
	return s.tag.shown.Step(dt)
}

// tagBox is where the tag stands, with its words shaped, and false where the view has no room for it. The tag keeps
// inside the view: in a narrow one it takes the room left of the handle, and its words fade out where they run past
// it.
func (s *scrolling) tagBox(th *theme.Live) (geom.Rect, text.Run, bool) {
	face := widgetFace(theme.Token[*text.Face]{}, ScrollTagFont, th)
	run := s.tag.shaped.shape(face, s.tag.words, ScrollTagSize.Get(th))
	h, pad := ScrollTagHeight.Get(th), ScrollTagPadding.Get(th)
	thumb := s.ybar.thumb(s.span(th), th)
	room := thumb.Min.X - ScrollTagGap.Get(th)
	if room < h {
		return geom.Rect{}, run, false
	}
	w := min(max(h, run.Advance+2*pad), room)
	mid := (thumb.Min.Y + thumb.Max.Y) / 2
	y := max(0, min(mid-h/2, s.viewport-h))
	return geom.Rc(room-w, y, w, h), run, true
}

// paintTag draws the tag beside the handle, faded as far as it shows: what the index says of the rows at the top of
// the view, on a rounded fill, level with the handle and kept inside the view.
func (s *scrolling) paintTag(p *paint.Painter, th *theme.Live) {
	if at := s.offset.Value(); s.tagOf != nil && s.ybar.gripped && (!s.tag.asked || at != s.tag.at) {
		// The index is asked only as the view moves.
		s.tag.words, s.tag.at, s.tag.asked = s.tagOf(at), at, true
	}
	if !s.ybar.gripped {
		s.tag.asked = false
	}
	t := min(max(s.tag.shown.Value(), 0), 1)
	if t < 0.001 || s.tag.words == "" || !s.scrollable() {
		return
	}
	box, run, ok := s.tagBox(th)
	if !ok {
		return
	}
	x, y, w, h, pad := box.Min.X, box.Min.Y, box.Size().W, box.Size().H, ScrollTagPadding.Get(th)
	defer p.Layer(paint.LayerOpts{Bounds: box, Opacity: t})()
	p.RRect(box, h/2, paint.Solid(ScrollTagFill.Get(th)))
	tx := x + max((w-run.Advance)/2, pad)
	run.PaintFaded(p, geom.Pt(tx, y+(h-run.Height())/2), ScrollTagInk.Get(th), max(x+w-pad-tx, 0), TextFade.Get(th))
}

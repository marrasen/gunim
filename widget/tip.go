package widget

import (
	"image/color"
	"math"
	"strings"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// Tip is a tooltip's card: its words on a small rounded card with a shadow, and an arrow out from one edge where the
// theme gives [TooltipArrow] a size. A [Tooltip] opens one in a popup by the pointer, with its arrow pointing at the
// pointer. An app puts one in its tree for a tip that stays in view, as a hint on a first run or a shot of a screen,
// and says where its arrow points with Arrow and ArrowAt.
//
// The card fades in as it arrives and out as it leaves. Words changed while it shows turn over in place: the words
// before slide up and away as the new come up under them, and the card glides to the new words' size. Words wider
// than [TooltipMaxWidth] wrap. Words after [TipHint] are a hint, shown smaller and quieter under the rest.
//
// The card keeps [MenuMargin] round it for its shadow and arrow, as a [Menu] does. In a popup whose window cannot
// blend, it fills its box, square, with no shadow and no arrow.
type Tip struct {
	// Text is the tip's words.
	Text string
	// Arrow is the edge of the card the arrow stands out from.
	Arrow TipArrow
	// ArrowAt is where along that edge the arrow's point stands: this far from the card's left edge, or, where it is
	// negative, back from its right edge. Zero puts it in the middle. The arrow keeps clear of the card's corners.
	ArrowAt float32

	// words is the words shown, and was the words before, while they turn over.
	words, was string
	in, turn   *anim.Float
	// w and h are the card's size, gliding to the size of the words; sized says they have been set once.
	w, h  *anim.Float
	sized bool
	// laid and wasLaid are the words and the words before, laid out.
	laid, wasLaid tipWords
	margin        float32
	// square says the card fills its box, in a popup whose window cannot blend.
	square bool
	// popped says a tooltip opened the card by the pointer, so its arrow points at the pointer: up from the card's
	// top where it opens below the pointer, and down from its bottom where it opens above.
	popped bool
	// room is the room round the popup's anchor, from FitPopup, and wide how wide the screen lets the tooltip's
	// window be, or 0 where nothing says.
	room driver.Room
	wide float32
	// side is the edge the arrow stands out from, as the last layout found it.
	side TipArrow
	// slid is how far the card stands right of where it asked to, pushed by the window's edge or the screen's.
	slid float32
}

// TipArrow is the edge of a [Tip]'s card its arrow stands out from.
type TipArrow uint8

// The edges an arrow stands out from.
const (
	// TipArrowNone draws no arrow.
	TipArrowNone TipArrow = iota
	// TipArrowUp stands the arrow on the card's top edge, pointing up at what is above the card.
	TipArrowUp
	// TipArrowDown stands the arrow on the card's bottom edge, pointing down at what is below it.
	TipArrowDown
)

// NewTip returns a tip of words, with no arrow.
func NewTip(words string) *Tip {
	return &Tip{
		Text: words, words: words,
		in: anim.NewFloat(0), turn: anim.NewFloat(1), w: anim.NewFloat(0), h: anim.NewFloat(0),
	}
}

// newPoppedTip returns the card a tooltip opens by the pointer.
func newPoppedTip(words string) *Tip {
	t := NewTip(words)
	t.popped = true
	return t
}

// tipNarrowest is the narrowest a tooltip's words wrap to, on the narrowest screen.
const tipNarrowest = 80

// FitPopup implements [gunim.PopupFitter]: the tooltip's words wrap to the screen's width, where it is narrower
// than [TooltipMaxWidth], and the arrow points up or down at the pointer as the tooltip opens below it or above.
func (t *Tip) FitPopup(r driver.Room) {
	t.room, t.wide = r, 0
	if wide := r.Left + r.Right; !math.IsInf(float64(wide), 1) {
		t.wide = wide
	}
}

// tipGlide is how the card's size glides as its words change.
var tipGlide = anim.Spring{Response: 0.3, Damping: 1}

// turnTo turns the words over to s.
func (t *Tip) turnTo(s string) {
	t.Text = s
	t.was, t.words = t.words, s
	t.turn.Jump(0)
	t.turn.Animate(1, anim.Spring{Response: 0.3, Damping: 0.85})
}

// Step implements [gunim.Animator].
func (t *Tip) Step(dt time.Duration) bool {
	in := t.in.Step(dt)
	turn := t.turn.Step(dt)
	w, h := t.w.Step(dt), t.h.Step(dt)
	return in || turn || w || h
}

// Transition implements [gunim.Transitioner].
func (t *Tip) Transition(p gunim.Presence, f gunim.Frame) bool {
	switch p {
	case gunim.Entering:
		t.in.Animate(1, Quick.Get(f.Theme))
	case gunim.Exiting:
		t.in.Animate(0, Quick.Get(f.Theme))
	case gunim.Present:
	}
	return !t.in.Active()
}

// PopupPadding implements [gunim.PopupPadder].
func (t *Tip) PopupPadding() geom.Insets { return geom.Uniform(t.margin) }

// arrowIn is how far in from the card's left edge the arrow of a tooltip opened by the pointer stands: clear of the
// corner by its half width, and as much again.
func arrowIn(th *theme.Live) float32 { return TooltipRadius.Get(th) + 2*TooltipArrow.Get(th) }

// Layout implements [gunim.Node]: as big as the card and the room round it, the card gliding to the size of its
// words.
func (t *Tip) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	th := f.Theme
	if t.Text != t.words {
		if t.sized {
			t.turnTo(t.Text)
		} else {
			t.words = t.Text
		}
	}
	t.square = f.InPopup() && !f.Transparent
	t.margin = 0
	if !t.square {
		t.margin = wholePixels(max(MenuMargin.Get(th), TooltipArrow.Get(th)), f.Scale)
	}
	pad := TooltipPadding.Get(th)
	widest := TooltipMaxWidth.Get(th)
	if t.wide > 0 {
		widest = max(min(widest, t.wide-pad.Left-pad.Right-2*t.margin), tipNarrowest)
	}
	words := t.laid.lay(f, t.words, widest)
	if t.turn.Value() < 1 {
		t.wasLaid.lay(f, t.was, widest)
	}
	// The card ends on whole pixels, so its edges and the arrow on one meet with no seam.
	w := ceilPixels(words.W+pad.Left+pad.Right, f.Scale)
	h := ceilPixels(words.H+pad.Top+pad.Bottom, f.Scale)
	if !t.sized {
		t.sized = true
		t.w.Jump(w)
		t.h.Jump(h)
	} else if t.w.Target() != w || t.h.Target() != h {
		t.w.Animate(w, tipGlide)
		t.h.Animate(h, tipGlide)
	}
	t.side = t.Arrow
	if t.popped {
		t.side = TipArrowUp
		if opensAbove(t.room, h+2*t.margin) {
			t.side = TipArrowDown
		}
	}
	return c.Constrain(geom.Sz(max(t.w.Value(), 0)+2*t.margin, max(t.h.Value(), 0)+2*t.margin))
}

// opensAbove reports whether a popup h tall opens above its anchor, with room round the anchor: where the screen
// runs out below and there is more room above, as [gunim.PopupOptions] says.
func opensAbove(room driver.Room, h float32) bool { return room.Below < h && room.Above > room.Below }

// ceilPixels returns v rounded up to whole device pixels at scale.
func ceilPixels(v, scale float32) float32 {
	if scale <= 0 {
		return v
	}
	return float32(math.Ceil(float64(v*scale-1e-3))) / scale
}

// TipHint sets off a tip's hint: the words after it show smaller and quieter, under the rest.
const TipHint = "\x1f"

// TipText returns a tooltip's words as a screen reader reads them, with the hint on a line of its own.
func TipText(s string) string { return strings.ReplaceAll(s, TipHint, "\n") }

// tipWords are one set of a tip's words laid out: the words up to [TipHint], and the hint after it.
type tipWords struct {
	main, hint tipLine
	hinted     bool
}

// tipLine is a run of a tip's words, shaped into run, or wrapped into para where wrapped says so.
type tipLine struct {
	run     shapedText
	para    laidText
	wrapped bool
}

// The hint's size and ink, against the words', the room above it, and how many lines it shows.
const (
	tipHintSize  = 0.9
	tipHintInk   = 0.62
	tipHintGap   = 3
	tipHintLines = 2
)

// lay lays out s, as wide as widest at most, and returns its size.
func (w *tipWords) lay(f gunim.Frame, s string, widest float32) geom.Size {
	size := TooltipSize.Get(f.Theme)
	main, hint := s, ""
	if i := strings.LastIndex(s, TipHint); i >= 0 {
		main, hint = s[:i], s[i+len(TipHint):]
	}
	got := w.main.lay(f, main, size, widest, tipLines)
	w.hinted = hint != ""
	if !w.hinted {
		return got
	}
	h := w.hint.lay(f, hint, size*tipHintSize, widest, tipHintLines)
	return geom.Sz(max(got.W, h.W), got.H+tipHintGap+h.H)
}

// lay shapes s into run, or wraps it into para, lines at most, where it is wider than widest, and returns its size.
func (l *tipLine) lay(f gunim.Frame, s string, size, widest float32, lines int) geom.Size {
	face := faceIn(Font, f.Theme)
	r := l.run.shape(face, s, size)
	if l.wrapped = r.Advance > widest; !l.wrapped {
		return geom.Sz(r.Advance, r.Height())
	}
	st := f.TextStyle(size)
	st.MaxLines = lines
	return l.para.layout(face, s, st, widest).Size
}

// paint paints the words from pos in ink, and the hint under them quieter.
func (w *tipWords) paint(p *paint.Painter, pos geom.Point, ink color.NRGBA) {
	w.main.paint(p, pos, ink)
	if w.hinted {
		w.hint.paint(p, pos.Add(geom.Pt(0, w.main.height()+tipHintGap)), fadedBy(ink, tipHintInk))
	}
}

// height is how tall the words stand, with the hint.
func (w *tipWords) height() float32 {
	if !w.hinted {
		return w.main.height()
	}
	return w.main.height() + tipHintGap + w.hint.height()
}

// paint paints the line from pos in ink.
func (l *tipLine) paint(p *paint.Painter, pos geom.Point, ink color.NRGBA) {
	if l.wrapped {
		l.para.p.Paint(p, pos, ink)
		return
	}
	l.run.run.Paint(p, pos, ink)
}

// height is how tall the line stands.
func (l *tipLine) height() float32 {
	if l.wrapped {
		return l.para.p.Size.H
	}
	return l.run.run.Height()
}

// Paint implements [gunim.Node].
func (t *Tip) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	th := f.Theme
	pad, card := TooltipPadding.Get(th), t.card()
	fill := TooltipFill.Get(th)
	if t.square {
		p.RRect(card, 0, paint.Solid(fill))
	} else {
		if in := t.in.Value(); t.in.Active() || in < 1 {
			defer p.Layer(paint.LayerOpts{Bounds: geom.Rect{Max: box.Point()}, Opacity: min(1, max(0, in))})()
		}
		radius := TooltipRadius.Get(th)
		p.ShadowRRect(card, radius, paint.Solid(fill), paint.Shadow{
			Offset: geom.Pt(0, 2), Blur: t.margin * 0.5, Color: MenuShadow.Get(th),
		})
		border := TooltipBorder.Get(th)
		if border.A > 0 {
			// A line round the card's outside, as CSS's box-shadow of a spread draws one
			p.RRectStroke(card.Inset(geom.Uniform(-0.5)), radius+0.5, paint.Fill{}, paint.Stroke{Width: 1, Color: border})
		}
		t.paintArrow(p, th, card, radius, fill, border)
	}
	at, ink := card.Min.Add(geom.Pt(pad.Left, pad.Top)), TooltipInk.Get(th)
	turn := min(max(t.turn.Value(), 0), 1)
	if turn >= 1 && !t.w.Active() && !t.h.Active() {
		t.laid.paint(p, at, ink)
		return
	}
	// The words turning over, and the card gliding, cut to the card.
	defer p.Layer(paint.LayerOpts{Bounds: card, Opacity: 1, Clip: true})()
	if turn < 1 {
		up := t.wasLaid.height()
		t.wasLaid.paint(p, at.Sub(geom.Pt(0, up*turn)), fadedBy(ink, 1-turn))
	}
	in := t.laid.height()
	t.laid.paint(p, at.Add(geom.Pt(0, in*(1-turn))), fadedBy(ink, turn))
}

// paintArrow draws the arrow out from the card's edge, as one ribbon that tapers from its base on the edge to its
// point.
func (t *Tip) paintArrow(p *paint.Painter, th *theme.Live, card geom.Rect, radius float32, fill, border color.NRGBA) {
	a := TooltipArrow.Get(th)
	if a <= 0 || t.side == TipArrowNone {
		return
	}
	x := card.Center().X
	switch {
	case t.popped:
		// The pointer stands arrowIn in from where the card asked to start, and moves back as far as the card slid.
		x = card.Min.X + arrowIn(th) - t.slid
	case t.ArrowAt > 0:
		x = card.Min.X + t.ArrowAt
	case t.ArrowAt < 0:
		x = card.Max.X + t.ArrowAt
	}
	// Clear of the corners, or in the middle of a card too narrow for that
	lo, hi := card.Min.X+radius+a, card.Max.X-radius-a
	x = min(max(x, lo), hi)
	if lo > hi {
		x = card.Center().X
	}
	out := float32(1)
	edge := card.Max.Y
	if t.side == TipArrowUp {
		out, edge = -1, card.Min.Y
	}
	if border.A > 0 {
		// The card's line runs on round the arrow: a ribbon a line wider each side under it. The arrow's sides run at
		// 45°, so a line 1 px across them stands √2 out along the edge and past the point.
		const r2 = math.Sqrt2
		p.Ribbon([]paint.RibbonPoint{
			{At: geom.Pt(x, edge), Width: 2 * (a + r2), Color: border},
			{At: geom.Pt(x, edge+out*(a+r2)), Color: border},
		})
	}
	p.Ribbon([]paint.RibbonPoint{{At: geom.Pt(x, edge), Width: 2 * a, Color: fill}, {At: geom.Pt(x, edge+out*a), Color: fill}})
}

// SlidPopup implements [gunim.PopupSlider]: a card the window's edge pushed sideways keeps its arrow at the pointer.
// Where the screen's edge will push it on, as the room round its anchor says, it takes that in too.
func (t *Tip) SlidPopup(dx float32) {
	t.slid = dx
	w := max(t.w.Target(), 0) + 2*t.margin
	if right := t.room.Right - dx; !math.IsInf(float64(right), 1) && w > right {
		t.slid += max(right-w, -(t.room.Left + dx))
	}
}

// Covers implements [gunim.Shaped]: the card takes the pointer, and the room round it lets it through to what lies
// under it.
func (t *Tip) Covers(p geom.Point) bool { return t.card().Contains(p) }

// CoverRects implements [gunim.RegionShaped]: a tooltip's window takes the pointer on its card alone.
func (t *Tip) CoverRects() []geom.Rect { return []geom.Rect{t.card()} }

// card is where the card stands in the tip's box as it glides to its size.
func (t *Tip) card() geom.Rect {
	at := geom.Pt(t.margin, t.margin)
	return geom.Rect{Min: at, Max: at.Add(geom.Pt(max(t.w.Value(), 0), max(t.h.Value(), 0)))}
}

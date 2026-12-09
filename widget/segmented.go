package widget

import (
	"fmt"
	"image/color"
	"slices"
	"sort"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// Segmented tokens.
var (
	// SegmentedHeight is a segmented control's height.
	SegmentedHeight = theme.TextRow("segmented.height", 28)
	// SegmentedPadding is the room either side of an option's icon and label.
	SegmentedPadding = theme.Length("segmented.padding", 12)
	// SegmentedTrack fills the track the options sit in, a shade apart from a card or the window behind it.
	SegmentedTrack = theme.Color("segmented.track", color.NRGBA{R: 0x12, G: 0x14, B: 0x19, A: 0xff})
	// SegmentedTrackRadius rounds the track, and SegmentedPillRadius the pill on the chosen option. Each is held to
	// half the height it rounds, so the default, 999, makes a pill.
	SegmentedTrackRadius = theme.Length("segmented.track.radius", 999)
	SegmentedPillRadius  = theme.Length("segmented.pill.radius", 999)
	// SegmentedInset is the room between the track's edge and the options, and so round the pill.
	SegmentedInset = theme.Length("segmented.inset", 2)
	// SegmentedPill fills the pill where a theme sets it, and else it is [Accent].
	SegmentedPill = theme.Color("segmented.pill", color.NRGBA{R: 0x4f, G: 0x8c, B: 0xff, A: 0xff})
	// SegmentedEdge is a 1 px ring just inside the track, SegmentedPillEdge one just inside the pill, and
	// SegmentedPillShadow the small shadow the pill casts. Each is clear, and so left out, by default.
	SegmentedEdge       = theme.Color("segmented.edge", color.NRGBA{})
	SegmentedPillEdge   = theme.Color("segmented.pill.edge", color.NRGBA{})
	SegmentedPillShadow = theme.Color("segmented.pill.shadow", color.NRGBA{})
	// SegmentedInk colours the options off the pill where a theme sets it, and else they are [Placeholder].
	// SegmentedSelectedInk colours the option on the pill where a theme sets it, and else it is [ButtonStrongInk].
	SegmentedInk         = theme.Foreground("segmented.ink", color.NRGBA{R: 0x8a, G: 0x90, B: 0x9c, A: 0xff})
	SegmentedSelectedInk = theme.Foreground("segmented.ink.selected", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
	// SegmentedSelectedFont is the face of the option on the pill. Unset, it is [MediumFont], or [Font] where a
	// theme sets Font and leaves MediumFont, as a button's label is. The others are in [Font]. Each option takes the
	// room of the wider of the two, so the options keep their places as the pill moves.
	SegmentedSelectedFont = theme.Choice[*text.Face]("segmented.font.selected", nil)
	// SegmentedMoved is what a screen reader hears when the chosen option goes and the choice moves to another: %s
	// is the name of the option now chosen.
	SegmentedMoved = theme.Choice("segmented.moved", "%s chosen")
)

// SegmentedItem is one option of a [Segmented]: an icon, a label or both.
type SegmentedItem struct {
	// Key names the option across SetItems, so the choice, the pill and a screen reader's hold stay on it as options
	// come, go and move. An option with no Key takes the place of an old option with no Key in the same place, and so
	// a change from options with keys to options without them grows every option in again. Keys are meant to be
	// unique: where one repeats, the first option with it is the one followed.
	Key   Key
	Label string
	Icon  *icon.Icon
}

// SegmentedLabels returns options of labels, each with no key.
func SegmentedLabels(labels ...string) []SegmentedItem {
	items := make([]SegmentedItem, len(labels))
	for i, l := range labels {
		items[i].Label = l
	}
	return items
}

// Segmented is a row of options in a rounded track, one of them chosen, with a pill that springs to the chosen one.
// The option under the pill reads in [SegmentedSelectedFont] and [SegmentedSelectedInk], fading in as the pill
// arrives. The tokens make a bright pill, or a quiet desktop one: a grey pill with a ring and a small shadow.
//
// Options set with SetItems come and go smoothly: a new option grows in from no width as its label fades in, one
// that goes fades and shrinks away, and the others slide to their new places with the pill on its option. A label
// or an icon that changes fades from the old to the new.
//
// A click on an option chooses it. With focus, Left and Right choose the option beside the chosen one, and Home and
// End the first and the last. Disabled, it fades faint and takes no clicks or keys. Every option is as wide as the widest,
// or, with Fit, as wide as its own label. Given less room, the options share it, and a label too long for its share ends
// in an ellipsis.
type Segmented struct {
	Control
	// IconSize, when set, is the icons' size in place of [IconSize].
	IconSize theme.Token[float32]
	// Track, when set, fills the track in place of [SegmentedTrack].
	Track theme.Token[color.NRGBA]
	// Fit makes each option as wide as its own icon and label, in place of every option as wide as the widest: for
	// options of lengths far apart, such as filters with counts.
	Fit bool
	// OnChange runs on the UI goroutine when the user chooses an option; a non-nil result is sent to the
	// application as the control's intent.
	OnChange func(i int, u *gunim.UI) gunim.Intent

	items    []SegmentedItem
	selected int
	// opts are the options drawn, in order: one for each item, and among them those still leaving. places holds
	// each item's place among them.
	opts   []*segOption
	places []int
	// pill is the pill's place, in items from the first. As items come and go the pill is drawn mend of the way
	// from there by mendX and mendW, so it leaves from where it was drawn and glides on to its place.
	pill, mend   *anim.Float
	mendX, mendW float32
	// hot is the item under the pointer, or -1. pointer is where the pointer was last seen over the control, and
	// in says it is over it still, so the light follows the options as they slide under a resting pointer.
	hot     int
	pointer float32
	in      bool
	click   Clicker
	// inset is [SegmentedInset], where the first option starts, and pad is [SegmentedPadding], from the last
	// layout. size is the control's size from the last layout.
	inset, pad float32
	size       geom.Size
	// lefts holds each option's left edge, and one more for the right edge of the last, and full each option's
	// width once whole, from the last layout or paint. width is an option's whole width where they are all alike,
	// as they are without Fit.
	lefts, full []float32
	width       float32
	// grew is how far the last Step moved the control's width.
	grew float32
	// say holds what a screen reader is to hear at the next layout, as the choice moved off an option that went.
	say *segSay
}

// segSay is the news that the choice moved to opt, for a screen reader through u.
type segSay struct {
	u   *gunim.UI
	opt *segOption
}

// segOption is one option drawn: an item, or one leaving.
type segOption struct {
	item SegmentedItem
	// index is the option's place among the items, or -1 for one leaving.
	index int
	// shown is how far the option is in: its share of its whole width, and its words' strength.
	shown *anim.Float
	// glow is how far its words have lit, under the pointer.
	glow *anim.Float
	// shaped and shapedOn hold the label in [Font] and in [SegmentedSelectedFont], and content is the width of the
	// icon and label, from the last layout.
	shaped, shapedOn shapedText
	// cuts are the label in each face cut to fit.
	cuts    [2]fitText
	content float32
	// wide is the width the option makes room for: content, gliding to a new label's width. sized says it has been
	// measured once, and resize that the label changed and the width glides to the new one.
	wide          *anim.Float
	sized, resize bool
	// swap is how far what the option shows now has faded in: 1 at rest. gone holds what it showed before, each
	// fading out from where it was.
	swap *anim.Float
	gone []*segFade
}

// segFade is a label or icon an option showed before it changed, fading out.
type segFade struct {
	item             SegmentedItem
	shaped, shapedOn shapedText
	cuts             [2]fitText
	content          float32
	shown            *anim.Float
}

// NewSegmented returns a segmented control of labels, the first chosen.
func NewSegmented(labels ...string) *Segmented {
	s := &Segmented{Control: newControl(), pill: anim.NewFloat(0), mend: anim.NewFloat(0), hot: -1}
	s.Add(s.pill, s.mend)
	s.SetItems(SegmentedLabels(labels...), nil)
	return s
}

// Len returns how many options there are.
func (s *Segmented) Len() int { return len(s.items) }

// Items returns the options.
func (s *Segmented) Items() []SegmentedItem { return s.items }

// Selected returns the chosen option.
func (s *Segmented) Selected() int { return s.selected }

// SetSelected chooses option i and sends no intent. Once the control is laid out the pill springs to it; before
// that, or with a nil u, it jumps.
func (s *Segmented) SetSelected(i int, u *gunim.UI) {
	if i < 0 || i >= s.Len() || i == s.selected {
		return
	}
	s.selected = i
	if !s.laid || u == nil {
		s.pill.Jump(float32(i))
		return
	}
	s.pill.Animate(float32(i), Bounce.Get(u.Theme()))
	u.Invalidate()
}

// SetItems makes items the options, and sends no intent. Once laid out, an option that comes grows in, one that goes
// shrinks away, a label or an icon that changes fades to the new one, and the rest slide to their places; before
// that, or with a nil u, they take their places at once.
//
// The choice stays on its option, found by Key, and the pill goes with it. Where the chosen option goes, the option
// now in its place is chosen, or the last where it was the last. While the control has the keyboard, a screen reader
// hears which at the next layout ([SegmentedMoved]), unless the application chose another before it.
func (s *Segmented) SetItems(items []SegmentedItem, u *gunim.UI) {
	items = slices.Clone(items)
	glide := s.laid && u != nil
	th := u.Theme()
	from, reuse := s.match(items)
	s.place(s.size.W)
	wasX, wasW := s.pillBox()

	// The options drawn now: each item's, old or new, in the items' order, and after each the options leaving
	// that stood after it before.
	used := make(map[*segOption]bool, len(items))
	next := make([]*segOption, len(items))
	for i, it := range items {
		if o := reuse[i]; o != nil {
			used[o] = true
			switch {
			case !glide:
				o.shown.Jump(1)
				o.swap.Jump(1)
				s.dropFades(o)
				o.sized = false
			case o.index < 0:
				// An option on its way out comes back from where it is.
				o.shown.Animate(1, Quick.Get(th))
			}
			if it.Label != o.item.Label || it.Icon != o.item.Icon {
				s.change(o, glide, th)
			}
			o.item, o.index = it, i
			next[i] = o
			continue
		}
		o := &segOption{item: it, index: i, shown: anim.NewFloat(1), glow: anim.NewFloat(0), swap: anim.NewFloat(1),
			wide: anim.NewFloat(0)}
		if glide {
			o.shown.Jump(0)
			o.shown.Animate(1, Quick.Get(th))
		}
		s.Add(o.shown, o.glow, o.swap, o.wide)
		next[i] = o
	}
	var lead []*segOption
	after := make(map[*segOption][]*segOption)
	var anchor *segOption
	for _, o := range s.opts {
		if used[o] {
			anchor = o
			continue
		}
		o.index = -1
		if !glide {
			s.drop(o)
			continue
		}
		o.shown.Animate(0, Settle.Get(th))
		o.glow.Animate(0, Settle.Get(th))
		if anchor == nil {
			lead = append(lead, o)
		} else {
			after[anchor] = append(after[anchor], o)
		}
	}
	opts := lead
	for _, o := range next {
		opts = append(opts, o)
		opts = append(opts, after[o]...)
	}

	// The choice, the light and a press in hand stay on their items.
	follow := func(was int) int {
		if i := slices.Index(from, was); was >= 0 && i >= 0 {
			return i
		}
		return -1
	}
	old, oldName := s.selected, s.name(s.selected)
	selected := follow(old)
	moved := selected < 0 && old < len(s.items)
	if selected < 0 {
		selected = max(0, min(old, len(items)-1))
	}
	hot := follow(s.hot)
	if s.click.held {
		if s.click.at = follow(s.click.at); s.click.at < 0 {
			s.click.Cancel()
		}
	}
	s.movePill(from, reuse, selected, glide, th)
	s.items, s.opts, s.selected = items, opts, selected
	s.index()
	s.place(s.size.W)
	if x, w := s.span(s.pill.Value()); glide && (abs32(wasX-x) > 1e-3 || abs32(wasW-w) > 1e-3) {
		// The pill leaves from where it is drawn: as an item it lay over goes, or the last item.
		s.mendX, s.mendW = wasX-x, wasW-w
		s.mend.Jump(1)
		s.mend.Animate(0, Bounce.Get(th))
	} else if !glide {
		s.mend.Jump(0)
	}
	// The light stays on its item, and an option new to it lights.
	s.hot = -2
	s.setHot(hot, th)
	if moved && glide && len(items) > 0 && s.name(selected) != oldName {
		// A screen reader hears of it at the next layout, where the application has not chosen another since.
		s.say = &segSay{u: u, opt: s.optionOf(selected)}
	}
	u.Invalidate()
}

// match returns, for each of items, the item it was before, or -1 for none: the item with its Key, or for an item
// with no Key the item in its place. It returns too the option each item keeps: its own, or one leaving with its
// Key, which comes back. An option that would have to jump past others to keep its order is left to go, and the item
// gets a new one, which grows in at its new place.
func (s *Segmented) match(items []SegmentedItem) (from []int, reuse []*segOption) {
	byKey := map[Key]*segOption{}
	for _, o := range s.opts {
		if k := o.item.Key; k != "" {
			if was, seen := byKey[k]; !seen || was.index < 0 && o.index >= 0 {
				byKey[k] = o
			}
		}
	}
	from = make([]int, len(items))
	reuse = make([]*segOption, len(items))
	at := make([]int, len(items))
	for i, it := range items {
		from[i], at[i] = -1, -1
		var o *segOption
		switch {
		case it.Key != "":
			o = byKey[it.Key]
			// Only the first item with a key follows its option.
			delete(byKey, it.Key)
		case i < len(s.items) && s.items[i].Key == "":
			o = s.optionOf(i)
		}
		if o == nil {
			continue
		}
		from[i], reuse[i] = o.index, o
		at[i] = slices.Index(s.opts, o)
	}
	// Keep the most options that stay in their order; the rest leave and come again.
	for i, keep := range risingRun(at) {
		if !keep {
			reuse[i] = nil
		}
	}
	return from, reuse
}

// risingRun marks the longest run of at's places, skipping -1, that rise from first to last.
func risingRun(at []int) []bool {
	// tails[k] is the index into at of the smallest place that ends a rising run k+1 long, and prev links each
	// place to the one before it in its run.
	var tails []int
	prev := make([]int, len(at))
	for i, a := range at {
		prev[i] = -1
		if a < 0 {
			continue
		}
		k := sort.Search(len(tails), func(k int) bool { return at[tails[k]] >= a })
		if k > 0 {
			prev[i] = tails[k-1]
		}
		if k == len(tails) {
			tails = append(tails, i)
		} else {
			tails[k] = i
		}
	}
	keep := make([]bool, len(at))
	if len(tails) > 0 {
		for i := tails[len(tails)-1]; i >= 0; i = prev[i] {
			keep[i] = true
		}
	}
	return keep
}

// change fades option o from what it shows to what it is about to show: what it shows fades out from as strong as it
// is, the new label fades in from nothing, and the option's width glides to the new label's.
func (s *Segmented) change(o *segOption, glide bool, th *theme.Live) {
	if !glide {
		return
	}
	if v := min(o.swap.Value(), 1); v > 0 {
		f := &segFade{item: o.item, shaped: o.shaped, shapedOn: o.shapedOn, content: o.content, shown: anim.NewFloat(v)}
		f.shown.Animate(0, Quick.Get(th))
		s.Add(f.shown)
		o.gone = append(o.gone, f)
	}
	o.swap.Jump(0)
	o.swap.Animate(1, Quick.Get(th))
	o.resize = true
}

// dropFades lets go of o's labels fading out.
func (s *Segmented) dropFades(o *segOption) {
	for _, f := range o.gone {
		s.Remove(f.shown)
	}
	o.gone = nil
}

// drop lets go of option o's springs.
func (s *Segmented) drop(o *segOption) {
	s.dropFades(o)
	s.Remove(o.shown, o.glow, o.swap, o.wide)
}

// movePill keeps the pill on the items it lay between as items come and go, and sends it on to selected.
func (s *Segmented) movePill(from []int, reuse []*segOption, selected int, glide bool, th *theme.Live) {
	if !glide {
		s.pill.Jump(float32(selected))
		return
	}
	// The items that keep their options are where the pill can be pinned: it keeps its place between them.
	var olds, news []float32
	for i, was := range from {
		if was >= 0 && reuse[i] != nil {
			olds, news = append(olds, float32(was)), append(news, float32(i))
		}
	}
	// Between two of them the items squeeze or spread, and the pill's pace in items with them, so it keeps its pace
	// on the screen.
	v := s.pill.Value()
	var at float32
	pace := float32(1)
	switch n := len(olds); {
	case n == 0:
		at = float32(selected)
	case v <= olds[0]:
		at = v + news[0] - olds[0]
	case v >= olds[n-1]:
		at = v + news[n-1] - olds[n-1]
	default:
		k := sort.Search(n, func(k int) bool { return olds[k] >= v })
		pace = (news[k] - news[k-1]) / (olds[k] - olds[k-1])
		// Multiplied before divided, a pill resting on an item lands on it exactly.
		at = news[k-1] + (v-olds[k-1])*(news[k]-news[k-1])/(olds[k]-olds[k-1])
	}
	anim.Remap(s.pill, at, float32(selected), pace, Bounce.Get(th))
}

// pillBox returns the pill's left edge and width as drawn.
func (s *Segmented) pillBox() (x, w float32) {
	x, w = s.span(s.pill.Value())
	m := s.mend.Value()
	return x + s.mendX*m, max(0, w+s.mendW*m)
}

// index notes each item's place among the options drawn.
func (s *Segmented) index() {
	s.places = slices.Grow(s.places[:0], len(s.items))[:len(s.items)]
	for k, o := range s.opts {
		if o.index >= 0 {
			s.places[o.index] = k
		}
	}
}

// optionOf returns item i's option, or nil.
func (s *Segmented) optionOf(i int) *segOption {
	if i < 0 || i >= len(s.places) {
		return nil
	}
	return s.opts[s.places[i]]
}

// name is item i's name for a screen reader: its label, or its icon's name.
func (s *Segmented) name(i int) string {
	if i < 0 || i >= len(s.items) {
		return ""
	}
	if l := s.items[i].Label; l != "" {
		return l
	}
	return iconName(s.items[i].Icon)
}

// choose chooses option i and tells the application.
func (s *Segmented) choose(i int, u *gunim.UI) {
	if i < 0 || i >= s.Len() || i == s.selected {
		return
	}
	s.SetSelected(i, u)
	act(u, s, gunim.CueSelect, s.OnChange, i)
}

// at returns the item at x in the control's space, or -1: an option leaving takes no clicks.
func (s *Segmented) at(x float32) int {
	if len(s.lefts) != len(s.opts)+1 {
		return -1
	}
	for k, o := range s.opts {
		if x >= s.lefts[k] && x < s.lefts[k+1] {
			return o.index
		}
	}
	return -1
}

// Step implements [anim.Stepper]: it steps the springs, notes how far they moved the width, and lets go of the
// options that have left.
func (s *Segmented) Step(dt time.Duration) bool {
	was := s.natural()
	moving := s.Control.Step(dt)
	s.grew = s.natural() - was
	n := len(s.opts)
	s.opts = slices.DeleteFunc(s.opts, func(o *segOption) bool {
		if len(o.gone) > 0 {
			o.gone = slices.DeleteFunc(o.gone, func(f *segFade) bool {
				if f.shown.Active() || f.shown.Value() > 0 {
					return false
				}
				s.Remove(f.shown)
				return true
			})
		}
		if o.index >= 0 || o.shown.Active() || o.shown.Value() > 0 {
			return false
		}
		s.drop(o)
		return true
	})
	if len(s.opts) != n {
		s.index()
	}
	return moving
}

// SizeMoved implements [gunim.SizeMover]: the control's width glides as options come and go.
func (s *Segmented) SizeMoved() geom.Size { return geom.Sz(s.grew, 0) }

// Handle implements [gunim.Handler].
func (s *Segmented) Handle(e input.Event, u *gunim.UI) bool {
	s.showTip(e, u, s)
	th := u.Theme()
	switch e := e.(type) {
	case input.PointerEnter:
		s.pointer, s.in = e.Pos.X, true
	case input.PointerMove:
		s.pointer, s.in = e.Pos.X, true
	case input.PointerLeave:
		s.in = false
	}
	if s.Disabled {
		s.setHot(-1, th)
		return s.handleDisabled(e, u, nil)
	}
	switch e := e.(type) {
	case input.PointerEnter:
		s.setHot(s.at(e.Pos.X), th)
	case input.PointerMove:
		s.setHot(s.at(e.Pos.X), th)
	case input.PointerLeave:
		s.setHot(-1, th)
	case input.PointerDown:
		if e.Button != input.ButtonPrimary {
			return false
		}
		s.click.Press(e, s.at(e.Pos.X))
	case input.PointerUp:
		// A click chooses the option it lets go on, the one it pressed.
		if i := s.at(e.Pos.X); s.click.Release(e, i) && e.Pos.Y >= 0 && e.Pos.Y < s.size.H {
			s.choose(i, u)
		}
	case input.KeyPress:
		if e.Mods.Has(input.ModControl) || e.Mods.Has(input.ModAlt) {
			return false
		}
		switch e.Key {
		case input.KeyLeft:
			s.choose(s.selected-1, u)
		case input.KeyRight:
			s.choose(s.selected+1, u)
		case input.KeyHome:
			s.choose(0, u)
		case input.KeyEnd:
			s.choose(s.Len()-1, u)
		default:
			return false
		}
	default:
		if !s.ringFollows(e, th) {
			return false
		}
	}
	u.Invalidate()
	return true
}

// setHot lights item i, under the pointer, or none for -1: its label
// fades in quickly, and the one left fades out more slowly.
func (s *Segmented) setHot(i int, th *theme.Live) {
	if i == s.hot {
		return
	}
	s.hot = i
	for _, o := range s.opts {
		if o.index >= 0 && o.index == i {
			o.glow.Animate(1, Quick.Get(th))
		} else {
			o.glow.Animate(0, Settle.Get(th))
		}
	}
}

// iconSize is the size the control draws its icons at.
func (s *Segmented) iconSize(th *theme.Live) float32 {
	if s.IconSize.Key() != "" {
		return s.IconSize.Get(th)
	}
	return IconSize.Get(th)
}

// measure returns the width of item it, its icon and label side by side, with the label shaped in sh and shOn.
func (s *Segmented) measure(it SegmentedItem, sh, shOn *shapedText, f gunim.Frame) float32 {
	th := f.Theme
	w := float32(0)
	if it.Label != "" {
		st := f.TextStyle(TextSize.Get(th))
		w = max(sh.shapeStyle(faceIn(Font, th), it.Label, st).Advance,
			shOn.shapeStyle(widgetFace(noFace, SegmentedSelectedFont, th), it.Label, st).Advance)
	}
	if it.Icon != nil {
		if w > 0 {
			w += IconGap.Get(th)
		}
		w += s.iconSize(th)
	}
	return w
}

// weight is how much of its whole width option o takes.
func (o *segOption) weight() float32 { return min(max(o.shown.Value(), 0), 1) }

// width is the width o makes room for.
func (o *segOption) width() float32 { return o.wide.Value() }

// unit is the whole width of every option, where they are all alike: room for the widest, counting each by how far
// it is in.
func (s *Segmented) unit() float32 {
	widest := float32(0)
	for _, o := range s.opts {
		widest = max(widest, o.width()*o.weight())
	}
	return widest + 2*s.pad
}

// natural is the width the options ask for.
func (s *Segmented) natural() float32 {
	sum := float32(0)
	if s.Fit {
		for _, o := range s.opts {
			sum += (o.width() + 2*s.pad) * o.weight()
		}
		return sum + 2*s.inset
	}
	for _, o := range s.opts {
		sum += o.weight()
	}
	return s.unit()*sum + 2*s.inset
}

// Layout implements [gunim.Node].
func (s *Segmented) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	if s.Disabled {
		s.click.Cancel()
	}
	th := f.Theme
	s.inset, s.pad = SegmentedInset.Get(th), SegmentedPadding.Get(th)
	for _, o := range s.opts {
		o.content = s.measure(o.item, &o.shaped, &o.shapedOn, f)
		for _, g := range o.gone {
			g.content = s.measure(g.item, &g.shaped, &g.shapedOn, f)
		}
		switch {
		case !o.sized:
			o.wide.Jump(o.content)
			o.sized = true
		case o.resize || o.wide.Active():
			// A new label's width, glided to from the last.
			o.wide.Animate(o.content, Quick.Get(th))
		default:
			// A width that changed with the theme or the scale, as every width there does.
			o.wide.Jump(o.content)
		}
		o.resize = false
	}
	if !s.laid {
		s.pill.Jump(float32(s.selected))
	}
	s.follow(th)
	if say := s.say; say != nil {
		s.say = nil
		if say.opt != nil && s.optionOf(s.selected) == say.opt && say.u.HasFocus(s) {
			say.u.Announce(fmt.Sprintf(SegmentedMoved.Get(th), s.name(s.selected)))
		}
	}
	s.size = c.Constrain(geom.Sz(s.natural(), SegmentedHeight.Get(th)))
	s.place(s.size.W)
	if s.in && !s.Disabled {
		// The options slide under a resting pointer: the light goes with the one it is over now.
		s.setHot(s.at(s.pointer), th)
	}
	return s.size
}

// place sets each option's left edge for a control w wide. Without Fit every option takes the same share; with it,
// each takes its own content's width, and every option's share of the room left over, or short of it, is the same.
// An option on its way in or out takes that part of its share.
func (s *Segmented) place(w float32) {
	w = max(0, w-2*s.inset)
	s.lefts, s.full = s.lefts[:0], s.full[:0]
	sum := float32(0)
	for _, o := range s.opts {
		sum += o.weight()
	}
	x := s.inset
	if !s.Fit {
		s.width = 0
		if sum > 0 {
			s.width = w / sum
		}
		for _, o := range s.opts {
			s.lefts, s.full = append(s.lefts, x), append(s.full, s.width)
			x += s.width * o.weight()
		}
		s.lefts = append(s.lefts, x)
		return
	}
	total := float32(0)
	for _, o := range s.opts {
		total += (o.width() + 2*s.pad) * o.weight()
	}
	extra := float32(0)
	if sum > 0 {
		extra = (w - total) / sum
	}
	for _, o := range s.opts {
		whole := max(0, o.width()+2*s.pad+extra)
		s.lefts, s.full = append(s.lefts, x), append(s.full, whole)
		x += whole * o.weight()
	}
	s.lefts = append(s.lefts, x)
}

// box returns item i's left edge and width as drawn.
func (s *Segmented) box(i int) (x, w float32) {
	if i < 0 || i >= len(s.places) || s.places[i]+1 >= len(s.lefts) {
		return s.inset, 0
	}
	k := s.places[i]
	return s.lefts[k], s.lefts[k+1] - s.lefts[k]
}

// span returns item i's left edge and width, or, for a place between two items, as the pill is while it moves,
// the edge and width part way between theirs.
func (s *Segmented) span(at float32) (x, w float32) {
	n := s.Len()
	if n == 0 {
		return s.inset, 0
	}
	i := int(max(0, min(at, float32(n-1))))
	j := min(i+1, n-1)
	t := at - float32(i)
	x0, w0 := s.box(i)
	x1, w1 := s.box(j)
	return x0 + (x1-x0)*t, w0 + (w1-w0)*t
}

// Paint implements [gunim.Node].
func (s *Segmented) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	defer s.faint(p, box)()
	th := f.Theme
	h := box.H
	track := geom.Rect{Max: box.Point()}
	radius := min(SegmentedTrackRadius.Get(th), h/2)
	// The track and its ring only fade, so they stay on whole pixels as the pill moves.
	unstill := p.Still()
	s.paintRing(p, track, radius, th)
	fill := SegmentedTrack.Get(th)
	if s.Track.Key() != "" {
		fill = s.Track.Get(th)
	}
	p.DrawRRect(paint.RRectOp{Rect: track, Radius: radius, Fill: paint.Solid(fill), Inset: insetRing(SegmentedEdge.Get(th))})
	unstill()
	s.paintGlow(p, track, radius, th)
	if len(s.opts) == 0 {
		return
	}
	// The options share the box Paint is given, which a parent may have squeezed since layout.
	s.inset, s.pad = SegmentedInset.Get(th), SegmentedPadding.Get(th)
	s.place(box.W)
	px, pw := s.pillBox()
	if pw > 0 {
		ph := max(0, h-2*s.inset)
		pill := paint.RRectOp{Rect: geom.Rc(px, s.inset, pw, ph), Radius: min(SegmentedPillRadius.Get(th), ph/2),
			Fill: paint.Solid(SegmentedPill.GetOr(th, Accent.Get(th))), Inset: insetRing(SegmentedPillEdge.Get(th))}
		if sh := SegmentedPillShadow.Get(th); sh.A > 0 {
			pill.Shadow = paint.Shadow{Offset: geom.Pt(0, 1), Blur: 2, Color: sh}
		}
		// The pill slides along and keeps its rows: only its ends glide.
		unstill = p.StillY()
		p.DrawRRect(pill)
		unstill()
	}

	faint, strong := SegmentedInk.GetOr(th, Placeholder.Get(th)), SegmentedSelectedInk.GetOr(th, ButtonStrongInk.Get(th))
	for k, o := range s.opts {
		// An option's words come in over the second half of its growth and leave over the first half of its going,
		// so words never crowd a share too narrow for them.
		show := min(max((o.shown.Value()-0.5)/0.5, 0), 1)
		if show <= 0 {
			continue
		}
		left, width := s.lefts[k], s.lefts[k+1]-s.lefts[k]
		// The option the pill is on reads on the pill, in its face; the one under the pointer lights up.
		near := s.cover(k, px, pw)
		ink := anim.Mix(anim.ColorCodec, faint, Ink.Get(th), o.glow.Value())
		ink = anim.Mix(anim.ColorCodec, ink, strong, near)
		// The words sit in the middle of the option's share, in the room they have once it is whole.
		whole := s.full[k]
		left += (width - whole) / 2
		s.paintContent(p, th, o.item, &o.shaped, &o.shapedOn, &o.cuts, o.content, left, whole, h,
			fadedBy(ink, show*o.swap.Value()), near)
		for _, g := range o.gone {
			s.paintContent(p, th, g.item, &g.shaped, &g.shapedOn, &g.cuts, g.content, left, whole, h,
				fadedBy(ink, show*g.shown.Value()), near)
		}
	}
}

// cover is how much of option k a pill px to px+pw covers, from 0 to 1: how far its words read on the pill.
func (s *Segmented) cover(k int, px, pw float32) float32 {
	left, width := s.lefts[k], s.lefts[k+1]-s.lefts[k]
	if width <= 0 {
		return 0
	}
	return min(max(0, min(px+pw, left+width)-max(px, left))/width, 1)
}

// paintContent draws an option's icon and label, content wide, in the middle of a share width wide at left, in ink.
// near is how far the pill is on it: the label fades from [Font] to [SegmentedSelectedFont] as it comes.
func (s *Segmented) paintContent(p *paint.Painter, th *theme.Live, it SegmentedItem, sh, shOn *shapedText, cuts *[2]fitText,
	content, left, width, h float32, ink color.NRGBA, near float32) {
	if ink.A == 0 {
		return
	}
	pad := min(s.pad, width/4)
	room := width - 2*pad
	x := left + pad + max(0, room-content)/2
	if it.Icon != nil {
		size := s.iconSize(th)
		if size > room {
			return
		}
		drawIcon(p, th, it.Icon, geom.Rc(x, (h-size)/2, size, size), ink, 1)
		x += size + IconGap.Get(th)
		room -= size + IconGap.Get(th)
	}
	if it.Label == "" {
		return
	}
	// Both faces sit centred in the room of the wider; where the two are one face, it shows whole.
	words := max(sh.run.Advance, shOn.run.Advance)
	off, on := 1-near, near
	if sh.face == shOn.face {
		off, on = 1, 0
	}
	for _, r := range [2]struct {
		run  text.Run
		show float32
	}{{cuts[0].fit(sh, room), off}, {cuts[1].fit(shOn, room), on}} {
		if c := fadedBy(ink, r.show); c.A > 0 {
			r.run.Paint(p, geom.Pt(x+max(0, min(words, room)-r.run.Advance)/2, (h-r.run.Height())/2), c)
		}
	}
}

// insetRing returns the inset shadows that draw a 1 px ring of c just inside a shape, as CSS's inset box-shadow, or none
// for a clear c.
func insetRing(c color.NRGBA) [2]paint.Shadow {
	if c.A == 0 {
		return [2]paint.Shadow{}
	}
	return [2]paint.Shadow{{Spread: 1, Color: c}}
}

// Access implements [gunim.Accessible]: a group with a button for each option, the chosen one checked. An option on
// its way out is gone for a screen reader.
func (s *Segmented) Access() access.Info {
	info := access.Info{Role: access.RoleGroup, Name: s.Tooltip, State: s.accessState(), Active: s.selected + 1}
	for i, it := range s.items {
		x, w := s.box(i)
		part := access.Info{Role: access.RoleButton, Name: s.name(i), State: access.StateCheckable | s.accessState(),
			Actions: []string{access.ActionPress}, Bounds: geom.Rc(x, 0, w, s.size.H), Key: partKey(it.Key, i)}
		if i == s.selected {
			part.State |= access.StateChecked
		}
		info.Parts = append(info.Parts, part)
	}
	return s.accessHeld(info)
}

// AccessAct implements [gunim.AccessActor]: pressing an option chooses it.
func (s *Segmented) AccessAct(r access.Request, u *gunim.UI) bool {
	if r.Action != access.ActionPress || r.Part < 0 || r.Part >= s.Len() || s.Disabled {
		return false
	}
	s.choose(r.Part, u)
	return true
}

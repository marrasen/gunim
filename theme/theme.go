// Package theme controls how widgets look and move, and animates every
// value when the theme changes.
//
// A widget declares each value it wants themed as a [Token], with a
// default: a colour, a length, a padding, a font size, even the spring
// its hover animates with. A [Theme] gives tokens values; anything it
// leaves out keeps its default. A window keeps one animated value per
// token, in a [Live], and switching themes retargets them all, so a
// switch from dark to light moves colours, paddings, radii and motion
// together.
//
// For that to work, a widget reads tokens every time it lays out or
// paints, never copying one into a field. The rule of thumb is to
// animate state and look up style: a button animates how hovered it is,
// from 0 to 1, and blends the theme's idle and hover colours by that
// each frame.
//
//	var ButtonFill = theme.Color("button.fill", color.NRGBA{...})
//
//	fill := ButtonFill.Get(f.Theme)
//
// A token that follows another until a theme gives it a value of its own
// reads through [Token.GetOr] or a token made by [Token.Or], so a switch
// between a theme that sets it and one that leaves it glides too.
package theme

import (
	"fmt"
	"image/color"
	"maps"
	"math"
	"reflect"
	"sync"
	"time"

	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
)

// A Token names one themeable value of type T and gives its default.
// Declare tokens once, as package variables, next to the widget that
// reads them.
type Token[T any] struct {
	key string
	def T
	// lazy, when set, makes the default the first time it is read, in place of def.
	lazy  *lazyDefault[T]
	codec anim.Codec[T]
	// blend, when set, draws the value part way through a switch from
	// its progress, in place of animating the value itself.
	blend func(from, to T, p float32) T
	// fixed marks a token made by [Fixed]: def in every theme.
	fixed bool
	// text marks a token made by [FontSize] or [TextRow]: [TextScale] scales it.
	text bool
	// setKey names the token's [setSlot] in a [Live]: key with a 0 byte before it, a key no theme gives a value.
	setKey string
	// or, when set, makes the token one made by [Token.Or].
	or *orPair[T]
}

// orPair is the two tokens of one made by [Token.Or].
type orPair[T any] struct{ t, fallback Token[T] }

var (
	keysMu sync.Mutex
	keys   = map[string]declared{}
)

// declared is a token's type, default and kind, kept for [Declared]
// and [Lookup].
type declared struct {
	typ  reflect.Type
	def  any
	kind Kind
	// text marks a length declared with [FontSize].
	text bool
	// lazy, when set, makes the default in place of def.
	lazy func() any
}

// value is the token's default.
func (d declared) value() any {
	if d.lazy != nil {
		return d.lazy()
	}
	return d.def
}

// lazyDefault is a default made the first time it is read.
type lazyDefault[T any] struct {
	once sync.Once
	make func() T
	v    T
}

func (l *lazyDefault[T]) get() T {
	l.once.Do(func() { l.v = l.make() })
	return l.v
}

// New declares a token with its own codec. The key names it within a
// [Theme], and must be unique; two tokens with one key and different
// types panic. Its kind is [KindOther].
func New[T any](key string, def T, c anim.Codec[T]) Token[T] {
	return declare(key, def, c, KindOther)
}

// declare declares a token of kind k.
func declare[T any](key string, def T, c anim.Codec[T], k Kind) Token[T] {
	t := reflect.TypeFor[T]()
	keysMu.Lock()
	defer keysMu.Unlock()
	if prev, ok := keys[key]; ok && prev.typ != t {
		panic(fmt.Sprintf("theme: %q is already a %s token", key, prev.typ))
	}
	keys[key] = declared{typ: t, def: def, kind: k}
	return Token[T]{key: key, def: def, codec: c, setKey: "\x00" + key}
}

// Color declares a colour token.
func Color(key string, def color.NRGBA) Token[color.NRGBA] {
	return declare(key, def, anim.ColorCodec, KindColor)
}

// Foreground declares a colour token for what is drawn on top of other
// colours, such as text.
//
// When a switch swaps light and dark, text and its background must
// pass a moment where they are equally bright, and text drawn there
// smears into its background. A foreground token fades out in its old
// colour and back in with its new one instead, so the crossing happens
// while it is out of sight.
func Foreground(key string, def color.NRGBA) Token[color.NRGBA] {
	t := declare(key, def, anim.ColorCodec, KindForeground)
	t.blend = fadeThrough
	return t
}

// fadeThrough draws from fading out over the first half of p and to
// fading in over the second.
func fadeThrough(from, to color.NRGBA, p float32) color.NRGBA {
	fade := func(c color.NRGBA, v float32) color.NRGBA {
		v = max(0, min(v, 1))
		c.A = uint8(float32(c.A)*v*v*(3-2*v) + 0.5)
		return c
	}
	if p < 0.5 {
		return fade(from, 1-2*p)
	}
	return fade(to, 2*p-1)
}

// Length declares a length token in logical pixels: a radius, a gap, a
// font size.
func Length(key string, def float32) Token[float32] {
	return declare(key, def, anim.FloatCodec, KindLength)
}

// FontSize declares a length token for a size of text, which [ScaleText] scales.
func FontSize(key string, def float32) Token[float32] {
	t := declare(key, def, anim.FloatCodec, KindLength)
	keysMu.Lock()
	d := keys[key]
	d.text = true
	keys[key] = d
	keysMu.Unlock()
	t.text = true
	return t
}

// TextRow declares a length token for room that holds a line of text, as a row's or a button's height, which
// [ScaleText] scales with the text.
func TextRow(key string, def float32) Token[float32] { return FontSize(key, def) }

// TextScale multiplies every token declared by [FontSize] or [TextRow], as the user's text size setting does, to the
// nearest 1/64 px. A theme sets it with [ScaleText].
var TextScale = Number("text.scale", 1)

// ScaleText returns a copy of th with every token declared by [FontSize] or [TextRow] multiplied by s, as for the
// user's text size setting: it sets [TextScale] to s. The tokens th leaves out stay out, so a size that falls back to
// another where a theme leaves it, through [Token.Or], keeps falling back. Scaling a scaled theme replaces its scale.
//
// In a scope whose theme leaves TextScale out, every size, the ones the scope's theme sets included, takes the scale
// of the theme around it, and follows it as it changes: a scope keeps to the user's text size. A scope's theme that
// sets TextScale scales its own sizes by that, as ScaleText applied to it does.
func ScaleText(th Theme, s float32) Theme { return th.With(Set(TextScale, s)) }

// Number declares a plain number token: a strength, a share, a count.
func Number(key string, def float32) Token[float32] {
	return declare(key, def, anim.FloatCodec, KindNumber)
}

// Insets declares a padding or margin token.
func Insets(key string, def geom.Insets) Token[geom.Insets] {
	return declare(key, def, anim.InsetsCodec, KindInsets)
}

// Spring declares a motion token.
func Spring(key string, def anim.Spring) Token[anim.Spring] {
	return declare(key, def, anim.SpringCodec, KindSpring)
}

// Choice declares a token for a value that cannot blend, such as a
// font: a switch changes it whole, halfway through.
func Choice[T any](key string, def T) Token[T] {
	t := declare(key, def, anim.Codec[T]{}, KindChoice)
	t.blend = halfway[T]
	return t
}

// LazyChoice declares a [Choice] token whose default def makes the first time the default is read, for a default that
// takes a while to make, such as a font that is parsed. A program that sets the token in every theme, or never reads
// it, never makes it.
func LazyChoice[T any](key string, def func() T) Token[T] {
	var zero T
	t := declare(key, zero, anim.Codec[T]{}, KindChoice)
	t.lazy = &lazyDefault[T]{make: def}
	keysMu.Lock()
	d := keys[key]
	d.lazy = func() any { return t.lazy.get() }
	keys[key] = d
	keysMu.Unlock()
	t.blend = halfway[T]
	return t
}

// Blended declares a token for a value no codec holds, such as a list of shadows: through a switch, blend draws it
// from the old value and the new, p running from 0 to 1. blend(from, to, 1) must be to. Its kind is [KindOther].
func Blended[T any](key string, def T, blend func(from, to T, p float32) T) Token[T] {
	if blend == nil {
		panic(fmt.Sprintf("theme: %q is Blended with no blend", key))
	}
	t := declare(key, def, anim.Codec[T]{}, KindOther)
	t.blend = blend
	return t
}

// halfway is a choice's blend: a switch changes it whole, halfway through.
func halfway[T any](from, to T, p float32) T {
	if p < 0.5 {
		return from
	}
	return to
}

// Declared returns every token declared so far, by key, with its default. A test can walk it to check that a theme
// gives each token a value that suits it.
func Declared() map[string]any {
	keysMu.Lock()
	all := maps.Clone(keys)
	keysMu.Unlock()
	// A lazy default is made outside the lock: making it may declare tokens.
	out := make(map[string]any, len(all))
	for k, d := range all {
		out[k] = d.value()
	}
	return out
}

// Fixed returns a token that holds v in every theme, for a one-off value a
// design gives a single place, such as a 7 px gap or a colour seen once:
//
//	row.Gap = theme.Fixed[float32](7)
//	label.Color = theme.Fixed(color.NRGBA{R: 0xa2, G: 0xa8, B: 0xb5, A: 0xff})
//
// No theme sets it and no theme switch moves it, and the user's text size
// leaves it as it is. Declare a token for a value that should follow the
// theme or the text size, or that several places share. A fixed token is
// left out of [Declared] and [Tokens]. Its key starts with "=" and spells
// out v, or its address where v is a pointer, so a cache keyed on a
// token's key tells two fixed values apart.
func Fixed[T any](v T) Token[T] {
	key := fmt.Sprintf("=%T %v", v, v)
	if p := reflect.ValueOf(&v).Elem(); p.Kind() == reflect.Pointer {
		key = fmt.Sprintf("=%T %#x", v, p.Pointer())
	}
	return Token[T]{key: key, def: v, fixed: true}
}

// Key returns the token's name.
func (t Token[T]) Key() string { return t.key }

// Default returns the value the token has in a theme that leaves it out. For a token made by [Token.Or], that is
// its fallback's default.
func (t Token[T]) Default() T {
	if t.or != nil {
		return t.or.fallback.Default()
	}
	if t.lazy != nil {
		return t.lazy.get()
	}
	return t.def
}

// Get returns the token's value in l right now, part way to its target
// while a theme switch is running. A nil Live gives the default.
//
// In a scope, a token the scope's theme leaves out comes from the theme
// around it, and moves with it.
//
// The zero Token, which names nothing, gives T's zero value.
func (t Token[T]) Get(l *Live) T {
	if t.or != nil {
		return t.or.t.GetOr(l, t.or.fallback.Get(l))
	}
	if l == nil || t.fixed || t.key == "" {
		return t.Default()
	}
	s, ok := l.slots[t.key]
	if !ok {
		if l.parent != nil && l.active.inherits(t.key) {
			// Remember the token, so a later switch to a theme that sets
			// it starts from the value it shows now.
			if _, seen := l.reads[t.key]; !seen {
				l.reads[t.key] = func() stepper { return t.slotAt(t.Get(l.parent)) }
			}
			return t.Get(l.parent)
		}
		s = t.slotAt(t.target(l.active, l.parent))
		l.slots[t.key] = s
	}
	typed, ok := s.(valuer[T])
	if !ok {
		panic(fmt.Sprintf("theme: %q read as the wrong type", t.key))
	}
	return typed.value()
}

// target is where t is heading in th: th's value, or else the theme
// around it, or else the default.
func (t Token[T]) target(th Theme, parent *Live) T {
	if t.fixed || t.key == "" {
		return t.def
	}
	if v, ok := th.values[t.key]; ok {
		if typed, ok := v.(T); ok {
			if t.text {
				return scaled(typed, TextScale.target(th, parent))
			}
			return typed
		}
	}
	if parent != nil && th.inherits(t.key) {
		return t.Get(parent)
	}
	if t.text {
		return scaled(t.Default(), TextScale.target(th, parent))
	}
	return t.Default()
}

// scaled is v times s, for a token [TextScale] scales, on the nearest [sizeUnit]. So a size asked for in whole or
// half pixels comes out at exactly that: 15 at a scale of 16/15 is 16, where float32's own product is 15.999999.
func scaled[T any](v T, s float32) T {
	if f, ok := any(v).(float32); ok && s != 1 {
		if out, ok := any(float32(math.Round(float64(f)*float64(s)/sizeUnit) * sizeUnit)).(T); ok {
			return out
		}
	}
	return v
}

// sizeUnit is the step a size [TextScale] scales lands on: 1/64 px, the unit Chrome lays boxes out in.
const sizeUnit = 1.0 / 64

// In returns the token's value in th, or its default where th leaves
// it out, with no animation: where a switch to th is going.
func (t Token[T]) In(th Theme) T {
	if t.or != nil {
		return t.or.t.inOr(th, t.or.fallback.In(th))
	}
	if t.fixed || t.key == "" {
		return t.def
	}
	v := t.Default()
	if raw, ok := th.values[t.key]; ok {
		if typed, ok := raw.(T); ok {
			v = typed
		}
	}
	if t.text {
		return scaled(v, TextScale.In(th))
	}
	return v
}

// inOr is t's value in th where th sets t, and else fallback: where [Token.GetOr] is going in a switch to th.
func (t Token[T]) inOr(th Theme, fallback T) T {
	switch {
	case t.or != nil:
		return t.or.t.inOr(th, t.or.fallback.inOr(th, fallback))
	case t.fixed:
		return t.def
	case t.key != "" && th.hasKey(t.key):
		return t.In(th)
	}
	return fallback
}

// A Theme is a named set of token values.
type Theme struct {
	Name   string
	values map[string]any
	// alone marks a theme made by [Theme.Alone].
	alone bool
}

// Alone returns th as a theme that stands alone. In a scope, a token th leaves out takes its default, and a token
// read with a fallback, by [Token.GetOr] or [Token.Or], follows its fallback, as in a window's own theme. Neither
// comes from the theme around the scope. Two settings of the user's still do, where th leaves them out: the text
// scale ([TextScale]), so the scope keeps to the user's text size, and how long animations take ([Scale]), so it
// keeps to less motion. A theme editor's preview wears its theme so: it shows the theme as it is, whatever the
// window around it wears.
func (th Theme) Alone() Theme {
	out := th.With()
	out.alone = true
	return out
}

// IsAlone reports whether th stands alone, as [Theme.Alone] makes it.
func (th Theme) IsAlone() bool { return th.alone }

// inherits reports whether a scope that wears th takes the token named key, or its set slot, from the theme around
// it: where th leaves it out and doesn't stand alone, and for the user's text scale and animation scale, where th
// leaves them out.
func (th Theme) inherits(key string) bool {
	if th.hasKey(key) {
		return false
	}
	if key != "" && key[0] == 0 {
		key = key[1:]
	}
	return !th.alone || key == TextScale.key || key == Scale.key
}

// Has reports whether th gives the token named key a value.
func (th Theme) Has(key string) bool { return th.hasKey(key) }

func (th Theme) hasKey(key string) bool {
	if key != "" && key[0] == 0 {
		// A token's set slot, which a theme sets where it sets the token.
		key = key[1:]
	}
	_, ok := th.values[key]
	return ok
}

// With returns a copy of th with entries added, replacing any value th
// already gives the same token. It is how an application adds its own
// tokens to a widget library's theme.
//
//	light := widget.Light().With(theme.Set(Background, white))
func (th Theme) With(entries ...Entry) Theme {
	out := Theme{Name: th.Name, values: make(map[string]any, len(th.values)+len(entries)), alone: th.alone}
	for k, v := range th.values {
		out.values[k] = v
	}
	for _, e := range entries {
		out.values[e.key] = e.value
	}
	return out
}

// An Entry is one token's value in a theme, made by [Set].
type Entry struct {
	key   string
	value any
}

// Set gives token t the value v.
func Set[T any](t Token[T], v T) Entry { return Entry{key: t.key, value: v} }

// Make builds a theme from entries. A later entry for the same token
// wins.
func Make(name string, entries ...Entry) Theme {
	th := Theme{Name: name, values: make(map[string]any, len(entries))}
	for _, e := range entries {
		th.values[e.key] = e.value
	}
	return th
}

// Switch is the motion a theme switch runs with. A theme can set it too:
// the new theme's value is the one used.
var Switch = Spring("theme.switch", anim.Spring{Response: 0.6, Damping: 1})

// Scale is how long every animation takes, against the time its motion
// says: 1 is as made, 2 twice as long, and 0 turns animation off. A
// window that takes a theme sets the program's scale from it, with
// [anim.SetScale]; the last theme taken sets it for every window.
var Scale = Number("motion.scale", 1)

// A Live is the theme in force in one window, or in one part of it:
// every token read so far, each an animated value. It belongs to the
// window's UI goroutine.
type Live struct {
	active Theme
	slots  map[string]stepper
	// parent is the theme around a scope, and nil for a window's own.
	parent *Live
	// reads holds the tokens a scope has passed on to its parent, each
	// with a way to give it a value of its own.
	reads map[string]func() stepper
}

type stepper interface {
	step(dt time.Duration) bool
	// retarget starts moving toward th's value, or the parent's.
	retarget(th Theme, parent *Live, m anim.Motion)
	// follow keeps heading for th's value, or the parent's, as the
	// parent's moves, without starting over.
	follow(th Theme, parent *Live, m anim.Motion)
	moving() bool
	// scaled reports whether [TextScale] scales the value.
	scaled() bool
}

type valuer[T any] interface {
	value() T
}

// slotAt returns a live value for t, at rest at v.
func (t Token[T]) slotAt(v T) valueSlot[T] {
	if t.blend != nil {
		return &blendSlot[T]{token: t, from: v, to: v, p: anim.NewFloat(1)}
	}
	return &slot[T]{a: anim.New(v, t.codec), token: t}
}

// valueSlot is a live value of type T: a [slot] or a [blendSlot].
type valueSlot[T any] interface {
	stepper
	valuer[T]
	// moveTo starts moving toward v, and follows v as it moves, without starting over.
	moveTo(v T, m anim.Motion)
	followTo(v T, m anim.Motion)
	// jumpTo puts the value at v, at rest.
	jumpTo(v T)
}

// slot animates a token's value itself.
//
// It keeps the value it last gave out, since putting a colour back
// together from Oklab is costly and a widget reads its tokens every
// time it paints. Only step and retarget move the value, and both
// drop what it keeps.
type slot[T any] struct {
	a     *anim.Animated[T]
	token Token[T]
	// kept is the value last read, good while ok is set.
	kept T
	ok   bool
}

func (s *slot[T]) step(dt time.Duration) bool {
	if !s.a.Active() {
		return false
	}
	s.ok = false
	return s.a.Step(dt)
}

func (s *slot[T]) retarget(th Theme, parent *Live, m anim.Motion) {
	s.moveTo(s.token.target(th, parent), m)
}

func (s *slot[T]) follow(th Theme, parent *Live, m anim.Motion) { s.retarget(th, parent, m) }

func (s *slot[T]) moveTo(v T, m anim.Motion) {
	s.ok = false
	s.a.Animate(v, m)
}

func (s *slot[T]) followTo(v T, m anim.Motion) { s.moveTo(v, m) }

func (s *slot[T]) jumpTo(v T) {
	s.ok = false
	s.a.Jump(v)
}

func (s *slot[T]) moving() bool { return s.a.Active() }

func (s *slot[T]) scaled() bool { return s.token.text }

func (s *slot[T]) value() T {
	if !s.ok {
		s.kept, s.ok = s.a.Value(), true
	}
	return s.kept
}

// blendSlot animates a switch's progress, and draws the token's value
// from it with the token's blend. It keeps the value it last drew, as a
// slot does, so a blend that makes a list makes one a frame.
type blendSlot[T any] struct {
	token    Token[T]
	from, to T
	p        *anim.Float
	// kept is the value last read, good while ok is set.
	kept T
	ok   bool
}

func (s *blendSlot[T]) step(dt time.Duration) bool {
	if !s.p.Active() {
		return false
	}
	s.ok = false
	return s.p.Step(dt)
}

func (s *blendSlot[T]) retarget(th Theme, parent *Live, m anim.Motion) {
	s.moveTo(s.token.target(th, parent), m)
}

func (s *blendSlot[T]) moveTo(to T, m anim.Motion) {
	if reflect.DeepEqual(to, s.to) {
		// Going where it goes already. Starting again would blend the
		// value into itself, and a blend that fades through, as a
		// foreground does, would dip the text and bring it back.
		return
	}
	s.from, s.to, s.ok = s.value(), to, false
	s.p.Jump(0)
	s.p.Animate(1, m)
}

func (s *blendSlot[T]) follow(th Theme, parent *Live, m anim.Motion) {
	s.followTo(s.token.target(th, parent), m)
}

func (s *blendSlot[T]) followTo(to T, _ anim.Motion) { s.to, s.ok = to, false }

func (s *blendSlot[T]) jumpTo(v T) {
	s.from, s.to, s.ok = v, v, false
	s.p.Jump(1)
}

func (s *blendSlot[T]) moving() bool { return s.p.Active() }

func (s *blendSlot[T]) scaled() bool { return s.token.text }

func (s *blendSlot[T]) value() T {
	if !s.ok {
		s.kept, s.ok = s.token.blend(s.from, s.to, min(s.p.Value(), 1)), true
	}
	return s.kept
}

// setSlot is how far the themes in force set a token, from 0 to 1, and the value the token has where they set it,
// for [Token.GetOr] and [Token.Share]. A switch between a theme that sets the token and one that leaves it out
// glides the share, and while it does, held keeps the value from the side that sets the token: the value it had,
// going to a theme that leaves it out, or the new theme's, coming to one that sets it. So the glide runs between the
// value each theme resolves to, and never through the token's own default.
type setSlot[T any] struct {
	token Token[T]
	share *anim.Float
	held  valueSlot[T]
}

// setSlotAt returns a set slot for t at rest: share of it set, holding v.
func (t Token[T]) setSlotAt(share float32, v T) *setSlot[T] {
	return &setSlot[T]{token: t, share: anim.NewFloat(share), held: t.slotAt(v)}
}

// shown is how far the theme sets the token, from 0 to 1.
func (s *setSlot[T]) shown() float32 { return min(max(s.share.Value(), 0), 1) }

// hidden is the share under which held is out of sight, so it may jump.
const hidden = 1.0 / 1024

func (s *setSlot[T]) step(dt time.Duration) bool {
	a := s.share.Step(dt)
	return s.held.step(dt) || a
}

func (s *setSlot[T]) retarget(th Theme, parent *Live, m anim.Motion) {
	switch {
	case th.hasKey(s.token.key):
		s.head(1, s.token.target(th, parent), m)
	case parent != nil && th.inherits(s.token.key):
		// A scope that leaves the token out heads for the theme around it.
		s.toward(s.token.setIn(parent), m, false)
	default:
		// The value held stays, while the share fades, as the value the old theme set.
		s.share.Animate(0, m)
	}
}

// head moves the share to share and the value held to v. A value out of sight goes there at once, so a switch to a
// theme that sets the token starts at the new theme's value.
func (s *setSlot[T]) head(share float32, v T, m anim.Motion) {
	if s.shown() < hidden {
		s.held.jumpTo(v)
	} else {
		s.held.moveTo(v, m)
	}
	s.share.Animate(share, m)
}

// toward heads for p, the set slot in the theme around a scope: its share, and the value it holds. Where p's share
// is out of sight, p holds no value a theme set, only the token's default or one long faded, so the value held stays
// and only the share fades, as it does in a window's own theme. With follow, a held value in sight keeps heading for
// p's as p's moves, without starting over.
func (s *setSlot[T]) toward(p *setSlot[T], m anim.Motion, follow bool) {
	switch {
	case p.shown() < hidden:
	case s.shown() < hidden:
		s.held.jumpTo(p.held.value())
	case follow:
		s.held.followTo(p.held.value(), m)
	default:
		s.held.moveTo(p.held.value(), m)
	}
	s.share.Animate(p.shown(), m)
}

func (s *setSlot[T]) follow(th Theme, parent *Live, m anim.Motion) {
	switch {
	case parent == nil:
	case th.hasKey(s.token.key):
		// A size the scope sets follows the text scale around it, as [Live.Step] says.
		s.held.followTo(s.token.target(th, parent), m)
	case th.inherits(s.token.key):
		s.toward(s.token.setIn(parent), m, true)
	}
}

func (s *setSlot[T]) scaled() bool { return s.token.text }

func (s *setSlot[T]) moving() bool { return s.share.Active() || s.held.moving() }

// setIn returns t's set slot in l, made at rest where l has none. In a scope whose theme leaves t out, it is the one
// in the theme around it, as [Token.Get] reads such a token through.
func (t Token[T]) setIn(l *Live) *setSlot[T] {
	s, ok := l.slots[t.setKey]
	if !ok {
		if l.parent != nil && l.active.inherits(t.key) {
			if _, seen := l.reads[t.setKey]; !seen {
				l.reads[t.setKey] = func() stepper {
					p := t.setIn(l.parent)
					return t.setSlotAt(p.shown(), p.held.value())
				}
			}
			return t.setIn(l.parent)
		}
		if l.active.hasKey(t.key) {
			s = t.setSlotAt(1, t.target(l.active, l.parent))
		} else {
			s = t.setSlotAt(0, t.Default())
		}
		l.slots[t.setKey] = s
	}
	typed, ok := s.(*setSlot[T])
	if !ok {
		panic(fmt.Sprintf("theme: %q read as the wrong type", t.key))
	}
	return typed
}

// Share returns how far the theme in use, or one around it, sets t: 1 where one does, 0 where none does, and part
// way through a switch between the two, in step with the switch. A widget that draws a token where a theme sets it,
// and something of its own where none does, mixes the two by it, so the switch glides. [Token.GetOr] does that for
// a value of the token's own type. A token made by [Fixed] is set everywhere, and the zero Token nowhere. A token
// made by [Token.Or] is set where either of its tokens is: its share is 0 just where GetOr gives the fallback passed.
func (t Token[T]) Share(l *Live) float32 {
	switch {
	case t.or != nil:
		// Set where either is, so a share of 0 is where GetOr gives the fallback it is passed.
		a, b := t.or.t.Share(l), t.or.fallback.Share(l)
		return 1 - (1-a)*(1-b)
	case t.fixed:
		return 1
	case l == nil || t.key == "":
		return 0
	}
	return t.setIn(l).shown()
}

// GetOr returns t's value in l where the theme in use, or one around it, sets t, and else fallback: for a token
// that follows a value worked out from others until a theme gives it one of its own, such as a chip's ink that is
// [Ink] until a theme says otherwise.
//
// Through a switch between a theme that sets t and one that leaves it out, the value glides from the one theme's to
// the other's, in step with the switch, blended as the token blends. Pass fallback as it is in l right now, part way
// through the switch, as [Token.Get] gives it.
//
// At rest it costs a map lookup, as Get does.
func (t Token[T]) GetOr(l *Live, fallback T) T {
	switch {
	case t.or != nil:
		return t.or.t.GetOr(l, t.or.fallback.GetOr(l, fallback))
	case t.fixed:
		return t.def
	case l == nil || t.key == "":
		return fallback
	}
	s := t.setIn(l)
	switch share := s.shown(); {
	case share >= 1:
		return s.held.value()
	case share <= 0:
		return fallback
	default:
		return t.mix(fallback, s.held.value(), share)
	}
}

// mix is p of the way from a to b, as a switch blends the token.
func (t Token[T]) mix(a, b T, p float32) T {
	if t.blend != nil {
		return t.blend(a, b, p)
	}
	return anim.Mix(t.codec, a, b, p)
}

// Or returns a token that reads as t where a theme sets t, and else as fallback, gliding between the two through a
// switch as [Token.GetOr] does. It is for a field that takes a token, such as a label's colour:
//
//	label.Color = ToastBodyInk.Or(Ink)
//
// Its key names both tokens, so a cache keyed on a token's key tells it apart from either. No theme sets it: set t.
func (t Token[T]) Or(fallback Token[T]) Token[T] {
	return Token[T]{key: t.key + "|" + fallback.key, or: &orPair[T]{t: t, fallback: fallback}}
}

// NewLive returns the live form of th, at rest.
func NewLive(th Theme) *Live {
	return &Live{active: th, slots: map[string]stepper{}, reads: map[string]func() stepper{}}
}

// Under makes l a scope within parent: tokens l's theme leaves out come
// from parent. The engine calls it every frame for a node that gives its
// subtree a theme.
func (l *Live) Under(parent *Live) { l.parent = parent }

// Active returns the theme the values are heading for.
func (l *Live) Active() Theme { return l.active }

// motion returns the motion a switch to th runs with: th's own, or the
// one around it.
func (l *Live) motion(th Theme) anim.Motion {
	return Switch.target(th, l.parent)
}

// Use switches to th, animating every token from where it is now. Tokens
// first read after the switch start at th's values. In a scope, a token
// th stops setting glides to the value around it, and one th starts
// setting glides from there.
func (l *Live) Use(th Theme) {
	l.active = th
	m := l.motion(th)
	for _, s := range l.slots {
		s.retarget(th, l.parent, m)
	}
	for key, mk := range l.reads {
		if _, ok := l.slots[key]; !ok && !th.inherits(key) {
			s := mk()
			s.retarget(th, l.parent, m)
			l.slots[key] = s
		}
	}
}

// Step advances every value by dt and reports whether any is still
// moving. The engine calls it once a frame.
//
// In a scope, a token the scope's theme leaves out follows the value
// around it until it gets there, then reads straight through again. A
// size declared by [FontSize] or [TextRow] that the scope's theme sets
// follows the [TextScale] around it, where the scope's theme leaves
// that out, so a scope keeps to the user's text size.
func (l *Live) Step(dt time.Duration) bool {
	moving := false
	m := l.motion(l.active)
	followScale := l.parent != nil && !l.active.hasKey(TextScale.key)
	for key, s := range l.slots {
		inherited := l.parent != nil && l.active.inherits(key)
		if inherited || followScale && s.scaled() {
			s.follow(l.active, l.parent, m)
		}
		if s.step(dt) {
			moving = true
		}
		if inherited && !s.moving() {
			delete(l.slots, key)
		}
	}
	return moving
}

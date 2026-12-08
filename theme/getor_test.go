package theme

import (
	"image/color"
	"testing"
	"time"
)

// Tokens for the fallback tests: own falls back to base where a theme leaves it out. Their defaults are far from
// every value a theme gives them, so a glide that passes through a default shows.
var (
	orBase  = Color("test.or.base", color.NRGBA{R: 0x10, G: 0x10, B: 0x10, A: 0xff})
	orOwn   = Color("test.or.own", color.NRGBA{R: 0xff, A: 0xff})
	orGap   = Length("test.or.gap", 6)
	orOwnGp = Length("test.or.own.gap", 100)
	orSize  = FontSize("test.or.size", 0)
	orWide  = Blended("test.or.widths", []float32{50, 50}, func(from, to []float32, p float32) []float32 {
		if p <= 0 {
			return from
		}
		if p >= 1 {
			return to
		}
		out := make([]float32, len(to))
		for i := range out {
			out[i] = from[i] + (to[i]-from[i])*p
		}
		return out
	})
)

// frame is one frame at 120 Hz.
const frame = time.Second / 120

// through switches l to th and returns get at every frame of the switch, the frame before it first, until it rests.
func through[T any](l *Live, th Theme, get func() T) []T {
	out := []T{get()}
	l.Use(th)
	for range 400 {
		moving := l.Step(frame)
		out = append(out, get())
		if !moving {
			break
		}
	}
	return out
}

// noJump fails where a value moves more than share of the way between the first and the last, and slack, in one
// frame, or leaves the range between them by more than slack, or by more than out where out is above slack.
func noJump(t *testing.T, what string, vs []float32, share, slack float32, out ...float32) {
	t.Helper()
	first, last := vs[0], vs[len(vs)-1]
	past := slack
	if len(out) > 0 {
		past = max(past, out[0])
	}
	lo, hi := min(first, last)-past, max(first, last)+past
	most := share*abs(last-first) + slack
	for i, v := range vs {
		if v < lo || v > hi {
			t.Fatalf("%s: frame %d is %v, outside %v..%v (%v)", what, i, v, first, last, vs)
		}
		if i > 0 && abs(v-vs[i-1]) > most {
			t.Fatalf("%s: frame %d jumps from %v to %v, more than %v (%v)", what, i, vs[i-1], v, most, vs)
		}
	}
}

func abs(v float32) float32 { return max(v, -v) }

// A colour that falls back to another glides through a switch to a theme that sets it, back to one that leaves it,
// and to one that sets both, every frame between the two themes' values and none a jump.
func TestGetOrGlidesAColourBetweenTheResolvedValues(t *testing.T) {
	leaves := Make("leaves", Set(orBase, color.NRGBA{B: 0xff, A: 0xff}))
	sets := Make("sets", Set(orOwn, color.NRGBA{G: 0xff, A: 0xff}))
	both := Make("contrast", Set(orBase, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}), Set(orOwn, color.NRGBA{A: 0xff}))
	l := NewLive(leaves)
	get := func() color.NRGBA { return orOwn.GetOr(l, orBase.Get(l)) }
	for _, to := range []Theme{sets, leaves, both, leaves, sets, both} {
		vs := through(l, to, get)
		if want := orOwn.inOr(to, orBase.In(to)); vs[len(vs)-1] != want {
			t.Fatalf("to %s: the colour lands on %v, want %v", to.Name, vs[len(vs)-1], want)
		}
		// A blend in Oklab, toward a fallback that moves too, may bow a channel past its ends, so each frame is held
		// to a step: 40 of 255 at most in any channel. A choice that flips moves the whole way, 255 here, at once.
		for f := 1; f < len(vs); f++ {
			a, b := vs[f-1], vs[f]
			for _, d := range []int{int(a.R) - int(b.R), int(a.G) - int(b.G), int(a.B) - int(b.B), int(a.A) - int(b.A)} {
				if max(d, -d) > 40 {
					t.Fatalf("to %s: frame %d jumps from %v to %v", to.Name, f, a, b)
				}
			}
		}
	}
}

// A length that falls back to another glides through a switch, never through its own default.
func TestGetOrGlidesALength(t *testing.T) {
	leaves := Make("leaves", Set(orGap, 10))
	sets := Make("sets", Set(orOwnGp, 20))
	both := Make("both", Set(orGap, 4), Set(orOwnGp, 30))
	l := NewLive(leaves)
	// The token's own value is read too, as a widget may read it, so its slot moves with the switches.
	get := func() float32 { _ = orOwnGp.Get(l); return orOwnGp.GetOr(l, orGap.Get(l)) }
	for _, to := range []Theme{sets, leaves, both, leaves, sets} {
		vs := through(l, to, get)
		noJump(t, "to "+to.Name, vs, 0.2, 0.01)
		if want := orOwnGp.inOr(to, orGap.In(to)); vs[len(vs)-1] != want {
			t.Fatalf("to %s: lands on %v, want %v", to.Name, vs[len(vs)-1], want)
		}
	}
}

// A list blended by its own blend, as shadows are, glides to and from the list a fallback makes.
func TestGetOrGlidesABlendedList(t *testing.T) {
	leaves := Make("leaves")
	sets := Make("sets", Set(orWide, []float32{1, 3}))
	l := NewLive(leaves)
	made := []float32{9, 7}
	get := func() []float32 { return orWide.GetOr(l, made) }
	for _, to := range []Theme{sets, leaves, sets} {
		vs := through(l, to, get)
		for i := range 2 {
			col := make([]float32, len(vs))
			for f, v := range vs {
				col[f] = v[i]
			}
			noJump(t, "to "+to.Name, col, 0.2, 0.01)
		}
	}
}

// A switch back before the last one lands turns round where it is, with no jump.
func TestGetOrTurnsRoundMidSwitch(t *testing.T) {
	leaves := Make("leaves", Set(orGap, 10))
	sets := Make("sets", Set(orOwnGp, 20))
	l := NewLive(leaves)
	get := func() float32 { return orOwnGp.GetOr(l, orGap.Get(l)) }
	vs := make([]float32, 0, 500)
	vs = append(vs, get())
	for _, to := range []Theme{sets, leaves, sets} {
		l.Use(to)
		for range 12 {
			l.Step(frame)
			vs = append(vs, get())
		}
	}
	for range 400 {
		l.Step(frame)
		vs = append(vs, get())
	}
	noJump(t, "back and forth", vs, 0.2, 0.01)
	if got := vs[len(vs)-1]; got != 20 {
		t.Fatalf("lands on %v, want 20", got)
	}
}

// Share runs from 0 to 1 through a switch to a theme that sets the token, a little each frame.
func TestShareGlidesWithTheSwitch(t *testing.T) {
	l := NewLive(Make("leaves"))
	if got := orOwn.Share(l); got != 0 {
		t.Fatalf("unset, the share is %v", got)
	}
	vs := through(l, Make("sets", Set(orOwn, color.NRGBA{})), func() float32 { return orOwn.Share(l) })
	noJump(t, "share", vs, 0.2, 0)
	if vs[len(vs)-1] != 1 {
		t.Fatalf("set, the share is %v", vs[len(vs)-1])
	}
	if Fixed(color.NRGBA{}).Share(l) != 1 || (Token[color.NRGBA]{}).Share(l) != 0 || orOwn.Share(nil) != 0 {
		t.Fatal("a fixed token is set everywhere, and the zero token and a nil Live set nothing")
	}
}

// In a scope, a fallback follows the theme around it, and glides as that theme switches.
func TestGetOrInAScopeGlidesWithTheThemeAround(t *testing.T) {
	parent := NewLive(Make("leaves", Set(orGap, 10)))
	scope := NewLive(Make("scope"))
	scope.Under(parent)
	get := func() float32 { return orOwnGp.GetOr(scope, orGap.Get(scope)) }
	if got := get(); got != 10 {
		t.Fatalf("the scope reads %v, want the fallback 10 from around it", got)
	}
	vs := []float32{get()}
	parent.Use(Make("sets", Set(orGap, 10), Set(orOwnGp, 20)))
	for range 400 {
		a := parent.Step(frame)
		b := scope.Step(frame)
		vs = append(vs, get())
		if !a && !b {
			break
		}
	}
	noJump(t, "in a scope", vs, 0.2, 0.01)
	if got := vs[len(vs)-1]; got != 20 {
		t.Fatalf("lands on %v, want 20", got)
	}
	// The scope sets the token itself, and glides from what it read through.
	vs = through(scope, Make("scope sets", Set(orOwnGp, 40)), get)
	noJump(t, "the scope sets it", vs, 0.2, 0.01)
	if got := vs[len(vs)-1]; got != 40 {
		t.Fatalf("lands on %v, want 40", got)
	}
}

// A token made by Or reads as its first token where a theme sets it, and else as its fallback, in a Live and in a
// theme, and its key names both.
func TestOrMakesATokenThatFallsBack(t *testing.T) {
	gap := orOwnGp.Or(orGap)
	leaves, sets := Make("leaves", Set(orGap, 10)), Make("sets", Set(orOwnGp, 20))
	if got := gap.Get(NewLive(leaves)); got != 10 {
		t.Fatalf("unset, it reads %v, want the fallback's 10", got)
	}
	if got := gap.Get(NewLive(sets)); got != 20 {
		t.Fatalf("set, it reads %v, want 20", got)
	}
	if gap.In(leaves) != 10 || gap.In(sets) != 20 {
		t.Fatalf("In gives %v and %v, want 10 and 20", gap.In(leaves), gap.In(sets))
	}
	if gap.Key() == orOwnGp.Key() || gap.Key() == orGap.Key() {
		t.Fatalf("its key %q is one of its tokens'", gap.Key())
	}
	if gap.Get(nil) != orGap.Default() {
		t.Fatalf("outside a theme it reads %v, want the fallback's default", gap.Get(nil))
	}
}

// ScaleText scales a size a theme leaves out without setting it, so a size that falls back to another keeps
// falling back, and the fallback is scaled.
func TestScaleTextLeavesAFallbackSizeUnset(t *testing.T) {
	th := ScaleText(Make("app", Set(orGap, 10)), 1.5)
	l := NewLive(th)
	if got := orSize.Share(l); got != 0 {
		t.Fatalf("scaled, the size is set by %v, want 0", got)
	}
	if got := orSize.GetOr(l, body.Get(l)); got != 21 {
		t.Fatalf("scaled, the size falls back to %v, want body's 14 scaled to 21", got)
	}
	// A switch between the theme and its scaled copy glides the size.
	l = NewLive(Make("app"))
	vs := through(l, th, func() float32 { return orSize.GetOr(l, body.Get(l)) })
	noJump(t, "scaling", vs, 0.2, 0.01)
}

// At rest, GetOr allocates nothing.
func TestGetOrAtRestAllocatesNothing(t *testing.T) {
	l := NewLive(Make("sets", Set(orOwn, color.NRGBA{G: 0xff, A: 0xff})))
	scope := NewLive(Make("scope"))
	scope.Under(l)
	gap := orOwnGp.Or(orGap)
	read := func() {
		orOwn.GetOr(l, orBase.Get(l))
		orOwn.GetOr(scope, orBase.Get(scope))
		gap.Get(l)
		gap.Get(scope)
	}
	read()
	if n := testing.AllocsPerRun(100, read); n > 0 {
		t.Fatalf("GetOr allocates %v times a read at rest", n)
	}
}

func TestBlendedWithNoBlendPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("Blended with a nil blend made a token")
		}
	}()
	Blended[int]("test.or.noblend", 0, nil)
}

// stepBoth steps a window's theme and a scope's under it n frames, and returns get after each, the frame before first.
func stepBoth(parent, scope *Live, n int, get func() float32) []float32 {
	out := make([]float32, 0, n+1)
	out = append(out, get())
	for range n {
		parent.Step(frame)
		scope.Step(frame)
		out = append(out, get())
	}
	return out
}

// A scope that stops setting a token, under a window that never set it, glides to the fallback, not through the
// token's default: the window's set slot holds only that default.
func TestAScopeThatDropsATokenGlidesToTheFallback(t *testing.T) {
	parent := NewLive(Make("window", Set(orGap, 20)))
	scope := NewLive(Make("scope", Set(orOwnGp, 20)))
	scope.Under(parent)
	get := func() float32 { return orOwnGp.GetOr(scope, orGap.Get(scope)) }
	if got := get(); got != 20 {
		t.Fatalf("the scope reads %v, want its own 20", got)
	}
	scope.Use(Make("scope without"))
	vs := stepBoth(parent, scope, 300, get)
	noJump(t, "dropping the token", vs, 0.2, 0.01)
	// And back: the scope sets it again, from the fallback.
	scope.Use(Make("scope with", Set(orOwnGp, 30)))
	vs = stepBoth(parent, scope, 300, get)
	noJump(t, "setting it again", vs, 0.2, 0.01)
	if got := vs[len(vs)-1]; got != 30 {
		t.Fatalf("lands on %v, want 30", got)
	}
}

// A size a scope sets takes the text scale around it: Get and GetOr read the same, a switch to the same theme moves
// nothing, and a later change of the window's scale carries it along.
func TestASizeAScopeSetsFollowsTheTextScaleAroundIt(t *testing.T) {
	parent := NewLive(ScaleText(Make("window"), 2))
	scope := NewLive(Make("scope", Set(body, 20)))
	scope.Under(parent)
	get := func() float32 { return body.Get(scope) }
	getOr := func() float32 { return body.GetOr(scope, 0) }
	if g, o := get(), getOr(); g != 40 || o != 40 {
		t.Fatalf("under a scale of 2, the scope's 20 reads %v by Get and %v by GetOr, want 40 by both", g, o)
	}
	scope.Use(Make("scope", Set(body, 20)))
	for i, v := range stepBoth(parent, scope, 120, get) {
		if v != 40 {
			t.Fatalf("frame %d of a switch to the same theme, Get reads %v, want 40", i, v)
		}
	}
	parent.Use(ScaleText(Make("window"), 3))
	vs := stepBoth(parent, scope, 300, func() float32 {
		if g, o := get(), getOr(); g != o {
			t.Fatalf("part way to a scale of 3, Get reads %v and GetOr %v", g, o)
		}
		return get()
	})
	noJump(t, "a scale of 3", vs, 0.2, 0.01)
	if g, o := get(), getOr(); g != 60 || o != 60 {
		t.Fatalf("under a scale of 3, the scope's 20 reads %v by Get and %v by GetOr, want 60 by both", g, o)
	}
	// A scope whose theme sets its own scale keeps it.
	own := NewLive(ScaleText(Make("own scale", Set(body, 20)), 1))
	own.Under(parent)
	if got := body.Get(own); got != 20 {
		t.Fatalf("a scope with its own scale of 1 reads %v, want 20", got)
	}
}

// A token made by Or is set where either of its tokens is, so its share agrees with what GetOr gives.
func TestTheShareOfAnOrTokenAgreesWithGetOr(t *testing.T) {
	gap := orOwnGp.Or(orGap)
	for _, c := range []struct {
		th    Theme
		share float32
	}{{Make("none"), 0}, {Make("fallback", Set(orGap, 10)), 1}, {Make("own", Set(orOwnGp, 20)), 1}} {
		l := NewLive(c.th)
		if got := gap.Share(l); got != c.share {
			t.Errorf("%s: the share is %v, want %v", c.th.Name, got, c.share)
		}
		if got := gap.GetOr(l, -1); (got == -1) != (c.share == 0) {
			t.Errorf("%s: GetOr gives %v with a share of %v", c.th.Name, got, c.share)
		}
	}
}

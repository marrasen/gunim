package theme

import "testing"

// A scope whose theme stands alone takes nothing from the window round it but the text scale and the animation scale:
// a token it leaves out has its default, one read with a fallback follows the fallback, a size of text keeps the
// window's scale, as the scale changes too, and less motion in the window holds in the scope.
func TestAScopeThatStandsAloneTakesOnlyTheTextScale(t *testing.T) {
	parent := NewLive(ScaleText(Make("window", Set(orGap, 20), Set(orOwnGp, 50)), 2))
	scope := NewLive(Make("scope").Alone())
	scope.Under(parent)
	if got := orGap.Get(scope); got != orGap.Default() {
		t.Fatalf("a token the scope leaves out reads %v, want its default %v, not the window's 20", got, orGap.Default())
	}
	if got := orOwnGp.GetOr(scope, orGap.Get(scope)); got != orGap.Default() {
		t.Fatalf("a token with a fallback reads %v, want the fallback's %v, not the window's 50", got, orGap.Default())
	}
	if got := orOwnGp.Share(scope); got != 0 {
		t.Fatalf("the scope sets the token by %v, want 0", got)
	}
	if got := Scale.Get(scope); got != 1 {
		t.Fatalf("the animation scale reads %v, want the window's 1", got)
	}
	if got := orSize.Or(body).Get(scope); got != 2*body.Default() {
		t.Fatalf("a size that follows the body size reads %v, want the body's at the window's scale: %v", got,
			2*body.Default())
	}
	parent.Use(ScaleText(Make("window"), 3))
	stepBoth(parent, scope, 300, func() float32 { return 0 })
	if got := body.Get(scope); got != 3*body.Default() {
		t.Fatalf("after the window's scale changed, the body size reads %v, want %v", got, 3*body.Default())
	}
	parent.Use(Make("window", Set(Scale, float32(0))))
	stepBoth(parent, scope, 300, func() float32 { return 0 })
	if got := Scale.Get(scope); got != 0 {
		t.Fatalf("with less motion in the window, the scope's animation scale reads %v, want 0", got)
	}
	if got := Scale.Get(NewLive(Make("own", Set(Scale, float32(2))).Alone())); got != 2 {
		t.Fatalf("a theme standing alone that sets its own animation scale reads %v, want its 2", got)
	}
}

// A scope that switches to a theme that stands alone glides from the window's values to its own on every frame, and
// back again, with no jump on the way.
func TestAScopeGlidesIntoAndOutOfStandingAlone(t *testing.T) {
	parent := NewLive(Make("window", Set(orGap, 20), Set(orOwnGp, 50)))
	scope := NewLive(Make("scope"))
	scope.Under(parent)
	gap := func() float32 { return orGap.Get(scope) }
	own := func() float32 { return orOwnGp.GetOr(scope, orGap.Get(scope)) }
	if gap() != 20 || own() != 50 {
		t.Fatalf("in the window's theme the scope reads %v and %v, want 20 and 50", gap(), own())
	}
	scope.Use(Make("scope").Alone())
	vs := stepBoth(parent, scope, 300, gap)
	noJump(t, "a token to its default", vs, 0.2, 0.01)
	if got := vs[len(vs)-1]; got != orGap.Default() {
		t.Fatalf("the token lands on %v, want its default %v", got, orGap.Default())
	}
	scope.Use(Make("scope"))
	vs = stepBoth(parent, scope, 300, gap)
	noJump(t, "back to the window's", vs, 0.2, 0.01)
	if got := vs[len(vs)-1]; got != 20 {
		t.Fatalf("back in the window's theme, the token lands on %v, want 20", got)
	}

	scope.Use(Make("scope").Alone())
	vs = stepBoth(parent, scope, 300, own)
	noJump(t, "a token with a fallback, to its fallback", vs, 0.2, 0.01)
	if got := vs[len(vs)-1]; got != orGap.Default() {
		t.Fatalf("the token with a fallback lands on %v, want the fallback's %v", got, orGap.Default())
	}
}

// A theme keeps standing alone through With, WithValue and Without, and one laid over it with Over keeps the base's.
func TestStandingAloneKeepsThroughChanges(t *testing.T) {
	th := Make("alone", Set(orGap, 8)).Alone()
	with, err := th.With(Set(orOwnGp, 9)).WithValue(orGap.Key(), 10)
	if err != nil {
		t.Fatal(err)
	}
	for name, x := range map[string]Theme{"With and WithValue": with, "Without": th.Without(orGap.Key()),
		"Over": Make("edits", Set(orGap, 3)).Over(th)} {
		if !x.IsAlone() {
			t.Errorf("%s: the theme stopped standing alone", name)
		}
	}
	if Make("plain").IsAlone() || Make("edits").Over(Make("base")).IsAlone() {
		t.Error("a theme stands alone that was never made so")
	}
}

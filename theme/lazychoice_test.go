package theme

import (
	"sync"
	"testing"
)

// A lazy choice makes its default once, the first time it is read, and gives it wherever a default is given.
func TestALazyChoiceMakesItsDefaultOnFirstRead(t *testing.T) {
	made := 0
	tok := LazyChoice("test.lazy.choice", func() *int {
		made++
		v := 7
		return &v
	})
	if made != 0 {
		t.Fatalf("declaring the token made its default %d times, want none", made)
	}
	live := NewLive(Make("plain"))
	var wg sync.WaitGroup
	got := make([]*int, 8)
	for i := range got {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got[i] = tok.Default()
		}()
	}
	wg.Wait()
	want := got[0]
	if want == nil || *want != 7 {
		t.Fatalf("the default is %v, want 7", want)
	}
	for i, g := range got {
		if g != want {
			t.Fatalf("read %d gave %p, want %p: the default was made again", i, g, want)
		}
	}
	if tok.Get(nil) != want || tok.Get(live) != want || tok.In(Make("other")) != want {
		t.Fatal("Get or In gives another value than the default")
	}
	if Declared()["test.lazy.choice"] != want {
		t.Fatalf("Declared gives %v, want the default", Declared()["test.lazy.choice"])
	}
	if info, ok := Lookup("test.lazy.choice"); !ok || info.Default != want || info.Kind != KindChoice {
		t.Fatalf("Lookup gives %+v, want the default as a choice", info)
	}
	if made != 1 {
		t.Fatalf("the default was made %d times, want once", made)
	}
	other := 3
	if v := tok.In(Make("set", Set(tok, &other))); v != &other {
		t.Fatalf("a theme that sets the token gives %v, want its value", v)
	}
}

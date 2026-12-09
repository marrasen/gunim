package text

import (
	"reflect"
	"strings"
	"testing"
	"unicode"
)

// bestCut is the run Fit must give for s in room, found the slow way: the most graphemes of s, its spaces before the
// cut dropped, that fit with "…" after them.
func bestCut(f *Face, s string, size, room float32) Run {
	if full := f.Shape(s, size); full.Advance <= room {
		return full
	}
	ell := f.Shape("…", size)
	if ell.Advance > room {
		return f.emptyRun(size)
	}
	best := ell
	for _, e := range graphemeEnds(s, -1) {
		if r := f.Shape(strings.TrimRightFunc(s[:e.byteAt], unicode.IsSpace)+"…", size); r.Advance <= room {
			best = r
		}
	}
	return best
}

func TestFitKeepsTheMostWholeCharactersThatFit(t *testing.T) {
	f := Default()
	for _, s := range []string{
		"Lead vocals, doubled",
		// An accent made of two runes, flags, a family of emoji, and a word that joins its letters.
		"Café au lait ééé",
		"Tour 🇸🇪🇳🇴 with 👨‍👩‍👧 and friends",
		"Mixed עברית text and مرحبا بالعالم here",
		"Bytes \xff\xfe that are not UTF-8, cut",
		"A",
		"",
	} {
		full := f.Shape(s, 14)
		for room := float32(-2); room <= full.Advance+4; room += 0.75 {
			got := f.Fit(s, 14, room)
			want := bestCut(f, s, 14, room)
			if !reflect.DeepEqual(got.Glyphs, want.Glyphs) || got.Advance != want.Advance {
				t.Fatalf("Fit(%q, room %.2f) is %d glyphs %.2f wide, want %d glyphs %.2f wide",
					s, room, len(got.Glyphs), got.Advance, len(want.Glyphs), want.Advance)
			}
			if got.Advance > max(room, 0) {
				t.Fatalf("Fit(%q, room %.2f) is %.2f wide", s, room, got.Advance)
			}
			if got.Height() != full.Height() {
				t.Fatalf("Fit(%q, room %.2f) stands %.2f tall, want the line's %.2f", s, room, got.Height(), full.Height())
			}
		}
	}
}

func TestFitCutsBetweenGraphemes(t *testing.T) {
	// e and a combining acute make one character: a cut keeps both or neither.
	s := "ééééé"
	ends := graphemeEnds(s, -1)
	if len(ends) != 4 {
		t.Fatalf("%q has %d places to cut, want 4", s, len(ends))
	}
	for i, e := range ends {
		if e.runeAt != 2*(i+1) || e.byteAt != 3*(i+1) {
			t.Fatalf("cut %d is at rune %d, byte %d, want %d and %d", i, e.runeAt, e.byteAt, 2*(i+1), 3*(i+1))
		}
	}
	family := "👨‍👩‍👧👨‍👩‍👧"
	if ends := graphemeEnds(family, -1); len(ends) != 1 || family[:ends[0].byteAt] != "👨‍👩‍👧" {
		t.Fatalf("a family of emoji cuts at %v, want only between the two families", ends)
	}
}

func TestFitIsTheFullRunWhereItFits(t *testing.T) {
	f := Default()
	s := "Strings"
	full := f.Shape(s, 13)
	if got := f.Fit(s, 13, full.Advance); !reflect.DeepEqual(got, full) {
		t.Fatalf("Fit at the run's own width differs from Shape")
	}
}

func TestFitIsTheEllipsisAloneAndThenNothing(t *testing.T) {
	f := Default()
	ell := f.Shape("…", 14)
	if got := f.Fit("Overdrive", 14, ell.Advance); !reflect.DeepEqual(got.Glyphs, ell.Glyphs) {
		t.Fatalf("Fit in the ellipsis's own width gave %d glyphs, want the ellipsis", len(got.Glyphs))
	}
	got := f.Fit("Overdrive", 14, ell.Advance-0.5)
	if len(got.Glyphs) != 0 || got.Advance != 0 {
		t.Fatalf("Fit narrower than the ellipsis gave %d glyphs %.2f wide, want none", len(got.Glyphs), got.Advance)
	}
	if got.Face != f || got.Size != 14 || got.Ascent == 0 {
		t.Fatalf("the empty run lost its face, size or height: %+v", got)
	}
}

func TestFitComesFromTheCache(t *testing.T) {
	f := Default()
	s := "A name long enough to be cut short"
	first := f.Fit(s, 14, 80)
	cache.mu.Lock()
	hits := cache.hits
	cache.mu.Unlock()
	again := f.Fit(s, 14, 80)
	cache.mu.Lock()
	if cache.hits != hits+1 {
		t.Errorf("the second Fit made %d lookups that hit, want one", cache.hits-hits)
	}
	cache.mu.Unlock()
	if !reflect.DeepEqual(first, again) {
		t.Fatal("the cache's fit differs from the first")
	}
	// What the caller does to its run leaves the cache's alone.
	again.Glyphs[0].ID++
	if third := f.Fit(s, 14, 80); !reflect.DeepEqual(third, first) {
		t.Fatal("changing a returned run changed the cache's")
	}
}

func TestFacesHaveTheirFontsNames(t *testing.T) {
	for _, v := range []struct {
		f    *Face
		want string
	}{
		{InterRegular(), "Inter 400"},
		{InterSemiBold(), "Inter 600"},
		// Go Mono's bold calls itself 600 in its own table.
		{GoMono(true, true), "Go Mono 600 Italic"},
		{GoSans(false, false), "Go 400"},
	} {
		if got := v.f.Name(); got != v.want {
			t.Errorf("Name() = %q, want %q", got, v.want)
		}
		if v.f.FromSystem() {
			t.Errorf("%s says it came from the system", v.want)
		}
	}
}

func BenchmarkFitInANewRoom(b *testing.B) {
	f := Default()
	s := "Lead vocals, doubled and pitched, through the long hall"
	full := f.Shape(s, 14)
	b.ReportAllocs()
	for i := range b.N {
		// A room the cache has not seen, as a box being resized gives.
		f.Fit(s, 14, full.Advance*0.3+float32(i%4096)/64)
	}
}

func BenchmarkFitInTheSameRoom(b *testing.B) {
	f := Default()
	s := "Lead vocals, doubled and pitched, through the long hall"
	b.ReportAllocs()
	for range b.N {
		f.Fit(s, 14, 120)
	}
}

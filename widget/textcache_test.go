package widget

import (
	"reflect"
	"testing"

	"github.com/marrasen/gunim/text"
)

func TestFitTextCutsAsFaceFitDoes(t *testing.T) {
	face := text.Default()
	s := "Master of Ceremonies – Unnamed"
	full := face.Shape(s, 14)
	var cut fitText
	if got := cut.fit(full, s, full.Advance); !reflect.DeepEqual(got, full) {
		t.Fatal("text that fits came back changed")
	}
	for _, room := range []float32{full.Advance / 2, full.Advance / 3, 4, 0} {
		got := cut.fit(full, s, room)
		if want := face.Fit(s, 14, room); !reflect.DeepEqual(got, want) {
			t.Fatalf("in room %v fitText gave %d glyphs %.2f wide, Face.Fit %d glyphs %.2f wide", room,
				len(got.Glyphs), got.Advance, len(want.Glyphs), want.Advance)
		}
	}
	ell := face.Shape("…", 14)
	got := cut.fit(full, s, full.Advance/2)
	if last := got.Glyphs[len(got.Glyphs)-1]; last.ID != ell.Glyphs[0].ID {
		t.Fatal("the text cut short does not end in an ellipsis")
	}
}

func TestFitTextKeepsItsCutWhileNothingChanges(t *testing.T) {
	face := text.Default()
	s := "A long name for a short box"
	full := face.Shape(s, 14)
	var cut fitText
	first := cut.fit(full, s, 60)
	if allocs := testing.AllocsPerRun(20, func() { cut.fit(full, s, 60) }); allocs != 0 {
		t.Fatalf("fitting the same text in the same room again made %v allocations, want none", allocs)
	}
	if again := cut.fit(full, s, 60); !reflect.DeepEqual(again, first) {
		t.Fatal("the kept cut differs from the first")
	}
}

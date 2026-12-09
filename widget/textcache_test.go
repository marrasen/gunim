package widget

import (
	"reflect"
	"testing"

	"github.com/marrasen/gunim/text"
)

func TestFitTextCutsAsFaceFitDoes(t *testing.T) {
	face := text.Default()
	s := "Master of Ceremonies – Unnamed"
	var whole shapedText
	full := whole.shapeStyle(face, s, text.Style{Size: 14, Tracking: 0.02})
	var cut fitText
	if got := cut.fit(&whole, full.Advance); !reflect.DeepEqual(got, full) {
		t.Fatal("text that fits came back changed")
	}
	for _, room := range []float32{full.Advance / 2, full.Advance / 3, 4, 0} {
		got := cut.fit(&whole, room)
		if want := face.FitStyle(s, text.Style{Size: 14, Tracking: 0.02}, room); !reflect.DeepEqual(got, want) {
			t.Fatalf("in room %v fitText gave %d glyphs %.2f wide, Face.FitStyle %d glyphs %.2f wide", room,
				len(got.Glyphs), got.Advance, len(want.Glyphs), want.Advance)
		}
	}
	ell := face.ShapeStyle("…", text.Style{Size: 14, Tracking: 0.02})
	got := cut.fit(&whole, full.Advance/2)
	if last := got.Glyphs[len(got.Glyphs)-1]; last.ID != ell.Glyphs[0].ID {
		t.Fatal("the text cut short does not end in an ellipsis")
	}
}

func TestFitTextKeepsItsCutWhileNothingChanges(t *testing.T) {
	face := text.Default()
	var whole shapedText
	whole.shape(face, "A long name for a short box", 14)
	var cut fitText
	first := cut.fit(&whole, 60)
	if allocs := testing.AllocsPerRun(20, func() { cut.fit(&whole, 60) }); allocs != 0 {
		t.Fatalf("fitting the same text in the same room again made %v allocations, want none", allocs)
	}
	if again := cut.fit(&whole, 60); !reflect.DeepEqual(again, first) {
		t.Fatal("the kept cut differs from the first")
	}
}

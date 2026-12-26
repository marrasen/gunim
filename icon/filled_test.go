package icon

import "testing"

// A folder filled covers the middle of its shape, which its outline leaves empty, and covers nothing outside the
// outline's reach. It is the same icon on every call, and filling it again changes nothing.
func TestAFilledFolderCoversItsShape(t *testing.T) {
	f := Folder.Filled()
	if f == Folder || f.Filled() != f || Folder.Filled() != f {
		t.Fatal("Filled made no icon of its own, or a new one on each call")
	}
	outline, filled := Folder.Stroke().Coverage(48, 48), f.Stroke().Coverage(48, 48)
	if c := cov(outline, 48, 24, 28); c != 0 {
		t.Fatalf("the outline covers the folder's middle at %d", c)
	}
	if c := cov(filled, 48, 24, 28); c != 255 {
		t.Fatalf("the filled folder covers its middle at %d, want all", c)
	}
	for i := range outline {
		if outline[i] > 0 && filled[i] == 0 {
			t.Fatalf("pixel %d is covered by the outline and not by the filled folder", i)
		}
		if outline[i] == 0 && filled[i] > 0 && (i%48 < 3 || i%48 > 45 || i/48 < 5 || i/48 > 43) {
			t.Fatalf("the filled folder covers pixel %d, outside the outline", i)
		}
	}
}

// An icon whose path never closes, as a chevron, has no shape to fill: Filled gives it back as it is. One with a
// closed part and an open one, as a file with its corner fold, fills the closed part.
func TestAnIconThatDoesNotCloseHasNothingToFill(t *testing.T) {
	if ChevronRight.Filled() != ChevronRight {
		t.Fatal("a chevron filled is a new icon")
	}
	if Circle.Filled() == Circle || File.Filled() == File {
		t.Fatal("a circle or a file has nothing to fill")
	}
}

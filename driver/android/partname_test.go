package android

import "testing"

// TestPartNameKeepsTheExtension: the mark of a file not yet whole stands before its extension, so Android's media
// store, which gives a file the extension of its type, keeps the name the driver renames back.
func TestPartNameKeepsTheExtension(t *testing.T) {
	for name, want := range map[string]string{
		"notes.txt":     "notes.part.txt",
		"film.bin":      "film.part.bin",
		"trip.tar.gz":   "trip.tar.part.gz",
		"README":        "README.part",
		".profile":      ".profile.part",
		"photo (2).JPG": "photo (2).part.JPG",
		"dot.":          "dot.part.",
	} {
		if got := partName(name); got != want {
			t.Errorf("partName(%q) = %q, want %q", name, got, want)
		}
	}
}

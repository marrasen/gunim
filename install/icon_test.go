package install

import (
	"image"
	"testing"
)

// A window opened from an App with only IconFunc set shows the icon, not the monogram, as the update, what's new,
// about and restart windows do.
func TestStageIconComesFromIconFunc(t *testing.T) {
	calls := 0
	a := App{Name: "studio", IconFunc: func() image.Image {
		calls++
		return image.NewNRGBA(image.Rect(0, 0, 64, 64))
	}}
	img, icons := stageIcon(&a)
	if img == nil || len(icons) == 0 {
		t.Fatal("the stage has no icon")
	}
	if calls != 1 {
		t.Fatalf("IconFunc ran %d times", calls)
	}
	if st := newStage(img, a.Name, accentFor(&a)); st.letter != nil {
		t.Fatal("the stage draws the monogram")
	}
}

// An App with no icon at all keeps the monogram.
func TestStageIconWithoutAnIcon(t *testing.T) {
	img, icons := stageIcon(&App{Name: "studio"})
	if img != nil || icons != nil {
		t.Fatal("an App with no icon has one")
	}
}

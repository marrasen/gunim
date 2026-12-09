package themeedit

import (
	"testing"

	"github.com/marrasen/gunim/theme"
	"github.com/marrasen/gunim/widget"
)

// A pinned theme gives every token its default, but the text scale, so the preview keeps to the user's text size,
// and a size of text whose zero default means it follows another, as a toast's body follows the text size.
func TestAPinnedThemeLeavesTheTextScaleAndTheFollowingSizes(t *testing.T) {
	e := New(Options{Base: widget.Dark()})
	pinned := e.pinned(widget.Dark())
	for _, key := range []string{theme.TextScale.Key(), widget.ToastBodySize.Key(), widget.FormLabelSize.Key(),
		widget.BarBadgeSize.Key(), widget.BarBadgeHeight.Key(), widget.TitleBarTitleSize.Key()} {
		if pinned.Has(key) {
			t.Errorf("the pinned theme sets %s", key)
		}
	}
	for _, key := range []string{widget.TextSize.Key(), widget.Ink.Key(), widget.ChipPadding.Key()} {
		if !pinned.Has(key) {
			t.Errorf("the pinned theme leaves %s out", key)
		}
	}
	// Under a window at twice the text size, the preview's toast body is the text size, twice.
	window := theme.NewLive(theme.ScaleText(widget.Dark(), 2))
	scope := theme.NewLive(pinned)
	scope.Under(window)
	body := widget.ToastBodySize.Or(widget.TextSize)
	if got, want := body.Get(scope), widget.TextSize.Default()*2; got != want {
		t.Errorf("in the preview, a toast's body is %v, want %v", got, want)
	}
}

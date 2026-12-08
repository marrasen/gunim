package themeedit

import (
	"github.com/marrasen/gunim/theme"
	"github.com/marrasen/gunim/widget"
)

// TextSizeField is a field for the size of the window's words in
// pixels, as the theme draws [widget.TextSize]: the size the theme
// shapes its text at times its [theme.TextScale]. The theme stores the
// size as that scale, so every size of text grows with it in step,
// and the size the theme shapes text at stays as it is. The field
// moves by half pixels from 10 to 22, and a size typed in half pixels
// draws at exactly that. A program copies it to give it a Detail or a
// range of its own.
var TextSizeField = Field{
	Key: theme.TextScale.Key(), Label: "Text size",
	Detail: "How large the words are. Every size of text grows with it.",
	Min:    10, Max: 22, Step: 0.5, Unit: "px",
	Show: textPixels, Store: textScaleFor,
}

// textPixels returns the size th draws [widget.TextSize] at, in pixels.
func textPixels(th theme.Theme) float32 { return widget.TextSize.In(th) }

// textScaleFor returns the [theme.TextScale] at which th draws
// [widget.TextSize] at px pixels.
func textScaleFor(th theme.Theme, px float32) any {
	size := widget.TextSize.In(th.Without(theme.TextScale.Key()))
	if size <= 0 || px <= 0 {
		return float32(1)
	}
	return px / size
}

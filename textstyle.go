package gunim

import "github.com/marrasen/gunim/text"

// TextStyle returns the style that sets text size logical pixels high in
// the frame: that Size, and the frame's Scale, so its lines round to whole
// device pixels as Chrome rounds them. Every widget that lays text out
// starts from it and sets the rest on what it returns, so the same text
// steps the same in every widget at every scale.
func (f Frame) TextStyle(size float32) text.Style {
	return text.Style{Size: size, Scale: f.Scale}
}

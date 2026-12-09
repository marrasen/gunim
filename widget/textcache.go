package widget

import (
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// faceIn returns t's face in th, and [Font]'s when t is the zero token.
func faceIn(t theme.Token[*text.Face], th *theme.Live) *text.Face {
	if t.Key() == "" {
		t = Font
	}
	if f := t.Get(th); f != nil {
		return f
	}
	return text.Default()
}

// shapedText holds a string's shaped form and shapes it again only
// when the string, face or size changes, or the fonts do, so a widget can measure and
// paint its text every frame at no cost.
type shapedText struct {
	face *text.Face
	s    string
	size float32
	run  text.Run
	ok   bool
	from text.Stamp
}

// shape returns s shaped in face at size logical pixels.
func (l *shapedText) shape(face *text.Face, s string, size float32) text.Run {
	if l.from.Moved() || !l.ok || l.face != face || l.s != s || l.size != size {
		l.face, l.s, l.size, l.run, l.ok = face, s, size, face.Shape(s, size), true
	}
	return l.run
}

// laidText holds a string's laid-out form and lays it out again only
// when the string, face, style or width changes, or the fonts do.
type laidText struct {
	face  *text.Face
	s     string
	style text.Style
	width float32
	p     text.Paragraph
	ok    bool
	from  text.Stamp
}

// layout returns s laid out in face at width.
func (pr *laidText) layout(face *text.Face, s string, st text.Style, width float32) text.Paragraph {
	if pr.from.Moved() || !pr.ok || pr.face != face || pr.s != s || pr.style != st || pr.width != width {
		pr.face, pr.s, pr.style, pr.width, pr.ok = face, s, st, width, true
		pr.p = face.Layout(s, st, width)
	}
	return pr.p
}

// wrap returns s laid out in face at size, wrapped at width and cut after lines lines.
func (pr *laidText) wrap(face *text.Face, s string, size, width float32, lines int) text.Paragraph {
	return pr.layout(face, s, text.Style{Size: size, MaxLines: lines}, width)
}

// fitText holds a string cut to fit a room, as [text.Face.Fit] cuts it, and cuts it again only when the string,
// face, size or room changes, or the fonts do. A string that fits costs nothing to check.
type fitText struct {
	face       *text.Face
	s          string
	size, room float32
	run        text.Run
	ok         bool
	from       text.Stamp
}

// fit returns s cut to fit in room, where full is s shaped whole by [text.Face.Shape]: full itself where it fits.
func (t *fitText) fit(full text.Run, s string, room float32) text.Run {
	if full.Advance <= room || full.Face == nil {
		return full
	}
	if t.from.Moved() || !t.ok || t.face != full.Face || t.s != s || t.size != full.Size || t.room != room {
		t.face, t.s, t.size, t.room, t.ok = full.Face, s, full.Size, room, true
		t.run = full.Face.Fit(s, full.Size, room)
	}
	return t.run
}

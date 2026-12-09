package widget

import (
	"image/color"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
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

// mediumFace is [MediumFont] where a theme sets it, and else [Font] where a theme sets that, so a theme that picks
// another family keeps to it, and else MediumFont's default.
var mediumFace = MediumFont.Or(Font.Or(MediumFont))

// mediumIn is the face for text a design sets at weight 500: [mediumFace]. A theme switch changes it halfway through,
// as it does every face.
func mediumIn(th *theme.Live) *text.Face { return faceIn(mediumFace, th) }

// widgetFace is the face a widget sets its words in: own, the widget's field, where it is set; else the widget's
// token where the theme sets it; else [mediumIn].
func widgetFace(own, tok theme.Token[*text.Face], th *theme.Live) *text.Face {
	if own.Key() != "" {
		return faceIn(own, th)
	}
	if f := tok.Get(th); f != nil {
		return f
	}
	return mediumIn(th)
}

// lengthOr is t in th where the theme sets it, and else fallback's value: for a widget's own length that follows a
// shared one until a theme gives it a value of its own.
func lengthOr(t, fallback theme.Token[float32], th *theme.Live) float32 {
	return t.GetOr(th, fallback.Get(th))
}

// edged records r filled with fill and ringed inside its edge with edge, w wide, as CSS's box-shadow: inset 0 0 0 w
// does: one op, its straight edges on whole device pixels at rest.
func edged(p *paint.Painter, r geom.Rect, radius float32, fill, edge color.NRGBA, w float32) {
	op := paint.RRectOp{Rect: r, Radius: radius, Fill: paint.Solid(fill)}
	if edge.A > 0 && w > 0 {
		op.Inset[0] = paint.Shadow{Spread: w, Color: edge}
	}
	p.DrawRRect(op)
}

// shapedText holds a string's shaped form and shapes it again only
// when the string, face or size changes, or the fonts do, so a widget can measure and
// paint its text every frame at no cost.
type shapedText struct {
	face  *text.Face
	s     string
	style text.Style
	run   text.Run
	ok    bool
	from  text.Stamp
}

// capitals holds a text in capitals, as a heading shows it in upper case, made once for each text, never per frame.
type capitals struct {
	from, s string
}

// of returns s in capitals where upper is set, and else s.
func (c *capitals) of(s string, upper bool) string {
	if !upper {
		return s
	}
	if c.from != s || c.s == "" && s != "" {
		c.from, c.s = s, text.Upper(s)
	}
	return c.s
}

// lineStyle is the style a line is shaped in alone: size logical pixels, and track ems after each character. The
// device's scale leaves one shaped line as it is.
func lineStyle(size, track float32) text.Style { return text.Style{Size: size, Tracking: track} }

// shape returns s shaped in face at size logical pixels.
func (l *shapedText) shape(face *text.Face, s string, size float32) text.Run {
	return l.shapeStyle(face, s, text.Style{Size: size})
}

// shapeStyle returns s shaped in face as st sets it: its size, tracking, features and the device's scale.
func (l *shapedText) shapeStyle(face *text.Face, s string, st text.Style) text.Run {
	if l.from.Moved() || !l.ok || l.face != face || l.s != s || l.style != st {
		l.face, l.s, l.style, l.run, l.ok = face, s, st, face.ShapeStyle(s, st), true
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

// fitText holds a shaped string cut to fit a room, as [text.Face.FitStyle] cuts it, and cuts it again only when the
// string, face, style or room changes, or the fonts do. A string that fits costs nothing to check.
type fitText struct {
	face  *text.Face
	s     string
	style text.Style
	room  float32
	run   text.Run
	ok    bool
	from  text.Stamp
}

// fit returns the text l holds, cut to fit in room: l's run itself where it fits.
func (t *fitText) fit(l *shapedText, room float32) text.Run {
	if !l.ok || l.run.Advance <= room {
		return l.run
	}
	if t.from.Moved() || !t.ok || t.face != l.face || t.s != l.s || t.style != l.style || t.room != room {
		t.face, t.s, t.style, t.room, t.ok = l.face, l.s, l.style, room, true
		t.run = l.face.FitStyle(l.s, l.style, room)
	}
	return t.run
}

// noFace is the zero face token, for a widget with no face field of its own.
var noFace theme.Token[*text.Face]

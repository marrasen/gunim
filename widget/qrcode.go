package widget

import (
	"image/color"
	"math"
	"time"

	"rsc.io/qr"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// QRCode tokens.
var (
	// QRSize is a QR code's width and height, its quiet zone included.
	QRSize = theme.Length("qr.size", 176)
	// QRQuiet is the width of the clear margin round the code, in modules. The standard asks for 4.
	QRQuiet = theme.Number("qr.quiet", 4)
	// QRInk colours the dark modules, and QRPaper the light ones and the quiet zone. A camera reads a code dark on
	// light, so both stay so in every theme.
	QRInk   = theme.Color("qr.ink", color.NRGBA{R: 0x10, G: 0x12, B: 0x16, A: 0xff})
	QRPaper = theme.Color("qr.paper", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
	// QRRadius rounds the corners of the paper.
	QRRadius = theme.Length("qr.radius", 6)
)

// QRCode shows a text as a QR code, so a phone's or another computer's camera can take it. It draws the code dark on
// light paper with a quiet zone round it, at error correction level M, each module a whole number of device pixels.
// A text too long for a QR code shows the paper alone, and [QRCode.Err] says why.
// The encoder (rsc.io/qr) always uses mask pattern 0 rather than scoring the eight: the codes are valid and read,
// but give a code room (Size) to spare for a camera.
//
// Once laid out, a new text fades in over the code before it with the theme's [Crossfade] motion. It takes no keys.
type QRCode struct {
	anim.Group
	// Text is what the code holds.
	Text string
	// Label names the code for a screen reader, as "Invite as a QR code". Unset, it reads "QR code".
	Label string
	// Size, when set, is its width and height in place of [QRSize].
	Size theme.Token[float32]

	// coded is the last text encoded, made the grid made and err why it is empty; Err may encode a text before
	// Layout shows it. shown is the text cur shows, and was the code before it while cur fades in.
	coded    string
	done     bool
	made     qrGrid
	err      error
	shown    string
	cur, was qrGrid
	// mix runs from 0, showing was, to 1, showing cur.
	mix   *anim.Float
	moves anim.Moves
	laid  bool
}

// NewQRCode returns a QR code holding text.
func NewQRCode(text string) *QRCode {
	q := &QRCode{Text: text, mix: anim.NewFloat(1)}
	q.Add(q.mix)
	return q
}

// Err says why the code shows nothing: the text is too long for a QR code. It is nil while the code shows.
func (q *QRCode) Err() error {
	q.encode()
	return q.err
}

// qrGrid is a code's modules, row by row, and the rectangles of dark modules that cover them.
type qrGrid struct {
	size  int
	rects []qrRect
}

// qrRect is a block of dark modules, in modules from the code's top left.
type qrRect struct{ x, y, w, h int }

// encode makes the code for Text, once per text, and returns it.
func (q *QRCode) encode() qrGrid {
	if q.done && q.Text == q.coded {
		return q.made
	}
	q.coded, q.done = q.Text, true
	q.made, q.err = qrGrid{}, nil
	if q.Text == "" {
		return q.made
	}
	c, err := qr.Encode(q.Text, qr.M)
	if err != nil {
		q.err = err
		return q.made
	}
	q.made = qrGrid{size: c.Size, rects: qrBlocks(c.Size, c.Black)}
	return q.made
}

// qrBlocks covers the dark modules with rectangles: each run along a row grows down while the rows below hold the
// same run, so a code takes a few hundred quads rather than one for each module.
func qrBlocks(n int, black func(x, y int) bool) []qrRect {
	used := make([]bool, n*n)
	var out []qrRect
	for y := range n {
		for x := 0; x < n; {
			if used[y*n+x] || !black(x, y) {
				x++
				continue
			}
			w := 1
			for x+w < n && !used[y*n+x+w] && black(x+w, y) {
				w++
			}
			h := 1
		grow:
			for y+h < n {
				for i := range w {
					if used[(y+h)*n+x+i] || !black(x+i, y+h) {
						break grow
					}
				}
				// The row below must not run on past either end, or its run would be cut in two.
				if (x > 0 && black(x-1, y+h) && !used[(y+h)*n+x-1]) || (x+w < n && black(x+w, y+h) && !used[(y+h)*n+x+w]) {
					break
				}
				h++
			}
			for j := range h {
				for i := range w {
					used[(y+j)*n+x+i] = true
				}
			}
			out = append(out, qrRect{x, y, w, h})
			x += w
		}
	}
	return out
}

func (q *QRCode) side(th *theme.Live) float32 {
	if q.Size.Key() != "" {
		return q.Size.Get(th)
	}
	return QRSize.Get(th)
}

// Layout implements [gunim.Node].
func (q *QRCode) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	th := f.Theme
	if !q.laid || q.Text != q.shown {
		g := q.encode()
		if q.laid {
			q.was = q.cur
			q.mix.Jump(0)
			q.mix.Animate(1, Crossfade.Get(th))
		}
		q.cur, q.shown = g, q.Text
	}
	q.laid = true
	d := q.side(th)
	return c.Constrain(geom.Sz(d, d))
}

// Step moves the fade, counting the frames the fade moves in for [QRCode.SteadyKey].
func (q *QRCode) Step(dt time.Duration) bool {
	return q.moves.Note(q.Group.Step(dt))
}

type qrKey struct {
	text  string
	moves uint64
	theme *theme.Live
}

// SteadyKey implements [gunim.Steady]: the code is drawn again only as its text, its fade or the theme changes.
func (q *QRCode) SteadyKey(f gunim.Frame) (any, bool) {
	return qrKey{q.Text, q.moves.Count(), f.Theme}, true
}

// Paint implements [gunim.Node].
func (q *QRCode) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	th := f.Theme
	defer p.Still()()
	p.RRect(geom.Rect{Max: box.Point()}, QRRadius.Get(th), paint.Solid(QRPaper.Get(th)))
	ink := QRInk.Get(th)
	t := min(max(q.mix.Value(), 0), 1)
	if q.was.size > 0 && t < 1 {
		q.paintGrid(p, f, box, q.was, paint.Faded(ink, 1-t))
	}
	if q.cur.size > 0 {
		q.paintGrid(p, f, box, q.cur, paint.Faded(ink, t))
	}
	if t >= 1 {
		q.was = qrGrid{}
	}
}

// paintGrid draws g's dark modules in ink, centred in box with the quiet zone round it, each module a whole number of
// device pixels where the box has room for that.
func (q *QRCode) paintGrid(p *paint.Painter, f gunim.Frame, box geom.Size, g qrGrid, ink color.NRGBA) {
	if ink.A == 0 {
		return
	}
	quiet := max(QRQuiet.Get(f.Theme), 0)
	scale := f.Scale
	if scale <= 0 {
		scale = 1
	}
	room := min(box.W, box.H) * scale
	span := float32(g.size) + 2*quiet
	mod := float32(math.Floor(float64(room / span)))
	if mod < 1 {
		mod = room / span
	}
	mod /= scale
	side := mod * float32(g.size)
	x0 := float32(math.Round(float64((box.W-side)/2*scale))) / scale
	y0 := float32(math.Round(float64((box.H-side)/2*scale))) / scale
	fill := paint.Solid(ink)
	for _, r := range g.rects {
		p.RRect(geom.Rc(x0+float32(r.x)*mod, y0+float32(r.y)*mod, float32(r.w)*mod, float32(r.h)*mod), 0, fill)
	}
}

// Access implements [gunim.Accessible]: the code reads as an image named by its Label. With no Label it reads as
// "QR code" with its text as the value; with one, the Label alone, as the text is most often shown beside it and a
// long link read out in full helps nobody.
func (q *QRCode) Access() access.Info {
	if q.Label != "" {
		return access.Info{Role: access.RoleImage, Name: q.Label}
	}
	return access.Info{Role: access.RoleImage, Name: "QR code", Value: q.Text}
}

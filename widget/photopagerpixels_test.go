package widget

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// madeUpPhoto draws a landscape of its own, w by h, different for each i: a sky that fades to the horizon, a sun,
// and two ranges of hills.
func madeUpPhoto(i, w, h int) *image.RGBA {
	skies := [][2]color.NRGBA{
		{{R: 0x2b, G: 0x5d, B: 0x9e, A: 0xff}, {R: 0xf2, G: 0xc0, B: 0x8a, A: 0xff}},
		{{R: 0x1d, G: 0x2b, B: 0x53, A: 0xff}, {R: 0xc8, G: 0x6b, B: 0x85, A: 0xff}},
		{{R: 0x6f, G: 0xa8, B: 0xdc, A: 0xff}, {R: 0xe8, G: 0xf1, B: 0xf8, A: 0xff}},
	}
	hills := [][2]color.NRGBA{
		{{R: 0x4f, G: 0x7a, B: 0x48, A: 0xff}, {R: 0x2c, G: 0x4a, B: 0x2e, A: 0xff}},
		{{R: 0x5b, G: 0x3d, B: 0x5e, A: 0xff}, {R: 0x2e, G: 0x1f, B: 0x3a, A: 0xff}},
		{{R: 0x8c, G: 0x9a, B: 0x5b, A: 0xff}, {R: 0x55, G: 0x6b, B: 0x3a, A: 0xff}},
	}
	sky, hill := skies[i%3], hills[i%3]
	mix := func(a, b color.NRGBA, t float64) color.RGBA {
		m := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t) }
		return color.RGBA{m(a.R, b.R), m(a.G, b.G), m(a.B, b.B), 0xff}
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	sunX, sunY, sunR := float64(w)*(0.25+0.2*float64(i%3)), float64(h)*0.35, float64(h)*0.09
	for y := range h {
		fy := float64(y) / float64(h)
		for x := range w {
			fx := float64(x) / float64(w)
			c := mix(sky[0], sky[1], math.Min(fy/0.65, 1))
			if dx, dy := float64(x)-sunX, float64(y)-sunY; dx*dx+dy*dy < sunR*sunR {
				c = color.RGBA{0xfb, 0xe9, 0xb7, 0xff}
			}
			if fy > 0.55+0.08*math.Sin(fx*5+float64(i)) {
				c = mix(hill[0], sky[1], 0.25)
			}
			if fy > 0.68+0.06*math.Sin(fx*9+float64(i)*2) {
				c = mix(hill[0], hill[1], (fy-0.68)/0.32)
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

// The real renderer draws the pager on its dark ground in every theme: the picture fitted in the middle, the bar
// over a shade, the next sliding in, a picture zoomed in, and the details pulled up.
func TestAPhotoPagerDrawsItsPictures(t *testing.T) {
	pics := make([]*image.RGBA, 3)
	for i := range pics {
		pics[i] = madeUpPhoto(i, 1200, 900)
	}
	for _, c := range shotThemes() {
		t.Run(c.name, func(t *testing.T) {
			imgs := make([]*paint.Image, len(pics))
			for i, pic := range pics {
				imgs[i] = paint.NewImage(pic)
			}
			p := NewPhotoPager(24, func(i int, want image.Point) Photo {
				return Photo{Image: imgs[i%3], Size: image.Pt(6000, 4500), Alt: "A made-up landscape"}
			})
			back := NewIconButton(icon.ArrowLeft, "Back")
			share := NewIconButton(icon.Share2, "Share")
			back.Ink, share.Ink = PhotoInk, PhotoInk
			title := NewLabel("24 December")
			title.Color = PhotoInk
			bar := Row(back, title, share).Grow(title, 1)
			p.SetBar(NewPad(bar), nil)
			when := NewLabel("Thursday 24 December, 14:32")
			size := NewLabel("6000 × 4500 · 27 MP · 8.4 MB")
			size.Size, size.Color = CaptionSize, CaptionInk
			p.SetDetails(NewPad(Column(when, size)), nil)
			box := geom.Sz(412, 915)
			w, ui, run := stageShot(t, p, box, c.th)
			p.SetPage(4, ui.ui)
			run(60)
			img := gunimtest.Pixels(t, w)
			phoneShot(t, "photo-rest-"+c.name+".png", img)
			live := theme.NewLive(c.th)
			if got := img.At(10, int(box.H)-10); !colourNear(got, PhotoGround.Get(live), 6) {
				t.Errorf("the ground below the picture is %v, want black", got)
			}
			fit := p.fit(4)
			src := pics[1].At(600, 300)
			if got := img.At(int(fit.Center().X), int(fit.Min.Y+fit.Size().H/3)); !colourNear(got, src, 24) {
				t.Errorf("the picture's middle is %v, want %v", got, src)
			}

			if c.name == "dark" || c.name == "light" {
				// Half a swipe on.
				p.slide.Jump(-box.W * 0.45)
				run(1)
				phoneShot(t, "photo-swipe-"+c.name+".png", gunimtest.Pixels(t, w))
				p.slide.Jump(0)
				p.zoomTo(2.5, fit.Center().Add(geom.Pt(60, 20)), false, ui.ui)
				run(30)
				phoneShot(t, "photo-zoom-"+c.name+".png", gunimtest.Pixels(t, w))
				p.zoomTo(1, fit.Center(), false, ui.ui)
				p.drop.Jump(160)
				run(1)
				phoneShot(t, "photo-dismiss-"+c.name+".png", gunimtest.Pixels(t, w))
				p.drop.Jump(0)
			}
			p.details.Animate(1, Settle.Get(live))
			run(60)
			img = gunimtest.Pixels(t, w)
			phoneShot(t, "photo-details-"+c.name+".png", img)
			if got := img.At(int(box.W/2), int(box.H)-6); !colourNear(got, colorOr(SheetFill, DialogFill, live), 6) {
				t.Errorf("the details stand on %v, want the sheet's fill", got)
			}
		})
	}
}

// layered lays each of its children over the whole of its box, the last on top.
type layered struct{ kids []gunim.Node }

func (l *layered) Children() []gunim.Node { return l.kids }

func (l *layered) Layout(c gunim.Constraints, _ gunim.Frame, kids gunim.Children) geom.Size {
	for _, n := range l.kids {
		k := kids.Of(n)
		k.Layout(gunim.Tight(c.Max))
		k.Place(geom.Point{})
	}
	return c.Max
}

func (l *layered) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	for _, n := range l.kids {
		kids.Of(n).Paint(p)
	}
}

// The real renderer draws a pager opened from a grid's tile half way on its way from it: the picture between the
// tile and its place, the ground half faded in over the grid.
func TestAPhotoPagerGrowsFromItsTile(t *testing.T) {
	for _, c := range shotThemes()[:2] {
		t.Run(c.name, func(t *testing.T) {
			g := NewTileGrid(geom.Sz(128, 128))
			g.Tile = func(i int) gunim.Node { return &photo{i} }
			g.SetLen(40, nil)
			pic := paint.NewImage(madeUpPhoto(0, 800, 800))
			p := NewPhotoPager(40, func(int, image.Point) Photo { return Photo{Image: pic, Size: image.Pt(800, 800)} })
			p.SetPage(4, nil)
			w, ui, run := stageShot(t, &layered{kids: []gunim.Node{g, p}}, geom.Sz(412, 915), c.th)
			p.Arrive(g.TileRect(4), ui.ui)
			run(1)
			p.come.Jump(0.5)
			run(1)
			img := gunimtest.Pixels(t, w)
			phoneShot(t, "photo-arrive-"+c.name+".png", img)
			mid := lerpRect(g.TileRect(4), p.fit(4), 0.5)
			if r := p.paintedAt(); abs32(r.Min.X-mid.Min.X) > 0.5 || abs32(r.Size().W-mid.Size().W) > 0.5 {
				t.Fatalf("half way, the picture stands at %v, want %v", r, mid)
			}
		})
	}
}

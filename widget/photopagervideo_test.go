package widget

import (
	"image"
	"image/color"
	"slices"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

type videoPlayed struct{ I int }

// videoStage is a pager of five items, the third a video with a still, in a frame 400 by 560.
func videoStage(t *testing.T) (p *PhotoPager, w *gunim.Window, run func(int)) {
	t.Helper()
	still := paint.NewImage(madeUpPhoto(1, 640, 360))
	p = NewPhotoPager(5, func(i int, _ image.Point) Photo {
		if i == 2 {
			return Photo{Thumb: still, Size: image.Pt(1920, 1080), Alt: "A made-up film", Video: true}
		}
		return Photo{Image: still, Alt: "A made-up landscape"}
	})
	p.OnPlay = func(i int, _ *gunim.UI) gunim.Intent { return videoPlayed{i} }
	w, run = stage(t, &frame{child: p, size: geom.Sz(400, 560)})
	run(2)
	do(t, w, func(u *gunim.UI) { u.Focus(p); p.SetPage(2, u) })
	run(60)
	return p, w, run
}

// playCount counts the plays of video 2 the window sent; sent takes them out, so it keeps the count.
type playCount struct {
	w *gunim.Window
	n int
}

func (c *playCount) now() int {
	for _, in := range sent(c.w) {
		if in == gunim.Intent(videoPlayed{2}) {
			c.n++
		}
	}
	return c.n
}

// A video shows its still with a play mark: a tap on the mark plays it, a tap beside it shows or hides the bar as on
// a picture, and Enter plays it too. It doesn't zoom, and a screen reader hears the mark as a button that plays it.
func TestAVideoPlaysFromItsMark(t *testing.T) {
	p, w, run := videoStage(t)
	played := &playCount{w: w}
	plays := func(*gunim.Window) int { return played.now() }
	mid := p.fit(2).Center()
	// Each tap a second after the one before, so none is taken for the second of a double tap.
	at0 := time.Now()
	taps := 0
	tap := func(at geom.Point) {
		taps++
		when := at0.Add(time.Duration(taps) * time.Second)
		w.Input(input.PointerDown{Pos: at, Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: when})
		run(1)
		w.Input(input.PointerUp{Pos: at, Button: input.ButtonPrimary, Touch: true, Time: when.Add(50 * time.Millisecond)})
		run(30)
	}
	chrome := p.chrome.Target()
	tap(mid)
	if plays(w) != 1 || p.chrome.Target() != chrome {
		t.Fatalf("a tap on the mark played %d times, the bar went to %v", plays(w), p.chrome.Target())
	}
	tap(geom.Pt(40, mid.Y))
	if plays(w) != 1 || p.chrome.Target() == chrome {
		t.Fatalf("a tap beside the mark: %d plays, the bar from %v to %v", plays(w), chrome, p.chrome.Target())
	}
	w.Input(input.KeyPress{Key: input.KeyEnter, Time: time.Now()})
	run(1)
	if plays(w) != 2 {
		t.Fatal("Enter didn't play the video")
	}
	w.Input(input.KeyPress{Key: input.KeyEqual, Time: time.Now()})
	run(60)
	if p.Zoom() != 1 {
		t.Fatalf("+ zoomed a video to %.2f", p.Zoom())
	}
	info := p.Access()
	if len(info.Parts) < 2 || info.Parts[1].Name != "Play video" || !slices.Contains(info.Parts[1].Actions, access.ActionPress) {
		t.Fatalf("a screen reader hears %+v", info.Parts)
	}
	do(t, w, func(u *gunim.UI) { p.AccessAct(access.Request{Action: access.ActionPress, Part: 1}, u) })
	run(1)
	if plays(w) != 3 {
		t.Fatal("the screen reader's action didn't play the video")
	}
	// A picture has no mark: Enter does nothing, and a tap in its middle shows or hides the bar.
	do(t, w, func(u *gunim.UI) { p.SetPage(3, u) })
	run(60)
	w.Input(input.KeyPress{Key: input.KeyEnter, Time: time.Now()})
	chrome = p.chrome.Target()
	tap(p.fit(3).Center())
	if plays(w) != 3 || p.chrome.Target() == chrome {
		t.Fatal("a picture played, or its tap left the bar as it was")
	}
}

// The play mark is a dark circle with a light triangle over the video's still, in every theme.
func TestAVideoDrawsItsPlayMark(t *testing.T) {
	still := madeUpPhoto(0, 1280, 720)
	for _, c := range shotThemes() {
		t.Run(c.name, func(t *testing.T) {
			img := paint.NewImage(still)
			p := NewPhotoPager(3, func(i int, _ image.Point) Photo {
				return Photo{Thumb: img, Size: image.Pt(1920, 1080), Alt: "A made-up film", Video: i == 1}
			})
			p.OnPlay = func(int, *gunim.UI) gunim.Intent { return nil }
			box := geom.Sz(412, 915)
			w, ui, run := stageShot(t, p, box, c.th)
			p.SetPage(1, ui.ui)
			run(60)
			shot := gunimtest.Pixels(t, w)
			phoneShot(t, "photo-video-"+c.name+".png", shot)
			live := theme.NewLive(c.th)
			mid := p.fit(1).Center()
			m := playMark(mid, live)
			ink := PhotoInk.Get(live)
			if got := shot.At(int(mid.X), int(mid.Y)); !colourNear(got, ink, 40) {
				t.Errorf("the triangle's middle is %v, want the ink %v", got, ink)
			}
			ring := shot.At(int(m.Min.X+6), int(mid.Y))
			beside := shot.At(int(m.Min.X-12), int(mid.Y))
			if lightOf(ring) >= lightOf(beside) {
				t.Errorf("the circle's edge is %v, not darker than the still beside it, %v", ring, beside)
			}
		})
	}
}

// lightOf is how light c is, from 0 to 255.
func lightOf(c color.Color) int {
	r, g, b, _ := c.RGBA()
	return int((299*r + 587*g + 114*b) / 1000 >> 8)
}

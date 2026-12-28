package widget

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// The tokens of a [PhotoPager].
var (
	// PhotoGround is the ground the pictures stand on, PhotoLoading the box a picture on its way stands in, and
	// PhotoInk the words and the icon of a picture that failed. They are dark in every theme, as a photo viewer's are.
	PhotoGround  = theme.Color("photo.ground", color.NRGBA{A: 0xff})
	PhotoLoading = theme.Color("photo.loading", color.NRGBA{R: 0x26, G: 0x28, B: 0x2d, A: 0xff})
	PhotoInk     = theme.Foreground("photo.ink", color.NRGBA{R: 0xd8, G: 0xdb, B: 0xe0, A: 0xff})
	// PhotoShade is the shade behind the bar at its top, fading to nothing below it, so its icons read over a
	// bright picture.
	PhotoShade = theme.Color("photo.shade", color.NRGBA{A: 0x8c})
	// PhotoGap is the room between one picture and the next as they slide.
	PhotoGap = theme.Length("photo.gap", 16)
	// PhotoZoomMax is how far a picture zooms in, from its size fitted to the view, and PhotoZoomTap how far a
	// double tap zooms it.
	PhotoZoomMax = theme.Number("photo.zoom.max", 5)
	PhotoZoomTap = theme.Number("photo.zoom.tap", 2.5)
	// PhotoDismiss is how far a picture is dragged down before it closes the pager as it is let go, and
	// PhotoDetailsMax the most of the view's height the details take.
	PhotoDismiss    = theme.Length("photo.dismiss", 120)
	PhotoDetailsMax = theme.Number("photo.details.max", 0.6)
	// PhotoBackFollow is how much smaller, as a share of its size, the picture shown grows as a phone's back gesture
	// goes, before the Back closes the pager from there.
	PhotoBackFollow = theme.Number("photo.back.follow", 0.1)
	// PhotoOf is what a screen reader hears of the picture shown, with its place and the count; PhotoPrevious and
	// PhotoNext name the actions that go to the picture before and after.
	PhotoOf       = theme.Choice("photo.of", "Photo %d of %d")
	PhotoPrevious = theme.Choice("photo.previous", "Previous photo")
	PhotoNext     = theme.Choice("photo.next", "Next photo")
	// PhotoPlay names a video's play mark for a screen reader.
	PhotoPlay = theme.Choice("photo.play", "Play video")
	// PhotoPlaySize is the width of a video's play mark, the circle round it.
	PhotoPlaySize = theme.Length("photo.play.size", 72)
)

// A Photo is one picture of a [PhotoPager], as the program has it now.
type Photo struct {
	// Image is the picture decoded, nil while it is on its way. Asked for again at another size, a Photo with no
	// Image keeps the one the pager shows until the new one comes with Refresh. Thumb, when set, is a small one shown
	// meanwhile, such as the tile's the pager opened from.
	Image, Thumb *paint.Image
	// Size is the picture's own size in pixels, which the program knows before it decodes it, from its header. The
	// pager lays the picture out by it, and zooms in as far as it allows. Zero takes Image's size, or Thumb's.
	Size image.Point
	// Alt says what the picture shows, for a screen reader.
	Alt string
	// Failed, when set, says why the picture can't be shown; the pager shows it in its place.
	Failed string
	// Video says the item is a video: the pager shows its Image or Thumb where it has one, a still of it, and a play
	// mark in a circle over it, which OnPlay hears pressed. A video doesn't zoom.
	Video bool
}

// PhotoPager shows pictures one at a time over the whole view, as a phone's photo viewer does.
//
// The program decodes and the pager shows. It asks for the picture it shows and those either side with photo(i,
// want), where want is the box of pixels worth decoding the picture to fit inside, keeping its shape, for how large it
// stands (the view's own box, until Photo.Size tells its shape), and keeps only
// those three, so a folder of pictures of 50 megapixels costs the memory of three pictures the size of the screen. A
// picture still on its way shows its Thumb, or a box; the program calls Refresh as it comes. A picture zoomed in past
// what was decoded is asked for again, larger, up to MaxPixels.
//
// A swipe goes to the next picture, a pinch or a double tap zooms, a drag moves a picture zoomed in, and on past its
// edge, in the same drag, goes on to the next. A drag down closes the pager, with OnDismiss, and a drag up pulls up
// the details. A tap
// shows and hides Bar, the bar over the top. With the mouse, a drag does the same, and Ctrl with the wheel zooms.
// Left and Right go to the picture before and after, + and − zoom, Up and Down show and hide the details, and Escape
// and Back zoom out first, then put the details away, then close; with nothing of those to do, and no OnDismiss, they
// pass on. Pictures slide on [Settle] and zoom on [Quick].
//
// The pager knows its pictures by place, or by Key where it is set. A program that deletes or inserts pictures calls
// SetLen: with Key, the picture shown stays shown wherever it moved; without, the program puts it back with SetPage.
type PhotoPager struct {
	anim.Group

	// The On callbacks run on the UI goroutine; a non-nil result is sent as the pager's intent.
	//
	// OnPage reports the picture shown, as the user moves to another.
	OnPage func(i int, u *gunim.UI) gunim.Intent
	// OnView reports the pictures the pager keeps, when they change: from first, count of them. The program may let
	// go of the others.
	OnView func(first, count int, u *gunim.UI) gunim.Intent
	// OnDismiss reports that the user closed the pager: by a drag down, Escape or Back. The program takes the pager
	// away, and it leaves to Home's place, or fades.
	OnDismiss func(u *gunim.UI) gunim.Intent
	// OnPlay reports that the user pressed the play mark of video i: by a tap on it, Enter or Space, or a screen
	// reader's action. The program plays it, as in another app.
	OnPlay func(i int, u *gunim.UI) gunim.Intent
	// Home, when set, says where picture i's tile stands, in the pager's space, for the picture to shrink back to as
	// the pager leaves.
	Home func(i int) (geom.Rect, bool)
	// MaxPixels is the most pixels each way a picture is asked for, however far it zooms. Zero is 4096, within what
	// every phone's GPU takes.
	MaxPixels int
	// Key, when set, names picture i, as a list's keys name its rows. SetLen then keeps the picture shown, and those
	// kept, by their keys, wherever a delete or an insert moved them.
	Key func(i int) Key

	n     int
	photo func(i int, want image.Point) Photo
	bar   gunim.Node
	info  gunim.Node
	fail  *Label

	// at is the picture shown, and kept the pictures kept, by their place. viewed is what OnView last reported.
	at     int
	kept   map[int]*keptPhoto
	viewed [2]int
	// slide is how far the strip of pictures stands from the one shown, in pixels; drop how far the picture shown
	// is dragged down; details how far the details are up, from 0 to 1; chrome how far the bar shows; and come
	// how far the pager has arrived, from Arrive, and is left, as it leaves.
	slide, drop, details, chrome, come *anim.Float
	// backAt is how far a phone's back gesture has taken the pager, from 0 to 1, while following says one goes, and
	// waits counts the Backs it ended in, so only the last one's wait brings the picture back.
	backAt    *anim.Float
	following bool
	waits     int
	// zoom and pan are the zoom of picture zoomAt, from 1 fitted, and how far it is moved from the middle.
	zoom, panX, panY *anim.Float
	zoomAt           int
	// from is where the picture arrives from, from Arrive, and leaving says it is leaving, from where it stood,
	// gone, to home, or fading where homed is false.
	from          geom.Rect
	arriving      bool
	leaving       bool
	gone, homeAt  geom.Rect
	homed         bool
	drag          photoDrag
	pinching      bool
	box           geom.Size
	scale         float32
	th            *theme.Live
	barH, detailH float32
	laid, keyed   bool
	// place is where the pager stood in its window, so its ground runs on under the phone's bars, as a [Surface]
	// keeps it clear of them.
	place windowPlace
	ring  *anim.Float
}

// keptPhoto is a picture the pager keeps, how many pixels it was asked for at, and its key, from Key.
type keptPhoto struct {
	Photo
	want image.Point
	key  Key
}

// photoDrag is a press on the pager, which a drag past the slop makes a swipe, a pan, a drag down or a drag up.
type photoDrag struct {
	on    bool
	mode  photoMode
	start geom.Point
	at    geom.Point
	when  time.Time
	vel   geom.Point
	from  float32
	// swipeX is where the finger stood across as the drag began to swipe: at the start, or where a pan reached
	// the picture's edge.
	swipeX   float32
	panFrom  geom.Point
	clicks   int
	chromeTo float32
}

// photoMode is what a drag on the pager does.
type photoMode uint8

const (
	photoUndecided photoMode = iota
	photoSwipe
	photoPan
	photoDown
	photoUp
)

// photoSlop is how far a press moves before it chooses what it drags.
const photoSlop = 8

// photoStill is how long a finger held still before it lifts leaves no speed to fling with.
const photoStill = 100 * time.Millisecond

// NewPhotoPager returns a pager of n pictures, which asks photo for each it shows, starting at the first.
func NewPhotoPager(n int, photo func(i int, want image.Point) Photo) *PhotoPager {
	p := &PhotoPager{n: max(n, 0), photo: photo, kept: map[int]*keptPhoto{}, viewed: [2]int{-1, -1},
		slide: anim.NewFloat(0), drop: anim.NewFloat(0), details: anim.NewFloat(0), chrome: anim.NewFloat(1),
		come: anim.NewFloat(1), zoom: anim.NewFloat(1), panX: anim.NewFloat(0), panY: anim.NewFloat(0),
		ring: anim.NewFloat(0), backAt: anim.NewFloat(0), fail: NewLabel("")}
	p.fail.Color = PhotoInk
	p.Add(p.slide, p.drop, p.details, p.chrome, p.come, p.zoom, p.panX, p.panY, p.ring, p.backAt)
	return p
}

// SetBar sets the bar shown over the top of the pictures, such as a top bar with Back and Share, or nil for none.
// It stands on the dark ground and the pictures in every theme, over a shade: give its words and icons [PhotoInk],
// as a button's Ink and a label's Color. u may be nil before the pager is mounted.
func (p *PhotoPager) SetBar(n gunim.Node, u *gunim.UI) { p.bar = p.swapChild(p.bar, n, u) }

// SetDetails sets what a drag up pulls up from the bottom, such as the picture's date, place and size, or nil for
// none. u may be nil before the pager is mounted.
func (p *PhotoPager) SetDetails(n gunim.Node, u *gunim.UI) { p.info = p.swapChild(p.info, n, u) }

// swapChild puts n in the place of was, in the tree too where the pager is mounted, and returns it.
func (p *PhotoPager) swapChild(was, n gunim.Node, u *gunim.UI) gunim.Node {
	if was == n {
		return n
	}
	if was != nil && u != nil {
		u.Remove(was)
	}
	if n != nil && u != nil {
		u.Insert(p, n)
	}
	u.Invalidate()
	return n
}

// Children implements [gunim.Composite].
func (p *PhotoPager) Children() []gunim.Node {
	out := []gunim.Node{p.fail}
	if p.info != nil {
		out = append(out, p.info)
	}
	if p.bar != nil {
		out = append(out, p.bar)
	}
	return out
}

// Len returns how many pictures the pager holds.
func (p *PhotoPager) Len() int { return p.n }

// SetLen makes the pager hold n pictures, as the program deleted or inserted some, and sends no intent. With Key,
// the picture shown stays shown wherever it moved, or the one in its place where it is gone, and the pictures kept
// that are still about it stay kept. Without Key the pager asks again for all three, at the place it shows. A picture
// shown that is no longer the same one is shown fitted. u may be nil.
func (p *PhotoPager) SetLen(n int, u *gunim.UI) {
	old := p.kept
	shown := old[p.at]
	p.n = max(n, 0)
	p.kept = map[int]*keptPhoto{}
	at, same := min(p.at, max(p.n-1, 0)), false
	if p.Key != nil && shown != nil {
		if j := p.findKey(shown.key, p.at); j >= 0 {
			at, same = j, true
		}
		for _, k := range old {
			for j := max(at-1, 0); j <= min(at+1, p.n-1); j++ {
				if p.kept[j] == nil && p.Key(j) == k.key {
					p.kept[j] = k
					break
				}
			}
		}
	}
	if !same {
		p.zoom.Jump(1)
		p.panX.Jump(0)
		p.panY.Jump(0)
	}
	p.at, p.zoomAt = at, at
	p.viewed = [2]int{-1, -1}
	u.Invalidate()
}

// findKey returns the place of the picture keyed key, looking out from near, or -1.
func (p *PhotoPager) findKey(key Key, near int) int {
	for d := 0; d <= p.n; d++ {
		if i := near - d; i >= 0 && i < p.n && p.Key(i) == key {
			return i
		}
		if i := near + d; d > 0 && i < p.n && p.Key(i) == key {
			return i
		}
		if near-d < 0 && near+d >= p.n {
			break
		}
	}
	return -1
}

// Page returns the picture shown.
func (p *PhotoPager) Page() int { return p.at }

// SetPage shows picture i, and sends no intent. Once laid out, the pictures slide there from the one shown; before,
// it is there at once. u may be nil.
func (p *PhotoPager) SetPage(i int, u *gunim.UI) {
	i = min(max(i, 0), max(p.n-1, 0))
	if i == p.at {
		return
	}
	p.goTo(i, false, u)
}

// Refresh asks again for picture i, as the program has decoded it or it failed. u may be nil.
func (p *PhotoPager) Refresh(i int, u *gunim.UI) {
	k, ok := p.kept[i]
	if !ok || p.photo == nil {
		return
	}
	k.take(p.photo(i, k.want))
	u.Invalidate()
}

// take takes ph as the picture kept, keeping the one decoded before where ph has none yet, as when it was asked
// for again at another size, and the thumb likewise.
func (k *keptPhoto) take(ph Photo) {
	if ph.Failed == "" {
		if ph.Image == nil {
			ph.Image = k.Image
		}
		if ph.Thumb == nil {
			ph.Thumb = k.Thumb
		}
	}
	k.Photo = ph
}

// Zoom returns how far the picture shown is zoomed, 1 fitted to the view.
func (p *PhotoPager) Zoom() float32 {
	if p.zoomAt != p.at {
		return 1
	}
	return p.zoom.Target()
}

// Arrive has the picture shown grow from from, in the pager's space, as from the tile it was opened from, as the
// ground fades in under it. Where from has another shape than the picture, as a square tile, the picture starts cut to
// it, as a tile cuts it, and opens out as it grows. Call it as the pager is put up.
func (p *PhotoPager) Arrive(from geom.Rect, u *gunim.UI) {
	p.from, p.arriving = from, true
	p.come.Jump(0)
	p.come.Animate(1, Settle.Get(u.Theme()))
	u.Invalidate()
}

// goTo shows picture i, sliding the strip from where it stands; user says the user moved there, which OnPage hears.
func (p *PhotoPager) goTo(i int, user bool, u *gunim.UI) {
	if i == p.at || i < 0 || i >= p.n {
		return
	}
	step := p.box.W + p.gap()
	if p.laid {
		anim.Shift(p.slide, float32(i-p.at)*step)
		p.slide.Animate(0, Settle.Get(u.Theme()))
	}
	p.at = i
	if p.zoomAt != i {
		p.zoom.Animate(1, Quick.Get(u.Theme()))
		p.panX.Animate(0, Quick.Get(u.Theme()))
		p.panY.Animate(0, Quick.Get(u.Theme()))
	}
	if user {
		act(u, p, gunim.CueSelect, p.OnPage, i)
	}
	u.Invalidate()
}

// gap is the room between pictures.
func (p *PhotoPager) gap() float32 {
	if p.th == nil {
		return 16
	}
	return PhotoGap.Get(p.th)
}

// sizeOf returns picture i's own size, from what the pager knows of it, or the view's where it knows nothing.
func (p *PhotoPager) sizeOf(i int) geom.Size {
	if k, ok := p.kept[i]; ok {
		switch {
		case k.Size.X > 0 && k.Size.Y > 0:
			return geom.Sz(float32(k.Size.X), float32(k.Size.Y))
		case k.Image != nil:
			w, h := k.Image.Size()
			return geom.Sz(float32(w), float32(h))
		case k.Thumb != nil:
			w, h := k.Thumb.Size()
			return geom.Sz(float32(w), float32(h))
		}
	}
	return p.room().Size()
}

// room is where the pictures fit: the view above the details as far as they are up.
func (p *PhotoPager) room() geom.Rect {
	return geom.Rc(0, 0, p.box.W, max(p.box.H-p.detailH*clamp01(p.details.Value()), 1))
}

// fit returns where picture i stands fitted, whole, in the middle of the room.
func (p *PhotoPager) fit(i int) geom.Rect {
	room := p.room()
	s := p.sizeOf(i)
	if s.W <= 0 || s.H <= 0 {
		return room
	}
	k := min(room.Size().W/s.W, room.Size().H/s.H)
	w, h := s.W*k, s.H*k
	return geom.Rc(room.Min.X+(room.Size().W-w)/2, room.Min.Y+(room.Size().H-h)/2, w, h)
}

// zoomRect returns where the picture shown stands at zoom z and pan, from its fitted place.
func zoomRect(fit geom.Rect, z float32, pan geom.Point) geom.Rect {
	c := fit.Center()
	w, h := fit.Size().W*z, fit.Size().H*z
	return geom.Rc(c.X-w/2+pan.X, c.Y-h/2+pan.Y, w, h)
}

// panLimit is how far a picture fitted at fit and zoomed by z may move from the middle each way, staying over the
// view where it is larger than it.
func (p *PhotoPager) panLimit(fit geom.Rect, z float32) geom.Point {
	room := p.room()
	return geom.Pt(max(0, (fit.Size().W*z-room.Size().W)/2), max(0, (fit.Size().H*z-room.Size().H)/2))
}

// zoomMax is how far the picture shown zooms in: PhotoZoomMax, and never less than fitted.
func (p *PhotoPager) zoomMax() float32 {
	if p.video(p.at) {
		return 1
	}
	most := float32(5)
	if p.th != nil {
		most = PhotoZoomMax.Get(p.th)
	}
	return max(most, 1)
}

// zoomTo zooms the picture shown to z, about at in the view, keeping what is there under it, held to its limits;
// glide says it springs there.
func (p *PhotoPager) zoomTo(z float32, at geom.Point, glide bool, u *gunim.UI) {
	fit := p.fit(p.at)
	if p.zoomAt != p.at {
		p.zoomAt = p.at
		p.zoom.Jump(1)
		p.panX.Jump(0)
		p.panY.Jump(0)
	}
	z0 := p.zoom.Target()
	pan := geom.Pt(p.panX.Target(), p.panY.Target())
	c := fit.Center()
	q := at.Sub(c).Sub(pan).Mul(1 / z0)
	z = min(max(z, 1), p.zoomMax())
	pan = at.Sub(c).Sub(q.Mul(z))
	lim := p.panLimit(fit, z)
	pan = geom.Pt(min(max(pan.X, -lim.X), lim.X), min(max(pan.Y, -lim.Y), lim.Y))
	if glide {
		m := Quick.Get(u.Theme())
		p.zoom.Animate(z, m)
		p.panX.Animate(pan.X, m)
		p.panY.Animate(pan.Y, m)
	} else {
		p.zoom.Jump(z)
		p.panX.Jump(pan.X)
		p.panY.Jump(pan.Y)
	}
	u.Invalidate()
}

// Focusable implements [gunim.Focusable].
func (p *PhotoPager) Focusable() bool { return p.n > 0 }

// DragsTouch implements [gunim.TouchDragger]: a finger drags the pictures, as the mouse does.
func (p *PhotoPager) DragsTouch() bool { return true }

// ZoomsWithPinch implements [gunim.PinchZoomer].
func (p *PhotoPager) ZoomsWithPinch() bool { return p.n > 0 }

// ZoomsWithWheel implements [gunim.WheelZoomer]: Ctrl with the wheel zooms the picture, not the window.
func (p *PhotoPager) ZoomsWithWheel() bool { return p.n > 0 }

// TakesEscape implements [gunim.EscapeTaker]: Escape zooms out, and then closes.
func (p *PhotoPager) TakesEscape(*gunim.UI) bool { return p.backs() }

// TakesBack implements [gunim.BackTaker]: Back zooms out, and then closes, with the keyboard anywhere.
func (p *PhotoPager) TakesBack() bool { return p.backs() }

// backs reports whether Back and Escape have something to do: zoom out, put the details away, or close the pager
// with OnDismiss, as they do with no pictures left too.
func (p *PhotoPager) backs() bool {
	return !p.leaving && (p.n > 0 && p.Zoom() > 1.01 || p.details.Target() > 0 || p.OnDismiss != nil)
}

// back zooms out, hides the details, or closes, for Escape and Back.
func (p *PhotoPager) back(u *gunim.UI) bool {
	switch {
	case p.n > 0 && p.Zoom() > 1.01:
		p.zoomTo(1, p.fit(p.at).Center(), true, u)
	case p.details.Target() > 0:
		p.details.Animate(0, Settle.Get(u.Theme()))
	case p.OnDismiss != nil:
		p.dismiss(u)
	default:
		return false
	}
	u.Invalidate()
	return true
}

// backWhenEmpty handles Back and Escape for a pager with no pictures, which takes nothing else.
func (p *PhotoPager) backWhenEmpty(e input.Event, u *gunim.UI) bool {
	switch e := e.(type) {
	case input.HistoryStep:
		return !e.Forward && p.back(u)
	case input.KeyPress:
		return e.Key == input.KeyEscape && e.Mods == 0 && p.back(u)
	}
	return false
}

// dismiss closes the pager for the user, with OnDismiss. A picture a back gesture shrank waits there for the pager to
// leave, from where it stands, and grows back where it doesn't in a while, as where the program kept it open.
func (p *PhotoPager) dismiss(u *gunim.UI) {
	if p.following || p.backAt.Value() > 0 {
		p.following = false
		p.waits++
		n := p.waits
		u.After(photoBackWait, func(u *gunim.UI) {
			if n == p.waits && !p.leaving {
				p.backAt.Animate(0, Settle.Get(u.Theme()))
				u.Invalidate()
			}
		})
	}
	act0(u, p, gunim.CueClose, p.OnDismiss)
}

// photoBackWait is how long a picture a back gesture shrank waits for the pager to leave.
const photoBackWait = 600 * time.Millisecond

// followBack shrinks the picture a little as a phone's back gesture goes, and grows it back where it is called off,
// and reports whether it follows it. It follows only where the Back closes the pager: not where it zooms out or puts
// the details away.
func (p *PhotoPager) followBack(e input.BackGesture, u *gunim.UI) bool {
	switch e.Phase {
	case input.BackStarted:
		if p.leaving || p.OnDismiss == nil || p.drag.on || !p.laid || p.n > 0 && p.Zoom() > 1.01 || p.details.Target() > 0 {
			return false
		}
		p.following = true
	case input.BackMoved:
		if !p.following {
			return false
		}
	case input.BackCancelled:
		if p.following {
			p.following = false
			p.backAt.Animate(0, Settle.Get(u.Theme()))
			u.Invalidate()
		}
		return true
	}
	p.backAt.Jump(clamp01(e.Progress))
	u.Invalidate()
	return true
}

// Handle implements [gunim.Handler].
func (p *PhotoPager) Handle(e input.Event, u *gunim.UI) bool {
	if p.leaving {
		return false
	}
	if e, ok := e.(input.BackGesture); ok {
		return p.followBack(e, u)
	}
	if p.n == 0 {
		// With no pictures left, Back and Escape still close the pager.
		return p.backWhenEmpty(e, u)
	}
	th := u.Theme()
	switch e := e.(type) {
	case input.HistoryStep:
		if e.Forward || !p.back(u) {
			return false
		}
	case input.FocusRing:
		p.ring.Animate(ringTo(e), RingFade.Get(th))
	case input.KeyPress:
		return p.key(e, u)
	case input.PointerDown:
		if e.Button != input.ButtonPrimary {
			return false
		}
		p.press(e, u)
	case input.PointerMove:
		if !p.drag.on {
			return false
		}
		p.move(e)
	case input.PointerUp:
		if !p.drag.on || e.Button != input.ButtonPrimary {
			return false
		}
		p.release(e, u)
	case input.Pinch:
		p.pinch(e, u)
	case input.Scroll:
		if e.Mods.Has(input.ModControl) {
			p.zoomTo(p.Zoom()*float32(math.Pow(1.25, float64(e.Turns().Y))), e.Pos, true, u)
			return true
		}
		if p.Zoom() <= 1.01 || e.Touch {
			return false
		}
		p.panBy(e.Delta, u)
	default:
		return false
	}
	u.Invalidate()
	return true
}

// key works the keys: Left and Right go to the picture before and after, + and − zoom, Up and Down show and hide
// the details, and Escape zooms out and then closes.
func (p *PhotoPager) key(e input.KeyPress, u *gunim.UI) bool {
	if e.Mods.Has(input.ModControl) || e.Mods.Has(input.ModAlt) {
		return false
	}
	mid := p.fit(p.at).Center()
	switch e.Key {
	case input.KeyLeft:
		p.goTo(p.at-1, true, u)
	case input.KeyRight:
		p.goTo(p.at+1, true, u)
	case input.KeyEqual, input.KeyKPAdd:
		p.zoomTo(p.Zoom()*1.5, mid, true, u)
	case input.KeyMinus, input.KeyKPSubtract:
		p.zoomTo(p.Zoom()/1.5, mid, true, u)
	case input.KeyUp:
		if p.info == nil {
			return false
		}
		p.details.Animate(1, Settle.Get(u.Theme()))
	case input.KeyDown:
		if p.details.Target() <= 0 {
			return false
		}
		p.details.Animate(0, Settle.Get(u.Theme()))
	case input.KeyEscape:
		if e.Mods != 0 || !p.back(u) {
			return false
		}
	case input.KeyEnter, input.KeyKPEnter, input.KeySpace:
		if e.Mods != 0 || !p.video(p.at) || p.OnPlay == nil {
			return false
		}
		p.play(u)
	default:
		return false
	}
	p.keyed = true
	u.Invalidate()
	return true
}

// press starts a drag, or zooms for a double tap.
func (p *PhotoPager) press(e input.PointerDown, u *gunim.UI) {
	if p.overDetails(e.Pos) || p.overBar(e.Pos) {
		return
	}
	p.keyed = false
	p.drag = photoDrag{on: true, start: e.Pos, at: e.Pos, when: e.Time, clicks: e.Clicks}
	if e.Clicks == 2 {
		// The first tap of the two showed or hid the bar: it goes back as it was, and the picture zooms.
		p.chrome.Animate(1-p.chrome.Target(), Quick.Get(u.Theme()))
		if p.Zoom() > 1.01 {
			p.zoomTo(1, e.Pos, true, u)
		} else {
			p.zoomTo(PhotoZoomTap.Get(u.Theme()), e.Pos, true, u)
		}
		p.drag.mode = photoPan
		p.drag.panFrom = geom.Pt(p.panX.Target(), p.panY.Target())
	}
}

// overDetails and overBar report whether p is over the details or the bar, which take their own presses.
func (p *PhotoPager) overDetails(at geom.Point) bool {
	return p.info != nil && p.details.Value() > 0.01 && at.Y >= p.box.H-p.detailH*clamp01(p.details.Value())
}

func (p *PhotoPager) overBar(at geom.Point) bool {
	return p.bar != nil && p.chrome.Value() > 0.5 && at.Y < p.barH
}

// move follows a drag: past the slop it chooses what it does, and then does it.
func (p *PhotoPager) move(e input.PointerMove) {
	d := &p.drag
	if dt := e.Time.Sub(d.when); dt > 0 {
		v := e.Pos.Sub(d.at).Mul(float32(1 / dt.Seconds()))
		d.vel = d.vel.Mul(0.4).Add(v.Mul(0.6))
	}
	d.at, d.when = e.Pos, e.Time
	off := e.Pos.Sub(d.start)
	if d.mode == photoUndecided {
		if off.X*off.X+off.Y*off.Y < photoSlop*photoSlop {
			return
		}
		d.mode = p.choose(off)
		d.from, d.swipeX = p.slide.Value(), d.start.X
		d.panFrom = geom.Pt(p.panX.Value(), p.panY.Value())
		d.chromeTo = p.details.Value()
	}
	switch d.mode {
	case photoSwipe:
		x := d.from + off.X
		// Past the first and the last picture the strip gives way slowly.
		if p.at == 0 && x > 0 || p.at == p.n-1 && x < 0 {
			x = d.from + off.X/3
		}
		p.slide.Jump(x)
	case photoPan:
		p.zoomAt = p.at
		fit := p.fit(p.at)
		lim := p.panLimit(fit, p.zoom.Value())
		pan := d.panFrom.Add(off)
		x := min(max(pan.X, -lim.X), lim.X)
		p.panX.Jump(x)
		p.panY.Jump(min(max(pan.Y, -lim.Y), lim.Y))
		if over := pan.X - x; abs32(over) > photoSlop && abs32(off.X) > abs32(off.Y) && !p.pinching {
			// Past the picture's edge, the same drag goes on to swipe, from where the edge was reached.
			d.mode = photoSwipe
			d.from = p.slide.Value() + d.panFrom.X - x
			d.swipeX = e.Pos.X - over
			p.slide.Jump(d.from + off.X)
		}
	case photoDown:
		p.drop.Jump(max(off.Y, off.Y/4))
	case photoUp:
		if p.detailH > 0 {
			p.details.Jump(clamp01(d.chromeTo - off.Y/p.detailH))
		}
	case photoUndecided:
	}
}

// choose decides what a drag that has left the slop by off does: on a picture zoomed in it moves it, and past the
// edge it is held at goes on to the next; on one fitted it swipes sideways, closes downwards and pulls the details
// up; with the details up, a drag down puts them away.
func (p *PhotoPager) choose(off geom.Point) photoMode {
	side := abs32(off.X) > abs32(off.Y)
	if z := p.Zoom(); z > 1.01 {
		lim := p.panLimit(p.fit(p.at), z)
		atEdge := off.X > 0 && p.panX.Value() >= lim.X-0.5 || off.X < 0 && p.panX.Value() <= -lim.X+0.5
		if side && atEdge {
			return photoSwipe
		}
		return photoPan
	}
	switch {
	case side:
		return photoSwipe
	case p.details.Value() > 0.01:
		return photoUp
	case off.Y > 0:
		return photoDown
	case p.info != nil:
		return photoUp
	}
	return photoSwipe
}

// release ends a drag: a swipe far or fast enough goes on to the next picture, a drag down far or fast enough
// closes, the details settle up or down, and a press that never left the slop is a tap, which shows or hides the bar.
func (p *PhotoPager) release(e input.PointerUp, u *gunim.UI) {
	d := p.drag
	p.drag = photoDrag{}
	th := u.Theme()
	if e.Time.Sub(d.when) > photoStill {
		// A finger held still before it lifts flings nothing.
		d.vel = geom.Point{}
	}
	switch d.mode {
	case photoUndecided:
		switch {
		case d.clicks == 1 && e.Pos != input.Away && p.onPlay(d.start) && p.onPlay(e.Pos):
			p.play(u)
		case d.clicks == 1 && e.Pos != input.Away:
			p.chrome.Animate(1-p.chrome.Target(), Quick.Get(th))
		}
	case photoSwipe:
		// How far the finger went decides, not where the strip stands, so a swipe made while the last still settles
		// goes on as well.
		x := e.Pos.X - d.swipeX
		if e.Pos == input.Away {
			x = d.at.X - d.swipeX
		}
		step := p.box.W + p.gap()
		next := p.at
		switch {
		case x < -step/3 || d.vel.X < -600 && x < 0:
			next++
		case x > step/3 || d.vel.X > 600 && x > 0:
			next--
		}
		if next != p.at && next >= 0 && next < p.n {
			p.goTo(next, true, u)
		} else {
			p.slide.Animate(0, Settle.Get(th))
		}
	case photoPan:
	case photoDown:
		// A finger taken away, as by a second one coming down to pinch, closes nothing: the picture springs back.
		if e.Pos != input.Away && p.OnDismiss != nil &&
			(p.drop.Value() > PhotoDismiss.Get(th) || d.vel.Y > 900 && p.drop.Value() > 0) {
			p.dismiss(u)
			return
		}
		p.drop.Animate(0, Settle.Get(th))
	case photoUp:
		to := float32(0)
		if p.details.Value() > 0.35 && d.vel.Y < 600 || d.vel.Y < -600 {
			to = 1
		}
		p.details.Animate(to, Settle.Get(th))
	}
}

// pinch zooms the picture shown with two fingers, about the point between them, and moves it as they move.
func (p *PhotoPager) pinch(e input.Pinch, u *gunim.UI) {
	switch e.Phase {
	case input.PinchStart:
		p.pinching = true
		p.drag = photoDrag{}
	case input.PinchEnd:
		p.pinching = false
		// Let go past its limits, it springs back inside them.
		p.zoomTo(p.zoom.Value(), p.fit(p.at).Center(), true, u)
		return
	case input.PinchMove:
	}
	if e.Scale > 0 {
		p.zoomTo(p.Zoom()*e.Scale, e.Pos.Sub(e.Delta), false, u)
	}
	p.panBy(e.Delta, u)
}

// panBy moves the picture shown by d, held to its limits.
func (p *PhotoPager) panBy(d geom.Point, u *gunim.UI) {
	if p.zoomAt != p.at {
		return
	}
	lim := p.panLimit(p.fit(p.at), p.zoom.Value())
	p.panX.Jump(min(max(p.panX.Value()+d.X, -lim.X), lim.X))
	p.panY.Jump(min(max(p.panY.Value()+d.Y, -lim.Y), lim.Y))
	u.Invalidate()
}

// Transition implements [gunim.Transitioner]: the pager fades in as it comes, unless Arrive grows it from a tile,
// and leaves to the tile it came from where Home says, shrinking there as the ground fades, and else fades out.
func (p *PhotoPager) Transition(pr gunim.Presence, f gunim.Frame) bool {
	switch pr {
	case gunim.Entering:
		p.come.Animate(1, Settle.Get(f.Theme))
	case gunim.Exiting:
		if !p.leaving {
			p.leaving = true
			p.gone = p.shown()
			if p.Home != nil {
				p.homeAt, p.homed = p.Home(p.at)
			}
			p.come.Jump(1)
		}
		p.come.Animate(0, Settle.Get(f.Theme))
		return !p.come.Active() || p.come.Value() < 0.01
	case gunim.Present:
	}
	return !p.come.Active()
}

// Layout implements [gunim.Node]. It keeps the picture shown and those either side, asking for those new, and lays
// out the bar, the details and the words of a picture that failed.
func (p *PhotoPager) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	turned := p.laid && c.Max != p.box
	p.box, p.scale, p.th = c.Max, max(f.Scale, 1), f.Theme
	if turned && p.zoomAt == p.at && p.n > 0 {
		// The view changed size, as the phone turned: a picture zoomed in is held to its limits in the new one.
		lim := p.panLimit(p.fit(p.at), p.zoom.Target())
		for _, a := range []struct {
			v   *anim.Float
			lim float32
		}{{p.panX, lim.X}, {p.panY, lim.Y}} {
			if v := a.v.Target(); v < -a.lim || v > a.lim {
				a.v.Jump(min(max(v, -a.lim), a.lim))
			}
		}
	}
	if !p.laid && !p.arriving {
		// The first layout jumps, but for a picture that grows from its tile.
		p.come.Jump(1)
	}
	p.keep(f)
	p.barH, p.detailH = 0, 0
	if p.bar != nil {
		kid := kids.Of(p.bar)
		s := kid.Layout(gunim.Constraints{Min: geom.Sz(c.Max.W, 0), Max: c.Max})
		p.barH = s.H
		kid.Place(geom.Pt(0, -s.H*(1-clamp01(p.chrome.Value()))))
	}
	if p.info != nil {
		kid := kids.Of(p.info)
		most := c.Max.H * PhotoDetailsMax.Get(f.Theme)
		s := kid.Layout(gunim.Constraints{Min: geom.Sz(c.Max.W, 0), Max: geom.Sz(c.Max.W, most)})
		p.detailH = s.H
		kid.Place(geom.Pt(0, c.Max.H-s.H*clamp01(p.details.Value())))
	}
	fail := kids.Of(p.fail)
	k := p.kept[p.at]
	p.fail.Text = ""
	if k != nil {
		p.fail.Text = k.Failed
	}
	s := fail.Layout(gunim.Constraints{Max: geom.Sz(c.Max.W*0.8, c.Max.H)})
	mid := p.fit(p.at).Center()
	fail.Place(geom.Pt(mid.X-s.W/2+p.slide.Value(), mid.Y+IconSize.Get(f.Theme)))
	p.laid = true
	return c.Max
}

// keep keeps the picture shown and those either side, asking for those new, and again, larger, for the one shown
// where it is zoomed past what was decoded; it lets go of the rest, and tells OnView of a change.
func (p *PhotoPager) keep(f gunim.Frame) {
	if p.n == 0 || p.photo == nil {
		// No photo func shows nothing yet: the ground alone.
		clear(p.kept)
		return
	}
	first, last := max(p.at-1, 0), min(p.at+1, p.n-1)
	for i := range p.kept {
		if i < first || i > last {
			delete(p.kept, i)
		}
	}
	for i := first; i <= last; i++ {
		z := float32(1)
		if i == p.at && p.zoomAt == p.at && !p.zoom.Active() && !p.pinching {
			z = p.zoom.Value()
		}
		want := p.want(i, z)
		k, ok := p.kept[i]
		settled := !p.zoom.Active() && !p.pinching
		switch {
		case !ok:
			k = &keptPhoto{want: want, key: p.keyOf(i)}
			k.Photo = p.photo(i, want)
			p.kept[i] = k
		case want.X > k.want.X*11/10 || want.Y > k.want.Y*11/10:
			// Zoomed in past what was decoded: asked for again, larger.
			k.want = want
			k.take(p.photo(i, want))
		case settled && (k.want.X > want.X*3/2 || k.want.Y > want.Y*3/2):
			// Zoomed out, or no longer the one shown: asked for again, smaller, so no more than the one shown holds
			// more pixels than the screen. The larger shows until the smaller comes.
			k.want = want
			k.take(p.photo(i, want))
		}
	}
	if v := [2]int{first, last - first + 1}; v != p.viewed {
		p.viewed = v
		if p.OnView != nil {
			if in := p.OnView(first, last-first+1, f.UI()); in != nil {
				f.Send(p, in)
			}
		}
	}
}

// keyOf returns picture i's key, from Key, or none.
func (p *PhotoPager) keyOf(i int) Key {
	if p.Key == nil {
		return ""
	}
	return p.Key(i)
}

// want is how many pixels each way picture i is worth decoding, fitted to the view and zoomed by z: no more than its
// own, nor than MaxPixels.
func (p *PhotoPager) want(i int, z float32) image.Point {
	fit := p.fit(i)
	most := p.MaxPixels
	if most <= 0 {
		most = 4096
	}
	w := int(math.Ceil(float64(fit.Size().W * z * p.scale)))
	h := int(math.Ceil(float64(fit.Size().H * z * p.scale)))
	if k, ok := p.kept[i]; ok && k.Size.X > 0 && k.Size.Y > 0 {
		w, h = min(w, k.Size.X), min(h, k.Size.Y)
	}
	if big := max(w, h); big > most {
		w, h = w*most/big, h*most/big
	}
	return image.Pt(max(w, 1), max(h, 1))
}

// shown returns where the picture shown stands now, zoomed, moved and dragged down.
func (p *PhotoPager) shown() geom.Rect {
	r := p.fit(p.at)
	if p.zoomAt == p.at {
		r = zoomRect(r, p.zoom.Value(), geom.Pt(p.panX.Value(), p.panY.Value()))
	}
	if b := clamp01(p.backAt.Value()); b > 0 {
		// A phone's back gesture shrinks it a little, about its middle.
		k := 1 - b*PhotoBackFollow.Get(p.th)
		c := r.Center()
		w, h := r.Size().W*k, r.Size().H*k
		r = geom.Rc(c.X-w/2, c.Y-h/2, w, h)
	}
	if d := p.drop.Value(); d != 0 {
		// Dragged down, it shrinks a little as it goes.
		k := 1 - clamp01(d/max(p.box.H, 1))*0.3
		c := r.Center()
		w, h := r.Size().W*k, r.Size().H*k
		r = geom.Rc(c.X-w/2, c.Y-h/2+d, w, h)
	}
	return r.Add(geom.Pt(p.slide.Value(), 0))
}

// paintedAt returns where the picture shown is drawn now: where it stands, or on its way from the tile it arrived
// from or to the one it leaves to.
func (p *PhotoPager) paintedAt() geom.Rect {
	r := p.shown()
	come := clamp01(p.come.Value())
	switch {
	case p.leaving && p.homed:
		r = lerpRect(p.homeAt, p.gone, come)
	case p.leaving:
		r = p.gone
	case p.arriving || come < 0.999:
		r = lerpRect(p.from, r, come)
	}
	return r
}

// Step implements [gunim.Animator].
func (p *PhotoPager) Step(dt time.Duration) bool {
	moving := p.Group.Step(dt)
	if p.arriving && !p.come.Active() {
		p.arriving = false
	}
	if p.zoomAt != p.at && !p.zoom.Active() {
		p.zoomAt = p.at
	}
	return moving
}

// Paint implements [gunim.Node]. The ground, the picture shown and those either side as they slide, the words of one
// that failed, then the details and the bar over them.
func (p *PhotoPager) Paint(pt *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	th := f.Theme
	come := clamp01(p.come.Value())
	ground := come * (1 - clamp01(p.drop.Value()/max(box.H*0.6, 1))) * (1 - clamp01(p.backAt.Value())*0.3)
	// The ground runs on under the status bar and the gesture bar, where the pager stands right on them, so a
	// picture over the whole screen has no band of the page's colour at either edge.
	p.place.note(f, p)
	under := geom.Rect{Max: box.Point()}
	under.Min.Y -= p.place.runsOver(f)
	under.Max.Y += p.place.runsUnder(f)
	pt.RRect(under, 0, paint.Solid(paint.Faded(PhotoGround.Get(th), ground)))
	view := geom.Rect{Max: box.Point()}
	step := box.W + p.gap()
	for i := max(p.at-1, 0); i <= min(p.at+1, p.n-1); i++ {
		var r geom.Rect
		switch {
		case i == p.at:
			r = p.paintedAt()
		case i == p.zoomAt && p.zoomAt != p.at:
			r = zoomRect(p.fit(i), p.zoom.Value(), geom.Pt(p.panX.Value(), p.panY.Value())).
				Add(geom.Pt(float32(i-p.at)*step+p.slide.Value(), 0))
		default:
			r = p.fit(i).Add(geom.Pt(float32(i-p.at)*step+p.slide.Value(), 0))
		}
		if meet(r, view).Empty() {
			continue
		}
		op := float32(1)
		if i != p.at && come < 0.999 || p.leaving && !p.homed {
			op = come
		}
		p.paintPhoto(pt, i, r, view, op, th)
	}
	if p.fail.Text != "" {
		kids.Of(p.fail).Paint(pt)
	}
	if p.info != nil {
		if t := clamp01(p.details.Value()); t > 0.001 {
			h := p.detailH
			top := box.H - h*t
			radius := SheetRadius.Get(th)
			pt.RRect(geom.Rc(0, top, box.W, h+radius), radius, paint.Solid(colorOr(SheetFill, DialogFill, th)))
			hw, hh := SheetHandleWidth.Get(th), SheetHandleHeight.Get(th)
			pt.RRect(geom.Rc((box.W-hw)/2, top+SheetHandleTop.Get(th), hw, hh), hh/2,
				paint.Solid(colorOr(SheetHandle, Placeholder, th)))
			kids.Of(p.info).Paint(pt)
		}
	}
	if p.bar != nil {
		// The bar fades as the picture is dragged down to close, gone a quarter of the way.
		if t := clamp01(p.chrome.Value()) * come * (1 - clamp01(p.drop.Value()/max(box.H/4, 1))); t > 0.001 {
			shade := PhotoShade.Get(th)
			h := p.barH * 1.6
			pt.RRect(geom.Rc(0, 0, box.W, h), 0, paint.Fill{Gradient: &paint.Gradient{From: geom.Pt(0, p.barH*0.4),
				To: geom.Pt(0, h), Start: paint.Faded(shade, t), End: paint.Faded(shade, 0)}})
			if t < 0.999 {
				defer pt.Layer(paint.LayerOpts{Bounds: geom.Rc(0, 0, box.W, p.barH), Opacity: t})()
			}
			kids.Of(p.bar).Paint(pt)
		}
	}
	GroupRing(pt, view, 0, p.ring.Value(), th)
}

// paintPhoto draws picture i in r, the part of it inside view, at opacity op: the picture, its thumb meanwhile, a
// box while neither has come, or the mark of one that failed.
func (p *PhotoPager) paintPhoto(pt *paint.Painter, i int, r, view geom.Rect, op float32, th *theme.Live) {
	k := p.kept[i]
	var img *paint.Image
	if k != nil {
		img = k.Image
		if img == nil {
			img = k.Thumb
		}
	}
	switch {
	case k == nil:
		// Nothing asked for, as with no photo func.
	case k.Failed != "":
		s := IconSize.Get(th) * 2
		c := r.Center()
		drawIcon(pt, th, icon.ImageOff, geom.Rc(c.X-s/2, c.Y-s, s, s), paint.Faded(PhotoInk.Get(th), op), 1)
	case img == nil:
		pt.RRect(meet(r, view), 0, paint.Solid(paint.Faded(PhotoLoading.Get(th), op)))
	default:
		drawCropped(pt, img, r, view, op)
	}
	if k != nil && k.Video && k.Failed == "" {
		m := playMark(r.Center(), th)
		pt.RRect(m, m.Size().W/2, paint.Solid(paint.Faded(PhotoShade.Get(th), op)))
		s := m.Size().W * 0.45
		c := m.Center()
		// The triangle's weight sits left of its box: a little to the right, it looks centred.
		drawIcon(pt, th, icon.Play.Filled(), geom.Rc(c.X-s/2+s*0.06, c.Y-s/2, s, s), paint.Faded(PhotoInk.Get(th), op), 1)
	}
}

// playMark is the circle of a video's play mark, round c.
func playMark(c geom.Point, th *theme.Live) geom.Rect {
	s := PhotoPlaySize.Get(th)
	return geom.Rc(c.X-s/2, c.Y-s/2, s, s)
}

// video says item i is a video, as kept.
func (p *PhotoPager) video(i int) bool {
	k := p.kept[i]
	return k != nil && k.Video && k.Failed == ""
}

// onPlay says at is on the play mark of the video shown, with OnPlay set.
func (p *PhotoPager) onPlay(at geom.Point) bool {
	if !p.video(p.at) || p.OnPlay == nil || p.th == nil {
		return false
	}
	m := playMark(p.paintedAt().Center(), p.th)
	// A finger finds the mark a little past its edge.
	return m.Inset(geom.Uniform(-8)).Contains(at)
}

// play reports a press on the play mark of the video shown, with OnPlay.
func (p *PhotoPager) play(u *gunim.UI) {
	if p.OnPlay == nil {
		return
	}
	i := p.at
	act0(u, p, gunim.CuePress, func(u *gunim.UI) gunim.Intent { return p.OnPlay(i, u) })
}

// drawCropped draws img into r, only the part of it inside view, so a picture zoomed far past the view sends the
// GPU no more than the view. It covers r, never stretched: see pictureSrc.
func drawCropped(pt *paint.Painter, img *paint.Image, r, view geom.Rect, op float32) {
	vis := meet(r, view)
	if vis.Empty() || r.Size().W <= 0 || r.Size().H <= 0 {
		return
	}
	iw, ih := img.Size()
	pt.Image(img, vis, paint.ImageOpts{Src: pictureSrc(iw, ih, r, vis), Opacity: op})
}

// pictureSrc returns the part of a picture of iw by ih pixels that vis, a part of r, shows, with the picture covering
// r: where r has another shape than the picture, as on its way from a square tile, what doesn't fit is cut off
// evenly at both ends, as a tile cuts it, rather than the picture stretched.
func pictureSrc(iw, ih int, r, vis geom.Rect) geom.Rect {
	w, h := float32(iw), float32(ih)
	size := r.Size()
	scale := min(w/size.W, h/size.H)
	at := geom.Pt((w-size.W*scale)/2, (h-size.H*scale)/2)
	// The picture's own shape, but for the pixels its place was rounded to or a thumb of a shape a little off: whole.
	sx, sy := scale, scale
	if at.X < w/100 && at.Y < h/100 {
		at, sx, sy = geom.Point{}, w/size.W, h/size.H
	}
	return geom.Rect{
		Min: geom.Pt(at.X+(vis.Min.X-r.Min.X)*sx, at.Y+(vis.Min.Y-r.Min.Y)*sy),
		Max: geom.Pt(at.X+(vis.Max.X-r.Min.X)*sx, at.Y+(vis.Max.Y-r.Min.Y)*sy),
	}
}

// meet returns the part a and b share, empty where they share none.
func meet(a, b geom.Rect) geom.Rect {
	return geom.Rect{Min: geom.Pt(max(a.Min.X, b.Min.X), max(a.Min.Y, b.Min.Y)),
		Max: geom.Pt(min(a.Max.X, b.Max.X), min(a.Max.Y, b.Max.Y))}
}

// Access implements [gunim.Accessible]: the picture shown, named by its Alt, with its place, busy while it comes,
// and the pictures before and after as actions.
func (p *PhotoPager) Access() access.Info {
	info := access.Info{Role: access.RoleGroup}
	if p.n == 0 || p.th == nil {
		return info
	}
	k := p.kept[p.at]
	pic := access.Info{Role: access.RoleImage, Description: fmt.Sprintf(PhotoOf.Get(p.th), p.at+1, p.n),
		Bounds: p.fit(p.at)}
	if k != nil {
		pic.Name = k.Alt
		if k.Failed != "" {
			pic.Description += ", " + k.Failed
		} else if k.Image == nil {
			pic.State |= access.StateBusy
		}
	}
	info.Name, info.Description = pic.Name, pic.Description
	info.Parts = []access.Info{pic}
	if p.video(p.at) && p.OnPlay != nil {
		info.Parts = append(info.Parts, access.Info{Role: access.RoleButton, Name: PhotoPlay.Get(p.th),
			Actions: []string{access.ActionPress}, Bounds: playMark(p.fit(p.at).Center(), p.th)})
	}
	edge := geom.Rc(0, 0, min(p.box.W/6, 48), p.box.H)
	if p.at > 0 {
		info.Parts = append(info.Parts, access.Info{Role: access.RoleButton, Name: PhotoPrevious.Get(p.th),
			Actions: []string{access.ActionPress}, Bounds: edge})
	}
	if p.at < p.n-1 {
		info.Parts = append(info.Parts, access.Info{Role: access.RoleButton, Name: PhotoNext.Get(p.th),
			Actions: []string{access.ActionPress}, Bounds: edge.Add(geom.Pt(p.box.W-edge.Size().W, 0))})
	}
	return info
}

// AccessAct implements [gunim.AccessActor]: the actions play the video shown, and go to the picture before and after.
func (p *PhotoPager) AccessAct(r access.Request, u *gunim.UI) bool {
	if r.Action != access.ActionPress || r.Part < 1 {
		return false
	}
	info := p.Access()
	if r.Part >= len(info.Parts) {
		return false
	}
	switch info.Parts[r.Part].Name {
	case PhotoPlay.Get(u.Theme()):
		p.play(u)
	case PhotoPrevious.Get(u.Theme()):
		p.goTo(p.at-1, true, u)
	default:
		p.goTo(p.at+1, true, u)
	}
	return true
}

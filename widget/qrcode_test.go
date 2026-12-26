package widget

import (
	"strings"
	"testing"

	"rsc.io/qr"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

const qrInvite = "kakel://network?v=1&relay=kakelrelay.example.net:45923&pin=SHA256:ab12cd34ef56&code=7f3a9c21"

// qrModules reads back the code a QR code drew: for each module, whether a dark block covers its middle. It returns
// the modules, the module's size and the code's top left.
func qrModules(t *testing.T, ops []paint.Op, n int, ink paint.Fill) (dark []bool, mod float32, at geom.Point) {
	t.Helper()
	var blocks []geom.Rect
	for _, r := range rrects(ops) {
		if r.Fill.Solid == ink.Solid {
			blocks = append(blocks, r.Rect)
		}
	}
	if len(blocks) == 0 {
		t.Fatal("the code drew no dark modules")
	}
	at = blocks[0].Min
	far := blocks[0].Max
	for _, b := range blocks {
		at.X, at.Y = min(at.X, b.Min.X), min(at.Y, b.Min.Y)
		far.X, far.Y = max(far.X, b.Max.X), max(far.Y, b.Max.Y)
	}
	// The three finder patterns fill the code's corners, so the dark blocks span the whole code.
	mod = (far.X - at.X) / float32(n)
	dark = make([]bool, n*n)
	for y := range n {
		for x := range n {
			mid := geom.Pt(at.X+(float32(x)+0.5)*mod, at.Y+(float32(y)+0.5)*mod)
			for _, b := range blocks {
				if mid.X > b.Min.X && mid.X < b.Max.X && mid.Y > b.Min.Y && mid.Y < b.Max.Y {
					dark[y*n+x] = true
					break
				}
			}
		}
	}
	return dark, mod, at
}

// A QR code draws every module of its text's code at level M, on its paper, with the quiet zone round it, each module
// a whole number of pixels, and nothing outside its box.
func TestAQRCodeDrawsItsTextsCode(t *testing.T) {
	q := NewQRCode(qrInvite)
	box := layIn(q, nil, geom.Sz(400, 400))
	if d := QRSize.Default(); box != geom.Sz(d, d) {
		t.Fatalf("the code is %v, want %v square", box, d)
	}
	ops := painted(q, box)
	rs := rrects(ops)
	if rs[0].Fill.Solid != QRPaper.Default() || rs[0].Rect != (geom.Rect{Max: box.Point()}) {
		t.Fatalf("the code's first op is %v, want the paper over its box", rs[0])
	}
	want, err := qr.Encode(qrInvite, qr.M)
	if err != nil {
		t.Fatal(err)
	}
	dark, mod, at := qrModules(t, ops, want.Size, paint.Solid(QRInk.Default()))
	for y := range want.Size {
		for x := range want.Size {
			if dark[y*want.Size+x] != want.Black(x, y) {
				t.Fatalf("module %d,%d is dark=%v, want %v", x, y, dark[y*want.Size+x], want.Black(x, y))
			}
		}
	}
	if mod != float32(int(mod)) || mod < 1 {
		t.Fatalf("a module is %v px, want a whole number", mod)
	}
	if quiet := QRQuiet.Default() * mod; at.X < quiet || at.Y < quiet || box.W-(at.X+mod*float32(want.Size)) < quiet {
		t.Fatalf("the code starts at %v with modules of %v, leaving less than the quiet zone", at, mod)
	}
	if n := len(rs) - 1; n >= want.Size*want.Size/4 {
		t.Fatalf("the code drew %d blocks for %d modules, want them merged", n, want.Size*want.Size)
	}
	if s := spills(ops, box, 0); len(s) > 0 {
		t.Fatalf("the code paints outside its box: %v", s)
	}
}

// At a fractional scale each module still covers a whole number of device pixels.
func TestAQRCodesModulesAreWholeDevicePixels(t *testing.T) {
	q := NewQRCode(qrInvite)
	box := layIn(q, nil, geom.Sz(400, 400))
	var p paint.Painter
	q.Paint(&p, gunim.Frame{Scale: 1.25}, box, gunim.Children{})
	want, _ := qr.Encode(qrInvite, qr.M)
	_, mod, at := qrModules(t, p.Ops(), want.Size, paint.Solid(QRInk.Default()))
	dev := mod * 1.25
	if d := dev - float32(int(dev+0.5)); d > 1e-3 || d < -1e-3 {
		t.Fatalf("a module is %v device pixels, want a whole number", dev)
	}
	if x := at.X * 1.25; x-float32(int(x+0.5)) > 1e-3 {
		t.Fatalf("the code starts at %v device pixels, want a whole pixel", x)
	}
}

// A new text fades in over the code before it, on every frame: the new code's ink only grows and the old one's only
// shrinks, both show midway, and the old one is gone at the end.
func TestAQRCodeFadesToANewTextOnEveryFrame(t *testing.T) {
	q := NewQRCode("first")
	w, run := stage(t, &frame{child: topRow(q), size: geom.Sz(400, 400)})
	run(1)
	inks := func() []uint8 {
		var as []uint8
		ink := QRInk.Default()
		for _, r := range rrects(w.Offscreen().Ops()) {
			c := r.Fill.Solid
			if c.R == ink.R && c.G == ink.G && c.B == ink.B {
				as = append(as, c.A)
			}
		}
		return as
	}
	alphas := func() (old, cur uint8, ok bool) {
		// The old code's blocks come first, then the new code's; each code draws all its blocks in one ink.
		as := inks()
		if len(as) == 0 {
			return 0, 0, false
		}
		cur = as[len(as)-1]
		old = cur
		for _, a := range as {
			if a != cur {
				old = a
				break
			}
		}
		return old, cur, true
	}
	if _, cur, _ := alphas(); cur != 0xff {
		t.Fatalf("the first text shows at %d, want whole from the first frame", cur)
	}
	q.Text = "second"
	// The app may ask whether the new text fits before the code is laid out again.
	if q.Err() != nil {
		t.Fatal(q.Err())
	}
	u := stageUI(t, w, run)
	u.Invalidate()
	lastOld, lastCur := uint8(0xff), uint8(0)
	var both bool
	for range 90 {
		run(1)
		old, cur, ok := alphas()
		if !ok {
			continue
		}
		if cur < lastCur {
			t.Fatalf("the new code went back from %d to %d", lastCur, cur)
		}
		if old != cur {
			if old > lastOld {
				t.Fatalf("the old code came back from %d to %d", lastOld, old)
			}
			lastOld = old
			if old > 0x20 && cur > 0x20 {
				both = true
			}
		}
		lastCur = cur
	}
	if !both {
		t.Fatal("the two codes never showed together midway")
	}
	as := inks()
	for _, a := range as {
		if a != 0xff {
			t.Fatalf("the fade ended with ink at %d, want only the new code, whole", a)
		}
	}
	want, _ := qr.Encode("second", qr.M)
	dark, _, _ := qrModules(t, w.Offscreen().Ops(), want.Size, paint.Solid(QRInk.Default()))
	if !dark[0] || dark[7] != want.Black(7, 0) {
		t.Fatal("the code at the end is not the new text's")
	}
}

// A text set before the code is laid out shows at once, and an empty text shows the paper alone.
func TestAQRCodesFirstTextJumps(t *testing.T) {
	q := NewQRCode("")
	q.Text = "set early"
	box := layIn(q, nil, geom.Sz(400, 400))
	for _, r := range rrects(painted(q, box))[1:] {
		if r.Fill.Solid.A != 0xff {
			t.Fatalf("the first text shows at %d, want whole", r.Fill.Solid.A)
		}
	}
	empty := NewQRCode("")
	box = layIn(empty, nil, geom.Sz(400, 400))
	if n := len(rrects(painted(empty, box))); n != 1 || empty.Err() != nil {
		t.Fatalf("an empty code drew %d rounds, want the paper alone", n)
	}
}

// A text too long for any QR code shows the paper alone, and Err says why.
func TestATextTooLongForAQRCodeShowsThePaper(t *testing.T) {
	q := NewQRCode(strings.Repeat("x", 4000))
	box := layIn(q, nil, geom.Sz(400, 400))
	if n := len(rrects(painted(q, box))); n != 1 {
		t.Fatalf("the code drew %d rounds, want the paper alone", n)
	}
	if q.Err() == nil {
		t.Fatal("Err is nil for a text too long for a QR code")
	}
}

// Size sets its side in place of the token, and the code reads to a screen reader as a named image holding its text.
func TestAQRCodesSizeAndWords(t *testing.T) {
	q := NewQRCode(qrInvite)
	q.Size = theme.Fixed[float32](120)
	if box := layIn(q, nil, geom.Sz(400, 400)); box != geom.Sz(120, 120) {
		t.Fatalf("the code is %v, want 120 square", box)
	}
	if a := q.Access(); a.Role != access.RoleImage || a.Name != "QR code" || a.Value != qrInvite {
		t.Fatalf("the code reads %+v", a)
	}
	q.Label = "Invite as a QR code"
	if a := q.Access(); a.Name != "Invite as a QR code" || a.Value != "" {
		t.Fatalf("the code reads %+v, want its Label alone", a)
	}
}

// The blocks cover each dark module once, and no light one.
func TestQRBlocksCoverTheDarkModulesExactly(t *testing.T) {
	c, _ := qr.Encode(qrInvite, qr.M)
	hit := make([]int, c.Size*c.Size)
	for _, r := range qrBlocks(c.Size, c.Black) {
		for y := r.y; y < r.y+r.h; y++ {
			for x := r.x; x < r.x+r.w; x++ {
				hit[y*c.Size+x]++
			}
		}
	}
	for y := range c.Size {
		for x := range c.Size {
			want := 0
			if c.Black(x, y) {
				want = 1
			}
			if hit[y*c.Size+x] != want {
				t.Fatalf("module %d,%d is covered %d times, want %d", x, y, hit[y*c.Size+x], want)
			}
		}
	}
}

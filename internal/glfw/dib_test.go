//go:build !js

// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The gunim Authors

package glfw

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
	"testing"
)

// dib builds a bitmap w by h with a 40 byte header, bits a pixel, bottom up unless topDown, from px, which gives each
// pixel's bytes as the file keeps them.
func dib(w, h, bits int, topDown bool, px func(x, y int) []byte) []byte {
	le := binary.LittleEndian
	stride := (w*bits + 31) / 32 * 4
	b := make([]byte, 40+stride*h)
	le.PutUint32(b[0:], 40)
	le.PutUint32(b[4:], uint32(w))
	height := int32(h)
	if topDown {
		height = -height
	}
	le.PutUint32(b[8:], uint32(height))
	le.PutUint16(b[12:], 1)
	le.PutUint16(b[14:], uint16(bits))
	for row := range h {
		y := h - 1 - row
		if topDown {
			y = row
		}
		for x := range w {
			copy(b[40+row*stride+x*bits/8:], px(x, y))
		}
	}
	return b
}

func TestDecodeDIBReads24BitsBottomUp(t *testing.T) {
	b := dib(3, 2, 24, false, func(x, y int) []byte { return []byte{byte(x), byte(y), 0xaa} })
	img, err := decodeDIB(b)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := img.NRGBAAt(2, 1), (color.NRGBA{R: 0xaa, G: 1, B: 2, A: 0xff}); got != want {
		t.Fatalf("pixel 2,1 is %v, want %v", got, want)
	}
}

func TestDecodeDIBMakesAZeroAlphaOpaque(t *testing.T) {
	b := dib(2, 2, 32, true, func(x, y int) []byte { return []byte{1, 2, 3, 0} })
	img, err := decodeDIB(b)
	if err != nil {
		t.Fatal(err)
	}
	if got := img.NRGBAAt(1, 1); got != (color.NRGBA{R: 3, G: 2, B: 1, A: 0xff}) {
		t.Fatalf("pixel is %v, want opaque", got)
	}
}

func TestDecodeDIBRefusesWhatItCannotRead(t *testing.T) {
	b := dib(2, 2, 8, false, func(int, int) []byte { return []byte{0} })
	if _, err := decodeDIB(b); err == nil {
		t.Fatal("an 8 bit bitmap decoded, want an error")
	}
	if _, err := decodeDIB(b[:20]); err == nil {
		t.Fatal("a short bitmap decoded, want an error")
	}
}

func TestEncodeDIBV5ReadsBackWithAlpha(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 3, 2))
	for y := range 2 {
		for x := range 3 {
			img.SetNRGBA(x, y, color.NRGBA{uint8(x * 40), uint8(y * 90), 0xaa, uint8(0x40 + x*0x30 + y)})
		}
	}
	b := encodeDIBV5(img)
	if len(b) != 124+3*2*4 {
		t.Fatalf("%d bytes", len(b))
	}
	got, err := decodeDIB(b)
	if err != nil {
		t.Fatal(err)
	}
	for y := range 2 {
		for x := range 3 {
			if g, w := got.NRGBAAt(x, y), img.NRGBAAt(x, y); g != w {
				t.Fatalf("(%d, %d) reads back %v, want %v", x, y, g, w)
			}
		}
	}
}

func TestEncodeDIBV5UnpremultipliesAndConverts(t *testing.T) {
	rgba := image.NewRGBA(image.Rect(0, 0, 1, 1))
	rgba.SetRGBA(0, 0, color.RGBA{0x40, 0x20, 0, 0x80})
	gray := image.NewGray(image.Rect(0, 0, 1, 1))
	gray.SetGray(0, 0, color.Gray{0x33})
	for _, c := range []struct {
		img  image.Image
		want color.NRGBA
	}{
		{rgba, color.NRGBA{0x80, 0x40, 0, 0x80}},
		{gray, color.NRGBA{0x33, 0x33, 0x33, 0xff}},
	} {
		got, err := decodeDIB(encodeDIBV5(c.img))
		if err != nil {
			t.Fatal(err)
		}
		if g := got.NRGBAAt(0, 0); g != c.want {
			t.Errorf("%T reads back %v, want %v", c.img, g, c.want)
		}
	}
}

// A bitmap's header is another program's word: one that claims more than the bytes after it, however large, is an
// error, never a panic. Here the rows' bytes overflow 64 bits, to nothing.
func TestDecodeDIBRefusesSizesThatOverflow(t *testing.T) {
	for _, c := range []struct{ w, h int32 }{
		{1 << 30, math.MinInt32}, {1 << 30, math.MaxInt32}, {math.MaxInt32, math.MinInt32}, {math.MaxInt32, 1}, {1, math.MinInt32}, {1, math.MaxInt32},
	} {
		for _, bits := range []int{24, 32} {
			b := dib(2, 2, bits, false, func(int, int) []byte { return make([]byte, bits/8) })
			binary.LittleEndian.PutUint32(b[4:], uint32(c.w))
			binary.LittleEndian.PutUint32(b[8:], uint32(c.h))
			if _, err := decodeDIB(b); err == nil {
				t.Errorf("%d by %d at %d bits in %d bytes decoded, want an error", c.w, c.h, bits, len(b))
			}
		}
	}
}

// No bytes make a bitmap's reader panic, or give a picture larger than they hold.
func FuzzDecodeDIB(f *testing.F) {
	f.Add(dib(2, 2, 24, false, func(int, int) []byte { return []byte{1, 2, 3} }))
	f.Add(dib(3, 1, 32, true, func(int, int) []byte { return []byte{1, 2, 3, 4} }))
	f.Add(encodeDIBV5(image.NewNRGBA(image.Rect(0, 0, 2, 3))))
	f.Fuzz(func(t *testing.T, b []byte) {
		img, err := decodeDIB(b)
		if err == nil && img.Rect.Dx()*img.Rect.Dy()*3 > len(b) {
			t.Fatalf("%v from %d bytes", img.Rect, len(b))
		}
	})
}

func TestAClipboardPictureGivesItsPNG(t *testing.T) {
	var none *ClipboardImage
	if b, err := none.PNG(); b != nil || err != nil {
		t.Errorf("no picture gave %d bytes, %v", len(b), err)
	}
	if b, err := (&ClipboardImage{png: []byte("as it is")}).PNG(); string(b) != "as it is" || err != nil {
		t.Errorf("a PNG gave %q, %v", b, err)
	}
	b, err := (&ClipboardImage{dib: dib(3, 2, 32, false, func(int, int) []byte { return []byte{3, 2, 1, 0} })}).PNG()
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if r, g, bl, a := img.At(2, 1).RGBA(); img.Bounds().Dx() != 3 || r>>8 != 1 || g>>8 != 2 || bl>>8 != 3 || a>>8 != 0xff {
		t.Errorf("the bitmap gave %v with %v", img.Bounds(), img.At(2, 1))
	}
	if _, err := (&ClipboardImage{dib: []byte("short")}).PNG(); err == nil {
		t.Error("a broken bitmap gave a PNG")
	}
}

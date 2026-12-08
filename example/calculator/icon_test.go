package main

import "testing"

// The icon is drawn at every size, with a tile that fills its middle
// and leaves its corners clear.
func TestTheIconIsDrawnAtEverySize(t *testing.T) {
	imgs := icons()
	if len(imgs) != len(iconSizes) {
		t.Fatalf("drew %d icons", len(imgs))
	}
	for i, img := range imgs {
		n := iconSizes[i]
		if b := img.Bounds(); b.Dx() != n || b.Dy() != n {
			t.Fatalf("the %d icon is %v", n, b)
		}
		if _, _, _, a := img.At(n/2, n/2).RGBA(); a != 0xffff {
			t.Fatalf("the %d icon's middle is not solid", n)
		}
		if _, _, _, a := img.At(0, 0).RGBA(); a != 0 {
			t.Fatalf("the %d icon's corner is not clear", n)
		}
	}
}

// BenchmarkIcons draws the icon at every size, as the window opens
// with. It should take well under 500 ms.
func BenchmarkIcons(b *testing.B) {
	for b.Loop() {
		icons()
	}
}

package driver

import (
	"testing"
	"time"
)

// A photo's type comes from how its file begins, and its name from when it was taken.
func TestAPhotoIsTypedByItsBytes(t *testing.T) {
	for head, want := range map[string]string{
		"\xff\xd8\xff\xe1....Exif":    "image/jpeg",
		"\x89PNG\r\n\x1a\n\x00\x00":   "image/png",
		"RIFF\x00\x00\x00\x00WEBPVP8": "image/webp",
		"\x00\x00\x00\x18ftypheic":    "image/heic",
		"\x00\x00\x00\x18ftypmif1":    "image/heic",
		"\x00\x00\x00\x1cftypavif":    "image/avif",
		"\x00\x00\x00\x18ftypisom":    "image/jpeg",
		"":                            "image/jpeg",
		"RIFF":                        "image/jpeg",
	} {
		if got := PhotoType([]byte(head)); got != want {
			t.Errorf("%q is %q, want %q", head, got, want)
		}
	}
	at := time.Date(2026, 12, 26, 18, 15, 2, 0, time.UTC)
	for mime, want := range map[string]string{
		"image/jpeg": "IMG_20261226_181502.jpg",
		"image/png":  "IMG_20261226_181502.png",
		"image/heic": "IMG_20261226_181502.heic",
		"image/webp": "IMG_20261226_181502.webp",
		"image/avif": "IMG_20261226_181502.avif",
	} {
		if got := PhotoName(at, mime); got != want {
			t.Errorf("a photo of %s is named %q, want %q", mime, got, want)
		}
	}
}

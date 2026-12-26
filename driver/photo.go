package driver

import (
	"bytes"
	"context"
	"errors"
	"time"

	"github.com/marrasen/gunim/input"
)

// A PhotoTaker is a [Driver] that has the phone's own camera app take a photo, as Android's
// MediaStore.ACTION_IMAGE_CAPTURE does. The camera app writes the photo to a file of the program's own, which only it
// may write, and only that once. The program reads the photo from there as a stream.
type PhotoTaker interface {
	// TakePhoto opens the camera app once the application is in front, and blocks until the user has taken a photo or
	// gone back, or ctx ends, which closes the camera app. It returns the photo, which the caller closes, or fails with
	// [ErrPhotoCancelled], [ErrNoCameraApp], [ErrTakingPhoto], [ErrCameraPermission] or an error that wraps
	// [ErrPhotoFailed], or ctx's error.
	TakePhoto(ctx context.Context) (*input.Stream, error)
	// OnPhotoTaken has fn hear each photo the camera app took for a process before this one, which the system ended,
	// on a goroutine of the driver's, one call at a time. fn closes it. One whose file could not be read comes as a
	// stream that fails at its first Read, with an error that wraps [ErrPhotoFailed]. What came before, as the photo
	// of the process before this one, is heard at once. A later fn takes the place of an earlier. A photo whose
	// TakePhoto left as its ctx ended comes to no fn, and is let go of.
	OnPhotoTaken(fn func(*input.Stream))
}

// ErrPhotoCancelled is returned where the user went back from the camera app with no photo.
var ErrPhotoCancelled = errors.New("driver: no photo was taken")

// ErrNoCameraApp is returned where there is no camera app to take a photo with, as on a phone with none, or a desktop.
var ErrNoCameraApp = errors.New("driver: no camera app to take a photo with")

// ErrTakingPhoto is returned where the camera app takes a photo already, or waits for the application to be in front.
var ErrTakingPhoto = errors.New("driver: a photo is being taken already")

// ErrPhotoFailed is wrapped by the error returned where the camera app did not give a photo: it failed, or said it
// took one and wrote none.
var ErrPhotoFailed = errors.New("driver: the camera app gave no photo")

// PhotoType returns the MIME type of a photo whose file begins with head: image/jpeg, image/heic, image/avif,
// image/png or image/webp, and image/jpeg where it tells none, as camera apps write JPEG.
func PhotoType(head []byte) string {
	switch {
	case bytes.HasPrefix(head, []byte("\x89PNG\r\n\x1a\n")):
		return "image/png"
	case len(head) >= 12 && string(head[:4]) == "RIFF" && string(head[8:12]) == "WEBP":
		return "image/webp"
	case len(head) >= 12 && string(head[4:8]) == "ftyp":
		switch string(head[8:12]) {
		case "heic", "heix", "heim", "heis", "hevc", "hevx", "mif1", "msf1":
			return "image/heic"
		case "avif", "avis":
			return "image/avif"
		}
	}
	return "image/jpeg"
}

// PhotoName returns the name of a photo of type mime taken at t, as IMG_20261226_181502.jpg, in t's own time zone.
func PhotoName(t time.Time, mime string) string {
	ext := ".jpg"
	switch mime {
	case "image/png":
		ext = ".png"
	case "image/webp":
		ext = ".webp"
	case "image/heic":
		ext = ".heic"
	case "image/avif":
		ext = ".avif"
	}
	return t.Format("IMG_20060102_150405") + ext
}

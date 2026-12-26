//go:build android

package android

/*
#include "glue.h"
*/
import "C"

import (
	"context"
	"fmt"
	"os"

	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/driver/internal/photorun"
	"github.com/marrasen/gunim/input"
)

// What Java answers a photo with, as GunimPhoto has it.
const (
	photoTaken = iota
	photoCancelled
	photoNoApp
	photoFailed
	photoRefused
	photoEmpty
)

// photos is the photo the camera app takes, and those no TakePhoto waits for. Java answers a photo of a process that
// ended as run 0, photorun.Stray.
var photos photorun.Taker

// TakePhoto implements [driver.PhotoTaker], with MediaStore.ACTION_IMAGE_CAPTURE.
func (d *Driver) TakePhoto(ctx context.Context) (*input.Stream, error) {
	return photos.Take(ctx,
		func(run int64) { C.gunim_take_photo(C.longlong(run)) },
		func(run int64) { C.gunim_cancel_photo(C.longlong(run)) })
}

// OnPhotoTaken implements [driver.PhotoTaker].
func (d *Driver) OnPhotoTaken(fn func(*input.Stream)) { photos.OnPhotoTaken(fn) }

// photoError is what an answer of Java's other than a photo comes to.
func photoError(a int) error {
	switch a {
	case photoCancelled:
		return driver.ErrPhotoCancelled
	case photoNoApp:
		return driver.ErrNoCameraApp
	case photoRefused:
		return driver.ErrCameraPermission
	case photoEmpty:
		return fmt.Errorf("%w: it said it took one, and wrote none", driver.ErrPhotoFailed)
	}
	return driver.ErrPhotoFailed
}

//export goPhoto
func goPhoto(run C.longlong, a C.int, fd C.int) {
	var ans photorun.Answer
	switch {
	case a == photoTaken && fd >= 0:
		ans.Photo, ans.Err = photorun.Open(os.NewFile(uintptr(fd), "photo"))
	case fd >= 0:
		_ = os.NewFile(uintptr(fd), "photo").Close()
		ans.Err = photoError(int(a))
	case a == photoTaken:
		ans.Err = fmt.Errorf("%w: no file came with it", driver.ErrPhotoFailed)
	default:
		ans.Err = photoError(int(a))
	}
	photos.Answer(int64(run), ans)
}

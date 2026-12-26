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
	"sync"
	"time"

	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/driver/internal/news"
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

// taking is the photo the camera app takes, by a number of its own, so that
// an answer to one before it is none to it. Java answers a photo of a
// process that ended as run 0, and the runs here begin at 1.
var taking struct {
	mu     sync.Mutex
	run    int64
	answer chan photoAnswer
}

// photoAnswer is what Java answers: the photo, or what came instead.
type photoAnswer struct {
	answer int
	photo  *input.Stream
}

// strayPhotos are the photos no TakePhoto waits for.
var strayPhotos = news.Queue[*input.Stream]{Max: 4}

// TakePhoto implements [driver.PhotoTaker], with MediaStore.ACTION_IMAGE_CAPTURE.
func (d *Driver) TakePhoto(ctx context.Context) (*input.Stream, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	t := &taking
	t.mu.Lock()
	if t.answer != nil {
		t.mu.Unlock()
		return nil, driver.ErrTakingPhoto
	}
	t.run++
	run, answer := t.run, make(chan photoAnswer, 1)
	t.answer = answer
	t.mu.Unlock()
	defer func() {
		t.mu.Lock()
		defer t.mu.Unlock()
		t.answer = nil
	}()
	C.gunim_take_photo(C.longlong(run))
	select {
	case a := <-answer:
		return a.photo, photoError(a.answer)
	case <-ctx.Done():
		C.gunim_cancel_photo(C.longlong(run))
		return nil, ctx.Err()
	}
}

// OnPhotoTaken implements [driver.PhotoTaker].
func (d *Driver) OnPhotoTaken(fn func(*input.Stream)) { strayPhotos.Hear(fn) }

// photoError is what an answer of Java's comes to: nil for a photo, and an
// error for any other.
func photoError(a int) error {
	switch a {
	case photoTaken:
		return nil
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
	var photo *input.Stream
	if fd >= 0 {
		photo = photoOf(os.NewFile(uintptr(fd), "photo"))
	}
	t := &taking
	t.mu.Lock()
	defer t.mu.Unlock()
	if run != 0 && int64(run) == t.run && t.answer != nil {
		select {
		case t.answer <- photoAnswer{int(a), photo}:
			return
		default:
			// The first answer counts.
		}
	}
	if photo != nil {
		strayPhotos.Add(photo)
	}
}

// photoOf returns a stream of the photo in f, whose file Java has taken
// out of the folder already, so its bytes go as the stream closes.
func photoOf(f *os.File) *input.Stream {
	size := int64(-1)
	if st, err := f.Stat(); err == nil {
		size = st.Size()
	}
	var head [12]byte
	n, _ := f.ReadAt(head[:], 0)
	mime := driver.PhotoType(head[:n])
	return input.NewStream(driver.PhotoName(time.Now(), mime), mime, size, f)
}

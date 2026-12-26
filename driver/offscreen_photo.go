package driver

import (
	"bytes"
	"context"
	"io"
	"sync"
	"time"

	"github.com/marrasen/gunim/input"
)

// OffscreenPhotoTaker plays the camera app in a test: it implements [PhotoTaker], and a test's [Driver] embeds it. The
// zero value has a camera app, and shows the test each photo asked for, to answer.
type OffscreenPhotoTaker struct {
	mu     sync.Mutex
	noApp  bool
	denied bool
	asked  chan PhotoAsk
	busy   bool
	fn     func(*input.Stream)
	strays []*input.Stream
	// hearing says a goroutine hands the strays to fn.
	hearing bool
}

// PhotoAsk is the camera app an [OffscreenPhotoTaker] shows, for the test to answer as the user would.
type PhotoAsk struct {
	// Gone is closed as the camera app goes without an answer, as its context ends.
	Gone   <-chan struct{}
	answer chan<- photoAnswer
}

// photoAnswer is what the camera app ends with: the photo, or an error.
type photoAnswer struct {
	photo []byte
	err   error
}

// Take ends the camera app with a photo whose file is photo. It does nothing for one that is gone.
func (p PhotoAsk) Take(photo []byte) { p.end(photoAnswer{photo: photo}) }

// Cancel ends it as the user does who goes back with no photo.
func (p PhotoAsk) Cancel() { p.end(photoAnswer{err: ErrPhotoCancelled}) }

// Fail ends it as a camera app that fails.
func (p PhotoAsk) Fail() { p.end(photoAnswer{err: ErrPhotoFailed}) }

func (p PhotoAsk) end(a photoAnswer) {
	select {
	case p.answer <- a:
	default:
	}
}

// SetNoCameraApp says whether the phone has no camera app.
func (o *OffscreenPhotoTaker) SetNoCameraApp(none bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.noApp = none
}

// SetCameraDenied says whether the program declares the camera permission and the user has not granted it, where
// Android opens no camera app for it.
func (o *OffscreenPhotoTaker) SetCameraDenied(denied bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.denied = denied
}

// Asks returns the camera apps shown, for the test to answer.
func (o *OffscreenPhotoTaker) Asks() <-chan PhotoAsk {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.askedLocked()
}

func (o *OffscreenPhotoTaker) askedLocked() chan PhotoAsk {
	if o.asked == nil {
		o.asked = make(chan PhotoAsk)
	}
	return o.asked
}

// TakeStray plays a photo the camera app took for a process of the program's that the system has ended since: the
// function of OnPhotoTaken hears it, as it is set where it is not yet.
func (o *OffscreenPhotoTaker) TakeStray(photo []byte) { o.stray(photoStream(photo)) }

// FailStray plays a photo of a process that ended whose file could not be read: the function of OnPhotoTaken hears a
// stream that fails at its first Read with ErrPhotoFailed.
func (o *OffscreenPhotoTaker) FailStray() {
	o.stray(input.NewStream(PhotoName(time.Now(), "image/jpeg"), "", -1, failedPhoto{}))
}

// failedPhoto is a photo whose file could not be read.
type failedPhoto struct{}

// Read fails with ErrPhotoFailed.
func (failedPhoto) Read([]byte) (int, error) { return 0, ErrPhotoFailed }

// Close has nothing to let go of.
func (failedPhoto) Close() error { return nil }

// stray hands s to the function of OnPhotoTaken, on a goroutine of its own, or keeps it until there is one.
func (o *OffscreenPhotoTaker) stray(s *input.Stream) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.strays = append(o.strays, s)
	o.hearLocked()
}

// hearLocked starts the goroutine that hands the strays to fn, where there are both and none runs.
func (o *OffscreenPhotoTaker) hearLocked() {
	if o.hearing || o.fn == nil || len(o.strays) == 0 {
		return
	}
	o.hearing = true
	go func() {
		for {
			o.mu.Lock()
			if o.fn == nil || len(o.strays) == 0 {
				o.hearing = false
				o.mu.Unlock()
				return
			}
			fn, s := o.fn, o.strays[0]
			o.strays = o.strays[1:]
			o.mu.Unlock()
			fn(s)
		}
	}()
}

// OnPhotoTaken implements [PhotoTaker].
func (o *OffscreenPhotoTaker) OnPhotoTaken(fn func(*input.Stream)) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.fn = fn
	o.hearLocked()
}

// TakePhoto implements [PhotoTaker].
func (o *OffscreenPhotoTaker) TakePhoto(ctx context.Context) (*input.Stream, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	o.mu.Lock()
	noApp, denied, busy, asked := o.noApp, o.denied, o.busy, o.askedLocked()
	if !noApp && !denied && !busy {
		o.busy = true
	}
	o.mu.Unlock()
	switch {
	case busy:
		return nil, ErrTakingPhoto
	case denied:
		return nil, ErrCameraPermission
	case noApp:
		return nil, ErrNoCameraApp
	}
	gone, answer := make(chan struct{}), make(chan photoAnswer, 1)
	defer func() {
		close(gone)
		o.mu.Lock()
		defer o.mu.Unlock()
		o.busy = false
	}()
	select {
	case asked <- PhotoAsk{Gone: gone, answer: answer}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	select {
	case a := <-answer:
		if a.err != nil {
			return nil, a.err
		}
		return photoStream(a.photo), nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// photoStream returns a stream of the photo whose file is photo, named and typed as a camera app's.
func photoStream(photo []byte) *input.Stream {
	mime := PhotoType(photo)
	return input.NewStream(PhotoName(time.Now(), mime), mime, int64(len(photo)), io.NopCloser(bytes.NewReader(photo)))
}

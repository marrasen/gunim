// Package photorun keeps the photo a phone's camera app takes for a program: the one a call waits for, by a number of
// its own, and those no call waits for, as one taken while the system ended the program's process. A platform's
// driver opens the camera app and tells the answers; photorun hands each to the call or to OnPhotoTaken, and closes
// what goes to neither.
package photorun

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/driver/internal/news"
	"github.com/marrasen/gunim/input"
)

// Stray is the run of an answer to a process before this one. The runs of this one begin at 1.
const Stray = 0

// Answer is what the camera app ended with: the photo, or the error that came instead.
type Answer struct {
	Photo *input.Stream
	Err   error
}

// Taker is the photo under way. The zero value is ready.
type Taker struct {
	mu sync.Mutex
	// run is the number of the last photo asked for, and answer where its call waits.
	run    int64
	answer chan Answer
	strays news.Queue[*input.Stream]
	once   sync.Once
}

// Take asks for a photo with start, and waits for its answer, or for ctx to end, which has cancel close the camera
// app. start and cancel are given the photo's run.
func (t *Taker) Take(ctx context.Context, start, cancel func(run int64)) (*input.Stream, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	t.mu.Lock()
	if t.answer != nil {
		t.mu.Unlock()
		return nil, driver.ErrTakingPhoto
	}
	t.run++
	run, answer := t.run, make(chan Answer, 1)
	t.answer = answer
	t.mu.Unlock()
	start(run)
	var got Answer
	ended := false
	select {
	case got = <-answer:
	case <-ctx.Done():
		ended = true
	}
	t.mu.Lock()
	t.answer = nil
	// An answer that came as ctx ended, or after the first, is for no one.
	select {
	case a := <-answer:
		closePhoto(a.Photo)
	default:
	}
	t.mu.Unlock()
	if ended {
		cancel(run)
		return nil, ctx.Err()
	}
	return got.Photo, got.Err
}

// Answer hands the answer to the photo of run to its call. A photo of a process before this one goes to
// OnPhotoTaken, as does its error, as a stream that fails at its first Read. A photo whose call left, or of a run
// before, is closed, and with it its bytes.
func (t *Taker) Answer(run int64, a Answer) {
	t.mu.Lock()
	if run != Stray && run == t.run && t.answer != nil {
		select {
		case t.answer <- a:
			t.mu.Unlock()
			return
		default:
			// The first answer counts.
		}
	}
	t.mu.Unlock()
	switch {
	case run != Stray:
		closePhoto(a.Photo)
	case a.Photo != nil:
		t.queue().Add(a.Photo)
	case a.Err != nil:
		t.queue().Add(input.NewStream(driver.PhotoName(time.Now(), "image/jpeg"), "", -1, failed{a.Err}))
	}
}

// OnPhotoTaken has fn hear the photos no call waits for, those that came before too, one at a time, in the place of
// the fn before.
func (t *Taker) OnPhotoTaken(fn func(*input.Stream)) { t.queue().Hear(fn) }

// queue returns the photos no call waits for. It keeps the last few until there is a function to hear them, and
// closes those it drops.
func (t *Taker) queue() *news.Queue[*input.Stream] {
	t.once.Do(func() {
		t.strays.Max = 4
		t.strays.Drop = closePhoto
	})
	return &t.strays
}

func closePhoto(s *input.Stream) {
	if s != nil {
		_ = s.Close()
	}
}

// failed is a photo that fails at its first Read.
type failed struct{ err error }

// Read fails with the photo's error.
func (f failed) Read([]byte) (int, error) { return 0, f.err }

// Close has nothing to let go of.
func (f failed) Close() error { return nil }

// Open returns a stream of the photo in f, named as a camera names it and typed by its first bytes, which takes f's
// place: closing it closes f. It returns an error that wraps [driver.ErrPhotoFailed] where f can't be read, and
// closes f.
func Open(f *os.File) (*input.Stream, error) {
	st, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("%w: %w", driver.ErrPhotoFailed, err)
	}
	var head [12]byte
	n, err := f.ReadAt(head[:], 0)
	// A file shorter than the head ends in io.EOF, which is no error.
	if short := errors.Is(err, io.EOF) && int64(n) == st.Size(); err != nil && !short {
		_ = f.Close()
		return nil, fmt.Errorf("%w: %w", driver.ErrPhotoFailed, err)
	}
	mime := driver.PhotoType(head[:n])
	return input.NewStream(driver.PhotoName(time.Now(), mime), mime, st.Size(), f), nil
}

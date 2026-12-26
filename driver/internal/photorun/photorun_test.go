package photorun

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/input"
)

// photo is a photo's stream that tells whether it was closed.
type photo struct {
	io.Reader
	closed atomic.Bool
}

func (p *photo) Close() error {
	p.closed.Store(true)
	return nil
}

func newPhoto() (*input.Stream, *photo) {
	p := &photo{Reader: strings.NewReader("\xff\xd8\xff a photo")}
	return input.NewStream("IMG_1.jpg", "image/jpeg", 12, p), p
}

// A photo that comes as the context ends is closed, whichever the call took, and never goes to OnPhotoTaken; nor
// does one that comes after the call left.
func TestAPhotoAsTheContextEndsIsClosedAndNoStray(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var tk Taker
		heard := make(chan *input.Stream, 100)
		tk.OnPhotoTaken(func(s *input.Stream) { heard <- s })
		for range 50 {
			ctx, cancel := context.WithCancel(t.Context())
			s, p := newPhoto()
			cancelled := false
			got, err := tk.Take(ctx, func(run int64) {
				// The camera app answers just as ctx ends.
				cancel()
				tk.Answer(run, Answer{Photo: s})
			}, func(int64) { cancelled = true })
			switch {
			case err == nil:
				if got != s || p.closed.Load() {
					t.Fatalf("the call took the photo %v, closed %v", got, p.closed.Load())
				}
			case errors.Is(err, context.Canceled):
				if !p.closed.Load() || !cancelled {
					t.Fatalf("the call left; the photo is closed %v, the camera app cancelled %v", p.closed.Load(),
						cancelled)
				}
			default:
				t.Fatalf("it returned %v", err)
			}
		}
		// One that comes after the call left.
		ctx, cancel := context.WithCancel(t.Context())
		var last int64
		_, _ = tk.Take(ctx, func(run int64) { last = run; cancel() }, func(int64) {})
		s, p := newPhoto()
		tk.Answer(last, Answer{Photo: s})
		synctest.Wait()
		if !p.closed.Load() || len(heard) != 0 {
			t.Fatalf("a late photo is closed %v, and OnPhotoTaken heard %d", p.closed.Load(), len(heard))
		}
	})
}

// The photo of a process before goes to OnPhotoTaken, and its error as a stream that fails with it; past the few it
// holds, it closes the oldest.
func TestAStrayGoesToOnPhotoTakenAndItsErrorToo(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var tk Taker
		tk.Answer(Stray, Answer{Err: driver.ErrPhotoFailed})
		heard := make(chan *input.Stream, 10)
		tk.OnPhotoTaken(func(s *input.Stream) { heard <- s })
		s := <-heard
		if _, err := s.Read(make([]byte, 8)); !errors.Is(err, driver.ErrPhotoFailed) {
			t.Errorf("a stray's error reads %v", err)
		}
		tk.OnPhotoTaken(nil)
		ps := make([]*photo, 6)
		for i := range ps {
			var s *input.Stream
			s, ps[i] = newPhoto()
			tk.Answer(Stray, Answer{Photo: s})
		}
		for i, p := range ps {
			if want := i < 2; p.closed.Load() != want {
				t.Errorf("stray %d of 6 is closed %v, want %v", i, p.closed.Load(), want)
			}
		}
		tk.OnPhotoTaken(func(s *input.Stream) { heard <- s })
		synctest.Wait()
		if len(heard) != 4 {
			t.Errorf("OnPhotoTaken heard %d strays, want the last 4", len(heard))
		}
	})
}

// One photo at a time, and its answer goes to its call.
func TestOnePhotoAtATimeToItsCall(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var tk Taker
		runs := make(chan int64, 1)
		done := make(chan error, 1)
		go func() {
			_, err := tk.Take(t.Context(), func(run int64) { runs <- run }, func(int64) {})
			done <- err
		}()
		run := <-runs
		if _, err := tk.Take(t.Context(), func(int64) {}, func(int64) {}); !errors.Is(err, driver.ErrTakingPhoto) {
			t.Errorf("a second call returned %v", err)
		}
		tk.Answer(run, Answer{Err: driver.ErrPhotoCancelled})
		if err := <-done; !errors.Is(err, driver.ErrPhotoCancelled) {
			t.Errorf("the call returned %v", err)
		}
	})
}

// A file that can't be read fails, closed, where one that can comes typed and sized, short as it may be.
func TestOpenFailsForAFileThatCantBeRead(t *testing.T) {
	dir := t.TempDir()
	f, err := os.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s, err := Open(f); s != nil || !errors.Is(err, driver.ErrPhotoFailed) {
		t.Errorf("a folder opened as %v, %v", s, err)
	}
	if err := f.Close(); !errors.Is(err, os.ErrClosed) {
		t.Errorf("the folder was left open: %v", err)
	}
	for _, body := range []string{"\x89PNG\r\n\x1a\n and the rest", "\xff\xd8"} {
		path := filepath.Join(dir, "photo-1.jpg")
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		s, err := Open(f)
		if err != nil {
			t.Fatalf("%q: %v", body, err)
		}
		b, err := io.ReadAll(s)
		if err != nil || string(b) != body || s.Size != int64(len(body)) {
			t.Errorf("%q reads %q, %v, sized %d", body, b, err, s.Size)
		}
		_ = s.Close()
	}
}

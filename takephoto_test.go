package gunim

import (
	"bytes"
	"context"
	"errors"
	"io"
	"regexp"
	"testing"
	"testing/synctest"
	"time"

	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/input"
)

// cameraDriver is a driver with a camera app played in memory, as an application's test builds one.
type cameraDriver struct {
	pumpDriver
	driver.OffscreenPhotoTaker
}

// jpeg begins as a camera app's photo does.
var jpeg = []byte("\xff\xd8\xff\xe0\x00\x10JFIF\x00 the rest of the photo")

// A photo comes as a stream with a camera's name and its type, and every other end of the camera app as its own error.
func TestAPhotoComesWithANameAndAType(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := &cameraDriver{}
		a := &App{drv: d}
		go func() { (<-d.Asks()).Take(jpeg) }()
		s, err := a.TakePhoto(t.Context())
		if err != nil {
			t.Fatalf("a photo taken returned %v", err)
		}
		if !regexp.MustCompile(`^IMG_\d{8}_\d{6}\.jpg$`).MatchString(s.Name) || s.Type != "image/jpeg" ||
			s.Size != int64(len(jpeg)) {
			t.Errorf("the photo is %q, %q, %d bytes", s.Name, s.Type, s.Size)
		}
		if b, err := io.ReadAll(s); err != nil || !bytes.Equal(b, jpeg) {
			t.Errorf("it reads %q, %v", b, err)
		}
		_ = s.Close()

		for name, end := range map[string]struct {
			answer func(driver.PhotoAsk)
			want   error
		}{
			"gone back":     {driver.PhotoAsk.Cancel, ErrPhotoCancelled},
			"camera failed": {driver.PhotoAsk.Fail, ErrPhotoFailed},
		} {
			go func() { end.answer(<-d.Asks()) }()
			if s, err := a.TakePhoto(t.Context()); s != nil || !errors.Is(err, end.want) {
				t.Errorf("%s: it returned %v, %v", name, s, err)
			}
		}
		// Cancelled is not a failure, nor no camera app.
		if errors.Is(ErrPhotoCancelled, ErrPhotoFailed) || errors.Is(ErrPhotoCancelled, ErrNoCameraApp) {
			t.Error("cancelled is told as another end")
		}
		d.SetCameraDenied(true)
		if _, err := a.TakePhoto(t.Context()); !errors.Is(err, ErrCameraPermission) {
			t.Errorf("with the camera permission declared and not granted it returned %v", err)
		}
		d.SetCameraDenied(false)
		d.SetNoCameraApp(true)
		if _, err := a.TakePhoto(t.Context()); !errors.Is(err, ErrNoCameraApp) {
			t.Errorf("with no camera app it returned %v", err)
		}
	})
}

// There is one camera app at a time, and one whose context ends goes away.
func TestOnePhotoAtATime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := &cameraDriver{}
		a := &App{drv: d}
		ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
		defer cancel()
		first := make(chan error, 1)
		go func() {
			_, err := a.TakePhoto(ctx)
			first <- err
		}()
		ask := <-d.Asks()
		if _, err := a.TakePhoto(t.Context()); !errors.Is(err, ErrTakingPhoto) {
			t.Errorf("a second photo returned %v", err)
		}
		if err := <-first; !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("one whose time is out returned %v", err)
		}
		<-ask.Gone
		ask.Take(jpeg)
		go func() { (<-d.Asks()).Cancel() }()
		if _, err := a.TakePhoto(t.Context()); !errors.Is(err, ErrPhotoCancelled) {
			t.Errorf("the next returned %v", err)
		}
	})
}

// A photo taken for a process that ended comes to OnPhotoTaken, held until it is set.
func TestAPhotoOfAnEndedProcessComesToOnPhotoTaken(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := &cameraDriver{}
		a := &App{drv: d}
		d.TakeStray(jpeg)
		got := make(chan *input.Stream, 2)
		a.OnPhotoTaken(func(s *input.Stream) { got <- s })
		s := <-got
		if b, err := io.ReadAll(s); err != nil || !bytes.Equal(b, jpeg) || s.Type != "image/jpeg" {
			t.Errorf("the stray reads %q, %v, as %q", b, err, s.Type)
		}
		_ = s.Close()
		d.FailStray()
		if _, err := (<-got).Read(make([]byte, 4)); !errors.Is(err, ErrPhotoFailed) {
			t.Errorf("a stray that could not be read reads %v", err)
		}
		d.TakeStray([]byte("\x89PNG\r\n\x1a\n...."))
		if s := <-got; s.Type != "image/png" || !regexp.MustCompile(`\.png$`).MatchString(s.Name) {
			t.Errorf("a PNG came as %q, %q", s.Name, s.Type)
		}
	})
}

// Where there is no camera app to ask, as on a desktop, TakePhoto says so.
func TestNoCameraAppOnADesktop(t *testing.T) {
	a := &App{drv: &pumpDriver{}}
	if _, err := a.TakePhoto(t.Context()); !errors.Is(err, ErrNoCameraApp) {
		t.Errorf("a desktop returned %v", err)
	}
	a.OnPhotoTaken(func(*input.Stream) {})
}

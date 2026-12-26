package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/widget"
)

// place is a test's patch that opens a place.
type place struct{ i int }

// The third place says how much of the user's photos the program sees, and its button asks until it sees all. With
// GUNIM_SHOTS set, it writes a picture of each answer there, in the dark theme and the light one.
func TestThePhotosPageShowsWhatTheProgramSees(t *testing.T) {
	for _, dark := range []bool{true, false} {
		th := widget.Light().With(widget.Touch()...)
		name := "light"
		if dark {
			th, name = widget.Dark().With(widget.Touch()...), "dark"
		}
		w := gunimtest.NewWith(t, gunim.WindowOptions{Size: geom.Sz(390, 520), Root: widget.NewSurface(), Theme: th})
		var v *phone
		gunim.RegisterView(w, "phone", func(answer) *phone { v = newPhone(); return v },
			func(v *phone, s answer, u *gunim.UI) { v.answered(s, u) })
		c := w.Client()
		if err := c.Mount(gunim.Root, "phone", "phone", answer{}); err != nil {
			t.Fatal(err)
		}
		w.TimeByFrames(true)
		run := func(n int) {
			for range n {
				w.Frame(time.Second / 60)
			}
		}
		run(2)
		gunim.RegisterPatch(w, "phone", func(_ gunim.Node, p place, u *gunim.UI) { v.SetSelected(p.i, u) })
		if err := c.Patch("phone", place{2}); err != nil {
			t.Fatal(err)
		}
		run(30)
		for _, c2 := range []struct {
			access, places gunim.Access
			says           string
			ask            bool
		}{
			{gunim.AccessNone, gunim.AccessNone, "none of your photos", true},
			{gunim.AccessLimited, gunim.AccessAll, "only the photos you picked", true},
			{gunim.AccessAll, gunim.AccessAll, "all your photos", false},
		} {
			if err := c.Update("phone", answer{Photos: true, Access: c2.access, Places: c2.places}); err != nil {
				t.Fatal(err)
			}
			run(10)
			if !strings.Contains(v.photos.Text, c2.says) || v.pick.Disabled == c2.ask {
				t.Errorf("%v: the page says %q, and the button asks: %v", c2.access, v.photos.Text, !v.pick.Disabled)
			}
			if dir := os.Getenv("GUNIM_SHOTS"); dir != "" {
				gunimtest.WritePNG(t, filepath.Join(dir, "photos-"+c2.access.String()+"-"+name+".png"), gunimtest.Pixels(t, w))
			}
		}
		const read = `Store "offscreen" at generation 1200: 2 albums, 1200 photos and videos in 6 pages. The fullest is ` +
			`Camera, with 800. The newest photo, IMG_1199.JPG, read whole: 1199 bytes, as it was taken.`
		if err := c.Update("phone", answer{Store: true, Read: read}); err != nil {
			t.Fatal(err)
		}
		run(10)
		if v.store.Text != read {
			t.Errorf("the page shows %q of the store", v.store.Text)
		}
		if dir := os.Getenv("GUNIM_SHOTS"); dir != "" {
			gunimtest.WritePNG(t, filepath.Join(dir, "store-"+name+".png"), gunimtest.Pixels(t, w))
		}
	}
}

// The window coming back to the front, as from the system's settings, has the program read again what it sees of the
// user's photos.
func TestTheWindowBackInFrontReadsThePhotosAgain(t *testing.T) {
	w := gunimtest.NewWith(t, gunim.WindowOptions{Size: geom.Sz(390, 520), Root: front{widget.NewSurface()},
		Theme: widget.Dark()})
	gunim.RegisterView(w, "phone", func(answer) *phone { return newPhone() }, func(v *phone, s answer, u *gunim.UI) {})
	c := w.Client()
	if err := c.Mount(gunim.Root, "phone", "phone", answer{}); err != nil {
		t.Fatal(err)
	}
	w.Frame(time.Second / 60)
	w.Input(driver.WindowFocus{Focused: false})
	w.Input(driver.WindowFocus{Focused: true})
	w.Frame(time.Second / 60)
	select {
	case in := <-c.Intents():
		if _, ok := in.Intent.(photoRead); !ok {
			t.Fatalf("the window back in front sent %#v", in.Intent)
		}
	default:
		t.Fatal("the window back in front sent nothing")
	}
}

// storeDriver is a phone's driver with a media store in memory.
type storeDriver struct{ driver.OffscreenMedia }

func (d *storeDriver) Run(ctx context.Context, ready func()) error {
	ready()
	<-ctx.Done()
	return nil
}

func (d *storeDriver) NewWindow(driver.Options) (driver.Window, error) {
	return driver.Offscreen(geom.Sz(390, 800)), nil
}

func (d *storeDriver) Monitors() []driver.Monitor { return nil }

// The program reads every row of a store of 1200 a page at a time, the albums the fullest first, and the newest photo
// whole; with no access it says so; on a desktop there is no store.
func TestTheProgramReadsTheMediaStore(t *testing.T) {
	d := &storeDriver{}
	for i := range 1200 {
		album, name := int64(1), "Camera"
		if i%3 == 0 {
			album, name = 2, "Screenshots"
		}
		d.AddMedia(driver.MediaRow{Kind: driver.MediaPhoto, Name: fmt.Sprintf("IMG_%04d.JPG", i), Album: album,
			AlbumName: name, Added: time.Unix(int64(1_700_000_000+i), 0)}, []byte(strings.Repeat("x", i)))
	}
	var said, denied string
	err := gunim.MainWith(context.Background(), d, func(a *gunim.App) error {
		said = readStore(context.Background(), a)
		d.SetMediaAccess(driver.AccessNone)
		denied = readStore(context.Background(), a)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	want := `Store "offscreen" at generation 1200: 2 albums, 1200 photos and videos in 6 pages. The fullest is Camera, ` +
		`with 800. The newest photo, IMG_1199.JPG, read whole: 1199 bytes, as it was taken.`
	if said != want {
		t.Errorf("the program read\n%s\nwant\n%s", said, want)
	}
	if !strings.Contains(denied, "not let the application read their photos") {
		t.Errorf("with no access the program read %q", denied)
	}
}

// workDriver is a phone's driver whose system runs the program's work.
type workDriver struct{ driver.OffscreenWorker }

func (d *workDriver) Run(ctx context.Context, ready func()) error {
	ready()
	<-ctx.Done()
	return nil
}

func (d *workDriver) NewWindow(driver.Options) (driver.Window, error) {
	return driver.Offscreen(geom.Sz(390, 800)), nil
}

func (d *workDriver) Monitors() []driver.Monitor { return nil }

// The switch schedules the work that waits for new photos and the hourly one, both over a network the user pays
// nothing more for and with the battery not low, and a run of either uploads and says it is done; off, it cancels
// both. On a desktop the switch says the system runs no such work.
func TestTheUploadsSwitchSchedulesTheWork(t *testing.T) {
	was := uploadTakes
	uploadTakes = 0
	defer func() { uploadTakes = was }()
	d := &workDriver{}
	err := gunim.MainWith(context.Background(), d, func(a *gunim.App) error {
		on := setUploads(a, true)
		got := d.ScheduledWork()
		if !on.On || len(got) != 2 || !got[0].Photos || !got[0].Videos || got[1].Every != time.Hour {
			t.Fatalf("on, %+v, scheduled %+v", on, got)
		}
		for _, w := range got {
			if w.Network != gunim.WorkUnmetered || !w.BatteryNotLow {
				t.Errorf("work %d waits for %v, battery %v", w.ID, w.Network, w.BatteryNotLow)
			}
		}
		var uploaded atomic.Int64
		ran := make(chan struct{})
		a.OnWork(func(r gunim.WorkRun) {
			upload(r, &uploaded)
			close(ran)
		})
		d.RunWork(newPhotos, 0, 4)
		<-ran
		if uploaded.Load() != 1 || len(d.WorkFinished()) != 1 || d.WorkFinished()[0].Again {
			t.Errorf("after a run, uploaded %d, finished %v", uploaded.Load(), d.WorkFinished())
		}
		if off := setUploads(a, false); off.On || len(d.ScheduledWork()) != 0 {
			t.Errorf("off, %+v, scheduled %+v", off, d.ScheduledWork())
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	err = gunim.MainWith(context.Background(), &desktop{}, func(a *gunim.App) error {
		if s := setUploads(a, true); s.On || !strings.Contains(s.Says, "Android 14") {
			t.Errorf("on a desktop, %+v", s)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// desktop is a desktop's driver, with no work.
type desktop struct{}

func (desktop) Run(ctx context.Context, ready func()) error {
	ready()
	<-ctx.Done()
	return nil
}

func (desktop) NewWindow(driver.Options) (driver.Window, error) {
	return driver.Offscreen(geom.Sz(390, 800)), nil
}

func (desktop) Monitors() []driver.Monitor { return nil }

// The third place's switch shows what it did: on, it says how the photos upload; refused, it goes back off and says
// so. With GUNIM_SHOTS set, it writes a picture of each there, in the dark theme and the light one.
func TestTheUploadsSwitchSaysWhatItDid(t *testing.T) {
	for _, dark := range []bool{true, false} {
		th := widget.Light().With(widget.Touch()...)
		name := "light"
		if dark {
			th, name = widget.Dark().With(widget.Touch()...), "dark"
		}
		w := gunimtest.NewWith(t, gunim.WindowOptions{Size: geom.Sz(390, 600), Root: widget.NewSurface(), Theme: th})
		var v *phone
		gunim.RegisterView(w, "phone", func(answer) *phone { v = newPhone(); return v },
			func(v *phone, s answer, u *gunim.UI) { v.answered(s, u) })
		c := w.Client()
		if err := c.Mount(gunim.Root, "phone", "phone", answer{}); err != nil {
			t.Fatal(err)
		}
		w.TimeByFrames(true)
		run := func(n int) {
			for range n {
				w.Frame(time.Second / 60)
			}
		}
		run(2)
		gunim.RegisterPatch(w, "phone", func(_ gunim.Node, p place, u *gunim.UI) { v.SetSelected(p.i, u) })
		if err := c.Patch("phone", place{2}); err != nil {
			t.Fatal(err)
		}
		run(30)
		for _, s := range []answer{
			{Uploads: true, On: true, Says: "New photos upload by themselves over Wi-Fi, a moment after you take them, while the battery isn't low."},
			{Uploads: true, Says: "The system refused to run the program for new photos."},
		} {
			if err := c.Update("phone", s); err != nil {
				t.Fatal(err)
			}
			run(30)
			if v.upload.Checked() != s.On || v.says.Text != s.Says {
				t.Errorf("the switch is %v, saying %q", v.upload.Checked(), v.says.Text)
			}
			if dir := os.Getenv("GUNIM_SHOTS"); dir != "" {
				state := "refused"
				if s.On {
					state = "on"
				}
				gunimtest.WritePNG(t, filepath.Join(dir, "uploads-"+state+"-"+name+".png"), gunimtest.Pixels(t, w))
			}
		}
	}
}

// cameraDriver is a phone's driver whose camera app a test plays.
type cameraDriver struct{ driver.OffscreenPhotoTaker }

func (d *cameraDriver) Run(ctx context.Context, ready func()) error {
	ready()
	<-ctx.Done()
	return nil
}

func (d *cameraDriver) NewWindow(driver.Options) (driver.Window, error) {
	return driver.Offscreen(geom.Sz(390, 800)), nil
}

func (d *cameraDriver) Monitors() []driver.Monitor { return nil }

// The camera button reads the photo taken whole, and says where none was taken, or where there is no camera app; a
// photo of a process Android ended reads the same.
func TestTheProgramTakesAPhoto(t *testing.T) {
	d := &cameraDriver{}
	photo := []byte("\xff\xd8\xff\xe0 a photo")
	var said []string
	err := gunim.MainWith(context.Background(), d, func(a *gunim.App) error {
		go func() { (<-d.Asks()).Take(photo) }()
		said = append(said, takePhoto(context.Background(), a))
		go func() { (<-d.Asks()).Cancel() }()
		said = append(said, takePhoto(context.Background(), a))
		go func() { (<-d.Asks()).Fail() }()
		said = append(said, takePhoto(context.Background(), a))
		d.SetNoCameraApp(true)
		said = append(said, takePhoto(context.Background(), a))
		d.TakeStray(photo)
		strays := make(chan string, 1)
		a.OnPhotoTaken(func(s *input.Stream) { strays <- readPhoto(s) })
		said = append(said, <-strays)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{
		`^Took IMG_\d{8}_\d{6}\.jpg, image/jpeg, 12 bytes\.$`,
		`^No photo was taken\.$`,
		`^The camera app failed: .*gave no photo$`,
		`^There is no camera app`,
		`^IMG_\d{8}_\d{6}\.jpg, image/jpeg, 12 bytes\.$`,
	} {
		if i >= len(said) {
			t.Errorf("no answer %d, want %s", i, want)
		} else if !regexp.MustCompile(want).MatchString(said[i]) {
			t.Errorf("answer %d is %q, want %s", i, said[i], want)
		}
	}
}

// The page shows what came of a photo. With GUNIM_SHOTS set, it writes a picture of it there, in the dark theme and the
// light one.
func TestThePageShowsThePhotoTaken(t *testing.T) {
	const took = "Took IMG_20261226_181502.jpg, image/jpeg, 3482113 bytes."
	for _, dark := range []bool{true, false} {
		th, name := widget.Light().With(widget.Touch()...), "light"
		if dark {
			th, name = widget.Dark().With(widget.Touch()...), "dark"
		}
		w := gunimtest.NewWith(t, gunim.WindowOptions{Size: geom.Sz(390, 800), Root: widget.NewSurface(), Theme: th})
		var v *phone
		gunim.RegisterView(w, "phone", func(answer) *phone { v = newPhone(); return v },
			func(v *phone, s answer, u *gunim.UI) { v.answered(s, u) })
		c := w.Client()
		if err := c.Mount(gunim.Root, "phone", "phone", answer{}); err != nil {
			t.Fatal(err)
		}
		w.TimeByFrames(true)
		run := func(n int) {
			for range n {
				w.Frame(time.Second / 60)
			}
		}
		run(2)
		gunim.RegisterPatch(w, "phone", func(_ gunim.Node, p place, u *gunim.UI) { v.SetSelected(p.i, u) })
		if err := c.Patch("phone", place{2}); err != nil {
			t.Fatal(err)
		}
		if err := c.Update("phone", answer{Taken: true, Took: took}); err != nil {
			t.Fatal(err)
		}
		run(120)
		if v.took.Text != took {
			t.Errorf("the page shows %q", v.took.Text)
		}
		if dir := os.Getenv("GUNIM_SHOTS"); dir != "" {
			gunimtest.WritePNG(t, filepath.Join(dir, "took-"+name+".png"), gunimtest.Pixels(t, w))
		}
	}
}

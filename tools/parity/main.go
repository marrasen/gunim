// Command parity draws kakel's Sharing page from gunim's stock widgets in a real window and saves a shot of it, for
// comparing with the HTML mockup in mockup/index.html. See README.md.
//
//	go run ./tools/parity               writes gunim-1x.png and gunim-2x.png
//	go run ./tools/parity -zoom 2       writes gunim-2x.png only
//	go run ./tools/parity -out ~/look   writes them in ~/look
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/widget"
)

// The mockup's page size in CSS px, as compare renders it.
const pageW, pageH = 1280, 940

func main() {
	out := flag.String("out", filepath.Join(os.TempDir(), "gunim-parity"), "folder the PNGs are written to")
	zoom := flag.Float64("zoom", 0, "zoom to draw at, 1 or 2; 0 draws both")
	settle := flag.Duration("settle", 2*time.Second, "how long the window draws before the shot")
	flag.Parse()

	zooms := []float32{1, 2}
	if *zoom > 0 {
		zooms = []float32{float32(*zoom)}
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		fail(err)
	}
	if err := shoot(*out, zooms, *settle); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "parity:", err)
	os.Exit(1)
}

// shoot opens a window on the display for each zoom, lets it settle, and writes Client.Shot of it to
// gunim-<zoom>x.png in dir. The shot is from a real window because an offscreen window's Pixels skips the window's
// text settings (#549).
func shoot(dir string, zooms []float32, settle time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(len(zooms))*(settle+30*time.Second))
	defer cancel()
	var shotErr error
	err := gunim.Main(ctx, func(a *gunim.App) error {
		defer cancel()
		for _, z := range zooms {
			path := filepath.Join(dir, fmt.Sprintf("gunim-%gx.png", z))
			if shotErr = shootOne(ctx, a, path, z, settle); shotErr != nil {
				return nil
			}
		}
		return nil
	})
	if err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return shotErr
}

func shootOne(ctx context.Context, a *gunim.App, path string, zoom float32, settle time.Duration) error {
	w, err := a.NewWindow(gunim.WindowOptions{
		Title:       "Sharing",
		Size:        geom.Sz(pageW*zoom, pageH*zoom),
		Theme:       appTheme(),
		Zoom:        zoom,
		SystemFrame: true,
		Instant:     true,
	})
	if err != nil {
		return err
	}
	c := w.Client()
	defer c.Close()
	anchored := make(chan bool, 1)
	if err := mount(w, func(_ *sharing, _ *gunim.UI, ok bool) { anchored <- ok }); err != nil {
		return err
	}
	// Once the page is drawn, the tooltip moves over its button, and the window hears that the pointer left it. The X
	// server's pointer rests at the screen's centre, inside a 2x window, where it would light what it is over and keep
	// the page's scroll bar up. The X pointer stays where it is; gunim's window takes it as outside, so each shot
	// starts from no hover, whatever the shot before left.
	if err := wait(ctx, settle/4); err != nil {
		return err
	}
	// The window may take a while to draw on a busy machine, so the tooltip asks again until the button is drawn.
	for try := 0; ; try++ {
		if err := c.Update("screen", struct{}{}); err != nil {
			return err
		}
		var ok bool
		select {
		case ok = <-anchored:
		case <-ctx.Done():
			return ctx.Err()
		}
		if ok {
			break
		}
		if try == 50 {
			return errors.New("the tooltip found no \"New link\" button to stand over")
		}
		if err := wait(ctx, 100*time.Millisecond); err != nil {
			return err
		}
	}
	if err := c.Input(ctx, input.PointerLeave{}); err != nil {
		return err
	}
	if err := wait(ctx, settle); err != nil {
		return err
	}
	img, err := c.Shot(ctx)
	if err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := errors.Join(png.Encode(f, img), f.Close()); err != nil {
		return err
	}
	fmt.Println(path, img.Bounds().Dx(), "×", img.Bounds().Dy())
	return nil
}

// wait waits d, or until ctx ends.
func wait(ctx context.Context, d time.Duration) error {
	select {
	case <-time.After(d):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// mount puts the screen in w. An update of the view moves the tooltip over its button, where the last frame drew
// the button, and then calls anchored, if set, on the UI goroutine, with whether it found the button.
func mount(w *gunim.Window, anchored func(s *sharing, u *gunim.UI, ok bool)) error {
	var s *sharing
	gunim.RegisterView(w, "screen", func(struct{}) *widget.Overlay {
		s = screen()
		return s.root
	}, func(_ *widget.Overlay, _ struct{}, u *gunim.UI) {
		ok := s.anchorTip(u)
		if anchored != nil {
			anchored(s, u, ok)
		}
	})
	return w.Client().Mount(gunim.Root, "screen", "screen", struct{}{})
}

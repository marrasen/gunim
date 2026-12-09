// Command b draws the specimens of part B of the widget audit (#561) from gunim's stock widgets in a real window,
// and has headless Chrome draw the same specimens from html/, at 1x and 2x, so each pair can be set side by side and
// judged. See README.md.
//
//	go run ./tools/parity/specimens/b                    gunim-<name>-1x.png and -2x.png for every specimen
//	go run ./tools/parity/specimens/b -html              html-<name>-1x.png and -2x.png
//	go run ./tools/parity/specimens/b -only table,tree   only those specimens
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/tools/parity/internal/desk"
)

func main() {
	out := flag.String("out", filepath.Join(os.TempDir(), "gunim-parity", "specimens-b"), "folder the PNGs are written to")
	zoom := flag.Float64("zoom", 0, "zoom to draw at, 1 or 2; 0 draws both")
	only := flag.String("only", "", "comma-separated specimens to draw; empty draws all")
	html := flag.Bool("html", false, "draw the HTML specimens with headless Chrome instead")
	chrome := flag.String("chrome", "", "Chrome or Chromium for -html; found on the PATH when empty")
	pages := flag.String("pages", filepath.Join("tools", "parity", "specimens", "b", "html"), "folder of the HTML specimens, for -html")
	settle := flag.Duration("settle", 1500*time.Millisecond, "how long a window draws after its input before it is watched for still frames")
	still := flag.Duration("still", 400*time.Millisecond, "how long the frames must stay the same before a shot; 0 shoots after -settle")
	comp := flag.Bool("compositor", true, "start xfwm4's compositor on a private X display, so popups show as a desktop shows them")
	flag.Parse()

	zooms := []float32{1, 2}
	if *zoom > 0 {
		zooms = []float32{float32(*zoom)}
	}
	var picked []specimen
	for _, s := range specimens() {
		if *only == "" || slices.Contains(strings.Split(*only, ","), s.name) {
			picked = append(picked, s)
		}
	}
	if len(picked) == 0 {
		fail(fmt.Errorf("no specimen named in %q", *only))
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		fail(err)
	}
	var err error
	if *html {
		err = renderHTML(*out, *chrome, *pages, picked, zooms)
	} else {
		stopDesk = desk.Compositor(*comp)
		err = shoot(*out, picked, zooms, *settle, *still)
		desk.Report()
		stopDesk()
	}
	if err != nil {
		fail(err)
	}
}

// stopDesk stops the compositor the run started.
var stopDesk = func() {}

func fail(err error) {
	stopDesk()
	fmt.Fprintln(os.Stderr, "specimens:", err)
	os.Exit(1)
}

// specimen is one widget's sheet: its size in CSS px, the tree that draws it, and the input that puts it in the
// states the HTML shows.
type specimen struct {
	name string
	w, h float32
	// build returns the sheet, and set, which puts its widgets in their states once the sheet is mounted.
	build func() (root gunim.Node, set func(u *gunim.UI))
	// phases are the input sent before each shot. The first shot is the specimen; each later one gives the part
	// of it in its phase's keep, for a state that can't show at the same time as the first's, such as a second
	// drag.
	phases []phase
}

type phase struct {
	input []input.Event
	keep  geom.Rect
}

// shoot draws each specimen at each zoom and writes gunim-<name>-<zoom>x.png in dir.
func shoot(dir string, picked []specimen, zooms []float32, settle, still time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(len(picked)*len(zooms))*(3*settle+3*desk.Longest+30*time.Second))
	defer cancel()
	var shotErr error
	err := gunim.Main(ctx, func(a *gunim.App) error {
		defer cancel()
		for _, s := range picked {
			for _, z := range zooms {
				path := filepath.Join(dir, fmt.Sprintf("gunim-%s-%gx.png", s.name, z))
				if shotErr = shootOne(ctx, a, s, path, z, settle, still); shotErr != nil {
					shotErr = fmt.Errorf("%s at %gx: %w", s.name, z, shotErr)
					return nil
				}
			}
		}
		return nil
	})
	if err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return shotErr
}

func shootOne(ctx context.Context, a *gunim.App, s specimen, path string, zoom float32, settle, still time.Duration) error {
	w, err := a.NewWindow(gunim.WindowOptions{
		Title:       s.name,
		Size:        geom.Sz(s.w*zoom, s.h*zoom),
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
	// Each window gets nodes of its own: a node lives in one tree.
	for _, fresh := range specimens() {
		if fresh.name == s.name {
			s = fresh
		}
	}
	root, set := s.build()
	gunim.RegisterView(w, "sheet", func(struct{}) gunim.Node { return root },
		func(_ gunim.Node, _ struct{}, u *gunim.UI) {
			desk.Note(u)
			if set != nil {
				set(u)
			}
		})
	if err := c.Mount(gunim.Root, "sheet", "sheet", struct{}{}); err != nil {
		return err
	}
	if err := wait(ctx, settle); err != nil {
		return err
	}
	// Set the states again, now that the sheet is laid out: a scroll goes to an offset only once it knows how tall
	// its content is.
	if err := c.Update("sheet", struct{}{}); err != nil {
		return err
	}
	if _, err := desk.Still(ctx, desk.Shot(c), settle, still); err != nil {
		return err
	}
	var shot *image.RGBA
	phases := s.phases
	if len(phases) == 0 {
		phases = []phase{{}}
	}
	for i, ph := range phases {
		for _, ev := range ph.input {
			if err := c.Input(ctx, stamp(ev)); err != nil {
				return err
			}
			// Each event its own frame, as a hand sends them.
			if err := wait(ctx, 40*time.Millisecond); err != nil {
				return err
			}
		}
		img, err := desk.Still(ctx, desk.Shot(c), settle, still)
		if err != nil {
			return err
		}
		if i == 0 {
			shot = img
			continue
		}
		r := image.Rect(int(ph.keep.Min.X*zoom), int(ph.keep.Min.Y*zoom), int(ph.keep.Max.X*zoom), int(ph.keep.Max.Y*zoom))
		draw.Draw(shot, r, img, r.Min, draw.Src)
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := errors.Join(png.Encode(f, shot), f.Close()); err != nil {
		return err
	}
	fmt.Println(path, shot.Bounds().Dx(), "×", shot.Bounds().Dy())
	return nil
}

func wait(ctx context.Context, d time.Duration) error {
	select {
	case <-time.After(d):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// stamp sets the time on the events that carry one.
func stamp(ev input.Event) input.Event {
	now := time.Now()
	switch e := ev.(type) {
	case input.PointerMove:
		e.Time = now
		return e
	case input.PointerDown:
		e.Time = now
		return e
	case input.PointerUp:
		e.Time = now
		return e
	}
	return ev
}

// The input the specimens send.
func move(x, y float32) input.Event { return input.PointerMove{Pos: geom.Pt(x, y)} }
func down(x, y float32) input.Event {
	return input.PointerDown{Pos: geom.Pt(x, y), Button: input.ButtonPrimary, Clicks: 1}
}
func key(k input.Key) input.Event { return input.KeyPress{Key: k} }

// renderHTML has Chrome draw each specimen's page at each zoom into html-<name>-<zoom>x.png in dir.
func renderHTML(dir, chrome, pages string, picked []specimen, zooms []float32) error {
	if chrome == "" {
		var err error
		if chrome, err = findChrome(); err != nil {
			return err
		}
	}
	pages, err := filepath.Abs(pages)
	if err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(pages, "kit.css")); err != nil {
		return fmt.Errorf("no specimens in %s; run from the repo's root or pass -pages: %w", pages, err)
	}
	for _, s := range picked {
		for _, z := range zooms {
			out := filepath.Join(dir, fmt.Sprintf("html-%s-%gx.png", s.name, z))
			if err := chromeShot(chrome, filepath.Join(pages, s.name+".html"), out, s, z); err != nil {
				return err
			}
			fmt.Println(out)
		}
	}
	return nil
}

// chromeShot has Chrome draw page at zoom into out, from a profile of its own so a running Chrome is left alone.
func chromeShot(chrome, page, out string, s specimen, zoom float32) error {
	profile, err := os.MkdirTemp("", "gunim-specimens-chrome-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(profile) }()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, chrome,
		"--headless=new", "--disable-gpu", "--hide-scrollbars",
		fmt.Sprintf("--force-device-scale-factor=%g", zoom),
		fmt.Sprintf("--window-size=%g,%g", s.w, s.h),
		"--allow-file-access-from-files",
		"--user-data-dir="+profile,
		"--virtual-time-budget=2000",
		"--screenshot="+out,
		(&url.URL{Scheme: "file", Path: filepath.ToSlash(page)}).String(),
	)
	if b, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %w\n%s", chrome, err, b)
	}
	return nil
}

func findChrome() (string, error) {
	for _, n := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "chrome"} {
		if p, err := exec.LookPath(n); err == nil {
			return p, nil
		}
	}
	return "", errors.New("no Chrome or Chromium found; pass -chrome")
}

// Command c draws part C of the widget audit (#561) from gunim's stock widgets and saves a shot of each specimen,
// for comparing with the HTML specimens in html/. See ../../README.md.
//
//	go run ./tools/parity/specimens/c                 every specimen at 1x and 2x
//	go run ./tools/parity/specimens/c -only dialog    one specimen
//	go run ./tools/parity/specimens/c -html           the HTML specimens too, through headless Chrome
//
// A specimen is a page of cells, each a widget in one state under a caption. A state that needs input, such as
// hover, a press or focus, is drawn in a shot of its own, with only its cell on the page, and cut into the picture.
// So is a cell marked alone, such as a modal dialog, which would take the keyboard from its neighbours.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/theme"
	"github.com/marrasen/gunim/tools/parity/internal/desk"
	"github.com/marrasen/gunim/widget"
)

// A specimen is one widget's page: its cells, and the page's size in CSS px.
type specimen struct {
	name string
	w, h float32
	// theme, when set, is the page's theme in place of appTheme.
	theme func() theme.Theme
	// chromeless opens the window without the system's frame, so title bars show; the engine's own title bar then
	// stands along the page's top.
	chromeless bool
	// settle, when set, is how long this page's shots wait, in place of the -settle flag and of watching for
	// still frames, for parts that leave on their own, such as toasts.
	settle time.Duration
	cells  []cell
}

// A cell is a widget in one state: the caption over it, where it stands on the page, the widget, and what is done
// to it before the shot.
type cell struct {
	caption    string
	x, y, w, h float32
	// at is where the widget stands in the cell: 16, 40 when zero.
	at    geom.Point
	build func() gunim.Node
	// act drives the widget into its state, given where the widget stands in the window. Nil draws it as built.
	act func(d *driver, o geom.Point) error
	// alone draws the cell in a shot of its own, as a cell with an act is.
	alone bool
	// keep is the part of the cell its own shot keeps, from the cell's top left, such as a sheet's stage, whose shade
	// covers the whole window. Empty keeps the whole cell. The page's shot gives the rest: the ground and the caption.
	keep geom.Rect
}

// own reports whether the cell is drawn in a shot of its own.
func (c cell) own() bool { return c.act != nil || c.alone }

// setups are the calls the cells built last asked to make with the window's UI, through later.
var setups []func(u *gunim.UI)

// later has f run with the window's UI once the page is mounted: for what a widget takes only from a live UI, such
// as a toast shown or a sheet slid up.
func later(f func(u *gunim.UI)) { setups = append(setups, f) }

func (c cell) origin() geom.Point {
	at := c.at
	if at == (geom.Point{}) {
		at = geom.Pt(16, 40)
	}
	return geom.Pt(c.x, c.y).Add(at)
}

func main() {
	out := flag.String("out", filepath.Join(os.TempDir(), "gunim-parity", "c"), "folder the PNGs are written to")
	only := flag.String("only", "", "draw only the specimens named, comma-separated")
	zoom := flag.Float64("zoom", 0, "zoom to draw at, 1 or 2; 0 draws both")
	html := flag.Bool("html", false, "render the HTML specimens with headless Chrome too, and set each beside gunim's")
	chrome := flag.String("chrome", "", "Chrome or Chromium for -html; found on the PATH when empty")
	gun := flag.Bool("gunim", true, "draw the gunim specimens; -gunim=false with -html renders only the HTML")
	settle := flag.Duration("settle", 1500*time.Millisecond, "how long each shot waits before it watches for still frames")
	still := flag.Duration("still", 400*time.Millisecond, "how long the frames must stay the same before a shot; 0 shoots after -settle")
	comp := flag.Bool("compositor", true, "start xfwm4's compositor on a private X display, so popups show as a desktop shows them")
	flag.Parse()

	zooms := []float32{1, 2}
	if *zoom > 0 {
		zooms = []float32{float32(*zoom)}
	}
	var specs []specimen
	for _, s := range specimens() {
		if *only == "" || contains(strings.Split(*only, ","), s.name) {
			specs = append(specs, s)
		}
	}
	if len(specs) == 0 {
		fail(fmt.Errorf("no specimen named %q", *only))
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		fail(err)
	}
	if *gun {
		stopDesk = desk.Compositor(*comp)
		err := shoot(*out, specs, zooms, *settle, *still)
		desk.Report()
		stopDesk()
		if err != nil {
			fail(err)
		}
	}
	if *html {
		if err := renderHTML(*out, specs, zooms, *chrome); err != nil {
			fail(err)
		}
	}
}

func contains(list []string, s string) bool {
	for _, l := range list {
		if l == s {
			return true
		}
	}
	return false
}

// stopDesk stops the compositor the run started.
var stopDesk = func() {}

func fail(err error) {
	stopDesk()
	fmt.Fprintln(os.Stderr, "specimens:", err)
	os.Exit(1)
}

// shoot draws every specimen at every zoom into dir as gunim-<name>-<zoom>x.png.
func shoot(dir string, specs []specimen, zooms []float32, settle, still time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()
	var shotErr error
	err := gunim.Main(ctx, func(a *gunim.App) error {
		defer cancel()
		for _, s := range specs {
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

// A driver drives one window: it mounts pages and sends input.
type driver struct {
	ctx    context.Context
	c      gunim.Client
	settle time.Duration
	// still is how long the frames must stay the same for the window to count as settled.
	still time.Duration
}

// shot waits for the window to settle, settle and then until its frames stop changing, and returns its frame.
func (d *driver) shot() (*image.RGBA, error) {
	return desk.Still(d.ctx, desk.Shot(d.c), d.settle, d.still)
}

func (d *driver) send(ev input.Event) error {
	if err := d.c.Input(d.ctx, ev); err != nil {
		return err
	}
	time.Sleep(30 * time.Millisecond)
	return nil
}

// hover moves the pointer to p.
func (d *driver) hover(p geom.Point) error {
	return d.send(input.PointerMove{Pos: p, Time: time.Now()})
}

// press moves the pointer to p and holds the primary button down there.
func (d *driver) press(p geom.Point) error {
	if err := d.hover(p); err != nil {
		return err
	}
	return d.send(input.PointerDown{Pos: p, Button: input.ButtonPrimary, Clicks: 1, Time: time.Now()})
}

// click presses and lets go at p.
func (d *driver) click(p geom.Point) error {
	if err := d.press(p); err != nil {
		return err
	}
	return d.send(input.PointerUp{Pos: p, Button: input.ButtonPrimary, Time: time.Now()})
}

// key presses k.
func (d *driver) key(k input.Key, mods input.Mods) error {
	if err := d.send(input.KeyPress{Key: k, Mods: mods, Time: time.Now()}); err != nil {
		return err
	}
	return d.send(input.KeyRelease{Key: k, Mods: mods, Time: time.Now()})
}

// tab moves the keyboard on to the next control, as Tab does, which shows the focus ring.
func (d *driver) tab() error { return d.key(input.KeyTab, 0) }

func shootOne(ctx context.Context, a *gunim.App, s specimen, path string, zoom float32, settle, still time.Duration) error {
	th := appTheme()
	if s.theme != nil {
		th = s.theme()
	}
	if s.settle > 0 {
		settle, still = s.settle, 0
	}
	w, err := a.NewWindow(gunim.WindowOptions{
		Title:       "Specimen " + s.name,
		Size:        geom.Sz(s.w*zoom, s.h*zoom),
		Theme:       th,
		Zoom:        zoom,
		SystemFrame: !s.chromeless,
		Instant:     true,
	})
	if err != nil {
		return err
	}
	c := w.Client()
	defer c.Close()
	// Page -1 holds every cell drawn as built; page i holds cell i alone.
	gunim.RegisterView(w, "page", func(only int) gunim.Node { return page(s, only) }, func(_ gunim.Node, _ int, u *gunim.UI) {
		for _, f := range setups {
			f(u)
		}
		setups = nil
		desk.Note(u)
		u.Invalidate()
	})
	d := &driver{ctx: ctx, c: c, settle: settle, still: still}
	pic := image.NewRGBA(image.Rect(0, 0, int(s.w*zoom+0.5), int(s.h*zoom+0.5)))
	// The window's ground fills the picture first, as it fills the HTML page.
	draw.Draw(pic, pic.Bounds(), image.NewUniform(cWin), image.Point{}, draw.Src)
	shots := []int{-1}
	for i, cl := range s.cells {
		if cl.own() {
			shots = append(shots, i)
		}
	}
	for n, only := range shots {
		id := gunim.ID(fmt.Sprintf("page%d", n))
		if err := c.Mount(gunim.Root, id, "page", only); err != nil {
			return err
		}
		time.Sleep(settle / 2)
		// Run the cells' setups with the window's UI.
		if err := c.Update(id, only); err != nil {
			return err
		}
		img, err := d.shot()
		if err != nil {
			return err
		}
		if only >= 0 && s.cells[only].act != nil {
			cl := s.cells[only]
			if err := cl.act(d, cl.origin()); err != nil {
				return err
			}
			if img, err = d.shot(); err != nil {
				return err
			}
		}
		if only < 0 {
			// The page: every cell drawn as built, and the ground and caption of each drawn alone.
			draw.Draw(pic, pic.Bounds(), img, image.Point{}, draw.Src)
		} else {
			cl := s.cells[only]
			keep := geom.Rc(cl.x, cl.y, cl.w, cl.h)
			if !cl.keep.Empty() {
				keep = cl.keep.Add(geom.Pt(cl.x, cl.y))
			}
			r := image.Rect(int(keep.Min.X*zoom+0.5), int(keep.Min.Y*zoom+0.5), int(keep.Max.X*zoom+0.5), int(keep.Max.Y*zoom+0.5))
			draw.Draw(pic, r, img, r.Min, draw.Src)
		}
		// Leave nothing held or lit for the next shot.
		_ = d.send(input.PointerUp{Pos: geom.Pt(s.w-2, s.h-2), Button: input.ButtonPrimary, Time: time.Now()})
		_ = d.hover(geom.Pt(s.w-2, s.h-2))
		if err := c.Unmount(id); err != nil {
			return err
		}
		time.Sleep(100 * time.Millisecond)
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := errors.Join(png.Encode(f, pic), f.Close()); err != nil {
		return err
	}
	fmt.Println(path, pic.Bounds().Dx(), "×", pic.Bounds().Dy())
	return nil
}

// page is the specimen's page: every cell drawn as built with only -1, or cell only alone.
func page(s specimen, only int) gunim.Node {
	setups = nil
	ground := widget.NewBox(widget.NewSpacer())
	ground.Width, ground.Height, ground.Fill = s.w, s.h, widget.Background
	o := widget.NewOverlay(ground)
	for i, cl := range s.cells {
		if only >= 0 && i != only {
			continue
		}
		// The page draws every caption, and the widgets of the cells not drawn alone.
		if only >= 0 || !cl.own() {
			o.Add(cl.build(), widget.AtTopLeft, cl.origin())
		}
		// The caption goes over the widget, so a shade over the whole window, as a sheet's, leaves it clear.
		caption := label(cl.caption, inkQuiet)
		caption.Size, caption.LineHeight = theme.Fixed[float32](12), 16
		o.Add(caption, widget.AtTopLeft, geom.Pt(cl.x+16, cl.y+16))
	}
	return o
}

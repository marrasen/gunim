// Command ink measures how much ink gunim's text lays down against a browser's, on the same twelve lines of Inter
// in three colour schemes. It draws them in a real window, with the system's text settings, has headless Chrome or
// Edge draw the same lines at the window's scale, and prints gunim's ink over the browser's. See ../README.md.
//
//	go run ./tools/parity/ink                      zooms 1 and 2
//	go run ./tools/parity/ink -zoom 1,1.5          zooms 1 and 1.5
//	go run ./tools/parity/ink -browser msedge.exe  Edge in place of Chrome
//	go run ./tools/parity/ink -weight 500          Inter Medium in place of Regular
//
// Ink is the sum over a shot's pixels of how far each pixel's luma moved from the background toward the text's
// colour, over the share the text's colour moves it: about the area the glyphs cover, in device pixels.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"html"
	"image"
	"image/color"
	"image/png"
	"math"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
)

// The page's size in CSS px.
const pageW, pageH = 400, 320

var lines = []string{
	"One-time links expire after 24 hours.",
	"Il1|0O ffi fl \"quoted\" ‘single’ 1234567890",
	"QW7P-3XKD a-b A-B 7-3 – —",
}

// row is one line of the specimen, its top and the top of its text in CSS px.
type row struct {
	s         string
	size      float32
	y, textAt float32
}

// rows are the three lines at 11, 13, 14 and 16 px, spaced as the text lab's Chrome page spaced them.
var rows = func() []row {
	rs := make([]row, 0, len(lines)*4)
	y := float32(0)
	for _, sz := range []struct{ size, top, h float32 }{{11, 3, 21}, {13, 4, 24}, {14, 4, 26}, {16, 5, 30}} {
		for _, s := range lines {
			rs = append(rs, row{s: s, size: sz.size, y: y, textAt: y + sz.top})
			y += sz.h
		}
	}
	return rs
}()

// weight is the Inter weight the specimen is set in, in gunim and in the browser.
type weight struct {
	w    text.Weight
	file string
}

var weights = map[int]weight{
	400: {text.Regular, "Inter-Regular.ttf"},
	500: {text.Medium, "Inter-Medium.ttf"},
	600: {text.SemiBold, "Inter-SemiBold.ttf"},
}

// inkWeight is the weight -weight asks for.
var inkWeight = weights[400]

type scheme struct {
	name   string
	fg, bg color.NRGBA
}

var schemes = []scheme{
	{"dark", rgb(0x1b1d22), rgb(0xffffff)},
	{"muted", rgb(0x8b91a0), rgb(0x16181d)},
	{"light", rgb(0xe6e8ee), rgb(0x16181d)},
}

func rgb(v uint32) color.NRGBA {
	return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xff}
}

func main() {
	out := flag.String("out", filepath.Join(os.TempDir(), "gunim-parity", "ink"), "folder the PNGs and pages are written to")
	zoomList := flag.String("zoom", "1,2", "zooms to draw at, comma separated")
	browser := flag.String("browser", "", "Chrome, Chromium or Edge to render with; found on the PATH when empty")
	grey := flag.Bool("grey", false, "have the browser draw greyscale text, with --disable-lcd-text")
	settle := flag.Duration("settle", time.Second, "how long each window draws before the shot")
	weightNum := flag.Int("weight", 400, "Inter weight to set the lines in: 400, 500 or 600")
	flag.Parse()
	w, ok := weights[*weightNum]
	if !ok {
		fmt.Fprintf(os.Stderr, "ink: no Inter weight %d is built in; use 400, 500 or 600\n", *weightNum)
		os.Exit(2)
	}
	inkWeight = w

	if err := run(*out, *zoomList, *browser, *grey, *settle); err != nil {
		fmt.Fprintln(os.Stderr, "ink:", err)
		os.Exit(1)
	}
}

func run(dir, zoomList, browser string, grey bool, settle time.Duration) error {
	var zooms []float32
	for _, z := range strings.Split(zoomList, ",") {
		v, err := strconv.ParseFloat(strings.TrimSpace(z), 32)
		if err != nil || v <= 0 {
			return fmt.Errorf("bad zoom %q", z)
		}
		zooms = append(zooms, float32(v))
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if browser == "" {
		var err error
		if browser, err = findBrowser(); err != nil {
			return err
		}
	}
	fonts, err := fontsDir()
	if err != nil {
		return err
	}
	shots, err := shoot(dir, zooms, settle)
	if err != nil {
		return err
	}
	fmt.Printf("%-6s %5s  %-8s %-8s %s\n", "scheme", "scale", "gunim", "browser", "gunim ink / browser ink")
	for _, s := range shots {
		page := filepath.Join(dir, s.scheme.name+".html")
		if err := os.WriteFile(page, []byte(specimenHTML(s.scheme, fonts)), 0o644); err != nil {
			return err
		}
		bpath := filepath.Join(dir, fmt.Sprintf("browser-%s-%g.png", s.scheme.name, s.scale))
		if err := render(browser, page, bpath, s.scale, grey); err != nil {
			return err
		}
		g, err := load(s.path)
		if err != nil {
			return err
		}
		b, err := load(bpath)
		if err != nil {
			return err
		}
		both := g.Bounds().Intersect(b.Bounds())
		gi, bi := ink(g, both, s.scheme), ink(b, both, s.scheme)
		fmt.Printf("%-6s %5.2f  %-8s %-8s %.3f\n", s.scheme.name, s.scale, smoothing(g, both, s.scheme), smoothing(b, both, s.scheme), gi/bi)
	}
	return nil
}

// shot is a gunim shot of one scheme at the scale its window drew at.
type shot struct {
	scheme scheme
	scale  float32
	path   string
}

// shoot opens a window for each zoom and scheme, lets it settle, and writes Client.Shot of it to
// gunim-<scheme>-<scale>.png in dir. The shot is from a real window because an offscreen window's Pixels skips the
// window's text settings (#549).
func shoot(dir string, zooms []float32, settle time.Duration) ([]shot, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(len(zooms)*len(schemes))*(settle+30*time.Second))
	defer cancel()
	var shots []shot
	var shotErr error
	err := gunim.Main(ctx, func(a *gunim.App) error {
		defer cancel()
		for _, z := range zooms {
			for _, sc := range schemes {
				var s shot
				if s, shotErr = shootOne(ctx, a, dir, z, sc, settle); shotErr != nil {
					return nil
				}
				shots = append(shots, s)
			}
		}
		return nil
	})
	if err != nil && !errors.Is(err, context.Canceled) {
		return nil, err
	}
	return shots, shotErr
}

func shootOne(ctx context.Context, a *gunim.App, dir string, zoom float32, sc scheme, settle time.Duration) (shot, error) {
	w, err := a.NewWindow(gunim.WindowOptions{
		Title:       "Ink",
		Size:        geom.Sz(pageW*zoom, pageH*zoom),
		Zoom:        zoom,
		SystemFrame: true,
		Instant:     true,
	})
	if err != nil {
		return shot{}, err
	}
	c := w.Client()
	defer c.Close()
	gunim.RegisterView(w, "specimen", func(struct{}) gunim.Node { return newSpecimen(sc) }, nil)
	if err := c.Mount(gunim.Root, "specimen", "specimen", struct{}{}); err != nil {
		return shot{}, err
	}
	select {
	case <-time.After(settle):
	case <-ctx.Done():
		return shot{}, ctx.Err()
	}
	img, err := c.Shot(ctx)
	if err != nil {
		return shot{}, err
	}
	scale := float32(img.Bounds().Dx()) / pageW
	scale = float32(math.Round(float64(scale)*100) / 100)
	path := filepath.Join(dir, fmt.Sprintf("gunim-%s-%g.png", sc.name, scale))
	f, err := os.Create(path)
	if err != nil {
		return shot{}, err
	}
	if err := errors.Join(png.Encode(f, img), f.Close()); err != nil {
		return shot{}, err
	}
	return shot{scheme: sc, scale: scale, path: path}, nil
}

// specimen paints the rows in Inter at the weight -weight asks for, shaped once.
type specimen struct {
	sc   scheme
	runs []text.Run
}

func newSpecimen(sc scheme) *specimen {
	s := &specimen{sc: sc}
	for _, r := range rows {
		s.runs = append(s.runs, text.Inter(inkWeight.w, false).Shape(r.s, r.size))
	}
	return s
}

func (s *specimen) Layout(c gunim.Constraints, _ gunim.Frame, _ gunim.Children) geom.Size {
	return c.Max
}

func (s *specimen) Paint(p *paint.Painter, _ gunim.Frame, box geom.Size, _ gunim.Children) {
	p.RRect(geom.Rect{Max: box.Point()}, 0, paint.Solid(s.sc.bg))
	for i, r := range rows {
		s.runs[i].Paint(p, geom.Pt(12, r.textAt), s.sc.fg)
	}
}

// specimenHTML is the same page as HTML, with Inter from the repo's text/fonts.
func specimenHTML(sc scheme, fonts string) string {
	hexc := func(c color.NRGBA) string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }
	var b strings.Builder
	fmt.Fprintf(&b, `<!doctype html><html><head><meta charset="utf-8"><style>
@font-face{font-family:InterInk;src:url('%s') format('truetype');font-weight:%d;}
html,body{margin:0;padding:0;background:%s;}
body{width:%dpx;height:%dpx;position:relative;overflow:hidden;}
.t{position:absolute;left:12px;white-space:pre;font-family:InterInk;font-weight:%d;color:%s;line-height:normal;}
</style></head><body>
`, fileURL(filepath.Join(fonts, inkWeight.file)), inkWeight.w.Number(), hexc(sc.bg), pageW, pageH, inkWeight.w.Number(), hexc(sc.fg))
	for _, r := range rows {
		fmt.Fprintf(&b, `<div class="t" style="top:%gpx;font-size:%gpx">%s</div>`+"\n", r.textAt, r.size, html.EscapeString(r.s))
	}
	b.WriteString("</body></html>\n")
	return b.String()
}

// fontsDir is the repo's text/fonts, found from the repo's root or from tools/parity/ink.
func fontsDir() (string, error) {
	for _, p := range []string{
		filepath.Join("text", "fonts"),
		filepath.Join("..", "..", "..", "text", "fonts"),
	} {
		if _, err := os.Stat(filepath.Join(p, "Inter-Regular.ttf")); err == nil {
			return filepath.Abs(p)
		}
	}
	return "", errors.New("no text/fonts/Inter-Regular.ttf: run from the repo's root")
}

func findBrowser() (string, error) {
	for _, n := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "chrome", "msedge"} {
		if p, err := exec.LookPath(n); err == nil {
			return p, nil
		}
	}
	for _, p := range []string{
		`C:\Program Files\Google\Chrome\Application\chrome.exe`,
		`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
		`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`,
		`C:\Program Files\Microsoft\Edge\Application\msedge.exe`,
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
	} {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", errors.New("no Chrome, Chromium or Edge found; pass -browser")
}

// render has the browser draw page at scale into out, from a profile of its own so a running browser is left
// alone.
func render(browser, page, out string, scale float32, grey bool) error {
	profile, err := os.MkdirTemp("", "gunim-ink-browser-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(profile) }()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	args := []string{
		"--headless=new", "--disable-gpu", "--hide-scrollbars",
		fmt.Sprintf("--force-device-scale-factor=%g", scale),
		fmt.Sprintf("--window-size=%d,%d", pageW, pageH),
		"--allow-file-access-from-files",
		"--user-data-dir=" + profile,
		"--virtual-time-budget=2000",
		"--screenshot=" + out,
	}
	if grey {
		args = append(args, "--disable-lcd-text")
	}
	cmd := exec.CommandContext(ctx, browser, append(args, fileURL(page))...)
	if b, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %w\n%s", browser, err, b)
	}
	return nil
}

// fileURL is the file:// URL of the absolute path p, with a drive letter on Windows as file:///C:/...
func fileURL(p string) string {
	p = filepath.ToSlash(p)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return (&url.URL{Scheme: "file", Path: p}).String()
}

func load(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return png.Decode(f)
}

func luma(c color.Color) float64 {
	r, g, b, _ := c.RGBA()
	return (0.299*float64(r) + 0.587*float64(g) + 0.114*float64(b)) / 0x101
}

// ink is the ink of img within r for text in sc.
func ink(img image.Image, r image.Rectangle, sc scheme) float64 {
	lf, lb := luma(sc.fg), luma(sc.bg)
	var sum float64
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			sum += math.Abs(luma(img.At(x, y)) - lb)
		}
	}
	return sum / math.Abs(lf-lb)
}

// smoothing says whether the text in img within r for text in sc is drawn on subpixels, from how many of its
// pixels have red and blue further apart than a blend of the text's colour and the background's has them.
func smoothing(img image.Image, r image.Rectangle, sc scheme) string {
	lf, lb := luma(sc.fg), luma(sc.bg)
	fgD, bgD := float64(sc.fg.R)-float64(sc.fg.B), float64(sc.bg.R)-float64(sc.bg.B)
	n := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			c := img.At(x, y)
			t := min(max((luma(c)-lb)/(lf-lb), 0), 1)
			cr, _, cb, _ := c.RGBA()
			if d := float64(cr>>8) - float64(cb>>8) - (t*fgD + (1-t)*bgD); math.Abs(d) > 16 {
				n++
			}
		}
	}
	if n > 50 {
		return "subpixel"
	}
	return "grey"
}

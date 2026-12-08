package main

// html.go renders the HTML specimens with headless Chrome, as tools/parity/compare renders the mockup, and sets
// each beside gunim's.

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// renderHTML writes html-<name>-<zoom>x.png for each specimen and zoom, and side-<name>-<zoom>x.png with the HTML on
// the left and gunim on the right where gunim's shot is there.
func renderHTML(dir string, specs []specimen, zooms []float32, chrome string) error {
	if chrome == "" {
		var err error
		if chrome, err = findChrome(); err != nil {
			return err
		}
	}
	pages, err := htmlFolder()
	if err != nil {
		return err
	}
	for _, s := range specs {
		for _, z := range zooms {
			out := filepath.Join(dir, fmt.Sprintf("html-%s-%gx.png", s.name, z))
			if err := chromeShot(chrome, filepath.Join(pages, s.name+".html"), out, s.w, s.h, z); err != nil {
				return err
			}
			fmt.Println(out)
			gun := filepath.Join(dir, fmt.Sprintf("gunim-%s-%gx.png", s.name, z))
			if _, err := os.Stat(gun); err != nil {
				continue
			}
			side := filepath.Join(dir, fmt.Sprintf("side-%s-%gx.png", s.name, z))
			if err := sideBySide(out, gun, side, int(8*z)); err != nil {
				return err
			}
			fmt.Println(side)
		}
	}
	return nil
}

// htmlFolder is html/, found from the repo's root or from this folder.
func htmlFolder() (string, error) {
	for _, p := range []string{filepath.Join("tools", "parity", "specimens", "c", "html"), "html"} {
		if _, err := os.Stat(filepath.Join(p, "c.css")); err == nil {
			return filepath.Abs(p)
		}
	}
	return "", errors.New("no html/c.css: run from the repo's root")
}

func findChrome() (string, error) {
	for _, n := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "chrome"} {
		if p, err := exec.LookPath(n); err == nil {
			return p, nil
		}
	}
	return "", errors.New("no Chrome or Chromium found; pass -chrome")
}

// chromeShot has Chrome draw page, w by h CSS px, at zoom into out, from a profile of its own.
func chromeShot(chrome, page, out string, w, h, zoom float32) error {
	profile, err := os.MkdirTemp("", "gunim-specimen-chrome-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(profile) }()
	// A loaded machine can take minutes over one page.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	p := filepath.ToSlash(page)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	cmd := exec.CommandContext(ctx, chrome,
		"--headless=new", "--disable-gpu", "--hide-scrollbars",
		fmt.Sprintf("--force-device-scale-factor=%g", zoom),
		fmt.Sprintf("--window-size=%d,%d", int(w), int(h)),
		"--allow-file-access-from-files",
		"--user-data-dir="+profile,
		"--virtual-time-budget=2000",
		"--screenshot="+out,
		(&url.URL{Scheme: "file", Path: p}).String(),
	)
	if b, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %w\n%s", chrome, err, b)
	}
	return nil
}

// sideBySide writes a and b next to each other, gap px apart on magenta, to out.
func sideBySide(a, b, out string, gap int) error {
	ia, err := load(a)
	if err != nil {
		return err
	}
	ib, err := load(b)
	if err != nil {
		return err
	}
	w, h := ia.Bounds().Dx()+gap+ib.Bounds().Dx(), max(ia.Bounds().Dy(), ib.Bounds().Dy())
	pic := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(pic, pic.Bounds(), image.NewUniform(color.RGBA{R: 255, B: 255, A: 255}), image.Point{}, draw.Src)
	draw.Draw(pic, ia.Bounds(), ia, image.Point{}, draw.Src)
	draw.Draw(pic, ib.Bounds().Add(image.Pt(ia.Bounds().Dx()+gap, 0)), ib, image.Point{}, draw.Src)
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	return errors.Join(png.Encode(f, pic), f.Close())
}

func load(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return png.Decode(f)
}

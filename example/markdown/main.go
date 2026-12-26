// Command markdown shows a Markdown file as the markdown package sets a document: the handbook beside it, which uses
// everything the package knows, or the file named. The theme button switches between dark and light.
//
// The package never fetches a picture. This program reads those that lie beside the file, and leaves the words for the
// rest.
//
//	CGO_ENABLED=0 go run ./example/markdown
//	CGO_ENABLED=0 go run ./example/markdown README.md
package main

import (
	"context"
	_ "embed"
	"flag"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/markdown"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/syntax"
	"github.com/marrasen/gunim/widget"
)

//go:embed handbook.md
var handbook string

type (
	// Page is the document shown, and the folder its pictures are in, or none.
	Page struct{ Text, Dir string }
	// ThemeToggled travels when the theme button is pressed.
	ThemeToggled struct{}
)

func init() {
	gunim.RegisterType[Page]("markdown.page")
	gunim.RegisterType[ThemeToggled]("markdown.theme")
}

func main() {
	runFor := flag.Duration("for", 0, "quit after this long; zero runs until the window closes")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if *runFor > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, *runFor)
		defer cancel()
	}
	if err := run(ctx, flag.Arg(0)); err != nil {
		log.Print(err)
	}
}

func run(ctx context.Context, name string) error {
	page := Page{Text: handbook}
	title := "The Tidewater handbook"
	if name != "" {
		data, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		page, title = Page{Text: string(data), Dir: filepath.Dir(name)}, filepath.Base(name)
	}
	return gunim.Main(ctx, func(a *gunim.App) error {
		w, err := a.NewWindow(gunim.WindowOptions{Title: title, Size: geom.Sz(820, 900), Root: widget.NewSurface()})
		if err != nil {
			return err
		}
		w.RegisterTheme(widget.Dark())
		w.RegisterTheme(widget.Light())
		gunim.RegisterView(w, "page", buildPage, nil)
		return serve(ctx, w.Client(), page)
	})
}

// buildPage returns the document in a view that scrolls, under a bar with the theme button.
func buildPage(p Page) gunim.Node {
	doc := markdown.New(p.Text)
	doc.Density = markdown.Document
	doc.Highlight = syntax.ForLang
	doc.Image = func(src string) *paint.Image { return picture(p.Dir, src) }

	sun := widget.NewIconButton(icon.Sun, "Switch theme")
	sun.OnClick = widget.Sends(ThemeToggled{})
	bar := widget.Row(widget.NewSpacer(), sun)
	scroll := widget.NewScroll(widget.NewPad(doc))
	col := widget.Column(bar, scroll).Grow(scroll, 1)
	col.Cross = widget.CrossStretch
	return col
}

// picture reads the picture src names in dir, or returns nil: for one on the web, outside dir, or not there.
func picture(dir, src string) *paint.Image {
	u, err := url.Parse(src)
	if dir == "" || err != nil || u.Scheme != "" || u.Host != "" || !filepath.IsLocal(filepath.FromSlash(u.Path)) {
		return nil
	}
	f, err := os.Open(filepath.Join(dir, filepath.FromSlash(u.Path)))
	if err != nil {
		return nil
	}
	defer func() { _ = f.Close() }()
	m, _, err := image.Decode(f)
	if err != nil {
		return nil
	}
	return paint.NewImage(m)
}

func serve(ctx context.Context, c gunim.Client, page Page) error {
	if err := c.Mount(gunim.Root, "page", "page", page); err != nil {
		return err
	}
	light := false
	for {
		select {
		case <-ctx.Done():
			return nil
		case ev, ok := <-c.Intents():
			if !ok {
				return c.Err()
			}
			switch v := ev.Intent.(type) {
			case ThemeToggled:
				light = !light
				if err := c.SetTheme(map[bool]string{false: "dark", true: "light"}[light]); err != nil {
					return err
				}
			case markdown.Link:
				if err := c.OpenLink(v.URL); err != nil {
					log.Print(err)
				}
			}
		}
	}
}

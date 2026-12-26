package widget

import (
	"image"
	"image/color"
	"image/draw"
	"strings"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/theme"
)

// searchResults are what a search for "seed" finds in a folder's files, each name with the part that matched in
// the mark's colour.
func searchResults() gunim.Node {
	row := func(ic *icon.Icon, name, where, size string) gunim.Node {
		r := NewListRow(name, where)
		r.Lead, r.End = ic, size
		r.TitleMarks = matches(name, "seed")
		return r
	}
	return NewScroll(Column(
		row(icon.FileSpreadsheet, "Seed order.ods", "Field notes › Garden", "48 KB"),
		row(icon.FileText, "Seed swap with the neighbours.txt", "Field notes", "2 KB"),
		row(icon.Folder, "Seeds 2026", "Field notes › Garden", ""),
		row(icon.FileImage, "Seedlings in the window.jpg", "Cabin 2026", "3.4 MB"),
		row(icon.FileText, "Seed catalogue notes.md", "Field notes › Reading", "11 KB"),
	))
}

// matches marks each place query stands in name, in any case. The names here are in ASCII, whose small letters
// take as many bytes as their capitals, so the bytes of the name in small letters stand where the name's do.
func matches(name, query string) []TextMark {
	var out []TextMark
	low := strings.ToLower(name)
	for at := 0; ; {
		i := strings.Index(low[at:], query)
		if i < 0 {
			return out
		}
		out = append(out, TextMark{Start: at + i, End: at + i + len(query)})
		at += i + len(query)
	}
}

// The real renderer draws the search bar in a page's top bar's place, and its page open with a query, the results
// under it and the room the keyboard takes, shown grey, at 412 wide, and at 360 with the text twice its size, light
// and dark.
func TestSearchBarPictures(t *testing.T) {
	large := func(th theme.Theme) theme.Theme { return theme.ScaleText(th.With(Touch()...), 2) }
	for _, c := range []struct {
		name string
		th   theme.Theme
		size geom.Size
		open bool
	}{
		{"bar-light.png", Light().With(Touch()...), geom.Sz(412, 760), false},
		{"bar-dark.png", Dark().With(Touch()...), geom.Sz(412, 760), false},
		{"open-light.png", Light().With(Touch()...), geom.Sz(412, 760), true},
		{"open-dark.png", Dark().With(Touch()...), geom.Sz(412, 760), true},
		{"bar-large-light.png", large(Light()), geom.Sz(360, 760), false},
		{"bar-large-dark.png", large(Dark()), geom.Sz(360, 760), false},
		{"open-large-light.png", large(Light()), geom.Sz(360, 760), true},
		{"open-large-dark.png", large(Dark()), geom.Sz(360, 760), true},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := NewSearchBar("Search Field notes", NewSearchPage(searchResults()))
			b.Lead = LeadMenu
			b.Action = BarAction{Key: "voice", Icon: icon.Mic, Label: "Search by voice"}
			rows := folderRows()
			kids := make([]gunim.Node, 0, 1+len(rows))
			kids = append(kids, b)
			kids = append(kids, rows...)
			g := &grab{child: Column(kids...)}
			w := gunimtest.NewWith(t, gunim.WindowOptions{Size: c.size, Root: NewSurface(), Theme: c.th})
			w.Offscreen().SetSafeArea(geom.Insets{Top: 24})
			gunim.RegisterView(w, "page", func(struct{}) gunim.Node { return g }, nil)
			if err := w.Client().Mount(gunim.Root, "page", "page", struct{}{}); err != nil {
				t.Fatal(err)
			}
			w.TimeByFrames(true)
			run := func(n int) {
				for range n {
					w.Frame(time.Second / 60)
				}
			}
			run(5)
			if c.open {
				b.Open(g.ui)
				run(60)
				w.Offscreen().SetKeyboardCover(c.size.H * 0.4)
				w.Input(input.TextInput{Text: "seed"})
			}
			run(30)
			img := gunimtest.Pixels(t, w)
			if c.open {
				// The system draws its keyboard over the room the page leaves it: a grey band stands for it here.
				out := image.NewRGBA(img.Bounds())
				draw.Draw(out, out.Bounds(), img, img.Bounds().Min, draw.Src)
				b := out.Bounds()
				top := b.Max.Y - int(float32(b.Dy())*0.4)
				draw.Draw(out, image.Rect(b.Min.X, top, b.Max.X, b.Max.Y), image.NewUniform(color.RGBA{0x8a, 0x90, 0x9c, 0xff}),
					image.Point{}, draw.Src)
				img = out
			}
			phoneShot(t, "search-"+c.name, img)
		})
	}
}

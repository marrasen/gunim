package widget

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// meadow is a made-up photo's thumbnail: a sky over a field.
func meadow() *paint.Image {
	m := image.NewNRGBA(image.Rect(0, 0, 64, 48))
	for y := range 48 {
		for x := range 64 {
			c := color.NRGBA{R: uint8(90 + y*2), G: uint8(150 + y), B: 230 - uint8(y*2), A: 0xff}
			if y > 30-x/8 {
				c = color.NRGBA{R: uint8(60 + x/2), G: uint8(140 + y), B: 70, A: 0xff}
			}
			m.SetNRGBA(x, y, c)
		}
	}
	return paint.NewImage(m)
}

// folderRows are a folder's rows: folders, files of a few kinds and a photo, one of them picked.
func folderRows() []gunim.Node {
	folder := func(name, detail string) *ListRow {
		r := NewListRow(name, detail)
		r.Lead, r.EndIcon = icon.Folder, icon.ChevronRight
		return r
	}
	file := func(ic *icon.Icon, name, detail, size string) *ListRow {
		r := NewListRow(name, detail)
		r.Lead, r.End = ic, size
		return r
	}
	photo := file(nil, "Meadow at dawn.jpg", "12 Apr 2026", "3.1 MB")
	photo.Picture = meadow()
	picked := file(icon.FileSpreadsheet, "Seed order.ods", "Changed 2 May 2026", "48 KB")
	picked.RowState(RowState{Selected: true, Focused: true})
	return []gunim.Node{
		folder("Field notes", "214 items"),
		folder("Receipts", "38 items"),
		file(icon.FileText, "Insurance papers for the house.pdf", "Changed 3 May 2026", "2.4 MB"),
		photo,
		picked,
		file(icon.FileMusic, "Morning birds.flac", "28 Mar 2026", "41 MB"),
		NewListRow("Trash", ""),
	}
}

// The real renderer draws a folder's rows in light, dark and a contrast theme, with the text twice its size, and in
// a desktop's wide window.
func TestListRowPictures(t *testing.T) {
	for _, c := range []struct {
		name string
		th   theme.Theme
		size geom.Size
	}{
		{"listrow-light.png", Light().With(Touch()...), geom.Sz(412, 600)},
		{"listrow-dark.png", Dark().With(Touch()...), geom.Sz(412, 600)},
		{"listrow-large-light.png", theme.ScaleText(Light().With(Touch()...), 2), geom.Sz(412, 900)},
		{"listrow-contrast.png", ForLook(Dark(), gunim.SystemLook{TextScale: 1, Contrast: &blackContrast}).With(Touch()...),
			geom.Sz(412, 600)},
		{"listrow-desktop.png", Light(), geom.Sz(900, 420)},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := &grab{child: NewScroll(Column(folderRows()...))}
			w := gunimtest.NewWith(t, gunim.WindowOptions{Size: c.size, Root: NewSurface(), Theme: c.th})
			gunim.RegisterView(w, "page", func(struct{}) gunim.Node { return g }, nil)
			if err := w.Client().Mount(gunim.Root, "page", "page", struct{}{}); err != nil {
				t.Fatal(err)
			}
			w.TimeByFrames(true)
			for range 30 {
				w.Frame(time.Second / 60)
			}
			phoneShot(t, c.name, gunimtest.Pixels(t, w))
		})
	}
}

package widget

import (
	"fmt"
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

// photo is a tile that draws a made-up picture: a gradient of two colours chosen by its place.
type photo struct{ i int }

func (*photo) Layout(c gunim.Constraints, _ gunim.Frame, _ gunim.Children) geom.Size { return c.Max }

func (ph *photo) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	hues := []color.NRGBA{
		{R: 0x2e, G: 0x6b, B: 0x8f, A: 0xff}, {R: 0xe0, G: 0xa4, B: 0x58, A: 0xff}, {R: 0x5c, G: 0x8a, B: 0x4f, A: 0xff},
		{R: 0xb8, G: 0x5c, B: 0x6e, A: 0xff}, {R: 0xf2, G: 0xe8, B: 0xd5, A: 0xff}, {R: 0x3b, G: 0x3f, B: 0x58, A: 0xff},
	}
	a, b := hues[ph.i%len(hues)], hues[(ph.i*7+3)%len(hues)]
	p.RRect(geom.Rect{Max: box.Point()}, TileRadius.Get(f.Theme), paint.Fill{Gradient: &paint.Gradient{
		From: geom.Pt(0, 0), To: geom.Pt(box.W, box.H), Start: a, End: b}})
}

// shotThemes are the themes gunim ships, and the light one with the text twice its size.
func shotThemes() []struct {
	name string
	th   theme.Theme
} {
	return []struct {
		name string
		th   theme.Theme
	}{
		{"dark", Dark().With(Touch()...)},
		{"light", Light().With(Touch()...)},
		{"contrast", contrastThemes()["Night sky"].With(Touch()...)},
		{"light-text200", theme.ScaleText(Light().With(Touch()...), 2)},
	}
}

// stageShot mounts root in a window of size in th, with its time kept by frames, and returns its UI.
func stageShot(t *testing.T, root gunim.Node, size geom.Size, th theme.Theme) (*gunim.Window, *grab, func(int)) {
	t.Helper()
	w := gunimtest.NewWith(t, gunim.WindowOptions{Size: size, Root: NewSurface(), Theme: th})
	g := &grab{child: root}
	gunim.RegisterView(w, "shot", func(struct{}) gunim.Node { return g }, nil)
	if err := w.Client().Mount(gunim.Root, "shot", "shot", struct{}{}); err != nil {
		t.Fatal(err)
	}
	w.TimeByFrames(true)
	run := func(n int) {
		for range n {
			w.Frame(time.Second / 60)
		}
	}
	run(2)
	return w, g, run
}

// The real renderer draws each tile's check box while a finger selects: a ring in white on a shade over a tile not
// selected, and a disc in the accent with a tick over one selected; and each row of a list stands aside for its own.
func TestTouchSelectionDrawsItsCheckBoxes(t *testing.T) {
	for _, c := range shotThemes() {
		t.Run(c.name, func(t *testing.T) {
			g := NewTileGrid(geom.Sz(128, 128))
			g.Tile = func(i int) gunim.Node { return &photo{i} }
			g.TouchSelect = true
			g.HeaderHeight = 48
			g.Header = func(k int) gunim.Node {
				l := NewLabel([]string{"Today", "Yesterday", "Last week"}[k%3])
				return NewPad(l)
			}
			g.SetLen(60, nil)
			g.SetGroups([]int{0, 7, 20}, nil)
			w, ui, run := stageShot(t, g, geom.Sz(412, 915), c.th)
			g.SetSelected([][2]int{{1, 3}, {8, 9}, {10, 12}}, 8, ui.ui)
			g.SetSelecting(true, ui.ui)
			run(40)
			img := gunimtest.Pixels(t, w)
			phoneShot(t, "select-grid-"+c.name+".png", img)
			live := theme.NewLive(c.th)
			sel := g.checkRect(1, g.TileRect(1), live)
			if got := img.At(int(sel.Center().X), int(sel.Min.Y+3)); !colourNear(got, colorOr(TileCheck, Accent, live), 24) {
				t.Errorf("the check box of a tile selected is %v, want the accent", got)
			}
			off := g.checkRect(0, g.TileRect(0), live)
			if got := img.At(int(off.Center().X), int(off.Min.Y+1)); !colourNear(got, color.White, 40) {
				t.Errorf("the ring of a tile not selected is %v, want white", got)
			}

			l := NewList()
			l.Multi, l.TouchSelect = true, true
			names := []string{"Holiday", "Receipts", "Notes.md", "Garden.jpg", "Budget.ods", "Music", "Letter.pdf",
				"Scan 12.png", "Recipes", "Plans.odt", "Old phone", "Tax 2025.pdf"}
			Sync(l, nil, keys(len(names)), func(k Key) Key { return k }, func(k Key) gunim.Node {
				var i int
				fmt.Sscan(string(k), &i)
				ic := icon.File
				if i%5 == 0 || i%5 == 1 {
					ic = icon.Folder
				}
				name := NewLabel(names[i])
				when := NewLabel(fmt.Sprintf("%d Dec · %d.%d MB", 24-i, i+1, i*3%10))
				when.Size, when.Color = CaptionSize, CaptionInk
				return NewPad(Row(NewIcon(ic, ""), Column(name, when)))
			}, nil)
			lw, lui, lrun := stageShot(t, NewScroll(l), geom.Sz(412, 915), c.th)
			l.SetSelectedKeys([]Key{"1", "2", "5"}, lui.ui)
			l.SetSelecting(true, lui.ui)
			lrun(40)
			limg := gunimtest.Pixels(t, lw)
			phoneShot(t, "select-list-"+c.name+".png", limg)
			if l.gutter(live) < SelectCheckSize.Get(live) {
				t.Errorf("the rows stand %.0f aside, less than a check box", l.gutter(live))
			}
		})
	}
}

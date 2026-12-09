package gallery

import (
	"fmt"
	"image/color"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
	"github.com/marrasen/gunim/widget"
)

// The vocabulary of the progress dialog's card.
type (
	// ExportAsked travels when the user presses Export.
	ExportAsked struct{}
	// Export is the state of the progress dialog: Done of Of files written.
	Export struct{ Done, Of int }
	// ExportStopped travels when the user stops the export.
	ExportStopped struct{}
)

func init() {
	gunim.RegisterType[ExportAsked]("gallery.export")
	gunim.RegisterType[Export]("gallery.export.state")
	gunim.RegisterType[ExportStopped]("gallery.export.stopped")
}

// registerExport registers the progress dialog's view: it says which file it writes, and how far it has got.
func registerExport(w *gunim.Window) {
	gunim.RegisterView(w, "export",
		func(s Export) *widget.ProgressDialog {
			d := widget.NewProgressDialog("Exporting the notes")
			d.OnDismiss = widget.Sends(ExportStopped{})
			showExport(d, s, nil)
			return d
		}, showExport)
}

// showExport shows s in d.
func showExport(d *widget.ProgressDialog, s Export, u *gunim.UI) {
	if s.Done <= 0 {
		d.SetStatus("Counting the notes", u)
		d.SetValue(-1, u)
		return
	}
	d.SetStatus(fmt.Sprintf("Writing note %d", s.Done), u)
	d.SetCount(fmt.Sprintf("%d of %d", s.Done, s.Of), u)
	d.SetValue(float32(s.Done)/float32(s.Of), u)
}

// export runs a pretend export in the dialog, a note a fifth of a second after a second of counting, and takes the
// dialog away once it is done. A stop closed on the way ends it; the dialog has closed itself then. It closes done as
// it returns.
func export(c gunim.Client, stop <-chan struct{}, done chan<- struct{}) {
	defer close(done)
	const of = 12
	tick := time.NewTicker(time.Second / 5)
	defer tick.Stop()
	for n := -5; n <= of; n++ {
		select {
		case <-stop:
			return
		case <-tick.C:
		}
		if n > 0 {
			_ = c.Update("export", Export{Done: n, Of: of})
		}
	}
	_ = c.Unmount("export")
}

// moreWidgets lays out a card of the widgets taken from marrdaw: a row of swatches, pages whose height glides, a
// grid with scroll bars of its own, and a button that opens a progress dialog.
func moreWidgets() *widget.Card {
	swatches := widget.NewSwatchRow(
		widget.Swatch{Color: color.NRGBA{R: 0xf2, G: 0x6d, B: 0x5b, A: 0xff}, Name: "Coral"},
		widget.Swatch{Color: color.NRGBA{R: 0xf5, G: 0xb9, B: 0x42, A: 0xff}, Name: "Amber"},
		widget.Swatch{Color: color.NRGBA{R: 0x6c, G: 0xc6, B: 0x6e, A: 0xff}, Name: "Leaf"},
		widget.Swatch{Color: color.NRGBA{R: 0x4f, G: 0xa3, B: 0xf7, A: 0xff}, Name: "Sky"},
		widget.Swatch{Color: color.NRGBA{R: 0xa9, G: 0x7c, B: 0xf2, A: 0xff}, Name: "Violet"},
		widget.Swatch{Color: color.NRGBA{R: 0x16, G: 0x18, B: 0x1e, A: 0xff}, Name: "Night"},
	)
	swatches.Label = "Tag colour"

	short := widget.NewLabel("A short page.")
	tall := widget.NewLabel("A taller page, of three paragraphs.\n\nThe height glides between the two as they " +
		"cross-fade, and what stands under the pages moves with it.\n\nPress the button again to go back.")
	pages := widget.NewPages(short)
	pages.GlideHeight = true
	turn := widget.NewButton("Turn the page")
	turn.OnClick = func(u *gunim.UI) gunim.Intent {
		if pages.Page() == gunim.Node(short) {
			pages.Show(tall, geom.Pt(0, 1), u)
		} else {
			pages.Show(short, geom.Pt(0, -1), u)
		}
		return nil
	}

	export := widget.NewButton("Export")
	export.OnClick = widget.Sends(ExportAsked{})

	grid := widget.NewSized(widget.NewScrollBars(newCellGrid()), 0, 180)
	col := widget.Column(swatches, widget.Row(turn, export), pages, grid)
	col.Cross = widget.CrossStretch
	return widget.NewCard(col)
}

// gridCell is how large a cell of the cell grid is, gridGap the room between two, and gridRadius how round each is;
// gridCells is how many it has each way.
var (
	gridCell   = theme.Length("gallery.grid.cell", 48)
	gridGap    = theme.Length("gallery.grid.gap", 2)
	gridRadius = theme.Length("gallery.grid.radius", 4)
)

const gridCells = 40

// cellGrid is a grid of cells that scrolls itself both ways, by the wheel, as a timeline or a map does. It draws the
// cells in view, and is carried from frame to frame while its scroll stands.
type cellGrid struct {
	x, y *anim.Float
	box  geom.Size
	cell float32
}

func newCellGrid() *cellGrid { return &cellGrid{x: anim.NewFloat(0), y: anim.NewFloat(0), cell: 48} }

// ScrollSpan implements [widget.BarView].
func (g *cellGrid) ScrollSpan() widget.ScrollSpan {
	return widget.ScrollSpan{Window: geom.Rect{Max: g.box.Point()},
		Content: geom.Sz(gridCells*g.cell, gridCells*g.cell), At: geom.Pt(g.x.Value(), g.y.Value()),
		Ahead: geom.Pt(g.x.Target()-g.x.Value(), g.y.Target()-g.y.Value())}
}

// reach is how far the grid scrolls each way.
func (g *cellGrid) reach() geom.Point {
	return geom.Pt(max(gridCells*g.cell-g.box.W, 0), max(gridCells*g.cell-g.box.H, 0))
}

// ScrollBarTo implements [widget.BarView].
func (g *cellGrid) ScrollBarTo(axis widget.Axis, to float32, m anim.Motion, _ *gunim.UI) {
	f, far := g.y, g.reach().Y
	if axis == widget.Horizontal {
		f, far = g.x, g.reach().X
	}
	to = max(0, min(to, far))
	if m == nil {
		f.Jump(to)
		return
	}
	f.Animate(to, m)
}

// Handle implements [gunim.Handler]: the wheel scrolls the grid, across with Shift.
func (g *cellGrid) Handle(e input.Event, u *gunim.UI) bool {
	s, ok := e.(input.Scroll)
	if !ok {
		return false
	}
	d := s.Delta
	if s.Mods.Has(input.ModShift) && d.X == 0 {
		d = geom.Pt(d.Y, 0)
	}
	reach := g.reach()
	to := geom.Pt(max(0, min(g.x.Target()-d.X, reach.X)), max(0, min(g.y.Target()-d.Y, reach.Y)))
	if to.X == g.x.Target() && to.Y == g.y.Target() {
		return false
	}
	g.x.Animate(to.X, widget.Quick.Get(u.Theme()))
	g.y.Animate(to.Y, widget.Quick.Get(u.Theme()))
	u.Invalidate()
	return true
}

// ScrollsAlong implements [gunim.WheelScroller].
func (g *cellGrid) ScrollsAlong(geom.Point) bool { return true }

// Step implements [gunim.Animator].
func (g *cellGrid) Step(dt time.Duration) bool {
	x := g.x.Step(dt)
	y := g.y.Step(dt)
	return x || y
}

// SteadyKey implements [gunim.Steady]: the grid draws the same while its scroll, its size and the theme stand.
func (g *cellGrid) SteadyKey(f gunim.Frame) (any, bool) {
	type key struct {
		at  geom.Point
		box geom.Size
		th  *theme.Live
	}
	return key{geom.Pt(g.x.Value(), g.y.Value()), g.box, f.Theme}, true
}

// Layout implements [gunim.Node].
func (g *cellGrid) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	g.box, g.cell = c.Max, gridCell.Get(f.Theme)
	return c.Max
}

// Paint implements [gunim.Node]: the cells in view, a checker of the card's fill and the button's.
func (g *cellGrid) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	th := f.Theme
	defer p.Layer(paint.LayerOpts{Bounds: geom.Rect{Max: box.Point()}, Clip: true, Opacity: 1})()
	at := geom.Pt(g.x.Value(), g.y.Value())
	c0, r0 := int(at.X/g.cell), int(at.Y/g.cell)
	gap, radius := gridGap.Get(th), gridRadius.Get(th)
	fills := [2]paint.Fill{paint.Solid(widget.ButtonFill.Get(th)), paint.Solid(widget.ButtonHover.Get(th))}
	for r := r0; r < gridCells && float32(r)*g.cell-at.Y < box.H; r++ {
		for c := c0; c < gridCells && float32(c)*g.cell-at.X < box.W; c++ {
			cell := geom.Rc(float32(c)*g.cell-at.X+gap/2, float32(r)*g.cell-at.Y+gap/2, g.cell-gap, g.cell-gap)
			p.RRect(cell, radius, fills[(r+c)%2])
		}
	}
}

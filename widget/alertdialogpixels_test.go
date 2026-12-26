package widget

import (
	"fmt"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/theme"
)

// deleteDialog asks before two files are deleted, with a red button.
func deleteDialog() *AlertDialog {
	d := NewAlertDialog("Delete 2 items?", nil)
	d.Icon = icon.Trash2
	d.Text = "Budget 2027.ods and Boiler manual.pdf leave this folder. Time travel can bring them back, from any day they were here."
	d.SetButtons([]DialogButton{{Label: "Cancel"}, {Label: "Delete", Danger: true}}, nil)
	return d
}

// renameDialog renames a file in a field.
func renameDialog() (*AlertDialog, *TextField) {
	f := NewTextField()
	f.SetText("Lease agreement.pdf", nil)
	d := NewAlertDialog("Rename", f)
	d.Icon = icon.Pencil
	d.Text = "The old name stays in its versions."
	d.SetButtons([]DialogButton{{Label: "Cancel"}, {Label: "Rename", Main: true}}, nil)
	return d, f
}

// alertPage is a page of rows for a dialog to stand over.
func alertPage() gunim.Node {
	rows := make([]gunim.Node, 0, 30)
	for i := range 30 {
		rows = append(rows, NewLabel(fmt.Sprintf("File %d.pdf", i+1)))
	}
	return NewPad(Column(rows...))
}

// The real renderer draws a dialog that deletes and one that renames, over a phone's page, in light and dark, with
// the text twice its size, and on a short screen with the keyboard up.
func TestAlertDialogPictures(t *testing.T) {
	for _, c := range []struct {
		name     string
		th       theme.Theme
		size     geom.Size
		rename   bool
		keyboard float32
	}{
		{"alert-delete-light.png", Light().With(Touch()...), geom.Sz(412, 640), false, 0},
		{"alert-delete-dark.png", Dark().With(Touch()...), geom.Sz(412, 640), false, 0},
		{"alert-rename-light.png", Light().With(Touch()...), geom.Sz(412, 640), true, 0},
		{"alert-rename-keyboard-dark.png", Dark().With(Touch()...), geom.Sz(412, 640), true, 300},
		{"alert-delete-large-light.png", theme.ScaleText(Light().With(Touch()...), 2), geom.Sz(412, 640), false, 0},
		{"alert-delete-desktop.png", Light(), geom.Sz(412, 640), false, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := &grab{child: alertPage()}
			w := gunimtest.NewWith(t, gunim.WindowOptions{Size: c.size, Root: NewSurface(), Theme: c.th})
			gunim.RegisterView(w, "page", func(struct{}) gunim.Node { return g }, nil)
			if err := w.Client().Mount(gunim.Root, "page", "page", struct{}{}); err != nil {
				t.Fatal(err)
			}
			if c.keyboard > 0 {
				w.Offscreen().SetKeyboardCover(c.keyboard)
			}
			w.TimeByFrames(true)
			run := func(n int) {
				for range n {
					w.Frame(time.Second / 60)
				}
			}
			run(3)
			var d *AlertDialog
			if c.rename {
				d, _ = renameDialog()
			} else {
				d = deleteDialog()
			}
			g.ui.Insert(g.ui.Root(), d)
			run(60)
			phoneShot(t, c.name, gunimtest.Pixels(t, w))
		})
	}
}

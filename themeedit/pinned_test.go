package themeedit

import (
	"image/color"
	"testing"
	"time"

	"github.com/marrasen/gunim/theme"
	"github.com/marrasen/gunim/widget"
)

// The preview and the editor's own parts wear the theme edited as it stands alone: under a window whose theme sets
// the text scale, less motion, the ink and a dropdown's fill, they keep the user's text size and less motion, and
// take nothing else from the window.
// A size of text whose zero default means it follows another, as a toast's body follows the text size, follows it.
func TestThePreviewTakesOnlyTheUsersScalesFromTheWindow(t *testing.T) {
	e := New(Options{Base: widget.Dark()})
	red := color.NRGBA{R: 0xff, A: 0xff}
	window := theme.NewLive(theme.ScaleText(widget.Dark().With(theme.Set(widget.Ink, red),
		theme.Set(widget.DropdownFill, red), theme.Set(theme.Scale, float32(0))), 2))
	editor, preview := e.themed.ThemeScope(), e.preview.themed.ThemeScope()
	editor.Under(window)
	preview.Under(editor)
	for name, scope := range map[string]*theme.Live{"the editor": editor, "the preview": preview} {
		if got, want := widget.TextSize.Get(scope), widget.TextSize.Default()*2; got != want {
			t.Errorf("in %s, the text size is %v, want the window's scale on it: %v", name, got, want)
		}
		body := widget.ToastBodySize.Or(widget.TextSize)
		if got, want := body.Get(scope), widget.TextSize.Default()*2; got != want {
			t.Errorf("in %s, a toast's body is %v, want %v", name, got, want)
		}
		if got := theme.Scale.Get(scope); got != 0 {
			t.Errorf("in %s, the animation scale is %v, want the window's less motion: 0", name, got)
		}
		if got := widget.Ink.Get(scope); got != widget.Ink.Default() {
			t.Errorf("in %s, the ink is %v, want its default %v, not the window's", name, got, widget.Ink.Default())
		}
		if got := widget.DropdownFill.Or(widget.ButtonFill).Get(scope); got != widget.ButtonFill.Default() {
			t.Errorf("in %s, a dropdown's fill is %v, want the button's %v, not the window's", name, got,
				widget.ButtonFill.Default())
		}
	}
}

// A token read with a fallback, as a dropdown's fill falls back to a button's, keeps following it in the preview: a
// theme that sets the button's fill and leaves the dropdown's out has the preview's dropdowns in the button's fill,
// as they are outside the editor (gunim#720). An edit to the dropdown's own fill shows, and a reset hands it back.
func TestThePreviewKeepsATokenFollowingItsFallback(t *testing.T) {
	pink := color.NRGBA{R: 0xf6, G: 0xd5, B: 0xe0, A: 0xff}
	plum := color.NRGBA{R: 0x5a, G: 0x2a, B: 0x4a, A: 0xff}
	marshmallow := theme.Make("Marshmallow", theme.Set(widget.ButtonFill, pink))
	e := New(Options{Base: marshmallow})
	editor, preview := e.themed.ThemeScope(), e.preview.themed.ThemeScope()
	window := theme.NewLive(marshmallow)
	editor.Under(window)
	preview.Under(editor)
	fill := widget.DropdownFill.Or(widget.ButtonFill)
	settle := func() {
		for range 600 {
			a := editor.Step(time.Second / 120)
			if b := preview.Step(time.Second / 120); !a && !b {
				return
			}
		}
	}
	for name, scope := range map[string]*theme.Live{"the editor": editor, "the preview": preview} {
		if got := fill.Get(scope); got != pink {
			t.Errorf("in %s, a dropdown's fill is %v, want the button's %v", name, got, pink)
		}
	}
	if err := e.Set(widget.DropdownFill.Key(), plum, true, nil); err != nil {
		t.Fatal(err)
	}
	settle()
	if got := fill.Get(preview); got != plum {
		t.Errorf("with the dropdown's fill set, the preview's is %v, want %v", got, plum)
	}
	if got := e.Overrides().Keys(); len(got) != 1 || got[0] != widget.DropdownFill.Key() {
		t.Errorf("the editor keeps %v, want the one value edited", got)
	}
	e.Reset(widget.DropdownFill.Key(), nil)
	settle()
	if got := fill.Get(preview); got != pink {
		t.Errorf("reset, the preview's dropdown fill is %v, want the button's %v again", got, pink)
	}
}

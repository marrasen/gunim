package widget

import (
	"testing"

	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// An app's own dialog card sets its title in the face a stock dialog sets its title in: the bold face by default,
// the theme's DialogTitleFont where it sets one, and its Font where it sets Font and leaves BoldFont.
func TestAnAppsDialogTitleTakesTheStockDialogsFace(t *testing.T) {
	mono := MonoFont.Default()
	for _, c := range []struct {
		name string
		th   theme.Theme
		want *text.Face
	}{
		{"the default theme", Dark(), BoldFont.Default()},
		{"a theme with a title font", Dark().With(theme.Set(DialogTitleFont, mono)), mono},
		{"a theme with a font of its own", theme.Make("app", theme.Set(Font, mono)), mono},
	} {
		th := theme.NewLive(c.th)
		title := NewDialogTitle("Rendering")
		got, stock := title.faceIn(th), (&Dialog{}).titleFace(th)
		if got != c.want || stock != c.want {
			t.Errorf("in %s the app's title is set in %v and a dialog's in %v, want both in %v", c.name, got, stock, c.want)
		}
		if title.Size.Get(th) != DialogTitleSize.Get(th) || title.Color.Get(th) != Ink.Get(th) {
			t.Errorf("in %s the app's title is %v in %v, want the dialog's %v in Ink", c.name, title.Size.Get(th),
				title.Color.Get(th), DialogTitleSize.Get(th))
		}
	}
}

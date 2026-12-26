package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/widget"
)

// place is a test's patch that opens a place.
type place struct{ i int }

// The third place says how much of the user's photos the program sees, and its button asks until it sees all. With
// GUNIM_SHOTS set, it writes a picture of each answer there, in the dark theme and the light one.
func TestThePhotosPageShowsWhatTheProgramSees(t *testing.T) {
	for _, dark := range []bool{true, false} {
		th := widget.Light().With(widget.Touch()...)
		name := "light"
		if dark {
			th, name = widget.Dark().With(widget.Touch()...), "dark"
		}
		w := gunimtest.NewWith(t, gunim.WindowOptions{Size: geom.Sz(390, 520), Root: widget.NewSurface(), Theme: th})
		var v *phone
		gunim.RegisterView(w, "phone", func(answer) *phone { v = newPhone(); return v },
			func(v *phone, s answer, u *gunim.UI) { v.answered(s, u) })
		c := w.Client()
		if err := c.Mount(gunim.Root, "phone", "phone", answer{}); err != nil {
			t.Fatal(err)
		}
		w.TimeByFrames(true)
		run := func(n int) {
			for range n {
				w.Frame(time.Second / 60)
			}
		}
		run(2)
		gunim.RegisterPatch(w, "phone", func(_ gunim.Node, p place, u *gunim.UI) { v.SetSelected(p.i, u) })
		if err := c.Patch("phone", place{2}); err != nil {
			t.Fatal(err)
		}
		run(30)
		for _, c2 := range []struct {
			access, places gunim.Access
			says           string
			ask            bool
		}{
			{gunim.AccessNone, gunim.AccessNone, "none of your photos", true},
			{gunim.AccessLimited, gunim.AccessAll, "only the photos you picked", true},
			{gunim.AccessAll, gunim.AccessAll, "all your photos", false},
		} {
			if err := c.Update("phone", answer{Photos: true, Access: c2.access, Places: c2.places}); err != nil {
				t.Fatal(err)
			}
			run(10)
			if !strings.Contains(v.photos.Text, c2.says) || v.pick.Disabled == c2.ask {
				t.Errorf("%v: the page says %q, and the button asks: %v", c2.access, v.photos.Text, !v.pick.Disabled)
			}
			if dir := os.Getenv("GUNIM_SHOTS"); dir != "" {
				gunimtest.WritePNG(t, filepath.Join(dir, "photos-"+c2.access.String()+"-"+name+".png"), gunimtest.Pixels(t, w))
			}
		}
	}
}

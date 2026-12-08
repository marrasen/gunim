package widget

import (
	"image/color"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// paintPaletteRow paints the palette's row for item i on its own, and returns its ops.
func paintPaletteRow(c *paletteCard, i int) []paint.Op {
	r := newPaletteRow(c, c.p.keyOf(i))
	var p paint.Painter
	r.Paint(&p, gunim.Frame{}, geom.Sz(500, PaletteRowHeight.Default()), gunim.Children{})
	return p.Ops()
}

// titleX returns where the first text a row draws starts.
func titleX(t *testing.T, ops []paint.Op) float32 {
	t.Helper()
	for _, op := range ops {
		if o, ok := op.(*paint.TextOp); ok {
			return o.Transform.C
		}
	}
	t.Fatal("the row drew no text")
	return 0
}

func TestPaletteTitlesLineUpAfterAColumnForIcons(t *testing.T) {
	w, o, run := newPaletteStage(t)
	o.p.Items[1].Icon = icon.Columns2
	o.p.Items[2].Icon = icon.Rows2
	focusOpener(w, run)
	w.Input(input.KeyPress{Key: input.KeyF1})
	run(20)
	c := o.p.card
	pad, room := MenuRowPadding.Default(), IconSize.Default()+IconGap.Default()
	with, without := paintPaletteRow(c, 1), paintPaletteRow(c, 0)
	var masks []*paint.MaskOp
	for _, op := range with {
		if m, ok := op.(*paint.MaskOp); ok {
			masks = append(masks, m)
		}
	}
	if len(masks) != 1 || strokeOf(t, masks[0]).Icon != icon.Columns2 || masks[0].Rect.Min.X != pad {
		t.Fatalf("the row with an icon drew %d masks, want its icon at the row's padding", len(masks))
	}
	if a, b := titleX(t, with), titleX(t, without); a != pad+room || b != pad+room {
		t.Fatalf("the titles start at %v and %v, want both at %v", a, b, pad+room)
	}
	// Narrowed to an item with no icon, the others' icons still keep the column.
	w.Input(input.TextInput{Text: "paste"})
	run(20)
	if f := c.found; len(f) != 1 || f[0].Index != 3 {
		t.Fatalf("typing paste found %v", f)
	}
	if x := titleX(t, paintPaletteRow(c, 3)); x != pad+room {
		t.Fatalf("narrowed, the title starts at %v, want %v", x, pad+room)
	}
	// Items changed in place are read again with the next letter typed.
	o.p.Items[1].Icon, o.p.Items[2].Icon = nil, nil
	w.Input(input.KeyPress{Key: input.KeyBackspace})
	w.Input(input.TextInput{Text: "e"})
	run(20)
	if x := titleX(t, paintPaletteRow(c, 3)); x != pad {
		t.Fatalf("with no icons the title starts at %v, want at the padding", x)
	}
}

// paintRowIn paints row r in th and returns the colours of its icon and of its title's first run.
func paintRowIn(t *testing.T, r *paletteRow, th *theme.Live, ic *icon.Icon) (iconInk, titleInk color.NRGBA) {
	t.Helper()
	var p paint.Painter
	r.Paint(&p, gunim.Frame{Theme: th, Scale: 1}, geom.Sz(500, PaletteRowHeight.Get(th)), gunim.Children{})
	ops := p.Ops()
	m := iconMask(t, ops, ic)
	if m == nil {
		t.Fatal("the row drew no icon")
	}
	for _, op := range ops {
		if o, ok := op.(*paint.TextOp); ok {
			return m.Color, o.Color
		}
	}
	t.Fatal("the row drew no title")
	return color.NRGBA{}, color.NRGBA{}
}

// A palette item's icon takes PaletteIconInk where a theme sets it, and its row's ink where it leaves it. On the hot
// row it glides to MenuHotInk with the row's light, every frame, as the hint and the keycaps do.
func TestAPalettesIconTakesItsOwnInk(t *testing.T) {
	w, o, run := newPaletteStage(t)
	o.p.Items[1].Icon = icon.Columns2
	focusOpener(w, run)
	w.Input(input.KeyPress{Key: input.KeyF1})
	run(20)
	c := o.p.card
	quiet := color.NRGBA{R: 0x7b, G: 0x82, B: 0x91, A: 0xff}
	hotInk := color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	for _, k := range []struct {
		name string
		th   theme.Theme
		rest func(*theme.Live) color.NRGBA
	}{
		{"unset", Dark(), Ink.Get},
		{"set", Dark().With(theme.Set(PaletteIconInk, quiet)), func(*theme.Live) color.NRGBA { return quiet }},
		{"set, with a hot ink", Dark().With(theme.Set(PaletteIconInk, quiet), theme.Set(MenuHotInk, hotInk)),
			func(*theme.Live) color.NRGBA { return quiet }},
		{"light", Light(), Ink.Get},
	} {
		th := theme.NewLive(k.th)
		r := newPaletteRow(c, c.p.keyOf(1))
		rest := k.rest(th)
		hot := MenuHotInk.GetOr(th, rest)
		if got, _ := paintRowIn(t, r, th, icon.Columns2); got != rest {
			t.Fatalf("%s: the icon at rest is %v, want %v", k.name, got, rest)
		}
		r.hot.Animate(1, Quick.Get(th))
		for frame := 0; r.Step(time.Second / 60); frame++ {
			lit := min(max(r.hot.Value(), 0), 1)
			got, title := paintRowIn(t, r, th, icon.Columns2)
			if want := anim.Mix(anim.ColorCodec, rest, hot, lit); got != want {
				t.Fatalf("%s: frame %d, lit %v: the icon is %v, want %v", k.name, frame, lit, got, want)
			}
			if k.name == "unset" && got != title {
				t.Fatalf("%s: frame %d: the icon is %v and the title %v, want the row's one ink", k.name, frame, got, title)
			}
		}
		if got, _ := paintRowIn(t, r, th, icon.Columns2); got != hot {
			t.Fatalf("%s: on the hot row the icon is %v, want %v", k.name, got, hot)
		}
	}
}

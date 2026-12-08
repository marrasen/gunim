package widget

import (
	"go/ast"
	"go/parser"
	"go/token"
	"image/color"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// switchFrames switches l to each theme in turn and returns what get reads on every frame, at 120 Hz, the frame
// before each switch first, until the switch rests.
func switchFrames[T any](l *theme.Live, get func() T, to ...theme.Theme) [][]T {
	out := make([][]T, 0, len(to))
	for _, th := range to {
		vs := []T{get()}
		l.Use(th)
		for range 400 {
			moving := l.Step(time.Second / 120)
			vs = append(vs, get())
			if !moving {
				break
			}
		}
		out = append(out, vs)
	}
	return out
}

// steady fails where a value moves more than a fifth of the way between its first and last in one frame, or more
// than slack where the two are the same.
func steady(t *testing.T, what string, vs []float32, slack float32) {
	t.Helper()
	first, last := vs[0], vs[len(vs)-1]
	most := abs32(last-first)/5 + slack
	for i := 1; i < len(vs); i++ {
		if abs32(vs[i]-vs[i-1]) > most {
			t.Fatalf("%s: frame %d jumps from %v to %v, more than %v (%v)", what, i, vs[i-1], vs[i], most, vs)
		}
	}
}

// premultiplied is each colour's channel, weighed by its alpha: what shows, so a colour that fades out and back in
// as a foreground does reads as the glide it is.
func premultiplied(cs []color.NRGBA, ch func(color.NRGBA) uint8) []float32 {
	out := make([]float32, len(cs))
	for i, c := range cs {
		out[i] = float32(ch(c)) * float32(c.A) / 0xff
	}
	return out
}

var channels = []struct {
	name string
	of   func(color.NRGBA) uint8
}{
	{"red", func(c color.NRGBA) uint8 { return c.R }},
	{"green", func(c color.NRGBA) uint8 { return c.G }},
	{"blue", func(c color.NRGBA) uint8 { return c.B }},
	{"alpha", func(c color.NRGBA) uint8 { return c.A }},
}

// A colour a theme may leave to be worked out from others glides on every frame of a switch to a theme that sets
// it, back, and into a contrast theme and out: a chip's icon ink, quieter than its words until a theme gives it its
// own; a menu's hot ink, the window's ink until a theme gives one; and a primary button's ink, the strong ink until a
// theme gives its own.
func TestDerivedColoursGlideThroughASwitch(t *testing.T) {
	contrast := ForLook(Dark(), contrastLook)
	own := Dark().With(theme.Set(ChipIconInk, color.NRGBA{R: 0xff, G: 0x80, A: 0xff}),
		theme.Set(MenuHotInk, color.NRGBA{G: 0xff, A: 0xff}), theme.Set(ButtonPrimaryInk, color.NRGBA{B: 0xff, A: 0xff}))
	_, _, primary, _ := kindColours(ButtonPrimary)
	for name, get := range map[string]func(*theme.Live) color.NRGBA{
		"chip icon": func(th *theme.Live) color.NRGBA {
			return quietOr(ChipIconInk, th, colorOr(ChipInk, Ink, th), iconQuiet)
		},
		"menu hot ink":   func(th *theme.Live) color.NRGBA { return inkOr(MenuHotInk, th) },
		"primary ink":    primary.Get,
		"group ring ink": func(th *theme.Live) color.NRGBA { return FocusGroupInk.GetOr(th, focusInk(th)) },
	} {
		l := theme.NewLive(Dark())
		for i, vs := range switchFrames(l, func() color.NRGBA { return get(l) }, own, Dark(), contrast, Dark(), contrast,
			own) {
			// A foreground fades out and back in, and a blend in Oklab may bow a channel past its ends, so each frame
			// is held to a step: 40 of 255 at most in any channel, as it shows. A flip moves the whole way at once.
			for _, ch := range channels {
				shown := premultiplied(vs, ch.of)
				for f := 1; f < len(shown); f++ {
					if abs32(shown[f]-shown[f-1]) > 40 {
						t.Fatalf("%s, switch %d, %s: frame %d jumps from %v to %v (%v)", name, i+1, ch.name, f,
							shown[f-1], shown[f], shown)
					}
				}
			}
		}
	}
}

// A toast's shadows, made from the dialog's shadow colour until a theme sets its own, glide on every frame of a
// switch to a theme that sets them, back, and into a contrast theme, which clears them.
func TestAToastsShadowsGlideThroughASwitch(t *testing.T) {
	own := Dark().With(theme.Set(ToastShadows, []paint.Shadow{{Blur: 4, Color: color.NRGBA{R: 0x40, A: 0xc0}}}))
	contrast := ForLook(Dark(), contrastLook)
	l := theme.NewLive(Dark())
	var kept shadowsKept
	// Each shadow as one number per part, the first two shadows' alpha and blur, which a missing one reads as clear.
	get := func() [4]float32 {
		var out [4]float32
		for i, sh := range toastLookIn(l, &kept).shadows {
			if i < 2 {
				out[2*i], out[2*i+1] = float32(sh.Color.A), sh.Blur*float32(sh.Color.A)/0xff
			}
		}
		return out
	}
	for i, vs := range switchFrames(l, get, own, Dark(), contrast, own, contrast, Dark()) {
		for part := range 4 {
			col := make([]float32, len(vs))
			for f, v := range vs {
				col[f] = v[part]
			}
			steady(t, "switch "+string(rune('1'+i))+", part "+string(rune('0'+part)), col, 2)
		}
	}
	if got := toastLookIn(l, &kept).shadows; len(got) != 2 {
		t.Fatalf("back in the dark theme, a toast casts %v, want its two default shadows", got)
	}
	l.Use(contrast)
	for range 400 {
		l.Step(time.Second / 120)
	}
	for _, sh := range toastLookIn(l, &kept).shadows {
		if sh.Color.A > 0 {
			t.Fatalf("in a contrast theme, a toast casts %v, want none", sh)
		}
	}
}

// Sizes and gaps that follow another until a theme sets them glide on every frame: a chip's padding, half its height
// until a theme sets one, its gap, the icon gap until set, and a form's row gap, its gap until set. The scaled text
// of the user's text size leaves them unset.
func TestDerivedSizesGlideThroughASwitch(t *testing.T) {
	own := Dark().With(theme.Set(ChipPadding, 10), theme.Set(ChipGap, 2), theme.Set(FormRowGap, 30),
		theme.Set(ToastBodySize, 11))
	scaled := theme.ScaleText(Dark(), 1.5)
	chip := NewChip("", "chip")
	for name, get := range map[string]func(*theme.Live) float32{
		"chip padding":    func(th *theme.Live) float32 { return chip.pad(th, 40) },
		"chip gap":        func(th *theme.Live) float32 { return lengthOr(ChipGap, IconGap, th) },
		"form row gap":    func(th *theme.Live) float32 { return lengthOr(FormRowGap, FormGap, th) },
		"toast body size": toastBodySize.Get,
	} {
		l := theme.NewLive(Dark())
		for i, vs := range switchFrames(l, func() float32 { return get(l) }, own, Dark(), scaled, own, scaled, Dark()) {
			steady(t, name+", switch "+string(rune('1'+i)), vs, 0.01)
		}
	}
	l := theme.NewLive(scaled)
	if got, want := toastBodySize.Get(l), TextSize.Default()*1.5; got != want {
		t.Fatalf("with the text scaled, a toast's body is %v, want the text size %v", got, want)
	}
}

// The face a design sets at weight 500 follows Font where a theme sets Font alone, and a switch between a theme that
// does and one that sets no font changes it halfway through, as every face changes, not on the first frame.
func TestTheMediumFaceChangesHalfwayThroughASwitch(t *testing.T) {
	other := text.InterItalic()
	l := theme.NewLive(Dark())
	before := mediumIn(l)
	for i, vs := range switchFrames(l, func() *text.Face { return mediumIn(l) }, Dark().With(theme.Set(Font, other)),
		Dark()) {
		if vs[1] != vs[0] {
			t.Fatalf("switch %d: the medium face changes on the first frame", i+1)
		}
		changes := 0
		for f := 1; f < len(vs); f++ {
			if vs[f] != vs[f-1] {
				changes++
			}
		}
		if changes != 1 {
			t.Fatalf("switch %d: the medium face changes %d times, want once", i+1, changes)
		}
	}
	if mediumIn(l) != before {
		t.Fatal("back in the dark theme, the medium face is another")
	}
	if mediumIn(theme.NewLive(Dark().With(theme.Set(Font, other)))) != other {
		t.Fatal("in a theme that sets Font alone, the medium face is not Font")
	}
}

// Code outside package theme chooses between a token and a fallback through Token.GetOr, Token.Or or Token.Share,
// which glide through a switch. A choice made by asking whether the theme a switch heads for sets a token, or what it
// sets it to, flips on the switch's first frame, so this test fails on one.
func TestNoCodeChoosesByTheThemeASwitchHeadsFor(t *testing.T) {
	root := ".."
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name := d.Name(); path != root && (strings.HasPrefix(name, ".") || name == "testdata" || name == "theme") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		// active reports whether e is a call of Active with no arguments: the theme a switch heads for.
		active := func(e ast.Expr) bool {
			c, ok := e.(*ast.CallExpr)
			if !ok || len(c.Args) != 0 {
				return false
			}
			s, ok := c.Fun.(*ast.SelectorExpr)
			return ok && s.Sel.Name == "Active"
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			switch sel.Sel.Name {
			case "Has", "Value":
				// th.Active().Has(key): does the theme a switch heads for set key.
				if active(sel.X) {
					t.Errorf("%s: %s chooses by the theme a switch heads for; use Token.GetOr, Token.Or or Token.Share",
						path, sel.Sel.Name)
				}
			case "In":
				// tok.In(th.Active()): the value a switch heads for, which a choice made by it takes on frame 0. The
				// motion a switch runs with is the new theme's, so theme.Switch.In(th.Active()) is that motion.
				if len(call.Args) == 1 && active(call.Args[0]) {
					if x, ok := sel.X.(*ast.SelectorExpr); !ok || x.Sel.Name != "Switch" {
						t.Errorf("%s: In(Active()) chooses by the theme a switch heads for; use Token.GetOr, "+
							"Token.Or or Token.Share", path)
					}
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Through a switch between a theme that sets a toast's shadows and one that leaves them, the cards of one frame share
// the list mixed for it, so a frame makes one list, not one a card.
func TestToastCardsShareTheShadowsMixedForAFrame(t *testing.T) {
	l := theme.NewLive(Dark())
	var kept shadowsKept
	toastLookIn(l, &kept)
	l.Use(Dark().With(theme.Set(ToastShadows, []paint.Shadow{{Blur: 4, Color: color.NRGBA{A: 0xc0}}})))
	mixed := 0
	for range 120 {
		l.Step(time.Second / 120)
		a, b := toastLookIn(l, &kept).shadows, toastLookIn(l, &kept).shadows
		if len(a) == 0 || &a[0] != &b[0] {
			t.Fatalf("two cards of one frame cast %v and %v, two lists", a, b)
		}
		if s := ToastShadows.Share(l); s > 0 && s < 1 {
			mixed++
		}
	}
	if mixed == 0 {
		t.Fatal("the switch mixed no frame")
	}
}

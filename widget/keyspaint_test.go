package widget

import (
	"log"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/input"
)

// stageKeysForBench mounts a keyboard under a field, or a PIN pad, in a window 800 by 600, and returns the window, a key's
// centre for each key index, how many keys there are, and how many keys it has painted.
func stageKeysForBench(b *testing.B, pad bool) (w *gunim.Window, at func(i int) geom.Point, n int, painted func() int) {
	w = gunimtest.New(b, geom.Sz(800, 600), nil)
	w.PaintWhenLooked(false)
	f := NewTextField()
	k := NewKeyboard(Column(f))
	p := NewPinPad(6, "Unlock")
	var root gunim.Node = k
	if pad {
		root = offAt(Column(p))
	}
	gunim.RegisterView(w, "stage", func(struct{}) gunim.Node { return root }, nil)
	if err := w.Client().Mount(gunim.Root, "stage", "stage", nil); err != nil {
		b.Fatal(err)
	}
	var u *gunim.UI
	gunim.RegisterPatch(w, "stage", func(_ gunim.Node, _ probeFocus, ui *gunim.UI) { u = ui })
	_ = w.Client().Patch("stage", probeFocus{})
	w.Frame(time.Second / 60)
	if !pad {
		u.Focus(f)
	}
	for range 90 {
		w.Frame(time.Second / 60)
	}
	if pad {
		bounds, _ := u.Bounds(p)
		return w, func(i int) geom.Point { return p.keys[i].Add(bounds.Min).Center() }, pinKeys, func() int { return p.keysPainted }
	}
	// Letters only: Hide would take the keyboard down, and Shift and the page key change every key.
	var letters []int
	for i, key := range k.keys {
		if key.kind == keyChar {
			letters = append(letters, i)
		}
	}
	return w, func(i int) geom.Point { return k.rects[letters[i]].Center() }, len(letters), func() int { return k.keysPainted }
}

// benchKeyPresses times one frame of a keyboard on the screen, or a PIN pad, while a key lights and goes dark: a
// key is pressed every 10 frames and let go 5 frames later, each a different key.
func benchKeyPresses(b *testing.B, pad bool) {
	w, at, n, painted := stageKeysForBench(b, pad)
	from := painted()
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		key := (i / 10) % n
		switch i % 10 {
		case 0:
			w.Input(input.PointerDown{Pos: at(key), Button: input.ButtonPrimary, Clicks: 1})
		case 5:
			w.Input(input.PointerUp{Pos: at(key), Button: input.ButtonPrimary})
		}
		w.Frame(time.Second / 60)
	}
	b.ReportMetric(float64(painted()-from)/float64(b.N), "keys/frame")
}

func BenchmarkKeyboardKeyPress(b *testing.B) { benchKeyPresses(b, false) }

func BenchmarkPinPadKeyPress(b *testing.B) { benchKeyPresses(b, true) }

// keysStage is a keyboard under a field, or a PIN pad, on a stage at a zoom, with what a test reads of it.
type keysStage struct {
	w       *gunim.Window
	u       *gunim.UI
	run     func(int)
	at      func(i int) geom.Point
	painted func() int
	k       *Keyboard
	p       *PinPad
}

// stageKeys mounts a keyboard under a field, up, or a PIN pad, at zoom, and lets it settle.
func stageKeys(t *testing.T, pad bool, zoom float32) *keysStage {
	t.Helper()
	if !pad {
		k, w, u, run := keyboardUp(t, zoom, Dark())
		return &keysStage{w: w, u: u, run: run, k: k, painted: func() int { return k.keysPainted },
			at: func(i int) geom.Point { return kbKeyIn(t, u, k, i).Center() }}
	}
	p := NewPinPad(6, "Unlock")
	w, run := stage(t, &frame{child: offAt(Column(p)), size: geom.Sz(400, 380)})
	w.Offscreen().SetZoom(zoom)
	u := stageUI(t, w, run)
	run(30)
	return &keysStage{w: w, u: u, run: run, p: p, painted: func() int { return p.keysPainted },
		at: func(i int) geom.Point { return pinKeyIn(t, u, p, i).Center() }}
}

// press presses key i, lets it go after held frames, and returns how many keys each frame painted, for n frames.
func (s *keysStage) press(i, held, n int) []int {
	out := make([]int, 0, n)
	for f := range n {
		switch f {
		case 0:
			s.w.Input(input.PointerDown{Pos: s.at(i), Button: input.ButtonPrimary, Clicks: 1})
		case held:
			s.w.Input(input.PointerUp{Pos: s.at(i), Button: input.ButtonPrimary})
		}
		was := s.painted()
		s.run(1)
		out = append(out, s.painted()-was)
	}
	return out
}

// A key lighting and going dark paints that key alone on each frame: the other keys are carried. The keys at rest
// paint again only in the frames the set of keys that move changes, as the key starts to light and as it lands dark,
// and as Shift changes what the letters show. At zoom 1 and 1.5, on a keyboard on the screen and on a PIN pad, for
// a key held and for a quick tap.
func TestAKeyLightingPaintsThatKeyAlone(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		for _, pad := range []bool{false, true} {
			for _, held := range []int{1, 30} {
				s := stageKeys(t, pad, zoom)
				name, key, all := "PIN pad", 4, pinKeys
				if !pad {
					name, key, all = "keyboard", kbIndex(t, s.k, "g", keyChar), len(s.k.keys)
				}
				whole, total := 0, 0
				for f, n := range s.press(key, held, 90) {
					total += n
					if n > 1 {
						whole++
					}
					if n > all {
						t.Fatalf("zoom %v, %s, held %d, frame %d: %d keys painted, the %s has %d", zoom, name, held, f, n, name, all)
					}
				}
				if whole > 2 || total > 2*all+90 {
					t.Errorf("zoom %v, %s, held %d: %d frames painted the keys at rest, %d keys in all over 90 frames; "+
						"want 2 such frames at most, and the lit key alone in the rest", zoom, name, held, whole, total)
				}
			}
		}
	}
	// Shift glides its fill in and turns the letters to capitals: the letters paint once as they turn, and Shift
	// alone as it glides.
	for _, zoom := range []float32{1, 1.5} {
		s := stageKeys(t, false, zoom)
		whole := 0
		for _, n := range s.press(kbIndex(t, s.k, "shift", keyShift), 3, 90) {
			if n > 1 {
				whole++
			}
		}
		if whole > 4 {
			t.Errorf("zoom %v: Shift pressed painted the keys at rest in %d frames, want 4 at most", zoom, whole)
		}
	}
}

// Under GUNIM_DEBUG_STEADY=1, the keys at rest of a keyboard and a PIN pad draw as their key says on every frame: a
// key lit and let go, Shift on, locked and off, the page of signs, a wait on the pad, a theme switch, and the
// keyboard going down and up again, at zoom 1 and 1.5. The test runs itself again with the setting on.
func TestKeysAtRestDrawAsTheirKeySays(t *testing.T) {
	if os.Getenv("GUNIM_DEBUG_STEADY") != "1" {
		if testing.Short() {
			t.Skip("runs the test binary again")
		}
		cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestKeysAtRestDrawAsTheirKeySays$", "-test.count=1")
		cmd.Env = append(os.Environ(), "GUNIM_DEBUG_STEADY=1")
		out, err := cmd.CombinedOutput()
		if err != nil || !strings.Contains(string(out), "PASS") {
			t.Fatalf("with GUNIM_DEBUG_STEADY=1: %v\n%s", err, out)
		}
		return
	}
	var logged strings.Builder
	was := log.Writer()
	log.SetOutput(&logged)
	defer log.SetOutput(was)
	for _, zoom := range []float32{1, 1.5} {
		s := stageKeys(t, false, zoom)
		k := s.k
		s.press(kbIndex(t, k, "g", keyChar), 10, 40)
		shift := kbIndex(t, k, "shift", keyShift)
		s.press(shift, 2, 40)
		s.press(shift, 2, 4)
		s.press(shift, 2, 40)
		s.press(kbIndex(t, k, "page", keyPage), 2, 40)
		s.press(kbIndex(t, k, "1", keyChar), 2, 40)
		s.u.UseTheme(Light())
		s.run(60)
		s.u.Focus(nil)
		s.run(60)
		s.u.Focus(k.kids[0].(*Flex).kids[0])
		s.run(90)

		s = stageKeys(t, true, zoom)
		s.press(4, 10, 40)
		s.p.SetWaiting(time.Second, s.u)
		s.run(90)
		s.press(pinEnter, 2, 40)
		s.u.UseTheme(Light())
		s.run(60)
	}
	if strings.Contains(logged.String(), "gunim steady") {
		t.Fatalf("a key at rest drew otherwise than its key said:\n%s", logged.String())
	}
}

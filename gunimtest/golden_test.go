package gunimtest

import (
	"image/color"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
)

// scene paints a little of everything a view draws: a fill, a ring, a layer and a line of text.
func scene(nudge float32) []paint.Op {
	var p paint.Painter
	p.RRect(geom.Rc(10, 10+nudge, 80, 24), 6, paint.Solid(paint.RGB(0x2f, 0x6f, 0xe0)))
	p.RRectStroke(geom.Rc(7, 7, 86, 30), 9, paint.Fill{}, paint.Stroke{Width: 2, Color: color.NRGBA{R: 0x2f, A: 142}})
	end := p.Layer(paint.LayerOpts{Bounds: geom.Rc(0, 0, 100, 40), Opacity: 0.5})
	run := text.Default().Fit("Lead vocals, doubled", 13, 70)
	run.Paint(&p, geom.Pt(14, 12), paint.RGB(0xff, 0xff, 0xff))
	end()
	return p.Ops()
}

func TestGoldenOpsMatchesTheFileWritten(t *testing.T) {
	GoldenOps(t, filepath.Join("testdata", "scene.txt"), scene(0))
}

func TestDumpOpsIsTheSameForSumsThatDifferInTheirLastBits(t *testing.T) {
	// A processor that fuses a multiply and an add gets sums a bit or two apart, and a zero may come out as -0.
	a, err := DumpOps(scene(0))
	if err != nil {
		t.Fatal(err)
	}
	b, err := DumpOps(scene(1e-6))
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Fatalf("a nudge of a millionth changed the dump:\n%s", DiffLines(a, b))
	}
	var p paint.Painter
	negZero := float32(math.Copysign(0, -1))
	p.RRect(geom.Rc(negZero, -1e-9, 1, 1), 0, paint.Solid(paint.RGB(1, 2, 3)))
	got, err := DumpOps(p.Ops())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "-0") {
		t.Fatalf("the dump writes a minus zero: %s", got)
	}
}

func TestDumpOpsNamesEachGlyphsFace(t *testing.T) {
	got, err := DumpOps(scene(0))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `"Inter 400"`) {
		t.Fatalf("the glyphs' face is not named Inter 400:\n%s", got)
	}
	if !strings.Contains(got, "RRectOp ") || !strings.Contains(got, "LayerOp ") || !strings.Contains(got, "TextOp ") {
		t.Fatalf("an op's type is missing:\n%s", got)
	}
}

func TestDumpOpsFailsOnAGlyphOfNoKnownFace(t *testing.T) {
	var p paint.Painter
	p.Text([]paint.Glyph{{ID: 3, Face: 1 << 30}}, 12, paint.RGB(0, 0, 0), geom.Rc(0, 0, 10, 10))
	if _, err := DumpOps(p.Ops()); err == nil {
		t.Fatal("a glyph of a face that is not there dumped with no error")
	}
}

func TestGoldenOpsReadsAndWritesGzip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "deep", "scene.txt.gz")
	*update = true
	GoldenOps(t, path, scene(0))
	*update = false
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) < 2 || raw[0] != 0x1f || raw[1] != 0x8b {
		t.Fatalf("%s is not gzipped", path)
	}
	GoldenOps(t, path, scene(0))
}

func TestDiffLinesShowsTheLinesThatDiffer(t *testing.T) {
	want := "a\nb\nc\nd\ne\nf\n"
	got := "a\nb\nc\nd\nE\nf\n"
	d := DiffLines(want, got)
	for _, line := range []string{"from line 5 (7 lines wanted, 7 got):", "  b", "  d", "- e", "+ E"} {
		if !strings.Contains(d, line+"\n") {
			t.Errorf("the diff lacks %q:\n%s", line, d)
		}
	}
	if strings.Contains(d, "  a\n") || strings.Contains(d, "  f\n") {
		t.Errorf("the diff shows lines far from the change:\n%s", d)
	}
	long := strings.Repeat("x\n", 40)
	if d := DiffLines("", long); !strings.Contains(d, "… and 28 lines more") {
		t.Errorf("a long change is shown whole:\n%s", d)
	}
}

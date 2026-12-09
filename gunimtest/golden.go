package gunimtest

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"hash/fnv"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
	"unsafe"

	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
)

// update is the -gunim.update flag of every test binary that imports gunimtest: with it, [GoldenOps] writes its
// files instead of comparing with them. Its name keeps clear of a test package's own -update.
var update = flag.Bool("gunim.update", false, "write gunimtest golden files instead of comparing with them")

// GoldenOps compares what a frame draws, ops written as [DumpOps] writes them, with the golden file at path, and fails
// t where they differ, showing the lines that do. Run the test with -gunim.update to write the file instead, and read the
// change in the diff before committing it. A path that ends in .gz is kept gzipped, for a frame of many ops.
//
// It tests what a view draws with no display and no GPU, as on most CI machines. The text is the same on every
// machine as long as the frame's text is set in fonts built into the program: see [DumpOps].
//
//	gunimtest.GoldenOps(t, "testdata/mixer.txt.gz", w.Offscreen().Ops())
func GoldenOps(t testing.TB, path string, ops []paint.Op) {
	t.Helper()
	got, err := DumpOps(ops)
	if err != nil {
		t.Fatal(err)
	}
	if *update {
		if err := writeGolden(path, got); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := readGolden(path)
	if errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("%s is missing; run the test with -gunim.update to write it", path)
	}
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("the frame draws other ops than %s; run the test with -gunim.update to write them there:\n%s", path,
			DiffLines(want, got))
	}
}

// writeGolden writes s to path, gzipped where path ends in .gz.
func writeGolden(path, s string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data := []byte(s)
	if strings.HasSuffix(path, ".gz") {
		var b bytes.Buffer
		zw := gzip.NewWriter(&b)
		if _, err := zw.Write(data); err != nil {
			return err
		}
		if err := zw.Close(); err != nil {
			return err
		}
		data = b.Bytes()
	}
	return os.WriteFile(path, data, 0o644)
}

// readGolden reads the text at path, gzipped where path ends in .gz.
func readGolden(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil || !strings.HasSuffix(path, ".gz") {
		return string(data), err
	}
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("%s: %w", path, err)
	}
	data, err = io.ReadAll(zr)
	if err != nil {
		return "", fmt.Errorf("%s: %w", path, err)
	}
	return string(data), nil
}

// diffContext is how many lines the same in both DiffLines shows before a change, and diffMost how many lines of
// each side of the change it shows at most.
const diffContext, diffMost = 3, 12

// DiffLines shows where want and got differ, line by line: the first lines that differ, with a few lines before them,
// want's marked "-" and got's "+", and how many lines each has.
func DiffLines(want, got string) string {
	if want == got {
		return "no line differs"
	}
	w, g := strings.Split(want, "\n"), strings.Split(got, "\n")
	// The lines that differ run from first, the same from the start, to the lines the same from the end.
	first := 0
	for first < len(w) && first < len(g) && w[first] == g[first] {
		first++
	}
	endW, endG := len(w), len(g)
	for endW > first && endG > first && w[endW-1] == g[endG-1] {
		endW--
		endG--
	}
	var b strings.Builder
	fmt.Fprintf(&b, "from line %d (%d lines wanted, %d got):\n", first+1, len(w), len(g))
	for i := max(first-diffContext, 0); i < first; i++ {
		b.WriteString("  " + w[i] + "\n")
	}
	side := func(mark string, lines []string) {
		for i, l := range lines {
			if i == diffMost {
				fmt.Fprintf(&b, "%s … and %d lines more\n", mark, len(lines)-i)
				return
			}
			b.WriteString(mark + " " + l + "\n")
		}
	}
	side("-", w[first:endW])
	side("+", g[first:endG])
	return b.String()
}

// DumpOps writes ops as text, one op to a line: its type and every exported field that is not zero, in the order the
// type declares them. It writes what [GoldenOps] compares.
//
// What tells one thing from another by where it is in memory, as a [paint.CellsOp]'s Grid, is written as a number
// for each one, from 1, in the order the dump first meets it. A picture is written as its size and a hash of its
// pixels. Unexported fields, such as an icon's outline parsed on first use, are left out.
//
// The text is the same on every machine. A length or a colour's share is rounded to a thousandth, so the last bits of
// a sum, which differ where a processor fuses a multiply and an add, never show. A slice of more than 64 numbers, as
// an image's pixels, is written as its length and a hash. A glyph is written as its ID, its place and its face's
// [text.Face.Name]. A glyph from a font of the system's or the browser's, whose IDs differ from one machine to the
// next, is an error: set the frame's text in a font built into the program, as the widgets' defaults are.
func DumpOps(ops []paint.Op) (string, error) {
	d := opDumper{}
	var b strings.Builder
	for _, op := range ops {
		v := reflect.ValueOf(op)
		if v.Kind() == reflect.Pointer {
			v = v.Elem()
		}
		b.WriteString(v.Type().Name())
		b.WriteByte(' ')
		d.value(&b, v, 0)
		b.WriteByte('\n')
	}
	return b.String(), d.err
}

// opDumper writes values for DumpOps; err is the first glyph it met that it cannot name the same on every machine,
// and ids numbers the addresses it met, from 1, in the order it met them.
type opDumper struct {
	err error
	ids map[uintptr]int
}

var (
	glyphType = reflect.TypeFor[paint.Glyph]()
	imageType = reflect.TypeFor[paint.Image]()
)

// id writes the number of address a, in the order the dump met it.
func (d *opDumper) id(b *strings.Builder, a uintptr) {
	if a == 0 {
		b.WriteString("0")
		return
	}
	if d.ids == nil {
		d.ids = map[uintptr]int{}
	}
	n, ok := d.ids[a]
	if !ok {
		n = len(d.ids) + 1
		d.ids[a] = n
	}
	fmt.Fprintf(b, "#%d", n)
}

// round is v rounded to a thousandth, with no minus on a zero.
func round(v float64) float64 {
	r := math.Round(v*1000) / 1000
	if r == 0 {
		return 0
	}
	return r
}

// value writes v at depth.
func (d *opDumper) value(b *strings.Builder, v reflect.Value, depth int) {
	if depth > 12 {
		b.WriteString("…")
		return
	}
	switch v.Kind() {
	case reflect.Float32, reflect.Float64:
		b.WriteString(strconv.FormatFloat(round(v.Float()), 'f', -1, 64))
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		b.WriteString(strconv.FormatInt(v.Int(), 10))
	case reflect.Uintptr:
		d.id(b, uintptr(v.Uint()))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		b.WriteString(strconv.FormatUint(v.Uint(), 10))
	case reflect.Bool:
		b.WriteString(strconv.FormatBool(v.Bool()))
	case reflect.String:
		b.WriteString(strconv.Quote(v.String()))
	case reflect.Pointer:
		if v.IsNil() {
			b.WriteString("nil")
			return
		}
		b.WriteByte('&')
		d.value(b, v.Elem(), depth+1)
	case reflect.Interface:
		if v.IsNil() {
			b.WriteString("nil")
			return
		}
		b.WriteString(v.Elem().Type().String())
		d.value(b, v.Elem(), depth+1)
	case reflect.Struct:
		switch v.Type() {
		case glyphType:
			d.glyph(b, v)
			return
		case imageType:
			d.image(b, v)
			return
		}
		d.fields(b, v, depth)
	case reflect.Slice, reflect.Array:
		d.list(b, v, depth)
	case reflect.Map:
		keys := v.MapKeys()
		sort.Slice(keys, func(i, j int) bool { return fmt.Sprint(keys[i]) < fmt.Sprint(keys[j]) })
		b.WriteString("map[")
		for i, k := range keys {
			if i > 0 {
				b.WriteByte(' ')
			}
			d.value(b, k, depth+1)
			b.WriteByte(':')
			d.value(b, v.MapIndex(k), depth+1)
		}
		b.WriteByte(']')
	case reflect.Func, reflect.Chan, reflect.UnsafePointer:
		if v.IsNil() {
			b.WriteString("nil")
		} else {
			b.WriteString(v.Kind().String())
		}
	default:
		b.WriteString(v.Kind().String())
	}
}

// fields writes struct v's fields that are not zero, by name.
func (d *opDumper) fields(b *strings.Builder, v reflect.Value, depth int) {
	b.WriteByte('{')
	first := true
	for i := range v.NumField() {
		f := v.Field(i)
		if !v.Type().Field(i).IsExported() || f.IsZero() {
			continue
		}
		if !first {
			b.WriteByte(' ')
		}
		first = false
		b.WriteString(v.Type().Field(i).Name + ":")
		d.value(b, f, depth+1)
	}
	b.WriteByte('}')
}

// image writes picture v as its size, a hash of its pixels, and the stream it belongs to, numbered.
func (d *opDumper) image(b *strings.Builder, v reflect.Value) {
	if !v.CanAddr() {
		c := reflect.New(imageType)
		c.Elem().Set(v)
		v = c.Elem()
	}
	m, ok := v.Addr().Interface().(*paint.Image)
	if !ok {
		b.WriteString("?")
		return
	}
	w, h := m.Size()
	sum := fnv.New64a()
	_, _ = sum.Write(m.Pix())
	fmt.Fprintf(b, "{%dx%d #%x", w, h, sum.Sum64())
	if s := m.Stream(); s != nil {
		b.WriteString(" Stream:")
		d.id(b, uintptr(unsafe.Pointer(s)))
	}
	b.WriteByte('}')
}

// glyph writes glyph v as its ID, its place and its face's name.
func (d *opDumper) glyph(b *strings.Builder, v reflect.Value) {
	g := paint.Glyph{ID: uint32(v.Field(0).Uint())}
	g.At.X, g.At.Y = float32(v.FieldByName("At").Field(0).Float()), float32(v.FieldByName("At").Field(1).Float())
	g.Face = uint32(v.FieldByName("Face").Uint())
	name := "?"
	switch f, ok := text.Lookup(g.Face); {
	case !ok:
		d.fail(fmt.Errorf("a glyph names face %d, which there is none of", g.Face))
	case f.FromSystem() || f.FromBrowser():
		d.fail(fmt.Errorf("a glyph is from %s, a font of the system's, whose glyphs differ from one machine to the next; "+
			"set the text in a font built into the program", f.Name()))
	default:
		name = f.Name()
	}
	fmt.Fprintf(b, "{%d %s,%s %q}", g.ID, strconv.FormatFloat(round(float64(g.At.X)), 'f', -1, 64),
		strconv.FormatFloat(round(float64(g.At.Y)), 'f', -1, 64), name)
}

// fail keeps err where it is the first.
func (d *opDumper) fail(err error) {
	if d.err == nil {
		d.err = err
	}
}

// list writes slice or array v, as a length and a hash where it holds more than 64 numbers.
func (d *opDumper) list(b *strings.Builder, v reflect.Value, depth int) {
	if v.Kind() == reflect.Slice && v.IsNil() {
		b.WriteString("[]")
		return
	}
	switch k := v.Type().Elem().Kind(); {
	case v.Len() > 64 && k == reflect.Uint8:
		h := fnv.New64a()
		if v.Kind() == reflect.Slice {
			_, _ = h.Write(v.Bytes())
		} else {
			for i := range v.Len() {
				_, _ = h.Write([]byte{byte(v.Index(i).Uint())})
			}
		}
		fmt.Fprintf(b, "[%d #%x]", v.Len(), h.Sum64())
		return
	case v.Len() > 64 && (k == reflect.Float32 || k == reflect.Float64):
		h := fnv.New64a()
		var word [8]byte
		for i := range v.Len() {
			binary.LittleEndian.PutUint64(word[:], math.Float64bits(round(v.Index(i).Float())))
			_, _ = h.Write(word[:])
		}
		fmt.Fprintf(b, "[%d #%x]", v.Len(), h.Sum64())
		return
	}
	b.WriteByte('[')
	for i := range v.Len() {
		if i > 0 {
			b.WriteByte(' ')
		}
		d.value(b, v.Index(i), depth+1)
	}
	b.WriteByte(']')
}

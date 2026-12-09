package text

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/gomonobold"
	"golang.org/x/image/font/gofont/gomonobolditalic"
	"golang.org/x/image/font/gofont/gomonoitalic"
)

// A program carries the font files it names and no others.
//
// Inter: one that sets text in Regular and SemiBold Italic leaves the other four out; one that names Medium carries
// it. A widget program carries the faces widget's tokens name, Medium among them, and leaves Medium Italic out, which
// no token names.
//
// DejaVu Sans Mono: one that sets code only in the regular face carries only its file, and so does a widget program,
// as MonoFont names only it; one that calls [DejaVuMono] carries all four. In a browser, a program without a terminal
// grid carries no bold or oblique monospaced face, and one with a grid carries the grid's four.
func TestOnlyTheFontsAProgramNamesAreLinked(t *testing.T) {
	if testing.Short() {
		t.Skip("builds seven programs")
	}
	holds := linkProbes(t, nil, map[string]linkProbe{
		"plain":   {pkgs: []string{"text"}, body: `text.InterSemiBoldItalic().Shape("Plants", 14); text.Default().Shape("Plants", 14)`},
		"medium":  {pkgs: []string{"text"}, body: `text.InterMedium().Shape("Plants", 14)`},
		"widget":  {pkgs: []string{"widget"}, body: `widget.Font.Get(nil).Shape("Plants", 14); widget.BoldFont.Get(nil).Shape("Plants", 14); widget.MonoFont.Get(nil).Shape("QW7P-3XKD", 14)`},
		"regular": {pkgs: []string{"text"}, body: `text.DejaVuSansMono().Shape("QW7P-3XKD", 14)`},
		"styles":  {pkgs: []string{"text"}, body: `text.DejaVuMono(true, false).Shape("QW7P-3XKD", 14)`},
	})
	web := linkProbes(t, []string{"GOOS=js", "GOARCH=wasm"}, map[string]linkProbe{
		"paragraph": {path: "example/paragraph"},
		"grid":      {pkgs: []string{"text", "widget"}, body: `widget.NewCellGrid(); _ = text.LoadSystemFonts()`},
	})

	t.Run("Inter", func(t *testing.T) {
		if !holds("plain", interSemiboldItalic) || !holds("plain", interRegular) {
			t.Fatal("the plain probe lacks the faces it sets text in, so the test proves nothing")
		}
		for name, file := range map[string][]byte{"Italic": interItalic, "Medium": interMedium,
			"Medium Italic": interMediumItalic, "SemiBold": interSemibold} {
			if holds("plain", file) {
				t.Errorf("a program that never names Inter %s carries it", name)
			}
		}
		if !holds("medium", interMedium) {
			t.Error("a program that sets text in Medium lacks Inter Medium")
		}
		if !holds("widget", interMedium) || !holds("widget", interRegular) {
			t.Fatal("the widget probe lacks the faces widget's tokens name, so the test proves nothing")
		}
		if holds("widget", interMediumItalic) {
			t.Error("a widget program carries Inter Medium Italic, which none of widget's tokens names")
		}
	})

	styles := map[string][]byte{"DejaVu Sans Mono Bold": dejaVuSansMonoBold,
		"DejaVu Sans Mono Oblique": dejaVuSansMonoOblique, "DejaVu Sans Mono Bold Oblique": dejaVuSansMonoBoldOblique}
	t.Run("DejaVu", func(t *testing.T) {
		for _, probe := range []string{"regular", "widget"} {
			if !holds(probe, dejaVuSansMono) {
				t.Fatalf("the %s probe lacks the regular face it sets code in, so the test proves nothing", probe)
			}
			for name, file := range styles {
				if holds(probe, file) {
					t.Errorf("the %s probe, which names only the regular face, carries %s", probe, name)
				}
			}
		}
		for name, file := range styles {
			if !holds("styles", file) {
				t.Errorf("a program that calls DejaVuMono lacks %s", name)
			}
		}
		if !holds("styles", dejaVuSansMono) {
			t.Error("a program that calls DejaVuMono lacks DejaVu Sans Mono's regular face")
		}
	})

	t.Run("browser", func(t *testing.T) {
		if !web("paragraph", interRegular) {
			t.Fatal("the paragraph example lacks Inter, which it sets text in, so the test proves nothing")
		}
		mono := map[string][]byte{"Go Mono": gomono.TTF, "Go Mono Bold": gomonobold.TTF,
			"Go Mono Italic": gomonoitalic.TTF, "Go Mono Bold Italic": gomonobolditalic.TTF}
		for name, file := range styles {
			mono[name] = file
		}
		for name, file := range mono {
			if web("paragraph", file) {
				t.Errorf("the paragraph example, which has no terminal grid, carries %s in a browser", name)
			}
		}
		for name, file := range styles {
			if !web("grid", file) {
				t.Errorf("a program with a terminal grid lacks %s in a browser", name)
			}
		}
	})
}

// A linkProbe is a program for [linkProbes] to build: either a main that imports gunim's packages pkgs and runs body,
// or path, a main package of this module, built as it is, from the module's root.
type linkProbe struct {
	pkgs []string
	body string
	path string
}

// linkProbes builds each probe with env added to the go command's, and returns a test of whether the probe of a name
// carries a file. A probe with a path is named by the path's last element.
func linkProbes(t *testing.T, env []string, probes map[string]linkProbe) (holds func(name string, file []byte) bool) {
	t.Helper()
	gobin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go command")
	}
	dir, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	// The probes live only in an overlay, under this package, so they build in this module and leave no files in it.
	tmp := t.TempDir()
	replace := map[string]string{}
	pkgs := make([]string, 0, len(probes))
	for name, p := range probes {
		if p.path != "" {
			if filepath.Base(p.path) != name {
				t.Fatalf("the probe %s builds %s, which names its program otherwise", name, p.path)
			}
			pkgs = append(pkgs, filepath.Join(dir, "..", filepath.FromSlash(p.path)))
			continue
		}
		var imports strings.Builder
		for _, pkg := range p.pkgs {
			imports.WriteString("\t\"github.com/marrasen/gunim/" + pkg + "\"\n")
		}
		src := filepath.Join(tmp, name+".go")
		prog := "package main\n\nimport (\n" + imports.String() + ")\n\nfunc main() { " + p.body + " }\n"
		if err := os.WriteFile(src, []byte(prog), 0o600); err != nil {
			t.Fatal(err)
		}
		pkg := filepath.Join(dir, "internal", "linkprobe", name)
		replace[filepath.Join(pkg, "main.go")] = src
		pkgs = append(pkgs, pkg)
	}
	overlay, err := json.Marshal(map[string]any{"Replace": replace})
	if err != nil {
		t.Fatal(err)
	}
	overlayFile := filepath.Join(tmp, "overlay.json")
	if err := os.WriteFile(overlayFile, overlay, 0o600); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(tmp, "bin") + string(filepath.Separator)
	cmd := exec.CommandContext(t.Context(), gobin, append([]string{"build", "-overlay", overlayFile, "-o", bin}, pkgs...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("building the probes: %v\n%s", err, out)
	}
	// A stretch from the middle of each file stands for it.
	mark := func(b []byte) []byte { return b[len(b)/2 : len(b)/2+256] }
	return func(name string, file []byte) bool {
		exe := filepath.Join(tmp, "bin", name)
		if _, err := os.Stat(exe + ".exe"); err == nil {
			exe += ".exe"
		}
		b, err := os.ReadFile(exe)
		if err != nil {
			t.Fatal(err)
		}
		return bytes.Contains(b, mark(file))
	}
}

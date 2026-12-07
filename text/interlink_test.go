package text

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// A program carries the Inter files it names and no others. One that sets text in Regular and SemiBold Italic leaves
// the other four out; one that names Medium carries it. A widget program carries the faces widget's tokens name,
// Medium among them, and leaves Medium Italic out, which no token names.
func TestOnlyTheWeightsAProgramNamesAreLinked(t *testing.T) {
	if testing.Short() {
		t.Skip("builds three programs")
	}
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
	probes := map[string]struct{ pkg, body string }{
		"plain":  {"text", `text.InterSemiBoldItalic().Shape("Plants", 14); text.Default().Shape("Plants", 14)`},
		"medium": {"text", `text.InterMedium().Shape("Plants", 14)`},
		"widget": {"widget", `widget.Font.Get(nil).Shape("Plants", 14); widget.BoldFont.Get(nil).Shape("Plants", 14)`},
	}
	replace := map[string]string{}
	pkgs := make([]string, 0, len(probes))
	for name, p := range probes {
		src := filepath.Join(tmp, name+".go")
		prog := "package main\n\nimport \"github.com/marrasen/gunim/" + p.pkg + "\"\n\nfunc main() { " + p.body + " }\n"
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
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("building the probes: %v\n%s", err, out)
	}
	// A stretch from the middle of each file stands for it.
	mark := func(b []byte) []byte { return b[len(b)/2 : len(b)/2+256] }
	holds := func(name string, file []byte) bool {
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
}

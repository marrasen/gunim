package text

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// A program carries the files of the Inter weights it names and no others. One that sets text in Regular and
// SemiBold leaves Medium out; one that names Medium carries it.
func TestOnlyTheWeightsAProgramNamesAreLinked(t *testing.T) {
	if testing.Short() {
		t.Skip("builds two programs")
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
	probes := map[string]string{
		"plain":  `text.Inter(text.SemiBold, true).Shape("Plants", 14); text.Default().Shape("Plants", 14)`,
		"medium": `text.Inter(text.Medium, false).Shape("Plants", 14)`,
	}
	replace := map[string]string{}
	pkgs := make([]string, 0, len(probes))
	for name, body := range probes {
		src := filepath.Join(tmp, name+".go")
		prog := "package main\n\nimport \"github.com/marrasen/gunim/text\"\n\nfunc main() { " + body + " }\n"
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
	if holds("plain", interMedium) || holds("plain", interMediumItalic) {
		t.Error("a program that never names Medium carries Inter Medium")
	}
	if !holds("medium", interMedium) {
		t.Error("a program that sets text in Medium lacks Inter Medium")
	}
}

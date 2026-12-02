package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The settings -godebug gives reach Go's runtime in the built program, after the package's own, which they win over.
// The test builds a program for this machine with the same flags, and asks it how panic(nil) ends, which panicnil
// decides.
func TestTheGodebugSettingsReachTheRuntime(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a program")
	}
	dir := t.TempDir()
	src := `package main

import "fmt"

func main() {
	defer func() { fmt.Print(recover() == nil) }()
	panic(nil)
}
`
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module p\n\ngo 1.24\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	run := func(own, godebug string) string {
		t.Helper()
		exe := filepath.Join(dir, "p")
		if runtime.GOOS == "windows" {
			exe += ".exe"
		}
		build := exec.CommandContext(t.Context(), "go", "build", "-trimpath", linkFlags(own, godebug), "-o", exe, ".")
		build.Dir = dir
		build.Env = append(os.Environ(), "CGO_ENABLED=0", "GOFLAGS=", "GODEBUG=")
		if out, err := build.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		cmd := exec.CommandContext(t.Context(), exe)
		cmd.Env = append(os.Environ(), "GODEBUG=")
		out, err := cmd.Output()
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(string(out))
	}
	for _, c := range []struct {
		own, godebug, nilKept string
	}{
		{"", "", "false"},
		{"", "panicnil=1", "true"},
		{"panicnil=1", "", "false"},
		{"panicnil=0", "panicnil=1", "true"},
		{"panicnil=1", "panicnil=0", "false"},
	} {
		if got := run(c.own, c.godebug); got != c.nilKept {
			t.Errorf("own %q, -godebug %q: recover() == nil is %s, want %s", c.own, c.godebug, got, c.nilKept)
		}
	}
}

func TestGodebugTakesOnlyNameValueSettings(t *testing.T) {
	for _, ok := range []string{"", "madvdontneed=1", "madvdontneed=1,panicnil=1"} {
		if err := checkGODEBUG(ok); err != nil {
			t.Errorf("%q is refused: %v", ok, err)
		}
	}
	for _, bad := range []string{"madvdontneed", "=1", "a=", "a=1,", "a=1 -X=b=2", "a='1'", `a="1"`} {
		if checkGODEBUG(bad) == nil {
			t.Errorf("%q is taken", bad)
		}
	}
}

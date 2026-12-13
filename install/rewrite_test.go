package install

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

// RewriteFiles puts back a file that was changed or removed, with the
// bytes the program carries, and leaves the program itself alone.
func TestRewriteFilesPutsThemBack(t *testing.T) {
	dir := t.TempDir()
	a := App{Name: "studio", Dir: func() (string, error) { return dir, nil },
		Files: fstest.MapFS{"lib/engine.so": {Data: []byte("engine")}, "README.txt": {Data: []byte("read me")}}}
	if err := RewriteFiles(context.Background(), a); !errors.Is(err, ErrNotInstalled) {
		t.Fatalf("RewriteFiles with nothing installed: %v, want ErrNotInstalled", err)
	}
	if left, _ := os.ReadDir(dir); len(left) > 0 {
		t.Fatalf("RewriteFiles with nothing installed wrote %v", left)
	}
	exe := filepath.Join(dir, "studio"+exeSuffix)
	if err := os.WriteFile(exe, []byte("one"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := (&manifest{ID: a.id(), Version: "v1.0.0"}).write(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "lib", "engine.so"), []byte("damaged"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := RewriteFiles(context.Background(), a); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"lib/engine.so": "engine", "README.txt": "read me", "studio" + exeSuffix: "one"} {
		got, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
		if err != nil || string(got) != want {
			t.Errorf("%s holds %q, %v; want %q", name, got, err, want)
		}
	}
	if err := RewriteFiles(context.Background(), App{}); err == nil {
		t.Error("an App with no name was rewritten")
	}
}

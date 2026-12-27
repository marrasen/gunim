package desktop

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// A file opened in its program starts the program in the system folder, not the file's.
func TestOpenStartsInTheSystemFolder(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "where.cmd")
	if err := os.WriteFile(script, []byte("@cd > \"%~dp0where.txt\"\r\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// By its name alone, from the app's working folder: it still finds the file there.
	t.Chdir(dir)
	if err := shellOpen(0, filepath.Base(script)); err != nil {
		t.Fatal(err)
	}
	sys, err := windows.GetSystemDirectory()
	if err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(time.Minute); ; time.Sleep(50 * time.Millisecond) {
		b, err := os.ReadFile(filepath.Join(dir, "where.txt"))
		if got := strings.TrimSpace(string(b)); err == nil && got != "" {
			if !strings.EqualFold(got, sys) {
				t.Fatalf("the program started in %q, not %q", got, sys)
			}
			return
		}
		if time.Now().After(end) {
			t.Fatal("the program never said where it started")
		}
	}
}

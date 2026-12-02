//go:build windows

package install

import (
	"strconv"
	"testing"
	"time"

	"golang.org/x/sys/windows/registry"
)

// A scheme is registered under the classes key as a link Windows hands
// the program, marked the program's; one another program has is left to
// it; a scheme dropped from the App goes at the next registering, and
// the rest at the uninstall's.
func TestSchemesInTheRegistry(t *testing.T) {
	// A key of the test's own, so the user's own classes are never
	// touched.
	base := `Software\gunim-test-` + strconv.FormatInt(time.Now().UnixNano(), 36)
	classes := base + `\Classes\`
	t.Cleanup(func() { _ = deleteTree(base) })
	exe := `C:\Users\u\AppData\Local\Programs\studio\studio.exe`
	in := Installation{Dir: `C:\Users\u\AppData\Local\Programs\studio`, Exe: exe}
	a := &App{Name: "Studio", Schemes: []Scheme{{Name: "studio", Args: []string{"-join", "a b"}}, {Name: "taken"}}}
	if err := setDefault(classes+`taken\shell\open\command`, `"C:\other.exe" "%1"`); err != nil {
		t.Fatal(err)
	}
	if err := setSchemes(classes, a, in); err != nil {
		t.Fatal(err)
	}
	key := classes + "studio"
	if got := getDefault(key); got != "URL:Studio link" {
		t.Errorf("default value %q", got)
	}
	if !hasValue(key, "URL Protocol") || getValue(key, "URL Protocol") != "" {
		t.Error("no empty URL Protocol value")
	}
	if got := getDefault(key + `\DefaultIcon`); got != `"`+exe+`",0` {
		t.Errorf("icon %q", got)
	}
	want := `"` + exe + `" -join "a b" "%1"`
	if got := getDefault(key + `\shell\open\command`); got != want {
		t.Errorf("command %q, want %q", got, want)
	}
	if got := getDefault(classes + `taken\shell\open\command`); got != `"C:\other.exe" "%1"` {
		t.Errorf("another program's scheme was taken: %q", got)
	}

	// Again, as an update does: the same, and a dropped scheme goes.
	a.Schemes = []Scheme{{Name: "other", Label: "Other"}}
	if err := setSchemes(classes, a, in); err != nil {
		t.Fatal(err)
	}
	if keyExists(key) {
		t.Error("the dropped scheme is still there")
	}
	if got := getDefault(classes + "other"); got != "URL:Other" {
		t.Errorf("default value %q", got)
	}
	if err := dropSchemes(classes, a); err != nil {
		t.Fatal(err)
	}
	if keyExists(classes+"other") || !keyExists(classes+"taken") {
		t.Error("the uninstall took the wrong schemes")
	}
}

// hasValue reports whether the user's key path has the value name.
func hasValue(path, name string) bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, path, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer func() { _ = k.Close() }()
	_, _, err = k.GetStringValue(name)
	return err == nil
}

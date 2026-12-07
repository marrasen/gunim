package text_test

import (
	"os"
	"os/exec"
	"testing"

	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/widget"
)

// widget.MediumFont is Inter Medium, parsed the first time the token is read and not before: a program that imports
// widget and never sets text at 500 spends no time on it.
func TestMediumFontIsParsedOnFirstUse(t *testing.T) {
	if os.Getenv("GUNIM_MEDIUM_CHILD") == "" {
		// Run alone in a fresh process, so no other test has read the token first.
		cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestMediumFontIsParsedOnFirstUse$", "-test.v")
		cmd.Env = append(os.Environ(), "GUNIM_MEDIUM_CHILD=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}
	if widget.MediumFont.Key() != "text.font.medium" {
		t.Fatalf("MediumFont's key is %q, want text.font.medium", widget.MediumFont.Key())
	}
	for _, italic := range []bool{false, true} {
		if text.Parsed(text.Medium, italic) {
			t.Fatalf("Inter Medium (italic %v) is parsed before anything reads MediumFont", italic)
		}
	}
	if f := widget.MediumFont.Default(); f != text.Inter(text.Medium, false) {
		t.Fatal("MediumFont is another face than Inter Medium")
	}
	if !text.Parsed(text.Medium, false) {
		t.Fatal("reading MediumFont leaves Inter Medium unparsed")
	}
	if text.Parsed(text.Medium, true) {
		t.Fatal("reading MediumFont parses Inter Medium Italic too")
	}
}

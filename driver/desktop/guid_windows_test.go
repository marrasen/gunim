package desktop

import (
	"testing"

	"golang.org/x/sys/windows"

	"github.com/marrasen/gunim/internal/toast"
)

// guid reads a GUID as Windows does, in small letters and in capitals.
func TestGUIDReadsAsWindowsDoes(t *testing.T) {
	for _, s := range []string{
		"00000000-0000-0000-C000-000000000046",
		"94ea2b94-e9cc-49e0-c0ff-ee64ca8f5b90",
		"53E31837-6600-4A81-9395-75CFFE746F94",
		toast.ActivatorCLSID("Example.App"),
	} {
		want, err := windows.GUIDFromString("{" + s + "}")
		if err != nil {
			t.Fatal(err)
		}
		if got := guid(s); got != want {
			t.Errorf("guid(%q) = %v, want %v", s, got, want)
		}
	}
}

// Text that is no GUID panics, so a slip in a table shows at once.
func TestGUIDRefusesOtherText(t *testing.T) {
	for _, s := range []string{
		"",
		"94ea2b94-e9cc-49e0-c0ff-ee64ca8f5b9",
		"94ea2b94-e9cc-49e0-c0ff-ee64ca8f5b9g",
		"94ea2b94e-9cc-49e0-c0ff-ee64ca8f5b90",
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("guid(%q) didn't panic", s)
				}
			}()
			guid(s)
		}()
	}
}

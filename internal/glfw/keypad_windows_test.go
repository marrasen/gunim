package glfw

import "testing"

// Outside an input message, no key reads as typed on a device, so a key a program sends stays a navigation key.
func TestNoInputMessageIsFromHardware(t *testing.T) {
	if fromHardware() {
		t.Fatal("fromHardware is true with no input message")
	}
}

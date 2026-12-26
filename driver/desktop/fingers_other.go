//go:build linux || darwin

package desktop

// hasTouchScreen says gunim reads no touch screen's fingers here yet.
func hasTouchScreen() bool { return false }

// readsPadFingers says gunim reads no touchpad's fingers here yet.
func readsPadFingers() bool { return false }

package desktop

import (
	"os"
	"runtime"

	"golang.org/x/sys/windows"
)

var procGetSystemMetrics = windows.NewLazySystemDLL("user32.dll").NewProc("GetSystemMetrics")

const (
	smDigitizer   = 94
	nidMultiInput = 0x40
	nidReady      = 0x80
)

// hasTouchScreen says Windows has a touch screen ready that reads more
// than one finger.
func hasTouchScreen() bool {
	r, _, _ := procGetSystemMetrics.Call(smDigitizer)
	return r&(nidMultiInput|nidReady) == nidMultiInput|nidReady
}

// readsPadFingers says gunim reads a touchpad's fingers: through raw
// input, beside DirectManipulation, which runs on Intel and AMD
// processors and can be turned off.
func readsPadFingers() bool {
	return runtime.GOARCH == "amd64" && os.Getenv("GUNIM_NO_DIRECTMANIPULATION") == ""
}

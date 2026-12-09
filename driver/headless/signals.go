//go:build !js && !wasip1

package headless

import (
	"os"
	"syscall"
)

// stopSignals end Run.
var stopSignals = []os.Signal{syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM}

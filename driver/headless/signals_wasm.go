//go:build js || wasip1

package headless

import "os"

// stopSignals end Run.
var stopSignals = []os.Signal{os.Interrupt}

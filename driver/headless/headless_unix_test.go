//go:build linux || darwin

package headless_test

import (
	"context"
	"os"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/driver/headless"
)

// SIGHUP, SIGINT and SIGTERM each end Run, as a service manager stops a program, and close its windows.
func TestASignalEndsRun(t *testing.T) {
	for _, sig := range []syscall.Signal{syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM} {
		t.Run(sig.String(), func(t *testing.T) {
			d := headless.New()
			ended := make(chan error, 1)
			ready := make(chan struct{})
			go func() { ended <- d.Run(context.Background(), func() { close(ready) }) }()
			<-ready
			w, err := d.NewWindow(driver.Options{})
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = w.Close() }()
			if err := syscall.Kill(os.Getpid(), sig); err != nil {
				t.Fatal(err)
			}
			select {
			case err := <-ended:
				if err != nil {
					t.Fatal(err)
				}
			case <-time.After(5 * time.Second):
				t.Fatalf("%v did not end Run", sig)
			}
			// The window's input closes, after what it said as it opened
			for deadline := time.After(5 * time.Second); ; {
				select {
				case _, open := <-w.Input():
					if open {
						continue
					}
				case <-deadline:
					t.Error("the window's input is still open")
				}
				break
			}
		})
	}
}

// An app run headless loads no GL library and opens no display.
func TestNoGLIsLoaded(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("reads /proc/self/maps")
	}
	m := &mover{left: 100 * time.Millisecond}
	run(t, m, func(w *gunim.Window) {
		if _, err := w.Client().Access(context.Background()); err != nil {
			t.Error(err)
		}
	})
	maps, err := os.ReadFile("/proc/self/maps")
	if err != nil {
		t.Fatal(err)
	}
	for _, lib := range []string{"libGL", "libEGL", "libGLX", "libX11", "libvulkan"} {
		if strings.Contains(string(maps), lib) {
			t.Errorf("%s is loaded", lib)
		}
	}
}

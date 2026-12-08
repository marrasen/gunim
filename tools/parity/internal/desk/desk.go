// Package desk sets up the screen the parity tools shoot on, so a shot shows a widget as a real desktop shows it.
//
// On a private X display, such as an Xvfb with no desktop, [Compositor] starts xfwm4 with its compositor on. Without
// a compositor every popup window is opaque, so a menu, a drop-down or a picker draws square, with no border and no
// shadow, as no desktop shows it. [Still] waits for a window's frames to stop changing before the shot, in place of
// a fixed sleep that a slow machine outlasts.
package desk

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/marrasen/gunim"
)

// Compositor starts xfwm4 with its compositor on the X display that DISPLAY names, and returns a func that stops it.
// It leaves alone a display where a window manager already runs, and says so. With on false, or where it can't start
// one, it says what the shots will show instead. Windows and macOS composite on their own, so there it does nothing.
//
// The xfwm4 it starts is stopped by its PID, and it ends with the tool too, where the system allows (Linux).
func Compositor(on bool) (stop func()) {
	stop = func() {}
	switch runtime.GOOS {
	case "windows", "darwin", "ios", "android", "js":
		return stop
	}
	display := os.Getenv("DISPLAY")
	switch {
	case !on:
		say("compositor off (-compositor=false): popups draw square, with no border and no shadow")
		return stop
	case display == "":
		say("no DISPLAY set: no compositor started")
		return stop
	case wmRuns():
		say("a window manager already runs on %s; it is left alone, and popups round and cast shadows only if it composites", display)
		return stop
	}
	path, err := exec.LookPath("xfwm4")
	if err != nil {
		say("no xfwm4 on the PATH, so no compositor on %s: popups draw square, with no border and no shadow, as no desktop shows them; install xfwm4 to shoot them as a desktop does", display)
		return stop
	}
	// It runs until stop, so on no deadline.
	cmd := exec.CommandContext(context.Background(), path, "--compositor=on", "--sm-client-disable")
	var log bytes.Buffer
	cmd.Stdout, cmd.Stderr = &log, &log
	endWithParent(cmd)
	if err := cmd.Start(); err != nil {
		say("starting xfwm4 on %s: %v; popups draw square, with no border and no shadow", display, err)
		return stop
	}
	exited := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(exited)
	}()
	// xfwm4 marks the root window once it manages the screen; its compositor is on from then.
	deadline := time.After(5 * time.Second)
	for !wmRuns() {
		select {
		case <-exited:
			say("xfwm4 on %s ended at once: %s; popups draw square, with no border and no shadow", display, strings.TrimSpace(log.String()))
			return stop
		case <-deadline:
			say("xfwm4 on %s (pid %d) never marked the screen as managed; shooting on", display, cmd.Process.Pid)
			return kill(cmd, exited)
		case <-time.After(50 * time.Millisecond):
		}
	}
	say("started xfwm4 (pid %d) with its compositor on %s", cmd.Process.Pid, display)
	return kill(cmd, exited)
}

// kill returns a func that stops cmd by its PID and waits for it to end, once.
func kill(cmd *exec.Cmd, exited <-chan struct{}) func() {
	var once atomic.Bool
	return func() {
		if once.Swap(true) {
			return
		}
		_ = cmd.Process.Signal(syscall.SIGTERM)
		select {
		case <-exited:
		case <-time.After(2 * time.Second):
			_ = cmd.Process.Kill()
			<-exited
		}
	}
}

// wmRuns reports whether a window manager has marked the X display's root window as managed, as EWMH asks. Without
// xprop it reports false, and xfwm4 then refuses a screen that is managed already.
func wmRuns() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "xprop", "-root", "_NET_SUPPORTING_WM_CHECK").Output()
	return err == nil && strings.Contains(string(out), "window id")
}

func say(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "desk: "+format+"\n", args...)
}

// blends holds what the last [Note] saw: 0 for nothing yet, 1 for popups that blend, 2 for opaque ones.
var blends atomic.Int32

// Note records whether u's popups blend with what is behind them, for [Report]. Call it on the UI goroutine, such
// as from a view's update, once the window has shown.
func Note(u *gunim.UI) {
	if u.Blends() {
		blends.Store(1)
	} else {
		blends.Store(2)
	}
}

// Report says how the popups in the shots look, from what [Note] saw last.
func Report() {
	switch blends.Load() {
	case 1:
		say("popups blend with what is behind them: round, with a border and a shadow")
	case 2:
		say("popups are opaque: they draw square, with no border and no shadow; a compositor rounds them")
	}
}

// A Shooter takes a window's next frame, as [gunim.Client.Shot] does.
type Shooter func(ctx context.Context) (*image.RGBA, error)

// Shot is c's Shot, tried again where a busy machine drew no frame in time.
func Shot(c gunim.Client) Shooter {
	return func(ctx context.Context) (*image.RGBA, error) {
		var err error
		for range 30 {
			var img *image.RGBA
			if img, err = c.Shot(ctx); err == nil {
				return img, nil
			}
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
		}
		return nil, err
	}
}

// Longest is how long [Still] watches before it shoots the window as it is.
const Longest = 15 * time.Second

// Still waits least, and then takes frames until they stay the same for quiet, and returns the last. A spring still
// moving, a popup still opening or a list still scrolling changes the frame, so the shot waits for it however slow
// the machine draws. With quiet 0 it waits least and takes one frame, as a fixed sleep does. Past [Longest] it says
// so and returns the frame it has, as for a page that moves for good, such as one with a spinner.
func Still(ctx context.Context, shoot Shooter, least, quiet time.Duration) (*image.RGBA, error) {
	if err := wait(ctx, least); err != nil {
		return nil, err
	}
	img, err := shoot(ctx)
	if err != nil || quiet <= 0 {
		return img, err
	}
	start, same := time.Now(), time.Now()
	for {
		if err := wait(ctx, quiet/4); err != nil {
			return nil, err
		}
		next, err := shoot(ctx)
		if err != nil {
			return nil, err
		}
		if !equal(img, next) {
			same = time.Now()
		}
		img = next
		switch {
		case time.Since(same) >= quiet:
			return img, nil
		case time.Since(start) >= Longest:
			say("frames still changing after %v, as they do under a spinner or an indeterminate bar; shooting as it is", Longest)
			return img, nil
		}
	}
}

func equal(a, b *image.RGBA) bool {
	return a.Bounds() == b.Bounds() && a.Stride == b.Stride && bytes.Equal(a.Pix, b.Pix)
}

func wait(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

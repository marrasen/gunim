// Package desk sets up the screen the parity tools shoot on, so a shot shows a widget as a real desktop shows it.
//
// On a private X display, such as an Xvfb with no desktop, [Compositor] starts xfwm4 with its compositor on. Without
// a compositor every popup window is opaque, so a menu, a drop-down or a picker draws square, with no border and no
// shadow, as no desktop shows it. [Still] waits for a window's frames to stop changing before the shot, in place of
// a fixed sleep that a slow machine outlasts.
package desk

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/marrasen/gunim"
)

// Compositor starts xfwm4 with its compositor on the X display that DISPLAY names, and returns a func that stops it.
// It leaves alone a display where a window manager already runs, and says so. With on false, or where it can't start
// one, it says what the shots will show instead. Windows and macOS composite on their own, so there it does nothing.
//
// xfwm4 runs apart from the user's session: on a D-Bus session bus of its own, with a home and settings folders in a
// temporary folder, so it reads none of the user's settings and starts nothing on the user's bus. stop ends xfwm4,
// what its bus started, such as xfconfd, and the bus, each by its PID, and removes the folder. xfwm4 and the bus end
// with the tool too, where the system allows (Linux).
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
	d, err := newDesk()
	if err != nil {
		say("setting up a session for xfwm4: %v; popups draw square, with no border and no shadow", err)
		return stop
	}
	// It runs until stop, so on no deadline.
	cmd := exec.CommandContext(context.Background(), path, "--compositor=on", "--sm-client-disable")
	cmd.Env = d.env
	var log bytes.Buffer
	cmd.Stdout, cmd.Stderr = &log, &log
	endWithParent(cmd)
	if err := cmd.Start(); err != nil {
		say("starting xfwm4 on %s: %v; popups draw square, with no border and no shadow", display, err)
		d.stop()
		return stop
	}
	d.wm = started(cmd)
	// xfwm4 marks the root window once it manages the screen; its compositor is on from then.
	deadline := time.After(5 * time.Second)
	for !wmRuns() {
		select {
		case <-d.wm.exited:
			say("xfwm4 on %s ended at once: %s; popups draw square, with no border and no shadow", display, strings.TrimSpace(log.String()))
			d.stop()
			return stop
		case <-deadline:
			say("xfwm4 on %s (pid %d) never marked the screen as managed; shooting on", display, cmd.Process.Pid)
			return d.stopper()
		case <-time.After(50 * time.Millisecond):
		}
	}
	say("started xfwm4 (pid %d) with its compositor on %s, on a D-Bus session of its own (pid %d)", cmd.Process.Pid, display, d.bus.cmd.Process.Pid)
	return d.stopper()
}

// A desk is the session xfwm4 runs in: a temporary folder for its home and settings, and a D-Bus session bus of its
// own.
type desk struct {
	dir     string
	env     []string
	bus, wm *proc
}

// A proc is a process the desk started, and a channel closed once it has ended.
type proc struct {
	cmd    *exec.Cmd
	exited chan struct{}
}

func started(cmd *exec.Cmd) *proc {
	p := &proc{cmd: cmd, exited: make(chan struct{})}
	go func() {
		_ = cmd.Wait()
		close(p.exited)
	}()
	return p
}

// end stops p by its PID and waits for it to end: SIGTERM, and after 2 s SIGKILL.
func (p *proc) end() {
	if p == nil {
		return
	}
	_ = p.cmd.Process.Signal(syscall.SIGTERM)
	select {
	case <-p.exited:
	case <-time.After(2 * time.Second):
		_ = p.cmd.Process.Kill()
		<-p.exited
	}
}

// newDesk makes the session's folder and starts its bus.
func newDesk() (*desk, error) {
	sweep()
	dir, err := os.MkdirTemp("", "gunim-desk-")
	if err != nil {
		return nil, err
	}
	d := &desk{dir: dir}
	for _, sub := range []string{"config", "data", "cache", "run"} {
		if err := os.Mkdir(filepath.Join(dir, sub), 0o700); err != nil {
			d.stop()
			return nil, err
		}
	}
	// Only what xfwm4 needs to find its programs and the display; the rest of the user's session stays out.
	env := []string{
		"HOME=" + dir,
		"XDG_CONFIG_HOME=" + filepath.Join(dir, "config"),
		"XDG_DATA_HOME=" + filepath.Join(dir, "data"),
		"XDG_CACHE_HOME=" + filepath.Join(dir, "cache"),
		"XDG_RUNTIME_DIR=" + filepath.Join(dir, "run"),
		// No accessibility bus and no gvfs, whose daemons GTK and GIO would start: xfwm4 needs neither.
		"NO_AT_BRIDGE=1",
		"GIO_USE_VFS=local",
		"GVFS_DISABLE_FUSE=1",
	}
	for _, k := range []string{"PATH", "DISPLAY", "XAUTHORITY", "LANG"} {
		if v, ok := os.LookupEnv(k); ok {
			env = append(env, k+"="+v)
		}
	}
	busPath, err := exec.LookPath("dbus-daemon")
	if err != nil {
		d.stop()
		return nil, errors.New("no dbus-daemon on the PATH for xfwm4's settings")
	}
	address := "unix:path=" + filepath.Join(dir, "run", "bus")
	// The bus runs until stop, so on no deadline.
	bus := exec.CommandContext(context.Background(), busPath, "--session", "--nofork", "--nopidfile", "--address="+address, "--print-address")
	bus.Env = env
	out, err := bus.StdoutPipe()
	if err != nil {
		d.stop()
		return nil, err
	}
	endWithParent(bus)
	if err := bus.Start(); err != nil {
		d.stop()
		return nil, err
	}
	d.bus = started(bus)
	// The bus prints its address once it listens.
	ready := make(chan error, 1)
	go func() {
		line, err := bufio.NewReader(out).ReadString('\n')
		if err == nil && strings.TrimSpace(line) == "" {
			err = errors.New("the bus printed no address")
		}
		ready <- err
		_, _ = io.Copy(io.Discard, out)
	}()
	select {
	case err = <-ready:
	case <-time.After(5 * time.Second):
		err = errors.New("the bus never said it listens")
	}
	if err != nil {
		d.stop()
		return nil, fmt.Errorf("starting dbus-daemon: %w", err)
	}
	env = append(env, "DBUS_SESSION_BUS_ADDRESS="+address)
	d.env = env
	return d, nil
}

// sweep removes the folders of sessions a tool that died left behind: older than a minute, with no process in them.
func sweep() {
	dirs, _ := filepath.Glob(filepath.Join(os.TempDir(), "gunim-desk-*"))
	for _, dir := range dirs {
		info, err := os.Stat(dir)
		if err != nil || !info.IsDir() || time.Since(info.ModTime()) < time.Minute {
			continue
		}
		if len((&desk{dir: dir}).members()) == 0 {
			_ = os.RemoveAll(dir)
		}
	}
}

// stopper returns a func that stops the desk, once.
func (d *desk) stopper() func() {
	var once sync.Once
	return func() { once.Do(d.stop) }
}

// stop ends xfwm4, then what the bus started for it, such as xfconfd, then the bus, each by its PID, and removes the
// session's folder.
func (d *desk) stop() {
	var ended []string
	if d.wm != nil {
		d.wm.end()
		ended = append(ended, fmt.Sprintf("xfwm4 (pid %d)", d.wm.cmd.Process.Pid))
	}
	if d.bus != nil {
		// A service the bus starts, as xfconfd, may leave the bus's children, so it is found by its environment, which
		// names the session's folder.
		for _, pid := range d.members() {
			if pid != d.bus.cmd.Process.Pid {
				name := command(pid)
				endPID(pid)
				ended = append(ended, fmt.Sprintf("%s (pid %d)", name, pid))
			}
		}
		d.bus.end()
		ended = append(ended, fmt.Sprintf("its D-Bus session (pid %d)", d.bus.cmd.Process.Pid))
		// What lost its bus may still be on its way out; end any left, so none writes to the folder once it is gone.
		for range 3 {
			left := d.members()
			if len(left) == 0 {
				break
			}
			for _, pid := range left {
				name := command(pid)
				endPID(pid)
				ended = append(ended, fmt.Sprintf("%s (pid %d)", name, pid))
			}
		}
	}
	_ = os.RemoveAll(d.dir)
	if len(ended) > 0 {
		say("stopped %s", strings.Join(ended, ", "))
	}
}

// command is the name of the program pid runs.
func command(pid int) string {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/comm")
	if err != nil {
		return "a process"
	}
	return strings.TrimSpace(string(b))
}

// members lists the processes whose environment names the session's folder: every process started in the session.
// Where there is no /proc it lists none.
func (d *desk) members() []int {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil
	}
	mark := []byte("HOME=" + d.dir + "\x00")
	var out []int
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid == os.Getpid() {
			continue
		}
		env, err := os.ReadFile("/proc/" + e.Name() + "/environ")
		if err == nil && bytes.Contains(env, mark) {
			out = append(out, pid)
		}
	}
	return out
}

// endPID stops a process the desk did not start itself, such as a service its bus started, by its PID: SIGTERM, and
// after 2 s SIGKILL.
func endPID(pid int) {
	p, err := os.FindProcess(pid)
	if err != nil {
		return
	}
	if p.Signal(syscall.SIGTERM) != nil {
		return
	}
	for range 40 {
		if !alive(pid) {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	_ = p.Kill()
}

// alive reports whether pid still runs, and is no zombie waiting for its parent.
func alive(pid int) bool {
	stat, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return false
	}
	rest := string(stat)
	if i := strings.LastIndexByte(rest, ')'); i >= 0 {
		rest = rest[i+1:]
	}
	fields := strings.Fields(rest)
	return len(fields) > 0 && fields[0] != "Z"
}

// wmRuns reports whether a window manager manages the X display: the root window names a check window, as EWMH asks,
// and that window still exists. A mark left by a window manager that has ended names a window gone, and counts as
// none. Without xprop it reports false, and xfwm4 then refuses a screen that is managed already.
func wmRuns() bool {
	id, ok := wmCheck("-root")
	if !ok {
		return false
	}
	// The check window names itself, while its window manager runs.
	self, ok := wmCheck("-id", id)
	return ok && self == id
}

// wmCheck returns the window that the window xprop's args name gives as _NET_SUPPORTING_WM_CHECK.
func wmCheck(args ...string) (string, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "xprop", append(args, "_NET_SUPPORTING_WM_CHECK")...).Output()
	if err != nil {
		return "", false
	}
	_, id, ok := strings.Cut(string(out), "window id # ")
	if !ok {
		return "", false
	}
	id = strings.TrimSpace(id)
	return id, id != ""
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

// Package headless is a driver that runs an app with no display and no GPU, as on a server.
//
// Windows are laid out and their animations step, so their sizes and state are right, but nothing is painted unless
// something reads what a window drew, as [gunim.Client.Access] does, and no GL is loaded. A window builds frames only
// while something changes, paced at the pretend monitor's rate, and an idle app runs nothing on a timer. The
// clipboard is kept in memory, no window has the keyboard, and there is no tray and no notifications.
//
//	err := gunim.MainWith(ctx, headless.New(), fn)
//
// Run ends on ctx, as the last window closes, and on SIGHUP, SIGINT and SIGTERM.
//
// [gunim.Client.Access]: https://pkg.go.dev/github.com/marrasen/gunim#Client.Access
package headless

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"sync"
	"time"

	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
)

// Monitor is the pretend display every window of a [Driver] is on.
var Monitor = driver.Monitor{
	Name:             "headless",
	Bounds:           geom.Rect{Max: geom.Pt(1920, 1080)},
	WorkArea:         geom.Rect{Max: geom.Pt(1920, 1080)},
	RefreshRate:      60,
	Scale:            1,
	CoordsPerLogical: 1,
	Primary:          true,
}

// ErrStopped is returned by NewWindow once Run has ended.
var ErrStopped = errors.New("headless: the driver has stopped")

// A Driver runs windows nobody sees. Make one with [New].
type Driver struct {
	mu      sync.Mutex
	windows []*window
	// opened says a window has opened, or StayOpen was turned on, so the last one closing ends Run.
	opened, stayOpen, stopped bool
	// changed wakes Run when a window closes or StayOpen changes.
	changed chan struct{}
	clip    string
}

// New returns a driver for [gunim.MainWith].
//
// [gunim.MainWith]: https://pkg.go.dev/github.com/marrasen/gunim#MainWith
func New() *Driver {
	return &Driver{changed: make(chan struct{}, 1)}
}

// Run implements [driver.Driver]. It waits for ctx to end, the last window to close, or SIGHUP, SIGINT or SIGTERM,
// and then closes the windows still open. A signal is a normal end, as ctx ending is.
func (d *Driver) Run(ctx context.Context, ready func()) error {
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, stopSignals...)
	defer signal.Stop(sigs)
	ready()
	for !d.ended() {
		select {
		case <-ctx.Done():
		case <-sigs:
		case <-d.changed:
			continue
		}
		break
	}
	d.mu.Lock()
	d.stopped = true
	ws := d.windows
	d.windows = nil
	d.mu.Unlock()
	for _, w := range ws {
		w.end()
	}
	return nil
}

// ended reports whether the last window has closed, with nothing keeping Run going.
func (d *Driver) ended() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.opened && len(d.windows) == 0 && !d.stayOpen
}

// kick wakes Run to look again.
func (d *Driver) kick() {
	select {
	case d.changed <- struct{}{}:
	default:
	}
}

// StayOpen implements [driver.StayOpener].
func (d *Driver) StayOpen(on bool) {
	d.mu.Lock()
	if on {
		d.opened = true
	}
	d.stayOpen = on
	d.mu.Unlock()
	d.kick()
}

// Monitors implements [driver.Driver]: the one pretend [Monitor].
func (d *Driver) Monitors() []driver.Monitor { return []driver.Monitor{Monitor} }

// NewWindow implements [driver.Driver]. A popup's frames are reported as they are presented, as on a display; any
// other window is [driver.Unseen].
func (d *Driver) NewWindow(o driver.Options) (driver.Window, error) {
	size := o.Size
	if size.W <= 0 || size.H <= 0 {
		size = geom.Sz(800, 600)
	}
	if o.Place != nil && !o.Place.Bounds.Empty() {
		size = o.Place.Bounds.Size()
	}
	w := &window{
		d:         d,
		size:      size,
		title:     o.Title,
		presented: make(chan driver.Frame, 1),
		input:     make(chan any, 1),
		due:       make(chan struct{}, 1),
		quit:      make(chan struct{}),
	}
	// Nobody types into it, so it never has the keyboard, and no cursor blinks in it
	w.input <- driver.WindowFocus{Focused: false}
	d.mu.Lock()
	if d.stopped {
		d.mu.Unlock()
		return nil, ErrStopped
	}
	d.windows = append(d.windows, w)
	d.opened = true
	d.mu.Unlock()
	go w.pace()
	if o.Kind == driver.KindPopup {
		return &popup{w}, nil
	}
	return &unseen{w}, nil
}

// forget takes w off the driver's windows, and wakes Run where it was the last.
func (d *Driver) forget(w *window) {
	d.mu.Lock()
	for i, x := range d.windows {
		if x == w {
			d.windows = append(d.windows[:i], d.windows[i+1:]...)
			break
		}
	}
	d.mu.Unlock()
	d.kick()
}

// window is what every headless window is.
type window struct {
	d     *Driver
	mu    sync.Mutex
	size  geom.Size
	title string
	// presented reports frames, and input closes as the driver ends the window.
	presented chan driver.Frame
	input     chan any
	// due asks pace to report a frame, and quit stops it.
	due      chan struct{}
	quit     chan struct{}
	endOnce  sync.Once
	quitOnce sync.Once
}

// pace reports each frame asked for on presented, at the next refresh, until the window closes. Refreshes fall on a
// fixed grid from when pace started, as a display's do, and each frame is reported at a later one than the frame
// before.
func (w *window) pace() {
	interval := time.Duration(float64(time.Second) / Monitor.RefreshRate)
	start := time.Now()
	var shown time.Time
	timer := time.NewTimer(0)
	<-timer.C
	for {
		select {
		case <-w.quit:
			return
		case <-w.due:
		}
		at := time.Now()
		if shown.After(at) {
			at = shown
		}
		next := nextRefresh(start, at, interval)
		timer.Reset(time.Until(next))
		select {
		case <-w.quit:
			timer.Stop()
			return
		case <-timer.C:
		}
		shown = next
		select {
		case w.presented <- driver.Frame{Shown: shown}:
		case <-w.quit:
			return
		}
	}
}

// nextRefresh is the first refresh strictly after t, on the grid of interval from start.
func nextRefresh(start, t time.Time, interval time.Duration) time.Time {
	n := int64(t.Sub(start)/interval) + 1
	return start.Add(time.Duration(n) * interval)
}

// report asks for a frame to be reported.
func (w *window) report() {
	select {
	case w.due <- struct{}{}:
	default:
	}
}

// end closes the window's input, which ends the engine's loop for it, as Run ends.
func (w *window) end() {
	w.endOnce.Do(func() { close(w.input) })
}

// Presented implements [driver.Window].
func (w *window) Presented() <-chan driver.Frame { return w.presented }

// Input implements [driver.Window]: it says the window is without the keyboard, and closes as Run ends.
func (w *window) Input() <-chan any { return w.input }

// Scale implements [driver.Window]: the pretend [Monitor]'s.
func (w *window) Scale() float32 { return Monitor.Scale }

// RefreshRate implements [driver.Window]: the pretend [Monitor]'s.
func (w *window) RefreshRate() float64 { return Monitor.RefreshRate }

// Size implements [driver.Window].
func (w *window) Size() geom.Size {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.size
}

// Place implements [driver.Placer]: a popup takes the size asked for.
func (w *window) Place(_ geom.Rect, size geom.Size) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.size = size
	return nil
}

// SetTitle implements [driver.Titler].
func (w *window) SetTitle(title string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.title = title
}

// Title returns the title last set.
func (w *window) Title() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.title
}

// Clipboard returns the driver's clipboard, kept in memory and shared by its windows.
func (w *window) Clipboard() (string, error) {
	w.d.mu.Lock()
	defer w.d.mu.Unlock()
	return w.d.clip, nil
}

// SetClipboard sets the driver's clipboard.
func (w *window) SetClipboard(s string) error {
	w.d.mu.Lock()
	defer w.d.mu.Unlock()
	w.d.clip = s
	return nil
}

// Close stops the window and takes it off the driver.
func (w *window) Close() error {
	w.quitOnce.Do(func() {
		close(w.quit)
		w.d.forget(w)
	})
	return nil
}

// unseen is a window the engine builds frames for and paints only when looked at; see [driver.Unseen].
type unseen struct{ *window }

// Present implements [driver.Window]: the frame is read and dropped.
func (u *unseen) Present([]paint.Op, []geom.Rect) error { return nil }

// Built implements [driver.Unseen].
func (u *unseen) Built() { u.report() }

// popup is a popup's window, whose frames are reported as they are presented.
type popup struct{ *window }

// Present implements [driver.Window].
func (p *popup) Present([]paint.Op, []geom.Rect) error {
	p.report()
	return nil
}

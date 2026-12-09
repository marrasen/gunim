package headless_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/driver/headless"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
)

// mover is a node that moves for a while as it opens, and records each frame it lays out and paints.
type mover struct {
	mu sync.Mutex
	// left is how long it still moves.
	left time.Duration
	// laid are the frames laid out, and sizes the size each was laid out at.
	laid    []gunim.Frame
	sizes   []geom.Size
	painted int
}

func (m *mover) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.laid = append(m.laid, f)
	m.sizes = append(m.sizes, c.Max)
	return c.Max
}

func (m *mover) Paint(*paint.Painter, gunim.Frame, geom.Size, gunim.Children) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.painted++
}

func (m *mover) Step(dt time.Duration) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.left = max(m.left-dt, 0)
	return m.left > 0
}

// counts returns how many frames m has laid out and painted.
func (m *mover) counts() (laid, painted int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.laid), m.painted
}

// await reports whether ok comes true within a while.
func await(ok func() bool) bool {
	for end := time.Now().Add(5 * time.Second); !ok(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			return false
		}
	}
	return true
}

// run runs fn in an app on a headless driver, with a window showing m, and fails where the app ends in error. fn
// runs on the app's goroutine, so it fails with t.Error, never t.Fatal.
func run(t *testing.T, m *mover, fn func(*gunim.Window)) {
	t.Helper()
	err := gunim.MainWith(context.Background(), headless.New(), func(a *gunim.App) error {
		w, err := a.NewWindow(gunim.WindowOptions{Title: "headless", Size: geom.Sz(640, 480), Root: m})
		if err != nil {
			return err
		}
		// A command draws the first frame, as an app mounting its views does
		if err := w.Client().SetTheme("default"); err != nil {
			return err
		}
		fn(w)
		w.Close()
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Every frame steps time on by about a refresh, and the window stops building frames once nothing moves.
func TestFramesRunOnlyWhileSomethingMoves(t *testing.T) {
	m := &mover{left: 300 * time.Millisecond}
	run(t, m, func(w *gunim.Window) {
		rest := func() int64 {
			var last int64 = -1
			for {
				time.Sleep(300 * time.Millisecond)
				n := w.Stats().Frames
				if n == last {
					return n
				}
				last = n
			}
		}
		after := rest()
		laid1, _ := m.counts()
		if after < 10 || after > 60 {
			t.Errorf("%d frames for 300 ms of motion at 60 Hz", after)
		}
		m.mu.Lock()
		frames := m.laid[:laid1]
		m.mu.Unlock()
		for i, f := range frames {
			if f.Delta <= 0 || f.Delta > time.Second {
				t.Errorf("frame %d stepped %v", i, f.Delta)
			}
			if i > 0 && !f.Now.After(frames[i-1].Now) {
				t.Errorf("frame %d at %v, not after the frame before at %v", i, f.Now, frames[i-1].Now)
			}
		}
		// Idle, it builds no frame at all
		time.Sleep(300 * time.Millisecond)
		if n := w.Stats().Frames; n != after {
			t.Errorf("idle, the window built %d frames", n-after)
		}
	})
}

// Every frame is laid out at the window's size, and none is painted until something reads what the window drew.
func TestNothingIsPaintedUntilRead(t *testing.T) {
	m := &mover{left: 200 * time.Millisecond}
	run(t, m, func(w *gunim.Window) {
		if !await(func() bool { laid, _ := m.counts(); return laid > 5 }) {
			t.Error("no frames laid out")
			return
		}
		m.mu.Lock()
		for i, s := range m.sizes {
			if s != geom.Sz(640, 480) {
				t.Errorf("frame %d laid out at %v", i, s)
			}
		}
		m.mu.Unlock()
		if _, painted := m.counts(); painted != 0 {
			t.Errorf("%d frames painted with nobody looking", painted)
		}
		tree, err := w.Client().Access(context.Background())
		if err != nil {
			t.Error(err)
			return
		}
		if _, painted := m.counts(); painted != 1 {
			t.Errorf("read, %d frames painted", painted)
		}
		if r := tree.Root; r == nil || r.Name != "headless" || r.Bounds.Size() != geom.Sz(640, 480) {
			t.Errorf("the tree read is %+v, info %+v, bounds %v, %d children", r, r.Info, r.Bounds, len(r.Children))
		}
	})
}

// The app ends as ctx does, and its windows close: their intents end, which ends fn.
func TestTheAppEndsWithItsContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	ended := make(chan error, 1)
	go func() {
		ended <- gunim.MainWith(ctx, headless.New(), func(a *gunim.App) error {
			w, err := a.NewWindow(gunim.WindowOptions{Root: &mover{}})
			if err != nil {
				return err
			}
			cancel()
			for range w.Client().Intents() {
			}
			return nil
		})
	}()
	select {
	case err := <-ended:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the app went on with its context ended")
	}
}

// Run ends as the last window closes, unless the driver is to stay open.
func TestRunEndsWithTheLastWindow(t *testing.T) {
	d := headless.New()
	ended := make(chan error, 1)
	ready := make(chan struct{})
	go func() { ended <- d.Run(context.Background(), func() { close(ready) }) }()
	<-ready
	a, err := d.NewWindow(driver.Options{})
	if err != nil {
		t.Fatal(err)
	}
	b, err := d.NewWindow(driver.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	d.StayOpen(true)
	if err := b.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-ended:
		t.Fatalf("Run ended with the driver to stay open: %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	d.StayOpen(false)
	select {
	case err := <-ended:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run went on with no window open")
	}
	if _, err := d.NewWindow(driver.Options{}); !errors.Is(err, headless.ErrStopped) {
		t.Errorf("a window opened after Run ended: %v", err)
	}
}

// The clipboard is kept in memory, one for every window.
func TestTheClipboardIsSharedInMemory(t *testing.T) {
	d := headless.New()
	a, err := d.NewWindow(driver.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = a.Close() }()
	b, err := d.NewWindow(driver.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = b.Close() }()
	if err := a.SetClipboard("kept"); err != nil {
		t.Fatal(err)
	}
	if got, err := b.Clipboard(); got != "kept" || err != nil {
		t.Errorf("the other window reads %q, %v", got, err)
	}
}

// A popup's frames are reported as they are presented, at the monitor's rate at most.
func TestAPopupsFramesAreReported(t *testing.T) {
	d := headless.New()
	p, err := d.NewWindow(driver.Options{Kind: driver.KindPopup, Size: geom.Sz(100, 50)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = p.Close() }()
	if _, unseen := p.(driver.Unseen); unseen {
		t.Error("a popup is unseen, and would never be reported")
	}
	var last time.Time
	for i := range 5 {
		if err := p.Present(nil, nil); err != nil {
			t.Fatal(err)
		}
		select {
		case f := <-p.Presented():
			if i > 0 && f.Shown.Sub(last) < 15*time.Millisecond {
				t.Errorf("frame %d reported %v after the one before", i, f.Shown.Sub(last))
			}
			last = f.Shown
		case <-time.After(5 * time.Second):
			t.Fatalf("frame %d was never reported", i)
		}
	}
}

// Under a held clock, each frame Frames asks for is built and reported, every one, and the window builds frames on
// the wall clock again once let go.
func TestAHeldClockStepsAnUnseenWindow(t *testing.T) {
	m := &mover{left: time.Hour}
	err := gunim.MainWith(context.Background(), headless.New(), func(a *gunim.App) error {
		w, err := a.NewWindow(gunim.WindowOptions{Root: m})
		if err != nil {
			return err
		}
		defer w.Close()
		c := a.Hold(gunim.HoldOptions{})
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		for i := range 5 {
			before := w.Stats().Frames
			if err := c.Frames(ctx, 3); err != nil {
				return fmt.Errorf("held frame %d: %w", i, err)
			}
			// The first step may take in a frame the window built as it opened
			if got := w.Stats().Frames - before; got != 3 && (i > 0 || got < 3) {
				t.Errorf("step %d built %d frames for 3", i, got)
			}
		}
		a.Release()
		before := w.Stats().Frames
		if !await(func() bool { return w.Stats().Frames > before+5 }) {
			t.Error("let go, the window built no frames")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// A window opens without the keyboard, as nobody types into it.
func TestAWindowHasNoKeyboard(t *testing.T) {
	dw, err := headless.New().NewWindow(driver.Options{Title: "keys"})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = dw.Close() }()
	select {
	case e := <-dw.Input():
		if e != (driver.WindowFocus{Focused: false}) {
			t.Errorf("the first input is %#v, want the keyboard away", e)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no input came")
	}
}

package filemanager

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTheSpeedComesFromACopysProgress(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "big.bin")
	if err := os.WriteFile(src, make([]byte, 4*copyBuffer), 0o644); err != nil {
		t.Fatal(err)
	}
	var reports []progress
	e := env{fs: LocalFS(), report: func(p progress) { reports = append(reports, p) }, reportEvery: time.Nanosecond}
	if _, err := runJob(context.Background(), job{kind: OpCopy, srcs: []string{src}, dest: root}, e); err != nil {
		t.Fatal(err)
	}
	// The copy moves a megabyte each quarter of a second.
	var m speedometer
	start := time.Now()
	var rates []float64
	for _, p := range reports {
		if m.add(start.Add(time.Duration(p.bytes/copyBuffer)*250*time.Millisecond), p.bytes) {
			rates = append(rates, m.rate)
		}
	}
	last := reports[len(reports)-1]
	if last.bytes != 4*copyBuffer || last.bytesTotal != 4*copyBuffer {
		t.Fatalf("the copy reported %d of %d bytes at the end", last.bytes, last.bytesTotal)
	}
	if len(rates) < 2 {
		t.Fatalf("%d samples from %d reports", len(rates), len(reports))
	}
	for _, r := range rates {
		if want := float64(copyBuffer) * 4; r != want {
			t.Fatalf("the samples are %v, want each a megabyte a quarter second, %v", rates, want)
		}
	}
	if left := m.left(start.Add(time.Second), 3); left != 3 {
		t.Fatalf("with three seconds to go the time left is %v", left)
	}
}

// heldDisk is the computer's own disk, whose files give a quarter of a
// megabyte a read, each read once step hands it a turn, or at once
// after release closes. A copy from it runs, with its card showing, as
// the test steps it, however busy the machine is.
type heldDisk struct {
	FS
	step, release chan struct{}
}

func (h heldDisk) Open(p string) (io.ReadSeekCloser, error) {
	f, err := h.FS.Open(p)
	if err != nil {
		return nil, err
	}
	return &heldOpen{ReadSeekCloser: f, step: h.step, release: h.release}, nil
}

type heldOpen struct {
	io.ReadSeekCloser
	step, release chan struct{}
}

// heldRead is how much a read of a heldDisk gives at most.
const heldRead = 256 << 10

func (f *heldOpen) Read(b []byte) (int, error) {
	select {
	case <-f.step:
	case <-f.release:
	}
	return f.ReadSeekCloser.Read(b[:min(len(b), heldRead)])
}

// heldHarness is a harness on a heldDisk.
type heldHarness struct {
	*harness
	step chan struct{}
	// release lets every read go from then on. The test's end calls it
	// too.
	release func()
}

// newHeldHarness is newHarness on a heldDisk, with the trash newHarness
// gives.
func newHeldHarness(t *testing.T, spec ...string) heldHarness {
	t.Helper()
	step, release := make(chan struct{}), make(chan struct{})
	h := newHarnessWith(t, func(o *Options) {
		o.FS = heldDisk{FS: LocalFS(), step: step, release: release}
		// The harness's root holds the prefs, and the trash beside them.
		o.trash = xdgTrash{dir: filepath.Join(filepath.Dir(o.PrefsPath), "Trash")}
	}, spec...)
	return heldHarness{harness: h, step: step, release: openOnCleanup(t, release)}
}

// read lets operation id read once more, pumps until it has told of
// the read, and returns the bytes it has read.
func (h heldHarness) read(id int) int64 {
	h.t.Helper()
	before := h.a.ops.running[id].last.bytes
	select {
	case h.step <- struct{}{}:
	case <-time.After(untilLimit):
		h.t.Fatalf("waited %v for the copy to read again", untilLimit)
	}
	h.until("the copy tells of its read", func() bool { return h.a.ops.running[id].last.bytes > before })
	return h.a.ops.running[id].last.bytes
}

// A copy's card shows its speed while it runs, and cheers as it ends.
// The test steps the copy a read at a time, a speed sample apart, so it
// sees the running card whatever the machine's load: a copy left to run
// could end before a busy test looked, and progress the test took all at
// once would make no samples.
func TestACopyDrawsItsSpeedAndCheersAsItEnds(t *testing.T) {
	h := newHeldHarness(t, "sub/")
	h.a.ops.noPanel = false
	const size = 3 << 20
	if err := os.WriteFile(filepath.Join(h.dir, "big.bin"), make([]byte, size), 0o644); err != nil {
		t.Fatal(err)
	}
	h.a.startOp(job{kind: OpCopy, srcs: []string{filepath.Join(h.dir, "big.bin")}, dest: filepath.Join(h.dir, "sub")},
		"Copying big.bin")
	id := h.a.ops.next
	card := func() *opCard { return h.b.ops.card(id) }
	h.until("the card shows", func() bool { return card() != nil })
	for len(card().graph.samples) < 2 {
		if read := h.read(id); read >= size-heldRead {
			t.Fatalf("the copy read all but its last piece with %d speed samples", len(card().graph.samples))
		}
		// The next read is told a sample's time after this one.
		time.Sleep(speedEvery)
		h.frames(2)
	}
	if c := card(); !strings.HasSuffix(c.big.Text, "/s") || c.moved.Text == "" {
		t.Fatalf("the running card says %q and %q", c.big.Text, c.moved.Text)
	}
	h.release()
	h.until("the copy ends with a cheer", func() bool { return card() != nil && card().badge.cheering })
	if c := card(); c.big.Text != "Done" || c.title.Text != "Copied 1 item" || !strings.HasPrefix(c.file.Text, "Average ") || c.moved.Text != "3.0 MB" {
		t.Fatalf("the finished card says %q, %q, %q and %q", c.title.Text, c.big.Text, c.file.Text, c.moved.Text)
	}
	if c := card(); !c.ended.on || c.running.on || !c.undos.on {
		t.Fatalf("the finished card shows its Close %v, its running buttons %v and Undo %v", c.ended.on, c.running.on, c.undos.on)
	}
	if c := card(); c.view.Stays {
		t.Fatal("the card of a short copy stays until closed")
	}
	h.do(DismissOp{ID: id})
	h.until("the card leaves", func() bool { return card() == nil })
}

// The card of an operation that ran a long time stays once it went well,
// with no toast saying it again, until the user closes it or undoes it.
// The copy is held until its card shows: one that ended before the card
// was due, as a busy machine can make it, would end in a toast.
func TestALongOperationsCardStaysUntilClosed(t *testing.T) {
	h := newHeldHarness(t, "sub/")
	h.a.ops.noPanel = false
	if err := os.WriteFile(filepath.Join(h.dir, "big.bin"), make([]byte, 2<<20), 0o644); err != nil {
		t.Fatal(err)
	}
	h.a.startOp(job{kind: OpCopy, srcs: []string{filepath.Join(h.dir, "big.bin")}, dest: filepath.Join(h.dir, "sub")},
		"Copying big.bin")
	id := h.a.ops.next
	h.a.ops.running[id].started = time.Now().Add(-stayAfter)
	card := func() *opCard { return h.b.ops.card(id) }
	toasts := h.b.toasts.Len()
	h.until("the card shows", func() bool { return card() != nil })
	h.release()
	h.until("the copy ends with a cheer", func() bool { return card() != nil && card().badge.cheering && card().view.Stays })
	if c := card(); !c.view.Undo || c.left.Text == "" || h.b.toasts.Len() != toasts {
		t.Fatalf("the card offers Undo %v and says %q; %d toasts came", c.view.Undo, c.left.Text, h.b.toasts.Len()-toasts)
	}
	if c := card(); !strings.HasPrefix(c.file.Text, "Average ") || !strings.HasSuffix(c.file.Text, "B/s") || c.ratesRow.on {
		t.Fatalf("the card says its speed was %q", c.file.Text)
	}
	h.do(UndoOp{ID: id})
	h.until("undoing takes the card away", func() bool { return card() == nil })
	h.until("undo takes the copy back", func() bool {
		_, err := os.Stat(filepath.Join(h.dir, "sub", "big.bin"))
		return os.IsNotExist(err)
	})
}

// The time left counts down steadily while the speed swings, rather than
// leaping by seconds with every sample, and the
// speed the panel says holds for a second at a time.
func TestTheTimeLeftHoldsStillAsTheSpeedSwings(t *testing.T) {
	var m speedometer
	var c costs
	now := time.Now()
	const total = 400 << 20
	done := int64(0)
	m.add(now, done)
	c.add(now, 0, done)
	prev, said, changes := -1.0, 0.0, 0
	for i := range 100 {
		now = now.Add(200 * time.Millisecond)
		// A fifth of a second at 2 MB a second, then one at 6.
		done += int64(2<<20+(i%2)*4<<20) / 5
		m.add(now, done)
		c.add(now, 0, done)
		left := m.left(now, c.left(0, 0, done, total))
		if left == 0 {
			// Not known yet.
			continue
		}
		// It never goes up, and once it has settled on the speed, it
		// goes down about a fifth of a second.
		if d := prev - left; prev >= 0 && (d < 0 || i > 50 && (d < 0.05 || d > 0.35)) {
			t.Fatalf("sample %d: the time left went from %.2fs to %.2fs in a fifth of a second", i, prev, left)
		}
		prev = left
		if m.shown != said {
			said = m.shown
			changes++
		}
	}
	if changes > 21 {
		t.Fatalf("the speed shown changed %d times in 20 seconds", changes)
	}
}

func TestTheCardSaysBothSpeeds(t *testing.T) {
	p := OpProgress{BytesTotal: 100 << 20, ItemsTotal: 60, Speed: 40 << 20, ItemSpeed: 2.44}
	if got := speeds(p, true); got != "40.0 MB/s · 2.4 items/s" {
		t.Fatalf("many items go at %q", got)
	}
	p.ItemSpeed = 129.4
	if got := speeds(p, true); got != "40.0 MB/s · 129 items/s" {
		t.Fatalf("many small items go at %q", got)
	}
	if got := speeds(p, false); got != "40.0 MB/s" {
		t.Fatalf("one item goes at %q", got)
	}
}

// The time an operation stood still, paused or asking, is no part of its
// average speed.
func TestStandingStillIsNoPartOfTheAverage(t *testing.T) {
	now := time.Now()
	r := &opRun{}
	r.paused = true
	r.still(now)
	r.paused = false
	r.still(now.Add(3 * time.Second))
	r.asking = "Waiting"
	r.still(now.Add(4 * time.Second))
	r.asking = ""
	r.still(now.Add(6 * time.Second))
	if r.idle != 5*time.Second {
		t.Fatalf("it stood still %v, want 5s", r.idle)
	}
}

package filemanager

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
)

// heldFS is the computer's own files, whose reads of the folder dir each
// wait, once they have read it, for let to let them go.
type heldFS struct {
	FS
	mu    sync.Mutex
	dir   string
	reads []chan struct{}
}

func (f *heldFS) ReadDir(ctx context.Context, dir string) ([]fs.DirEntry, error) {
	es, err := f.FS.ReadDir(ctx, dir)
	f.mu.Lock()
	var gate chan struct{}
	if f.dir != "" && dir == f.dir {
		gate = make(chan struct{})
		f.reads = append(f.reads, gate)
	}
	f.mu.Unlock()
	if gate != nil {
		<-gate
	}
	return es, err
}

// hold has the reads of dir begun from now on wait.
func (f *heldFS) hold(dir string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.dir = dir
}

// held is how many reads have waited.
func (f *heldFS) held() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.reads)
}

// let lets the read numbered i go, the first being 0.
func (f *heldFS) let(i int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.reads[i] != nil {
		close(f.reads[i])
		f.reads[i] = nil
	}
}

// newHeldReads shows a folder that holds sub, an empty folder whose
// reads wait.
func newHeldReads(t *testing.T) (h *harness, f *heldFS, sub string) {
	t.Helper()
	f = &heldFS{FS: LocalFS()}
	h = newHarnessWith(t, func(o *Options) { o.FS = f }, "sub/")
	h.until("the rows arrive", func() bool { return len(h.shown()) == 1 })
	sub = filepath.Join(h.dir, "sub")
	f.hold(sub)
	// A test that fails leaves no read waiting.
	t.Cleanup(func() {
		f.hold("")
		for i := range f.held() {
			f.let(i)
		}
	})
	return h, f, sub
}

// again makes the file name in dir and reads the folder again, as an
// operation that ends does, and waits for the read to be the nth to wait.
func (h *harness) again(f *heldFS, dir, name string, nth int) {
	h.t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), nil, 0o644); err != nil {
		h.t.Fatal(err)
	}
	h.a.nav.pick = []string{name}
	h.a.relist()
	h.until("the folder is read again", func() bool { return f.held() == nth })
}

// A folder still opening as a paste into it ends is read again, and what
// the first read found, from before the paste, lands before that. The
// second read still shows the file, selected.
func TestAReadFromBeforeAPasteDoesNotHideWhatCame(t *testing.T) {
	h, f, sub := newHeldReads(t)
	h.do(Navigate{Path: sub})
	h.until("the folder is read", func() bool { return f.held() == 1 })
	h.again(f, sub, "came.txt", 2)

	f.let(0)
	h.until("the first read lands", func() bool { return !h.a.nav.loading })
	if len(h.a.nav.rows) != 0 {
		t.Fatalf("the read from before the paste shows %v", h.a.nav.rows)
	}
	f.let(1)
	h.until("the file that came shows", func() bool { return slices.Equal(h.shown(), []string{"came.txt"}) })
	if sel := h.a.selectedEntries(); len(sel) != 1 || h.a.nav.cursor != "came.txt" || len(h.a.nav.pick) != 0 {
		t.Fatalf("the file that came is not selected: %v, the cursor on %q, still to pick %q", sel, h.a.nav.cursor, h.a.nav.pick)
	}
}

// Two operations that end one after the other each read the folder again,
// and what the second brought shows once its read lands.
func TestTheSecondOfTwoReadsAgainShows(t *testing.T) {
	h, f, sub := newHeldReads(t)
	h.do(Navigate{Path: sub})
	h.until("the folder is read", func() bool { return f.held() == 1 })
	f.let(0)
	h.until("the folder opens", func() bool { return !h.a.nav.loading })
	h.again(f, sub, "one.txt", 2)
	h.again(f, sub, "two.txt", 3)
	f.let(1)
	h.until("the first shows", func() bool { return slices.Equal(h.shown(), []string{"one.txt"}) })
	f.let(2)
	h.until("the second shows", func() bool { return slices.Equal(h.shown(), []string{"one.txt", "two.txt"}) })
}

// Text typed in the filter as the folder is read again does not lose what
// the read finds.
func TestFilteringAsTheFolderIsReadAgainKeepsWhatItFinds(t *testing.T) {
	h, f, sub := newHeldReads(t)
	h.do(Navigate{Path: sub})
	h.until("the folder is read", func() bool { return f.held() == 1 })
	f.let(0)
	h.until("the folder opens", func() bool { return !h.a.nav.loading })
	h.again(f, sub, "came.txt", 2)
	h.a.nav.filter = "came"
	h.a.refilter()
	f.let(1)
	h.until("the file that came shows", func() bool { return slices.Equal(h.shown(), []string{"came.txt"}) })
}

// A read that lands after one begun later is out of date, and changes
// nothing.
func TestAReadThatLandsAfterANewerOneIsDropped(t *testing.T) {
	h, f, sub := newHeldReads(t)
	h.do(Navigate{Path: sub})
	h.until("the folder is read", func() bool { return f.held() == 1 })
	h.again(f, sub, "came.txt", 2)
	f.let(1)
	h.until("the file that came shows", func() bool { return slices.Equal(h.shown(), []string{"came.txt"}) })
	gen := h.a.nav.gen
	f.let(0)
	for range 50 {
		h.pump()
	}
	if h.a.nav.gen != gen || !slices.Equal(h.shown(), []string{"came.txt"}) {
		t.Fatalf("the older read shows %v", h.shown())
	}
}

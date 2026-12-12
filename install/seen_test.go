package install

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// A release's age counts from when this computer first saw its
// SHA256SUMS, and starts again when the SHA256SUMS changes.
func TestUpdateAgeCountsFromFirstSeen(t *testing.T) {
	srv := fakeGitHub(t, release{tag: "v2.0.0", files: map[string][]byte{asset("2.0.0"): []byte("two")}})
	dir := t.TempDir()
	exe := filepath.Join(dir, "studio"+exeSuffix)
	a := App{Name: "studio", Version: "v1.0.0", Dir: func() (string, error) { return dir, nil },
		Updates: GitHub{Repo: "marrasen/studio", API: srv.URL}, UpdateKey: testKey, UpdateAge: 24 * time.Hour}
	r, _, err := Check(context.Background(), a)
	if err != nil {
		t.Fatal(err)
	}
	t0 := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		at   time.Time
		left time.Duration
	}{
		{t0, 24 * time.Hour},
		{t0.Add(23 * time.Hour), time.Hour},
		// A clock that went back waits longer, never less.
		{t0.Add(-time.Hour), 25 * time.Hour},
		{t0.Add(24 * time.Hour), 0},
		{t0.Add(100 * time.Hour), 0},
	} {
		left, sums, err := ageLeft(context.Background(), a, exe, r, c.at)
		if err != nil {
			t.Fatal(err)
		}
		if left != c.left || sums == "" {
			t.Errorf("at %s: %s left, sums %q; want %s", c.at, left, sums, c.left)
		}
	}

	// The same tag with other files is another release, seen first now.
	other := fakeGitHub(t, release{tag: "v2.0.0", files: map[string][]byte{asset("2.0.0"): []byte("changed")}})
	a.Updates = GitHub{Repo: "marrasen/studio", API: other.URL}
	r2, _, err := Check(context.Background(), a)
	if err != nil {
		t.Fatal(err)
	}
	later := t0.Add(30 * time.Hour)
	if left, _, err := ageLeft(context.Background(), a, exe, r2, later); err != nil || left != 24*time.Hour {
		t.Fatalf("changed SHA256SUMS: %s left, %v; want 24h", left, err)
	}
}

// A SHA256SUMS signed by no key of the program records nothing.
func TestUpdateAgeNeedsASignature(t *testing.T) {
	srv := fakeGitHub(t, release{tag: "v2.0.0", files: map[string][]byte{asset("2.0.0"): []byte("two")}})
	dir := t.TempDir()
	exe := filepath.Join(dir, "studio"+exeSuffix)
	a := App{Name: "studio", Version: "v1.0.0", Dir: func() (string, error) { return dir, nil },
		Updates: GitHub{Repo: "marrasen/studio", API: srv.URL}, UpdateKey: testKey, UpdateAge: time.Hour}
	r, _, err := Check(context.Background(), a)
	if err != nil {
		t.Fatal(err)
	}
	a.UpdateKey = publicKeyOf(9)
	if _, _, err := ageLeft(context.Background(), a, exe, r, time.Now()); err == nil {
		t.Fatal("an unsigned SHA256SUMS got an age")
	}
	if _, err := os.Stat(seenPath(exe)); !os.IsNotExist(err) {
		t.Fatalf("an unsigned SHA256SUMS was recorded: %v", err)
	}
}

// With UpdatesInstall and an UpdateAge, the updater puts a release in
// place only once this computer has seen it that long, and a record it
// can't parse counts as not seen.
func TestKeepUpToDateWaitsForTheAge(t *testing.T) {
	was, wasEvery := updateFirst, updateEvery
	updateFirst, updateEvery = time.Millisecond, 10*time.Millisecond
	t.Cleanup(func() { updateFirst, updateEvery = was, wasEvery })
	srv := fakeGitHub(t, release{tag: "v2.0.0", files: map[string][]byte{asset("2.0.0"): []byte("two")}})
	dir := t.TempDir()
	updated := make(chan Release, 4)
	a := App{Name: "studio", Version: "v1.0.0", Dir: func() (string, error) { return dir, nil },
		Updates: GitHub{Repo: "marrasen/studio", API: srv.URL}, UpdateKey: testKey, UpdateAge: time.Hour,
		Updated: func(r Release) { updated <- r }}
	exe := filepath.Join(dir, "studio"+exeSuffix)
	if err := os.WriteFile(exe, []byte("one"), 0o755); err != nil {
		t.Fatal(err)
	}
	m := manifest{ID: "studio", Version: "v1.0.0", Exe: "studio" + exeSuffix, Updates: UpdatesInstall}
	if err := m.write(dir); err != nil {
		t.Fatal(err)
	}

	// A record that can't be parsed: the release is seen first now, and waits.
	if err := os.WriteFile(seenPath(exe), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	before := time.Now()
	stop := lookFor(t, a)
	var s seen
	for deadline := time.Now().Add(5 * time.Second); ; {
		raw, err := os.ReadFile(seenPath(exe))
		if err == nil && json.Unmarshal(raw, &s) == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the record was not written again: %s, %v", raw, err)
		}
		time.Sleep(5 * time.Millisecond)
	}
	time.Sleep(50 * time.Millisecond)
	stop()
	if s.Version != "v2.0.0" || s.First.Before(before.Add(-time.Second)) || s.First.After(time.Now()) {
		t.Fatalf("record %+v; want v2.0.0 first seen now", s)
	}
	if raw, _ := os.ReadFile(exe); string(raw) != "one" {
		t.Fatalf("a release seen just now was put in place: %q", raw)
	}

	// Staging refuses a SHA256SUMS other than the one whose age counted.
	r, _, err := Check(context.Background(), a)
	if err != nil {
		t.Fatal(err)
	}
	if err := stagePinned(context.Background(), a, r, nil, strings.Repeat("0", 64)); err == nil ||
		!strings.Contains(err.Error(), "changed since it was first seen") {
		t.Fatalf("a SHA256SUMS other than the one seen: %v", err)
	}

	// Seen two hours ago: it goes in.
	s.First = s.First.Add(-2 * time.Hour)
	raw, _ := json.Marshal(s)
	if err := os.WriteFile(seenPath(exe), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	lookFor(t, a)
	select {
	case <-updated:
	case <-time.After(5 * time.Second):
		t.Fatal("a release seen two hours ago was not put in place")
	}
	if raw, _ := os.ReadFile(exe); string(raw) != "two" {
		t.Fatalf("the program holds %q", raw)
	}
}

// Stage puts a release in place at once, however new it is.
func TestStageDoesNotWait(t *testing.T) {
	srv := fakeGitHub(t, release{tag: "v2.0.0", files: map[string][]byte{asset("2.0.0"): []byte("two")}})
	dir := t.TempDir()
	exe := filepath.Join(dir, "studio"+exeSuffix)
	if err := os.WriteFile(exe, []byte("one"), 0o755); err != nil {
		t.Fatal(err)
	}
	a := App{Name: "studio", Version: "v1.0.0", Dir: func() (string, error) { return dir, nil },
		Updates: GitHub{Repo: "marrasen/studio", API: srv.URL}, UpdateKey: testKey, UpdateAge: 24 * time.Hour}
	r, _, err := Check(context.Background(), a)
	if err != nil {
		t.Fatal(err)
	}
	if err := Stage(context.Background(), a, r); err != nil {
		t.Fatal(err)
	}
	if raw, _ := os.ReadFile(exe); string(raw) != "two" {
		t.Fatalf("the program holds %q", raw)
	}
}

// A release's age never counts from before it was published, as on a computer whose clock is behind.
func TestUpdateAgeNeverBeforePublished(t *testing.T) {
	t0 := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	srv := fakeGitHub(t, release{tag: "v2.0.0", files: map[string][]byte{asset("2.0.0"): []byte("two")}, published: t0})
	dir := t.TempDir()
	exe := filepath.Join(dir, "studio"+exeSuffix)
	a := App{Name: "studio", Version: "v1.0.0", Dir: func() (string, error) { return dir, nil },
		Updates: GitHub{Repo: "marrasen/studio", API: srv.URL}, UpdateKey: testKey, UpdateAge: 24 * time.Hour}
	r, _, err := Check(context.Background(), a)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Published.Equal(t0) {
		t.Fatalf("published %s; want %s", r.Published, t0)
	}
	if left, _, err := ageLeft(context.Background(), a, exe, r, t0.Add(-3*time.Hour)); err != nil || left != 27*time.Hour {
		t.Fatalf("a clock 3h behind: %s left, %v; want 27h", left, err)
	}

	// A record from before the release was published counts from when it was.
	raw, err := os.ReadFile(seenPath(exe))
	if err != nil {
		t.Fatal(err)
	}
	var s seen
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatal(err)
	}
	s.First = t0.Add(-48 * time.Hour)
	if raw, err = json.Marshal(s); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(seenPath(exe), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if left, _, err := ageLeft(context.Background(), a, exe, r, t0.Add(time.Hour)); err != nil || left != 23*time.Hour {
		t.Fatalf("a record from before it was published: %s left, %v; want 23h", left, err)
	}
}

// A record that can't be read is an error, and stays as it is.
func TestUpdateAgeUnreadableRecord(t *testing.T) {
	srv := fakeGitHub(t, release{tag: "v2.0.0", files: map[string][]byte{asset("2.0.0"): []byte("two")}})
	dir := t.TempDir()
	exe := filepath.Join(dir, "studio"+exeSuffix)
	a := App{Name: "studio", Version: "v1.0.0", Dir: func() (string, error) { return dir, nil },
		Updates: GitHub{Repo: "marrasen/studio", API: srv.URL}, UpdateKey: testKey, UpdateAge: time.Hour}
	r, _, err := Check(context.Background(), a)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(seenPath(exe), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ageLeft(context.Background(), a, exe, r, time.Now()); err == nil {
		t.Fatal("a record that can't be read gave an age")
	}
	if fi, err := os.Stat(seenPath(exe)); err != nil || !fi.IsDir() {
		t.Fatalf("the record was replaced: %v", err)
	}
}

// lockedBuffer is a bytes.Buffer safe to write from more than one goroutine.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// The updater logs a record it can't read or write at each look, and puts nothing in place.
func TestKeepUpToDateLogsARecordItCantKeep(t *testing.T) {
	was, wasEvery := updateFirst, updateEvery
	updateFirst, updateEvery = time.Millisecond, 10*time.Millisecond
	t.Cleanup(func() { updateFirst, updateEvery = was, wasEvery })
	var logs lockedBuffer
	wasLog := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(wasLog) })
	srv := fakeGitHub(t, release{tag: "v2.0.0", files: map[string][]byte{asset("2.0.0"): []byte("two")}})
	dir := t.TempDir()
	a := App{Name: "studio", Version: "v1.0.0", Dir: func() (string, error) { return dir, nil },
		Updates: GitHub{Repo: "marrasen/studio", API: srv.URL}, UpdateKey: testKey, UpdateAge: time.Hour}
	exe := filepath.Join(dir, "studio"+exeSuffix)
	if err := os.WriteFile(exe, []byte("one"), 0o755); err != nil {
		t.Fatal(err)
	}
	m := manifest{ID: "studio", Version: "v1.0.0", Exe: "studio" + exeSuffix, Updates: UpdatesInstall}
	if err := m.write(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(seenPath(exe), 0o755); err != nil {
		t.Fatal(err)
	}
	stop := lookFor(t, a)
	for deadline := time.Now().Add(5 * time.Second); strings.Count(logs.String(), "v2.0.0 does not go in by itself") < 2; {
		if time.Now().After(deadline) {
			t.Fatalf("not logged at each look: %q", logs.String())
		}
		time.Sleep(5 * time.Millisecond)
	}
	stop()
	if !strings.Contains(logs.String(), seenPath(exe)) {
		t.Errorf("the log doesn't name the record: %q", logs.String())
	}
	if raw, _ := os.ReadFile(exe); string(raw) != "one" {
		t.Fatalf("the program holds %q", raw)
	}
}

package android

import (
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/marrasen/gunim/driver"
)

// javaAnswers compiles GunimMediaCodec.java with testdata/GunimMediaRun.java, runs it on the JVM of the SDK's Java,
// and returns the answers it prints.
func javaAnswers(t *testing.T) [][]byte {
	t.Helper()
	bin := ""
	if jh := os.Getenv("JAVA_HOME"); jh != "" {
		bin = filepath.Join(jh, "bin")
	} else if javac, err := exec.LookPath("javac"); err == nil {
		bin = filepath.Dir(javac)
	} else {
		t.Skip(err)
	}
	classes := t.TempDir()
	javac := exec.CommandContext(t.Context(), filepath.Join(bin, "javac"), "--release", "11", "-encoding", "UTF-8",
		"-Xlint:all", "-Werror", "-d", classes, filepath.Join("java", "GunimMediaCodec.java"),
		filepath.Join("testdata", "GunimMediaRun.java"))
	if out, err := javac.CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, out)
	}
	out, err := exec.CommandContext(t.Context(), filepath.Join(bin, "java"), "-cp", classes,
		"gunim.android.GunimMediaRun").Output()
	if err != nil {
		t.Fatalf("java: %v", err)
	}
	var answers [][]byte
	for line := range strings.Lines(strings.ReplaceAll(string(out), "\r\n", "\n")) {
		b, err := hex.DecodeString(strings.TrimSpace(line))
		if err != nil {
			t.Fatal(err)
		}
		answers = append(answers, b)
	}
	if len(answers) != 8 {
		t.Fatalf("%d answers, want 8", len(answers))
	}
	return answers
}

// What the Java half writes, Go reads, field for field: a row as the camera writes it whole; one another app wrote
// badly held to bounds; a row with no ID left out but still the place the next page starts from; albums the fullest
// first, without the empty one; the version; a file opened; and each status its own error. A page longer than asked
// for is not well formed.
func TestTheMediaStoresAnswersFromJava(t *testing.T) {
	a := javaAnswers(t)
	q := driver.LimitMedia(driver.MediaQuery{Limit: 10})
	p, err := decodeRows(a[0], q)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Rows) != 2 || !p.More || p.Next.After != 13 || p.Next.AfterID != 0 {
		t.Fatalf("%d rows, more %v, next %+v", len(p.Rows), p.More, p.Next)
	}
	want := driver.MediaRow{ID: 42, Kind: driver.MediaPhoto, Name: "IMG_0042.JPG", Size: 4_000_000, MIME: "image/jpeg",
		Taken: time.UnixMilli(1_700_000_000_123), Added: time.Unix(1_700_000_001, 0), Modified: time.Unix(1_700_000_002, 0),
		Album: -77, AlbumName: "Camera", Path: "DCIM/Camera/", Owner: "com.example.camera", GenerationAdded: 10,
		GenerationModified: 11}
	if got := p.Rows[0]; got != want {
		t.Errorf("the camera's row\n%+v\nwant\n%+v", got, want)
	}
	bad := p.Rows[1]
	if bad.Kind != driver.MediaVideo || len(bad.Name) > driver.MaxMediaName || !utf8.ValidString(bad.Name) ||
		bad.Size != 0 || bad.MIME != "" || !bad.Taken.IsZero() || !bad.Added.IsZero() || bad.AlbumName != "Clips\uFFFD\uFFFD" ||
		!bad.Pending || bad.Owner != "" || !bad.Trashed || bad.GenerationAdded != 0 || bad.GenerationModified != 12 {
		t.Errorf("the row written badly came through as %+v", bad)
	}

	albums, err := decodeAlbums(a[1])
	if err != nil || len(albums) != 2 || albums[0].Name != "Camera" || albums[0].Count != 900 || albums[0].Cover != 42 ||
		albums[0].CoverKind != driver.MediaVideo || albums[1].ID != 5 {
		t.Fatalf("albums %+v, %v", albums, err)
	}
	if v, err := decodeVersion(a[2]); err != nil || v.Version != "1a2b" || v.Generation != 1234 {
		t.Fatalf("version %+v, %v", v, err)
	}
	o, err := decodeOpened(a[3])
	if err != nil || o.fd != 17 || !o.original || o.size != 4_000_000 ||
		o.stamp != (mediaStampOf{gen: 11, size: 4_000_000, modified: 1_700_000_002}) {
		t.Fatalf("opened %+v, %v", o, err)
	}
	if _, err := decodeRows(a[4], q); err == nil || !strings.Contains(err.Error(), "IllegalStateException") {
		t.Errorf("a failure read as %v", err)
	}
	if _, err := decodeAlbums(a[5]); !errors.Is(err, driver.ErrMediaPermission) {
		t.Errorf("no permission read as %v", err)
	}
	if _, err := decodeStamp(a[6]); !errors.Is(err, driver.ErrMediaGone) {
		t.Errorf("a row gone read as %v", err)
	}
	if _, err := decodeRows(a[7], driver.MediaQuery{Limit: 2}); !errors.Is(err, errMediaAnswer) {
		t.Errorf("a page longer than asked read as %v", err)
	}
}

// An answer cut short anywhere, or with a text longer than any Java writes, is not well formed, and never panics.
func TestABrokenMediaAnswerIsAnError(t *testing.T) {
	a := javaAnswers(t)
	q := driver.LimitMedia(driver.MediaQuery{Limit: 10})
	for cut := range len(a[0]) {
		if _, err := decodeRows(a[0][:cut], q); err == nil {
			t.Fatalf("a page cut to %d of %d bytes read well", cut, len(a[0]))
		}
	}
	for cut := range len(a[1]) {
		if _, err := decodeAlbums(a[1][:cut]); err == nil {
			t.Fatalf("albums cut to %d bytes read well", cut)
		}
	}
	for cut := range len(a[3]) {
		if _, err := decodeOpened(a[3][:cut]); err == nil {
			t.Fatalf("an open cut to %d bytes read well", cut)
		}
	}
	long := []byte{mediaOK, 0x7f, 0xff, 0xff, 0xff}
	if _, err := decodeVersion(long); !errors.Is(err, errMediaAnswer) {
		t.Errorf("a text 2 GB long read as %v", err)
	}
	if _, err := decodeAlbums([]byte{mediaOK, 0x00, 0x01, 0x00, 0x00}); !errors.Is(err, errMediaAnswer) {
		t.Errorf("65 536 albums read as %v", err)
	}
	if _, err := decodeRows([]byte{9}, q); !errors.Is(err, errMediaAnswer) {
		t.Errorf("a status of none read as %v", err)
	}
	if _, err := decodeRows(append(append([]byte{}, a[0]...), 0), q); !errors.Is(err, errMediaAnswer) {
		t.Errorf("a page with a byte too many read as %v", err)
	}
}

// A row read again at the end of its bytes is as it was, changed, gone, or out of reach.
func TestWhatBecameOfARowAtTheEndOfItsBytes(t *testing.T) {
	was := mediaStampOf{gen: 4, size: 10, modified: 100}
	if err := mediaChanged(was, was, nil); err != nil {
		t.Errorf("the same row: %v", err)
	}
	for _, now := range []mediaStampOf{{gen: 5, size: 10, modified: 100}, {gen: 4, size: 11, modified: 100},
		{gen: 4, size: 10, modified: 101}} {
		if err := mediaChanged(was, now, nil); !errors.Is(err, driver.ErrMediaChanged) {
			t.Errorf("%+v: %v", now, err)
		}
	}
	for _, e := range []error{driver.ErrMediaGone, driver.ErrMediaPermission} {
		if err := mediaChanged(was, mediaStampOf{}, e); !errors.Is(err, e) {
			t.Errorf("%v came through as %v", e, err)
		}
	}
	if f := mediaFlags(driver.MediaQuery{Pending: true, Videos: true}); f != mediaFlagPending|mediaFlagVideos {
		t.Errorf("the flags are %b", f)
	}
}

// The selection of a page holds the IDs asked for as arguments, never in its text, beside the kinds and the place the
// page starts from; albums the same; and before Android 11, where there are no generations, the IDs and the rows by ID.
func TestTheMediaStoresSelectionTakesIDsAsArguments(t *testing.T) {
	bin := ""
	if jh := os.Getenv("JAVA_HOME"); jh != "" {
		bin = filepath.Join(jh, "bin")
	} else if javac, err := exec.LookPath("javac"); err == nil {
		bin = filepath.Dir(javac)
	} else {
		t.Skip(err)
	}
	classes := t.TempDir()
	javac := exec.CommandContext(t.Context(), filepath.Join(bin, "javac"), "--release", "11", "-encoding", "UTF-8",
		"-Xlint:all", "-Werror", "-d", classes, filepath.Join("java", "GunimMediaWhere.java"),
		filepath.Join("testdata", "GunimMediaWhereRun.java"))
	if out, err := javac.CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, out)
	}
	out, err := exec.CommandContext(t.Context(), filepath.Join(bin, "java"), "-cp", classes,
		"gunim.android.GunimMediaWhereRun").Output()
	if err != nil {
		t.Fatalf("java: %v", err)
	}
	const gens = "generation_modified ASC, _id ASC"
	want := []string{
		"media_type = 1 AND _id IN (?,?,?)", "7,9000000000,3", gens,
		"media_type IN (1,3) AND _id IN (?,?) AND (generation_modified > ? OR (generation_modified = ? AND _id > ?))",
		"7,3,12,12,9", gens,
		"media_type = 3 AND bucket_id IN (?,?) AND generation_modified > ?", "-77,5,5", gens,
		"media_type IN (1,3) AND _id IN (?) AND _id > ?", "4,2", "_id ASC",
	}
	got := strings.Split(strings.TrimRight(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n"), "\n")
	for i := range max(len(got), len(want)) {
		var g, w string
		if i < len(got) {
			g = got[i]
		}
		if i < len(want) {
			w = want[i]
		}
		if g != w {
			t.Errorf("line %d: got  %s\nwant %s", i, g, w)
		}
	}
}

package driver

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// A row another app wrote is held to bounds: text valid, with no control characters, and cut at a rune's start; a MIME
// type and a package name that are not well formed left out; a size, the times and the generations held in range. A
// row with no ID or of no kind is left out.
func TestAMediaRowIsHeldToBounds(t *testing.T) {
	long := strings.Repeat("å", 200) // 400 bytes
	r, ok := BoundMediaRow(MediaRow{
		ID: 7, Kind: MediaVideo, Name: long, AlbumName: "Cam\x00era\xff", Path: strings.Repeat("a/", 600),
		MIME: "Video/MP4", Owner: "com.example.cam", Size: -5,
		Taken: time.Date(1960, 1, 1, 0, 0, 0, 0, time.UTC), Added: time.Date(2300, 1, 1, 0, 0, 0, 0, time.UTC),
		Modified: time.Unix(1_700_000_000, 0), GenerationAdded: -1, GenerationModified: 9,
	})
	if !ok {
		t.Fatal("a row with an ID and a kind was left out")
	}
	if len(r.Name) > MaxMediaName || !utf8.ValidString(r.Name) || !strings.HasPrefix(long, r.Name) || len(r.Name) < MaxMediaName-1 {
		t.Errorf("the long name was cut to %d bytes, valid %v", len(r.Name), utf8.ValidString(r.Name))
	}
	if r.AlbumName != "Cam\uFFFDera\uFFFD" {
		t.Errorf("the album's name is %q", r.AlbumName)
	}
	// Bidirectional controls go, so that a name shows as what it is; "/" and ".." stay, as the name is no path.
	for name, want := range map[string]string{
		"IMG\u202Egpj.exe":       "IMG\uFFFDgpj.exe",
		"a\u2066b\u2069c\u200Fd": "a\uFFFDb\uFFFDc\uFFFDd",
		"../../etc/passwd":       "../../etc/passwd",
		"..":                     "..",
		"Ålesund 🌧️.jpg":         "Ålesund 🌧️.jpg",
	} {
		if r, _ := BoundMediaRow(MediaRow{ID: 1, Kind: MediaPhoto, Name: name}); r.Name != want {
			t.Errorf("the name %q came through as %q, want %q", name, r.Name, want)
		}
	}
	if len(r.Path) > MaxMediaPath || r.MIME != "video/mp4" || r.Owner != "com.example.cam" || r.Size != 0 {
		t.Errorf("path %d bytes, MIME %q, owner %q, size %d", len(r.Path), r.MIME, r.Owner, r.Size)
	}
	if !r.Taken.IsZero() || !r.Added.IsZero() || r.Modified.Unix() != 1_700_000_000 || r.GenerationAdded != 0 ||
		r.GenerationModified != 9 {
		t.Errorf("taken %v, added %v, modified %v, generations %d and %d", r.Taken, r.Added, r.Modified,
			r.GenerationAdded, r.GenerationModified)
	}
	for _, bad := range []string{"", "image", "image/", "/jpeg", "image/jp eg", "ima\x00ge/jpeg", "image/" + strings.Repeat("x", 300)} {
		if r, _ := BoundMediaRow(MediaRow{ID: 1, Kind: MediaPhoto, MIME: bad}); r.MIME != "" {
			t.Errorf("the MIME type %q came through as %q", bad, r.MIME)
		}
	}
	for _, bad := range []string{"com..x", ".com", "com.", "com.ex ample", "com.ex/ample", strings.Repeat("a", 300)} {
		if r, _ := BoundMediaRow(MediaRow{ID: 1, Kind: MediaPhoto, Owner: bad}); r.Owner != "" {
			t.Errorf("the package %q came through as %q", bad, r.Owner)
		}
	}
	if r, _ := BoundMediaRow(MediaRow{ID: 1, Kind: MediaPhoto, Size: 1 << 62}); r.Size != MaxMediaSize {
		t.Errorf("a huge size came through as %d", r.Size)
	}
	for _, bad := range []MediaRow{{ID: 0, Kind: MediaPhoto}, {ID: -3, Kind: MediaPhoto}, {ID: 1}, {ID: 1, Kind: 9}} {
		if _, ok := BoundMediaRow(bad); ok {
			t.Errorf("the row %+v was kept", bad)
		}
	}
	if !MediaTime(-1, false).IsZero() || !MediaTime(1<<62, true).IsZero() || !MediaTime(1<<40, false).IsZero() ||
		MediaTime(1_700_000_000_123, true).UnixMilli() != 1_700_000_000_123 {
		t.Error("the store's times are not held to 1970 to 2200")
	}
	if q := LimitMedia(MediaQuery{Limit: 50_000, After: -4, Albums: make([]int64, 5000)}); q.Limit != MaxMediaPage ||
		q.After != 0 || len(q.Albums) != MaxMediaAlbums {
		t.Errorf("a query asking too much is held to %d rows, after %d, %d albums", q.Limit, q.After, len(q.Albums))
	}
	if q := LimitMedia(MediaQuery{}); q.Limit != DefaultMediaPage {
		t.Errorf("a query with no limit reads %d rows", q.Limit)
	}
}

// Paged by generation, the rows changed after one come in order, a page at a time, each once; a change brings a row
// back at its new generation, and a deleted one is gone. Albums count what the application sees, the newest as cover.
func TestAnOffscreenStoreReadsWhatChangedInPages(t *testing.T) {
	ctx := context.Background()
	var m OffscreenMedia
	const camera, shots = 11, 22
	for i := range 1200 {
		album, name := int64(camera), "Camera"
		if i%4 == 0 {
			album, name = shots, "Screenshots"
		}
		m.AddMedia(MediaRow{Kind: MediaPhoto, Album: album, AlbumName: name, Added: time.Unix(int64(1_700_000_000+i), 0)},
			[]byte{byte(i)})
	}
	v, err := m.MediaVersion(ctx)
	if err != nil || v.Generation != 1200 {
		t.Fatalf("version %+v, %v", v, err)
	}
	// Every row of the camera's album, in pages.
	q, seen, pages := MediaQuery{Albums: []int64{camera}}, map[int64]bool{}, 0
	for {
		p, err := m.MediaRows(ctx, q)
		if err != nil {
			t.Fatal(err)
		}
		pages++
		if len(p.Rows) > MaxMediaPage {
			t.Fatalf("a page of %d rows", len(p.Rows))
		}
		for _, r := range p.Rows {
			if seen[r.ID] || r.Album != camera {
				t.Fatalf("row %d came twice, or from album %d", r.ID, r.Album)
			}
			seen[r.ID] = true
		}
		if !p.More {
			break
		}
		q = p.Next
	}
	if len(seen) != 900 || pages != 5 {
		t.Fatalf("%d rows in %d pages, want 900 in 5", len(seen), pages)
	}
	// What changed after: one row changed, one deleted, one added.
	m.ChangeMedia(2, []byte("new"))
	m.DeleteMedia(3)
	added := m.AddMedia(MediaRow{Kind: MediaVideo, Album: camera}, []byte("v"))
	p, err := m.MediaRows(ctx, MediaQuery{After: v.Generation})
	if err != nil || len(p.Rows) != 2 || p.Rows[0].ID != 2 || p.Rows[0].Size != 3 || p.Rows[1].ID != added.ID {
		t.Fatalf("after %d: %+v, %v", v.Generation, p.Rows, err)
	}
	if p, _ := m.MediaRows(ctx, MediaQuery{After: v.Generation, Photos: true}); len(p.Rows) != 1 {
		t.Fatalf("photos alone: %d rows", len(p.Rows))
	}
	albums, err := m.MediaAlbums(ctx)
	if err != nil || len(albums) != 2 || albums[0].ID != camera || albums[0].Count != 900 || albums[0].Cover != added.ID ||
		albums[0].CoverKind != MediaVideo || albums[1].Count != 300 {
		t.Fatalf("albums %+v, %v", albums, err)
	}
}

// The bytes of a row read whole end in io.EOF; one changed while it is read ends in ErrMediaChanged, one deleted in
// ErrMediaGone, and the photos taken back in ErrMediaPermission. A row not there doesn't open.
func TestAnOffscreenRowsBytesEndInWhatBecameOfIt(t *testing.T) {
	ctx := context.Background()
	var m OffscreenMedia
	r := m.AddMedia(MediaRow{Kind: MediaPhoto}, []byte("hello"))
	for _, c := range []struct {
		name   string
		during func()
		want   error
	}{
		{"whole", func() {}, nil},
		{"changed", func() { m.ChangeMedia(r.ID, []byte("HELLO")) }, ErrMediaChanged},
		{"permission", func() { m.SetMediaAccess(AccessNone) }, ErrMediaPermission},
		{"gone", func() { m.DeleteMedia(r.ID) }, ErrMediaGone},
	} {
		m.SetMediaAccess(AccessAll)
		s, err := m.OpenMedia(ctx, MediaPhoto, r.ID)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		c.during()
		b, err := io.ReadAll(s)
		if !errors.Is(err, c.want) || len(b) != int(s.Size()) || !s.Original() {
			t.Errorf("%s: read %q, %v, want %v", c.name, b, err, c.want)
		}
		_ = s.Close()
	}
	if _, err := m.OpenMedia(ctx, MediaPhoto, r.ID); !errors.Is(err, ErrMediaGone) {
		t.Errorf("a deleted row opened: %v", err)
	}
	r2 := m.AddMedia(MediaRow{Kind: MediaVideo}, []byte("v"))
	if _, err := m.OpenMedia(ctx, MediaPhoto, r2.ID); !errors.Is(err, ErrMediaGone) {
		t.Errorf("a video opened as a photo: %v", err)
	}
}

// With access to the photos picked, only those are there, and none added after; with none, every call says so.
func TestAnOffscreenStoreShowsOnlyWhatTheUserLets(t *testing.T) {
	ctx := context.Background()
	var m OffscreenMedia
	a := m.AddMedia(MediaRow{Kind: MediaPhoto}, []byte("a"))
	m.AddMedia(MediaRow{Kind: MediaPhoto}, []byte("b"))
	m.SetMediaAccess(AccessLimited, a.ID)
	m.AddMedia(MediaRow{Kind: MediaPhoto}, []byte("c"))
	if p, err := m.MediaRows(ctx, MediaQuery{}); err != nil || len(p.Rows) != 1 || p.Rows[0].ID != a.ID {
		t.Fatalf("limited: %+v, %v", p.Rows, err)
	}
	if _, err := m.OpenMedia(ctx, MediaPhoto, a.ID+1); !errors.Is(err, ErrMediaGone) {
		t.Errorf("a photo not picked opened: %v", err)
	}
	m.SetMediaAccess(AccessNone)
	if _, err := m.MediaRows(ctx, MediaQuery{}); !errors.Is(err, ErrMediaPermission) {
		t.Errorf("rows with no access: %v", err)
	}
	if _, err := m.MediaAlbums(ctx); !errors.Is(err, ErrMediaPermission) {
		t.Errorf("albums with no access: %v", err)
	}
	if _, err := m.MediaVersion(ctx); !errors.Is(err, ErrMediaPermission) {
		t.Errorf("the version with no access: %v", err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := m.MediaRows(cancelled, MediaQuery{}); !errors.Is(err, context.Canceled) {
		t.Errorf("rows with a context ended: %v", err)
	}
}

// Rows of one generation, as a scan of a folder makes, page across a break in the order of their IDs, each once, and
// the first read takes the rows of generation 0 too. A row changed between pages comes again at its new generation,
// once it was read; one not yet read comes once, where it now stands.
func TestRowsOfOneGenerationPageAcrossABreak(t *testing.T) {
	ctx := context.Background()
	var m OffscreenMedia
	want := make([]int64, 0, 1205)
	for range 3 {
		want = append(want, m.AddMediaIn(0, MediaRow{Kind: MediaPhoto}, []byte("old")).ID)
	}
	first := m.AddMedia(MediaRow{Kind: MediaPhoto}, []byte("a"))
	want = append(want, first.ID)
	scan := first.GenerationModified + 1
	for range 1200 {
		want = append(want, m.AddMediaIn(scan, MediaRow{Kind: MediaVideo}, []byte("v")).ID)
	}
	last := m.AddMedia(MediaRow{Kind: MediaPhoto}, []byte("z"))
	want = append(want, last.ID)
	if v, _ := m.MediaVersion(ctx); v.Generation != last.GenerationModified || last.GenerationModified != scan+1 {
		t.Fatalf("the store's newest generation is %d, the last row's %d, the scan's %d", v.Generation,
			last.GenerationModified, scan)
	}
	read := func(q MediaQuery, between func(page int)) []int64 {
		var got []int64
		for page := 0; ; page++ {
			p, err := m.MediaRows(ctx, q)
			if err != nil {
				t.Fatal(err)
			}
			for _, r := range p.Rows {
				got = append(got, r.ID)
			}
			if !p.More {
				return got
			}
			if between != nil {
				between(page)
			}
			q = p.Next
		}
	}
	got := read(MediaQuery{Limit: 500}, nil)
	if len(got) != len(want) {
		t.Fatalf("read %d rows, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("row %d is %d, want %d", i, got[i], want[i])
		}
	}
	// Between the first page and the second, a row the first read changes, and one the third would.
	seen, ahead := want[100], want[1100]
	got = read(MediaQuery{Limit: 500}, func(page int) {
		if page == 0 {
			m.ChangeMedia(seen, []byte("edited"))
			m.ChangeMedia(ahead, []byte("edited"))
		}
	})
	count := map[int64]int{}
	for _, id := range got {
		count[id]++
	}
	if count[seen] != 2 || count[ahead] != 1 || len(got) != len(want)+1 || got[len(got)-1] != ahead ||
		got[len(got)-2] != seen {
		t.Errorf("the row read and changed came %d times, the one changed ahead %d, of %d rows ending %v",
			count[seen], count[ahead], len(got), got[len(got)-2:])
	}
}

// With access to the photos picked alone, a photo taken since never comes: the read finds an empty page and no error,
// the same as where nothing changed, so a program reads its access to tell the two apart.
func TestLimitedAccessFindsNoNewPhotos(t *testing.T) {
	ctx := context.Background()
	var m OffscreenMedia
	a := m.AddMedia(MediaRow{Kind: MediaPhoto}, []byte("a"))
	m.SetMediaAccess(AccessLimited, a.ID)
	q := MediaQuery{After: a.GenerationModified}
	quiet, err := m.MediaRows(ctx, q)
	if err != nil || len(quiet.Rows) != 0 {
		t.Fatalf("with nothing new: %+v, %v", quiet.Rows, err)
	}
	m.AddMedia(MediaRow{Kind: MediaPhoto}, []byte("new"))
	p, err := m.MediaRows(ctx, q)
	if err != nil || len(p.Rows) != 0 || p.More {
		t.Fatalf("a photo taken since came with limited access: %+v, %v", p.Rows, err)
	}
	m.SetMediaAccess(AccessAll)
	if p, err := m.MediaRows(ctx, q); err != nil || len(p.Rows) != 1 {
		t.Fatalf("with all granted the new photo: %+v, %v", p.Rows, err)
	}
}

// A query of IDs reads the rows of those IDs alone, those not in the store left out, of the kinds asked for and a
// page at a time; with the photos picked alone, only the picked ones. With After it reads those of the IDs changed
// since, the two holding at once. More IDs than a page, an ID not above 0, and IDs with Albums are refused.
func TestAQueryOfIDsReadsThoseRowsAlone(t *testing.T) {
	ctx := context.Background()
	var m OffscreenMedia
	rows := make([]MediaRow, 0, 10)
	for i := range 10 {
		kind := MediaPhoto
		if i%2 == 1 {
			kind = MediaVideo
		}
		rows = append(rows, m.AddMedia(MediaRow{Kind: kind, Album: int64(i % 3)}, []byte{byte(i)}))
	}
	ids := func(p MediaPage) []int64 {
		out := make([]int64, 0, len(p.Rows))
		for _, r := range p.Rows {
			out = append(out, r.ID)
		}
		return out
	}
	gone := rows[9].ID + 100
	ask := []int64{rows[7].ID, gone, rows[2].ID, rows[4].ID, rows[1].ID}
	p, err := m.MediaRows(ctx, MediaQuery{IDs: ask})
	if err != nil || !slices.Equal(ids(p), []int64{rows[1].ID, rows[2].ID, rows[4].ID, rows[7].ID}) || p.More {
		t.Fatalf("the IDs read %v, more %v, %v", ids(p), p.More, err)
	}
	p, err = m.MediaRows(ctx, MediaQuery{IDs: ask, Photos: true})
	if err != nil || !slices.Equal(ids(p), []int64{rows[2].ID, rows[4].ID}) {
		t.Fatalf("the IDs' photos read %v, %v", ids(p), err)
	}
	// A page of two, then the rest.
	p, err = m.MediaRows(ctx, MediaQuery{IDs: ask, Limit: 2})
	if err != nil || !slices.Equal(ids(p), []int64{rows[1].ID, rows[2].ID}) || !p.More || !slices.Equal(p.Next.IDs, ask) {
		t.Fatalf("the first page of two read %v, more %v, next %+v, %v", ids(p), p.More, p.Next, err)
	}
	p, err = m.MediaRows(ctx, p.Next)
	if err != nil || !slices.Equal(ids(p), []int64{rows[4].ID, rows[7].ID}) || p.More {
		t.Fatalf("the second page read %v, more %v, %v", ids(p), p.More, err)
	}
	// After and IDs hold at once: of the IDs, those changed since.
	since := rows[9].GenerationModified
	m.ChangeMedia(rows[2].ID, []byte("edited"))
	m.ChangeMedia(rows[3].ID, []byte("edited"))
	p, err = m.MediaRows(ctx, MediaQuery{IDs: ask, After: since})
	if err != nil || !slices.Equal(ids(p), []int64{rows[2].ID}) {
		t.Fatalf("the IDs changed since read %v, %v", ids(p), err)
	}
	m.SetMediaAccess(AccessLimited, rows[1].ID, rows[7].ID, rows[8].ID)
	p, err = m.MediaRows(ctx, MediaQuery{IDs: ask})
	if err != nil || !slices.Equal(ids(p), []int64{rows[1].ID, rows[7].ID}) {
		t.Fatalf("with the photos picked, the IDs read %v, %v", ids(p), err)
	}
	m.SetMediaAccess(AccessAll)
	for _, q := range []MediaQuery{
		{IDs: make([]int64, MaxMediaPage+1)},
		{IDs: []int64{rows[0].ID, 0}},
		{IDs: []int64{-4}},
		{IDs: []int64{rows[0].ID}, Albums: []int64{1}},
	} {
		if _, err := m.MediaRows(ctx, q); !errors.Is(err, ErrMediaQuery) {
			t.Errorf("a query of %d IDs, with %d albums, read: %v", len(q.IDs), len(q.Albums), err)
		}
	}
	full := make([]int64, MaxMediaPage)
	for i := range full {
		full[i] = int64(i + 1)
	}
	if p, err := m.MediaRows(ctx, MediaQuery{IDs: full, Limit: MaxMediaPage}); err != nil || len(p.Rows) != len(rows) {
		t.Errorf("a query of %d IDs read %d rows, %v", len(full), len(p.Rows), err)
	}
}

// BenchmarkOffscreenMediaPages reads a store of 100 000 rows a page at a time.
func BenchmarkOffscreenMediaPages(b *testing.B) {
	var m OffscreenMedia
	for i := range 100_000 {
		m.AddMedia(MediaRow{Kind: MediaPhoto, Album: int64(i % 7)}, nil)
	}
	ctx := context.Background()
	for b.Loop() {
		q := MediaQuery{Limit: MaxMediaPage}
		for {
			p, err := m.MediaRows(ctx, q)
			if err != nil {
				b.Fatal(err)
			}
			if !p.More {
				break
			}
			q = p.Next
		}
	}
}

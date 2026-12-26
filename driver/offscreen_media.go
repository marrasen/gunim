package driver

import (
	"bytes"
	"cmp"
	"context"
	"io"
	"slices"
	"sync"
	"time"
)

// OffscreenMedia is a media store in memory, for a test: it implements [MediaReader], and a test's [Driver] embeds it.
// Its rows are as a test adds, changes and deletes them, each change a new generation, and it holds them to bounds as
// Android's driver does. The zero value is an empty store the application may read; SetMediaAccess says how much of it
// the user lets it see.
type OffscreenMedia struct {
	mu   sync.Mutex
	rows map[int64]*offscreenRow
	// order holds the rows by their GenerationModified, and then their ID, as a page reads them.
	order   []*offscreenRow
	nextID  int64
	gen     int64
	version string
	access  Access
	set     bool
	picked  map[int64]bool
}

// offscreenRow is a row of an [OffscreenMedia], with its bytes.
type offscreenRow struct {
	row  MediaRow
	data []byte
}

// AddMedia adds a row with data as its bytes, and returns it as the store holds it: with its ID, its size and its
// generations, and the time now where it gives none.
func (o *OffscreenMedia) AddMedia(r MediaRow, data []byte) MediaRow {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.rows == nil {
		o.rows = map[int64]*offscreenRow{}
	}
	o.nextID++
	o.gen++
	r.ID, r.Size, r.GenerationAdded, r.GenerationModified = o.nextID, int64(len(data)), o.gen, o.gen
	if r.Kind == 0 {
		r.Kind = MediaPhoto
	}
	if r.Added.IsZero() {
		r.Added = time.Now().Truncate(time.Second)
	}
	if r.Modified.IsZero() {
		r.Modified = r.Added
	}
	row := &offscreenRow{row: r, data: slices.Clone(data)}
	o.rows[r.ID] = row
	o.order = append(o.order, row)
	b, _ := BoundMediaRow(r)
	return b
}

// AddMediaIn adds a row as AddMedia does, in generation gen of the store's, one it had or the next, as a scan of a
// folder puts many rows in one generation; or in generation 0, as a row from an older store may hold. A gen above the
// store's newest makes it the newest.
func (o *OffscreenMedia) AddMediaIn(gen int64, r MediaRow, data []byte) MediaRow {
	b := o.AddMedia(r, data)
	o.mu.Lock()
	defer o.mu.Unlock()
	row := o.rows[b.ID]
	o.gen = max(o.gen-1, gen)
	row.row.GenerationAdded, row.row.GenerationModified = gen, gen
	// Back in its place in the order: after the rows of its generation, as its ID is the newest.
	o.order = o.order[:len(o.order)-1]
	at, _ := slices.BinarySearchFunc(o.order, gen, func(x *offscreenRow, g int64) int {
		if x.row.GenerationModified <= g {
			return -1
		}
		return 1
	})
	o.order = slices.Insert(o.order, at, row)
	b.GenerationAdded, b.GenerationModified = gen, gen
	return b
}

// ChangeMedia gives the row of id new bytes, as an editor that saves over a photo, in a new generation.
func (o *OffscreenMedia) ChangeMedia(id int64, data []byte) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if r := o.rows[id]; r != nil {
		o.gen++
		r.data = slices.Clone(data)
		r.row.Size, r.row.GenerationModified = int64(len(data)), o.gen
		r.row.Modified = r.row.Modified.Add(time.Second)
		o.order = append(slices.DeleteFunc(o.order, func(x *offscreenRow) bool { return x == r }), r)
	}
}

// DeleteMedia takes the row of id out of the store.
func (o *OffscreenMedia) DeleteMedia(id int64) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if r, ok := o.rows[id]; ok {
		o.gen++
		delete(o.rows, id)
		o.order = slices.DeleteFunc(o.order, func(x *offscreenRow) bool { return x == r })
	}
}

// SetMediaVersion makes the store again under version v, as after a restore: its generations start over from those its
// rows hold.
func (o *OffscreenMedia) SetMediaVersion(v string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.version = v
}

// SetMediaAccess says how much of the store the application sees: all of it, the rows of picked alone, or none. Rows
// added after with limited access are not among them, as on Android.
func (o *OffscreenMedia) SetMediaAccess(a Access, picked ...int64) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.access, o.set = a, true
	o.picked = map[int64]bool{}
	for _, id := range picked {
		o.picked[id] = true
	}
}

// seesLocked reports whether the application sees the row of id, with mu held.
func (o *OffscreenMedia) seesLocked(id int64) bool {
	switch {
	case !o.set:
		return true
	case o.access == AccessAll:
		return true
	case o.access == AccessLimited:
		return o.picked[id]
	}
	return false
}

// deniedLocked reports whether the application may see none of the store, with mu held.
func (o *OffscreenMedia) deniedLocked() bool { return o.set && o.access == AccessNone }

// MediaVersion implements [MediaReader].
func (o *OffscreenMedia) MediaVersion(ctx context.Context) (MediaStoreVersion, error) {
	if err := ctx.Err(); err != nil {
		return MediaStoreVersion{}, err
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.deniedLocked() {
		return MediaStoreVersion{}, ErrMediaPermission
	}
	v := o.version
	if v == "" {
		v = "offscreen"
	}
	return MediaStoreVersion{Version: v, Generation: o.gen}, nil
}

// MediaAlbums implements [MediaReader].
func (o *OffscreenMedia) MediaAlbums(ctx context.Context) ([]MediaAlbum, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.deniedLocked() {
		return nil, ErrMediaPermission
	}
	byID := map[int64]*MediaAlbum{}
	newest := map[int64]MediaRow{}
	for _, r := range o.rows {
		if !o.seesLocked(r.row.ID) || r.row.Pending || r.row.Trashed {
			continue
		}
		a := byID[r.row.Album]
		if a == nil {
			a = &MediaAlbum{ID: r.row.Album, Name: r.row.AlbumName}
			byID[r.row.Album] = a
		}
		a.Count++
		if n, ok := newest[a.ID]; !ok || r.row.Added.After(n.Added) || r.row.Added.Equal(n.Added) && r.row.ID > n.ID {
			newest[a.ID] = r.row
			a.Cover, a.CoverKind = r.row.ID, r.row.Kind
		}
	}
	out := make([]MediaAlbum, 0, len(byID))
	for _, a := range byID {
		if b, ok := BoundMediaAlbum(*a); ok {
			out = append(out, b)
		}
	}
	slices.SortFunc(out, func(a, b MediaAlbum) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
	})
	if len(out) > MaxMediaAlbums {
		out = out[:MaxMediaAlbums]
	}
	return out, nil
}

// MediaRows implements [MediaReader].
func (o *OffscreenMedia) MediaRows(ctx context.Context, q MediaQuery) (MediaPage, error) {
	if err := ctx.Err(); err != nil {
		return MediaPage{}, err
	}
	if err := CheckMediaQuery(q); err != nil {
		return MediaPage{}, err
	}
	q = LimitMedia(q)
	var ids map[int64]bool
	if len(q.IDs) > 0 {
		ids = make(map[int64]bool, len(q.IDs))
		for _, id := range q.IDs {
			ids[id] = true
		}
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.deniedLocked() {
		return MediaPage{}, ErrMediaPermission
	}
	// The first row after the query's place, and on from there, as Android's query reads them.
	at, _ := slices.BinarySearchFunc(o.order, q, func(r *offscreenRow, q MediaQuery) int {
		if r.row.GenerationModified != q.After {
			return cmp.Compare(r.row.GenerationModified, q.After)
		}
		if q.AfterID == 0 {
			return 0
		}
		return cmp.Compare(r.row.ID, q.AfterID+1)
	})
	var all []MediaRow
	more := false
	for _, r := range o.order[at:] {
		row := r.row
		switch {
		case !o.seesLocked(row.ID):
		case row.Pending && !q.Pending, row.Trashed && !q.Trashed:
		case len(q.Albums) > 0 && !slices.Contains(q.Albums, row.Album):
		case ids != nil && !ids[row.ID]:
		case (q.Photos || q.Videos) && (row.Kind == MediaPhoto && !q.Photos || row.Kind == MediaVideo && !q.Videos):
		case row.GenerationModified == q.After && (q.AfterID == 0 || row.ID <= q.AfterID) && (q.After != 0 || q.AfterID != 0):
			// At the place the page starts from, but the first read takes every row, those of generation 0 too.
		default:
			if len(all) == q.Limit {
				more = true
				break
			}
			all = append(all, row)
		}
		if more {
			break
		}
	}
	rows := make([]MediaRow, 0, len(all))
	for _, r := range all {
		if b, ok := BoundMediaRow(r); ok {
			rows = append(rows, b)
		}
	}
	return MediaPage{Rows: rows, Next: NextMedia(q, all), More: more}, nil
}

// OpenMedia implements [MediaReader]: the bytes are the row's own where the store was set to let the application see
// all of it or never set, and it checks the row again at their end.
func (o *OffscreenMedia) OpenMedia(ctx context.Context, kind MediaKind, id int64) (MediaStream, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.deniedLocked() {
		return nil, ErrMediaPermission
	}
	r := o.rows[id]
	if r == nil || r.row.Kind != kind || !o.seesLocked(id) {
		return nil, ErrMediaGone
	}
	gen := r.row.GenerationModified
	return NewMediaStream(io.NopCloser(bytes.NewReader(r.data)), int64(len(r.data)), true, func() error {
		o.mu.Lock()
		defer o.mu.Unlock()
		now := o.rows[id]
		switch {
		case o.deniedLocked():
			return ErrMediaPermission
		case now == nil || !o.seesLocked(id):
			return ErrMediaGone
		case now.row.GenerationModified != gen:
			return ErrMediaChanged
		}
		return nil
	}), nil
}

// NewMediaStream returns a [MediaStream] of the bytes r reads, size long, that calls check once they end: where check
// returns an error, the stream returns it in place of io.EOF, as where the row changed while it was read.
func NewMediaStream(r io.ReadCloser, size int64, original bool, check func() error) MediaStream {
	return &mediaStream{r: r, size: size, original: original, check: check}
}

// mediaStream is a [MediaStream] that checks its row at its end.
type mediaStream struct {
	r        io.ReadCloser
	size     int64
	original bool
	check    func() error
	ended    error
	done     bool
}

func (s *mediaStream) Read(p []byte) (int, error) {
	if s.done {
		return 0, s.ended
	}
	n, err := s.r.Read(p)
	if err == io.EOF {
		s.done = true
		s.ended = io.EOF
		if s.check != nil {
			if e := s.check(); e != nil {
				s.ended = e
			}
		}
		return n, s.ended
	}
	return n, err
}

// Close implements [MediaStream].
func (s *mediaStream) Close() error { return s.r.Close() }

// Size implements [MediaStream].
func (s *mediaStream) Size() int64 { return s.size }

// Original implements [MediaStream].
func (s *mediaStream) Original() bool { return s.original }

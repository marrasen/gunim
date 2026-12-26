package android

import (
	"cmp"
	"encoding/binary"
	"errors"
	"fmt"
	"slices"

	"github.com/marrasen/gunim/driver"
)

// The statuses GunimMediaCodec.java writes first.
const (
	mediaOK         = 0
	mediaPermission = 1
	mediaGone       = 2
	mediaFailed     = 3
)

// The kinds' flags of a query of rows, and its pending and trashed ones, as GunimMedia.java reads them.
const (
	mediaFlagPending = 1
	mediaFlagTrashed = 2
	mediaFlagPhotos  = 4
	mediaFlagVideos  = 8
)

// maxMediaText is the most bytes of a text an answer may hold, as GunimMediaCodec.MAX_CHARS of UTF-16 is at most three
// times that.
const maxMediaText = 3 * 4096

// errMediaAnswer is an answer of the Java half's that is not as GunimMediaCodec writes one.
var errMediaAnswer = errors.New("android: a media store answer that is not well formed")

// mediaBuf reads an answer of the Java half's; the first read past its end, or of a text too long, sets err, and every
// read after it returns zeros.
type mediaBuf struct {
	b   []byte
	err error
}

func (m *mediaBuf) take(n int) []byte {
	if m.err != nil || n < 0 || n > len(m.b) {
		m.err = errMediaAnswer
		return nil
	}
	out := m.b[:n]
	m.b = m.b[n:]
	return out
}

func (m *mediaBuf) i8() int {
	if b := m.take(1); b != nil {
		return int(b[0])
	}
	return 0
}

func (m *mediaBuf) i32() int32 {
	if b := m.take(4); b != nil {
		return int32(binary.BigEndian.Uint32(b))
	}
	return 0
}

func (m *mediaBuf) i64() int64 {
	if b := m.take(8); b != nil {
		return int64(binary.BigEndian.Uint64(b))
	}
	return 0
}

func (m *mediaBuf) str() string {
	n := m.i32()
	if n == -1 || m.err != nil {
		return ""
	}
	if n < 0 || n > maxMediaText {
		m.err = errMediaAnswer
		return ""
	}
	return string(m.take(int(n)))
}

// openAnswer reads an answer's status: the rest to read where it is well, and its error where not.
func openAnswer(b []byte) (*mediaBuf, error) {
	m := &mediaBuf{b: b}
	switch m.i8() {
	case mediaOK:
		if m.err != nil {
			return nil, m.err
		}
		return m, nil
	case mediaPermission:
		return nil, driver.ErrMediaPermission
	case mediaGone:
		return nil, driver.ErrMediaGone
	case mediaFailed:
		msg := m.str()
		if m.err != nil {
			return nil, m.err
		}
		return nil, fmt.Errorf("android: the media store: %s", boundMessage(msg))
	}
	return nil, errMediaAnswer
}

// boundMessage returns a failure's words held to 200 bytes of valid text.
func boundMessage(s string) string {
	r, _ := driver.BoundMediaRow(driver.MediaRow{ID: 1, Kind: driver.MediaPhoto, Name: s})
	if len(r.Name) > 200 {
		return r.Name[:200]
	}
	return r.Name
}

// mediaKind returns a kind as GunimMedia.java numbers it.
func mediaKind(k int) driver.MediaKind {
	switch k {
	case 1:
		return driver.MediaPhoto
	case 2:
		return driver.MediaVideo
	}
	return 0
}

// decodeVersion reads the answer to mediaVersion.
func decodeVersion(b []byte) (driver.MediaStoreVersion, error) {
	m, err := openAnswer(b)
	if err != nil {
		return driver.MediaStoreVersion{}, err
	}
	v := driver.MediaStoreVersion{Version: m.str(), Generation: max(m.i64(), 0)}
	if m.err != nil {
		return driver.MediaStoreVersion{}, m.err
	}
	r, _ := driver.BoundMediaRow(driver.MediaRow{ID: 1, Kind: driver.MediaPhoto, Name: v.Version})
	v.Version = r.Name
	return v, nil
}

// decodeAlbums reads the answer to mediaAlbums, the fullest first.
func decodeAlbums(b []byte) ([]driver.MediaAlbum, error) {
	m, err := openAnswer(b)
	if err != nil {
		return nil, err
	}
	n := m.i32()
	if m.err != nil || n < 0 || n > driver.MaxMediaAlbums {
		return nil, errMediaAnswer
	}
	out := make([]driver.MediaAlbum, 0, n)
	for range n {
		a := driver.MediaAlbum{ID: m.i64(), Name: m.str()}
		count := m.i64()
		a.Cover, a.CoverKind = m.i64(), mediaKind(m.i8())
		if m.err != nil {
			return nil, m.err
		}
		a.Count = int(min(max(count, 0), 1<<31-1))
		if a, ok := driver.BoundMediaAlbum(a); ok {
			out = append(out, a)
		}
	}
	slices.SortStableFunc(out, func(a, b driver.MediaAlbum) int { return cmp.Compare(b.Count, a.Count) })
	return out, nil
}

// decodeRows reads the answer to mediaRows for q, a page at most limit long.
func decodeRows(b []byte, q driver.MediaQuery) (driver.MediaPage, error) {
	m, err := openAnswer(b)
	if err != nil {
		return driver.MediaPage{}, err
	}
	var raw []driver.MediaRow
	for m.i8() == 1 {
		if len(raw) == q.Limit {
			return driver.MediaPage{}, errMediaAnswer
		}
		r := driver.MediaRow{ID: m.i64(), Kind: mediaKind(m.i8()), Name: m.str(), Size: m.i64(), MIME: m.str()}
		r.Taken = driver.MediaTime(m.i64(), true)
		r.Added = driver.MediaTime(m.i64(), false)
		r.Modified = driver.MediaTime(m.i64(), false)
		r.Album, r.AlbumName = m.i64(), m.str()
		r.Path, r.Pending, r.Owner = m.str(), m.i8() != 0, m.str()
		r.Trashed, r.GenerationAdded, r.GenerationModified = m.i8() != 0, m.i64(), m.i64()
		if m.err != nil {
			return driver.MediaPage{}, m.err
		}
		raw = append(raw, r)
	}
	more := m.i8() == 1
	if m.err != nil || len(m.b) != 0 {
		return driver.MediaPage{}, errMediaAnswer
	}
	rows := make([]driver.MediaRow, 0, len(raw))
	for _, r := range raw {
		if b, ok := driver.BoundMediaRow(r); ok {
			rows = append(rows, b)
		}
	}
	// The next page starts after the last row read, kept or not.
	return driver.MediaPage{Rows: rows, Next: driver.NextMedia(q, raw), More: more}, nil
}

// mediaStampOf is what a row was at one time, to tell whether it changed.
type mediaStampOf struct {
	gen, size, modified int64
}

// decodeStamp reads the answer to mediaStamp.
func decodeStamp(b []byte) (mediaStampOf, error) {
	m, err := openAnswer(b)
	if err != nil {
		return mediaStampOf{}, err
	}
	s := mediaStampOf{gen: m.i64(), size: m.i64(), modified: m.i64()}
	if m.err != nil {
		return mediaStampOf{}, m.err
	}
	return s, nil
}

// mediaOpened is the answer to mediaOpen.
type mediaOpened struct {
	fd       int
	original bool
	size     int64
	stamp    mediaStampOf
}

// decodeOpened reads the answer to mediaOpen.
func decodeOpened(b []byte) (mediaOpened, error) {
	m, err := openAnswer(b)
	if err != nil {
		return mediaOpened{}, err
	}
	o := mediaOpened{fd: int(m.i32()), original: m.i8() != 0, size: m.i64()}
	o.stamp = mediaStampOf{gen: m.i64(), size: m.i64(), modified: m.i64()}
	if m.err != nil || o.fd < 0 {
		return mediaOpened{}, errMediaAnswer
	}
	o.size = min(max(o.size, 0), driver.MaxMediaSize)
	return o, nil
}

// mediaFlags returns q's flags, as GunimMedia.java reads them.
func mediaFlags(q driver.MediaQuery) int32 {
	var f int32
	if q.Pending {
		f |= mediaFlagPending
	}
	if q.Trashed {
		f |= mediaFlagTrashed
	}
	if q.Photos {
		f |= mediaFlagPhotos
	}
	if q.Videos {
		f |= mediaFlagVideos
	}
	return f
}

// mediaChanged returns what became of a row whose stamp read was as it opened, now that its stamp reads now and err:
// nil where it stands as it was, ErrMediaChanged where it changed, and err where it is gone or the photos were taken
// back.
func mediaChanged(was, now mediaStampOf, err error) error {
	if err != nil {
		return err
	}
	if now != was {
		return driver.ErrMediaChanged
	}
	return nil
}

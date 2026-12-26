package driver

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// MediaKind is a kind of file in a phone's media store.
type MediaKind int

// The kinds.
const (
	MediaPhoto MediaKind = iota + 1
	MediaVideo
)

// String returns the kind's name, as "photo".
func (k MediaKind) String() string {
	switch k {
	case MediaPhoto:
		return "photo"
	case MediaVideo:
		return "video"
	}
	return "unknown"
}

// MediaRow is a photo or a video in a phone's media store, as Android's MediaStore lists it. Any app may have written
// it, so every field is held to bounds; see [BoundMediaRow].
type MediaRow struct {
	// ID is the store's own, above 0, and Kind whether it is a photo or a video: the two make the row's place.
	ID   int64
	Kind MediaKind
	// Name is the file's name, as IMG_0042.JPG, and Size its length in bytes. Any app may have named it: Name, like
	// AlbumName and Path, is safe to show, with control and bidirectional formatting characters replaced, but not to
	// use as a path, as it may hold "/" or be "..".
	Name string
	Size int64
	// MIME is its type, as image/jpeg, in lower case, or "" where the store holds none that is well formed.
	MIME string
	// Taken is when the photo was taken, as its metadata says, and the zero time where it says nothing. Added and
	// Modified are when the file came to the store and was last changed, to the second.
	Taken, Added, Modified time.Time
	// Album is the store's number for the folder it lies in, its bucket, and AlbumName that folder's name, as Camera.
	// The number may be below 0.
	Album     int64
	AlbumName string
	// Path is the folder it lies in under the storage's root, as DCIM/Camera/, from Android 10.
	Path string
	// Pending is a file an app is still writing, and Trashed one in the trash; the store lists them only where the
	// query asks for them, from Android 11.
	Pending, Trashed bool
	// Owner is the package name of the app that wrote it, and "" where Android hides it, as it does from Android 14
	// unless the owner is one every app may see.
	Owner string
	// GenerationAdded and GenerationModified are the store's generation as the row was added and last changed, from
	// Android 11; see [MediaStoreVersion].
	GenerationAdded, GenerationModified int64
}

// MediaAlbum is a folder of photos and videos in the media store, as a gallery shows it.
type MediaAlbum struct {
	// ID is its bucket's number, as [MediaRow.Album], and Name its name.
	ID   int64
	Name string
	// Count is how many photos and videos it holds that the application may see, and Cover the newest of them, by when
	// it was added.
	Count     int
	Cover     int64
	CoverKind MediaKind
}

// MediaStoreVersion says which store the rows belong to. Version changes where the store was made again, as after a
// restore, and the generations then start over: an application that keeps rows reads them all again. Generation
// grows with each change while Version stays; it is 0 before Android 11, where the store has none.
type MediaStoreVersion struct {
	Version    string
	Generation int64
}

// MediaQuery says which rows [MediaReader.MediaRows] returns.
type MediaQuery struct {
	// Albums are the albums to read, by [MediaAlbum.ID], all where it is empty. At most MaxMediaAlbums.
	Albums []int64
	// IDs, where it is not empty, reads only the rows of those IDs, as [MediaRow.ID] gives them, to look again at rows
	// the application knows: of the kinds asked for, changed after After, a page at a time as any query. Rows not in
	// the store are left out, and with access to the photos picked alone, so are those not picked. At most
	// MaxMediaPage IDs, each above 0, and not with Albums, as a row's ID says its album; CheckMediaQuery refuses others.
	IDs []int64
	// Photos and Videos say which kinds to read, both where neither is set.
	Photos, Videos bool
	// After returns the rows changed after that generation: those whose GenerationModified is above it. AfterID, where
	// above 0, also returns those at After whose ID is above it, which is where the next page starts. With both 0 it
	// returns every row, those of generation 0 too, as a row from an older store may hold. Before Android 11 there are
	// no generations: the rows come by ID, those above AfterID.
	//
	// A generation holds only while the store's Version stays the same; see [MediaStoreVersion]. An application that
	// keeps After between runs keeps the Version with it, reads MediaVersion before its first page and after its last,
	// and starts again from 0 where the Version is another: the generations started over, and rows above the old After
	// may never come.
	After, AfterID int64
	// Pending and Trashed also return files still being written and those in the trash, from Android 11. Such rows
	// don't open: OpenMedia returns ErrMediaGone for them.
	Pending, Trashed bool
	// Limit is the most rows a page holds: MaxMediaPage at most, and DefaultMediaPage where it is 0 or less.
	Limit int
}

// MediaPage is a page of rows, in the order of their GenerationModified and then their ID. Next asks for the page
// after it, and More says there may be one.
//
// A page with no rows and no error says nothing changed among the rows the application sees. With access to the
// photos the user picked alone ([AccessLimited]), the photos taken since are not among them, so an empty page doesn't
// mean there are no new photos: an application that waits for new photos reads its access too, and tells the user.
type MediaPage struct {
	Rows []MediaRow
	Next MediaQuery
	More bool
}

// The bounds of what a [MediaReader] reads.
const (
	// DefaultMediaPage and MaxMediaPage are the rows a page holds where the query says nothing, and at most.
	DefaultMediaPage = 200
	MaxMediaPage     = 500
	// MaxMediaAlbums is the most albums a query reads, and the most MediaAlbums returns.
	MaxMediaAlbums = 1000
	// MaxMediaName is the longest a name, an album's name or a MIME type is, in bytes, and MaxMediaPath a path.
	MaxMediaName = 255
	MaxMediaPath = 1024
	// MaxMediaSize is the largest size a row says, 1 TB; a larger one is held to it.
	MaxMediaSize = 1 << 40
)

// mediaTimes are the earliest and latest times a row may hold; others are the zero time.
var mediaTimes = [2]time.Time{time.Unix(0, 0), time.Date(2200, 1, 1, 0, 0, 0, 0, time.UTC)}

// The errors of a [MediaReader].
var (
	// ErrNoMedia is returned where there is no media store, as on a desktop.
	ErrNoMedia = errors.New("driver: no media store here")
	// ErrMediaPermission is returned where the user has not let the application read their photos, or has taken it
	// back; see [PermissionPhotos].
	ErrMediaPermission = errors.New("driver: the user has not let the application read their photos")
	// ErrMediaGone is returned for a row that is not in the store, or not among those the application may see, as one
	// deleted, or one the user did not pick.
	ErrMediaGone = errors.New("driver: no such photo or video")
	// ErrMediaChanged is returned at the end of a row's bytes where the row changed while they were read, so that they
	// may be neither the old file nor the new one.
	ErrMediaChanged = errors.New("driver: the photo or video changed while it was read")
	// ErrMediaQuery is returned for a query that can't be read; see [CheckMediaQuery].
	ErrMediaQuery = errors.New("driver: the media query can't be read")
)

// A MediaReader reads a phone's media store: its photos and videos, as many as the user lets the application see; see
// [Accesser]. Its calls block, and are made from a goroutine of the application's, never the main one. Each returns
// ErrMediaPermission where the application may see none, and ctx's error where it ends first.
type MediaReader interface {
	// MediaVersion returns the store's version and newest generation.
	MediaVersion(ctx context.Context) (MediaStoreVersion, error)
	// MediaAlbums returns the albums that hold photos or videos the application may see, the fullest first.
	MediaAlbums(ctx context.Context) ([]MediaAlbum, error)
	// MediaRows returns a page of the rows q asks for.
	MediaRows(ctx context.Context, q MediaQuery) (MediaPage, error)
	// OpenMedia opens the bytes of the row of kind and id. Where the application may read where photos were taken
	// (PermissionMediaLocation), they are the file's own, and Original says so; where not, Android takes the place out
	// of them. It returns ErrMediaGone for a row that is not there; and reading returns ErrMediaChanged in place of
	// io.EOF where the row changed meanwhile, ErrMediaGone where it went, and ErrMediaPermission where the user took
	// the photos back. ctx ends the opening alone: Close the stream to stop reading it, as a large video's.
	OpenMedia(ctx context.Context, kind MediaKind, id int64) (MediaStream, error)
}

// A MediaStream is the bytes of a row of the media store, from [MediaReader.OpenMedia].
type MediaStream interface {
	io.ReadCloser
	// Size is the length of the bytes as it was opened.
	Size() int64
	// Original says the bytes are the file's own, the place it was taken in them.
	Original() bool
}

// CheckMediaQuery returns an error that wraps ErrMediaQuery and says what is wrong with q, or nil: its IDs are more than
// MaxMediaPage, hold one not above 0, or come with Albums.
func CheckMediaQuery(q MediaQuery) error {
	switch {
	case len(q.IDs) > MaxMediaPage:
		return fmt.Errorf("%w: %d IDs, more than %d", ErrMediaQuery, len(q.IDs), MaxMediaPage)
	case len(q.IDs) > 0 && len(q.Albums) > 0:
		return fmt.Errorf("%w: IDs with Albums", ErrMediaQuery)
	}
	for _, id := range q.IDs {
		if id <= 0 {
			return fmt.Errorf("%w: the ID %d", ErrMediaQuery, id)
		}
	}
	return nil
}

// LimitMedia returns q with its limit and albums held to bounds.
func LimitMedia(q MediaQuery) MediaQuery {
	if q.Limit <= 0 {
		q.Limit = DefaultMediaPage
	}
	q.Limit = min(q.Limit, MaxMediaPage)
	if len(q.Albums) > MaxMediaAlbums {
		q.Albums = q.Albums[:MaxMediaAlbums]
	}
	q.After = max(q.After, 0)
	q.AfterID = max(q.AfterID, 0)
	return q
}

// NextMedia returns the query for the page after rows, read for q.
func NextMedia(q MediaQuery, rows []MediaRow) MediaQuery {
	if len(rows) == 0 {
		return q
	}
	last := rows[len(rows)-1]
	q.After, q.AfterID = last.GenerationModified, last.ID
	return q
}

// MediaTime returns the time of seconds since 1970, or of milliseconds where milli is set, as the store holds them,
// and the zero time for one before 1970 or after 2200, as a broken clock or another app may write.
func MediaTime(n int64, milli bool) time.Time {
	if n <= 0 {
		return time.Time{}
	}
	var t time.Time
	if milli {
		if n > mediaTimes[1].UnixMilli() {
			return time.Time{}
		}
		t = time.UnixMilli(n)
	} else {
		if n > mediaTimes[1].Unix() {
			return time.Time{}
		}
		t = time.Unix(n, 0)
	}
	return t
}

// BoundMediaRow returns r held to bounds, as any app may have written it, and false for a row to leave out: one with
// no ID, or of no kind it knows. Text is made valid UTF-8 with no control characters and cut to its most bytes, a MIME
// type or a package name that is not well formed is left out, a size is held between 0 and MaxMediaSize, a time
// outside 1970 to 2200 is the zero time, and a generation below 0 is 0.
func BoundMediaRow(r MediaRow) (MediaRow, bool) {
	if r.ID <= 0 || r.Kind != MediaPhoto && r.Kind != MediaVideo {
		return MediaRow{}, false
	}
	r.Name = boundText(r.Name, MaxMediaName)
	r.AlbumName = boundText(r.AlbumName, MaxMediaName)
	r.Path = boundText(r.Path, MaxMediaPath)
	r.MIME = boundMIME(r.MIME)
	r.Owner = boundPackage(r.Owner)
	r.Size = min(max(r.Size, 0), MaxMediaSize)
	for _, t := range []*time.Time{&r.Taken, &r.Added, &r.Modified} {
		if t.Before(mediaTimes[0]) || t.After(mediaTimes[1]) {
			*t = time.Time{}
		}
	}
	r.GenerationAdded = max(r.GenerationAdded, 0)
	r.GenerationModified = max(r.GenerationModified, 0)
	return r, true
}

// BoundMediaAlbum returns a held to bounds, as [BoundMediaRow], and false for one to leave out.
func BoundMediaAlbum(a MediaAlbum) (MediaAlbum, bool) {
	if a.Count <= 0 {
		return MediaAlbum{}, false
	}
	a.Name = boundText(a.Name, MaxMediaName)
	if a.Cover <= 0 || a.CoverKind != MediaPhoto && a.CoverKind != MediaVideo {
		a.Cover, a.CoverKind = 0, 0
	}
	return a, true
}

// boundText returns s as valid UTF-8 with no control characters, cut at a rune's start to n bytes at most.
func boundText(s string, n int) string {
	clean := strings.Map(func(r rune) rune {
		// Bidirectional controls would show a name as another, as IMG\u202Egpj.exe as IMGexe.jpg.
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) || r == utf8.RuneError {
			return '\uFFFD'
		}
		return r
	}, strings.ToValidUTF8(s, "\uFFFD"))
	if len(clean) <= n {
		return clean
	}
	cut := n
	for cut > 0 && !utf8.RuneStart(clean[cut]) {
		cut--
	}
	return clean[:cut]
}

// boundMIME returns s in lower case where it is a MIME type, type/subtype of the characters RFC 6838 allows, and ""
// where not.
func boundMIME(s string) string {
	s = strings.ToLower(s)
	kind, sub, ok := strings.Cut(s, "/")
	if !ok || len(s) > MaxMediaName || !mimeName(kind) || !mimeName(sub) {
		return ""
	}
	return s
}

// mimeName reports whether s is a name of a MIME type's: 1 to 127 letters, digits and !#$&-^_.+, starting with a letter
// or digit.
func mimeName(s string) bool {
	if s == "" || len(s) > 127 {
		return false
	}
	for i, c := range []byte(s) {
		switch {
		case c >= 'a' && c <= 'z', c >= '0' && c <= '9':
		case i > 0 && strings.IndexByte("!#$&-^_.+", c) >= 0:
		default:
			return false
		}
	}
	return true
}

// boundPackage returns s where it is an Android package name, dotted names of letters, digits and _, and "" where not.
func boundPackage(s string) string {
	if s == "" || len(s) > MaxMediaName {
		return ""
	}
	for part := range strings.SplitSeq(s, ".") {
		if part == "" {
			return ""
		}
		for _, c := range []byte(part) {
			letter := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
			if !letter && (c < '0' || c > '9') && c != '_' {
				return ""
			}
		}
	}
	return s
}

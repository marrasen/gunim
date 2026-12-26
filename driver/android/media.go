//go:build android

package android

/*
#include <stdlib.h>
#include "glue.h"
*/
import "C"

import (
	"context"
	"errors"
	"os"
	"sync/atomic"
	"unsafe"

	"github.com/marrasen/gunim/driver"
)

// What GunimMedia.call does, as GunimMedia.java numbers it.
const (
	mediaVersion = 1
	mediaAlbums  = 2
	mediaRows    = 3
	mediaOpen    = 4
	mediaStamp   = 5
	mediaCancel  = 6
)

// mediaHandles numbers the calls to the media store, so that one may be cancelled.
var mediaHandles atomic.Int64

// errMediaNoAnswer is a call to the media store that the Java half did not answer, as where it threw.
var errMediaNoAnswer = errors.New("android: the media store did not answer")

// mediaCall has the Java half do what, and returns its answer; ctx ending cancels the query under way.
func mediaCall(ctx context.Context, what int, albums, ids []int64, a, b int64, flags, limit int32) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	h := mediaHandles.Add(1)
	stop := context.AfterFunc(ctx, func() {
		var n C.int
		C.gunim_media(C.int(mediaCancel), C.longlong(h), nil, 0, nil, 0, 0, 0, 0, 0, &n)
	})
	defer stop()
	var p, pi *C.longlong
	if len(albums) > 0 {
		p = (*C.longlong)(unsafe.Pointer(&albums[0]))
	}
	if len(ids) > 0 {
		pi = (*C.longlong)(unsafe.Pointer(&ids[0]))
	}
	var n C.int
	out := C.gunim_media(C.int(what), C.longlong(h), p, C.int(len(albums)), pi, C.int(len(ids)), C.longlong(a),
		C.longlong(b), C.int(flags), C.int(limit), &n)
	if out == nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return nil, errMediaNoAnswer
	}
	defer C.free(unsafe.Pointer(out))
	answer := C.GoBytes(unsafe.Pointer(out), n)
	if err := ctx.Err(); err != nil {
		if what == mediaOpen {
			// The file opened all the same, and is the caller's to close.
			if o, err := decodeOpened(answer); err == nil {
				_ = os.NewFile(uintptr(o.fd), "media").Close()
			}
		}
		return nil, err
	}
	return answer, nil
}

// MediaVersion implements [driver.MediaReader].
func (d *Driver) MediaVersion(ctx context.Context) (driver.MediaStoreVersion, error) {
	b, err := mediaCall(ctx, mediaVersion, nil, nil, 0, 0, 0, 0)
	if err != nil {
		return driver.MediaStoreVersion{}, err
	}
	return decodeVersion(b)
}

// MediaAlbums implements [driver.MediaReader].
func (d *Driver) MediaAlbums(ctx context.Context) ([]driver.MediaAlbum, error) {
	b, err := mediaCall(ctx, mediaAlbums, nil, nil, 0, 0, 0, 0)
	if err != nil {
		return nil, err
	}
	return decodeAlbums(b)
}

// MediaRows implements [driver.MediaReader].
func (d *Driver) MediaRows(ctx context.Context, q driver.MediaQuery) (driver.MediaPage, error) {
	if err := driver.CheckMediaQuery(q); err != nil {
		return driver.MediaPage{}, err
	}
	q = driver.LimitMedia(q)
	b, err := mediaCall(ctx, mediaRows, q.Albums, q.IDs, q.After, q.AfterID, mediaFlags(q), int32(q.Limit))
	if err != nil {
		return driver.MediaPage{}, err
	}
	return decodeRows(b, q)
}

// OpenMedia implements [driver.MediaReader]: the bytes come as a file descriptor of the system's, read in place, and
// the row is read again at their end.
func (d *Driver) OpenMedia(ctx context.Context, kind driver.MediaKind, id int64) (driver.MediaStream, error) {
	if id <= 0 || kind != driver.MediaPhoto && kind != driver.MediaVideo {
		return nil, driver.ErrMediaGone
	}
	b, err := mediaCall(ctx, mediaOpen, nil, nil, int64(kind), id, 0, 0)
	if err != nil {
		return nil, err
	}
	o, err := decodeOpened(b)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(o.fd), "media")
	return driver.NewMediaStream(f, o.size, o.original, func() error {
		b, err := mediaCall(context.Background(), mediaStamp, nil, nil, int64(kind), id, 0, 0)
		if err != nil {
			return err
		}
		now, err := decodeStamp(b)
		return mediaChanged(o.stamp, now, err)
	}), nil
}

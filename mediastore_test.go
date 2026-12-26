package gunim

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/marrasen/gunim/driver"
)

// mediaDriver is a phone's driver with a media store in memory, as an application's test builds one.
type mediaDriver struct {
	pumpDriver
	driver.OffscreenMedia
}

// The App's media calls reach the driver's store, and on a desktop say there is none.
func TestTheAppReadsThePhonesMediaStore(t *testing.T) {
	ctx := context.Background()
	d := &mediaDriver{}
	r := d.AddMedia(MediaRow{Kind: MediaVideo, Album: 3, AlbumName: "Clips"}, []byte("clip"))
	err := MainWith(ctx, d, func(a *App) error {
		if v, err := a.MediaVersion(ctx); err != nil || v.Generation != 1 {
			t.Errorf("version %+v, %v", v, err)
		}
		if al, err := a.MediaAlbums(ctx); err != nil || len(al) != 1 || al[0].Name != "Clips" {
			t.Errorf("albums %+v, %v", al, err)
		}
		if p, err := a.MediaRows(ctx, MediaQuery{Videos: true}); err != nil || len(p.Rows) != 1 || p.Rows[0].ID != r.ID {
			t.Errorf("rows %+v, %v", p, err)
		}
		s, err := a.OpenMedia(ctx, MediaVideo, r.ID)
		if err != nil {
			return err
		}
		b, err := io.ReadAll(s)
		if err != nil || string(b) != "clip" {
			t.Errorf("read %q, %v", b, err)
		}
		return s.Close()
	})
	if err != nil {
		t.Fatal(err)
	}
	err = MainWith(ctx, &pumpDriver{}, func(a *App) error {
		_, e1 := a.MediaVersion(ctx)
		_, e2 := a.MediaAlbums(ctx)
		_, e3 := a.MediaRows(ctx, MediaQuery{})
		_, e4 := a.OpenMedia(ctx, MediaPhoto, 1)
		for _, e := range []error{e1, e2, e3, e4} {
			if !errors.Is(e, ErrNoMedia) {
				t.Errorf("a desktop's media store: %v", e)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

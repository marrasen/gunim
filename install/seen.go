package install

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"
)

// seen is when this computer first saw a release's SHA256SUMS, kept
// beside the program as <exe>.seen.
type seen struct {
	Version string `json:"version"`
	// Sums is the SHA-256 of the release's SHA256SUMS, in hex.
	Sums  string    `json:"sums"`
	First time.Time `json:"first"`
}

// seenPath is where the program at exe keeps what it has seen.
func seenPath(exe string) string { return exe + ".seen" }

// firstSeen is when the program at exe first saw version with SHA256SUMS of SHA-256 sums, never before published; a
// release it has not seen, or a record it can't parse, is seen first at now.
func firstSeen(exe, version, sums string, published, now time.Time) (time.Time, error) {
	raw, err := os.ReadFile(seenPath(exe))
	switch {
	case err == nil:
		var s seen
		if json.Unmarshal(raw, &s) == nil && s.Version == version && s.Sums == sums {
			return latest(s.First, published), nil
		}
	case !errors.Is(err, fs.ErrNotExist):
		return time.Time{}, fmt.Errorf("read %s: %w", seenPath(exe), err)
	}
	s := seen{Version: version, Sums: sums, First: latest(now, published).UTC()}
	raw, err = json.Marshal(s)
	if err != nil {
		return time.Time{}, err
	}
	if err := writeVia(seenPath(exe), 0o644, os.Rename, func(f *os.File) error {
		_, err := f.Write(raw)
		return err
	}); err != nil {
		return time.Time{}, fmt.Errorf("write %s: %w", seenPath(exe), err)
	}
	return s.First, nil
}

// latest is the later of a and b.
func latest(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}

// ageLeft is how much longer r waits, at now, before the updates put it
// in place for the program at exe, and the SHA-256 of the signed
// SHA256SUMS its age counts from.
func ageLeft(ctx context.Context, a App, exe string, r Release, now time.Time) (time.Duration, string, error) {
	keys, err := a.updateKeys()
	if err != nil {
		return 0, "", err
	}
	ctx, cancel := context.WithTimeout(ctx, apiPatience)
	defer cancel()
	sums, err := signedSums(ctx, keys, r)
	if err != nil {
		return 0, "", err
	}
	digest := sumsDigest(sums)
	first, err := firstSeen(exe, r.Version, digest, r.Published, now)
	if err != nil {
		return 0, "", err
	}
	return max(a.UpdateAge-now.Sub(first), 0), digest, nil
}

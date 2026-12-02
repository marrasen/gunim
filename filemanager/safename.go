package filemanager

import (
	"fmt"
	"path"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

// mostSaveName is the most bytes a name handed to the system's save
// dialog, or written into a zip, is given.
const mostSaveName = 200

// safeSaveName is name, which a far file system gave and may have chosen
// to do harm, as a file name that is safe to hand to this computer on any
// system: one name, and never a path. The characters Windows refuses in a
// name, slashes and colons among them, and control characters become _,
// characters that change the order or look of text, such as U+202E, which
// disguises an extension, are dropped, dots and spaces at its end are
// cut, a name Windows keeps for a device, such as CON or com1.txt, starts
// with _, and a long name is cut to mostSaveName bytes, keeping its
// extension. A name left empty is "download".
func safeSaveName(name string) string { return cleanName(name, "download") }

// cleanName is safeSaveName, with empty for a name left empty.
func cleanName(name, empty string) string {
	var b strings.Builder
	for _, r := range name {
		switch {
		case r == utf8.RuneError, unicode.Is(unicode.Cf, r):
			// Bidi marks, zero widths and others that change how the rest
			// reads, or bytes that are no UTF-8.
		case r < 0x20, r == 0x7f, strings.ContainsRune(`/\:*?"<>|`, r):
			b.WriteByte('_')
		default:
			b.WriteRune(r)
		}
	}
	s := strings.TrimRight(b.String(), ". ")
	s = strings.TrimLeft(s, " ")
	if s == "" || s == ".." {
		return empty
	}
	if reservedName(s) {
		s = "_" + s
	}
	if len(s) > mostSaveName {
		ext := path.Ext(s)
		if len(ext) > mostSaveName/4 {
			ext = ""
		}
		stem := s[:len(s)-len(ext)]
		cut := mostSaveName - len(ext)
		for cut > 0 && !utf8.RuneStart(stem[cut]) {
			cut--
		}
		s = strings.TrimRight(stem[:cut], ". ") + ext
	}
	return s
}

// reservedName reports whether name is one Windows keeps for a device,
// with or without an extension.
func reservedName(name string) bool {
	stem := name
	if i := strings.IndexByte(stem, '.'); i >= 0 {
		stem = stem[:i]
	}
	stem = strings.ToUpper(strings.TrimRight(stem, " "))
	switch stem {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return true
	}
	if len(stem) == 4 && (strings.HasPrefix(stem, "COM") || strings.HasPrefix(stem, "LPT")) {
		c := stem[3]
		return c >= '1' && c <= '9'
	}
	return false
}

// zipRel is the name in a zip of the item at p, under the folder top
// whose items the zip holds, on a file system that writes paths as ps:
// its path from top, with / between its names, each name cleaned as
// safeSaveName cleans one. A path that leads out of top, or is whole,
// is refused, as a zip that holds one writes outside where it is
// unpacked.
func zipRel(ps PathStyle, top, p string) (string, error) {
	rel, err := ps.Rel(top, p)
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", ps.Show(p), err)
	}
	parts := strings.Split(rel, ps.Sep())
	if strings.HasPrefix(rel, ps.Sep()) || strings.HasPrefix(rel, "/") || ps.VolumeName(rel) != "" {
		return "", fmt.Errorf("%s is outside the folder zipped", ps.Show(p))
	}
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		switch part {
		case "", ".":
			continue
		case "..":
			return "", fmt.Errorf("%s is outside the folder zipped", ps.Show(p))
		}
		out = append(out, cleanName(part, "_"))
	}
	if len(out) == 0 {
		return "", fmt.Errorf("%s is outside the folder zipped", ps.Show(p))
	}
	return strings.Join(out, "/"), nil
}

// sandboxes counts, for each file system by its ID, the sandboxed windows
// that showed it, in any hub: what is on one goes to no other file system,
// whichever window it would go through. The computer's own file system,
// of ID "", is never counted.
var sandboxes struct {
	mu  sync.Mutex
	ids map[string]int
}

// markSandboxed counts the file system the sandboxed window a shows,
// once for a.
func (a *app) markSandboxed() {
	id := a.fs.ID()
	if !a.sandboxed() || id == "" || a.sandboxIDs[id] {
		return
	}
	if a.sandboxIDs == nil {
		a.sandboxIDs = map[string]bool{}
	}
	a.sandboxIDs[id] = true
	sandboxes.mu.Lock()
	defer sandboxes.mu.Unlock()
	if sandboxes.ids == nil {
		sandboxes.ids = map[string]int{}
	}
	sandboxes.ids[id]++
}

// unmarkSandboxed stops counting the file systems a showed.
func (a *app) unmarkSandboxed() {
	sandboxes.mu.Lock()
	defer sandboxes.mu.Unlock()
	for id := range a.sandboxIDs {
		sandboxes.ids[id]--
		if sandboxes.ids[id] <= 0 {
			delete(sandboxes.ids, id)
		}
	}
	a.sandboxIDs = nil
}

// sandboxedFS reports whether a sandboxed window shows, or showed, the
// file system of ID id.
func sandboxedFS(id string) bool {
	if id == "" {
		return false
	}
	sandboxes.mu.Lock()
	defer sandboxes.mu.Unlock()
	return sandboxes.ids[id] > 0
}

// keptHint is what a drop of a sandboxed window's items elsewhere says.
const keptHint = "Files here go out by Download"

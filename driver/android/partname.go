package android

import (
	"path"
	"strings"
)

// partName is the name of a file that is being written, until it is whole:
// "film.part.bin" for "film.bin". The mark stands before the extension, as
// Android's media store gives a file an extension of its type where its name
// ends in another: "notes.txt.part" became "notes.txt.part.txt" on disk,
// while the Downloads app went on with "notes.txt.part", so the whole file
// came anew and the empty one stayed beside it. A name with no extension,
// or one that is only an extension, as ".profile", ends in ".part".
func partName(name string) string {
	ext := path.Ext(name)
	if ext == "" || ext == name {
		return name + ".part"
	}
	return strings.TrimSuffix(name, ext) + ".part" + ext
}

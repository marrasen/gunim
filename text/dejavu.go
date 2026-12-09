package text

import (
	_ "embed"
)

// DejaVu Sans Mono 2.37, in four styles, under the Bitstream Vera licence in fonts/LICENSE-DejaVu.txt. Each file has
// a family of its own, so a program links only the files of the functions it calls: [DejaVuSansMono] reads only the
// regular face, and [DejaVuMono] all four.
var (
	//go:embed fonts/DejaVuSansMono.ttf
	dejaVuSansMono []byte
	//go:embed fonts/DejaVuSansMono-Bold.ttf
	dejaVuSansMonoBold []byte
	//go:embed fonts/DejaVuSansMono-Oblique.ttf
	dejaVuSansMonoOblique []byte
	//go:embed fonts/DejaVuSansMono-BoldOblique.ttf
	dejaVuSansMonoBoldOblique []byte
)

var (
	dejaVuFace = builtins{
		name:  "DejaVu Sans Mono",
		fonts: func() [4][]byte { return [4][]byte{dejaVuSansMono} },
	}
	// dejaVuStyles are the bold, oblique and bold oblique faces. Each has fewer characters than the regular face, and
	// takes the rest from it, which has the same cells and design.
	dejaVuStyles = builtins{
		name: "DejaVu Sans Mono",
		fonts: func() [4][]byte {
			return [4][]byte{1: dejaVuSansMonoBold, 2: dejaVuSansMonoOblique, 3: dejaVuSansMonoBoldOblique}
		},
		fallback: DejaVuSansMono,
	}
)

// DejaVuSansMono returns DejaVu Sans Mono, the monospaced face gunim sets code and logs in, in its regular style:
// [DejaVuMono](false, false), and the only file it links. Its hyphen is short and its dashes span the cell, so
// "QW7P-3XKD" and "a – b" read as in a browser.
func DejaVuSansMono() *Face { return dejaVuFace.get(false, false) }

// DejaVuMono returns DejaVu Sans Mono in the style asked for, for a terminal's cells and for code set in bold or
// italic: regular, bold for bold text, oblique (its italic) for italic text, and bold oblique for both. All four have
// the same advance and line extents, so cells of any style line up. The other three styles lack some of the regular
// face's characters: bold lacks the mathematical monospace letters and digits (U+1D670 to U+1D7FF), and oblique and
// bold oblique lack those, Arabic, and most symbols and dingbats (U+2600 to U+27BF), such as ☀ and ✓. They draw
// those from the regular face, before the system's fonts. [Face.Fallback] replaces that; name [DejaVuSansMono] in it
// to keep it.
//
// DejaVuMono names all four files, so a program that calls it carries all four; one that calls only [DejaVuSansMono]
// carries only the regular face.
func DejaVuMono(bold, italic bool) *Face {
	if !bold && !italic {
		return DejaVuSansMono()
	}
	return dejaVuStyles.get(bold, italic)
}

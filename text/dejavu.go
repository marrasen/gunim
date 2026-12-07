package text

import (
	_ "embed"
)

// DejaVu Sans Mono 2.37, under the Bitstream Vera licence in fonts/LICENSE-DejaVu.txt. Only [DejaVuSansMono] reads
// it, so a program that never calls it leaves it out.
//
//go:embed fonts/DejaVuSansMono.ttf
var dejaVuSansMono []byte

var dejaVuFace = builtins{
	name:  "DejaVu Sans Mono",
	fonts: func() [4][]byte { return [4][]byte{dejaVuSansMono} },
}

// DejaVuSansMono returns DejaVu Sans Mono, the monospaced face gunim sets code and logs in. It is regular only: its
// hyphen is short and its dashes span the cell, so "QW7P-3XKD" and "a – b" read as in a browser. For a terminal's
// bold and italic cells, [GoMono] has all four styles.
func DejaVuSansMono() *Face { return dejaVuFace.get(false, false) }

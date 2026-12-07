package text

import (
	_ "embed"
)

// Inter 4.1, regular, semibold and their italics, by The Inter Project Authors, under the SIL Open Font License 1.1
// in fonts/LICENSE-Inter.txt.
var (
	//go:embed fonts/Inter-Regular.ttf
	interRegular []byte
	//go:embed fonts/Inter-SemiBold.ttf
	interSemibold []byte
	//go:embed fonts/Inter-Italic.ttf
	interItalic []byte
	//go:embed fonts/Inter-SemiBoldItalic.ttf
	interSemiboldItalic []byte
)

var interFaces = builtins{
	name:  "Inter",
	fonts: func() [4][]byte { return [4][]byte{interRegular, interSemibold, interItalic, interSemiboldItalic} },
}

// Inter returns Inter, the face gunim sets text in, at its regular weight or semibold, upright or italic. Each style
// is read the first time it is asked for.
func Inter(semibold, italic bool) *Face { return interFaces.get(semibold, italic) }

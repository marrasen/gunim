package text

import (
	_ "embed"
)

// Inter 4.1, at weights 400, 500 and 600, upright and italic, by The Inter Project Authors, under the SIL Open Font
// License 1.1 in fonts/LICENSE-Inter.txt.
var (
	//go:embed fonts/Inter-Regular.ttf
	interRegular []byte
	//go:embed fonts/Inter-Italic.ttf
	interItalic []byte
	//go:embed fonts/Inter-Medium.ttf
	interMedium []byte
	//go:embed fonts/Inter-MediumItalic.ttf
	interMediumItalic []byte
	//go:embed fonts/Inter-SemiBold.ttf
	interSemibold []byte
	//go:embed fonts/Inter-SemiBoldItalic.ttf
	interSemiboldItalic []byte
)

// Each weight is a family of its own, upright in its first slot and italic in its third, so a program links the files
// of the weights it names and no others.
var (
	interRegularFaces = builtins{
		name:  "Inter Regular",
		fonts: func() [4][]byte { return [4][]byte{interRegular, nil, interItalic} },
	}
	interMediumFaces = builtins{
		name:  "Inter Medium",
		fonts: func() [4][]byte { return [4][]byte{interMedium, nil, interMediumItalic} },
	}
	interSemiboldFaces = builtins{
		name:  "Inter SemiBold",
		fonts: func() [4][]byte { return [4][]byte{interSemibold, nil, interSemiboldItalic} },
	}
)

// A Weight is one of the weights of Inter built into gunim: [Regular], [Medium] or [SemiBold]. The zero Weight is
// Regular.
type Weight struct {
	number int
	faces  *builtins
}

// Inter's built-in weights. Regular (400) is for body text, Medium (500) for labels, buttons and chosen items, and
// SemiBold (600) for headings and strong text. Their numbers are those of CSS's font-weight.
var (
	Regular  = Weight{400, &interRegularFaces}
	Medium   = Weight{500, &interMediumFaces}
	SemiBold = Weight{600, &interSemiboldFaces}
)

// Number returns w on CSS's font-weight scale: 400, 500 or 600.
func (w Weight) Number() int {
	if w.faces == nil {
		return Regular.number
	}
	return w.number
}

// Inter returns Inter, the face gunim sets text in, at weight w, upright or italic. Each style is read the first time
// it is asked for, and a program carries only the files of the weights it names.
//
//	label := text.Inter(text.Medium, false)
func Inter(w Weight, italic bool) *Face {
	if w.faces == nil {
		w = Regular
	}
	return w.faces.get(false, italic)
}

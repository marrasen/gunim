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

// Each file is a family of its own, in the slot of its slant, so a program links the files of the faces it names
// and no others.
var (
	interRegularFaces        = builtins{name: "Inter Regular", fonts: func() [4][]byte { return [4][]byte{interRegular} }}
	interItalicFaces         = builtins{name: "Inter Italic", fonts: func() [4][]byte { return [4][]byte{2: interItalic} }}
	interMediumFaces         = builtins{name: "Inter Medium", fonts: func() [4][]byte { return [4][]byte{interMedium} }}
	interMediumItalicFaces   = builtins{name: "Inter Medium Italic", fonts: func() [4][]byte { return [4][]byte{2: interMediumItalic} }}
	interSemiboldFaces       = builtins{name: "Inter SemiBold", fonts: func() [4][]byte { return [4][]byte{interSemibold} }}
	interSemiboldItalicFaces = builtins{name: "Inter SemiBold Italic", fonts: func() [4][]byte { return [4][]byte{2: interSemiboldItalic} }}
)

// A Weight is one of the weights of Inter built into gunim. The zero Weight is Regular.
type Weight uint8

// Inter's built-in weights. Regular (400) is for body text, Medium (500) for labels, buttons and chosen items, and
// SemiBold (600) for headings and strong text.
const (
	Regular Weight = iota
	Medium
	SemiBold
)

// Number returns w on CSS's font-weight scale: 400, 500 or 600.
func (w Weight) Number() int {
	switch w {
	case Medium:
		return 500
	case SemiBold:
		return 600
	case Regular:
	}
	return 400
}

// Inter returns Inter, the face gunim sets text in, at weight w, upright or italic. Each style is read the first time
// it is asked for. Inter names all six files, so a program that calls it carries all six; one that calls only the
// functions of single faces, such as [InterMedium], carries only those.
//
//	label := text.Inter(text.Medium, false)
func Inter(w Weight, italic bool) *Face {
	switch {
	case w == Medium && italic:
		return InterMediumItalic()
	case w == Medium:
		return InterMedium()
	case w == SemiBold && italic:
		return InterSemiBoldItalic()
	case w == SemiBold:
		return InterSemiBold()
	case italic:
		return InterItalic()
	}
	return InterRegular()
}

// InterRegular returns Inter at weight 400, upright: [Inter](Regular, false), and the only file it links.
func InterRegular() *Face { return interRegularFaces.get(false, false) }

// InterItalic returns Inter at weight 400, italic: [Inter](Regular, true), and the only file it links.
func InterItalic() *Face { return interItalicFaces.get(false, true) }

// InterMedium returns Inter at weight 500, upright: [Inter](Medium, false), and the only file it links.
func InterMedium() *Face { return interMediumFaces.get(false, false) }

// InterMediumItalic returns Inter at weight 500, italic: [Inter](Medium, true), and the only file it links.
func InterMediumItalic() *Face { return interMediumItalicFaces.get(false, true) }

// InterSemiBold returns Inter at weight 600, upright: [Inter](SemiBold, false), and the only file it links.
func InterSemiBold() *Face { return interSemiboldFaces.get(false, false) }

// InterSemiBoldItalic returns Inter at weight 600, italic: [Inter](SemiBold, true), and the only file it links.
func InterSemiBoldItalic() *Face { return interSemiboldItalicFaces.get(false, true) }

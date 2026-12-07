package text

// Parsed says whether Inter at weight w, upright or italic, has been parsed yet.
func Parsed(w Weight, italic bool) bool {
	b := map[Weight]*builtins{Regular: &interRegularFaces, Medium: &interMediumFaces, SemiBold: &interSemiboldFaces}[w]
	i := 0
	if italic {
		b = map[Weight]*builtins{Regular: &interItalicFaces, Medium: &interMediumItalicFaces,
			SemiBold: &interSemiboldItalicFaces}[w]
		i = 2
	}
	return b.faces[i] != nil
}

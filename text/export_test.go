package text

// Parsed says whether Inter at weight w, upright or italic, has been parsed yet.
func Parsed(w Weight, italic bool) bool {
	i := 0
	if italic {
		i = 2
	}
	return w.faces.faces[i] != nil
}

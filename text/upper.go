package text

import (
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// upper maps text to capitals by Unicode's rules for no language in
// particular, as CSS's text-transform: uppercase does in an untagged page.
var upper = cases.Upper(language.Und)

// Upper returns s in capitals, for a small heading set in upper case as
// CSS's text-transform: uppercase sets it. It follows Unicode's rules for
// no language in particular: i becomes I, never the Turkish İ, and ß
// becomes SS, so the result can hold more runes than s. Call it when the
// text changes, not on every frame: it makes a new string.
func Upper(s string) string { return upper.String(s) }

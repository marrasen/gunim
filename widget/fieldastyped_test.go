package widget

import (
	"testing"

	"github.com/marrasen/gunim"
)

// An AsTyped field takes its text as it is typed, so a phone's keyboard corrects and offers nothing in it, as in a
// search field; any other field takes it as a keyboard likes, corrected and with words offered.
func TestAnAsTypedFieldTakesItsTextAsTyped(t *testing.T) {
	var raw gunim.RawTexter = &TextField{AsTyped: true}
	if !raw.RawText() {
		t.Fatal("an AsTyped field asks for its text corrected")
	}
	if (&TextField{}).RawText() {
		t.Fatal("a plain field asks for its text as typed")
	}
	// A type that embeds the field takes the text as the field does.
	type search struct{ TextField }
	if !(&search{TextField{AsTyped: true}}).RawText() {
		t.Fatal("an embedded AsTyped field asks for its text corrected")
	}
}

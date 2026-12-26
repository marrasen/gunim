package stabilizer

import (
	"strings"
	"testing"
)

// Every parameter says what it does in Help, in sentences that end with a full stop.
func TestEveryParameterHasHelp(t *testing.T) {
	for _, p := range Descriptor.Params {
		if !strings.HasSuffix(p.Help, ".") {
			t.Errorf("%s (%d) has Help %q, want a sentence ending with a full stop", p.Name, p.ID, p.Help)
		}
	}
}

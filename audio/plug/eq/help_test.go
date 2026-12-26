package eq

import (
	"slices"
	"strings"
	"testing"

	"github.com/marrasen/gunim/audio/plug"
)

// Every parameter, and every band knob's, says what it does in Help, in sentences that end with a full stop.
func TestEveryParameterHasHelp(t *testing.T) {
	band := []plug.Param{freqParam, gainParam, qParam, slopeParam, thresholdParam, ratioParam, attackParam,
		releaseParam, rangeParam}
	for _, p := range slices.Concat(Descriptor.Params, band) {
		if !strings.HasSuffix(p.Help, ".") {
			t.Errorf("%s (%d) has Help %q, want a sentence ending with a full stop", p.Name, p.ID, p.Help)
		}
	}
}

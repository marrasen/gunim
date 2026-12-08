package plugui

import (
	"testing"

	"github.com/marrasen/gunim/gunimtest"
)

// Once the column of groups leaves, as a child that removes itself does, the field and the column of presets keep
// their places on every frame. Before the fix, the presets moved up a slot and were laid out as the groups.
func TestTheGroupsLeavingLeaveTheRestInPlace(t *testing.T) {
	b := NewPresetBrowser(newPresetHost())
	w := mountBrowser(t, b)
	gunimtest.KeepsPlaces(t, w, gunimtest.UI(t, w, "browser"), b.gs, b.field, b.ps)
}

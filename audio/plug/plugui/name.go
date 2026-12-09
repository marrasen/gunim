package plugui

import (
	"sync"

	"github.com/marrasen/gunim/audioui"
	"github.com/marrasen/gunim/text"
)

// A control's name fits under it, as WIDGETS.md asks of text. A name wider than the control less nameGap is set
// smaller, in steps of a quarter pixel, down to nameShrink less than its size; one wider still at that size is cut
// short with an ellipsis, and the control's tooltip says it whole. So two controls side by side keep their names at
// least nameGap apart.
const (
	nameGap    = 2
	nameShrink = 1.5
)

// fitted is a name fitted to its room: the size it is drawn at, its line at its full size, which it keeps, and the
// name cut short, nil while it fits.
type fitted struct {
	at, ascent, height float32
	cut                *text.Run
}

// run is the name s as drawn.
func (n fitted) run(s string) text.Run {
	if n.cut != nil {
		return *n.cut
	}
	return audioui.Shaped(s, n.at, false, false)
}

// top is where to draw the line of r, the name as drawn, for a name at its full size drawn at y: lower by as much as
// the smaller name's ascent is shorter, so the two share a baseline.
func (n fitted) top(r text.Run, y float32) float32 { return y + n.ascent - r.Ascent }

type nameKey struct {
	s          string
	size, room float32
}

// names holds the names fitted already, as [audioui.Shaped] holds runs, so a control keeps nothing of its own and
// a frame fits nothing again. It also keeps the size the shrinking found, and gives its run with no copy, where
// [text.Face.Fit]'s own cache copies the run on each call. Every window paints on a goroutine of its own, so a lock guards it.
var (
	namesMu   sync.Mutex
	names     = map[nameKey]fitted{}
	namesFrom text.Stamp
)

// fitName fits s, set at size, under a control w wide.
func fitName(s string, size, w float32) fitted {
	k := nameKey{s, size, max(w-nameGap, 0)}
	namesMu.Lock()
	if namesFrom.Moved() {
		clear(names)
	}
	n, ok := names[k]
	namesMu.Unlock()
	if ok {
		return n
	}
	n = fit(k)
	namesMu.Lock()
	if len(names) > 4000 {
		clear(names)
	}
	names[k] = n
	namesMu.Unlock()
	return n
}

// fit fits k's name to its room.
func fit(k nameKey) fitted {
	full := audioui.Shaped(k.s, k.size, false, false)
	n := fitted{at: k.size, ascent: full.Ascent, height: full.Height()}
	if full.Advance <= k.room {
		return n
	}
	floor := k.size - nameShrink
	// Text grows about in step with its size, so start near the size that fits and step down from there.
	for at := min(k.size-0.25, float32(int(k.size*k.room/full.Advance*4))/4); at >= floor; at -= 0.25 {
		if audioui.Shaped(k.s, at, false, false).Advance <= k.room {
			n.at = at
			return n
		}
	}
	// The face audioui.Shaped sets a name in.
	cut := text.InterRegular().Fit(k.s, floor, k.room)
	n.at, n.cut = floor, &cut
	return n
}

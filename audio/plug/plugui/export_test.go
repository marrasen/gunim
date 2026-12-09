package plugui

import "github.com/marrasen/gunim"

// DrawnName is the name n draws under it, as laid out: the name, how wide it is drawn, the room it has, and whether
// it is cut short. ok is false for a node that draws no such name.
func DrawnName(n gunim.Node) (s string, w, room float32, cut, ok bool) {
	var size, width float32
	switch n := n.(type) {
	case *Knob:
		s, size, width = n.p.Name, 10.5, KnobW
		if n.Compact {
			size, width = 9.5, CompactW
		}
	case *TrimPot:
		return DrawnName(n.Knob)
	case *Selector:
		s, size, width = n.Title, selectorText, n.size.W
	case *ActionDial:
		s, size, width = n.Title, dialText, n.size.W
	default:
		return "", 0, 0, false, false
	}
	f := fitName(s, size, width)
	return s, f.run(s).Advance, max(width-nameGap, 0), f.cut != nil, true
}

// KnobTooltip is what k's tooltip says.
func KnobTooltip(k *Knob) string { return k.tooltip() }

package gunim

import (
	"fmt"
	"log"
	"os"
)

// unlaidDebug is set by GUNIM_DEBUG_UNLAID=1, which logs each node a
// parent paints that was never laid out, once a node: the engine paints
// nothing of one (see [Child.Paint]), so a part a widget lays out a
// layout late shows a frame late, and one it never lays out never shows.
var unlaidDebug = os.Getenv("GUNIM_DEBUG_UNLAID") == "1"

// logUnlaid logs s, a node painted that was never laid out, the first time
// it is.
func (u *UI) logUnlaid(s *state) {
	if u.unlaidLogged == nil {
		u.unlaidLogged = map[*state]bool{}
	}
	if u.unlaidLogged[s] {
		return
	}
	u.unlaidLogged[s] = true
	in := "no parent"
	if s.parent != nil {
		in = fmt.Sprintf("a %T", s.parent.node)
	}
	log.Printf("gunim: a %T in %s was painted before it was ever laid out, and shows nothing: "+
		"lay it out and place it in the layout that brings it", s.node, in)
}

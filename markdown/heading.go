package markdown

import (
	"net/url"
	"strconv"
	"strings"
	"unicode"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
)

// headingID returns what a link calls a heading with these words: lower case, without punctuation, and with a hyphen
// for each run of spaces and hyphens. GitLab makes one hyphen of a run and GitHub keeps them all, so a link's name is
// put through headingID too before the two are compared, and both kinds find their heading.
func headingID(words string) string {
	var b strings.Builder
	gap := false
	for _, r := range strings.ToLower(words) {
		switch {
		case r == '-' || unicode.IsSpace(r):
			gap = true
		case r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r):
			if gap && b.Len() > 0 {
				b.WriteByte('-')
			}
			gap = false
			b.WriteRune(r)
		}
	}
	return b.String()
}

// headingIDs returns the name of each heading in bs, in the order they are laid out. One whose words came before gets
// a number after its name, from 1.
func headingIDs(bs []block) []string {
	var out []string
	used := map[string]bool{}
	var walk func(bs []block)
	walk = func(bs []block) {
		for _, b := range bs {
			if b.kind == heading {
				var words strings.Builder
				for _, s := range b.spans {
					words.WriteString(s.text)
				}
				first := headingID(words.String())
				id := first
				for n := 1; used[id]; n++ {
					id = first + "-" + strconv.Itoa(n)
				}
				used[id] = true
				out = append(out, id)
			}
			walk(b.kids)
			for _, it := range b.items {
				walk(it.blocks)
			}
		}
	}
	walk(bs)
	return out
}

// findHeading returns which heading a link's name stands for, -1 for the top of the document, and whether there is one.
func (v *View) findHeading(id string) (int, bool) {
	if plain, err := url.PathUnescape(id); err == nil {
		id = plain
	}
	id = headingID(strings.TrimPrefix(id, "user-content-"))
	v.parse()
	for i, have := range v.headings {
		if have == id && id != "" {
			return i, true
		}
	}
	return -1, id == "" || id == "top"
}

// ShowHeading scrolls a heading to the top of the scroll views around the view, or as near as the end of the document
// lets it, and reports whether the document has it. id is the heading's name in a link, without the #: its words in
// lower case, with hyphens for the spaces and without punctuation, as GitHub and GitLab name them. An empty id is the
// top of the document. A text set just now is scrolled once it is laid out. A click on a link such as #install does
// this by itself.
func (v *View) ShowHeading(id string, u *gunim.UI) bool {
	at, ok := v.findHeading(id)
	if !ok {
		return false
	}
	v.goal, v.going = at, true
	if v.paras != nil && v.laidFor.parsed == v.parsed && v.drawn {
		v.reachGoal(u)
	} else if u != nil {
		u.Invalidate()
	}
	return true
}

// reachGoal scrolls to the heading asked for, which was laid out and drawn in the last frame.
func (v *View) reachGoal(u *gunim.UI) {
	if !v.going || u == nil {
		return
	}
	v.going = false
	var y float32
	if v.goal >= 0 && v.goal < len(v.tops) {
		y = v.tops[v.goal]
	}
	// As tall as the view less the room a scroll keeps around what it brings into view, so it ends at the top.
	const room = 8
	u.RevealRect(v, geom.Rc(0, y, 1, max(1, v.window-2*room)))
}

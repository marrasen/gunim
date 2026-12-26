package text

import (
	"math"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/go-text/typesetting/segmenter"
)

// Fit is s shaped at size as [Face.Shape] shapes it, and where that is wider than room, cut short to the characters
// that fit with "…" after them. It is for one line of text painted by hand, as a name on a lane or a chip: a
// [Style.MaxLines] does the same inside [Face.Layout].
//
// It cuts between graphemes, the characters a reader sees, so an accent, a flag or a family of emoji stays whole. It
// shapes the part it keeps again, so letters that join, as in Arabic, take their forms at the cut, and it drops the
// spaces before the "…". Where not even one character fits, it is the "…" alone, and where that is wider than room
// too, a run with no glyphs and the line's height.
//
// Fit keeps what it makes, as Shape does: the same string, face, size and room again shapes nothing. A new room
// finds the cut in a few steps, each through Shape's cache, so a label in a box that is resized shapes little.
func (f *Face) Fit(s string, size, room float32) Run { return f.FitStyle(s, Style{Size: size}, room) }

// FitStyle is [Face.Fit] with st's Size, Tracking and Features, as [Face.ShapeStyle] reads them.
func (f *Face) FitStyle(s string, st Style, room float32) Run {
	if !(room > 0) {
		room = 0
	}
	k := shapeKey(f, s, st)
	k.fit, k.width = true, math.Float32bits(room)
	if e := cache.get(k); e != nil {
		return e.run.clone()
	}
	// The run fit gives may be Shape's own, which this entry shares: neither ever changes.
	run := f.fitKept(s, st, room)
	cache.put(&cacheEntry{key: k, run: run, cost: entryOverhead + len(s) + runCost(&run)})
	return run.clone()
}

// fitKept is [Face.FitStyle] without its own cache, as a run the caller only reads. The runs it shapes on the way go
// through Shape's cache.
func (f *Face) fitKept(s string, st Style, room float32) Run {
	full := f.shapeKept(s, st)
	if full.Advance <= room {
		return full
	}
	ell := f.shapeKept("…", st)
	if ell.Advance > room {
		return f.emptyRun(st.Size)
	}
	cut := func(ends []graphemeEnd, n int) Run {
		if n == 0 {
			return ell
		}
		return f.shapeKept(strings.TrimRightFunc(s[:ends[n-1].byteAt], unicode.IsSpace)+"…", st)
	}
	fits := func(ends []graphemeEnd, n int) bool { return n == 0 || cut(ends, n).Advance <= room }
	// In text of one direction, where the carets run one way, the caret before a cut tells how wide the part before
	// it is. Only the graphemes up to a little past room need finding, and the cut is a step or two from that guess.
	if reach, ok := oneWay(full, room); ok {
		ends := graphemeEnds(s, reach)
		n := 0
		for n < len(ends) && abs(full.CaretX(full.Start+ends[n].runeAt)-full.CaretX(full.Start)) <= room-ell.Advance {
			n++
		}
		if fits(ends, n) {
			for n < len(ends) && fits(ends, n+1) {
				n++
			}
		} else {
			for n > 0 && !fits(ends, n) {
				n--
			}
		}
		return drawsNoEllipsis(cut(ends, n), s, ends, n)
	}
	// Elsewhere, search: a longer part is never narrower.
	ends := graphemeEnds(s, -1)
	lo, hi := 0, len(ends)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if fits(ends, mid) {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return drawsNoEllipsis(cut(ends, lo), s, ends, lo)
}

// drawsNoEllipsis returns a copy of run, the first n graphemes of s with "…" after them, whose "…" draws no rune of s,
// so [Run.Draws] and [Run.PaintMarked] leave it be, as they leave the ellipsis of a line limit.
func drawsNoEllipsis(run Run, s string, ends []graphemeEnd, n int) Run {
	at := 0
	if n > 0 {
		at = utf8.RuneCountInString(strings.TrimRightFunc(s[:ends[n-1].byteAt], unicode.IsSpace))
	}
	run = run.clone()
	for i, c := range run.owners {
		if int(c.at) == at {
			run.owners[i] = cluster{at: -1}
		}
	}
	return run
}

// reachSlack is how many runes past room [Face.Fit] looks for the ends of graphemes, for the marks and joiners at the
// end of the last one that fits, and for kerning that makes a cut narrower than its caret says.
const reachSlack = 16

// oneWay reports whether full's carets run one way from its start to where they pass room, and how many runes
// graphemeEnds must read to find every cut that may fit.
func oneWay(full Run, room float32) (reach int, ok bool) {
	if len(full.carets) == 0 {
		return 0, false
	}
	n := full.End - full.Start
	start := full.CaretX(full.Start)
	dir, last := float32(0), start
	for i := 1; i <= n; i++ {
		x := full.CaretX(full.Start + i)
		switch d := x - last; {
		case d == 0:
		case dir == 0:
			dir = d
		case (d > 0) != (dir > 0):
			return 0, false
		}
		last = x
		if abs(x-start) > room {
			return min(i+reachSlack, n), true
		}
	}
	return n, true
}

// graphemeEnd is where a grapheme ends in a string: its rune and its byte offsets.
type graphemeEnd struct{ runeAt, byteAt int }

// graphemeEnds returns the ends of the graphemes of s but the last, from the first reach runes of s, or all of it
// where reach is below zero.
func graphemeEnds(s string, reach int) []graphemeEnd {
	// byteOf is where each rune starts in s, and s's length after the last. Ranging over s keeps it right where s
	// holds bytes that are not UTF-8, which []rune makes into a rune of three bytes.
	runes := make([]rune, 0, len(s))
	byteOf := make([]int, 0, len(s)+1)
	for i, r := range s {
		runes = append(runes, r)
		byteOf = append(byteOf, i)
	}
	byteOf = append(byteOf, len(s))
	whole := len(runes)
	if reach >= 0 && reach < whole {
		runes = runes[:reach]
	}
	var out []graphemeEnd
	if simple(runes) {
		for at := 1; at < len(runes); at++ {
			out = append(out, graphemeEnd{runeAt: at, byteAt: byteOf[at]})
		}
		return out
	}
	var seg segmenter.Segmenter
	seg.Init(runes)
	for it := seg.GraphemeIterator(); it.Next(); {
		g := it.Grapheme()
		// go-text's segmenter breaks after a joiner in the second of two emoji sequences in a row, as in two families,
		// where Unicode keeps the sequence whole (rule GB11).
		if at := g.Offset + len(g.Text); at < len(runes) && runes[at-1] != '\u200d' {
			out = append(out, graphemeEnd{runeAt: at, byteAt: byteOf[at]})
		}
	}
	return out
}

// simple reports whether every rune of runes is a grapheme of its own, as in text of Latin letters with no
// combining marks, so they need no segmenter, which costs most of a new cut.
func simple(runes []rune) bool {
	for _, r := range runes {
		// U+0300 starts the combining marks. A carriage return joins the line feed after it.
		if r >= 0x300 || r == '\r' {
			return false
		}
	}
	return true
}

package widget

import (
	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
)

// lineSpan is what layLines works in: the part of the list to build rows for, from top to bottom in the list's
// space, the view's offset, the place of the row held still, or -1, and the list's width.
type lineSpan struct {
	top, bottom, offset float32
	held                int
	width               float32
}

// layLines builds, lays out and places the rows in columns, line by line, from the line at the top of sp to the one
// past its bottom, and returns the offset, moved by as much as lines above the view grew or shrank, so what is on
// screen stays still. Each row it lays out goes in keep.
func (l *VirtualList) layLines(sp lineSpan, keep map[Key]bool, children map[*row]gunim.Child, kids gunim.Children,
	f gunim.Frame, aside func(Key) float32) float32 {
	offset := sp.offset
	n := len(l.order)
	cellW := max((sp.width-l.ColumnGap*float32(l.cols-1))/float32(l.cols), 0)
	heldLine := -1
	if sp.held >= 0 && sp.held < len(l.lead) {
		heldLine = int(l.lead[sp.held])
	}
	i := min(l.tops.find(float64(max(sp.top, 0))), n)
	if i < n {
		i = int(l.lead[i])
	}
	y := float32(l.tops.sum(i))
	var line []*row
	for i < n && y <= sp.bottom {
		lead := i
		if int(l.lead[i]) != lead {
			// Past a line, as from a row leaving: on to the next.
			i++
			continue
		}
		line = line[:0]
		var lineH float32
		for ; i < n && int(l.lead[i]) == lead; i++ {
			k, c := l.order[i], l.col[i]
			if c == colGone {
				continue
			}
			r, built := l.live[k]
			if !built {
				r = newRow(k, l.build(k))
				r.bare = l.voice != listSpeaks
				// Rows in columns come at once.
				r.instant = true
				r.fade.Jump(1)
				r.slide.Jump(1)
				delete(l.animate, k)
				l.live[k] = r
				children[r] = kids.Build(r)
				l.builtRows = true
			}
			keep[k] = true
			r.at = i
			kid := children[r]
			r.presence = kid.Presence()
			r.inLine = true
			l.tell(r)
			r.x, r.w = 0, sp.width
			if c != colWide {
				// The cell's edges stand on whole pixels, so its rows draw sharp, as a TileGrid's tiles do.
				x := float32(c) * (cellW + l.ColumnGap)
				r.x = onPixels(x, f.Scale)
				r.w = onPixels(x+cellW, f.Scale) - r.x
			}
			// Measured first, as a row laid out at its own height would spring back toward it, and stand short of
			// its line's height, which clips what it draws at its foot.
			rowW := max(r.w-aside(k), 0)
			lineH = max(lineH, kid.Measure(gunim.Constraints{Min: geom.Sz(rowW, 0), Max: geom.Sz(rowW, 0)}).H)
			line = append(line, r)
		}
		for _, r := range line {
			// The rows of a line stand as tall as it, so what they draw at their feet, as a rule, lines up.
			w := max(r.w-aside(r.key), 0)
			lineH = max(lineH, children[r].Layout(gunim.Constraints{Min: geom.Sz(w, lineH), Max: geom.Sz(w, 0)}).H)
			l.heights[r.key] = r.inner
		}
		e := float32(0)
		if lineH > 0 {
			e = lineH + l.gap
		}
		if d := e - l.entry[lead]; d != 0 {
			// A line above the view that changed height moves the offset with it, so what is on screen stays still.
			// A line that ended at the view's top stays above it as it grows on, frame by frame, also where the
			// sums carry a rounding error.
			above := y < offset && y+l.entry[lead] <= offset+0.5 || lead < heldLine
			l.entry[lead] = e
			l.tops.add(lead, float64(d))
			if above {
				offset += d
				l.shift(d)
			}
		}
		for _, r := range line {
			r.y.Jump(y)
			children[r].Place(geom.Pt(r.x+aside(r.key), r.y.Value()-onPixels(offset, f.Scale)))
		}
		y += l.entry[lead]
	}
	return offset
}

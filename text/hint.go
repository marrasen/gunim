package text

import (
	"math"
	"slices"
	"sort"

	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/font/opentype"
)

// The light hinter follows FreeType's light autohinter, which Chrome
// and most Linux desktops use (fontconfig's "hintslight"). The
// functions and lines cited below are FreeType's
// src/autofit/aflatin.c at commit cee8c45a7. In light mode FreeType
// hints heights alone (af_latin_hints_init, lines 2672-2705), so
// widths and positions across stay as shaped, and it leaves stroke
// thicknesses as they scale (af_latin_compute_stem_width, line 3984).

// A zone is a height that the edges of many glyphs share, such as the
// baseline or the x-height, in font units: one of FreeType's blue
// zones. ref is the height of flat edges, and over the height round
// ones overshoot to. A top zone takes the tops of strokes, and the
// others their bottoms. The x-height zone sets the scale (see
// [blues.fitScale]).
type zone struct {
	ref, over    float32
	top, xHeight bool
}

// blues are a face's zones and the height its letters reach.
type blues struct {
	zones []zone
	// height is the em, or the tallest extent above or below the
	// baseline of the letters the zones came from, when that is more.
	height float32
}

// latinBlues are FreeType's Latin blue strings (src/autofit/afblue.dat,
// AF_BLUE_STRING_LATIN_* and AF_BLUE_STRINGSET_LATN), in its order.
var latinBlues = [...]struct {
	letters      string
	top, xHeight bool
}{
	{"THEZOCQS", true, false},
	{"HEZLOCUS", false, false},
	{"fijkdbh", true, false},
	{"uvxzoesc", true, true},
	{"nrxzoesc", false, false},
	{"pqgjy", false, false},
}

// bluesLocked returns f's zones, measuring them from its Latin letters
// on first use, as af_latin_metrics_init_blues does (lines 311-985): a
// zone's reference is the median top, or bottom, of its flat letters,
// and its overshoot that of its round ones (lines 911-955). A face with
// none of the letters has no zones. It runs with mu held.
func (f *Face) bluesLocked() blues {
	if f.bluesSet {
		return f.blues
	}
	f.bluesSet = true
	f.blues.height = f.upem
	for _, bs := range latinBlues {
		var flats, rounds []float32
		for _, r := range bs.letters {
			gid, ok := f.face.NominalGlyph(r)
			if !ok {
				continue
			}
			o, ok := f.face.GlyphDataOutline(gid)
			if !ok {
				continue
			}
			y, round, lo, hi, ok := extremum(contoursOf(o), bs.top, f.upem)
			if !ok {
				continue
			}
			f.blues.height = max(f.blues.height, hi, -lo)
			if round {
				rounds = append(rounds, y)
			} else {
				flats = append(flats, y)
			}
		}
		if len(flats) == 0 && len(rounds) == 0 {
			continue
		}
		// The median of each, from the sorted lists.
		slices.Sort(flats)
		slices.Sort(rounds)
		z := zone{top: bs.top, xHeight: bs.xHeight}
		switch {
		case len(flats) == 0:
			z.ref, z.over = rounds[len(rounds)/2], rounds[len(rounds)/2]
		case len(rounds) == 0:
			z.ref, z.over = flats[len(flats)/2], flats[len(flats)/2]
		default:
			z.ref, z.over = flats[len(flats)/2], rounds[len(rounds)/2]
		}
		// An overshoot on the wrong side of the reference takes the
		// mean of both.
		if z.over != z.ref && z.top != (z.over > z.ref) {
			z.ref = (z.ref + z.over) / 2
			z.over = z.ref
		}
		f.blues.zones = append(f.blues.zones, z)
	}
	return f.blues
}

// extremum returns the top of a glyph's outline, or the bottom, and
// whether the stretch of outline there is round, the way
// af_latin_metrics_init_blues finds them (lines 520-860): the stretch
// runs on while the outline stays level, and it is flat when its
// on-curve points span more than a fourteenth of the em, and round
// when it starts or ends at a control point. lo and hi are the
// outline's lowest and highest points.
func extremum(contours [][]outlinePoint, top bool, upem float32) (y float32, round bool, lo, hi float32, ok bool) {
	lo, hi = float32(math.Inf(1)), float32(math.Inf(-1))
	bc, bp := -1, -1
	for ci, c := range contours {
		// A contour of one point is never drawn.
		if len(c) < 2 {
			continue
		}
		for pi, p := range c {
			lo, hi = min(lo, p.y), max(hi, p.y)
			if bc < 0 || top && p.y > contours[bc][bp].y || !top && p.y < contours[bc][bp].y {
				bc, bp = ci, pi
			}
		}
	}
	if bc < 0 {
		return 0, false, 0, 0, false
	}
	c, best := contours[bc], contours[bc][bp]
	n := len(c)
	first, last := bp, bp
	onFirst, onLast := -1, -1
	if best.on {
		onFirst, onLast = bp, bp
	}
	// level says the outline still runs along the extremum: within
	// five units of its height, or at a slope under about 2.9 degrees.
	level := func(p outlinePoint) bool {
		d := abs(p.y - best.y)
		return d <= 5 || abs(p.x-best.x) > 20*d
	}
	for i, k := (bp-1+n)%n, 1; k < n && level(c[i]); i, k = (i-1+n)%n, k+1 {
		first = i
		if c[i].on {
			onFirst = i
			if onLast < 0 {
				onLast = i
			}
		}
	}
	for i, k := (bp+1)%n, 1; k < n && level(c[i]); i, k = (i+1)%n, k+1 {
		last = i
		if c[i].on {
			onLast = i
			if onFirst < 0 {
				onFirst = i
			}
		}
	}
	if onFirst >= 0 && onLast >= 0 && abs(c[onLast].x-c[onFirst].x) > upem/14 {
		return best.y, false, lo, hi, true
	}
	return best.y, !c[first].on || !c[last].on, lo, hi, true
}

// fitScale returns the vertical scale that puts the x-height's
// overshoot on a whole pixel, as af_latin_metrics_scale_dim does
// (lines 1207-1305, the rounding at line 1246): the
// overshoot rounds up from 0.375 of a pixel, and down below it, and
// every height scales with it. The change stays under two pixels at
// the font's tallest height, or the scale stays as it was. FreeType
// counts in 64ths of a pixel, and so does this, since a size can land
// right on the threshold: Inter's at 26 pixels is 14.375.
func (b blues) fitScale(scale float32) float32 {
	for _, z := range b.zones {
		if !z.xHeight {
			continue
		}
		scaled := px64(z.over * scale)
		fitted := (scaled + 40) &^ 63
		if scaled <= 0 || fitted == scaled {
			return scale
		}
		fit := scale * float32(fitted) / float32(scaled)
		if d := b.height * (fit - scale); -2 < d && d < 2 {
			return fit
		}
		return scale
	}
	return scale
}

// px64 returns v in 64ths of a pixel, rounded, as FT_MulFix leaves a
// scaled height.
func px64(v float32) int64 { return int64(math.Floor(float64(v)*64 + 0.5)) }

// A zoneFit is where a zone's heights land on the grid, in device
// pixels: the reference on the nearest pixel and the overshoot zero,
// half a pixel or a pixel beyond it. Only a zone less than 3/4 of a
// pixel tall takes edges.
type zoneFit struct {
	ref, over float32
	active    bool
}

// fitZone places z at scale, as the end of af_latin_metrics_scale_dim
// does (lines 1365-1436).
func fitZone(z zone, scale float32) zoneFit {
	dist := px64((z.ref - z.over) * scale)
	if dist > 48 || dist < -48 {
		return zoneFit{}
	}
	var d int64
	switch a := max(dist, -dist); {
	case a < 32:
	case a < 48:
		d = 32
	default:
		d = 64
	}
	if dist < 0 {
		d = -d
	}
	ref := (px64(z.ref*scale) + 32) &^ 63
	return zoneFit{ref: float32(ref) / 64, over: float32(ref-d) / 64, active: true}
}

// A hinter maps a glyph's heights in font units to heights in device
// pixels, y up, with its horizontal edges placed on the grid. ys are
// the edges it placed, in order, and ts where each went.
type hinter struct {
	ys, ts []float32
	scale  float32
}

// edge is a horizontal edge of a glyph: a flat stretch of outline, or
// the flat top or bottom of a curve, which is round. top says the ink
// is below it.
type edge struct {
	y, x0, x1  float32
	top, round bool
}

// newHinter finds o's horizontal edges and places them as
// af_latin_hint_edges does in light mode (lines 4223-4800): first
// edges in a zone, on the zone's place (from line 4253), then the other
// edges of strokes (from line 4347), then edges on their own (from line
// 4638). A stroke keeps its thickness, scaled. Between edges the
// outline stretches, as af_glyph_hints_align_strong_points does
// (src/autofit/afhints.c, line 1414).
func newHinter(o font.GlyphOutline, b blues, upem, scale float32) hinter {
	s := b.fitScale(scale)
	h := hinter{scale: s}
	edges := findEdges(contoursOf(o), upem)
	n := len(edges)
	if n == 0 {
		return h
	}
	fits := make([]zoneFit, len(b.zones))
	for i, z := range b.zones {
		fits[i] = fitZone(z, s)
	}

	// af_latin_hints_compute_blue_edges (lines 2529-2640): an edge
	// takes the nearest zone place within 1/40 em, and at most half a
	// pixel. A round edge beyond the reference may take the overshoot.
	blue := make([]float32, n)
	hasBlue := make([]bool, n)
	for i, e := range edges {
		best := min(upem/40*s, 0.5)
		for k, z := range b.zones {
			if !fits[k].active || z.top != e.top {
				continue
			}
			d := abs(e.y-z.ref) * s
			if d < best {
				best, blue[i], hasBlue[i] = d, fits[k].ref, true
			}
			if e.round && d != 0 && z.top == (e.y >= z.ref) {
				if d := abs(e.y-z.over) * s; d < best {
					best, blue[i], hasBlue[i] = d, fits[k].over, true
				}
			}
		}
	}

	// A stroke is a bottom edge and the nearest top edge above it that
	// overlaps it across.
	link := make([]int, n)
	for i := range link {
		link[i] = -1
	}
	maxStem := 0.15 * upem
	slack := 0.02 * upem
	for i, t := range edges {
		if !t.top {
			continue
		}
		bi := -1
		for j, e := range edges {
			if e.top || link[j] >= 0 || e.y >= t.y || t.y-e.y > maxStem || e.x0 > t.x1+slack || t.x0 > e.x1+slack {
				continue
			}
			if bi < 0 || e.y > edges[bi].y {
				bi = j
			}
		}
		if bi >= 0 {
			link[i], link[bi] = bi, i
		}
	}

	opos := make([]float32, n)
	for i, e := range edges {
		opos[i] = e.y * s
	}
	// An edge not yet placed is where the scale put it.
	pos := slices.Clone(opos)
	done := make([]bool, n)
	var order []int
	place := func(i int, p float32) {
		pos[i] = p
		if !done[i] {
			order = append(order, i)
		}
		done[i] = true
	}
	// linked places edge i its stroke's scaled thickness from edge b.
	linked := func(b, i int) { place(i, pos[b]+opos[i]-opos[b]) }
	anchor := -1

	// Edges in a zone, and the other edge of their stroke.
	for i := range edges {
		if done[i] {
			continue
		}
		e1, e2 := i, link[i]
		switch {
		case hasBlue[i]:
		case e2 >= 0 && hasBlue[e2]:
			e1, e2 = e2, i
		default:
			continue
		}
		place(e1, blue[e1])
		if e2 >= 0 && !hasBlue[e2] {
			linked(e1, e2)
		}
		if anchor < 0 {
			anchor = i
		}
	}

	// centre places a stroke under 1.5 pixels thick: its middle goes
	// to the half pixel nearest its own, or, over a pixel thick, just
	// off it, so one edge comes near a pixel.
	centre := func(i, j int, org, l float32) {
		u, d := float32(0.5), float32(0.5)
		if l > 1 {
			u, d = 38.0/64, 26.0/64
		}
		c := roundPx(org)
		if abs(org-(c-u)) < abs(org-(c+d)) {
			c -= u
		} else {
			c += d
		}
		place(i, c-l/2)
		place(j, c+l/2)
	}

	// The other strokes, in order up the glyph.
	for i := range edges {
		j := link[i]
		if done[i] || j < 0 {
			continue
		}
		l := opos[j] - opos[i]
		switch {
		case hasBlue[j]:
			linked(j, i)
			continue
		case anchor < 0:
			if l < 1.5 {
				centre(i, j, opos[i]+l/2, l)
			} else {
				place(i, roundPx(opos[i]))
				linked(i, j)
			}
			anchor = i
			continue
		case done[j]:
			place(i, pos[j]-l)
		case l < 1.5:
			centre(i, j, pos[anchor]+opos[i]-opos[anchor]+l/2, l)
		default:
			// One edge on a pixel: the one that keeps the stroke's
			// middle nearer where it was.
			org := pos[anchor] + opos[i] - opos[anchor]
			p1, p2 := roundPx(org), roundPx(org+l)-l
			if abs(p1-org) < abs(p2-org) {
				place(i, p1)
			} else {
				place(i, p2)
			}
			place(j, pos[i]+l)
		}
		// A stroke that would sink below the edge under it moves up to
		// it, unless that would all but close the stroke.
		if i > 0 && pos[i] < pos[i-1] && abs(pos[j]-pos[i-1]) > 0.25 {
			pos[i] = pos[i-1]
		}
	}

	// Edges on their own: between placed edges in proportion, or half
	// pixels from the anchor.
	for i := range edges {
		if done[i] {
			continue
		}
		if anchor < 0 {
			place(i, roundPx(opos[i]))
			anchor = i
			continue
		}
		lo, hi := i-1, i+1
		for lo >= 0 && !done[lo] {
			lo--
		}
		for hi < n && !done[hi] {
			hi++
		}
		switch {
		case lo >= 0 && hi < n && opos[hi] == opos[lo]:
			place(i, pos[lo])
		case lo >= 0 && hi < n:
			place(i, pos[lo]+(opos[i]-opos[lo])*(pos[hi]-pos[lo])/(opos[hi]-opos[lo]))
		default:
			place(i, pos[anchor]+float32(math.Floor(float64(2*(opos[i]-opos[anchor]))+0.5))/2)
		}
	}

	for _, i := range order {
		h.add(edges[i].y, pos[i])
	}
	return h
}

// roundPx rounds v to the nearest pixel, halves up, as FT_PIX_ROUND.
func roundPx(v float32) float32 { return float32(math.Floor(float64(v) + 0.5)) }

// add places the edge at y on t, unless that would cross an edge
// already placed.
func (h *hinter) add(y, t float32) {
	i := sort.Search(len(h.ys), func(i int) bool { return h.ys[i] >= y })
	if i < len(h.ys) && h.ys[i] == y {
		return
	}
	if i > 0 && t < h.ts[i-1] || i < len(h.ys) && t > h.ts[i] {
		return
	}
	h.ys = slices.Insert(h.ys, i, y)
	h.ts = slices.Insert(h.ts, i, t)
}

// mapY returns where height y, in font units, lands in device pixels:
// on its edge's place, in proportion between two placed edges, and
// moved with the nearest one beyond them.
func (h *hinter) mapY(y float32) float32 {
	n := len(h.ys)
	if n == 0 {
		return y * h.scale
	}
	i := sort.Search(n, func(i int) bool { return h.ys[i] >= y })
	switch i {
	case 0:
		return h.ts[0] + (y-h.ys[0])*h.scale
	case n:
		return h.ts[n-1] + (y-h.ys[n-1])*h.scale
	}
	y0, y1, t0, t1 := h.ys[i-1], h.ys[i], h.ts[i-1], h.ts[i]
	return t0 + (y-y0)*(t1-t0)/(y1-y0)
}

// outlinePoint is a point of a contour, on the curve or a control point.
type outlinePoint struct {
	x, y float32
	on   bool
}

// contoursOf returns o's contours as lists of points, each without
// the point that closes it.
func contoursOf(o font.GlyphOutline) [][]outlinePoint {
	var contours [][]outlinePoint
	for _, seg := range o.Segments {
		a := seg.Args
		if seg.Op == opentype.SegmentOpMoveTo || len(contours) == 0 {
			contours = append(contours, nil)
		}
		c := &contours[len(contours)-1]
		switch seg.Op {
		case opentype.SegmentOpMoveTo, opentype.SegmentOpLineTo:
			*c = append(*c, outlinePoint{a[0].X, a[0].Y, true})
		case opentype.SegmentOpQuadTo:
			*c = append(*c, outlinePoint{a[0].X, a[0].Y, false}, outlinePoint{a[1].X, a[1].Y, true})
		case opentype.SegmentOpCubeTo:
			*c = append(*c, outlinePoint{a[0].X, a[0].Y, false}, outlinePoint{a[1].X, a[1].Y, false},
				outlinePoint{a[2].X, a[2].Y, true})
		}
	}
	for i, c := range contours {
		if n := len(c); n > 1 && c[0] == c[n-1] {
			contours[i] = c[:n-1]
		}
	}
	return contours
}

// findEdges returns the horizontal edges of a glyph's contours, merged
// where two share a height and a side, from the bottom up.
func findEdges(contours [][]outlinePoint, upem float32) []edge {
	// The sign of the area says which way the outer contours run, and
	// so which side of an edge the ink is on.
	var area float32
	for _, c := range contours {
		for j, p := range c {
			q := c[(j+1)%len(c)]
			area += p.x*q.y - q.x*p.y
		}
	}
	clockwise := area < 0

	flat := func(dx, dy float32) bool { return abs(dy) <= 0.07*abs(dx) }
	minLen := 0.01 * upem
	var edges []edge
	for _, c := range contours {
		n := len(c)
		for i, p := range c {
			if !p.on {
				continue
			}
			next := c[(i+1)%n]
			if dx := next.x - p.x; next.on && abs(dx) > minLen && flat(dx, next.y-p.y) {
				edges = append(edges, edge{
					y: (p.y + next.y) / 2, x0: min(p.x, next.x), x1: max(p.x, next.x), top: (dx > 0) == clockwise,
				})
			}
			// The top or bottom of a curve: the control points either
			// side sit level with it, one to the left and one to the
			// right.
			prev := c[(i-1+n)%n]
			if prev.on && next.on {
				continue
			}
			din, dout := p.x-prev.x, next.x-p.x
			if din*dout <= 0 || !flat(din, p.y-prev.y) || !flat(dout, next.y-p.y) {
				continue
			}
			edges = append(edges, edge{
				y: p.y, x0: min(prev.x, next.x), x1: max(prev.x, next.x), top: (dout > 0) == clockwise, round: true,
			})
		}
	}

	slices.SortFunc(edges, func(a, b edge) int {
		switch {
		case a.y < b.y:
			return -1
		case a.y > b.y:
			return 1
		}
		return 0
	})
	merged := edges[:0]
	for _, e := range edges {
		if k := len(merged) - 1; k >= 0 && merged[k].top == e.top && e.y-merged[k].y < 0.5 {
			merged[k].x0, merged[k].x1 = min(merged[k].x0, e.x0), max(merged[k].x1, e.x1)
			merged[k].round = merged[k].round && e.round
			continue
		}
		merged = append(merged, e)
	}
	return merged
}

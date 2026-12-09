package main

// specimens.go builds each sheet of html/ from the stock widget. Where the HTML shows a state the widget lacks, the
// sheet still puts the widget where the state would show, so the pair shows the gap.

import (
	"image/color"
	"math"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/theme"
	"github.com/marrasen/gunim/widget"
)

func specimens() []specimen {
	return []specimen{
		listSpecimen(), reorderSpecimen(), tableSpecimen(), dataGridSpecimen(), treeSpecimen(), tileSpecimen(),
		dropSpecimen(), histogramSpecimen(), progressSpecimen(), scrollSpecimen(), splitSpecimen(),
	}
}

// The top of a cell's body: the page's 20 px, the caption's 16 and the gap's 8.
const bodyTop = 44

// ---- List -----------------------------------------------------------------------------------------------------

type listItem struct {
	key   widget.Key
	icon  *icon.Icon
	meta  string
	ink   theme.Token[color.NRGBA]
	glyph theme.Token[color.NRGBA]
}

// listRow is a row as an app builds it: icon, title, and a count at the end, 10 px in. It lights its title under
// the pointer, and its title and icon while picked, as the list tells it.
type listRow struct {
	*widget.Box
	it    listItem
	title *widget.Label
	icon  *widget.Icon
}

func newListRow(it listItem, h, left float32) *listRow {
	r := &listRow{it: it, title: label(string(it.key), it.ink), icon: glyph(it.icon, 16, it.glyph)}
	r.Box = widget.NewBox(spread(10, r.icon, r.title, small(it.meta, inkQuiet)))
	r.Height = h
	r.Padding = pad(0, 10, 0, left)
	return r
}

// RowState implements [widget.RowStater].
func (r *listRow) RowState(s widget.RowState) {
	if r.it.ink.Key() == inkOff.Key() {
		return
	}
	r.title.Color, r.icon.Color = r.it.ink, r.it.glyph
	if s.Hot || s.Selected {
		r.title.Color = widget.Ink
	}
	if s.Selected {
		r.icon.Color = inkAccent
	}
}

// emptyNote is what an empty list or grid shows: an icon, a title and a line under it.
func emptyNote(i *icon.Icon, title, detail string) gunim.Node {
	t := weighted(label(title, widget.Ink), widget.BoldFont)
	d := small(detail, inkQuiet)
	c := widget.Column(glyph(i, 24, inkQuiet), t, d)
	c.Gap = theme.Fixed[float32](6)
	c.Cross = widget.CrossCenter
	return c
}

func listSpecimen() specimen {
	items := []listItem{
		{"Inbox", icon.Inbox, "12", inkSoft, inkQuiet},
		{"Drafts", icon.FileText, "3", inkSoft, inkQuiet},
		{"Projects", icon.Folder, "48", inkSoft, inkQuiet},
		{"Photos", icon.Image, "1,204", inkSoft, inkQuiet},
		{"Music", icon.Music, "310", inkSoft, inkQuiet},
		{"Videos", icon.Film, "27", inkSoft, inkQuiet},
		{"Archive", icon.Ban, "0", inkOff, inkOff},
	}
	l := widget.NewList()
	l.OnActivate = func(widget.Key, *gunim.UI) gunim.Intent { return nil }
	empty := widget.NewList()
	empty.SetEmpty(emptyNote(icon.Inbox, "No folders yet", "Folders you add show here."), nil)
	build := func() (gunim.Node, func(*gunim.UI)) {
		root := sheet(
			cell("Rest · hover · selected · focused · disabled", card(l, 300, 0, 4)),
			cell("Empty", card(empty, 280, 236, 4)),
		)
		return root, func(u *gunim.UI) {
			widget.Sync(l, u, items, func(it listItem) widget.Key { return it.key },
				func(it listItem) gunim.Node { return newListRow(it, 32, 10) }, nil)
			l.SetSelected("Projects", u)
		}
	}
	// Tab brings the keyboard to the list, on its first row, and Down moves it to Photos; the pointer rests on
	// Drafts.
	return specimen{name: "list", w: 640, h: 310, build: build, phases: []phase{{input: []input.Event{
		key(input.KeyTab), key(input.KeyDown), key(input.KeyDown), key(input.KeyDown), move(150, bodyTop+4+34+16),
	}}}}
}

// ---- Reorder --------------------------------------------------------------------------------------------------

func reorderSpecimen() specimen {
	type part struct{ key, meta string }
	parts := []part{{"Intro", "0:18"}, {"Verse", "0:42"}, {"Chorus", "0:36"}, {"Bridge", "0:24"}, {"Outro", "0:30"}}
	newList := func() *widget.List {
		l := widget.NewList()
		l.OnReorder = func([]widget.Key, *gunim.UI) gunim.Intent { return nil }
		return l
	}
	rest, moving := newList(), newList()
	fill := func(l *widget.List, u *gunim.UI) {
		widget.Sync(l, u, parts, func(p part) widget.Key { return widget.Key(p.key) }, func(p part) gunim.Node {
			return newListRow(listItem{widget.Key(p.key), icon.GripVertical, p.meta, widget.Ink, inkQuiet}, 36, 6)
		}, nil)
	}
	build := func() (gunim.Node, func(*gunim.UI)) {
		root := sheet(cell("Rest", card(rest, 300, 204, 4)), cell("Dragging", card(moving, 300, 204, 4)))
		return root, func(u *gunim.UI) { fill(rest, u); fill(moving, u) }
	}
	// The pointer picks up Verse in the second list and carries it 46 px down, past Chorus, and holds it there.
	x, y := float32(340+150), float32(bodyTop+4+38+18)
	return specimen{name: "reorder", w: 660, h: 280, build: build, phases: []phase{{input: []input.Event{
		down(x, y), move(x, y+6), move(x, y+20), move(x, y+34), move(x, y+46),
	}}}}
}

// ---- Table ----------------------------------------------------------------------------------------------------

type fileRow struct {
	name, kind, size, when string
	icon                   *icon.Icon
	dir, faint             bool
}

var files = []fileRow{
	{"assets", "Folder", "—", "Today 09:12", icon.Folder, true, false},
	{"docs", "Folder", "—", "Yesterday", icon.Folder, true, false},
	{"main.go", "Go source", "4.2 KB", "Today 10:40", icon.FileCode, false, false},
	{"cover.png", "PNG image", "812 KB", "2 Dec 2026", icon.FileImage, false, false},
	{"theme.ogg", "Ogg audio", "3.1 MB", "28 Nov 2026", icon.FileMusic, false, false},
	{"README.md", "Markdown", "2.7 KB", "14 Nov 2026", icon.FileText, false, false},
	{".gitignore", "Text", "96 B", "3 Oct 2026", icon.File, false, true},
	{"notes.txt", "Text", "1.1 KB", "1 Oct 2026", icon.FileText, false, false},
}

func tableSpecimen() specimen {
	t := widget.NewTable(
		widget.TableColumn{Title: "Name"},
		widget.TableColumn{Title: "Kind", Width: 96},
		widget.TableColumn{Title: "Size", Width: 72, End: true},
		widget.TableColumn{Title: "Modified", Width: 112},
	)
	byName := map[widget.Key]fileRow{}
	keys := make([]widget.Key, 0, len(files))
	for _, f := range files {
		byName[widget.Key(f.name)] = f
		keys = append(keys, widget.Key(f.name))
	}
	t.Row = func(k widget.Key) widget.TableRow {
		f := byName[k]
		ink := &inkQuiet
		if f.dir {
			ink = &inkAccent
		}
		return widget.TableRow{Cells: []string{f.name, f.kind, f.size, f.when}, Strong: f.dir, Faint: f.faint, Icon: f.icon, IconInk: ink}
	}
	empty := widget.NewTable(widget.TableColumn{Title: "Name"})
	empty.Row = func(widget.Key) widget.TableRow { return widget.TableRow{} }
	{
		title := weighted(label("This folder is empty", inkSoft), widget.MediumFont)
		hint := small("Drop files here to add them.", inkQuiet)
		f := widget.Column(glyph(icon.FolderOpen, 24, inkQuiet), title, hint)
		f.Gap, f.Cross = theme.Fixed[float32](6), widget.CrossCenter
		empty.Empty = f
	}
	build := func() (gunim.Node, func(*gunim.UI)) {
		root := sheet(
			cell("Header · sorted · hover · selected · focused", card(t, 500, 276, 0)),
			cell("Empty", card(empty, 200, 276, 0)),
		)
		return root, func(u *gunim.UI) {
			t.SetKeys(keys, u)
			t.SetSorted(0, false)
			t.SetMarked([]widget.Key{"cover.png", "theme.ogg"})
			t.SetCursor("theme.ogg", u)
			empty.SetKeys(nil, u)
			empty.SetSorted(0, false)
		}
	}
	// Tab brings the keyboard to the table; the pointer rests on docs.
	return specimen{name: "table", w: 760, h: 340, build: build, phases: []phase{{input: []input.Event{
		key(input.KeyTab), move(260, bodyTop+29+29+14),
	}}}}
}

// ---- DataGrid -------------------------------------------------------------------------------------------------

type logLine struct{ time, level, source, msg string }

var logLines = []logLine{
	{"10:42:07.118", "INFO", "render", "Frame took 6.1 ms, 2,140 quads"},
	{"10:42:07.093", "WARN", "audio", "Buffer ran low: 3.2 ms left"},
	{"10:42:06.990", "INFO", "net", "Peer anna joined the session"},
	{"10:42:06.871", "ERROR", "store", "Write failed: disk full (59 GB free needed)"},
	{"10:42:06.402", "INFO", "store", "Saved project in 140 ms"},
	{"10:42:05.977", "INFO", "render", "Theme switched to Dark"},
	{"10:42:05.310", "WARN", "input", "Key repeat rate is slower than the system's"},
	{"10:42:04.886", "INFO", "net", "Listening on port 7340"},
	{"10:42:04.051", "INFO", "app", "Started in 412 ms"},
	{"10:42:03.660", "INFO", "app", "gunim 0.9, Linux, 2 windows"},
}

func dataGridSpecimen() specimen {
	g := widget.NewDataGrid(
		widget.GridColumn{Title: "Time", Width: 118, Face: widget.MonoFont, Sort: -1},
		widget.GridColumn{Title: "Level", Width: 76},
		widget.GridColumn{Title: "Source", Width: 104},
		widget.GridColumn{Title: "Message"},
	)
	g.Multi = true
	g.Row = func(i int) (widget.GridRow, bool) {
		l := logLines[i%len(logLines)]
		chip := widget.GridSpan{Text: l.level, Face: widget.BoldFont, Ink: inkSoft, Fill: chipInfo}
		switch l.level {
		case "WARN":
			chip.Ink, chip.Fill = inkAmber, chipWarn
		case "ERROR":
			chip.Ink, chip.Fill = inkRed, chipErr
		}
		r := widget.GridRow{Cells: [][]widget.GridSpan{
			{{Text: l.time, Ink: inkSoft}}, {chip}, {{Text: l.source, Ink: inkSoft}}, {{Text: l.msg}},
		}}
		if i%2 == 1 {
			r.Tint = zebra
		}
		return r, true
	}
	build := func() (gunim.Node, func(*gunim.UI)) {
		root := sheet(cell("Header · sorted · zebra · hover · multi-selected · focused", card(g, 720, 296, 0)))
		return root, func(u *gunim.UI) {
			g.SetRows(22, u)
			g.SetSelectedRows([][2]int{{3, 5}}, 4, u)
		}
	}
	return specimen{name: "datagrid", w: 760, h: 360, build: build, phases: []phase{{input: []input.Event{
		key(input.KeyTab), move(400, bodyTop+32+2*26+13),
	}}}}
}

// ---- Tree -----------------------------------------------------------------------------------------------------

func treeSpecimen() specimen {
	mk := func(name string, depth int, branch, open bool, ic *icon.Icon, detail string) widget.TreeItem {
		it := widget.TreeItem{Text: name, Depth: depth, Branch: branch, Open: open, Detail: detail}
		if !branch {
			it.Icon, it.IconInk = ic, &inkQuiet
		}
		return it
	}
	code := []widget.TreeItem{
		mk("gunim", 0, true, true, nil, "8 items"),
		mk("docs", 1, true, false, nil, ""),
		mk("widget", 1, true, true, nil, "4 items"),
		mk("list.go", 2, false, false, icon.FileCode, "22 KB"),
		mk("tree.go", 2, false, false, icon.FileCode, "14 KB"),
		mk("table.go", 2, false, false, icon.FileCode, "25 KB"),
		mk("WIDGETS.md", 2, false, false, icon.FileText, "18 KB"),
		mk("README.md", 1, false, false, icon.FileText, "6 KB"),
		mk("kakel", 0, true, false, nil, ""),
	}
	music := []widget.TreeItem{
		mk("Music", 0, true, true, nil, "3 items"),
		mk("theme.ogg", 1, false, false, icon.FileMusic, "3.1 MB"),
		mk("battle.ogg", 1, false, false, icon.FileMusic, "4.8 MB"),
		mk("menu.ogg", 1, false, false, icon.FileMusic, "1.2 MB"),
		mk("Pictures", 0, true, false, nil, ""),
		mk("Videos", 0, true, false, nil, ""),
	}
	newTree := func(items []widget.TreeItem) (*widget.Tree, []widget.Key) {
		t := widget.NewTree()
		byKey := map[widget.Key]widget.TreeItem{}
		keys := make([]widget.Key, 0, len(items))
		for _, it := range items {
			k := widget.Key(it.Text)
			byKey[k] = it
			keys = append(keys, k)
		}
		t.Item = func(k widget.Key) widget.TreeItem { return byKey[k] }
		return t, keys
	}
	a, aKeys := newTree(code)
	b, bKeys := newTree(music)
	build := func() (gunim.Node, func(*gunim.UI)) {
		root := sheet(
			cell("Expanded · hover · selected · focused", card(a, 320, 296, 4)),
			cell("Selected, unfocused", card(b, 320, 296, 4)),
		)
		return root, func(u *gunim.UI) {
			a.SetKeys(aKeys, u)
			a.SetCursor("tree.go", u)
			b.SetKeys(bKeys, u)
			b.SetCursor("battle.ogg", u)
		}
	}
	return specimen{name: "tree", w: 700, h: 360, build: build, phases: []phase{{input: []input.Event{
		key(input.KeyTab), move(150, bodyTop+4+2*28+14),
	}}}}
}

// ---- TileGrid -------------------------------------------------------------------------------------------------

func tileSpecimen() specimen {
	type tile struct {
		name     string
		top, end color.NRGBA
	}
	a := [2]color.NRGBA{hex("#3a5c8f"), hex("#1f2f4d")}
	b := [2]color.NRGBA{hex("#8f6a3a"), hex("#4d361f")}
	c := [2]color.NRGBA{hex("#3a8f6b"), hex("#1f4d3a")}
	d := [2]color.NRGBA{hex("#7a3a8f"), hex("#3d1f4d")}
	e := [2]color.NRGBA{hex("#8f3a4a"), hex("#4d1f27")}
	mk := func(n string, g [2]color.NRGBA) tile { return tile{n, g[0], g[1]} }
	tiles := []tile{
		mk("IMG_2041.jpg", a), mk("IMG_2042.jpg", b), mk("IMG_2043.jpg", c), mk("IMG_2044.jpg", d), mk("IMG_2045.jpg", e),
		mk("IMG_1988.jpg", c), mk("IMG_1989.jpg", a), mk("IMG_1990.jpg", e),
	}
	g := widget.NewTileGrid(geom.Sz(136, 120))
	g.Tile = func(i int) gunim.Node {
		t := tiles[i]
		thumb := widget.NewBox(nil)
		thumb.Fill, thumb.FillEnd, thumb.Radius = theme.Fixed(t.top), theme.Fixed(t.end), theme.Fixed[float32](6)
		thumb.Height = 84
		name := small(t.name, inkSoft)
		name.LineHeight = 18
		body := widget.NewBox(col(6, thumb, name))
		body.Padding = pad(6, 6, 6, 6)
		return &tileBody{Box: body, name: name}
	}
	// The ring and the check mark go round the picture, 6 px in.
	g.Picture = func(_ int, size geom.Size) (geom.Rect, float32) { return geom.Rc(6, 6, size.W-12, 84), 6 }
	g.Checks = true
	g.HeaderHeight = 32
	g.Header = func(group int) gunim.Node {
		title, count := "Today", "5 photos"
		if group == 1 {
			title, count = "Yesterday", "3 photos"
		}
		h := widget.NewBox(row(8, weighted(label(title, widget.Ink), widget.BoldFont), small(count, inkQuiet)))
		h.Padding = pad(0, 6, 0, 6)
		h.Align = widget.AtLeft
		return h
	}
	build := func() (gunim.Node, func(*gunim.UI)) {
		root := sheet(cell("Groups · rest · hover · selected · multi-selected · focused", widget.NewSized(g, 720, 316)))
		return root, func(u *gunim.UI) {
			g.SetLen(len(tiles), u)
			g.SetGroups([]int{0, 5}, u)
			g.SetSelected([][2]int{{2, 4}}, 3, u)
		}
	}
	return specimen{name: "tilegrid", w: 760, h: 380, build: build, phases: []phase{{input: []input.Event{
		key(input.KeyTab), move(20+144+68, bodyTop+32+60),
	}}}}
}

// tileBody is a tile as an app builds it, its caption lit while it is selected.
type tileBody struct {
	*widget.Box
	name *widget.Label
}

// RowState implements [widget.RowStater].
func (t *tileBody) RowState(s widget.RowState) {
	t.name.Color = inkSoft
	if s.Selected {
		t.name.Color = widget.Ink
	}
}

// ---- DropZone -------------------------------------------------------------------------------------------------

func dropSpecimen() specimen {
	zone := func(refuse bool) *widget.DropZone {
		up := glyph(icon.Upload, 16, inkSoft)
		ring := widget.NewBox(up)
		ring.Fill, ring.Radius, ring.Width, ring.Height, ring.Align = raised, theme.Fixed[float32](20), 40, 40, widget.AtCenter
		ringPad := widget.NewBox(ring)
		ringPad.Padding, ringPad.Align = pad(0, 0, 6, 0), widget.AtCenter
		title := weighted(label("Drop files to upload", widget.Ink), widget.MediumFont)
		detail := small("PNG, JPG or PDF, up to 20 MB", inkQuiet)
		f := widget.Column(ringPad, title, detail)
		f.Gap, f.Cross = theme.Fixed[float32](4), widget.CrossCenter
		body := widget.NewBox(f)
		body.Width, body.Height, body.Align = 226, 168, widget.AtCenter
		z := widget.NewDropZone(body)
		z.Outlined = true
		z.Spot = func(input.Drop, *gunim.UI) (widget.DropSpot, bool) {
			return widget.DropSpot{Key: refuse, Rect: geom.Rc(0, 0, 226, 168), Radius: 10, Refused: refuse}, true
		}
		// The child says what a drop would do: the ring lights, and a refused drop shows a ban and red words.
		z.OnOver = func(s widget.DropSpot, over bool, u *gunim.UI) gunim.Intent {
			switch {
			case !over:
				up.Icon, up.Color, ring.Fill, title.Color = icon.Upload, inkSoft, raised, widget.Ink
			case s.Refused:
				up.Icon, up.Color, ring.Fill, title.Color = icon.Ban, inkRed, theme.Fixed(rgba(239, 91, 82, 0.16)), inkRed
			default:
				up.Icon, up.Color, ring.Fill, title.Color = icon.Upload, inkAccent, theme.Fixed(rgba(91, 140, 255, 0.22)), widget.Ink
			}
			u.Invalidate()
			return nil
		}
		return z
	}
	build := func() (gunim.Node, func(*gunim.UI)) {
		// The drag starts from a strip along the page's foot that carries a file and shows no picture under the
		// pointer, so the shot shows the zones alone.
		strip := widget.NewBox(nil)
		strip.Width, strip.Height = 760, 8
		file := widget.NewDraggable(strip, "cover.png")
		page := sheet(cell("Rest", zone(false)), cell("Drag over", zone(false)), cell("Refused", zone(true)))
		return col(0, page, file), nil
	}
	// A drag rests on the middle zone; then, in a second shot, on the third, which refuses it.
	return specimen{name: "dropzone", w: 760, h: 240, build: build, phases: []phase{
		// The strip runs from 212 to 220, under the zones; the drag starts there, below them.
		{input: []input.Event{down(380, 216), move(380, 232), move(380, 180), move(379, 130), move(380, 128)}},
		{input: []input.Event{move(500, 128), move(624, 130), move(625, 128)}, keep: geom.Rc(502, 30, 258, 210)},
	}}
}

// ---- Histogram ------------------------------------------------------------------------------------------------

// counts is a picture's levels: each channel a sum of two bumps, as html/histogram.html draws them.
func counts() (out [3][256]uint32) {
	bumps := [3][2][3]float64{
		{{70, 28, 900}, {180, 40, 600}},
		{{95, 34, 1000}, {160, 30, 500}},
		{{120, 45, 800}, {210, 18, 400}},
	}
	for c := range 3 {
		for i := range 256 {
			v := 0.0
			for _, b := range bumps[c] {
				d := float64(i) - b[0]
				v += b[2] * math.Exp(-d*d/(2*b[1]*b[1]))
			}
			out[c][i] = uint32(v * 100)
		}
	}
	return out
}

func histogramSpecimen() specimen {
	h := widget.NewHistogram()
	empty := widget.NewHistogram()
	{
		no := weighted(label("No photo", inkSoft), widget.MediumFont)
		hint := small("Open a photo to see its levels.", inkQuiet)
		f := widget.Column(glyph(icon.ImageOff, 24, inkQuiet), no, hint)
		f.Gap, f.Cross = theme.Fixed[float32](6), widget.CrossCenter
		empty.Empty = f
	}
	build := func() (gunim.Node, func(*gunim.UI)) {
		head := spread(8, weighted(label("Histogram", widget.Ink), widget.BoldFont), small("ISO 200 · f/2.8 · 1/250", inkQuiet))
		root := sheet(
			cell("Photo", card(col(8, head, h), 320, 0, 12)),
			// The empty histogram is the card itself, as the HTML's empty state is a bare card.
			cell("Empty", widget.NewThemed(widget.NewSized(empty, 220, 146), theme.Make("specimen.histogram.empty",
				theme.Set(widget.HistogramFill, cPanel),
				theme.Set(widget.HistogramEdge, cLine),
				theme.Set(widget.HistogramRadius, 10),
				theme.Set(widget.HistogramHeight, 146),
			))),
		)
		return root, func(u *gunim.UI) { h.SetCounts(counts(), u) }
	}
	return specimen{name: "histogram", w: 600, h: 200, build: build}
}

// ---- Progress -------------------------------------------------------------------------------------------------

func progressSpecimen() specimen {
	type bar struct {
		title, value string
		v            float32
		ind          bool
		accent       color.NRGBA
		ink, quiet   theme.Token[color.NRGBA]
	}
	off := rgba(123, 130, 145, 0.5)
	bars := []bar{
		{"Waiting to upload", "0%", 0, false, cAccent, widget.Ink, inkQuiet},
		{"Uploading 12 photos", "40%", 0.4, false, cAccent, widget.Ink, inkQuiet},
		{"Backup finished", "100%", 1, false, cGreen, widget.Ink, inkQuiet},
		{"Scanning library", "…", 0, true, cAccent, widget.Ink, inkQuiet},
		{"Paused", "65%", 0.65, false, off, theme.Fixed(rgba(232, 234, 239, 0.5)), theme.Fixed(rgba(123, 130, 145, 0.5))},
	}
	pbs := make([]*widget.ProgressBar, 0, len(bars))
	rows := make([]gunim.Node, 0, len(bars))
	for _, b := range bars {
		p := widget.NewProgressBar()
		p.Indeterminate = b.ind
		pbs = append(pbs, p)
		// A bar in another colour than the accent takes a fill of its own; a paused one is disabled.
		if b.accent != cAccent && b.title != "Paused" {
			p.Fill = theme.Fixed(b.accent)
		}
		p.Disabled = b.title == "Paused"
		themed := p
		rows = append(rows, col(8, spread(8, label(b.title, b.ink), small(b.value, b.quiet)), themed))
	}
	build := func() (gunim.Node, func(*gunim.UI)) {
		root := sheet(cell("Empty · part · done · indeterminate · disabled", card(col(16, rows...), 560, 0, 16)))
		return root, func(u *gunim.UI) {
			for i, p := range pbs {
				p.SetValue(bars[i].v, u)
			}
		}
	}
	return specimen{name: "progress", w: 600, h: 336, build: build}
}

// ---- Scroll ---------------------------------------------------------------------------------------------------

func scrollSpecimen() specimen {
	names := []string{"Intro", "Verse", "Chorus, take 2", "Chorus, take 3", "Bridge", "Bridge, double", "Solo", "Solo, alt",
		"Verse 3", "Outro", "Outro, fade", "Room tone"}
	pane := func() *widget.Scroll {
		lines := make([]gunim.Node, 0, len(names))
		for i, n := range names {
			num := weighted(label(twoDigits(i+1), widget.Ink), widget.MediumFont)
			b := widget.NewBox(row(8, num, label(n, inkSoft)))
			// 30 px tall, its rule inside, as CSS's border-box draws the HTML's.
			b.Height, b.Edge, b.Sides = 30, line, widget.EdgeBottom
			b.Padding, b.Align = pad(0, 14, 1, 14), widget.AtLeft
			lines = append(lines, b)
		}
		return widget.NewScroll(col(0, lines...))
	}
	rest, hot := pane(), pane()
	build := func() (gunim.Node, func(*gunim.UI)) {
		root := sheet(cell("Bar at rest", card(rest, 260, 236, 0)), cell("Bar on hover", card(hot, 260, 236, 0)))
		return root, func(*gunim.UI) {
			rest.ScrollTo(60, anim.Snappy)
			hot.ScrollTo(60, anim.Snappy)
		}
	}
	// The pointer rests on the second view's bar, by its right edge.
	return specimen{name: "scroll", w: 600, h: 300, build: build, phases: []phase{{input: []input.Event{
		move(450, 120), move(554, 110), move(555, 112),
	}}}}
}

func twoDigits(n int) string { return string([]byte{byte('0' + n/10), byte('0' + n%10)}) }

// ---- Split ----------------------------------------------------------------------------------------------------

func splitSpecimen() specimen {
	paneOf := func(title, detail string, fill theme.Token[color.NRGBA]) gunim.Node {
		b := widget.NewBox(col(4, weighted(label(title, widget.Ink), widget.BoldFont), small(detail, inkQuiet)))
		b.Padding, b.Align = pad(12, 12, 12, 12), widget.AtTopLeft
		if fill.Key() != "" {
			b.Fill = fill
		}
		return b
	}
	splits := make([]*widget.Split, 0, 3)
	for range 3 {
		s := widget.NewSplit(paneOf("Files", "24 items", theme.Token[color.NRGBA]{}), paneOf("Preview", "cover.png", winFill))
		splits = append(splits, s)
	}
	build := func() (gunim.Node, func(*gunim.UI)) {
		root := sheet(
			cell("Rest", card(splits[0], 226, 176, 1)),
			cell("Hover", card(splits[1], 226, 176, 1)),
			cell("Focused", card(splits[2], 226, 176, 1)),
		)
		return root, func(u *gunim.UI) {
			for _, s := range splits {
				s.SetShare(96.0/224, u)
			}
		}
	}
	// Tab three times brings the keyboard to the third split's divider; the pointer rests on the second's.
	return specimen{name: "split", w: 760, h: 240, build: build, phases: []phase{{input: []input.Event{
		key(input.KeyTab), key(input.KeyTab), key(input.KeyTab), move(330, 130), move(266+1+96, 132),
	}}}}
}

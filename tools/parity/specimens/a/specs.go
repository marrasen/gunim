package main

// specs.go builds each specimen from gunim's stock widgets, styled only through theme tokens and public fields. Each
// matches its page in html/, cell for cell.

import (
	"image/color"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
	"github.com/marrasen/gunim/widget"
)

func specimens() []specimen {
	return []specimen{
		fieldSpecimen(),
		numberSpecimen(),
		completeSpecimen(),
		typeaheadSpecimen(),
		linkSpecimen(),
		labelSpecimen(),
		richSpecimen(),
		formSpecimen(),
		pinSpecimen(),
		keyboardSpecimen(),
		colorSpecimen(),
		emojiSpecimen(),
		paletteSpecimen(),
	}
}

// grid lays cells out in rows of cols, each w wide and h tall, from y.
func grid(cells []cell, cols int, w, h, y float32) []cell {
	for i := range cells {
		cells[i].x = float32(i%cols) * w
		cells[i].y = y + float32(i/cols)*h
		cells[i].w, cells[i].h = w, h
	}
	return cells
}

// wide holds n to w px wide.
func wide(n gunim.Node, w float32) gunim.Node { return widget.NewSized(n, w, 0) }

// col is a column of kids gap px apart, at their left.
func col(gap float32, kids ...gunim.Node) *widget.Flex {
	f := widget.Column(kids...)
	f.Gap = theme.Fixed(gap)
	return f
}

// small is a line of 12 px text in ink, 16 px a line.
func small(s string, ink theme.Token[color.NRGBA]) *widget.Label {
	l := label(s, ink)
	l.Size, l.LineHeight = theme.Fixed[float32](12), 16
	return l
}

// problem is f with its Problem set to why: a red edge, an alert at its end, and why under it.
func problem(f *widget.TextField, why string) *widget.TextField {
	f.Problem = why
	return f
}

// errored is n with the red ring an app gives a field whose value is wrong, and the reason under it, for a number
// field, whose HTML shows no alert.
func errored(n gunim.Node, why string) gunim.Node {
	return col(6, scoped(n, "specimen.error", theme.Set(widget.FieldBorder, cRed)), small(why, inkRed))
}

func hoverAt(dx, dy float32) func(d *driver, o geom.Point) error {
	return func(d *driver, o geom.Point) error { return d.hover(o.Add(geom.Pt(dx, dy))) }
}

func pressAt(dx, dy float32) func(d *driver, o geom.Point) error {
	return func(d *driver, o geom.Point) error { return d.press(o.Add(geom.Pt(dx, dy))) }
}

// tabbed moves the keyboard to the first control with Tab, which shows its focus ring.
func tabbed(d *driver, _ geom.Point) error { return d.tab() }

// ---- Field and Area -----------------------------------------------------------

func field(s, placeholder string) *widget.TextField {
	f := widget.NewTextField()
	f.Placeholder = placeholder
	f.SetText(s, nil)
	return f
}

func area(s, placeholder string) *widget.TextArea {
	a := widget.NewTextArea()
	a.Placeholder, a.Rows = placeholder, 4
	a.SetText(s, nil)
	return a
}

const areaText = "Anna joins from the relay. She can see every window, and types into the terminal while we pair."

func fieldSpecimen() specimen {
	const fw = 228
	fields := grid([]cell{
		{caption: "Placeholder", build: func() gunim.Node { return wide(field("", "Display name"), fw) }},
		{caption: "Hover", build: func() gunim.Node { return wide(field("", "Display name"), fw) }, act: hoverAt(fw/2, 17)},
		{caption: "Focused", build: func() gunim.Node { return wide(field("Anna Berg", "Display name"), fw) }, act: tabbed},
		{caption: "Selected", build: func() gunim.Node {
			f := field("Anna Berg", "Display name")
			f.Select(5, 9)
			return wide(f, fw)
		}, act: tabbed},
		{caption: "Disabled", build: func() gunim.Node {
			f := field("relay.example.com", "Relay")
			f.Disabled = true
			return wide(f, fw)
		}},
		{caption: "Error", build: func() gunim.Node {
			f := field("anna@", "Email")
			f.Problem = "Enter a whole address."
			return wide(f, fw)
		}},
		{caption: "Icon and clear", build: func() gunim.Node {
			f := field("pair", "Search shares")
			f.Icon, f.Clearable = icon.Search, true
			return wide(f, fw)
		}},
		{caption: "Secret", build: func() gunim.Node {
			f := field("hunter22", "Password")
			f.Secret = true
			return wide(f, fw)
		}},
	}, 4, 260, 100, 0)
	areas := grid([]cell{
		{caption: "Area, placeholder", build: func() gunim.Node { return wide(area("", "Write a note for Anna…"), fw) }},
		{caption: "Area, hover", build: func() gunim.Node { return wide(area("", "Write a note for Anna…"), fw) },
			act: hoverAt(fw/2, 40)},
		{caption: "Area, focused", build: func() gunim.Node { return wide(area(areaText, ""), fw) }, act: tabbed},
		{caption: "Area, disabled", build: func() gunim.Node {
			a := area(areaText, "")
			a.Disabled = true
			return wide(a, fw)
		}},
	}, 4, 260, 150, 200)
	return specimen{name: "field", w: 1040, h: 350, cells: append(fields, areas...)}
}

// ---- Number -------------------------------------------------------------------

// number is a field of milliseconds holding 48.
func number() *widget.NumberField {
	n := widget.NewNumberField(0, 100)
	n.Suffix, n.Steppers = " ms", true
	n.SetValue(48, nil)
	return n
}

func numberSpecimen() specimen {
	const nw = 120
	cells := grid([]cell{
		{caption: "Rest", build: func() gunim.Node { return wide(number(), nw) }},
		{caption: "Hover", build: func() gunim.Node { return wide(number(), nw) }, act: hoverAt(nw/2, 17)},
		{caption: "Pressed to drag", build: func() gunim.Node { return wide(number(), nw) }, act: pressAt(nw/2, 17)},
		{caption: "Focused", build: func() gunim.Node { return wide(number(), nw) }, act: tabbed},
		{caption: "Disabled", build: func() gunim.Node {
			n := number()
			n.Disabled = true
			return wide(n, nw)
		}},
		{caption: "Error", build: func() gunim.Node {
			n := widget.NewNumberField(0, 100)
			n.Suffix, n.Steppers = " ms", true
			n.SetText("250 ms", nil)
			return wide(errored(n, "0 to 100 ms."), 148)
		}},
	}, 6, 180, 100, 0)
	return specimen{name: "number", w: 1080, h: 100, cells: cells}
}

// ---- Complete -----------------------------------------------------------------

func completeArea() *widget.TextArea {
	a := area("", "Write a note…")
	a.Rows, a.Triggers = 3, "@"
	people := []widget.Completion{
		{Text: "@anna", Label: "Anna Berg", Hint: "anna@laptop", Lead: avatar("Anna Berg", "#b4588c")},
		{Text: "@andreas", Label: "Andreas Lind", Hint: "andreas@studio", Lead: avatar("Andreas Lind", "#3f8f6b")},
		{Text: "@annika", Label: "Annika Ek", Hint: "annika@home", Lead: avatar("Annika Ek", "#8a6a2f")},
	}
	a.Complete = func(_ rune, q string) []widget.Completion {
		var out []widget.Completion
		for _, p := range people {
			if len(q) <= len(p.Text)-1 && p.Text[1:1+len(q)] == q {
				// The letters typed are the first of the name.
				p.At = make([]int, len(q))
				for i := range p.At {
					p.At[i] = i
				}
				out = append(out, p)
			}
		}
		return out
	}
	return a
}

// avatar is a person's avatar 20 wide, in a fill of its own.
func avatar(name, fill string) *widget.Avatar {
	a := widget.NewAvatar(name)
	a.Size, a.Fill = theme.Fixed[float32](20), theme.Fixed(hex(fill))
	return a
}

func completeSpecimen() specimen {
	typed := func(d *driver, _ geom.Point) error {
		if err := d.tab(); err != nil {
			return err
		}
		return d.typ("Thanks @an")
	}
	cells := grid([]cell{
		{caption: "List open", build: func() gunim.Node { return wide(completeArea(), 380) }, act: typed},
		{caption: "Pointer on the second", build: func() gunim.Node { return wide(completeArea(), 380) },
			act: func(d *driver, o geom.Point) error {
				if err := typed(d, o); err != nil {
					return err
				}
				if err := d.idle(); err != nil {
					return err
				}
				return d.hover(o.Add(geom.Pt(120, 70)))
			}},
	}, 2, 430, 300, 0)
	return specimen{name: "complete", w: 860, h: 300, cells: cells}
}

// ---- TypeAhead ----------------------------------------------------------------

var files = []struct{ name, size, when string }{
	{"Activity log.txt", "18 KB", "Today 09:12"},
	{"Notes.md", "4 KB", "Yesterday"},
	{"Pair work.md", "12 KB", "Today 15:23"},
	{"Pairing setup.md", "6 KB", "Mon 11:40"},
	{"Photos", "—", "Sun 18:02"},
	{"Relays.json", "1 KB", "Dec 2"},
}

// fileGrid is a grid of files that finds the one whose name starts with what is typed at it, and marks the letters.
func fileGrid() gunim.Node {
	g := widget.NewDataGrid(
		widget.GridColumn{Title: "Name"},
		widget.GridColumn{Title: "Size", Width: 70},
		widget.GridColumn{Title: "Modified", Width: 110},
	)
	found, typed := -1, 0
	g.Row = func(i int) (widget.GridRow, bool) {
		f := files[i]
		name := widget.GridSpan{Text: f.name, Icon: icon.FileText}
		if f.name == "Photos" {
			name.Icon = icon.Folder
		}
		if i == found && typed > 0 {
			name.Marks = [][2]int{{0, typed}}
		}
		return widget.GridRow{Cells: [][]widget.GridSpan{{name}, {{Text: f.size, Ink: inkSoft}}, {{Text: f.when, Ink: inkSoft}}}}, true
	}
	g.OnType = func(s string, u *gunim.UI) gunim.Intent {
		found = widget.FindTyped(s, len(files), max(g.Selected(), 0), func(i int) string { return files[i].name })
		typed = len([]rune(s))
		if found >= 0 {
			g.SetSelected(found, u)
		}
		return nil
	}
	g.SetRows(len(files), nil)
	// The HTML's table: 32 px rows and header on the panel's fill, 12 px in from the sides, 10 px from an icon to
	// its name, a 10 px round corner, and the accent's 1 px ring while it has the keyboard.
	return scoped(widget.NewSized(g, 400, 236), "specimen.typeahead",
		theme.Set(widget.GridRowHeight, 32),
		theme.Set(widget.GridTextSize, 13),
		theme.Set(widget.GridCellPadding, 12),
		theme.Set(widget.GridIconGap, 10),
		theme.Set(widget.TableHeaderHeight, 32),
		theme.Set(widget.TableHeaderFill, cPanel),
		theme.Set(widget.TableHeaderRule, cLine),
		theme.Set(widget.TableHeaderSize, 11),
		theme.Set(widget.TableHeaderFont, text.Inter(text.SemiBold, false)),
		theme.Set(widget.TableHeader, cInk3),
		theme.Set(widget.RowSelect, cAccentSoft),
		theme.Set(widget.FocusGroupWidth, 1),
		theme.Set(widget.FocusGroupInk, cAccent),
		theme.Set(widget.FocusGroupRadius, 10),
	)
}

func typeaheadSpecimen() specimen {
	cells := grid([]cell{
		{caption: "Focused", build: fileGrid, act: tabbed},
		{caption: "Typed “pa”", build: fileGrid, act: func(d *driver, _ geom.Point) error {
			if err := d.tab(); err != nil {
				return err
			}
			return d.typ("pa")
		}},
	}, 2, 450, 300, 0)
	return specimen{name: "typeahead", w: 900, h: 300, cells: cells}
}

// ---- Link ---------------------------------------------------------------------

func link(s string) *widget.Link { return widget.NewLink(s) }

func linkSpecimen() specimen {
	cells := grid([]cell{
		{caption: "Rest", build: func() gunim.Node { return link("Show 12 more") }},
		{caption: "Hover", build: func() gunim.Node { return link("Show 12 more") }, act: hoverAt(30, 8)},
		{caption: "Pressed", build: func() gunim.Node { return link("Show 12 more") }, act: pressAt(30, 8)},
		{caption: "Focused", build: func() gunim.Node { return link("Show 12 more") }, act: tabbed},
		{caption: "Disabled", build: func() gunim.Node {
			l := link("Show 12 more")
			l.Disabled = true
			return l
		}},
		{caption: "With an icon", build: func() gunim.Node {
			l := link("Open in browser")
			l.Icon, l.IconAfter = icon.ExternalLink, true
			return l
		}},
	}, 6, 180, 90, 0)
	return specimen{name: "link", w: 1080, h: 90, cells: cells}
}

// ---- Label --------------------------------------------------------------------

const paragraph = "Anyone with the code gets in until you make a new one. Known people skip the code, and kakel asks you before a stranger joins."

func labelSpecimen() specimen {
	sized := func(s string, size, lh float32, face theme.Token[*text.Face], ink theme.Token[color.NRGBA]) *widget.Label {
		l := label(s, ink)
		l.Size, l.LineHeight = theme.Fixed(size), lh
		if face.Key() != "" {
			l.Face = face
		}
		return l
	}
	none := theme.Token[*text.Face]{}
	cells := grid([]cell{
		{caption: "Type scale", build: func() gunim.Node {
			title := sized("Pair work", 20, 26, widget.BoldFont, widget.Ink)
			title.Tracking = -0.01
			return col(6, title, sized("Who may come in", 15, 20, widget.BoldFont, widget.Ink),
				sized("Any of these lets a person in.", 13, 18, none, inkSoft),
				sized("Opened 2 hours ago", 12, 16, none, inkQuiet))
		}},
		{caption: "Paragraph", build: func() gunim.Node { return wide(sized(paragraph, 13, 18, none, inkSoft), 300) }},
		{caption: "Small heading", build: func() gunim.Node {
			h := sized("Shares", 11, 16, widget.BoldFont, inkQuiet)
			h.Upper, h.Tracking = true, 0.06
			return wide(col(6, h, sized("Everything", 13, 18, none, widget.Ink), sized("Pair work", 13, 18, none, widget.Ink)), 300)
		}},
		{caption: "Cut to two lines", build: func() gunim.Node {
			l := sized(paragraph+" "+paragraph, 13, 18, none, inkSoft)
			l.MaxLines = 2
			return wide(l, 300)
		}},
		{caption: "Selected", build: func() gunim.Node {
			l := sized(paragraph, 13, 18, none, inkSoft)
			l.Selectable = true
			return wide(l, 300)
		}, act: func(d *driver, o geom.Point) error {
			if err := d.press(o.Add(geom.Pt(101, 9))); err != nil {
				return err
			}
			if err := d.hover(o.Add(geom.Pt(160, 27))); err != nil {
				return err
			}
			return d.send(input.PointerUp{Pos: o.Add(geom.Pt(160, 27)), Button: input.ButtonPrimary, Time: time.Now()})
		}},
		{caption: "Figures and code", build: func() gunim.Node {
			fig := sized("1,024.50 ms", 13, 18, none, widget.Ink)
			fig.Features = "tnum"
			code := sized("QW7P-3XKD", 13, 18, widget.MonoFont, widget.Ink)
			return col(6, fig, sized("  988.07 ms", 13, 18, none, widget.Ink), code)
		}},
	}, 3, 346, 165, 0)
	return specimen{name: "label", w: 1038, h: 330, cells: cells}
}

// ---- RichText -----------------------------------------------------------------

func rich() gunim.Node {
	r := widget.NewRichText(
		widget.RichSpan{Text: "Run "},
		widget.RichSpan{Text: "kakel share --relay", Size: theme.Fixed[float32](12), Code: true},
		widget.RichSpan{Text: " to open a share. People you "},
		widget.RichSpan{Text: "know", Face: widget.BoldFont},
		widget.RichSpan{Text: " get in at once; "},
		widget.RichSpan{Text: "everyone else asks first", OnClick: func(*gunim.UI) gunim.Intent { return nil }},
		widget.RichSpan{Text: ". Read "},
		widget.RichSpan{Text: "how relays work", Icon: icon.ExternalLink, IconAfter: true, OnClick: func(*gunim.UI) gunim.Intent { return nil }},
		widget.RichSpan{Text: " for more."},
	)
	r.LineHeight = 20
	return wide(r, 460)
}

func richSpecimen() specimen {
	cells := grid([]cell{
		{caption: "Rest", build: rich},
		{caption: "Pointer on a link", build: rich, act: hoverAt(300, 30)},
	}, 2, 520, 150, 0)
	return specimen{name: "richtext", w: 1040, h: 150, cells: cells}
}

// ---- Form ---------------------------------------------------------------------

func form() gunim.Node {
	port := widget.NewNumberField(1024, 65535)
	port.NoDrag = true
	port.SetValue(8022, nil)
	port.Align = text.AlignStart
	notes := area("", "Anything Anna should know")
	notes.Rows = 3
	f := widget.NewForm().
		Add("Name", field("Anna Berg", "Full name")).
		Add("Email", problem(field("anna@", "name@example.com"), "Enter a whole address.")).
		Add("Port", col(6, port, small("Between 1024 and 65535.", inkQuiet))).
		Add("Relay", widget.NewDropdown([]widget.MenuItem{{Label: "relay.example.com", Icon: icon.Server}})).
		Add("Notes", notes)
	return wide(f, 470)
}

func formSpecimen() specimen {
	cells := grid([]cell{
		{caption: "Rest", build: form},
		{caption: "First field focused", build: form, act: tabbed},
	}, 2, 520, 360, 0)
	return specimen{name: "form", w: 1040, h: 360, cells: cells}
}

// ---- PinPad -------------------------------------------------------------------

func pinpad() *widget.PinPad { return widget.NewPinPad(4, "Unlock") }

// pinKey is the middle of key i of a pad 304 by 328, from its top left.
func pinKey(i int) geom.Point {
	return geom.Pt(float32(i%3)*104+48, 48+float32(i/3)*72+32)
}

func pinSpecimen() specimen {
	cells := grid([]cell{
		{caption: "Empty", build: func() gunim.Node { return widget.NewSized(pinpad(), 304, 328) }},
		{caption: "Two typed, a key held", build: func() gunim.Node { return widget.NewSized(pinpad(), 304, 328) },
			act: func(d *driver, o geom.Point) error {
				for _, k := range []int{0, 4} {
					if err := d.click(o.Add(pinKey(k))); err != nil {
						return err
					}
				}
				return d.press(o.Add(pinKey(8)))
			}},
		{caption: "Waiting after a wrong PIN", build: func() gunim.Node {
			p := pinpad()
			p.SetWaiting(30*time.Second, nil)
			return widget.NewSized(p, 304, 328)
		}},
	}, 3, 360, 390, 0)
	return specimen{name: "pinpad", w: 1080, h: 390, cells: cells}
}

// ---- Keyboard -----------------------------------------------------------------

func keyboard() gunim.Node {
	f := field("", "Message")
	k := widget.NewKeyboard(widget.NewPad(col(0, f)))
	return widget.NewSized(k, 618, 330)
}

func keyboardSpecimen() specimen {
	cells := grid([]cell{
		{caption: "Letters, a key held", build: keyboard, act: func(d *driver, o geom.Point) error {
			if err := d.tab(); err != nil {
				return err
			}
			if err := d.idle(); err != nil {
				return err
			}
			return d.press(o.Add(geom.Pt(64, 202)))
		}},
		{caption: "Shift on", build: keyboard, act: func(d *driver, o geom.Point) error {
			if err := d.tab(); err != nil {
				return err
			}
			if err := d.idle(); err != nil {
				return err
			}
			return d.click(o.Add(geom.Pt(47, 252)))
		}},
	}, 2, 650, 386, 0)
	return specimen{name: "keyboard", w: 1300, h: 386, cells: cells}
}

// ---- ColorPicker --------------------------------------------------------------

// picker is a colour picker styled as the HTML's: an 18 px knob, 2 px of white round its colour, with a halo of
// white at 14% under the pointer, a faint ring inside the square's and the strips' edges, and fields 32 tall.
func picker() gunim.Node {
	return scoped(widget.NewColorPicker(cAccent), "picker",
		theme.Set(widget.FieldHeight, 32),
		theme.Set(widget.ColorPickerGap, 11),
		theme.Set(widget.ColorPickerRadius, 8),
		theme.Set(widget.ColorPickerStrip, 12),
		theme.Set(widget.ColorPickerKnob, 18),
		theme.Set(widget.ColorPickerKnobInset, 2),
		theme.Set(widget.ColorPickerKnobShadow, paint.Shadow{Offset: geom.Pt(0, 1), Blur: 4, Spread: 2, Color: rgba(0, 0, 0, 0.45)}),
		theme.Set(widget.ColorPickerKnobHalo, rgba(255, 255, 255, 0.14)),
		theme.Set(widget.ColorPickerEdge, rgba(255, 255, 255, 0.08)),
	)
}

func colorSpecimen() specimen {
	cells := grid([]cell{
		{caption: "Rest", build: picker},
		{caption: "Pointer on the hue", build: picker, act: hoverAt(155, 217)},
		{caption: "Square focused", build: picker, act: tabbed},
		{caption: "Colour buttons", build: func() gunim.Node {
			b := widget.NewColorButton(cAccent)
			h := widget.NewColorButton(hex("#3fbf7f"))
			h.Hex = true
			return col(16, b, wide(h, 200))
		}},
	}, 4, 260, 350, 0)
	return specimen{name: "colorpicker", w: 1040, h: 350, cells: cells}
}

// ---- EmojiPicker and Palette ----------------------------------------------------

// opener is a button that opens what open opens, below itself.
func opener(s string, ic *icon.Icon, open func(b *widget.Button, u *gunim.UI)) gunim.Node {
	b := widget.NewButton(s)
	b.Icon = ic
	b.OnClick = func(u *gunim.UI) gunim.Intent {
		open(b, u)
		return nil
	}
	return b
}

func emojiOpener() gunim.Node {
	e := widget.NewEmojiPicker()
	e.Recent = []string{"👍", "🎉", "❤️", "😄", "🙏", "👀", "🚀", "✅"}
	return opener("Add a reaction", icon.Smile, func(b *widget.Button, u *gunim.UI) {
		e.Open(b, geom.Rc(0, 0, 140, 32), u)
	})
}

func emojiSpecimen() specimen {
	open := func(d *driver, o geom.Point) error { return d.click(o.Add(geom.Pt(40, 16))) }
	cells := grid([]cell{
		{caption: "Open, pointer on an emoji", build: emojiOpener, act: func(d *driver, o geom.Point) error {
			if err := open(d, o); err != nil {
				return err
			}
			if err := d.idle(); err != nil {
				return err
			}
			// A second move lands once the list has laid out its rows.
			if err := d.hover(o.Add(geom.Pt(128, 188))); err != nil {
				return err
			}
			if err := d.idle(); err != nil {
				return err
			}
			return d.hover(o.Add(geom.Pt(130, 190)))
		}},
		{caption: "Searching “heart”", build: emojiOpener, act: func(d *driver, o geom.Point) error {
			if err := open(d, o); err != nil {
				return err
			}
			if err := d.idle(); err != nil {
				return err
			}
			return d.typ("heart")
		}},
	}, 2, 450, 540, 0)
	return specimen{name: "emoji", w: 900, h: 540, cells: cells}
}

func paletteOpener() gunim.Node {
	p := widget.NewPalette(
		widget.PaletteItem{Title: "Open file…", Icon: icon.FileText, Hint: "Ctrl O"},
		widget.PaletteItem{Title: "New share", Icon: icon.Share2, Hint: "Ctrl N"},
		widget.PaletteItem{Title: "Copy invite link", Icon: icon.Link, Hint: "Ctrl L"},
		widget.PaletteItem{Title: "Show sidebar", Icon: icon.PanelLeft, Hint: "Ctrl B", Checked: true},
		widget.PaletteItem{Title: "Settings", Icon: icon.Settings, Hint: "Ctrl ,"},
		widget.PaletteItem{Title: "Set up a relay", Icon: icon.Server, Detail: "Sharing"},
		widget.PaletteItem{Title: "Switch to the light theme", Icon: icon.Sun},
		widget.PaletteItem{Title: "Sign out", Icon: icon.LogOut},
	)
	p.Placeholder, p.Esc = "Type a command", "Esc"
	return opener("Commands", icon.Command, func(b *widget.Button, u *gunim.UI) {
		p.Open(b, geom.Rc(-200, 44, 560, 0), u)
	})
}

func paletteSpecimen() specimen {
	open := func(d *driver, o geom.Point) error { return d.click(o.Add(geom.Pt(40, 16))) }
	cells := grid([]cell{
		{caption: "Open", build: paletteOpener, act: open},
		{caption: "Typed “set”", build: paletteOpener, act: func(d *driver, o geom.Point) error {
			if err := open(d, o); err != nil {
				return err
			}
			if err := d.idle(); err != nil {
				return err
			}
			return d.typ("set")
		}},
	}, 2, 640, 470, 0)
	for i := range cells {
		cells[i].at = geom.Pt(220, 40)
	}
	return specimen{name: "palette", w: 1280, h: 470, cells: cells}
}

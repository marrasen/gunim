package main

// specs.go builds each specimen from gunim's stock widgets, styled only through theme tokens and public fields. Each
// matches its page in html/, cell for cell.

import (
	"fmt"
	"image/color"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
	"github.com/marrasen/gunim/widget"
)

func specimens() []specimen {
	return []specimen{
		dialogSpecimen(),
		sheetSpecimen(),
		drawerSpecimen(),
		toastSpecimen(),
		titlebarSpecimen(),
		menubarSpecimen(),
		toolbarSpecimen(),
		bottombarSpecimen(),
		foldSpecimen(),
		statusSpecimen(),
		holdSpecimen(),
		sliderRowSpecimen(),
		menuButtonSpecimen(),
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

// sized holds n to w by h px; zero leaves that side to n.
func sized(n gunim.Node, w, h float32) gunim.Node { return widget.NewSized(n, w, h) }

// col is a column of kids gap px apart, at their left.
func col(gap float32, kids ...gunim.Node) *widget.Flex {
	f := widget.Column(kids...)
	f.Gap = theme.Fixed(gap)
	return f
}

// row is a row of kids gap px apart, centred across.
func row(gap float32, kids ...gunim.Node) *widget.Flex {
	f := widget.Row(kids...)
	f.Gap, f.Cross = theme.Fixed(gap), widget.CrossCenter
	return f
}

// small is a line of 12 px text in ink, 16 px a line.
func small(s string, ink theme.Token[color.NRGBA]) *widget.Label {
	l := label(s, ink)
	l.Size, l.LineHeight = theme.Fixed[float32](12), 16
	return l
}

// strong is a line of text in Inter SemiBold.
func strong(s string, size float32) *widget.Label {
	l := label(s, widget.Ink)
	l.Face, l.Size = theme.Fixed(text.Inter(text.SemiBold, false)), theme.Fixed(size)
	return l
}

func hoverAt(dx, dy float32) func(d *driver, o geom.Point) error {
	return func(d *driver, o geom.Point) error { return d.hover(o.Add(geom.Pt(dx, dy))) }
}

func pressAt(dx, dy float32) func(d *driver, o geom.Point) error {
	return func(d *driver, o geom.Point) error { return d.press(o.Add(geom.Pt(dx, dy))) }
}

func clickAt(dx, dy float32) func(d *driver, o geom.Point) error {
	return func(d *driver, o geom.Point) error { return d.click(o.Add(geom.Pt(dx, dy))) }
}

// tabbed moves the keyboard to the first control with Tab, which shows its focus ring.
func tabbed(d *driver, _ geom.Point) error { return d.tab() }

// then runs the acts in turn, waiting wait between them.
func then(wait time.Duration, acts ...func(d *driver, o geom.Point) error) func(d *driver, o geom.Point) error {
	return func(d *driver, o geom.Point) error {
		for i, a := range acts {
			if i > 0 {
				time.Sleep(wait)
			}
			if err := a(d, o); err != nil {
				return err
			}
		}
		return nil
	}
}

// page is a stand-in for an app's page behind a part that covers it: a few lines of text on the window's ground.
func backdrop(lines ...string) gunim.Node {
	kids := make([]gunim.Node, 0, 1+len(lines))
	title := strong("Sharing", 15)
	title.LineHeight = 20
	kids = append(kids, title)
	for _, l := range lines {
		line := label(l, inkSoft)
		line.LineHeight = 18
		kids = append(kids, line)
	}
	b := widget.NewBox(col(8, kids...))
	b.Padding = theme.Fixed(geom.Uniform(16))
	b.Fill = theme.Fixed(cWin)
	return b
}

// ---- Dialog -------------------------------------------------------------------

func dialogSpecimen() specimen {
	const dw, dh = 528, 270
	body := func(s string) gunim.Node {
		l := label(s, inkSoft)
		l.LineHeight = 19
		return l
	}
	cells := grid([]cell{
		{caption: "Title, body and actions", alone: true, build: func() gunim.Node {
			d := widget.NewDialog("Leave the session?")
			d.Body = body("Anna and 2 others stay connected. You can come back from the invite link until 18:00.")
			d.SetButtons("Leave", "Cancel")
			return sized(d, dw, dh)
		}},
		{caption: "Danger", alone: true, build: func() gunim.Node {
			d := widget.NewDialog("Delete 3 shares?")
			d.Danger = true
			d.Body = body("Their links stop working at once, and anyone joined is dropped. This can't be undone.")
			d.SetButtons("Delete", "Cancel")
			return sized(d, dw, dh)
		}},
		{caption: "Form, after a failed check", build: func() gunim.Node {
			d := widget.NewDialog("Rename share")
			f := widget.NewTextField()
			f.SetText("pairing-anna", nil)
			// The field the check failed on is edged in red, as the HTML's is; the dialog says why under it.
			bad := widget.NewThemed(f, theme.Make("specimen.error", theme.Set(widget.FieldBorder, cRed)))
			d.Body = col(6, small("Name", inkSoft), bad)
			d.Check = func() string { return "A share named pairing-anna already exists." }
			d.SetButtons("Rename", "Cancel")
			return sized(d, dw, dh)
		}, act: func(d *driver, _ geom.Point) error { return d.key(input.KeyEnter, 0) }},
		{caption: "No title", alone: true, build: func() gunim.Node {
			d := widget.NewDialog("")
			d.Body = body("Stop sharing your screen with everyone in the session?")
			d.SetButtons("Stop sharing", "Keep sharing")
			return sized(d, dw, dh)
		}},
	}, 2, 560, 330, 0)
	for i := range cells {
		cells[i].at = geom.Pt(16, 40)
	}
	return specimen{name: "dialog", w: 1120, h: 660, cells: cells}
}

// ---- BottomSheet --------------------------------------------------------------

func sheetSpecimen() specimen {
	// The stage runs to the window's bottom edge, where a sheet stands.
	const sw, sh = 388, 520
	tinted := func(ic *icon.Icon, s, hint string, ink, iconInk theme.Token[color.NRGBA]) gunim.Node {
		i := widget.NewIcon(ic, "")
		i.Color = iconInk
		sp := widget.NewSpacer()
		return sized(row(12, i, label(s, ink), sp, small(hint, inkQuiet)).Grow(sp, 1), sw-32, 40)
	}
	rowOf := func(ic *icon.Icon, s, hint string) gunim.Node { return tinted(ic, s, hint, widget.Ink, inkSoft) }
	// The sheet lines its body up with its title.
	rows := func(kids ...gunim.Node) gunim.Node {
		c := col(0, kids...)
		c.Cross = widget.CrossStretch
		return c
	}
	list := func() gunim.Node {
		return rows(
			rowOf(icon.Link, "Copy invite link", "⌘L"),
			rowOf(icon.Users, "Invite people", ""),
			rowOf(icon.Monitor, "Share a window", ""),
			rowOf(icon.Clock, "Set an end time", "18:00"),
			rowOf(icon.Settings, "Sharing settings", ""),
		)
	}
	cells := grid([]cell{
		{caption: "Half open, titled", alone: true, build: func() gunim.Node {
			s := widget.NewBottomSheet("Share kakel", list())
			return sized(widget.NewOverlay(backdropWith(s)), sw, sh)
		}},
		{caption: "Fits its body, no title", alone: true, build: func() gunim.Node {
			s := widget.NewBottomSheet("", rows(
				rowOf(icon.Copy, "Copy", ""), rowOf(icon.Pencil, "Rename", ""), tinted(icon.Trash2, "Delete", "", inkRed, inkRed)))
			return sized(widget.NewOverlay(backdropWith(s)), sw, sh)
		}},
	}, 2, 420, 560, 0)
	// A sheet shades the whole window; the shot keeps its stage, as the HTML shades only the stage.
	for i := range cells {
		cells[i].keep = geom.Rc(16, 40, sw, sh)
	}
	return specimen{name: "sheet", w: 840, h: 560, cells: cells}
}

// backdropWith is the stand-in page with over mounted over it, as an app inserts a sheet over its root. The sheet's
// list ends where the sheet does, cut off as the HTML's is, with no fade at its edges.
func backdropWith(over gunim.Node) gunim.Node {
	o := widget.NewOverlay(backdrop("Anna Berg joined 2 minutes ago.", "3 windows are shared.", "The relay is in Stockholm."))
	o.Add(widget.NewThemed(over, theme.Make("specimen.sheet", theme.Set(widget.ScrollFade, 0))), widget.AtTopLeft, geom.Point{})
	return o
}

// ---- Drawer -------------------------------------------------------------------

func drawerSpecimen() specimen {
	const w, h = 528, 300
	member := func(name, role string) gunim.Node {
		a := widget.NewAvatar(name)
		return row(10, a, col(0, label(name, widget.Ink), small(role, inkQuiet)))
	}
	build := func(open bool) func() gunim.Node {
		return func() gunim.Node {
			panel := widget.NewBox(col(16,
				member("Anna Berg", "Host"),
				member("Johan Ek", "Can type"),
				member("Sara Lind", "Watching"),
			))
			panel.Padding = theme.Fixed(geom.Insets{Top: 14, Right: 16, Bottom: 16, Left: 16})
			d := widget.NewDrawer(backdrop("Anna Berg joined 2 minutes ago.", "3 windows are shared.", "The relay is in Stockholm."), panel)
			d.Width = theme.Fixed[float32](220)
			d.Title, d.Count = "Members", "3"
			if open {
				d.SetOpen(true, nil)
			}
			// A 1 px frame round the stage, as the HTML has.
			edge := widget.NewBox(sized(d, w-2, h-2))
			edge.Padding = theme.Fixed(geom.Uniform(1))
			edge.Fill = theme.Fixed(cLine)
			return edge
		}
	}
	cells := grid([]cell{
		{caption: "Shut", build: build(false)},
		{caption: "Open", build: build(true)},
	}, 2, 560, 360, 0)
	return specimen{name: "drawer", w: 1120, h: 360, cells: cells}
}

// ---- Toasts -------------------------------------------------------------------

func toastSpecimen() specimen {
	show := func(to widget.Toast) func() gunim.Node {
		return func() gunim.Node {
			t := widget.NewToasts()
			later(func(u *gunim.UI) { t.Show(to, u) })
			return sized(t, 340, 0)
		}
	}
	info := widget.Toast{Title: "Link copied", Body: "Anyone with the link can join until 18:00.", Kind: widget.ToastInfo, Action: "Undo"}
	cells := grid([]cell{
		{caption: "Info, with an action", alone: true, build: show(info)},
		{caption: "Success", alone: true, build: show(widget.Toast{Title: "Anna joined",
			Body: "She can see every shared window.", Kind: widget.ToastSuccess})},
		{caption: "Warning", alone: true, build: show(widget.Toast{Title: "The relay is slow",
			Body: "Frames take 240 ms to arrive. Sharing goes on.", Kind: widget.ToastWarning})},
		{caption: "Error, stays until closed", alone: true, build: show(widget.Toast{Title: "Couldn't reach the relay",
			Body: "relay.example.com refused the connection.", Kind: widget.ToastError})},
		{caption: "Asks, with buttons", alone: true, build: show(widget.Toast{Title: "Anna asks to control your screen", Icon: icon.Monitor,
			Buttons: []widget.ToastButton{{Label: "Allow"}, {Label: "Deny"}}})},
		{caption: "Hover", build: show(info), act: hoverAt(170, 30)},
	}, 3, 380, 200, 0)
	return specimen{name: "toast", w: 1140, h: 400, settle: 600 * time.Millisecond, cells: cells}
}

// ---- TitleBar -----------------------------------------------------------------

func titlebarSpecimen() specimen {
	const bw = 488
	bar := func(set func(t *widget.TitleBar)) func() gunim.Node {
		return func() gunim.Node {
			t := widget.NewTitleBar("kakel — Sharing")
			if set != nil {
				set(t)
			}
			return sized(t, bw, 0)
		}
	}
	// The buttons stand at the bar's end, 46 px each: minimize, maximize, close.
	cells := grid([]cell{
		{caption: "Title bar", build: bar(nil)},
		{caption: "Hover on maximize", build: bar(nil), act: hoverAt(bw-46-23, 15)},
		{caption: "Hover on close", build: bar(nil), act: hoverAt(bw-23, 15)},
		{caption: "Pressed close", build: bar(nil), act: pressAt(bw-23, 15)},
		{caption: "Compact, title at start", build: bar(func(t *widget.TitleBar) { t.Compact, t.TitleAtStart = true, true })},
		{caption: "Pin, no maximize", build: bar(func(t *widget.TitleBar) { t.Pin, t.NoMaximize = true, true })},
	}, 2, 520, 100, 0)
	return specimen{name: "titlebar", w: 1040, h: 300, chromeless: true, cells: cells}
}

// ---- Menubar and Submenu -----------------------------------------------------------

func barMenus() []widget.BarMenu {
	return []widget.BarMenu{
		{Title: "&File", Items: []widget.MenuItem{
			{Label: "&New share", Hint: "Ctrl+N", Icon: icon.Plus},
			{Label: "&Open…", Hint: "Ctrl+O", Icon: icon.Folder},
			{Label: "Open &recent", Sub: &widget.Submenu{Items: []widget.MenuItem{
				{Label: "pairing-anna"}, {Label: "design-review"}, {Label: "relay-test"}, {Label: "Clear list", Break: true},
			}}},
			{Label: "&Leave session", Hint: "Ctrl+W", Danger: true, Break: true},
		}},
		{Title: "&Edit", Items: widget.Labels("&Undo", "&Redo")},
		{Title: "&View", Items: widget.Labels("&Zoom in", "Zoom &out")},
		{Title: "&Window", Items: widget.Labels("&Minimize")},
		{Title: "&Help", Items: widget.Labels("&About kakel")},
	}
}

func menubarSpecimen() specimen {
	const bw = 488
	bar := func() gunim.Node { return sized(widget.NewMenubar(barMenus()...), bw, 0) }
	// The bar is 30 px tall; File starts 4 px in, each title 10 px padded each side.
	top := grid([]cell{
		{caption: "Rest", build: bar},
		{caption: "Hover on Edit", build: bar, act: hoverAt(70, 15)},
	}, 2, 520, 90, 0)
	open := grid([]cell{
		{caption: "File open", build: bar, act: clickAt(24, 15)},
		{caption: "Submenu open", build: bar, act: then(150*time.Millisecond, clickAt(24, 15), hoverAt(80, 30+5+16+64),
			hoverAt(82, 30+5+16+64))},
	}, 2, 520, 300, 90)
	return specimen{name: "menubar", w: 1040, h: 390, cells: append(top, open...)}
}

// ---- Toolbar ------------------------------------------------------------------

func toolbarSpecimen() specimen {
	bar := func(disable bool) func() gunim.Node {
		return func() gunim.Node {
			mk := func(ic *icon.Icon, tip string) gunim.Node { return widget.NewIconButton(ic, tip) }
			del := widget.NewIconButton(icon.Trash2, "Delete")
			del.Disabled = disable
			return widget.NewToolbar(mk(icon.Smile, "React"), mk(icon.Reply, "Reply"), mk(icon.Pencil, "Edit"), del,
				mk(icon.Ellipsis, "More"))
		}
	}
	cells := grid([]cell{
		{caption: "Rest", build: bar(false)},
		{caption: "Hover", build: bar(false), act: hoverAt(4+32+2+16, 20)},
		{caption: "Pressed", build: bar(false), act: pressAt(4+2*(32+2)+16, 20)},
		{caption: "Focused", build: bar(false), act: tabbed},
		{caption: "With a disabled item", build: bar(true)},
	}, 5, 216, 130, 0)
	return specimen{name: "toolbar", w: 1080, h: 130, cells: cells}
}

// ---- BottomBar ----------------------------------------------------------------

func bottombarSpecimen() specimen {
	items := func() []widget.BarItem {
		return []widget.BarItem{
			{Label: "Home", Icon: icon.House},
			{Label: "Search", Icon: icon.Search},
			{Label: "Inbox", Icon: icon.Inbox, Count: 3},
			{Label: "Profile", Icon: icon.User, Dot: true},
		}
	}
	bar := func(w, h float32) func() gunim.Node {
		return func() gunim.Node {
			pages := []gunim.Node{backdrop("Your shares and sessions."), backdrop("Search"), backdrop("Inbox"), backdrop("Profile")}
			b := widget.NewBottomBar(items(), pages...)
			// A 1 px frame round the stage, as the HTML has.
			edge := widget.NewBox(sized(b, w-2, h-2))
			edge.Padding = theme.Fixed(geom.Uniform(1))
			edge.Fill = theme.Fixed(cLine)
			return edge
		}
	}
	const pw, ph = 330, 200
	phone := grid([]cell{
		{caption: "Bar", build: bar(pw, ph)},
		{caption: "Hover on Search", build: bar(pw, ph), act: hoverAt(pw*3/8, ph-30)},
		{caption: "Focused", build: bar(pw, ph), act: tabbed},
	}, 3, 362, 260, 0)
	rail := grid([]cell{
		{caption: "Rail, in a wide window", build: bar(640, 300)},
	}, 1, 1086, 360, 260)
	return specimen{name: "bottombar", w: 1086, h: 620, cells: append(phone, rail...)}
}

// ---- Fold, on a Surface ----------------------------------------------------------

func foldSpecimen() specimen {
	section := func(open bool) func() gunim.Node {
		return func() gunim.Node {
			a := widget.NewCheckbox("Send keystrokes as they are typed")
			b := widget.NewCheckbox("Let guests resize my windows")
			c := widget.NewCheckbox("Keep the session after I leave")
			rows := widget.NewBox(col(0, a, b, c))
			// A checkbox row stands 6 px of room under its box, so with the card's 4 the body ends 12 px under the last
			// box, as the HTML's does.
			rows.Padding = theme.Fixed(geom.Insets{Bottom: 2})
			// The section stands its body under the title's words, past the chevron.
			sec := widget.NewSection("Advanced", rows, open)
			sec.Trail = small("3 settings", inkQuiet)
			card := widget.NewCard(sec)
			card.Edge = theme.Fixed(cLine)
			card.Padding = theme.Fixed(geom.Uniform(4))
			return sized(card, 440, 0)
		}
	}
	cells := grid([]cell{
		{caption: "Open", build: section(true)},
		{caption: "Shut", build: section(false)},
	}, 2, 500, 220, 0)
	return specimen{name: "fold", w: 1000, h: 220, cells: cells}
}

// ---- StatusSwitch -------------------------------------------------------------

func statusSpecimen() specimen {
	sw := func(label string, ink theme.Token[color.NRGBA], on, busy bool, set func(s *widget.StatusSwitch)) func() gunim.Node {
		return func() gunim.Node {
			s := widget.NewStatusSwitch(label)
			s.Ink = ink
			if set != nil {
				set(s)
			}
			later(func(u *gunim.UI) {
				s.SetChecked(on, u)
				s.SetBusy(busy, u)
			})
			return s
		}
	}
	cells := grid([]cell{
		{caption: "On", build: sw("connected", inkGreen, true, false, nil)},
		{caption: "Off", build: sw("offline", inkQuiet, false, false, nil)},
		{caption: "Busy", build: sw("connecting", inkAmber, true, true, nil)},
		{caption: "Hover", build: sw("connected", inkGreen, true, false, nil), act: hoverAt(30, 14)},
		{caption: "Pressed", build: sw("connected", inkGreen, true, false, nil), act: pressAt(30, 14)},
		{caption: "Focused", build: sw("connected", inkGreen, true, false, nil), act: tabbed},
		{caption: "Disabled", build: func() gunim.Node {
			// The HTML fades a disabled control to 0.45, as its .off does.
			s := sw("connected", inkGreen, true, false, func(s *widget.StatusSwitch) { s.Disabled = true })()
			return widget.NewThemed(s, theme.Make("statusswitch.off", theme.Set(widget.FaintOpacity, 0.45)))
		}},
		{caption: "Bare", build: sw("connected", inkGreen, true, false, func(s *widget.StatusSwitch) { s.Bare = true })},
	}, 4, 220, 96, 0)
	return specimen{name: "statusswitch", w: 880, h: 192, cells: cells}
}

// ---- HoldButton ---------------------------------------------------------------

func holdSpecimen() specimen {
	hb := func(set func(b *widget.HoldButton)) func() gunim.Node {
		return func() gunim.Node {
			b := widget.NewHoldButton("Hold to revoke")
			b.Icon = icon.Trash2
			if set != nil {
				set(b)
			}
			return b
		}
	}
	cells := grid([]cell{
		{caption: "Rest", build: hb(nil)},
		{caption: "Hover", build: hb(nil), act: hoverAt(60, 16)},
		{caption: "Held, part way", build: hb(func(b *widget.HoldButton) { b.Hold = 2400 * time.Millisecond }), act: pressAt(60, 16)},
		{caption: "Done, still held", build: hb(func(b *widget.HoldButton) { b.Hold = 300 * time.Millisecond }), act: pressAt(60, 16)},
		{caption: "Focused", build: hb(nil), act: tabbed},
		{caption: "Disabled", build: hb(func(b *widget.HoldButton) { b.Disabled = true })},
		{caption: "Primary, held", build: hb(func(b *widget.HoldButton) {
			b.Label, b.Icon, b.Kind, b.Hold = "Hold to send", icon.Send, widget.ButtonPrimary, 2400*time.Millisecond
		}), act: pressAt(60, 16)},
	}, 4, 220, 96, 0)
	return specimen{name: "holdbutton", w: 880, h: 192, cells: cells}
}

// ---- SliderRow ----------------------------------------------------------------

func sliderRowSpecimen() specimen {
	const rw = 380
	sr := func(v float32, set func(r *widget.SliderRow)) func() gunim.Node {
		return func() gunim.Node {
			s := widget.NewSlider(0, 100)
			// A volume fills from its start, with its default marked on the track.
			s.Snap, s.HasRest, s.Rest, s.FillFrom = 1, true, 50, widget.SliderFillFromMin
			s.SetValue(v, nil)
			r := widget.NewSliderRow("Volume", s)
			r.Format = func(v float32) string { return fmt.Sprintf("%.0f%%", v) }
			if set != nil {
				set(r)
			}
			return sized(r, rw, 0)
		}
	}
	cells := grid([]cell{
		{caption: "At rest", build: sr(50, nil)},
		{caption: "Moved, with reset", build: sr(72, nil)},
		{caption: "Hover on reset", build: sr(72, nil), act: hoverAt(rw-11, 16)},
		{caption: "Active", build: sr(72, func(r *widget.SliderRow) { later(func(u *gunim.UI) { r.SetActive(true, u) }) })},
		{caption: "Focused", build: sr(72, nil), act: tabbed},
		{caption: "Disabled", build: sr(72, func(r *widget.SliderRow) { r.Slider.Disabled = true })},
	}, 2, 440, 90, 0)
	return specimen{name: "sliderrow", w: 880, h: 270, cells: cells}
}

// ---- MenuButton ---------------------------------------------------------------

func menuButtonSpecimen() specimen {
	items := func() []widget.MenuItem {
		return []widget.MenuItem{{Label: "Newest first", Checked: true}, {Label: "Oldest first"}, {Label: "By name"}}
	}
	mb := func(set func(b *widget.MenuButton)) func() gunim.Node {
		return func() gunim.Node {
			b := widget.NewMenuButton("Newest first", items())
			// The design sets a menu button's label in the regular weight, beside buttons in SemiBold.
			b.Face = theme.Fixed(text.Inter(text.Regular, false))
			if set != nil {
				set(b)
			}
			return b
		}
	}
	cells := grid([]cell{
		{caption: "Rest", build: mb(nil)},
		{caption: "Hover", build: mb(nil), act: hoverAt(50, 17)},
		{caption: "Focused", build: mb(nil), act: tabbed},
		{caption: "Disabled", build: mb(func(b *widget.MenuButton) { b.Disabled = true })},
		{caption: "Active filter", build: mb(func(b *widget.MenuButton) { b.Label, b.Icon, b.Active = "2 kinds", icon.ListFilter, true })},
		{caption: "Icon only", build: mb(func(b *widget.MenuButton) { b.Label, b.Icon = "", icon.Ellipsis })},
		// Open, with the pointer on "Oldest first", the row the HTML lights.
		{caption: "Open", build: mb(nil), act: then(150*time.Millisecond, clickAt(50, 17), hoverAt(60, 88), hoverAt(62, 89))},
	}, 6, 180, 100, 0)
	cells[6].x, cells[6].y, cells[6].w, cells[6].h = 0, 100, 1080, 240
	return specimen{name: "menubutton", w: 1080, h: 340, cells: cells}
}

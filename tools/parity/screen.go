package main

// screen.go builds kakel's Sharing page, the screen in mockup/index.html, from gunim's stock widgets. Every colour,
// size and font comes from theme tokens: the app's theme sets gunim's own, the few values gunim has no token for get
// tokens of the app's own, and one-off lengths are theme.Fixed. Nothing here paints: where the mockup has a part no stock widget draws yet, the
// part is left out and a comment names the issue that adds it.

import (
	_ "embed"
	"fmt"
	"image/color"
	"strings"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
	"github.com/marrasen/gunim/widget"
)

// The mockup's colours, from the :root block of mockup/index.html.
var (
	cWin        = hex("#111318")
	cSide       = hex("#15171d")
	cPanel      = hex("#1a1d24")
	cRaised     = hex("#20242d")
	cHover      = hex("#262a34")
	cField      = hex("#0f1115")
	cLine       = hex("#262a33")
	cLineStrong = hex("#323844")
	cInk        = hex("#e8eaef")
	cInk2       = hex("#a2a8b5")
	cInk3       = hex("#7b8291")
	cAccent     = hex("#5b8cff")
	cAccentInk  = hex("#9dbbff")
	cAccentSoft = rgba(91, 140, 255, 0.14)
	cGreen      = hex("#3fbf7f")
	cAmber      = hex("#e5a54b")
	cWhite      = hex("#ffffff")
	cAvatar     = hex("#b4588c")
	cRed        = hex("#ef5b52")
)

// The app's own tokens: inks for text that is quieter than [widget.Ink], and the sidebar's fill.
var (
	inkSoft  = theme.Foreground("sharing.ink.soft", cInk2)
	inkQuiet = theme.Foreground("sharing.ink.quiet", cInk3)
	inkGreen = theme.Foreground("sharing.ink.green", cGreen)
	inkAmber = theme.Foreground("sharing.ink.amber", cAmber)
	inkWhite = theme.Foreground("sharing.ink.white", cWhite)
	sideFill = theme.Color("sharing.side", cSide)
	line     = theme.Color("sharing.line", cLine)
)

// appTheme is the theme the app sets on its window: the mockup's colours, fonts and sizes poured into gunim's
// tokens.
func appTheme() theme.Theme {
	return widget.Dark().With(
		theme.Set(widget.Background, cWin),
		theme.Set(widget.Ink, cInk),
		theme.Set(widget.Accent, cAccent),
		theme.Set(widget.TextSize, 13),
		theme.Set(widget.IconStroke, 1.75),
		theme.Set(widget.ButtonFill, cRaised),
		theme.Set(widget.ButtonHover, cHover),
		theme.Set(widget.ButtonRadius, 8),
		theme.Set(widget.ButtonPadding, 12),
		theme.Set(widget.ButtonHeight, 32),
		theme.Set(widget.ButtonPrimaryFill, cAccent),
		theme.Set(widget.ButtonEdge, cLineStrong),
		theme.Set(widget.ButtonFont, text.Inter(text.SemiBold, false)),
		theme.Set(widget.ButtonGap, 7),
		theme.Set(widget.ButtonQuietFill, color.NRGBA{}),
		theme.Set(widget.ButtonQuietHover, rgba(239, 91, 82, 0.12)),
		theme.Set(widget.ButtonQuietInk, cRed),
		theme.Set(widget.ButtonQuietEdge, hex("#4a2e30")),
		theme.Set(widget.FieldFill, cField),
		theme.Set(widget.FieldBorder, cLineStrong),
		theme.Set(widget.FieldRadius, 8),
		theme.Set(widget.FieldHeight, 34),
		theme.Set(widget.Placeholder, cInk3),
		theme.Set(widget.MenuFill, hex("#252a34")),
		theme.Set(widget.MenuBorder, hex("#3a404d")),
		theme.Set(widget.MenuHot, cAccentSoft),
		theme.Set(widget.MenuHint, cInk3),
		theme.Set(widget.MenuRadius, 10),
		theme.Set(widget.MenuPadding, 5),
		theme.Set(widget.MenuRowHeight, 32),
		theme.Set(widget.MenuRowPadding, 15),
		theme.Set(widget.MenuCaptionSize, 11),
		theme.Set(widget.MenuCaptionFont, text.InterSemiBold()),
		theme.Set(widget.MenuCaptionTracking, 0.04),
		theme.Set(widget.MenuCaptionUpper, true),
		theme.Set(widget.MenuDanger, cRed),
		theme.Set(widget.MenuIconInk, cInk2),
		theme.Set(widget.MenuIconGap, 10),
		theme.Set(widget.CheckSize, 16),
		theme.Set(widget.CheckRadius, 4),
		theme.Set(widget.CheckFont, widget.BoldFont.Default()),
		theme.Set(widget.CheckLineHeight, 18),
		theme.Set(widget.CheckDetailScale, 1),
		theme.Set(widget.CheckBelowGap, 10),
		theme.Set(widget.RadioSide, widget.SideRight),
		theme.Set(widget.RadioSize, 16),
		theme.Set(widget.RadioGap, 12),
		theme.Set(widget.RadioPadding, geom.Insets{Top: 12, Right: 14, Bottom: 12, Left: 14}),
		theme.Set(widget.RadioTint, 0.14),
		theme.Set(widget.RadioFill, cPanel),
		theme.Set(widget.RadioEdge, cLine),
		theme.Set(widget.RadioEdgeChosen, 1.5),
		theme.Set(widget.RadioDetailScale, 12.0/13),
		theme.Set(widget.RadioLineHeight, 17),
		theme.Set(widget.RadioTileInk, cInk2),
		theme.Set(widget.RadioTileChosen, cAccentInk),
		theme.Set(widget.SwitchWidth, 36),
		theme.Set(widget.SwitchHeight, 20),
		theme.Set(widget.SwitchOff, hex("#3a3f4b")),
		theme.Set(widget.SwitchInset, 2),
		theme.Set(widget.Knob, cWhite),
		theme.Set(widget.KnobSize, 18),
		theme.Set(widget.KnobHalo, 4),
		theme.Set(widget.KnobHaloTint, 0.2),
		theme.Set(widget.SliderInset, 0),
		theme.Set(widget.SliderTickMark, hex("#4a5160")),
		theme.Set(widget.SliderTickInk, cInk3),
		theme.Set(widget.SliderTickSize, 12),
		theme.Set(widget.SliderTickGap, 6),
		theme.Set(widget.ChipFill, cRaised),
		theme.Set(widget.ChipHeight, 28),
		theme.Set(widget.ChipSize, 13),
		theme.Set(widget.ChipGap, 7),
		theme.Set(widget.ChipPadding, 10),
		theme.Set(widget.ChipEdge, cLine),
		theme.Set(widget.ChipIconInk, cInk),
		theme.Set(widget.ChipCrossInk, cInk3),
		theme.Set(widget.ChipCrossHover, cInk),
		theme.Set(widget.SegmentedTrack, cField),
		theme.Set(widget.SegmentedHeight, 32),
		theme.Set(widget.SegmentedPadding, 14),
		theme.Set(widget.SegmentedInset, 3),
		theme.Set(widget.SegmentedTrackRadius, 9),
		theme.Set(widget.SegmentedPillRadius, 6),
		theme.Set(widget.SegmentedEdge, cLine),
		theme.Set(widget.SegmentedPill, hex("#343944")),
		theme.Set(widget.SegmentedPillEdge, hex("#454b58")),
		theme.Set(widget.SegmentedPillShadow, rgba(0, 0, 0, 0.4)),
		theme.Set(widget.SegmentedInk, cInk2),
		theme.Set(widget.SegmentedSelectedInk, hex("#f2f3f5")),
		theme.Set(widget.SegmentedSelectedFont, widget.BoldFont.Default()),
		theme.Set(widget.NavRowHeight, 32),
		theme.Set(widget.NavGap, 0),
		theme.Set(widget.NavPadding, 8),
		theme.Set(widget.NavRadius, 7),
		theme.Set(widget.NavSelected, cAccentSoft),
		theme.Set(widget.NavMarkWidth, 0),
		theme.Set(widget.NavSelectedBold, false),
		theme.Set(widget.NavInk, cInk2),
		theme.Set(widget.NavIconInk, cInk3),
		theme.Set(widget.NavSelectedInk, cInk),
		theme.Set(widget.NavSelectedIconInk, cAccentInk),
		theme.Set(widget.NavCaptionHeight, 28),
		theme.Set(widget.NavCaptionGap, 10),
		theme.Set(widget.NavCaptionSize, 11),
		theme.Set(widget.NavCaptionTracking, 0.06),
		theme.Set(widget.NavCaptionIcon, 14),
		theme.Set(widget.NavCaptionInk, cInk3),
		theme.Set(widget.NavBadgeDot, 7),
		theme.Set(widget.NavBadgeDotGap, 5),
		theme.Set(widget.TooltipFill, hex("#2e3440")),
		theme.Set(widget.TooltipInk, cInk),
		theme.Set(widget.TooltipBorder, hex("#3d4452")),
		theme.Set(widget.TooltipSize, 12),
		// CSS's 5 px padding round a 16 px line, of which Inter's ascent and descent take 14.5
		theme.Set(widget.TooltipPadding, geom.Insets{Top: 5.7, Right: 8, Bottom: 5.7, Left: 8}),
		theme.Set(widget.TooltipArrow, 5),
		// The mockup's card stands 8 px over the button, its 5 px arrow in that room.
		theme.Set(widget.TooltipGap, 3),
		// The search field's key hint, as the mockup's .kbd: 11 px words in ink-3 on a 16 px key ringed in line-strong.
		theme.Set(widget.PaletteKeyInk, cInk3),
		theme.Set(widget.PaletteKeyEdge, cLineStrong),
		theme.Set(widget.PaletteKeyHeight, 16),
		theme.Set(widget.DropdownFill, cField),
		theme.Set(widget.DropdownHover, cField),
		theme.Set(widget.DropdownChevron, cInk3),
		theme.Set(widget.CardRadius, 10),
		theme.Set(widget.CardFill, cPanel),
		theme.Set(widget.BadgeHeight, 20),
		theme.Set(widget.BadgeSize, 11),
		theme.Set(widget.BadgeTint, 0.14),
		theme.Set(widget.BadgeFont, text.Inter(text.SemiBold, false)),
		theme.Set(widget.BadgeDot, 7),
		theme.Set(widget.AvatarSize, 20),
		theme.Set(widget.AvatarText, 0.5),
		theme.Set(widget.StatusDotSize, 7),
		theme.Set(widget.StatusHaloTint, 0.13),
		theme.Set(widget.StatusOn, cGreen),
		// The mockup's tabs are 38 px over a 1 px border: 39 in all, the titles centred in the 38 above the rule.
		theme.Set(widget.TabHeight, 39),
		theme.Set(widget.TabPadding, geom.Insets{Left: 11, Right: 11, Bottom: 1}),
		theme.Set(widget.TabRule, cLine),
		theme.Set(widget.TabSelectedFont, widget.BoldFont.Default()),
		theme.Set(widget.TabCountFill, rgba(255, 255, 255, 0.06)),
		theme.Set(widget.TabCountInk, cInk2),
		theme.Set(widget.DividerInk, cLine),
	)
}

// ---- small helpers ----------------------------------------------------------

// row and col are a Flex across and down with gap px between children. A row centres its children down it, as
// the mockup's rows do with align-items: center.
func row(gap float32, kids ...gunim.Node) *widget.Flex {
	f := widget.Row(kids...)
	f.Gap = length(gap)
	return f
}

func col(gap float32, kids ...gunim.Node) *widget.Flex {
	f := widget.Column(kids...)
	f.Gap = length(gap)
	f.Cross = widget.CrossStretch
	return f
}

// fill is a row or a column whose spacer takes the room left, pushing what follows it to the end.
func fill(f *widget.Flex, spacer *widget.Spacer) *widget.Flex { return f.Grow(spacer, 1) }

// pad insets child by top, right, bottom and left px, as CSS padding gives them.
func pad(child gunim.Node, top, right, bottom, left float32) *widget.Pad {
	p := widget.NewPad(child)
	p.Padding = theme.Fixed(geom.Insets{Top: top, Right: right, Bottom: bottom, Left: left})
	return p
}

// tall holds child to h px high, as a CSS height does.
func tall(child gunim.Node, h float32) gunim.Node { return widget.NewSized(child, 0, h) }

// panel is a square box filled with the sidebar's colour, child inset by in, with a line along the sides in sides.
// CSS draws a border inside the box's size, so the padding on a lined side takes the line's 1 px too.
func panel(child gunim.Node, in geom.Insets, sides widget.Sides) *widget.Box {
	b := widget.NewBox(child)
	b.Fill, b.Edge, b.Sides = sideFill, line, sides
	b.Padding = theme.Fixed(lined(in, sides))
	return b
}

// lined adds a 1 px border's room to in on each of sides.
func lined(in geom.Insets, sides widget.Sides) geom.Insets {
	if sides&widget.EdgeTop != 0 {
		in.Top++
	}
	if sides&widget.EdgeRight != 0 {
		in.Right++
	}
	if sides&widget.EdgeBottom != 0 {
		in.Bottom++
	}
	if sides&widget.EdgeLeft != 0 {
		in.Left++
	}
	return in
}

// ruled is child with a 1 px line along sides, as CSS's border-top or border-bottom, and padding in. With no sides
// it has no line.
func ruled(child gunim.Node, in geom.Insets, sides widget.Sides) *widget.Box {
	b := widget.NewBox(child)
	if sides != 0 {
		b.Edge, b.Sides = line, sides
	}
	b.Padding = theme.Fixed(lined(in, sides))
	return b
}

// dot is a status dot in ink, with a halo where halo is set.
func dot(ink theme.Token[color.NRGBA], halo bool) *widget.StatusDot {
	d := widget.NewStatusDot(ink)
	d.Halo = halo
	return d
}

// avatar is a person's round with their initials, in the colour the mockup gives them.
func avatar(name string, fill color.NRGBA) *widget.Avatar {
	a := widget.NewAvatar(name)
	a.Fill = theme.Fixed(fill)
	return a
}

// scoped gives child a theme of its own over the app's, for a part the mockup styles apart from the rest.
func scoped(child gunim.Node, name string, entries ...theme.Entry) gunim.Node {
	return widget.NewThemed(child, theme.Make(name, entries...))
}

// label is a line of text in ink, at the theme's text size.
func label(s string, ink theme.Token[color.NRGBA]) *widget.Label {
	l := widget.NewLabel(s)
	l.Color = ink
	return l
}

// strong is a line of semibold text.
func strong(s string, ink theme.Token[color.NRGBA]) *widget.Label {
	l := label(s, ink)
	l.Face = widget.BoldFont
	return l
}

// sized is a line of text at size px.
func sized(l *widget.Label, size float32) *widget.Label {
	l.Size = theme.Fixed(size)
	return l
}

func length(v float32) theme.Token[float32] { return theme.Fixed(v) }

func glyph(i *icon.Icon, size float32, ink theme.Token[color.NRGBA]) gunim.Node {
	n := widget.NewIcon(i, "")
	n.Size, n.Color = length(size), ink
	return n
}

func hex(s string) color.NRGBA {
	var r, g, b uint8
	_, _ = fmt.Sscanf(strings.TrimPrefix(s, "#"), "%02x%02x%02x", &r, &g, &b)
	return color.NRGBA{R: r, G: g, B: b, A: 0xff}
}

func rgba(r, g, b uint8, a float64) color.NRGBA {
	return color.NRGBA{R: r, G: g, B: b, A: uint8(a*255 + 0.5)}
}

// ---- title bar --------------------------------------------------------------

// titleBar is the window's top row: a menu button, two window tabs, and the sharing state at the right. The
// mockup's window tabs are boxes with a 7 px radius, the open one raised with a ring; stock Chips, which are pills,
// are the closest part.
func titleBar() gunim.Node {
	menu := widget.NewIconButton(icon.SquareTerminal, "Menu")
	menu.Ink = inkSoft
	term := widget.NewChip("", "~/src/gunim")
	term.Icon = icon.Terminal
	term.SetCross(false, nil)
	share := widget.NewChip("", "Sharing")
	share.Icon = icon.Share2
	add := widget.NewIconButton(icon.Plus, "New tab")
	add.Ink = inkSoft

	remote := widget.NewChip("", "Remote access · 1")
	remote.Icon = icon.RadioTower
	remote.SetCross(false, nil)
	live := widget.NewBadge("Sharing · 1 on")
	live.Ink, live.Dot, live.Face = inkGreen, true, widget.Font

	sp := widget.NewSpacer()
	bar := fill(row(6, menu,
		scoped(term, "sharing.tab", theme.Set(widget.ChipFill, color.NRGBA{}), theme.Set(widget.ChipEdge, color.NRGBA{}),
			theme.Set(widget.ChipInk, cInk2), theme.Set(widget.ChipIconInk, cInk2)),
		scoped(share, "sharing.tab.on", theme.Set(widget.ChipEdge, cLineStrong)),
		add, sp,
		scoped(remote, "sharing.pill", theme.Set(widget.ChipFill, cPanel), theme.Set(widget.ChipHeight, 24),
			theme.Set(widget.ChipSize, 12), theme.Set(widget.ChipGap, 6), theme.Set(widget.ChipInk, cInk2),
			theme.Set(widget.ChipIconInk, cInk2)),
		// The live pill matches the pill beside it: 24 px high, 10 px at its ends, 12 px words.
		scoped(live, "sharing.pill.live", theme.Set(widget.BadgeHeight, 24), theme.Set(widget.BadgePadding, 10),
			theme.Set(widget.BadgeSize, 12), theme.Set(widget.BadgeDotGap, 6))), sp)
	bar.Cross = widget.CrossCenter
	b := ruled(bar, geom.Insets{Right: 10, Left: 8}, widget.EdgeBottom)
	b.Height = 40
	return b
}

// ---- sidebar ----------------------------------------------------------------

// person is the row under a share for someone in it now: a round avatar with their initials, their name, and since
// when and how.
func person() gunim.Node {
	name := label("Anna Berg", inkSoft)
	name.LineHeight = 16
	since := sized(label("since 15:23 · via relay", inkQuiet), 12)
	since.LineHeight = 14
	r := row(10, avatar("Anna Berg", cAvatar), col(0, name, since))
	r.Cross = widget.CrossCenter
	return pad(r, 4, 8, 4, 34)
}

func sidebar() gunim.Node {
	mark := widget.NewBox(glyph(icon.Share2, 16, inkWhite))
	mark.Width, mark.Height, mark.Align = 34, 34, widget.AtCenter
	mark.Fill, mark.FillEnd, mark.Radius = theme.Fixed(hex("#3d6fe0")), theme.Fixed(hex("#2b55c0")), theme.Fixed[float32](9)
	brand := pad(row(10,
		mark,
		col(0, sized(strong("Sharing", widget.Ink), 15), sized(label("2 ways in on · 2 people in", inkQuiet), 12)),
	), 2, 6, 14, 6)

	search := widget.NewTextField()
	search.Placeholder, search.Icon, search.KeyHint = "Search shares", icon.Search, "Ctrl K"

	// One list holds every group, so one row is chosen. Captions head the groups, with the room the mockup's .gap
	// gives above them, and the row about Anna is a caption drawn by a node of its own.
	nav := widget.NewNavList(
		widget.NavItem{Label: "Shares", Caption: true, Trail: icon.Plus},
		widget.NavItem{Label: "Everything", Icon: icon.Monitor, Badge: "1 in", BadgeDot: true, BadgeInk: inkGreen,
			BadgeFace: widget.BoldFont},
		widget.NavItem{Label: "Pair work", Icon: icon.Share2, Badge: "Anna in", BadgeInk: inkAmber,
			BadgeFace: widget.BoldFont},
		widget.NavItem{Label: "Anna Berg, since 15:23 via relay", Caption: true, Node: person()},
		widget.NavItem{Label: "Demo for Kim", Icon: icon.Share2, Badge: "Off", BadgeInk: inkQuiet},
		widget.NavItem{Label: "Window links", Icon: icon.Globe},
		widget.NavItem{Label: "Share with an agent", Icon: icon.Bot},
		widget.NavItem{Label: "People", Caption: true, Trail: icon.Plus},
		widget.NavItem{Label: "marcus@laptop", Icon: icon.KeyRound},
		widget.NavItem{Label: "Anna Berg", Icon: icon.User},
		widget.NavItem{Label: "Set up", Caption: true},
		widget.NavItem{Label: "Relays", Icon: icon.Server, Count: 2, BadgeInk: inkSoft},
		widget.NavItem{Label: "Tunnels with ssh", Icon: icon.Network},
	)
	nav.Label = "Shares"
	nav.SetSelected(2, nil)

	// The mockup's stop is a quiet danger button: red words and a dark red ring on no fill, 34 px high.
	stop := widget.NewButton("Stop all sharing")
	stop.Icon, stop.Kind = icon.Power, widget.ButtonQuietDanger
	stopped := scoped(stop, "sharing.stop", theme.Set(widget.ButtonHeight, 34))

	sp := widget.NewSpacer()
	body := fill(col(0, brand, pad(search, 0, 2, 14, 2), nav, sp, stopped), sp)
	side := panel(body, geom.Insets{Top: 14, Right: 10, Bottom: 12, Left: 10}, widget.EdgeRight)
	side.Width = 252
	return side
}

// ---- header and tabs ----------------------------------------------------------

func header() gunim.Node {
	title := sized(strong("Pair work", widget.Ink), 20)
	title.Tracking, title.LineHeight = -0.01, 26
	live := widget.NewBadge("Live")
	live.Ink, live.Dot = inkGreen, true
	on := widget.NewSwitch("")
	on.SetChecked(true, nil)
	// The ··· button's menu is open: it holds its open look, as ContextMenu.ToggleBy holds it in an app, which rings it
	// in the accent as the mockup does.
	more := widget.NewIconButton(icon.Ellipsis, "More")
	more.Ghost = false
	more.SetOpen(true, nil)

	sp := widget.NewSpacer()
	titleRow := fill(row(12, title, live, sp, label("Share on", inkSoft), on,
		pad(more, 0, 0, 0, 6)), sp)
	status := row(8, dot(theme.Token[color.NRGBA]{}, true), label("On through", inkSoft), strong("relay.example.com", widget.Ink),
		label("·", inkQuiet), label("1 person in", inkSoft), label("·", inkQuiet), label("opened 2 hours ago", inkSoft))
	status.Cross = widget.CrossCenter
	return pad(col(4, tall(titleRow, 32), status), 20, 28, 0, 28)
}

// page is the Access tab: the four sections, scrolled. newLink is the "New link" button, which the tooltip points
// at.
func page(newLink gunim.Node) (scroll *widget.Scroll, content gunim.Node) {
	sections := col(0, sectionReach(), sectionWho(newLink), sectionLinks(), sectionGet())
	// The page's controls stand 12 px from their words; the sidebar's rows keep 10.
	gap := widget.NewThemed(sections, theme.Make("sharing.page", theme.Set(widget.ControlGap, 12)))
	content = pad(gap, 20, 28, 32, 28)
	return widget.NewScroll(content), content
}

// tabs is the row of tabs over the page, a bar alone, as the page under it is the app's. Its titles are ink-2 and
// its icons 14 px, 7 px from the words, and People's count sits in an 18 px badge.
func tabs() gunim.Node {
	t := widget.NewTabBar("Access", "People", "What they get", "Activity")
	t.Icons = []*icon.Icon{icon.ShieldCheck, icon.Users, icon.Folder, icon.Activity}
	t.Counts = []int{0, 1}
	t.Inset = length(28)
	return widget.NewThemed(t, theme.Make("sharing.tabs",
		theme.Set(widget.Placeholder, cInk2), theme.Set(widget.IconSize, 14), theme.Set(widget.IconGap, 7),
		theme.Set(widget.BadgeHeight, 18), theme.Set(widget.BadgePadding, 6), theme.Set(widget.BadgeSize, 11)))
}

// ---- sections -----------------------------------------------------------------

// section is a titled part of the page: the title and what it is for on the left, its controls on the right, a
// line under it unless it is the last.
func section(title, desc string, body gunim.Node, last bool) gunim.Node {
	about := sized(label(desc, inkQuiet), 13)
	about.LineHeight = 18
	left := widget.NewSized(col(4, sized(strong(title, widget.Ink), 15), about), 220, 0)
	r := row(28, left, body).Grow(body, 1)
	r.Cross = widget.CrossStart
	if last {
		return pad(r, 0, 0, 20, 0)
	}
	return pad(ruled(r, geom.Insets{Bottom: 20}, widget.EdgeBottom), 0, 0, 20, 0)
}

func sectionReach() gunim.Node {
	// Two cards side by side in equal widths, each as tall as the taller, as the mockup's grid-template-columns:
	// 1fr 1fr. The chosen card has an accent ring and the accent's soft fill.
	choices := widget.NewRadioGroup(
		widget.RadioItem{Label: "Through a relay", Detail: "From anywhere. The relay passes bytes along and can't read them.",
			Icon: icon.RadioTower},
		widget.RadioItem{Label: "A port on this network", Detail: "Same network, or a VPN such as Tailscale.", Icon: icon.Wifi},
	)
	choices.Axis = widget.Horizontal
	choices.Tooltip = "Where they reach it"
	relay := widget.NewDropdown([]widget.MenuItem{{Label: "relay.example.com", Icon: icon.Server, Hint: "12 ms · Stockholm"}})
	// The closed drop-down's icon is ink-3, quieter than the menu's.
	relayed := scoped(relay, "sharing.relay", theme.Set(widget.MenuIconInk, cInk3))
	body := col(0, choices, pad(sized(label("Relay", inkSoft), 12), 14, 0, 6, 0), relayed)
	return section("Where they reach it", "How another kakel finds this one.", body, false)
}

// option is a checked way in: its checkbox with a line on what it does under the title, what goes with it under
// that, and what stands at its right. Every option but the first has a line over it.
func option(title, desc string, below, right gunim.Node, first bool) gunim.Node {
	c := widget.NewCheckbox(title)
	c.SetChecked(true, nil)
	c.Detail, c.Below = desc, below
	var n gunim.Node = c
	if right != nil {
		// What goes with the option stands in the middle of the row, as the mockup's .oa { align-self: center }.
		r := row(12, c, right).Grow(c, 1).Align(right, widget.CrossCenter)
		r.Cross = widget.CrossStart
		n = r
	}
	// The first option has no room over it, as the mockup's style="padding-top:0".
	in, sides := geom.Insets{Bottom: 10}, widget.Sides(0)
	if !first {
		in.Top, sides = 10, widget.EdgeTop
	}
	return ruled(n, in, sides)
}

func smallButton(i *icon.Icon, s string) gunim.Node {
	b := widget.NewButton(s)
	b.Icon, b.IconInk, b.Small = i, inkSoft, true
	return b
}

func sectionWho(newLink gunim.Node) gunim.Node {
	anna := widget.NewChip("", "Anna Berg")
	anna.Lead = avatar("Anna Berg", cAvatar)
	add := widget.NewChip("", "Add a person")
	add.Icon = icon.Plus
	add.SetCross(false, nil)
	// The mockup's add chip is a ring on no fill, its words and icon in ink-2.
	adding := scoped(add, "sharing.add", theme.Set(widget.ChipFill, color.NRGBA{}), theme.Set(widget.ChipEdge, cLineStrong),
		theme.Set(widget.ChipPadding, 8), theme.Set(widget.ChipInk, cInk2), theme.Set(widget.ChipIconInk, cInk2))

	words := sized(label("QW7P-3XKD", widget.Ink), 15)
	words.Face = widget.MonoFont
	code := widget.NewBox(words)
	code.Fill, code.Edge, code.Radius = widget.FieldFill, line, theme.Fixed[float32](8)
	code.Padding = theme.Fixed(geom.Insets{Left: 10, Right: 10})
	code.Height, code.Align = 28, widget.AtLeft

	body := col(0,
		option("People you know", "Their kakel's key, remembered when you let them in.", row(8, anna, adding), nil, true),
		option("A code", "Typed into Connect to Another kakel. Lasts until you make a new one.",
			row(10, code, smallButton(icon.Copy, "Copy"), smallButton(icon.RefreshCw, "New code")), nil, false),
		option("One-time links", "Each lets one person in, once.", nil, newLink, false),
		option("Ask me each time", "kakel asks before anyone gets in, known people too.", nil, nil, false),
	)
	return section("Who may come in", "Any of these lets a person in. Turn off the ones you don't use.", body, false)
}

func sectionLinks() gunim.Node {
	s := widget.NewSlider(0, 1)
	s.SetValue(.34, nil)
	s.Ticks = []widget.SliderTick{{At: 0, Label: "1 min"}, {At: 0.34, Label: "15 min"}, {At: 0.67, Label: "1 hour"},
		{At: 1, Label: "1 day"}}
	// The slider's row is as tall as the 30 px figure beside it, its track the line-strong colour, and its labels
	// under it.
	slider := widget.NewThemed(s, theme.Make("sharing.slider",
		theme.Set(widget.ControlHeight, 30), theme.Set(widget.SwitchOff, cLineStrong)))
	figure := strong("15 min", widget.Ink)
	figure.Features, figure.LineHeight, figure.Align = "tnum", 30, text.AlignCenter
	value := widget.NewSized(figure, 60, 0)
	// The figure stands beside the slider's row, above its labels.
	r := row(14, slider, value).Grow(slider, 1).Align(value, widget.CrossStart)
	r.Cross = widget.CrossStart
	body := pad(r, 4, 0, 0, 0)
	return section("Links last", "A link nobody opens stops working after this.", body, false)
}

func sectionGet() gunim.Node {
	seg := widget.NewSegmented("Everything", "Pick windows", "Read only")
	seg.Fit = true
	r := row(0, seg, widget.NewSpacer())
	return section("What they get", "Everything they see, they see live.", r, true)
}

// ---- footer and menu ----------------------------------------------------------

func footer() gunim.Node {
	discard := widget.NewButton("Discard")
	discard.Ghost, discard.Face, discard.Ink = true, widget.Font, inkSoft
	save := widget.NewButton("Save changes")
	save.Kind = widget.ButtonPrimary
	sp := widget.NewSpacer()
	note := row(8, dot(inkAmber, false), label("You changed 2 things", inkSoft))
	note.Cross = widget.CrossCenter
	r := fill(row(10, note, sp, discard, save), sp)
	r.Cross = widget.CrossCenter
	b := panel(r, geom.Insets{Right: 28, Left: 28}, widget.EdgeTop)
	b.Height = 56
	return b
}

// moreMenu is the menu the header's ··· button opens, drawn open as the mockup shows it.
func moreMenu() *widget.Menu {
	m := widget.NewMenu([]widget.MenuItem{
		{Label: "Pair work", Caption: true},
		{Label: "Rename", Icon: icon.Pencil, Hint: "F2"},
		{Label: "Copy invite link", Icon: icon.Link, Hint: "Ctrl L"},
		{Label: "Duplicate", Icon: icon.CopyPlus},
		{Label: "Share settings…", Icon: icon.Settings},
		{Label: "Delete share", Icon: icon.Trash2, Break: true, Danger: true},
	})
	m.MinWidth = 236
	m.Highlight(2)
	return m
}

// sharing is the screen and the parts of it the app finds again once it is laid out.
type sharing struct {
	root *widget.Overlay
	// tip is the tooltip over newLink, the "New link" button.
	tip     *widget.Tip
	newLink gunim.Node
	// scroll is the Access page's view and content what it scrolls.
	scroll  *widget.Scroll
	content gunim.Node
}

// screen is the whole window: the title bar over the sidebar and the page, and the open menu and the tooltip over
// "New link" over them where the mockup has them. The menu's card stands 28 px in from the right and 136 px down. A
// real app opens the menu from its button.
func screen() *sharing {
	s := &sharing{newLink: smallButton(icon.Link, "New link"), tip: newLinkTip()}
	s.scroll, s.content = page(s.newLink)
	access := s.scroll
	main := col(0, header(), pad(tabs(), 16, 0, 0, 0), access, footer())
	main.Grow(access, 1)
	body := row(0, sidebar(), main).Grow(main, 1)
	body.Cross = widget.CrossStretch
	page := col(0, titleBar(), body)
	page.Grow(body, 1)
	// The menu's and the tooltip's boxes hold their cards with the margin for their shadows round them. The tooltip
	// starts where the mockup's stands in the window, and anchorTip moves it over the button once the button is drawn.
	m := widget.MenuMargin.Default()
	s.root = widget.NewOverlay(page).
		Add(moreMenu(), widget.AtTopRight, geom.Pt(-28+m, 136-m)).
		Add(s.tip, widget.AtTopRight, geom.Pt(-28+m, 545-m))
	return s
}

// anchorTip puts the tooltip over the "New link" button where it was last drawn, as the mockup's tooltip stands:
// its card's right edge on the button's, and its arrow's point [widget.TooltipGap] over the button's top. It reports
// whether the button and the tooltip have been drawn.
func (s *sharing) anchorTip(u *gunim.UI) bool {
	b, ok := u.Bounds(s.newLink)
	if !ok {
		return false
	}
	box, ok := u.Bounds(s.tip)
	if !ok {
		return false
	}
	th := u.Theme()
	m := s.tip.PopupPadding().Left
	card := box.Size().H - 2*m
	at := geom.Pt(b.Max.X-box.Size().W+m, b.Min.Y-widget.TooltipGap.Get(th)-widget.TooltipArrow.Get(th)-card-m)
	s.root.Place(s.tip, widget.AtTopLeft, at, nil)
	return true
}

// newLinkTip is the tooltip over "New link", its arrow pointing down at the button 27 px in from the card's right. A
// real app shows it as the pointer rests on the button; here it stays, as the mockup draws it.
func newLinkTip() *widget.Tip {
	tip := widget.NewTip("Works once, for 15 minutes")
	tip.Arrow, tip.ArrowAt = widget.TipArrowDown, -27
	return tip
}

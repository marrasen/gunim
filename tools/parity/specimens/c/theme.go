package main

// theme.go holds the specimens' theme: the parity mockup's colours, fonts and sizes poured into gunim's tokens, as
// tools/parity's port pours them, for the tokens the widgets of part A read.

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
	"github.com/marrasen/gunim/widget"
)

// The mockup's colours, from the :root block of html/a.css.
var (
	cWin        = hex("#111318")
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
	cRed        = hex("#ef5b52")
	cGreen      = hex("#3fbf7f")
	cAmber      = hex("#e5a54b")
	cWhite      = hex("#ffffff")
	cSide       = hex("#15171d")
	cMenu       = hex("#252a34")
	cMenuLine   = hex("#3a404d")
	cDialog     = hex("#1c1f27")
)

// The app's own tokens: inks quieter than [widget.Ink], and the red of an error.
var (
	inkSoft  = theme.Foreground("specimen.ink.soft", cInk2)
	inkQuiet = theme.Foreground("specimen.ink.quiet", cInk3)
	inkRed   = theme.Foreground("specimen.ink.red", cRed)
	inkGreen = theme.Foreground("specimen.ink.green", cGreen)
	inkAmber = theme.Foreground("specimen.ink.amber", cAmber)
)

// appTheme is the theme the specimens' window sets.
func appTheme() theme.Theme {
	return widget.Dark().With(
		// Every motion lands at once: the specimens are still pictures, and under load the dev box draws about a
		// frame a second, of which a spring takes 100 ms at most. A held HoldButton fills on the clock all the same.
		theme.Set(theme.Scale, 0),
		theme.Set(widget.Background, cWin),
		theme.Set(widget.Ink, cInk),
		theme.Set(widget.SectionChevronInk, cInk3),
		theme.Set(widget.Accent, cAccent),
		theme.Set(widget.TextSize, 13),
		theme.Set(widget.IconStroke, 1.75),
		theme.Set(widget.CaretBlink, 0),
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
		theme.Set(widget.ButtonDangerFill, hex("#d9483f")),
		theme.Set(widget.ButtonDangerHover, hex("#e5554c")),
		theme.Set(widget.FieldFill, cField),
		theme.Set(widget.FieldBorder, cLineStrong),
		theme.Set(widget.FieldRadius, 8),
		theme.Set(widget.FieldHeight, 34),
		theme.Set(widget.Placeholder, cInk3),
		theme.Set(widget.Selection, rgba(91, 140, 255, 0.35)),
		theme.Set(widget.LinkInk, cAccentInk),
		theme.Set(widget.MenuFill, hex("#252a34")),
		theme.Set(widget.MenuBorder, hex("#3a404d")),
		theme.Set(widget.MenuHot, cAccentSoft),
		theme.Set(widget.MenuHint, cInk3),
		theme.Set(widget.MenuRadius, 10),
		theme.Set(widget.MenuPadding, 5),
		theme.Set(widget.MenuRowHeight, 32),
		theme.Set(widget.MenuRowPadding, 10),
		theme.Set(widget.MenuDanger, cRed),
		theme.Set(widget.MenuCheckInk, cAccentInk),
		theme.Set(widget.ButtonChevron, cInk3),
		// An icon alone on a toolbar or a menu button rests in --ink-2 and brightens to --ink, and an active button
		// is --accent-soft, edged in the accent at 55%, with --accent-ink words.
		theme.Set(widget.ButtonIconInk, cInk2),
		theme.Set(widget.ButtonActiveFill, cAccentSoft),
		theme.Set(widget.ButtonActiveEdge, rgba(91, 140, 255, 0.55)),
		theme.Set(widget.ButtonActiveInk, cAccentInk),
		theme.Set(widget.SwitchWidth, 36),
		theme.Set(widget.SwitchHeight, 20),
		theme.Set(widget.SwitchOff, hex("#3a3f4b")),
		theme.Set(widget.SwitchInset, 2),
		theme.Set(widget.Knob, cWhite),
		theme.Set(widget.KnobSize, 18),
		theme.Set(widget.TooltipFill, hex("#2e3440")),
		theme.Set(widget.TooltipInk, cInk),
		theme.Set(widget.CardRadius, 10),
		theme.Set(widget.CardFill, cPanel),
		theme.Set(widget.DividerInk, cLine),
		theme.Set(widget.CheckFont, widget.Font.Default()),
		theme.Set(widget.SliderInset, 0),
		theme.Set(widget.ControlHeight, 32),
		theme.Set(widget.ChipHover, cHover),
		theme.Set(widget.BadgeHeight, 20),
		theme.Set(widget.BadgeSize, 11),
		theme.Set(widget.BadgeFont, text.Inter(text.SemiBold, false)),
		theme.Set(widget.NavSelected, cAccentSoft),
		theme.Set(widget.NavHover, rgba(255, 255, 255, 0.05)),
		theme.Set(widget.NavSelectedInk, cAccentInk),
		theme.Set(widget.CaptionInk, cInk3),
		// The window's own parts, part C's.
		theme.Set(widget.DialogFill, cDialog),
		theme.Set(widget.DialogBorder, cMenuLine),
		theme.Set(widget.DialogShadow, rgba(0, 0, 0, 0.5)),
		theme.Set(widget.DialogShadows, []paint.Shadow{
			{Offset: geom.Pt(0, 2), Blur: 6, Color: rgba(0, 0, 0, 0.3)},
			{Offset: geom.Pt(0, 16), Blur: 48, Color: rgba(0, 0, 0, 0.5)},
		}),
		theme.Set(widget.DialogCloseInk, cInk3),
		theme.Set(widget.DialogDangerTint, rgba(239, 91, 82, 0.14)),
		theme.Set(widget.SheetFill, cDialog),
		theme.Set(widget.SheetEdge, cMenuLine),
		theme.Set(widget.SheetShadow, paint.Shadow{Offset: geom.Pt(0, -8), Blur: 32, Color: rgba(0, 0, 0, 0.4)}),
		theme.Set(widget.DrawerFill, cSide),
		theme.Set(widget.DrawerEdge, cLine),
		theme.Set(widget.DrawerCountFill, rgba(255, 255, 255, 0.06)),
		theme.Set(widget.DrawerCountInk, cInk2),
		theme.Set(widget.Scrim, rgba(0, 0, 0, 0.5)),
		// A plain dim scrim, as the HTML has. The blur also costs the dev box's software renderer seconds a frame,
		// past the 2 s a shot waits.
		theme.Set(widget.DialogBackdrop, 0),
		theme.Set(widget.DialogRadius, 12),
		theme.Set(widget.DialogPadding, 20),
		theme.Set(widget.DialogWidth, 400),
		theme.Set(widget.DialogGap, 8),
		theme.Set(widget.DialogProblem, cRed),
		theme.Set(widget.DialogDangerInk, cRed),
		theme.Set(widget.MenubarFill, cSide),
		theme.Set(widget.MenubarHot, rgba(255, 255, 255, 0.07)),
		// The title bar's title is 12.5 px, and a menu's title is padded 9 px each side. The inks are left to
		// derive from the ink and the bar's fill, as the HTML's --ink-2 is close to.
		theme.Set(widget.TitleBarTitleSize, 12.5),
		theme.Set(widget.MenubarPadding, 9),
		theme.Set(widget.ToolbarFill, cMenu),
		theme.Set(widget.ToolbarBorder, cMenuLine),
		theme.Set(widget.ToolbarShadow, rgba(0, 0, 0, 0.45)),
		theme.Set(widget.ToolbarRadius, 10),
		theme.Set(widget.ToolbarPadding, geom.Uniform(4)),
		theme.Set(widget.ToolbarGap, 2),
		theme.Set(widget.ToolbarShadows, []paint.Shadow{{Offset: geom.Pt(0, 6), Blur: 16, Color: rgba(0, 0, 0, 0.4)}}),
		theme.Set(widget.ToolbarButtonSize, 30),
		theme.Set(widget.BarBadgeFill, cRed),
		theme.Set(widget.BarBadgeHeight, 16),
		theme.Set(widget.BarBadgeSize, 10),
		theme.Set(widget.BarRailGap, 6),
		theme.Set(widget.BarPillWidth, 52),
		theme.Set(widget.BarPillHeight, 30),
		theme.Set(widget.BarIconSize, 20),
		theme.Set(widget.BarLabelSize, 11.5),
		theme.Set(widget.ToastInfoInk, cAccent),
		theme.Set(widget.ToastSuccessInk, cGreen),
		theme.Set(widget.ToastWarningInk, cAmber),
		theme.Set(widget.ToastErrorInk, cRed),
		theme.Set(widget.ToastFill, cRaised),
		theme.Set(widget.ToastHover, cMenu),
		theme.Set(widget.ToastEdge, cMenuLine),
		theme.Set(widget.ToastBodyInk, cInk2),
		theme.Set(widget.ToastBodySize, 12.5),
		theme.Set(widget.ToastCloseInk, cInk3),
		theme.Set(widget.ToastShadows, []paint.Shadow{
			{Offset: geom.Pt(0, 10), Blur: 28, Color: rgba(0, 0, 0, 0.45)},
			{Offset: geom.Pt(0, 2), Blur: 6, Color: rgba(0, 0, 0, 0.25)},
		}),
		theme.Set(widget.CardPadding, geom.Insets{Top: 12, Right: 14, Bottom: 12, Left: 14}),
		theme.Set(widget.SliderRowInk, cInk2),
		theme.Set(widget.SliderRowActive, cAccentSoft),
		theme.Set(widget.SliderRowSize, 13),
		theme.Set(widget.SliderRowLabel, 100),
		theme.Set(widget.SliderRowValue, 52),
		theme.Set(widget.SliderRowResetHover, rgba(255, 255, 255, 0.07)),
		theme.Set(widget.SliderRowResetRadius, 6),
	)
}

func hex(s string) color.NRGBA {
	var r, g, b uint8
	_, _ = fmt.Sscanf(strings.TrimPrefix(s, "#"), "%02x%02x%02x", &r, &g, &b)
	return color.NRGBA{R: r, G: g, B: b, A: 0xff}
}

func rgba(r, g, b uint8, a float64) color.NRGBA {
	return color.NRGBA{R: r, G: g, B: b, A: uint8(a*255 + 0.5)}
}

func label(s string, ink theme.Token[color.NRGBA]) *widget.Label {
	l := widget.NewLabel(s)
	l.Color = ink
	return l
}

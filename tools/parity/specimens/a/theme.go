package main

// theme.go holds the specimens' theme: the parity mockup's colours, fonts and sizes poured into gunim's tokens, as
// tools/parity's port pours them, for the tokens the widgets of part A read.

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/marrasen/gunim"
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
	cWhite      = hex("#ffffff")
)

// The app's own tokens: inks quieter than [widget.Ink], and the red of an error.
var (
	inkSoft  = theme.Foreground("specimen.ink.soft", cInk2)
	inkQuiet = theme.Foreground("specimen.ink.quiet", cInk3)
	inkRed   = theme.Foreground("specimen.ink.red", cRed)
)

// appTheme is the theme the specimens' window sets.
func appTheme() theme.Theme {
	return widget.Dark().With(
		theme.Set(widget.Background, cWin),
		theme.Set(widget.Ink, cInk),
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
		theme.Set(widget.FieldFill, cField),
		theme.Set(widget.FieldBorder, cLineStrong),
		theme.Set(widget.FieldRadius, 8),
		theme.Set(widget.FieldHeight, 34),
		theme.Set(widget.FieldLine, 18),
		theme.Set(widget.NumberStepLine, cLine),
		theme.Set(widget.Placeholder, cInk3),
		theme.Set(widget.Selection, rgba(91, 140, 255, 0.35)),
		theme.Set(widget.LinkInk, cAccentInk),
		theme.Set(widget.LinkHover, hex("#bccfff")),
		theme.Set(widget.LinkPress, hex("#7fa2f5")),
		theme.Set(widget.LinkDisabled, cInk3),
		theme.Set(widget.CodeFill, cField),
		theme.Set(widget.InlineCodeEdge, cLine),
		theme.Set(widget.MenuFill, hex("#252a34")),
		theme.Set(widget.MenuBorder, hex("#3a404d")),
		theme.Set(widget.MenuHot, cAccentSoft),
		theme.Set(widget.MenuHint, cInk3),
		theme.Set(widget.MenuRadius, 10),
		theme.Set(widget.MenuPadding, 5),
		theme.Set(widget.MenuRowHeight, 32),
		theme.Set(widget.MenuRowPadding, 10),
		theme.Set(widget.MenuCaptionSize, 11),
		theme.Set(widget.MenuCaptionFont, text.Inter(text.SemiBold, false)),
		theme.Set(widget.MenuCaptionTracking, 0.04),
		theme.Set(widget.MenuCaptionUpper, true),
		theme.Set(widget.TableHeaderSize, 11),
		theme.Set(widget.TableHeaderFont, text.Inter(text.SemiBold, false)),
		theme.Set(widget.TableHeaderTracking, 0.04),
		theme.Set(widget.TableHeaderUpper, true),
		theme.Set(widget.GridIconGap, 10),
		theme.Set(widget.CompleteTriggerInk, cAccentInk),
		theme.Set(widget.PaletteHint, cInk3),
		theme.Set(widget.PaletteRowHeight, 36),
		theme.Set(widget.PaletteQueryHeight, 48),
		theme.Set(widget.PaletteMarkInk, cAccentInk),
		theme.Set(widget.PaletteKeyInk, cInk3),
		theme.Set(widget.PaletteKeyEdge, cLineStrong),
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
		theme.Set(widget.KeyboardFill, hex("#15171d")),
		theme.Set(widget.KeyboardCharFill, hex("#2a2f3a")),
		theme.Set(widget.KeyboardKeyFill, hex("#1f232b")),
		theme.Set(widget.KeyboardKeyPressed, hex("#3b4252")),
		theme.Set(widget.KeyboardKeyEdge, cLineStrong),
		theme.Set(widget.KeyboardRadius, 7),
		theme.Set(widget.ColorPickerCheckLight, hex("#3a3f4b")),
		theme.Set(widget.ColorPickerCheckDark, hex("#262a33")),
		theme.Set(widget.ColorHexInk, cInk2),
		theme.Set(widget.PinDotEdge, cLineStrong),
		theme.Set(widget.PinKeyPressed, hex("#2e3440")),
		theme.Set(widget.PinKeyEdge, cLine),
		theme.Set(widget.PinDeleteInk, cInk2),
		theme.Set(widget.PinWaitInk, cRed),
		theme.Set(widget.FormLabelInk, cInk2),
		theme.Set(widget.FormLabelFont, text.Inter(text.Medium, false)),
		theme.Set(widget.FormRowGap, 14),
		theme.Set(widget.FormLabelGap, 16),
	)
}

// scoped gives child a theme of its own over the app's, as an app does for one part styled apart.
func scoped(child gunim.Node, name string, entries ...theme.Entry) gunim.Node {
	return widget.NewThemed(child, theme.Make(name, entries...))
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

package main

// theme.go holds the specimens' look: the Sharing mockup's palette, poured into gunim's tokens where gunim has
// one, and into tokens of the specimens' own for the inks gunim has no token for. html/kit.css holds the same values.

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/theme"
	"github.com/marrasen/gunim/widget"
)

// The palette, from the :root block of html/kit.css.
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
	cFocus      = rgba(91, 140, 255, 0.75)
	cRowHover   = rgba(255, 255, 255, 0.04)
	cZebra      = rgba(255, 255, 255, 0.018)
	cGreen      = hex("#3fbf7f")
	cAmber      = hex("#e5a54b")
	cRed        = hex("#ef5b52")
)

// The specimens' own tokens.
var (
	inkSoft   = theme.Foreground("specimen.ink.soft", cInk2)
	inkQuiet  = theme.Foreground("specimen.ink.quiet", cInk3)
	inkOff    = theme.Foreground("specimen.ink.off", rgba(123, 130, 145, 0.55))
	inkAccent = theme.Foreground("specimen.ink.accent", cAccentInk)
	inkAmber  = theme.Foreground("specimen.ink.amber", cAmber)
	inkRed    = theme.Foreground("specimen.ink.red", cRed)
	panelFill = theme.Color("specimen.panel", cPanel)
	raised    = theme.Color("specimen.raised", cRaised)
	winFill   = theme.Color("specimen.win", cWin)
	line      = theme.Color("specimen.line", cLine)
	zebra     = theme.Color("specimen.zebra", cZebra)
	chipInfo  = theme.Color("specimen.chip.info", rgba(255, 255, 255, 0.06))
	chipWarn  = theme.Color("specimen.chip.warn", rgba(229, 165, 75, 0.14))
	chipErr   = theme.Color("specimen.chip.err", rgba(239, 91, 82, 0.14))
)

// appTheme is the theme the specimens' windows set: the palette in gunim's tokens, and each widget's sizes and
// inks set to the HTML's where the widget has a token for them.
func appTheme() theme.Theme {
	return widget.Dark().With(
		theme.Set(widget.Background, cWin),
		theme.Set(widget.Ink, cInk),
		theme.Set(widget.Accent, cAccent),
		theme.Set(widget.Placeholder, cInk3),
		theme.Set(widget.TextSize, 13),
		theme.Set(widget.IconStroke, 1.75),

		// List and Reorder.
		theme.Set(widget.ListSpacing, 2),
		theme.Set(widget.RowRadius, 7),
		theme.Set(widget.RowHover, cRowHover),
		theme.Set(widget.RowCursor, cFocus),
		theme.Set(widget.ReorderLift, cHover),
		theme.Set(widget.ReorderLiftEdge, cLineStrong),
		theme.Set(widget.ReorderSlot, cLine),

		// Table. The header's tokens are shared with DataGrid, and the rows' with every view of rows.
		theme.Set(widget.TableRowHeight, 29),
		theme.Set(widget.TableHeader, cInk3),
		theme.Set(widget.TableHeaderRule, cLine),
		theme.Set(widget.TableStrong, cInk),
		theme.Set(widget.TableCellPadding, 10),
		theme.Set(widget.RowHover, cRowHover),
		theme.Set(widget.RowSelect, cAccentSoft),
		theme.Set(widget.RowSelectIdle, rgba(255, 255, 255, 0.07)),
		theme.Set(widget.RowCursor, cFocus),
		theme.Set(widget.FocusWidth, 1.5),
		theme.Set(widget.FocusGroupRadius, 10),

		// DataGrid.
		theme.Set(widget.GridRowHeight, 26),
		theme.Set(widget.TableHeaderHeight, 32),
		theme.Set(widget.GridCellPadding, 10),
		theme.Set(widget.ScrollbarColor, rgba(255, 255, 255, 0.16)),
		theme.Set(widget.GridBarWidth, 12),

		// Tree.
		theme.Set(widget.TreeRowHeight, 28),
		theme.Set(widget.TreeIndent, 16),
		theme.Set(widget.TreeGuide, rgba(255, 255, 255, 0.07)),
		theme.Set(widget.TreeBranch, cAccentInk),

		// TileGrid.
		theme.Set(widget.TileGap, 8),
		theme.Set(widget.TilePadding, 0),
		theme.Set(widget.TileRadius, 9),

		// Histogram.
		theme.Set(widget.HistogramFill, cField),
		theme.Set(widget.HistogramHeight, 96),
		// The HTML leaves 8 px over the tallest count and lifts a count of zero 4 px off the floor.
		theme.Set(widget.HistogramInset, geom.Insets{Top: 8, Bottom: 4}),
		theme.Set(widget.HistogramRed, rgba(239, 91, 82, 0.55)),
		theme.Set(widget.HistogramGreen, rgba(63, 191, 127, 0.55)),
		theme.Set(widget.HistogramBlue, rgba(91, 140, 255, 0.6)),
		theme.Set(widget.HistogramEdge, cLine),
		// The HTML's canvas sets a count of zero 4 px over the floor, and the tallest 8 px under the top.
		theme.Set(widget.HistogramInset, geom.Insets{Top: 8, Bottom: 4}),
		theme.Set(widget.DropZoneFill, cPanel),
		theme.Set(widget.DropZoneEdge, cLineStrong),
		theme.Set(widget.ProgressFillDisabled, cInk3),

		// Progress. A paused bar fades to half, as the HTML's .p.off does.
		theme.Set(widget.FaintOpacity, 0.5),
		theme.Set(widget.ProgressTrack, rgba(255, 255, 255, 0.08)),
		theme.Set(widget.ProgressHeight, 6),

		// Scroll: the HTML fades nothing at the edges, keeps a quiet thumb at rest 3 px in from the edge, and lights
		// it over a faint 14 px track under the pointer.
		theme.Set(widget.ScrollbarWidth, 6),
		theme.Set(widget.ScrollbarGrabWidth, 8),
		theme.Set(widget.ScrollbarInset, 3),
		theme.Set(widget.ScrollbarRest, rgba(255, 255, 255, 0.16)),
		theme.Set(widget.ScrollbarHover, rgba(255, 255, 255, 0.34)),
		theme.Set(widget.ScrollbarTrack, rgba(255, 255, 255, 0.03)),
		theme.Set(widget.ScrollbarTrackEdge, cLine),
		theme.Set(widget.ScrollFade, 0),

		// Split: the panes meet at a 1 px line, as the HTML's do, with a 5 by 28 grip in the accent.
		theme.Set(widget.SplitGap, 1),
		theme.Set(widget.SplitLine, cLineStrong),
		theme.Set(widget.SplitHot, cAccent),
		theme.Set(widget.SplitHandle, cAccent),
	)
}

// pad is the room a CSS padding gives.
func pad(top, right, bottom, left float32) theme.Token[geom.Insets] {
	return theme.Fixed(geom.Insets{Top: top, Right: right, Bottom: bottom, Left: left})
}

func hex(s string) color.NRGBA {
	var r, g, b uint8
	_, _ = fmt.Sscanf(strings.TrimPrefix(s, "#"), "%02x%02x%02x", &r, &g, &b)
	return color.NRGBA{R: r, G: g, B: b, A: 0xff}
}

func rgba(r, g, b uint8, a float64) color.NRGBA {
	return color.NRGBA{R: r, G: g, B: b, A: uint8(a*255 + 0.5)}
}

package widget

import (
	"image/color"

	"github.com/marrasen/gunim/theme"
)

// Row tokens, shared by every view of rows: List, Reorder, TileGrid, Table, DataGrid and Tree. A colour a theme
// leaves unset is made from the theme's own colours, so a light theme that sets only its base colours gets rows that
// match it. The widgets read the colours through [RowInk], which makes them; a token's Get returns only what a theme
// sets, or the dark default below, so an app's own rows read them through RowInk too.
var (
	// RowHover lights the row under the pointer. Through [RowInk], unset, it is [Ink] at 5%.
	RowHover = theme.Color("row.hover", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0x0d})
	// RowPress lights a row while the pointer holds it down, a deeper hover. Through [RowInk], unset, it is [Ink] at
	// 12%, as a section's header is lit pressed.
	RowPress = theme.Color("row.press", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0x1f})
	// RowSelect fills a selected row while its view has the keyboard. Through [RowInk], unset, it is [Accent] at
	// 14%.
	RowSelect = theme.Color("row.select", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0x24})
	// RowSelectIdle fills a selected row while its view is without the keyboard. Through [RowInk], unset, it is
	// [Ink] at 14%, well clear of the hover's light.
	RowSelectIdle = theme.Color("row.select.idle", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0x24})
	// RowCursor is the ring inside the row the keys are on. Through [RowInk], unset, it is the focus ring's ink,
	// [FocusInk].
	RowCursor = theme.Color("row.cursor", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0xff})
	// RowMark is the accent mark at the left of a chosen row: RowMark tall, held to the row's height, and RowMarkWidth
	// wide, in RowMarkInk, or [Accent] where a theme leaves that unset. It grows from the middle of the row's left side
	// as the row is chosen. The row's fill is quiet, so the mark is what shows which row is chosen, at 3:1 or more
	// against the ground. A view of rows, a menu's lit row and a palette's draw it. A RowMarkWidth of 0 leaves it out,
	// for an app whose rows show their state another way, such as their own ink.
	RowMark      = theme.Length("row.mark", 16)
	RowMarkWidth = theme.Length("row.mark.width", 3)
	RowMarkInk   = theme.Color("row.mark.ink", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0xff})
	// RowSelectEdge is a line round a selected row, inside its band, RowSelectEdgeWidth wide. It is clear, and so left
	// out, unless a theme sets it, as a contrast theme does in its highlight, where the row's tint of the highlight is
	// too faint to show the row on its own.
	RowSelectEdge      = theme.Color("row.select.edge", color.NRGBA{})
	RowSelectEdgeWidth = theme.Length("row.select.edge.width", 1)
	// RowInset is how far a row's band stands in from the view's sides, and RowRadius rounds the band.
	RowInset  = theme.Length("row.inset", 4)
	RowRadius = theme.Length("row.radius", 6)
)

package widget

import (
	"image/color"

	"github.com/marrasen/gunim/theme"
)

// Row tokens, shared by every view of rows: List, Reorder, TileGrid, Table, DataGrid and Tree. A colour a theme
// leaves unset is made from the theme's own colours, so a light theme that sets only its base colours gets rows that
// match it.
var (
	// RowHover lights the row under the pointer. Unset, it is [Ink] at 6%.
	RowHover = theme.Color("row.hover", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0x0f})
	// RowSelect fills a selected row while its view has the keyboard. Unset, it is [Accent] at 14%.
	RowSelect = theme.Color("row.select", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0x24})
	// RowSelectIdle fills a selected row while its view is without the keyboard. Unset, it is [Ink] at 8%.
	RowSelectIdle = theme.Color("row.select.idle", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0x14})
	// RowCursor is the ring inside the row the keys are on. Unset, it is the focus ring's ink, [FocusInk].
	RowCursor = theme.Color("row.cursor", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0xff})
	// RowInset is how far a row's band stands in from the view's sides, and RowRadius rounds the band.
	RowInset  = theme.Length("row.inset", 4)
	RowRadius = theme.Length("row.radius", 6)
)

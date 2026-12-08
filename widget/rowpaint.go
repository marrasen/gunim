package widget

import (
	"image/color"

	"github.com/marrasen/gunim/theme"
)

// The inks of the row tokens: each the token where th sets it, and else made from the theme's own colours.

// rowHoverInk is [RowHover], or [Ink] at 6%.
func rowHoverInk(th *theme.Live) color.NRGBA {
	return fieldColor(RowHover, th, func(th *theme.Live) color.NRGBA { return alpha(Ink.Get(th), 0x0f) })
}

// rowSelectInk is [RowSelect], or [Accent] at 14%.
func rowSelectInk(th *theme.Live) color.NRGBA {
	return fieldColor(RowSelect, th, func(th *theme.Live) color.NRGBA { return alpha(Accent.Get(th), 0x24) })
}

// rowIdleInk is [RowSelectIdle], or [Ink] at 8%.
func rowIdleInk(th *theme.Live) color.NRGBA {
	return fieldColor(RowSelectIdle, th, func(th *theme.Live) color.NRGBA { return alpha(Ink.Get(th), 0x14) })
}

// rowCursorInk is [RowCursor], or the focus ring's ink.
func rowCursorInk(th *theme.Live) color.NRGBA {
	return fieldColor(RowCursor, th, focusInk)
}

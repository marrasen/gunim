package widget

import (
	"image/color"
	"slices"
	"testing"

	"github.com/marrasen/gunim/theme"
)

// bothThemes are the colour tokens whose dark default suits the light theme too.
var bothThemes = map[string]bool{
	// A check box over a picture: a shade in a white ring, which reads on any picture.
	"tiles.check.off": true, "tiles.check.off.edge": true,
	// A row's check box, which follows a field's fill and border unless a theme sets it.
	"select.check.off": true, "select.check.edge": true,
	// The ground under a header held at the top, which follows Background unless a theme sets it.
	"sticky.fill": true,
	// A photo viewer stands its pictures on black in both, as a camera's does, and writes light on it.
	"photo.ground":  true,
	"photo.loading": true,
	"photo.ink":     true,
	"photo.shade":   true,
	// What a camera shows before it shows anything is dark in both.
	"viewfinder.fill": true,
	// A camera reads a QR code dark on light, so it stays so in both.
	"qr.ink": true, "qr.paper": true,
	// Strong fills with white on them.
	"button.primary": true, "button.primary.hover": true, "button.danger": true, "button.danger.hover": true,
	"button.strong.ink": true, "button.primary.ink": true, "check.mark": true, "window.close.hot": true,
	// None, unless a theme casts one.
	"button.shadow": true, "card.edge": true, "snack.edge": true,
	// Deep fills with white initials on them, which read on either ground.
	"avatar.fill.1": true, "avatar.fill.2": true, "avatar.fill.3": true, "avatar.fill.4": true,
	"avatar.fill.5": true, "avatar.fill.6": true, "avatar.fill.7": true, "avatar.fill.8": true, "avatar.ink": true,
	// Tints of red, which read on either ground.
	"button.quiet": true, "button.quiet.hover": true, "button.quiet.edge": true,
	// No edge, unless a theme draws one.
	"button.edge": true, "button.primary.edge": true, "button.danger.edge": true, "chip.edge": true, "badge.edge": true,
	"chip.chosen.edge": true,
	// Inks that follow Ink unless a theme sets them, as a contrast theme does.
	"button.ink": true, "menu.hot.ink": true, "menu.check.ink": true, "button.chevron": true, "menu.mark.ink": true,
	"form.label.ink": true, "form.heading.ink": true,
	"chip.ink": true, "chip.cross.hover": true,
	// Quiet inks that follow the ink of the words beside them unless a theme sets them.
	"chip.icon.ink": true, "chip.cross.ink": true, "menu.icon.ink": true,
	// A button's icon inks, which follow its ink, and an active button's colours and the reset mark's backdrop,
	// which follow Accent and Ink, unless a theme sets them.
	"button.icon.ink": true, "button.icon.hover": true, "button.active.ink": true, "button.active": true,
	"button.active.hover": true, "button.active.edge": true, "sliderrow.reset.hover": true,
	// A mark's colour in a text, which follows Accent and Ink unless a theme sets it.
	"text.mark.ink": true,
	// A danger icon's red, which follows ButtonQuietInk unless a theme sets it.
	"button.danger.icon": true,
	// No mark behind matched letters and no fill in a keycap, unless a theme draws them.
	"palette.mark": true, "palette.key.fill": true,
	// A link's inks, which follow LinkInk unless a theme sets them.
	"link.ink.hover": true, "link.ink.press": true, "link.ink.visited": true, "link.ink.disabled": true,
	// Tints over content, the same on dark and light.
	"grid.mark": true, "table.mark": true,
	// A grid's mark line follows Accent, and its fill is clear, unless a theme sets them.
	"grid.mark.fill": true,
	// The type-ahead chip's colours, which follow MenuFill, MenuBorder, MenuHint and Ink unless a theme sets them.
	"typeahead.fill": true, "typeahead.edge": true, "typeahead.hint": true, "typeahead.ink": true,
	// A status switch's knob while off, which follows Knob and SwitchOff unless a theme sets it.
	"statusswitch.knob.off": true,
	// Light on the histogram's own dark fill, which the light theme keeps dark too.
	"histogram.red": true, "histogram.green": true, "histogram.blue": true,
	// A white rim round the accent dot, which reads on either ground.
	"livegraph.head": true,
	// A colour picker's edge and its knob's halo, which follow Ink, and the hex beside a colour button's chip, which
	// follows Placeholder, unless a theme sets them.
	"colorpicker.edge": true, "colorpicker.knob.halo": true, "colorbutton.hex.ink": true,
	// Rings drawn on the desktop around the window, not on the window's background.
	"echo.problem": true, "echo.done": true, "echo.call": true, "echo.wait": true,
	// A navigation list's inks, which follow Ink, Placeholder or the label's ink unless a theme sets them.
	"nav.selected.ink": true, "nav.ink": true, "nav.icon.ink": true, "nav.selected.icon.ink": true,
	"nav.selected.badge.ink": true,
	"nav.caption.ink":        true,
	// A radio card's fill, clear unless a theme sets it, and its edge and its icon's tile and inks, which follow
	// FieldBorder, ButtonFill, Placeholder and Accent unless a theme sets them.
	"radio.fill": true, "radio.edge": true, "radio.tile.fill": true, "radio.tile.ink": true,
	"radio.tile.ink.chosen": true,
	// A drop-down's fill and chevron, which follow ButtonFill, ButtonHover and Ink unless a theme sets them.
	"dropdown.fill": true, "dropdown.hover": true, "dropdown.chevron": true,
	// None, unless a theme draws one.
	"tooltip.border": true,
	// A list's selection and a tile grid's hover, selection, cursor, ring and check, which follow the row tokens,
	// Accent and CheckMark unless a theme sets them.
	"list.selected": true, "tiles.hover": true, "tiles.selected": true, "tiles.cursor": true, "tiles.ring": true,
	"tiles.check": true, "tiles.check.ink": true,
	// A lifted row's fill, edge and landing mark, made from Background and Ink unless a theme sets them.
	"reorder.lift": true, "reorder.lift.edge": true, "reorder.slot": true,
	// A histogram's ring, clear unless a theme draws one, and a progress bar's fill, which follows Accent unless a
	// theme sets it.
	"histogram.edge": true, "progress.fill": true,
	// A scroll bar hidden at rest, unless a theme shows a quiet thumb.
	"scroll.bar.rest": true,
	"scroll.tag.ink":  true,
	// No edge down a scroll bar's track, unless a theme draws one.
	"scroll.bar.track.edge": true,
	// A segmented control's pill and inks, which follow Accent, Placeholder and ButtonStrongInk unless a theme sets
	// them, and its rings and shadow, which are clear unless a theme sets them.
	"segmented.pill": true, "segmented.ink": true, "segmented.ink.selected": true,
	"segmented.edge": true, "segmented.pill.edge": true, "segmented.pill.shadow": true,
	// The rule under a row of tabs and over a form part's heading, which follow FieldBorder unless a theme sets them.
	"tab.rule": true, "form.rule": true,
	// A table's and a grid's titles, made from Ink unless a theme sets them, and a tree's hover, branch icon and
	// drop line, which follow RowHover and Accent.
	"table.header.fill": true, "table.header.rule": true, "table.header.sorted": true, "tree.hover": true,
	"tree.branch": true, "tree.mark.ink": true,
	// The header's close button, the danger mark's tile, and a sheet's and a drawer's colours, which follow
	// Placeholder, DialogDangerInk, DialogFill, DialogBorder, PanelFill, MenuBorder and the tab count's unless a
	// theme sets them.
	"dialog.close.ink": true, "dialog.danger.tint": true, "sheet.fill": true, "sheet.edge": true,
	"sheet.handle": true, "drawer.fill": true, "drawer.edge": true, "drawer.count.fill": true,
	"drawer.count.ink": true,
	// A navigation drawer's panel, which follows DialogFill unless a theme sets it.
	"navdrawer.fill": true,
	// A top bar's grounds and its hairline, which follow Background, MenubarFill and DividerInk unless a theme sets
	// them.
	"topbar.fill": true, "topbar.lifted": true, "topbar.edge": true,
	// A slider row's label inks, which follow its readout's ink and Ink unless a theme sets them.
	// An alert dialog's icon and its words, which follow Accent and CaptionInk unless a theme sets them.
	"alert.icon.fill": true, "alert.icon.ink": true, "alert.text.ink": true,
	"sliderrow.label.ink": true, "sliderrow.label.active.ink": true,
	// A toast's card and inks, which follow DialogFill, MenuFill, DialogBorder and Ink unless a theme sets them.
	"toast.fill": true, "toast.hover": true, "toast.edge": true, "toast.body.ink": true, "toast.close.ink": true,
	// The focus rings' inks, which follow Accent unless a theme sets them.
	"focus.ink": true, "focus.group.ink": true,
	// A field's state colours, made from its fill, edge, accent and ink unless a theme sets them.
	"field.border.hover": true, "field.focus.halo": true, "field.error.halo": true, "field.disabled.fill": true,
	"field.disabled.edge": true, "number.step.line": true,
	// The ink of a word being completed, which follows Accent unless a theme sets it.
	"complete.trigger.ink": true,
	// A title bar's and a menu bar's inks, rules and held buttons, made from Ink, MenubarFill, DividerInk and the hover
	// fills unless a theme sets them, and the close glyph, white on red in both.
	"window.button.ink": true, "window.button.hot.ink": true, "window.button.pressed": true,
	"window.close.pressed": true, "window.close.hot.ink": true, "titlebar.title.ink": true, "titlebar.rule": true,
	"menubar.ink": true, "menubar.hot.ink": true, "menubar.rule": true,
	// A section header's chevron and fills, which follow Ink unless a theme sets them.
	"section.chevron.ink": true, "section.hover": true, "section.press": true,
	// A palette item's icon, which takes its row's ink unless a theme sets it.
	"palette.icon.ink": true,
	// The row tokens, made from Ink, Accent and the focus ink unless a theme sets them.
	"row.hover": true, "row.press": true, "row.select": true, "row.select.idle": true, "row.cursor": true, "row.mark.ink": true,
	// A chosen row's edge and an active toolbar button's, clear unless a theme draws them, and a palette's lit chip,
	// which follows Accent unless a theme sets it.
	"row.select.edge": true, "toolbar.active.edge": true, "palette.chip.fill": true,
	// A toolbar button's fills, made from the toolbar's fill and Ink unless a theme sets them, and a bottom bar's
	// badge, which follows ButtonDangerFill unless a theme sets it.
	"toolbar.button.hover": true, "toolbar.button.press": true, "bar.badge.fill": true,
	// A PIN pad's and a keyboard's pressed fills, made from their rest fills and Ink, a digit's edge, which follows
	// ButtonEdge, the delete key's clear fill and its ink, which follows Ink, and the wait's red, which follows
	// ToastErrorInk, unless a theme sets them.
	"pinpad.key.pressed": true, "pinpad.key.edge": true, "pinpad.delete.fill": true, "pinpad.delete.ink": true,
	"pinpad.wait.ink": true, "keyboard.key.pressed": true,
	// A keyboard's letter keys, its Shift on and the line along its top, which follow ButtonFill, Ink, KeyboardFill
	// and DividerInk unless a theme sets them.
	"keyboard.char.fill": true, "keyboard.shift.fill": true, "keyboard.shift.ink": true, "keyboard.edge": true,
}

func TestTheLightThemeGivesEveryColourALightValue(t *testing.T) {
	light := Light()
	var missing []string
	for key, def := range theme.Declared() {
		if _, isColour := def.(color.NRGBA); !isColour || light.Has(key) || bothThemes[key] {
			continue
		}
		missing = append(missing, key)
	}
	slices.Sort(missing)
	for _, key := range missing {
		t.Errorf("Light leaves %q at its dark default; give it a light value, or add it to bothThemes", key)
	}
}

package widget

import (
	"errors"
	"image/color"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// ForLook returns th changed to follow the user's system settings: text and the rows that hold it scaled by
// look.TextScale, animation off under look.LessMotion, and the contrast theme's colours under look.Contrast. Pick th by
// look.Dark first:
//
//	base := widget.Light()
//	if look.Dark {
//	    base = widget.Dark()
//	}
//	th := widget.ForLook(base, look)
//
// The contrast colours cover package widget. Add each other package's own, as calendar.Contrast, to the result with
// [theme.Theme.With].
func ForLook(th theme.Theme, look gunim.SystemLook) theme.Theme {
	if look.TextScale > 0 && look.TextScale != 1 {
		th = theme.ScaleText(th, look.TextScale)
	}
	if look.LessMotion {
		th = th.With(theme.Set(theme.Scale, 0))
	}
	if look.Contrast != nil {
		th = th.With(Contrast(*look.Contrast)...)
		for key, v := range contrastByKey(*look.Contrast) {
			// A token another file of this package declares, where it is in this build.
			if next, err := th.WithValue(key, v); err == nil {
				th = next
			} else if !errors.Is(err, theme.ErrUnknownKey) {
				panic(err)
			}
		}
	}
	return th
}

// tintAlpha is how much of the highlight a contrast theme's tints take: enough to see, little enough that the window's
// text on them keeps its contrast.
const tintAlpha = 0x50

// tint is c at the strength of a contrast theme's tints.
func tint(c color.NRGBA) color.NRGBA {
	c.A = tintAlpha
	return c
}

// hoverTint is c in half a tint, for a row's hover under the tint of its selection.
func hoverTint(c color.NRGBA) color.NRGBA {
	c.A = tintAlpha / 2
	return c
}

// contrastGroups sorts the colours a contrast theme gives package widget's tokens by how they are drawn.
type contrastGroups struct {
	// solid are fills of the highlight that text or marks are drawn on, each with the ink for them.
	solid []contrastPair
	// tints are fills under the window's own text, in a tint of the highlight.
	tints []theme.Token[color.NRGBA]
	// hovers are the lights under the pointer of rows that also show a selection in a tint, in half that tint, so
	// the selection reads above them.
	hovers []theme.Token[color.NRGBA]
	// marks are lines, edges and marks in the highlight, with nothing drawn on them.
	marks []theme.Token[color.NRGBA]
	// inverse are fills of the highlight text that stand on a fill of the highlight, each with the ink drawn on
	// them, which takes the highlight: a chip lit on a menu's lit row.
	inverse []contrastPair
	// entries are the rest.
	entries []theme.Entry
}

// contrastPair is a fill and the ink drawn on it.
type contrastPair struct {
	fill, ink theme.Token[color.NRGBA]
}

// contrastSorted returns the contrast theme's colours for package widget, sorted by how they are drawn.
func contrastSorted(c gunim.ContrastColors) contrastGroups {
	var none color.NRGBA
	set := func(v color.NRGBA, tokens ...theme.Token[color.NRGBA]) []theme.Entry {
		out := make([]theme.Entry, len(tokens))
		for i, t := range tokens {
			out[i] = theme.Set(t, v)
		}
		return out
	}
	scrim := c.Window
	scrim.A = 0xa0
	var entries []theme.Entry
	for _, group := range [][]theme.Entry{
		// Grounds.
		set(c.Window, Background, CardFill, DialogFill, PanelFill, MenuFill, FieldFill, ToolbarFill, MenubarFill,
			TooltipFill, CurveFill, HistogramFill, OverviewFill, CodeEditorFill, CodeGutterFill, ChordInputFill, Knob,
			ColorPickerCheckLight, KeyboardFill, SheetFill, DrawerFill, DropZoneFill, FieldDisabledFill, ToastFill, StatusSwitchKnobOff,
			ToastHover, TypeAheadFill, PinDeleteFill, FabItemFill, FabLabelFill, SnackFill, ListRowLeadFill),
		set(c.ButtonFace, ButtonFill, ChipFill, SearchBarFill, ChipCap, SegmentedTrack, KeyboardKeyFill, KeyboardCharFill, TabCountFill),
		// A chip's and a search bar's fill is a button's face, so their words take the button's text.
		set(c.ButtonText, ButtonInk, ChipInk, SearchBarHintInk),
		// Text, lines and status.
		set(c.WindowText, Ink, FormLabelInk, TooltipInk, MenuHint, PaletteHint, TableHeader, ChipField, AddressCrumbInk,
			AddressChevron, CrumbsLastInk, LogViewLead, SliderRowInk, ChordInputPrompt, CodeGutterInk,
			DialogBorder, PanelBorder, DividerInk, MenuBorder, TableHeaderRule, FieldBorder, FieldBorderHover, FieldDisabledEdge,
			NumberStepLine, FieldError, FieldErrorInk, ToolbarBorder, ChipCapEdge, SplitLine, ProgressTrack, SwatchRing,
			SwitchOff, ScrollbarColor, QuoteBar, SliderRestMark, CurveGrid, TreeGuide, TreeBranch, GridPending,
			ColorPickerCheckDark, ColorPickerEdge, TabCountInk, SliderTickMark, SliderTickInk, DialogCloseInk, DrawerCountInk, SheetEdge,
			DrawerEdge, SheetHandle, SectionChevronInk, KeyboardEdge, PinWaitInk,
			ToastInfoInk, ToastSuccessInk, ToastWarningInk, ToastErrorInk, ToastBodyInk, ToastCloseInk, ToastEdge,
			TypeAheadEdge, TypeAheadHint, TypeAheadInk, FabItemInk, FabLabelInk, SnackInk, SnackEdge, ListRowLeadInk,
			DialogProblem, DialogDangerInk, MenuDanger, DropRefusedInk, ChordInputRefused, CodeProblem,
			SyntaxKeyword, SyntaxBuiltin, SyntaxType, SyntaxFunction, SyntaxString, SyntaxNumber, SyntaxComment,
			SyntaxOperator, SyntaxVariable),
		// A title bar's and a menu bar's inks and rules, at full strength.
		set(c.WindowText, WindowButtonInk, WindowButtonHotInk, TitleBarTitleInk, MenubarInk, MenubarHotInk,
			TitleBarRule, MenubarRule),
		set(c.GrayText, Placeholder, ProgressFillDisabled),
		set(c.WindowText, PinDotEdge, KeyboardKeyEdge, CaptionInk, SideFaint, PaletteMarkInk, PaletteKeyInk, PaletteKeyEdge),
		// Icons and a chip's cross take the window text whole: a contrast theme has no quiet ink.
		set(c.WindowText, ChipCrossInk, ChipCrossHover, ChipIconInk, MenuIconInk, PaletteIconInk, ColorHexInk, PinDeleteInk,
			ButtonIconInk, ButtonIconHover, ButtonDangerIcon),
		// An active button's words sit on a tint of the highlight, and take the window text on it.
		set(c.WindowText, ButtonActiveInk),
		// Edges ring every control that has one, so each shows where it is.
		set(c.WindowText, ButtonEdge, ButtonPrimaryEdge, ButtonDangerEdge, ButtonQuietEdge, ChipEdge, ChipFilterEdge, BadgeEdge,
			DropZoneEdge, PinKeyEdge),
		set(c.WindowText, ButtonQuietInk),
		// An alert dialog's icon and words take the window text, and the icon's disc goes.
		set(c.WindowText, AlertIconInk, AlertTextInk), set(none, AlertIconFill),
		// A status dot shows in the window text; the words beside it say the status.
		set(c.WindowText, StatusOn),
		set(c.HotLight, LinkInk, LinkHover, LinkPress, LinkVisited),
		// The word being completed stands out as a link does.
		set(c.HotLight, CompleteTriggerInk),
		// A snackbar's action reads as a link does.
		set(c.HotLight, SnackActionInk),
		set(c.GrayText, LinkDisabled),
		set(c.WindowText, InlineCodeEdge),
		// No shadows.
		set(none, DialogShadow, PanelShadow, MenuShadow, ToolbarShadow, KnobShadow, ButtonShadow, CodeFill, TableHeaderFill,
			ReorderShadow),
		// The danger mark's tile, a count's pill and the last crumb's pill go: the mark, the count and the crumb stand in
		// the window text alone.
		set(none, DialogDangerTint, DrawerCountFill, CrumbsLastFill),
		{theme.Set(DialogShadows, []paint.Shadow(nil)), theme.Set(ToastShadows, []paint.Shadow(nil)),
			theme.Set(ToolbarShadows, []paint.Shadow(nil)), theme.Set(SheetShadow, paint.Shadow{}),
			theme.Set(DrawerShadow, paint.Shadow{}), theme.Set(FabShadow, paint.Shadow{}), theme.Set(SnackShadow, paint.Shadow{}),
			theme.Set(ColorPickerKnobShadow, knobShadowIn(none))},
		// A scroll bar's track and its edge are the window under the thumb.
		set(none, ScrollbarTrack, ScrollbarTrackEdge),
		set(scrim, Scrim),
	} {
		entries = append(entries, group...)
	}
	return contrastGroups{
		solid: []contrastPair{
			{MenuHot, MenuHotInk},
			{Accent, ButtonStrongInk}, {Accent, CheckMark},
			{ButtonPrimaryFill, ButtonPrimaryInk}, {ButtonPrimaryHover, ButtonPrimaryInk},
			{ButtonDangerFill, ButtonStrongInk}, {ButtonDangerHover, ButtonStrongInk},
			{KeyboardShiftFill, KeyboardShiftInk},
			// A tinted top bar stands in the highlight, its title and icons on it.
			{TopBarTint, TopBarTintInk},
			// A chosen filter chip stands in the highlight, its words on it.
			{ChipChosenFill, ChipChosenInk},
			// The tag beside a scroll handle stands in the highlight, its words on it.
			{ScrollTagFill, ScrollTagInk},
		},
		tints: []theme.Token[color.NRGBA]{ButtonQuietFill, ButtonQuietHover, ListSelected, Selection, FieldPressed, SliderRowActive, ButtonHover,
			ChipHover, ChipPress, SearchBarHover, SearchBarPress, MenubarHot, WindowButtonHot, WindowButtonPressed, OverviewHover,
			OverviewBox, PaletteMark,
			BandFill, TileHover, TileSelected, RowSelect, RowSelectIdle, CodeLineFill, PressGlow, HoldGlow, FieldFocusHalo,
			FieldErrorHalo, GridMarkFill, SectionHover, SectionPress, PinKeyPressed, KeyboardKeyPressed,
			ButtonActiveFill, ButtonActiveHover, SliderRowResetHover},
		hovers: []theme.Token[color.NRGBA]{RowHover, RowPress, TreeHover},
		marks: []theme.Token[color.NRGBA]{OverviewMark, OverviewBoxEdge, TableStrong, SplitHot, SplitHandle, ScrollbarHover,
			GridRule, BandEdge, TileCursor, RowCursor, RowMarkInk, TreeMarkInk, GridMark, ColorPickerKnobHalo, ButtonActiveEdge,
			// A tint of the highlight is too faint to show a chosen row or an active toolbar button on its own.
			RowSelectEdge, ToolbarActiveEdge},
		inverse: []contrastPair{{PaletteChipFill, PaletteChipInk}},
		entries: entries,
	}
}

// Contrast gives every colour of package widget's tokens one of a contrast theme's colours. Text and lines take the
// window text, and grounds the window. A fill of the highlight that holds text, as a menu's hot row, takes the
// highlight, with the highlight text on it. Hover, selection and cursor tints take a tint of the highlight, under
// the window text, with a line round a chosen row in the highlight. A chip lit on a row of the highlight turns it
// round: the highlight text, with the highlight on it. Shadows go, and status shows in its icon and words.
func Contrast(c gunim.ContrastColors) []theme.Entry {
	g := contrastSorted(c)
	out := g.entries
	for _, p := range g.solid {
		out = append(out, theme.Set(p.fill, c.Highlight), theme.Set(p.ink, c.HighlightText))
	}
	for _, t := range g.tints {
		out = append(out, theme.Set(t, tint(c.Highlight)))
	}
	for _, t := range g.hovers {
		out = append(out, theme.Set(t, hoverTint(c.Highlight)))
	}
	for _, t := range g.marks {
		out = append(out, theme.Set(t, c.Highlight))
	}
	for _, p := range g.inverse {
		out = append(out, theme.Set(p.fill, c.HighlightText), theme.Set(p.ink, c.Highlight))
	}
	return out
}

// contrastByKey gives a contrast theme's colours to tokens of this package that may be declared apart, by key.
func contrastByKey(c gunim.ContrastColors) map[string]color.NRGBA {
	return map[string]color.NRGBA{
		"nav.hover":              tint(c.Highlight),
		"nav.selected":           c.Highlight,
		"nav.selected.ink":       c.HighlightText,
		"nav.selected.badge.ink": c.HighlightText,
	}
}

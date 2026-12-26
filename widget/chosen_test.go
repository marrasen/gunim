package widget

import (
	"fmt"
	"image/color"
	"strings"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// The states that tell the user which item is chosen, current or lit must show at 3:1 or more against what is round
// them (WCAG 2.2, 1.4.11), or carry a second cue that does: a bar, a ring, a check mark, a heavier face or an ink in
// a colour. The fills stay quiet, as the mockups draw them, so most rows lean on the row mark.
//
// Each stock state is one entry in chosenStates. A new widget with a chosen state joins the test with an entry.

// chosenLook is how a theme draws one chosen state: its fill and its neighbours' fill, each already laid over the
// ground under them, and the cues it carries besides the fill.
type chosenLook struct {
	on, off color.NRGBA
	cues    []chosenCue
}

// chosenCue is a second cue. A mark (a bar, a ring, a line, a check mark, a knob) counts where its ink reads at 3:1
// or more on what it is drawn on. A face counts where the chosen item's face is heavier than its neighbours'. An ink
// counts where the chosen item's ink is in a colour and its neighbours' is grey.
type chosenCue struct {
	what string
	// mark: ink on under.
	ink, under color.NRGBA
	// face: the chosen face and the neighbours'.
	face, offFace *text.Face
	// tint: the chosen ink and the neighbours', both on under.
	tinted, grey color.NRGBA
	kind         cueKind
}

type cueKind int

const (
	cueMark cueKind = iota
	cueFace
	cueTint
)

func markCue(what string, ink, under color.NRGBA) chosenCue {
	return chosenCue{what: what, ink: ink, under: under, kind: cueMark}
}

func faceCue(what string, on, off *text.Face) chosenCue {
	return chosenCue{what: what, face: on, offFace: off, kind: cueFace}
}

func tintCue(what string, on, off, under color.NRGBA) chosenCue {
	return chosenCue{what: what, tinted: on, grey: off, under: under, kind: cueTint}
}

// strength is how strongly the cue shows: the contrast of a mark, and 0 for a face or an ink, which count or not.
func (c chosenCue) strength() float64 {
	if c.kind != cueMark || c.ink.A == 0 {
		return 0
	}
	under := opaque(c.under)
	return paint.ContrastRatio(onGround(c.ink, under), under)
}

// counts reports whether the cue shows the state on its own.
func (c chosenCue) counts() bool {
	switch c.kind {
	case cueFace:
		return c.face != nil && c.offFace != nil && c.face != c.offFace
	case cueTint:
		under := opaque(c.under)
		return chroma(onGround(c.tinted, under)) >= 64 && chroma(onGround(c.grey, under)) < 32
	case cueMark:
	}
	return c.strength() >= 3
}

// chroma is how far c is from grey: its largest channel less its smallest.
func chroma(c color.NRGBA) int {
	return int(max(c.R, c.G, c.B)) - int(min(c.R, c.G, c.B))
}

// fillRatio is the contrast of the state's fill against its neighbours'.
func (l chosenLook) fillRatio() float64 { return paint.ContrastRatio(opaque(l.on), opaque(l.off)) }

// strength is the stronger of the fill's contrast and the strongest mark's.
func (l chosenLook) strength() float64 {
	s := l.fillRatio()
	for _, c := range l.cues {
		s = max(s, c.strength())
	}
	return s
}

// shows reports whether the state reaches 3:1, and names what carries it: the fill, or else the strongest mark that
// counts, or else a face or an ink that counts.
func (l chosenLook) shows() (ok bool, by string) {
	if l.fillRatio() >= 3 {
		return true, "fill"
	}
	best := 0.0
	for _, c := range l.cues {
		if c.counts() && c.kind == cueMark && c.strength() > best {
			by, best = c.what, c.strength()
		}
	}
	for _, c := range l.cues {
		if by == "" && c.counts() {
			by = c.what
		}
	}
	return by != "", by
}

// chosenState is one stock state, drawn on each of grounds in turn.
type chosenState struct {
	name    string
	grounds []theme.Token[color.NRGBA]
	look    func(th *theme.Live, ground color.NRGBA) chosenLook
}

// laid is c laid over ground, as a painter lays it.
func laid(c, ground color.NRGBA) color.NRGBA { return onGround(c, opaque(ground)) }

// rowLook is a row's selection, fill on ground, with the row mark over the fill and the edge round it where a theme
// draws one.
func rowLook(fill, ground color.NRGBA, th *theme.Live) chosenLook {
	on := laid(fill, ground)
	l := chosenLook{on: on, off: opaque(ground)}
	if RowMarkWidth.Get(th) > 0 {
		l.cues = append(l.cues, markCue("row mark", rowMarkInk(th), on))
	}
	return withEdge(l, ground, th)
}

// withEdge adds the line round a selected row or tile where a theme draws one. It outlines the row against the
// ground round it.
func withEdge(l chosenLook, ground color.NRGBA, th *theme.Live) chosenLook {
	if RowSelectEdgeWidth.Get(th) > 0 {
		l.cues = append(l.cues, markCue("edge", RowSelectEdge.Get(th), ground))
	}
	return l
}

// litMenuRow is a menu's lit row: its fill on the menu's, with the row mark.
func litMenuRow(th *theme.Live, ground color.NRGBA) chosenLook {
	on := laid(MenuHot.Get(th), ground)
	l := chosenLook{on: on, off: opaque(ground)}
	if RowMarkWidth.Get(th) > 0 {
		l.cues = append(l.cues, markCue("row mark", rowMarkInk(th), on))
	}
	return l
}

// rowGrounds are what a view of rows stands on: the window, a card and a panel.
var rowGrounds = []theme.Token[color.NRGBA]{Background, CardFill, PanelFill}

func chosenStates() []chosenState {
	focused := func(th *theme.Live) color.NRGBA { return selectInk(1, th) }
	idle := func(th *theme.Live) color.NRGBA { return selectInk(0, th) }
	rows := func(name string, fill func(*theme.Live) color.NRGBA) chosenState {
		return chosenState{name: name, grounds: rowGrounds, look: func(th *theme.Live, g color.NRGBA) chosenLook {
			return rowLook(fill(th), g, th)
		}}
	}
	return []chosenState{
		{name: "Menu, Dropdown, Complete: lit row", grounds: []theme.Token[color.NRGBA]{MenuFill},
			look: litMenuRow},
		rows("List: selected row", func(th *theme.Live) color.NRGBA { return ListSelected.GetOr(th, rowSelectInk(th)) }),
		rows("List, Multi: selected row without the keyboard", func(th *theme.Live) color.NRGBA {
			return ListSelected.GetOr(th, rowIdleInk(th))
		}),
		rows("Table, DataGrid, Tree, PaintRow, ListRow: selected row", focused),
		rows("Table, DataGrid, Tree, PaintRow, ListRow: selected row without the keyboard", idle),
		rows("Table: marked row", func(th *theme.Live) color.NRGBA { return TableMark.GetOr(th, focused(th)) }),
		{name: "Row cursor: List, Table, Tree, DataGrid", grounds: rowGrounds,
			look: func(th *theme.Live, g color.NRGBA) chosenLook {
				return chosenLook{on: opaque(g), off: opaque(g),
					cues: []chosenCue{markCue("cursor ring", rowCursorInk(th), g)}}
			}},
		{name: "TileGrid: selected tile", grounds: rowGrounds, look: func(th *theme.Live, g color.NRGBA) chosenLook {
			on := laid(setOr(TileSelected, th, rowSelectInk(th)), g)
			l := chosenLook{on: on, off: opaque(g)}
			if TileRingWidth.Get(th) > 0 {
				l.cues = append(l.cues, markCue("ring round the picture", colorOr(TileRing, Accent, th), on))
			}
			return withEdge(l, g, th)
		}},
		{name: "NavList, SidePages' rail: chosen row", grounds: []theme.Token[color.NRGBA]{Background, PanelFill},
			look: func(th *theme.Live, g color.NRGBA) chosenLook {
				on := laid(NavSelected.Get(th), g)
				l := chosenLook{on: on, off: opaque(g)}
				if NavMarkWidth.Get(th) > 0 {
					l.cues = append(l.cues, markCue("nav mark", Accent.Get(th), on))
				}
				if NavSelectedBold.Get(th) {
					l.cues = append(l.cues, faceCue("bold label", faceIn(BoldFont, th), faceIn(Font, th)))
				}
				return l
			}},
		{name: "BottomBar: current place", grounds: []theme.Token[color.NRGBA]{MenubarFill},
			look: func(th *theme.Live, g color.NRGBA) chosenLook {
				on := laid(NavSelected.Get(th), g)
				return chosenLook{on: on, off: opaque(g), cues: []chosenCue{
					tintCue("accent icon", colorOr(NavSelectedInk, Accent, th), CaptionInk.Get(th), on),
					faceCue("bold label", faceIn(BoldFont, th), faceIn(Font, th)),
				}}
			}},
		{name: "Palette: lit row", grounds: []theme.Token[color.NRGBA]{MenuFill},
			look: litMenuRow},
		{name: "Palette: lit chip on the lit row", grounds: []theme.Token[color.NRGBA]{MenuFill},
			look: func(th *theme.Live, g color.NRGBA) chosenLook {
				row := laid(MenuHot.Get(th), g)
				return chosenLook{on: laid(colorOr(PaletteChipFill, Accent, th), row), off: row}
			}},
		{name: "Menu: checked item", grounds: []theme.Token[color.NRGBA]{MenuFill},
			look: func(th *theme.Live, g color.NRGBA) chosenLook {
				return chosenLook{on: opaque(g), off: opaque(g),
					cues: []chosenCue{markCue("tick", MenuCheckInk.GetOr(th, Ink.Get(th)), g)}}
			}},
		{name: "Segmented: chosen option", grounds: []theme.Token[color.NRGBA]{SegmentedTrack},
			look: func(th *theme.Live, g color.NRGBA) chosenLook {
				on := laid(SegmentedPill.GetOr(th, Accent.Get(th)), g)
				return chosenLook{on: on, off: opaque(g), cues: []chosenCue{
					faceCue("medium label", widgetFace(noFace, SegmentedSelectedFont, th), faceIn(Font, th)),
				}}
			}},
		{name: "Steps: current step", grounds: []theme.Token[color.NRGBA]{Background, CardFill},
			look: func(th *theme.Live, g color.NRGBA) chosenLook {
				return chosenLook{on: laid(Accent.Get(th), g), off: opaque(g)}
			}},
		{name: "Tabs: chosen tab", grounds: []theme.Token[color.NRGBA]{Background, CardFill},
			look: func(th *theme.Live, g color.NRGBA) chosenLook {
				l := chosenLook{on: opaque(g), off: opaque(g),
					cues: []chosenCue{faceCue("medium title", widgetFace(noFace, TabSelectedFont, th), faceIn(Font, th))}}
				if TabLine.Get(th) > 0 {
					l.cues = append([]chosenCue{markCue("accent line", Accent.Get(th), g)}, l.cues...)
				}
				return l
			}},
		{name: "EmojiPicker: group shown", grounds: []theme.Token[color.NRGBA]{MenuFill},
			look: func(th *theme.Live, g color.NRGBA) chosenLook {
				return chosenLook{on: opaque(g), off: opaque(g), cues: []chosenCue{markCue("accent line", Accent.Get(th), g)}}
			}},
		{name: "RadioGroup: chosen card", grounds: []theme.Token[color.NRGBA]{Background, CardFill},
			look: func(th *theme.Live, g color.NRGBA) chosenLook {
				accent := Accent.Get(th)
				off := laid(RadioFill.Get(th), g)
				on := laid(paint.Faded(accent, min(max(RadioTint.Get(th), 0), 1)), off)
				l := chosenLook{on: on, off: off, cues: []chosenCue{markCue("filled circle", accent, on)}}
				if RadioEdgeChosen.Get(th) > 0 {
					l.cues = append([]chosenCue{markCue("accent edge", accent, g)}, l.cues...)
				}
				return l
			}},
		{name: "Checkbox: checked", grounds: []theme.Token[color.NRGBA]{Background, CardFill},
			look: func(th *theme.Live, g color.NRGBA) chosenLook {
				on := laid(Accent.Get(th), g)
				return chosenLook{on: on, off: laid(FieldFill.Get(th), g),
					cues: []chosenCue{markCue("tick", CheckMark.Get(th), on)}}
			}},
		{name: "Switch: on", grounds: []theme.Token[color.NRGBA]{Background, CardFill},
			look: func(th *theme.Live, g color.NRGBA) chosenLook {
				on := laid(Accent.Get(th), g)
				return chosenLook{on: on, off: laid(SwitchOff.Get(th), g),
					cues: []chosenCue{markCue("knob at the on end", Knob.Get(th), on)}}
			}},
		{name: "Button, Active: on", grounds: []theme.Token[color.NRGBA]{Background, CardFill},
			look: func(th *theme.Live, g color.NRGBA) chosenLook {
				on := laid(fieldColor(ButtonActiveFill, th, activeFill), g)
				return chosenLook{on: on, off: laid(ButtonFill.Get(th), g), cues: []chosenCue{
					markCue("accent edge", fieldColor(ButtonActiveEdge, th, activeEdge), g),
					tintCue("accent ink", ButtonActiveInk.GetOr(th, Accent.Get(th)), ButtonInk.GetOr(th, Ink.Get(th)), on),
				}}
			}},
		{name: "Toolbar button, Active: on", grounds: []theme.Token[color.NRGBA]{ToolbarFill},
			look: func(th *theme.Live, g color.NRGBA) chosenLook {
				on := laid(fieldColor(ButtonActiveFill, th, activeFill), g)
				return chosenLook{on: on, off: opaque(g), cues: []chosenCue{
					tintCue("accent ink", ButtonActiveInk.GetOr(th, Accent.Get(th)), ButtonIconInk.Get(th), on),
					markCue("edge", ToolbarActiveEdge.Get(th), g),
				}}
			}},
		{name: "SwatchRow: chosen swatch", grounds: []theme.Token[color.NRGBA]{Background, CardFill},
			look: func(th *theme.Live, g color.NRGBA) chosenLook {
				return chosenLook{on: opaque(g), off: opaque(g), cues: []chosenCue{markCue("ring", SwatchRing.Get(th), g)}}
			}},
	}
}

// chosenThemes are the themes every chosen state must show in, each with the theme its contrast must beat: Night sky
// is the contrast theme over Dark, and Desert over Light.
func chosenThemes() []struct {
	name, base string
	th         theme.Theme
} {
	return []struct {
		name, base string
		th         theme.Theme
	}{
		{"Dark", "", Dark()},
		{"Light", "", Light()},
		{"Night sky", "Dark", ForLook(Dark(), gunim.SystemLook{TextScale: 1, Contrast: &blackContrast})},
		{"Desert", "Light", ForLook(Light(), gunim.SystemLook{TextScale: 1, Contrast: &desertContrast})},
	}
}

func TestEveryChosenStateShowsAtThreeToOne(t *testing.T) {
	for _, tc := range chosenThemes() {
		th := theme.NewLive(tc.th)
		for _, s := range chosenStates() {
			for _, g := range s.grounds {
				l := s.look(th, g.Get(th))
				if ok, _ := l.shows(); !ok {
					var cues []string
					for _, c := range l.cues {
						cues = append(cues, fmt.Sprintf("%s %.2f", c.what, c.strength()))
					}
					t.Errorf("%s, %s on %s: the fill shows at %.2f:1 against its neighbours, and no second cue reaches "+
						"3:1 (%s)", tc.name, s.name, g.Key(), l.fillRatio(), strings.Join(cues, ", "))
				}
			}
		}
	}
}

// A contrast theme shows every chosen state more strongly than the theme under it: its fill or its strongest mark at
// 4.5:1 or more, and stronger than under the theme it is laid over. A state at 7:1 or more is as strong as the
// system's colours make it: Desert's text is softer than Light's.
func TestAContrastThemeShowsChosenStatesMoreStrongly(t *testing.T) {
	looks := map[string]*theme.Live{}
	for _, tc := range chosenThemes() {
		looks[tc.name] = theme.NewLive(tc.th)
	}
	for _, tc := range chosenThemes() {
		if tc.base == "" {
			continue
		}
		th, base := looks[tc.name], looks[tc.base]
		for _, s := range chosenStates() {
			for _, g := range s.grounds {
				l, b := s.look(th, g.Get(th)), s.look(base, g.Get(base))
				if l.strength() < 4.5 || (l.strength() <= b.strength() && l.strength() < 7) {
					t.Errorf("%s, %s on %s: its strongest cue shows at %.2f:1, want 4.5:1 or more, and more than "+
						"%s's %.2f:1", tc.name, s.name, g.Key(), l.strength(), tc.base, b.strength())
				}
			}
		}
	}
}

// TestChosenStatesTable prints each state in every theme, for a pull request's table, under -v: the fill's contrast
// against its neighbours, and the cue that carries the state where the fill is under 3:1, each the least over the
// grounds the state stands on.
func TestChosenStatesTable(t *testing.T) {
	if !testing.Verbose() {
		t.Skip("prints a table under -v")
	}
	var b strings.Builder
	b.WriteString("| State | Dark | Light | Night sky | Desert |\n|---|---|---|---|---|\n")
	for _, s := range chosenStates() {
		b.WriteString("| " + s.name)
		for _, tc := range chosenThemes() {
			th := theme.NewLive(tc.th)
			fill, cue, at := 99.0, "", 99.0
			for _, g := range s.grounds {
				l := s.look(th, g.Get(th))
				fill = min(fill, l.fillRatio())
				_, by := l.shows()
				for _, c := range l.cues {
					if c.what == by {
						cue = by
						if c.kind == cueMark {
							at = min(at, c.strength())
						}
					}
				}
			}
			cell := fmt.Sprintf("%.2f", fill)
			switch {
			case fill >= 3:
			case at < 99:
				cell += fmt.Sprintf("; %s %.2f", cue, at)
			case cue != "":
				cell += "; " + cue
			}
			b.WriteString(" | " + cell)
		}
		b.WriteString(" |\n")
	}
	t.Log("\n" + b.String())
}

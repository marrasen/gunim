package widget

import (
	"image/color"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// Toolbar tokens.
var (
	ToolbarFill   = theme.Color("toolbar.fill", color.NRGBA{R: 0x2a, G: 0x2f, B: 0x3b, A: 0xff})
	ToolbarBorder = theme.Color("toolbar.border", color.NRGBA{R: 0x3f, G: 0x46, B: 0x57, A: 0xff})
	// ToolbarShadow is the colour of the shadows a toolbar casts where the theme leaves [ToolbarShadows].
	ToolbarShadow = theme.Color("toolbar.shadow", color.NRGBA{A: 0x70})
	// ToolbarShadows are the shadows under a toolbar, the first on top, as CSS lists them. Unset, they are a soft
	// shadow 6 down and a close one 1 down, in [ToolbarShadow].
	ToolbarShadows = theme.Blended("toolbar.shadows", toolbarShadows(color.NRGBA{A: 0x70}), mixShadows)
	ToolbarRadius  = theme.Length("toolbar.radius", 8)
	ToolbarPadding = theme.Insets("toolbar.padding", geom.Uniform(2))
	ToolbarGap     = theme.Length("toolbar.gap", 0)
	// ToolbarButtonSize is the height of a toolbar's buttons, and the width of one with an icon and no label. The
	// touch kit makes it 48.
	ToolbarButtonSize = theme.TextRow("toolbar.button.size", 32)
	// ToolbarButtonHover fills a toolbar's button under the pointer, and ToolbarButtonPress while it is held. Unset,
	// they are [Ink] 8% and 12% of the way from [ToolbarFill].
	ToolbarButtonHover = theme.Color("toolbar.button.hover", color.NRGBA{R: 0x37, G: 0x3c, B: 0x48, A: 0xff})
	ToolbarButtonPress = theme.Color("toolbar.button.press", color.NRGBA{R: 0x3e, G: 0x43, B: 0x4f, A: 0xff})
	// ToolbarActiveEdge rings a toolbar's button with Active set, inside its edge, [ButtonEdgeWidth] wide. It is
	// clear, so the button lights by its fill and its accent ink, unless a theme sets it, as a contrast theme does
	// in its highlight, where the ink is the window text.
	ToolbarActiveEdge = theme.Color("toolbar.active.edge", color.NRGBA{})
)

// toolbarShadows is the shadows a toolbar casts where the theme leaves [ToolbarShadows], in shadow.
func toolbarShadows(shadow color.NRGBA) []paint.Shadow {
	near := shadow
	near.A = uint8(float32(shadow.A)*0.5 + 0.5)
	return []paint.Shadow{
		{Offset: geom.Pt(0, 6), Blur: 16, Color: shadow},
		{Offset: geom.Pt(0, 1), Blur: 3, Color: near},
	}
}

// toolHover and toolPress are a toolbar button's fills under the pointer and held, made from the toolbar's fill and
// [Ink] where the theme leaves their tokens unset.
func toolHover(th *theme.Live) color.NRGBA {
	return anim.Mix(anim.ColorCodec, ToolbarFill.Get(th), Ink.Get(th), 0.08)
}

func toolPress(th *theme.Live) color.NRGBA {
	return anim.Mix(anim.ColorCodec, ToolbarFill.Get(th), Ink.Get(th), 0.12)
}

// Toolbar is a small floating strip of buttons on a raised surface, such as the actions that show over a message
// under the pointer. It casts its shadows and holds its items in a row, each at its own size.
//
// Its buttons, the [Button]s, [IconButton]s and [MenuButton]s among its items, are [ToolbarButtonSize] high. A plain
// one lights by its fill alone, with no edge: [ToolbarButtonHover] under the pointer, deepening to
// [ToolbarButtonPress] as it is pressed and squashed. Its focus ring stands inside it, clear of its neighbours and
// the toolbar's edge. Tab reaches each in turn, Space or Enter pressing it.
type Toolbar struct {
	// ButtonSize, when set, is the size of the toolbar's buttons in place of [ToolbarButtonSize], for a toolbar
	// smaller than the rest, as a chat's toolbar over each message.
	ButtonSize theme.Token[float32]

	row     *Flex
	shadows shadowsKept
}

// toolButton is a button a toolbar can take as one of its own.
type toolButton interface {
	button() *Button
}

func (b *Button) button() *Button { return b }

// NewToolbar returns a toolbar holding items in a row.
func NewToolbar(items ...gunim.Node) *Toolbar {
	t := &Toolbar{row: Row(items...)}
	t.row.Gap, t.row.Cross = ToolbarGap, CrossCenter
	for _, it := range items {
		if b, ok := it.(toolButton); ok {
			b.button().tool = t
		}
	}
	return t
}

// buttonSize is the size of the toolbar's buttons in th.
func (t *Toolbar) buttonSize(th *theme.Live) float32 {
	if t.ButtonSize.Key() != "" {
		return t.ButtonSize.Get(th)
	}
	return ToolbarButtonSize.Get(th)
}

// Children implements [gunim.Composite].
func (t *Toolbar) Children() []gunim.Node { return []gunim.Node{t.row} }

// Layout implements [gunim.Node]: the items at their own sizes, with the padding around them.
func (t *Toolbar) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	return inset(gunim.Loose(c.Max), ToolbarPadding.Get(f.Theme), kids)
}

// Paint implements [gunim.Node]: the shadows, the fill and its edge in one op, then the items.
func (t *Toolbar) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	th := f.Theme
	shadows := t.shadows.or(th, ToolbarShadows, t.shadows.of(ToolbarShadow.Get(th), toolbarShadows))
	paintRaised(p, geom.Rect{Max: box.Point()}, ToolbarRadius.Get(th), ToolbarFill.Get(th), ToolbarBorder.Get(th), 1,
		shadows)
	kids.At(0).Paint(p)
}

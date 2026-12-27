package widget

import (
	"image/color"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// The header's tokens, which a [Dialog], a [BottomSheet] and a [Drawer] share.
var (
	// DialogCloseInk colours the close button's × in the header of a dialog, a sheet and a drawer: quieter than the
	// title, as a part that is there when wanted. Where a theme leaves it unset, it is [Placeholder].
	DialogCloseInk = theme.Foreground("dialog.close.ink", color.NRGBA{R: 0x8a, G: 0x90, B: 0x9c, A: 0xff})
	// DialogCloseInset is the room between the close button and the panel's top and end edges. The title stands
	// centred on the close button's row.
	DialogCloseInset = theme.Length("dialog.close.inset", 14)
	// DialogCloseName names the close button, for its tooltip and a screen reader.
	DialogCloseName = theme.Choice("dialog.close", "Close")
)

// boldIn is the face for text a design sets at weight 600, as a heading or a query's marked letters: [BoldFont],
// or [Font] where the theme sets Font and leaves BoldFont, so a theme that picks another family keeps to it.
func boldIn(th *theme.Live) *text.Face { return faceIn(boldFace, th) }

// boldFace is [BoldFont] where a theme sets it, and else [Font] where a theme sets that, and else BoldFont's default.
var boldFace = BoldFont.Or(Font.Or(BoldFont))

// DialogTitleFace is the face a [Dialog] sets its title in: [DialogTitleFont] where a theme sets it, and else the bold
// face, [BoldFont], or [Font] where a theme sets Font and leaves BoldFont. An app's own dialog card sets its title in
// it, as [NewDialogTitle] does, so the title follows the theme as a stock dialog's does.
var DialogTitleFace = DialogTitleFont.Or(boldFace)

// NewDialogTitle returns a label set as a dialog's title: in [DialogTitleFace] at [DialogTitleSize], in [Ink]. It is
// for an app's own card over a veil, such as a busy view, that should read as a stock [Dialog].
func NewDialogTitle(s string) *Label {
	l := NewLabel(s)
	l.Face, l.Size = DialogTitleFace, DialogTitleSize
	return l
}

// dialogCloseInk is the close button's cross: [DialogCloseInk] where a theme sets it, and else [Placeholder].
var dialogCloseInk = DialogCloseInk.Or(Placeholder)

// headFace is a heading's face: tok where the theme sets it, else [boldIn].
func headFace(tok theme.Token[*text.Face], th *theme.Live) *text.Face {
	if f := tok.Get(th); f != nil {
		return f
	}
	return boldIn(th)
}

// panelHead is the header along the top of a [Dialog], a [BottomSheet] and a [Drawer]: the title at the start, set
// as a heading, and a close button at the end, on one row. The node that holds it keeps the button among its
// children while the header shows one, and finds it among them by the node, never by its place.
type panelHead struct {
	close *IconButton
	// in says the close button is in the tree, or is to be as the holder is inserted.
	in bool
	// built is the close button as the holder's layout brought it into the tree.
	built builtKids
	// run and ell are the title shaped, and its ellipsis.
	run shapedText
	ell fitText
}

// newPanelHead returns a header whose close button runs onClose. A click on it leaves the keyboard where it is.
func newPanelHead(onClose func(u *gunim.UI) gunim.Intent) panelHead {
	b := NewIconButton(icon.X, DialogCloseName.Default())
	b.Small, b.IconInk, b.KeepFocus = true, DialogCloseInk, true
	b.OnClick = onClose
	return panelHead{close: b}
}

// kids returns the header's children for its holder's Children, as the holder is inserted: the close button where
// want says the header shows one.
func (h *panelHead) kids(want bool) []gunim.Node {
	h.in = want
	if !want {
		return nil
	}
	return []gunim.Node{h.close}
}

// keep brings the close button into the tree, or takes it out, as want changes after holder was inserted, and gives
// holder the keyboard the button had. It runs in holder's Layout; without a UI, as a node painted alone, the button
// stays as it was.
func (h *panelHead) keep(want bool, holder gunim.Node, f gunim.Frame, kids gunim.Children) {
	h.built.reset()
	if want == h.in || f.UI() == nil {
		return
	}
	h.in = want
	if want {
		h.built.build(kids, h.close)
		return
	}
	u := f.UI()
	had := u.Focused() == gunim.Node(h.close)
	kids.Drop(h.close)
	if had {
		u.Focus(holder)
	}
}

// child returns the close button among kids, while the header shows it.
func (h *panelHead) child(kids gunim.Children) (gunim.Child, bool) {
	if !h.in {
		return gunim.Child{}, false
	}
	k := h.built.of(kids, h.close)
	return k, k.Node() != nil
}

// is reports whether k is the close button.
func (h *panelHead) is(k gunim.Child) bool { return k.Node() == gunim.Node(h.close) }

// rowHeight is the height of the header's row: the close button's, or the title's line where that is taller.
func (h *panelHead) rowHeight(th *theme.Live, face *text.Face, s string, size float32) float32 {
	return max(ButtonSmallHeight.Get(th), h.run.shape(face, s, size).Height())
}

// placeClose lays the close button out and stands it with its end at right, centred down the row from top, rowH
// high. It returns the room it takes from right, with the gap before it, or 0 without one.
func (h *panelHead) placeClose(kids gunim.Children, th *theme.Live, right, top, rowH float32) float32 {
	k, ok := h.child(kids)
	if !ok {
		return 0
	}
	h.close.Tooltip = DialogCloseName.Get(th)
	h.close.IconInk = dialogCloseInk
	s := k.Layout(gunim.Loose(geom.Sz(rowH*4, rowH)))
	k.Place(geom.Pt(right-s.W, top+(rowH-s.H)/2))
	return s.W + IconGap.Get(th)
}

// placeCloseBox places the close button as placeClose does, in a box size square centred where a small button's
// cross stands, so a press anywhere in the box lands on it, and returns the room the small button takes from the row.
func (h *panelHead) placeCloseBox(kids gunim.Children, th *theme.Live, right, top, rowH, size float32) float32 {
	k, ok := h.child(kids)
	if !ok {
		return 0
	}
	h.close.Tooltip = DialogCloseName.Get(th)
	h.close.IconInk = dialogCloseInk
	small := ButtonSmallHeight.Get(th)
	k.Layout(gunim.Tight(geom.Sz(size, size)))
	k.Place(geom.Pt(right-small/2-size/2, top+(rowH-size)/2))
	return small + IconGap.Get(th)
}

// paintTitle paints s, shaped in face at size, from x, centred down the row from top, rowH high, cut to room with
// "…" where it runs past it.
func (h *panelHead) paintTitle(p *paint.Painter, face *text.Face, s string, size, x, top, rowH, room float32, ink color.NRGBA) {
	if s == "" || room <= 0 {
		return
	}
	h.run.shape(face, s, size)
	run := h.ell.fit(&h.run, room)
	run.Paint(p, geom.Pt(x, top+(rowH-run.Height())/2), ink)
}

package widget

import (
	"image/color"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

var (
	// FormGap is the room between a form's rows, and between a label and its field, where the theme leaves
	// [FormRowGap] and [FormLabelGap] unset.
	FormGap = theme.Length("form.gap", 12)
	// FormRowGap is the room between a form's rows. Unset, it is [FormGap].
	FormRowGap = theme.Length("form.row.gap", 12)
	// FormLabelGap is the room between a label and its field. Unset, it is [FormGap].
	FormLabelGap = theme.Length("form.label.gap", 12)
	// FormLabelInk is the colour of a form's labels. Unset, it is [Ink].
	FormLabelInk = theme.Foreground("form.label.ink", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0xff})
	// FormLabelFont is the face of a form's labels, as [MediumFont] for quieter, heavier labels. Nil is [Font].
	FormLabelFont = theme.Choice[*text.Face]("form.label.font", nil)
	// FormLabelSize is the size of a form's labels' text. Unset, it is [TextSize].
	FormLabelSize = theme.FontSize("form.label.size", 0)
	// FormLabelAlign is where a form's labels stand in their column: [text.AlignStart] at its left edge, all in
	// one line, or [text.AlignEnd] against their fields.
	FormLabelAlign = theme.Choice("form.label.align", text.AlignStart)
)

// Form lines up labelled fields: each label beside its field, level
// with the field's first line, the labels in a column of their own as
// wide as the longest, the fields taking the rest. Put one in a [Dialog]'s Body, and Tab moves through
// its fields and the dialog's buttons in turn. A screen reader reads a field by its label, where the field has no
// label of its own.
//
// A field that leaves, as one removed with [gunim.UI.Remove], fades its label out with it and takes the label and its
// row along once its exit ends. The rows under it glide up with the theme's [Reflow] motion.
type Form struct {
	rows []formRow
	// springs holds each row's springs and col.
	springs anim.Group
	// col springs to the width of the labels' column.
	col *anim.Float
	// width is the width of the last layout, so a new one moves the rows at once.
	width float32
	laid  bool
}

type formRow struct {
	label *Label
	field gunim.Node
	// top springs to the row's top, and shown fades the label out with its field.
	top, shown *anim.Float
	// labelLeft, labelRight and fieldLeft are where the last layout put
	// the label's edges and the field's left.
	labelLeft, labelRight, fieldLeft float32
}

// NewForm returns an empty form.
func NewForm() *Form {
	f := &Form{col: anim.NewFloat(0)}
	f.springs.Add(f.col)
	return f
}

// Add adds a row: label beside field. Add every row before the form is
// mounted: Add panics once the form has been laid out. To show and hide
// a field as the user goes, put it in a [Fold] in its row.
func (f *Form) Add(label string, field gunim.Node) *Form {
	if f.laid {
		panic("widget: Form.Add after the form was mounted; show and hide a row's field with a Fold")
	}
	l := NewLabel(label)
	shown := anim.NewFloat(1)
	l.ink = func(th *theme.Live) color.NRGBA { return fadedBy(colorOr(FormLabelInk, Ink, th), shown.Value()) }
	l.sized = formLabelSize
	l.faced = formLabelFace
	r := formRow{label: l, field: field, top: anim.NewFloat(0), shown: shown}
	f.springs.Add(r.top, r.shown)
	f.rows = append(f.rows, r)
	return f
}

func formLabelSize(th *theme.Live) float32 { return lengthOr(FormLabelSize, TextSize, th) }

func formLabelFace(th *theme.Live) *text.Face {
	if face := FormLabelFont.Get(th); face != nil {
		return face
	}
	return faceIn(Font, th)
}

// Focusables returns the fields that take the keyboard, in order.
func (f *Form) Focusables() []gunim.Node {
	var out []gunim.Node
	for _, r := range f.rows {
		if fo, ok := r.field.(gunim.Focusable); ok && fo.Focusable() {
			out = append(out, r.field)
		}
	}
	return out
}

// AccessName implements [gunim.AccessNamer]: a field is called by its label.
func (f *Form) AccessName(child gunim.Node) string {
	for _, r := range f.rows {
		if r.field == child {
			return r.label.Text
		}
	}
	return ""
}

// Children implements [gunim.Composite]: each label, then its field.
func (f *Form) Children() []gunim.Node {
	out := make([]gunim.Node, 0, 2*len(f.rows))
	for _, r := range f.rows {
		out = append(out, r.label, r.field)
	}
	return out
}

// Step implements [gunim.Animator]: a leaving field's label fades, and the rows glide up into the room it gave back.
func (f *Form) Step(dt time.Duration) bool { return f.springs.Step(dt) }

// A leader is a node whose first part stands apart from the rest, as a column whose first child is a field and whose
// second is a message under it. A form centres a label beside it on that part.
type leader interface {
	// lead returns the first part's box in the node's own space, and false where the node has no such part now.
	lead() (geom.Rect, bool)
}

// gone drops the rows whose field has left the tree, with their labels.
func (f *Form) gone(kids gunim.Children) {
	kept := f.rows[:0]
	for _, r := range f.rows {
		if kids.Of(r.field).Node() == nil {
			kids.Drop(r.label)
			f.springs.Remove(r.top, r.shown)
			continue
		}
		kept = append(kept, r)
	}
	clear(f.rows[len(kept):])
	f.rows = kept
}

// Layout implements [gunim.Node].
func (f *Form) Layout(c gunim.Constraints, fr gunim.Frame, kids gunim.Children) geom.Size {
	th := fr.Theme
	rowGap, labelGap := lengthOr(FormRowGap, FormGap, th), lengthOr(FormLabelGap, FormGap, th)
	w := c.Max.W
	if w <= 0 {
		w = DialogWidth.Get(th)
	}
	was := len(f.rows)
	if !fr.Measuring() {
		f.gone(kids)
	}
	// The rows glide where one left, and move at once the first time and when the form's width changes.
	resized := !f.laid || w != f.width
	glide := len(f.rows) != was
	// The labels' column is as wide as the widest, and no more than
	// two fifths of the form.
	labelW := float32(0)
	for _, r := range f.rows {
		if kids.Of(r.field).Node() == nil {
			continue // gone, and dropped at the next layout: a measure counts it out
		}
		s := kids.Of(r.label).Measure(gunim.Constraints{Max: geom.Sz(w*0.4, 0)})
		labelW = max(labelW, s.W)
	}
	// The labels are set in the column's width, and the fields stand past where the column's edge springs to it.
	colW := labelW
	if !fr.Measuring() {
		f.spring(f.col, colW, resized, glide, th)
		labelW = f.col.Value()
	}
	fieldW := max(0, w-labelW-labelGap)
	end := FormLabelAlign.Get(th) == text.AlignEnd
	y := float32(0)
	for i := range f.rows {
		r := &f.rows[i]
		label, field := kids.Of(r.label), kids.Of(r.field)
		if field.Node() == nil {
			continue
		}
		fs := field.Layout(gunim.Constraints{Min: geom.Sz(fieldW, 0), Max: geom.Sz(fieldW, 0)})
		ls := label.Layout(gunim.Constraints{Max: geom.Sz(colW, 0)})
		h := max(fs.H, ls.H)
		fieldTop := (h - fs.H) / 2
		// A label stands at the middle of its field, and beside a field taller than one control, at the middle of
		// its first part: a column's first child, as the field over its message, or else a field's height, as an
		// area's first line.
		labelTop := (h - ls.H) / 2
		if lead, ok := leadOf(field.Node()); ok && h > lead.Max.Y {
			labelTop = max(0, fieldTop+lead.Min.Y+(lead.Size().H-ls.H)/2)
		} else if h > max(ControlHeight.Get(th), FieldHeight.Get(th), ls.H) {
			labelTop = max(0, (FieldHeight.Get(th)-ls.H)/2)
		}
		labelX := float32(0)
		if end {
			labelX = labelW - ls.W
		}
		if !fr.Measuring() {
			// A field on its way out takes its label's ink with it.
			to := float32(1)
			if field.Presence() == gunim.Exiting {
				to = 0
			}
			if r.shown.Target() != to {
				r.shown.Animate(to, Quick.Get(th))
			}
			f.spring(r.top, y, resized, glide, th)
			// The row's top and the label's and field's places in it land on whole device pixels. The engine snaps a
			// still node to them and draws a moving one where it was put, so they stand alike at rest and gliding.
			px := func(v float32) float32 { return wholePixels(v, fr.Scale) }
			top, fieldX := px(r.top.Value()), px(labelW+labelGap)
			field.Place(geom.Pt(fieldX, top+px(fieldTop)))
			label.Place(geom.Pt(px(labelX), top+px(labelTop)))
			r.labelLeft, r.labelRight, r.fieldLeft = px(labelX), px(labelX)+ls.W, fieldX
		}
		y += h + rowGap
	}
	if len(f.rows) > 0 {
		y -= rowGap
	}
	if !fr.Measuring() {
		f.width, f.laid = w, true
	}
	return c.Constrain(geom.Sz(w, y))
}

// spring moves a to v: at once where the form was resized, or where nothing glides, and else with [Reflow].
func (f *Form) spring(a *anim.Float, v float32, resized, glide bool, th *theme.Live) {
	switch {
	case resized || !glide && !a.Active():
		a.Jump(v)
	case a.Target() != v:
		a.Animate(v, Reflow.Get(th))
	}
}

// leadOf is n's first part, where n is a [leader] with one.
func leadOf(n gunim.Node) (geom.Rect, bool) {
	if l, ok := n.(leader); ok {
		return l.lead()
	}
	return geom.Rect{}, false
}

// Paint implements [gunim.Node]: each row's label and field.
func (f *Form) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	for _, r := range f.rows {
		kids.Of(r.label).Paint(p)
		kids.Of(r.field).Paint(p)
	}
}

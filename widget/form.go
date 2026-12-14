package widget

import (
	"image/color"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

var (
	// FormGap is the room between a form's rows, and between a label and its field, where the theme leaves
	// [FormRowGap] and [FormLabelGap] unset.
	FormGap = theme.Length("form.gap", 12)
	// FormRowGap is the room between a form's rows with the labels beside the fields. Unset, it is [FormGap]. With
	// the labels above, as on a page built of its own columns, the rows stand [FieldGap] apart.
	FormRowGap = theme.Length("form.row.gap", 12)
	// FormLabelGap is the room between a label and the field beside it. Unset, it is [FormGap]. A label above its
	// field stands [LabelGap] over it.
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
	// FormHeadingInk is the colour of a form part's heading. Unset, it is [Ink].
	FormHeadingInk = theme.Foreground("form.heading.ink", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0xff})
	// FormHeadingFont is the face of a form part's heading. Nil is [BoldFont].
	FormHeadingFont = theme.Choice[*text.Face]("form.heading.font", nil)
	// FormHeadingSize is the size of a form part's heading's text. Unset, it is [TextSize].
	FormHeadingSize = theme.FontSize("form.heading.size", 0)
	// FormHeadingGap is the room between a form part's heading and its first row.
	FormHeadingGap = theme.Length("form.heading.gap", 12)
	// FormPartGap is the room above and below the rule over a form part's heading. Unset, it is [GroupGap], the gap
	// round a group on a page built of its own rows and columns.
	FormPartGap = theme.Length("form.part.gap", 24)
	// FormRule colours the 1 px rule over a form part's heading. Unset, it is [FieldBorder].
	FormRule = theme.Color("form.rule", color.NRGBA{R: 0x3a, G: 0x40, B: 0x50, A: 0xff})
)

// Form lines up labelled fields: each label beside its field, level
// with the field's first line, the labels in a column of their own as
// wide as the longest, the fields taking the rest. Put one in a [Dialog]'s Body, and Tab moves through
// its fields and the dialog's buttons in turn. A screen reader reads a field by its label, where the field has no
// label of its own.
//
// [Form.Part] splits a form into parts, each under a heading in bold across the form, with a rule over it where rows
// stand above it. Every part's labels share the one column, so the fields of every part start at one edge. A part
// glides open and shut as a [Fold] does: what lies under it in the form, and after the form in a [Flex], moves with
// it on every frame, and as it starts to shut, Tab passes its fields by. A screen reader hears each part's heading
// as a heading, and its fields by their labels. Tab goes through the fields in the order they read.
//
// A field that leaves, as one removed with [gunim.UI.Remove], fades its label out with it and takes the label and its
// row along once its exit ends. The rows under it glide up with the theme's [Reflow] motion.
//
// As the keyboard comes to a field, by Tab, Enter, a tap or code, the scroll views round the form bring the field's
// whole row, label and all, into view, above a keyboard on the screen, with its part's heading for a part's first
// row. Enter in a field that takes typing goes to the next field that does. In the last, or in a control such as a
// check box, Enter submits, but only once every row a scroll view round the form can show has been in view: until
// then it goes to the first row not yet seen. A phone's keyboard labels Enter Next where it goes on.
type Form struct {
	// OnSubmit runs when Enter submits the form. Nil leaves that Enter to what is round the form, as a [Dialog]
	// takes it for its default button.
	OnSubmit func(u *gunim.UI) gunim.Intent
	// LabelsAbove stands each label over its field, [LabelGap] apart, and the rows [FieldGap] apart, as on a narrow
	// touch screen. Unset, the labels stand in a column beside the fields.
	LabelsAbove bool

	// parts are the form's parts: the first, with no heading, holds the rows added before any [Form.Part].
	parts []*FormPart
	// springs holds col and each part's top and open.
	springs anim.Group
	// col springs to the width of the labels' column.
	col *anim.Float
	// width is the width of the last layout, so a new one moves the rows at once.
	width float32
	laid  bool
	// grew is how far the last step grew the form's height, as parts opened and shut.
	grew float32
	// focused is the node that had the keyboard at the last layout, and keyboard how far up a keyboard on the screen
	// reached then.
	focused  gunim.Node
	keyboard float32
	// held says the form took the press of Enter that started the hold now, so it takes the repeats too.
	held bool
}

// FormPart is a part of a [Form] under a heading, made by [Form.Part].
type FormPart struct {
	form    *Form
	heading *formHeading
	rows    []formRow
	// springs holds each row's springs.
	springs anim.Group
	// top springs to the part's top in the form, and open to how far it is open, from 0 to 1.
	top, open *anim.Float
	shut      bool
	// full is the part's height open, band the height of the gaps and the rule over its heading, all in sight, and
	// base the height under them. box is its size as shown, and ruleY the top of the rule.
	full, band, base float32
	box              geom.Size
	ruleY            float32
	// rule is how far the rule and its gaps show over the heading, from 0 to 1: as far as any part above that shows
	// a heading or a row is open, so they glide away as the parts above shut. The form sets it before it lays the
	// part out.
	rule float32
	// labelW is the width of the labels' column, gliding, colW the width the labels are set in, and resized whether
	// the form's width changed: the form sets them before it lays the part out.
	labelW, colW float32
	resized      bool
	// dropped is set by a layout that dropped a row whose field had left.
	dropped bool
	laid    bool
	// at is where the form placed the part at the last layout.
	at float32
}

type formRow struct {
	label *Label
	field gunim.Node
	// top springs to the row's top in its part, and shown fades the label out with its field.
	top, shown *anim.Float
	// wide is the label laid out for the column's width.
	wide laidText
	// labelLeft, labelRight and fieldLeft are where the last layout put
	// the label's edges and the field's left.
	labelLeft, labelRight, fieldLeft float32
	// box is the row, label and field, in its part's space at the last layout. seen says it has been in view, and
	// tried that the form brought the keyboard to it, which tried to bring it into view.
	box         geom.Rect
	seen, tried bool
}

// formHeading is a form part's heading: a label a screen reader hears as a heading.
type formHeading struct{ *Label }

// Access implements [gunim.Accessible]: a heading, named by its words.
func (h *formHeading) Access() access.Info {
	return access.Info{Role: access.RoleHeading, Name: h.Text}
}

// NewForm returns an empty form.
func NewForm() *Form {
	f := &Form{col: anim.NewFloat(0)}
	f.springs.Add(f.col)
	f.newPart("")
	return f
}

// newPart adds a part to the form, headed title, or with no heading for "".
func (f *Form) newPart(title string) *FormPart {
	p := &FormPart{form: f, top: anim.NewFloat(0), open: anim.NewFloat(1)}
	if title != "" {
		l := NewLabel(title)
		l.ink = func(th *theme.Live) color.NRGBA { return colorOr(FormHeadingInk, Ink, th) }
		l.sized = func(th *theme.Live) float32 { return lengthOr(FormHeadingSize, TextSize, th) }
		l.faced = func(th *theme.Live) *text.Face { return headFace(FormHeadingFont, th) }
		p.heading = &formHeading{l}
	}
	f.springs.Add(p.top, p.open)
	f.parts = append(f.parts, p)
	return p
}

// mounted panics where the form has been laid out, for what must come before.
func (f *Form) mounted(what string) {
	if f.laid {
		panic("widget: " + what + " after the form was mounted; show and hide a row's field with a Fold")
	}
}

// Add adds a row: label beside field, in the last part made by [Form.Part], or before every part where there is
// none. Add every row before the form is mounted: Add panics once the form has been laid out. To show and hide
// a field as the user goes, put it in a [Fold] in its row.
func (f *Form) Add(label string, field gunim.Node) *Form {
	f.mounted("Form.Add")
	f.parts[len(f.parts)-1].addRow(label, field)
	return f
}

// Part starts a part of the form under the heading title, and returns it. The rows added after it, with
// [FormPart.Add] or [Form.Add], go in it. Make every part before the form is mounted: Part panics once the form has
// been laid out.
//
//	form := widget.NewForm()
//	form.Part("Sharing").Add("Your name", name).Add("Your colour", colour)
//	form.Part("Start").Add("On start, open", start).Add("Logo", logo)
func (f *Form) Part(title string) *FormPart {
	f.mounted("Form.Part")
	return f.newPart(title)
}

// Add adds a row to the part: label beside field. Add every row before the form is mounted: Add panics once the form
// has been laid out.
func (p *FormPart) Add(label string, field gunim.Node) *FormPart {
	p.form.mounted("FormPart.Add")
	p.addRow(label, field)
	return p
}

// addRow adds a row to the part: label beside field.
func (p *FormPart) addRow(label string, field gunim.Node) {
	l := NewLabel(label)
	shown := anim.NewFloat(1)
	l.ink = func(th *theme.Live) color.NRGBA { return fadedBy(colorOr(FormLabelInk, Ink, th), shown.Value()) }
	l.sized = formLabelSize
	l.faced = formLabelFace
	r := formRow{label: l, field: field, top: anim.NewFloat(0), shown: shown}
	p.springs.Add(r.top, r.shown)
	p.rows = append(p.rows, r)
}

// Title returns the part's heading.
func (p *FormPart) Title() string {
	if p.heading == nil {
		return ""
	}
	return p.heading.Text
}

// Open reports whether the part is open, or opening.
func (p *FormPart) Open() bool { return !p.shut }

// SetOpen opens or shuts the part and sends no intent. Once the form is laid out the part glides, with what lies
// under it; before that, or with a nil u, it jumps. A part shut takes no room. As it starts to shut, Tab passes its
// fields by, and the keyboard in it goes to the field before it, as Shift+Tab would take it.
func (p *FormPart) SetOpen(open bool, u *gunim.UI) {
	if open == !p.shut {
		return
	}
	p.shut = !open
	to := anim.OnOff(open)
	if !p.form.laid || u == nil {
		p.open.Jump(to)
		return
	}
	if open {
		u.Cue(gunim.CueOpen, p)
	} else {
		u.Cue(gunim.CueClose, p)
	}
	p.open.Animate(to, FoldMotion.Get(u.Theme()))
	u.Invalidate()
}

// shown is how far the part is open, from 0 to 1.
func (p *FormPart) shown() float32 { return min(max(p.open.Value(), 0), 1) }

func formLabelSize(th *theme.Live) float32 { return lengthOr(FormLabelSize, TextSize, th) }

func formLabelFace(th *theme.Live) *text.Face {
	if face := FormLabelFont.Get(th); face != nil {
		return face
	}
	return faceIn(Font, th)
}

// Parts returns the parts [Form.Part] made, in order.
func (f *Form) Parts() []*FormPart {
	out := make([]*FormPart, 0, len(f.parts)-1)
	for _, p := range f.parts {
		if p.heading != nil {
			out = append(out, p)
		}
	}
	return out
}

// Focusables returns the fields that take the keyboard, in order, but those of a part shut.
func (f *Form) Focusables() []gunim.Node {
	var out []gunim.Node
	for _, p := range f.parts {
		if p.shut {
			continue
		}
		for _, r := range p.rows {
			if fo, ok := r.field.(gunim.Focusable); ok && fo.Focusable() {
				out = append(out, r.field)
			}
		}
	}
	return out
}

// Children implements [gunim.Composite]: the parts, in order.
func (f *Form) Children() []gunim.Node {
	out := make([]gunim.Node, len(f.parts))
	for i, p := range f.parts {
		out[i] = p
	}
	return out
}

// Step implements [gunim.Animator]: parts glide open and shut, a leaving field's label fades, and the rows glide up
// into the room it gave back.
func (f *Form) Step(dt time.Duration) bool {
	was := f.shownHeight()
	moving := f.springs.Step(dt)
	f.grew = f.shownHeight() - was
	return moving
}

// shownHeight is how tall the parts stand, as far open as each is, each with as much of its rule's band as shows.
func (f *Form) shownHeight() float32 {
	h := float32(0)
	for _, p := range f.parts {
		h += (p.base + p.band*f.ruleOver(p)) * p.shown()
	}
	return h
}

// ruleOver is how far the rule over p's heading shows, from 0 to 1: as far open as the most open part above it that
// shows anything, its heading or a row. The form's first part, with no heading, and a part with nothing above it have
// none.
func (f *Form) ruleOver(p *FormPart) float32 {
	if p.heading == nil {
		return 0
	}
	over := float32(0)
	for _, q := range f.parts {
		if q == p {
			break
		}
		if q.heading != nil || len(q.rows) > 0 {
			over = max(over, q.shown())
		}
	}
	return over
}

// SizeMoved implements [gunim.SizeMover]: how far the last step's parts opening and shutting took the form's height.
func (f *Form) SizeMoved() geom.Size { return geom.Sz(0, f.grew) }

// A leader is a node whose first part stands apart from the rest, as a column whose first child is a field and whose
// second is a message under it. A form centres a label beside it on that part.
type leader interface {
	// lead returns the first part's box in the node's own space, and false where the node has no such part now.
	lead() (geom.Rect, bool)
}

// widest is the width of the widest label, set in w's two fifths, of every part's, a shut part's too, so the fields
// stand still as parts open and shut.
func (f *Form) widest(fr gunim.Frame, w float32) float32 {
	if f.LabelsAbove {
		return w
	}
	labelW := float32(0)
	for _, p := range f.parts {
		for i := range p.rows {
			l := p.rows[i].label
			s := p.rows[i].wide.layout(l.faceIn(fr.Theme), l.shown(), l.style(fr), w*0.4).Size
			labelW = max(labelW, s.W)
		}
	}
	return labelW
}

// Layout implements [gunim.Node]: the parts one under another, each as far open as it is, all with one column of
// labels.
func (f *Form) Layout(c gunim.Constraints, fr gunim.Frame, kids gunim.Children) geom.Size {
	th := fr.Theme
	w := c.Max.W
	if w <= 0 {
		w = DialogWidth.Get(th)
	}
	// The rows move at once the first time and when the form's width changes.
	resized := !f.laid || w != f.width
	// The labels are set in the column's width, and the fields stand past where the column's edge springs to it.
	colW := f.widest(fr, w)
	if fr.Measuring() {
		return c.Constrain(geom.Sz(w, f.layParts(fr, kids, w, colW, colW, resized)))
	}
	f.spring(f.col, colW, resized, false, th)
	y := f.layParts(fr, kids, w, f.col.Value(), colW, resized)
	if dropped := f.dropped(); dropped {
		// A row left: the column glides to the labels left, where it changes, and the parts take it.
		if now := f.widest(fr, w); now != colW {
			colW = now
			f.spring(f.col, colW, resized, true, th)
			y = f.layParts(fr, kids, w, f.col.Value(), colW, resized)
		}
	}
	f.width, f.laid = w, true
	f.followFocus(fr)
	texts := f.texts()
	for i, n := range texts {
		if e, ok := n.(interface{ enterNext(bool) }); ok {
			e.enterNext(i < len(texts)-1)
		}
	}
	return c.Constrain(geom.Sz(w, y))
}

// texts returns the nodes that take typing in the form's open parts, in order.
func (f *Form) texts() []gunim.Node {
	var out []gunim.Node
	var walk func(n gunim.Node)
	walk = func(n gunim.Node) {
		if c, ok := n.(gunim.Closer); ok && c.Closing() {
			return
		}
		if t, ok := n.(gunim.TextTaker); ok && t.TakesText() {
			if fo, ok := n.(gunim.Focusable); !ok || fo.Focusable() {
				out = append(out, n)
			}
			return
		}
		if c, ok := n.(gunim.Composite); ok {
			for _, k := range c.Children() {
				walk(k)
			}
		}
	}
	for _, p := range f.parts {
		if p.shut {
			continue
		}
		for _, r := range p.rows {
			walk(r.field)
		}
	}
	return out
}

// followFocus brings the focused field's row into view where the keyboard has come to a field of the form, or a
// keyboard on the screen has moved, since the last layout.
func (f *Form) followFocus(fr gunim.Frame) {
	u := fr.UI()
	if u == nil {
		return
	}
	n := u.Focused()
	moved := n != f.focused || fr.Keyboard != f.keyboard
	f.focused, f.keyboard = n, fr.Keyboard
	if row := f.rowOf(u); moved && row != nil {
		row.tried = true
		u.Reveal(n)
	}
}

// rowOf returns the row of an open part whose field has the keyboard, or nil.
func (f *Form) rowOf(u *gunim.UI) *formRow {
	for _, p := range f.parts {
		if p.shut {
			continue
		}
		for i := range p.rows {
			if u.HasFocus(p.rows[i].field) {
				return &p.rows[i]
			}
		}
	}
	return nil
}

// Reveal implements [gunim.Revealer]: a field's whole row, its label too, comes into view through the scroll views
// round the form.
func (f *Form) Reveal(r geom.Rect, u *gunim.UI) {
	for _, p := range f.parts {
		if p.shut {
			continue
		}
		for i, row := range p.rows {
			box := row.box.Add(geom.Pt(0, p.at))
			if i == 0 && p.heading != nil {
				box.Min.Y = p.at
			}
			if r.Min.Y < box.Max.Y && r.Max.Y > box.Min.Y {
				u.RevealRect(f, box.Union(r))
				return
			}
		}
	}
}

// Handle implements [gunim.Handler]: Enter in a field that takes typing goes to the next that does, and in the last,
// or in a control, submits once every row has been in view. Held down, it acts once, and its repeats go where the
// press that started it went.
func (f *Form) Handle(e input.Event, u *gunim.UI) bool {
	k, ok := e.(input.KeyPress)
	if !ok || k.Key != input.KeyEnter && k.Key != input.KeyKPEnter || k.Mods != 0 || f.rowOf(u) == nil {
		return false
	}
	if k.Repeat {
		return f.held
	}
	f.held = f.enter(u)
	return f.held
}

// enter acts on a press of Enter, and reports whether the form took it.
func (f *Form) enter(u *gunim.UI) bool {
	if next := f.nextText(u); next != nil {
		u.FocusFirst(next)
		return true
	}
	if row := f.unseen(u); row != nil {
		row.tried = true
		was := u.Focused()
		if !u.FocusFirst(row.field) {
			u.Focus(was)
			u.Reveal(row.field)
		}
		return true
	}
	if f.OnSubmit == nil {
		return false
	}
	act0(u, f, gunim.CuePress, f.OnSubmit)
	return true
}

// nextText returns the node after the focused one that takes typing, where the focused one does, or nil.
func (f *Form) nextText(u *gunim.UI) gunim.Node {
	if !u.FocusTakesText() {
		return nil
	}
	texts := f.texts()
	for i, n := range texts {
		if n == u.Focused() && i+1 < len(texts) {
			return texts[i+1]
		}
	}
	return nil
}

// unseen returns the first row of an open part, with room, that has not been in view and that the form has not
// tried to bring into view, or nil. It is nil where no scroll view round the form scrolls, which could bring one
// into view.
func (f *Form) unseen(u *gunim.UI) *formRow {
	if !u.ScrollsAround(f, geom.Pt(0, 1)) {
		return nil
	}
	for _, p := range f.parts {
		if p.shut {
			continue
		}
		for i := range p.rows {
			if r := &p.rows[i]; !r.seen && !r.tried && !r.box.Empty() {
				return r
			}
		}
	}
	return nil
}

// dropped reports whether the last layout of a part dropped a row.
func (f *Form) dropped() bool {
	for _, p := range f.parts {
		if p.dropped {
			return true
		}
	}
	return false
}

// layParts lays the parts out w wide, the labels' column labelW wide and the labels set colW wide, one under another,
// and returns how tall they stand.
func (f *Form) layParts(fr gunim.Frame, kids gunim.Children, w, labelW, colW float32, resized bool) float32 {
	th := fr.Theme
	cs := gunim.Constraints{Min: geom.Sz(w, 0), Max: geom.Sz(w, 0)}
	y := float32(0)
	// glide is set once a part above dropped a row: the parts under it glide up into the room it gave back.
	glide := false
	for _, p := range f.parts {
		k := kids.Of(p)
		p.labelW, p.colW, p.resized = labelW, colW, resized
		p.rule = f.ruleOver(p)
		if fr.Measuring() {
			y += k.Measure(cs).H
			continue
		}
		s := k.Layout(cs)
		f.spring(p.top, y, resized, glide, th)
		p.at = wholePixels(p.top.Value(), fr.Scale)
		k.Place(geom.Pt(0, p.at))
		glide = glide || p.dropped
		y += s.H
	}
	return y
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

// Paint implements [gunim.Node]: each part.
func (f *Form) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	for k := range kids.All {
		k.Paint(p)
	}
}

// AccessName implements [gunim.AccessNamer]: a field is called by its label.
func (p *FormPart) AccessName(child gunim.Node) string {
	for _, r := range p.rows {
		if r.field == child {
			return r.label.Text
		}
	}
	return ""
}

// Children implements [gunim.Composite]: the heading, then each label and its field.
func (p *FormPart) Children() []gunim.Node {
	out := make([]gunim.Node, 0, 2*len(p.rows)+1)
	if p.heading != nil {
		out = append(out, p.heading)
	}
	for _, r := range p.rows {
		out = append(out, r.label, r.field)
	}
	return out
}

// Step implements [gunim.Animator]: a leaving field's label fades, and the rows glide up into the room it gave back.
func (p *FormPart) Step(dt time.Duration) bool { return p.springs.Step(dt) }

// Closing implements [gunim.Closer]: a part shut, or gliding shut, is out of the keyboard's order, and the keyboard
// leaves it.
func (p *FormPart) Closing() bool { return p.shut }

// Covers implements [gunim.Shaped]: only what shows of the part takes the pointer.
func (p *FormPart) Covers(pt geom.Point) bool { return p.box.H > 0.5 && pt.Y >= 0 && pt.Y < p.box.H }

// gone drops the rows whose field has left the tree, with their labels, and reports whether it dropped any.
func (p *FormPart) gone(kids gunim.Children) bool {
	kept := p.rows[:0]
	for _, r := range p.rows {
		if kids.Of(r.field).Node() == nil {
			kids.Drop(r.label)
			p.springs.Remove(r.top, r.shown)
			continue
		}
		kept = append(kept, r)
	}
	dropped := len(kept) != len(p.rows)
	clear(p.rows[len(kept):])
	p.rows = kept
	return dropped
}

// Layout implements [gunim.Node]: the rule and the heading, where the part has them, and the rows under them, in the
// column of labels the form gives.
func (p *FormPart) Layout(c gunim.Constraints, fr gunim.Frame, kids gunim.Children) geom.Size {
	th := fr.Theme
	rowGap, labelGap := lengthOr(FormRowGap, FormGap, th), lengthOr(FormLabelGap, FormGap, th)
	w := c.Max.W
	measuring := fr.Measuring()
	glide := false
	if !measuring {
		p.dropped = p.gone(kids)
		glide = p.dropped
	}
	// The row's top and the label's and field's places in it land on whole device pixels. The engine snaps a
	// still node to them and draws a moving one where it was put, so they stand alike at rest and gliding.
	px := func(v float32) float32 { return wholePixels(v, fr.Scale) }
	y, band := float32(0), float32(0)
	if p.heading != nil {
		// The gaps and the rule shrink with the parts above as they shut, so the heading glides up to the top.
		gap := lengthOr(FormPartGap, GroupGap, th)
		band = 2*gap + 1
		y += gap * p.rule
		p.ruleY = px(y)
		y += (1 + gap) * p.rule
		h := kids.Of(p.heading)
		hs := h.Layout(gunim.Constraints{Max: geom.Sz(w, 0)})
		if !measuring {
			h.Place(geom.Pt(0, px(y)))
		}
		y += hs.H
		if len(p.rows) > 0 {
			y += FormHeadingGap.Get(th)
		}
	}
	labelW, colW := p.labelW, p.colW
	above := p.form.LabelsAbove
	if above {
		labelW, rowGap, labelGap = 0, FieldGap.Get(th), LabelGap.Get(th)
	}
	fieldW := max(0, w-labelW-labelGap)
	if above {
		fieldW = w
	}
	end := FormLabelAlign.Get(th) == text.AlignEnd && !above
	for i := range p.rows {
		r := &p.rows[i]
		label, field := kids.Of(r.label), kids.Of(r.field)
		if field.Node() == nil {
			continue // gone, and dropped at the next layout: a measure counts it out
		}
		fs := field.Layout(gunim.Constraints{Min: geom.Sz(fieldW, 0), Max: geom.Sz(fieldW, 0)})
		ls := label.Layout(gunim.Constraints{Max: geom.Sz(colW, 0)})
		h := max(fs.H, ls.H)
		fieldTop := (h - fs.H) / 2
		// A label stands at the middle of its field, and beside a field taller than one control, at the middle of
		// its first part: a column's first child, as the field over its message, or a checkbox's first line over
		// its detail, or else a field's height, as an area's first line.
		labelTop := (h - ls.H) / 2
		if above {
			// The label over its field, and a row with no label words the field alone
			fieldTop, labelTop = 0, 0
			if r.label.Text != "" {
				fieldTop = ls.H + labelGap
			}
			h = fieldTop + fs.H
		} else if lead, ok := leadOf(field.Node()); ok && h > lead.Max.Y {
			labelTop = max(0, fieldTop+lead.Min.Y+(lead.Size().H-ls.H)/2)
		} else if h > max(ControlHeight.Get(th), FieldHeight.Get(th), ls.H) {
			labelTop = max(0, (FieldHeight.Get(th)-ls.H)/2)
		}
		labelX := float32(0)
		if end {
			labelX = labelW - ls.W
		}
		if !measuring {
			// A field on its way out takes its label's ink with it.
			to := float32(1)
			if field.Presence() == gunim.Exiting {
				to = 0
			}
			if r.shown.Target() != to {
				r.shown.Animate(to, Quick.Get(th))
			}
			p.form.spring(r.top, y, p.resized, glide, th)
			top, fieldX := px(r.top.Value()), px(labelW+labelGap)
			if above {
				fieldX = 0
			}
			field.Place(geom.Pt(fieldX, top+px(fieldTop)))
			label.Place(geom.Pt(px(labelX), top+px(labelTop)))
			r.labelLeft, r.labelRight, r.fieldLeft = px(labelX), px(labelX)+ls.W, fieldX
			r.box = geom.Rc(0, top, w, h)
		}
		y += h + rowGap
	}
	if len(p.rows) > 0 {
		y -= rowGap
	}
	if !measuring {
		p.full, p.band, p.base, p.laid = y, band, y-band*p.rule, true
	}
	p.box = c.Constrain(geom.Sz(w, y*p.shown()))
	return p.box
}

// see marks the rows that show whole, or as much as the view holds, in the part of the window a keyboard on the
// screen leaves in sight. A row a fling carries past counts as seen once a frame draws it so.
func (p *FormPart) see(pt *paint.Painter, f gunim.Frame) {
	var place windowPlace
	place.note(f, p)
	view := place.window(p.box)
	view.Max.Y -= f.Keyboard
	if clip, ok := pt.Visible(); ok {
		view = geom.Rect{Min: geom.Pt(max(view.Min.X, clip.Min.X), max(view.Min.Y, clip.Min.Y)),
			Max: geom.Pt(min(view.Max.X, clip.Max.X), min(view.Max.Y, clip.Max.Y))}
	}
	if view.Empty() {
		return
	}
	for i := range p.rows {
		r := &p.rows[i]
		if r.seen || r.box.Empty() {
			continue
		}
		shows := min(r.box.Max.Y, view.Max.Y) - max(r.box.Min.Y, view.Min.Y)
		r.seen = shows >= min(r.box.Size().H, view.Size().H)-0.5
	}
}

// leadOf is n's first part, where n is a [leader] with one.
func leadOf(n gunim.Node) (geom.Rect, bool) {
	if l, ok := n.(leader); ok {
		return l.lead()
	}
	return geom.Rect{}, false
}

// Paint implements [gunim.Node]: the rule, the heading, and each row's label and field, clipped to what shows and
// fading while the part glides open or shut.
func (p *FormPart) Paint(pt *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	t := p.shown()
	if t < 0.001 {
		return
	}
	if t < 0.999 {
		defer pt.Layer(paint.LayerOpts{Bounds: geom.Rect{Max: box.Point()}, Opacity: t * t, Clip: true})()
	}
	if p.rule > 0.001 {
		pt.RRect(geom.Rc(0, p.ruleY, box.W, 1), 0, paint.Solid(fadedBy(colorOr(FormRule, FieldBorder, f.Theme), p.rule)))
	}
	if p.heading != nil {
		kids.Of(p.heading).Paint(pt)
	}
	p.see(pt, f)
	// The rows still listed: a label dropped with its field is gone at once.
	for _, r := range p.rows {
		kids.Of(r.label).Paint(pt)
		kids.Of(r.field).Paint(pt)
	}
}

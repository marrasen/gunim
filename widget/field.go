package widget

import (
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// TextField is a single line of editable text.
//
// It takes typing, deleting, the arrow, Home and End keys with Shift to
// select and Ctrl to move by word, clicks and drags, double and triple
// clicks, and Ctrl+A, C, X and V. The arrow keys follow the screen, so
// in text that mixes directions the caret moves the way the key points.
// The caret and the selection glide to where they go with the theme's
// [Caret] motion, the text slides sideways to keep the caret in view,
// and focus lights the field's edge in the accent colour with a soft
// halo round it. The edge lights as the pointer comes over the field,
// and turns red, with the words of Problem under the field, while it
// has a problem.
//
// While the field has focus, keys pressed without Ctrl, Alt or Super
// stop at it, so typing never sets off a window's shortcuts. The
// function keys go on.
//
// An input method composes in place: the composition shows at the caret,
// underlined, with the input method's own caret or highlight inside it,
// until it commits.
type TextField struct {
	Control
	// Placeholder shows faint while the field is empty. Once laid out,
	// a new one fades in as the one before fades out.
	Placeholder string
	// Icon shows at the start of the field in the placeholder's colour, such as icon.Search.
	Icon *icon.Icon
	// Prefix is written before the text in the placeholder's colour, such as the "#" before a colour in hex. It stays
	// apart from what the user types: the caret keeps to the text, and Text holds the text alone. It stands at the
	// field's start whatever Align says. A screen reader hears it before the text.
	Prefix string
	// Clearable shows an X at the end while the field has text. Clicking it or pressing Escape empties the field.
	Clearable bool
	// KeyHint is the shortcut that brings the keyboard to the field, such as "Ctrl K" on a search field. It shows at
	// the field's end as a keycap for each key, as a [Palette]'s hints do, in the [PaletteKeyInk] and the other
	// PaletteKey tokens. It shows while the field is empty and lacks the keyboard, and fades out as the field takes
	// the keyboard or text. The field only shows the shortcut: the app binds the keys.
	KeyHint string
	// Face is the face the text is set in, and the theme's [Font] when unset.
	Face theme.Token[*text.Face]
	// Height, when set, is the field's height in place of the theme's [FieldHeight], for a compact field in a dense
	// list.
	Height theme.Token[float32]
	// Bare draws no box: no fill, edge, focus halo, or the tints of hover, press, a problem or being disabled. It is
	// for a field set in something that draws its own, as the query row of a [Palette]. The caret still shows where
	// the keyboard is, and a problem's words still show under the field.
	Bare bool
	// Secret shows each character as a dot, as a password field does,
	// keeps the text off the clipboard, and gives a screen reader no
	// value to read. An eye at the end of the field shows the text in
	// place of the dots while it is pressed in, and the text stays off the
	// clipboard. As in Windows' own password boxes, the eye is not a Tab
	// stop, so a form's Tab order stays as it was: Alt+F8 in the field
	// shows and hides the text from the keyboard. A press on the eye gives
	// the field the keyboard, and the text shows only while the field has
	// it (see KeepShown). A screen reader may read the text while it shows.
	// A type that embeds TextField and has its own Children gets no eye;
	// Alt+F8 still works there. Linux window managers commonly take Alt+F8
	// to resize the window, so there the eye is reached by mouse or screen
	// reader.
	Secret bool
	// SkipEye leaves the eye out of a Secret field, and turns off Alt+F8.
	SkipEye bool
	// AsTyped keeps the text as it is typed, as a search field's or a
	// name's: a phone's keyboard corrects nothing in it, capitalizes
	// nothing and offers no words. Set it before the field takes the
	// keyboard: changed while the keyboard is up, some keyboards change
	// only the next time. A Secret field offers no words in any case.
	AsTyped bool
	// EyeLabel is what the eye's tooltip and a screen reader call it,
	// such as "Show password". It is "Show text" when "". A screen reader
	// also says whether the eye is pressed in. EyeHideLabel is what the
	// tooltip says while the text shows, such as "Hide password". It is
	// "Hide text" when "".
	EyeLabel, EyeHideLabel string
	// KeepShown keeps the text shown while the field lacks the keyboard,
	// while another window has the keyboard, and while the window is hidden. Without it the field hides the text
	// again then.
	KeepShown bool
	// OnChange runs on the UI goroutine each time the user changes the
	// text, and OnCommit when they press Enter. Each may act in the window
	// through u, as a palette filters its list as the query changes; a
	// non-nil result is sent to the application as the field's intent.
	OnChange func(text string, u *gunim.UI) gunim.Intent
	OnCommit func(text string, u *gunim.UI) gunim.Intent
	// Keys, when set, hears each key pressed in the field before the
	// field uses it, and takes it from the field by reporting true: for
	// a field that lends some of its keys to what is around it, as Left
	// and Right to a row of buttons.
	Keys func(e input.KeyPress, u *gunim.UI) bool
	// Ghost is a suggestion for the rest of the text, such as the rest
	// of a folder's name, shown faintly after the caret while the caret
	// is at the end. Tab or Right takes it. Set it from OnChange.
	Ghost string
	// Align puts text shorter than the field against its left edge,
	// AlignStart, its right edge, AlignEnd, or in its middle, as a
	// column of numbers lines up on the right. Text longer than the
	// field scrolls as it always does.
	Align text.Align
	// Problem, when set, says what is wrong with the text, such as "Enter a whole address.": the field's edge turns
	// [FieldError], an alert shows at its end, and the words show under the field in [FieldErrorInk], wrapped to its
	// width on up to four lines, where its height leaves room. The field grows to hold them, glides to the height of
	// other words while they show, and shrinks back as Problem is cleared. A screen reader reads them as the field's
	// description.
	Problem string

	editor

	focus   *anim.Float
	caretAt *anim.Float
	selA    *anim.Float
	selB    *anim.Float
	scroll  *anim.Float
	// flash runs from 1 down to 0 after Flash, tinting the field.
	flash *anim.Float
	// clearOn runs from 0 to 1 as the X shows, and clearHot as the pointer comes over it.
	clearOn  *anim.Float
	clearHot *anim.Float
	// clearing says a primary press on the X is held.
	clearing bool
	// hintOn runs from 0 to 1 as the key hint shows, hintKeys are its keys shaped, and hintW the room it takes with
	// the gap before it, from the last layout: 0 while it is hidden or out of room. hintEnd is where its keys ended
	// at the last layout that showed it, where it fades out. hintKept says the hint is fading out and keeps its room
	// until it is gone, so the text never runs under it.
	hintOn   *anim.Float
	hintKeys keycaps
	hintW    float32
	hintEnd  float32
	hintKept bool
	// pressed, when set, runs from 0 to 1 as a widget built on the
	// field is pressed, and tints it [FieldPressed]; caretless hides
	// the caret meanwhile. A number field's drag sets them.
	pressed   *anim.Float
	caretless bool
	// unit is written after the text in the placeholder's colour, apart from what is typed, as a number's unit.
	// steps, when set, are a number field's steppers at the end of the field.
	unit  string
	steps *numberSteps
	// phSwap fades the placeholder from the words before to new ones,
	// and phWas is the one before, shaped.
	phSwap *textSwap
	phWas  shapedText

	// trouble is the Problem shown, and below the room its words take under the field at the last layout.
	trouble fieldProblem
	below   float32
	// stepsW, alertW and unitW are the room the steppers, the alert and the unit take at the last layout.
	stepsW, alertW, unitW float32
	// caretW is the caret's width at the last layout.
	caretW float32
	// phRun, ghostRun and unitRun are the placeholder, the ghost and the unit, shaped once.
	phRun, ghostRun, unitRun shapedText
	// prefixRun is Prefix, shaped once.
	prefixRun shapedText
	// keysAsked says a number field built on the field has asked Keys about the key it handles now.
	keysAsked bool
	// onLost, when set, hears the keyboard leave the field, for a widget that holds it over something.
	onLost func(u *gunim.UI)

	// aside runs from 0 to 1 as the placeholder slides clear of the caret: while the field has the keyboard and the
	// caret shows.
	aside *anim.Float

	// size is the field's size at its last layout, and lead and trail the room before and after the text. trailAt
	// glides to trail, so text that Align puts against the end or in the middle glides as parts after it, such as
	// a problem's alert, come and go; trailSet says it has been put there once.
	size        geom.Size
	lead, trail float32
	trailAt     *anim.Float
	trailSet    bool
	// line is the text as shaped, kept up as it changes; dots are the
	// dots a secret shows in its place, and wasSecret whether the line
	// holds them.
	line      longLine
	dots      []rune
	wasSecret bool

	// eye is the eye of a Secret field, eyeOn whether it shows, and
	// showing whether the text shows in place of the dots. fits says which
	// of the icon, the X and the eye fit in the field's width.
	eye     *fieldEye
	eyeOn   bool
	eyeX    float32
	showing bool
	fits    fieldFits
}

// NewTextField returns an empty field.
func NewTextField() *TextField {
	t := &TextField{
		Control:  newControl(),
		focus:    anim.NewFloat(0),
		caretAt:  anim.NewFloat(0),
		selA:     anim.NewFloat(0),
		selB:     anim.NewFloat(0),
		scroll:   anim.NewFloat(0),
		flash:    anim.NewFloat(0),
		clearOn:  anim.NewFloat(0),
		clearHot: anim.NewFloat(0),
		hintOn:   anim.NewFloat(0),
		trailAt:  anim.NewFloat(0),
		aside:    anim.NewFloat(0),
		trouble:  newFieldProblem(),
		caretW:   FieldCaretWidth.Default(),
		phSwap:   newTextSwap(),
	}
	t.changed = func(u *gunim.UI) {
		if t.OnChange != nil {
			send(u, t, t.OnChange(t.Text(), u))
		}
	}
	return t
}

// TakesText implements [gunim.TextTaker], so an input method composes
// into the field.
func (t *TextField) TakesText() bool { return true }

// RawText implements [gunim.RawTexter]: an AsTyped field takes its text
// as it is typed.
func (t *TextField) RawText() bool { return t.AsTyped }

// TextCaret implements [gunim.CaretReporter].
func (t *TextField) TextCaret() geom.Rect {
	h := t.line.Height()
	y := (t.size.H - h) / 2
	return geom.Rc(t.origin()+t.caretAt.Value(), y, t.caretW, h)
}

// caretRect returns where a caret before rune i would stand, in the
// field's space.
func (t *TextField) caretRect(i int) geom.Rect {
	h := t.line.Height()
	return geom.Rc(t.origin()+t.line.CaretX(i), (t.size.H-h)/2, t.caretW, h)
}

// origin returns where the text starts, in the field's space: after
// the room before it, moved by Align and by the scroll.
func (t *TextField) origin() float32 { return t.lead + t.shift() - t.scroll.Value() }

// shift returns how far Align moves text shorter than the field from its start, in the room after the text as it
// glides.
func (t *TextField) shift() float32 {
	return alignShift(t.Align, t.size.W-t.lead-t.trailAt.Value()-t.line.Advance)
}

// hostIndex returns the rune a press at p in the field's space is before.
func (t *TextField) hostIndex(p geom.Point, u *gunim.UI) int { return t.indexAt(p, u) }

// Text returns the field's text.
func (t *TextField) Text() string { return t.textString() }

// SetText replaces the text, puts the caret at its end, and sends no
// intent. The field draws it on the next frame; u may be nil, as before
// the field is laid out. An application that sets the text on every
// change it hears about should skip the ones the field sent, or it will
// move the caret under the user's fingers.
func (t *TextField) SetText(s string, u *gunim.UI) {
	t.setText([]rune(s))
	t.set(len(t.text), false)
	t.forget()
	if u != nil {
		u.Invalidate()
	}
}

// Select selects the text from rune start to rune end, with the caret at
// end, such as a file's name without its extension. Call it from a
// view's update function.
func (t *TextField) Select(start, end int) {
	t.set(start, false)
	t.set(end, true)
}

// Flash tints the field in the accent colour and fades it back, to
// show that something other than typing changed it, such as a button
// that fills it in. A hidden field changes only its dots, which are
// easy to miss.
func (t *TextField) Flash() {
	t.flash.Jump(1)
	t.flash.Animate(0, anim.Tween{Duration: flashTime, Ease: anim.EaseInOut})
}

// flashTime is how long a flash takes to fade.
const flashTime = 700 * time.Millisecond

// Step implements [gunim.Animator].
func (t *TextField) Step(dt time.Duration) bool {
	moving := false
	for _, a := range []*anim.Float{t.focus, t.caretAt, t.selA, t.selB, t.scroll, t.flash, t.clearOn, t.clearHot,
		t.trailAt, t.hintOn, t.aside} {
		if a.Step(dt) {
			moving = true
		}
	}
	// Step both every frame: neither may hold the other back.
	c := t.Control.Step(dt)
	if t.phSwap.Step(dt) || c {
		moving = true
	}
	if t.trouble.step(dt) {
		moving = true
	}
	return t.blink.step(dt) || moving
}

// SizeMoved implements [gunim.SizeMover]: the field grows and shrinks as the words of a problem come and go.
func (t *TextField) SizeMoved() geom.Size { return geom.Sz(0, t.trouble.grew) }

// Handle implements [gunim.Handler].
func (t *TextField) Handle(e input.Event, u *gunim.UI) bool {
	t.showTip(e, u, t)
	if _, lost := e.(input.FocusLost); t.Disabled && !lost {
		return t.handleDisabled(e, u, nil)
	}
	if k, ok := e.(input.KeyPress); ok && t.Keys != nil && !t.keysAsked && t.Keys(k, u) {
		return true
	}
	_, away := e.(input.WindowFocusLost)
	if away && !t.KeepShown {
		// The keyboard stays on the field while another window has it, so
		// hide the text here, before the caret takes the event.
		t.SetShown(false, u)
	}
	if t.blink.windowFocus(e, u) {
		return false
	}
	if _, hidden := e.(input.WindowHidden); hidden {
		if !t.KeepShown {
			t.SetShown(false, u)
		}
		return false
	}
	if k, ok := e.(input.KeyPress); ok && k.Key == input.KeyF8 && k.Mods == input.ModAlt && t.wantsEye() {
		// Alt+F8 shows and hides the text, as in Windows' own password boxes.
		t.SetShown(!t.showing, u)
		return true
	}
	switch e := e.(type) {
	case input.FocusGained:
		t.focus.Animate(1, Quick.Get(u.Theme()))
		t.blink.restart(u)
		if t.KeyHint != "" {
			// The next layout hides the key hint.
			u.Invalidate()
		}
	case input.FocusLost:
		if t.showing || t.KeyHint != "" {
			// The next layout hides the text.
			u.Invalidate()
		}
		t.focus.Animate(0, Settle.Get(u.Theme()))
		t.blink.halt()
		t.anchor = t.caret
		t.preedit = nil // the driver ends the composition too
		t.closeMenu()
		t.wording = false
		t.closeHandles()
		if t.onLost != nil {
			t.onLost(u)
		}
	case input.PointerDown:
		if e.Button == input.ButtonSecondary {
			t.contextPress(t, t.indexAt(e.Pos, u), e.Pos, e.Touch, u)
			break
		}
		// The X clears on a primary click let go over it, so a press
		// dragged off it clears nothing.
		if t.overClear(e.Pos) {
			t.clearing = e.Button == input.ButtonPrimary
			break
		}
		if t.fingerDown(e) {
			break
		}
		t.closeHandles()
		t.press(t.indexAt(e.Pos, u), e.Clicks, e.Mods.Has(input.ModShift), WordStops.Get(u.Theme()))
		t.held = true
	case input.PointerMove:
		t.clearHot.Animate(anim.OnOff(t.overClear(e.Pos)), Quick.Get(u.Theme()))
		if t.wording {
			t.dragWords(t.indexAt(e.Pos, u), WordStops.Get(u.Theme()))
			break
		}
		if !t.held {
			return false
		}
		t.set(t.indexAt(e.Pos, u), true)
	case input.PointerEnter:
		t.hover.Animate(1, Quick.Get(u.Theme()))
		return false
	case input.PointerLeave:
		t.clearHot.Animate(0, Settle.Get(u.Theme()))
		t.hover.Animate(0, Settle.Get(u.Theme()))
		return false
	case input.PointerUp:
		t.held = false
		if t.endWords(t, e.Pos, u) {
			break
		}
		if d, ok := t.tapped(e.Pos); ok {
			t.closeHandles()
			t.press(t.indexAt(d.Pos, u), d.Clicks, d.Mods.Has(input.ModShift), WordStops.Get(u.Theme()))
		}
		if t.clearing && e.Button == input.ButtonPrimary {
			t.clearing = false
			if t.overClear(e.Pos) {
				t.clear(u)
			}
		}
	case input.TextInput:
		t.commit(e.Text, u)
	case input.Composing:
		t.compose(e)
	case input.TextEdit:
		t.edit(e, u)
	case input.KeyPress:
		if e.Key == input.KeyEnter || e.Key == input.KeyKPEnter {
			// With nothing to commit to, Enter is for the nodes around
			// the field, such as a dialog's default button.
			if t.OnCommit == nil {
				return false
			}
			// Held down, Enter commits once.
			if !e.Repeat {
				send(u, t, t.OnCommit(t.Text(), u))
			}
			return true
		}
		if e.Key == input.KeyEscape && e.Mods == 0 && t.clearable() {
			t.clear(u)
			break
		}
		if t.Ghost != "" && e.Mods == 0 && (e.Key == input.KeyTab || e.Key == input.KeyRight) && t.atEnd() {
			ghost := t.Ghost
			t.Ghost = ""
			t.insert(ghost, u)
			break
		}
		// Keys come faster than frames: a key moves through the text as it is now.
		t.run(u.Theme())
		if !t.key(e, u, fieldNav{t}) {
			return false
		}
	default:
		return false
	}
	if _, lost := e.(input.FocusLost); !lost {
		t.blink.restart(u)
	}
	u.Invalidate()
	return true
}

// atEnd reports whether the caret is at the end of the text, with
// nothing selected and nothing being composed.
func (t *TextField) atEnd() bool {
	return t.caret == len(t.text) && t.anchor == t.caret && len(t.preedit) == 0
}

// indexAt returns the rune index a pointer at p, in the field's space,
// puts the caret at.
func (t *TextField) indexAt(p geom.Point, u *gunim.UI) int {
	return t.run(u.Theme()).Index(p.X - t.origin())
}

// clearable reports whether the X shows: the field is Clearable, has text, and is not composing.
func (t *TextField) clearable() bool {
	return t.Clearable && len(t.text) > 0 && len(t.preedit) == 0
}

// TakesEscape implements [gunim.EscapeTaker]: while Escape clears the text.
func (t *TextField) TakesEscape(*gunim.UI) bool { return t.clearable() }

// overClear reports whether p, in the field's space, is on the X, which stands after the alert and before the eye
// where there are those.
func (t *TextField) overClear(p geom.Point) bool {
	if !t.clearable() || !t.fits.clear || p.Y > t.size.H {
		return false
	}
	end := t.size.W - t.stepsW
	if t.eyeOn {
		end = t.eyeX
	}
	return p.X >= t.size.W-t.trail+t.unitW+t.hintW+t.alertW && p.X < end
}

// clear empties the field as typing would, sending OnChange.
func (t *TextField) clear(u *gunim.UI) {
	t.anchor = 0
	t.replace(0, len(t.text), nil, u)
}

// fieldFits says which of the parts round the text fit in the field.
type fieldFits struct{ icon, clear, eye, alert, steps, hint bool }

// fit picks the parts round the text that fit in width w, so each stays inside the field and leaves the text room
// for an icon's width. A narrow field drops the key hint first, then the X, the problem's alert, the leading icon,
// the eye and the steppers.
func (t *TextField) fit(th *theme.Live, w float32) fieldFits {
	pad, part := FieldPadding.Get(th), IconSize.Get(th)+IconGap.Get(th)
	fits := fieldFits{icon: t.Icon != nil, clear: t.Clearable, eye: t.wantsEye(), steps: t.steps != nil,
		alert: t.trouble.words != "" && t.steps == nil && FieldErrorIcon.Get(th) != nil, hint: t.hintShows(t.laidFocus())}
	need := func() float32 {
		n := 2*pad + IconSize.Get(th) + t.prefixWidth(th) + t.unitWidth(th)
		for _, on := range []bool{fits.icon, fits.clear, fits.eye, fits.alert} {
			if on {
				n += part
			}
		}
		if fits.steps {
			n += NumberStepWidth.Get(th)
		}
		if fits.hint {
			n += t.hintRoom(th)
		}
		return n
	}
	for _, drop := range []*bool{&fits.hint, &fits.clear, &fits.alert, &fits.icon, &fits.eye, &fits.steps} {
		if need() <= w {
			break
		}
		*drop = false
	}
	return fits
}

// laidFocus reports whether the field has the keyboard, or is taking it.
func (t *TextField) laidFocus() bool { return t.focus.Target() > 0 }

// hintShows reports whether the key hint shows, for a field that has the keyboard where focused says so: while it
// has a hint, no text and no composition, and lacks the keyboard.
func (t *TextField) hintShows(focused bool) bool {
	return t.KeyHint != "" && len(t.text) == 0 && len(t.preedit) == 0 && !focused
}

// hintHeld reports whether the key hint takes its room: while it fits and shows, and while it fades out.
func (t *TextField) hintHeld() bool { return t.fits.hint || t.hintKept }

// hintRoom is the room the key hint takes, with the gap before it.
func (t *TextField) hintRoom(th *theme.Live) float32 {
	keys := t.hintKeys.shape(keycapFace(th), t.KeyHint, PaletteKeySize.Get(th))
	return keycapsWidth(th, keys) + IconGap.Get(th)
}

// room returns the room before the text, for the icon, and after it, for the unit, the key hint, the alert, the X,
// the eye and the steppers, as fit chose them.
func (t *TextField) room(th *theme.Live) (lead, trail float32) {
	pad, part := FieldPadding.Get(th), IconSize.Get(th)+IconGap.Get(th)
	lead, trail = pad+t.prefixWidth(th), pad+t.unitWidth(th)
	if t.hintHeld() {
		trail += t.hintRoom(th)
	}
	if t.fits.icon {
		lead += part
	}
	for _, on := range []bool{t.fits.alert, t.fits.clear, t.fits.eye} {
		if on {
			trail += part
		}
	}
	if t.fits.steps {
		trail += NumberStepWidth.Get(th)
	}
	return lead, trail
}

// prefixWidth is how wide Prefix is, written before the text.
func (t *TextField) prefixWidth(th *theme.Live) float32 {
	if t.Prefix == "" {
		return 0
	}
	return t.prefixRun.shape(faceIn(t.Face, th), t.Prefix, TextSize.Get(th)).Advance
}

// unitWidth is how wide the unit is, written after the text.
func (t *TextField) unitWidth(th *theme.Live) float32 {
	if t.unit == "" {
		return 0
	}
	return t.unitRun.shape(faceIn(t.Face, th), t.unit, TextSize.Get(th)).Advance
}

// fieldNav navigates a field's one line.
type fieldNav struct{ t *TextField }

func (n fieldNav) caretX(i int) float32 { return n.t.line.CaretX(i) }

func (n fieldNav) beside(i int, x float32, right bool) (next int, nextX float32) {
	return n.t.line.Beside(i, x, right)
}

func (n fieldNav) lineStart(int) int { return 0 }

func (n fieldNav) lineEnd(int) int { return len(n.t.text) }

func (n fieldNav) vertical(i int, _ float32, _ int) (int, bool) { return i, false }

func (n fieldNav) page() int { return 1 }

// run returns the text as shaped, shaping again only what changed
// since it was last asked.
func (t *TextField) run(th *theme.Live) *longLine {
	shown, _ := t.shown()
	t.secret = t.Secret
	head, tail, was, changed := t.shownChange()
	masked := t.Secret && !t.showing
	if masked != t.wasSecret {
		t.wasSecret = masked
		head, tail, was, changed = 0, 0, t.line.end(), true
	}
	size := TextSize.Get(th)
	if masked {
		for len(t.dots) < len(shown) {
			t.dots = append(t.dots, '•')
		}
		shown = t.dots[:len(shown)]
		// The dots are set larger and apart, centred on the text's line.
		dots := FieldSecretSize.GetOr(th, 0)
		if dots <= 0 {
			dots = size * 15 / 13
		}
		t.line.look(FieldSecretSpacing.Get(th)/max(dots, 1), size)
		size = dots
	} else {
		t.line.look(0, 0)
	}
	t.line.update(faceIn(t.Face, th), size, shown, head, tail, was, changed)
	return &t.line
}

// Layout implements [gunim.Node]. The field fills the width it is given,
// or the theme's [FieldWidth] when the width is unbounded.
func (t *TextField) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	th := f.Theme
	w := c.Max.W
	if w <= 0 {
		w = FieldWidth.Get(th)
	}
	h := FieldHeight.Get(th)
	if t.Height.Key() != "" {
		h = t.Height.Get(th)
	}
	first := !t.laid
	t.trouble.follow(t.Problem, t.laid, f, w)
	t.follow(th)
	whole := c.Constrain(geom.Sz(w, h+t.trouble.below()))
	// The words of a problem take the room under the field that the constraints leave.
	t.below = min(t.trouble.below(), max(whole.H-h, 0))
	own := geom.Sz(whole.W, whole.H-t.below)
	t.size = own
	t.caretW = FieldCaretWidth.Get(th)
	t.fits = t.fit(th, own.W)
	t.stepsW, t.alertW, t.unitW = 0, 0, t.unitWidth(th)
	if t.fits.steps {
		t.stepsW = NumberStepWidth.Get(th)
	}
	if t.fits.alert {
		t.alertW = IconSize.Get(th) + IconGap.Get(th)
	}
	// A hint fading out keeps its room until it is gone.
	t.hintKept = !t.fits.hint && t.KeyHint != "" && t.hintOn.Value() > hintGone
	t.hintW = 0
	if t.hintHeld() {
		t.hintW = t.hintRoom(th)
	}
	if on := anim.OnOff(t.fits.hint); on != t.hintOn.Target() {
		if first {
			t.hintOn.Jump(on)
		} else {
			t.hintOn.Animate(on, Quick.Get(th))
		}
	}
	// The placeholder slides aside while the caret shows, and keeps its place while a press hides the caret.
	switch on := anim.OnOff(t.laidFocus() && !t.caretless); {
	case first:
		t.aside.Jump(on)
	case on == 1 && t.aside.Target() != 1:
		t.aside.Animate(1, Quick.Get(th))
	case on == 0 && t.aside.Target() != 0:
		t.aside.Animate(0, Settle.Get(th))
	}
	t.layEye(kids, f, own, th)
	t.phSwap.set(t.Placeholder, "", geom.Size{}, th, false)

	// Aim the caret, the selection and the scroll. Each glides there.
	run := t.run(th)
	t.lead, t.trail = t.room(th)
	if t.hintHeld() {
		t.hintEnd = own.W - t.trail + t.unitW + t.hintW
	}
	switch {
	case !t.trailSet:
		t.trailAt.Jump(t.trail)
		t.trailSet = true
	case t.trailAt.Target() != t.trail:
		t.trailAt.Animate(t.trail, Quick.Get(th))
	}
	inner := own.W - t.lead - t.trail
	if on := anim.OnOff(t.clearable() && t.fits.clear); on != t.clearOn.Target() {
		if on == 1 {
			t.clearOn.Animate(1, Bounce.Get(th))
		} else {
			t.clearOn.Animate(0, Quick.Get(th))
		}
	}
	motion := Caret.Get(th)
	caret, anchor := t.drawnCaret()
	cx := run.CaretX(caret)
	if t.hinted && len(t.preedit) == 0 && run.Places(caret, t.hintX) {
		cx = t.hintX
	}
	t.aim(t.caretAt, cx, motion)
	a, b := run.CaretX(anchor), cx
	t.aim(t.selA, min(a, b), motion)
	t.aim(t.selB, max(a, b), motion)

	scroll := t.scroll.Target()
	switch {
	case cx < scroll:
		scroll = cx
	case cx > scroll+inner:
		scroll = cx - inner
	}
	scroll = max(0, min(scroll, run.Advance-inner))
	t.aim(t.scroll, scroll, motion)
	t.edited = false
	t.placeHandles(t)
	return whole
}

// Paint implements [gunim.Node].
func (t *TextField) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	th := f.Theme
	focus := t.focus.Value()
	field := geom.Sz(box.W, max(box.H-t.below, 0))
	look := fieldLook{hover: t.hover.Value(), focus: focus, problem: t.trouble.shown(), dim: t.dim.Value(),
		flash: t.flash.Value()}
	if t.pressed != nil {
		look.pressed = t.pressed.Value()
	}
	if !t.Bare {
		paintFieldBox(p, th, geom.Rect{Max: field.Point()}, look)
	}
	defer t.faint(p, box)()
	t.trouble.paint(p, th, field.H, box)

	pad := FieldPadding.Get(th)
	lead, trail := t.room(th)
	s := IconSize.Get(th)
	if t.fits.icon {
		drawIcon(p, th, t.Icon, geom.Rc(pad, (field.H-s)/2, s, s), Placeholder.Get(th), 1)
	}
	if t.fits.alert {
		t.trouble.paintIcon(p, th, geom.Rc(field.W-trail+t.unitWidth(th)+t.hintW+IconGap.Get(th), (field.H-s)/2, s, s))
	}
	t.paintHint(p, th, field)
	t.paintClear(p, th, field)
	t.paintEye(p, kids)
	if t.steps != nil && t.fits.steps {
		t.steps.paint(p, th, geom.Rect{Min: geom.Pt(field.W-t.stepsW, 0), Max: field.Point()})
	}

	run := t.run(th)
	x := lead + t.shift() - t.scroll.Value()
	// The text and the unit keep to the room after them as it glides.
	trail = max(t.trailAt.Value(), 0)
	y := (field.H - run.Height()) / 2
	if t.unit != "" {
		// The unit follows the number, apart from it: in the placeholder's ink, and out of the caret's reach.
		end := field.W - trail
		u := t.unitRun.shape(faceIn(t.Face, th), t.unit, TextSize.Get(th))
		u.Paint(p, geom.Pt(min(x+run.Advance, end), y), Placeholder.Get(th))
	}
	inner := geom.Rect{Min: geom.Pt(lead-pad/2, 0), Max: geom.Pt(field.W-trail+pad/2, field.H)}
	if t.Prefix != "" {
		// The prefix stands before the text, apart from it: in the placeholder's ink, and out of the caret's reach.
		// The text keeps clear of it as it scrolls.
		pre := t.prefixRun.shape(faceIn(t.Face, th), t.Prefix, TextSize.Get(th))
		pre.Paint(p, geom.Pt(lead-pre.Advance, y), Placeholder.Get(th))
		inner.Min.X = lead - t.caretW
	}
	if t.unit != "" {
		// The text keeps clear of the unit.
		inner.Max.X = field.W - trail + 0.5
	}
	if t.hintW > 0 && t.hintOn.Value() > hintGone {
		// The text keeps clear of the key hint while it shows, as the room after the text glides.
		inner.Max.X = min(inner.Max.X, t.hintEnd-t.hintW+IconGap.Get(th)/2)
	}
	defer p.Layer(paint.LayerOpts{Bounds: inner, Opacity: 1, Clip: true})()

	if len(t.text) == 0 && len(t.preedit) == 0 {
		ink := Placeholder.Get(th)
		aside := placeholderAside(th, t.Align, t.aside.Value())
		if a := t.phSwap.wasShown(); a > 0 {
			ph := t.phWas.shape(faceIn(t.Face, th), t.phSwap.was, TextSize.Get(th))
			ph.Paint(p, geom.Pt(lead+alignShift(t.Align, field.W-lead-trail-ph.Advance)+aside, y), faded(ink, a))
		}
		if t.Placeholder != "" {
			ph := t.phRun.shape(faceIn(t.Face, th), t.Placeholder, TextSize.Get(th))
			ph.Paint(p, geom.Pt(lead+alignShift(t.Align, field.W-lead-trail-ph.Advance)+aside, y),
				faded(ink, t.phSwap.nowShown()))
		}
	}

	if a, b := t.selA.Value(), t.selB.Value(); b-a > 0.5 && focus > 0 {
		sel := Selection.Get(th)
		sel.A = uint8(float32(sel.A) * min(focus, 1))
		p.RRect(geom.Rc(x+a, y, b-a, run.Height()), SelectionRadius.Get(th), paint.Solid(sel))
	}
	run.Paint(p, geom.Pt(x, y), Ink.Get(th), inner.Min.X-x, inner.Max.X-x)
	if t.Ghost != "" && focus > 0.01 && t.atEnd() && !t.Secret {
		ghost := t.ghostRun.shape(faceIn(t.Face, th), t.Ghost, TextSize.Get(th))
		ghost.Paint(p, geom.Pt(x+run.Advance, y), Placeholder.Get(th))
	}
	if len(t.preedit) > 0 {
		// Underline the composition, as input methods expect.
		_, at := t.shown()
		x0, x1 := run.CaretX(at), run.CaretX(at+len(t.preedit))
		p.RRect(geom.Rc(x+min(x0, x1), y+run.Ascent()+2, abs32(x1-x0), 1), 0, paint.Solid(Ink.Get(th)))
	}

	if focus > 0.01 && !t.caretless {
		c := Accent.Get(th)
		c.A = uint8(float32(c.A) * min(focus, 1) * t.blink.value())
		w := FieldCaretWidth.Get(th)
		p.RRect(geom.Rc(x+t.caretAt.Value()-w/2, y, w, run.Height()), w/2, paint.Solid(c))
	}
}

// placeholderAside is how far a placeholder stands aside from the caret of an empty field set as align, focus of the
// way to having the keyboard: the caret's half width and [FieldPlaceholderGap], after the caret at the start and
// before it at the end. A placeholder in the middle has the caret in its middle and keeps its place.
func placeholderAside(th *theme.Live, align text.Align, focus float32) float32 {
	if align == text.AlignCenter {
		return 0
	}
	aside := (FieldCaretWidth.Get(th)/2 + FieldPlaceholderGap.Get(th)) * min(max(focus, 0), 1)
	if align == text.AlignEnd {
		return -aside
	}
	return aside
}

// hintGone is how faint the key hint is when it counts as gone: it draws no more and lets its room go.
const hintGone = 0.01

// paintHint draws the key hint after the unit, fading with hintOn. It keeps its place as it fades out: the room it
// leaves only goes once it is gone.
func (t *TextField) paintHint(p *paint.Painter, th *theme.Live, field geom.Size) {
	on := min(max(t.hintOn.Value(), 0), 1)
	if on <= hintGone || t.KeyHint == "" {
		return
	}
	keys := t.hintKeys.shape(keycapFace(th), t.KeyHint, PaletteKeySize.Get(th))
	defer p.Layer(paint.LayerOpts{Bounds: geom.Rect{Max: field.Point()}, Opacity: on})()
	paintKeycaps(p, th, keys, t.hintEnd, field.H/2, PaletteKeyInk.Get(th))
}

// paintClear draws the X at the end of the field, growing and fading in with clearOn.
func (t *TextField) paintClear(p *paint.Painter, th *theme.Live, box geom.Size) {
	on := t.clearOn.Value()
	if !t.fits.clear || on <= 0.01 {
		return
	}
	s := IconSize.Get(th)
	r := geom.Rc(box.W-t.trail+t.unitWidth(th)+t.hintW+t.alertW+IconGap.Get(th), (box.H-s)/2, s, s)
	ink := anim.Mix(anim.ColorCodec, Placeholder.Get(th), Ink.Get(th), min(max(t.clearHot.Value(), 0), 1))
	ink.A = uint8(float32(ink.A) * min(on, 1))
	defer p.Push(paint.Scale(0.5+0.5*on, r.Center()))()
	drawIcon(p, th, icon.X, r, ink, 1)
}

// alignShift returns how far align moves text that leaves room spare
// in its field: none for AlignStart, or text that fills the field, all
// of it for AlignEnd, and half for AlignCenter.
func alignShift(align text.Align, room float32) float32 {
	if room <= 0 {
		return 0
	}
	switch align {
	case text.AlignEnd:
		return room
	case text.AlignCenter:
		return room / 2
	default:
		return 0
	}
}

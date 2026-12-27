package widget

import (
	"fmt"
	"image/color"
	"math"
	"strconv"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// PinPad tokens.
var (
	// PinKeySize is a [PinPad] key's height, and its width where the pad has room; a key is never smaller than
	// PinKeyLeast either way.
	PinKeySize  = theme.TextRow("pinpad.key", 64)
	PinKeyLeast = theme.Length("pinpad.key.least", 48)
	PinKeyText  = theme.FontSize("pinpad.key.text", 24)
	PinKeyGap   = theme.Length("pinpad.gap", 8)
	// PinDot is the width of a dot for a digit typed, PinDotGap the room between dots, and PinDotRow the height of
	// the row of dots over the keys.
	PinDot    = theme.Length("pinpad.dot", 14)
	PinDotGap = theme.Length("pinpad.dot.gap", 16)
	PinDotRow = theme.Length("pinpad.dot.row", 40)
	// PinShake is how far the row of dots swings as it shakes for a wrong PIN.
	PinShake = theme.Length("pinpad.shake", 12)
	// PinRing is the width of the ring that drains through a wait.
	PinRing = theme.Length("pinpad.ring", 3)
	// PinDotEdge is the ring of a dot for a digit not yet typed, PinDotEdgeWidth wide.
	PinDotEdge      = theme.Color("pinpad.dot.edge", color.NRGBA{R: 0x80, G: 0x88, B: 0x96, A: 0xff})
	PinDotEdgeWidth = theme.Length("pinpad.dot.edge.width", 1.5)
	// PinKeyPressed fills a key while it is held. Unset, it is [ButtonFill] a tenth of the way to [Ink], well
	// apart from the key at rest in any theme. The key that hands the PIN over, in [ButtonPrimaryFill], goes a
	// tenth of the way to its ink, [ButtonPrimaryInk].
	PinKeyPressed = theme.Color("pinpad.key.pressed", color.NRGBA{R: 0x3c, G: 0x40, B: 0x4a, A: 0xff})
	// PinKeyFont is the face of the digits. Unset, it is [MediumFont], or [Font] where a theme sets Font and leaves
	// MediumFont. [PinPad.Face] wins over it.
	PinKeyFont = theme.Choice[*text.Face]("pinpad.key.font", nil)
	// PinKeyEdge rings each digit's key inside its edge, [ButtonEdgeWidth] wide. Unset, it follows [ButtonEdge].
	PinKeyEdge = theme.Color("pinpad.key.edge", color.NRGBA{})
	// PinDeleteFill fills the delete key at rest: clear, so it stands as a plain icon beside the digits, and
	// fills with [PinKeyPressed] as it is held. PinDeleteInk is its icon: unset, [Ink] at 70%.
	PinDeleteFill = theme.Color("pinpad.delete.fill", color.NRGBA{})
	// PinIconSize is the size of the delete key's icon: near the digits' size, so it stands beside them as their
	// equal.
	PinIconSize  = theme.Length("pinpad.icon", 22)
	PinDeleteInk = theme.Foreground("pinpad.delete.ink", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0xb2})
	// PinWaitInk is the ring and the words of a wait after a wrong PIN. Unset, it is the red of an error,
	// [ToastErrorInk].
	PinWaitInk = theme.Foreground("pinpad.wait.ink", color.NRGBA{R: 0xff, G: 0x6b, B: 0x66, A: 0xff})
	// PinDelete is the delete key's name for a screen reader.
	PinDelete = theme.Choice("pinpad.delete", "Delete")
	// PinWaitWords say why the pad waits, and for how long: %d is the seconds left.
	PinWaitWords = theme.Choice("pinpad.wait", "Wrong PIN. Try again in %d s")
)

// The keys of a [PinPad]: 1 to 9, delete, 0 and the key that commits, in the order they are laid out where there
// is a key that commits. With none, delete stands in its place, and the place delete had is left empty.
const (
	pinDelete = 9
	pinZero   = 10
	pinEnter  = 11
	pinKeys   = 12
)

// PinPad takes a PIN: the digits 0 to 9, delete, and a key that hands the PIN over, in a 3 by 4 grid of large keys.
// Typed digits show as dots, never as digits, and never reach a screen reader.
//
// A dot fills with a small bounce for each digit, and empties as one is deleted. A key held glides to
// [PinKeyPressed] and glows under the finger; inside something that scrolls, it waits to light as every control
// does. The delete key is a plain icon until it is held. [PinPad.SetWaiting] shakes the row of dots, for a wrong
// PIN, and shows the wait in their place in the red of an error, [PinWaitInk]: a ring that drains, and
// [PinWaitWords], "Wrong PIN. Try again in 3 s", counting down. The pad takes no digits until the wait is over. A
// screen reader hears the wait as it starts, as an alert, and the time left in the pad's description. [PinPad.Shake]
// shakes the dots with no wait.
//
// The digits live in one array as long as the PIN, made once, and are wiped in place as they are deleted, cleared
// or handed over, so no copy of them is left behind in memory the pad let go of.
//
// With Enter "" the pad has no key to hand the PIN over: it hands it over as the last of its Length digits is typed,
// and delete stands at the bottom right, beside 0, as a phone's own PIN pad has it.
//
// It also takes a keyboard: the digits, on the number row or the number pad, Backspace to delete, Enter to hand the
// PIN over and Escape to clear what has been typed.
type PinPad struct {
	Control

	// Label is the pad's name for a screen reader. NewPinPad sets it to "PIN".
	Label string
	// Length is the most digits a PIN has, and the number of dots shown. Set shorter than the digits typed, it
	// drops those past it.
	Length int
	// Enter is the word on the key that hands the PIN over, which says what the PIN is for, as "Unlock". It is set
	// in a button's face, [ButtonFont]. "" leaves that key out: the PIN is handed over as its last digit is typed,
	// and Enter on a keyboard still hands over what is typed.
	Enter string
	// Face is the face of the digits, and wins over [PinKeyFont].
	Face theme.Token[*text.Face]
	// OnCommit runs as the commit key or Enter hands over the digits typed, or the last digit with no commit key, with them as ASCII digits. The pad has
	// cleared its own by then. pin is a slice of its own for each call, and the pad wipes it as OnCommit returns,
	// or panics: check the PIN inside OnCommit, and keep no reference to pin, in the intent or elsewhere. A
	// reference kept reads zeros, never the next PIN. It runs only with one digit or more.
	OnCommit func(pin []byte, u *gunim.UI) gunim.Intent

	digits []byte
	// deleteName is the delete key's name for a screen reader, in the theme of the last layout.
	deleteName string
	waitText   shapedText
	waitCut    fitText
	// waitFormat is PinWaitWords in the theme of the last layout.
	waitFormat string
	// dots fill from 0 to 1 as a digit is typed; lit lights each key while it is pressed.
	dots []*anim.Float
	lit  [pinKeys]*anim.Float
	// shake swings the dots for a wrong PIN; wait runs from 1 to 0 over the wait, on the clock, and dim fades the
	// keys while it does.
	shake, wait, dim *anim.Float
	waiting          bool
	endWait          func()
	// until is when a wait set before the pad was mounted ends, and span how long it was set for: the pad starts
	// the wait's clock as it is first laid out.
	until time.Time
	span  time.Duration
	click Click[int]
	// pressed is the key a press is on, or -1.
	pressed int
	keys    [pinKeys]geom.Rect
	dotRow  geom.Rect
	size    geom.Size
	texts   [pinKeys]shapedText
	cuts    [pinKeys]fitText
	ring    []paint.RibbonPoint
	// keysPainted counts the keys painted since the pad was made, for a test to see which frames paint them.
	keysPainted int
	// kids holds the keys at rest, carried from frame to frame while still: the pad paints the keys whose look
	// moves, moving, over them, so a key lighting paints that key alone.
	kids   []gunim.Node
	moving uint16
	// rest is the key of the keys at rest, and keyed the same boxed.
	rest  pinRestKey
	keyed any
}

// NewPinPad returns a pad for a PIN of up to length digits, with a key saying enter that hands it over.
func NewPinPad(length int, enter string) *PinPad {
	p := &PinPad{
		Control: newControl(),
		Label:   "PIN",
		Length:  max(length, 1),
		Enter:   enter,
		shake:   anim.NewFloat(0),
		wait:    anim.NewFloat(0),
		dim:     anim.NewFloat(0),
		pressed: -1,
	}
	p.digits = make([]byte, 0, p.Length)
	p.kids = []gunim.Node{newKeysAtRest(p.paintRest, p.restKey)}
	p.wait.RealTime()
	p.Add(p.shake, p.wait, p.dim)
	for i := range p.lit {
		p.lit[i] = anim.NewFloat(0)
		p.Add(p.lit[i])
	}
	return p
}

// Len returns how many digits have been typed.
func (p *PinPad) Len() int { return len(p.digits) }

// Waiting reports whether the pad waits after a wrong PIN, and takes no digits.
func (p *PinPad) Waiting() bool { return p.waiting }

// Shake wipes the digits typed and shakes the row of dots, as for a wrong PIN, with no wait: the pad takes digits again
// at once. It is for a PIN refused where the wait, if any, is said elsewhere, or for two PINs chosen that differ.
// Before the pad is laid out, or with a nil u, it wipes the digits and shakes nothing.
func (p *PinPad) Shake(u *gunim.UI) {
	p.wipe(u)
	if u == nil || !p.laid {
		return
	}
	th := u.Theme()
	anim.Kick(p.shake, 2*math.Pi/max(Bounce.Get(th).Response, 0.05), Bounce.Get(th))
	u.Cue(gunim.CueClose, p)
	u.Invalidate()
}

// SetWaiting shakes the row of dots, for a wrong PIN, and holds the pad for d: it takes no digits, and a ring in
// place of the dots drains over d. A d of 0 or less ends a wait. Before the pad is laid out, or with a nil u, the
// pad holds for d from now with no shake, and shows the rest of the wait once it is laid out.
func (p *PinPad) SetWaiting(d time.Duration, u *gunim.UI) {
	if p.endWait != nil {
		p.endWait()
		p.endWait = nil
	}
	p.wipe(u)
	if d <= 0 {
		p.stopWaiting(u)
		return
	}
	p.waiting, p.span = true, d
	p.wait.Jump(1)
	p.wait.Animate(0, anim.Tween{Duration: d, Ease: anim.Linear})
	if u == nil || !p.laid {
		p.dim.Jump(1)
		p.until, p.span = time.Now().Add(d), d
		return
	}
	th := u.Theme()
	p.dim.Animate(1, Quick.Get(th))
	// The dots swing out a dot's width and settle back, as a head shakes no: Bounce set off from rest at the speed
	// that carries it that far.
	anim.Kick(p.shake, 2*math.Pi/max(Bounce.Get(th).Response, 0.05), Bounce.Get(th))
	u.Cue(gunim.CueClose, p)
	p.endWait = u.After(d, p.stopWaiting)
	u.Invalidate()
}

// stopWaiting ends the wait: the keys come back, and take digits again.
func (p *PinPad) stopWaiting(u *gunim.UI) {
	p.endWait = nil
	p.waiting = false
	p.until = time.Time{}
	if u == nil || !p.laid {
		p.dim.Jump(0)
		p.wait.Jump(0)
		return
	}
	p.dim.Animate(0, Settle.Get(u.Theme()))
	p.wait.Animate(0, Quick.Get(u.Theme()))
	u.Invalidate()
}

// wipe wipes the digits typed, in place, so they leave no copy behind, and empties their dots: on th's Settle
// once the pad is laid out, and at once before then or with no u.
func (p *PinPad) wipe(u *gunim.UI) {
	clear(p.digits)
	p.digits = p.digits[:0]
	for _, d := range p.dots {
		if u == nil || !p.laid {
			d.Jump(0)
		} else {
			d.Animate(0, Settle.Get(u.Theme()))
		}
	}
}

// Clear wipes the digits typed, and sends no intent.
func (p *PinPad) Clear(u *gunim.UI) {
	p.wipe(u)
	u.Invalidate()
}

// press does what key i does: types a digit, deletes one, or hands the PIN over.
func (p *PinPad) press(i int, u *gunim.UI) {
	if p.waiting || p.Disabled {
		return
	}
	p.fit()
	th := u.Theme()
	switch i {
	case pinDelete:
		if n := len(p.digits); n > 0 {
			p.digits[n-1] = 0
			p.digits = p.digits[:n-1]
			p.dot(n-1).Animate(0, Settle.Get(th))
			u.Cue(gunim.CueTick, p)
		}
	case pinEnter:
		if len(p.digits) == 0 {
			return
		}
		p.commit(u)
	default:
		if len(p.digits) >= p.Length {
			return
		}
		digit := byte('0' + (i+1)%10)
		if i == pinZero {
			digit = '0'
		}
		if cap(p.digits) < p.Length {
			// Length grew: the digits move to a longer array, and the old one is wiped.
			longer := append(make([]byte, 0, p.Length), p.digits...)
			clear(p.digits)
			p.digits = longer
		}
		p.digits = append(p.digits, digit)
		p.dot(len(p.digits)-1).Animate(1, Bounce.Get(th))
		u.Cue(gunim.CueTick, p)
		if p.Enter == "" && len(p.digits) == p.Length {
			// No key hands it over: the last digit does.
			p.commit(u)
		}
	}
	u.Invalidate()
}

// commit hands the digits to OnCommit in a slice of their own, clears the pad's, and wipes the slice as OnCommit
// returns, or panics.
func (p *PinPad) commit(u *gunim.UI) {
	pin := make([]byte, len(p.digits))
	copy(pin, p.digits)
	defer clear(pin)
	p.wipe(u)
	act(u, p, gunim.CuePress, p.OnCommit, pin)
}

// fit keeps the digits within Length: where it was set shorter than the digits typed, those past it are wiped.
func (p *PinPad) fit() {
	if n := max(p.Length, 1); len(p.digits) > n {
		clear(p.digits[n:])
		p.digits = p.digits[:n]
	}
}

// dot returns the spring of the i-th dot, making it where the length grew.
func (p *PinPad) dot(i int) *anim.Float {
	for len(p.dots) <= i {
		d := anim.NewFloat(0)
		p.dots = append(p.dots, d)
		p.Add(d)
	}
	return p.dots[i]
}

// keyAt returns the key under pos, or -1.
func (p *PinPad) keyAt(pos geom.Point) int {
	for i, r := range p.keys {
		if !r.Empty() && r.Contains(pos) {
			return i
		}
	}
	return -1
}

// Handle implements [gunim.Handler].
func (p *PinPad) Handle(e input.Event, u *gunim.UI) bool {
	p.showTip(e, u, p)
	th := u.Theme()
	if p.Disabled {
		return p.handleDisabled(e, u, nil)
	}
	switch e := e.(type) {
	case input.PointerDown:
		if e.Button != input.ButtonPrimary {
			return false
		}
		i := p.keyAt(e.Pos)
		if i < 0 {
			return true
		}
		p.held, p.pressed = true, i
		p.click.Press(e, i)
		if !p.touch.waiting {
			p.lit[i].Animate(1, Quick.Get(th))
		} else {
			// Inside something that scrolls, the key lights once the press has waited, as the glow does.
			u.After(pressWait, func(u *gunim.UI) {
				if p.held && p.pressed == i {
					p.lit[i].Animate(1, Quick.Get(u.Theme()))
				}
			})
		}
	case input.PointerUp:
		if !p.held {
			return false
		}
		p.held = false
		if p.pressed >= 0 {
			p.lit[p.pressed].Animate(0, Settle.Get(th))
		}
		p.pressed = -1
		if i := p.keyAt(e.Pos); p.click.Release(e, i) && i >= 0 {
			p.press(i, u)
		}
	case input.KeyPress:
		return p.key(e, u)
	case input.TextInput:
		// The digits come as keys; their text has been dealt with.
		return len(e.Text) == 1 && e.Text[0] >= '0' && e.Text[0] <= '9'
	default:
		return p.ringFollows(e, th)
	}
	return true
}

// key takes a key from a keyboard, and reports whether it was one of the pad's.
func (p *PinPad) key(e input.KeyPress, u *gunim.UI) bool {
	if e.Mods&^input.ModShift != 0 && e.Key != input.KeyBackspace {
		return false
	}
	var i int
	switch {
	case e.Key >= input.Key1 && e.Key <= input.Key9 && e.Mods == 0:
		i = int(e.Key - input.Key1)
	case e.Key >= input.KeyKP1 && e.Key <= input.KeyKP9:
		i = int(e.Key - input.KeyKP1)
	case e.Key == input.Key0 && e.Mods == 0, e.Key == input.KeyKP0:
		i = pinZero
	case e.Key == input.KeyBackspace:
		i = pinDelete
	case e.Key == input.KeyEnter || e.Key == input.KeyKPEnter:
		if e.Repeat {
			// Held down, Enter hands the PIN over once.
			return true
		}
		i = pinEnter
	case e.Key == input.KeyEscape:
		if len(p.digits) == 0 {
			return false
		}
		p.Clear(u)
		return true
	default:
		return false
	}
	// The key on the screen stays as it is: the press was on another keyboard.
	p.press(i, u)
	return true
}

// TakesEscape implements [gunim.EscapeTaker]: while there are digits for Escape to clear.
func (p *PinPad) TakesEscape(*gunim.UI) bool { return !p.Disabled && len(p.digits) > 0 }

// Children implements [gunim.Composite]: the keys at rest.
func (p *PinPad) Children() []gunim.Node { return p.kids }

// Layout implements [gunim.Node]: the row of dots over a 3 by 4 grid of keys, as large as the room allows, between
// PinKeyLeast and PinKeySize tall and up to half as wide again.
func (p *PinPad) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	if p.Disabled {
		p.click.Cancel()
	}
	th := f.Theme
	if !p.laid {
		for i, d := range p.dots {
			d.Jump(anim.OnOff(i < len(p.digits)))
		}
		p.dim.Jump(anim.OnOff(p.waiting))
	}
	if u := f.UI(); u != nil && p.waiting && p.endWait == nil && !p.until.IsZero() {
		// A wait set before the pad was mounted starts its clock now, with what is left of it.
		left := max(time.Until(p.until), 0)
		p.wait.Jump(float32(left) / float32(max(p.span, 1)))
		p.wait.Animate(0, anim.Tween{Duration: left, Ease: anim.Linear})
		p.endWait = u.After(left, p.stopWaiting)
		p.until = time.Time{}
	}
	p.follow(th)
	p.fit()
	p.deleteName, p.waitFormat = PinDelete.Get(th), PinWaitWords.Get(th)
	gap, least, want := PinKeyGap.Get(th), PinKeyLeast.Get(th), PinKeySize.Get(th)
	row := PinDotRow.Get(th)
	h := want
	if bounded(c.Max.H) {
		h = min(want, (c.Max.H-row-4*gap)/4)
	}
	h = max(h, least)
	w := 1.5 * want
	if bounded(c.Max.W) {
		w = min(w, (c.Max.W-2*gap)/3)
	}
	w = max(w, least)
	p.size = c.Constrain(geom.Sz(3*w+2*gap, row+gap+4*h+3*gap))
	// The grid sits in the middle of what the pad was given.
	x0 := (p.size.W - (3*w + 2*gap)) / 2
	p.dotRow = geom.Rc(x0, 0, 3*w+2*gap, row)
	for i := range pinKeys {
		at := i
		switch {
		case p.Enter != "":
		case i == pinDelete:
			at = pinEnter
		case i == pinEnter:
			p.keys[i] = geom.Rect{}
			continue
		}
		col, line := at%3, at/3
		p.keys[i] = geom.Rc(x0+float32(col)*(w+gap), row+gap+float32(line)*(h+gap), w, h)
	}
	p.moving = p.movingKeys()
	rest := kids.At(0)
	rest.Layout(gunim.Tight(p.size))
	rest.Place(geom.Point{})
	return p.size
}

// movingKeys returns a bit for each key whose look moves now: one lit or going dark, and the one a finger is on or
// whose glow still fades.
func (p *PinPad) movingKeys() uint16 {
	var m uint16
	glow := p.touch.shine.Active() || p.touch.shine.Value() > 0.01
	for i, r := range p.keys {
		lit := p.lit[i]
		if lit.Active() || lit.Value() > 0.001 || i == p.pressed || glow && r.Contains(p.touch.at) {
			m |= 1 << i
		}
	}
	return m
}

// pinRestKey is what the keys at rest show: everything [PinPad.paintRest] draws from.
type pinRestKey struct {
	th         *theme.Live
	keys       [pinKeys]geom.Rect
	moving     uint16
	faint, dim float32
	enter      string
	face       string
}

// restKey is the key of the keys at rest in f, boxed again only as it changes, so a still frame allocates nothing.
func (p *PinPad) restKey(f gunim.Frame) (any, bool) {
	k := pinRestKey{th: f.Theme, keys: p.keys, moving: p.moving, faint: p.Control.dim.Value(), dim: p.dim.Value(),
		enter: p.Enter, face: p.Face.Key()}
	if p.keyed == nil || k != p.rest {
		p.rest, p.keyed = k, k
	}
	return p.keyed, true
}

// Paint implements [gunim.Node]: the focus ring, the dots, the keys at rest, and over them the keys whose look moves.
func (p *PinPad) Paint(pt *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	th := f.Theme
	func() {
		defer p.faint(pt, box)()
		p.paintRing(pt, geom.Rect{Max: box.Point()}, ButtonRadius.Get(th), th)
		p.paintDots(pt, th)
	}()
	kids.At(0).Paint(pt)
	if p.moving != 0 {
		p.paintKeys(pt, th, box, p.moving, true)
	}
}

// paintRest draws the keys whose look stands still.
func (p *PinPad) paintRest(pt *paint.Painter, f gunim.Frame, box geom.Size) {
	p.paintKeys(pt, f.Theme, box, p.moving, false)
}

// paintKeys draws the keys whose bit is set in which, where set is true, or those whose bit is clear, faint as the
// pad is disabled and faint again through a wait.
func (p *PinPad) paintKeys(pt *paint.Painter, th *theme.Live, box geom.Size, which uint16, set bool) {
	defer p.faint(pt, box)()
	defer Faint(pt, th, box, p.dim.Value())()
	radius := min(ButtonRadius.Get(th), p.keys[0].Size().H/2)
	for i, r := range p.keys {
		if which&(1<<i) != 0 == set && !r.Empty() {
			p.paintKey(pt, th, i, r, radius)
		}
	}
}

// paintDots draws a dot for each digit the PIN may have, filled for each typed, or in their place the ring of a wait.
func (p *PinPad) paintDots(pt *paint.Painter, th *theme.Live) {
	r := p.dotRow
	c := r.Center()
	if w := p.wait.Value(); p.waiting || w > 0.002 {
		// A ring that drains, and the words of the wait beside it, the two centred together.
		d := r.Size().H * 0.6
		width, gap := PinRing.Get(th), IconGap.Get(th)
		col := fadedBy(colorOr(PinWaitInk, ToastErrorInk, th), p.dim.Value())
		p.waitText.shape(mediumIn(th), p.waitWords(th), TextSize.Get(th))
		run := p.waitCut.fit(&p.waitText, max(r.Size().W-d-gap, 0))
		x := c.X - (d+gap+run.Advance)/2
		p.ring = arc(p.ring[:0], geom.Pt(x+d/2, c.Y), d/2-width/2, width, w, col)
		pt.Ribbon(p.ring)
		run.Paint(pt, geom.Pt(x+d+gap, c.Y-run.Height()/2), col)
		return
	}
	size, gap := PinDot.Get(th), PinDotGap.Get(th)
	n := p.Length
	x := c.X - (float32(n)*size+float32(n-1)*gap)/2 + p.shake.Value()*PinShake.Get(th)
	ink, edge := Ink.Get(th), PinDotEdge.Get(th)
	for i := range n {
		at := geom.Rc(x+float32(i)*(size+gap), c.Y-size/2, size, size)
		pt.RRectStroke(at, size/2, paint.Solid(FieldFill.Get(th)), paint.Stroke{Width: PinDotEdgeWidth.Get(th), Color: edge})
		if i < len(p.dots) {
			if t := p.dots[i].Value(); t > 0.01 {
				s := size * t
				pt.RRect(geom.Rc(at.Center().X-s/2, c.Y-s/2, s, s), s/2, paint.Solid(ink))
			}
		}
	}
}

// paintKey draws key i in r: its fill, which glides to the pressed fill while it is held, its edge, the glow of a
// finger on it, and its digit, icon or word.
func (p *PinPad) paintKey(pt *paint.Painter, th *theme.Live, i int, r geom.Rect, radius float32) {
	p.keysPainted++
	lit := clamp01(p.lit[i].Value())
	rest, pressed, ink := ButtonFill.Get(th), pinPressed(th), Ink.Get(th)
	edge := colorOr(PinKeyEdge, ButtonEdge, th)
	switch i {
	case pinEnter:
		rest, ink, edge = ButtonPrimaryFill.Get(th), ButtonPrimaryInk.Get(th), ButtonPrimaryEdge.Get(th)
		pressed = primaryPressed(rest, ink)
	case pinDelete:
		rest, ink, edge = PinDeleteFill.Get(th), quietOr(PinDeleteInk, th, Ink.Get(th), iconQuiet), color.NRGBA{}
	}
	if lit > 0.001 {
		s := 1 - 2*ButtonSquash.Get(th)*lit
		defer pt.Push(paint.Scale(s, r.Center()))()
	}
	// A ghost key at rest draws nothing under its icon.
	if fill := pressMix(rest, pressed, lit); fill.A > 0 || edge.A > 0 {
		edged(pt, r, radius, fill, edge, ButtonEdgeWidth.Get(th))
	}
	if i == p.pressed || p.touch.shine.Value() > 0.01 && r.Contains(p.touch.at) {
		p.paintGlow(pt, r, radius, th)
	}
	if i == pinDelete {
		s := min(PinIconSize.Get(th), r.Size().W, r.Size().H)
		drawIcon(pt, th, icon.Delete, geom.Rc(r.Center().X-s/2, r.Center().Y-s/2, s, s), ink, 1)
		return
	}
	label, face, size := strconv.Itoa((i+1)%10), widgetFace(p.Face, PinKeyFont, th), PinKeyText.Get(th)
	if i == pinZero {
		label = "0"
	}
	if i == pinEnter {
		label, face, size = p.Enter, widgetFace(theme.Token[*text.Face]{}, ButtonFont, th), TextSize.Get(th)
	}
	p.texts[i].shape(face, label, size)
	run := p.cuts[i].fit(&p.texts[i], r.Size().W-8)
	run.Paint(pt, geom.Pt(r.Center().X-run.Advance/2, r.Center().Y-run.Height()/2), ink)
}

// pinPressed is [PinKeyPressed], or [ButtonFill] a tenth of the way to [Ink].
func pinPressed(th *theme.Live) color.NRGBA {
	return fieldColor(PinKeyPressed, th, func(th *theme.Live) color.NRGBA { return keyPressed(ButtonFill.Get(th), th) })
}

// keyPress is how far a key's fill goes toward [Ink] as it is held, where a theme gives no pressed fill: far enough
// to read at a glance in a theme whose hover is a shade off its rest.
const keyPress = 0.1

// keyPressed is rest a [keyPress] of the way to [Ink]: a key's fill held down, where a theme gives none.
func keyPressed(rest color.NRGBA, th *theme.Live) color.NRGBA {
	return anim.Mix(anim.ColorCodec, rest, Ink.Get(th), keyPress)
}

// primaryPressed is a key in the primary fill rest, with ink on it, held down: rest a [keyPress] of the way to its
// ink, well apart from rest in any theme, where the primary's hover may be a shade off it. It keeps rest's alpha.
func primaryPressed(rest, ink color.NRGBA) color.NRGBA {
	ink.A = rest.A
	return anim.Mix(anim.ColorCodec, rest, ink, keyPress)
}

// pressMix is a key's fill lit of the way from rest to pressed. A clear rest takes pressed's colour at no strength,
// so the fill fades in with no dark fringe on the way.
func pressMix(rest, pressed color.NRGBA, lit float32) color.NRGBA {
	if rest.A == 0 {
		rest = alpha(pressed, 0)
	}
	return anim.Mix(anim.ColorCodec, rest, pressed, lit)
}

// waitWords are the words of the wait, in th's language, or the last layout's with a nil th, with the seconds left.
func (p *PinPad) waitWords(th *theme.Live) string {
	words := p.waitFormat
	if th != nil {
		words = PinWaitWords.Get(th)
		p.waitFormat = words
	}
	if words == "" {
		words = PinWaitWords.Default()
	}
	left := int(math.Ceil(float64(min(max(p.wait.Value(), 0), 1)) * p.span.Seconds()))
	return fmt.Sprintf(words, max(left, 1))
}

// waitStart is PinWaitWords as the wait starts, with all of its seconds, in the theme of the last layout.
func (p *PinPad) waitStart() string {
	words := p.waitFormat
	if words == "" {
		words = PinWaitWords.Default()
	}
	return fmt.Sprintf(words, max(int(math.Ceil(p.span.Seconds())), 1))
}

// keyName is key i's name for a screen reader.
func (p *PinPad) keyName(i int) string {
	switch i {
	case pinDelete:
		if p.deleteName != "" {
			return p.deleteName
		}
		return PinDelete.Default()
	case pinEnter:
		return p.Enter
	case pinZero:
		return "0"
	}
	return strconv.Itoa(i + 1)
}

// Access implements [gunim.Accessible]: the pad, its count of digits typed and never the digits, and a part for each
// key.
func (p *PinPad) Access() access.Info {
	info := access.Info{
		Role:  access.RoleGroup,
		Name:  p.accessName(p.Label),
		Value: fmt.Sprintf("%d/%d", len(p.digits), p.Length),
		State: p.accessState(),
	}
	if p.waiting {
		info.Description = p.waitWords(nil)
	}
	for _, i := range p.order() {
		r := p.keys[i]
		k := access.Info{Role: access.RoleButton, Name: p.keyName(i), Bounds: r, Actions: []string{access.ActionPress}}
		if p.waiting || p.Disabled {
			k.State = access.StateDisabled
		}
		info.Parts = append(info.Parts, k)
	}
	if p.waiting {
		// The wait is an alert, after the keys, read once as it appears: its words say the whole wait, and stay
		// still as the description counts down.
		info.Parts = append(info.Parts, access.Info{Role: access.RoleAlert, Name: p.waitStart(), Bounds: p.dotRow})
	}
	return p.accessHeld(info)
}

// AccessAct implements [gunim.AccessActor]: a press on a key does what the key does.
func (p *PinPad) AccessAct(r access.Request, u *gunim.UI) bool {
	order := p.order()
	if r.Action != access.ActionPress || r.Part < 0 || r.Part >= len(order) || p.Disabled || p.waiting {
		return false
	}
	p.press(order[r.Part], u)
	return true
}

// The keys in the order they stand, for a screen reader: with a key that commits, and with none.
var (
	pinOrder      = [...]int{0, 1, 2, 3, 4, 5, 6, 7, 8, pinDelete, pinZero, pinEnter}
	pinOrderWhole = [...]int{0, 1, 2, 3, 4, 5, 6, 7, 8, pinZero, pinDelete}
)

// order is the pad's keys in the order they stand: those of pinOrder, or with no key that commits, of
// pinOrderWhole.
func (p *PinPad) order() []int {
	if p.Enter == "" {
		return pinOrderWhole[:]
	}
	return pinOrder[:]
}

// arc appends to pts a ribbon round c at radius r, w wide, from the top clockwise for frac of the way round, and
// returns it. It takes about one point for each 3 pixels of its length.
func arc(pts []paint.RibbonPoint, c geom.Point, r, w, frac float32, col color.NRGBA) []paint.RibbonPoint {
	frac = min(max(frac, 0), 1)
	n := max(int(math.Ceil(float64(2*math.Pi*r*frac/3))), 2) + 1
	for i := range n {
		a := -math.Pi/2 + 2*math.Pi*float64(frac)*float64(i)/float64(n-1)
		pts = append(pts, paint.RibbonPoint{
			At:    geom.Pt(c.X+r*float32(math.Cos(a)), c.Y+r*float32(math.Sin(a))),
			Width: w,
			Color: col,
		})
	}
	return pts
}

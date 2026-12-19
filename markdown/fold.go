package markdown

import (
	"math"
	"sort"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/widget"
)

// fold is a <details>. What is in it is laid out as if it were open, once, and its spring says how much of that shows:
// opening it moves what is drawn and lays nothing out again.
type fold struct {
	key  string
	open bool
	// shown springs from 0, shut, to 1.
	shown *anim.Float
	// row is where its summary was laid out, line how tall the summary's first line is, and top and bottom where what it
	// holds starts and ends, all as if every fold were open.
	row         geom.Rect
	line        float32
	top, bottom float32
	parent      *fold
	kids        []*fold
	toggle      *toggle
}

// part is how much of the fold shows, from 0 to 1.
func (f *fold) part() float32 { return min(max(f.shown.Value(), 0), 1) }

// hidden reports whether nothing in the fold shows: it is shut, or one round it is. A nil fold is the document itself.
func (f *fold) hidden() bool {
	for ; f != nil; f = f.parent {
		if f.part() < 0.001 {
			return true
		}
	}
	return false
}

// shut reports whether the fold or one round it is shut, or gliding shut.
func (f *fold) shut() bool {
	for ; f != nil; f = f.parent {
		if !f.open {
			return true
		}
	}
	return false
}

// moves reports whether the fold or one round it shows less than all it holds: it is shut, or gliding.
func (f *fold) moves() bool {
	for ; f != nil; f = f.parent {
		if !f.open || f.part() < 1 {
			return true
		}
	}
	return false
}

// height is how tall what the fold holds is, as the folds in it show.
func (f *fold) height() float32 {
	h := f.bottom - f.top
	for _, k := range f.kids {
		h -= k.bottom - k.top - k.height()*k.part()
	}
	return h
}

// band is a stretch of the layout from y on, which is drawn from at on and no lower than limit.
type band struct{ y, at, limit float32 }

// flow works out where each stretch of the layout is drawn as the folds show now, and how tall that makes the view.
func (v *View) flow() {
	v.bands = v.bands[:0]
	if len(v.folds) == 0 {
		v.size.H = v.full
		return
	}
	var walk func(kids []*fold, y, at, limit float32) (float32, float32)
	walk = func(kids []*fold, y, at, limit float32) (float32, float32) {
		v.bands = append(v.bands, band{y, at, limit})
		for _, f := range kids {
			at = min(at+f.top-y, limit)
			shown := f.height() * f.part()
			walk(f.kids, f.top, at, min(limit, at+shown))
			at, y = min(at+shown, limit), f.bottom
			v.bands = append(v.bands, band{y, at, limit})
		}
		return y, at
	}
	y, at := walk(v.roots, 0, 0, float32(math.Inf(1)))
	v.size.H = at + v.full - y
}

// offset is how far from where it was laid out something at y is drawn.
func (v *View) offset(y float32) float32 {
	i := sort.Search(len(v.bands), func(i int) bool { return v.bands[i].y > y })
	if i == 0 {
		return 0
	}
	return v.bands[i-1].at - v.bands[i-1].y
}

// drawnAt is where y of the layout is drawn: for a part of a fold that doesn't show, where the fold ends.
func (v *View) drawnAt(y float32) float32 {
	i := sort.Search(len(v.bands), func(i int) bool { return v.bands[i].y > y })
	if i == 0 {
		return y
	}
	b := v.bands[i-1]
	return min(b.at+y-b.y, b.limit)
}

// laidAt is the place in the layout drawn at y.
func (v *View) laidAt(y float32) float32 {
	i := sort.Search(len(v.bands), func(i int) bool { return v.bands[i].at > y })
	if i == 0 {
		return y
	}
	return v.bands[i-1].y + y - v.bands[i-1].at
}

// foldFor returns the fold of a <details>, as it stood if the text had it before.
func (v *View) foldFor(b block) *fold {
	f := v.known[b.key]
	if f == nil {
		f = &fold{key: b.key, open: b.open, shown: anim.NewFloat(0)}
		if b.open {
			f.shown.Jump(1)
		}
		f.toggle = newToggle(v, f, textOf(b.spans))
		if v.known == nil {
			v.known = map[string]*fold{}
		}
		v.known[b.key] = f
	}
	f.kids, f.parent = nil, nil
	return f
}

// setOpen opens or shuts f, gliding with u and at once without.
func (v *View) setOpen(f *fold, open bool, u *gunim.UI) {
	if f.open == open {
		return
	}
	f.open = open
	to, cue := float32(0), gunim.CueClose
	if open {
		to, cue = 1, gunim.CueOpen
	}
	if u == nil {
		f.shown.Jump(to)
		v.flow()
		return
	}
	f.shown.Animate(to, widget.FoldMotion.Get(u.Theme()))
	u.Cue(cue, f.toggle)
	u.Invalidate()
}

// unfold opens the folds round f, and f, at once, so what is in it can be scrolled to.
func (v *View) unfold(f *fold) {
	for ; f != nil; f = f.parent {
		v.setOpen(f, true, nil)
		f.shown.Jump(1)
	}
	v.flow()
}

// Step implements [gunim.Animator]: the parts of the document that open and shut.
func (v *View) Step(dt time.Duration) bool {
	was, moving := v.size.H, false
	for _, f := range v.folds {
		moving = f.shown.Step(dt) || moving
	}
	if moving || v.moved {
		v.flow()
	}
	v.moved, v.grew = moving, v.size.H-was
	return moving
}

// SizeMoved implements [gunim.SizeMover].
func (v *View) SizeMoved() geom.Size { return geom.Sz(0, v.grew) }

// Children implements [gunim.Composite]: what opens each part of the document that opens.
func (v *View) Children() []gunim.Node {
	out := make([]gunim.Node, 0, len(v.folds))
	for _, f := range v.folds {
		out = append(out, f.toggle)
	}
	return out
}

// placeToggles puts each fold's toggle over its summary, adding those that are new and dropping those whose part is gone.
func (v *View) placeToggles(f gunim.Frame, kids gunim.Children) {
	if f.UI() == nil {
		return
	}
	if len(v.folds) == 0 && kids.Len() == 0 {
		return
	}
	// One pass finds them all, as looking each up takes longer the more there are.
	if v.toggles == nil {
		v.toggles = map[*toggle]gunim.Child{}
	}
	clear(v.toggles)
	for k := range kids.All {
		t, ok := k.Node().(*toggle)
		switch {
		case !ok:
		case v.known[t.fold.key] != t.fold:
			kids.Drop(t)
		default:
			v.toggles[t] = k
		}
	}
	for _, fd := range v.folds {
		k, ok := v.toggles[fd.toggle]
		if !ok {
			k = kids.Build(fd.toggle)
		}
		size := fd.row.Size()
		if fd.parent.hidden() {
			size = geom.Size{}
		}
		k.Layout(gunim.Tight(size))
		k.Place(geom.Pt(fd.row.Min.X, v.drawnAt(fd.row.Min.Y)))
	}
}

// toggle opens and shuts a part of the document. It lies over the part's summary, whose words the view draws, and draws
// the chevron beside them, which turns down as the part opens. A click on the summary, Space or Enter works it, and Tab
// reaches it.
type toggle struct {
	anim.Group
	view *View
	fold *fold
	name string

	hover, ring *anim.Float
	click       widget.Clicker
	keys        widget.ActKey
	box         geom.Size
}

func newToggle(v *View, f *fold, name string) *toggle {
	t := &toggle{view: v, fold: f, name: name, hover: anim.NewFloat(0), ring: anim.NewFloat(0)}
	t.Add(t.hover, t.ring)
	return t
}

// Layout implements [gunim.Node].
func (t *toggle) Layout(c gunim.Constraints, _ gunim.Frame, _ gunim.Children) geom.Size {
	t.box = c.Min
	return t.box
}

// Paint implements [gunim.Node].
func (t *toggle) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	th := f.Theme
	widget.FocusRing(p, geom.Rect{Max: box.Point()}, widget.InlineCodeRadius.Get(th), t.ring.Value(), th)
	ink := widget.CaptionInk.Get(th)
	ink = mix(ink, t.view.ink(th, false), min(max(t.hover.Value(), 0), 1))
	s := t.view.laidFor.m.size
	at := geom.Pt(s*0.4, t.fold.line/2)
	if turn := t.fold.part(); turn > 0.001 {
		defer p.Push(paint.Rotate(turn*math.Pi/2, at))()
	}
	widget.PaintIcon(p, th, icon.ChevronRight, geom.Rc(at.X-s/2, at.Y-s/2, s, s), ink)
}

// Focusable implements [gunim.Focusable].
func (t *toggle) Focusable() bool { return true }

// Closing implements [gunim.Closer]: in a part that is shut, the toggle is out of the keyboard's order.
func (t *toggle) Closing() bool { return t.fold.parent.shut() }

// Cursor implements [gunim.CursorShaper].
func (t *toggle) Cursor(geom.Point) input.Cursor { return input.CursorHand }

// Covers implements [gunim.Shaped]: a link in the summary is the view's.
func (t *toggle) Covers(pt geom.Point) bool {
	if !(geom.Rect{Max: t.box.Point()}).Contains(pt) {
		return false
	}
	at := pt.Add(geom.Pt(t.fold.row.Min.X, t.view.drawnAt(t.fold.row.Min.Y)))
	return t.view.linkAt(at)[0] < 0
}

// Handle implements [gunim.Handler].
func (t *toggle) Handle(e input.Event, u *gunim.UI) bool {
	act, took := t.keys.Follow(e, true)
	switch e := e.(type) {
	case input.PointerEnter:
		t.hover.Animate(1, widget.Quick.Get(u.Theme()))
	case input.PointerLeave:
		t.hover.Animate(0, widget.Settle.Get(u.Theme()))
	case input.PointerDown:
		if e.Button != input.ButtonPrimary {
			return false
		}
		t.click.Press(e, 0)
		took = true
	case input.PointerUp:
		at := -1
		if (geom.Rect{Max: t.box.Point()}).Contains(e.Pos) {
			at = 0
		}
		act, took = t.click.Release(e, at), true
	case input.FocusRing:
		t.ring.Animate(map[bool]float32{true: 1}[e.On], widget.RingFade.Get(u.Theme()))
	case input.FocusLost:
		t.ring.Animate(0, widget.RingFade.Get(u.Theme()))
	}
	if act {
		t.keys.Drop()
		t.view.setOpen(t.fold, !t.fold.open, u)
	}
	return took
}

// Access implements [gunim.Accessible].
func (t *toggle) Access() access.Info {
	if t.fold.parent.shut() {
		return access.Info{Role: access.RoleNone, Leaf: true}
	}
	info := access.Info{Role: access.RoleButton, Name: t.name, State: access.StateExpandable,
		Actions: []string{access.ActionPress, access.ActionOpen}}
	if t.fold.open {
		info.State |= access.StateExpanded
		info.Actions[1] = access.ActionClose
	}
	return info
}

// AccessAct implements [gunim.AccessActor].
func (t *toggle) AccessAct(r access.Request, u *gunim.UI) bool {
	switch r.Action {
	case access.ActionPress:
		t.view.setOpen(t.fold, !t.fold.open, u)
	case access.ActionOpen, access.ActionClose:
		t.view.setOpen(t.fold, r.Action == access.ActionOpen, u)
	default:
		return false
	}
	return true
}

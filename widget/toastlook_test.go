package widget

import (
	"image/color"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// toastCardFill is the fill the look tests give a toast's card, a colour nothing else draws, so a test finds the card
// among the ops.
var toastCardFill = color.NRGBA{R: 0x20, G: 0x24, B: 0x2d, A: 0xff}

// themedToasts stages ts 340 px wide in th at zoom, and returns the window, a way to act on the UI and a frame runner.
func themedToasts(t *testing.T, ts *Toasts, th theme.Theme, zoom float32) (w *gunim.Window, on func(func(*gunim.UI)), run func(int)) {
	t.Helper()
	w, run = stage(t, &frame{child: NewThemed(ts, th), size: geom.Sz(340, 500)})
	w.Offscreen().SetZoom(zoom)
	type do struct{ fn func(u *gunim.UI) }
	gunim.RegisterPatch(w, "stage", func(_ gunim.Node, d do, u *gunim.UI) { d.fn(u) })
	on = func(fn func(u *gunim.UI)) {
		t.Helper()
		if err := w.Client().Patch("stage", do{fn}); err != nil {
			t.Fatal(err)
		}
		run(1)
	}
	return w, on, run
}

// cardTheme is the dark theme with the card in toastCardFill, under the pointer too.
func cardTheme(more ...theme.Entry) theme.Theme {
	return Dark().With(append([]theme.Entry{theme.Set(ToastFill, toastCardFill), theme.Set(ToastHover, toastCardFill)}, more...)...)
}

// drawnCard returns the card op the frame drew, where it stands across in device pixels, and how solid it is
// through the layers round it, or false where no card was drawn.
func drawnCard(ops []paint.Op) (card *paint.RRectOp, x, alpha float32, ok bool) {
	stack := []float32{1}
	for _, op := range ops {
		switch o := op.(type) {
		case *paint.LayerOp:
			stack = append(stack, stack[len(stack)-1]*o.Opts.Opacity)
		case *paint.LayerEndOp:
			stack = stack[:len(stack)-1]
		case *paint.RRectOp:
			if o.Fill.Solid == toastCardFill {
				return o, o.Transform.A*o.Rect.Min.X + o.Transform.C, stack[len(stack)-1], true
			}
		}
	}
	return nil, 0, 0, false
}

// The title is set in the bold face, so it heads the body. A theme can give it a face of its own, and a theme that
// sets another family for Font and no bold face keeps the title in that family.
func TestAToastsTitleIsInTheBoldFace(t *testing.T) {
	other := text.Inter(text.Medium, false)
	for name, c := range map[string]struct {
		th   theme.Theme
		want theme.Token[*text.Face]
	}{
		"default":    {Dark(), BoldFont},
		"own face":   {Dark().With(theme.Set(ToastTitleFont, other)), ToastTitleFont},
		"other font": {Dark().With(theme.Set(Font, other)), Font},
	} {
		ts := &Toasts{Life: time.Minute}
		_, on, run := themedToasts(t, ts, c.th, 1)
		on(func(u *gunim.UI) { ts.Show(Toast{Title: "Link copied", Body: "Anyone with the link can join."}, u) })
		run(30)
		live := theme.NewLive(c.th)
		if got, want := ts.cards[0].face.title.Face.Get(live), c.want.Get(live); got != want {
			t.Errorf("%s: the title is set in %v, want %s's %v", name, got, c.want.Key(), want)
		}
	}
}

// The body takes the toast's own ink, never the command palette's: unset, it is Ink part way to the card's fill.
func TestAToastsBodyTakesItsOwnInk(t *testing.T) {
	red := color.NRGBA{R: 0xff, A: 0xff}
	bodyInk := func(th theme.Theme) color.NRGBA {
		ts := &Toasts{Life: time.Minute}
		w, on, run := themedToasts(t, ts, th, 1)
		on(func(u *gunim.UI) { ts.Show(Toast{Title: "Saved", Body: "To the folder you chose."}, u) })
		run(30)
		var inks []color.NRGBA
		for _, op := range w.Offscreen().Ops() {
			if o, ok := op.(*paint.TextOp); ok {
				inks = append(inks, o.Color)
			}
		}
		if len(inks) < 2 {
			t.Fatalf("the toast drew %d runs of text, want the title and the body", len(inks))
		}
		return inks[len(inks)-1]
	}
	if got := bodyInk(cardTheme(theme.Set(PaletteHint, red))); got == red {
		t.Errorf("the body took the palette's hint ink %v", got)
	}
	green := color.NRGBA{G: 0xff, A: 0xff}
	if got := bodyInk(cardTheme(theme.Set(ToastBodyInk, green))); got != green {
		t.Errorf("the body is %v, want the toast's body ink %v", got, green)
	}
	got := bodyInk(cardTheme())
	ink := Ink.Default()
	if lum(got) >= lum(ink) || lum(got) <= lum(toastCardFill) {
		t.Errorf("unset, the body is %v: want it between the ink %v and the fill %v", got, ink, toastCardFill)
	}
}

// lum is a colour's rough lightness.
func lum(c color.NRGBA) int { return int(c.R)*3 + int(c.G)*6 + int(c.B) }

// A warning is drawn as the other kinds, its colour in its icon alone. A theme that sets ToastWarningEdge gets
// the stripe down its left.
func TestAWarningToastIsDrawnAsTheOtherKinds(t *testing.T) {
	amber := ToastWarningInk.Default()
	look := func(th theme.Theme, kind ToastKind) (card paint.RRectOp, striped bool) {
		ts := &Toasts{Life: time.Minute}
		w, on, run := themedToasts(t, ts, th, 1)
		on(func(u *gunim.UI) { ts.Show(Toast{Title: "The relay is slow", Kind: kind}, u) })
		run(60)
		ops := w.Offscreen().Ops()
		c, _, _, ok := drawnCard(ops)
		if !ok {
			t.Fatal("no card drawn")
		}
		for _, op := range ops {
			if o, ok := op.(*paint.RRectOp); ok && o.Fill.Solid == amber {
				striped = true
			}
		}
		return *c, striped
	}
	info, _ := look(cardTheme(), ToastInfo)
	warn, striped := look(cardTheme(), ToastWarning)
	if striped || warn != info {
		t.Errorf("a warning's card is %+v, striped %v; an info toast's %+v", warn, striped, info)
	}
	if _, striped := look(cardTheme(theme.Set(ToastWarningEdge, 3)), ToastWarning); !striped {
		t.Error("with toast.warning.edge set, a warning drew no stripe")
	}
	if _, striped := look(cardTheme(theme.Set(ToastWarningEdge, 3)), ToastInfo); striped {
		t.Error("with toast.warning.edge set, an info toast drew a stripe")
	}
}

// The card takes its fill, edge, corners and shadows from the toast's own tokens, and the card that counts the
// rest takes the same. Unset, they follow the dialog's, as they did.
func TestAToastsCardTakesItsOwnTokens(t *testing.T) {
	edge := color.NRGBA{R: 0x3a, G: 0x40, B: 0x4d, A: 0xff}
	shadows := []paint.Shadow{{Offset: geom.Pt(0, 10), Blur: 28, Color: color.NRGBA{A: 0x73}}, {Offset: geom.Pt(0, 2), Blur: 6, Color: color.NRGBA{A: 0x40}}}
	ts := &Toasts{Life: time.Minute}
	w, on, run := themedToasts(t, ts, cardTheme(theme.Set(ToastEdge, edge), theme.Set(ToastRadius, 7), theme.Set(ToastShadows, shadows)), 1)
	on(func(u *gunim.UI) { ts.Show(Toast{Title: "Saved"}, u) })
	run(60)
	ops := w.Offscreen().Ops()
	card, _, _, ok := drawnCard(ops)
	if !ok {
		t.Fatal("no card drawn")
	}
	if card.Radius != 7 || card.Inset[0].Color != edge || card.Shadow != shadows[0] {
		t.Errorf("the card has radius %v, edge %v and shadow %+v", card.Radius, card.Inset[0].Color, card.Shadow)
	}
	near := false
	for _, op := range ops {
		if o, ok := op.(*paint.RRectOp); ok && o.Shadow == shadows[1] {
			near = true
		}
	}
	if !near {
		t.Error("the card cast no second shadow")
	}
	// Unset, the card is the dialog's.
	dialog := color.NRGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff}
	ts = &Toasts{Life: time.Minute}
	w, on, run = themedToasts(t, ts, Dark().With(theme.Set(DialogFill, dialog)), 1)
	on(func(u *gunim.UI) { ts.Show(Toast{Title: "Saved"}, u) })
	run(60)
	found := false
	for _, op := range w.Offscreen().Ops() {
		if o, ok := op.(*paint.RRectOp); ok && o.Fill.Solid == dialog {
			found = true
		}
	}
	if !found {
		t.Error("with toast.fill unset, the card is not the dialog's fill")
	}
}

// The close button is a small quiet cross on the title's first line: its box ToastCloseBox, its cross
// ToastCloseSize and quieter than the title.
func TestAToastsCloseButtonIsSmallAndQuietOnTheTitlesLine(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		ts := &Toasts{Life: time.Minute}
		w, on, run := themedToasts(t, ts, cardTheme(), zoom)
		on(func(u *gunim.UI) {
			ts.Show(Toast{Title: "Couldn't reach the relay", Body: "relay.example.com refused the connection.", Kind: ToastError}, u)
		})
		run(60)
		fc := ts.cards[0].face
		r := boundsOf(on, fc.close, fc.title)
		closeAt, title := r[0], r[1]
		if box := ToastCloseBox.Default(); closeAt.Size() != geom.Sz(box, box) {
			t.Errorf("zoom %v: the close button is %v, want %v square", zoom, closeAt.Size(), box)
		}
		line := fc.title.laid.p.LineHeight
		if d := closeAt.Center().Y - (title.Min.Y + line/2); d < -1 || d > 1 {
			t.Errorf("zoom %v: the close button's middle is %v off the title's first line", zoom, d)
		}
		pad := CardPadding.Default()
		card := boundsOf(on, ts.cards[0])[0]
		if cross := closeAt.Max.X - (closeAt.Size().W-ToastCloseSize.Default())/2; cross < card.Max.X-pad.Right-1 || cross > card.Max.X-pad.Right+1 {
			t.Errorf("zoom %v: the cross ends at %v, the card's padding at %v", zoom, cross, card.Max.X-pad.Right)
		}
		var cross *paint.MaskOp
		for _, m := range maskOps(w.Offscreen()) {
			if strokeOf(t, m).Icon == icon.X {
				cross = m
			}
		}
		if cross == nil {
			t.Fatalf("zoom %v: no cross drawn", zoom)
		}
		if s := cross.Rect.Size().W; s < ToastCloseSize.Default()-0.5 || s > ToastCloseSize.Default()+0.5 {
			t.Errorf("zoom %v: the cross is %v wide, want %v", zoom, s, ToastCloseSize.Default())
		}
		if lum(cross.Color) >= lum(Ink.Default()) {
			t.Errorf("zoom %v: the cross is %v, as loud as the title's ink", zoom, cross.Color)
		}
	}
}

// A toast that asks puts small buttons under its words, at their start, and leaves the title the width it needs.
func TestAToastThatAsksPutsSmallButtonsUnderItsWords(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		ts := &Toasts{Life: time.Minute}
		_, on, run := themedToasts(t, ts, cardTheme(), zoom)
		on(func(u *gunim.UI) {
			ts.Show(Toast{Title: "Anna asks to control your screen", Icon: icon.Monitor,
				Buttons: []ToastButton{{Label: "Allow"}, {Label: "Deny"}}}, u)
		})
		run(60)
		fc := ts.cards[0].face
		kids := fc.buttons.Children()
		r := boundsOf(on, fc.title, kids[0], kids[1], ts.cards[0])
		title, allow, deny, card := r[0], r[1], r[2], r[3]
		if n := len(fc.title.laid.p.Lines); n != 1 {
			t.Errorf("zoom %v: the title takes %d lines", zoom, n)
		}
		if allow.Min.Y < title.Max.Y+ToastButtonsTop.Default()-1 {
			t.Errorf("zoom %v: the buttons at %v are not under the title at %v", zoom, allow, title)
		}
		if d := allow.Min.X - title.Min.X; d < -0.5 || d > 0.5 {
			t.Errorf("zoom %v: the buttons start at %v, the words at %v", zoom, allow.Min.X, title.Min.X)
		}
		if h := allow.Size().H; h < ButtonSmallHeight.Default()-0.01 || h > ButtonSmallHeight.Default()+0.01 {
			t.Errorf("zoom %v: the buttons are %v tall, want the small size %v", zoom, h, ButtonSmallHeight.Default())
		}
		if gap := deny.Min.X - allow.Max.X; gap < ToastButtonGap.Default()-0.5 || gap > ToastButtonGap.Default()+0.5 {
			t.Errorf("zoom %v: the buttons are %v apart", zoom, gap)
		}
		if pad := CardPadding.Default(); card.Max.Y-allow.Max.Y < pad.Bottom-0.5 {
			t.Errorf("zoom %v: the buttons at %v leave the card's padding at %v", zoom, allow, card)
		}
	}
}

// toastMotion follows the card on every frame. Coming in, the card moves left and grows solid; going out, the
// other way. A spring turned round keeps its speed a moment, so on a turn the card may go on the old way first, and
// then goes the new way only. On no frame does it jump.
type toastMotion struct {
	t    *testing.T
	what string
	// in says the card is meant to be coming in. turned says the card has started back since it was told to.
	in, turned bool
	x, alpha   float32
	seen       bool
	// jump is the most the card may move across in a frame, in device pixels.
	jump float32
}

// newToastMotion follows a card that slides ToastSlide at zoom.
func newToastMotion(t *testing.T, zoom float32) *toastMotion {
	return &toastMotion{t: t, what: "arriving", in: true, turned: true, jump: 0.4 * ToastSlide.Default() * zoom}
}

// turn tells the follower the card is now meant to go the other way.
func (m *toastMotion) turn(what string, in bool) { m.what, m.in, m.turned = what, in, false }

// see checks the frame's card against the frame before.
func (m *toastMotion) see(ops []paint.Op, frame int) {
	m.t.Helper()
	_, x, a, ok := drawnCard(ops)
	if !ok {
		return
	}
	if m.seen {
		dx, da := x-m.x, a-m.alpha
		const still = 0.01
		ahead := m.in && dx < -still || !m.in && dx > still
		back := m.in && dx > still || !m.in && dx < -still
		if ahead {
			m.turned = true
		}
		if back && m.turned || dx > m.jump || dx < -m.jump || da > 0.4 || da < -0.4 {
			m.t.Fatalf("%s, frame %d: the card went from x %v, alpha %v to x %v, alpha %v", m.what, frame, m.x, m.alpha, x, a)
		}
	}
	m.x, m.alpha, m.seen = x, a, true
}

// A toast slides in and fades up on every frame, and a dismissal partway in turns it round where it stands, to
// slide out the way it came: at zoom 1 and 1.5.
func TestAToastDismissedMidEnterTurnsRoundWhereItStands(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		for _, after := range []int{1, 3, 8} {
			ts := &Toasts{Life: time.Minute}
			w, on, run := themedToasts(t, ts, cardTheme(), zoom)
			m := newToastMotion(t, zoom)
			on(func(u *gunim.UI) { ts.Show(Toast{Title: "Link copied", Key: "k", Kind: ToastInfo}, u) })
			m.see(w.Offscreen().Ops(), 0)
			for i := range after {
				run(1)
				m.see(w.Offscreen().Ops(), i+1)
			}
			if _, _, a, _ := drawnCard(w.Offscreen().Ops()); a >= 0.999 {
				t.Fatalf("zoom %v: %d frames in, the card already stands", zoom, after)
			}
			m.turn("dismissed partway in", false)
			on(func(u *gunim.UI) { ts.Close("k", u) })
			m.see(w.Offscreen().Ops(), 0)
			for i := range 90 {
				run(1)
				m.see(w.Offscreen().Ops(), i+1)
			}
			if _, _, _, ok := drawnCard(w.Offscreen().Ops()); ok || ts.Len() != 0 {
				t.Fatalf("zoom %v: dismissed %d frames in, the card is still there", zoom, after)
			}
		}
	}
}

// The pointer resting on a toast keeps it past its time, standing still on every frame. Once the pointer leaves,
// it goes when its time is next up, sliding out on every frame.
func TestThePointerOnAToastPausesItsTimeAndItThenGlidesOut(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		ts := &Toasts{Life: time.Second}
		w, on, run := themedToasts(t, ts, cardTheme(), zoom)
		m := newToastMotion(t, zoom)
		on(func(u *gunim.UI) {
			ts.Show(Toast{Title: "Link copied", Body: "Anyone with the link can join.", Kind: ToastInfo}, u)
		})
		// The pointer comes onto the card while it is still sliding in, and the card comes on in.
		for i := range 6 {
			run(1)
			m.see(w.Offscreen().Ops(), i)
		}
		card := boundsOf(on, ts.cards[0])[0]
		w.Input(input.PointerMove{Pos: card.Center(), Time: time.Now()})
		for i := range 54 {
			run(1)
			m.see(w.Offscreen().Ops(), i)
		}
		// Past its time, under the pointer, it stays where it stands.
		_, x, _, _ := drawnCard(w.Offscreen().Ops())
		for i := range 120 {
			run(1)
			if _, now, a, ok := drawnCard(w.Offscreen().Ops()); !ok || now != x || a < 0.999 {
				t.Fatalf("zoom %v, frame %d under the pointer: the card is at %v, %v solid, drawn %v; it stood at %v", zoom, i, now, a, ok, x)
			}
		}
		if ts.Len() != 1 {
			t.Fatalf("zoom %v: under the pointer the toast went", zoom)
		}
		if _, _, a, _ := drawnCard(w.Offscreen().Ops()); a < 0.999 {
			t.Fatalf("zoom %v: under the pointer the card is %v solid", zoom, a)
		}
		w.Input(input.PointerMove{Pos: geom.Pt(card.Min.X-30, card.Max.Y+200), Time: time.Now()})
		m.turn("leaving", false)
		for i := range 150 {
			run(1)
			m.see(w.Offscreen().Ops(), i)
		}
		if _, _, _, ok := drawnCard(w.Offscreen().Ops()); ok || ts.Len() != 0 {
			t.Fatalf("zoom %v: the pointer gone, the toast stayed past its time", zoom)
		}
	}
}

// The action is set in the title's bold face, or a face of its own, and the body in the theme's text size, or the
// toast's own body size.
func TestAToastsActionIsBoldAndItsBodyTakesItsOwnSize(t *testing.T) {
	own := text.Inter(text.Medium, false)
	for name, c := range map[string]struct {
		th   theme.Theme
		face theme.Token[*text.Face]
		size theme.Token[float32]
	}{
		"default":  {Dark(), BoldFont, TextSize},
		"own":      {Dark().With(theme.Set(ToastActionFont, own), theme.Set(ToastBodySize, 12.5)), ToastActionFont, ToastBodySize},
		"own font": {Dark().With(theme.Set(ToastTitleFont, own)), ToastTitleFont, TextSize},
	} {
		ts := &Toasts{Life: time.Minute}
		_, on, run := themedToasts(t, ts, c.th, 1)
		on(func(u *gunim.UI) {
			ts.Show(Toast{Title: "Link copied", Body: "Anyone with the link can join.", Action: "Undo"}, u)
		})
		run(30)
		fc := ts.cards[0].face
		live := theme.NewLive(c.th)
		if got, want := fc.action.Face.Get(live), c.face.Get(live); got != want {
			t.Errorf("%s: the action is set in %v, want %s's %v", name, got, c.face.Key(), want)
		}
		if got, want := fc.body.Size.Get(live), c.size.Get(live); got != want {
			t.Errorf("%s: the body is set at %v, want %s's %v", name, got, c.size.Key(), want)
		}
	}
}

// textSizes returns the sizes of the runs of text the frame drew, in order: a toast's title first, then its body.
func textSizes(ops []paint.Op) []float32 {
	var out []float32
	for _, op := range ops {
		if o, ok := op.(*paint.TextOp); ok {
			out = append(out, o.Size)
		}
	}
	return out
}

// The body follows the app's text size through the system's text scale, as the title does, and a body size of its
// own is scaled with it.
func TestAToastsBodyFollowsTheTextScale(t *testing.T) {
	for name, c := range map[string]struct {
		th         theme.Theme
		title, too float32
	}{
		"text size": {theme.ScaleText(Dark().With(theme.Set(TextSize, 17)), 1.25), 21.25, 21.25},
		"own size":  {theme.ScaleText(Dark().With(theme.Set(TextSize, 17), theme.Set(ToastBodySize, 12.5)), 1.25), 21.25, 15.625},
		"unscaled":  {Dark(), TextSize.Default(), TextSize.Default()},
	} {
		ts := &Toasts{Life: time.Minute}
		w, on, run := themedToasts(t, ts, c.th, 1)
		on(func(u *gunim.UI) { ts.Show(Toast{Title: "Saved", Body: "To the folder you chose."}, u) })
		run(30)
		sizes := textSizes(w.Offscreen().Ops())
		if len(sizes) < 2 {
			t.Fatalf("%s: the toast drew %d runs of text", name, len(sizes))
		}
		if title, body := sizes[0], sizes[len(sizes)-1]; title != c.title || body != c.too {
			t.Errorf("%s: the title is %v and the body %v, want %v and %v", name, title, body, c.title, c.too)
		}
	}
}

// Every target on a toast is at least 24 px both ways on a desktop, and 48 in the touch kit, its buttons full
// height there.
func TestAToastsTargetsAreLargeEnough(t *testing.T) {
	for name, c := range map[string]struct {
		th            theme.Theme
		close, button float32
	}{
		"desktop": {Dark(), 24, ButtonSmallHeight.Default()},
		"touch":   {Dark().With(Touch()...), 48, 48},
	} {
		for _, zoom := range []float32{1, 1.5} {
			ts := &Toasts{Life: time.Minute}
			_, on, run := themedToasts(t, ts, c.th, zoom)
			on(func(u *gunim.UI) {
				ts.Show(Toast{Title: "Anna asks to control your screen", Buttons: []ToastButton{{Label: "Allow"}, {Label: "Deny"}}}, u)
			})
			run(60)
			card := ts.cards[0]
			fc := card.face
			r := boundsOf(on, card, fc.close, fc.buttons.Children()[0], fc.buttons.Children()[1])
			box, closeAt := r[0], r[1]
			if s := closeAt.Size(); s.W < c.close-0.01 || s.H < c.close-0.01 {
				t.Errorf("%s, zoom %v: the close button is %v, want at least %v square", name, zoom, s, c.close)
			}
			if closeAt.Min.X < box.Min.X || closeAt.Max.X > box.Max.X+0.01 || closeAt.Min.Y < box.Min.Y || closeAt.Max.Y > box.Max.Y+0.01 {
				t.Errorf("%s, zoom %v: the close button at %v leaves the card at %v", name, zoom, closeAt, box)
			}
			for _, b := range r[2:] {
				if h := b.Size().H; h < c.button-0.01 || h > c.button+0.01 {
					t.Errorf("%s, zoom %v: a button is %v tall, want %v", name, zoom, h, c.button)
				}
			}
		}
	}
}

package widget

import (
	"image"
	"image/color"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

func TestInitialsComeFromTheFirstAndLastWords(t *testing.T) {
	for name, want := range map[string]string{
		"Anna Berg":          "AB",
		"anna":               "A",
		"Anna Maria Berg":    "AB",
		"  åsa   öberg ":     "ÅÖ",
		"":                   "",
		"marcus@laptop":      "M",
		"Jean-Luc Picard Jr": "JJ",
	} {
		if got := Initials(name); got != want {
			t.Errorf("Initials(%q) = %q, want %q", name, got, want)
		}
	}
}

// fills returns the fill colours of the rounded rectangles among ops.
func fills(ops []paint.Op) []color.NRGBA {
	rs := rrects(ops)
	out := make([]color.NRGBA, 0, len(rs))
	for _, r := range rs {
		out = append(out, r.Fill.Solid)
	}
	return out
}

// An avatar draws a round of the colour its name picks, its initials on it, in the size asked for. One name always
// picks one colour, and a given Fill wins.
func TestAnAvatarIsARoundOfItsNamesColourWithItsInitials(t *testing.T) {
	a := NewAvatar("Anna Berg")
	box := layIn(a, nil, geom.Sz(400, 100))
	if d := AvatarSize.Default(); box != geom.Sz(d, d) {
		t.Fatalf("the avatar is %v, want %v square", box, d)
	}
	ops := painted(a, box)
	want := AvatarFills[fillIndex("Anna Berg")].Default()
	rs := rrects(ops)
	if len(rs) != 1 || rs[0].Fill.Solid != want || rs[0].Radius != box.W/2 || rs[0].Rect != (geom.Rect{Max: box.Point()}) {
		t.Fatalf("the avatar drew %v, want one round in its name's colour %v", fills(ops), want)
	}
	ts := textOps(ops)
	if len(ts) != 1 || len(ts[0].Glyphs) != 2 || ts[0].Color != AvatarInk.Default() {
		t.Fatalf("the avatar drew %d runs, want its two initials in the avatar ink", len(ts))
	}
	if a.shaped.face != BoldFont.Default() || ts[0].Size != box.W*AvatarText.Default() {
		t.Fatalf("the initials are %v at %v, want the bold face at the avatar's share", a.shaped.face, ts[0].Size)
	}
	if again := NewAvatar("Anna Berg"); fillIndex(again.Name) != fillIndex(a.Name) {
		t.Fatal("one name picked two colours")
	}

	given := color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff}
	b := NewAvatar("Kim")
	b.Fill, b.Size, b.Initials = theme.Fixed(given), theme.Fixed[float32](20), "K2"
	box = layIn(b, nil, geom.Sz(400, 100))
	ops = painted(b, box)
	if box != geom.Sz(20, 20) || fills(ops)[0] != given || len(textOps(ops)[0].Glyphs) != 2 {
		t.Fatalf("the avatar with its own fill, size and initials is %v in %v", box, fills(ops))
	}
	if s := spills(ops, box, 0); len(s) > 0 {
		t.Fatalf("the avatar paints outside its box: %v", s)
	}
}

// An avatar with an image shows the picture's middle square, cropped round, in place of the initials.
func TestAnAvatarShowsItsPictureRound(t *testing.T) {
	a := NewAvatar("Anna Berg")
	a.Image = paint.NewImage(image.NewRGBA(image.Rect(0, 0, 40, 20)))
	box := layIn(a, nil, geom.Sz(400, 100))
	ops := painted(a, box)
	var pic *paint.ImageOp
	for _, op := range ops {
		if im, ok := op.(*paint.ImageOp); ok {
			pic = im
		}
	}
	if pic == nil || pic.Src != geom.Rc(10, 0, 20, 20) || pic.Radius != box.W/2 || pic.Opacity != 1 {
		t.Fatalf("the avatar drew the picture as %+v, want its middle square, round", pic)
	}
	if len(textOps(ops)) != 0 || len(rrects(ops)) != 0 {
		t.Fatal("the avatar drew its initials under a whole picture")
	}
}

// Once laid out, an avatar given a new name fades its initials and its colour on every frame, with no jump.
func TestAnAvatarFadesToANewNameOnEveryFrame(t *testing.T) {
	a := NewAvatar("Anna Berg")
	w, run := stage(t, &frame{child: topRow(a), size: geom.Sz(200, 100)})
	from := AvatarFills[fillIndex("Anna Berg")].Default()
	next := "Kim Lund"
	for fillIndex(next) == fillIndex("Anna Berg") {
		next += "x"
	}
	to := AvatarFills[fillIndex(next)].Default()
	a.Name = next
	u := stageUI(t, w, run)
	u.Invalidate()
	dist := func(c color.NRGBA) int {
		d := func(x, y uint8) int { return max(int(x)-int(y), int(y)-int(x)) }
		return d(c.R, to.R) + d(c.G, to.G) + d(c.B, to.B)
	}
	last := dist(from)
	var mid bool
	for range 60 {
		run(1)
		ops := w.Offscreen().Ops()
		fs := fills(ops)
		if len(fs) != 1 {
			t.Fatalf("the avatar drew %d rounds, want one", len(fs))
		}
		if d := dist(fs[0]); d > last {
			t.Fatalf("the colour went back toward the old one: %v", fs[0])
		} else {
			last = d
		}
		if n := len(textOps(ops)); n == 2 {
			mid = true
		}
	}
	if !mid {
		t.Fatal("the old initials never faded out under the new ones")
	}
	if fs := fills(w.Offscreen().Ops()); fs[0] != to {
		t.Fatalf("the avatar ended %v, want the new name's colour %v", fs[0], to)
	}
}

// A status dot fills its box and lays its halo past it in the same op, outside it, as CSS's box-shadow does, within
// the room a focus ring takes. Once laid out, its halo fades in and out on every frame.
func TestAStatusDotsHaloLiesPastItsEdgeAndFades(t *testing.T) {
	s := NewStatusDot(theme.Token[color.NRGBA]{})
	s.Halo = true
	box := layIn(s, nil, geom.Sz(100, 100))
	if d := StatusDotSize.Default(); box != geom.Sz(d, d) {
		t.Fatalf("the dot is %v, want %v square", box, d)
	}
	ops := painted(s, box)
	rs := rrects(ops)
	if len(rs) != 1 {
		t.Fatalf("the dot drew %d shapes, want one", len(rs))
	}
	r := rs[0]
	halo := paint.Faded(StatusOn.Default(), StatusHaloTint.Default())
	if r.Rect != (geom.Rect{Max: box.Point()}) || r.Fill.Solid != StatusOn.Default() ||
		r.Shadow != (paint.Shadow{Spread: StatusHalo.Default(), Color: halo, Outside: true}) {
		t.Fatalf("the dot drew %+v, want the dot with its halo past its edge", r)
	}
	if sp := spills(ops, box, 3); len(sp) > 0 {
		t.Fatalf("the halo reaches past a focus ring's room: %v", sp)
	}

	plain := NewStatusDot(theme.Fixed(color.NRGBA{R: 0xe5, G: 0xa5, B: 0x4b, A: 0xff}))
	w, run := stage(t, &frame{child: topRow(plain), size: geom.Sz(100, 100)})
	if rs := rrects(w.Offscreen().Ops()); len(rs) != 1 || rs[0].Shadow.Color.A != 0 || rs[0].Fill.Solid.R != 0xe5 {
		t.Fatalf("a dot with no halo drew %+v, want the dot alone in its ink", rs)
	}
	plain.Halo = true
	stageUI(t, w, run).Invalidate()
	var last uint8
	for range 40 {
		run(1)
		rs := rrects(w.Offscreen().Ops())
		if a := rs[0].Shadow.Color.A; a < last {
			t.Fatalf("the halo faded back from %d to %d as it came in", last, a)
		} else {
			last = a
		}
	}
	if want := uint8(float32(0xff)*StatusHaloTint.Default() + 0.5); last != want {
		t.Fatalf("the halo ended at %d, want %d", last, want)
	}
}

// An avatar or a status dot leads a chip: it stands as far from the chip's start as from its top, the label follows
// after the chip's gap, and a click on the lead removes nothing while the cross still does. Both stand in a row as
// nodes of their own too.
func TestAnAvatarAndAStatusDotLeadAChip(t *testing.T) {
	av := NewAvatar("Anna Berg")
	av.Size = theme.Fixed[float32](20)
	c := NewChip("", "Anna Berg")
	c.Lead = av
	c.OnRemove = func(*gunim.UI) gunim.Intent { return removed{"Anna"} }
	dot := NewStatusDot(theme.Token[color.NRGBA]{})
	dot.Halo = true
	d := NewChip("", "On")
	d.Lead = dot
	d.SetCross(false, nil)
	plain := NewChip("", "Anna Berg")
	row := Row(NewStatusDot(theme.Token[color.NRGBA]{}), NewLabel("On through"))
	w, run := stage(t, &frame{child: Column(topRow(c, d, plain), row), size: geom.Sz(600, 200)})
	h := ChipHeight.Default()
	gap := IconGap.Default()
	if want := plain.size.W - h/2 + (h-20)/2 + 20 + gap; c.size.W != want {
		t.Fatalf("the chip led by an avatar is %v wide, want %v", c.size.W, want)
	}
	var avatarAt, dotAt bool
	ds := StatusDotSize.Default()
	for _, r := range rrects(w.Offscreen().Ops()) {
		at := r.Transform.Apply(r.Rect.Min)
		if r.Fill.Solid == AvatarFills[fillIndex("Anna Berg")].Default() && at == geom.Pt((h-20)/2, (h-20)/2) {
			avatarAt = true
		}
		if r.Fill.Solid == StatusOn.Default() && r.Shadow.Color.A > 0 && abs32(at.X-(c.size.W+Gap.Default()+(h-ds)/2)) < 1 {
			dotAt = true
		}
	}
	if !avatarAt || !dotAt {
		t.Fatalf("the avatar drew where it leads: %v; the dot drew where it leads: %v", avatarAt, dotAt)
	}
	for _, op := range textOps(w.Offscreen().Ops()) {
		if len(op.Glyphs) == len("Anna Berg")-1 {
			if x := op.Transform.Apply(op.Glyphs[0].At).X; x < (h-20)/2+20+gap-1 {
				t.Fatalf("the label starts at %v, over the avatar", x)
			}
			break
		}
	}
	click(w, (h)/2, h/2)
	run(1)
	if got := sent(w); len(got) != 0 {
		t.Fatalf("a click on the avatar sent %v, want nothing", got)
	}
	click(w, c.crossX, h/2)
	run(1)
	if got := sent(w); len(got) != 1 || got[0] != (removed{"Anna"}) {
		t.Fatalf("a click on the cross sent %v, want the chip removed", got)
	}
	var inRow bool
	for _, r := range rrects(w.Offscreen().Ops()) {
		if r.Fill.Solid == StatusOn.Default() && r.Shadow.Color.A == 0 && r.Transform.Apply(r.Rect.Min).Y >= h {
			inRow = true
		}
	}
	if !inRow {
		t.Fatal("the status dot in a row drew nothing")
	}
}

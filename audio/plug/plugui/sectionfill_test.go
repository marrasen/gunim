package plugui

import (
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/audio/plug"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/paint"
)

// spaceSections are Hej Space!'s two sections: MACROS of four knobs and BODY of six.
func spaceSections() []*Section {
	d := &plug.Descriptor{}
	for id := uint32(1); id <= 10; id++ {
		d.Params = append(d.Params, plug.Param{ID: id, Name: "Knob", Max: 1})
	}
	h := &host{values: map[uint32]float64{}}
	return []*Section{NewSection(h, d, "MACROS", 0, 1, 2, 3, 4), NewSection(h, d, "BODY", 0, 5, 6, 7, 8, 9, 10)}
}

// Filling, a row of sections runs from the inset to the inset at the other edge, as a strip of tabs across the panel
// above them does, the sections a gap apart, each grown by a share of the room left for each knob it has; it stands
// where a centred row stands, and centred, the row keeps its place in the middle (gunim#726).
func TestARowOfSectionsFillsTheWidthFromInsetToInset(t *testing.T) {
	const inset = 14
	ss := spaceSections()
	for _, size := range []geom.Size{geom.Sz(1040, 600), geom.Sz(700, 500)} {
		var filled, centred []geom.Rect
		top := PlaceSectionsIn(size, inset, RowFill, ss, func(_ int, r geom.Rect) { filled = append(filled, r) })
		centredTop := PlaceSections(size, inset, ss, func(_ int, r geom.Rect) { centred = append(centred, r) })
		if top != centredTop {
			t.Errorf("at %v the filled row's top is %v, want the centred row's %v", size, top, centredTop)
		}
		if l, r := centred[0].Min.X, size.W-centred[len(centred)-1].Max.X; abs(l-r) > 0.01 {
			t.Errorf("at %v the centred row stands %v from the left and %v from the right", size, l, r)
		}
		if filled[0].Min.X != inset || abs(filled[len(filled)-1].Max.X-(size.W-inset)) > 0.01 {
			t.Errorf("at %v the row runs from %v to %v, want %v to %v", size, filled[0].Min.X,
				filled[len(filled)-1].Max.X, float32(inset), size.W-inset)
		}
		perKnob := float32(-1)
		for i, r := range filled {
			if i > 0 && abs(r.Min.X-filled[i-1].Max.X-SectionGap) > 0.01 {
				t.Errorf("at %v sections %d and %d stand %v apart, want %v", size, i-1, i, r.Min.X-filled[i-1].Max.X,
					float32(SectionGap))
			}
			if r.Min.Y != centred[i].Min.Y || r.Size().H != SectionH {
				t.Errorf("at %v section %d stands at %v, %v high, want the centred row's %v", size, i, r.Min.Y,
					r.Size().H, centred[i].Min.Y)
			}
			each := (r.Size().W - ss[i].Width()) / float32(len(ss[i].Knobs))
			if each <= 0 || perKnob >= 0 && abs(each-perKnob) > 0.01 {
				t.Errorf("at %v section %d grew %v a knob, want more than nothing, and %v as the others", size, i, each,
					perKnob)
			}
			perKnob = each
		}
	}
}

// sectionHolder lays a section out w wide, as a panel gives it the room PlaceSectionsIn says.
type sectionHolder struct {
	s *Section
	w float32
	u *gunim.UI
}

func (h *sectionHolder) Children() []gunim.Node { return []gunim.Node{h.s} }

func (h *sectionHolder) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	h.u = f.UI()
	kids.At(0).Layout(gunim.Tight(geom.Sz(h.w, SectionH)))
	kids.At(0).Place(geom.Pt(10, 10))
	return c.Max
}

func (h *sectionHolder) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	kids.At(0).Paint(p)
}

// A section given more room than its width spaces its knobs, and the controls after them, evenly across it: each in
// the middle of an even share of the room, so the room at either end is half the room between two. Given its own
// width, it stands as before: the knobs side by side from the left.
func TestASectionSpacesItsControlsEvenlyAcrossTheRoomItIsGiven(t *testing.T) {
	ss := spaceSections()
	body := ss[1]
	extra := NewKnob(&host{values: map[uint32]float64{}}, plug.Param{ID: 11, Name: "Extra", Max: 1})
	body.Add(extra, KnobW)
	for _, grow := range []float32{0, 140} {
		h := &sectionHolder{s: body, w: body.Width() + grow}
		w := gunimtest.New(t, geom.Sz(900, 300), nil)
		w.PaintWhenLooked(false)
		gunim.RegisterView(w, "s", func(struct{}) gunim.Node { return h }, nil)
		if err := w.Client().Mount(gunim.Root, "s", "s", nil); err != nil {
			t.Fatal(err)
		}
		w.Frame(time.Second / 60)
		box, _ := h.u.Bounds(body)
		xs := make([]float32, 0, len(body.Knobs)+1)
		for _, k := range append(append([]*Knob{}, body.Knobs...), extra) {
			r, ok := h.u.Bounds(k)
			if !ok {
				t.Fatal("a knob is not drawn")
			}
			xs = append(xs, r.Min.X-box.Min.X)
		}
		share := grow / float32(len(xs))
		// The knobs a knob apart and a share between; the extra after a pad.
		for i := 1; i < len(body.Knobs); i++ {
			if d := xs[i] - xs[i-1]; abs(d-(KnobW+share)) > 0.01 {
				t.Errorf("grown %v, knobs %d and %d stand %v apart, want %v", grow, i-1, i, d, KnobW+share)
			}
		}
		if d := xs[len(xs)-1] - xs[len(xs)-2]; abs(d-(KnobW+SectionPad+share)) > 0.01 {
			t.Errorf("grown %v, the control after the knobs stands %v past the last, want %v", grow, d,
				KnobW+SectionPad+share)
		}
		if l, r := xs[0]-SectionPad, box.Size().W-SectionPad-(xs[len(xs)-1]+KnobW); abs(l-share/2) > 0.01 ||
			abs(r-share/2) > 0.01 {
			t.Errorf("grown %v, the room at the ends is %v and %v, want half a share, %v", grow, l, r, share/2)
		}
	}
}

func abs(v float32) float32 { return max(v, -v) }

package widget

import (
	"image/color"
	"strings"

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

// ListRow tokens.
var (
	// ListRowHeight is a row's least height. It grows with the text, and a row grows past it where its lines need
	// more room, with ListRowPadY over and under them.
	ListRowHeight = theme.TextRow("listrow.height", 60)
	ListRowPadY   = theme.Length("listrow.pad.y", 8)
	// ListRowPadding is the room at either end of a row's contents, and ListRowGap the room between the lead, the
	// words and the end.
	ListRowPadding = theme.Length("listrow.padding", 16)
	ListRowGap     = theme.Length("listrow.gap", 16)
	// ListRowLeadSize is the size of the lead, square: an icon on its ground or a picture, rounded by
	// ListRowLeadRadius. ListRowLeadIcon is the size of the icon on it.
	ListRowLeadSize   = theme.Length("listrow.lead.size", 40)
	ListRowLeadRadius = theme.Length("listrow.lead.radius", 12)
	ListRowLeadIcon   = theme.Length("listrow.lead.icon", 24)
	// ListRowLeadFill is the soft ground under the lead's icon, and ListRowLeadInk the icon.
	ListRowLeadFill = theme.Color("listrow.lead.fill", color.NRGBA{R: 0x26, G: 0x33, B: 0x4f, A: 0xff})
	ListRowLeadInk  = theme.Foreground("listrow.lead.ink", color.NRGBA{R: 0xa8, G: 0xc4, B: 0xff, A: 0xff})
	// ListRowEndIcon is the size of the icon at a row's end.
	ListRowEndIcon = theme.Length("listrow.end.icon", 20)
	// ListRowLineGap is the room between a row's lines.
	ListRowLineGap = theme.Length("listrow.line.gap", 2)
	// ListRowTitleRoom is the least room, in ems of the title, the title keeps beside the end's words. Where it
	// would have less, as with large text in a narrow window, the end's words go under the title, and where the title
	// still has less, the lead goes.
	ListRowTitleRoom = theme.Number("listrow.title.room", 8)
)

// ListRow is a row of a list that a press opens, as a file in a folder: a lead, an icon on a soft ground or a
// picture, then a title with an optional line of detail under it, and words or an icon at the end, such as a size or
// a chevron. Its contents stand in the middle of its height. A press, Space or Enter runs OnClick.
//
// It lights under the pointer and deepens as it is pressed, a finger's press glows out from where it landed, and the
// row with the keyboard shows a ring inside its band, all as [PaintRow] draws a list's rows. Built by a
// [VirtualList], it learns from the list whether it is picked and under the cursor, and shows those too: a picked
// row is filled brighter while the list holds the keyboard, and paler while the keyboard is elsewhere. In a [List],
// which draws its rows' hover and selection itself, set Plain.
//
// It makes room for large text: where the title would keep less than [ListRowTitleRoom] ems beside the end's words,
// the words go under the title, and where it still would, the lead goes. A title or a line cut short shows whole in
// the tooltip.
type ListRow struct {
	Control

	// Title is the row's name, and Detail the line under it, "" for none.
	Title, Detail string
	// TitleMarks colours parts of Title, given in its bytes, as the letters a search matched. They change only the
	// colour: the row is laid out, cut and read out as without them. See [TextMark].
	TitleMarks []TextMark
	// Lead is the icon at the row's start, on its soft ground, and Picture a picture shown there instead, as a
	// photo's thumbnail. LeadFill and LeadInk tint the ground and the icon in place of [ListRowLeadFill] and
	// [ListRowLeadInk], as a kind of file has a colour of its own.
	Lead              *icon.Icon
	Picture           *paint.Image
	LeadFill, LeadInk theme.Token[color.NRGBA]
	// End is the words at the row's end, such as a size, and EndIcon an icon after them, such as a chevron.
	End     string
	EndIcon *icon.Icon
	// Plain leaves the hover, the press and the selection to the view round the row, as a [List] draws them. The
	// press glow and the focus ring still show.
	Plain bool
	// Fades, once laid out, fades a new Title and End in as the words before fade out, on [Quick], as a [Label]
	// with Fades does: for a row whose words change while it shows, as a terminal's title.
	Fades bool
	// OnClick runs when the row is pressed: a click, a tap, Space or Enter.
	OnClick func(u *gunim.UI) gunim.Intent

	click Clicker
	// state is what the list round the row last told it; picked and cursor glide its selection and its cursor's
	// ring, and keyed the selection's fill from the one of a view without the keyboard to the one of a view with it.
	state                 RowState
	picked, cursor, keyed *anim.Float
	told                  bool

	titleRun, detailRun, endRun shapedText
	titleFit, detailFit, endFit fitText
	// titleSwap and endSwap fade the title and the end's words while Fades is set, and wasTitle and wasEnd are the
	// words before, shaped.
	titleSwap, endSwap     *textSwap
	wasTitle, wasEnd       shapedText
	wasTitleFit, wasEndFit fitText
	titleMarked            *textMarks
	// laid is the row's form at the last layout, which Paint draws.
	laid listRowForm
}

// listRowForm is where a row's parts stand: its size, the lead's square, whether the end's words stand under the
// title, the lines' tops, the room for its words, and the end icon's square.
type listRowForm struct {
	size                  geom.Size
	lead                  geom.Rect
	leadShows, under      bool
	textX, textW          float32
	titleY, detailY, endY float32
	endX, endW            float32
	endIcon               geom.Rect
}

// NewListRow returns a row named title, with detail under it, "" for none.
func NewListRow(title, detail string) *ListRow {
	r := &ListRow{Control: newControl(), Title: title, Detail: detail, picked: anim.NewFloat(0), cursor: anim.NewFloat(0),
		keyed: anim.NewFloat(0)}
	r.Add(r.picked, r.cursor, r.keyed)
	return r
}

// RowState implements [RowStater]: a [VirtualList] or a [List] tells the row whether it is picked and under the
// keys' cursor. The row glides to it at its next layout.
func (r *ListRow) RowState(s RowState) { r.state = s }

// Handle implements [gunim.Handler].
func (r *ListRow) Handle(e input.Event, u *gunim.UI) bool {
	r.showTip(e, u, r)
	th := u.Theme()
	if r.Disabled {
		return r.handleDisabled(e, u, nil)
	}
	switch e := e.(type) {
	case input.PointerEnter:
		r.hover.Animate(1, Quick.Get(th))
		if r.held {
			r.squash.Animate(1, Quick.Get(th))
		}
	case input.PointerLeave:
		r.hover.Animate(0, Settle.Get(th))
		r.squash.Animate(0, Settle.Get(th))
	case input.PointerDown:
		if e.Button != input.ButtonPrimary {
			return false
		}
		r.held = true
		r.click.Press(e, 0)
		r.squashIn(th)
	case input.PointerUp:
		if !r.held {
			return false
		}
		r.held = false
		r.squash.Animate(0, Settle.Get(th))
		if r.click.Release(e, over(e.Pos, r.laid.size)) {
			r.fire(u)
		}
	case input.KeyPress, input.KeyRelease:
		act, took := r.keyAct(e, u, true, Settle)
		if act {
			r.fire(u)
		}
		return took
	case input.WindowFocusLost:
		r.keyAct(e, u, true, Settle)
		return false
	default:
		if r.ringFollows(e, th) {
			if _, lost := e.(input.FocusLost); lost {
				r.keyAct(e, u, true, Settle)
			}
			return true
		}
		return false
	}
	return true
}

// fire runs OnClick.
func (r *ListRow) fire(u *gunim.UI) {
	r.keys.Drop()
	act0(u, r, gunim.CuePress, r.OnClick)
}

// AccessAct implements [gunim.AccessActor]: a screen reader presses the row as a key does.
func (r *ListRow) AccessAct(q access.Request, u *gunim.UI) bool {
	if q.Action != access.ActionPress || r.Disabled {
		return false
	}
	r.keyPress(u, Settle)
	r.fire(u)
	return true
}

// Access implements [gunim.Accessible]: a list item named by its title, described by its detail and its end's words,
// which a screen reader presses.
func (r *ListRow) Access() access.Info {
	info := access.Info{Role: access.RoleListItem, Name: r.accessName(r.Title), State: r.accessState(),
		Actions: []string{access.ActionPress}}
	var said []string
	for _, s := range []string{r.Detail, r.End} {
		if s != "" {
			said = append(said, s)
		}
	}
	info.Description = strings.Join(said, ", ")
	if r.state.Selected {
		info.State |= access.StateSelected
	}
	return r.accessHeld(info)
}

// faces are the row's faces in th: the title's and the lines'.
func (r *ListRow) faces(th *theme.Live) (title, caption *text.Face) {
	return mediumIn(th), faceIn(Font, th)
}

// Layout implements [gunim.Node].
func (r *ListRow) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	th := f.Theme
	r.follow(th)
	r.glide(th)
	titleFace, captionFace := r.faces(th)
	ts, cs := TextSize.Get(th), CaptionSize.Get(th)
	r.swap(th, titleFace, captionFace, ts, cs)
	title := r.titleRun.shape(titleFace, r.Title, ts)
	detail := r.detailRun.shape(captionFace, r.Detail, cs)
	end := r.endRun.shape(captionFace, r.End, cs)
	// Words at the end fading out with none in their place keep their room until they are gone.
	endText := r.End
	if endText == "" && r.endSwap != nil && r.endSwap.wasShown() > 0 {
		endText, end = r.endSwap.was, r.wasEnd.run
	}

	pad, gap := ListRowPadding.Get(th), ListRowGap.Get(th)
	lead := ListRowLeadSize.Get(th)
	hasLead := r.Lead != nil || r.Picture != nil
	iconW := float32(0)
	if r.EndIcon != nil {
		iconW = ListRowEndIcon.Get(th)
	}
	endW := end.Advance
	if endW > 0 && iconW > 0 {
		endW += IconGap.Get(th)
	}
	endW += iconW

	width := c.Max.W
	if !bounded(width) {
		width = 2*pad + title.Advance
		if hasLead {
			width += lead + gap
		}
		if endW > 0 {
			width += gap + endW
		}
	}
	room := ListRowTitleRoom.Get(th) * ts
	l := listRowForm{leadShows: hasLead}
	textRoom := func(endW float32) float32 {
		w := width - 2*pad
		if l.leadShows {
			w -= lead + gap
		}
		if endW > 0 {
			w -= endW + gap
		}
		return w
	}
	if endText != "" && textRoom(endW) < min(room, title.Advance) {
		// The end's words go under the title, and the end keeps its icon alone.
		l.under = true
		endW = iconW
	}
	if hasLead && textRoom(endW) < min(room, title.Advance) {
		l.leadShows = false
	}
	l.textW = max(0, textRoom(endW))

	// The lines, one over the next, the block of them in the middle of the row.
	lines := title.Height()
	add := func(run text.Run) float32 {
		if run.Advance == 0 {
			return 0
		}
		y := lines + ListRowLineGap.Get(th)
		lines = y + run.Height()
		return y
	}
	l.detailY = add(detail)
	if l.under {
		l.endY = add(end)
	}
	h := max(ListRowHeight.Get(th), lines+2*ListRowPadY.Get(th))
	if l.leadShows {
		h = max(h, lead+2*ListRowPadY.Get(th))
	}
	size := c.Constrain(geom.Sz(width, h))
	h = size.H
	top := (h - lines) / 2
	l.titleY, l.detailY = top, top+l.detailY
	if l.under {
		l.endY += top
	}

	x := pad
	if l.leadShows {
		l.lead = geom.Rc(x, (h-lead)/2, lead, lead)
		x += lead + gap
	}
	l.textX = x
	right := size.W - pad
	if iconW > 0 {
		l.endIcon = geom.Rc(right-iconW, (h-iconW)/2, iconW, iconW)
		right -= iconW + IconGap.Get(th)
	}
	if !l.under && endText != "" {
		l.endW = min(end.Advance, max(0, right-x))
		l.endX = right - l.endW
		l.endY = (h - end.Height()) / 2
	}
	l.size = size
	r.laid = l

	// A title or a line cut short shows whole in the tooltip.
	r.whole = ""
	if title.Advance > l.textW || detail.Advance > l.textW || l.under && end.Advance > l.textW {
		r.whole = r.Title
		for _, s := range []string{r.Detail, r.End} {
			if s != "" {
				r.whole += "\n" + s
			}
		}
	}
	return size
}

// swap takes the row's words for its fades, with Fades set, and shapes the words fading out. Unset, it drops them.
func (r *ListRow) swap(th *theme.Live, titleFace, captionFace *text.Face, ts, cs float32) {
	if !r.Fades {
		r.titleSwap, r.endSwap = nil, nil
		return
	}
	if r.titleSwap == nil {
		r.titleSwap, r.endSwap = newTextSwap(), newTextSwap()
		r.Add(r.titleSwap, r.endSwap)
	}
	r.titleSwap.set(r.Title, "", geom.Size{}, th, false)
	r.endSwap.set(r.End, "", geom.Size{}, th, false)
	if r.titleSwap.wasShown() > 0 {
		r.wasTitle.shape(titleFace, r.titleSwap.was, ts)
	}
	if r.endSwap.wasShown() > 0 {
		r.wasEnd.shape(captionFace, r.endSwap.was, cs)
	}
}

// swapShown is how strong words of the row are drawn, from 0 to 1, as s fades them: the words now, and those before.
func swapShown(s *textSwap) (now, was float32) {
	if s == nil {
		return 1, 0
	}
	return s.nowShown(), s.wasShown()
}

// glide carries the selection and the cursor's ring to what the list round the row last told it. The first layout
// puts them there at once.
func (r *ListRow) glide(th *theme.Live) {
	r.picked.Animate(anim.OnOff(r.state.Selected), Quick.Get(th))
	r.cursor.Animate(anim.OnOff(r.state.Cursor), Quick.Get(th))
	r.keyed.Animate(anim.OnOff(r.state.Focused), Quick.Get(th))
	if !r.told {
		r.told = true
		r.picked.Jump(r.picked.Target())
		r.cursor.Jump(r.cursor.Target())
		r.keyed.Jump(r.keyed.Target())
	}
}

// Paint implements [gunim.Node].
func (r *ListRow) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	th := f.Theme
	defer r.faint(p, box)()
	defer p.Still()()
	l := r.laid
	band := RowBand(box.W, 0, box.H, th)
	look := RowLook{Cursor: max(r.cursor.Value(), r.ring.Value()*(1-clamp01(r.dim.Value())))}
	if !r.Plain {
		look.Hover, look.Press = r.hover.Value(), r.squash.Value()
		look.Select, look.Focus = r.picked.Value(), r.keyed.Value()
	} else {
		look.Cursor = r.ring.Value() * (1 - clamp01(r.dim.Value()))
	}
	PaintRow(p, band, look, th)
	r.paintGlow(p, band, RowRadius.Get(th), th)

	if l.leadShows {
		r.paintLead(p, l.lead, th)
	}
	// Layout shaped the lines, and the fits cut them to the room it gave. Words that changed fade from the ones
	// before, in the same place.
	ink, soft := Ink.Get(th), CaptionInk.Get(th)
	now, was := swapShown(r.titleSwap)
	if was > 0 {
		r.wasTitleFit.fit(&r.wasTitle, l.textW).Paint(p, geom.Pt(l.textX, l.titleY), fadedBy(ink, was))
	}
	r.titleFit.fit(&r.titleRun, l.textW).PaintMarked(p, geom.Pt(l.textX, l.titleY), fadedBy(ink, now),
		runeMarks(&r.titleMarked, th, r.Title, false, r.TitleMarks))
	if r.Detail != "" {
		r.detailFit.fit(&r.detailRun, l.textW).Paint(p, geom.Pt(l.textX, l.detailY), soft)
	}
	now, was = swapShown(r.endSwap)
	endAt, endW := geom.Pt(l.endX, l.endY), l.endW
	if l.under {
		endAt, endW = geom.Pt(l.textX, l.endY), l.textW
	}
	if was > 0 && endW > 0 {
		r.wasEndFit.fit(&r.wasEnd, endW).Paint(p, endAt, fadedBy(soft, was))
	}
	if r.End != "" && endW > 0 {
		r.endFit.fit(&r.endRun, endW).Paint(p, endAt, fadedBy(soft, now))
	}
	if r.EndIcon != nil {
		drawIcon(p, th, r.EndIcon, l.endIcon, soft, 1)
	}
}

// paintLead draws the lead into sq: the picture, rounded, or the icon on its soft ground.
func (r *ListRow) paintLead(p *paint.Painter, sq geom.Rect, th *theme.Live) {
	radius := min(ListRowLeadRadius.Get(th), sq.Size().W/2)
	if r.Picture != nil {
		p.Image(r.Picture, sq, paint.ImageOpts{Src: squareOf(r.Picture), Radius: radius, Opacity: 1})
		return
	}
	p.RRect(sq, radius, paint.Solid(r.LeadFill.GetOr(th, ListRowLeadFill.Get(th))))
	s := ListRowLeadIcon.Get(th)
	c := sq.Center()
	drawIcon(p, th, r.Lead, geom.Rc(c.X-s/2, c.Y-s/2, s, s), r.LeadInk.GetOr(th, ListRowLeadInk.Get(th)), 1)
}

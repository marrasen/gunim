package widget

import (
	"image/color"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// Crumbs tokens. The places before the last take [AddressCrumbInk], and the chevrons between them
// [AddressChevron], as an [AddressBar]'s do.
var (
	// CrumbsHeight is the row's height, which each place takes to the touch.
	CrumbsHeight = theme.TextRow("crumbs.height", 48)
	// CrumbsPadding is the room at either side of a place's name, inside its button.
	CrumbsPadding = theme.Length("crumbs.padding", 12)
	// CrumbsLastInk tints the last place, the one showing, and CrumbsLastFill fills a pill behind it, CrumbsPillInset
	// in from the row's top and foot.
	CrumbsLastInk   = theme.Foreground("crumbs.last", color.NRGBA{R: 0x8f, G: 0xb3, B: 0xff, A: 0xff})
	CrumbsLastFill  = theme.Color("crumbs.last.fill", color.NRGBA{R: 0x25, G: 0x31, B: 0x4d, A: 0xff})
	CrumbsPillInset = theme.Length("crumbs.pill.inset", 6)
	// CrumbsHere is what a screen reader hears of the last place, after its name: it is the place that shows.
	CrumbsHere = theme.Choice("crumbs.here", "Current place")
)

// Crumbs shows a path as a row of the places along it, as a phone's file manager shows it under its top bar: a home
// icon, where Home is set, then each folder, with the last tinted on a pill. A [Crumb] may have an icon of its own,
// before its name or in place of it. A tap or a click on a place goes there. The last, the place that shows, takes no
// press, and a screen reader hears it as text, [CrumbsHere]. The row
// shows its end, and where the places are wider than it, a finger's drag, or the wheel, slides them along, and they
// fade at the edge more lie past.
//
// Each place is as tall as the row to the touch, [CrumbsHeight], and keeps its name on one line. Tab reaches the row
// as one stop, the arrow keys, Home and End move between the places, and Enter or Space goes. A screen reader hears a
// group named Path, holding the places in order. With no places, the row takes no room. To type a path, as a desktop does, use an [AddressBar], which shows
// the same places.
type Crumbs struct {
	// Home, where set, shows in place of the first place's name, which still names it to a screen reader.
	Home *icon.Icon
	// OnGo runs on the UI goroutine with the index of the place picked; a non-nil result is sent as the row's intent.
	OnGo func(i int, u *gunim.UI) gunim.Intent

	bar    *crumbBar
	themed *Themed
	items  []Crumb
	// pad is the padding the buttons' theme holds.
	pad float32
}

// NewCrumbs returns a row of the places cs, first to last.
func NewCrumbs(cs []Crumb) *Crumbs {
	c := &Crumbs{bar: newCrumbBar()}
	c.bar.tall, c.bar.name, c.bar.here = true, "Path", true
	c.bar.ink, c.bar.lastInk, c.bar.chevron = AddressCrumbInk, CrumbsLastInk, AddressChevron
	c.bar.lastFill, c.bar.pillInset = CrumbsLastFill, CrumbsPillInset
	c.bar.pick = func(i int, _ *crumb, u *gunim.UI) {
		if c.OnGo != nil {
			send(u, c, c.OnGo(i, u))
		}
	}
	c.pad = CrumbsPadding.Default()
	c.themed = NewThemed(c.bar, crumbsTheme(c.pad))
	c.SetItems(cs, nil)
	return c
}

// crumbsUnbounded is the row's width where nothing bounds it.
const crumbsUnbounded = 320

// crumbsTheme sizes the places' buttons: pad at either side of a name.
func crumbsTheme(pad float32) theme.Theme {
	return theme.Make("crumbs.buttons", theme.Set(ButtonPadding, pad))
}

// SetItems shows the places cs, first to last. The places both paths share stay, and the rest leave and arrive; the
// row slides to show its end.
func (c *Crumbs) SetItems(cs []Crumb, u *gunim.UI) {
	c.items = append([]Crumb(nil), cs...)
	c.bar.home = c.Home
	c.bar.set(cs, u)
}

// Items returns the places the row shows, first to last.
func (c *Crumbs) Items() []Crumb { return append([]Crumb(nil), c.items...) }

// Children implements [gunim.Composite].
func (c *Crumbs) Children() []gunim.Node { return []gunim.Node{c.themed} }

// Layout implements [gunim.Node]: as wide as it may be, and [CrumbsHeight] tall.
func (c *Crumbs) Layout(cs gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	th := f.Theme
	if pad := CrumbsPadding.Get(th); pad != c.pad {
		c.pad = pad
		c.themed.Use(crumbsTheme(pad))
	}
	if c.bar.home != c.Home {
		c.bar.home = c.Home
		for i, n := range c.bar.crumbs {
			n.setIcon(i == 0 && c.Home != nil)
		}
	}
	w := cs.Max.W
	if !bounded(w) {
		w = max(cs.Min.W, crumbsUnbounded)
	}
	h := CrumbsHeight.Get(th)
	if len(c.items) == 0 {
		// An empty path takes no room.
		h = 0
	}
	size := cs.Constrain(geom.Sz(w, h))
	k := kids.At(0)
	k.Layout(gunim.Tight(size))
	k.Place(geom.Point{})
	return size
}

// Paint implements [gunim.Node].
func (c *Crumbs) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	kids.At(0).Paint(p)
}

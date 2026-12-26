package widget

import (
	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
)

// MenuButton is a [Button] with a chevron at its end that opens a menu below it. It is drawn as any button is, in its
// kind, size and edge: its fill warms under the pointer, focus grows a ring round it, and while the menu shows it
// holds the button's open look, lit with its edge in the accent, and its chevron turns over. The menu is a
// [ContextMenu]'s, opened by [ContextMenu.ToggleBy]: at least as wide as the button and as [MenuMinWidth], and as
// wide as its items.
//
// A click opens the menu and another closes it. With focus, Space, Enter and Down open it; then the menu holds the
// keyboard: Up, Down, Home and End move through it; Enter or Space picks; Escape and Tab close it, and Escape gives
// the keyboard back to the button.
//
// With an Icon and no Label it is a square button showing the icon alone, with no chevron, clear until the pointer
// comes over it, as an [IconButton] is: for a menu of more actions, such as "⋯". Its Tooltip names it.
//
// With StayOpen the menu stays open after a pick, and a pick ticks or unticks the item, for a set of choices where
// several can be on, such as the files a filter lets through.
//
// The button's OnClick opens and closes the menu, and its Chevron follows the label; leave both to the menu button.
type MenuButton struct {
	Button

	// StayOpen keeps the menu open after a pick, and flips the item's tick.
	StayOpen bool
	// OnPick runs on the UI goroutine as an item is picked. It may act in
	// the window through u, such as opening a dialog; a non-nil result is
	// sent to the application as the button's intent.
	OnPick func(i int, u *gunim.UI) gunim.Intent

	ctx *ContextMenu
}

// NewMenuButton returns a button labelled label that opens a menu of items.
func NewMenuButton(label string, items []MenuItem) *MenuButton {
	b := &MenuButton{}
	b.init(label)
	b.self = b
	b.Chevron = true
	b.ctx = NewContextMenu(NewSpacer(), items)
	b.ctx.OnPick = func(i int, u *gunim.UI) gunim.Intent {
		if b.OnPick != nil {
			return b.OnPick(i, u)
		}
		return nil
	}
	b.OnClick = func(u *gunim.UI) gunim.Intent {
		b.toggle(u)
		return nil
	}
	return b
}

// Items returns the menu's items. With StayOpen, a pick flips its item's Checked here.
func (b *MenuButton) Items() []MenuItem { return b.ctx.Items() }

// SetItems makes items the menu's items. The button keeps the slice, and with StayOpen a pick flips an item's
// Checked in it: a change to it goes through SetItems again. The menu open shows them at once.
func (b *MenuButton) SetItems(items []MenuItem) { b.ctx.SetItems(items) }

// IsOpen reports whether the menu is open.
func (b *MenuButton) IsOpen() bool { return b.ctx.popup != nil && b.ctx.popup.Open() }

// menu is the menu open, or the one last open, or nil.
func (b *MenuButton) menu() *Menu { return b.ctx.menu }

// toggle opens the menu, or closes it where it is open.
func (b *MenuButton) toggle(u *gunim.UI) {
	b.ctx.stay = b.StayOpen
	b.ctx.ToggleBy(b, u)
}

// Children implements [gunim.Composite]. The context menu the menu opens from stands at the button's corner, and
// takes no room and no presses.
func (b *MenuButton) Children() []gunim.Node { return []gunim.Node{b.ctx} }

// Handle implements [gunim.Handler]. Down opens the menu, as Space and Enter do.
func (b *MenuButton) Handle(e input.Event, u *gunim.UI) bool {
	if k, ok := e.(input.KeyPress); ok && k.Key == input.KeyDown && !b.Disabled && !b.IsOpen() {
		if !k.Repeat {
			b.toggle(u)
		}
		return true
	}
	return b.Button.Handle(e, u)
}

// Layout implements [gunim.Node]. The button is as wide as its label, its icon and its chevron. The menu open closes
// as the button is disabled.
func (b *MenuButton) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	b.bare = b.Label == "" && b.Icon != nil
	b.Chevron = !b.bare
	s := b.Button.Layout(c, f, kids)
	if kids.Len() > 0 {
		k := kids.At(0)
		k.Layout(gunim.Tight(geom.Size{}))
		k.Place(geom.Point{})
	}
	if b.Disabled && b.IsOpen() {
		if u := f.UI(); u != nil {
			b.ctx.close(u)
		}
	}
	return s
}

// Paint implements [gunim.Node].
func (b *MenuButton) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	b.Button.Paint(p, f, box, kids)
	if kids.Len() > 0 {
		kids.At(0).Paint(p)
	}
}

// Access implements [gunim.Accessible]. A button with an icon alone is named by its Tooltip. Active shows in the
// accent only: a menu button is no toggle, and a screen reader hears no tick.
func (b *MenuButton) Access() access.Info {
	info := b.Button.Access()
	info.State &^= access.StateCheckable | access.StateChecked
	info.State |= access.StateExpandable | access.StateHasPopup
	if b.Label == "" && b.Tooltip != "" {
		info.Name = TipText(b.Tooltip)
		if info.Description == info.Name {
			info.Description = ""
		}
	}
	return info
}

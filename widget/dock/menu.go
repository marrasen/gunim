package dock

import (
	"slices"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/widget"
)

// newTabMenu makes the menu a tab opens with the second button, on a node of no size: the menu opens by it, and it
// holds the keyboard meanwhile.
func (b *Bar) newTabMenu() *widget.ContextMenu {
	m := widget.NewContextMenu(widget.NewSpacer(), nil)
	m.OnPick = func(i int, u *gunim.UI) gunim.Intent {
		if b.Locked {
			return nil
		}
		gone := b.closes(b.menuOn)[i]
		if len(gone) == 0 {
			return nil
		}
		u.Cue(gunim.CueClose, b)
		if !slices.Contains(gone, b.menuOn) && slices.Contains(gone, b.front) {
			// The tab in front goes, and the one clicked stays: it comes to the front rather than any neighbour.
			b.pick(b.menuOn, u)
		}
		for _, id := range gone {
			b.change(Close{ID: id}, u)
		}
		return nil
	}
	return m
}

// openTabMenu opens the menu of tab i at at, and reports whether it did: it does not where nothing on the bar closes.
func (b *Bar) openTabMenu(i int, at geom.Point, u *gunim.UI) bool {
	if !b.TabMenu || b.Locked || i < 0 || i >= len(b.tabs) {
		return false
	}
	b.menuOn = b.tabs[i].id
	gone := b.closes(b.menuOn)
	if len(gone[len(gone)-1]) == 0 {
		return false
	}
	th := u.Theme()
	items := []widget.MenuItem{
		{Label: CloseTab.Get(th), Hint: b.CloseKey, Icon: icon.X},
		{Label: CloseOthers.Get(th), Break: true},
		{Label: CloseLeft.Get(th)},
		{Label: CloseRight.Get(th)},
		{Label: CloseAll.Get(th)},
	}
	for j := range items {
		items[j].Disabled = len(gone[j]) == 0
	}
	b.menu.SetItems(items)
	b.menu.Open(at, u)
	return true
}

// closes returns the tabs each line of the menu of tab id closes, in the menu's order: the tab itself, the others, those
// to its left, those to its right, and all. Tabs that don't close are left out, and the tab in front comes last, so
// the pane does not turn to each of its neighbours on the way.
func (b *Bar) closes(id string) [5][]string {
	var out [5][]string
	on := slices.IndexFunc(b.tabs, func(t tab) bool { return t.id == id })
	if on < 0 {
		return out
	}
	for i, t := range b.tabs {
		if !t.Closable {
			continue
		}
		for j, goes := range [5]bool{i == on, i != on, i < on, i > on, true} {
			if goes {
				out[j] = append(out[j], t.id)
			}
		}
	}
	for j, ids := range out {
		if k := slices.Index(ids, b.front); k >= 0 {
			out[j] = append(slices.Delete(ids, k, k+1), b.front)
		}
	}
	return out
}

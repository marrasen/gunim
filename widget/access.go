package widget

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
)

// What each widget tells a screen reader, and what it does when a
// screen reader asks. See [gunim.Accessible].

// Access implements [gunim.Accessible].
func (l *Label) Access() access.Info {
	return access.Info{Role: access.RoleLabel, Name: l.Text}
}

// Access implements [gunim.Accessible]. A button showing an icon alone is named by the icon; an active one reads as
// checked, as a toggle that is on. Its Tooltip describes it.
func (b *Button) Access() access.Info {
	name := b.Label
	if name == "" {
		name = iconName(b.Icon)
	}
	if b.still {
		return access.Info{Role: access.RoleLabel, Name: name, Description: b.about, State: b.accessState()}
	}
	info := access.Info{Role: access.RoleButton, Name: name, State: b.state(), Actions: []string{access.ActionPress}}
	// The tooltip describes the button where it says more than the name
	if d := TipText(b.Tooltip); d != name {
		info.Description = d
	}
	return b.accessHeld(info)
}

// state is the button's state: active, disabled, both or neither.
func (b *Button) state() access.State {
	st := activeState(b.Active) | b.accessState()
	if b.Chevron {
		// The chevron says the button opens a menu or a list.
		st |= access.StateExpandable | access.StateHasPopup
	}
	if b.opened {
		// What the button opened shows.
		st |= access.StateHasPopup | access.StateExpanded
	}
	return st
}

// activeState is the state of a button that is active, as a toggle that is on, or none.
func activeState(active bool) access.State {
	if active {
		return access.StateCheckable | access.StateChecked
	}
	return 0
}

// iconName is what a screen reader calls an icon shown without words: its name in Lucide, in words.
func iconName(ic *icon.Icon) string {
	if ic == nil {
		return ""
	}
	return strings.ReplaceAll(ic.Name, "-", " ")
}

// AccessAct implements [gunim.AccessActor].
func (b *Button) AccessAct(r access.Request, u *gunim.UI) bool {
	if r.Action != access.ActionPress || b.Disabled || b.still {
		return false
	}
	// It presses as a key does, so it shows however it was reached.
	b.keyPress(u, Bounce)
	b.fire(u)
	return true
}

// Access implements [gunim.Accessible]. A Secret field gives its text only while it shows it.
func (t *TextField) Access() access.Info {
	value := ""
	if !t.Secret || t.showing {
		value = t.Text()
		if value != "" {
			value = t.Prefix + value
		}
	}
	return t.accessHeld(access.Info{Role: access.RoleTextField, Name: t.accessName(t.Placeholder), Hint: true, Value: value,
		Description: t.Problem, State: access.StateEditable | t.accessState()})
}

// Access implements [gunim.Accessible].
func (a *TextArea) Access() access.Info {
	return a.accessHeld(access.Info{
		Role: access.RoleTextField, Name: a.accessName(a.Placeholder), Hint: true, Value: a.textString(),
		Description: a.Problem, State: access.StateEditable | access.StateMultiline | a.accessState(),
	})
}

// Access implements [gunim.Accessible].
func (c *CodeEditor) Access() access.Info {
	state := access.StateMultiline
	if c.readOnly {
		state |= access.StateReadOnly
	} else {
		state |= access.StateEditable
	}
	name := c.Label
	if name == "" {
		name = c.Placeholder
	}
	return access.Info{Role: access.RoleTextField, Name: name, Hint: c.Label == "", Value: c.textString(), State: state}
}

// access is what a checkbox or a switch says.
func (t *toggle) access(role access.Role, detail string) access.Info {
	s := access.StateCheckable | t.accessState()
	if t.checked {
		s |= access.StateChecked
	}
	return t.accessHeld(access.Info{Role: role, Name: t.accessName(t.Label), Description: detail, State: s,
		Actions: []string{access.ActionPress}})
}

// Access implements [gunim.Accessible]: the label is the name, and the detail the description.
func (c *Checkbox) Access() access.Info { return c.access(access.RoleCheckbox, c.Detail) }

// AccessAct implements [gunim.AccessActor].
func (c *Checkbox) AccessAct(r access.Request, u *gunim.UI) bool {
	if r.Action != access.ActionPress || c.Disabled {
		return false
	}
	c.keyPress(u, Bounce)
	c.flip(c, u)
	return true
}

// Access implements [gunim.Accessible].
func (s *Switch) Access() access.Info { return s.access(access.RoleSwitch, "") }

// AccessAct implements [gunim.AccessActor].
func (s *Switch) AccessAct(r access.Request, u *gunim.UI) bool {
	if r.Action != access.ActionPress || s.Disabled {
		return false
	}
	s.keyPress(u, Bounce)
	s.flip(s, u)
	return true
}

// Access implements [gunim.Accessible]. The slider is named by its Label, the row it is in, or its tooltip, and its
// value reads as the row's readout shows it, or as Format writes it.
func (s *Slider) Access() access.Info {
	name := s.Label
	if name == "" && s.row != nil {
		name = s.row.Label
	}
	return s.accessHeld(access.Info{
		Role:  access.RoleSlider,
		Name:  s.accessName(name),
		State: s.accessState(),
		Value: s.valueText(),
		Range: &access.Range{Min: float64(s.Min), Max: float64(s.Max), Value: float64(s.value), Step: float64(s.Snap)},
	})
}

// AccessAct implements [gunim.AccessActor]: a new value.
func (s *Slider) AccessAct(r access.Request, u *gunim.UI) bool {
	if !r.SetValue || s.Disabled {
		return false
	}
	s.set(float32(r.Value), Quick.Get(u.Theme()), u)
	return true
}

// Access implements [gunim.Accessible]: a tab list with a tab for each
// title.
func (b *tabBar) Access() access.Info {
	t := b.t
	info := access.Info{Role: access.RoleTabList}
	for i, title := range t.Titles {
		part := access.Info{Role: access.RoleTab, Name: title, Actions: []string{access.ActionPress}}
		if i == t.selected {
			part.State = access.StateSelected
		}
		if i < len(t.Counts) && t.Counts[i] > 0 {
			part.Description = strconv.Itoa(t.Counts[i])
		}
		if i < len(t.spans) {
			part.Bounds = geom.Rc(t.spans[i][0], 0, t.spans[i][1]-t.spans[i][0], t.head)
		}
		info.Parts = append(info.Parts, part)
	}
	// The chosen tab is where the titles' focus is.
	info.Active = t.selected + 1
	return info
}

// AccessAct implements [gunim.AccessActor]: pressing a tab chooses it.
func (b *tabBar) AccessAct(r access.Request, u *gunim.UI) bool {
	if r.Action != access.ActionPress || r.Part < 0 {
		return false
	}
	b.t.choose(r.Part, u)
	return true
}

// Access implements [gunim.Accessible].
func (d *Dropdown) Access() access.Info {
	info := access.Info{
		Role:    access.RoleComboBox,
		Name:    d.accessName(d.Label),
		State:   access.StateExpandable | access.StateHasPopup | d.accessState(),
		Actions: []string{access.ActionPress},
	}
	if it := d.chosen(); it != nil {
		// The hint the closed drop-down shows beside its choice
		info.Value, info.Description = it.Label, it.Hint
	}
	if d.IsOpen() {
		info.State |= access.StateExpanded
		// While the list is open, its highlighted item is what the
		// keys move through.
		if h := d.menu.Highlighted(); h >= 0 && h < d.menu.len() {
			info.Value = d.menu.label(h)
		}
		if d.find.typed != "" {
			// The text typed shows in place of the choice and its hint.
			info.Description = d.find.typed
		}
	}
	return d.accessHeld(info)
}

// AccessAct implements [gunim.AccessActor]: press opens the list, or
// closes it.
func (d *Dropdown) AccessAct(r access.Request, u *gunim.UI) bool {
	switch r.Action {
	case access.ActionPress, access.ActionOpen, access.ActionClose:
	default:
		return false
	}
	if d.Disabled {
		return false
	}
	if d.IsOpen() {
		d.close(u)
	} else if r.Action != access.ActionClose {
		d.open(u)
	}
	return true
}

// Access implements [gunim.Accessible]: a menu with an item for each
// entry, the highlighted one active, each where it shows: a row
// scrolled out of sight has no bounds. An item says whether it is ticked
// or greyed out, and the shortcut beside it as its description, as the
// command palette's rows do; a caption is a label. An item reads once, as
// its label: a lead beside it, such as an avatar of the person it names,
// says nothing of its own.
func (m *Menu) Access() access.Info {
	info := access.Info{Role: access.RoleMenu, Active: m.hot + 1, Leaf: true}
	// The rows show inside the card's padding, scrolled where they are
	// taller than it.
	rows := geom.Rect{Min: geom.Pt(m.card.Min.X, m.card.Min.Y+m.pad), Max: geom.Pt(m.card.Max.X, m.card.Max.Y-m.pad)}
	for i := range m.len() {
		it := m.list.items[i]
		part := access.Info{Role: access.RoleMenuItem, Name: m.label(i), Actions: []string{access.ActionPress}}
		if it.Caption {
			// A caption heads the items under it: nothing to press.
			part = access.Info{Role: access.RoleLabel, Name: m.label(i)}
		}
		if it.Sub == nil && isShortcut(it.Hint) {
			part.Description = it.Hint
		}
		if i == m.hot {
			part.State = access.StateSelected
		}
		if it.Checked {
			part.State |= access.StateChecked
		}
		if it.Disabled {
			part.State |= access.StateDisabled
			if it.Why != "" {
				part.Description = it.Why
			}
		}
		if len(it.subItems()) > 0 {
			part.State |= access.StateExpandable | access.StateHasPopup
			if i == m.subOpen() {
				part.State |= access.StateExpanded
			}
		}
		part.Bounds = clipRows(geom.Rc(m.card.Min.X, m.rowY(i), m.card.Size().W, m.row), rows)
		info.Parts = append(info.Parts, part)
	}
	return info
}

// clipRows is r cut to rows, where a menu's rows show; empty where a row
// scrolled out of sight shows none. A screen reader can still press it.
func clipRows(r, rows geom.Rect) geom.Rect {
	r.Min.Y, r.Max.Y = max(r.Min.Y, rows.Min.Y), min(r.Max.Y, rows.Max.Y)
	if r.Empty() {
		return geom.Rect{}
	}
	return r
}

// AccessAct implements [gunim.AccessActor]: pressing an item picks it, or opens its submenu.
func (m *Menu) AccessAct(r access.Request, u *gunim.UI) bool {
	if r.Action == access.ActionPress && m.hasSub(r.Part) {
		m.openSub(r.Part, true, u)
		return true
	}
	if r.Action != access.ActionPress || r.Part < 0 || r.Part >= m.len() || m.OnPick == nil {
		return false
	}
	send(u, m, m.OnPick(r.Part, u))
	return true
}

// Access implements [gunim.Accessible].
func (t *Tip) Access() access.Info {
	return access.Info{Role: access.RoleTooltip, Name: TipText(t.words)}
}

// Access implements [gunim.Accessible].
func (i *Image) Access() access.Info { return access.Info{Role: access.RoleImage, Name: i.Alt} }

// Access implements [gunim.Accessible].
func (d *Dialog) Access() access.Info {
	return access.Info{Role: access.RoleDialog, Name: d.Title, State: access.StateModal}
}

// Access implements [gunim.Accessible].
func (l *List) Access() access.Info { return access.Info{Role: access.RoleList} }

// listVoice is what a [VirtualList] says to a screen reader.
type listVoice uint8

const (
	// listSpeaks reads the list as a list, each row an item holding what the row's node says.
	listSpeaks listVoice = iota
	// listThrough leaves out the list and its items, and reads what the rows' nodes say as the view's, as a [Tree]'s
	// rows read as its items.
	listThrough
	// listSilent leaves out the list and everything in it, for a view that reads its rows as parts, as a [Table]
	// does.
	listSilent
)

// Access implements [gunim.Accessible].
func (l *VirtualList) Access() access.Info {
	switch l.voice {
	case listThrough:
		return access.Info{Role: access.RoleNone}
	case listSilent:
		return access.Info{Role: access.RoleNone, Leaf: true}
	case listSpeaks:
	}
	return access.Info{Role: access.RoleList}
}

// Access implements [gunim.Accessible]: each of a list's rows is an
// item, holding what its node says, and selected while its list shows it
// picked.
func (r *row) Access() access.Info {
	if r.bare {
		return access.Info{Role: access.RoleNone}
	}
	info := access.Info{Role: access.RoleListItem}
	if r.state.Selected {
		info.State |= access.StateSelected
	}
	return info
}

// Access implements [gunim.Accessible].
func (s *Scroll) Access() access.Info { return access.Info{Role: access.RoleScrollArea} }

// isShortcut reports whether a menu item's hint names keys, as "Ctrl+V"
// or "M", rather than marking the item, as the "›" of a menu bar's
// titles folded into a menu does.
func isShortcut(hint string) bool {
	return strings.IndexFunc(hint, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) >= 0
}

package gunim

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// AccessBusy is what a screen reader hears after a node's name as the node turns [access.StateBusy], as "Connecting,
// busy", and AccessDone as it ends, as "Connected, done".
var (
	AccessBusy = theme.Choice("access.busy", "busy")
	AccessDone = theme.Choice("access.done", "done")
)

// An Accessible is a node that means something to a person using a
// screen reader, and says what: a button and its label, a checkbox and
// whether it is checked. A node that only arranges others, such as a
// row, leaves this out, and the nodes inside it belong to the nearest
// Accessible above it.
type Accessible interface {
	Node
	Access() access.Info
}

// An AccessNamer is a node that says what its children are for, as a
// form's labels do its fields. AccessName's word for a child is the name
// of the first [Accessible] at or beneath it, where that says no name of
// its own, or only a hint of one; "" says nothing.
type AccessNamer interface {
	Node
	AccessName(child Node) string
}

// An AccessOrderer is a node whose children reach a screen reader, and Tab, in an
// order of its own, the order they stand on screen, rather than the order
// they joined the tree in: a list that builds its rows as they scroll into
// view, or open above rows built before. AccessOrder is child's place:
// lower comes first, and children with the same place keep the order they
// joined in.
type AccessOrderer interface {
	Node
	AccessOrder(child Node) int
}

// An AccessFocusHolder is a node that holds the keyboard for another, as a menu does for the button it was opened
// from. While it has the focus, a screen reader hears that AccessFocus has it, or the nearest node round AccessFocus
// that says anything. A nil result leaves the focus with the holder, and a node left out of the tree, such as a row
// scrolled out of view, leaves it with the nearest node round that one in the tree.
type AccessFocusHolder interface {
	Node
	AccessFocus() Node
}

// An AccessActor is an [Accessible] that carries out a screen reader's
// requests: its actions, or a new value. It reports whether it did.
// Focus requests are the engine's, for any [Focusable].
type AccessActor interface {
	Accessible
	AccessAct(r access.Request, u *UI) bool
}

// partBits is where a part's number goes in its ID, above the node's.
// A part numbered by its place takes a number below keyedFrom; a part
// with a Key takes one from keyedFrom up, which stays with its Key.
const (
	partBits  = 48
	keyedFrom = 1 << 15
	partsEnd  = 1 << (64 - partBits)
)

// keyedParts numbers a node's parts that have a Key. A Key keeps its
// number while it comes and goes, so a screen reader holding a part
// finds that part, and at holds where each number's part lies in the
// node's parts as last published. owner is the Key each number is
// given to.
type keyedParts struct {
	num   map[uint64]int
	owner map[int]uint64
	next  int
	at    map[int]int
}

// number returns key's part number, giving it the next on first use.
// Once every number has been given, a number goes again, from the one
// given longest ago, whose part is missing from the parts being
// published, so no two parts published together share one.
func (kp *keyedParts) number(key uint64) int {
	if n, ok := kp.num[key]; ok {
		return n
	}
	if kp.num == nil {
		kp.num, kp.owner, kp.next = map[uint64]int{}, map[int]uint64{}, keyedFrom
	}
	n := kp.next
	for {
		if n >= partsEnd {
			n = keyedFrom
		}
		if _, published := kp.at[n]; !published {
			break
		}
		n++
		if n == kp.next {
			// Every number is in this publish: past the node's reach.
			return 0
		}
	}
	kp.next = n + 1
	if old, ok := kp.owner[n]; ok {
		delete(kp.num, old)
	}
	kp.num[key], kp.owner[n] = n, key
	return n
}

// countParts counts parts and the parts inside them.
func countParts(parts []access.Info) int {
	n := len(parts)
	for _, p := range parts {
		n += countParts(p.Parts)
	}
	return n
}

// placeKey stands for the part at place k, among the parts numbered by
// their place, once those numbers run out.
func placeKey(k int) uint64 { return 1<<63 | uint64(k) }

// accessID returns s's ID for assistive technology, giving it one on
// first use. IDs count up from 1 and never repeat, so a screen reader
// holding one for a node that has gone finds nothing.
func (u *UI) accessID(s *state) uint64 {
	if s.aid == 0 {
		u.aids++
		s.aid = u.aids
	}
	return s.aid
}

// accessTree gathers what the window's tree says for assistive
// technology, as the last frame drew it.
func (u *UI) accessTree(root *state, title string) *access.Tree {
	if u.byAID == nil {
		u.byAID = map[*state]map[uint64]*state{}
	}
	// Trees of popups that have closed go.
	for r := range u.byAID {
		if r != u.root && !slices.ContainsFunc(u.popups, func(p *surface) bool { return p.root == r }) {
			delete(u.byAID, r)
			delete(u.busy, r)
		}
	}
	ids := map[uint64]*state{}
	u.byAID[root] = ids
	u.aFocus = u.accessFocus()
	top := &access.Node{
		Info:   access.Info{Role: access.RoleWindow, Name: title},
		ID:     u.accessID(root),
		Bounds: geom.Rect{Max: root.size.Point()},
		Whole:  geom.Rect{Max: root.size.Point()},
	}
	ids[top.ID] = root
	u.gather(root, top, ids, new(string))
	t := access.NewTree(top)
	if t.Focus == nil && u.aFocus != nil {
		// The focus is on a node the tree left out: one the last frame left undrawn, as a row scrolled out of
		// view, or one inside a leaf. The nearest node round it in the tree has the focus.
		for s := u.aFocus; s != nil; s = s.parent {
			if ids[s.aid] == s {
				if n := t.Find(s.aid); n != nil {
					n.Focused, t.Focus = true, n
				}
				break
			}
		}
	}
	return t
}

// gather adds what s's children say to parent, skipping nodes that say
// nothing and the ones the last frame left undrawn or that are leaving.
// ids gathers the nodes by ID. name is what an [AccessNamer] above calls
// the first node beneath s that says anything, taken by that one.
func (u *UI) gather(s *state, parent *access.Node, ids map[uint64]*state, name *string) {
	namer, names := s.node.(AccessNamer)
	kids := s.kids
	if o, ok := s.node.(AccessOrderer); ok && len(kids) > 1 {
		// A copy, sorted, on a stack the gathering of the children's own children stacks onto and gives back.
		start := len(u.accessKids)
		u.accessKids = append(u.accessKids, kids...)
		kids = u.accessKids[start:]
		slices.SortStableFunc(kids, func(a, b *state) int { return cmp.Compare(o.AccessOrder(a.node), o.AccessOrder(b.node)) })
		defer func() {
			clear(u.accessKids[start:])
			u.accessKids = u.accessKids[:start]
		}()
	}
	for _, k := range kids {
		if k.presence == Exiting || k.drawn != u.seq {
			continue
		}
		if names {
			own := namer.AccessName(k.node)
			name = &own
		}
		into, under := parent, name
		if a, ok := k.node.(Accessible); ok {
			info := a.Access()
			if info.Role == access.RoleNone {
				if !info.Leaf {
					u.gather(k, parent, ids, name)
				}
				continue
			}
			n := u.accessNode(k, called(info, *name))
			*name = ""
			ids[n.ID] = k
			parent.Children = append(parent.Children, n)
			if info.Leaf {
				continue
			}
			into, under = n, new(string)
		}
		u.gather(k, into, ids, under)
	}
}

// accessFocus is the node a screen reader hears has the focus: the focused node, or the one it holds the keyboard
// for (see [AccessFocusHolder]), or where that says nothing, the nearest node round it that does, as a menu button
// whose menu, a node inside it that says nothing, holds the keyboard.
func (u *UI) accessFocus() *state {
	from := u.focus
	if from == nil {
		return nil
	}
	if h, ok := from.node.(AccessFocusHolder); ok {
		if n := h.AccessFocus(); n != nil {
			if s := u.index[n]; s != nil && !s.leaving() {
				from = s
			}
		}
	}
	for s := from; s != nil; s = s.parent {
		if a, ok := s.node.(Accessible); ok && a.Access().Role != access.RoleNone {
			return s
		}
	}
	return nil
}

// called is info named name, where it says no name of its own. A name
// that is only a hint goes on to be its description.
func called(info access.Info, name string) access.Info {
	if name == "" || info.Name != "" && !info.Hint {
		return info
	}
	if info.Description == "" {
		info.Description = info.Name
	}
	info.Name = name
	return info
}

// shownRect returns the box in the window that r, in s's own space, showed in, cut to the clips round s, as a row that
// slides or a view that scrolls clips what lies partly past its edge: a screen reader finds a node where a finger can
// press it. A box the clips hide whole stays whole, for a screen reader to scroll it into view, and so does one under
// a perspective, whose box the clips can't be held against.
func (s *state) shownRect(r geom.Rect) geom.Rect {
	box := s.screenRect(r)
	clip, clipped := s.clip.Bounds()
	if !clipped || s.proj != nil || !meets(box, clip) {
		return box
	}
	return geom.Rect{Min: geom.Pt(max(box.Min.X, clip.Min.X), max(box.Min.Y, clip.Min.Y)),
		Max: geom.Pt(min(box.Max.X, clip.Max.X), min(box.Max.Y, clip.Max.Y))}
}

// accessNode makes s's node from what it said.
func (u *UI) accessNode(s *state, info access.Info) *access.Node {
	id := u.accessID(s)
	f, focusable := s.node.(Focusable)
	// A node that says where it lies, as a bar whose pill alone takes a press, is there; else it is its whole box.
	box := geom.Rect{Max: s.drawnSize().Point()}
	if !info.Bounds.Empty() {
		box = info.Bounds
	}
	n := &access.Node{
		Info:      info,
		ID:        id,
		Bounds:    s.shownRect(box),
		Whole:     s.screenRect(box),
		Focusable: focusable && f.Focusable(),
		Focused:   u.aFocus == s && info.Active == 0,
	}
	if s.parts != nil {
		clear(s.parts.at)
	}
	k := 0
	n.Children = u.accessParts(s, info.Parts, id, n.Focusable, info.Active, &k)
	n.Parts = nil
	return n
}

// accessParts makes the nodes of s's parts and the parts inside them,
// counting them in order with k. A part takes focus with its node, such
// as a tab with the tab list.
func (u *UI) accessParts(s *state, parts []access.Info, id uint64, focusable bool, active int, k *int) []*access.Node {
	if len(parts) == 0 {
		return nil
	}
	out := make([]*access.Node, 0, len(parts))
	for _, p := range parts {
		*k++
		num := *k
		if key := p.Key; key != 0 || num >= keyedFrom {
			// A keyed part, or one past the numbers parts take by their
			// place: numbered from the keyed ones, and found through at.
			if key == 0 {
				key = placeKey(num)
			}
			if s.parts == nil {
				s.parts = &keyedParts{at: map[int]int{}}
			}
			num = s.parts.number(key)
			if num == 0 {
				// Left out, with its parts still counted, so the parts
				// after it keep their places.
				*k += countParts(p.Parts)
				continue
			}
			s.parts.at[num] = *k
		}
		part := &access.Node{
			Info:      p,
			ID:        id | uint64(num)<<partBits,
			Bounds:    s.shownRect(p.Bounds),
			Whole:     s.screenRect(p.Bounds),
			Focusable: focusable,
			Focused:   u.aFocus == s && active == *k,
		}
		part.Children = u.accessParts(s, p.Parts, id, focusable, active, k)
		part.Parts = nil
		out = append(out, part)
	}
	return out
}

// windowRect maps r through t into window space, as the box around its
// corners.
func windowRect(t paint.Transform, r geom.Rect) geom.Rect {
	a, b := t.Apply(r.Min), t.Apply(r.Max)
	return geom.Rect{Min: a, Max: b}.Normalized()
}

// publishAccess hands dw the tree under root, when something there
// wants it.
func (u *UI) publishAccess(dw driver.Window, root *state, title string) {
	pub, ok := dw.(driver.AccessPublisher)
	if !ok || !pub.AccessWanted() {
		return
	}
	before := u.byAID[root]
	t := u.accessTree(root, title)
	news := u.busyNews(t, root, before)
	pub.PublishAccess(t)
	if news != "" {
		if a, ok := dw.(driver.Announcer); ok {
			a.Announce(news)
		}
	}
}

// busyNews returns what a screen reader hears of the nodes of t that turned busy, or ended being so, since root's
// tree was last published, as "Connecting, busy", and keeps which nodes are busy now. A node new to the tree, as a
// busy row scrolled into view, says nothing: only a node that changes does. A node that tells of its own changes
// ([access.Info.TellsBusy]), as a pull to refresh does, says nothing here either, so its change is heard once.
// before is root's nodes by ID as last gathered.
func (u *UI) busyNews(t *access.Tree, root *state, before map[uint64]*state) string {
	was := u.busy[root]
	now := busyIn(t.Root, u.busyNow[:0])
	u.busyNow = now
	if len(was) == 0 && len(now) == 0 {
		return ""
	}
	// was is copied over once read, in place.
	defer func() {
		if len(now) == 0 {
			delete(u.busy, root)
			return
		}
		if u.busy == nil {
			u.busy = map[*state][]uint64{}
		}
		u.busy[root] = append(was[:0], now...)
	}()
	if before == nil {
		return ""
	}
	th := u.Theme()
	var b strings.Builder
	tell := func(n *access.Node, word string) {
		if n.TellsBusy {
			return
		}
		if b.Len() > 0 {
			b.WriteString(". ")
		}
		if n.Name != "" {
			b.WriteString(n.Name)
			b.WriteString(", ")
		}
		b.WriteString(word)
	}
	for _, id := range now {
		if !slices.Contains(was, id) && before[id&(1<<partBits-1)] != nil {
			tell(t.Find(id), AccessBusy.Get(th))
		}
	}
	for _, id := range was {
		if n := t.Find(id); n != nil && !slices.Contains(now, id) {
			tell(n, AccessDone.Get(th))
		}
	}
	return b.String()
}

// busyIn adds the IDs of n and the nodes under it that are busy to out.
func busyIn(n *access.Node, out []uint64) []uint64 {
	if n.State.Has(access.StateBusy) {
		out = append(out, n.ID)
	}
	for _, k := range n.Children {
		out = busyIn(k, out)
	}
	return out
}

// Announce has a screen reader say text, as for a change the user did not make: "Syncing 3 files" turning into "You're
// up to date". A new announcement cuts short one not yet read. It reports whether it passed the words on.
//
// On Windows it goes through UI Automation's notification event, from this window. So it needs the window open, and
// a screen reader to have looked at it; an application in the tray with no window open has nothing to speak from.
// On Linux it goes through AT-SPI's announcement event, from this window, for a screen reader that reads it. Elsewhere,
// and on a nil u, it does nothing and reports false. A node that keeps saying how things stand is better given
// [access.RoleStatus], which a screen reader follows by itself.
func (u *UI) Announce(text string) bool {
	if u == nil || u.w == nil {
		return false
	}
	if a, ok := u.w.dw.(driver.Announcer); ok {
		return a.Announce(text)
	}
	return false
}

// ScreenReader reports whether assistive technology, such as a screen reader, reads the window now, for a node that
// gives such a reader more time, as a notice that goes by itself stays longer. It reports false on a nil u, and where
// the driver can't tell.
func (u *UI) ScreenReader() bool {
	if u == nil || u.w == nil {
		return false
	}
	pub, ok := u.w.dw.(driver.AccessPublisher)
	return ok && pub.AccessWanted()
}

// focusNow tells assistive technology at once when input moved focus,
// from the tree as the last frame drew it with focus where it is now.
// A screen reader reading a key press looks for the focus straight
// away; told a frame later, it takes the news for what it already
// knows, and says nothing.
func (u *UI) focusNow() {
	if !u.focusMoved {
		return
	}
	u.focusMoved = false
	u.publishAccess(u.w.dw, u.root, u.w.title)
}

// accessRequest carries out a screen reader's request.
func (u *UI) accessRequest(r access.Request) {
	var s *state
	for _, ids := range u.byAID {
		if found, ok := ids[r.ID&(1<<partBits-1)]; ok {
			s = found
		}
	}
	if s == nil || s.leaving() {
		return
	}
	r.Part = int(r.ID>>partBits) - 1
	if num := r.Part + 1; num >= keyedFrom {
		// A keyed part: wherever it lies now, and nowhere once it has
		// gone.
		at, ok := 0, false
		if s.parts != nil {
			at, ok = s.parts.at[num]
		}
		if !ok {
			return
		}
		r.Part = at - 1
	}
	// A disabled or locked control takes no focus from a screen reader.
	if a, ok := s.node.(Accessible); r.Focus && (!ok || !a.Access().State.Has(access.StateDisabled)) {
		u.userFocus = true
		u.Focus(s.node)
		u.userFocus = false
	}
	if a, ok := s.node.(AccessActor); ok && (r.Action != "" || r.SetValue) {
		u.on(s, func() { a.AccessAct(r, u) })
	}
	u.invalid = true
}

// Access returns what the window and the popups open over it say for assistive technology, as the last frame drew
// them: each node's role, name and state, and its bounds in the window's space, where [Client.Input] takes them. The
// popups' trees follow the window's own among the root's children. It is for a tool that drives the window through a
// script, to find a control by its name. It waits for the window to answer, or for ctx to end.
func (c Client) Access(ctx context.Context) (*access.Tree, error) {
	got := make(chan *access.Tree, 1)
	select {
	case c.w.accesses <- got:
	case <-c.w.done:
		return nil, ErrWindowClosed
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	select {
	case t := <-got:
		return t, nil
	case <-c.w.done:
		return nil, ErrWindowClosed
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// Access returns the window's accessibility tree as the last frame drew
// it, with each open popup's moved into the window's space, as
// [Client.Access] does. It is for a window driven with [Window.Frame],
// such as one from [NewOffscreen], which has no loop to answer
// [Client.Access], and must be called from the goroutine calling Frame:
// never on a window its loop runs, which answers [Client.Access].
func (w *Window) Access() *access.Tree {
	defer w.drive()()
	w.ui.paintOwed()
	return w.ui.clientAccess()
}

// clientAccess builds [Client.Access]'s tree, with each open popup's moved into the window's space.
func (u *UI) clientAccess() *access.Tree {
	top := u.accessTree(u.root, u.w.title).Root
	ws, ok := u.w.dw.(driver.Screener)
	for _, s := range u.popups {
		if s.closing || s.dw == nil || !ok {
			continue
		}
		ps, pok := s.dw.(driver.Screener)
		if !pok {
			continue
		}
		pop := u.accessTree(s.root, "").Root
		moveAccess(pop, ws.FromScreen(ps.ToScreen(geom.Point{})))
		top.Children = append(top.Children, pop)
	}
	return access.NewTree(top)
}

// moveAccess moves n and the nodes under it by d.
func moveAccess(n *access.Node, d geom.Point) {
	n.Bounds = n.Bounds.Add(d)
	for _, k := range n.Children {
		moveAccess(k, d)
	}
}

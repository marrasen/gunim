package driver

import "sync"

// OffscreenPermitter grants permissions in a test's place: it implements [Accesser], and a test's [Driver] embeds
// it. The zero value grants nothing, and a prompt grants nothing more until the test says what it grants with
// SetAnswer.
type OffscreenPermitter struct {
	mu      sync.Mutex
	access  map[Permission]Access
	answers map[Permission]Access
	asked   [][]Permission
}

// SetAccess sets how much of p is granted now, as the user would in the system's settings.
func (o *OffscreenPermitter) SetAccess(p Permission, a Access) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.access == nil {
		o.access = map[Permission]Access{}
	}
	o.access[p] = a
}

// SetAnswer sets what the user grants of p in each prompt after, as they would answer it.
func (o *OffscreenPermitter) SetAnswer(p Permission, a Access) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.answers == nil {
		o.answers = map[Permission]Access{}
	}
	o.answers[p] = a
}

// Asked returns the permissions of each prompt shown, in order.
func (o *OffscreenPermitter) Asked() [][]Permission {
	o.mu.Lock()
	defer o.mu.Unlock()
	out := make([][]Permission, len(o.asked))
	for i, ps := range o.asked {
		out[i] = append([]Permission(nil), ps...)
	}
	return out
}

// Permitted implements [Permitter].
func (o *OffscreenPermitter) Permitted(p Permission) bool { return o.Access(p) == AccessAll }

// Ask implements [Permitter].
func (o *OffscreenPermitter) Ask(p Permission) bool { return o.AskAccess(p)[0] == AccessAll }

// Access implements [Accesser].
func (o *OffscreenPermitter) Access(p Permission) Access {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.access[p]
}

// AskAccess implements [Accesser]: the prompt grants what SetAnswer set, where it set any, and leaves the rest as it
// was. Only photos and videos may be granted in part; an answer of AccessLimited for another permission grants it
// whole, as Android would.
func (o *OffscreenPermitter) AskAccess(ps ...Permission) []Access {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.asked = append(o.asked, append([]Permission(nil), ps...))
	out := make([]Access, len(ps))
	for i, p := range ps {
		if a, ok := o.answers[p]; ok {
			if a == AccessLimited && p != PermissionPhotos && p != PermissionVideos {
				a = AccessAll
			}
			if o.access == nil {
				o.access = map[Permission]Access{}
			}
			o.access[p] = a
		}
		out[i] = o.access[p]
	}
	return out
}

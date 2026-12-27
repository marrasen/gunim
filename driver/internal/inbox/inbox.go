// Package inbox queues a window's input for the engine.
package inbox

import (
	"sync"

	"github.com/marrasen/gunim/input"
)

// An Inbox carries input from the thread a platform delivers it on to
// the engine.
//
// It queues without bound, and a goroutine of its own feeds the
// channel. So the platform's thread, which pumps events for every
// window, always hands input over at once, and a window slow to read
// its input leaves the others running. Pointer moves queued back to back
// with the same modifiers arrive as the last of them, and so do each
// finger's: a window behind on its input scrolls once for them all. A
// touch screen's moves that carry their times keep them: the last of them
// carries the others in Earlier, for the finger's speed.
type Inbox struct {
	out  chan any
	quit <-chan struct{}
	wake chan struct{}

	mu     sync.Mutex
	items  []any
	closed bool
	// sending says an item is on its way out, taken from items but not yet read.
	sending bool
}

// New returns an inbox that stops feeding when quit closes.
func New(quit <-chan struct{}) *Inbox {
	q := &Inbox{out: make(chan any), quit: quit, wake: make(chan struct{}, 1)}
	go q.feed()
	return q
}

// Push queues ev.
func (q *Inbox) Push(ev any) {
	q.mu.Lock()
	if q.closed {
		q.mu.Unlock()
		return
	}
	q.items = append(q.items, ev)
	q.mu.Unlock()
	q.nudge()
}

// Close ends the stream once what is queued has been delivered.
func (q *Inbox) Close() {
	q.mu.Lock()
	q.closed = true
	q.mu.Unlock()
	q.nudge()
}

// Waiting reports whether anything pushed has yet to be read from Out.
func (q *Inbox) Waiting() bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.sending || len(q.items) > 0
}

func (q *Inbox) nudge() {
	select {
	case q.wake <- struct{}{}:
	default:
	}
}

func (q *Inbox) feed() {
	for {
		q.mu.Lock()
		if len(q.items) == 0 {
			closed := q.closed
			q.mu.Unlock()
			if closed {
				close(q.out)
				return
			}
			select {
			case <-q.wake:
			case <-q.quit:
				return
			}
			continue
		}
		ev := q.items[0]
		q.items = q.items[1:]
		ev = q.lastMove(ev)
		q.sending = true
		q.mu.Unlock()
		if !q.send(ev) {
			return
		}
		q.mu.Lock()
		q.sending = false
		q.mu.Unlock()
	}
}

// send delivers ev, swapping a pointer move for a newer one queued while it waits, and reports false on quit.
func (q *Inbox) send(ev any) bool {
	for {
		select {
		case q.out <- ev:
			return true
		case <-q.quit:
			return false
		case <-q.wake:
			q.mu.Lock()
			ev = q.lastMove(ev)
			q.mu.Unlock()
		}
	}
}

// lastMove returns the newest of the moves like ev queued after it with only moves between, dropping the older ones, or
// ev itself when ev is no move. A mouse's moves merge only back to back. A touch screen reports each finger down in
// turn, and the first as the pointer too, so a finger's moves merge past the other fingers'. It runs with q.mu held.
func (q *Inbox) lastMove(ev any) any {
	key, ok := moveOf(ev)
	if !ok {
		return ev
	}
	kept := q.items[:0:0]
	n := 0
	for _, next := range q.items {
		k, ok := moveOf(next)
		if !ok || k != key && (!key.touch || !k.touch) {
			break
		}
		n++
		if k == key {
			ev = merged(ev, next)
		} else {
			kept = append(kept, next)
		}
	}
	if n > len(kept) {
		q.items = append(kept, q.items[n:]...)
	}
	return ev
}

// merged returns next, a move that supersedes ev: a finger's, with ev's
// samples and ev itself among its Earlier, each with its own time, for the
// finger's speed.
func merged(ev, next any) any {
	switch m := next.(type) {
	case input.PointerMove:
		if old, ok := ev.(input.PointerMove); ok && m.Touch && !old.Time.IsZero() && !m.Time.IsZero() {
			m.Earlier = samples(old.Earlier, input.Sample{Pos: old.Pos, Time: old.Time}, m.Earlier)
			return m
		}
	case input.Finger:
		if old, ok := ev.(input.Finger); ok && !old.Time.IsZero() && !m.Time.IsZero() {
			m.Earlier = samples(old.Earlier, input.Sample{Pos: old.Pos, Time: old.Time}, m.Earlier)
			return m
		}
	}
	return next
}

// samples returns the samples a move carries that was merged into one
// after it: its own earlier ones, itself, and the later move's earlier
// ones, the newest MaxSamples of them.
func samples(before *input.Samples, old input.Sample, after *input.Samples) *input.Samples {
	var s input.Samples
	if before != nil {
		s = append(s, *before...)
	}
	s = append(s, old)
	if after != nil {
		s = append(s, *after...)
	}
	if len(s) > input.MaxSamples {
		s = s[len(s)-input.MaxSamples:]
	}
	return &s
}

// moveKey is what moves have in common that merge: the finger, or the pointer with the modifiers held.
type moveKey struct {
	touch, finger bool
	id            int
	mods          input.Mods
}

// moveOf returns ev's key, and whether it is a move.
func moveOf(ev any) (moveKey, bool) {
	switch e := ev.(type) {
	case input.PointerMove:
		return moveKey{touch: e.Touch, mods: e.Mods}, true
	case input.Finger:
		return moveKey{touch: true, finger: true, id: e.ID}, e.Phase == input.FingerMove
	}
	return moveKey{}, false
}

// Out is the channel the input arrives on, closed after Close once
// what was queued has been delivered.
func (q *Inbox) Out() <-chan any { return q.out }

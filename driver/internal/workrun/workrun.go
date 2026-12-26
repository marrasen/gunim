// Package workrun keeps the runs of a driver.Worker's work under way: it hands each to the program as a
// driver.WorkRun, closes its Stopped as the system stops it, and tells the system once it is done.
package workrun

import (
	"sync"

	"github.com/marrasen/gunim/driver/internal/news"
)

// Runs keeps the runs under way, by the work's ID, and hands each on as a T, a driver.WorkRun, that Make makes. Finish
// tells the system that a run is done, and again whether to run it again; it is called once for a run, never with mu
// held. The zero value with a Make is ready.
type Runs[T any] struct {
	Make   func(id int, network int64, changed int, stopped <-chan struct{}, done func(again bool)) T
	Finish func(id int, again bool)

	ready sync.Once
	mu    sync.Mutex
	runs  map[int]*run
	news  news.Queue[T]
}

// init readies the queue of runs, before its first use.
func (r *Runs[T]) init() { r.ready.Do(func() { r.news.Max = 64 }) }

// run is a run under way.
type run struct {
	stopped chan struct{}
	once    sync.Once
}

// Hear has fn hear each run, those that came before too.
func (r *Runs[T]) Hear(fn func(T)) {
	r.init()
	r.news.Hear(fn)
}

// Started hands the program a run of the work of id, over network, after changed photos and videos. A run of the same
// work under way is stopped first, as the system starts one only once that has ended.
func (r *Runs[T]) Started(id int, network int64, changed int) {
	r.init()
	r.mu.Lock()
	if r.runs == nil {
		r.runs = map[int]*run{}
	}
	if old := r.runs[id]; old != nil {
		close(old.stopped)
	}
	n := &run{stopped: make(chan struct{})}
	r.runs[id] = n
	r.mu.Unlock()
	r.news.Add(r.Make(id, network, changed, n.stopped, func(again bool) {
		n.once.Do(func() {
			r.mu.Lock()
			mine := r.runs[id] == n
			if mine {
				delete(r.runs, id)
			}
			r.mu.Unlock()
			// A run stopped is the system's to run again; it hears nothing more of it.
			if mine && r.Finish != nil {
				r.Finish(id, again)
			}
		})
	}))
}

// Stopped closes the Stopped of the run of id under way, as the system stopped it.
func (r *Runs[T]) Stopped(id int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if n := r.runs[id]; n != nil {
		close(n.stopped)
		delete(r.runs, id)
	}
}

// Running reports whether a run of the work of id is under way.
func (r *Runs[T]) Running(id int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.runs[id] != nil
}

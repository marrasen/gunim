package driver

import (
	"cmp"
	"slices"
	"sync"

	"github.com/marrasen/gunim/driver/internal/workrun"
)

// OffscreenWorker runs work in a test's place: it implements [Worker], and a test's [Driver] embeds it. It keeps the
// work scheduled, and runs one as the test says, as Android's JobScheduler would as what it waits for comes. The zero
// value has none.
type OffscreenWorker struct {
	mu        sync.Mutex
	scheduled map[int]Work
	finished  []WorkFinish
	runs      workrun.Runs[WorkRun]
	ready     sync.Once
}

// WorkFinish is a run a program said was done: its work's ID, and whether it asked to run it again.
type WorkFinish struct {
	ID    int
	Again bool
}

// init has the runs' ends noted, before the first use.
func (o *OffscreenWorker) init() {
	o.ready.Do(func() {
		o.runs.Make = NewWorkRun
		o.runs.Finish = func(id int, again bool) {
			o.mu.Lock()
			defer o.mu.Unlock()
			o.finished = append(o.finished, WorkFinish{ID: id, Again: again})
		}
	})
}

// ScheduleWork implements [Worker]. The same work scheduled again changes nothing; changed, it stops a run under way,
// as Android does.
func (o *OffscreenWorker) ScheduleWork(w Work) error {
	if err := CheckWork(w); err != nil {
		return err
	}
	o.mu.Lock()
	if o.scheduled == nil {
		o.scheduled = map[int]Work{}
	}
	was, ok := o.scheduled[w.ID]
	o.scheduled[w.ID] = w
	o.mu.Unlock()
	if ok && was != w {
		o.runs.Stopped(w.ID)
	}
	return nil
}

// CancelWork implements [Worker]. A run under way is stopped, as Android stops it.
func (o *OffscreenWorker) CancelWork(id int) error {
	o.mu.Lock()
	delete(o.scheduled, id)
	o.mu.Unlock()
	o.runs.Stopped(id)
	return nil
}

// OnWork implements [Worker].
func (o *OffscreenWorker) OnWork(fn func(WorkRun)) {
	o.init()
	o.runs.Hear(fn)
}

// ScheduledWork returns the work scheduled, by ID.
func (o *OffscreenWorker) ScheduledWork() []Work {
	o.mu.Lock()
	defer o.mu.Unlock()
	out := make([]Work, 0, len(o.scheduled))
	for _, w := range o.scheduled {
		out = append(out, w)
	}
	slices.SortFunc(out, func(a, b Work) int { return cmp.Compare(a.ID, b.ID) })
	return out
}

// RunWork runs the work of id, as the system would, over network, after changed photos and videos, and reports whether
// it is scheduled. Work that waits for changes, or runs every so often, stays scheduled after it.
func (o *OffscreenWorker) RunWork(id int, network int64, changed int) bool {
	o.init()
	o.mu.Lock()
	_, ok := o.scheduled[id]
	o.mu.Unlock()
	if ok {
		o.runs.Started(id, network, changed)
	}
	return ok
}

// StopWork stops the run of id under way, as the system does where what it waited for went.
func (o *OffscreenWorker) StopWork(id int) { o.runs.Stopped(id) }

// WorkRunning reports whether a run of the work of id is under way: one the program has not said is done.
func (o *OffscreenWorker) WorkRunning(id int) bool { return o.runs.Running(id) }

// WorkFinished returns the runs the program said were done, in order.
func (o *OffscreenWorker) WorkFinished() []WorkFinish {
	o.mu.Lock()
	defer o.mu.Unlock()
	return slices.Clone(o.finished)
}

// NewWorkRun returns a [WorkRun] of its parts, as a driver makes one.
func NewWorkRun(id int, network int64, changed int, stopped <-chan struct{}, done func(again bool)) WorkRun {
	return WorkRun{ID: id, Network: network, Changed: changed, Stopped: stopped, Done: done}
}

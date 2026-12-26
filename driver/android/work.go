//go:build android

package android

/*
#include "glue.h"
*/
import "C"

import (
	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/driver/internal/workrun"
)

// What GunimWork.call does, as GunimWork numbers it.
const (
	workSchedule = 1
	workCancel   = 2
	workFinish   = 3
)

// workRuns keeps the runs of the program's work under way.
var workRuns = workrun.Runs[driver.WorkRun]{
	Make: driver.NewWorkRun,
	Finish: func(id int, again bool) {
		var a C.int
		if again {
			a = 1
		}
		C.gunim_work(workFinish, C.int(id), a, 0, 0, 0, 0)
	},
}

// ScheduleWork implements [driver.Worker] with Android's JobScheduler, from Android 14.
func (d *Driver) ScheduleWork(w driver.Work) error {
	if err := driver.CheckWork(w); err != nil {
		return err
	}
	delay, maxDelay, every, flex := workTimes(w)
	return workStatus(int(C.gunim_work(workSchedule, C.int(w.ID), C.int(workFlags(w)), C.longlong(delay),
		C.longlong(maxDelay), C.longlong(every), C.longlong(flex))))
}

// CancelWork implements [driver.Worker]: the work of id runs no more, and a run under way is stopped.
func (d *Driver) CancelWork(id int) error {
	if id < 1 || id > driver.MaxWorkID {
		return nil
	}
	err := workStatus(int(C.gunim_work(workCancel, C.int(id), 0, 0, 0, 0, 0)))
	workRuns.Stopped(id)
	return err
}

// OnWork implements [driver.Worker].
func (d *Driver) OnWork(fn func(driver.WorkRun)) { workRuns.Hear(fn) }

//export goWorkStarted
func goWorkStarted(id C.int, network C.longlong, changed C.int) {
	workRuns.Started(int(id), int64(network), int(changed))
}

//export goWorkStopped
func goWorkStopped(id C.int) { workRuns.Stopped(int(id)) }

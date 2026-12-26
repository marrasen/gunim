package gunim

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/marrasen/gunim/driver"
)

// workDriver is a phone's driver that runs work, as an application's test builds one.
type workDriver struct {
	pumpDriver
	driver.OffscreenWorker
}

// Work scheduled reaches the system once checked, and its runs the program, the one the system started it for before
// it listened too; a desktop runs none, and says so.
func TestTheProgramsWorkRuns(t *testing.T) {
	d := &workDriver{}
	upload := Work{ID: 1, Photos: true, Videos: true, Delay: 10 * time.Second, Network: WorkUnmetered, BatteryNotLow: true}
	err := MainWith(context.Background(), d, func(a *App) error {
		if err := a.ScheduleWork(upload); err != nil {
			t.Fatal(err)
		}
		if err := a.ScheduleWork(Work{ID: 2, Every: time.Minute}); err == nil {
			t.Error("work every minute was scheduled")
		}
		d.RunWork(1, 5, 12)
		runs := make(chan WorkRun, 1)
		a.OnWork(func(r WorkRun) { runs <- r })
		r := <-runs
		if r.ID != 1 || r.Changed != 12 || r.Network != 5 {
			t.Errorf("the run came as %+v", r)
		}
		r.Done(false)
		if err := a.CancelWork(1); err != nil {
			t.Error(err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(d.ScheduledWork()) != 0 || len(d.WorkFinished()) != 1 {
		t.Fatalf("scheduled %v, finished %v", d.ScheduledWork(), d.WorkFinished())
	}
	err = MainWith(context.Background(), &pumpDriver{}, func(a *App) error {
		if err := a.ScheduleWork(upload); !errors.Is(err, ErrNoWork) {
			t.Errorf("a desktop scheduled work: %v", err)
		}
		if err := a.CancelWork(1); !errors.Is(err, ErrNoWork) {
			t.Errorf("a desktop cancelled work: %v", err)
		}
		a.OnWork(func(WorkRun) { t.Error("a desktop ran work") })
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

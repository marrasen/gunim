package driver

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// Work waits for changes or runs every so often, not both and not neither, with times Android takes.
func TestWorkIsCheckedAsAndroidTakesIt(t *testing.T) {
	good := []Work{
		{ID: 1, Photos: true},
		{ID: 2, Photos: true, Videos: true, Delay: time.Second, MaxDelay: time.Minute, Network: WorkAnyNetwork, Local: true},
		{ID: MaxWorkID, Every: MinWorkEvery},
		{ID: 3, Every: time.Hour, Flex: MinWorkFlex, Network: WorkUnmetered, BatteryNotLow: true, Charging: true},
	}
	for _, w := range good {
		if err := CheckWork(w); err != nil {
			t.Errorf("%+v: %v", w, err)
		}
	}
	bad := map[string]Work{
		"ID":        {ID: 0, Photos: true},
		"one of":    {ID: 1},
		"the two":   {ID: 1, Photos: true, Every: time.Hour},
		"below 0":   {ID: 1, Photos: true, Delay: -1},
		"MaxDelay":  {ID: 1, Photos: true, Delay: time.Minute, MaxDelay: time.Second},
		"no Delay":  {ID: 1, Every: time.Hour, Delay: time.Second},
		"less than": {ID: 1, Every: time.Minute},
		"Flex":      {ID: 1, Every: time.Hour, Flex: time.Minute},
		"no Flex":   {ID: 1, Photos: true, Flex: MinWorkFlex},
		"needs a":   {ID: 1, Photos: true, Local: true},
		"no such":   {ID: 1, Photos: true, Network: 7},
		"between 1": {ID: MaxWorkID + 1, Photos: true},
		"its Every": {ID: 1, Every: MinWorkEvery, Flex: time.Hour},
	}
	for says, w := range bad {
		if err := CheckWork(w); err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("%+v: %v, want an error that says %q", w, err, says)
		}
	}
}

// A run reaches the program, the ones before it listens too; Done tells the system once, and a run the system
// stopped closes Stopped and tells it nothing. Work stays scheduled after its runs, and cancelled goes, its run under way stopped.
func TestAnOffscreenWorkersRunsReachTheProgram(t *testing.T) {
	var o OffscreenWorker
	if err := o.ScheduleWork(Work{ID: 1, Photos: true, Delay: time.Second}); err != nil {
		t.Fatal(err)
	}
	if err := o.ScheduleWork(Work{ID: 2, Every: time.Hour}); err != nil {
		t.Fatal(err)
	}
	if err := o.ScheduleWork(Work{ID: 3}); err == nil {
		t.Fatal("work that waits for nothing was scheduled")
	}
	if !o.RunWork(1, 77, 3) || o.RunWork(9, 0, 0) {
		t.Fatal("a run of the work scheduled didn't start, or one of no work did")
	}
	runs := make(chan WorkRun, 4)
	o.OnWork(func(r WorkRun) { runs <- r })
	r := <-runs
	if r.ID != 1 || r.Network != 77 || r.Changed != 3 || !o.WorkRunning(1) {
		t.Fatalf("the run came as %+v, running %v", r, o.WorkRunning(1))
	}
	r.Done(true)
	r.Done(false)
	if o.WorkRunning(1) || !slices.Equal(o.WorkFinished(), []WorkFinish{{1, true}}) {
		t.Fatalf("after Done, running %v, finished %v", o.WorkRunning(1), o.WorkFinished())
	}
	o.RunWork(2, 0, -1)
	r = <-runs
	o.StopWork(2)
	select {
	case <-r.Stopped:
	case <-time.After(time.Second):
		t.Fatal("the run stopped didn't close Stopped")
	}
	r.Done(false)
	if len(o.WorkFinished()) != 1 {
		t.Fatalf("a run the system stopped said it was done: %v", o.WorkFinished())
	}
	if len(o.ScheduledWork()) != 2 {
		t.Fatalf("after their runs %d works are scheduled", len(o.ScheduledWork()))
	}
	o.RunWork(1, 0, 1)
	r = <-runs
	_ = o.CancelWork(1)
	if s := o.ScheduledWork(); len(s) != 1 || s[0].ID != 2 {
		t.Fatalf("after a cancel %+v are scheduled", s)
	}
	select {
	case <-r.Stopped:
	case <-time.After(time.Second):
		t.Fatal("the cancel didn't stop the run under way")
	}
	r.Done(false)
	// A run started again while one is under way stops that one.
	o.RunWork(2, 0, 0)
	first := <-runs
	o.RunWork(2, 0, 0)
	second := <-runs
	select {
	case <-first.Stopped:
	case <-time.After(time.Second):
		t.Fatal("the run started again didn't stop the one before")
	}
	first.Done(false)
	second.Done(false)
	if f := o.WorkFinished(); len(f) != 2 || f[1] != (WorkFinish{2, false}) {
		t.Fatalf("finished %v", f)
	}
}

// Work scheduled again the same, as a program does each time it starts, leaves the run it was started for alone;
// changed, it stops that run, as Android does, and stays scheduled as changed.
func TestWorkScheduledAgainStopsItsRunOnlyWhereChanged(t *testing.T) {
	var o OffscreenWorker
	w := Work{ID: 1, Photos: true, Delay: time.Second, Network: WorkUnmetered}
	if err := o.ScheduleWork(w); err != nil {
		t.Fatal(err)
	}
	runs := make(chan WorkRun, 2)
	o.OnWork(func(r WorkRun) { runs <- r })
	o.RunWork(1, 0, 1)
	r := <-runs
	if err := o.ScheduleWork(w); err != nil {
		t.Fatal(err)
	}
	select {
	case <-r.Stopped:
		t.Fatal("the same work scheduled again stopped its run")
	default:
	}
	if !o.WorkRunning(1) {
		t.Fatal("the run is no longer under way")
	}
	w.Delay = 2 * time.Second
	if err := o.ScheduleWork(w); err != nil {
		t.Fatal(err)
	}
	select {
	case <-r.Stopped:
	case <-time.After(time.Second):
		t.Fatal("the work changed didn't stop its run")
	}
	r.Done(false)
	if s := o.ScheduledWork(); len(s) != 1 || s[0].Delay != 2*time.Second || len(o.WorkFinished()) != 0 {
		t.Fatalf("scheduled %+v, finished %v", s, o.WorkFinished())
	}
}

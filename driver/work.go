package driver

import (
	"errors"
	"fmt"
	"time"
)

// WorkNetwork is the network a [Work] waits for.
type WorkNetwork int

// The networks.
const (
	// WorkNoNetwork runs the work with or without one.
	WorkNoNetwork WorkNetwork = iota
	// WorkAnyNetwork waits for a network, metered or not.
	WorkAnyNetwork
	// WorkUnmetered waits for one the user pays nothing more for, as most Wi-Fi.
	WorkUnmetered
)

// The bounds of a [Work].
const (
	// MaxWorkID is the largest ID a Work may have.
	MaxWorkID = 1 << 20
	// MinWorkEvery is the least a periodic Work may wait between runs, and MinWorkFlex the least of its window, as
	// Android allows.
	MinWorkEvery = 15 * time.Minute
	MinWorkFlex  = 5 * time.Minute
)

// Work is a job the system runs the program for when what it waits for comes, as Android's JobScheduler does, with no
// window and with the program out of sight. It waits for photos or videos to change, or for its time to come round
// again; for a network and the battery, as it says; and the system may still hold it back, as to save the battery.
// A run reaches the program through [Worker.OnWork].
//
// Scheduling the same Work again changes nothing, so a program schedules its work each time it starts. Scheduling a
// changed one in its place stops a run of it under way and, for periodic work, starts its period anew.
type Work struct {
	// ID is the program's own number for it, 1 to MaxWorkID; scheduling one with the ID of another replaces it.
	ID int
	// Photos and Videos run it as the user's photos or videos change: as one is added, changed or deleted. Delay waits
	// that long after the last change, so that a burst of photos is one run, and MaxDelay runs it no later than that
	// after the first, however the changes go on; 0 leaves each to the system. Once a run ends, the work waits for the
	// next change.
	//
	// After the phone restarts, the work goes on waiting only on the Android releases that keep such work over a
	// restart, and with gunimapk's -permissions boot. Elsewhere it doesn't run for new photos until the user opens the
	// program or another of its Work runs: schedule a periodic Work too where photos taken after a restart must not
	// wait for that.
	Photos, Videos  bool
	Delay, MaxDelay time.Duration
	// Every runs it again and again, at most once in that time, MinWorkEvery or more, at any time in the last Flex of
	// it, MinWorkFlex or more, all of it where Flex is 0. It goes on after the phone restarts, for which gunimapk needs
	// -permissions boot. A Work waits for changes or runs every so often, not both.
	Every, Flex time.Duration
	// Network is the network it waits for, through a VPN or not. Local takes one that does not reach the internet too,
	// as a home's Wi-Fi with a server on it and no way out; it needs a Network.
	Network WorkNetwork
	Local   bool
	// BatteryNotLow waits for the battery not to be low, and Charging for the phone to charge.
	BatteryNotLow, Charging bool
}

// WorkRun is a run of a [Work]. The system gives a run about 10 minutes, and less where it holds the program to a
// smaller share, as one the user seldom opens. Runs of two Works may be under way at once.
type WorkRun struct {
	// ID is the Work's.
	ID int
	// Network is the system's handle of the network the run may use, as package driver/android's Network takes it,
	// and 0 where the Work waits for none or the system gave none.
	Network int64
	// Changed is how many photos and videos the system said changed, for work that waits for changes, and -1 where it
	// said too many to count or none in particular.
	Changed int
	// Stopped is closed as the system stops the run before it is done, as where the network went or its time is up:
	// the program ends its work at once. The system runs it again later, and Done does nothing after.
	Stopped <-chan struct{}
	// Done tells the system the run is over. again asks it to run the work again later, as after a failure; the system
	// waits longer each time. Work that waits for changes waits for the next either way. Only the first call counts.
	Done func(again bool)
}

// The errors of a [Worker].
var (
	// ErrNoWork is returned where the system runs no such work, as on a desktop or before Android 14.
	ErrNoWork = errors.New("driver: no work the system runs here")
	// ErrWorkRefused is returned where the system refused the work, as where it is not declared; see gunimapk's
	// -permissions work and boot.
	ErrWorkRefused = errors.New("driver: the system refused the work")
)

// A Worker is a [Driver] whose system runs the program for work that waits, as Android's JobScheduler does. OnWork has
// fn hear each run, on a goroutine of the driver's, the runs that came before the first OnWork too, one at a time.
type Worker interface {
	ScheduleWork(w Work) error
	CancelWork(id int) error
	OnWork(fn func(WorkRun))
}

// CheckWork returns an error that says what is wrong with w, or nil.
func CheckWork(w Work) error {
	content, every := w.Photos || w.Videos, w.Every > 0
	switch {
	case w.ID < 1 || w.ID > MaxWorkID:
		return fmt.Errorf("driver: work's ID %d is not between 1 and %d", w.ID, MaxWorkID)
	case content == every:
		return errors.New("driver: work waits for photos or videos to change, or runs every so often: one of the two")
	case w.Delay < 0 || w.MaxDelay < 0 || w.Flex < 0 || w.Every < 0:
		return errors.New("driver: work's times are below 0")
	case content && w.MaxDelay > 0 && w.MaxDelay < w.Delay:
		return errors.New("driver: work's MaxDelay is shorter than its Delay")
	case !content && (w.Delay > 0 || w.MaxDelay > 0):
		return errors.New("driver: work that runs every so often has no Delay or MaxDelay")
	case every && w.Every < MinWorkEvery:
		return fmt.Errorf("driver: work runs every %v, less than %v", w.Every, MinWorkEvery)
	case every && w.Flex > 0 && (w.Flex < MinWorkFlex || w.Flex > w.Every):
		return fmt.Errorf("driver: work's Flex %v is not between %v and its Every", w.Flex, MinWorkFlex)
	case content && w.Flex > 0:
		return errors.New("driver: work that waits for changes has no Flex")
	case w.Local && w.Network == WorkNoNetwork:
		return errors.New("driver: work on a local network needs a Network")
	case w.Network < WorkNoNetwork || w.Network > WorkUnmetered:
		return fmt.Errorf("driver: no such network %d", w.Network)
	}
	return nil
}

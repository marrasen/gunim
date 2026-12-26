package android

import (
	"errors"
	"fmt"
	"time"

	"github.com/marrasen/gunim/driver"
)

// What GunimWork.call answers, as GunimWork numbers it.
const (
	workOK      = 0
	workOld     = 1
	workRefused = 2
	workNoBoot  = 3
	workFailed  = 4
)

// The flags of a work, as GunimWorkSpec reads them.
const (
	workPhotos        = 1
	workVideos        = 2
	workAny           = 4
	workUnmetered     = 8
	workLocal         = 16
	workBatteryNotLow = 32
	workCharging      = 64
)

// workFlags returns w's flags.
func workFlags(w driver.Work) int32 {
	var f int32
	set := func(on bool, flag int32) {
		if on {
			f |= flag
		}
	}
	set(w.Photos, workPhotos)
	set(w.Videos, workVideos)
	set(w.Network == driver.WorkAnyNetwork, workAny)
	set(w.Network == driver.WorkUnmetered, workUnmetered)
	set(w.Local && w.Network != driver.WorkNoNetwork, workLocal)
	set(w.BatteryNotLow, workBatteryNotLow)
	set(w.Charging, workCharging)
	return f
}

// workTimes returns w's times in milliseconds, as GunimWork takes them: its delay, max delay, period and flex.
func workTimes(w driver.Work) (delay, maxDelay, every, flex int64) {
	ms := func(d time.Duration) int64 { return d.Milliseconds() }
	return ms(w.Delay), ms(w.MaxDelay), ms(w.Every), ms(w.Flex)
}

// workStatus returns the error of GunimWork's answer code, -1 where Java could not be called.
func workStatus(code int) error {
	switch code {
	case workOK:
		return nil
	case workOld:
		return fmt.Errorf("%w: Android 14 or later runs it", driver.ErrNoWork)
	case workRefused:
		return fmt.Errorf("%w: JobScheduler did not take it; gunimapk declares it for -permissions work", driver.ErrWorkRefused)
	case workNoBoot:
		return fmt.Errorf("%w: work that goes on after a restart needs gunimapk's -permissions boot", driver.ErrWorkRefused)
	case -1:
		return fmt.Errorf("%w: gunim's job service is not in the program", driver.ErrNoWork)
	default:
		return errors.New("android: the work failed")
	}
}

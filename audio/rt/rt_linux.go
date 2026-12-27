//go:build linux && !android

package rt

import (
	"context"
	"errors"
	"log"
	"maps"
	"os"
	"os/signal"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/godbus/dbus/v5"
	"golang.org/x/sys/unix"
)

const (
	// priority is the real-time priority an audio thread runs at: under
	// PipeWire's own thread, at RealtimeKit's limit of 20 by default, as
	// the thread that fills a ring must not keep the one that empties it
	// from running.
	priority = 10
	// rtTimeSoft and rtTimeHard limit how long, in microseconds, a thread
	// on RealtimeKit's real-time scheduling may run without blocking.
	// RealtimeKit asks for a limit, by default 200 ms at the most. The
	// system tells at the soft limit, and kills the program at the hard
	// one, so a thread that runs too long goes back to normal priority
	// before then.
	rtTimeSoft = 100_000
	rtTimeHard = 200_000
	// rtkitWait is how long a thread waits for RealtimeKit to answer.
	rtkitWait = 500 * time.Millisecond
)

// restAfterTrip is how long no thread is raised after the system said
// one ran too long: under such a load, raising them again would only
// bring it back.
const restAfterTrip = 30 * time.Second

// retryAfter is how long a thread RealtimeKit refused waits before it is
// asked for again. RealtimeKit refuses once it has had 25 requests from a user
// in 20 s, and as it reads the time of day, a clock set back an hour, as after
// a start with a wrong one, has it refuse for that hour.
const retryAfter = 30 * time.Second

var (
	// mu guards raised, refused, asking and tripped. No one holds it across a call to
	// RealtimeKit, as the guard must never wait on one.
	mu sync.Mutex
	// raised counts the Enters of each thread raised, by its ID, and
	// tripped is when the system last said one ran too long.
	raised = map[int]int{}
	// refused counts the Enters of each thread RealtimeKit refused, by its
	// ID, for retryRefused to ask for again.
	refused = map[int]int{}
	// asking counts the threads asked for again just now, which take a
	// place among the raised.
	asking  int
	tripped time.Time
	// kitMu guards viaKit, the system bus, once RealtimeKit has been
	// asked, and noKit, which says RealtimeKit isn't there, so no thread
	// waits for it again. A refusal or a late answer doesn't set it, as
	// RealtimeKit refuses for a while when asked too often, and answers
	// late under load.
	kitMu  sync.Mutex
	viaKit *dbus.Conn
	noKit  bool
	// kitAsk and kitAnswer reach the goroutine that asks RealtimeKit.
	kitAsk    = make(chan int)
	kitAnswer = make(chan bool)
	// retry wakes the goroutine that asks again for the threads refused.
	retry = make(chan struct{}, 1)
)

// init starts what lets go of real-time scheduling at the soft limit, and
// what asks RealtimeKit, and asks again. They start here, not as a thread first enters, as
// that thread may be a test's in a testing/synctest bubble: what the Go
// runtime or the bus starts for them would be taken into it, for good.
func init() {
	watchRTTime()
	go func() {
		for tid := range kitAsk {
			kitAnswer <- askKitNow(tid)
		}
	}()
	go func() {
		for range retry {
			for again := true; again; again = retryRefused(askKit) {
				time.Sleep(retryAfter)
			}
		}
	}()
}

// wasRefused says the last thread to ask for real-time scheduling was refused.
var wasRefused atomic.Bool

func wasNotGiven() bool { return wasRefused.Load() }

// raise asks for real-time scheduling for the calling thread, and
// returns what gives it up.
func raise() func() {
	tid := unix.Gettid()
	mu.Lock()
	if raised[tid] > 0 {
		raised[tid]++
		mu.Unlock()
		return func() { lower(tid) }
	}
	if refused[tid] > 0 {
		refused[tid]++
		mu.Unlock()
		return func() { lower(tid) }
	}
	// One processor stays free of real-time threads, so a song that keeps
	// them all busy leaves the window, the collector and the guard room.
	held := isFull() || resting()
	if !held {
		raised[tid] = 0 // held, so the count above stays true as it asks
	}
	mu.Unlock()
	if held {
		return func() {}
	}
	if !setFIFO(tid) && !askKit(tid) {
		kit := hasKit()
		mu.Lock()
		wasRefused.Store(true)
		delete(raised, tid)
		if kit {
			refused[tid] = 1
		}
		mu.Unlock()
		if !kit {
			return func() {}
		}
		select {
		case retry <- struct{}{}:
		default:
		}
		return func() { lower(tid) }
	}
	wasRefused.Store(false)
	mu.Lock()
	defer mu.Unlock()
	if resting() {
		// A thread ran too long as this one asked.
		delete(raised, tid)
		_ = setNormal(tid)
		return func() {}
	}
	raised[tid] = 1
	return func() { lower(tid) }
}

// retryRefused asks RealtimeKit, by ask, again for the threads it refused,
// and reports whether any still wait. It stops at the first refused anew, as
// the rest would be too.
func retryRefused(ask func(tid int) bool) bool {
	mu.Lock()
	defer mu.Unlock()
	for _, tid := range slices.Collect(maps.Keys(refused)) {
		if refused[tid] == 0 {
			continue // it left meanwhile
		}
		if isFull() || resting() {
			break
		}
		asking++ // its place among the raised, as it asks
		mu.Unlock()
		given := ask(tid)
		mu.Lock()
		asking--
		// RealtimeKit may have raised it after the wait for its answer ended.
		given = given || isRealTime(tid)
		_, entered := raised[tid]
		switch {
		case !given:
		case resting():
			// A thread ran too long meanwhile.
			_ = setNormal(tid)
			given = false
		case refused[tid] > 0:
			raised[tid] = refused[tid]
			delete(refused, tid)
		case !entered:
			// It left meanwhile.
			_ = setNormal(tid)
		}
		if !given {
			break
		}
		wasRefused.Store(len(refused) > 0)
	}
	return len(refused) > 0
}

// isFull reports whether as many threads are real-time, or asked for, as may
// be. mu is held.
func isFull() bool { return len(raised)+asking >= maxRaised(runtime.NumCPU()) }

// resting reports whether a thread ran too long just now. mu is held.
func resting() bool { return !tripped.IsZero() && time.Since(tripped) < restAfterTrip }

// isRealTime reports whether thread tid has real-time scheduling.
func isRealTime(tid int) bool {
	a, err := unix.SchedGetAttr(tid, 0)
	return err == nil && (a.Policy == unix.SCHED_FIFO || a.Policy == unix.SCHED_RR)
}

// maxRaised is how many threads may be real-time on cpus processors.
func maxRaised(cpus int) int { return cpus - 1 }

// lower ends one Enter of thread tid, and puts it back at normal
// priority after the last.
func lower(tid int) {
	mu.Lock()
	defer mu.Unlock()
	if refused[tid] > 0 {
		refused[tid]--
		if refused[tid] == 0 {
			delete(refused, tid)
			// A retry may have raised it just now.
			_ = setNormal(tid)
		}
		return
	}
	if raised[tid] == 0 {
		return
	}
	raised[tid]--
	if raised[tid] == 0 {
		delete(raised, tid)
		if err := setNormal(tid); err != nil {
			log.Printf("rt: thread %d stays at real-time priority: %v", tid, err)
		}
	}
}

// setFIFO has the system make thread tid real-time, as where the user's
// rtprio limit allows it.
func setFIFO(tid int) bool {
	return unix.SchedSetAttr(tid, &unix.SchedAttr{
		Size: unix.SizeofSchedAttr, Policy: unix.SCHED_FIFO, Priority: priority, Flags: unix.SCHED_FLAG_RESET_ON_FORK,
	}, 0) == nil
}

// setNormal puts thread tid back at normal priority, keeping its nice,
// as raising that needs privilege. A thread may always lower itself, but
// without privilege only with its reset-on-fork flag kept, which
// RealtimeKit sets.
func setNormal(tid int) error {
	attr := unix.SchedAttr{Size: unix.SizeofSchedAttr, Policy: unix.SCHED_NORMAL, Flags: unix.SCHED_FLAG_RESET_ON_FORK}
	// SchedGetAttr says a real-time thread's nice is 0, whatever it goes
	// back to: a program started by nice was then refused, stayed
	// real-time past the limit, and was killed. The system call gives 20
	// less the nice.
	if n, err := unix.Getpriority(unix.PRIO_PROCESS, tid); err == nil {
		attr.Nice = int32(20 - n)
	}
	return unix.SchedSetAttr(tid, &attr, 0)
}

// askKit asks RealtimeKit to make thread tid real-time.
func askKit(tid int) bool {
	kitMu.Lock()
	defer kitMu.Unlock()
	if noKit {
		return false
	}
	kitAsk <- tid
	return <-kitAnswer
}

// hasKit reports whether RealtimeKit may be asked.
func hasKit() bool {
	kitMu.Lock()
	defer kitMu.Unlock()
	return !noKit
}

// askKitNow is askKit's, on the goroutine that asks, with kitMu held.
func askKitNow(tid int) bool {
	if err := limitRTTime(); err != nil {
		noKit = true
		return false
	}
	if viaKit == nil {
		c, err := dbus.SystemBus()
		if err != nil {
			noKit = true
			return false
		}
		viaKit = c
	}
	ctx, cancel := context.WithTimeout(context.Background(), rtkitWait)
	defer cancel()
	call := viaKit.Object("org.freedesktop.RealtimeKit1", "/org/freedesktop/RealtimeKit1").
		CallWithContext(ctx, "org.freedesktop.RealtimeKit1.MakeThreadRealtime", 0, uint64(tid), uint32(priority))
	if call.Err != nil {
		var e dbus.Error
		if errors.As(call.Err, &e) && (e.Name == "org.freedesktop.DBus.Error.ServiceUnknown" || e.Name == "org.freedesktop.DBus.Error.NameHasNoOwner") {
			noKit = true
		}
		return false
	}
	return true
}

// limitRTTime sets the limit RealtimeKit asks for, unless a lower one
// is set.
func limitRTTime() error {
	var l unix.Rlimit
	if err := unix.Getrlimit(unix.RLIMIT_RTTIME, &l); err != nil {
		return err
	}
	if l.Max <= rtTimeHard && l.Cur <= rtTimeSoft {
		return nil
	}
	return unix.Setrlimit(unix.RLIMIT_RTTIME, &unix.Rlimit{Cur: min(l.Cur, rtTimeSoft), Max: min(l.Max, rtTimeHard)})
}

// watchRTTime hears the system say a thread has run too long without
// blocking, and puts every raised thread back at normal priority, so the
// system doesn't kill the program at the hard limit. Better late sound
// than lost work.
func watchRTTime() {
	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGXCPU)
	go func() {
		for range c {
			if n := lowerAll(); n > 0 {
				log.Printf("rt: an audio thread ran over %d ms without a pause: %d threads back at normal priority", rtTimeSoft/1000, n)
			}
		}
	}()
}

// lowerAll puts every raised thread back at normal priority, for now and
// until restAfterTrip has passed, and returns how many it put back. Their
// Enters end as they would. One the system refuses to put back still counts,
// for its last leave, or the next call, to try again.
func lowerAll() int {
	mu.Lock()
	defer mu.Unlock()
	tripped = time.Now()
	n := 0
	for tid := range raised {
		if err := setNormal(tid); err != nil {
			log.Printf("rt: thread %d stays at real-time priority: %v", tid, err)
			continue
		}
		delete(raised, tid)
		n++
	}
	// RealtimeKit may have raised one after the wait for its answer ended.
	for tid := range refused {
		_ = setNormal(tid)
	}
	return n
}

// doze sleeps a moment. Long enough to be sure of it: a timer of a
// nanosecond can fire before the thread has gone to sleep, which then
// doesn't, and only a thread that truly slept starts its run anew. A
// real-time thread's timer has no slack, so it is back within microseconds.
func doze() {
	ts := unix.Timespec{Nsec: 20_000}
	_ = unix.Nanosleep(&ts, nil)
}

// nap sleeps by the system's own call, with the thread keeping its P, so it
// wakes by the system's clock and not when Go's scheduler gets to it. A signal
// ends it at once, so it keeps nothing in Go waiting.
func nap(d time.Duration) {
	ts := unix.NsecToTimespec(d.Nanoseconds())
	_, _, _ = unix.RawSyscall(unix.SYS_NANOSLEEP, uintptr(unsafe.Pointer(&ts)), 0, 0)
}

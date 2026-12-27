//go:build linux && !android

package rt

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// rested clears what a test's lowering left, for the next to raise.
func rested(t *testing.T) {
	t.Helper()
	t.Cleanup(func() {
		mu.Lock()
		tripped = time.Time{}
		mu.Unlock()
	})
}

func policy(t *testing.T) uint32 {
	t.Helper()
	a, err := unix.SchedGetAttr(0, 0)
	if err != nil {
		t.Fatal(err)
	}
	return a.Policy
}

// enterOrSkip enters, or skips where this machine gives no real-time
// scheduling, as a build machine.
func enterOrSkip(t *testing.T) func() {
	t.Helper()
	leave := Enter()
	if policy(t) != unix.SCHED_FIFO && policy(t) != unix.SCHED_RR {
		leave()
		t.Skip("no real-time scheduling here")
	}
	return leave
}

func TestEnterMakesTheThreadRealTimeAndLeaveEndsIt(t *testing.T) {
	leave := enterOrSkip(t)
	leave()
	if p := policy(t); p != unix.SCHED_NORMAL {
		t.Errorf("after leaving the policy is %d", p)
	}
}

func TestNestedEntersStayRealTimeUntilTheLast(t *testing.T) {
	outer := enterOrSkip(t)
	inner := Enter()
	inner()
	if p := policy(t); p == unix.SCHED_NORMAL {
		t.Error("the inner leave ended the outer enter's real-time scheduling")
	}
	outer()
	if p := policy(t); p != unix.SCHED_NORMAL {
		t.Errorf("after the last leave the policy is %d", p)
	}
}

func TestLowerAllPutsEveryThreadBack(t *testing.T) {
	rested(t)
	leave := enterOrSkip(t)
	defer leave()
	if n := lowerAll(); n == 0 {
		t.Error("lowered no threads")
	}
	if p := policy(t); p != unix.SCHED_NORMAL {
		t.Errorf("after lowering the policy is %d", p)
	}
}

func TestAReraisedThreadCountsItsEntersAnew(t *testing.T) {
	rested(t)
	leave := enterOrSkip(t)
	lowerAll()
	// Its leave after lowering changes nothing, and does no harm.
	leave()
	if p := policy(t); p != unix.SCHED_NORMAL {
		t.Errorf("the policy is %d", p)
	}
}

func TestAThreadStaysAtNormalPriorityJustAfterATrip(t *testing.T) {
	rested(t)
	mu.Lock()
	tripped = time.Now()
	mu.Unlock()
	leave := Enter()
	defer leave()
	if p := policy(t); p != unix.SCHED_NORMAL {
		t.Errorf("the policy is %d", p)
	}
}

func TestOneProcessorStaysFreeOfRealTimeThreads(t *testing.T) {
	if n := maxRaised(4); n != 3 {
		t.Errorf("4 processors take %d", n)
	}
	rested(t)
	mu.Lock()
	for i := range maxRaised(runtime.NumCPU()) {
		raised[-1-i] = 1
	}
	mu.Unlock()
	defer func() {
		mu.Lock()
		for tid := range raised {
			if tid < 0 {
				delete(raised, tid)
			}
		}
		mu.Unlock()
	}()
	leave := Enter()
	defer leave()
	if p := policy(t); p != unix.SCHED_NORMAL {
		t.Errorf("the policy is %d", p)
	}
}

// lowest is the highest nice there is, which any thread may take.
const lowest = 19

func TestSetNormalKeepsTheNice(t *testing.T) {
	// A lower priority can't be raised again unprivileged, so this runs
	// on a thread of its own, which ends with the test.
	done := make(chan error, 1)
	go func() {
		runtime.LockOSThread() // never unlocked: the thread ends with it
		tid := unix.Gettid()
		if err := unix.Setpriority(unix.PRIO_PROCESS, tid, lowest); err != nil {
			done <- err
			return
		}
		if err := setNormal(tid); err != nil {
			done <- err
			return
		}
		a, err := unix.SchedGetAttr(0, 0)
		if err == nil && a.Nice != lowest {
			err = fmt.Errorf("it went to nice %d", a.Nice)
		}
		done <- err
	}()
	if err := <-done; err != nil {
		t.Errorf("at nice %d: %v", lowest, err)
	}
}

func TestARealTimeThreadGoesBackToItsOwnNice(t *testing.T) {
	type result struct {
		policy uint32
		nice   int32
		err    error
		skip   bool
	}
	done := make(chan result, 1)
	go func() {
		runtime.LockOSThread() // never unlocked: the thread ends with it
		var r result
		defer func() { done <- r }()
		tid := unix.Gettid()
		if r.err = unix.Setpriority(unix.PRIO_PROCESS, tid, lowest); r.err != nil {
			return
		}
		if !setFIFO(tid) && !askKit(tid) {
			r.skip = true
			return
		}
		if r.err = setNormal(tid); r.err != nil {
			return
		}
		a, err := unix.SchedGetAttr(0, 0)
		if err != nil {
			r.err = err
			return
		}
		r.policy, r.nice = a.Policy, a.Nice
	}()
	r := <-done
	switch {
	case r.skip:
		t.Skip("no real-time scheduling here")
	case r.err != nil:
		t.Fatal(r.err)
	case r.policy != unix.SCHED_NORMAL || r.nice != lowest:
		t.Errorf("it went back to policy %d at nice %d, want normal at %d", r.policy, r.nice, lowest)
	}
}

func TestBreathingKeepsASpinningThreadWithinTheLimit(t *testing.T) {
	leave := enterOrSkip(t)
	defer leave()
	rested(t)
	if !strings.Contains(os.Getenv("GODEBUG"), "asyncpreemptoff=1") {
		t.Skip("run with GODEBUG=asyncpreemptoff=1 for a spin that nothing else ends")
	}
	// No calls in the loop but Breathe, as a call could be preempted, and
	// that alone would end the thread's run. About 2 s, 25 ms at a time.
	sink := 0
	for range 80 {
		for i := range 50_000_000 {
			sink += i
		}
		Breathe()
	}
	spin = sink
	if p := policy(t); p == unix.SCHED_NORMAL {
		t.Error("the thread was lowered though it breathed")
	}
}

func TestSleepSleeps(t *testing.T) {
	leave := Enter()
	defer leave()
	t0 := time.Now()
	Sleep(2 * time.Millisecond)
	if d := time.Since(t0); d < time.Millisecond || d > time.Second {
		t.Errorf("it slept %v", d)
	}
}

func TestAThreadRefusedSaysSo(t *testing.T) {
	kitMu.Lock()
	noKit = true
	kitMu.Unlock()
	t.Cleanup(func() {
		kitMu.Lock()
		noKit = false
		kitMu.Unlock()
		wasRefused.Store(false)
	})
	leave := Enter()
	defer leave()
	if p := policy(t); p != unix.SCHED_NORMAL {
		t.Skip("the user's limits give real-time scheduling here")
	}
	if !Refused() {
		t.Error("it doesn't say it was refused")
	}
}

// refuse has the calling thread count as one RealtimeKit refused, entered n
// times, until the test ends.
func refuse(t *testing.T, n int) (tid int) {
	t.Helper()
	runtime.LockOSThread()
	tid = unix.Gettid()
	mu.Lock()
	refused[tid] = n
	mu.Unlock()
	wasRefused.Store(true)
	t.Cleanup(func() {
		mu.Lock()
		delete(refused, tid)
		delete(raised, tid)
		mu.Unlock()
		wasRefused.Store(false)
		runtime.UnlockOSThread()
	})
	return tid
}

func counts(tid int) (up, waiting int) {
	mu.Lock()
	defer mu.Unlock()
	return raised[tid], refused[tid]
}

func TestAThreadRefusedIsRaisedOnceAskedAgain(t *testing.T) {
	tid := refuse(t, 1)
	leave := Enter() // nested: it waits with the first
	if up, waiting := counts(tid); up != 0 || waiting != 2 {
		t.Fatalf("raised %d, waiting %d", up, waiting)
	}
	if !retryRefused(func(int) bool { return false }) {
		t.Error("refused again, it no longer waits")
	}
	if !Refused() {
		t.Error("refused again, it doesn't say so")
	}
	if retryRefused(func(int) bool { return true }) {
		t.Error("it still waits once raised")
	}
	if up, waiting := counts(tid); up != 2 || waiting != 0 {
		t.Errorf("raised %d, waiting %d", up, waiting)
	}
	if Refused() {
		t.Error("it says it is refused once raised")
	}
	leave()
	lower(tid)
	if up, waiting := counts(tid); up != 0 || waiting != 0 {
		t.Errorf("after leaving, raised %d, waiting %d", up, waiting)
	}
}

func TestAThreadThatLeavesAsItIsAskedForStaysNormal(t *testing.T) {
	tid := refuse(t, 1)
	if retryRefused(func(int) bool {
		lower(tid)
		_ = setFIFO(tid) // where the limits allow it, as RealtimeKit would
		return true
	}) {
		t.Error("it still waits after it left")
	}
	if up, waiting := counts(tid); up != 0 || waiting != 0 {
		t.Errorf("raised %d, waiting %d", up, waiting)
	}
	if p := policy(t); p != unix.SCHED_NORMAL {
		t.Errorf("the policy is %d", p)
	}
}

func TestAThreadAskedForAgainTakesAPlaceAsItAsks(t *testing.T) {
	refuse(t, 1)
	mu.Lock()
	for i := range maxRaised(runtime.NumCPU()) - 1 {
		raised[-10-i] = 1
	}
	mu.Unlock()
	defer func() {
		mu.Lock()
		for tid := range raised {
			if tid < 0 {
				delete(raised, tid)
			}
		}
		mu.Unlock()
	}()
	retryRefused(func(int) bool {
		mu.Lock()
		defer mu.Unlock()
		if !isFull() {
			t.Error("another thread could take its place")
		}
		return false
	})
	mu.Lock()
	defer mu.Unlock()
	if isFull() {
		t.Error("it holds its place once refused")
	}
}

func TestAThreadRaisedAfterTheAnswerWasDueCounts(t *testing.T) {
	tid := refuse(t, 1)
	raisedLate := false
	retryRefused(func(int) bool {
		raisedLate = setFIFO(tid)
		return false
	})
	if !raisedLate {
		t.Skip("the user's limits give no real-time scheduling here")
	}
	if up, waiting := counts(tid); up != 1 || waiting != 0 {
		t.Errorf("raised %d, waiting %d", up, waiting)
	}
	lower(tid)
	if p := policy(t); p != unix.SCHED_NORMAL {
		t.Errorf("after leaving the policy is %d", p)
	}
}

func TestOneRefusalEndsTheRoundOfAsking(t *testing.T) {
	refuse(t, 1)
	mu.Lock()
	refused[-1] = 1
	mu.Unlock()
	defer func() {
		mu.Lock()
		delete(refused, -1)
		mu.Unlock()
	}()
	asks := 0
	retryRefused(func(int) bool { asks++; return false })
	if asks != 1 {
		t.Errorf("it asked %d times", asks)
	}
}

func TestAThreadHeldBackOnPurposeIsNotRefused(t *testing.T) {
	rested(t)
	wasRefused.Store(false)
	mu.Lock()
	tripped = time.Now()
	mu.Unlock()
	leave := Enter()
	defer leave()
	if Refused() {
		t.Error("resting after a thread ran too long counts as refused")
	}
}

func TestLimitRTTimeIsWithinWhatRealtimeKitAsks(t *testing.T) {
	if err := limitRTTime(); err != nil {
		t.Fatal(err)
	}
	var l unix.Rlimit
	if err := unix.Getrlimit(unix.RLIMIT_RTTIME, &l); err != nil {
		t.Fatal(err)
	}
	if l.Cur > rtTimeSoft || l.Max > rtTimeHard {
		t.Errorf("the limit is %d, %d", l.Cur, l.Max)
	}
}

// A thread running past the soft limit must come back to normal priority
// before the hard one, where the system would kill the program. Plain Go
// doesn't reach it, as preempting a goroutine ends its thread's run, but
// code that can't be preempted does. Run with GODEBUG=asyncpreemptoff=1
// for the loop below to be such code.
func TestAThreadPastTheLimitLivesAtNormalPriority(t *testing.T) {
	rested(t)
	leave := enterOrSkip(t)
	defer leave()
	var l unix.Rlimit
	if err := unix.Getrlimit(unix.RLIMIT_RTTIME, &l); err != nil {
		t.Fatal(err)
	}
	if l.Max == unix.RLIM_INFINITY {
		t.Skip("this thread has no limit on its run")
	}
	if !strings.Contains(os.Getenv("GODEBUG"), "asyncpreemptoff=1") {
		// The system's word alone, as it would come.
		if err := unix.Kill(os.Getpid(), unix.SIGXCPU); err != nil {
			t.Fatal(err)
		}
	} else {
		sink := 0
		for i := range 4_000_000_000 {
			sink += i
		}
		spin = sink
	}
	end := time.Now().Add(time.Second)
	for policy(t) != unix.SCHED_NORMAL && time.Now().Before(end) {
		time.Sleep(time.Millisecond)
	}
	if p := policy(t); p != unix.SCHED_NORMAL {
		t.Errorf("after the limit the policy is %d", p)
	}
}

// spin keeps the loop above from being taken out.
var spin int

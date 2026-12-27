package android

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/marrasen/gunim/driver"
)

// The jobs GunimWork builds for work as Go sends it, on the JVM of the SDK's Java: work that waits for photos, videos
// or both, with its delays; periodic work, kept over a restart, with its window or the whole period; each network as
// JobScheduler takes it, an unmetered one or one that need not reach the internet as a request of its own; and the
// battery's conditions. Each comes back the same once kept. A restore schedules again the work kept that is neither
// pending nor running, periodic work too, as after a force stop, and tells those it can't read, going on past them;
// scheduling work again is left out only where the same is pending, so that a program that schedules its work as it
// starts doesn't stop the run it was started for. A job not gunim's is none of its work.
func TestTheJobsGunimWorkBuilds(t *testing.T) {
	bin := ""
	if jh := os.Getenv("JAVA_HOME"); jh != "" {
		bin = filepath.Join(jh, "bin")
	} else if javac, err := exec.LookPath("javac"); err == nil {
		bin = filepath.Dir(javac)
	} else {
		t.Skip(err)
	}
	classes := t.TempDir()
	javac := exec.CommandContext(t.Context(), filepath.Join(bin, "javac"), "--release", "11", "-encoding", "UTF-8",
		"-Xlint:all", "-Werror", "-d", classes, filepath.Join("java", "GunimWorkSpec.java"),
		filepath.Join("testdata", "GunimWorkRun.java"))
	if out, err := javac.CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, out)
	}
	works := []driver.Work{
		{ID: 1, Photos: true, Delay: 30 * time.Second, MaxDelay: 10 * time.Minute, Network: driver.WorkUnmetered, Local: true,
			BatteryNotLow: true},
		{ID: 2, Videos: true},
		{ID: 3, Photos: true, Videos: true, Network: driver.WorkAnyNetwork, Charging: true},
		{ID: 4, Every: time.Hour, Flex: 20 * time.Minute, Network: driver.WorkUnmetered},
		{ID: 5, Every: 6 * time.Hour, Network: driver.WorkAnyNetwork, Local: true, BatteryNotLow: true, Charging: true},
		{ID: driver.MaxWorkID, Photos: true, Network: driver.WorkAnyNetwork},
	}
	args := make([]string, 0, len(works)+3)
	for _, w := range works {
		if err := driver.CheckWork(w); err != nil {
			t.Fatalf("work %d: %v", w.ID, err)
		}
		d, m, e, f := workTimes(w)
		args = append(args, fmt.Sprintf("%d:%d:%d:%d:%d:%d", w.ID, workFlags(w), d, m, e, f))
	}
	// What Go never sends, Java refuses too.
	args = append(args, "0:1:0:0:0:0", "6:1:0:0:900000:0", "7:0:0:0:0:0")
	out, err := exec.CommandContext(t.Context(), filepath.Join(bin, "java"),
		append([]string{"-cp", classes, "gunim.android.GunimWorkRun"}, args...)...).Output()
	if err != nil {
		t.Fatalf("java: %v", err)
	}
	const base = 0x47000000
	want := []string{
		fmt.Sprintf("1:57:30000:600000:0:0: job %d content photos delay=30000 max=600000 persisted-where-allowed network=request +not-metered -internet -not-vpn battery-not-low", base+1),
		fmt.Sprintf("2:2:0:0:0:0: job %d content videos delay=0 max=0 persisted-where-allowed network=none", base+2),
		fmt.Sprintf("3:71:0:0:0:0: job %d content photos videos delay=0 max=0 persisted-where-allowed network=type-any charging", base+3),
		fmt.Sprintf("4:8:0:0:3600000:1200000: job %d every=3600000 flex=1200000 persisted network=type-unmetered", base+4),
		fmt.Sprintf("5:116:0:0:21600000:0: job %d every=21600000 flex=21600000 persisted network=request -internet -not-vpn battery-not-low charging", base+5),
		fmt.Sprintf("%d:5:0:0:0:0: job %d content photos delay=0 max=0 persisted-where-allowed network=type-any", driver.MaxWorkID, base+driver.MaxWorkID),
		"0:1:0:0:0:0: invalid",
		"6:1:0:0:900000:0: invalid",
		"7:0:0:0:0:0: invalid",
		fmt.Sprintf("restore 1 4 5 77 %d bad [garbled]", driver.MaxWorkID),
		"same ynnn",
		"not gunim's 0 0 0",
	}
	got := strings.Split(strings.TrimRight(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n"), "\n")
	for i := range max(len(got), len(want)) {
		var g, w string
		if i < len(got) {
			g = got[i]
		}
		if i < len(want) {
			w = want[i]
		}
		if g != w {
			t.Errorf("got  %s\nwant %s", g, w)
		}
	}
}

// Each of GunimWork's answers is its own error: before Android 14, or with no job service in the program, the system
// runs no work; JobScheduler refusing it, or periodic work without the permission to go on after a restart, is a
// refusal that says what to declare.
func TestGunimWorksAnswersAreErrors(t *testing.T) {
	cases := []struct {
		code int
		is   error
		says string
	}{
		{workOld, driver.ErrNoWork, "Android 14"},
		{-1, driver.ErrNoWork, "job service"},
		{workRefused, driver.ErrWorkRefused, "-permissions work"},
		{workNoBoot, driver.ErrWorkRefused, "-permissions boot"},
	}
	if err := workStatus(workOK); err != nil {
		t.Errorf("OK: %v", err)
	}
	for _, c := range cases {
		err := workStatus(c.code)
		if !errors.Is(err, c.is) || !strings.Contains(err.Error(), c.says) {
			t.Errorf("code %d: %v, want %v saying %q", c.code, err, c.is, c.says)
		}
	}
	err := workStatus(workFailed)
	if err == nil || errors.Is(err, driver.ErrNoWork) || errors.Is(err, driver.ErrWorkRefused) {
		t.Errorf("failed: %v", err)
	}
}

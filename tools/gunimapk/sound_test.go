package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marrasen/gunim/driver/android/java"
)

// javaBin returns the directory of the JDK's tools, as gunimapk finds
// it, or skips the test where there is none. GUNIMAPK_TEST=build fails
// it instead.
func javaBin(t *testing.T) string {
	t.Helper()
	if jh := os.Getenv("JAVA_HOME"); jh != "" {
		return filepath.Join(jh, "bin")
	}
	javac, err := exec.LookPath("javac")
	if err != nil {
		if os.Getenv("GUNIMAPK_TEST") == "build" {
			t.Fatal(err)
		}
		t.Skip(err)
	}
	return filepath.Dir(javac)
}

// TestTheMediaSessionsAudioFocus runs the Java that decides what the
// media session does with Android's audio focus and with the sound about
// to move to the speaker, on the JVM of the SDK's Java. A session whose
// sound plays on the phone holds the focus while it plays and pauses for
// other sounds; one whose sound plays elsewhere leaves the phone's audio
// alone. A loan of the focus, through which the service stays in the
// foreground, ends where it lapses, the user pauses, the sound would go to
// the speaker, the task is swiped away or another player takes the focus,
// and each of those, and a settle after the focus comes back, has the
// service apply again.
func TestTheMediaSessionsAudioFocus(t *testing.T) {
	bin := javaBin(t)
	dir := t.TempDir()
	src, err := java.Sources.ReadFile("GunimSound.java")
	if err != nil {
		t.Fatal(err)
	}
	sound := filepath.Join(dir, "GunimSound.java")
	if err := os.WriteFile(sound, src, 0o644); err != nil {
		t.Fatal(err)
	}
	classes := filepath.Join(dir, "classes")
	javac := exec.CommandContext(t.Context(), filepath.Join(bin, "javac"), "--release", "11", "-encoding", "UTF-8", "-Xlint:all", "-Werror",
		"-d", classes, sound, filepath.Join("testdata", "GunimSoundRun.java"))
	if out, err := javac.CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, out)
	}

	cases := []struct {
		name  string
		steps []string
		// want is what each step asked of Android, one line a step.
		want []string
	}{{
		name:  "here plays and pauses",
		steps: []string{"playing", "paused", "playing", "gone"},
		want:  []string{"playing: request listen", "paused: abandon unlisten", "playing: request listen", "gone: abandon unlisten"},
	}, {
		name:  "here gives way to another player",
		steps: []string{"playing", "lost", "paused", "playing"},
		want:  []string{"playing: request listen", "lost: abandon pause", "paused: unlisten", "playing: request listen"},
	}, {
		name:  "here pauses for a call and plays after it",
		steps: []string{"playing", "lend", "paused", "back", "playing", "settle"},
		want: []string{"playing: request listen", "lend: pause after:lapse=600s", "paused:",
			"back: play after:settle=10s cancel:lapse", "playing:", "settle: apply"},
	}, {
		name:  "here leaves the foreground where it does not play after a call",
		steps: []string{"playing", "lend", "paused", "back", "settle"},
		want: []string{"playing: request listen", "lend: pause after:lapse=600s", "paused:",
			"back: play after:settle=10s cancel:lapse", "settle: apply"},
	}, {
		name:  "here gives up a lent focus when it goes",
		steps: []string{"playing", "lend", "paused", "gone"},
		want:  []string{"playing: request listen", "lend: pause after:lapse=600s", "paused:", "gone: abandon cancel:lapse unlisten"},
	}, {
		name:  "here lends the focus until the loan lapses",
		steps: []string{"playing", "lending", "lend", "lending", "paused", "lending", "lapse", "lending", "back", "playing"},
		want: []string{"playing: request listen", "lending: no", "lend: pause after:lapse=600s", "lending: yes", "paused:",
			"lending: yes", "lapse: abandon unlisten apply", "lending: no", "back:", "playing: request listen"},
	}, {
		name:  "a loan given back is no loan to lapse",
		steps: []string{"playing", "lend", "paused", "back", "lending", "lapse"},
		want: []string{"playing: request listen", "lend: pause after:lapse=600s", "paused:",
			"back: play after:settle=10s cancel:lapse", "lending: no", "lapse:"},
	}, {
		name:  "another player taking the focus for good ends a loan",
		steps: []string{"playing", "lend", "paused", "lost", "back"},
		want: []string{"playing: request listen", "lend: pause after:lapse=600s", "paused:",
			"lost: abandon unlisten pause cancel:lapse apply", "back:"},
	}, {
		name:  "a pause during a call ends the loan",
		steps: []string{"playing", "lend", "paused", "pause", "back"},
		want: []string{"playing: request listen", "lend: pause after:lapse=600s", "paused:",
			"pause: abandon unlisten cancel:lapse apply", "back:"},
	}, {
		name:  "an unplug during a call ends the loan",
		steps: []string{"playing", "lend", "paused", "noisy", "back"},
		want: []string{"playing: request listen", "lend: pause after:lapse=600s", "paused:",
			"noisy: abandon unlisten cancel:lapse apply", "back:"},
	}, {
		name:  "swiping the task away during a call ends the loan",
		steps: []string{"playing", "lend", "paused", "swipe", "back"},
		want: []string{"playing: request listen", "lend: pause after:lapse=600s", "paused:",
			"swipe: abandon unlisten cancel:lapse apply", "back:"},
	}, {
		name:  "swiping the task away or pausing with no loan asks nothing more",
		steps: []string{"playing", "swipe", "pause"},
		want:  []string{"playing: request listen", "swipe:", "pause:"},
	}, {
		name:  "here pauses at an unplug",
		steps: []string{"playing", "noisy"},
		want:  []string{"playing: request listen", "noisy: pause"},
	}, {
		name:  "here stays paused while a call holds the focus",
		steps: []string{"refuse", "playing", "paused", "gone"},
		want:  []string{"refuse:", "playing: request pause listen", "paused: unlisten", "gone:"},
	}, {
		name:  "elsewhere leaves the phone's audio alone",
		steps: []string{"playing elsewhere", "noisy", "lend", "back", "lost", "paused elsewhere", "playing elsewhere", "gone"},
		want: []string{"playing elsewhere:", "noisy:", "lend:", "back:", "lost:", "paused elsewhere:",
			"playing elsewhere:", "gone:"},
	}, {
		name:  "moving elsewhere gives the focus back without a pause",
		steps: []string{"playing", "playing elsewhere", "noisy", "playing"},
		want:  []string{"playing: request listen", "playing elsewhere: abandon unlisten", "noisy:", "playing: request listen"},
	}, {
		name:  "moving elsewhere while lent gives the focus back",
		steps: []string{"playing", "lend", "paused", "paused elsewhere", "back"},
		want: []string{"playing: request listen", "lend: pause after:lapse=600s", "paused:",
			"paused elsewhere: abandon cancel:lapse unlisten", "back:"},
	}}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			run := exec.CommandContext(t.Context(), filepath.Join(bin, "java"), append([]string{"-cp", classes, "gunim.android.GunimSoundRun"}, c.steps...)...)
			out, err := run.CombinedOutput()
			if err != nil {
				t.Fatalf("java: %v\n%s", err, out)
			}
			// Java ends a line with the system's line separator: \r\n on Windows.
			got := strings.Split(strings.TrimRight(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n"), "\n")
			if strings.Join(got, "\n") != strings.Join(c.want, "\n") {
				t.Errorf("asked\n\t%s\nwant\n\t%s", strings.Join(got, "\n\t"), strings.Join(c.want, "\n\t"))
			}
		})
	}
}

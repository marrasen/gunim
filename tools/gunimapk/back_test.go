package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marrasen/gunim/driver/android/java"
)

// TestTheBackGestureOnTheJVM runs the Java that hands the back gesture to Go, on the JVM of the SDK's Java. A gesture
// tells Go where it starts, how far it goes, held between 0 and 1, and that it ends in a Back or is called off; a Back
// with no gesture, as before Android 14 or from the button, is a Back alone. A gesture the soft keyboard takes is
// called off for Go, and nothing after a gesture's end reaches Go.
func TestTheBackGestureOnTheJVM(t *testing.T) {
	bin := javaBin(t)
	dir := t.TempDir()
	src, err := java.Sources.ReadFile("GunimBack.java")
	if err != nil {
		t.Fatal(err)
	}
	back := filepath.Join(dir, "GunimBack.java")
	if err := os.WriteFile(back, src, 0o644); err != nil {
		t.Fatal(err)
	}
	classes := filepath.Join(dir, "classes")
	javac := exec.CommandContext(t.Context(), filepath.Join(bin, "javac"), "--release", "11", "-encoding", "UTF-8", "-Xlint:all",
		"-Werror", "-d", classes, back, filepath.Join("testdata", "GunimBackRun.java"))
	if out, err := javac.CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, out)
	}
	cases := []struct {
		name  string
		steps []string
		want  []string
	}{{
		name:  "a gesture let go goes back",
		steps: []string{"start:0.0:0", "move:0.25", "move:0.5", "invoke"},
		want:  []string{"start:0.0:0: started=0.0@1", "move:0.25: moved=0.25@1", "move:0.5: moved=0.5@1", "invoke: back"},
	}, {
		name:  "a gesture called off puts everything back",
		steps: []string{"start:0.0:1", "move:0.4", "cancel", "move:0.6", "cancel"},
		want:  []string{"start:0.0:1: started=0.0@2", "move:0.4: moved=0.4@2", "cancel: cancelled=0.0@2", "move:0.6:", "cancel:"},
	}, {
		name:  "a Back with no gesture, as before Android 14",
		steps: []string{"invoke", "invoke"},
		want:  []string{"invoke: back", "invoke: back"},
	}, {
		name:  "progress past the ends is held to them",
		steps: []string{"start:-0.5:2", "move:1.5", "invoke"},
		want:  []string{"start:-0.5:2: started=0.0@0", "move:1.5: moved=1.0@0", "invoke: back"},
	}, {
		name:  "a gesture that closes the keyboard is called off for Go",
		steps: []string{"keyboard", "start:0.0:0", "move:0.7", "invoke", "invoke"},
		want: []string{"keyboard:", "start:0.0:0: started=0.0@1", "move:0.7: moved=0.7@1", "invoke: closed cancelled=0.0@1",
			"invoke: back"},
	}, {
		name:  "a gesture started again calls the one before off",
		steps: []string{"start:0.0:0", "move:0.3", "start:0.0:1", "invoke"},
		want: []string{"start:0.0:0: started=0.0@1", "move:0.3: moved=0.3@1",
			"start:0.0:1: cancelled=0.0@1 started=0.0@2", "invoke: back"},
	}}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			run := exec.CommandContext(t.Context(), filepath.Join(bin, "java"),
				append([]string{"-cp", classes, "gunim.android.GunimBackRun"}, c.steps...)...)
			out, err := run.CombinedOutput()
			if err != nil {
				t.Fatalf("java: %v\n%s", err, out)
			}
			got := strings.Split(strings.TrimRight(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n"), "\n")
			if strings.Join(got, "\n") != strings.Join(c.want, "\n") {
				t.Errorf("asked\n\t%s\nwant\n\t%s", strings.Join(got, "\n\t"), strings.Join(c.want, "\n\t"))
			}
		})
	}
}

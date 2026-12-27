package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marrasen/gunim/driver/android/java"
)

// TestThePermissionsAskedOnTheJVM runs the Java that names the permissions behind each of driver.Permission's and
// works out how much of one is granted, on the JVM of the SDK's Java. Photos ask for images, videos and the photos
// picked on Android 14 and later, images and videos on 13, and storage before; they are all where images are granted,
// videos alone not, limited where only the photos picked are, and none otherwise. A photo's place asks for its own permission
// from Android 10, and is granted before. Videos ask for videos and those picked on Android 14 and later, videos on 13,
// and storage before; they are all where videos are granted, images alone not, limited where only those picked are,
// and none otherwise. A prompt for several asks for each name once.
func TestThePermissionsAskedOnTheJVM(t *testing.T) {
	bin := javaBin(t)
	dir := t.TempDir()
	src, err := java.Sources.ReadFile("GunimAccess.java")
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "GunimAccess.java")
	if err := os.WriteFile(file, src, 0o644); err != nil {
		t.Fatal(err)
	}
	classes := filepath.Join(dir, "classes")
	javac := exec.CommandContext(t.Context(), filepath.Join(bin, "javac"), "--release", "11", "-encoding", "UTF-8", "-Xlint:all",
		"-Werror", "-d", classes, file, filepath.Join("testdata", "GunimAccessRun.java"))
	if out, err := javac.CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, out)
	}
	const (
		photos   = "32"  // 1<<5
		location = "64"  // 1<<6
		both     = "96"  // photos and their places
		music    = "2"   // 1<<1
		musicPh  = "34"  // music and photos
		videos   = "128" // 1<<7
		vidPh    = "160" // photos and videos
	)
	steps := []string{
		"36:" + photos + ":",
		"36:" + photos + ":READ_MEDIA_IMAGES+READ_MEDIA_VIDEO+READ_MEDIA_VISUAL_USER_SELECTED",
		"34:" + photos + ":READ_MEDIA_VISUAL_USER_SELECTED",
		"34:" + photos + ":READ_MEDIA_VIDEO",
		"33:" + photos + ":READ_MEDIA_VISUAL_USER_SELECTED",
		"33:" + photos + ":READ_MEDIA_IMAGES",
		"32:" + photos + ":READ_EXTERNAL_STORAGE",
		"26:" + photos + ":",
		"37:" + both + ":READ_MEDIA_VISUAL_USER_SELECTED+ACCESS_MEDIA_LOCATION",
		"28:" + location + ":",
		"29:" + location + ":",
		"32:" + musicPh + ":READ_EXTERNAL_STORAGE",
		"33:" + music + ":READ_MEDIA_AUDIO",
		"37:" + videos + ":",
		"34:" + videos + ":READ_MEDIA_IMAGES",
		"34:" + videos + ":READ_MEDIA_VISUAL_USER_SELECTED",
		"36:" + videos + ":READ_MEDIA_VIDEO",
		"34:" + vidPh + ":READ_MEDIA_IMAGES",
		"34:" + vidPh + ":READ_MEDIA_VISUAL_USER_SELECTED",
		"33:" + videos + ":READ_MEDIA_VISUAL_USER_SELECTED",
		"33:" + videos + ":READ_MEDIA_VIDEO",
		"33:" + vidPh + ":READ_MEDIA_IMAGES",
		"32:" + vidPh + ":READ_EXTERNAL_STORAGE",
		"28:" + videos + ":READ_EXTERNAL_STORAGE",
		"28:" + videos + ":",
		"33:" + photos + ":READ_MEDIA_VIDEO",
		"33:" + photos + ":READ_MEDIA_IMAGES+READ_MEDIA_VIDEO",
		"34:" + photos + ":READ_MEDIA_VIDEO+READ_MEDIA_VISUAL_USER_SELECTED",
		"34:" + vidPh + ":READ_MEDIA_VIDEO",
		"37:" + vidPh + ":READ_MEDIA_IMAGES+READ_MEDIA_VIDEO",
	}
	want := []string{
		"36:32:: READ_MEDIA_IMAGES READ_MEDIA_VIDEO READ_MEDIA_VISUAL_USER_SELECTED = 0",
		"36:32:READ_MEDIA_IMAGES+READ_MEDIA_VIDEO+READ_MEDIA_VISUAL_USER_SELECTED: READ_MEDIA_IMAGES READ_MEDIA_VIDEO READ_MEDIA_VISUAL_USER_SELECTED = 2",
		"34:32:READ_MEDIA_VISUAL_USER_SELECTED: READ_MEDIA_IMAGES READ_MEDIA_VIDEO READ_MEDIA_VISUAL_USER_SELECTED = 1",
		"34:32:READ_MEDIA_VIDEO: READ_MEDIA_IMAGES READ_MEDIA_VIDEO READ_MEDIA_VISUAL_USER_SELECTED = 0",
		"33:32:READ_MEDIA_VISUAL_USER_SELECTED: READ_MEDIA_IMAGES READ_MEDIA_VIDEO = 0",
		"33:32:READ_MEDIA_IMAGES: READ_MEDIA_IMAGES READ_MEDIA_VIDEO = 2",
		"32:32:READ_EXTERNAL_STORAGE: READ_EXTERNAL_STORAGE = 2",
		"26:32:: READ_EXTERNAL_STORAGE = 0",
		"37:96:READ_MEDIA_VISUAL_USER_SELECTED+ACCESS_MEDIA_LOCATION: READ_MEDIA_IMAGES READ_MEDIA_VIDEO READ_MEDIA_VISUAL_USER_SELECTED ACCESS_MEDIA_LOCATION = 1 2",
		"28:64:: = 2",
		"29:64:: ACCESS_MEDIA_LOCATION = 0",
		"32:34:READ_EXTERNAL_STORAGE: READ_EXTERNAL_STORAGE = 2 2",
		"33:2:READ_MEDIA_AUDIO: READ_MEDIA_AUDIO = 2",
		"37:128:: READ_MEDIA_VIDEO READ_MEDIA_VISUAL_USER_SELECTED = 0",
		"34:128:READ_MEDIA_IMAGES: READ_MEDIA_VIDEO READ_MEDIA_VISUAL_USER_SELECTED = 0",
		"34:128:READ_MEDIA_VISUAL_USER_SELECTED: READ_MEDIA_VIDEO READ_MEDIA_VISUAL_USER_SELECTED = 1",
		"36:128:READ_MEDIA_VIDEO: READ_MEDIA_VIDEO READ_MEDIA_VISUAL_USER_SELECTED = 2",
		"34:160:READ_MEDIA_IMAGES: READ_MEDIA_IMAGES READ_MEDIA_VIDEO READ_MEDIA_VISUAL_USER_SELECTED = 2 0",
		"34:160:READ_MEDIA_VISUAL_USER_SELECTED: READ_MEDIA_IMAGES READ_MEDIA_VIDEO READ_MEDIA_VISUAL_USER_SELECTED = 1 1",
		"33:128:READ_MEDIA_VISUAL_USER_SELECTED: READ_MEDIA_VIDEO = 0",
		"33:128:READ_MEDIA_VIDEO: READ_MEDIA_VIDEO = 2",
		"33:160:READ_MEDIA_IMAGES: READ_MEDIA_IMAGES READ_MEDIA_VIDEO = 2 0",
		"32:160:READ_EXTERNAL_STORAGE: READ_EXTERNAL_STORAGE = 2 2",
		"28:128:READ_EXTERNAL_STORAGE: READ_EXTERNAL_STORAGE = 2",
		"28:128:: READ_EXTERNAL_STORAGE = 0",
		"33:32:READ_MEDIA_VIDEO: READ_MEDIA_IMAGES READ_MEDIA_VIDEO = 0",
		"33:32:READ_MEDIA_IMAGES+READ_MEDIA_VIDEO: READ_MEDIA_IMAGES READ_MEDIA_VIDEO = 2",
		"34:32:READ_MEDIA_VIDEO+READ_MEDIA_VISUAL_USER_SELECTED: READ_MEDIA_IMAGES READ_MEDIA_VIDEO READ_MEDIA_VISUAL_USER_SELECTED = 1",
		"34:160:READ_MEDIA_VIDEO: READ_MEDIA_IMAGES READ_MEDIA_VIDEO READ_MEDIA_VISUAL_USER_SELECTED = 0 2",
		"37:160:READ_MEDIA_IMAGES+READ_MEDIA_VIDEO: READ_MEDIA_IMAGES READ_MEDIA_VIDEO READ_MEDIA_VISUAL_USER_SELECTED = 2 2",
	}
	run := exec.CommandContext(t.Context(), filepath.Join(bin, "java"),
		append([]string{"-cp", classes, "gunim.android.GunimAccessRun"}, steps...)...)
	out, err := run.CombinedOutput()
	if err != nil {
		t.Fatalf("java: %v\n%s", err, out)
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

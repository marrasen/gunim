package main

import (
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// With -ground, the activity takes the start theme, which follows the phone's light or dark look on the program's own
// ground, so Android's start window shows that ground and not black; without it, the activity keeps Android's dark
// theme.
func TestAGroundGivesTheStartWindowItsColour(t *testing.T) {
	plain := manifestFor(options{id: "org.gunim.calc", name: "Calculator"})
	if !strings.Contains(plain, `android:theme="@android:style/Theme.DeviceDefault.NoActionBar"`) {
		t.Fatalf("without -ground the activity changed its theme:\n%s", plain)
	}
	ground, err := parseGround("#fafaf7, #15171c")
	if err != nil {
		t.Fatal(err)
	}
	m := manifestFor(options{id: "org.gunim.calc", name: "Calculator", ground: ground})
	if !strings.Contains(m, `android:theme="@style/GunimStart"`) {
		t.Fatalf("with -ground the activity has no start theme:\n%s", m)
	}
	res := t.TempDir()
	if err := writeStart(res, ground); err != nil {
		t.Fatal(err)
	}
	day, err := os.ReadFile(filepath.Join(res, "values", "gunim_start.xml"))
	if err != nil {
		t.Fatal(err)
	}
	night, err := os.ReadFile(filepath.Join(res, "values-night", "gunim_start.xml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`<color name="gunim_ground">#fafaf7</color>`, `<style name="GunimStart" parent="@android:style/Theme.DeviceDefault.DayNight">`,
		`<item name="android:windowBackground">@color/gunim_ground</item>`, `<item name="android:windowNoTitle">true</item>`} {
		if !strings.Contains(string(day), want) {
			t.Errorf("the light look's values lack %s:\n%s", want, day)
		}
	}
	if !strings.Contains(string(night), `<color name="gunim_ground">#15171c</color>`) || strings.Contains(string(night), "<style") {
		t.Errorf("the dark look's values should give its colour alone:\n%s", night)
	}
}

func TestGroundReadsTwoColours(t *testing.T) {
	if g, err := parseGround(""); g != nil || err != nil {
		t.Fatalf("no -ground gives %v, %v", g, err)
	}
	g, err := parseGround("#ffffff,#000000")
	if err != nil || len(g) != 2 || g[0] != (color.NRGBA{255, 255, 255, 255}) || g[1] != (color.NRGBA{0, 0, 0, 255}) {
		t.Fatalf("two colours give %v, %v", g, err)
	}
	for _, bad := range []string{"#ffffff", "#ffffff,#000000,#123456", "white,black", "#fff,#000"} {
		if _, err := parseGround(bad); err == nil {
			t.Errorf("-ground %q was taken", bad)
		}
	}
}

package main

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"strings"
)

// startTheme names the activity's theme where -ground gives the program's ground: Android's own theme that follows the
// phone's light or dark look, with no title bar, on the ground of that look. Android's start window shows that ground,
// and the launcher's icon on it, until the activity draws, which it does once the program's first frame lights the
// screen, so the program starts on its own colour and never on black.
const startTheme = "GunimStart"

// activityTheme is the activity's theme: startTheme where o gives a ground, and Android's dark theme with no title bar
// otherwise.
func activityTheme(o options) string {
	if o.ground != nil {
		return "@style/" + startTheme
	}
	return "@android:style/Theme.DeviceDefault.NoActionBar"
}

// parseGround reads -ground: two colours, the light look's and the dark one's, or none for "".
func parseGround(s string) ([]color.NRGBA, error) {
	if s == "" {
		return nil, nil
	}
	parts := strings.Split(s, ",")
	if len(parts) != 2 {
		return nil, fmt.Errorf("-ground %q: give two colours, the light look's and the dark one's, as #ffffff,#121212", s)
	}
	out := make([]color.NRGBA, 2)
	for i, p := range parts {
		c, err := parseColour(strings.TrimSpace(p))
		if err != nil {
			return nil, fmt.Errorf("-ground: %w", err)
		}
		out[i] = c
	}
	return out, nil
}

// writeStart writes the start window's theme into res, the resources directory: the theme, and the ground's colour for
// the light look, and in values-night for the dark one. Android takes a start window's ground from the theme's window
// background where that is one colour.
func writeStart(res string, ground []color.NRGBA) error {
	for i, dir := range []string{"values", "values-night"} {
		at := filepath.Join(res, dir)
		if err := os.MkdirAll(at, 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(at, "gunim_start.xml"), []byte(startXML(ground[i], i == 0)), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// startXML is a values file of the ground's colour c, and, with theme, the theme that lays it under the window.
func startXML(c color.NRGBA, theme bool) string {
	var b strings.Builder
	b.WriteString("<?xml version=\"1.0\" encoding=\"utf-8\"?>\n<resources>\n")
	fmt.Fprintf(&b, "\t<color name=\"gunim_ground\">%s</color>\n", hexColour(c))
	if theme {
		b.WriteString(`	<style name="` + startTheme + `" parent="@android:style/Theme.DeviceDefault.DayNight">
		<item name="android:windowActionBar">false</item>
		<item name="android:windowNoTitle">true</item>
		<item name="android:windowBackground">@color/gunim_ground</item>
	</style>
`)
	}
	b.WriteString("</resources>\n")
	return b.String()
}

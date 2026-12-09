package text

import (
	"errors"
	"sync"

	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/fontscan"
	"github.com/go-text/typesetting/language"
)

// The fonts installed on the system, as a last fallback. They are found
// on first need: the first character no face covers starts a scan. The
// first scan on a machine reads every font file, and caches an index on
// disk that makes later ones fast. All of it runs with mu held.
var (
	systemOn    = true
	systemTried bool
	system      *fontscan.FontMap
)

// warmLoads are the faces [WarmLater] was given, in order. warmMu guards them.
var (
	warmMu    sync.Mutex
	warmLoads []func() *Face
)

// WarmLater has a browser parse built-in faces after the first frame, one at a time with its frames running between,
// rather than in the frame that first draws with one, which a browser's one thread takes tens of milliseconds over. A
// widget gives it the faces it draws with by default, as a terminal grid does, so only a program with that widget
// carries their files. A face given after the warming has run is parsed when it is first used, as it is everywhere
// outside a browser.
func WarmLater(loads ...func() *Face) {
	warmMu.Lock()
	warmLoads = append(warmLoads, loads...)
	warmMu.Unlock()
}

// warmLoad returns the i'th face given to [WarmLater], and false past the last.
func warmLoad(i int) (func() *Face, bool) {
	warmMu.Lock()
	defer warmMu.Unlock()
	if i >= len(warmLoads) {
		return nil, false
	}
	return warmLoads[i], true
}

// UseSystemFonts turns the system fallback on or off. It is on to start
// with: a character that neither a face nor its fallbacks cover comes
// from a font installed on the system, so text in any script shows
// where a font for it is installed. A browser shows a program no fonts, and
// draws the character itself there.
func UseSystemFonts(on bool) {
	mu.Lock()
	defer mu.Unlock()
	if systemOn != on {
		systemOn = on
		generation.Add(1)
		cellGeneration.Add(1)
	}
}

// LoadSystemFonts finds the system's fonts now, rather than when a
// character first needs one. The first scan on a machine can take a
// second or more; an application that shows text in many scripts can
// call it from a goroutine at startup, so no frame waits on the scan.
//
// In a browser it has the browser find the fonts it draws Chinese and emoji
// with, which is as slow the first time.
func LoadSystemFonts() error {
	if platformWarm() {
		return nil
	}
	mu.Lock()
	defer mu.Unlock()
	if loadSystem() == nil {
		return errors.New("text: no system fonts found")
	}
	return nil
}

// loadSystem returns the system's fonts, scanning for them on the first
// call. It returns nil when they are turned off or none were found. It
// runs with mu held.
func loadSystem() *fontscan.FontMap {
	if !systemOn {
		return nil
	}
	if !systemTried {
		systemTried = true
		fm := fontscan.NewFontMap(quiet{})
		if err := fm.UseSystemFonts(fontCacheDir()); err == nil {
			fm.SetQuery(fontscan.Query{Families: []string{"sans-serif"}})
			system = fm
		}
	}
	return system
}

// systemFace returns an installed font that covers r, or nil. It runs
// with mu held.
func systemFace(r rune) *font.Face {
	fm := loadSystem()
	if fm == nil {
		return platformFace(r)
	}
	fm.SetScript(language.LookupScript(r))
	ff := fm.ResolveFace(r)
	if ff == nil {
		return nil
	}
	// The font map answers with some font even when none covers r.
	if _, ok := ff.NominalGlyph(r); !ok {
		return nil
	}
	faceOf(ff).system = true
	return ff
}

// systemEmoji returns the system's emoji font when it covers r, or nil. It runs with mu held.
func systemEmoji(r rune) *font.Face {
	fm := loadSystem()
	if fm == nil {
		return nil
	}
	fm.SetQuery(fontscan.Query{Families: []string{"emoji"}})
	ff := fm.ResolveFace(r)
	fm.SetQuery(fontscan.Query{Families: []string{"sans-serif"}})
	if ff == nil {
		return nil
	}
	if _, ok := ff.NominalGlyph(r); !ok {
		return nil
	}
	faceOf(ff).system = true
	return ff
}

// isEmoji reports whether r is a pictograph that shows best in an emoji font: faces, hands, objects, flags, and
// the symbols of the Miscellaneous Symbols and Dingbats blocks. Letters and marks such as the copyright sign stay
// text.
func isEmoji(r rune) bool {
	switch {
	case r >= 0x1F000 && r <= 0x1FAFF, r >= 0x2600 && r <= 0x27BF:
		return true
	case r == 0x231A, r == 0x231B, r >= 0x23E9 && r <= 0x23FA, r == 0x2B1B, r == 0x2B1C, r == 0x2B50, r == 0x2B55:
		return true
	}
	return false
}

// joinsEmoji reports whether r joins the emoji before it into one: the zero width joiner, a variation selector,
// a skin tone, or a tag of a subdivision flag.
func joinsEmoji(r rune) bool {
	return r == 0x200D || r >= 0xFE00 && r <= 0xFE0F || r >= 0x1F3FB && r <= 0x1F3FF || r >= 0xE0020 && r <= 0xE007F
}

// quiet drops the font scanner's log, which reports every font it
// passes over.
type quiet struct{}

// Printf implements [fontscan.Logger] by dropping the message.
func (quiet) Printf(string, ...any) {}

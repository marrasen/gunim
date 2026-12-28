//go:build android

package android

/*
#cgo LDFLAGS: -landroid -lEGL -llog
#include <stdlib.h>
#include "glue.h"
*/
import "C"

import (
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf16"
	"unsafe"

	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/driver/internal/compass"
	"github.com/marrasen/gunim/driver/internal/filecopy"
	"github.com/marrasen/gunim/input"
)

// The functions Java calls, through glue.c, on its UI thread. Each
// hands its news to the driver and returns quickly, as the UI thread
// has a frame of its own to keep.

//export goStart
func goStart(zone *C.uint16_t, n C.int, quiet C.uchar) {
	theDriver.start(goString(zone, n), quiet != 0)
}

//export goSurfaceChanged
func goSurfaceChanged(w *C.ANativeWindow, width, height C.int) {
	theDriver.surfaceChanged(w, int(width), int(height))
}

//export goSurfaceDestroyed
func goSurfaceDestroyed(w *C.ANativeWindow) { theDriver.surfaceDestroyed(w) }

//export goMetrics
func goMetrics(density, rate C.float) { theDriver.metrics(float32(density), float64(rate)) }

// goTouch hands on the finger that drives the pointer, at its own time:
// age is how long ago, in nanoseconds, the finger was there. A finger's
// speed as it lifts goes by those times, not by when each move reached
// Go.
//
//export goTouch
func goTouch(action, id C.int, x, y C.float, age C.longlong) C.int {
	if theDriver.touch(int(action), int(id), float32(x), float32(y), time.Now().Add(-time.Duration(max(age, 0)))) {
		return 1
	}
	return 0
}

// goFinger hands on a finger of its own at its own time: age is how long
// ago, in nanoseconds, the finger was there.
//
//export goFinger
func goFinger(action, id C.int, x, y C.float, age C.longlong) {
	theDriver.finger(int(action), int(id), float32(x), float32(y), time.Now().Add(-time.Duration(max(age, 0))))
}

//export goPinch
func goPinch(action C.int, x0, y0, x1, y1 C.float) {
	theDriver.pinch(int(action), float32(x0), float32(y0), float32(x1), float32(y1), time.Now())
}

//export goKey
func goKey(down C.uchar, code, meta, ch, repeat C.int) {
	theDriver.key(down != 0, int(code), int(meta), rune(ch), repeat > 0)
}

//export goKeyboard
func goKeyboard(px C.int) { theDriver.keyboardCovers(int(px)) }

//export goInsets
func goInsets(top, right, bottom, left C.int) {
	theDriver.insets(int(top), int(right), int(bottom), int(left))
}

//export goShown
func goShown(shown C.uchar) { theDriver.shown(shown != 0) }

//export goFocus
func goFocus(focused C.uchar) { theDriver.windowFocus(focused != 0) }

//export goEdit
func goEdit(with *C.uint16_t, n, r0, r1, s0, s1, c0, c1 C.int, seq C.longlong) {
	theDriver.edit(input.TextEdit{
		Replace:   [2]int{int(r0), int(r1)},
		With:      goString(with, n),
		Selection: [2]int{int(s0), int(s1)},
		Composing: [2]int{int(c0), int(c1)},
		Seq:       uint64(seq),
		Time:      time.Now(),
	})
}

//export goText
func goText(s *C.uint16_t, n C.int) {
	theDriver.typed(input.TextInput{Text: goString(s, n), Time: time.Now()})
}

//export goComposing
func goComposing(s *C.uint16_t, n, selA, selB C.int) {
	theDriver.typed(input.Composing{Text: goString(s, n), Selected: [2]int{int(selA), int(selB)}})
}

// goString turns n UTF-16 units from Java into a Go string.
func goString(s *C.uint16_t, n C.int) string {
	if n <= 0 {
		return ""
	}
	return string(utf16.Decode(unsafe.Slice((*uint16)(unsafe.Pointer(s)), int(n))))
}

// The calls into Java, from any thread.

func showKeyboard(show bool) {
	v := 0
	if show {
		v = 1
	}
	C.gunim_show_keyboard(C.int(v))
}

// sendCaret tells Java where the text caret is on the surface, in
// device pixels.
func sendCaret(x0, y0, x1, y1 int) {
	C.gunim_caret(C.int(x0), C.int(y0), C.int(x1), C.int(y1))
}

// sendTextState hands Java the focused text: the text in UTF-16, and
// where the selection and the composition fall in it, in UTF-16 units.
func sendTextState(s *input.TextState, seq uint64) {
	if s == nil {
		C.gunim_clear_text_state()
		return
	}
	u := utf16.Encode([]rune(s.Text))
	at := func(b int) C.int { return C.int(utf16Len(s.Text[:max(0, min(b-s.Start, len(s.Text)))])) }
	var p *C.uint16_t
	if len(u) > 0 {
		p = (*C.uint16_t)(unsafe.Pointer(&u[0]))
	}
	C.gunim_text_state(p, C.int(len(u)), C.int(s.Start),
		at(s.Selection[0]), at(s.Selection[1]), at(s.Composing[0]), at(s.Composing[1]),
		cBool(s.Multiline), cBool(s.Secret), cBool(s.Raw), cBool(s.Next), cBool(s.Search), C.longlong(seq))
}

func cBool(b bool) C.int {
	if b {
		return 1
	}
	return 0
}

// utf16Len returns how many UTF-16 units s takes.
func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}

func clipboard() string {
	var n C.int
	p := C.gunim_get_clipboard(&n)
	if p == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(p))
	return goString(p, n)
}

func setClipboard(s string) {
	u := utf16.Encode([]rune(s))
	var p *C.uint16_t
	if len(u) > 0 {
		p = (*C.uint16_t)(unsafe.Pointer(&u[0]))
	}
	C.gunim_set_clipboard(p, C.int(len(u)))
}

// finish has the activity finish, as the program is done with its
// windows, and ended says that main has returned.
func finish() { C.gunim_finish() }
func ended()  { C.gunim_ended() }

// utf16Of returns s as UTF-16, and a pointer to it for C, nil when empty.
func utf16Of(s string) ([]uint16, *C.uint16_t) {
	u := utf16.Encode([]rune(s))
	if len(u) == 0 {
		return u, nil
	}
	return u, (*C.uint16_t)(unsafe.Pointer(&u[0]))
}

// nowPlaying hands what plays to the media session, or takes it away
// for nil.
func nowPlaying(np *driver.NowPlaying) {
	if np == nil {
		C.gunim_now_playing(0, 0, 0, nil, 0, nil, 0, nil, 0, 0, 0, 0, nil, 0)
		return
	}
	t, tp := utf16Of(np.Title)
	r, rp := utf16Of(np.Artist)
	l, lp := utf16Of(np.Album)
	var art unsafe.Pointer
	if len(np.Cover) > 0 {
		art = unsafe.Pointer(&np.Cover[0])
	}
	playing, elsewhere := 0, 0
	if np.Playing {
		playing = 1
	}
	if np.Elsewhere {
		elsewhere = 1
	}
	C.gunim_now_playing(1, C.int(playing), C.int(elsewhere), tp, C.int(len(t)), rp, C.int(len(r)), lp, C.int(len(l)),
		C.longlong(np.Length.Milliseconds()), C.longlong(np.Position.Milliseconds()), C.longlong(np.Linger.Milliseconds()),
		art, C.int(len(np.Cover)))
	runtime.KeepAlive(t)
	runtime.KeepAlive(r)
	runtime.KeepAlive(l)
	runtime.KeepAlive(np.Cover)
}

//export goKept
func goKept(why *C.uint16_t, n, refused C.int) {
	if refused == 0 {
		kept.Set(nil)
		return
	}
	kept.Set(fmt.Errorf("%w: %s", driver.ErrNotKept, goString(why, n)))
}

//export goMedia
func goMedia(action C.int, ms C.longlong) {
	theDriver.media(int(action), time.Duration(ms)*time.Millisecond)
}

// buzz gives the short buzz a long press gives.
func buzz() { C.gunim_buzz() }

// takeFingers tells the view whether a touch's fingers are fingers of
// their own, or the second one pinches.
func takeFingers(on bool) {
	v := C.int(0)
	if on {
		v = 1
	}
	C.gunim_take_fingers(v)
}

// excludeGestures keeps the system's edge gestures out of rects, four
// pixel coordinates each: left, top, right, bottom.
func excludeGestures(xy []int32) {
	var p *C.int
	if len(xy) > 0 {
		p = (*C.int)(unsafe.Pointer(&xy[0]))
	}
	C.gunim_exclude_gestures(p, C.int(len(xy)))
}

// share hands s to the share sheet: the paths go to Java as one
// string, each ended by a NUL, which no path holds.
func share(s driver.Share) error {
	var paths strings.Builder
	for _, p := range s.Paths {
		paths.WriteString(p)
		paths.WriteByte(0)
	}
	t, tp := utf16Of(s.Text)
	j, jp := utf16Of(s.Subject)
	f, fp := utf16Of(paths.String())
	var ids, sizes []C.longlong
	var served strings.Builder
	for _, sv := range s.Served {
		ids, sizes = append(ids, C.longlong(serve(sv))), append(sizes, C.longlong(sv.Size))
		served.WriteString(servedName(sv) + "\x00" + servedType(sv) + "\x00")
	}
	d, dp := utf16Of(served.String())
	var idp, zp *C.longlong
	if len(ids) > 0 {
		idp, zp = &ids[0], &sizes[0]
	}
	ok := C.gunim_share(tp, C.int(len(t)), jp, C.int(len(j)), fp, C.int(len(f)), idp, zp, C.int(len(ids)), dp, C.int(len(d)))
	runtime.KeepAlive(d)
	runtime.KeepAlive(ids)
	runtime.KeepAlive(sizes)
	runtime.KeepAlive(t)
	runtime.KeepAlive(j)
	runtime.KeepAlive(f)
	if ok == 0 {
		return driver.ErrNoSharer
	}
	return nil
}

// openLink opens the web page at url in the phone's browser.
func openLink(url string) error {
	u, up := utf16Of(url)
	ok := C.gunim_open_link(up, C.int(len(u)))
	runtime.KeepAlive(u)
	if ok == 0 {
		return driver.ErrNoLinkOpener
	}
	return nil
}

// vibrate runs the motor in pattern, on and off in turn, from on.
func vibrate(pattern []time.Duration) error {
	ms := make([]C.longlong, len(pattern))
	for i, d := range pattern {
		ms[i] = C.longlong(max(0, d.Milliseconds()))
	}
	var p *C.longlong
	if len(ms) > 0 {
		p = &ms[0]
	}
	ok := C.gunim_vibrate(p, C.int(len(ms)))
	runtime.KeepAlive(ms)
	if ok == 0 {
		return driver.ErrNoVibrator
	}
	return nil
}

// keepAwake says whether the activity keeps the screen on.
func keepAwake(on bool) { C.gunim_keep_awake(cBool(on)) }

// inkBars says whether the activity's status and navigation bars draw dark
// icons.
func inkBars(dark bool) { C.gunim_ink_bars(cBool(dark)) }

// litScreen tells the activity that a frame of the program lights its
// surface, so its start window may go.
func litScreen() { C.gunim_lit() }

// hasCompass reports whether the phone has the sensors that tell which
// way it faces.
func hasCompass() bool { return C.gunim_has_compass() != 0 }

// watchHeading starts or stops those sensors.
func watchHeading(on bool) { C.gunim_watch_heading(cBool(on)) }

//export goHeading
func goHeading(r *C.float, screen, accuracy C.int, err C.float) {
	var m [9]float32
	copy(m[:], unsafe.Slice((*float32)(unsafe.Pointer(r)), 9))
	theDriver.heading(m, compass.Rotation(screen), int(accuracy), float32(err))
}

//export goAnswered
func goAnswered(code, granted C.int) { answered(int(code), granted != 0) }

// The prompts for permissions waiting on the user's answer, by their
// request code.
var (
	asking sync.Mutex
	// askCode begins anywhere, so that an answer to a process that ended
	// is none to this one.
	askCode = rand.IntN(1 << 29)
	answers = map[int]chan bool{}
)

// permitted reports whether permission p is granted.
func permitted(p driver.Permission) bool { return C.gunim_permitted(C.int(p)) != 0 }

// ask asks the user for permission p, and waits for their answer.
func ask(p driver.Permission) bool {
	asking.Lock()
	askCode++
	code := askCode
	ch := make(chan bool, 1)
	answers[code] = ch
	asking.Unlock()
	C.gunim_ask(C.int(p), C.int(code))
	<-ch
	// What the prompt says may not be all that is needed.
	return permitted(p)
}

// access returns how much of permission p is granted.
func access(p driver.Permission) driver.Access { return driver.Access(C.gunim_access(C.int(p))) }

// askAccess asks the user for all of ps in one prompt, and waits for their answer.
func askAccess(ps []driver.Permission) []driver.Access {
	mask, ok := permissionMask(ps)
	if ok {
		asking.Lock()
		askCode++
		code := askCode
		ch := make(chan bool, 1)
		answers[code] = ch
		asking.Unlock()
		C.gunim_ask_all(C.int(mask), C.int(code))
		<-ch
	}
	out := make([]driver.Access, len(ps))
	for i, p := range ps {
		out[i] = access(p)
	}
	return out
}

// answered hands the user's answer to the prompt of code to its ask.
func answered(code int, granted bool) {
	asking.Lock()
	ch := answers[code]
	delete(answers, code)
	asking.Unlock()
	if ch != nil {
		ch <- granted
	}
}

// userFolder returns the shared folder of kind f, or "".
func userFolder(f driver.UserFolder) string {
	var n C.int
	p := C.gunim_user_folder(C.int(f), &n)
	if p == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(p))
	return goString(p, n)
}

//export goChosen
func goChosen(code C.int, path *C.uint16_t, n C.int) {
	var p string
	if path != nil {
		p = goString(path, n)
	}
	chose(int(code), p)
}

// The choosers waiting on the user, by their request code, which
// shares its count with the prompts' and keeps clear of them.
var choosing = map[int]chan string{}

// chooseFolder shows the system's chooser of folders, and waits for
// the folder chosen, "" for none.
func chooseFolder() string {
	asking.Lock()
	askCode++
	code := askCode
	ch := make(chan string, 1)
	choosing[code] = ch
	asking.Unlock()
	C.gunim_choose_folder(C.int(code))
	return <-ch
}

// chose hands the folder chosen to the chooser of code.
func chose(code int, path string) {
	asking.Lock()
	ch := choosing[code]
	delete(choosing, code)
	asking.Unlock()
	if ch != nil {
		ch <- path
	}
}

// copies is the cache of files handed over. Its first use in a run
// clears what the last run left.
var copies = sync.OnceValue(func() *filecopy.Cache {
	// The cache's folder comes from the environment the activity sets.
	takeEnv()
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filecopy.New(filepath.Join(dir, "gunim-files"))
})

// fileChooser is a chooser of files waiting on the user.
type fileChooser chan fileAnswer

// fileAnswer is what a chooser of files gives: the copies made, and an
// error for those that failed, or the streams.
type fileAnswer struct {
	paths   []string
	err     error
	streams []*input.Stream
}

// The choosers of files waiting on the user, by their request code,
// from the same count as the rest.
var choosingFiles = map[int]fileChooser{}

// chooseFiles shows the system's document picker, and waits for the
// copies of the files chosen, or for streams of them.
func chooseFiles(o driver.ChooseOptions, streams bool) fileAnswer {
	var patterns []string
	for _, f := range o.Filters {
		patterns = append(patterns, f.Patterns...)
	}
	asking.Lock()
	askCode++
	code := askCode
	ch := make(fileChooser, 1)
	choosingFiles[code] = ch
	asking.Unlock()
	u, up := utf16Of(strings.Join(patterns, "\x00"))
	multiple := C.int(0)
	if o.Multiple {
		multiple = 1
	}
	C.gunim_choose_files(C.int(code), multiple, up, C.int(len(u)), cBool(streams))
	runtime.KeepAlive(u)
	return <-ch
}

// goFiles hands over files Java opened, each an open file descriptor,
// the id Java keeps its provider by until the copy is made, and a name, -1
// for one that failed to open. A code of 0 is another
// application opening them, for the extensions in opens; any other is
// the chooser waiting on that code. The copy runs apart from the
// caller, as a file can take a while to arrive.
//
//export goFiles
func goFiles(code C.int, fds *C.int, ids *C.longlong, n C.int, names *C.uint16_t, nn C.int, opens *C.uint16_t, no C.int) {
	var files []filecopy.File
	nameList := strings.Split(goString(names, nn), "\x00")
	if n > 0 {
		for i, fd := range unsafe.Slice(fds, int(n)) {
			f := filecopy.File{FD: int(fd)}
			if i < len(nameList) {
				f.Name = nameList[i]
			}
			files = append(files, f)
		}
	}
	kept := slices.Clone(unsafe.Slice(ids, int(n)))
	exts := filecopy.Exts(goString(opens, no))
	go func() {
		defer func() {
			for _, id := range kept {
				C.gunim_close_stream(id)
			}
		}()
		if code != 0 {
			paths, err := copies().Take(files, nil)
			choseFiles(int(code), fileAnswer{paths: paths, err: err})
			return
		}
		paths, err := copies().Take(files, exts)
		if err != nil {
			// Their names are the other application's.
			log.Printf("gunim: %d of %d files sent to this program were not taken", len(files)-len(paths), len(files))
		}
		if len(paths) > 0 {
			theDriver.filesOpened(driver.FilesOpened{Paths: paths})
		}
	}()
}

// choseFiles hands the files chosen to the chooser of code, and reports
// whether it waits still.
func choseFiles(code int, a fileAnswer) bool {
	asking.Lock()
	ch := choosingFiles[code]
	delete(choosingFiles, code)
	asking.Unlock()
	if ch == nil {
		return false
	}
	ch <- a
	return true
}

package vst3

import (
	"sync/atomic"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32           = windows.NewLazySystemDLL("user32.dll")
	registerClassEx  = user32.NewProc("RegisterClassExW")
	createWindowEx   = user32.NewProc("CreateWindowExW")
	defWindowProc    = user32.NewProc("DefWindowProcW")
	destroyWindow    = user32.NewProc("DestroyWindow")
	showWindow       = user32.NewProc("ShowWindow")
	setForeground    = user32.NewProc("SetForegroundWindow")
	setWindowPos     = user32.NewProc("SetWindowPos")
	setLayeredAttrs  = user32.NewProc("SetLayeredWindowAttributes")
	adjustWindowRect = user32.NewProc("AdjustWindowRectEx")
	getMessage       = user32.NewProc("GetMessageW")
	translateMessage = user32.NewProc("TranslateMessage")
	dispatchMessage  = user32.NewProc("DispatchMessageW")
	postMessage      = user32.NewProc("PostMessageW")
	postQuitMessage  = user32.NewProc("PostQuitMessage")
	setTimer         = user32.NewProc("SetTimer")
	loadCursor       = user32.NewProc("LoadCursorW")
	getFocus         = user32.NewProc("GetFocus")
	setFocus         = user32.NewProc("SetFocus")
	getAncestor      = user32.NewProc("GetAncestor")
	isChildProc      = user32.NewProc("IsChild")
	getWindowLongPtr = user32.NewProc("GetWindowLongPtrW")
	setWindowLongPtr = user32.NewProc("SetWindowLongPtrW")
	enumThreadWins   = user32.NewProc("EnumThreadWindows")
	enumChildWins    = user32.NewProc("EnumChildWindows")
	killTimer        = user32.NewProc("KillTimer")
	getModuleHandle  = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetModuleHandleW")
)

const (
	wmDestroy = 0x0002
	wmSize    = 0x0005
	wmClose   = 0x0010
	wmTimer   = 0x0113
	wmApp     = 0x8000
)

type wndClassEx struct {
	size, style            uint32
	proc                   uintptr
	clsExtra, wndExtra     int32
	instance, icon, cursor uintptr
	background             uintptr
	menuName, className    *uint16
	iconSm                 uintptr
}

type msg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      [2]int32
	private uint32
}

// msgWindow takes the work given to the plugins' thread, and its timer:
// a window, so they go on in the loops of a window's move and of a
// plugin's dialogs, as a thread's own messages would not.
var msgWindow uintptr

// windows are the editors' windows, by handle.
var windowsByHandle = map[uintptr]*window{}

// wndProcCallback is wndProc as the system calls it, made in init: wndProc refers to it, through quietDead.
var wndProcCallback uintptr

func wndProc(hwnd, m, wParam, lParam uintptr) uintptr {
	if hwnd == msgWindow {
		switch m {
		case wmApp:
			runWork()
			return 0
		case wmTimer:
			runTickers()
			guardTick()
			return 0
		case wmQuiet:
			quietDead()
			return 0
		}
	}
	if w := windowsByHandle[hwnd]; w != nil {
		switch m {
		case wmDestroy:
			// Only a child goes this way still known: with its parent,
			// which the host closed first.
			w.e.lost()
		case wmClose:
			w.e.close()
			return 0
		case wmSize:
			if !w.sizing {
				w.e.resized(int(lParam&0xffff), int(lParam>>16&0xffff))
			}
		}
	}
	r, _, _ := defWindowProc.Call(hwnd, m, wParam, lParam)
	return r
}

var instance uintptr

// register registers the window class name.
func register(name string) *uint16 {
	cls, _ := windows.UTF16PtrFromString(name)
	cursor, _, _ := loadCursor.Call(0, 32512)
	wc := wndClassEx{proc: wndProcCallback, instance: instance, cursor: cursor, className: cls}
	wc.size = uint32(unsafe.Sizeof(wc))
	_, _, _ = registerClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	return cls
}

var editorClass *uint16

// uiRun runs the plugins' thread: a loop of its windows' messages.
func uiRun(ready chan struct{}) {
	noteUIThread()
	instance, _, _ = getModuleHandle.Call(0)
	cls := register("gunimVST3Work")
	editorClass = register("gunimVST3Editor")
	const hwndMessage = ^uintptr(2) // HWND_MESSAGE, -3
	msgWindow, _, _ = createWindowEx.Call(0, uintptr(unsafe.Pointer(cls)), 0, 0, 0, 0, 0, 0, hwndMessage, 0, instance, 0)
	_, _, _ = setTimer.Call(msgWindow, 1, uintptr(tickEvery.Milliseconds()), 0)
	startGuards()
	close(ready)
	var m msg
	for {
		if quietDue.Swap(false) {
			// GetMessage hands the windows the messages sent to them before it gives wmQuiet, which is posted.
			quietDead()
		}
		r, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		if deadTarget(&m) {
			// It would run a crashed module's code.
			continue
		}
		_, _, _ = translateMessage.Call(uintptr(unsafe.Pointer(&m)))
		dispatch(&m)
	}
}

// wmQuiet, posted to msgWindow as a module crashes, has the plugins' thread quiet the windows that would run its code
// (quietDead), before the pointer moving over one has the system send it a message.
const wmQuiet = wmApp + 1

// quietDue says a module crashed since the plugins' thread last looked: its loop quiets the windows before it takes
// another message. wmQuiet does so too, for a thread that waits in GetMessage, or in a loop not gunim's, as a dialog's.
var quietDue atomic.Bool

// quietSoon asks the plugins' thread to quiet the windows of a module that crashed. It may run on any thread: the one
// that crashed notes it.
func quietSoon() {
	quietDue.Store(true)
	if h := msgWindow; h != 0 {
		_, _, _ = postMessage.Call(h, wmQuiet, 0, 0)
	}
}

// quietRuns counts quietDead's runs, and deadTimers the timers deadTarget stopped, for the tests to wait on.
var quietRuns, deadTimers atomic.Int64

// deadTarget reports whether m is to be dropped, as it would run the code of a module that crashed: a WM_TIMER whose
// callback in lParam is that module's, or one with none for a window quieted, which has nothing to run. Its timer
// stops. A window whose procedure is that module's, or which stands in the editor of a plugin that crashed, is quieted
// here, and gets m with the system's default procedure: a WM_PAINT is then painted, as a dropped one would come again
// at once. The system sends some messages to the window under the pointer within GetMessage, which never come here:
// quietSoon has the windows quieted as the module crashes, before those come.
func deadTarget(m *msg) bool {
	if !anyDead() {
		return false
	}
	if m.message == wmTimer && (m.lParam != 0 && moduleDead(m.lParam) || m.lParam == 0 && m.hwnd != 0 && windowProc(m.hwnd) == defWindowProc.Addr()) {
		_, _, _ = killTimer.Call(m.hwnd, m.wParam)
		deadTimers.Add(1)
		return true
	}
	if m.hwnd != 0 && m.hwnd != msgWindow && (procDead(m.hwnd) || inDeadEditor(m.hwnd)) {
		quietWindow(m.hwnd, true)
	}
	return false
}

const gwlpWndProc = ^uintptr(3) // -4

var (
	isWindowUnicode   = user32.NewProc("IsWindowUnicode")
	getWindowLongPtrA = user32.NewProc("GetWindowLongPtrA")
)

// windowProc is the procedure of window hwnd: where it is a guard, the procedure the guard calls (procguard_windows_amd64.go).
// A window made for ANSI is read for ANSI: read for Unicode, it gives a handle that CallWindowProc knows, not the
// procedure.
func windowProc(hwnd uintptr) uintptr {
	get := getWindowLongPtr
	if u, _, _ := isWindowUnicode.Call(hwnd); u == 0 {
		get = getWindowLongPtrA
	}
	proc, _, _ := get.Call(hwnd, gwlpWndProc)
	return unguarded(proc)
}

// procDead reports whether the procedure of window hwnd is a crashed module's.
func procDead(hwnd uintptr) bool {
	proc := windowProc(hwnd)
	return proc != 0 && moduleDead(proc)
}

// editorGone reports whether w is the window of the editor of a plugin that crashed.
func editorGone(w *window) bool { return w.e != nil && w.e.p != nil && w.e.p.Gone() }

// inDeadEditor reports whether hwnd stands in the window of the editor of a plugin that crashed: all in that window is
// the plugin's, whatever module its procedure is in.
func inDeadEditor(hwnd uintptr) bool {
	for _, w := range windowsByHandle {
		if w.hwnd != hwnd && editorGone(w) && isChild(w.hwnd, hwnd) {
			return true
		}
	}
	return false
}

// quietDead points the windows that would run a crashed module's code at the system's default procedure, so that from
// then on no message, sent or posted, runs it, as hiding an editor or moving the keyboard from it sends some:
//   - every window of the plugins' thread whose procedure is that module's, and every window inside one;
//   - every window inside the window of the editor of a plugin that crashed, whatever its procedure: a library the
//     plugin's editor is made with, such as Qt, or a thunk of ATL's, holds its procedure, which no crash names;
//   - every window inside another editor's window whose procedure is that module's.
//
// An editor's window is gunim's, and keeps gunim's procedure, which a plugin that took it over loses: an editor in the
// host's window is a child of a window of another thread, which the thread's own windows don't list. It runs on the
// plugins' thread.
func quietDead() {
	if !anyDead() {
		return
	}
	_, _, _ = enumThreadWins.Call(uintptr(windows.GetCurrentThreadId()), quietTopCallback, 0)
	for _, w := range windowsByHandle {
		gone := editorGone(w)
		if gone || procDead(w.hwnd) {
			_, _, _ = setWindowLongPtr.Call(w.hwnd, gwlpWndProc, wndProcCallback)
		}
		cb := quietChildCallback
		if gone {
			cb = quietAllCallback
		}
		_, _, _ = enumChildWins.Call(w.hwnd, cb, 0)
	}
	quietRuns.Add(1)
}

// The callbacks of quietDead's walks, made in init: they refer to wndProc's callback, which refers to them.
var quietTopCallback, quietChildCallback, quietAllCallback uintptr

func init() {
	wndProcCallback = syscall.NewCallback(wndProc)
	quietTopCallback = syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		if windowsByHandle[hwnd] == nil {
			quietWindow(hwnd, false)
			_, _, _ = enumChildWins.Call(hwnd, quietChildCallback, 0)
		}
		return 1
	})
	quietChildCallback = syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		if windowsByHandle[hwnd] == nil {
			quietWindow(hwnd, false)
		}
		return 1
	})
	quietAllCallback = syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		if windowsByHandle[hwnd] == nil {
			quietWindow(hwnd, true)
		}
		return 1
	})
}

// quietWindow points hwnd at the system's default procedure where its own is a crashed module's, or, with always,
// whatever its own is. An editor's window, gunim's, gets gunim's procedure back instead: with the default one, its
// going would go unheard.
func quietWindow(hwnd uintptr, always bool) {
	if !always && !procDead(hwnd) {
		return
	}
	proc := defWindowProc.Addr()
	if windowsByHandle[hwnd] != nil {
		proc = wndProcCallback
	}
	if windowProc(hwnd) != proc {
		_, _, _ = setWindowLongPtr.Call(hwnd, gwlpWndProc, proc)
	}
}

// quitUI ends the thread, run on it: its window goes, with its timer,
// and its loop ends.
func quitUI() {
	stopGuards()
	_, _, _ = destroyWindow.Call(msgWindow)
	msgWindow = 0
	_, _, _ = postQuitMessage.Call(0)
}

// wake tells the thread work waits.
func wake() { _, _, _ = postMessage.Call(msgWindow, wmApp, 0, 0) }

// platformType is the kind of window an editor attaches to here.
const platformType = "HWND"

// window is an editor's window: one of its own, or, with child set, a
// child of the host's.
type window struct {
	hwnd          uintptr
	style, styleX uintptr
	e             *editor
	sizing        bool
	child         bool
}

// scale is how many of the host's pixels make one of the view's:
// Windows' views size in pixels.
func (w *window) scale() float64 { return 1 }

const (
	wsCaption      = 0x00C00000
	wsSysMenu      = 0x00080000
	wsThickFrame   = 0x00040000
	wsMinimizeBox  = 0x00020000
	wsMaximizeBox  = 0x00010000
	wsClipChildren = 0x02000000
	wsClipSiblings = 0x04000000
	wsChild        = 0x40000000
	cwUseDefault   = 0x80000000
	// wsExNoParentNotify keeps a child's coming and going from being
	// sent to its parent, whose thread is the host's: a message sent
	// there waits on it.
	wsExNoParentNotify = 0x00000004
	// wsExLayered gives a child a surface of its own to draw on. The
	// host's window may have none (WS_EX_NOREDIRECTIONBITMAP), as a gunim
	// window presenting through DirectComposition does, and a child
	// drawing with GDI, Direct2D or OpenGL, as an editor does, draws into
	// its parent's: there, nothing shows of it.
	wsExLayered = 0x00080000
	lwaAlpha    = 0x2
)

// newWindow makes a window of a client w×h for e: one of its own,
// titled title, or, where parent is set, a hidden child of parent's.
func newWindow(title string, w, h int, e *editor, parent uintptr) (*window, error) {
	win := &window{e: e, style: wsCaption | wsSysMenu | wsMinimizeBox | wsClipChildren}
	if e.resizable {
		win.style |= wsThickFrame | wsMaximizeBox
	}
	x, y := uintptr(cwUseDefault), uintptr(cwUseDefault)
	if parent != 0 {
		win.child = true
		win.style, win.styleX = wsChild|wsClipChildren|wsClipSiblings, wsExNoParentNotify|wsExLayered
		x, y = 0, 0
	}
	t, _ := windows.UTF16PtrFromString(title)
	ww, wh := win.outer(w, h)
	create := func() (uintptr, error) {
		hwnd, _, err := createWindowEx.Call(win.styleX, uintptr(unsafe.Pointer(editorClass)), uintptr(unsafe.Pointer(t)),
			win.style, x, y, uintptr(ww), uintptr(wh), parent, 0, instance, 0)
		return hwnd, err
	}
	hwnd, err := create()
	if win.child {
		if hwnd != 0 {
			// Fully opaque: a layered window shows nothing until told how.
			if r, _, _ := setLayeredAttrs.Call(hwnd, 0, 255, lwaAlpha); r == 0 {
				_, _, _ = destroyWindow.Call(hwnd)
				hwnd = 0
			}
		}
		if hwnd == 0 {
			// A system that has no layered children: a plain one, which
			// shows where the host's window has a surface of its own.
			win.styleX &^= wsExLayered
			hwnd, err = create()
		}
	}
	if hwnd == 0 {
		return nil, err
	}
	win.hwnd = hwnd
	windowsByHandle[hwnd] = win
	// The plugin makes its windows in this one next.
	startGuards()
	return win, nil
}

// outer is the window's size of a client w×h.
func (w *window) outer(cw, ch int) (ww, wh int) {
	r := [4]int32{0, 0, int32(cw), int32(ch)}
	_, _, _ = adjustWindowRect.Call(uintptr(unsafe.Pointer(&r)), w.style, 0, w.styleX)
	return int(r[2] - r[0]), int(r[3] - r[1])
}

func (w *window) handle() uintptr { return w.hwnd }

func (w *window) show() {
	_, _, _ = showWindow.Call(w.hwnd, 5)
	_, _, _ = setForeground.Call(w.hwnd)
}

func (w *window) raise() {
	_, _, _ = showWindow.Call(w.hwnd, 9) // SW_RESTORE
	_, _, _ = setForeground.Call(w.hwnd)
}

func (w *window) resize(cw, ch int) {
	ww, wh := w.outer(cw, ch)
	w.sizing = true
	_, _, _ = setWindowPos.Call(w.hwnd, 0, 0, 0, uintptr(ww), uintptr(wh), 0x2|0x4|0x10)
	w.sizing = false
}

// place moves a child to x, y in its parent and shows it.
func (w *window) place(x, y int) {
	const swpNoSize, swpNoZOrder, swpNoActivate, swpShowWindow = 0x1, 0x4, 0x10, 0x40
	_, _, _ = setWindowPos.Call(w.hwnd, 0, uintptr(x), uintptr(y), 0, 0, swpNoSize|swpNoZOrder|swpNoActivate|swpShowWindow)
}

// handFocusBack gives the keyboard to the host's window where the editor, or a window in it, has it: the top-level
// window a child stands in. A window of the editor's own has no host's window, and gives it to none: the system
// activates another as it hides.
func (w *window) handFocusBack() {
	if !w.child {
		return
	}
	if f, _, _ := getFocus.Call(); f == 0 || f != w.hwnd && !isChild(w.hwnd, f) {
		return
	}
	const gaRoot = 2
	if root, _, _ := getAncestor.Call(w.hwnd, gaRoot); root != 0 {
		_, _, _ = setFocus.Call(root)
	}
}

// isChild reports whether c is a child, or a deeper descendant, of parent.
func isChild(parent, c uintptr) bool {
	r, _, _ := isChildProc.Call(parent, c)
	return r != 0
}

// hide hides a child.
func (w *window) hide() { _, _, _ = showWindow.Call(w.hwnd, 0) }

func (w *window) destroy() {
	delete(windowsByHandle, w.hwnd)
	_, _, _ = destroyWindow.Call(w.hwnd)
}

// forget lets go of a window the system destroyed.
func (w *window) forget() { delete(windowsByHandle, w.hwnd) }

// runLoop is for Linux, where a plugin's editor runs on the host's loop.
func runLoop() uintptr { return 0 }

// runWork runs the work waiting, without waiting for more.
func runWork() {
	for {
		select {
		case f := <-uiWork:
			f()
		default:
			return
		}
	}
}

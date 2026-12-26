package vst3

import (
	"log"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// A plugin's editor runs most of its code in its windows' procedures, which Windows calls and not gunim: from
// DispatchMessage, for a message posted to the window, and from GetMessage, SendMessage and the system's other calls,
// for a message sent to it. On Windows a sent message comes by a call back from the kernel, and a fault walks no frames
// past that: a wrapper round the loop would never see it. So the plugins' thread catches a fault in a window procedure
// in two places:
//   - each window of an editor gets a guard as its procedure: a function of gunim's that calls the plugin's procedure
//     through the wrapper, inside whatever call of the system's brought the message. There is a guard for each
//     procedure, not for each window, so a plugin that puts its own procedure over a guard, and calls the guard from it
//     as the one before, as ATL and other subclassing do, reaches the procedure the guard was made for. Windows the
//     plugin makes on the plugins' thread inside its editor, or owned by a window in it, get their guard as they are
//     made, by a hook of the thread's (WH_CBT), before their first message, as MFC subclasses its windows. The hook is
//     set as the thread starts, or, where no plugin was loaded yet then, as the first editor's window is made. Every
//     100 ms the thread looks the editors' windows over again, and guards any window the hook missed: never one guarded
//     before, so a procedure the plugin puts over a guard stays on top. ATL's and WTL's UnsubclassWindow compare the
//     window's procedure with their own, and a guard over theirs would have them free what the window still calls.
//     The one change let through is any a window's procedure makes while the hook's window is being made, from the hook
//     until WM_CREATE has been answered: the new procedure gets a guard at once, whether it dropped the guard or kept
//     it below. ATL's CWindowImpl needs it, whose class procedure puts the window's own in its place on the first
//     message, WM_GETMINMAXINFO for a top-level window, WM_NCCREATE for a child, and drops what was there; and MFC where
//     its hook came before gunim's. Such a window would otherwise have no guard for good. A window made that way is no
//     one's subclass, so nothing compares its procedure later.
//     Windows of the system's classes in an editor, and dialogs owned by one, are guarded too: a fault in one, as in a
//     shell extension inside a file dialog the plugin opened, is the plugin's.
//   - DispatchMessage runs through the wrapper, for a message posted to a window not guarded yet, and a timer's
//     callback.
//
// A fault caught either way is a crash of the plugin whose editor the window is in, and of its module, as a fault in a
// call is: the module goes dead, the crash is listed (Crashes) and its windows are quieted (quietDead). The message
// gets the system's default answer.
//
// These stay crashes:
//   - a window of the plugin's made on another thread, or not inside its editor nor owned by a window in it, as a
//     window of a library's helper thread: its procedure gets no guard;
//   - a fault in a procedure the plugin puts over a guard, which is left alone, if the message was sent: posted,
//     DispatchMessage catches it, and a fault in the procedures below it reaches the guard;
//   - more than maxGuards procedures: the ones after get no guard, as the log says once.
//
// A window procedure called from within a call into the plugin, as SendMessage from it or a window it makes, is caught
// at the window procedure, as calls within calls are: the plugin's call then goes on, with its module dead, and comes back
// to gunim as it will. A plugin that compares its window's procedure with its own sees the guard's, and may take it that
// someone else subclassed the window. Windows swallows a fault in a timer's callback (UOI_TIMERPROC_EXCEPTION_SUPPRESSION)
// before any frame of gunim's sees it, unless the process turned that off.

// maxGuards is the most guards made: each is a callback, of which Go makes a limited number.
const maxGuards = 256

var (
	setWindowLongPtrA = user32.NewProc("SetWindowLongPtrA")
	defWindowProcA    = user32.NewProc("DefWindowProcA")
	setWindowsHookEx  = user32.NewProc("SetWindowsHookExW")
	unhookWindowsHook = user32.NewProc("UnhookWindowsHookEx")
	callNextHookEx    = user32.NewProc("CallNextHookEx")
	getWindowThread   = user32.NewProc("GetWindowThreadProcessId")
	isWindowProc      = user32.NewProc("IsWindow")
)

const (
	wmCreate      = 0x0001
	wmNCDestroy   = 0x0082
	whCBT         = 5
	hcbtCreateWnd = 3
	// guardEvery is how many ticks of the thread go between looks over the editors' windows.
	guardEvery = 6
)

// Only the plugins' thread reads or writes these.
var (
	// guards are the guards made, by the procedure each calls; guarded is the procedure of each guard.
	guards  = map[uintptr]uintptr{}
	guarded = map[uintptr]uintptr{}
	// guardedWins are the windows given a guard, each with the editor's window it is in or owned by. A window is
	// forgotten as its guard gets WM_NCDESTROY, or else, where the guard was dropped, as the look after it finds it
	// destroyed (IsWindow).
	guardedWins = map[uintptr]*window{}
	// cbtHook is the thread's hook, and guardTicks counts the ticks to the next look.
	cbtHook    uintptr
	guardTicks int
	// hookFailed says setting the hook failed, and the log said so.
	hookFailed bool
	// making are the windows the hook guarded whose WM_CREATE hasn't been answered yet.
	making = map[uintptr]bool{}
	// guardsFull says maxGuards guards are made, and the log said so.
	guardsFull bool
	// scanning is the editor's window whose windows are being looked over.
	scanning *window
)

// The callbacks of the hook and of the look over an editor, made in init.
var cbtCallback, guardChildCallback uintptr

func init() {
	cbtCallback = syscall.NewCallback(func(code, wParam, lParam uintptr) uintptr {
		if int32(code) == hcbtCreateWnd && lParam != 0 {
			// CBT_CREATEWND's first field is the CREATESTRUCT, whose fourth is the parent, or the owner.
			if parent := peek(peek(lParam) + 24); parent != 0 {
				if ed := editorOf(parent); ed != nil {
					guardWindow(wParam, ed)
					if guardedWins[wParam] != nil {
						making[wParam] = true
					}
				}
			}
		}
		r, _, _ := callNextHookEx.Call(0, code, wParam, lParam)
		return r
	})
	guardChildCallback = syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		guardWindow(hwnd, scanning)
		return 1
	})
}

// peek reads the pointer at the address at, memory of the system's.
func peek(at uintptr) uintptr {
	return *(*uintptr)(*(*unsafe.Pointer)(unsafe.Pointer(&at)))
}

// startGuards has the windows plugins make on this thread guarded as they are made. It runs on the plugins' thread, as
// it starts and as an editor's window is made: the wrapper is made as the first plugin's module loads, after the thread
// started.
func startGuards() {
	if cbtHook != 0 || wrapper.Load() == 0 {
		return
	}
	h, _, err := setWindowsHookEx.Call(whCBT, cbtCallback, 0, uintptr(windows.GetCurrentThreadId()))
	cbtHook = h
	if h == 0 && !hookFailed {
		hookFailed = true
		log.Printf("vst3: the windows of plugins' editors are guarded only every 100 ms, as setting the hook failed: %v", err)
	}
}

// stopGuards takes the hook away, as the plugins' thread ends.
func stopGuards() {
	if cbtHook != 0 {
		_, _, _ = unhookWindowsHook.Call(cbtHook)
		cbtHook = 0
	}
	clear(guardedWins)
}

// guardTick looks the editors' windows over every guardEvery ticks.
func guardTick() {
	guardTicks++
	if guardTicks < guardEvery {
		return
	}
	guardTicks = 0
	guardAll()
}

// guardAll guards every window in an editor that the hook missed. It forgets the windows destroyed.
func guardAll() {
	if wrapper.Load() == 0 {
		return
	}
	startGuards()
	for hwnd := range guardedWins {
		if r, _, _ := isWindowProc.Call(hwnd); r == 0 {
			delete(guardedWins, hwnd)
		}
	}
	for hwnd := range making {
		if r, _, _ := isWindowProc.Call(hwnd); r == 0 {
			delete(making, hwnd)
		}
	}
	for _, w := range windowsByHandle {
		if !editorGone(w) {
			guardWindow(w.hwnd, w)
			scanning = w
			_, _, _ = enumChildWins.Call(w.hwnd, guardChildCallback, 0)
		}
	}
	scanning = nil
}

// editorOf is the editor's window that hwnd is, or is in, or that a window guarded as in one is, or nil.
func editorOf(hwnd uintptr) *window {
	if hwnd == 0 {
		return nil
	}
	if w := guardedWins[hwnd]; w != nil {
		return w
	}
	for _, w := range windowsByHandle {
		if w.hwnd == hwnd || isChild(w.hwnd, hwnd) {
			return w
		}
	}
	return nil
}

// guardWindow gives hwnd, a window in the editor's window ed or owned by one, a guard as its procedure, where it never
// had one: not one with gunim's procedure, of another thread, of a plugin gone, nor one quieted. The editor's window
// itself has gunim's, unless the plugin gave it one of its own.
func guardWindow(hwnd uintptr, ed *window) {
	if ed == nil || hwnd == 0 || hwnd == msgWindow || guardedWins[hwnd] != nil || editorGone(ed) {
		return
	}
	if tid, _, _ := getWindowThread.Call(hwnd, 0); uint32(tid) != uiThread.Load() {
		return
	}
	ansi := false
	if u, _, _ := isWindowUnicode.Call(hwnd); u == 0 {
		ansi = true
	}
	get, set := getWindowLongPtr, setWindowLongPtr
	if ansi {
		get, set = getWindowLongPtrA, setWindowLongPtrA
	}
	proc, _, _ := get.Call(hwnd, gwlpWndProc)
	switch {
	case guarded[proc] != 0:
		guardedWins[hwnd] = ed
		return
	case proc == 0, proc >= imageLo && proc < imageHi, proc == defWindowProc.Addr(), moduleDead(proc), !runnable(proc):
		// gunim's, the system's default, a crashed module's, or a handle CallWindowProc knows: nothing to guard.
		return
	}
	g := guardOf(proc)
	if g == 0 {
		return
	}
	// Set as it was read, so the system hands the guard the same characters as the procedure takes.
	_, _, _ = set.Call(hwnd, gwlpWndProc, g)
	guardedWins[hwnd] = ed
}

// runnable reports whether at is in memory that holds code.
func runnable(at uintptr) bool {
	var m windows.MemoryBasicInformation
	if windows.VirtualQuery(at, &m, unsafe.Sizeof(m)) != nil || m.State != windows.MEM_COMMIT {
		return false
	}
	const exec = windows.PAGE_EXECUTE | windows.PAGE_EXECUTE_READ | windows.PAGE_EXECUTE_READWRITE | windows.PAGE_EXECUTE_WRITECOPY
	return m.Protect&exec != 0
}

// guardOf is the guard of the window procedure proc, made where there is none, or 0 where no more can be.
func guardOf(proc uintptr) uintptr {
	if g := guards[proc]; g != 0 {
		return g
	}
	if len(guards) >= maxGuards {
		if !guardsFull {
			guardsFull = true
			log.Printf("vst3: %d window procedures of plugins are guarded, the most there can be: a crash in another ends the program", maxGuards)
		}
		return 0
	}
	g := syscall.NewCallback(func(hwnd, m, wParam, lParam uintptr) uintptr {
		return callGuarded(proc, hwnd, m, wParam, lParam)
	})
	guards[proc], guarded[g] = g, proc
	return g
}

// unguarded is the procedure a window whose procedure is proc runs: the guard's, where proc is a guard.
func unguarded(proc uintptr) uintptr {
	if p := guarded[proc]; p != 0 {
		return p
	}
	return proc
}

// callGuarded is a guard: it calls the window procedure proc through the wrapper, unless its module or its editor's
// plugin crashed.
func callGuarded(proc, hwnd, m, wParam, lParam uintptr) uintptr {
	ed := guardedWins[hwnd]
	if moduleDead(proc) || ed != nil && editorGone(ed) {
		return defaultAnswer(hwnd, m, wParam, lParam)
	}
	was := uiOwner.Load()
	if o := ownerOf(ed); o != "" {
		setUIOwner(o)
	}
	r1, r2, e := syscall.SyscallN(wrapper.Load(), proc, hwnd, m, wParam, lParam)
	uiOwner.Store(was)
	if r1 == crashMark {
		noteProcCrash(ed, proc, r2, uint32(e))
		return defaultAnswer(hwnd, m, wParam, lParam)
	}
	if m == wmNCDestroy {
		delete(guardedWins, hwnd)
		delete(making, hwnd)
		return r1
	}
	if making[hwnd] {
		if ed != nil {
			guardMade(hwnd, ed, proc)
		}
		if m == wmCreate {
			delete(making, hwnd)
		}
	}
	return r1
}

// guardMade guards hwnd again where its procedure proc, as the window is being made, put any other in place of its
// guard, whether it dropped the guard, as ATL's CWindowImpl does, or kept it below.
func guardMade(hwnd uintptr, ed *window, proc uintptr) {
	get := getWindowLongPtr
	if u, _, _ := isWindowUnicode.Call(hwnd); u == 0 {
		get = getWindowLongPtrA
	}
	if now, _, _ := get.Call(hwnd, gwlpWndProc); now == guards[proc] || guarded[now] != 0 {
		return
	}
	delete(guardedWins, hwnd)
	guardWindow(hwnd, ed)
}

// defaultAnswer is the system's answer to a message for hwnd, in the characters its procedure takes.
func defaultAnswer(hwnd, m, wParam, lParam uintptr) uintptr {
	def := defWindowProc
	if u, _, _ := isWindowUnicode.Call(hwnd); u == 0 {
		def = defWindowProcA
	}
	r, _, _ := def.Call(hwnd, m, wParam, lParam)
	return r
}

// ownerOf is the file of the module of the plugin whose editor's window ed is, or "".
func ownerOf(ed *window) string {
	if ed == nil || ed.e == nil || ed.e.p == nil {
		return ""
	}
	return ed.e.p.owner
}

// dispatch dispatches m through the wrapper: a fault in a window procedure not guarded yet, or in a timer's callback,
// is a crash of the plugin's, not the end of the program.
func dispatch(m *msg) {
	w := wrapper.Load()
	if w == 0 {
		_, _, _ = dispatchMessage.Call(uintptr(unsafe.Pointer(m)))
		return
	}
	r1, r2, e := syscall.SyscallN(w, dispatchMessage.Addr(), uintptr(unsafe.Pointer(m)))
	if r1 != crashMark {
		return
	}
	proc := m.lParam
	if m.message != wmTimer || proc == 0 {
		proc = windowProc(m.hwnd)
	}
	noteProcCrash(editorOf(m.hwnd), proc, r2, uint32(e))
}

// noteProcCrash notes a crash in the window procedure proc, a fault at the address at with the exception's code, of a
// window in the editor's window ed, or in none for nil. The module noted is the procedure's, where one is known to hold
// it, else the editor's plugin's (crashFn); the editor's plugin is gone where its module is the one noted, as a plugin
// whose module crashed is, and not otherwise, so the crash listed and the plugin gone always agree.
func noteProcCrash(ed *window, proc, at uintptr, code uint32) {
	owner := ownerOf(ed)
	was := uiOwner.Load()
	if owner != "" {
		setUIOwner(owner)
	}
	noteCrash(crashFn(owner, proc, at), at, code)
	uiOwner.Store(was)
}

// crashFn is what a crash in the window procedure proc, of the fault at the address at, is noted by: proc, where a module
// is known to hold it; else an address the module of the file owner is known to hold, as the procedure may be of a
// library its editor is made with; else the fault's own address, where proc is gunim's or the system's, which didn't
// crash.
func crashFn(owner string, proc, at uintptr) uintptr {
	crashesMu.Lock()
	known := len(ownersOf(proc)) > 0
	for _, o := range owned {
		if !known && owner != "" && o.owner == owner {
			crashesMu.Unlock()
			return o.lo
		}
	}
	crashesMu.Unlock()
	if known {
		return proc
	}
	if proc == 0 || proc >= imageLo && proc < imageHi {
		return at
	}
	if _, _, path := moduleOf(proc); isSystem(path) {
		return at
	}
	return proc
}

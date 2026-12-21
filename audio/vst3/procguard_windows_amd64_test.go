package vst3

import (
	"fmt"
	"runtime"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// procCode is a plugin's window procedure: it reads address 0x5c on the message crash, and hands every other message to
// def, the system's default procedure.
func procCode(t *testing.T, crash uint32, def uintptr) uintptr {
	t.Helper()
	return withTable(t, cat(
		[]byte{0x48, 0x83, 0xEC, 0x28},  // sub rsp,0x28
		[]byte{0x81, 0xFA}, le32(crash), // cmp edx,crash
		[]byte{0x75, 0x08}, // jne def
		[]byte{0x48, 0x8B, 0x04, 0x25, 0x5C, 0, 0, 0},              // mov rax,[0x5c]
		[]byte{0x48, 0x83, 0xC4, 0x28},                             // def: add rsp,0x28
		[]byte{0x48, 0xB8}, imm64(uint64(def)), []byte{0xFF, 0xE0}, // mov rax,def; jmp rax
	), []byte{1, 4, 1, 0, 4, 4<<4 | 2, 0, 0})
}

// fakeEditor is an editor's window, of its own, for a plugin of the module of the file owner whose code is at fn.
func fakeEditor(t *testing.T, owner string, fn uintptr) (*Plugin, *window) {
	t.Helper()
	ownFn(fn, owner)
	p := &Plugin{owner: owner}
	p.processFn.Store(fn)
	e := &editor{p: p}
	var made error
	onUI(func() {
		e.win, made = newWindow("Guarded", 200, 150, e, 0)
		if made == nil {
			p.ed = e
		}
	})
	if made != nil {
		t.Fatal(made)
	}
	return p, e.win
}

var (
	registerClassExA = user32.NewProc("RegisterClassExA")
	createWindowExA  = user32.NewProc("CreateWindowExA")
	sendMessage      = user32.NewProc("SendMessageW")
)

// ansiChild makes a child of parent's of a class for ANSI whose procedure is proc, as a plugin made with the system's
// ANSI calls does. It runs on the plugins' thread.
func ansiChild(name string, proc, parent uintptr) (uintptr, error) {
	cls := append([]byte(name), 0)
	wc := wndClassEx{proc: proc, instance: instance, className: (*uint16)(unsafe.Pointer(&cls[0]))}
	wc.size = uint32(unsafe.Sizeof(wc))
	if r, _, err := registerClassExA.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		return 0, err
	}
	const wsVisible = 0x10000000
	hwnd, _, err := createWindowExA.Call(0, uintptr(unsafe.Pointer(&cls[0])), 0, wsChild|wsVisible, 0, 0, 100, 100, parent, 0, instance, 0)
	runtime.KeepAlive(cls)
	if hwnd == 0 {
		return 0, err
	}
	return hwnd, nil
}

// checkCrashed checks that the plugin p, of the module of the file owner, crashed once, with the window hwnd of its
// editor quieted.
func checkCrashed(t *testing.T, p *Plugin, owner string, hwnd uintptr, runs int64) {
	t.Helper()
	if !p.Gone() {
		t.Fatal("the plugin lives on")
	}
	cs := Crashes()
	if len(cs) != 1 || cs[0].Module != owner || cs[0].Code != 0xC0000005 {
		t.Fatalf("crashes: %+v", cs)
	}
	var proc uintptr
	for end := time.Now().Add(10 * time.Second); ; {
		onUI(func() { proc = windowProc(hwnd) })
		if quietRuns.Load() > runs && proc == defWindowProc.Addr() {
			return
		}
		if time.Now().After(end) {
			t.Fatalf("the window wasn't quieted: quietDead ran %d times since the crash, the window's procedure is %#x", quietRuns.Load()-runs, proc)
		}
	}
}

// runProcSentCase has a plugin's window procedure crash on a message sent to it from another thread, which on Windows
// comes by a call back from the kernel within GetMessage. The window is one for ANSI, guarded as it is made, and keeps
// getting its messages for ANSI. The plugin puts a procedure of its own over the guard, which is left alone, and then
// takes it away again, as ATL's UnsubclassWindow does once it finds its own procedure on top.
func runProcSentCase(t *testing.T) {
	if err := installGuard(); err != nil {
		t.Fatal(err)
	}
	const crash = wmApp + 5
	defA := defWindowProcA.Addr()
	first, second := procCode(t, crash, defA), procCode(t, crash, defA)
	const owner = `C:\fake\Guarded.vst3`
	p, win := fakeEditor(t, owner, first)
	ownFn(second, owner)
	var child uintptr
	var made error
	var guardedFirst, ansi, leftAlone bool
	onUI(func() {
		if child, made = ansiChild("GuardedViewA", first, win.hwnd); made != nil {
			return
		}
		guard, _, _ := getWindowLongPtrA.Call(child, gwlpWndProc)
		guardedFirst = guarded[guard] == first
		u, _, _ := isWindowUnicode.Call(child)
		ansi = u == 0
		_, _, _ = setWindowLongPtrA.Call(child, gwlpWndProc, second)
		guardAll()
		raw, _, _ := getWindowLongPtrA.Call(child, gwlpWndProc)
		leftAlone = raw == second
		_, _, _ = setWindowLongPtrA.Call(child, gwlpWndProc, guard)
	})
	if made != nil {
		t.Fatal(made)
	}
	if !guardedFirst || !ansi || !leftAlone {
		t.Fatalf("guarded as made: %v, for ANSI still: %v, the plugin's own left alone: %v", guardedFirst, ansi, leftAlone)
	}
	runs := quietRuns.Load()
	// From this thread, not the plugins'.
	runtime.LockOSThread()
	_, _, _ = sendMessage.Call(child, crash, 0, 0)
	runtime.UnlockOSThread()
	checkCrashed(t, p, owner, child, runs)
	fmt.Println("lived")
}

// runProcPostedCase has a plugin's window procedure crash on a timer of its window's, a message posted, where the window
// has no guard: a window outside any editor. DispatchMessage catches it.
func runProcPostedCase(t *testing.T) {
	if err := installGuard(); err != nil {
		t.Fatal(err)
	}
	proc := procCode(t, wmTimer, defWindowProc.Addr())
	const owner = `C:\fake\Posted.vst3`
	p, _ := fakeEditor(t, owner, proc)
	// Before the timer is set: its crash, and the quieting after it, may be over before onUI returns.
	runs := quietRuns.Load()
	var top uintptr
	var made error
	onUI(func() {
		cls, _ := windows.UTF16PtrFromString("PostedView")
		wc := wndClassEx{proc: proc, instance: instance, className: cls}
		wc.size = uint32(unsafe.Sizeof(wc))
		if r, _, err := registerClassEx.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
			made = err
			return
		}
		top, _, made = createWindowEx.Call(0, uintptr(unsafe.Pointer(cls)), 0, 0, 0, 0, 100, 100, 0, 0, instance, 0)
		if top == 0 {
			return
		}
		made = nil
		if raw, _, _ := getWindowLongPtr.Call(top, gwlpWndProc); raw != proc {
			made = fmt.Errorf("a window outside any editor was given %#x", raw)
			return
		}
		_, _, _ = setTimer.Call(top, 1, 1, 0)
	})
	if made != nil {
		t.Fatal(made)
	}
	waitFor(t, func() bool { return len(Crashes()) > 0 }, "the timer didn't crash")
	checkCrashed(t, p, owner, top, runs)
	fmt.Println("lived")
}

// runLateGuardCase starts the plugins' thread before the wrapper is made, as a host does, whose first plugin's module
// loads on the thread: the windows of an editor made after are still guarded as they are made. A procedure that crashes
// on WM_CREATE, sent within CreateWindowEx, is caught, and the window is made.
func runLateGuardCase(t *testing.T) {
	onUI(func() {})
	if err := installGuard(); err != nil {
		t.Fatal(err)
	}
	proc := procCode(t, wmCreate, defWindowProcA.Addr())
	const owner = `C:\fake\Late.vst3`
	p, win := fakeEditor(t, owner, proc)
	runs := quietRuns.Load()
	// A window that doesn't crash has its guard at once, before any look over the editor: the hook's.
	calm := procCode(t, wmApp+9, defWindowProcA.Addr())
	ownFn(calm, owner)
	var child uintptr
	var made error
	var hooked bool
	onUI(func() {
		var first uintptr
		if first, made = ansiChild("CalmViewA", calm, win.hwnd); made != nil {
			return
		}
		raw, _, _ := getWindowLongPtrA.Call(first, gwlpWndProc)
		hooked = guarded[raw] == calm
		child, made = ansiChild("LateViewA", proc, win.hwnd)
	})
	if made != nil {
		t.Fatalf("a window wasn't made: %v", made)
	}
	if !hooked {
		t.Fatal("a window made in an editor wasn't guarded as it was made")
	}
	checkCrashed(t, p, owner, child, runs)
	fmt.Println("lived")
}

// replacingCode is a window procedure that, on WM_NCCREATE, puts next in its own place for good, as ATL's class
// procedure does, and hands every other message to the system's default procedure for ANSI.
func replacingCode(t *testing.T, next uintptr) uintptr {
	t.Helper()
	set, defA := setWindowLongPtrA.Addr(), defWindowProcA.Addr()
	return withTable(t, cat(
		[]byte{0x48, 0x83, 0xEC, 0x28},   // sub rsp,0x28
		[]byte{0x81, 0xFA}, le32(0x0081), // cmp edx,WM_NCCREATE
		[]byte{0x75, 0x27}, // jne def
		[]byte{0x48, 0xC7, 0xC2, 0xFC, 0xFF, 0xFF, 0xFF}, // mov rdx,GWLP_WNDPROC
		[]byte{0x49, 0xB8}, imm64(uint64(next)), // mov r8,next
		[]byte{0x48, 0xB8}, imm64(uint64(set)), // mov rax,SetWindowLongPtrA
		[]byte{0xFF, 0xD0},                                          // call rax
		[]byte{0xB8, 1, 0, 0, 0},                                    // mov eax,1
		[]byte{0x48, 0x83, 0xC4, 0x28, 0xC3},                        // add rsp,0x28; ret
		[]byte{0x48, 0x83, 0xC4, 0x28},                              // def: add rsp,0x28
		[]byte{0x48, 0xB8}, imm64(uint64(defA)), []byte{0xFF, 0xE0}, // mov rax,def; jmp rax
	), []byte{1, 4, 1, 0, 4, 4<<4 | 2, 0, 0})
}

// runMadeCase has a window's class procedure put the window's own in its place as it is made, dropping the guard, as
// ATL's CWindowImpl does: the window's own gets a guard at once, and a crash in it on a message sent from another
// thread is caught.
func runMadeCase(t *testing.T) {
	if err := installGuard(); err != nil {
		t.Fatal(err)
	}
	const crash = wmApp + 5
	own := procCode(t, crash, defWindowProcA.Addr())
	start := replacingCode(t, own)
	const owner = `C:\fake\Made.vst3`
	p, win := fakeEditor(t, owner, start)
	ownFn(own, owner)
	var child uintptr
	var made error
	var guardedOwn bool
	onUI(func() {
		if child, made = ansiChild("MadeViewA", start, win.hwnd); made != nil {
			return
		}
		raw, _, _ := getWindowLongPtrA.Call(child, gwlpWndProc)
		guardedOwn = guarded[raw] == own
	})
	if made != nil {
		t.Fatal(made)
	}
	if !guardedOwn {
		t.Fatal("the procedure the window put in place of its guard as it was made has no guard")
	}
	runs := quietRuns.Load()
	runtime.LockOSThread()
	_, _, _ = sendMessage.Call(child, crash, 0, 0)
	runtime.UnlockOSThread()
	checkCrashed(t, p, owner, child, runs)
	fmt.Println("lived")
}

// swappingCode is a window procedure that, on whatever message comes first, puts next in its own place for good and hands
// it the message, as ATL's StartWindowProc does.
func swappingCode(t *testing.T, next uintptr) uintptr {
	t.Helper()
	set := setWindowLongPtrA.Addr()
	return withTable(t, cat(
		[]byte{0x51, 0x52, 0x41, 0x50, 0x41, 0x51},       // push rcx; push rdx; push r8; push r9
		[]byte{0x48, 0x83, 0xEC, 0x28},                   // sub rsp,0x28
		[]byte{0x48, 0xC7, 0xC2, 0xFC, 0xFF, 0xFF, 0xFF}, // mov rdx,GWLP_WNDPROC
		[]byte{0x49, 0xB8}, imm64(uint64(next)),          // mov r8,next
		[]byte{0x48, 0xB8}, imm64(uint64(set)), // mov rax,SetWindowLongPtrA
		[]byte{0xFF, 0xD0},                                          // call rax
		[]byte{0x48, 0x83, 0xC4, 0x28},                              // add rsp,0x28
		[]byte{0x41, 0x59, 0x41, 0x58, 0x5A, 0x59},                  // pop r9; pop r8; pop rdx; pop rcx
		[]byte{0x48, 0xB8}, imm64(uint64(next)), []byte{0xFF, 0xE0}, // mov rax,next; jmp rax
	), []byte{1, 10, 5, 0, 10, 4<<4 | 2, 6, 9 << 4, 4, 8 << 4, 2, 2 << 4, 1, 1 << 4, 0, 0})
}

// runMadeTopCase has a top-level window owned by an editor, overlapped with a frame to size by, whose first message is
// WM_GETMINMAXINFO, put the window's own
// procedure in place of its class procedure and guard on that message, as ATL's does: the window's own gets a guard at
// once, and a crash in it on a message sent from another thread is caught.
func runMadeTopCase(t *testing.T) {
	if err := installGuard(); err != nil {
		t.Fatal(err)
	}
	const crash = wmApp + 5
	own := procCode(t, crash, defWindowProcA.Addr())
	start := swappingCode(t, own)
	const owner = `C:\fake\MadeTop.vst3`
	p, win := fakeEditor(t, owner, start)
	ownFn(own, owner)
	var top uintptr
	var made error
	var guardedOwn bool
	onUI(func() {
		cls := []byte("MadeTopA\x00")
		wc := wndClassEx{proc: start, instance: instance, className: (*uint16)(unsafe.Pointer(&cls[0]))}
		wc.size = uint32(unsafe.Sizeof(wc))
		if r, _, err := registerClassExA.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
			made = err
			return
		}
		// Overlapped, with a frame to size by: the system asks its sizes first (WM_GETMINMAXINFO).
		top, _, made = createWindowExA.Call(0, uintptr(unsafe.Pointer(&cls[0])), 0, wsCaption|wsThickFrame, 0, 0, 100, 100, win.hwnd, 0, instance, 0)
		runtime.KeepAlive(cls)
		if top == 0 {
			return
		}
		made = nil
		raw, _, _ := getWindowLongPtrA.Call(top, gwlpWndProc)
		guardedOwn = guarded[raw] == own
	})
	if made != nil {
		t.Fatal(made)
	}
	if !guardedOwn {
		t.Fatal("the procedure the top-level window put in place of its guard as it was made has no guard")
	}
	runs := quietRuns.Load()
	runtime.LockOSThread()
	_, _, _ = sendMessage.Call(top, crash, 0, 0)
	runtime.UnlockOSThread()
	checkCrashed(t, p, owner, top, runs)
	fmt.Println("lived")
}

// runActCtxCase has a plugin make a frame of the thread's activation context active, and crash: the frame active before
// the call is active after it.
func runActCtxCase(t *testing.T) {
	if err := installGuard(); err != nil {
		t.Fatal(err)
	}
	stackOf := []byte{
		0x65, 0x48, 0x8B, 0x04, 0x25, 0x30, 0, 0, 0, // mov rax,gs:[0x30]
		0x48, 0x8B, 0x80, 0xC8, 0x02, 0, 0, // mov rax,[rax+0x2C8]
		0xC3, // ret
	}
	active := native(t, cat(stackOf[:len(stackOf)-1], []byte{
		0x48, 0x85, 0xC0, 0x74, 0x03, // test rax,rax; jz +3
		0x48, 0x8B, 0x00, // mov rax,[rax]
		0xC3, // ret
	}))
	fn := withTable(t, cat(
		[]byte{0x48, 0x83, 0xEC, 0x28},                // sub rsp,0x28
		stackOf[:len(stackOf)-1],                      // the stack, in rax
		[]byte{0x48, 0x85, 0xC0, 0x74, 0x03},          // test rax,rax; jz +3
		[]byte{0x48, 0x89, 0x20},                      // mov [rax],rsp: a frame of the plugin's own, on its stack
		[]byte{0x48, 0x8B, 0x04, 0x25, 0x5C, 0, 0, 0}, // mov rax,[0x5c]
		[]byte{0xCC}, // int3: it never gets here
	), []byte{1, 4, 1, 0, 4, 4<<4 | 2, 0, 0})
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if s, _, _ := syscall.SyscallN(native(t, stackOf)); s == 0 {
		// Windows gives every thread one. Wine may not.
		if _, err := windows.GetProcAddress(windows.Handle(windows.NewLazySystemDLL("ntdll.dll").Handle()), "wine_get_version"); err != nil {
			t.Fatal("this thread has no activation context stack")
		}
		fmt.Println("lived: this thread has no activation context stack, under Wine")
		return
	}
	before, _, _ := syscall.SyscallN(active)
	if r := callN(fn, nil); r != crashedResult {
		t.Fatalf("the call gave %#x", r)
	}
	if after, _, _ := syscall.SyscallN(active); after != before {
		t.Fatalf("the active frame was %#x, and is %#x", before, after)
	}
	fmt.Println("lived")
}

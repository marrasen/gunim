package glfw

import (
	"runtime"
	"testing"

	"golang.org/x/sys/windows"
)

// A popup of a window behind another shows just above its own window, and leaves that window behind: a program's
// windows each showing one, as a ring round their edges, do not all come to the front.
//
// It shows above the other windows of its own, such as a tool window, but one the pointer passes through, as the ring,
// shows under them.
func TestAnOwnedPopupLeavesItsWindowBehind(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := Init(); err != nil {
		t.Skipf("no desktop: %v", err)
	}
	defer func() { _ = Terminate() }()
	hint := func(hints ...[2]int) {
		t.Helper()
		for _, h := range hints {
			if err := WindowHint(Hint(h[0]), h[1]); err != nil {
				t.Fatal(err)
			}
		}
	}
	// No OpenGL: a CI runner has none.
	hint([2]int{int(ClientAPI), NoAPI}, [2]int{int(Visible), False})
	open := func(name string) *Window {
		t.Helper()
		w, err := CreateWindow(200, 120, name, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		return w
	}
	behind, front := open("behind"), open("front")
	for _, w := range []*Window{behind, front} {
		if err := w.Show(); err != nil {
			t.Fatal(err)
		}
	}
	// above reports whether a stands anywhere above b.
	above := func(a, b *Window) bool {
		for h := b.platform.handle; h != windows.HWND(0); {
			if h = _GetWindow(h, _GW_HWNDPREV); h == a.platform.handle {
				return true
			}
		}
		return false
	}
	if !above(front, behind) {
		t.Fatal("the window shown last is not in front")
	}
	hint([2]int{int(Popup), True}, [2]int{int(FocusOnShow), False})
	pop := open("popup")
	if err := pop.SetOwner(behind); err != nil {
		t.Fatal(err)
	}
	// The second time as one kept hidden shows again.
	for _, when := range []string{"shown", "shown again"} {
		if err := pop.Show(); err != nil {
			t.Fatal(err)
		}
		if !_IsWindowVisible(pop.platform.handle) {
			t.Errorf("%s, the popup is not visible", when)
		}
		if !above(front, behind) {
			t.Errorf("%s, the popup brought its window to the front", when)
		}
		if !above(front, pop) || !above(pop, behind) {
			t.Errorf("%s, the popup is not between the window in front and its own", when)
		}
		if err := pop.Hide(); err != nil {
			t.Fatal(err)
		}
	}
	// Of the window in front, it shows above that one.
	if err := pop.SetOwner(front); err != nil {
		t.Fatal(err)
	}
	if err := pop.Show(); err != nil {
		t.Fatal(err)
	}
	if !_IsWindowVisible(pop.platform.handle) || !above(pop, front) || !above(front, behind) {
		t.Error("the popup of the window in front does not show just above it")
	}
	// With a tool window of its owner's in front of it.
	hint([2]int{int(Popup), False})
	tool := open("tool")
	if err := tool.SetOwner(behind); err != nil {
		t.Fatal(err)
	}
	if err := tool.Show(); err != nil {
		t.Fatal(err)
	}
	hint([2]int{int(Popup), True}, [2]int{int(MousePassthrough), True})
	ring := open("ring")
	for _, w := range []*Window{pop, ring} {
		if err := w.Hide(); err != nil {
			t.Fatal(err)
		}
		if err := w.SetOwner(behind); err != nil {
			t.Fatal(err)
		}
		if err := w.Show(); err != nil {
			t.Fatal(err)
		}
	}
	if !above(front, tool) || !above(tool, behind) {
		t.Fatal("the tool window is not between the window in front and its own")
	}
	if !above(pop, tool) || !above(front, pop) {
		t.Error("the popup does not show just above its window's tool window")
	}
	if !above(tool, ring) || !above(ring, behind) {
		t.Error("a popup the pointer passes through does not show under its window's tool window")
	}
}

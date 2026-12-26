// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2002-2006 Marcus Geelnard
// SPDX-FileCopyrightText: 2006-2019 Camilla Löwy <elmindreda@glfw.org>
// SPDX-FileCopyrightText: 2022 The Ebitengine Authors

//go:build darwin || freebsd || linux || netbsd || windows

package glfw

import (
	"fmt"
	"image"
	"image/draw"
	"math"
)

const stick = 3

func (w *Window) inputKey(key Key, scancode int, action Action, mods ModifierKey) {
	if key >= 0 && key <= KeyLast {
		var repeated bool

		if action == Release && w.keys[key] == Release {
			return
		}

		if action == Press && w.keys[key] == Press {
			repeated = true
		}

		if action == Release && w.stickyKeys {
			w.keys[key] = stick
		} else {
			w.keys[key] = action
		}

		if repeated {
			action = Repeat
		}
	}

	if !w.lockKeyMods {
		mods &^= ModCapsLock | ModNumLock
	}

	if w.callbacks.key != nil {
		w.callbacks.key(w, key, scancode, action, mods)
	}
}

// isTextCodepoint reports whether a codepoint is text an application can
// insert, which excludes the C0 and C1 control characters and delete.
func isTextCodepoint(codepoint rune) bool {
	return codepoint >= 32 && (codepoint <= 126 || codepoint >= 160)
}

func (w *Window) inputChar(codepoint rune, mods ModifierKey, plain bool) {
	if !isTextCodepoint(codepoint) {
		return
	}

	if !w.lockKeyMods {
		mods &^= ModCapsLock | ModNumLock
	}

	if w.callbacks.charmods != nil {
		w.callbacks.charmods(w, codepoint, mods)
	}

	if plain {
		if w.callbacks.character != nil {
			w.callbacks.character(w, codepoint)
		}
	}
}

func (w *Window) inputScroll(xoffset, yoffset float64) {
	if w.callbacks.scroll != nil {
		w.callbacks.scroll(w, xoffset, yoffset)
	}
}

// PanCallback is a gunim change: a touchpad's swipe, in the window's pixels on both axes at once, as the content
// moves with it. coasting says the fingers have lifted and the swipe coasts on.
type PanCallback func(w *Window, dx, dy float64, coasting bool)

// PinchCallback is a gunim change: a touchpad's pinch, about the pointer. scale is how much the fingers spread since
// the last call, 1 at the start and the end, and dx and dy how far, in the window's pixels, they went together
// besides, as the content moves with them.
type PinchCallback func(w *Window, scale, dx, dy float64, phase PinchPhase)

// inputPan is a gunim change: see [PanCallback].
func (w *Window) inputPan(dx, dy float64, coasting bool) {
	if w.callbacks.pan != nil {
		w.callbacks.pan(w, dx, dy, coasting)
	}
}

// PinchPhase is a gunim change: where a touchpad's pinch is.
type PinchPhase int

// The phases of a pinch.
const (
	PinchStart PinchPhase = iota
	PinchMove
	PinchEnd
)

// TouchPhase is a gunim change: what a finger on a touch screen did.
type TouchPhase int

// The phases of a finger on a touch screen.
const (
	TouchDown TouchPhase = iota
	TouchMove
	TouchUp
	// TouchCancel calls the whole touch off, as when another window takes it.
	TouchCancel
)

// TouchCallback is a gunim change: a finger on a touch screen, in a window that takes touch (see
// [Window.SetTakesTouch]). id is the finger's while it is down, and x and y are where it is, in the window's
// pixels.
type TouchCallback func(w *Window, id int, phase TouchPhase, x, y float64)

// PadFinger is a gunim change: a finger on a touchpad, in millimetres from the pad's top left. ID is the finger's
// while it is down.
type PadFinger struct {
	ID   int
	X, Y float32
}

// PadFingersCallback is a gunim change: the fingers on a touchpad, all of them, each time the touchpad reports
// them, in a window that takes them (see [Window.SetTakesPadFingers]): none once the last lifts. width and
// height are the pad's size in millimetres.
type PadFingersCallback func(w *Window, fingers []PadFinger, width, height float32)

// SetTouchCallback is a gunim change: it sets the callback for a touch screen's fingers.
func (w *Window) SetTouchCallback(cbfun TouchCallback) (TouchCallback, error) {
	if !_glfw.initialized {
		return nil, NotInitialized
	}
	old := w.callbacks.touch
	w.callbacks.touch = cbfun
	return old, nil
}

// SetPadFingersCallback is a gunim change: it sets the callback for a touchpad's fingers.
func (w *Window) SetPadFingersCallback(cbfun PadFingersCallback) (PadFingersCallback, error) {
	if !_glfw.initialized {
		return nil, NotInitialized
	}
	old := w.callbacks.padFingers
	w.callbacks.padFingers = cbfun
	return old, nil
}

// SetTakesTouch is a gunim change: on, a touch screen's fingers in the window go to the touch callback, and
// Windows makes no mouse of them; off, as a window starts, they are the mouse. Only Windows reads them so far.
func (w *Window) SetTakesTouch(on bool) error {
	if !_glfw.initialized {
		return NotInitialized
	}
	w.takesTouch = on
	return nil
}

// SetTakesPadFingers is a gunim change: on, a touchpad's fingers go to the pad fingers callback while the window
// has the keyboard focus, beside the swipes and pinches made of them. Only Windows reads them so far.
func (w *Window) SetTakesPadFingers(on bool) error {
	if !_glfw.initialized {
		return NotInitialized
	}
	w.takesPadFingers = on
	return nil
}

func (w *Window) inputTouch(id int, phase TouchPhase, x, y float64) bool {
	if !w.takesTouch || w.callbacks.touch == nil {
		return false
	}
	w.callbacks.touch(w, id, phase, x, y)
	return true
}

func (w *Window) inputPadFingers(fingers []PadFinger, width, height float32) {
	if w.takesPadFingers && w.callbacks.padFingers != nil {
		w.callbacks.padFingers(w, fingers, width, height)
	}
}

// inputPinch is a gunim change: see [PinchCallback].
func (w *Window) inputPinch(scale, dx, dy float64, phase PinchPhase) {
	if w.callbacks.pinch != nil {
		w.callbacks.pinch(w, scale, dx, dy, phase)
	}
}

func (w *Window) inputMouseClick(button MouseButton, action Action, mods ModifierKey) {
	if button < 0 || button > MouseButtonLast {
		return
	}

	if !w.lockKeyMods {
		mods &^= ModCapsLock | ModNumLock
	}

	if action == Release && w.stickyMouseButtons {
		w.mouseButtons[button] = stick
	} else {
		w.mouseButtons[button] = action
	}

	if w.callbacks.mouseButton != nil {
		w.callbacks.mouseButton(w, button, action, mods)
	}
}

func (w *Window) inputCursorPos(xpos float64, ypos float64) {
	if w.virtualCursorPosX == xpos && w.virtualCursorPosY == ypos {
		return
	}

	w.virtualCursorPosX = xpos
	w.virtualCursorPosY = ypos

	if w.callbacks.cursorPos != nil {
		w.callbacks.cursorPos(w, xpos, ypos)
	}
}

func (w *Window) inputCursorEnter(entered bool) {
	if w.callbacks.cursorEnter != nil {
		w.callbacks.cursorEnter(w, entered)
	}
}

// inputDragOver reports files from another program dragged over the
// window: at x, y in the content area, with their paths where the
// system has told them yet, or leaving with over false.
//
// This is a gunim change.
func (w *Window) inputDragOver(x, y float64, paths []string, over bool) {
	if w.callbacks.dragOver != nil {
		w.callbacks.dragOver(w, x, y, paths, over)
	}
}

// inputCovered reports the window going out of sight while it stays
// open, or coming back, once for each change.
//
// This is a gunim change.
func (w *Window) inputCovered(covered bool) {
	if covered == w.covered {
		return
	}
	w.covered = covered
	if w.callbacks.covered != nil {
		w.callbacks.covered(w, covered)
	}
}

func (w *Window) inputDrop(paths []string) {
	if w.callbacks.drop != nil {
		w.callbacks.drop(w, paths)
	}
}

func (w *Window) centerCursorInContentArea() error {
	width, height, err := w.platformGetWindowSize()
	if err != nil {
		return err
	}
	if err := w.platformSetCursorPos(float64(width)/2.0, float64(height)/2.0); err != nil {
		return err
	}
	return nil
}

func (w *Window) GetInputMode(mode InputMode) (int, error) {
	if !_glfw.initialized {
		return 0, NotInitialized
	}
	switch mode {
	case CursorMode:
		return w.cursorMode, nil
	case StickyKeysMode:
		return boolToInt(w.stickyKeys), nil
	case StickyMouseButtonsMode:
		return boolToInt(w.stickyMouseButtons), nil
	case LockKeyMods:
		return boolToInt(w.lockKeyMods), nil
	case RawMouseMotion:
		return boolToInt(w.rawMouseMotion), nil
	default:
		return 0, fmt.Errorf("glfw: invalid input mode 0x%08X: %w", mode, InvalidEnum)
	}
}

func (w *Window) SetInputMode(mode InputMode, value int) error {
	if !_glfw.initialized {
		return NotInitialized
	}

	switch mode {
	case CursorMode:
		if value != CursorNormal && value != CursorHidden && value != CursorDisabled {
			return fmt.Errorf("glfw: invalid cursor mode 0x%08X: %w", value, InvalidEnum)
		}

		if w.cursorMode == value {
			return nil
		}

		w.cursorMode = value

		x, y, err := w.platformGetCursorPos()
		if err != nil {
			return err
		}
		w.virtualCursorPosX = x
		w.virtualCursorPosY = y

		if err := w.platformSetCursorMode(value); err != nil {
			return err
		}
		return nil

	case StickyKeysMode:
		if w.stickyKeys == intToBool(value) {
			return nil
		}

		if !intToBool(value) {
			// Release all sticky keys
			for i := Key(0); i <= KeyLast; i++ {
				if w.keys[i] == stick {
					w.keys[i] = Release
				}
			}
		}

		w.stickyKeys = intToBool(value)
		return nil

	case StickyMouseButtonsMode:
		if w.stickyMouseButtons == intToBool(value) {
			return nil
		}

		if !intToBool(value) {
			// Release all sticky mouse buttons
			for i := MouseButton(0); i <= MouseButtonLast; i++ {
				if w.mouseButtons[i] == stick {
					w.mouseButtons[i] = Release
				}
			}
		}

		w.stickyMouseButtons = intToBool(value)
		return nil

	case LockKeyMods:
		w.lockKeyMods = intToBool(value)
		return nil

	case RawMouseMotion:
		if !platformRawMouseMotionSupported() {
			return fmt.Errorf("glfw: raw mouse motion is not supported on this system: %w", PlatformError)
		}

		if w.rawMouseMotion == intToBool(value) {
			return nil
		}

		w.rawMouseMotion = intToBool(value)
		if err := w.platformSetRawMouseMotion(intToBool(value)); err != nil {
			return err
		}
		return nil

	default:
		return fmt.Errorf("glfw: invalid input mode 0x%08X: %w", mode, InvalidEnum)
	}
}

func RawMouseMotionSupported() (bool, error) {
	if !_glfw.initialized {
		return false, NotInitialized
	}
	return platformRawMouseMotionSupported(), nil
}

func GetKeyName(key Key, scancode int) (string, error) {
	if !_glfw.initialized {
		return "", NotInitialized
	}

	if key != KeyUnknown {
		if key < KeySpace || key > KeyLast {
			return "", fmt.Errorf("glfw: invalid key %d: %w", key, InvalidEnum)
		}
		if key != KeyKPEqual && (key < KeyKP0 || key > KeyKPAdd) && (key < KeyApostrophe || key > KeyWorld2) {
			return "", nil
		}
		scancode = platformGetKeyScancode(key)
	}

	return platformGetScancodeName(scancode)
}

func GetKeyScancode(key Key) (int, error) {
	if !_glfw.initialized {
		return 0, NotInitialized
	}

	if key < KeySpace || key > KeyLast {
		return 0, fmt.Errorf("glfw: invalid key %d: %w", key, InvalidEnum)
	}

	return platformGetKeyScancode(key), nil
}

func (w *Window) GetKey(key Key) (Action, error) {
	if !_glfw.initialized {
		return 0, NotInitialized
	}

	if key < KeySpace || key > KeyLast {
		return 0, fmt.Errorf("glfw: invalid key %d: %w", key, InvalidEnum)
	}

	if w.keys[key] == stick {
		// Sticky mode: release key now
		w.keys[key] = Release
		return Press, nil
	}

	return w.keys[key], nil
}

func (w *Window) GetMouseButton(button MouseButton) (Action, error) {
	if !_glfw.initialized {
		return 0, NotInitialized
	}

	if button < MouseButton1 || button > MouseButtonLast {
		return 0, fmt.Errorf("glfw: invalid mouse button %d: %w", button, InvalidEnum)
	}

	if w.mouseButtons[button] == stick {
		// Sticky mode: release mouse button now
		w.mouseButtons[button] = Release
		return Press, nil
	}

	return w.mouseButtons[button], nil
}

func (w *Window) GetCursorPos() (xpos, ypos float64, err error) {
	if !_glfw.initialized {
		return 0, 0, NotInitialized
	}

	if w.cursorMode == CursorDisabled {
		return w.virtualCursorPosX, w.virtualCursorPosY, nil
	} else {
		return w.platformGetCursorPos()
	}
}

func (w *Window) SetCursorPos(xpos, ypos float64) error {
	if !_glfw.initialized {
		return NotInitialized
	}

	if xpos != xpos || xpos < -math.MaxFloat64 || xpos > math.MaxFloat64 || ypos != ypos || ypos < -math.MaxFloat64 || ypos > math.MaxFloat64 {
		return fmt.Errorf("glfw: invalid cursor position %f %f: %w", xpos, ypos, InvalidValue)
	}

	if !w.platformWindowFocused() {
		return nil
	}

	if w.cursorMode == CursorDisabled {
		// Only update the accumulated position if the cursor is disabled
		w.virtualCursorPosX = xpos
		w.virtualCursorPosY = ypos
		return nil
	} else {
		// Update system cursor position
		return w.platformSetCursorPos(xpos, ypos)
	}
}

func CreateCursor(img image.Image, xhot, yhot int) (*Cursor, error) {
	if !_glfw.initialized {
		return nil, NotInitialized
	}

	b := img.Bounds()
	if b.Dx() <= 0 || b.Dy() <= 0 {
		return nil, fmt.Errorf("glfw: invalid image dimensions for cursor: %w", InvalidValue)
	}

	// Convert image to NRGBA.
	nrgba, ok := img.(*image.NRGBA)
	if !ok {
		nrgba = image.NewNRGBA(img.Bounds())
		draw.Draw(nrgba, nrgba.Bounds(), img, img.Bounds().Min, draw.Src)
	}

	cursor := &Cursor{}
	_glfw.cursors = append(_glfw.cursors, cursor)

	if err := cursor.platformCreateCursor(nrgba, xhot, yhot); err != nil {
		_ = cursor.Destroy()
		return nil, err
	}

	return cursor, nil
}

func CreateStandardCursor(shape StandardCursor) (*Cursor, error) {
	if !_glfw.initialized {
		return nil, NotInitialized
	}

	if shape != ArrowCursor &&
		shape != IBeamCursor &&
		shape != CrosshairCursor &&
		shape != HandCursor &&
		shape != HResizeCursor &&
		shape != VResizeCursor &&
		shape != ResizeNWSECursor &&
		shape != ResizeNESWCursor &&
		shape != ResizeAllCursor &&
		shape != NotAllowedCursor {
		return nil, fmt.Errorf("glfw: invalid standard cursor 0x%08X: %w", shape, InvalidEnum)
	}

	cursor := &Cursor{}
	_glfw.cursors = append(_glfw.cursors, cursor)

	if err := cursor.platformCreateStandardCursor(shape); err != nil {
		_ = cursor.Destroy()
		return nil, err
	}

	return cursor, nil
}

func (c *Cursor) Destroy() error {
	if !_glfw.initialized {
		return NotInitialized
	}

	if c == nil {
		return nil
	}

	// Make sure the cursor is not being used by any window
	for _, window := range _glfw.windows {
		if window.cursor == c {
			if err := window.SetCursor(nil); err != nil {
				return err
			}
		}
	}

	if err := c.platformDestroyCursor(); err != nil {
		return err
	}

	// Unlink cursor from global linked list
	for i, cursor := range _glfw.cursors {
		if cursor == c {
			copy(_glfw.cursors[i:], _glfw.cursors[i+1:])
			_glfw.cursors = _glfw.cursors[:len(_glfw.cursors)-1]
			break
		}
	}

	return nil
}

func (w *Window) SetCursor(cursor *Cursor) error {
	if !_glfw.initialized {
		return NotInitialized
	}

	w.cursor = cursor

	if err := w.platformSetCursor(cursor); err != nil {
		return err
	}
	return nil
}

func (w *Window) SetKeyCallback(cbfun KeyCallback) (KeyCallback, error) {
	if !_glfw.initialized {
		return nil, NotInitialized
	}
	old := w.callbacks.key
	w.callbacks.key = cbfun
	return old, nil
}

func (w *Window) SetCharCallback(cbfun CharCallback) (CharCallback, error) {
	if !_glfw.initialized {
		return nil, NotInitialized
	}
	old := w.callbacks.character
	w.callbacks.character = cbfun
	return old, nil
}

func (w *Window) SetCharModsCallback(cbfun CharModsCallback) (CharModsCallback, error) {
	if !_glfw.initialized {
		return nil, NotInitialized
	}
	old := w.callbacks.charmods
	w.callbacks.charmods = cbfun
	return old, nil
}

func (w *Window) SetMouseButtonCallback(cbfun MouseButtonCallback) (MouseButtonCallback, error) {
	if !_glfw.initialized {
		return nil, NotInitialized
	}
	old := w.callbacks.mouseButton
	w.callbacks.mouseButton = cbfun
	return old, nil
}

func (w *Window) SetCursorPosCallback(cbfun CursorPosCallback) (CursorPosCallback, error) {
	if !_glfw.initialized {
		return nil, NotInitialized
	}
	old := w.callbacks.cursorPos
	w.callbacks.cursorPos = cbfun
	return old, nil
}

func (w *Window) SetCursorEnterCallback(cbfun CursorEnterCallback) (CursorEnterCallback, error) {
	if !_glfw.initialized {
		return nil, NotInitialized
	}
	old := w.callbacks.cursorEnter
	w.callbacks.cursorEnter = cbfun
	return old, nil
}

func (w *Window) SetScrollCallback(cbfun ScrollCallback) (ScrollCallback, error) {
	if !_glfw.initialized {
		return nil, NotInitialized
	}
	old := w.callbacks.scroll
	w.callbacks.scroll = cbfun
	return old, nil
}

// SetPanCallback is a gunim change: it sets the callback for a touchpad's swipe where the system tells it apart
// from a wheel, which is on Windows through DirectManipulation. Such a swipe comes to it in place of the scroll
// callback.
func (w *Window) SetPanCallback(cbfun PanCallback) (PanCallback, error) {
	if !_glfw.initialized {
		return nil, NotInitialized
	}
	old := w.callbacks.pan
	w.callbacks.pan = cbfun
	return old, nil
}

// SetPinchCallback is a gunim change: it sets the callback for a touchpad's pinch, where a swipe goes to the pan
// callback.
func (w *Window) SetPinchCallback(cbfun PinchCallback) (PinchCallback, error) {
	if !_glfw.initialized {
		return nil, NotInitialized
	}
	old := w.callbacks.pinch
	w.callbacks.pinch = cbfun
	return old, nil
}

func (w *Window) SetDropCallback(cbfun DropCallback) (DropCallback, error) {
	if !_glfw.initialized {
		return nil, NotInitialized
	}
	old := w.callbacks.drop
	w.callbacks.drop = cbfun
	return old, nil
}

// CoveredCallback hears the window go out of sight while it stays open,
// and come back: covered whole by other windows, on another virtual
// desktop or workspace, or, where the system says, on a screen that is
// off or locked. A window minimized hears the [IconifyCallback]
// instead.
//
// This is a gunim change.
type CoveredCallback func(w *Window, covered bool)

// SetCoveredCallback sets the callback that hears the window go out of
// sight and come back.
//
// This is a gunim change.
func (w *Window) SetCoveredCallback(cbfun CoveredCallback) (CoveredCallback, error) {
	if !_glfw.initialized {
		return nil, NotInitialized
	}
	old := w.callbacks.covered
	w.callbacks.covered = cbfun
	return old, nil
}

// DragOverCallback hears files from another program, such as a file
// manager, dragged over the window: over at x, y in the content area,
// with the files' paths once the system has told them, which may be a
// moment after the drag arrives, and over false as the drag leaves
// with no drop. A drop arrives at the [DropCallback], with no leave
// before it.
//
// This is a gunim change.
type DragOverCallback func(w *Window, x, y float64, paths []string, over bool)

// SetDragOverCallback sets the callback that hears files dragged over
// the window.
//
// This is a gunim change.
func (w *Window) SetDragOverCallback(cbfun DragOverCallback) (DragOverCallback, error) {
	if !_glfw.initialized {
		return nil, NotInitialized
	}
	old := w.callbacks.dragOver
	w.callbacks.dragOver = cbfun
	return old, nil
}

func (w *Window) SetClipboardString(str string) error {
	if !_glfw.initialized {
		return NotInitialized
	}
	return platformSetClipboardString(str)
}

func GetClipboardString() (string, error) {
	if !_glfw.initialized {
		return "", NotInitialized
	}
	return platformGetClipboardString()
}

// GetClipboardImage returns the picture on the clipboard, or nil when it holds none. It only copies what is there, as
// it runs on the main thread: [ClipboardImage.PNG] does the slow part. A picture of more than [MaxClipboardImage] bytes
// is [ErrClipboardImageTooLarge], and isn't copied.
func GetClipboardImage() (*ClipboardImage, error) {
	if !_glfw.initialized {
		return nil, NotInitialized
	}
	return platformGetClipboardImage()
}

package driver

import (
	"errors"
	"time"
)

// Share is what an application hands to other applications through the
// system's share sheet, as a phone's Share button does: text, files, or
// both.
type Share struct {
	// Text is text to share, such as a message or a link.
	Text string
	// Subject is a title for it, as an email's subject line, where the
	// receiving application takes one.
	Subject string
	// Paths are files to share. The receiving application reads them
	// while the share sheet hands them over, and for a while after, so
	// they must stay where they are.
	Paths []string
	// Served are files to share that the receiving application reads from
	// this one.
	Served []*Served
}

// A Sharer is a [Window] that shows the system's share sheet. Share
// shows the sheet over the window with what s holds, and returns once
// the system has taken it; the user picks where it goes, or closes the
// sheet. It may be called from any goroutine but the main one.
type Sharer interface {
	Share(s Share) error
}

// ErrNoSharer is returned where the platform has no share sheet gunim
// can show.
var ErrNoSharer = errors.New("driver: no share sheet on this platform")

// A Vibrator is a [Window] on a device with a vibration motor, as a
// phone has. Vibrate runs the motor in pattern: on for the first
// duration, off for the next, on for the one after, and so on, as the
// web's navigator.vibrate does. A call stops any pattern still running,
// and one with no pattern only stops it. It returns at once.
type Vibrator interface {
	Vibrate(pattern ...time.Duration) error
}

// ErrNoVibrator is returned where the device has no vibration motor
// gunim can run.
var ErrNoVibrator = errors.New("driver: no vibration motor on this device")

// An Awaker is a [Window] that keeps the screen on past the system's
// timeout. KeepAwake(true) holds it on while the window shows, and
// KeepAwake(false) lets it sleep again. The window's closing lets it go
// too.
type Awaker interface {
	KeepAwake(on bool) error
}

// ErrNoAwaker is returned where gunim cannot keep the platform's screen
// on.
var ErrNoAwaker = errors.New("driver: no way to keep the screen on here")

// A BarInker is a [Window] that a phone's status and navigation bars stand
// over. BarInk(true) has them draw their clock and icons in a dark ink, to
// show on a light page under them, and BarInk(false) in a light ink, to show
// on a dark one, as they do until a window says.
type BarInker interface {
	BarInk(dark bool) error
}

// ErrNoBarInker is returned where the platform draws no bars over the
// window.
var ErrNoBarInker = errors.New("driver: no system bars over the window here")

// A Securer is a [Window] that can keep what it shows to the screen alone:
// out of screenshots and recordings, of the picture the system's list of
// programs shows, and of screens shared or cast. Secure(true) has taken
// effect as it returns. It lasts until Secure(false) or the window's
// closing.
type Securer interface {
	Secure(on bool) error
}

// ErrNoSecurer is returned where gunim cannot keep what a window shows to
// the screen.
var ErrNoSecurer = errors.New("driver: no way to keep a window out of screenshots on this platform")

// ErrOverlaysStay is returned by Secure where the window is kept out of
// screenshots, and other programs may draw over it.
var ErrOverlaysStay = errors.New("driver: other programs may draw over the window")

// A FingerTaker is a [Window] on a touch screen that can take more than
// one finger at once. TakeFingers on sends every finger of a touch that
// starts in the window as [input.Finger], a second one in place of a
// pinch, with the first finger's FingerDown ahead of its press, and the
// first finger drives the pointer as well; off gives pinches back.
type FingerTaker interface {
	TakeFingers(on bool) error
}

// ErrNoFingers is returned where the window has no touch screen gunim
// reads more than one finger of.
var ErrNoFingers = errors.New("driver: no multi-touch screen")

// A PadFingerTaker is a [Window] that can read where each finger on a
// touchpad is. TakePadFingers on sends them as [input.PadFinger] while
// the window has the keyboard focus, beside the swipes and pinches the
// system makes of them; off stops them.
type PadFingerTaker interface {
	TakePadFingers(on bool) error
}

// ErrNoPadFingers is returned where gunim reads no touchpad's fingers.
var ErrNoPadFingers = errors.New("driver: no touchpad's fingers")

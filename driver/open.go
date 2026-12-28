package driver

import (
	"errors"
	"image"
	"image/color"
	"math"
	"strconv"
	"time"

	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
)

// A CursorSetter is a [Window] that can change the pointer's shape
// while the pointer is over it.
type CursorSetter interface {
	SetCursor(c input.Cursor)
}

// ErrNoDriver is returned when no platform driver is built in for the
// operating system gunim is running on.
var ErrNoDriver = errors.New("driver: no platform driver for this operating system")

// A TextInputter is a [Window] that can be told when the application is
// taking text, so the platform's input method composes into it: it
// holds the key presses it needs while the user composes, and reports
// the composition as [github.com/marrasen/gunim/input.Composing] and the
// result as [github.com/marrasen/gunim/input.TextInput]. Setting it false ends any composition.
type TextInputter interface {
	SetTextInput(active bool)
}

// A TextStater is a [Window] that keeps a copy of the focused text
// node's state, so it can answer an input method that asks about the
// text, as a phone's keyboard does, at once. The engine calls
// SetTextState when the state changes, and with nil when the focus
// moves to a node that keeps no text.
//
// The driver sends the input method's changes as
// [github.com/marrasen/gunim/input.TextEdit], numbered from 1. seq is
// the number of the last edit the state includes. A state with seq
// behind the driver's latest edit is out of date: the edits after it
// are still on their way to the node. A state with seq level with it
// that differs from the copy is a change the node made, such as text
// set by the program, and the input method starts over from it.
//
// The engine calls SetTextState as soon as it has handled the event that changed
// the state, and for a change it makes on its own at the next frame.
type TextStater interface {
	SetTextState(s *input.TextState, seq uint64)
}

// A KeyClaimer is a [Window] the platform keeps some keys from, as a
// browser keeps Ctrl+R to reload the page, and that can have them while
// the node with the keyboard claims them, as a terminal does. The engine
// calls SetKeysClaimed where the claim changes: as the focus moves, as
// soon as it has handled a key or a press, and after a frame. A platform
// that keeps no keys from a window has no need of it.
type KeyClaimer interface {
	SetKeysClaimed(on bool)
}

// A RawTexter is a [TextInputter] that hears whether the text taken is to
// stay as it is typed, as a shell's commands are, with nothing corrected
// or capitalized and no words offered. The engine calls SetTextRaw where
// that changes: before the text input it goes for turns on, and while it
// is on. It starts out false. For a node that keeps a text of its own
// [TextStater]'s state says it too.
type RawTexter interface {
	SetTextRaw(on bool)
}

// A TextBoxPlacer is a [CaretPlacer] that also hears where the node the
// caret is in lies, in logical pixels of window space, as a text field's
// bounds, so it can keep the whole field in view above a keyboard on the
// screen. The engine tells it after a frame where the bounds moved.
type TextBoxPlacer interface {
	SetTextBox(r geom.Rect)
}

// NowPlaying is what a media application plays, for the system's media
// controls.
type NowPlaying struct {
	Title, Artist, Album string
	// Cover is the artwork, as PNG or JPEG, or nil.
	Cover []byte
	// Length is how long it lasts, zero where that is unknown, and
	// Position how far it has played, as of now. The controls' bar
	// seeks only what has a length.
	Length, Position time.Duration
	Playing          bool
	// Linger is how long the controls stay while it is paused, counted
	// from this SetNowPlaying, or zero for as long as the application
	// leaves them. The system takes them away itself, so they go on time
	// also where it has frozen the application, as Android does one in
	// the background. Only the controls go: the application is not told,
	// and its media session stays until SetNowPlaying(nil). On Android the
	// paused notification gets it through
	// Notification.Builder.setTimeoutAfter; a desktop ignores it.
	Linger time.Duration
	// Elsewhere is true where the sound plays on another device, which
	// the application controls, and not on this one. The controls then
	// leave this device's own audio alone: on Android the session takes
	// no audio focus, so other players go on playing, and it pauses
	// neither when another player starts, nor for a call, nor when
	// headphones are unplugged. Android 12 and later start no
	// foreground service while the application is in the background, as
	// when its sound starts to play on the other device: the controls
	// then show as a notification alone, Android may stop the
	// application, and the next SetNowPlaying tries the foreground again.
	// Android sends a headset's buttons to the application that played
	// sound on the device last, so they don't reach such a session.
	// A desktop's controls take no focus, and show such a session as any
	// other.
	Elsewhere bool
}

// A NowPlayer is a [Driver] that shows what an application plays in the
// system's media controls, as a phone's lock screen, its quick settings
// and its notifications do, and a desktop's media panel, and on a phone
// keeps the application running while it plays unseen. The controls' buttons arrive at the application's main
// window as the media keys of package input, and a move along the
// controls' bar as [input.MediaSeek]. They show what is paused as well
// as what plays. SetNowPlaying with nil takes the controls away, and at
// start a notification an earlier process left.
type NowPlayer interface {
	SetNowPlaying(np *NowPlaying) error
}

// ErrNotKept is what [NowPlayingWatcher.WatchNowPlaying] hears, wrapped
// with the system's own words, where the system refused to keep the
// application running while it plays unseen.
var ErrNotKept = errors.New("driver: the system does not keep the application running while it plays")

// A NowPlayingWatcher is a [NowPlayer] that tells whether the system
// keeps the application running while it plays. Android 12 and later
// start no foreground service, and let none go back to the foreground,
// while the application is in the background, apart from some cases of
// their own; one that plays on without it is stopped, or cut off from the
// network, a minute or so later.
type NowPlayingWatcher interface {
	// WatchNowPlaying has fn hear each change, on a goroutine of the
	// driver's, one call at a time: an error that wraps ErrNotKept where
	// the system refused to keep the application running while what
	// SetNowPlaying shows plays, and nil once it keeps it, or once
	// nothing plays. fn hears the last change at once, and nothing
	// before the first. A call that has begun as stop is called goes on.
	WatchNowPlaying(fn func(error)) (stop func())
}

// Permission is something the user grants an application, where the
// system has the user grant it, as a phone's does.
type Permission int

// The permissions.
const (
	// PermissionMusic reads the user's music and other sound files.
	PermissionMusic Permission = iota + 1
	// PermissionMicrophone records from the microphone, as package
	// audio/speaker does through AAudio with Options.Record set.
	PermissionMicrophone
	// PermissionNotifications shows messages, as [Notifier] does.
	PermissionNotifications
	// PermissionCamera sees through the camera, as [Camera] does.
	PermissionCamera
	// PermissionPhotos reads the user's photos and videos, as a phone's
	// gallery holds them. On Android 14 and later the user may grant it in
	// part, letting the application see only the photos they pick: see
	// [Access]. The prompt that asks for it again lets them pick others.
	// Android 13 and later grant photos and videos apart: its access is all
	// where photos are granted whole, and [PermissionVideos] tells the
	// videos'. Videos alone granted, through PermissionVideos, leave photos
	// none, or limited where the user picked some, so asking for photos
	// asks again.
	PermissionPhotos
	// PermissionMediaLocation reads where a photo was taken. Without it,
	// Android takes the place out of the photo's bytes as the
	// application reads them; see [MediaReader].
	PermissionMediaLocation
	// PermissionVideos reads the user's videos, apart from their photos,
	// for gunimapk's -permissions videos or photos. Its access is all where
	// the user lets the application see all their videos, and on Android 14
	// and later limited where they let it see only the photos and videos
	// they pick: Android grants those picked as one, whatever their kind,
	// so the application finds which are videos as it reads them. Before
	// Android 13, which grants photos and videos together, it is granted as
	// [PermissionPhotos] is. Asked for alone, from Android 13, the prompt
	// asks for videos alone.
	PermissionVideos
)

// A Permitter is a [Driver] whose system has the user grant
// permissions. Permitted reports whether p is granted. Ask asks the
// user for p, where it is not granted and the user has not refused it
// for good, and blocks until they answer; it returns whether p is
// granted. Ask is called from a goroutine of the application's, never
// the main one.
type Permitter interface {
	Permitted(p Permission) bool
	Ask(p Permission) bool
}

// Access is how much of what a permission covers the user lets the
// application see.
type Access int

// The answers.
const (
	// AccessNone lets the application see nothing.
	AccessNone Access = iota
	// AccessLimited lets it see only what the user picked, as the photos
	// chosen in Android's prompt, and nothing added later, as photos taken
	// after. The user may pick others when it asks again, and Android may
	// end the access to some of them on its own.
	AccessLimited
	// AccessAll lets it see all of it, what is added later too.
	AccessAll
)

// String returns the answer's name, as "limited".
func (a Access) String() string {
	switch a {
	case AccessNone:
		return "none"
	case AccessLimited:
		return "limited"
	case AccessAll:
		return "all"
	}
	return "access(" + strconv.Itoa(int(a)) + ")"
}

// An Accesser is a [Permitter] whose user may grant a permission in
// part, as Android 14 and later let them grant [PermissionPhotos] for the
// photos they pick. Access reports how much of p is granted, without
// asking, at any time, as the user may change it in the system's settings
// while the application runs: for a permission that cannot be granted in
// part, AccessAll where Permitted and AccessNone where not. Permitted is
// true for AccessAll alone. AskAccess asks the user for all of ps in one
// prompt, as Android asks for photos and their places together, also
// where some are granted in part, so that the user may pick others; it
// blocks until they answer and returns the access to each of ps, in
// order. It is called from a goroutine of the application's, never the
// main one.
type Accesser interface {
	Permitter
	Access(p Permission) Access
	AskAccess(ps ...Permission) []Access
}

// UserFolder is a kind of folder the user keeps their things in.
type UserFolder int

// The user's folders.
const (
	// FolderMusic is where the user keeps their music.
	FolderMusic UserFolder = iota + 1
)

// A FolderFinder is a [Driver] that says where the user keeps things.
// UserFolder returns the folder of kind f, or "" where there is none.
type FolderFinder interface {
	UserFolder(f UserFolder) string
}

// A SafeAreaer is a [Window] the system draws over in part, as a
// phone's status bar, navigation bar and camera cutout lie over an
// application drawn to the screen's edges. SafeArea returns how far in
// from each of the window's edges, in logical pixels, its content should
// keep clear; its background still runs to the edges. A driver sends
// [Redraw] as the area changes.
type SafeAreaer interface {
	Window
	SafeArea() geom.Insets
}

// A KeyboardCoverer is a [Window] a keyboard on the screen can cover,
// as a phone's soft keyboard covers the bottom of an application.
// KeyboardCover returns how far up from the window's bottom edge the
// keyboard reaches, in logical pixels, and 0 while it is down. It
// follows the keyboard as it slides, and a driver sends [Redraw] as it
// changes.
type KeyboardCoverer interface {
	Window
	KeyboardCover() float32
}

// A Buzzer is a [Window] on a device that can buzz, as a phone does. The
// engine calls Buzz as a finger held still becomes a long press.
type Buzzer interface {
	Buzz()
}

// A KeyboardShower is a [Window] with a keyboard on the screen, as a
// phone has. The engine calls ShowKeyboard when a press is let go on the
// focused node while it takes text, as a tap on a text field asks for
// the keyboard. Text input turning on leaves the keyboard down, so a
// field focused as a window opens waits for its tap, and turning off
// puts it away.
type KeyboardShower interface {
	ShowKeyboard()
}

// A CaretPlacer is a [Window] that can tell the platform's input method
// where the text caret is, in logical pixels of window space, so its
// candidate window opens beside the text being composed.
type CaretPlacer interface {
	SetTextCaret(r geom.Rect)
}

// Redraw is sent on [Window.Input] when the window needs drawing again
// with no input behind it: after a resize, a move to another monitor,
// or the display server asking for the contents back.
type Redraw struct{}

// A FrameBeginner is a [Window] that hears when the engine starts
// building each frame it presents, so its figures can time the whole
// frame, from the engine's step to the screen, and tell a frame that took
// long from one that started after a rest. at is when the engine started;
// the frame it starts reaches [Window.Present] next. It is called on the
// window's own goroutine, and must not block.
type FrameBeginner interface {
	BeginFrame(at time.Time)
}

// A Placer is a popup [Window] that can move and resize: to fit new
// content, or to follow its anchor. anchor is in the parent's logical
// space, as in [Options], and size is in logical pixels.
//
// Place may return before the window has moved. The frame handed to
// [Window.Present] next is then drawn once it has, and Present returns
// what went wrong in the move.
type Placer interface {
	Place(anchor geom.Rect, size geom.Size) error
}

// A Shadower is a popup [Window] that takes note of how much of its edges holds only a shadow, in logical pixels, as
// [Options].Shadow says it for a window that opens. The engine tells it before the [Placer.Place] it goes for.
type Shadower interface {
	SetShadow(in geom.Insets)
}

// A PointerRegioner is a popup [Window] that can take the pointer on part of itself only, so the pointer goes to
// the window under the rest: a menu whose window reaches past its card, for the shadow, over the menu bar that opened
// it, leaves the bar its hover and clicks. rects are in the window's logical pixels; nil gives the whole window the
// pointer again, and an empty, non-nil rects none of it.
//
// On X11 it is the window's input shape. On Windows the window tells the system the point is not its own, which
// passes the pointer to a window of the same program under it, but not to another program's. macOS has no such
// region, and the whole window goes on taking the pointer there.
type PointerRegioner interface {
	SetPointerRegion(rects []geom.Rect)
}

// A Recycler is a popup [Window] that can be hidden and shown again,
// so a popup that opens often, such as a menu or a palette, need not
// make a window and its surface each time: on Windows that is the
// larger part of opening one. Hide takes the window off the screen,
// keeping it; Show puts it back where Place last put it.
//
// Show may return before the window shows, as [Placer.Place] may. Hide
// then returns the error of a Place or Show that failed with no frame
// presented since. A window whose Hide returns an error is not kept.
type Recycler interface {
	Hide() error
	Show() error
}

// A Releaser is a [Window] that tells when it is done with a frame's
// ops, apart from when the frame is shown: one token on Released for
// each frame handed to Present, once it has drawn it, before it waits
// for the screen, and before the frame's [Frame] on Presented. The
// engine then builds the next frame while this one waits to be shown,
// with at most two frames handed and not yet shown, and records into a
// frame's buffers only once that frame is released. So Present takes a
// second frame while the first is still on its way, and a frame being
// built overlaps the one being drawn. A Window that is no Releaser lets
// a frame's ops go when it shows the frame, and is handed one frame at
// a time.
type Releaser interface {
	Released() <-chan struct{}
}

// An Unseen [Window] shows nothing on any screen, as a window of an app run on a server with no display. The engine
// steps and lays out its frames as for any window, and paints one only when something reads what it drew, as gunim's
// Client.Access does. It calls Built once for each frame it builds, painted or not, and the window reports that
// frame on Presented. Present only hands over a frame to read, and nothing reports it. Commands applied to the
// window see where the last painted frame drew things.
type Unseen interface {
	Built()
}

// A ClockHolder is a [Window] that draws by the engine's held clock where told to (gunim's HeldClock). What the
// window draws differently as time passes, as a mask drawn stretched while its size changes and sharp once it
// settles, then goes by the frames' held time, and the window draws no frame of its own on the wall clock, so the
// frames drawn are the same however long they took.
type ClockHolder interface {
	// HoldClock stamps the frames presented from now on with the held time now. A zero now gives the window back
	// to the wall clock. It is called on the goroutine that calls Present.
	HoldClock(now time.Time)
}

// WindowFocus is sent on [Window.Input] when the window gains or loses
// the keyboard.
type WindowFocus struct{ Focused bool }

// WindowShown is sent on [Window.Input] when the window can no longer
// be seen, or can be again: minimized and restored on a desktop, or its
// application sent to the background and brought back on a phone.
type WindowShown struct{ Shown bool }

// FilesOpened is sent on [Window.Input] when another application hands
// this one files to open. The engine turns it into
// [github.com/marrasen/gunim/input.FilesOpened]. A driver keeps the
// files that start the application for the first window that opens, so
// they arrive at start as well as while it runs.
type FilesOpened struct{ Paths []string }

// StreamsOpened is sent on [Window.Input] in place of [FilesOpened] where
// the application reads the files as they come. The engine turns it into
// [github.com/marrasen/gunim/input.StreamsOpened].
type StreamsOpened struct{ Streams []*input.Stream }

// WindowCovered is sent on [Window.Input] as the window goes out of
// sight while it stays open, or comes back: covered whole by other
// windows, on another virtual desktop or workspace, or on a screen that
// is off, asleep or locked. The window draws nothing while covered, and
// the application goes on as before, so music plays on under other
// windows; a window put away, minimized, is [WindowShown]'s.
type WindowCovered struct{ Covered bool }

// FilesOver is sent on [Window.Input] each time files from another
// program, such as a file manager, move while dragged over the window:
// at Pos, in logical pixels, with their Paths once the system has told
// them, which may be a moment after the drag arrives. Mods are the
// modifier keys held. FilesLeft is sent as the drag leaves with no
// drop; a drop arrives as an [input.Drop] with its Paths. A browser tells
// no paths, and its drop carries [input.Files] with the files' Streams.
type FilesOver struct {
	Pos   geom.Point
	Paths []string
	Mods  input.Mods
}

// FilesLeft is sent on [Window.Input] as files dragged over the window
// leave it with no drop.
type FilesLeft struct{}

// A Positioner is a [Window] that says where its content sits on the
// screen: the top-left corner of what it draws, in device pixels, so a
// screenshot can put a popup where it shows over its parent.
type Positioner interface {
	ContentOrigin() (image.Point, error)
}

// Shooter is a [Window] that can hand over what it draws: fn receives
// the next frame's pixels, the right way up, on a goroutine of the
// driver's. A driver that draws nothing, such as the offscreen one,
// does not implement it.
type Shooter interface {
	Shoot(fn func(*image.RGBA))
}

// CloseAsked is sent on [Window.Input] when the user asks to close the
// window: its close button, or the system's keys for closing one. The
// window stays open, for the engine to close or keep.
type CloseAsked struct{}

// A CloseAsker is a [Window] the user can close with the application
// having no say, as a browser closes a page. While told on, the platform
// asks the user itself first, and sends no [CloseAsked].
type CloseAsker interface {
	SetCloseAsks(on bool)
}

// FullScreenLeft is sent on [Window.Input] when a window the application
// asked to fill the screen does not, with the application still wanting
// it: the user left, or the system refused. Where several windows share
// the screen, as in a browser's page, each of them hears it.
type FullScreenLeft struct{}

// A Backgrounder is a [Window] the engine tells the colour under its
// frame: what shows where the frame paints nothing and its first op
// leaves the window uncovered. Its alpha is how opaque that is, as for
// a window fading in, and zero leaves the window clear there.
type Backgrounder interface {
	SetBackground(c color.NRGBA)
}

// A Fader is a [Window] the engine tells how opaque it is drawing the
// window, below 1 as the window fades in as it opens or out as it
// leaves, and how large, about its middle, as it grows and shrinks
// meanwhile. What the driver draws round the window, such as a shadow,
// fades and shrinks with it; what the system draws, which cannot, the
// driver can hide.
type Fader interface {
	SetFade(opacity, scale float32)
}

// An Outliner is a [Window] that says what shape it shows: the radius its
// corners are cut to and the edge it leaves for a border, both in logical
// pixels and 0 for none, and whether it can show what is behind it. The
// engine draws a fading window's background inside that shape, so the
// window fades and shrinks whole.
type Outliner interface {
	Outline() (radius, edge float32, blends bool)
}

// A Transparent is a [Window] that can say whether it shows what is
// behind it wherever nothing is painted. A popup is transparent where
// the display server can blend windows.
type Transparent interface {
	Transparent() bool
}

// A Screener is a [Window] that knows where it is on the screen. It
// turns a point in its own logical space into screen coordinates, and
// back, so a drag can go from one window to another.
type Screener interface {
	ToScreen(p geom.Point) geom.Point
	FromScreen(p geom.Point) geom.Point
}

// A DragOuter is a [Window] that can hand a drag the pointer is
// carrying, with a button down in it, to other programs, as files.
// DragOut returns at once, and the window reports the end on
// [Window.Input] as [DragOutEnded].
type DragOuter interface {
	DragOut(paths []string) error
}

// DragOutEnded is sent on [Window.Input] when a drag handed to other
// programs ends. Taken says whether a program took the drop.
type DragOutEnded struct {
	Taken bool
	// Back says the pointer came back over a window of the application with the button still down, so the window
	// that started the drag carries it on, and At is where the pointer is, in the window's logical space.
	Back bool
	At   geom.Point
}

// An AccessPublisher is a [Window] that tells assistive technology,
// such as a screen reader, what the window holds. AccessWanted reports
// whether anything is listening, so the engine gathers the tree only
// then. PublishAccess takes the tree as the last frame drew it; it
// belongs to the publisher from then on. A screen reader's requests
// come back on [Window.Input] as [access.Request].
type AccessPublisher interface {
	AccessWanted() bool
	PublishAccess(t *access.Tree)
}

// An Announcer is a [Window] that has a screen reader say something that shows nowhere as a node, such as a change
// the user did not make: "You're up to date". Announce reports whether it passed the words on to a screen reader. It
// is safe to call from any goroutine.
type Announcer interface {
	Announce(text string) bool
}

// A Titler is a [Window] whose title the application can change, as
// the platform shows it on the title bar and in the task switcher.
type Titler interface {
	SetTitle(title string)
}

// A FullScreener is a [Window] that can fill its monitor, without the
// platform's frame, and go back to the size and place it had. Where the
// user can leave it, as in a browser, or the system refuse it, FullScreen
// says how it is, and the driver sends [Redraw] as that changes, and
// [FullScreenLeft] as it ends with the application still wanting it.
type FullScreener interface {
	SetFullScreen(on bool)
	FullScreen() bool
}

// An Attender is a [Window] that can ask for the user's attention
// without taking the keyboard, as a terminal does for a bell in a
// window the user is not looking at: the platform flashes it in the
// task bar, or bounces it in the dock.
type Attender interface {
	RequestAttention()
}

// A Cloaker is a [Window] that can be taken off the screen while it
// stays open, out of the pointer's way, and put back as it was: on
// Windows cloaked, as the system does a window on another desktop,
// keeping its button on the task bar; elsewhere hidden.
type Cloaker interface {
	SetCloaked(on bool)
}

// A Fronter is a [Window] that can come to the front with the keyboard,
// shown again first if it was minimized: one of an application's
// windows the user asked for from another. Where the platform keeps a
// program in the background from taking the keyboard, it asks for the
// user's attention instead.
type Fronter interface {
	ToFront()
}

// A Framer is a [Window] opened with [Options.Chromeless]: its
// application draws the title bar, and the system goes on moving,
// sizing and maximizing it as it would by its own.
type Framer interface {
	// Chromeless reports whether the system's title bar is gone. It is
	// false where a system keeps its own, as macOS does for now, and
	// the application then draws none.
	Chromeless() bool
	// SetTitleBar says which parts of the window are title bar with
	// nothing on them, where a press moves the window and a double
	// click maximizes it, and where the maximize button is, in logical
	// pixels in the window's space. The system asks about a point at
	// once, on its own thread, and is answered from these.
	SetTitleBar(caption []geom.Rect, maximize geom.Rect)
	// NativeFrame reports whether the system moves and sizes the window
	// from the title bar and the edges itself, as Windows does. Where it
	// does not, the engine starts moves and resizes with StartMove and
	// StartResize, and maximizes on a double click.
	NativeFrame() bool
	StartMove() error
	StartResize(e Edge) error
	Minimize() error
	SetMaximized(on bool) error
	Maximized() bool
}

// A Pinner is a [Window] that can be kept above other windows.
type Pinner interface {
	SetPinned(on bool) error
}

// A NativeWindow is a [Window] that can hand out the system's own window behind it, for a window of the system's to
// sit inside it, as a plugin's editor does.
type NativeWindow interface {
	// NativeHandle returns the system's window: an HWND on Windows, an X11 window's ID on Linux, and the window's
	// content view, an NSView, on macOS.
	NativeHandle() (uintptr, error)
}

// A Reshaper is a [Window] the application can grow and shrink from code, as when a panel opens at its side.
type Reshaper interface {
	// Reshape moves each of the window's edges out by by, in logical pixels, or in where a side is negative: Left
	// grows it leftwards. Where that takes it off its monitor's work area, the window moves whole to keep on it.
	Reshape(by geom.Insets) error
}

// A MinSizer is a [Window] that keeps a least size, which the user cannot size it under.
type MinSizer interface {
	// SetMinSize sets the least size in the logical pixels the window's content is laid out in, and grows the window
	// to it where it is smaller. The limit follows the monitor's scale and the window's zoom, and is capped at the
	// monitor's work area. Zero sets none, and a negative side counts as zero.
	SetMinSize(s geom.Size) error
}

// MoveStarted is sent on [Window.Input] when the user starts moving or sizing the window by its frame or its title
// bar, where the system takes the press that starts it for itself. It closes what a press outside would.
type MoveStarted struct{}

// A PopupRoomer is a [Window] that says how much room the screen leaves round a rectangle in its own logical space,
// for a popup attached there: to the edges of the work area of the monitor under it.
type PopupRoomer interface {
	PopupRoom(anchor geom.Rect) Room
}

// Room is the room, in logical pixels, from a popup's anchor to the edges of the screen's work area: below its bottom
// and above its top, and right and left of its left edge, where a popup starts.
type Room struct {
	Below, Above, Left, Right float32
}

// NoRoomLimit is the room where nothing says where the screen ends.
var NoRoomLimit = Room{
	Below: float32(math.Inf(1)), Above: float32(math.Inf(1)), Left: float32(math.Inf(1)), Right: float32(math.Inf(1)),
}

// Border is the thin line round the edge of a window opened with [Options.Chromeless], where the platform draws one,
// as Windows 11 does. Its zero value is the system's own.
type Border struct {
	// Color is the line's colour while the window is active. Its zero value is the system's.
	Color color.NRGBA
	// Inactive is its colour while another window is active. Its zero value is Color.
	Inactive color.NRGBA
	// Width is the line's width in logical pixels, taken from the window's edge. Its zero value is one. Where the
	// system draws the line, it is always one pixel wide.
	Width float32
	// None draws no line, and the window's content reaches its edge.
	None bool
	// Transition is how long a change of colour or width takes, eased, whether the application changes the border or
	// the window is activated. Its zero value is [BorderTransition], and a negative one changes at once.
	Transition time.Duration
}

// BorderTransition is how long a [Border] takes to change when its Transition is zero.
const BorderTransition = 150 * time.Millisecond

// A Borderer is a [Window] whose [Border] the application can set.
type Borderer interface {
	SetBorder(b Border)
}

// Edge is an edge or corner of a window, to size it by.
type Edge uint8

// The edges and corners, clockwise from the top left.
const (
	EdgeTopLeft Edge = iota
	EdgeTop
	EdgeTopRight
	EdgeRight
	EdgeBottomRight
	EdgeBottom
	EdgeBottomLeft
	EdgeLeft
)

// WindowMaximized is sent on [Window.Input] when the window is
// maximized or restored.
type WindowMaximized struct{ Maximized bool }

// Command phone is a program laid out for a phone held upright: a bar of three places along the bottom, which
// stands as a rail down the left in a window 600 or more wide. The inbox has a top bar whose actions fold into a menu
// in a narrow window, which lifts as the list scrolls and tints as messages are selected, and a row of filter chips
// under it. The inbox refreshes as it is pulled down, and every
// third refresh fails. The second place opens a bottom sheet with a field and a long list, which drags between half
// and full and closes by a fling down, a tap above it or Back. The text is as large as the user has it in the
// system's settings. The third place shows how much of the user's photos the program may see, and asks for them, or
// for others where the user picked some, as Android 14 and later let them; it reads the phone's media store, a page of
// rows at a time, and the bytes of the newest photo. Its camera button has the phone's own camera app take a photo,
// which comes back to the program also where Android ended it while the camera showed. Its switch has the system run the program as new photos or videos
// come, over a network the user pays nothing more for, and every hour too, from Android 14.
//
//	go run ./example/phone -size 390x800
//	go run ./tools/gunimapk -run -name Phone -permissions photos,media-location,work,boot ./example/phone
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/theme"
	"github.com/marrasen/gunim/widget"
)

func main() {
	var w, h int
	size := flag.String("size", "390x800", "the window's size, as WIDTHxHEIGHT")
	flag.Parse()
	if _, err := fmt.Sscanf(*size, "%dx%d", &w, &h); err != nil {
		log.Fatalf("-size %q: %v", *size, err)
	}
	if err := run(geom.Sz(float32(w), float32(h))); err != nil {
		log.Fatal(err)
	}
}

// look is the theme for the user's settings.
func look(l gunim.SystemLook, err error) theme.Theme {
	if err != nil {
		return widget.Dark().With(widget.Touch()...)
	}
	base := widget.Light()
	if l.Dark {
		base = widget.Dark()
	}
	return widget.ForLook(base.With(widget.Touch()...), l)
}

// asked is a refresh the user asked for, and answer the program's answer to it.
type asked struct{ N int }

type answer struct {
	N      int
	Failed bool
	At     time.Time
	// Photos says the answer is how much of the user's photos the program may see, and of their places.
	Photos         bool
	Access, Places gunim.Access
	// Store says the answer is what the program read of the media store.
	Store bool
	Read  string
	// Taken says the answer is what came of a photo the camera app took, in Took.
	Taken bool
	Took  string
	// Uploads says the answer is what the switch to upload by themselves did, in Says.
	Uploads bool
	On      bool
	Says    string
}

// photoAsk is the user asking to let the program see their photos, and photoRead the program reading how much it may.
type (
	photoAsk  struct{}
	photoRead struct{}
	// storeRead is the user asking the program to read the media store.
	storeRead struct{}
	// photoTake is the user asking the camera app to take a photo.
	photoTake struct{}
)

// uploads is the user turning the uploads by themselves on or off.
type uploads struct{ On bool }

// The program's work: newPhotos runs as photos or videos come, a while after the last, and hourly every hour, in case
// one was missed, as where the phone was off a network for long.
const (
	newPhotos = 1
	hourly    = 2
)

// uploadWork is the work the switch schedules.
var uploadWork = []gunim.Work{
	{ID: newPhotos, Photos: true, Videos: true, Delay: 10 * time.Second, MaxDelay: 2 * time.Minute,
		Network: gunim.WorkUnmetered, BatteryNotLow: true},
	{ID: hourly, Every: time.Hour, Network: gunim.WorkUnmetered, BatteryNotLow: true},
}

// setUploads schedules the uploads by themselves, or cancels them, and returns what that did.
func setUploads(a *gunim.App, on bool) answer {
	for _, w := range uploadWork {
		var err error
		if on {
			err = a.ScheduleWork(w)
		} else {
			err = a.CancelWork(w.ID)
		}
		switch {
		case errors.Is(err, gunim.ErrNoWork):
			return answer{Uploads: true, Says: "This system doesn't run the program for new photos; Android 14 and later do."}
		case err != nil:
			log.Print(err)
			// Half of it is no use: the work scheduled goes too.
			for _, w := range uploadWork {
				_ = a.CancelWork(w.ID)
			}
			return answer{Uploads: true, Says: "The system refused to run the program for new photos."}
		}
	}
	if !on {
		return answer{Uploads: true, Says: "New photos wait for you to open the program."}
	}
	return answer{Uploads: true, On: true,
		Says: "New photos upload by themselves over Wi-Fi, a moment after you take them, while the battery isn't low."}
}

// uploadTakes is how long an upload takes, which stands for the program's own.
var uploadTakes = 2 * time.Second

// uploading lets one run upload at a time: the work for new photos and the hourly one may run at once, and would
// send the same photos twice.
var uploading sync.Mutex

// upload is a run of the uploads: a moment's work, unless the system stops it first, as where the Wi-Fi went. It
// counts the runs done.
func upload(r gunim.WorkRun, done *atomic.Int64) {
	uploading.Lock()
	defer uploading.Unlock()
	select {
	case <-r.Stopped:
		log.Printf("Work %d was stopped", r.ID)
		return
	default:
	}
	select {
	case <-time.After(uploadTakes):
		log.Printf("Work %d uploaded, after %d changes", r.ID, r.Changed)
		done.Add(1)
		r.Done(false)
	case <-r.Stopped:
		log.Printf("Work %d was stopped", r.ID)
	}
}

func run(size geom.Size) error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	err := gunim.Main(ctx, func(a *gunim.App) error {
		// The system may have started the program for its work alone, with no window: it hears the run first.
		var uploaded atomic.Int64
		a.OnWork(func(r gunim.WorkRun) { go upload(r, &uploaded) })
		w, err := a.NewWindow(gunim.WindowOptions{
			Title: "gunim phone", Size: size, Root: front{widget.NewSurface()}, Theme: look(a.SystemLook()),
			LeaveOnBack: true,
		})
		if err != nil {
			return err
		}
		gunim.RegisterView(w, "phone", func(answer) *phone { return newPhone() },
			func(v *phone, s answer, u *gunim.UI) { v.answered(s, u) })
		c := w.Client()
		if err := c.Mount(gunim.Root, "phone", "phone", answer{}); err != nil {
			return err
		}
		// A photo the camera app took as Android ended the program comes once it starts again.
		a.OnPhotoTaken(func(s *input.Stream) {
			_ = c.Update("phone", answer{Taken: true, Took: "Taken while the program was away: " + readPhoto(s)})
		})
		if stop, err := a.WatchSystemLook(func(l gunim.SystemLook, err error) {
			th := look(l, err)
			w.RegisterTheme(th)
			_ = c.SetTheme(th.Name)
		}); err == nil {
			defer stop()
		}
		photos := func(got []gunim.Access) {
			_ = c.Update("phone", answer{Photos: true, Access: got[0], Places: got[1]})
		}
		for in := range c.Intents() {
			switch it := in.Intent.(type) {
			case photoRead:
				photos([]gunim.Access{a.Access(driver.PermissionPhotos), a.Access(driver.PermissionMediaLocation)})
				continue
			case photoAsk:
				// The prompt waits for the user, off the loop.
				go func() { photos(a.AskAccess(driver.PermissionPhotos, driver.PermissionMediaLocation)) }()
				continue
			case photoTake:
				// The camera app waits for the user, off the loop.
				go func() { _ = c.Update("phone", answer{Taken: true, Took: takePhoto(ctx, a)}) }()
				continue
			case storeRead:
				go func() { _ = c.Update("phone", answer{Store: true, Read: readStore(ctx, a)}) }()
				continue
			case uploads:
				s := setUploads(a, it.On)
				if n := uploaded.Load(); n > 0 {
					s.Says += fmt.Sprintf(" It has uploaded %d times since it started.", n)
				}
				_ = c.Update("phone", s)
				continue
			}
			q, ok := in.Intent.(asked)
			if !ok {
				continue
			}
			// The work a refresh stands for: a moment's wait, and every third one fails.
			go func() {
				time.Sleep(1500 * time.Millisecond)
				_ = c.Update("phone", answer{N: q.N, Failed: q.N%3 == 0, At: time.Now()})
			}()
		}
		return c.Err()
	})
	if errors.Is(err, driver.ErrNoDriver) {
		log.Print("gunim has no driver for this operating system yet")
		return nil
	}
	if errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}

// front is the window's root: a surface that tells the program as the window comes back to the front, as from the
// system's settings, where the user may have changed what it sees of their photos.
type front struct{ *widget.Surface }

// Handle implements [gunim.Handler].
func (f front) Handle(e input.Event, u *gunim.UI) bool {
	if _, ok := e.(input.WindowFocusGained); ok {
		u.Send(f, photoRead{})
	}
	return false
}

// phone is the program's one view: the places and their pages.
type phone struct {
	*widget.BottomBar
	inbox  *widget.PullRefresh
	when   *widget.Label
	photos *widget.Label
	pick   *widget.Button
	store  *widget.Label
	took   *widget.Label
	upload *widget.Switch
	says   *widget.Label
}

func newPhone() *phone {
	v := &phone{when: widget.NewLabel("Pull the list down to refresh it")}
	rows := make([]gunim.Node, 0, 41)
	rows = append(rows, v.when)
	for i := range 40 {
		rows = append(rows, widget.NewLabel(fmt.Sprintf("Message %d", i+1)))
	}
	list := widget.NewScroll(widget.NewPad(widget.Column(rows...)))
	v.inbox = widget.NewPullRefresh(list)
	v.inbox.Label = "Inbox"
	v.inbox.OnRefresh = func(n int, _ *gunim.UI) gunim.Intent { return asked{n} }
	inbox := widget.Column(inboxBar(list), inboxFilters(), v.inbox).Grow(v.inbox, 1)

	share := widget.NewButton("Share a note")
	share.OnClick = func(u *gunim.UI) gunim.Intent {
		u.Insert(u.Root(), noteSheet())
		return nil
	}
	places := []widget.BarItem{
		{Key: "inbox", Label: "Inbox", Icon: icon.Inbox, Count: 3, CountLabel: "3 unread"},
		{Key: "notes", Label: "Notes", Icon: icon.NotebookPen},
		{Key: "you", Label: "You", Icon: icon.User, Dot: true},
	}
	v.photos = widget.NewLabel("")
	v.pick = widget.NewButton("Choose photos")
	v.pick.OnClick = func(*gunim.UI) gunim.Intent { return photoAsk{} }
	v.store = widget.NewLabel("")
	read := widget.NewButton("Read the photos")
	read.OnClick = func(*gunim.UI) gunim.Intent { return storeRead{} }
	take := widget.NewButton("Take a photo")
	take.Icon = icon.Camera
	take.OnClick = func(*gunim.UI) gunim.Intent { return photoTake{} }
	v.took = widget.NewLabel("")
	v.upload = widget.NewSwitch("Upload new photos by themselves")
	v.upload.OnChange = func(on bool, _ *gunim.UI) gunim.Intent { return uploads{on} }
	v.says = widget.NewLabel("New photos wait for you to open the program.")
	// The page scrolls where it is longer than the window, as with large text.
	you := widget.NewScroll(widget.NewPad(widget.Column(
		widget.NewLabel("Make the window 600 wide or more, and the bar stands as a rail."),
		v.photos, v.pick, read, v.store, take, v.took, v.upload, v.says)))
	v.BottomBar = widget.NewBottomBar(places, inbox, notesPage(share), you)
	v.Label = "Places"
	v.OnSelect = func(i int, u *gunim.UI) gunim.Intent {
		if i == 0 {
			// The inbox has been seen.
			items := v.Items()
			items[0].Count = 0
			v.SetItems(items, u)
		}
		if i == 2 {
			// The user may have changed what the program sees in the system's settings since.
			return photoRead{}
		}
		return nil
	}
	return v
}

// notesPage is the Notes page: share, and a player's bar at its foot that a swipe down sends away, until the
// button brings it back.
func notesPage(share *widget.Button) gunim.Node {
	play := widget.NewIconButton(icon.Pause, "Pause")
	play.OnClick = func(u *gunim.UI) gunim.Intent {
		if play.Icon == icon.Pause {
			play.Icon, play.Tooltip = icon.Play, "Play"
		} else {
			play.Icon, play.Tooltip = icon.Pause, "Pause"
		}
		u.Invalidate()
		return nil
	}
	bar := widget.NewBox(widget.Row(widget.NewIcon(icon.Music, ""), widget.NewLabel("A song, by a band"), widget.NewSpacer(), play))
	bar.Fill, bar.Padding = widget.CardFill, theme.Fixed(geom.Insets{Left: 16, Right: 8, Top: 4, Bottom: 4})
	player := widget.NewSwipeAway(bar)
	player.Label = "Now playing"
	back := widget.NewButton("Show the player")
	back.OnClick = func(u *gunim.UI) gunim.Intent {
		player.SetGone(false, u)
		return nil
	}
	top := widget.NewPad(widget.Column(widget.NewLabel("Swipe the player down to send it away."), share, back))
	return widget.Column(top, widget.NewSpacer(), player).Grow(top, 1)
}

// showPhotos shows how much of the user's photos the program may see. The button asks again, so that the user may pick
// others, until it sees all.
func (v *phone) showPhotos(s answer, u *gunim.UI) {
	switch s.Access {
	case gunim.AccessAll:
		v.photos.Text = "The program sees all your photos."
	case gunim.AccessLimited:
		v.photos.Text = "The program sees only the photos you picked, and none you take later."
	default:
		v.photos.Text = "The program sees none of your photos."
	}
	if s.Places == gunim.AccessAll {
		v.photos.Text += " It sees where they were taken."
	}
	v.pick.Disabled = s.Access == gunim.AccessAll
	u.Invalidate()
}

// inboxBar is the inbox's top bar: its actions fold into a menu where the window is narrow, and it lifts as the
// list scrolls. Select tints it, and its × takes the tint away.
func inboxBar(list *widget.Scroll) *widget.TopBar {
	bar := widget.NewTopBar("Inbox")
	plain := []widget.BarAction{
		{Key: "search", Icon: icon.Search, Label: "Search"},
		{Key: "select", Icon: icon.SquareCheck, Label: "Select"},
		{Key: "read", Icon: icon.MailOpen, Label: "Mark all read"},
		{Key: "settings", Icon: icon.Settings, Label: "Settings", InMenu: true},
	}
	picked := []widget.BarAction{
		{Key: "archive", Icon: icon.Archive, Label: "Archive"},
		{Key: "delete", Icon: icon.Trash2, Label: "Delete"},
	}
	bar.SetActions(plain, nil)
	bar.Lifts(list)
	plainMode := func(u *gunim.UI) {
		bar.Title, bar.Lead = "Inbox", widget.LeadNone
		bar.SetActions(plain, u)
		bar.SetTinted(false, u)
	}
	bar.OnLead = func(u *gunim.UI) gunim.Intent {
		plainMode(u)
		return nil
	}
	bar.OnAction = func(k widget.Key, u *gunim.UI) gunim.Intent {
		switch k {
		case "select":
			bar.Title, bar.Lead = "3 selected", widget.LeadClose
			bar.SetActions(picked, u)
			bar.SetTinted(true, u)
		case "archive", "delete":
			plainMode(u)
		default:
			log.Printf("The bar's %s", k)
		}
		return nil
	}
	return bar
}

// inboxFilters is a row of filter chips under the inbox's bar, 32 high and squarer, as a phone's search page sets
// them; a finger's press on a body or a cross has 48 each way. Unread and Starred turn on and off. From opens the senders to
// filter by: here each press picks the next, where a program opens a menu or a sheet. Has files is on, and its cross
// takes it off.
func inboxFilters() gunim.Node {
	toggle := func(label string, ic *icon.Icon) *widget.Chip {
		c := widget.NewChip("", label)
		c.Filter, c.Icon = true, ic
		c.OnClick = func(u *gunim.UI) gunim.Intent {
			c.Chosen = !c.Chosen
			u.Invalidate()
			return nil
		}
		return c
	}
	senders := []string{"From", "Anna", "Kim"}
	from, at := widget.NewChip("", senders[0]), 0
	from.Filter, from.Menu = true, true
	from.OnClick = func(u *gunim.UI) gunim.Intent {
		at = (at + 1) % len(senders)
		from.Label, from.Chosen = senders[at], at > 0
		u.Invalidate()
		return nil
	}
	files := toggle("Has files", icon.Paperclip)
	files.Chosen = true
	row := widget.NewChipRow(toggle("Unread", icon.Mail), toggle("Starred", nil), from, files)
	row.Label = "Filters"
	files.OnRemove = func(u *gunim.UI) gunim.Intent {
		u.Remove(files)
		return nil
	}
	return widget.NewThemed(row, theme.Make("filters", theme.Set(widget.ChipHeight, 32), theme.Set(widget.ChipRadius, 8)))
}

// answered ends a refresh as the program answers it.
func (v *phone) answered(s answer, u *gunim.UI) {
	if s.Photos {
		v.showPhotos(s, u)
		return
	}
	if s.Store {
		v.store.Text = s.Read
		u.Invalidate()
		return
	}
	if s.Taken {
		v.took.Text = s.Took
		u.Invalidate()
		return
	}
	if s.Uploads {
		// Where the system refused, the switch goes back off.
		v.upload.SetChecked(s.On, u)
		v.says.Text = s.Says
		u.Invalidate()
		return
	}
	if s.N == 0 {
		return
	}
	if s.Failed {
		v.inbox.Fail(s.N, "The inbox could not be refreshed", u)
		return
	}
	v.when.Text = "Refreshed at " + s.At.Format("15:04:05")
	v.inbox.Done(s.N, u)
	u.Invalidate()
}

// readStore reads the phone's media store as a program that keeps its rows would: its version, its albums, every row a
// page at a time, and the bytes of the newest photo to their end. It returns what it read, in words.
func readStore(ctx context.Context, a *gunim.App) string {
	v, err := a.MediaVersion(ctx)
	if err != nil {
		return "The media store: " + err.Error()
	}
	albums, err := a.MediaAlbums(ctx)
	if err != nil {
		return "The albums: " + err.Error()
	}
	rows, pages := 0, 0
	var newest gunim.MediaRow
	q := gunim.MediaQuery{}
	for {
		p, err := a.MediaRows(ctx, q)
		if err != nil {
			return "The rows: " + err.Error()
		}
		pages++
		rows += len(p.Rows)
		for _, r := range p.Rows {
			if r.Kind == gunim.MediaPhoto && r.Added.After(newest.Added) {
				newest = r
			}
		}
		if !p.More {
			break
		}
		q = p.Next
	}
	said := fmt.Sprintf("Store %q at generation %d: %d albums, %d photos and videos in %d pages.", v.Version,
		v.Generation, len(albums), rows, pages)
	if len(albums) > 0 {
		said += fmt.Sprintf(" The fullest is %s, with %d.", albums[0].Name, albums[0].Count)
	}
	if newest.ID == 0 {
		return said
	}
	s, err := a.OpenMedia(ctx, gunim.MediaPhoto, newest.ID)
	if err != nil {
		return said + " The newest photo: " + err.Error()
	}
	defer func() { _ = s.Close() }()
	n, err := io.Copy(io.Discard, s)
	if err != nil {
		return said + fmt.Sprintf(" The newest photo, %s: %v after %d bytes.", newest.Name, err, n)
	}
	kind := "with its place taken out"
	if s.Original() {
		kind = "as it was taken"
	}
	return said + fmt.Sprintf(" The newest photo, %s, read whole: %d bytes, %s.", newest.Name, n, kind)
}

// takePhoto has the camera app take a photo, and reads it to its end. It returns what came of it, in words.
func takePhoto(ctx context.Context, a *gunim.App) string {
	s, err := a.TakePhoto(ctx)
	switch {
	case errors.Is(err, gunim.ErrPhotoCancelled):
		return "No photo was taken."
	case errors.Is(err, gunim.ErrNoCameraApp):
		return "There is no camera app to take a photo with."
	case errors.Is(err, gunim.ErrCameraPermission):
		return "Let the program use the camera, and the camera app opens."
	case err != nil:
		return "The camera app failed: " + err.Error()
	}
	return "Took " + readPhoto(s)
}

// readPhoto reads a photo the camera app took to its end, and closes it, as a program that keeps it would. It returns
// what it read, in words.
func readPhoto(s *input.Stream) string {
	defer func() { _ = s.Close() }()
	n, err := io.Copy(io.Discard, s)
	if err != nil {
		return fmt.Sprintf("%s, %s: %v after %d bytes.", s.Name, s.Type, err, n)
	}
	return fmt.Sprintf("%s, %s, %d bytes.", s.Name, s.Type, n)
}

// noteSheet is a sheet with a field to write a note in and a long list of people to share it with.
func noteSheet() *widget.BottomSheet {
	note := widget.NewTextField()
	note.Placeholder = "Write a note"
	rows := make([]gunim.Node, 0, 31)
	rows = append(rows, note)
	for i := range 30 {
		rows = append(rows, widget.NewButton(fmt.Sprintf("Share with friend %d", i+1)))
	}
	s := widget.NewBottomSheet("Share a note", widget.Column(rows...))
	s.OnDismiss = func(*gunim.UI) gunim.Intent {
		log.Print("The sheet closes")
		return nil
	}
	return s
}

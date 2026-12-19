package install

import "strings"

// UpdateWords are what the windows of an update say: [ShowUpdate]'s,
// [ShowWhatsNew]'s, and the one that shows the restart, but for what that
// one says of a program slow to end. An empty field says the default,
// which stands beside it. In each, {name} stands for the program's name,
// {version} for the new release's version and {from} for the one before.
type UpdateWords struct {
	// Window is the window's title, "Update {name}".
	Window string
	// Title and Subtitle head the offer of a release: "Update {name}" and
	// "From {from} to {version}". ReadyTitle heads one in place already,
	// "{name} {version} is ready", and ReadyLater, "It starts the next time
	// {name} does.", stands under it where the window cannot restart the
	// program.
	Title, Subtitle, ReadyTitle, ReadyLater string
	// Note is a line by the buttons, as of what the restart means for the
	// user. There is none by default.
	Note string
	// Update, Restart and Anyway are the button that takes the update:
	// "Update Now", "Restart Now", and "Update Anyway" with another copy of
	// the program running. Later is "Later", Close "Close", and Again "Try
	// Again".
	Update, Restart, Anyway, Later, Close, Again string
	// OtherCopy says another copy of the program runs, "Another copy of
	// {name} is running. Close it first, or it goes on running {from}.",
	// and OtherCopies that {count} do.
	OtherCopy, OtherCopies string
	// WhatsNewWindow and WhatsNewTitle are the title and the heading of
	// [ShowWhatsNew], "What's New in {name}" and "What's new in {name}".
	// Under it is WhatsNewSubtitle, "Updated from {from} to {version}", or
	// WhatsNewVersion, "Version {version}", where no version came before.
	WhatsNewWindow, WhatsNewTitle, WhatsNewSubtitle, WhatsNewVersion string
	// ReadingNotes stands in for the notes while they are read, "Reading
	// what's new…", NoNotes where they are empty, "The release says nothing
	// of what changed.", and NotesFailed where they could not be read,
	// "Couldn't read what's new: {problem}".
	ReadingNotes, NoNotes, NotesFailed string
	// Working heads the download, "Updating {name}", and Failed a failure,
	// "Couldn't update {name}".
	Working, Failed string
	// Restarting and RestartingText say the program restarts, "Restarting
	// {name}…" and "Version {version} opens once {name} has closed.".
	Restarting, RestartingText string
	// Version, when set, is how a version is said, given as "v1.3.0". The
	// default says it without the v.
	Version func(version string) string
	// Problem, when set, says err to the user, as what a download failed
	// with, or [ErrUnsigned]. The default is the error's own text. The log
	// gets that either way.
	Problem func(err error) string
}

// updateSays are the words of an update's window, each set.
type updateSays struct {
	Window, Title, Subtitle, ReadyTitle, ReadyLater, Note            string
	Update, Restart, Anyway, Later, Close, Again                     string
	OtherCopy, OtherCopies                                           string
	WhatsNewWindow, WhatsNewTitle, WhatsNewSubtitle, WhatsNewVersion string
	ReadingNotes, NoNotes, NotesFailed                               string
	Working, Failed, Restarting, RestartingText                      string
}

// updateSays are a's words for an update's window, with the defaults.
func (a *App) updateSays() updateSays {
	w := &a.Words.Update
	or := func(s, def string) string {
		if s == "" {
			return def
		}
		return s
	}
	return updateSays{
		Window:           or(w.Window, "Update {name}"),
		Title:            or(w.Title, "Update {name}"),
		Subtitle:         or(w.Subtitle, "From {from} to {version}"),
		ReadyTitle:       or(w.ReadyTitle, "{name} {version} is ready"),
		ReadyLater:       or(w.ReadyLater, "It starts the next time {name} does."),
		Note:             w.Note,
		Update:           or(w.Update, "Update Now"),
		Restart:          or(w.Restart, "Restart Now"),
		Anyway:           or(w.Anyway, "Update Anyway"),
		Later:            or(w.Later, "Later"),
		Close:            or(w.Close, "Close"),
		Again:            or(w.Again, "Try Again"),
		OtherCopy:        or(w.OtherCopy, "Another copy of {name} is running. Close it first, or it goes on running {from}."),
		OtherCopies:      or(w.OtherCopies, "{count} other copies of {name} are running. Close them first, or they go on running {from}."),
		WhatsNewWindow:   or(w.WhatsNewWindow, "What's New in {name}"),
		WhatsNewTitle:    or(w.WhatsNewTitle, "What's new in {name}"),
		WhatsNewSubtitle: or(w.WhatsNewSubtitle, "Updated from {from} to {version}"),
		WhatsNewVersion:  or(w.WhatsNewVersion, "Version {version}"),
		ReadingNotes:     or(w.ReadingNotes, "Reading what's new…"),
		NoNotes:          or(w.NoNotes, "The release says nothing of what changed."),
		NotesFailed:      or(w.NotesFailed, "Couldn't read what's new: {problem}"),
		Working:          or(w.Working, "Updating {name}"),
		Failed:           or(w.Failed, "Couldn't update {name}"),
		Restarting:       or(w.Restarting, "Restarting {name}…"),
		RestartingText:   or(w.RestartingText, "Version {version} opens once {name} has closed."),
	}
}

// said is version v as a's windows say it.
func (a *App) said(v string) string {
	if v != "" && a.Words.Update.Version != nil {
		return a.Words.Update.Version(v)
	}
	return strings.TrimPrefix(v, "v")
}

// problem is err as a's windows say it.
func (a *App) problem(err error) string {
	if a.Words.Update.Problem != nil {
		if s := a.Words.Update.Problem(err); s != "" {
			return s
		}
	}
	return err.Error()
}

// say is the words s, with what they name in place.
func (sc scene) say(s string) string {
	return strings.NewReplacer("{name}", sc.Name, "{version}", sc.Version, "{from}", sc.Have).Replace(s)
}

// notClosed logs err, which shown says in the program's own words, and
// keeps log from logging those.
func (l *logged) notClosed(logf func(string, ...any), shown string, err error) {
	if err == nil || strings.Contains(shown, err.Error()) {
		return
	}
	logf("install: closing the program: %v", err)
	l.problem = shown
}

// notClosed says that the program asked to close did not, as [App.Quit]
// returned err, or nil. own says the words are the program's own, and
// not the default's.
func (a *App) notClosed(err error) (shown string, own bool) {
	if a.Words.NotClosed != nil {
		if s := a.Words.NotClosed(err); s != "" {
			return s, true
		}
	}
	if err != nil {
		return "It didn't close: " + err.Error(), false
	}
	return "It didn't close.", false
}

// reasonLines is how many lines of a reason fit over the buttons, and
// reasonWidth about how many characters go in one.
const (
	reasonLines = 10
	reasonWidth = 60
)

// cutReason is s, cut where it would run under the buttons.
func cutReason(s string) string {
	line, col := 0, 0
	for i, c := range s {
		if c == '\n' || col == reasonWidth {
			line, col = line+1, 0
		}
		if line == reasonLines {
			return strings.TrimSpace(s[:i]) + "…"
		}
		col++
	}
	return s
}

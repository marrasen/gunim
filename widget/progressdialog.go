package widget

import (
	"strings"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/theme"
)

// ProgressCancelled is what a screen reader hears after a [ProgressDialog]'s title as the user cancels the work, as
// "Exporting, cancelled". As the app closes the dialog on work done, it hears [gunim.AccessDone] there instead.
var ProgressCancelled = theme.Choice("progress.cancelled", "cancelled")

// ProgressDialog is a modal [Dialog] for work the app waits on, as loading, exporting or syncing. Under its title it
// says what the work is doing, shows a [ProgressBar], and under that a count, such as "3 of 12 files". The bar glides
// toward the share done, or runs as an indeterminate stripe while the amount of work is unknown.
//
// It comes and goes as a Dialog does: it fades and grows in over a veil, and out as it closes. The app closes it
// with Close once the work is done. Cancel, Escape and a phone's Back run OnDismiss and close it. With NoCancel there
// is no Cancel, and Escape and Back do nothing, for work that can't stop halfway. Enter does nothing while the work
// runs, so a key pressed out of habit never stops it. The keyboard rests on the dialog, and Tab reaches Cancel.
//
// SetProblem turns the dialog to say what went wrong in place of the bar: the two cross-fade as the panel's height
// glides between them. The app then names the buttons for what the user can do, with SetButtons and SetButtonShown,
// and OnAccept and OnDismiss hear the answer.
//
// A screen reader hears a dialog that is busy while the work runs, with the status as its description, and the bar's
// share as the bar's value. It hears "<title>, done" as Close ends the work, "<title>, cancelled" as the user cancels
// it, and the problem and the help as SetProblem says them.
//
// The setters may be called before the dialog is mounted, with a nil u or a live one: the dialog shows what they set
// as it opens. Once the dialog has closed they do nothing, so work that ends late finds nothing to change.
type ProgressDialog struct {
	*Dialog
	// NoCancel leaves Cancel out while the work runs, and has Escape and Back do nothing. Set it before mounting the
	// dialog.
	NoCancel bool

	status, count, problem, help *Label
	bar                          *ProgressBar
	// pages shows working, the status, the bar and the count, or failed, the problem and the help.
	pages           *Pages
	working, failed gunim.Node
	// left is set as the dialog starts to close, after which the setters do nothing.
	left bool
}

// NewProgressDialog returns a progress dialog titled title, with Cancel and an indeterminate bar.
func NewProgressDialog(title string) *ProgressDialog {
	p := &ProgressDialog{Dialog: NewDialog(title), status: NewLabel(""), count: NewLabel(""), problem: NewLabel(""),
		help: NewLabel(""), bar: NewProgressBar()}
	p.NoClose = true
	p.SetButtonShown(p.ok, false, nil)
	p.bar.Indeterminate = true
	p.count.Color, p.count.Size = CaptionInk, CaptionSize
	p.help.Color = CaptionInk
	p.problem.Color = DialogProblem
	working := Column(p.status, p.bar, p.count)
	working.Cross = CrossStretch
	failed := Column(p.problem, p.help)
	failed.Cross = CrossStretch
	p.working, p.failed = working, failed
	p.pages = NewPages(working)
	p.pages.GlideHeight = true
	p.Body = p.pages
	p.cancel.OnClick = func(u *gunim.UI) gunim.Intent {
		p.cancelled(u)
		p.dismiss(u)
		return nil
	}
	return p
}

// Status returns what the dialog says the work is doing.
func (p *ProgressDialog) Status() string { return p.status.Text }

// SetStatus says what the work is doing now, as "Starting the plugins".
func (p *ProgressDialog) SetStatus(s string, u *gunim.UI) {
	if p.left || p.status.Text == s {
		return
	}
	p.status.Text = s
	u.Invalidate()
}

// Count returns the count under the bar.
func (p *ProgressDialog) Count() string { return p.count.Text }

// SetCount sets the count under the bar, as "3 of 12 files".
func (p *ProgressDialog) SetCount(s string, u *gunim.UI) {
	if p.left || p.count.Text == s {
		return
	}
	p.count.Text = s
	u.Invalidate()
}

// Value returns the share of the work done, from 0 to 1, or -1 while the amount of work is unknown.
func (p *ProgressDialog) Value() float32 {
	if p.bar.Indeterminate {
		return -1
	}
	return p.bar.Value()
}

// SetValue says v of the work is done, from 0 to 1. Once the dialog is laid out the bar glides there; before, or
// with a nil u, it jumps. A v below 0 says the amount of work is unknown, and the bar runs as an indeterminate stripe.
func (p *ProgressDialog) SetValue(v float32, u *gunim.UI) {
	if p.left {
		return
	}
	if v < 0 {
		if !p.bar.Indeterminate {
			p.bar.Indeterminate = true
			u.Invalidate()
		}
		return
	}
	if p.bar.Indeterminate {
		// The fill starts where the work is, with no glide up from where it last stood.
		p.bar.Indeterminate = false
		p.bar.SetValue(v, nil)
		u.Invalidate()
		return
	}
	p.bar.SetValue(v, u)
	u.Invalidate()
}

// Problem returns what went wrong, as SetProblem said, or "" while the work runs.
func (p *ProgressDialog) Problem() string {
	if !p.failing() {
		return ""
	}
	return p.problem.Text
}

// SetProblem turns the dialog to say problem, what went wrong, and under it help, what the user can do, in place
// of the bar and the count. Once laid out, the two cross-fade as the height glides between them; before, or with a
// nil u, it turns at once. An empty problem turns it back to the work under way. An open dialog has a screen reader
// read the problem and the help out.
func (p *ProgressDialog) SetProblem(problem, help string, u *gunim.UI) {
	if p.left {
		return
	}
	p.problem.Text, p.help.Text = problem, help
	to := p.working
	if problem != "" {
		to = p.failed
		if u.Holds(p) {
			u.Announce(sentences(problem, help))
		}
	}
	p.pages.Show(to, geom.Point{}, u)
	u.Invalidate()
}

// sentences joins a and b as two sentences, with a full stop after a where it ends without one.
func sentences(a, b string) string {
	if b == "" {
		return a
	}
	if !strings.HasSuffix(a, ".") && !strings.HasSuffix(a, "!") && !strings.HasSuffix(a, "?") {
		a += "."
	}
	return a + " " + b
}

// Close closes the dialog, as [Dialog.Close] does. While the work runs, that says it is done, and a screen reader
// hears "<title>, done".
func (p *ProgressDialog) Close(u *gunim.UI) {
	if p.left {
		return
	}
	if u.Holds(p) && !p.failing() {
		u.Announce(p.Title + ", " + gunim.AccessDone.Get(u.Theme()))
	}
	p.left = true
	p.Dialog.Close(u)
}

// cancelled has a screen reader hear that the user cancelled the work, while it runs.
func (p *ProgressDialog) cancelled(u *gunim.UI) {
	if p.left || p.failing() {
		return
	}
	p.left = true
	u.Announce(p.Title + ", " + ProgressCancelled.Get(u.Theme()))
}

// failing reports whether the dialog says what went wrong.
func (p *ProgressDialog) failing() bool { return p.pages.Page() == p.failed }

// Children implements [gunim.Composite]: the dialog's, Cancel left out with NoCancel while the work runs.
func (p *ProgressDialog) Children() []gunim.Node {
	if p.NoCancel && !p.failing() {
		p.SetButtonShown(p.cancel, false, nil)
	}
	return p.Dialog.Children()
}

// Handle implements [gunim.Handler]: the dialog's, but while the work runs Enter does nothing, and Escape cancels
// where Cancel shows and does nothing where it doesn't. Once the dialog says what went wrong, both work as in any
// Dialog: Escape closes it, with only OK showing too.
func (p *ProgressDialog) Handle(e input.Event, u *gunim.UI) bool {
	if k, ok := e.(input.KeyPress); ok && !p.failing() {
		switch k.Key {
		case input.KeyEnter, input.KeyKPEnter:
			return true
		case input.KeyEscape:
			if !p.shows(p.cancel) {
				return true
			}
			p.cancelled(u)
		default:
		}
	}
	return p.Dialog.Handle(e, u)
}

// Transition implements [gunim.Transitioner]: the dialog's. As the dialog starts to close, by any way, the setters
// stop.
func (p *ProgressDialog) Transition(pr gunim.Presence, f gunim.Frame) bool {
	if pr == gunim.Exiting {
		p.left = true
	}
	return p.Dialog.Transition(pr, f)
}

// Modal implements [gunim.Modal]: the dialog holds the keyboard while it is open, as every Dialog does.
func (p *ProgressDialog) Modal() bool { return p.Dialog.Modal() }

// Access implements [gunim.Accessible]: a modal dialog, busy while the work runs, the status or the problem its
// description.
//
// It tells its own busy and done lines, with [access.Info.TellsBusy], so a screen reader hears the problem as the work
// fails, and the work cancelled as the user cancels it, where the engine would say "done" each time.
func (p *ProgressDialog) Access() access.Info {
	info := p.Dialog.Access()
	info.TellsBusy = true
	if p.failing() {
		info.Description = p.problem.Text
		return info
	}
	info.State |= access.StateBusy
	info.Description = p.status.Text
	return info
}

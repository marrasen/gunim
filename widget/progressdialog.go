package widget

import (
	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
)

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
// share as the bar's value.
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
}

// NewProgressDialog returns a progress dialog titled title, with Cancel and an indeterminate bar.
func NewProgressDialog(title string) *ProgressDialog {
	p := &ProgressDialog{Dialog: NewDialog(title), status: NewLabel(""), count: NewLabel(""), problem: NewLabel(""),
		help: NewLabel(""), bar: NewProgressBar()}
	p.self = p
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
	return p
}

// Status returns what the dialog says the work is doing.
func (p *ProgressDialog) Status() string { return p.status.Text }

// SetStatus says what the work is doing now, as "Starting the plugins".
func (p *ProgressDialog) SetStatus(s string, u *gunim.UI) {
	if p.status.Text == s {
		return
	}
	p.status.Text = s
	u.Invalidate()
}

// Count returns the count under the bar.
func (p *ProgressDialog) Count() string { return p.count.Text }

// SetCount sets the count under the bar, as "3 of 12 files".
func (p *ProgressDialog) SetCount(s string, u *gunim.UI) {
	if p.count.Text == s {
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
// nil u, it turns at once. An empty problem turns it back to the work under way.
func (p *ProgressDialog) SetProblem(problem, help string, u *gunim.UI) {
	p.problem.Text, p.help.Text = problem, help
	to := p.working
	if problem != "" {
		to = p.failed
	}
	p.pages.Show(to, geom.Point{}, u)
	u.Invalidate()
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

// Handle implements [gunim.Handler]: the dialog's, but for Enter, which does nothing while OK is away, and Escape,
// which does nothing without Cancel.
func (p *ProgressDialog) Handle(e input.Event, u *gunim.UI) bool {
	if k, ok := e.(input.KeyPress); ok {
		switch k.Key {
		case input.KeyEnter, input.KeyKPEnter:
			if !p.shows(p.ok) {
				return true
			}
		case input.KeyEscape:
			if !p.shows(p.cancel) {
				return true
			}
		default:
		}
	}
	return p.Dialog.Handle(e, u)
}

// Modal implements [gunim.Modal]: the dialog holds the keyboard while it is open, as every Dialog does.
func (p *ProgressDialog) Modal() bool { return p.Dialog.Modal() }

// Access implements [gunim.Accessible]: a modal dialog, busy while the work runs, the status or the problem its
// description.
func (p *ProgressDialog) Access() access.Info {
	info := p.Dialog.Access()
	if p.failing() {
		info.Description = p.problem.Text
		return info
	}
	info.State |= access.StateBusy
	info.Description = p.status.Text
	return info
}

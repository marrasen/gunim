package widget

import (
	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/theme"
)

// The words of the field [gunim.UI.Paste] opens where the program can't read the clipboard: English unless a theme
// says them in its own language.
var (
	// PasteTitle is the dialog's title, and PasteText the line under it that says how to paste.
	PasteTitle = theme.Choice("paste.title", "Paste")
	PasteText  = theme.Choice("paste.text", "This page can't read the clipboard. Press and hold the field, or right-click it, and choose Paste.")
	// PasteHint shows faint in the empty field, and names it for a screen reader.
	PasteHint = theme.Choice("paste.hint", "Paste here")
	// PasteCancel and PasteUse are the dialog's buttons. PasteUse pastes what was typed in the field.
	PasteCancel = theme.Choice("paste.cancel", "Cancel")
	PasteUse    = theme.Choice("paste.use", "Paste")
)

func init() { gunim.RegisterPasteField(newPasteField) }

// The buttons of the paste field's dialog, from the start of its row.
const (
	pasteCancel = iota
	pasteUse
)

// newPasteField is the field [gunim.UI.Paste] opens where the program can't read the clipboard: an [AlertDialog]
// with the line PasteText and a [TextArea] to paste into. A press on the area is the system's, so a long press or a
// right click brings up the system's own menu with its Paste, and a paste key pastes too. As the paste comes, the
// dialog closes and got runs with the area's text. Text typed there goes as the Paste button is pressed. Cancel,
// Escape, Back and a tap on the shade close it, and got never runs.
func newPasteField(u *gunim.UI, got func(text string, u *gunim.UI)) gunim.Node {
	th := u.Theme()
	area := NewTextArea()
	area.Rows = 2
	area.Placeholder = PasteHint.Get(th)
	area.systemMenu, area.systemName = true, area.Placeholder
	d := NewAlertDialog(PasteTitle.Get(th), area)
	d.Icon = icon.ClipboardPaste
	d.Text = PasteText.Get(th)
	buttons := func(empty bool) []DialogButton {
		return []DialogButton{{Label: PasteCancel.Get(th)}, {Label: PasteUse.Get(th), Main: true, Disabled: empty}}
	}
	d.SetButtons(buttons(true), nil)
	done := false
	give := func(u *gunim.UI) {
		if done || area.Text() == "" {
			return
		}
		done = true
		got(area.Text(), u)
	}
	area.OnChange = func(text string, u *gunim.UI) gunim.Intent {
		d.SetButtons(buttons(text == ""), u)
		return nil
	}
	area.onPasted = func(u *gunim.UI) {
		if area.Text() == "" {
			return
		}
		d.Close(u)
		give(u)
	}
	d.OnButton = func(i int, u *gunim.UI) gunim.Intent {
		if i == pasteUse {
			give(u)
		}
		return nil
	}
	return d
}

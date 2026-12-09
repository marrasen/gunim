package gallery

import (
	"image/color"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/widget"
)

// formParts lays out a card of one form in two parts, Sharing and Start, under headings, the fields of both in one
// line past one column of labels. The Logo row's checkbox has a detail under it, and its label stands level with
// the checkbox's own. A switch over the form opens and shuts the Start part, which glides.
func formParts() *widget.Card {
	name := widget.NewTextField()
	name.Placeholder = "Your name"
	colour := widget.NewSwatchRow(
		widget.Swatch{Color: color.NRGBA{R: 0x4f, G: 0xd1, B: 0xc5, A: 0xff}, Name: "Teal"},
		widget.Swatch{Color: color.NRGBA{R: 0xf2, G: 0x6d, B: 0x5b, A: 0xff}, Name: "Coral"},
	)
	colour.Label = "Your colour"
	open := widget.NewDropdown(widget.Labels("The demo song", "A new song", "The song opened last"))
	open.Label = "On start, open"
	quiet := widget.NewCheckbox("Quiet logo")
	quiet.Detail = "The logo at the top left keeps still: no wave, no thumbs up."
	splash := widget.NewCheckbox("Splash on start")
	splash.SetChecked(true, nil)

	form := widget.NewForm()
	form.Part("Sharing").Add("Your name", widget.NewSized(name, 280, 0)).Add("Your colour", colour)
	start := form.Part("Start").Add("On start, open", widget.Row(open)).Add("Logo", widget.Column(quiet, splash))

	show := widget.NewSwitch("Show the start settings")
	show.SetChecked(true, nil)
	show.OnChange = func(on bool, u *gunim.UI) gunim.Intent {
		start.SetOpen(on, u)
		return nil
	}
	return widget.NewCard(widget.Column(show, form))
}

package main

// kit.go holds the small parts every sheet is built from, each the stock widget the HTML's part matches.

import (
	"image/color"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
	"github.com/marrasen/gunim/widget"
)

// sheet is the page: cells side by side, 20 px apart and 20 px in from the window's top and sides. The bottom keeps
// no room, as the HTML's page lets its cells run into its bottom margin: a card there keeps its whole height.
func sheet(cells ...gunim.Node) gunim.Node {
	r := widget.Row(cells...)
	r.Gap = theme.Fixed[float32](20)
	r.Cross = widget.CrossStart
	b := widget.NewBox(r)
	b.Fill = winFill
	b.Padding = pad(20, 20, 0, 20)
	b.Align = widget.AtTopLeft
	return b
}

// cell is a caption over what it shows, 8 px apart.
func cell(caption string, body gunim.Node) gunim.Node {
	c := label(caption, inkQuiet)
	c.Size, c.Face, c.Upper, c.Tracking, c.LineHeight = theme.Fixed[float32](11), widget.BoldFont, true, 0.06, 16
	return col(8, c, body)
}

// card is a panel w by h px, its child in by in.
func card(child gunim.Node, w, h, in float32) *widget.Box {
	b := widget.NewBox(child)
	b.Fill, b.Edge, b.Radius = panelFill, line, theme.Fixed[float32](10)
	b.Width, b.Height = w, h
	b.Padding = pad(in, in, in, in)
	return b
}

func row(gap float32, kids ...gunim.Node) *widget.Flex {
	f := widget.Row(kids...)
	f.Gap = theme.Fixed(gap)
	return f
}

func col(gap float32, kids ...gunim.Node) *widget.Flex {
	f := widget.Column(kids...)
	f.Gap = theme.Fixed(gap)
	f.Cross = widget.CrossStretch
	return f
}

// spread is a row whose middle spacer pushes what follows it to the end.
func spread(gap float32, kids ...gunim.Node) *widget.Flex {
	s := widget.NewSpacer()
	var all []gunim.Node
	for i, k := range kids {
		if i == len(kids)-1 {
			all = append(all, s)
		}
		all = append(all, k)
	}
	return row(gap, all...).Grow(s, 1)
}

func label(s string, ink theme.Token[color.NRGBA]) *widget.Label {
	l := widget.NewLabel(s)
	l.Color = ink
	return l
}

func small(s string, ink theme.Token[color.NRGBA]) *widget.Label {
	l := label(s, ink)
	l.Size = theme.Fixed[float32](12)
	return l
}

func weighted(l *widget.Label, face theme.Token[*text.Face]) *widget.Label {
	l.Face = face
	return l
}

func glyph(i *icon.Icon, size float32, ink theme.Token[color.NRGBA]) *widget.Icon {
	n := widget.NewIcon(i, "")
	n.Size, n.Color = theme.Fixed(size), ink
	return n
}

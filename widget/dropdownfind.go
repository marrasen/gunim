package widget

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// finding is what the user has typed to find a choice in a [Dropdown], and the choices it finds.
type finding struct {
	// typed is the text typed, or empty.
	typed string
	// from is the list searched, list the choices found in it, and rows where each of those is in from. They are nil
	// until something is typed.
	from, list *menuList
	rows       []int
	// shown is the text typed, shaped.
	shown    shapedText
	shownCut fitText
}

// maxTyped is how many letters typed a drop-down takes.
const maxTyped = 60

// search finds the choices of from for the text typed. With nothing typed it finds them all.
func (f *finding) search(from *menuList, none string) {
	f.from, f.list, f.rows = from, nil, nil
	if f.typed == "" {
		return
	}
	// Those whose label starts with what was typed come first, then those with a word that does.
	var items, later []MenuItem
	var marks, laterMarks [][]int
	var laterRows []int
	want := []rune(strings.ToLower(f.typed))
	var label []rune
	for i := range from.items {
		it := from.items[i]
		if it.Caption || it.Disabled {
			continue
		}
		// The marks count the runes of the label as it shows.
		if !norm.NFC.IsNormalString(it.Label) {
			it.Label = norm.NFC.String(it.Label)
		}
		it.Break = false
		label = label[:0]
		for _, r := range it.Label {
			label = append(label, r)
		}
		start, n := findWord(want, label)
		if n == 0 {
			continue
		}
		at := make([]int, n)
		for k := range at {
			at[k] = start + k
		}
		if start == 0 {
			items, marks, f.rows = append(items, it), append(marks, at), append(f.rows, i)
		} else {
			later, laterMarks, laterRows = append(later, it), append(laterMarks, at), append(laterRows, i)
		}
	}
	items, marks, f.rows = append(items, later...), append(marks, laterMarks...), append(f.rows, laterRows...)
	if len(items) == 0 {
		items, marks = []MenuItem{{Label: none, Disabled: true}}, nil
	}
	f.list = newMenuList(items)
	f.list.marks = marks
	// The text stays where it is as the choices with a tick or an icon come and go.
	f.list.ticks, f.list.icons, f.list.leads = from.ticks, from.icons, from.leads
}

// item returns where row i of the list shown is in the drop-down's items, or -1.
func (f *finding) item(i int) int {
	if f.list == nil {
		return i
	}
	if i < 0 || i >= len(f.rows) {
		return -1
	}
	return f.rows[i]
}

// row returns the row of the list shown that item i is on, or -1.
func (f *finding) row(i int) int {
	if f.list == nil {
		return i
	}
	for r, at := range f.rows {
		if at == i {
			return r
		}
	}
	return -1
}

// findWord finds want, in lower case, at the start of a word of label, the first such, and returns where it starts and
// how many of label's runes it takes, or 0 runes where it is not there. A plain letter finds an accented one, as "a"
// finds "å", and an accented letter only itself.
func findWord(want, label []rune) (start, n int) {
	for i, r := range label {
		if i > 0 && wordRune(label[i-1]) && wordRune(r) {
			continue
		}
		if n := lettersAt(want, label[i:]); n > 0 {
			return i, n
		}
	}
	return 0, 0
}

// wordRune reports whether r is part of a word.
func wordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) }

// lettersAt returns how many runes of label, from its start, want takes, or 0 where label does not start with it.
func lettersAt(want, label []rune) int {
	for n, r := range label {
		switch r = unicode.ToLower(r); {
		case r == want[0]:
			want = want[1:]
		case r < utf8.RuneSelf:
			return 0
		default:
			// A letter such as æ is found by two, and by the first while the second is yet to be typed.
			for _, p := range plainLetter(r) {
				if len(want) == 0 {
					break
				}
				if p != want[0] {
					return 0
				}
				want = want[1:]
			}
		}
		if len(want) == 0 {
			return n + 1
		}
	}
	return 0
}

// plainLetters are the plain letters typed for those that Unicode does not take apart into a letter and an accent.
var plainLetters = map[rune]string{
	'æ': "ae", 'œ': "oe", 'ø': "o", 'ß': "ss", 'ł': "l", 'đ': "d", 'ð': "d", 'þ': "th", 'ħ': "h", 'ı': "i",
	'’': "'", '‘': "'", '–': "-", '\u00a0': " ",
}

// plainLetter returns r, in lower case and past ASCII, as it is typed without its accent.
func plainLetter(r rune) string {
	if s, ok := plainLetters[r]; ok {
		return s
	}
	base, _ := utf8.DecodeRuneInString(norm.NFD.String(string(r)))
	return string(base)
}

// KeepsKey implements [gunim.KeyKeeper]: while the user types to find a choice, Space and Backspace are for the text.
func (d *Dropdown) KeepsKey(e input.KeyPress, _ *gunim.UI) bool {
	return d.find.typed != "" && (e.Key == input.KeySpace || e.Key == input.KeyBackspace)
}

// typeText adds s to what the user types to find a choice, opening the list where it is closed, and reports whether it
// took it.
func (d *Dropdown) typeText(s string, u *gunim.UI) bool {
	if !d.TypeToFind {
		return false
	}
	if d.find.typed == "" {
		// The space that a press of Space types has opened the list or picked from it.
		if s = strings.TrimLeftFunc(s, unicode.IsSpace); s == "" {
			return false
		}
	}
	if d.IsOpen() && d.menu.keyMenu() != d.menu {
		// The keys are in a submenu, which finds nothing.
		return false
	}
	if !d.IsOpen() {
		d.open(u)
	}
	typed := norm.NFC.String(d.find.typed + s)
	if utf8.RuneCountInString(typed) <= maxTyped {
		d.setTyped(typed, u)
	}
	return true
}

// typedKey works the text typed with k, and reports whether it took it: Backspace takes the last letter away, and
// Space is part of the text, which the text it types carries.
func (d *Dropdown) typedKey(k input.KeyPress, u *gunim.UI) bool {
	if !d.KeepsKey(k, u) {
		return false
	}
	if k.Key == input.KeyBackspace {
		_, n := utf8.DecodeLastRuneInString(d.find.typed)
		d.setTyped(d.find.typed[:len(d.find.typed)-n], u)
	}
	return true
}

// setTyped makes s the text typed, and shows the choices it finds with the first highlighted. An empty s shows them
// all again, with the chosen one highlighted.
func (d *Dropdown) setTyped(s string, u *gunim.UI) {
	d.find.typed = s
	th := u.Theme()
	d.menu.hold()
	d.showFound(th)
	if s != "" {
		if n := len(d.find.rows); n > 0 {
			u.Announce(fmt.Sprintf(DropdownFound.Get(th), n))
		} else {
			u.Announce(DropdownNone.Get(th))
		}
	}
	u.Invalidate()
}

// showFound searches the items for the text typed, and gives the menu open what it finds.
func (d *Dropdown) showFound(th *theme.Live) {
	m := d.menu
	m.stopWait()
	m.closeSub()
	d.find.search(d.list, DropdownNone.Get(th))
	// The rows are new, so the highlight and the scroll start over, as when the list opens.
	m.glide = false
	d.sync(m)
	if d.find.typed != "" {
		m.Highlight(0)
	} else {
		m.Highlight(d.selected[0])
	}
	m.chosen = d.chosenRow()
}

// findAgain searches the items set while the user was typing, and keeps the highlight on its item.
func (d *Dropdown) findAgain(th *theme.Live) {
	if d.find.typed == "" || d.find.from == d.list {
		return
	}
	m := d.menu
	m.stopWait()
	m.closeSub()
	at := d.find.item(m.hot)
	d.find.search(d.list, DropdownNone.Get(th))
	d.sync(m)
	m.Highlight(max(d.find.row(at), 0))
	m.chosen = d.chosenRow()
}

// chosenRow is the chosen item's path in the list shown, or nil where the list leaves it out.
func (d *Dropdown) chosenRow() []int {
	if d.find.list == nil {
		return d.selected
	}
	r := d.find.row(d.selected[0])
	if r < 0 {
		return nil
	}
	return append([]int{r}, d.selected[1:]...)
}

// paintTyped draws the text typed where the chosen item's label stands, with a caret after it.
func (d *Dropdown) paintTyped(p *paint.Painter, th *theme.Live, box geom.Size) {
	pad, caret := FieldPadding.Get(th), FieldCaretWidth.Get(th)
	x := pad + d.iconSpace
	run := d.find.shown.shape(faceIn(Font, th), d.find.typed, TextSize.Get(th))
	if room := box.W - x - pad - chevron - pad - caret; run.Advance > room {
		run = d.find.shownCut.fit(&d.find.shown, room)
	}
	y := (box.H - run.Height()) / 2
	run.Paint(p, geom.Pt(x, y), Ink.Get(th))
	p.RRect(geom.Rc(x+run.Advance, y, caret, run.Height()), caret/2, paint.Solid(Accent.Get(th)))
}

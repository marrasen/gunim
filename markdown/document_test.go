package markdown

import (
	"os"
	"strings"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/syntax"
	"github.com/marrasen/gunim/theme"
	"github.com/marrasen/gunim/widget"
)

// document lays src out as a document of 16 px text, w wide.
func document(src string, w float32) *View {
	v := New(src)
	v.Density = Document
	th := theme.NewLive(widget.Dark().With(theme.Set(widget.TextSize, 16)))
	v.Layout(gunim.Loose(geom.Sz(w, 1e9)), gunim.Frame{Scale: 1, Theme: th}, gunim.Children{})
	return v
}

func TestWhatADocumentReadsAs(t *testing.T) {
	for _, c := range []struct{ name, src, want string }{
		{"escapes and entities", `\*not italic\* &copy; &lt;tag&gt;`, "*not italic* © <tag>"},
		{"emoji by name", ":rocket: :not_an_emoji: 10:30:45 `:rocket:`", "🚀 :not_an_emoji: 10:30:45 :rocket:"},
		{"known tags", "H<sub>2</sub>O<br>and <span class=x>more</span>", "H2O\nand more"},
		{"an unknown tag", "a List<T> of them", "a List<T> of them"},
		{"a tag left open", "<b>bold\n\nnot bold", "bold\nnot bold"},
		{"a script and a comment", "one\n\n<script>alert('x')</script>\n\n<!-- no -->\n\ntwo", "one\ntwo"},
		{"Markdown in a block of HTML", "<div>\n\nan *item*\n\n</div>", "an item"},
		{"an alert", "> [!TIP]\n> Do so.", "Tip\nDo so."},
		{"a quote that is no alert", "> [!HUH]\n> Do so.", "[!HUH] Do so."},
		{"a part that opens", "<details><summary>More</summary>\n\nHidden.\n\n</details>", "More\nHidden."},
	} {
		if got := strings.TrimSpace(plainOf(parse(c.src, false), nil)); got != c.want {
			t.Errorf("%s: %q reads as %q, want %q", c.name, c.src, got, c.want)
		}
	}
}

// The rhythm is that of GitHub's documents, measured in a browser at 16 px.
func TestADocumentHasTheRhythmOfGitHubs(t *testing.T) {
	v := document("# One\n\ntext\n\n## Two\n\n- a\n- b\n\ntext `code`\nmore\n\n```\ncode\n```\n\n| a |\n|--|\n| b |\n", 400)
	// The tops and heights of: One, text, Two, a, b, text code more, code.
	want := [][2]float32{{0, 40}, {67, 24}, {115, 30}, {169, 24}, {197, 24}, {237, 24}, {293, 20}}
	for i, w := range want {
		lp := v.paras[i]
		if d := lp.top - w[0]; d < -1.5 || d > 1.5 {
			t.Errorf("paragraph %d starts at %v, want %v", i, lp.top, w[0])
		}
		if h := lp.p.Lines[0].Height; h != w[1] {
			t.Errorf("paragraph %d has lines of %v, want %v", i, h, w[1])
		}
	}
	if row := v.paras[len(v.paras)-1]; row.bottom-row.top != 37 {
		t.Errorf("a table's row is %v tall, want 37", row.bottom-row.top)
	}
	if c := New("text"); c.LineHeight(gunim.Frame{Scale: 1}) >= v.LineHeight(gunim.Frame{Scale: 1}) {
		t.Error("compact text has lines as tall as a document's")
	}
}

func TestANarrowedTableFillsTheViewAndDoesNotScroll(t *testing.T) {
	row := "| " + strings.Repeat("some words to wrap | ", 3) + "\n"
	for w := float32(380); w < 440; w += 7.3 {
		v := document(row+"|--|--|--|\n"+row, w)
		if pn := v.panes[0]; pn.over != 0 || pn.clip.Max.X < w-2 || pn.clip.Max.X > w {
			t.Errorf("at %v wide the table ends at %v and is %v too wide", w, pn.clip.Max.X, pn.over)
		}
	}
}

func TestAPartOpensGraduallyAndHidesItsTextTillThen(t *testing.T) {
	v := New("<details>\n<summary>More</summary>\n\n## Inside\n\nHidden words.\n\n</details>\n\nAfter. [Go](#inside)")
	v.Density = Document
	w, run := stage(t, v)
	all := func() string { return v.textIn(0, len(v.plain)) }
	if strings.Contains(all(), "Hidden") || !strings.Contains(all(), "After.") {
		t.Fatalf("with the part shut, a copy of it all gives %q", all())
	}
	click := func(at geom.Point) {
		w.Input(input.PointerDown{Pos: at, Button: input.ButtonPrimary, Clicks: 1})
		w.Input(input.PointerUp{Pos: at, Button: input.ButtonPrimary})
	}
	shut := v.size.H
	click(centre(v, 0))
	run(3)
	if part := v.folds[0].part(); part <= 0 || part >= 1 || v.size.H <= shut {
		t.Fatalf("three frames after a click the part is %v open, and the view %v tall against %v", part, v.size.H, shut)
	}
	run(120)
	if open := v.size.H; open != v.full || !strings.Contains(all(), "Hidden") {
		t.Fatalf("open, the view is %v tall of %v and copies as %q", open, v.full, all())
	}
	click(centre(v, 0))
	run(120)
	if v.size.H != shut {
		t.Fatalf("shut again, the view is %v tall, want %v", v.size.H, shut)
	}
	// A link to a heading in the part opens it.
	last := v.paras[len(v.paras)-1]
	pc := last.p.Lines[0].Pieces[len(last.p.Lines[0].Pieces)-1]
	click(pc.At.Add(last.at).Add(geom.Pt(4, 8+v.offset(last.top))))
	run(5)
	if !v.folds[0].open {
		t.Fatal("a link to a heading in a part that is shut leaves it shut")
	}
	// One on its way is opened whole too, as where the heading ends up isn't known before.
	click(centre(v, 0))
	run(120)
	click(centre(v, 0))
	run(3)
	v.ShowHeading("inside", nil)
	run(3)
	if v.folds[0].part() != 1 {
		t.Fatalf("a link to a heading in a part that glides open leaves it %v open", v.folds[0].part())
	}
}

// The example's handbook uses everything the package knows. It lays out and paints at any width, with pictures and
// without.
func TestTheHandbookShows(t *testing.T) {
	src, err := os.ReadFile("../example/markdown/handbook.md")
	if err != nil {
		t.Fatal(err)
	}
	var asked []string
	for _, w := range []float32{1000, 320, 60} {
		for _, d := range []Density{Document, Compact} {
			v := New(string(src))
			v.Density, v.Highlight = d, syntax.ForLang
			v.Image = func(src string) *paint.Image {
				asked = append(asked, src)
				return nil
			}
			v.Layout(gunim.Loose(geom.Sz(w, 1e9)), gunim.Frame{Scale: 1.5}, gunim.Children{})
			var p paint.Painter
			v.Paint(&p, gunim.Frame{Scale: 1.5}, v.size, gunim.Children{})
			if len(p.Ops()) == 0 {
				t.Errorf("at %v px, density %v paints nothing", w, d)
			}
		}
	}
	if len(asked) == 0 {
		t.Error("the view asked for no picture")
	}
}

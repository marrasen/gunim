package markdown

import (
	"strings"
	"testing"
)

// A link shut by a tag round it is a link like another.
func TestACrossedLinkSaysWhereItGoes(t *testing.T) {
	for _, src := range []string{"see <b><a href=\"https://evil.example\">your bank</b>", "<div><b><a href=\"https://evil.example\">your bank</b></div>"} {
		spans := parseLinks(src, false, LinksPlain)[0].spans
		for _, s := range spans {
			if s.url != "" {
				t.Errorf("%q leaves %q to click", src, s.text)
			}
		}
		if got := textOf(spans); !strings.HasSuffix(got, "your bank (https://evil.example)") {
			t.Errorf("%q shows as %q", src, got)
		}
	}
}

// A link's address shows after its words, unless it is the words, and
// LinksPlain leaves nothing to click.
func TestLinksShowWhereTheyGo(t *testing.T) {
	src := "[safe.example](https://evil.example/x) and https://a.example/b, www.c.example, [**B**](https://d.example)"
	for links, want := range map[Links]string{
		LinksOpen:  "safe.example and https://a.example/b, www.c.example, B",
		LinksShown: "safe.example (https://evil.example/x) and https://a.example/b, www.c.example, B (https://d.example)",
		LinksPlain: "safe.example (https://evil.example/x) and https://a.example/b, www.c.example, B (https://d.example)",
	} {
		var b strings.Builder
		open := 0
		for _, s := range parseLinks(src, false, links)[0].spans {
			b.WriteString(s.text)
			if s.url != "" {
				open++
			}
		}
		if got := b.String(); got != want || (open == 0) != (links == LinksPlain) {
			t.Errorf("links %d: %q, %d to click", links, got, open)
		}
	}
}

// A chat shows what a person typed: no backslash, entity or footnote is read out of it. A document reads them.
func TestAChatKeepsWhatWasTyped(t *testing.T) {
	for _, src := range []string{`C:\Users\me\.ssh and \\server\share`, `¯\_(ツ)_/¯`, "a=1&copy;b", "[^1]: two words here"} {
		if got := strings.TrimSpace(plainOf(parse(src, true), nil)); got != src {
			t.Errorf("%q shows as %q", src, got)
		}
	}
	if got := strings.TrimSpace(plainOf(parse(`\*a\* &copy; a=1&notify;`, false), nil)); got != "*a* © a=1&notify;" {
		t.Errorf("a document shows %q", got)
	}
}

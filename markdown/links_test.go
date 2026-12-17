package markdown

import (
	"strings"
	"testing"
)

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

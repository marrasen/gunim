# The Tidewater handbook

A short opening paragraph says what the project is: a pretend harbour that keeps track of boats, berths and weather. It is long enough to wrap over a few lines at any sensible width, so the height of its lines, and the room between one line and the next, can be judged at a glance rather than guessed at.

Setext heading, level one
=========================

Setext heading, level two
-------------------------

## Headings

### Third level: how a berth is booked

Words under a third-level heading belong to it, so the room above the heading is larger than the room below.

#### Fourth level: the booking form

Text after a fourth-level heading.

##### Fifth level: the fields of the form

Text after a fifth-level heading.

###### Sixth level: a footnote of a heading

Text after a sixth-level heading, which is quieter than the text it stands over.

### A heading with `inline code` and a [link](#tables)

## Text

Plain words, **bold words**, *italic words*, ***bold and italic words***, ~~struck words~~, and ~~struck with **bold** and `code` inside~~. A **bold run with `code` in it, a [link](https://example.com/bold) and *emphasis* too** goes on for a while. Underscores work __as well__ _as stars_, and snake_case_names stay whole.

Two spaces at the end of a line break it here:  
this is the second line, and a backslash breaks it here:\
this is the third. A line break in the source
does not break the line.

Inline code sits close to its neighbours: (`berth.Book`) and [`berth.Free`], "`quay.go:42`", `a`/`b`, then `first`, `second`. The listing walks `harbour.Cache.Load` (`server/harbour/cache.go:39`) → `fileutil.ReadDirStopChecksum` (`lib/fileutil/readdir.go`), a walk that ends once it finds the name it is after, and each line of this paragraph holds `code`, so the `chips` on one line come `close` to the chips on the line `above` and the line `below`.

A long one wraps: `harbour --berths 120 --weather live --log-level debug --export /var/lib/harbour/export/2031-04-02/full.csv --keep 30 --quiet` and then the sentence goes on.

Links come as [inline links](https://example.com/inline "with a title"), [reference links][harbour], [collapsed ones][], bare addresses such as https://example.com/bare, <https://example.com/angle>, www.example.com and <post@example.com>.

[harbour]: https://example.com/reference "The reference"
[collapsed ones]: https://example.com/collapsed

Press <kbd>Ctrl</kbd> + <kbd>Shift</kbd> + <kbd>P</kbd>, water is H<sub>2</sub>O, the area is 12 m<sup>2</sup>, and<br>a tag broke this line. <ins>Inserted words</ins>, <mark>marked words</mark> and <!-- a comment nobody sees -->an unknown <blink>tag</blink> do no harm.

Emoji come by name, :rocket: :tada: :sparkles: :+1: :warning:, and as themselves: ⛵ 🌊 🇸🇪. A name nobody knows, :not_an_emoji:, stays as it was, and so does 10:30:45.

Escapes stay put: \*not italic\*, \`not code\`, \# not a heading, 1\. not a list, &copy; 2031 &mdash; &lt;tag&gt; &amp; more.

Åtta sjömän åt räksmörgåsar på ön medan vågorna slog mot kajen. Ça marche très bien, señor; Größe, Łódź, Ελληνικά, Русский, 日本語の文章も混ぜます。

## Lists

- A tight list
- with short items
  - nested once
  - and again
    - nested twice
      - nested three times
- and back out

1. First things first
2. Then the second
   1. with a step inside
   2. and another
      1. and one more level
3. Then the third

A list that starts at another number:

7. Seventh
8. Eighth
9. Ninth
10. Tenth, where the number is wider

A loose list:

- The first item is a paragraph of its own, and it is long enough to wrap onto a second line so that the hanging indent shows.

- The second holds two paragraphs.

  This is the second of them.

- The third holds code and a quote:

  ```sh
  harbour start --port 8080
  ```

  > Moor before you pour.

  and a closing line.

1. Mixed lists:
   - a bullet inside a number
   - with `code` and **weight**
2. And tasks:
   - [x] paint the buoys
   - [ ] count the boats
     - [x] the sailing boats
     - [ ] the rowing boats

- [x] A finished task
- [ ] An open task with a [link](https://example.com/task) and `code`
- [ ] A long open task that goes on until it wraps onto a second line, so that its box can be seen to stand by the first of them

## Quotes

> A quote that runs over more than one line when the window is narrow enough, with *emphasis*, `code` and a [link](https://example.com/quote).
>
> A second paragraph in the same quote.
>
> > A quote inside the quote.
> >
> > - with a list
> > - of two items
>
> And back to the first.

## Alerts

> [!NOTE]
> Useful information that the reader should know, even when skimming.

> [!TIP]
> Helpful advice for doing things better, with `code` in it.

> [!IMPORTANT]
> Key information needed to reach the goal.

> [!WARNING]
> Urgent information that needs attention at once to avoid problems.
>
> - It can hold a list
> - and more than one paragraph

> [!CAUTION]
> Advises about the risks of certain actions.

## Code

```go
// Book gives the boat the first free berth that is long enough.
func (h *Harbour) Book(boat Boat, nights int) (*Berth, error) {
	for _, b := range h.berths {
		if b.Free() && b.Length >= boat.Length {
			b.boat, b.until = &boat, time.Now().AddDate(0, 0, nights)
			return b, nil
		}
	}
	return nil, fmt.Errorf("no berth of %.1f m is free", boat.Length)
}
```

```js
const tide = async (port) => {
  const res = await fetch(`https://example.com/tides/${port}`);
  return (await res.json()).filter((t) => t.height > 1.5); // metres
};
```

```python
@dataclass
class Boat:
    name: str = "Måsen"
    length: float = 7.5  # metres
```

```json
{ "berths": 120, "open": true, "quays": ["north", "south"], "warden": null }
```

```bash
# fetch and build
curl -fsSL "$BASE_URL/harbour.tar.gz" | tar xz && cd harbour && make all
```

```diff
- berths: 100
+ berths: 120
```

No language, and a line too long for the page:

```
harbour[4711]: 2031-04-02T10:30:45.123Z level=info msg="berth booked" boat=Måsen berth=17 nights=3 price=450 currency=SEK warden=none weather=calm tide=rising
plain text stays plain
```

Indented code:

    make harbour
    ./harbour --help

## Tables

| Boat | Length | Kind | Booked |
|:-----|-------:|:----:|--------|
| Måsen | 7.5 m | sail | yes |
| **Tärnan** | 12.0 m | motor | `pending` |
| ~~Gripen~~ | 4.2 m | rowing | [no](https://example.com/no) |
| Vågen | 31.8 m | sail | yes |

A wide table:

| Location | What it does | Who calls it | How often | Notes |
|---|---|---|---|---|
| `lib/diskcache/worker.go:70` | Reads the whole file — **every cached image byte** passes here | The warden's page, the export and the nightly count | On each visit | Worth a look when the disk is slow, and before any change of the cache's layout |
| `server/harbour/cache.go:39` | Lists the berths | Everything | Every 60 seconds | See [the notes](https://example.com/notes) |
| `web/src/pages/BerthOverviewPage.tsx` | Draws the overview | The browser | Once a page | — |

## Rules

Above the rule.

---

Below the rule.

## Pictures

![A chart of the bay with its depths marked](https://example.com/bay.png)

A small one in a line of text ![build: passing](https://example.com/badge.svg) goes with the words, and [![a linked one](https://example.com/linked.png)](https://example.com/linked) links.

## Details

<details>
<summary>How the tide table is made</summary>

The table comes from *three* sources:

1. the harbour's own gauge
2. the weather service
3. the old almanac

```sh
harbour tides --from gauge
```

</details>

<details open>
<summary>A part that starts <b>open</b></summary>

With a paragraph in it.

</details>

## Footnotes

The harbour opened in 1931[^opened], and it was widened twice[^wide]. The first note is named again here[^opened].

[^opened]: On a windy Tuesday, as the story goes.
[^wide]: Once for the ferries, and once for the sailing boats that came after them, with `code` and a [link](https://example.com/note).

## Raw HTML

<p align="center">A paragraph in a tag, <b>bold</b> and <i>italic</i>.</p>

<!-- A whole block that is a comment. -->

<div class="unknown">

Markdown inside an unknown tag still reads as *Markdown*.

</div>

<script>alert("never run, never shown")</script>

The end.

# Specimens, part B

Part B of the widget audit (#561): List, Reorder, Table, DataGrid, Tree, TileGrid (with its groups), DropZone,
Histogram, Progress, Scroll (its bar) and Split (its divider). Each has a sheet that shows its common states side by
side, twice: once in HTML as a designer would draw it, and once from the stock widget.

- `html/` holds the sheets as HTML, one page each, in the Sharing mockup's look: `kit.css` has the palette, Inter
  at 13 px and the captions. `icons.js` has the Lucide paths from package `icon`.
- `main.go`, `kit.go`, `specimens.go` and `theme.go` build the same sheets from stock widgets in a real window.
  Every colour and size comes from theme tokens or public fields. The program puts each widget in its states with
  test input: Tab for focus, the pointer for hover, a held press for a drag. Where the HTML shows a state the widget
  lacks, the sheet still puts the widget there, so the pair shows the gap.

## Run it

From the repo's root, with a private X server on a Linux box with no desktop:

```sh
Xvfb :437 -screen 0 3000x2200x24 &
DISPLAY=:437 go run ./tools/parity/specimens/b            # gunim-<name>-1x.png and -2x.png
go run ./tools/parity/specimens/b -html                   # html-<name>-1x.png and -2x.png, with headless Chrome
go run ./tools/parity/specimens/b -only table,tree -zoom 2
```

On a private X display the tool starts xfwm4's compositor and waits for still frames before each shot, as
`../../README.md` says under "Shoot them as a desktop shows them".

The PNGs go to `gunim-parity/specimens-b` in the system's temp folder, or `-out`. The names are `list`, `reorder`,
`table`, `datagrid`, `tree`, `tilegrid`, `dropzone`, `histogram`, `progress`, `scroll` and `split`.

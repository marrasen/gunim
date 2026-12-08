# Look check

This folder checks how close gunim's stock widgets come to an HTML mockup of the same screen. Each step of #543
is measured with it, the same way each time.

- `mockup/` holds the mockup: kakel's Sharing page as HTML (`index.html`, with its icons in `icons.js`). It loads
  Inter and DejaVu Sans Mono from `text/fonts/`, the same files gunim sets text in by default.
- `main.go` and `screen.go` build the same page from gunim's stock widgets, styled through theme tokens, and save
  a shot of it from a real window.
- `compare/` renders the mockup with headless Chrome and sets each render beside gunim's.

## Run it

From the repo's root:

```sh
go run ./tools/parity            # gunim-1x.png and gunim-2x.png
go run ./tools/parity/compare    # html-*, side-* and diff-* for both zooms
```

The files go to `gunim-parity` in the system's temp folder (`$TMPDIR`, or `/tmp`), outside the repo. Both
commands take `-out <folder>` to write somewhere else. `parity` also takes `-zoom 1` or `-zoom 2` to draw one zoom
only.

Before each shot, `parity` sends the window a `PointerLeave`, so gunim takes the pointer as outside the window. An X
server's pointer rests at the screen's centre, inside a 2x window, where it would light what it is over and keep the
Access page's scroll bar up. The X pointer itself stays where it is.

`parity` opens a real window, because an offscreen window's `Pixels()` skips the window's text settings (#549). On
a Linux box with no desktop, give it a private X server:

```sh
Xvfb :88 -screen 0 3000x2200x24 &
DISPLAY=:88 go run ./tools/parity
```

`compare` needs Chrome or Chromium. It finds `google-chrome`, `chromium` and the usual install paths, or takes
`-chrome <path>`. It writes, for each zoom N:

- `html-Nx.png`: the mockup as Chrome draws it, 1280 by 940 CSS px.
- `side-Nx.png`: the HTML on the left, gunim on the right.
- `diff-Nx.png`: both in one image, the HTML in red and gunim in cyan. Where they agree it is grey, and a part
  that moved shows as a red and a cyan edge.

It also prints the mean grey difference of the two renders, from 0 (the same) to 255.

## Widget specimens

`specimens/` holds the sheets of the widget audit (#561): each widget in its states, in HTML and from the stock
widget, at 1x and 2x.

- `specimens/a/` has part A: Field and Area, Number, Complete, TypeAhead, Link, Label, RichText, Form, PinPad,
  Keyboard, ColorPicker, EmojiPicker and Palette, each as an HTML page (`html/`) and as stock widgets in each state,
  driven by test input, with `DISPLAY=:88 go run ./tools/parity/specimens/a -html`.
- `specimens/b/` has part B: lists, tables, trees, tiles, drop zones, progress, scroll bars and splits; see its
  README.
- `specimens/c/` has part C: Dialog, BottomSheet, Drawer, Toasts, TitleBar with its window buttons, Menubar with a
  submenu, Toolbar, BottomBar, Fold on a Surface, StatusSwitch, HoldButton, SliderRow and MenuButton, each as an HTML
  page (`html/`) and the same states from stock widgets, with `DISPLAY=:88 go run ./tools/parity/specimens/c -html`.
  Its theme turns motion off (`theme.Scale` 0), so every shot shows where its springs land.

### Shoot them as a desktop shows them

A popup, such as a menu, a drop-down, Complete's list, the Palette or the EmojiPicker, is a window of its own. With
no compositor its window is opaque, so it draws square, with no border and no shadow, as no desktop shows it. So on
a private X display the specimen tools start `xfwm4 --compositor=on --sm-client-disable` before the first shot.

xfwm4 runs apart from your session. It gets a D-Bus session bus of its own (`dbus-daemon`), and a home and settings
folders in a temporary folder, `gunim-desk-*`. So it reads none of your xfce settings, and the xfconfd it asks for
starts on its own bus, not on yours. After the last shot the tools stop xfwm4, what its bus started and the bus, each
by its PID, and remove the folder. If a tool dies, xfwm4 and its bus end with it on Linux, and the next run removes
the folder. The tools print what they did, on stderr:

```
desk: started xfwm4 (pid 1720021) with its compositor on :523, on a D-Bus session of its own (pid 1720020)
desk: popups blend with what is behind them: round, with a border and a shadow
desk: stopped xfwm4 (pid 1720021), xfconfd (pid 1720033), its D-Bus session (pid 1720020)
```

Where a window manager already runs on the display, they leave it alone and say so. A mark on the screen left by a
window manager that has ended counts as none. Where xfwm4 is missing, they say
the popups will draw square. `-compositor=false` shoots without one. Windows and macOS composite on their own.

A shot waits for the window to settle before it is taken. Each tool waits `-settle` (700 ms for part A, 1.5 s for
parts B and C), and then takes frames until they stay the same for `-still` (400 ms), for at most 15 s. A spring
still moving, a popup still opening or a list still scrolling changes the frame, so the shot waits for it, however
slowly the machine draws. With the compositor on llvmpipe, a fixed 700 ms caught the Palette mid-open; watching the
frames, it settles where it should. A page that moves for good, such as Progress's indeterminate bar or
StatusSwitch's spinner, is shot at 15 s, and the tool says so. `-still 0` takes the shot after `-settle` alone. The toasts of part C wait a
fixed 600 ms, as they leave on their own.

```sh
Xvfb :517 -screen 0 3000x2200x24 & XPID=$!
DISPLAY=:517 go run ./tools/parity/specimens/a
kill $XPID
```

## Text ink

`ink/` measures text weight alone. It draws twelve lines of Inter at 11, 13, 14 and 16 px in three colour schemes:
dark on white, muted grey on near black and light on near black. The lines are Regular, or the weight `-weight` names.
gunim draws them in a real window with the system's text settings. Headless Chrome or Edge draws the same lines at the window's scale. It prints gunim's ink
over the browser's for each scheme and scale, and says whether each drew greyscale or subpixel text.

```sh
go run ./tools/parity/ink                    # zooms 1 and 2, Chrome's own text settings
go run ./tools/parity/ink -grey -zoom 1,1.5  # greyscale browser text, zooms 1 and 1.5
go run ./tools/parity/ink -browser "C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe"
go run ./tools/parity/ink -grey -weight 500  # Inter Medium against the browser's weight 500
```

Ink is the sum over a shot's pixels of how far each pixel's luma moved from the background toward the text's colour,
over the share the text's colour moves it. A ratio of 1.000 means the same weight. The PNGs go to `gunim-parity/ink`
in the system's temp folder, or `-out`.

On Linux with greyscale Chrome 153 and FreeType-style hinting (#553), gunim reads 1.001 dark, 1.007 muted and 0.970
light at zoom 1, and 1.006, 1.009 and 0.989 at zoom 2.

Inter Medium (#551), greyscale Chrome, `-weight 500`: 0.993 dark, 0.994 muted and 0.957 light at zoom 1, and 0.976,
0.976 and 0.957 at zoom 2.

## Rules for the port

The port is the screen an app author would build today. It uses stock widgets only, styled through theme tokens.
`TestScreenIsStock` walks the tree and fails on any node from outside package `widget`. Where the mockup has a part
no stock widget draws, the port leaves the part out, and a comment names the issue that adds it. Every part of the
mockup is in the port now.

The round avatars and the status dots are `widget.Box`es.

The sidebar is one `NavList`: captions head its groups, a caption row drawn by a node holds the line about Anna,
and its rows carry badges of words in their tones (#556).

As widgets gain options (#554 to #560), the port takes them up and keeps every part it has. It sets no family: gunim's
defaults, Inter and DejaVu Sans Mono, are the mockup's. It sets only the weight the mockup gives buttons, badges and
the menu's captions, 600, through `button.font`, `badge.font` and `menu.caption.font`.

The open menu and the tooltip over "New link" (a `Tip`) stand in an `Overlay` over the screen. The menu stands where
the mockup draws it. The tooltip stands over its button as a real tooltip would: once the window has drawn the button,
an update of the view moves the tooltip there, its card's right edge on the button's and its arrow's point
`tooltip.gap` over the button's top.

## Score it blind

Give a judge agent, with no other context, the two 1x renders (`html-1x.png` and `gunim-1x.png`) and, for
detail, the two 2x renders. Copy them to neutral names first, such as `P-1x.png` and `Q-1x.png`, in a random
order, so the judge can't tell which is which. Then send:

> These are renders of one app screen by two UI toolkits, at 1x and at 2x. Judge each as a user would see it on
> a desktop. Score each out of 10 on: text (sharpness, weight, spacing), typography (sizes, weights and line
> heights as a system), alignment (edges, baselines, spacing), colour (contrast, palette, states), widget polish
> (controls look finished and consistent), and overall. Give one line of reasons per score, then the scores as a
> table.

Baseline, 2026-12-07, two judges each:

| Screen | Judge A | Judge B |
|---|---|---|
| HTML mockup in Chrome | 7.5 | 7.5 |
| gunim, stock widgets | 5.5 | 6 |

After #604, 2026-12-08, three judges, overall:

| Screen | Judge A | Judge B | Judge C |
|---|---|---|---|
| HTML mockup in Chrome | 8 | 8 | 8 |
| gunim, stock widgets | 8.5 | 8 | 8.5 |

The goal of #543 is a stock-widget score at least as high as the HTML's.

# Writing widgets

Every widget in gunim follows the rules below, so that a new one looks, moves and reads like the rest. Tests enforce
most of them; the checklist at the end names each one and what to add for a new widget.

The rules hold for `widget`, `calendar` and `audioui`, and for an app's own widgets that want to fit in.

## The API

**A constructor.** `NewX(...)` returns `*X`. It takes what the widget shows (a label, items, a child); every other
setting is an exported field.

```go
d := widget.NewDropdown(widget.Labels("Low", "Medium", "High"))
d.Tooltip = "How hard the export works"
```

**One callback shape.** Every callback is an exported field named `On…`:

```go
OnChange func(i int, u *gunim.UI) gunim.Intent
```

It runs on the UI goroutine. It may act in the window through `u`. A non-nil result goes to the app as the widget's
intent; nil sends nothing. `widget.Sends(in)` makes a callback that only sends `in`:

```go
b.OnClick = widget.Sends(Saved{})
```

Events have these names:

| Name | When it runs |
|---|---|
| `OnClick` | a button-like press, by pointer, Space or Enter |
| `OnChange` | the user changed the value or the choice |
| `OnCommit` | a drag or an edit finished: a slider let go, Enter in a field |
| `OnActivate` | a row or an item opened: Enter, or a double click |
| `OnSelect` | the selection changed in a list-like view |
| `OnPick` | an item picked from a menu or a picker |
| `OnHighlight`, `OnRemove`, `OnSort`, `OnDismiss`, `OnAccept` | as they say |

Inside `widget`, run a callback through `act` (or `act0` for one that takes only `u`). It plays the widget's sound
cue, runs the callback and sends a non-nil result, so every widget sounds and acts alike.

**State through a getter and a setter.** State lives in unexported fields. Read it with a getter and set it with a
setter that takes the UI:

```go
Selected() int            SetSelected(i int, u *gunim.UI)
Value() float32           SetValue(v float32, u *gunim.UI)
Text() string             SetText(s string, u *gunim.UI)
Checked() bool            SetChecked(on bool, u *gunim.UI)
```

- A setter sends no intent: it is the app speaking, and the app already knows.
- Once the widget has been laid out, a setter animates to the new state with the theme's motion.
- Before the first layout it jumps, and the first frame shows the new state.
- `u` may be nil, as when a view builds and sets a widget before mounting it. The setter jumps, and must not panic.
  `UI.Invalidate` and `UI.Theme` are safe on a nil UI; a setter that inserts or removes nodes keeps them until the
  widget mounts, and reports them through `Children`.
- Plain shown text, such as `Button.Label` or `Label.Text`, is an exported field.

**Items as one struct each.** A list of items is a slice of structs, set with `SetItems` and read with `Items()`.
Menus use `[]MenuItem{Label, Hint, Icon, Swatch, Lead, Checked, Disabled, Caption, Danger, Break}`;
`widget.Labels(...)` makes plain ones. Use one struct per item for anything that gives each item several facts;
parallel slices of different lengths were a source of bugs.

**Keys keep state on its item.** Where items can move, give the item struct a `Key`, as `NavItem.Key`. Then, as in
`NavList`:

- `SetItems` keeps the chosen item and the focus ring on the items with those keys. An item with no `Key` keeps its
  place.
- When the ring's item or the chosen item goes, each keeps its place, kept inside the list, and no intent is sent.
- A repeated key follows the first item with it. Keys are meant to be unique.
- The screen reader's part for an item takes its key from the item's `Key`, so a hold on it follows the item.
- The ring glides with its item, and stays where the user left it when focus comes back.

A widget with a ring over its items gives `Cursor`, and `SetCursor` where the app moves the ring, which scrolls the
item into view. A view of many rows names the item by its `Key`: `List`, `Table` and `Tree` give `Cursor() (Key,
bool)`, and `Table` and `Tree` give `SetCursor(key, u)`. `NavList`, a short column of rows its app builds whole, names
the row by its place: `Cursor() int` and `SetCursor(i, u)`.

**Shared names.**

- `Items` holds the choices of a dropdown, a segmented control or a menu. `Titles` holds the titles of tabs.
- `Label` is a control's own text, and also its name for a screen reader.
- `Axis` says which way a widget runs (`Slider`, `Split`, `Group`).
- `Disabled`, `Why`, `Tooltip` and `KeepFocus` mean the same on every control (see Control below).
- `KeepFocus` leaves the keyboard where it is on a click. `SkipFocus` takes the widget out of the Tab order.

**Doc comments.** A widget's doc comment says what it is, how it moves, and its keys, in that order. Write plain
English in short sentences. Say what a thing is; a sentence that opens with what a thing is not reads as a riddle.

## Control: the shared base

`widget.Control` holds what every interactive widget shares: `Disabled`, `Why`, `Tooltip`, `KeepFocus`, and springs
for hover, press, the focus ring and the disabled fade. A control in `widget` embeds it and calls its methods:

| Where | Call | What it gives |
|---|---|---|
| constructor | `newControl()`, then add the widget's own springs to its group | one `Step` for all the springs |
| `Layout` | `c.follow(th)` | the disabled fade, jumping on the first layout |
| `Handle`, first | `c.showTip(e, u, node)` | the tooltip, on a disabled control too, and a finger's press lit and glowing |
| `Handle`, when `Disabled` | `return c.handleDisabled(e, u, shut)` | clicks kept, keys and right clicks passed on, and as the keyboard leaves, the ring faded and anything open shut |
| `Handle` | `c.ringFollows(e, th)` | the focus ring fading in and out |
| `Handle`, on a press | `c.squashIn(th)` in place of animating `squash` | the squash, which waits as the light does inside something that scrolls |
| `Paint` | `defer c.faint(p, box)()`, then `c.paintRing(p, r, radius, th)` | the disabled fade, and the one focus ring |
| `Paint`, over the fill | `c.paintGlow(p, r, radius, th)` | the glow that spreads from a finger as it presses |
| `Access` | `c.accessState()`, `c.accessName(label)` | disabled state and a name for screen readers |
| `Access`, last | `return c.accessHeld(info)` | while disabled: no actions, and `Why` as the description |

A finger's press shows on the frame it lands. `showTip` lights the control through its hover spring, `squashIn`
squashes it, and `paintGlow` draws a soft glow out from where the finger landed. Inside something that scrolls, all
three wait up to 80 ms for the finger to show whether it taps or scrolls, so a scroll lights none of the controls it
starts on. A finger has no hover otherwise: the engine sends no enter or leave as it moves.

**Saying why.** A program that greys a control gives the reason in `Why`, as `b.Disabled, b.Why = true, "Works only
with the Echo up"`. While disabled, the tooltip says `Why` alone and a screen reader reads it as the description. A
disabled control without one shows its `Tooltip`, and leaves out how to work it where the widget writes that itself,
as a knob's "Drag up or down". An enabled control ignores `Why`. A tooltip left with no words closes, and shows again
after the delay when words come back while the pointer still rests on the control. A disabled control refuses a screen
reader's request for the keyboard.

**Greying mid-gesture.** A control that turns disabled in the middle of a drag, a press or a turn of the wheel ends
it on that frame: its end runs once, and it writes nothing more.

**Keys while greyed.** A disabled control keeps the keyboard where it was and takes no key. Tab and Shift+Tab move to
the next and the previous control in order from there, inside a Tab group too, where the group's stop counts from
there.

**plugui.** `Knob`, `Selector`, `Power` and `ActionDial` grey by the same rules, with a `Locked` knob or selector or a
`Disabled` lamp or dial: each glides faint, fades its focus ring, lights nothing under the pointer, keeps a click to
itself and passes the rest on. A knob with `Disabled` alone still turns, so it stays lit, focusable and enabled to a
screen reader, and says `Why` before how to turn it. `calendar.DateField` takes `Why` too.

**A modulation's mark.** A `plugui.Knob` whose host is a `plug.ModulationHost` draws how control moves it from what
the host says each frame. The mark shows the value handed on each frame, as a meter's bar does, and fades as it comes
and goes.

An app's widget outside the package draws the same way with the exported helpers `widget.Faint`, `widget.FaintRect`
(one part of a view that paints its parts by hand), `widget.FocusRing` (round a control) and `widget.GroupRing` (round a view with a cursor of its own, such as a calendar). The ring is one
stroke: `FocusWidth` wide in `FocusInk`, `FocusGap` out from the control, and `FocusPad` further out round text with no
box, as a link's. `FocusInk` follows `Accent` where a theme leaves it. The group's ring takes `FocusGroupInk`,
`FocusGroupWidth`, `FocusGroupGap` (inside the view) and `FocusGroupRadius` (where the view gives no radius).

## Input

- **Clicks.** A click is a primary-button press and its release over the same target. Use `widget.Clicker`:
  `Press(e, target)` on the press and `Release(e, target)` on the release, which reports whether the click lands.
  - A double click acts once. Set `Repeats` where every click counts, as on a button or a checkbox.
  - A finger that goes on to scroll lets go at `input.Away`, over no target, so scrolling a list picks nothing.
  - Act on the release, so a press dragged away cancels.
  - A node that takes a button's press hears that button let go once, and no button it didn't take. Where another node
    takes another button's press meanwhile, the first hears its release at `input.Away` then: a click does nothing, and
    a drag ends where it got to. A node removed while it is pressed hears the same. So a handler that acts on
    `PointerUp` without a `Clicker` or a `Click` asks `input.IsAway(e.Pos)` first, and never reads a value from a
    release's place. Comparing with `input.Away` itself misses it, as the position comes in the node's own space.
  - For a control drawn by hand, whose parts are something other than an index, use `widget.Click[T]`. Every press
    starts a click there, so check `Clicks` to act once on a double click.
- **Keys.** Space and Enter activate; arrows move; Home and End go to the ends; Escape closes what is open; Tab moves
  on. Ctrl+Shift+key is its own shortcut, apart from Ctrl+key. A disabled control takes no keys.
  - A button-like control acts on Enter as it goes down, and on Space as it comes up, as on Windows and in a browser.
    Space squashes it as it goes down. Button-like controls are buttons, checkboxes, switches, links, a section's
    head, and controls that open something: a drop-down, a colour button, a date field and a bottom bar's places.
  - The press by Space ends with nothing done when the control loses the keyboard or the window loses it. It ends too
    when the control acts some other way first, as by a click or Enter, so one gesture acts once.
  - A `StatusSwitch` whose state changes by itself under a press ends that press with `CancelPress`, pointer, finger
    or Space alike: the press was meant for what it said before, so its release does nothing and plays no sound.
  - Lists, trees, grids, menus and menu bars act on Space and Enter as they go down, as they move with the arrows. So
    do controls that measure a press, as the calibrator's tap and a `HoldButton`.
  - A held key acts once. Its repeats (`input.KeyPress.Repeat`) are taken and do nothing, so a held Space flips a
    checkbox once and a held Enter opens one row. Arrows, Page Up and Down, and keys that step a value repeat.
  - A control outside the package follows the same rule with `widget.ActKey`. Pass it every event, and call `Drop`
    where the control acts some other way.
- **Keys the browser keeps.** In a browser a page hears no Ctrl+R or F5, so give a control other keys. A view that must
  have every key, as a terminal must, implements `gunim.KeyClaimer`, and reports `ClaimsKeys` only while it does.
- **Back.** A phone's Back is Escape first, so what closes on Escape closes on Back. A widget with pages to go back to
  implements `gunim.BackTaker`, as `Stack` does. One that takes Escape at other times, such as a `Clearable` field or a
  grid with a selection, implements `gunim.EscapeTaker`, or Back leaves the program where Escape would have done
  something. Popups that a press outside closes, modals and drags need neither.
- **Focus.** A control is focusable while enabled. The ring follows `input.FocusRing` with a spring. When something
  hides, move the keyboard off it (`UI.FocusFirstLaidOut` reaches a node laid out this frame).
  - A node that hides a subtree over a glide, as a `Fold` shutting, implements `gunim.Closer`. While `Closing` is
    true, Tab passes the subtree by, a press inside it gives it no keyboard, and the keyboard inside it moves to the
    control before it in Tab order before the next key and the next frame.
- **Hit tests use where things are drawn.** While rows, tiles or events spring to new places, test the pointer
  against their drawn position (`anim.Float.Value()`), never against where they are heading (`Target()`).
- **Hover follows content.** When content scrolls under a resting pointer, work out the hover again from the last
  pointer position on every frame of the scroll.
- **A finger's scroll that ends.** A finger dragged on a touch screen reaches nodes as `input.Scroll` with `Touch`
  set, offered to the node under it first and then to those round it. As the finger lifts, `input.ScrollEnd` goes the
  same way. The node that took the finger's latest scroll keeps its scrolls, its fling's too, and hears their end
  even once it slides from under where the finger landed, as a snackbar swiped aside does; one taken out or hidden
  meanwhile does not, and its fling ends. A fling never goes to what lies behind under the landing point: one that the
  node and those round it decline ends. A node built again while it flings goes on, though: where the one taken out
  lay under the landing point, what replaced it there takes the rest of the fling, so a list built again with more
  rows, at the same offset, flings on. A card swiped from under the point and then taken out still ends its fling. A node that follows the finger, as a sheet dragged by what its body leaves, settles on it and returns
  false, so the nodes round it hear it too. The fling that may follow comes as scrolls with `Fling` set, which such a
  node leaves alone. A node that scrolls with a finger moves by each `Touch` scroll's `Delta` on that frame, with no
  spring to ease it there, and so with each frame of the fling: the engine's fling already runs Android's curve, and a
  spring after it leaves the content behind the finger.
- **A drag that takes a press from what it began on.** A node that drags its children, as a `SwipeAway` drags its
  child down, leaves a press within the slop to the child under it, so a tap on a button presses the button. A
  finger that goes on past the slop scrolls, and the node takes the scrolls. For the mouse, the node is an
  `Overhearer`: it watches the press, and once the pointer is past the slop it calls `UI.TakePointer`, and the child
  hears its release at `input.Away` and does nothing.
- **Every control works from the keyboard.** A part that takes a click (a chip's remove cross, a split's divider, a
  curve's point) has a key too.

## Look: the theme

**Every look comes from a token.** Colours, sizes, radii, paddings, fonts and springs are tokens, declared in the
package's `theme.go`. A literal colour or size in `Paint` is a bug; `TestTheLooksComeFromTheTheme` catches the ones it
knows.

```go
ChipFill   = theme.Color("chip.fill", color.NRGBA{...})        // a colour
ChipInk    = theme.Foreground("chip.ink", color.NRGBA{...})    // a colour drawn on top: text, icons
ChipRadius = theme.Length("chip.radius", 12)                   // a size in logical pixels
ChipSize   = theme.FontSize("chip.size", 12)                   // a size of text, which the user's text size scales
ChipHeight = theme.TextRow("chip.height", 24)                  // room for a line of text, which grows with it
```

- **Keys** read `<widget>.<part>[.<state>]`: `button.primary.hover`, `scroll.bar.width`, `menu.row.height`.
- **Defaults are the dark theme.** `widget.Dark()` is the defaults; `widget.Light()` sets a light value for every
  colour. `TestTheLightThemeGivesEveryColourALightValue` fails for a colour token that Light leaves dark; give it a
  light value, or add it to `bothThemes` with the reason.
- **Text and icons use `Foreground`.** It fades through clear as the theme switches, so text never smears into its
  background mid-switch.
- **Reuse before declaring.** `Ink`, `Accent`, `TextSize`, `Font`, `MonoFont`, `FocusRadius`, `KnobShadow`,
  `ScrollFade` and the fills of buttons, fields, menus and cards cover most needs. A new token is for a look that
  differs on purpose.
- **A token that follows another until a theme sets it** reads as `t.GetOr(th, fallback)`, or through a token made
  by `t.Or(fallback)` for a field that takes a token: `ChipInk.GetOr(th, Ink.Get(th))`, `ToastBodySize.Or(TextSize)`.
  Through a switch between a theme that sets t and one that leaves it, the value glides between what each theme
  resolves to. Where the fallback is no value of t's type, mix by `t.Share(th)`, which glides from 0 to 1 with the
  switch. Never choose by whether the theme a switch heads for sets a token: that choice flips on the switch's first
  frame, and so does a choice by `tok.In(th.Active())`. `TestNoCodeChoosesByTheThemeASwitchHeadsFor` fails on
  either. `theme.ScaleText` sets only `text.scale`, so a size a theme leaves out stays unset and keeps following its
  fallback. In a scope whose theme leaves `text.scale` out, every size, the scope's own included, takes the scale
  around it and follows it as it changes, so a scope keeps to the user's text size.
- **An app's one-off value**, such as a 7 px gap in one row or a colour seen once, is `theme.Fixed(v)`: a token
  that holds v in every theme, so the app needs no declared token for it. A widget in gunim declares its tokens.
  An unset token reads as the zero value.
- **Another package's light values** go in an exported `Light []theme.Entry`, added as
  `widget.Light().With(calendar.Light...)`. `calendar` and `audioui` do this.

**Boxes.** `widget.Box` is the CSS `div`: padding, a fill or a top-to-bottom gradient, a radius, an edge drawn inside
it, drop shadows, a fixed or least size, and the child aligned in the room left. `Card` is a `Box` with the card's
tokens. `widget.Overlay` lays children over a base, each at an `Align` of it plus an offset, as `position: absolute`
does. Build a design's boxes from these, not from a node of your own.

```go
code := widget.NewBox(label)
code.Fill, code.Radius = widget.FieldFill, theme.Fixed[float32](8)
code.Edge = theme.Fixed(line)                 // 1 px, inside the box, round its corners
code.Height, code.Align = 28, widget.AtLeft   // the label centred down the left
code.Padding = theme.Fixed(geom.Insets{Left: 10, Right: 10})

side := widget.NewBox(nav)
side.Fill, side.Edge, side.Sides = sideFill, widget.DividerInk, widget.EdgeRight  // a line down its right side

page := widget.NewOverlay(screen).Add(menu, widget.AtTopRight, geom.Pt(-28, 96))
```

**States look alike.** Hover lightens the fill through the hover spring. Press squashes through its spring. A
toolbar's buttons light by their fill alone, with no edge, and the fill deepens as they are pressed. A toolbar's
button that is on shows its accent ink too, and a contrast theme rings it (`toolbar.active.edge`). A button that
shows an icon alone with no fill at rest rests in the quieter `button.icon.ink`, and its icon brightens to
`button.icon.hover` under the pointer. A danger one rests in danger's red (`button.danger.icon`), and under the
pointer fills with `button.danger.hover` and turns its icon to `button.strong.ink`. A button that is on (`Active`) takes
`button.active.ink`, and a plain one also a tint of the accent and an edge in it (`button.active`, `button.active.edge`).
Disabled fades the whole control through `Faint`, to the theme's `faint.opacity` (`FaintOpacity`, 0.6 by default). A
link has no fill to lighten: its ink glides to `link.ink.hover` under the pointer, to `link.ink.press` while pressed,
and to `link.ink.disabled` as it is disabled, as a browser greys a link, with its underline on hover and press. Focus
draws `FocusRing`. Selection uses `Accent`. A text field shows its
states on its edge instead, as a browser's input does: hover lights it (`field.border.hover`), focus turns it `Accent`
with a halo outside (`field.focus.halo`, `field.focus.width`), a `Problem` turns it red (`field.error`) with the words
under the field, wrapped to its width on up to four lines and the field as tall as they need, gliding to the
height of other words while they show, and disabled gives it `field.disabled.fill` and `field.disabled.edge` while
what it holds fades. A press that drags a number lights the edge over `field.pressed` and holds the halo back until it
lets go. As an empty field takes the keyboard, its placeholder slides `field.placeholder.gap` clear of the caret.

**Rows.** Every view of rows draws its rows alike, from the row tokens in `widget/rowlook.go`. The row under the
pointer lights with `row.hover`, faded on `Quick`. A selected row sits on a band `row.inset` in from the view's sides
and rounded by `row.radius`, filled with `row.select` while the view has the keyboard and `row.select.idle`, a quiet
grey, without it. Both fills are quiet, so a selected row also carries the row mark: an accent bar at the middle of
the band's left side, `row.mark` tall and `row.mark.width` wide in `row.mark.ink`, which grows in with the selection.
A menu's and a palette's lit rows carry it too. A contrast theme also rings a selected row in its highlight
(`row.select.edge`). The row the keys are on shows a ring inside its band, `FocusWidth` wide in `row.cursor`, while the
view has the keyboard by Tab. That ring is the view's one focus mark: `GroupRing` shows only for a view with
no cursor row, as an empty one. A colour a theme leaves unset comes from its `Ink`, `Accent` and focus ink, so a theme
that sets only its base colours gets rows that match it.

**An app's own rows.** Rows that hold widgets of their own, as a sidebar's rows hold marks and buttons, draw gunim's
row look with the same code the views use. `widget.RowBand(w, top, h, th)` is a row's band, `row.inset` in from the
sides. `widget.PaintRow(p, band, look, th)` draws the row's states in it, each from 0 to 1 in a `RowLook`, so the app
glides them on its own springs: `Hover`, `Press` (a deeper hover in `row.press` while the pointer holds a row that acts
as it is let go, as a `Tree`'s row does), `Select` with `Focus` (the fill glides from `row.select.idle` to
`row.select`, with the row mark), `Cursor` (the ring) and `Bar` (the row mark alone, with no fill). `HoverFill` and
`SelectFill` take a token that wins where a theme sets it, as `Tree` takes `tree.hover` and `Table` `table.mark`. Each
state that shows is one quad. A band that glides to the row picked is a `widget.RowGlide`: the view calls `Pick(key,
top, h, th)` from its `Layout` on every frame, and from its input handler as a key or a click picks a row, so the
glide starts on the next frame; it calls `Drop(th)` while no row is picked, and paints it with `Paint(p, w, dy,
look, th)` under its rows. A new key glides the band from where it is drawn; the same key keeps the band on its row at
once as the row moves. Add the glide to the view's group. `Tree` draws its pill so, and `internal/gallery` shows a list
of the app's own rows built this way. `widget.RowInk` gives the row colours alone.
A `Tree` edits its rows in place: `OnRename` with `TreeItem.Renames` opens a field over a row on a double click or F2,
`DragRow` with `AcceptDropAt` and `OnDropAt` drags rows between and onto each other with a line that glides to where a
drop lands, and `OnMenu` asks for a row's menu.
A view with nothing to show takes an `Empty` node, drawn in the middle of its body, as `Table`, `DataGrid`, `Tree`
and `Histogram` do. `NavList` keeps its accent mark at the chosen row's left, in `nav.mark` and `nav.mark.width`.

**A chosen state shows at 3:1.** A state that tells which item is chosen, current, lit or checked shows at 3:1 or
more against what is round it (WCAG 2.2, 1.4.11), in Dark, Light and the contrast theme. A quiet fill may sit under
that, as the row tokens do, when the state carries a second cue that reaches 3:1: a mark, a ring, a line, a check
mark, a heavier face or an ink in a colour. The contrast theme shows each state more strongly than the theme under it.
`TestEveryChosenStateShowsAtThreeToOne` checks every stock state, listed in `chosenStates` in `widget/chosen_test.go`.
A new widget with a chosen state adds an entry there.

**Crisp at rest.** The engine draws each node at rest on the whole device pixel nearest where layout put it. It puts
the straight edges of the rounded rectangles the node paints on whole device pixels too, as a browser snaps a box; a
circle stays where it is asked for. Clips and layers snap the same way. So a 1 px ring covers one row, and a label's
baseline lands where Chrome puts it. A node a spring moves or resizes is drawn at its fraction, so it glides, and lands
snapped. While a node's own springs move, the node stays on whole pixels and everything it paints is drawn at its
fraction, so whatever they slide, scale or place glides. A part they only fade, such as a hover fill or a focus ring that
neither moves nor grows, goes in `p.Still()`, so it stays on whole pixels through the fade: Button, Chip, the rows of
NavList, List and Tree, Menu, Tabs, Checkbox and Switch do this. Never put a part a spring moves or scales under
`Still`: it would step a whole pixel at a time. A part a spring slides one way only goes in `p.StillY()`, or
`p.StillX()` for one that slides up or down: its top and bottom stay on whole pixels and only its ends glide. The line
under a chosen tab, a segmented control's pill and a slider's track do this. Paint a box's fill and ring at the box `Paint` gets. Text needs
nothing: the renderer rounds a baseline, and in a snapped box that is where Chrome rounds it. Hit testing,
screen-reader bounds and popup anchors use the drawn box.

**Edges.** A control's outline is a ring inside its edge, in the same op as its fill (`RRectOp.Inset`, through
`edged`), as CSS's `box-shadow: inset 0 0 0 1px` draws it. Its tokens are `<widget>.edge` and `<widget>.edge.width`,
clear unless a theme sets them. Button, IconButton, HoldButton, Badge and Chip draw one. TextField, TextArea and
NumberField draw theirs so too, with the focus halo as the same op's outer shadow (`paintFieldBox`), under `p.Still()`,
since their states only fade colours.

**Lists and tiles.** `List` and `TileGrid` draw their states under and over the app's own nodes. A row or a tile
under the pointer sits on `row.hover`, and one picked on `list.selected` or `tiles.selected`, which follow
`row.select`; a run of rows picked next to each other is one band. A tile selected also gets a ring of `tiles.ring`
over it, round the picture `TileGrid.Picture` names, and with `Checks` a check mark. A node that implements
`widget.RowStater` learns its state, `RowState{Selected, Hot, Cursor, Focused}`, to light its own text and icon. A
`VirtualList` tells its rows the same, from the pointer and its `Picked` and `Cursor`. A row lifted in
a drag sits on a body of its own (`reorder.lift`, `reorder.lift.edge`, `reorder.shadow`), and `reorder.slot` outlines
where it lands. `SetEmpty` gives either one a node to show while it holds nothing.

**Faces.** A widget whose words a design sets heavier than body text has a face token, `<widget>.font`, and a `Face`
field that wins over it. Unset, the token falls back to `MediumFont`, or to `Font` where a theme sets Font and leaves
MediumFont, so a theme that picks another family keeps to it (`widgetFace`). `button.font` and `badge.font` work so. An app's own dialog card sets its title as a `Dialog` does with
`widget.NewDialogTitle`, or with `widget.DialogTitleFace` at `DialogTitleSize`, so a theme's `dialog.title.font` reaches it.

**Text set as a design sets it.** A widget that lays out text starts its `text.Style` from `f.TextStyle(size)`, which
carries `f.Scale`, so line metrics round to device pixels as Chrome rounds them and the same text steps the same in
every widget. `Face.LineStep` gives the step for a part drawn beside a line. A test fails on any `text.Style{` written
out by hand outside the text package. A design's line height in px goes in `LineHeight`, its letter-spacing in
em in `Tracking`, and its font-feature-settings in `Features` ("tnum" for a figure that changes). An upper-case heading
keeps its text in its own case and shows `text.Upper` of it, made once per text, never per frame. `Label` has all four.
`text.LayoutSpans` rounds its lines the same way, so `RichText` steps as a `Label` does. Markdown is for reading at length,
so it sets taller lines of its own: `View.LineHeight` gives the step for a part drawn beside its first one.

**Marks colour, and move nothing.** The part of a name a search matched shows in `TextMarkInk` through `Label.Marks`
or `ListRow.TitleMarks`: `TextMark` ranges in bytes of the text, as `strings.Index` gives them. A mark is colour alone,
painted by `text.Run.PaintMarked` from the runes each glyph draws, so the text is shaped, wrapped, measured and cut
with "…" as it is without marks, and a screen reader reads it as before. A ligature takes a mark if any of its runes
has one, and the "…" takes none. Unset, `TextMarkInk` is the accent taken toward the ink until it reads at 4.5:1 on
every ground and row fill. A label without marks paints as one did before marks.

**Code and selections in text.** Inline code sits on a chip: `RichSpan.Code` in `RichText`, and code in markdown. The
chip is one `CodeChip` for each line the code sits on, with `text.code.*` tokens; its padding takes room beside the
code and none above or below it. A selection over lines is drawn by `SelectionShape`: rounded at its two ends and
square where it runs on, and ending with a wrapped line's letters.

**Markdown.** `markdown.View` has two densities. `Compact`, the zero value, suits a message or a note among widgets.
A preview of a file, such as a README, sets

```go
doc := markdown.New(source)
doc.Density = markdown.Document
doc.Highlight = syntax.ForLang
doc.Image = func(src string) *paint.Image { … } // optional; the view fetches nothing itself
```

and sits in a `Scroll` with a `Pad` round it. `Document` follows the measures of GitHub's pages. They are tokens in
`markdown/theme.go`, in ems of `TextSize`, so a document grows with the user's text; its colours follow the package
widget's until a theme sets `markdown.*`. `Image` answers with nil while a picture is on its way, and its words show on
a chip; call `Refresh` when it has come. A new kind of block gives its room in `over` and `under`, which collapse as
CSS's margins do, and a mark or a fill is painted in `scene`. To judge a change, run `example/markdown`, whose handbook
has every feature, beside the same file on GitHub.

## Motion

Everything moves; nothing jumps once the user can see it.

- **Springs from the theme.** `Quick` is for direct feedback: hover, press, focus, highlight. `Settle` is for things
  coming to rest or going away. `Bounce` is for things arriving, with an overshoot, as a `RadioGroup`'s dot
  springs in. A large panel that slides in from an edge, as a `Drawer` or a `BottomSheet`, arrives on `Settle`
  instead: phones never overshoot one.
- **The first layout jumps.** Keep a `laid` flag. Before the first layout, put every spring at its target, so a value
  set early shows at once instead of gliding up from zero. For an entrance the app asks for, give the widget a method
  that says so, as `Split.SlideFrom(v)` opens a split at share v and glides it to its share.
- **A part built in a layout shows in that frame.** `Children.Build` and `BuildAt` return the new child, which that
  layout's `Children` leave out: keep it and lay it out and place it in the same layout, as `TopBar` keeps its in a
  `builtKids`. The engine paints nothing of a node never laid out, so a part found only from the next layout shows
  a frame late, and a container that counts its parts to place the rest puts them in the wrong place for a frame.
  `GUNIM_DEBUG_UNLAID=1` logs each node painted before it was ever laid out.
- **A live graph's history jumps in.** `LiveGraph.Fill(samples)` swaps in a whole span at once, the head on the
  newest sample. This is the one jump on purpose: replaying the span through `Add` slides through it at its own
  pace, so old values show as current. Call `Fill` once for the span, when a page opens or a filter changes, and
  `Add` for each sample after it. A `Fill` on every tick steps the curve and never slides it.
- **Arriving and leaving.** Implement `gunim.Transitioner` to animate in on `Entering` and out on `Exiting`; the
  engine keeps the node until it reports settled.
- **A part stands still as the whole leaves.** A part that animates out only when it is itself taken away, as a
  `List`'s row, implements `gunim.LoneLeaver`. Otherwise a page waits for every row to shrink before it goes. A
  container whose children are not its own to wrap, as a `Dock`, fades them out itself and keeps them meanwhile with
  `gunim.LeaveHolder`.
- **Children can leave.** A child can remove itself, as a dialog does. Once it has left, the rest move up a place, and
  `Children.At` past the end gives an empty child. A widget with fixed slots, as a `Drawer`'s main view and panel,
  finds each child by its node with `Children.Of(n)`.
- **A size that moves.** A widget whose springs change the size its `Layout` returns, as a `Fold` opening, implements
  `gunim.SizeMover` and says how far the last `Step` took it. What follows it in a `Row` or `Column` then moves with it
  on every frame. Without it they spring after it, a spring behind a spring, and lie over it on the way. A container
  of your own places its children right after each other and needs nothing, or reads `Child.SizeMoved`.
- **Frames only while moving.** `Step` reports true only while something moves. A widget out of sight (on a hidden
  tab, scrolled away) asks for no frames.
- **Draw another clock at `Frame.Present`.** A frame lights the screen a few refreshes after it is drawn. A playhead,
  a meter or anything else that follows the sound or a video draws it as it is at `f.Present` (`ui.Present()` in
  `Step`): `Mixer.HeardAt(f.Present)`, `Voice.PositionAt(f.Present)`, or `Analyzer.At = f.Present` before it measures.
  Springs and fades keep to `Delta`.
- **Sound cues.** Play the cue for what happened: `CuePress` (an activation), `CueToggleOn`/`CueToggleOff`,
  `CueSelect` (a choice among several), `CueTick` (a step on a scale), `CueOpen`/`CueClose` (something shown or put
  away). `act` plays it for you.

## Room

**Draw inside the box.** Paint everything inside the size `Layout` returned, allowing a focus ring's 3 pixels round
it. The test helper `spills(ops, box, reach)` lists anything drawn outside.

- **A part drawn past the box on purpose** takes the pointer there too. The node implements `gunim.Overhanger`, and
  `Overhang` says how far past each side it draws now, as a slider's knob at the end of a track that spans the
  slider. A point there reaches the node only where no neighbour's box lies, so a neighbour keeps its clicks. A clip
  round the node still cuts the part off, for paint and input alike.
- **A part smaller than a fingertip** takes a finger from beside it. The node implements `gunim.TouchReacher`, and
  `TouchReach` says how far past each side a finger's press still reaches it, as `audioui.Fader` does. The mouse still
  has to be on it, a neighbour keeps its own box, and of two in reach the nearer takes the press.
- **A divider or an edge inside a node** that is narrower than a fingertip takes a finger from beside it by
  `gunim.TouchClaimer`, as `dock.Dock` does.
- **Labels along a scale never touch.** Where they have no room, show every second, fourth or eighth label from the
  start, the fewest skipped that keep them apart, and the last, as a slider's tick labels do. The spacing stays even,
  and more room only adds labels. One dropped hides at once; one coming back fades in.
- **Text fits its room.** Cut a line with `text.Face.Fit` against the width `Paint` receives, so it ends in "…"
  and cuts between whole characters. Inside `widget`, a `fitText` keeps the cut from frame to frame. Lay out
  longer text with `MaxLines` and an ellipsis. Give a tooltip the whole text when it is cut.
- **Least width.** A node that wraps or shortens implements `widget.Shrinker` (`MinWidth`). `Row` and `Column` shrink
  their children in proportion to their size, and none below its `MinWidth`.
- **Rows, columns and grids.** `Row` centres its children across it and `Column` puts them at its left, as
  `Flex.Cross` says; `Flex.Align(n, cross)` places one child its own way, as CSS's align-self. A Flex short of room
  shrinks its children; with `Shrink` off each keeps its size and the rest runs past its end. Content taller than
  its window goes in a `Scroll`. `Grid` lays children out in `Px`, `Fr` and `Auto` columns and rows, each child
  filling its cell, so cards side by side take the height of the tallest.
- **Popups fit the screen.** Content opened with `UI.OpenPopup` implements `gunim.PopupFitter`: it is told the room
  above, below, left and right of its anchor, and keeps its width and height inside it. A popup with a shadow
  implements `gunim.PopupPadder`.
- **Too much content scrolls.** Inside `widget`, embed `scrolling` (as `Scroll`, `VirtualList` and `Menu` do). It
  gives the wheel, a finger, the scroll bar, springs past the ends, and the fade at an edge with more past it.
  Implement `gunim.Revealer` to scroll the focused part into view. `Scroll.Reveal` takes a box measured from the
  top of what shows; a row's box measured from the top of the content goes to `Scroll.RevealContent`. Mixing them
  up scrolls past the row by however far the view was already scrolled.
- **A view that scrolls itself** on both axes, as a grid, a timeline or a map, implements `BarView` and sits in a
  `ScrollBars`, which lays a `Scroll`'s bars over it, from the same code and tokens.
- **A finger on a bar.** A finger scrolls by dragging the content, and on a phone the content runs to the edge,
  under the bar's strip. So a bar takes a finger only while it shows, faded in or kept at rest by `ScrollbarRest`, and
  only along its thumb, which it then drags; everywhere else a finger's press is the content's, a row's or the last
  column's tile's to its outermost pixel. The mouse keeps the whole strip, where a press beside the thumb pages.
  `Scroll`, `VirtualList`, `Menu`, `TileGrid` and `ScrollBars` all keep this rule; a new view that scrolls gets it
  from `scrolling`. `UI.ByFinger` tells a `PointerClaimer` which it is.
- **A handle for a long list.** A list too long to scroll through by hand sets `FastScroll` on its `Scroll`,
  `VirtualList` or `TileGrid`. Once the content is four views long, a finger's bar turns into a handle of one length,
  `ScrollHandleLength`, which a finger takes `ScrollHandleReach` in from the edge, and which runs the view through the
  whole content. Its length never follows the content's, so it doesn't grow or shrink as rows come or are measured.
  The bar turns into the handle while it is hidden, and grows into it where it shows, never from one frame to the
  next. A `VirtualList`'s or a `TileGrid`'s `Index` names the row or tile at the top of the view, as its letter or
  its day, and a `Scroll`'s `Index` the place in its child at the top of the view, for a child that knows what lies
  where, and a tag beside the handle says it while a finger holds the handle, or the mouse drags the bar. A thumb
  held stays under the pointer as the content grows or shrinks. As on Android, a finger level with the handle and
  within its reach takes the handle while it shows, over a row's button at the edge; the mouse keeps the thin strip.

**Work only on what shows.** A widget that holds a collection does work for the items in view, per frame, per key
and on open. 100 000 items must cost the same per frame as 100.

- Build and paint only rows in view; keep row tops in a structure with prefix sums (`VirtualList` uses a Fenwick
  tree).
- Hit-test by search, never by walking every item.
- Take new keys in time in the part that changed: `VirtualList.SetKeys`, `Tree.SetKeys` and `Table.SetKeys` walk the
  rest once, with no map, so a branch opened in a tree of 100 000 rows costs what the branch does.
- Measure widths once when the items change, never per frame.
- Key caches on an edit version, never on a string rebuilt and compared every frame.
- Add a benchmark at 100 000 items for any widget that holds a collection.

## Accessibility

Every interactive widget implements `gunim.Accessible` (`Access()`) and, when a screen reader can act on it,
`gunim.AccessActor` (`AccessAct`). It reports a role, a name (its `Label`, or `Tooltip` when it shows none), its value,
and `StateDisabled` while disabled (`Control.accessState` gives it). While disabled it offers no actions, and `Why` is
its description (`Control.accessHeld` does both). A view of rows publishes the rows in view.
A widget that draws no name of its own takes a `Label` for screen readers, as `NavList` does, and passes it to
`accessName`. A name such as "Pages" then doesn't also pop up as a tooltip. `Tooltip` stays the name where `Label` is
empty. A button's `Tooltip` is its description where it says more than the name. `TipText` turns the `TipHint`
before a tooltip's hint line into a line break for screen readers.

A view whose children join the tree in another order than they stand on screen, as `VirtualList` builds its rows as
they come into view, implements `gunim.AccessOrderer`, so a screen reader walks them in screen order.

A view that stands labels beside its children, as each part of a `Form` does, implements `gunim.AccessNamer`, and each label is the name
of the child beside it where that has none. A name that is only a hint, as a field's placeholder, sets
`access.Info.Hint`, and gives way to the label too.

Each thing reads once. A view that reads what it holds as parts, as `Menu` and `Table` do, sets `access.Info.Leaf`, so
the nodes inside it, such as a menu item's avatar, say nothing again. A view that reads its rows through the rows' own
nodes, as `Tree` does, gives its `VirtualList` the `listThrough` voice, and each row is an item of the view. A view with
a cursor shows a screen reader where it is: as `Active` for parts, or as `gunim.AccessFocusHolder` for rows that are
nodes. A row a press opens, as a tree's, also offers `access.ActionSelect`, which only moves the cursor to it. A value
reads as it shows, as a slider's does through its row's `Format`. A state reads apart from the others, as Shift's "Caps
lock" does from Shift on for one letter, and news the user must hear at once, as a PIN pad's wait, comes as a
`RoleAlert` that appears. A node lies, for a screen reader, where it takes a press: one whose box is wider
than that, as a search bar round its pill, sets `access.Info.Bounds` on its own info, in its own space. The engine cuts
a node's bounds, and its parts', to the clips round it, so a row partly scrolled or slid out reads where it shows; one
the clips hide whole keeps its whole box, for a screen reader to scroll it in. `access.Node.Bounds` is that box, for
a screen reader and a finger; `access.Node.Whole` is the node's whole box, uncut, for a test that checks how large a
node is. Nothing that does nothing is a button:
a crumb for the place that shows reads as text.

A hierarchy reads as one. `Tree` is a `RoleTree`, and each row a `RoleTreeItem` with its `Level` from 1, and
`PosInSet` and `SetSize` among its branch's rows, as "level 2, 3 of 7". A branch has `StateExpandable`, and
`StateExpanded` while open. It takes `ActionOpen` while shut and `ActionClose` while open, which do what Right and Left
do on it.

A widget that shows a spinner reads `StateBusy` while it turns: `StatusSwitch` while busy, `PullRefresh` while it
refreshes and a named `Icon` that spins. The engine has a screen reader hear the change once as it starts and once as
it ends, as "Connecting, busy" and "Connected, done" (`gunim.AccessBusy` and `gunim.AccessDone`). A widget that says
its own words at the change through `UI.Announce`, as `PullRefresh` does, sets `access.Info.TellsBusy`, and the engine
says nothing of that node's change. A `ProgressBar` reads its `Label` as its name, so a person hears what is in progress, as "Uploading 3 photos, 40
percent". One whose amount is unknown reads no value, as ARIA's does, and is not
busy: the work goes on once it knows its size.

## Tests

- **Every frame.** For anything that moves or scrolls, assert on every frame, starting from an awkward state: half
  scrolled, a popup opened under the pointer, items changed while open, a value set before the first layout. An end
  state that comes out right can hide a jump on the way.
- **Helpers in `widget`.** `stage(t, root)` mounts a node in an offscreen window and returns a function that runs
  frames. `painted(node, size)` returns what a node paints. `click`, `doubleClick`, `rightClick` and `fingerScroll`
  send pointer input. `spills` finds paint outside a box. For popups, send input with `popup.Input(...)` and set the
  screen's room with `w.Offscreen().SetWorkArea(rect)`.
- **Golden ops.** `gunimtest.GoldenOps(t, path, w.Offscreen().Ops())` compares what a frame draws with a text file
  of its ops, and shows the lines that differ. Run the test with `-gunim.update` to write the file, and read the
  change in the diff. It needs no display, and the file is the same on every machine while the text is set in
  gunim's own fonts. `widget.FocusRings` counts the focus rings drawn in full.
- **Pixels.** `w.Pixels()`, or `gunimtest.Pixels(t, w)`, draws an offscreen window's last frame with the real
  renderer, in a hidden window, and returns the picture; `gunimtest.WritePNG` saves it to look at. Where no display or
  OpenGL is at hand, and on macOS and Android, the test skips. Assert on state first: a GPU rounds edges and blurs its
  own way, so a pixel check allows a little either side.

## Touch: the design language

The touch kit is for a screen worked by a finger, such as a Raspberry Pi with the Touch Display 2. These rules hold
for every screen built on it, so the apps that use it look like one family. `widget.Touch` sets the tokens that carry
them: lay it over a theme as `widget.Dark().With(widget.Touch()...)`. `example/kmshello` follows every rule here.

- **Size.** Every target is at least 48 logical pixels both ways: 84 device pixels, 7.2 mm, on the 5" display at
  scale 1.75. Spacing is on a grid of 8.
- **Type.** Inter, built into the program, in four sizes only: `FigureSize` (40) for one big figure on a screen,
  `HeadingSize` (24) for titles, `TextSize` (17) for body text and `CaptionSize` (14) for captions. Titles and
  figures are semibold (`BoldFont`). The words on controls are medium (`MediumFont`): a button's, a badge's, a
  check box's and a switch's label, the chosen tab and a PIN's digits. Body text is regular.
- **Contrast.** Text reads at 4.5:1 or more on what it sits on, a caption too (`CaptionInk`), and an edge that shows
  where a control is, a field's border or a key's, at 3:1 or more, as `paint.ContrastRatio` measures it. `TestTheTouchKitMeetsItsContrast` checks the
  kit's own, in both themes.
- **Colour.** Dark by default: a screen on a shelf is often in a dim room, and a dark one glares less. One accent
  colour. Three status colours: green for fine, amber for needs a look, and red for act now (`ToastSuccessInk`,
  `ToastWarningInk` and `ToastErrorInk`). Colour is never the only sign: each status also has an icon and a word.
- **Shape.** Cards are rounded by 16, buttons by 12, and chips are pills. Shadows go only under dialogs. Blurred
  layers are left out, since one makes the damage the whole screen (`CLAUDE.md`).
- **Motion.** The three theme springs only, and no tweens in widgets. A touch shows on the frame it lands. Things
  arrive with `Bounce`, leave with `Settle` and answer with `Quick`. Nothing moves at rest. A clock is the one tween:
  a `HoldButton`'s fill and a `PinPad`'s wait fill and drain at an even pace, as time passes.
- **Forms.** The page's title, then `TitleGap`. Each group, a question and its answers, is a part with a heading of
  its own and `GroupGap` round it. A label stands `LabelGap` over its own field and `FieldGap` under the field above.
  One primary, filled, button per page.
- **Layout.** One task per screen. Navigation runs down the left edge in landscape, with at most five places. Back
  is a swipe from the left edge (`Stack`) or a back button at the top left.
- **Touch only.** No hover, no tooltips (`Tooltips` is off), no right click. A long press is never the only way to
  reach something.
- **Words.** Plain English. A button says what it does: "Revoke laptop", not "OK". An error says what happened and
  what to do.

The kit's own widgets:

- `Stack` pushes and pops screens. A swipe from the left edge drags the top one off, and lets go on a spring with
  the finger's speed. On Android 14 and later the top screen follows the system's back gesture too, moving aside as
  far as `stack.back.follow` of its width, and back where the gesture is called off.
- `PinPad` takes a PIN on large keys. Its digits show as dots, never reach a screen reader, and are cleared as they
  are handed over. `SetWaiting` holds it after a wrong PIN, in the red of an error (`pinpad.wait.ink`). `Shake` shakes the dots with no wait. The digits
  take `pinpad.key.font`, and Delete is a plain icon until it is held. With `Enter` "" it has no key to hand the PIN
  over: the last digit does, and Delete stands at the bottom right, beside 0, as on a phone's own pad.
- `Keyboard` is a keyboard on the screen, under the content, for a screen with none of its own. It slides up while a
  field has the focus, and types into it through the same edits a phone's keyboard makes, through `UI.Type`. Shift
  on is a filled key (`keyboard.shift.fill`, `keyboard.shift.ink`).
- A key held on either glides to its pressed fill, `pinpad.key.pressed` or `keyboard.key.pressed`. Unset, that is the
  key's own fill a tenth of the way to `Ink`, so a press reads in a theme whose hover is a shade off its rest.
- `HoldButton` acts only once held down for a second, for the gravest changes, on top of a PIN. It fills from start
  to end as it is held, and shows a tick once it has acted. A screen reader's press acts at once; the PIN is the
  guard there.
- `Keyboard` cannot tell a keyboard plugged in. An app that sees one sets `Keyboard.Disabled`, and the keyboard on
  the screen stays down.

## Phone: a bar of places, a sheet and pull to refresh

Three widgets lay out a program for a phone held upright, and `example/phone` uses all three. Lists and grids select by touch.

- **`TopBar`** runs along the top of a page: a lead button (`LeadMenu`, `LeadBack` or `LeadClose`), a title, the
  page's actions as `TopBarButton` square buttons, and a row `Under` it for any node, such as tabs. Actions that would
  leave the title less than `topbar.title.room` ems fold, the last first, into a menu behind ⋮, and come back as the
  window widens; `BarAction.InMenu` keeps one there. `SetTinted` glides it to `topbar.tint` for a selection, and
  `Lifts(view)` lifts it once the view scrolls from its top. Its ground runs on up under the status bar. It takes no
  Back: the page decides.
- **`SearchBar`** stands in a top bar's place: a pill (`searchbar.*`) holding a lead button (`LeadMenu`, `LeadBack`, or
  a magnifier for `LeadNone`), a hint and an `Action` at its end. A press on the pill, Enter or Space opens its
  `SearchPage` over the window's root, growing from the pill: a head row with ←, a bare field that takes the keyboard
  so a phone's keyboard comes up, and × while it holds text, and under a hairline the results, any node, down to the
  keyboard. A phone's Back, Escape and ← close it back into the pill where it stands now, and the keyboard goes back
  to the bar; opened again while it shrinks, it comes back. The program fills the results from `OnChange`, or gives
  a node with `SetResults`, shows a search under way with `SetSearching` and the count found with `SetFound`, which a
  screen reader hears as it changes, and with none the page says so (`searchbar.nothing`). A phone's keyboard labels
  Enter Search (`input.TextState.Search`), which runs `OnCommit`. A screen reader hears the pill as a button that
  opens a popup, lying where the pill does, which alone takes a tap, not across the whole bar, the buttons that show, and the page as a modal dialog with Close, busy while it searches. A bar taken
  out of the tree takes its page with it, and a disabled bar opens nothing.
- **`BottomBar`** shows one page at a time over a bar of 3 to 5 places, each an icon over a label, with a count or a
  dot on the icon's corner, ringed in the bar's fill (`bar.badge.*`). A pill glides behind the current place's icon. In a window `BarRailFrom` wide or more the
  bar stands as a rail down the left, and it slides from one form to the other as the window changes width. The
  bar keeps clear of the system's navigation bar, and its ground runs on under it. A screen reader hears a tab list.
- **`NavDrawer`** holds a page and a `NavList` of places at its start edge, under a `Header`. Below `RailFrom` (600)
  it hides, and slides in over the page with a shade as it is opened, by `SetOpen` or a finger's swipe in from the
  edge, which it follows and keeps from the system's back gesture (`EdgeSwipeKeeper`). A swipe back, a tap on the
  shade, Escape, Back and choosing a place close it. Over the page it is a modal. From `RailFrom` it stands as a rail
  of the places `Rail` names, drawn as a `BottomBar`'s rail, with ☰ over them; from `StayFrom` (840) it stays open
  beside the page. The forms slide from one to the next as the window changes width. gunim's `Drawer` is another
  thing: a panel at the end edge that narrows the page.
- **`BottomSheet`** slides up over the page from the bottom, half open, or as tall as its body where that is
  shorter. It is a modal: mount it over the window's root, as a `Dialog`, and it takes the keyboard and gives it back
  as it closes. Its header holds the title and a close button, as a `Dialog`'s and a `Drawer`'s do, and its body lines
  up with the title (`sheet.body.padding`). A drag on its top moves it between half and full. A drag up on its body opens it full first, and then
  scrolls the body. A drag down scrolls the body back to its top first, and then takes the sheet down. A fling down from half, a tap above it, Escape and Back close
  it, and `OnDismiss` runs. It sinks as Android's back gesture goes (`sheet.back.follow`), and comes back up where the
  gesture is called off. It keeps above the keyboard on the screen, and stands centred, `SheetWidth` wide, in a
  wide window.
- **`SwipeAway`** holds a node a swipe down sends away, as a music player's bar at the foot of a page. The child
  follows a finger or the mouse dragged down and springs back short of `swipeaway.reach` of its height, and where the
  system or a second finger calls the drag off (`input.ScrollEnd.Off`). Past it, or
  flung down, it slides on out of sight, `OnDismiss` runs, and its room closes up, so what lies after it in a `Flex`
  moves with it. A tap within the slop is the child's; a drag that starts up or sideways goes on to the page. Gone,
  it takes no room and no pointer, and the keyboard leaves it; `SetGone(false, u)` brings it back. A screen reader
  hears a group named `Label`, with Close and Dismiss (`swipeaway.dismiss`), and nothing while it is gone. With
  `Sideways`, it holds a row of a list that a swipe to either side sends away: the row follows a drag that starts
  sideways, goes out the side it was swiped to, and its room closes up; a drag that starts up or down scrolls the list,
  and a `List`'s grip still lifts the row. Give the program's own way to close it
  too, such as a close button. With less motion it goes and comes back at once. `example/phone` has one on its Notes
  page.
- **`FloatingButton`** is a raised button in the end corner of the page, `FabSize` high, with an icon and a label,
  over the page in an `Overlay`. A press runs `OnClick`; with `SetMore` it opens small buttons over a shade instead,
  `FabItemSize` square with their labels before them, a press on either running `OnAction` with the `BarAction`'s
  Key. Open, the button folds to a cross; `Shrinks` folds its label while a view is scrolled from its top. It keeps
  above the keyboard and above a `Snackbars` card given to `Clears`, and its small buttons keep below the status bar,
  closing up and then standing in more columns on a short screen. Tab reaches it, Enter opens, the arrows move among
  the small buttons, and Escape, Back, the shade and the cross close, the keyboard coming back to the button. A
  screen reader hears it named `fab.close.name` and expanded while open.
- **`AlertDialog`** is a small modal dialog in the middle of a phone's screen: an icon on a disc, a title, `Text`, a
  node such as a field, and one to three `DialogButton`s at its end, `Main` filled and `Danger` red. Mount it over
  the root. It stays above the keyboard, scrolls its words and node where they are too tall, and stacks its buttons
  where they don't fit side by side. The field takes the keyboard first, or else the main button unless it is red.
  Enter presses the main button; Escape, Back and a tap on the shade cancel (`NoCancel` keeps the tap). `SetBusy`
  shows a button working, with `StayOpen`. A desktop's `Dialog`, which drags, shares its fill, radius and shadows.
- **The paste field.** Where the program can't read the clipboard, as a page a browser serves without HTTPS,
  `gunim.UI.Paste` opens an `AlertDialog` over the whole window, with a line on how to paste (`paste.text`) and a
  `TextArea` to paste into. Its text state asks for the system's menu (`input.TextState.SystemMenu`), so the web
  driver lays its own field over it and a long press or a right click there is the browser's, with its Paste. The
  paste goes where it was asked for and the field closes; Cancel, Escape, Back and a tap outside close it. A widget's
  own Paste, as the edit menu's, goes through `UI.Paste`; a paste key in a field stays the platform's.
- **`Crumbs`** shows a path as a row of the places along it, as a phone's file manager shows it under its top bar:
  `Home`'s icon in place of the first place's name, then each folder, the last tinted (`crumbs.last`). A `Crumb`'s
  own `Icon` shows before its name, or with `IconOnly` in place of it, the name still read out. It shares
  the places of `AddressBar`, without its field: a tap or a click goes there through `OnGo`, the row shows its end,
  and a finger's drag or the wheel slides a long path along, fading at the edges. Each place is `CrumbsHeight` tall
  to the touch and keeps its name on one line. The last, the place that shows, takes no press: a tap, a click,
  Enter or Space on it goes nowhere, and it does not light. Tab reaches the row as one stop, the arrows, Home and End
  move between the places, the last among them, and a screen reader hears a group named Path, the last place in it
  as text described as the current place (`crumbs.here`), with nothing to press. An empty path takes no room.
- **`PullRefresh`** holds content that scrolls. Pulled down from its top past `PullReach`, it runs `OnRefresh` with
  the refresh's number, and a disc spins until the program answers with `Done` or `Fail` and that number. A refresh
  unanswered for `Timeout` fails, and a pull during a refresh starts no other. The mouse pulls from a part of the
  content that takes no press, F5 and Ctrl+R refresh, and a screen reader has a Refresh action. With less motion the
  spinner stands still.
- **`Snackbars`** holds the part of the window above its bottom bars, and `Show` puts a short notice at its bottom:
  a line of words, wrapped to two at most (`snack.lines`), and to as many more as the text is larger, up to four
  (`snack.lines.most`), and an action such as Undo, which stays whole at its end. The card stands centred, `SnackWidth` wide at
  most, above the keyboard, in the page's opposite colours (`snack.*`); a floating button in the page stands `Lift`
  higher. It slides up and fades in, stands for `SnackFor` or the snack's own time, and slides away by itself; it asks
  for no frames while it stands. A new notice cuts the one showing to `SnackMin`, unless it is `Whole`, which stands
  its whole time, for an Undo a person must have the time to press. A finger's swipe sideways sends it
  off that side. A press on it, or the keyboard on its action, holds it, and a press begun in time counts. It takes no
  keyboard as it shows, Tab reaches its action, and the keyboard goes back as it goes; a program's key presses it with
  `PressAction`. A screen reader hears a status, once; while one reads the window (`UI.ScreenReader`) a notice stands
  twice as long, and one with an action until it is used or sent away.
- **`ListRow`** is a row a press opens, as a file in a folder: a lead (`Lead`, an icon on the soft ground
  `listrow.lead.fill`, or a `Picture`), a `Title` with an optional `Detail` line under it, and `End` words and an
  `EndIcon` at the end, all in the middle of its height. It draws its hover, press, glow and keyboard ring with
  `PaintRow`, and the selection and cursor a `VirtualList` tells it, the selection pale while the keyboard is
  elsewhere (`RowState.Focused`). With large text the end's words go under the title where it would keep less than
  `listrow.title.room` ems, and then the lead goes. In a `List`, set `Plain`. `TitleMarks` colours the part of the
  title a search matched. With `Fades`, a new title and new end words fade in as the ones before fade out, for a row
  whose words change while it shows.
- **`TouchSelect`** has a `List` with `Multi`, or a `TileGrid`, select as a phone's does. A tap opens an item, and a
  long press starts selecting and selects it; a drag on from the long press selects the run to the finger and scrolls
  at the ends. While selecting, each item shows a round check box (`select.check.size`, which grows with the text),
  a tap adds or takes away, and the last one let go in any way, Escape or Back stop. Items changing under a drag
  (`SetLen`, `Reorder`, `Rebuild`, rows taken away) end it, so the selection never holds an item that isn't there.
  `OnSelecting` tells the program, as to tint its top bar; `SetSelecting`, `SelectAll` and `ClearSelection` are its
  setters, and `SetSelecting(true)` does nothing without `TouchSelect`. A screen reader hears the count. With the mouse, a click with Ctrl or Shift starts selecting, and a tile's check box shows under the pointer.
  A `VirtualList` with `TouchSelect` selects the same way, by key, and keeps its rows picked as it scrolls and builds
  rows again; a key `SetKeys` takes away leaves them. While selecting it takes every press on its rows, over what the
  rows take themselves, so a row that is a button adds or takes away rather than opens. Its rows picked cost a frame
  nothing past the rows built: `SelectAll` on 5,000 rows paints as one.
  `Pickable` names the rows that may be picked; a row it refuses, such as a heading, keeps its own presses and
  its place, and neither a run nor `SelectAll` takes it.
- **`Grips`** puts a grip at the end of each row of a `List` with `OnReorder` (`list.grip.width`, a finger's width),
  as a phone's queue put in order by a finger. A finger or the mouse on a grip lifts its row at once and carries it,
  and the views round the list scroll as it nears their edges; a finger on the rest of the row scrolls or taps as
  ever. A drag that the system or a second finger calls off puts the row back. A screen reader hears each grip as a
  button named by `GripName`, with Move up and Move down (`list.move.up`, `list.move.down`). Set it before the first
  `Sync`.
- **Headers that stick.** A `VirtualList` with `Sticky`, which names its header rows, and a `TileGrid` with
  `StickyHeaders` hold the header of what is at the top of the view there, on `sticky.fill`, while it scrolls under
  it, and the next header pushes it out. The header takes the pointer over what lies under it, the top's fade gives
  way to it, a row or tile brought into view comes to rest under it, and a screen reader reads it before its group.
  It does so from the first frame it is held, whole at once, also on the frame the grid or list is built or its rows
  come. A part that must stand over its siblings for the pointer goes last among them with `UI.InsertAt`; the
  children a layout's `kids` holds are those it began with, so one built in the same layout, before others, is
  raised whatever `kids` says.
- **A photo page's tiles.** A `TileGrid` with `PerRow` 4 lays its tiles out four to a line, filling the width between
  its padding exactly. The width comes from the grid's, and the height is the width times `Size.H` over `Size.W`, so a
  square `Size` makes square tiles. Each column's edges, the gap and the padding fall on whole device pixels, and the
  pixels left over go one each to columns spread across the row: no seam at the right edge, no column dropped for
  rounding, and the rows stand on the same pixels as they scroll. `Gap` and `Padding` set the room for one grid over
  `tiles.gap` and `tiles.padding`. Unset, they are the theme's, and `theme.Fixed(0)` puts tiles edge to edge. Groups,
  sticky headers, the keys by row, building only the tiles in view, and keeping the first tile shown in view as the
  screen turns all work as with columns of `Size`. A width too narrow for `PerRow` tiles of a device pixel each lays
  out as many as it holds, one at the least, so no tile is less than nought wide. `HeaderHeight` is held to whole
  device pixels, so the rows under a header do too.
- **Content above the tiles.** A page whose tiles have a block above them, as a folder's sort line and rows over
  its photos, gives the block to the grid with `SetTop`, rather than putting the grid in a `Scroll`: a grid lays
  out as tall as its view, the view it builds tiles for. The block stands across the grid's width, as tall as it
  lays out, and scrolls with the tiles in the grid's one scroll, which still builds only the tiles in view. A block
  that grows or shrinks moves the tiles with it at once, and where it is out of view above the view moves with it,
  so what shows stays still, a band being drawn too. A new block is built before the old one goes, so a node it
  takes over keeps the keyboard. Its presses are its own, the scroll bar's strip included, the wheel and a finger
  over it scroll the page, a screen reader reads it first, and the sticky headers are held at the top of the view
  once it has scrolled away. The first row, brought into view, brings the block with it. A page built again reads
  `TilesOffset` from the grid before and puts the new one there with `JumpToTilesOffset` before its first layout:
  the tiles and the headers then show where they were at once, with nothing fading in, also where the new block is
  taller or shorter. A grid not put back fades its headers in, as ever.
- **Room under the last row.** `Below` is room under a grid's last row, past `Padding`, on whole device pixels: a page
  with a floating button over its foot sets it to the button's height and the room round it, a token of the theme's or
  `theme.Fixed`, so the last row scrolls out from under the button while tiles edge to edge keep no room at their
  sides. Unset, a grid ends at its last row.
- **`PhotoPager`** shows a program's pictures one at a time on a dark ground, in every theme. The program decodes:
  the pager asks for the picture shown and those either side at the size they stand (`want`), keeps only those
  three, and asks again, larger, up to `MaxPixels`, for one zoomed past what was decoded, and smaller once it is not.
  A swipe goes on, a pinch, a double tap, Ctrl with the wheel and + and − zoom (`photo.zoom.*`), a drag moves a picture
  zoomed in and on past its edge goes on, a drag down closes (`OnDismiss`), and a drag up and Up pull up the details.
  Escape and Back zoom out, then put the details away, then close, and pass on with none of that to do. With `Key`,
  `SetLen` after a delete or an insert keeps the picture shown. It can grow from the tile it was opened from (`Arrive`) and shrink back to
  it (`Home`). A screen reader hears each picture's name and place, and has Previous and Next.
  An item can be a video (`Photo.Video`): the pager shows its still, `Image` or `Thumb`, or a dim box where it has
  none, with a play mark over it, a light triangle in a dark circle `photo.play.size` wide. A tap on the mark, a
  finger's 8 dp round it included, Enter and Space, and a screen reader's Play video (`photo.play`) all call `OnPlay`;
  a tap beside it shows and hides the bar, as on a picture. A video doesn't zoom.
- **`Chip`** with `OnClick` is a button too, as a chip that opens a place: it lights, deepens as it is pressed
  (`chip.press`) and glows from a finger, Enter and Space press it, the ring goes round it whole, and a screen reader
  hears a button named by its label, with Remove beside while it shows its cross. `chip.box` gives it a taller box
  for a finger round the chip: a phone's row of places sets `chip.height` 32 and `chip.box` 48 in a `Themed` scope.
  `chip.radius` rounds a chip's corners, at most half its height: its default makes a pill, and a theme sets 8 for
  squarer chips.
  With `Filter` it is a filter chip, as a phone's search page offers over its results. It is outlined in
  `chip.filter.edge` while it is not chosen, and filled in `chip.chosen.fill`, with its words in `chip.chosen.ink`,
  while `Chosen` is set. The change glides, but a chip laid out chosen shows so at once. The fill alone tells a
  chosen chip unless the theme opts in to more, so the fill must then be strong. With `chip.chosen.tick`, as
  Material's filter chips have, a chosen chip shows a tick at its start, in the chosen ink: it takes the icon's place,
  or the chip widens for it as it is chosen. `chip.chosen.edge` rings a chosen chip. With either, a pale fill is
  enough, the tick on it or the edge on the page at 3:1. Its end shows a cross only
  with `OnRemove`, and `Menu` puts a ▾ there, drawn as an icon, for a chip that opens a menu or a sheet; the whole
  chip is then its body. A press on the body runs `OnClick`, and one on the cross runs `OnRemove`. `chip.target`,
  48 in `Touch`, is the least size each way of a finger's press on each. A filter chip's box is that tall, the chip
  `chip.height` high in its middle, so a row that slides and clips leaves the target whole. A chip with a cross is
  wide enough for its body to keep 48 across beside the cross's. Its sides reach past its box for a finger
  (`TouchReacher`) as far as the cross's target passes its end, so two chips share the gap between them down the
  middle. Delete and Backspace run `OnRemove`. A screen reader hears a checkable button, checked while chosen,
  opening a popup with `Menu`, with Remove as an action of its own. `AccessField` gives it a field a screen reader
  hears first and nothing shows, so a chip that shows "Documents" reads as "Type, Documents". The app sets `Chosen`, as a press turns the
  filter on or off.
  **`ChipRow`** sets chips in one row that slides sideways where they don't fit, with a finger's drag that is mostly
  sideways, the wheel, and Tab, fading at the edges. Each child, a chip or any other node, keeps its whole width,
  also one wider than the row, as large text makes: its words stay whole, and the row slides to its end.
- A `NavList` label too long for its row takes up to three lines, and the row grows to hold them. A `NavItem` with
  `Divider` is a thin line between two groups of rows, `nav.divider.room` above and below, that the pointer, the arrow
  keys and a screen reader pass by. A `BottomSheet`'s title takes two lines too, and its close button's box is
  `sheet.close.box`, 48 in `Touch`. A `TopBar` puts an action it has no room for straight into its menu: it never
  shows on the bar first.
- `icon.Icon.Filled` paints an icon's closed shape filled, as a folder filled in, for a chosen or a strong state. An
  icon with no closed shape, as a chevron, stays as it is.

## Checklist for a new widget

1. `NewX` returns `*X`; settings are exported fields; the doc comment says what it is, how it moves, and its keys.
2. Callbacks are `On…` fields of the one shape, run through `act`. Add the type to the `structs` list in
   `widget/callbackshape/callbacks_test.go`; `TestEveryStructIsListed` fails until you do.
3. State has a getter and a setter taking `u`; the setter animates once laid out, jumps before, and takes nil. Add the
   setter to `TestEverySetterTakesANilUI` (`widget/nilui_test.go`, or `calendar/nilui_test.go`).
4. An interactive widget embeds `Control`, uses `Clicker` for clicks, and works from the keyboard.
5. Every look is a token, with a light value in `Light()`; text and icons use `Foreground` tokens. A chosen state
   shows at 3:1 or carries a second cue: add it to `chosenStates` in `widget/chosen_test.go`.
6. Springs come from `Quick`, `Settle` or `Bounce`; the first layout jumps; `Step` rests when nothing moves.
7. Paint stays inside the box; text is cut to fit; popups implement `PopupFitter`; long content scrolls.
8. A collection does work only for what shows, with a benchmark at 100 000 items.
9. `Access()` reports role, name, value and disabled.
10. Tests assert on every frame, from awkward states.

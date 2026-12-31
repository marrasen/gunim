package widget

import (
	"image/color"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
)

// Every setter that takes the UI also takes nil, as a view does when it builds a widget before mounting it: the
// state is set at once, and the first layout shows it.
func TestEverySetterTakesANilUI(t *testing.T) {
	var u *gunim.UI
	sets := map[string]func(){
		"Steps.SetCurrent":       func() { NewSteps("a", "b").SetCurrent(1, u) },
		"Steps.SetItems":         func() { NewSteps("a").SetItems([]StepItem{{Label: "b", Done: true}, {Label: "c"}}, u) },
		"TextArea.SetText":       func() { NewTextArea().SetText("a\nb", u) },
		"FloatingButton.SetMore": func() { NewFloatingButton(nil, "a").SetMore([]BarAction{{Label: "b"}}, u) },
		"FloatingButton.SetOpen": func() { NewFloatingButton(nil, "a").SetOpen(true, u) },
		"AddressBar.SetPath":     func() { NewAddressBar().SetPath("/a/b", []Crumb{{Name: "a"}}, u) },
		"Crumbs.SetItems":        func() { NewCrumbs(nil).SetItems([]Crumb{{Name: "a"}}, u) },
		"CodeEditor.SetText":     func() { NewCodeEditor().SetText("x := 1", u) },
		"CodeEditor.SetMarks":    func() { NewCodeEditor().SetMarks(nil, u) },
		"Chip.SetCross":          func() { NewChip("", "a").SetCross(false, u) },
		"Checkbox.SetChecked":    func() { NewCheckbox("c").SetChecked(true, u) },
		"Slider.SetValue":        func() { NewSlider(0, 10).SetValue(5, u) },
		"Tabs.SetSelected":       func() { NewTabs([]string{"a", "b"}, newSpot(1, 1), newSpot(1, 1)).SetSelected(1, u) },
		"DataGrid.SetRows":       func() { NewDataGrid(GridColumn{Title: "a"}).SetRows(10, u) },
		"DataGrid.SetSelected":   func() { g := NewDataGrid(GridColumn{Title: "a"}); g.SetRows(10, u); g.SetSelected(3, u) },
		"DataGrid.SetSelectedRows": func() {
			g := NewDataGrid(GridColumn{Title: "a"})
			g.SetRows(10, u)
			g.SetSelectedRows([][2]int{{1, 3}}, 1, u)
		},
		"Drawer.SetOpen":        func() { NewDrawer(newSpot(1, 1), newSpot(1, 1)).SetOpen(true, u) },
		"Button.SetOpen":        func() { NewButton("b").SetOpen(true, u) },
		"Button.SetLabelFolded": func() { b := NewButton("b"); b.Icon = icon.Trash2; b.SetLabelFolded(true, u) },
		"Table.SetColumnShown":  func() { NewTable(TableColumn{Title: "a"}, TableColumn{Title: "b"}).SetColumnShown(1, false, u) },
		"IconButton.SetOpen": func() {
			b := NewIconButton(icon.Ellipsis, "More")
			b.SetOpen(true, u)
			b.SetOpen(false, u)
		},
		"AlertDialog.SetButtons":  func() { NewAlertDialog("a", nil).SetButtons([]DialogButton{{Label: "OK"}}, u) },
		"AlertDialog.SetBusy":     func() { NewAlertDialog("a", nil).SetBusy(0, true, u) },
		"SearchBar.Open":          func() { NewSearchBar("a", nil).Open(u) },
		"SearchPage.SetQuery":     func() { NewSearchPage(nil).SetQuery("a", u) },
		"SearchPage.Close":        func() { NewSearchPage(nil).Close(u) },
		"SearchPage.SetResults":   func() { NewSearchPage(nil).SetResults(NewLabel("a"), u) },
		"SearchPage.SetSearching": func() { NewSearchPage(nil).SetSearching(true, u) },
		"SearchPage.SetFound":     func() { NewSearchPage(nil).SetFound(3, u) },
		"BottomBar.SetSelected": func() {
			NewBottomBar([]BarItem{{Label: "a"}, {Label: "b"}}, newSpot(1, 1), newSpot(1, 1)).SetSelected(1, u)
		},
		"BottomBar.SetItems":      func() { NewBottomBar(nil).SetItems([]BarItem{{Label: "a", Count: 3}}, u) },
		"BottomBar.SetCursor":     func() { NewBottomBar([]BarItem{{Label: "a"}, {Label: "b"}}).SetCursor(1, u) },
		"NavDrawer.SetOpen":       func() { NewNavDrawer(newSpot(1, 1), NewNavList()).SetOpen(true, u) },
		"BottomSheet.SetExpanded": func() { NewBottomSheet("s", newSpot(1, 1)).SetExpanded(true, u) },
		"TopBar.SetActions":       func() { NewTopBar("t").SetActions([]BarAction{{Key: "a", Label: "a"}}, u) },
		"TopBar.SetTinted":        func() { NewTopBar("t").SetTinted(true, u) },
		"TintBar.SetTints":        func() { NewTintBar().SetTints(EvenTints(color.NRGBA{R: 1, A: 255}), u) },
		"Section.SetOpen": func() {
			s := NewSection("s", newSpot(1, 1), false)
			s.SetOpen(true, u)
			s.SetOpen(false, u)
		},
		"PullRefresh.SetRefreshing": func() {
			r := NewPullRefresh(NewScroll(newSpot(1, 1)))
			r.SetRefreshing(true, u)
			r.SetRefreshing(false, u)
		},
		"TextField.SetText":   func() { NewTextField().SetText("t", u) },
		"TextField.SetShown":  func() { f := NewTextField(); f.Secret = true; f.SetShown(true, u) },
		"Histogram.SetCounts": func() { NewHistogram().SetCounts([3][256]uint32{}, u) },
		"Fold.SetOpen":        func() { NewFold(newSpot(1, 1), false).SetOpen(true, u) },
		"SwipeAway.SetGone": func() {
			a := NewSwipeAway(newSpot(1, 1))
			a.SetGone(true, u)
			a.SetGone(false, u)
		},
		"FormPart.SetOpen": func() {
			p := NewForm().Part("p").Add("a", newSpot(1, 1))
			p.SetOpen(false, u)
			p.SetOpen(true, u)
		},
		"Image.SetSource":        func() { NewImage(nil).SetSource(nil, u) },
		"NumberField.SetValue":   func() { NewNumberField(0, 10).SetValue(5, u) },
		"ProgressBar.SetValue":   func() { NewProgressBar().SetValue(0.5, u) },
		"RadioGroup.SetSelected": func() { NewRadioGroup(RadioItem{Label: "a"}, RadioItem{Label: "b"}).SetSelected(1, u) },
		"RadioGroup.SetItems":    func() { NewRadioGroup().SetItems([]RadioItem{{Label: "a"}}, u) },
		"Palette.SetItems":       func() { NewPalette().SetItems([]PaletteItem{{Title: "a"}}, u) },
		"Palette.SetStatus":      func() { NewPalette().SetStatus("s", u) },
		"Palette.SetQuery":       func() { NewPalette().SetQuery("q", u) },
		"SliderRow.SetActive":    func() { NewSliderRow("s", NewSlider(0, 1)).SetActive(true, u) },
		"Table.SetKeys":          func() { NewTable(TableColumn{Title: "a"}).SetKeys([]Key{"a"}, u) },
		"Table.SetCursor":        func() { tb := NewTable(TableColumn{Title: "a"}); tb.SetKeys([]Key{"a"}, u); tb.SetCursor("a", u) },
		"Segmented.SetSelected":  func() { NewSegmented("a", "b").SetSelected(1, u) },
		"Segmented.SetItems":     func() { NewSegmented("a", "b").SetItems(SegmentedLabels("c"), u) },
		"NavList.SetSelected":    func() { NewNavList(NavItem{Label: "a"}, NavItem{Label: "b"}).SetSelected(1, u) },
		"NavList.SetItems":       func() { NewNavList().SetItems([]NavItem{{Label: "a", Count: 2}}, u) },
		"NavList.SetCursor":      func() { NewNavList(NavItem{Label: "a"}, NavItem{Label: "b"}).SetCursor(1, u) },
		"Tree.SetKeys":           func() { NewTree().SetKeys([]Key{"a"}, u) },
		"Tree.SetCursor":         func() { tr := NewTree(); tr.SetKeys([]Key{"a"}, u); tr.SetCursor("a", u) },
		"Split.SetPane":          func() { NewSplit(newSpot(1, 1), newSpot(1, 1)).SetPane(0, newSpot(2, 2), u) },
		"Split.SetShare":         func() { NewSplit(newSpot(1, 1), newSpot(1, 1)).SetShare(0.3, u) },
		"VirtualList.SetKeys":    func() { NewVirtualList(func(Key) gunim.Node { return newSpot(1, 1) }).SetKeys([]Key{"a"}, u) },
		"List.SetSelected":       func() { NewList().SetSelected("a", u) },
		"List.SetCursor": func() {
			l := NewList()
			Sync(l, u, []string{"a", "b"}, func(s string) Key { return Key(s) }, func(string) *spot { return newSpot(1, 1) }, nil)
			l.SetCursor("b", u)
		},
		"List Sync": func() {
			Sync(NewList(), u, []string{"a", "b"}, func(s string) Key { return Key(s) }, func(string) *spot { return newSpot(1, 1) }, nil)
		},
		"SidePages.SetItems":       func() { NewSidePages(nil).SetItems([]SideItem{{Key: "a", Title: "A", Badge: "1"}}, u) },
		"SidePages.SetSelected":    func() { NewSidePages(nil).SetSelected("a", u) },
		"SidePages.SetFootShown":   func() { NewSidePages(newSpot(1, 1)).SetFootShown(true, u) },
		"SidePages.SetPageOpen":    func() { NewSidePages(nil).SetPageOpen(true, u) },
		"SidePages.Show":           func() { NewSidePages(nil).Show(newSpot(1, 1), "a", u) },
		"PhotoPager.SetPage":       func() { NewPhotoPager(3, noPhoto).SetPage(2, u) },
		"PhotoPager.SetLen":        func() { NewPhotoPager(3, noPhoto).SetLen(1, u) },
		"PhotoPager.Refresh":       func() { NewPhotoPager(3, noPhoto).Refresh(0, u) },
		"PhotoPager.Arrive":        func() { NewPhotoPager(3, noPhoto).Arrive(geom.Rc(0, 0, 1, 1), u) },
		"PhotoPager.SetBar":        func() { NewPhotoPager(3, noPhoto).SetBar(newSpot(1, 1), u) },
		"PhotoPager.SetDetails":    func() { NewPhotoPager(3, noPhoto).SetDetails(newSpot(1, 1), u) },
		"Badge.SetHidden":          func() { NewBadge("b").SetHidden(true, u) },
		"CellGrid.FadeColors":      func() { NewCellGrid().FadeColors(u) },
		"StatusSwitch.SetChecked":  func() { NewStatusSwitch("s").SetChecked(true, u) },
		"StatusSwitch.SetBusy":     func() { NewStatusSwitch("s").SetBusy(true, u) },
		"StatusSwitch.CancelPress": func() { NewStatusSwitch("s").CancelPress(u) },
		"LogView.SetLines":         func() { NewLogView().SetLines([]LogLine{{Text: "a"}}, 1, u) },
		"Dialog.SetButtonShown":    func() { d := NewDialog("d"); d.SetButtonShown(d.OK(), false, u) },
		"Pages.Show":               func() { NewPages(newSpot(1, 1)).Show(newSpot(2, 2), geom.Pt(0, 1), u) },
		"TileGrid.SetLen":          func() { NewTileGrid(geom.Sz(10, 10)).SetLen(5, u) },
		"TileGrid.SetSelected":     func() { g := NewTileGrid(geom.Sz(10, 10)); g.SetLen(5, u); g.SetSelected([][2]int{{1, 2}}, 1, u) },
		"TileGrid.ShowTile":        func() { g := NewTileGrid(geom.Sz(10, 10)); g.SetLen(5, u); g.ShowTile(3, u) },
		"TileGrid.Reshape":         func() { NewTileGrid(geom.Sz(10, 10)).Reshape(u) },
		"TileGrid.SetSelecting":    func() { g := NewTileGrid(geom.Sz(10, 10)); g.SetSelecting(true, u); g.SetSelecting(false, u) },
		"TileGrid.SelectAll":       func() { g := NewTileGrid(geom.Sz(10, 10)); g.SetLen(5, u); g.SelectAll(u); g.ClearSelection(u) },
		"ToneCurve.SetPoints":      func() { NewToneCurve().SetPoints([]geom.Point{{X: 0, Y: 0}, {X: 1, Y: 1}}, u) },
		"Dropdown.SetSelected":     func() { NewDropdown(Labels("a", "b")).SetSelected(1, u) },
		"ColorPicker.SetValue":     func() { NewColorPicker(color.NRGBA{}).SetValue(color.NRGBA{R: 1}, u) },
		"ColorPicker.SetOriginal":  func() { NewColorPicker(color.NRGBA{}).SetOriginal(color.NRGBA{R: 1}, u) },
		"ColorButton.SetValue":     func() { NewColorButton(color.NRGBA{}).SetValue(color.NRGBA{R: 1}, u) },
		"Viewfinder.SetOn":         func() { NewViewfinder().SetOn(false, u) },
		"Stack.Push":               func() { NewStack(newSpot(1, 1)).Push(newSpot(2, 2), u) },
		"Stack.Pop":                func() { s := NewStack(newSpot(1, 1)); s.Push(newSpot(2, 2), u); s.Pop(u) },
		"PinPad.SetWaiting":        func() { NewPinPad(4, "OK").SetWaiting(time.Second, u) },
		"PinPad.Shake":             func() { NewPinPad(4, "OK").Shake(u) },
		"PinPad.Clear":             func() { NewPinPad(4, "OK").Clear(u) },
		"SwatchRow.SetSelected": func() {
			NewSwatchRow(Swatch{Name: "a"}, Swatch{Name: "b"}).SetSelected(1, u)
		},
		"SwatchRow.SetItems":        func() { NewSwatchRow().SetItems([]Swatch{{Name: "a"}}, u) },
		"ProgressDialog.SetStatus":  func() { NewProgressDialog("p").SetStatus("s", u) },
		"ProgressDialog.SetCount":   func() { NewProgressDialog("p").SetCount("1 of 2", u) },
		"ProgressDialog.SetValue":   func() { p := NewProgressDialog("p"); p.SetValue(0.5, u); p.SetValue(0.7, u); p.SetValue(-1, u) },
		"ProgressDialog.SetProblem": func() { p := NewProgressDialog("p"); p.SetProblem("x", "y", u); p.SetProblem("", "", u) },
	}
	for name, set := range sets {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("panicked with a nil UI: %v", r)
				}
			}()
			set()
		})
	}
}

func TestAnAddressBarShowsThePlacesSetBeforeItWasMounted(t *testing.T) {
	a := NewAddressBar()
	a.SetPath("/home/ada", []Crumb{{Name: "home", Path: "/home"}, {Name: "ada", Path: "/home/ada"}}, nil)
	w, run := stage(t, &frame{child: a, size: geom.Sz(400, 40)})
	u := stageUI(t, w, run)
	run(2)
	places := a.Places(u)
	if len(places) != 2 {
		t.Fatalf("the bar holds %d places, want the 2 set before it was mounted", len(places))
	}
	for _, pl := range places {
		if pl.Rect.Empty() {
			t.Fatalf("the place %q set before the bar was mounted is not laid out", pl.Name)
		}
	}
}

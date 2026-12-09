package iconpicker_test

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/iconpicker"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func click(t *testing.T, tt *ui.Tester, role ui.Role, label string) {
	t.Helper()
	a, ok := tt.AccessByRole(role, label)
	if !ok {
		t.Fatalf("missing %s", label)
	}
	tt.ClickAt(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
}
func TestCatalogInventoryAndOwnership(t *testing.T) {
	c := iconpicker.DefaultCatalog()
	if c.Len() != len(icons.Names()) {
		t.Fatal(c.Len())
	}
	entries := c.Entries()
	entryNames := make([]string, len(entries))
	for i, entry := range entries {
		entryNames[i] = entry.Name
	}
	slices.Sort(entryNames)
	if !slices.Equal(entryNames, icons.Names()) {
		t.Fatal("catalog entries and canonical icon names differ")
	}
	entries[0].Name = "mutated"
	if c.Entries()[0].Name == "mutated" {
		t.Fatal("mutable snapshot")
	}
	for _, e := range c.Entries() {
		if len(e.Categories) == 0 {
			t.Fatal(e.Name)
		}
		for _, id := range e.Categories {
			if id[0] == '$' {
				t.Fatal(id)
			}
		}
	}
	if _, err := iconpicker.NewCatalog([]iconpicker.Entry{{Name: "alarm-check"}}, nil); err == nil {
		t.Fatal("alias accepted as canonical")
	}
}

func TestCustomCatalogOwnsInputsAndCopies(t *testing.T) {
	entries := []iconpicker.Entry{{Name: "heart", Categories: []string{"favorites"}, Tags: []string{"love"}}}
	categories := []iconpicker.Category{{ID: "favorites", Label: "Favorites"}}
	cat, err := iconpicker.NewCatalog(entries, categories)
	if err != nil {
		t.Fatal(err)
	}
	entries[0].Categories[0] = "changed"
	entries[0].Tags[0] = "changed"
	categories[0].Label = "Changed"
	cat.Entries()[0].Categories[0] = "changed"
	cat.Entries()[0].Tags[0] = "changed"
	cat.Categories()[0].Label = "Changed"
	if e := cat.Entries()[0]; e.Categories[0] != "favorites" || e.Tags[0] != "love" {
		t.Fatalf("catalog entry changed: %+v", e)
	}
	if g := cat.Categories()[0]; g.Label != "Favorites" {
		t.Fatalf("category changed: %+v", g)
	}
}

func TestCatalogDerivesUnicodeCategoryLabel(t *testing.T) {
	cat, err := iconpicker.NewCatalog([]iconpicker.Entry{{Name: "star", Categories: []string{"épinglés-récents"}}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := cat.Categories()[0]; got.ID != "épinglés-récents" || got.Label != "Épinglés récents" {
		t.Fatalf("derived category: ID=%q, label=%q", got.ID, got.Label)
	}
}

func TestExplicitConfirmationAndCancellation(t *testing.T) {
	for _, options := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%v/highContrast=%t", options.Mode, options.HighContrast), func(t *testing.T) {
			appearance := theme.NewAppearance(options)
			var s iconpicker.State
			value := "folder"
			changes := 0
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, appearance)
				ui.Column(c).Width(260).Children(func() {
					c.Key("picker")
					iconpicker.Picker(c, &value, &s, iconpicker.Options{Label: "Project", OnChange: func(string) { changes++ }})
					ui.Button(c, "Next")
				})
			}, 400, 550)
			click(t, tt, ui.RolePopUpButton, "Project")
			if !s.Open {
				t.Fatal("not open")
			}
			s.Query = "alarm-clock-check"
			tt.Frame()
			if value != "folder" || changes != 0 {
				t.Fatal("search adopted")
			}
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if s.Open || value != "folder" {
				t.Fatal("escape adopted")
			}
			click(t, tt, ui.RolePopUpButton, "Project")
			click(t, tt, ui.RoleButton, "alarm-clock-check")
			if value != "alarm-clock-check" || changes != 1 || s.Open {
				t.Fatalf("%q %d %v", value, changes, s.Open)
			}
		})
	}
}
func TestReplacementAndBoundedGrid(t *testing.T) {
	var s iconpicker.State
	value := "folder"
	cat := iconpicker.DefaultCatalog()
	built := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.Key("picker")
		iconpicker.Picker(c, &value, &s, iconpicker.Options{Label: "Icon", Catalog: cat})
	}, 380, 450)
	click(t, tt, ui.RolePopUpButton, "Icon")
	for _, e := range cat.Entries() {
		if _, ok := tt.AccessByRole(ui.RoleButton, e.Name); ok {
			built++
		}
	}
	if built == 0 || built > 100 {
		t.Fatalf("mounted icons %d", built)
	}
	t.Logf("%d of %d canonical icons mounted", built, cat.Len())
	tt.Key(0, ui.KeyDown)
	var err error
	cat, err = iconpicker.NewCatalog(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if editing, _ := tt.TextInputActive(); !s.Open || !editing || value != "folder" {
		t.Fatalf("empty replacement stranded grid focus: open=%t, editing=%t, value=%q", s.Open, editing, value)
	}
	cat, err = iconpicker.NewCatalog([]iconpicker.Entry{{Name: "heart", Categories: []string{"favorites"}}}, []iconpicker.Category{{ID: "favorites", Label: "Favorites"}})
	if err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if value != "folder" {
		t.Fatal("replacement selected")
	}
	s.Query = "heart"
	tt.Frame()
	click(t, tt, ui.RoleButton, "heart")
	if value != "heart" {
		t.Fatal(value)
	}
}

func TestKeyboardFocusAndIME(t *testing.T) {
	var s iconpicker.State
	value := "folder"
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(240).Children(func() {
			c.Key("picker")
			iconpicker.Picker(c, &value, &s, iconpicker.Options{Label: "Project", Clearable: true, OnChange: func(string) { changes++ }})
			ui.Button(c, "Next")
		})
	}, 320, 360)
	click(t, tt, ui.RolePopUpButton, "Project")
	tt.Type("heart")
	tt.Compose("心", 1)
	tt.Key(0, ui.KeyEnter)
	if value != "folder" || changes != 0 {
		t.Fatal("composition adopted")
	}
	tt.Compose("", 0)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("heart")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if value == "folder" || changes != 1 || s.Open {
		t.Fatalf("grid confirmation: %s %d %v", value, changes, s.Open)
	}
	click(t, tt, ui.RolePopUpButton, "Project")
	before := value
	// Tab cycles tools and grid, then leaves; it must not adopt a highlight.
	for i := 0; i < 6 && s.Open; i++ {
		tt.Key(0, ui.KeyTab)
	}
	if s.Open || value != before || changes != 1 {
		t.Fatal("tab did not dismiss without adoption")
	}
	click(t, tt, ui.RolePopUpButton, "Project")
	tt.ClickAt(310, 350)
	if s.Open || value != before {
		t.Fatal("outside adopted")
	}
}

func TestCategoryIntersectionAndIdle(t *testing.T) {
	var s iconpicker.State
	v := "folder"
	tt := ui.NewTester(func(c *ui.Context) { c.Key("picker"); iconpicker.Picker(c, &v, &s, iconpicker.Options{Label: "Icon"}) }, 280, 240)
	click(t, tt, ui.RolePopUpButton, "Icon")
	s.Category = "time"
	s.Query = "alarm-clock-check"
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "alarm-clock-check"); !ok {
		t.Fatal("inherited category missing")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "folder"); ok {
		t.Fatal("intersection leaked")
	}
	if tt.FramePending() {
		t.Fatal("open idle keeps requesting frames")
	}
	tt.Key(0, ui.KeyEscape)
	if tt.FramePending() {
		t.Fatal("closed keeps requesting frames")
	}
}

func BenchmarkPicker(b *testing.B) {
	for _, scenario := range []string{"closed", "open", "search", "category"} {
		b.Run(scenario, func(b *testing.B) {
			var s iconpicker.State
			v := "folder"
			tt := ui.NewTester(func(c *ui.Context) { c.Key("picker"); iconpicker.Picker(c, &v, &s, iconpicker.Options{Label: "Icon"}) }, 380, 450)
			if scenario != "closed" {
				s.Open = true
				tt.Frame()
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				switch scenario {
				case "search":
					if i%2 == 0 {
						s.Query = "camera"
					} else {
						s.Query = "heart"
					}
				case "category":
					if i%2 == 0 {
						s.Category = "time"
					} else {
						s.Category = "files"
					}
				}
				tt.Frame()
			}
		})
	}
}

func TestInstancesAndDisable(t *testing.T) {
	var a, b iconpicker.State
	av, bv := "folder", "heart"
	disabled := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(200).Children(func() {
			c.Key("a")
			iconpicker.Picker(c, &av, &a, iconpicker.Options{Label: "A", Disabled: disabled})
			c.Key("b")
			iconpicker.Picker(c, &bv, &b, iconpicker.Options{Label: "B"})
		})
	}, 280, 300)
	click(t, tt, ui.RolePopUpButton, "A")
	tt.Type("camera-off")
	click(t, tt, ui.RoleButton, "camera-off")
	if av != "camera-off" || bv != "heart" || b.Query != "" {
		t.Fatalf("state crossed instance: av=%s bv=%s query=%s open=%v", av, bv, b.Query, a.Open)
	}
	click(t, tt, ui.RolePopUpButton, "A")
	if a.Query != "camera-off" {
		t.Fatal("draft lost on reopen")
	}
	av = "star"
	tt.Frame()
	if a.Query != "camera-off" {
		t.Fatal("external value erased search")
	}
	disabled = true
	tt.Frame()
	click(t, tt, ui.RolePopUpButton, "A")
	if a.Open || av != "star" {
		t.Fatal("disabled changed value")
	}
}

func TestFullDirectoryEndAndViewport(t *testing.T) {
	var s iconpicker.State
	v := "folder"
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(180).Children(func() { c.Key("picker"); iconpicker.Picker(c, &v, &s, iconpicker.Options{Label: "Icon"}) })
	}, 240, 240)
	click(t, tt, ui.RolePopUpButton, "Icon")
	input, ok := tt.AccessByRole(ui.RoleTextField, "搜索图标")
	if !ok || input.Bounds.Y < 0 || input.Bounds.Y+input.Bounds.H > 240 {
		t.Fatal("search outside viewport")
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnd)
	last := "waves-vertical" // Last canonical candidate in the final semantic group.
	if _, ok := tt.AccessByRole(ui.RoleButton, last); !ok {
		t.Fatal("last canonical icon not mounted after End")
	}
	tt.Key(0, ui.KeyEnter)
	if v != last {
		t.Fatalf("End confirmed %q instead of %q", v, last)
	}
}

func TestShortViewportFitsWrappedUnavailableNotice(t *testing.T) {
	const notice = "Die bisher ausgewählte Symbolvariante ist in dieser Sammlung nicht verfügbar."
	const width, height = 210, 240
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(direction), func(t *testing.T) {
			var s iconpicker.State
			value := "unavailable"
			tt := ui.NewTester(func(c *ui.Context) {
				iconpicker.Picker(c, &value, &s, iconpicker.Options{Label: "Icon", Clearable: true, UnavailableText: notice})
			}, width, height)
			tt.SetDirection(direction)
			click(t, tt, ui.RolePopUpButton, "Icon")
			search, searchOK := tt.AccessByRole(ui.RoleTextField, "搜索图标")
			message, noticeOK := tt.Find(notice)
			grid, gridOK := tt.AccessByRole(ui.RoleList, "Icon")
			clear, clearOK := tt.AccessByRole(ui.RoleButton, "清除图标")
			if !searchOK || !noticeOK || !gridOK || !clearOK {
				t.Fatalf("missing search, notice, grid or clear action: %t %t %t %t", searchOK, noticeOK, gridOK, clearOK)
			}
			if message.H <= 22 || message.Y < search.Bounds.Y+search.Bounds.H {
				t.Fatalf("notice did not wrap below the search box: %+v", message)
			}
			if grid.Bounds.H <= 0 || grid.Bounds.Y < message.Y+message.H ||
				clear.Offscreen || clear.Bounds.Y < grid.Bounds.Y+grid.Bounds.H || clear.Bounds.Y+clear.Bounds.H > height-11 {
				t.Fatalf("grid %+v or clear action %+v overflows the short viewport after notice %+v", grid.Bounds, clear, message)
			}
			const shorterHeight = 210
			tt.SetSize(width, shorterHeight)
			message, noticeOK = tt.Find(notice)
			grid, gridOK = tt.AccessByRole(ui.RoleList, "Icon")
			clear, clearOK = tt.AccessByRole(ui.RoleButton, "清除图标")
			if !noticeOK || !gridOK || !clearOK || message.H <= 0 || grid.Bounds.H < 65 ||
				grid.Bounds.Y < message.Y+message.H || clear.Bounds.Y < grid.Bounds.Y+grid.Bounds.H ||
				clear.Offscreen || clear.Bounds.Y+clear.Bounds.H > shorterHeight-11 {
				t.Fatalf("after resize notice %+v, grid %+v and clear action %+v exceed the available space", message, grid.Bounds, clear.Bounds)
			}
			before := tt.Image()
			tt.Scroll(message.X+message.W/2, message.Y+message.H/2, 0, 100)
			after := tt.Image()
			// Scroll within the notice and verify that text changes away from the scrollbar.
			scrolled := false
			for y := int(message.Y); y < int(message.Y+message.H); y++ {
				for x := int(message.X) + 12; x < int(message.X+message.W)-12; x++ {
					scrolled = scrolled || before.RGBAAt(x, y) != after.RGBAAt(x, y)
				}
			}
			if !scrolled {
				t.Fatal("the rest of the wrapped notice could not be scrolled into view")
			}
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnd)
			if last, ok := tt.AccessByRole(ui.RoleButton, "waves-vertical"); !ok || last.Offscreen {
				t.Fatal("End did not reveal the last icon")
			}
			tt.Key(0, ui.KeyEnter)
			if value != "waves-vertical" {
				t.Fatalf("End and Enter selected %q", value)
			}
		})
	}
}

func TestInlineGroupsNavigationAndSearch(t *testing.T) {
	cat, err := iconpicker.NewCatalog([]iconpicker.Entry{
		{Name: "folder", Categories: []string{"files", "favorites"}},
		{Name: "file", Categories: []string{"files"}},
		{Name: "heart", Categories: []string{"favorites"}},
		{Name: "star", Categories: []string{"favorites"}},
	}, []iconpicker.Category{{ID: "files", Label: "Files"}, {ID: "favorites", Label: "Favorites"}})
	if err != nil {
		t.Fatal(err)
	}
	var s iconpicker.State
	value := "folder"
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(160).Children(func() {
			c.Key("picker")
			iconpicker.Picker(c, &value, &s, iconpicker.Options{Catalog: cat, Label: "Icon", OnChange: func(string) { changes++ }})
		})
	}, 280, 400)
	click(t, tt, ui.RolePopUpButton, "Icon")
	for _, label := range []string{"Files", "Favorites"} {
		if _, ok := tt.AccessByRole(ui.RoleHeading, label); !ok {
			t.Fatal("missing inline group", label)
		}
	}
	if _, ok := tt.AccessByRole(ui.RolePopUpButton, "Category"); ok {
		t.Fatal("category dropdown remains")
	}
	tt.Key(0, ui.KeyDown) // Search to the current candidate.
	tt.Key(0, ui.KeyDown) // Cross the group title; titles never become candidates.
	tt.Key(0, ui.KeyEnter)
	if value != "heart" || changes != 1 {
		t.Fatalf("cross-group confirmation %q (%d)", value, changes)
	}
	click(t, tt, ui.RolePopUpButton, "Icon")
	s.Query = "star"
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleHeading, "Files"); ok {
		t.Fatal("empty group retained")
	}
	if _, ok := tt.AccessByRole(ui.RoleHeading, "Favorites"); !ok {
		t.Fatal("matching group lost")
	}
	tt.SetSize(220, 240)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if value != "star" || changes != 2 {
		t.Fatal("resize changed candidate identity", value)
	}
}

func TestScrollThenClickUsesCanonicalName(t *testing.T) {
	var s iconpicker.State
	value := ""
	tt := ui.NewTester(func(c *ui.Context) {
		c.Key("picker")
		iconpicker.Picker(c, &value, &s, iconpicker.Options{Label: "Icon"})
	}, 380, 450)
	click(t, tt, ui.RolePopUpButton, "Icon")
	tt.Type("camera")
	for step := 0; step < 20; step++ {
		tile, ok := tt.AccessByRole(ui.RoleButton, "camera")
		if ok && !tile.Offscreen {
			click(t, tt, ui.RoleButton, "camera")
			if value != "camera" {
				t.Fatal("wrong original name", value)
			}
			return
		}
		grid, ok := tt.AccessByRole(ui.RoleList, "Icon")
		if !ok {
			t.Fatal("grid missing")
		}
		tt.Wheel(grid.Bounds.X+grid.Bounds.W/2, grid.Bounds.Y+grid.Bounds.H/2, 0, 60)
	}
	t.Fatal("camera not reachable by scrolling grouped results")
}

// This measures the first mounted panel with shared SVG resources already warm;
// process startup and a cold graphics-driver upload are separate costs.
func BenchmarkPickerFirstMount(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		s := iconpicker.State{Open: true}
		value := "folder"
		ui.NewTester(func(c *ui.Context) {
			c.Key("picker")
			iconpicker.Picker(c, &value, &s, iconpicker.Options{Label: "Icon"})
		}, 380, 450)
	}
}

func TestSearchClearAndValueClearAreDistinct(t *testing.T) {
	var s iconpicker.State
	value := "folder"
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.Key("picker")
		iconpicker.Picker(c, &value, &s, iconpicker.Options{Label: "Icon", Clearable: true, OnChange: func(string) { changes++ }})
	}, 380, 450)
	click(t, tt, ui.RolePopUpButton, "Icon")
	tt.Type("zzzzzz")
	empty, ok := tt.AccessByRole(ui.RoleStatus, "没有匹配的图标")
	if !ok {
		t.Fatal("empty status missing")
	}
	search, _ := tt.AccessByRole(ui.RoleTextField, "搜索图标")
	if empty.Bounds.Y > search.Bounds.Y+150 {
		t.Fatal("empty status dropped below blank grid")
	}
	click(t, tt, ui.RoleButton, "清除搜索")
	if s.Query != "" || value != "folder" || changes != 0 || !s.Open {
		t.Fatal("clearing query changed value or closed picker")
	}
	click(t, tt, ui.RoleButton, "清除图标")
	if value != "" || changes != 1 || s.Open {
		t.Fatal("value clear failed")
	}
}

func TestKeyboardCurrentNameAndInitialRows(t *testing.T) {
	var s iconpicker.State
	value := "folder"
	tt := ui.NewTester(func(c *ui.Context) {
		c.Key("picker")
		iconpicker.Picker(c, &value, &s, iconpicker.Options{Label: "Icon"})
	}, 380, 450)
	click(t, tt, ui.RolePopUpButton, "Icon")
	grid, _ := tt.AccessByRole(ui.RoleList, "Icon")
	tile, ok := tt.AccessByRole(ui.RoleButton, "folder")
	if !ok || tile.Offscreen || tile.Bounds.Y < grid.Bounds.Y+28 {
		t.Fatal("selected icon hidden by sticky heading")
	}
	tt.Move(tile.Bounds.X+tile.Bounds.W/2, tile.Bounds.Y+tile.Bounds.H/2)
	tt.Advance(700 * time.Millisecond)
	if !tt.HasText("2,020 个图标") {
		t.Fatalf("missing localized count: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	if _, ok := tt.AccessByRole(ui.RoleStatus, "folders"); !ok {
		t.Fatal("no stable keyboard current-name readout")
	}
	if _, ok := tt.AccessByRole(ui.RoleTooltip, "folder"); ok {
		t.Fatal("old pointer tooltip labels new keyboard candidate")
	}
	if value != "folder" {
		t.Fatal("navigation adopted highlight")
	}
}

func TestPickerLabelsFollowLocale(t *testing.T) {
	catalog := makeCatalog(t, iconpicker.Entry{Name: "heart"}, iconpicker.Entry{Name: "star"})
	var state iconpicker.State
	var value string
	options := iconpicker.Options{Catalog: catalog, Clearable: true}
	tt := ui.NewTester(func(c *ui.Context) {
		iconpicker.Picker(c, &value, &state, options)
	}, 380, 450)
	for _, tc := range []struct {
		locale, label, placeholder, search, other, count, empty, clearSearch, clearIcon, unavailable string
	}{
		{"zh-Hans", "图标", "选择图标", "搜索图标", "其他", "2 个图标", "没有匹配的图标", "清除搜索", "清除图标", "当前图标不在此集合中"},
		{"en", "Icon", "Choose icon", "Search icons", "Other", "2 icons", "No matching icons", "Clear search", "Clear icon", "Current icon is outside this set"},
	} {
		tt.SetLocale(tc.locale)
		if !tt.HasText(tc.placeholder) {
			t.Fatalf("%s: missing placeholder %q", tc.locale, tc.placeholder)
		}
		click(t, tt, ui.RolePopUpButton, tc.label)
		if !tt.Focused(tc.search) || !tt.HasText(tc.other) || !tt.HasText(tc.count) {
			t.Fatalf("%s: missing search focus, category, or count: %q", tc.locale, tt.Texts())
		}
		tt.Type("no-such-icon")
		if !tt.HasText(tc.empty) {
			t.Fatalf("%s: missing empty message %q", tc.locale, tc.empty)
		}
		click(t, tt, ui.RoleButton, tc.clearSearch)
		value = "folder"
		tt.Frame()
		if !tt.HasText(tc.unavailable) {
			t.Fatalf("%s: missing unavailable notice %q", tc.locale, tc.unavailable)
		}
		click(t, tt, ui.RoleButton, tc.clearIcon)
		if value != "" || state.Open {
			t.Fatalf("%s: clearing icon left value=%q open=%t", tc.locale, value, state.Open)
		}
	}

	host, err := iconpicker.NewCatalog(
		[]iconpicker.Entry{{Name: "heart"}},
		[]iconpicker.Category{{ID: "other", Label: "Other"}},
	)
	if err != nil {
		t.Fatal(err)
	}
	options.Catalog, options.CountText, options.Label = host, "choices", "Symbol"
	tt.SetLocale("zh-Hans")
	click(t, tt, ui.RolePopUpButton, options.Label)
	if !tt.HasText("Other") || !tt.HasText("1 choices") {
		t.Fatalf("missing host category or count unit: %q", tt.Texts())
	}
}

func TestUncategorizedIconCanBeSearchedAndFilteredAsOther(t *testing.T) {
	cat, err := iconpicker.NewCatalog([]iconpicker.Entry{{Name: "heart"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var s iconpicker.State
	var value string
	tt := ui.NewTester(func(c *ui.Context) {
		iconpicker.Picker(c, &value, &s, iconpicker.Options{Catalog: cat})
	}, 380, 450)
	click(t, tt, ui.RolePopUpButton, "图标")
	s.Query = "other"
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "heart"); !ok {
		t.Error("search for Other lost the uncategorized icon")
	}
	s.Query = ""
	s.Category = "other"
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "heart"); !ok {
		t.Error("Other filter lost the uncategorized icon")
	}
}

func TestSearchCompositionKeepsFocusAndPanel(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyDown, ui.KeyEscape} {
		var s iconpicker.State
		value := "folder"
		tt := ui.NewTester(func(c *ui.Context) {
			iconpicker.Picker(c, &value, &s, iconpicker.Options{})
		}, 380, 450)
		click(t, tt, ui.RolePopUpButton, "图标")
		tt.Type("heart")
		tt.Compose("心", 1)
		tt.Key(0, key)
		editing, _ := tt.TextInputActive()
		if !s.Open || !editing || s.Query != "heart" || value != "folder" {
			t.Errorf("key %v interrupted composition: open=%t, editing=%t, query=%q, value=%q",
				key, s.Open, editing, s.Query, value)
			continue
		}
		tt.Type("心")
		if s.Query != "heart心" {
			t.Errorf("key %v lost the composition commit: %q", key, s.Query)
		}
		tt.Key(0, ui.KeyEscape)
		if s.Open || !tt.Focused("图标") {
			t.Errorf("Escape after composition did not close and focus the trigger")
		}
	}
}

func TestTabOntoTriggerDismissesAndPointerStillToggles(t *testing.T) {
	var s iconpicker.State
	value := "folder"
	tt := ui.NewTester(func(c *ui.Context) {
		iconpicker.Picker(c, &value, &s, iconpicker.Options{Label: "Project"})
	}, 380, 450)
	click(t, tt, ui.RolePopUpButton, "Project")
	click(t, tt, ui.RolePopUpButton, "Project")
	if s.Open {
		t.Fatal("second trigger click did not close")
	}
	click(t, tt, ui.RolePopUpButton, "Project")
	tt.Key(ui.Shift, ui.KeyTab)
	editing, _ := tt.TextInputActive()
	if s.Open || !tt.Focused("Project") || editing || value != "folder" {
		t.Fatalf("Shift+Tab did not close onto trigger: open=%t, focused=%t, editing=%t, value=%q",
			s.Open, tt.Focused("Project"), editing, value)
	}
}

func TestTwoOpenPickersKeepIndependentPopupIdentities(t *testing.T) {
	a, b := iconpicker.State{Open: true}, iconpicker.State{Open: true}
	av, bv := "folder", "heart"
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Gap(30).Children(func() {
			iconpicker.Picker(c.Key("a"), &av, &a, iconpicker.Options{Label: "First"})
			iconpicker.Picker(c.Key("b"), &bv, &b, iconpicker.Options{Label: "Second"})
		})
	}, 720, 520)
	if !a.Open || !b.Open {
		t.Fatal("opening the second picker closed the first")
	}
	if _, ok := tt.AccessByRole(ui.RolePopup, "First"); !ok {
		t.Fatal("first popup missing")
	}
	if _, ok := tt.AccessByRole(ui.RolePopup, "Second"); !ok {
		t.Fatal("second popup missing")
	}
}

func TestIconPickerPopupRetiresOnUnavailableOwnerAndBlocksAdoption(t *testing.T) {
	for _, mode := range []string{"ancestor-disabled", "late-ancestor-disabled", "late-action-adopt", "late-action-clear", "route-hidden", "window-hidden"} {
		t.Run(mode, func(t *testing.T) {
			var s iconpicker.State
			value := "folder"
			unavailable := false
			changes, builds := 0, 0
			cat, err := iconpicker.NewCatalog([]iconpicker.Entry{
				{Name: "folder", Categories: []string{"files"}},
				{Name: "heart", Categories: []string{"favorites"}},
			}, []iconpicker.Category{
				{ID: "files", Label: "Files"},
				{ID: "favorites", Label: "Favorites"},
			})
			if err != nil {
				t.Fatal(err)
			}
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				route := ui.Column(c).Width(260).
					Hidden(unavailable && mode == "route-hidden").
					Disabled(unavailable && mode == "ancestor-disabled")
				route.Children(func() {
					c.Key("picker")
					iconpicker.Picker(c, &value, &s, iconpicker.Options{
						Label:     "Project",
						Catalog:   cat,
						Clearable: true,
						OnChange:  func(string) { changes++ },
					})
				})
				if mode == "late-ancestor-disabled" || mode == "late-action-adopt" || mode == "late-action-clear" {
					route.Disabled(unavailable)
				}
			}, 400, 480)
			tt.SetLocale("en")

			click(t, tt, ui.RolePopUpButton, "Project")
			if !s.Open {
				t.Fatal("icon picker did not open")
			}
			if _, ok := tt.AccessByRole(ui.RolePopup, "Project"); !ok {
				t.Fatal("icon picker popup not mounted")
			}

			heartTile, _ := tt.AccessByRole(ui.RoleButton, "heart")
			clearBtn, _ := tt.AccessByRole(ui.RoleButton, "Clear icon")
			unavailable = true
			switch mode {
			case "window-hidden":
				tt.SetWindowHidden(true)
				tt.Frame()
			case "late-action-adopt":
				// Attempt immediate tile adoption on the same frame the ancestor becomes disabled late.
				tt.ClickAt(heartTile.Bounds.X+heartTile.Bounds.W/2, heartTile.Bounds.Y+heartTile.Bounds.H/2)
				tt.Frame()
			case "late-action-clear":
				tt.ClickAt(clearBtn.Bounds.X+clearBtn.Bounds.W/2, clearBtn.Bounds.Y+clearBtn.Bounds.H/2)
				tt.Frame()
			default:
				tt.Frame()
			}

			if s.Open || value != "folder" || changes != 0 {
				t.Fatalf("%s: open=%t value=%q changes=%d, want closed/folder/0", mode, s.Open, value, changes)
			}
			if _, ok := tt.AccessByRole(ui.RolePopup, "Project"); ok {
				t.Fatalf("%s: popup remained mounted after becoming unavailable", mode)
			}
			if tt.FramePending() {
				t.Fatalf("%s: retired icon picker left frame pending", mode)
			}
			idle := builds
			tt.Advance(time.Second)
			if builds != idle {
				t.Fatalf("%s: retired icon picker triggered %d idle builds", mode, builds-idle)
			}

			// Restoring availability keeps the popup closed until user explicitly opens it again.
			unavailable = false
			if mode == "window-hidden" {
				tt.SetWindowHidden(false)
			}
			tt.Frame()
			if s.Open {
				t.Fatalf("%s: popup resurrected on restore", mode)
			}
			click(t, tt, ui.RolePopUpButton, "Project")
			click(t, tt, ui.RoleButton, "heart")
			if value != "heart" || changes != 1 || s.Open {
				t.Fatalf("%s: fresh adoption after restore failed: value=%q changes=%d open=%t", mode, value, changes, s.Open)
			}
		})
	}
}

func TestIconPickerFocusRingUnclippedAndCoexistsWithSelection(t *testing.T) {
	cat, err := iconpicker.NewCatalog([]iconpicker.Entry{
		{Name: "folder", Categories: []string{"files"}},
		{Name: "file", Categories: []string{"files"}},
		{Name: "heart", Categories: []string{"files"}},
	}, []iconpicker.Category{{ID: "files", Label: "Files"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, opts := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%s/hc=%t", opts.Mode, opts.HighContrast), func(t *testing.T) {
			app := theme.NewAppearance(opts)
			tok := app.Tokens()
			var s iconpicker.State
			value := "folder"
			tt := ui.NewTesterWith(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Padding(16).Background(tok.Surface.Canvas).Children(func() {
					c.Key("picker")
					iconpicker.Picker(c, &value, &s, iconpicker.Options{
						Label:   "Icon",
						Catalog: cat,
					})
				})
			}, 400, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

			click(t, tt, ui.RolePopUpButton, "Icon")
			tt.Key(0, ui.KeyDown) // focus grid on first-column selected tile "folder"
			tile, ok := tt.AccessByRole(ui.RoleButton, "folder")
			if !ok {
				t.Fatal("missing selected folder tile")
			}
			grid, ok := tt.AccessByRole(ui.RoleList, "Icon")
			if !ok {
				t.Fatal("missing icon grid")
			}
			// Leading tile must leave room for the outer focus ring inside the grid clip.
			if tile.Bounds.X-grid.Bounds.X < 5 {
				t.Fatalf("first-column tile leaves insufficient room for outer focus ring: tile=%+v grid=%+v", tile.Bounds, grid.Bounds)
			}
			img := tt.Image()
			overlay := color.RGBA{tok.Surface.Overlay.R, tok.Surface.Overlay.G, tok.Surface.Overlay.B, 255}
			if opts.Mode == theme.AppearanceBlack {
				overlay = color.RGBA{0, 0, 0, 255}
			}
			// Verify outer focus ring paints to the left and above the first-column tile.
			midY := int(tile.Bounds.Y + tile.Bounds.H/2)
			midX := int(tile.Bounds.X + tile.Bounds.W/2)
			ringOffset := int(tok.Focus.Offset + tok.Focus.Width/2)
			leftRing := img.RGBAAt(int(tile.Bounds.X)-ringOffset, midY)
			topRing := img.RGBAAt(midX, int(tile.Bounds.Y)-ringOffset)
			if leftRing == overlay || topRing == overlay {
				t.Fatalf("outer focus ring clipped on leading tile: left=%v top=%v overlay=%v", leftRing, topRing, overlay)
			}
			// Verify selection border on tile edge still coexists cleanly with outer focus ring.
			edgePix := img.RGBAAt(midX, int(tile.Bounds.Y))
			selBorder := color.RGBA{tok.Selection.Border.R, tok.Selection.Border.G, tok.Selection.Border.B, 255}
			if edgePix != selBorder {
				t.Fatalf("selected tile edge overwritten by focus ring: got %v, want selection border %v", edgePix, selBorder)
			}
			// OLED Pure Black suppresses outer halo beyond the focus ring.
			if opts.Mode == theme.AppearanceBlack {
				haloX := int(tile.Bounds.X) - int(tok.Focus.Offset+tok.Focus.Width) - 1
				if got := img.RGBAAt(haloX, midY); got != overlay {
					t.Fatalf("OLED Pure Black leaked focus halo at x=%d: got %v, want %v", haloX, got, overlay)
				}
			}
		})
	}
}

func TestIconPickerOLEDHoverKeepsTileBoundsStableAndCoexistsWithFocus(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := app.Tokens()
	var s iconpicker.State
	value := "folder"
	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Column(c).Fill().Padding(16).Background(tok.Surface.Canvas).Children(func() {
			c.Key("picker")
			iconpicker.Picker(c, &value, &s, iconpicker.Options{
				Label: "Icon",
			})
		})
	}, 400, 360, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	click(t, tt, ui.RolePopUpButton, "Icon")
	target, ok := tt.AccessByRole(ui.RoleButton, "folders")
	if !ok {
		t.Fatal("missing unselected tile")
	}
	neighbor, ok := tt.AccessByRole(ui.RoleButton, "folder")
	if !ok {
		t.Fatal("missing neighbor tile")
	}
	beforeTarget, beforeNeighbor := target.Bounds, neighbor.Bounds

	// Hovering an unselected OLED tile must not shift its own or its neighbor's bounds.
	tt.Move(beforeTarget.X+beforeTarget.W/2, beforeTarget.Y+beforeTarget.H/2)
	afterTarget, _ := tt.AccessByRole(ui.RoleButton, "folders")
	afterNeighbor, _ := tt.AccessByRole(ui.RoleButton, "folder")
	if afterTarget.Bounds != beforeTarget || afterNeighbor.Bounds != beforeNeighbor {
		t.Fatalf("OLED hover shifted tile geometry: target %+v -> %+v, neighbor %+v -> %+v",
			beforeTarget, afterTarget.Bounds, beforeNeighbor, afterNeighbor.Bounds)
	}

	// Hovering AND keyboard-focusing the same tile paints both inside hover stroke and outer focus ring.
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	img := tt.Image()
	black := color.RGBA{0, 0, 0, 255}
	midX := int(beforeTarget.X + beforeTarget.W/2)
	insideHover := img.RGBAAt(midX, int(beforeTarget.Y))
	outerFocus := img.RGBAAt(midX, int(beforeTarget.Y)-int(tok.Focus.Offset+tok.Focus.Width/2))
	if insideHover == black || outerFocus == black {
		t.Fatalf("OLED hover+focus overwrote decoration: insideHover=%v outerFocus=%v", insideHover, outerFocus)
	}
}

func TestIconPickerHighContrastFocusRingUnclippedAtScrollEdges(t *testing.T) {
	for _, opts := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight, HighContrast: true},
		{Mode: theme.AppearanceDark, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%s/hc=%t", opts.Mode, opts.HighContrast), func(t *testing.T) {
			app := theme.NewAppearance(opts)
			tok := app.Tokens()
			var s iconpicker.State
			value := "folder"
			tt := ui.NewTesterWith(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Padding(16).Background(tok.Surface.Canvas).Children(func() {
					c.Key("picker")
					iconpicker.Picker(c, &value, &s, iconpicker.Options{
						Label: "Icon",
					})
				})
			}, 400, 320, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

			click(t, tt, ui.RolePopUpButton, "Icon")
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyHome) // first-column top tile right below sticky heading
			grid, ok := tt.AccessByRole(ui.RoleList, "Icon")
			if !ok {
				t.Fatal("missing grid")
			}
			// Read the exact focused first-row icon name from the footer status readout.
			var firstName string
			for _, e := range iconpicker.DefaultCatalog().Entries() {
				if _, ok := tt.AccessByRole(ui.RoleStatus, e.Name); ok {
					firstName = e.Name
					break
				}
			}
			if firstName == "" {
				t.Fatal("missing keyboard-focused first tile status")
			}
			firstTile, ok := tt.AccessByRole(ui.RoleButton, firstName)
			if !ok {
				t.Fatalf("missing focused first tile %q", firstName)
			}
			// Full High Contrast extent is 7 DIP (offset 2 + stroke 3 + halo 2).
			if firstTile.Bounds.X-grid.Bounds.X < 6.9 {
				t.Fatalf("HC leading column lacks 7-DIP headroom: tile=%+v grid=%+v", firstTile.Bounds, grid.Bounds)
			}
			overlay := color.RGBA{tok.Surface.Overlay.R, tok.Surface.Overlay.G, tok.Surface.Overlay.B, 255}
			img := tt.Image()
			midY := int(firstTile.Bounds.Y + firstTile.Bounds.H/2)
			midX := int(firstTile.Bounds.X + firstTile.Bounds.W/2)
			// Check full 7-DIP outer halo pixel at left and top edges (not clipped to overlay).
			leftHalo := img.RGBAAt(int(firstTile.Bounds.X)-7, midY)
			topHalo := img.RGBAAt(midX, int(firstTile.Bounds.Y)-7)
			if leftHalo == overlay || topHalo == overlay {
				t.Fatalf("HC outer halo clipped at top/left scroll edge: leftHalo=%v topHalo=%v overlay=%v", leftHalo, topHalo, overlay)
			}

			// Step right to the trailing column of the first row and verify right halo is unclipped.
			var rightTile ui.AccessInfo
			for range 12 {
				tt.Key(0, ui.KeyRight)
				var cur string
				for _, e := range iconpicker.DefaultCatalog().Entries() {
					if _, ok := tt.AccessByRole(ui.RoleStatus, e.Name); ok {
						cur = e.Name
						break
					}
				}
				if cur == "" {
					break
				}
				tile, ok := tt.AccessByRole(ui.RoleButton, cur)
				if !ok || tile.Bounds.Y != firstTile.Bounds.Y {
					break
				}
				rightTile = tile
			}
			if rightTile.Bounds.W <= 0 || (grid.Bounds.X+grid.Bounds.W)-(rightTile.Bounds.X+rightTile.Bounds.W) < 6.9 {
				t.Fatalf("HC trailing column lacks 7-DIP headroom: tile=%+v grid=%+v", rightTile.Bounds, grid.Bounds)
			}
			// Re-focus trailing column tile if loop stepped onto row 2.
			tt.Key(0, ui.KeyLeft)
			img = tt.Image()
			rightHalo := img.RGBAAt(int(rightTile.Bounds.X+rightTile.Bounds.W)+6, int(rightTile.Bounds.Y+rightTile.Bounds.H/2))
			if rightHalo == overlay {
				t.Fatalf("HC outer halo clipped at right edge: rightHalo=%v overlay=%v", rightHalo, overlay)
			}

			// Jump to the very last row at the bottom scroll edge and verify bottom halo is unclipped.
			tt.Key(0, ui.KeyEnd)
			lastTile, ok := tt.AccessByRole(ui.RoleButton, "waves-vertical")
			if !ok {
				t.Fatal("missing last icon after End")
			}
			if (grid.Bounds.Y+grid.Bounds.H)-(lastTile.Bounds.Y+lastTile.Bounds.H) < 6.9 {
				t.Fatalf("HC bottom scroll edge lacks 7-DIP headroom: tile=%+v grid=%+v", lastTile.Bounds, grid.Bounds)
			}
			img = tt.Image()
			bottomHalo := img.RGBAAt(int(lastTile.Bounds.X+lastTile.Bounds.W/2), int(lastTile.Bounds.Y+lastTile.Bounds.H)+6)
			if bottomHalo == overlay {
				t.Fatalf("HC outer halo clipped at bottom scroll edge: bottomHalo=%v overlay=%v", bottomHalo, overlay)
			}
		})
	}
}

func TestIconPickerInitialViewportFitsWholeRowsWithoutBottomSliver(t *testing.T) {
	for _, hc := range []bool{false, true} {
		t.Run(fmt.Sprintf("highContrast=%t", hc), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, HighContrast: hc})
			tok := app.Tokens()
			value := "folder"
			var state iconpicker.State
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Padding(40).Children(func() {
					c.Key("picker")
					iconpicker.Picker(c, &value, &state, iconpicker.Options{Label: "Icon", Clearable: true})
				})
			}, 640, 640)
			if err := tt.Click("Icon"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			grid, ok := tt.AccessByRole(ui.RoleList, "Icon")
			if !ok {
				t.Fatal("missing icon picker grid")
			}
			// Row height is 36 + 2*ringInset (48 standard, 50 HC); header height is 28.
			rowHeight := float32(48)
			if hc {
				rowHeight = 50
			}
			bodyAfterHeader := grid.Bounds.H - 28
			if bodyAfterHeader < rowHeight {
				t.Fatalf("grid too short for one whole row: grid=%+v", grid.Bounds)
			}
			rem := float32(math.Mod(float64(bodyAfterHeader), float64(rowHeight)))
			if rem > 0.5 && rowHeight-rem > 0.5 {
				t.Fatalf("grid height %v does not fit an integer multiple of %v DIP rows below 28 DIP header (remainder=%v)", grid.Bounds.H, rowHeight, rem)
			}
			// Verify the very bottom 4px strip inside the grid (below the last visible
			// row's 36px buttons and inside its bottom focus inset) has pure overlay
			// background rather than clipped icon strokes from a partial next row.
			img := tt.Image()
			overlayBg := theme.Composite(tok.Surface.Overlay, tok.Surface.Canvas)
			y0 := int(grid.Bounds.Y + grid.Bounds.H - 3)
			y1 := int(grid.Bounds.Y + grid.Bounds.H)
			x0 := int(grid.Bounds.X + 8)
			x1 := int(grid.Bounds.X + grid.Bounds.W - 20)
			for y := y0; y < y1; y++ {
				for x := x0; x < x1; x++ {
					px := img.RGBAAt(x, y)
					dr := int(px.R) - int(overlayBg.R)
					dg := int(px.G) - int(overlayBg.G)
					db := int(px.B) - int(overlayBg.B)
					if dr < -2 || dr > 2 || dg < -2 || dg > 2 || db < -2 || db > 2 {
						t.Fatalf("unexpected clipped pixel at (%d,%d)=%v inside bottom margin of grid (overlay=%v)", x, y, px, overlayBg)
					}
				}
			}
		})
	}
}

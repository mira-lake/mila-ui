package iconpicker_test

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/iconpicker"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func click(t *testing.T, tt *ui.Tester, role ui.AccessRole, label string) {
	t.Helper()
	a, ok := tt.AccessByRole(role, label)
	if !ok {
		t.Fatalf("missing %s", label)
	}
	tt.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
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
			value := ui.NewSignal("folder")
			changes := 0
			tt := testkit.New(t, func() {
				theme.AdoptAppearance(appearance)
				ui.Column().Style(st.Width(260)).Children(func() {
					iconpicker.Picker(value, &s, iconpicker.Options{Label: prop.Str("Project"), OnChange: func(string) { changes++ }})
					ui.Button("Next")
				})
			}, testkit.WithSize(400, 550), testkit.WithoutTheme()).Tester
			click(t, tt, ui.RolePopUpButton, "Project")
			if !s.Open.Peek() {
				t.Fatal("not open")
			}
			s.Query.Set("alarm-clock-check")
			tt.Frame()
			if value.Peek() != "folder" || changes != 0 {
				t.Fatal("search adopted")
			}
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if s.Open.Peek() || value.Peek() != "folder" {
				t.Fatal("escape adopted")
			}
			click(t, tt, ui.RolePopUpButton, "Project")
			click(t, tt, ui.RoleButton, "alarm-clock-check")
			if value.Peek() != "alarm-clock-check" || changes != 1 || s.Open.Peek() {
				t.Fatalf("%q %d %v", value.Peek(), changes, s.Open.Peek())
			}
		})
	}
}

func TestReplacementAndBoundedGrid(t *testing.T) {
	var s iconpicker.State
	value := ui.NewSignal("folder")
	cat := iconpicker.DefaultCatalog()
	source := ui.NewSignal(cat)
	built := 0
	tt := testkit.New(t, func() {
		iconpicker.Picker(value, &s, iconpicker.Options{Label: prop.Str("Icon"), Catalog: source.Get})
	}, testkit.WithSize(380, 450)).Tester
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
	source.Set(cat)
	tt.Frame()
	if editing, _ := tt.TextInputActive(); !s.Open.Peek() || !editing || value.Peek() != "folder" {
		t.Fatalf("empty replacement stranded grid focus: open=%t, editing=%t, value=%q", s.Open.Peek(), editing, value.Peek())
	}
	cat, err = iconpicker.NewCatalog([]iconpicker.Entry{{Name: "heart", Categories: []string{"favorites"}}}, []iconpicker.Category{{ID: "favorites", Label: "Favorites"}})
	if err != nil {
		t.Fatal(err)
	}
	source.Set(cat)
	tt.Frame()
	if value.Peek() != "folder" {
		t.Fatal("replacement selected")
	}
	s.Query.Set("heart")
	tt.Frame()
	click(t, tt, ui.RoleButton, "heart")
	if value.Peek() != "heart" {
		t.Fatal(value.Peek())
	}
}

func TestKeyboardFocusAndIME(t *testing.T) {
	var s iconpicker.State
	value := ui.NewSignal("folder")
	changes := 0
	h := testkit.New(t, func() {
		ui.Column().Style(st.Width(240)).Children(func() {
			iconpicker.Picker(value, &s, iconpicker.Options{Label: prop.Str("Project"), Clearable: true, OnChange: func(string) { changes++ }})
			ui.Button("Next")
		})
	}, testkit.WithSize(320, 360))
	tt := h.Tester
	click(t, tt, ui.RolePopUpButton, "Project")
	tt.Type("heart")
	tt.Compose("心", 1)
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != "folder" || changes != 0 {
		t.Fatal("composition adopted")
	}
	tt.Compose("", 0)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("heart")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if value.Peek() == "folder" || changes != 1 || s.Open.Peek() {
		t.Fatalf("grid confirmation: %s %d %v", value.Peek(), changes, s.Open.Peek())
	}
	click(t, tt, ui.RolePopUpButton, "Project")
	before := value.Peek()
	// Tab cycles tools and grid, then leaves; it must not adopt a highlight.
	for i := 0; i < 6 && s.Open.Peek(); i++ {
		tt.Key(0, ui.KeyTab)
	}
	if s.Open.Peek() || value.Peek() != before || changes != 1 {
		t.Fatal("tab did not dismiss without adoption")
	}
	click(t, tt, ui.RolePopUpButton, "Project")
	pop := h.MustAccessByRole(ui.RolePopup, "")
	h.ClickOutside(pop.Bounds)
	if s.Open.Peek() || value.Peek() != before {
		t.Fatal("outside adopted")
	}
}

func TestCategoryIntersectionAndIdle(t *testing.T) {
	var s iconpicker.State
	v := ui.NewSignal("folder")
	tt := testkit.New(t, func() { iconpicker.Picker(v, &s, iconpicker.Options{Label: prop.Str("Icon")}) }, testkit.WithSize(280, 240)).Tester
	click(t, tt, ui.RolePopUpButton, "Icon")
	s.Category.Set("time")
	s.Query.Set("alarm-clock-check")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "alarm-clock-check"); !ok {
		t.Fatal("inherited category missing")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "folder"); ok {
		t.Fatal("intersection leaked")
	}
	if tt.FrameRequested() {
		t.Fatal("open idle keeps requesting frames")
	}
	tt.Key(0, ui.KeyEscape)
	if tt.FrameRequested() {
		t.Fatal("closed keeps requesting frames")
	}
}

func BenchmarkPicker(b *testing.B) {
	for _, scenario := range []string{"closed", "open", "search", "category", "resize"} {
		b.Run(scenario, func(b *testing.B) {
			var s iconpicker.State
			v := ui.NewSignal("folder")
			tt := ui.NewTester(func() { iconpicker.Picker(v, &s, iconpicker.Options{Label: prop.Str("Icon")}) }, 380, 450)
			defer tt.Close()
			if scenario != "closed" {
				s.Open.Set(true)
				tt.Frame()
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				switch scenario {
				case "resize":
					tt.Resize(float32(280+100*(i%2)), 450)
				case "search":
					if i%2 == 0 {
						s.Query.Set("camera")
					} else {
						s.Query.Set("heart")
					}
				case "category":
					if i%2 == 0 {
						s.Category.Set("time")
					} else {
						s.Category.Set("files")
					}
				}
				tt.Frame()
			}
		})
	}
}

func TestInstancesAndDisable(t *testing.T) {
	var a, b iconpicker.State
	av, bv := ui.NewSignal("folder"), ui.NewSignal("heart")
	disabled := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Column().Style(st.Width(200)).Children(func() {
			iconpicker.Picker(av, &a, iconpicker.Options{Label: prop.Str("A")}).Disabled(disabled)
			iconpicker.Picker(bv, &b, iconpicker.Options{Label: prop.Str("B")})
		})
	}, testkit.WithSize(280, 300)).Tester
	click(t, tt, ui.RolePopUpButton, "A")
	tt.Type("camera-off")
	click(t, tt, ui.RoleButton, "camera-off")
	if av.Peek() != "camera-off" || bv.Peek() != "heart" || b.Query.Peek() != "" {
		t.Fatalf("state crossed instance: av=%s bv=%s query=%s open=%v", av.Peek(), bv, b.Query.Peek(), a.Open.Peek())
	}
	click(t, tt, ui.RolePopUpButton, "A")
	if a.Query.Peek() != "camera-off" {
		t.Fatal("draft lost on reopen")
	}
	av.Set("star")
	tt.Frame()
	if a.Query.Peek() != "camera-off" {
		t.Fatal("external value erased search")
	}
	disabled.Set(true)
	tt.Frame()
	click(t, tt, ui.RolePopUpButton, "A")
	if a.Open.Peek() || av.Peek() != "star" {
		t.Fatal("disabled changed value")
	}
}

func TestFullDirectoryEndAndViewport(t *testing.T) {
	var s iconpicker.State
	v := ui.NewSignal("folder")
	tt := testkit.New(t, func() {
		ui.Column().Style(st.Width(180)).Children(func() { iconpicker.Picker(v, &s, iconpicker.Options{Label: prop.Str("Icon")}) })
	}, testkit.WithSize(240, 240)).Tester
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
	if v.Peek() != last {
		t.Fatalf("End confirmed %q instead of %q", v.Peek(), last)
	}
}

func TestShortViewportFitsWrappedUnavailableNotice(t *testing.T) {
	const notice = "Die bisher ausgewählte Symbolvariante ist in dieser Sammlung nicht verfügbar."
	const width, height = 210, 240
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(direction), func(t *testing.T) {
			var s iconpicker.State
			value := ui.NewSignal("unavailable")
			tt := testkit.New(t, func() {
				iconpicker.Picker(value, &s, iconpicker.Options{Label: prop.Str("Icon"), Clearable: true, UnavailableText: prop.Str(notice)})
			}, testkit.WithSize(width, height)).Tester
			tt.SetDirection(direction)
			click(t, tt, ui.RolePopUpButton, "Icon")
			search, searchOK := tt.AccessByRole(ui.RoleTextField, "搜索图标")
			info, noticeOK := tt.AccessNamed(notice)
			message := info.Bounds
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
			tt.Resize(width, shorterHeight)
			info, noticeOK = tt.AccessNamed(notice)
			message = info.Bounds
			grid, gridOK = tt.AccessByRole(ui.RoleList, "Icon")
			clear, clearOK = tt.AccessByRole(ui.RoleButton, "清除图标")
			if !noticeOK || !gridOK || !clearOK || message.H <= 0 || grid.Bounds.H < 65 ||
				grid.Bounds.Y < message.Y+message.H || clear.Bounds.Y < grid.Bounds.Y+grid.Bounds.H ||
				clear.Offscreen || clear.Bounds.Y+clear.Bounds.H > shorterHeight-11 {
				t.Fatalf("after resize notice %+v, grid %+v and clear action %+v exceed the available space", message, grid.Bounds, clear.Bounds)
			}
			before := tt.Image()
			tt.Scroll(ui.Point{X: message.X + message.W/2, Y: message.Y + message.H/2}, 0, 100)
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
			if value.Peek() != "waves-vertical" {
				t.Fatalf("End and Enter selected %q", value.Peek())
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
	value := ui.NewSignal("folder")
	changes := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(st.Width(160)).Children(func() {
			iconpicker.Picker(value, &s, iconpicker.Options{Catalog: func() *iconpicker.Catalog { return cat }, Label: prop.Str("Icon"), OnChange: func(string) { changes++ }})
		})
	}, testkit.WithSize(280, 400)).Tester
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
	if value.Peek() != "heart" || changes != 1 {
		t.Fatalf("cross-group confirmation %q (%d)", value.Peek(), changes)
	}
	click(t, tt, ui.RolePopUpButton, "Icon")
	s.Query.Set("star")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleHeading, "Files"); ok {
		t.Fatal("empty group retained")
	}
	if _, ok := tt.AccessByRole(ui.RoleHeading, "Favorites"); !ok {
		t.Fatal("matching group lost")
	}
	tt.Resize(220, 240)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != "star" || changes != 2 {
		t.Fatal("resize changed candidate identity", value.Peek())
	}
}

func TestScrollThenClickUsesCanonicalName(t *testing.T) {
	var s iconpicker.State
	value := ui.NewSignal("")
	tt := testkit.New(t, func() {
		iconpicker.Picker(value, &s, iconpicker.Options{Label: prop.Str("Icon")})
	}, testkit.WithSize(380, 450)).Tester
	click(t, tt, ui.RolePopUpButton, "Icon")
	tt.Type("camera")
	for step := 0; step < 20; step++ {
		tile, ok := tt.AccessByRole(ui.RoleButton, "camera")
		if ok && !tile.Offscreen {
			click(t, tt, ui.RoleButton, "camera")
			if value.Peek() != "camera" {
				t.Fatal("wrong original name", value.Peek())
			}
			return
		}
		grid, ok := tt.AccessByRole(ui.RoleList, "Icon")
		if !ok {
			t.Fatal("grid missing")
		}
		tt.Wheel(ui.Point{X: grid.Bounds.X + grid.Bounds.W/2, Y: grid.Bounds.Y + grid.Bounds.H/2}, 0, 60, false, 0)
	}
	t.Fatal("camera not reachable by scrolling grouped results")
}

// This measures the first mounted panel with shared SVG resources already warm;
// process startup and a cold graphics-driver upload are separate costs.
func BenchmarkPickerFirstMount(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		s := iconpicker.State{Open: ui.NewSignal(true)}
		value := ui.NewSignal("folder")
		ui.NewTester(func() {
			iconpicker.Picker(value, &s, iconpicker.Options{Label: prop.Str("Icon")})
		}, 380, 450).Close()
	}
}

func TestSearchClearAndValueClearAreDistinct(t *testing.T) {
	var s iconpicker.State
	value := ui.NewSignal("folder")
	changes := 0
	tt := testkit.New(t, func() {
		iconpicker.Picker(value, &s, iconpicker.Options{Label: prop.Str("Icon"), Clearable: true, OnChange: func(string) { changes++ }})
	}, testkit.WithSize(380, 450)).Tester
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
	if s.Query.Peek() != "" || value.Peek() != "folder" || changes != 0 || !s.Open.Peek() {
		t.Fatal("clearing query changed value or closed picker")
	}
	click(t, tt, ui.RoleButton, "清除图标")
	if value.Peek() != "" || changes != 1 || s.Open.Peek() {
		t.Fatal("value clear failed")
	}
}

func TestKeyboardCurrentNameAndInitialRows(t *testing.T) {
	var s iconpicker.State
	value := ui.NewSignal("folder")
	tt := testkit.New(t, func() {
		iconpicker.Picker(value, &s, iconpicker.Options{Label: prop.Str("Icon")})
	}, testkit.WithSize(380, 450)).Tester
	click(t, tt, ui.RolePopUpButton, "Icon")
	grid, _ := tt.AccessByRole(ui.RoleList, "Icon")
	tile, ok := tt.AccessByRole(ui.RoleButton, "folder")
	if !ok || tile.Offscreen || tile.Bounds.Y < grid.Bounds.Y+28 {
		t.Fatal("selected icon hidden by sticky heading")
	}
	tt.MoveTo(ui.Point{X: tile.Bounds.X + tile.Bounds.W/2, Y: tile.Bounds.Y + tile.Bounds.H/2})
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
	if value.Peek() != "folder" {
		t.Fatal("navigation adopted highlight")
	}
}

func TestPickerLabelsFollowLocale(t *testing.T) {
	catalog := makeCatalog(t, iconpicker.Entry{Name: "heart"}, iconpicker.Entry{Name: "star"})
	var state iconpicker.State
	value := ui.NewSignal("")
	source, unit, title := ui.NewSignal(catalog), ui.NewSignal(""), ui.NewSignal("")
	options := iconpicker.Options{Catalog: source.Get, CountText: unit.Get, Label: title.Get, Clearable: true}
	tt := testkit.New(t, func() {
		iconpicker.Picker(value, &state, options)
	}, testkit.WithSize(380, 450)).Tester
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
		value.Set("folder")
		tt.Frame()
		if !tt.HasText(tc.unavailable) {
			t.Fatalf("%s: missing unavailable notice %q", tc.locale, tc.unavailable)
		}
		click(t, tt, ui.RoleButton, tc.clearIcon)
		if value.Peek() != "" || state.Open.Peek() {
			t.Fatalf("%s: clearing icon left value=%q open=%t", tc.locale, value.Peek(), state.Open.Peek())
		}
	}

	host, err := iconpicker.NewCatalog(
		[]iconpicker.Entry{{Name: "heart"}},
		[]iconpicker.Category{{ID: "other", Label: "Other"}},
	)
	if err != nil {
		t.Fatal(err)
	}
	source.Set(host)
	unit.Set("choices")
	title.Set("Symbol")
	tt.SetLocale("zh-Hans")
	click(t, tt, ui.RolePopUpButton, title.Peek())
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
	value := ui.NewSignal("")
	tt := testkit.New(t, func() {
		iconpicker.Picker(value, &s, iconpicker.Options{Catalog: func() *iconpicker.Catalog { return cat }})
	}, testkit.WithSize(380, 450)).Tester
	click(t, tt, ui.RolePopUpButton, "图标")
	s.Query.Set("other")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "heart"); !ok {
		t.Error("search for Other lost the uncategorized icon")
	}
	s.Query.Set("")
	s.Category.Set("other")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "heart"); !ok {
		t.Error("Other filter lost the uncategorized icon")
	}
}

func TestSearchCompositionKeepsFocusAndPanel(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyDown, ui.KeyEscape} {
		var s iconpicker.State
		value := ui.NewSignal("folder")
		tt := testkit.New(t, func() {
			iconpicker.Picker(value, &s, iconpicker.Options{})
		}, testkit.WithSize(380, 450)).Tester
		click(t, tt, ui.RolePopUpButton, "图标")
		tt.Type("heart")
		tt.Compose("心", 1)
		tt.Key(0, key)
		editing, _ := tt.TextInputActive()
		if !s.Open.Peek() || !editing || s.Query.Peek() != "heart" || value.Peek() != "folder" {
			t.Errorf("key %v interrupted composition: open=%t, editing=%t, query=%q, value=%q",
				key, s.Open.Peek(), editing, s.Query.Peek(), value.Peek())
			continue
		}
		tt.Type("心")
		if s.Query.Peek() != "heart心" {
			t.Errorf("key %v lost the composition commit: %q", key, s.Query.Peek())
		}
		tt.Key(0, ui.KeyEscape)
		if s.Open.Peek() || !tt.Focused("图标") {
			t.Errorf("Escape after composition did not close and focus the trigger")
		}
	}
}

func TestTabOntoTriggerDismissesAndPointerStillToggles(t *testing.T) {
	var s iconpicker.State
	value := ui.NewSignal("folder")
	tt := testkit.New(t, func() {
		iconpicker.Picker(value, &s, iconpicker.Options{Label: prop.Str("Project")})
	}, testkit.WithSize(380, 450)).Tester
	click(t, tt, ui.RolePopUpButton, "Project")
	click(t, tt, ui.RolePopUpButton, "Project")
	if s.Open.Peek() {
		t.Fatal("second trigger click did not close")
	}
	click(t, tt, ui.RolePopUpButton, "Project")
	tt.Key(ui.Shift, ui.KeyTab)
	editing, _ := tt.TextInputActive()
	if s.Open.Peek() || !tt.Focused("Project") || editing || value.Peek() != "folder" {
		t.Fatalf("Shift+Tab did not close onto trigger: open=%t, focused=%t, editing=%t, value=%q",
			s.Open.Peek(), tt.Focused("Project"), editing, value)
	}
}

func TestTwoOpenPickersKeepIndependentPopupIdentities(t *testing.T) {
	a, b := iconpicker.State{Open: ui.NewSignal(true)}, iconpicker.State{Open: ui.NewSignal(true)}
	av, bv := ui.NewSignal("folder"), ui.NewSignal("heart")
	tt := testkit.New(t, func() {
		ui.Row().Style(st.Gap(30)).Children(func() {
			iconpicker.Picker(av, &a, iconpicker.Options{Label: prop.Str("First")})
			iconpicker.Picker(bv, &b, iconpicker.Options{Label: prop.Str("Second")})
		})
	}, testkit.WithSize(720, 520)).Tester
	if !a.Open.Peek() || !b.Open.Peek() {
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
			value := ui.NewSignal("folder")
			unavailable := ui.NewSignal(false)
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
			tt := testkit.New(t, func() {
				builds++
				route := ui.Column().Style(st.Width(260)).
					Hidden(func() bool { return unavailable.Get() && mode == "route-hidden" }).
					Disabled(func() bool { return unavailable.Get() && mode == "ancestor-disabled" })
				route.Children(func() {
					iconpicker.Picker(value, &s, iconpicker.Options{
						Label:     prop.Str("Project"),
						Catalog:   func() *iconpicker.Catalog { return cat },
						Clearable: true,
						OnChange:  func(string) { changes++ },
					})
				})
				if mode == "late-ancestor-disabled" || mode == "late-action-adopt" || mode == "late-action-clear" {
					route.Disabled(unavailable)
				}
			}, testkit.WithSize(400, 480)).Tester
			tt.SetLocale("en")

			click(t, tt, ui.RolePopUpButton, "Project")
			if !s.Open.Peek() {
				t.Fatal("icon picker did not open")
			}
			if _, ok := tt.AccessByRole(ui.RolePopup, "Project"); !ok {
				t.Fatal("icon picker popup not mounted")
			}

			heartTile, _ := tt.AccessByRole(ui.RoleButton, "heart")
			clearBtn, _ := tt.AccessByRole(ui.RoleButton, "Clear icon")
			unavailable.Set(true)
			switch mode {
			case "window-hidden":
				tt.SetWindowHidden(true)
				tt.Frame()
			case "late-action-adopt":
				// Attempt immediate tile adoption on the same frame the ancestor becomes disabled late.
				tt.ClickAt(ui.Point{X: heartTile.Bounds.X + heartTile.Bounds.W/2, Y: heartTile.Bounds.Y + heartTile.Bounds.H/2})
				tt.Frame()
			case "late-action-clear":
				tt.ClickAt(ui.Point{X: clearBtn.Bounds.X + clearBtn.Bounds.W/2, Y: clearBtn.Bounds.Y + clearBtn.Bounds.H/2})
				tt.Frame()
			default:
				tt.Frame()
			}

			if s.Open.Peek() || value.Peek() != "folder" || changes != 0 {
				t.Fatalf("%s: open=%t value=%q changes=%d, want closed/folder/0", mode, s.Open.Peek(), value.Peek(), changes)
			}
			if _, ok := tt.AccessByRole(ui.RolePopup, "Project"); ok {
				t.Fatalf("%s: popup remained mounted after becoming unavailable", mode)
			}
			// Ancestor disabled transitions retire the popup after layout; allow one
			// presentation frame for the removed layer to clear before checking idle.
			if mode == "ancestor-disabled" || mode == "late-ancestor-disabled" {
				tt.Frame()
			}
			if n := tt.Timers(); n != 0 {
				t.Fatalf("%s: retired icon picker left %d timers", mode, n)
			}
			if tt.FrameRequested() {
				t.Fatalf("%s: retired icon picker left frame pending", mode)
			}
			idle := builds
			tt.Advance(time.Second)
			if builds != idle {
				t.Fatalf("%s: retired icon picker triggered %d idle builds", mode, builds-idle)
			}

			// Restoring availability keeps the popup closed until user explicitly opens it again.
			unavailable.Set(false)
			if mode == "window-hidden" {
				tt.SetWindowHidden(false)
			}
			tt.Frame()
			if s.Open.Peek() {
				t.Fatalf("%s: popup resurrected on restore", mode)
			}
			click(t, tt, ui.RolePopUpButton, "Project")
			click(t, tt, ui.RoleButton, "heart")
			if value.Peek() != "heart" || changes != 1 || s.Open.Peek() {
				t.Fatalf("%s: fresh adoption after restore failed: value=%q changes=%d open=%t", mode, value.Peek(), changes, s.Open.Peek())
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
			value := ui.NewSignal("folder")
			tt := testkit.New(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill), st.Padding(16), st.Background(tok.Surface.Canvas)).Children(func() {
					iconpicker.Picker(value, &s, iconpicker.Options{
						Label:   prop.Str("Icon"),
						Catalog: func() *iconpicker.Catalog { return cat },
					})
				})
			}, testkit.WithSize(400, 420), testkit.WithoutTheme(), testkit.WithReduceMotion(true)).Tester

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
	value := ui.NewSignal("folder")
	tt := testkit.New(t, func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill), st.Padding(16), st.Background(tok.Surface.Canvas)).Children(func() {
			iconpicker.Picker(value, &s, iconpicker.Options{
				Label: prop.Str("Icon"),
			})
		})
	}, testkit.WithSize(400, 360), testkit.WithoutTheme(), testkit.WithReduceMotion(true)).Tester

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
	tt.MoveTo(ui.Point{X: beforeTarget.X + beforeTarget.W/2, Y: beforeTarget.Y + beforeTarget.H/2})
	afterTarget, _ := tt.AccessByRole(ui.RoleButton, "folders")
	afterNeighbor, _ := tt.AccessByRole(ui.RoleButton, "folder")
	if afterTarget.Bounds != beforeTarget || afterNeighbor.Bounds != beforeNeighbor {
		t.Fatalf("OLED hover shifted tile geometry: target %+v -> %+v, neighbor %+v -> %+v",
			beforeTarget, afterTarget.Bounds, beforeNeighbor, afterNeighbor.Bounds)
	}

	// Hovering AND keyboard-focusing the same tile paints grayscale hover fill and outer focus ring.
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	img := tt.Image()
	black := color.RGBA{0, 0, 0, 255}
	midX := int(beforeTarget.X + beforeTarget.W/2)
	insideHover := img.RGBAAt(midX, int(beforeTarget.Y)+2)
	outerFocus := img.RGBAAt(midX, int(beforeTarget.Y)-int(tok.Focus.Offset+tok.Focus.Width/2))
	if insideHover == black || outerFocus == black {
		t.Fatalf("OLED hover+focus overwrote decoration: insideHover=%v outerFocus=%v", insideHover, outerFocus)
	}
	wantHoverFill := testkit.ColorFromStyle(tok.Surface.Hover)
	if !testkit.RGBANear(insideHover, wantHoverFill, 1) {
		t.Fatalf("OLED hover fill = %v, want Surface.Hover %v", insideHover, wantHoverFill)
	}
	if ratio := theme.ContrastRatio(st.RGB(outerFocus.R, outerFocus.G, outerFocus.B), st.RGB(0, 0, 0)); ratio < theme.ContrastNonText {
		t.Fatalf("OLED focus ring contrast = %.2f (%v on black), want >= %.1f", ratio, outerFocus, theme.ContrastNonText)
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
			value := ui.NewSignal("folder")
			tt := testkit.New(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill), st.Padding(16), st.Background(tok.Surface.Canvas)).Children(func() {
					iconpicker.Picker(value, &s, iconpicker.Options{
						Label: prop.Str("Icon"),
					})
				})
			}, testkit.WithSize(400, 320), testkit.WithoutTheme(), testkit.WithReduceMotion(true)).Tester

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
			value := ui.NewSignal("folder")
			var state iconpicker.State
			tt := testkit.New(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill), st.Padding(40)).Children(func() {
					iconpicker.Picker(value, &state, iconpicker.Options{Label: prop.Str("Icon"), Clearable: true})
				})
			}, testkit.WithSize(640, 640), testkit.WithoutTheme()).Tester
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

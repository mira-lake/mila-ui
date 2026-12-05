package iconpicker_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/iconpicker"
)

func TestSearchResultsFollowBoundEdit(t *testing.T) {
	cat := makeCatalog(t, iconpicker.Entry{Name: "star"}, iconpicker.Entry{Name: "folder"})
	s := iconpicker.State{Open: true}
	value := "folder"
	var tt *ui.Tester
	check, checked := false, false
	tt = ui.NewTester(func(c *ui.Context) {
		iconpicker.Picker(c, &value, &s, iconpicker.Options{Catalog: cat})
		c.Root().DrawOver(func(*ui.Painter, ui.Rect) {
			if check {
				check = false
				tt.Type("star")
				tt.Key(0, ui.KeyF8)
			}
		})
		// Inspect the first build that applied the edit, before a second pass
		// can reconcile an earlier projection with the updated binding.
		c.OnWindowShortcut(0, ui.KeyF8, func() {
			checked = true
			if s.Query != "star" {
				t.Fatalf("bound query = %q", s.Query)
			}
			if _, ok := tt.AccessByRole(ui.RoleStatus, "1 个图标"); !ok {
				t.Fatal("count did not follow the bound edit in the same build")
			}
			_, star := tt.AccessByRole(ui.RoleButton, "star")
			_, folder := tt.AccessByRole(ui.RoleButton, "folder")
			if !star || folder {
				t.Fatalf("grid did not follow the bound edit: star=%t folder=%t", star, folder)
			}
		})
	}, 380, 450)
	if _, ok := tt.AccessByRole(ui.RoleStatus, "2 个图标"); !ok {
		t.Fatal("initial count missing")
	}
	check = true
	tt.Frame()
	if !checked || !s.Open || value != "folder" {
		t.Fatalf("filter: checked=%t open=%t value=%q", checked, s.Open, value)
	}
}

func TestSearchClearKeepsPickerKeyboardContract(t *testing.T) {
	s := iconpicker.State{Open: true}
	value := "folder"
	tt := ui.NewTester(func(c *ui.Context) {
		iconpicker.Picker(c, &value, &s, iconpicker.Options{
			Label: "Icon", SearchLabel: "Find icons", ClearSearchLabel: "Clear query",
		})
	}, 380, 450)
	tt.Type("folder")
	tt.Key(0, ui.KeyTab)
	if tt.Focused("Clear query") {
		t.Fatal("Tab stopped on the inline query clear action")
	}
	click(t, tt, ui.RoleTextField, "Find icons")
	tt.Key(0, ui.KeyEscape)
	if s.Open || !tt.Focused("Icon") || s.Query != "folder" || value != "folder" {
		t.Fatalf("Escape: open=%t trigger focused=%t query=%q value=%q", s.Open, tt.Focused("Icon"), s.Query, value)
	}
}

func TestSearchClearIgnoresReleaseAfterOwnerRetires(t *testing.T) {
	for _, reason := range []string{"disabled", "replaced"} {
		t.Run(reason, func(t *testing.T) {
			cat := makeCatalog(t, iconpicker.Entry{Name: "folder"}, iconpicker.Entry{Name: "heart"})
			first := iconpicker.State{Open: true, Query: "folder"}
			replacement := iconpicker.State{Query: "heart"}
			state := &first
			value := "folder"
			disabled, focusOutside := false, false
			tt := ui.NewTester(func(c *ui.Context) {
				route := ui.Column(c).Width(260)
				route.Children(func() {
					iconpicker.Picker(c.Key("picker"), &value, state, iconpicker.Options{
						Label: "Icon", SearchLabel: "Find icons", ClearSearchLabel: "Clear query", Catalog: cat,
					})
				})
				// Defer owner availability until after the popup has been built.
				route.Disabled(disabled)
				outside := ui.Button(c, "Outside")
				if focusOutside {
					outside.Focus()
					focusOutside = false
				}
			}, 400, 480)
			btn, ok := tt.AccessByRole(ui.RoleButton, "Clear query")
			if !ok || !tt.Focused("Find icons") {
				t.Fatal("search and clear action were not ready")
			}
			x, y := btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2
			tt.Press(x, y)
			if reason == "disabled" {
				disabled = true
			} else {
				state = &replacement
			}
			focusOutside = true
			tt.Release(x, y)
			if first.Open || first.Query != "folder" || replacement.Query != "heart" || !tt.Focused("Outside") {
				t.Fatalf("late clear: open=%t query=%q replacement=%q outside focused=%t",
					first.Open, first.Query, replacement.Query, tt.Focused("Outside"))
			}
		})
	}
}

func TestPickerRetiresStateOnReplacementAndUnmount(t *testing.T) {
	cat := makeCatalog(t, iconpicker.Entry{Name: "star"}, iconpicker.Entry{Name: "heart"})
	first := iconpicker.State{Open: true, Query: "star"}
	second := iconpicker.State{Open: true, Query: "heart"}
	state := &first
	value, changes, escapes := "folder", 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		if state != nil {
			iconpicker.Picker(c.Key("choice"), &value, state, iconpicker.Options{Catalog: cat, OnChange: func(string) { changes++ }})
		}
		c.OnWindowShortcut(0, ui.KeyEscape, func() { escapes++ })
	}, 380, 450)
	if _, ok := tt.AccessByRole(ui.RoleButton, "star"); !ok {
		t.Fatal("first picker did not open")
	}
	state = &second
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "heart"); !ok || first.Open || !second.Open {
		t.Fatalf("replacement: first open=%t second open=%t visible=%t", first.Open, second.Open, ok)
	}
	state = nil
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if second.Open || escapes != 1 || first.Query != "star" || second.Query != "heart" || value != "folder" || changes != 0 {
		t.Fatalf("unmount: open=%t escapes=%d queries=%q/%q value=%q changes=%d",
			second.Open, escapes, first.Query, second.Query, value, changes)
	}
	state = &first
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RolePopup, "图标"); open {
		t.Fatal("remount resurrected the retired popup")
	}
	click(t, tt, ui.RolePopUpButton, "图标")
	click(t, tt, ui.RoleButton, "star")
	if first.Open || value != "star" || changes != 1 {
		t.Fatalf("reopened picker: open=%t value=%q changes=%d", first.Open, value, changes)
	}
}

func TestScrollAwayReleasesTriggerFocus(t *testing.T) {
	cat := makeCatalog(t, iconpicker.Entry{Name: "folder"})
	var state iconpicker.State
	var scroll ui.ScrollState
	value, escapes := "folder", 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Scroll(c).Size(280, 175).TrackScroll(&scroll).Children(func() {
			iconpicker.Picker(c, &value, &state, iconpicker.Options{Label: "Icon", Catalog: cat})
			ui.Box(c).Height(650).Shrink(0)
		})
		c.OnWindowShortcut(0, ui.KeyEscape, func() { escapes++ })
	}, 400, 440)
	click(t, tt, ui.RolePopUpButton, "Icon")
	scroll.Y = 310
	tt.Frame()
	trigger, ok := tt.AccessByRole(ui.RolePopUpButton, "Icon")
	if !ok || !trigger.Offscreen || trigger.Focused || state.Open {
		t.Fatalf("after scroll: trigger=%+v open=%t", trigger, state.Open)
	}
	tt.Key(0, ui.KeyEscape)
	if escapes != 1 || value != "folder" {
		t.Fatalf("after dismissal: escapes=%d value=%q", escapes, value)
	}
}

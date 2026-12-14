package iconpicker_test

import (
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/iconpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestSearchResultsFollowBoundEdit(t *testing.T) {
	cat := makeCatalog(t, iconpicker.Entry{Name: "star"}, iconpicker.Entry{Name: "folder"})
	s := iconpicker.State{Open: ui.NewSignal(true)}
	value := ui.NewSignal("folder")
	var tt *ui.Tester
	var ctx *ui.Context
	var check func()
	checked := false
	assertResults := func() {
		t.Helper()
		if s.Query.Peek() != "star" {
			t.Fatalf("bound query = %q", s.Query.Peek())
		}
		if _, ok := tt.AccessByRole(ui.RoleStatus, "1 个图标"); !ok {
			t.Fatal("count did not follow the bound edit in the current projection")
		}
		_, star := tt.AccessByRole(ui.RoleButton, "star")
		_, folder := tt.AccessByRole(ui.RoleButton, "folder")
		if !star || folder {
			t.Fatalf("grid did not follow the bound edit: star=%t folder=%t", star, folder)
		}
	}
	tt = testkit.New(t, func() {
		ctx = ui.Current()
		iconpicker.Picker(value, &s, iconpicker.Options{Catalog: func() *iconpicker.Catalog { return cat }})
		ui.Shortcut(0, ui.KeyF8, func() {
			check()
			checked = true
			assertResults()
		})
	}, testkit.WithSize(380, 450)).Tester
	if _, ok := tt.AccessByRole(ui.RoleStatus, "2 个图标"); !ok {
		t.Fatal("initial count missing")
	}
	client := tt.TextInputState().Client
	if client == nil {
		t.Fatal("no active input client")
	}
	check = sameFrame(t, tt, ctx)
	client.ReplaceText(nil, "star")
	tt.Key(0, ui.KeyF8)
	assertResults()
	tt.Frame()
	if !checked || !s.Open.Peek() || value.Peek() != "folder" {
		t.Fatalf("filter: checked=%t open=%t value=%q", checked, s.Open.Peek(), value.Peek())
	}
}

func TestSearchClearKeepsPickerKeyboardContract(t *testing.T) {
	s := iconpicker.State{Open: ui.NewSignal(true)}
	value := ui.NewSignal("folder")
	tt := testkit.New(t, func() {
		iconpicker.Picker(value, &s, iconpicker.Options{
			Label: prop.Str("Icon"), SearchLabel: prop.Str("Find icons"), ClearSearchLabel: prop.Str("Clear query"),
		})
	}, testkit.WithSize(380, 450)).Tester
	tt.Type("folder")
	tt.Key(0, ui.KeyTab)
	if tt.Focused("Clear query") {
		t.Fatal("Tab stopped on the inline query clear action")
	}
	click(t, tt, ui.RoleTextField, "Find icons")
	tt.Key(0, ui.KeyEscape)
	if s.Open.Peek() || !tt.Focused("Icon") || s.Query.Peek() != "folder" || value.Peek() != "folder" {
		t.Fatalf("Escape: open=%t trigger focused=%t query=%q value=%q", s.Open.Peek(), tt.Focused("Icon"), s.Query.Peek(), value.Peek())
	}
}

func TestSearchClearIgnoresReleaseAfterOwnerRetires(t *testing.T) {
	for _, reason := range []string{"disabled", "replaced"} {
		t.Run(reason, func(t *testing.T) {
			cat := makeCatalog(t, iconpicker.Entry{Name: "folder"}, iconpicker.Entry{Name: "heart"})
			first := iconpicker.State{Open: ui.NewSignal(true), Query: ui.NewSignal("folder")}
			replacement := iconpicker.State{Query: ui.NewSignal("heart")}
			state := ui.NewSignal(&first)
			value := ui.NewSignal("folder")
			disabled := ui.NewSignal(false)
			var outside ui.Element
			tt := testkit.New(t, func() {
				route := ui.Column().Style(st.Width(260))
				route.Children(func() {
					ui.DynamicOn(state.Get, func(cur *iconpicker.State) {
						iconpicker.Picker(value, cur, iconpicker.Options{
							Label: prop.Str("Icon"), SearchLabel: prop.Str("Find icons"), ClearSearchLabel: prop.Str("Clear query"), Catalog: func() *iconpicker.Catalog { return cat },
						})
					})
				})
				// Defer owner availability until after the popup has been built.
				route.Disabled(disabled)
				outside = ui.Button("Outside")
			}, testkit.WithSize(400, 480)).Tester
			btn, ok := tt.AccessByRole(ui.RoleButton, "Clear query")
			if !ok || !tt.Focused("Find icons") {
				t.Fatal("search and clear action were not ready")
			}
			x, y := btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2
			tt.Press(ui.Point{X: x, Y: y}, 0)
			if reason == "disabled" {
				disabled.Set(true)
			} else {
				state.Set(&replacement)
			}
			outside.Focus()
			tt.Release(ui.Point{X: x, Y: y})
			if first.Open.Peek() || first.Query.Peek() != "folder" || replacement.Query.Peek() != "heart" || !tt.Focused("Outside") {
				t.Fatalf("late clear: open=%t query=%q replacement=%q outside focused=%t",
					first.Open.Peek(), first.Query.Peek(), replacement.Query.Peek(), tt.Focused("Outside"))
			}
		})
	}
}

func TestPickerRetiresStateOnReplacementAndUnmount(t *testing.T) {
	cat := makeCatalog(t, iconpicker.Entry{Name: "star"}, iconpicker.Entry{Name: "heart"})
	first := iconpicker.State{Open: ui.NewSignal(true), Query: ui.NewSignal("star")}
	second := iconpicker.State{Open: ui.NewSignal(true), Query: ui.NewSignal("heart")}
	state := ui.NewSignal(&first)
	value, changes, escapes := ui.NewSignal("folder"), 0, 0
	tt := testkit.New(t, func() {
		ui.Show(func() bool { return state.Get() != nil }, func() {
			ui.DynamicOn(state.Get, func(cur *iconpicker.State) {
				iconpicker.Picker(value, cur, iconpicker.Options{Catalog: func() *iconpicker.Catalog { return cat }, OnChange: func(string) { changes++ }})
			})
		})
		ui.Shortcut(0, ui.KeyEscape, func() { escapes++ })
	}, testkit.WithSize(380, 450)).Tester
	if _, ok := tt.AccessByRole(ui.RoleButton, "star"); !ok {
		t.Fatal("first picker did not open")
	}
	state.Set(&second)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "heart"); !ok || first.Open.Peek() || !second.Open.Peek() {
		t.Fatalf("replacement: first open=%t second open=%t visible=%t", first.Open.Peek(), second.Open.Peek(), ok)
	}
	state.Set(nil)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if second.Open.Peek() || escapes != 1 || first.Query.Peek() != "star" || second.Query.Peek() != "heart" || value.Peek() != "folder" || changes != 0 {
		t.Fatalf("unmount: open=%t escapes=%d queries=%q/%q value=%q changes=%d",
			second.Open.Peek(), escapes, first.Query.Peek(), second.Query.Peek(), value.Peek(), changes)
	}
	state.Set(&first)
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RolePopup, "图标"); open {
		t.Fatal("remount resurrected the retired popup")
	}
	click(t, tt, ui.RolePopUpButton, "图标")
	click(t, tt, ui.RoleButton, "star")
	if first.Open.Peek() || value.Peek() != "star" || changes != 1 {
		t.Fatalf("reopened picker: open=%t value=%q changes=%d", first.Open.Peek(), value.Peek(), changes)
	}
}

func TestScrollAwayReleasesTriggerFocus(t *testing.T) {
	cat := makeCatalog(t, iconpicker.Entry{Name: "folder"})
	var state iconpicker.State
	scroll := ui.NewScrollState()
	value, escapes := ui.NewSignal("folder"), 0
	tt := testkit.New(t, func() {
		ui.ScrollView().Style(st.Width(280), st.Height(175)).TrackScroll(scroll).Children(func() {
			iconpicker.Picker(value, &state, iconpicker.Options{Label: prop.Str("Icon"), Catalog: func() *iconpicker.Catalog { return cat }})
			ui.Box().Style(st.Height(650), st.Shrink(0))
		})
		ui.Shortcut(0, ui.KeyEscape, func() { escapes++ })
	}, testkit.WithSize(400, 440)).Tester
	click(t, tt, ui.RolePopUpButton, "Icon")
	scroll.ScrollTo(0, 310)
	tt.Frame()
	trigger, ok := tt.AccessByRole(ui.RolePopUpButton, "Icon")
	if !ok || !trigger.Offscreen || trigger.Focused || state.Open.Peek() {
		t.Fatalf("after scroll: trigger=%+v open=%t", trigger, state.Open.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	if escapes != 1 || value.Peek() != "folder" {
		t.Fatalf("after dismissal: escapes=%d value=%q", escapes, value.Peek())
	}
}

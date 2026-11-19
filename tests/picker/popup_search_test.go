package picker_test

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSelectPlacementAboveClampsToViewportAndRespectsPopupSizing(t *testing.T) {
	choices := make([]picker.SelectOption, 16)
	for i := range choices {
		choices[i] = picker.SelectOption{
			ID:    fmt.Sprintf("model-%02d", i),
			Label: fmt.Sprintf("Model %02d", i),
			Meta:  "128k",
		}
	}
	for _, tc := range []struct {
		name      string
		placement picker.SelectPlacement
		width     float32
		maxHeight float32
	}{
		{name: "above-start-clamped", placement: picker.SelectAboveStart, width: 260, maxHeight: 320},
		{name: "above-end-explicit-max", placement: picker.SelectAboveEnd, width: 220, maxHeight: 110},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selected := "model-00"
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Fill().Padding(16).Justify(ui.End).AlignItems(ui.End).Children(func() {
					picker.Select(c, &selected, choices, picker.SelectOptions{
						Label:          "Model",
						Variant:        picker.SelectMinimal,
						Placement:      tc.placement,
						PopupWidth:     tc.width,
						PopupMaxHeight: tc.maxHeight,
					})
				})
			}, 480, 260)

			pickerClickRole(t, tt, ui.RolePopUpButton, "Model")
			tt.Frame()
			trigger, ok := tt.AccessByRole(ui.RolePopUpButton, "Model")
			if !ok {
				t.Fatal("missing trigger")
			}
			popup, ok := tt.AccessByRole(ui.RoleListBox, "")
			if !ok {
				t.Fatal("missing listbox popup")
			}
			if popup.Bounds.Y < 11.9 {
				t.Fatalf("popup clipped top edge margin: popup=%v", popup.Bounds)
			}
			if popup.Bounds.Y+popup.Bounds.H > trigger.Bounds.Y-3.5 {
				t.Fatalf("upward popup did not stay above trigger with gap: trigger=%v popup=%v", trigger.Bounds, popup.Bounds)
			}
			if math.Abs(float64(popup.Bounds.W-tc.width)) > 20 {
				t.Fatalf("popup width=%g did not follow PopupWidth=%g", popup.Bounds.W, tc.width)
			}
			if tc.maxHeight == 110 && popup.Bounds.H > 130 {
				t.Fatalf("popup height=%g ignored PopupMaxHeight=%g", popup.Bounds.H, tc.maxHeight)
			}
		})
	}
}

func TestSelectPopupSearchKeepsTriggerWidthAndNavigates(t *testing.T) {
	selected, query := "alpha", ""
	changes := 0
	choices := []picker.SelectOption{
		{ID: "alpha", Label: "Alpha", Description: "Balanced default", Meta: "128k"},
		{ID: "locked", Label: "Beta Locked", Description: "Unavailable", Meta: "64k", Disabled: true},
		{ID: "beta", Label: "Beta Pro", Description: "Extended context", Meta: "1M"},
		{ID: "gamma", Label: "Gamma", Description: "Fast draft", Meta: "32k"},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Row(c).Fill().Padding(16).Gap(12).AlignItems(ui.End).Children(func() {
			ui.Button(c, "First")
			picker.Select(c, &selected, choices, picker.SelectOptions{
				Label:             "Model",
				Variant:           picker.SelectMinimal,
				Placement:         picker.SelectAboveStart,
				PopupWidth:        260,
				Query:             &query,
				PopupSearch:       true,
				SearchPlaceholder: "Filter models",
				OnChange:          func() { changes++ },
			})
			ui.Button(c, "Next")
		})
	}, 520, 320)

	trigger, ok := tt.AccessByRole(ui.RolePopUpButton, "Model")
	if !ok {
		t.Fatal("PopupSearch should keep a non-editable RolePopUpButton trigger")
	}
	initialWidth := trigger.Bounds.W

	pickerClickRole(t, tt, ui.RolePopUpButton, "Model")
	tt.Frame()
	if !tt.Focused("Filter models") {
		t.Fatal("PopupSearch did not auto-focus the popup search input")
	}
	// Typing a long query must not expand the compact trigger.
	tt.Type("1M")
	afterType, _ := tt.AccessByRole(ui.RolePopUpButton, "Model")
	if math.Abs(float64(afterType.Bounds.W-initialWidth)) > 0.5 {
		t.Fatalf("typing inside PopupSearch changed trigger width: before=%g after=%g", initialWidth, afterType.Bounds.W)
	}
	if !tt.HasText("Beta Pro") || tt.HasText("Gamma") {
		t.Fatalf("Meta query did not filter options: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if selected != "beta" || query != "" || changes != 1 {
		t.Fatalf("Enter did not confirm or clear query: selected=%q query=%q changes=%d", selected, query, changes)
	}
	if !tt.Focused("Model") {
		t.Fatal("Enter confirmation did not return focus to trigger")
	}

	// Re-open, step across disabled option with keyboard, then Escape cancels and returns focus.
	pickerClickRole(t, tt, ui.RolePopUpButton, "Model")
	tt.Frame()
	tt.Key(0, ui.KeyUp) // beta -> skips locked -> alpha
	tt.Key(0, ui.KeyEscape)
	if selected != "beta" || changes != 1 || query != "" {
		t.Fatalf("Escape altered selection or kept query: selected=%q query=%q changes=%d", selected, query, changes)
	}
	if !tt.Focused("Model") {
		t.Fatal("Escape did not return focus to trigger")
	}

	// Re-open, verify Up skips disabled "Beta Locked" and confirms "Alpha".
	pickerClickRole(t, tt, ui.RolePopUpButton, "Model")
	tt.Frame()
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyEnter)
	if selected != "alpha" || changes != 2 {
		t.Fatalf("Up arrow did not skip disabled option: selected=%q changes=%d", selected, changes)
	}

	// Outside click dismisses without stealing focus.
	pickerClickRole(t, tt, ui.RolePopUpButton, "Model")
	tt.Frame()
	tt.ClickAt(480, 20)
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleListBox, "Model"); open {
		t.Fatal("outside click did not dismiss PopupSearch")
	}
	if tt.Focused("Model") {
		t.Fatal("outside click stole focus back to trigger")
	}

	// Tab dismisses PopupSearch and does not reclaim focus from the Tab target.
	pickerClickRole(t, tt, ui.RolePopUpButton, "Model")
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleListBox, "Model"); open {
		t.Fatal("Tab did not dismiss PopupSearch")
	}
	if !tt.Focused("First") {
		t.Fatal("Tab dismissal reclaimed focus instead of leaving it on the Tab target")
	}
}

func TestMultiSelectPopupSearchKeepsPopupOpenAndToggles(t *testing.T) {
	ids, query := []string{"alpha"}, ""
	changes := 0
	choices := []picker.SelectOption{
		{ID: "alpha", Label: "Alpha", Meta: "v1"},
		{ID: "beta", Label: "Beta", Meta: "v2"},
		{ID: "gamma", Label: "Gamma", Meta: "v3"},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(16).Children(func() {
			picker.MultiSelect(c, &ids, choices, picker.MultiSelectOptions{
				SelectOptions: picker.SelectOptions{
					Label:             "Tags",
					Variant:           picker.SelectMinimal,
					Query:             &query,
					PopupSearch:       true,
					SearchPlaceholder: "Filter tags",
					OnChange:          func() { changes++ },
				},
			})
		})
	}, 480, 320)

	pickerClickRole(t, tt, ui.RolePopUpButton, "Tags")
	tt.Frame()
	// Pointer click on an option toggles it and keeps the popup open & focused.
	opt, ok := tt.AccessByRole(ui.RoleOption, "Beta")
	if !ok {
		t.Fatal("missing Beta option")
	}
	tt.ClickAt(opt.Bounds.X+opt.Bounds.W/2, opt.Bounds.Y+opt.Bounds.H/2)
	tt.Frame()
	if !slices.Equal(ids, []string{"alpha", "beta"}) || changes != 1 {
		t.Fatalf("pointer click failed to toggle: ids=%v changes=%d", ids, changes)
	}
	if _, open := tt.AccessByRole(ui.RoleListBox, "Tags"); !open {
		t.Fatal("MultiSelect PopupSearch closed after toggling an option")
	}
	if !tt.Focused("Filter tags") {
		t.Fatal("MultiSelect PopupSearch lost search focus after pointer toggle")
	}
	// Typing and pressing Enter toggles another item cleanly.
	tt.Type("v3")
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(ids, []string{"alpha", "beta", "gamma"}) || query != "" || changes != 2 {
		t.Fatalf("keyboard confirm in MultiSelect PopupSearch failed: ids=%v query=%q changes=%d", ids, query, changes)
	}
}

func TestSelectOptionMetaAndMinimalRowCenteringAndTabOrder(t *testing.T) {
	selected := "a"
	multi := []string{"a"}
	query := ""
	choices := []picker.SelectOption{
		{ID: "a", Label: "Alpha", Description: "Primary", Meta: "200k"},
		{ID: "b", Label: "Beta", Meta: "1M"},
	}
	if !picker.MatchOption(choices[0], "200k") || picker.MatchOption(choices[0], "1m") {
		t.Fatal("MatchOption did not match Meta cleanly")
	}

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Row(c).FillWidth().Padding(16).Gap(12).AlignItems(ui.Center).Children(func() {
			ui.Button(c, "Tall").Height(48)
			picker.Select(c, &selected, choices, picker.SelectOptions{
				Label:   "Model",
				Variant: picker.SelectMinimal,
			})
			picker.MultiSelect(c, &multi, choices, picker.MultiSelectOptions{
				SelectOptions: picker.SelectOptions{
					Label:   "Tags",
					Variant: picker.SelectMinimal,
					Query:   &query,
				},
			})
			ui.Button(c, "After")
		})
	}, 720, 320)

	tall, _ := tt.AccessByRole(ui.RoleButton, "Tall")
	sel, _ := tt.AccessByRole(ui.RolePopUpButton, "Model")
	tallMid := tall.Bounds.Y + tall.Bounds.H/2
	selMid := sel.Bounds.Y + sel.Bounds.H/2
	if math.Abs(float64(tallMid-selMid)) > 1.5 {
		t.Fatalf("SelectMinimal did not vertically center in Row: tall=%v select=%v", tall.Bounds, sel.Bounds)
	}

	// Verify Meta appears in option text and accessible description.
	pickerClickRole(t, tt, ui.RolePopUpButton, "Model")
	tt.Frame()
	if !tt.HasText("200k") {
		t.Fatalf("Meta text did not render: %v", tt.Texts())
	}
	optA, ok := tt.AccessByRole(ui.RoleOption, "Alpha")
	if !ok || optA.Description != "Primary · 200k" {
		t.Fatalf("unexpected Meta accessible description: ok=%v desc=%q", ok, optA.Description)
	}
	tt.Key(0, ui.KeyEscape)

	// Tab order must skip disclosure buttons across Select and MultiSelect.
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Tags") {
		t.Fatal("Tab from SelectMinimal trigger did not skip disclosure chevron to MultiSelect")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After") {
		t.Fatal("Tab from MultiSelect did not skip disclosure chevron to After")
	}
}

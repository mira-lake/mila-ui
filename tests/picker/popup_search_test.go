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
	if !tt.Focused("Filter models") {
		t.Fatal("PopupSearch did not auto-focus the popup search input")
	}
	pickerClickRole(t, tt, ui.RolePopUpButton, "Model")
	if _, open := tt.AccessByRole(ui.RoleListBox, "Model"); open {
		t.Fatal("clicking the trigger again left its popup open")
	}
	pickerClickRole(t, tt, ui.RolePopUpButton, "Model")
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
	if trigger, _ := tt.AccessByRole(ui.RolePopUpButton, "Model"); trigger.Focused {
		t.Fatal("outside click stole focus back to trigger")
	}

	// Forward Tab dismisses PopupSearch and advances to Next (never wrapping to First).
	pickerClickRole(t, tt, ui.RolePopUpButton, "Model")
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleListBox, "Model"); open {
		t.Fatal("Tab did not dismiss PopupSearch")
	}
	if !tt.Focused("Next") {
		t.Fatal("forward Tab from PopupSearch did not advance to Next")
	}

	// Shift+Tab dismisses PopupSearch and moves backward to First.
	pickerClickRole(t, tt, ui.RolePopUpButton, "Model")
	tt.Frame()
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleListBox, "Model"); open {
		t.Fatal("Shift+Tab did not dismiss PopupSearch")
	}
	if !tt.Focused("First") {
		t.Fatal("Shift+Tab from PopupSearch did not move backward to First")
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

func TestPopupSearchHighlightFollowsIDAcrossCatalogRefresh(t *testing.T) {
	selected, query := "alpha", ""
	choices := []picker.SelectOption{
		{ID: "alpha", Label: "Alpha"},
		{ID: "beta", Label: "Beta"},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(16).Children(func() {
			picker.Select(c, &selected, choices, picker.SelectOptions{
				Label:             "Model",
				Variant:           picker.SelectMinimal,
				Query:             &query,
				PopupSearch:       true,
				SearchPlaceholder: "Filter models",
			})
		})
	}, 480, 320)

	// 1. Highlight Beta, reorder catalog [Alpha, Beta] -> [Beta, Alpha], then Enter must still commit Beta.
	pickerClickRole(t, tt, ui.RolePopUpButton, "Model")
	tt.Frame()
	tt.Key(0, ui.KeyDown) // highlight Beta
	choices = []picker.SelectOption{
		{ID: "beta", Label: "Beta"},
		{ID: "alpha", Label: "Alpha"},
	}
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if selected != "beta" {
		t.Fatalf("Enter after catalog reorder committed %q, want %q", selected, "beta")
	}

	// 2. Highlight Beta, then remove Beta ([Beta, Alpha] -> [Alpha, Gamma]); Enter must NOT silently commit another option.
	pickerClickRole(t, tt, ui.RolePopUpButton, "Model")
	tt.Frame()
	choices = []picker.SelectOption{
		{ID: "alpha", Label: "Alpha"},
		{ID: "gamma", Label: "Gamma"},
	}
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if selected != "beta" {
		t.Fatalf("Enter after highlighted option vanished committed %q, want unchanged %q", selected, "beta")
	}
	if _, open := tt.AccessByRole(ui.RoleListBox, "Model"); !open {
		t.Fatal("PopupSearch closed when Enter had no valid highlighted option after refresh")
	}

	// Navigating with KeyDown after highlight cleared selects the first enabled option cleanly.
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if selected != "alpha" {
		t.Fatalf("KeyDown+Enter after cleared highlight committed %q, want %q", selected, "alpha")
	}
}

func TestPopupSearchIMECompositionEnterDoesNotImmediatelySelect(t *testing.T) {
	selected, query := "beta", ""
	choices := []picker.SelectOption{
		{ID: "alpha", Label: "Alpha"},
		{ID: "beta", Label: "Beta"},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(16).Children(func() {
			picker.Select(c, &selected, choices, picker.SelectOptions{
				Label:             "Model",
				Variant:           picker.SelectMinimal,
				Query:             &query,
				PopupSearch:       true,
				SearchPlaceholder: "Filter models",
			})
		})
	}, 480, 320)

	pickerClickRole(t, tt, ui.RolePopUpButton, "Model")
	tt.Frame()
	tt.Compose("Al", 2)
	tt.Key(0, ui.KeyEnter) // The input method owns this press.
	if selected != "beta" || query != "" {
		t.Fatal("composition Enter reached the picker")
	}
	tt.Type("Al")
	if query != "Al" {
		t.Fatalf("IME commit did not populate query: got %q, want %q", query, "Al")
	}
	if selected != "beta" {
		t.Fatalf("IME commit Enter prematurely selected %q", selected)
	}
	if _, open := tt.AccessByRole(ui.RoleListBox, "Model"); !open {
		t.Fatal("IME commit Enter closed PopupSearch")
	}

	// Second Enter (no longer composing) confirms the filtered match Alpha.
	tt.Key(0, ui.KeyEnter)
	if selected != "alpha" || query != "" {
		t.Fatalf("second Enter after IME commit did not confirm Alpha: selected=%q query=%q", selected, query)
	}
	if _, open := tt.AccessByRole(ui.RoleListBox, "Model"); open {
		t.Fatal("second Enter did not close PopupSearch")
	}
}

func TestSelectMinimalShrinksInRowAndCapsLongMeta(t *testing.T) {
	t.Run("minimal-shrinks-for-sibling-button", func(t *testing.T) {
		selected := "long"
		choices := []picker.SelectOption{
			{ID: "long", Label: "Very Long Model Name That Exceeds A Compact Toolbar Row Width"},
		}
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Row(c).Width(240).Padding(8).Gap(8).AlignItems(ui.Center).Children(func() {
				picker.Select(c, &selected, choices, picker.SelectOptions{
					Label:   "Model",
					Variant: picker.SelectMinimal,
				})
				ui.Button(c, "Send").Width(50).Shrink(0)
			})
		}, 240, 120)

		sel, okSel := tt.AccessByRole(ui.RolePopUpButton, "Model")
		btn, okBtn := tt.AccessByRole(ui.RoleButton, "Send")
		if !okSel || !okBtn {
			t.Fatalf("missing controls: sel=%v btn=%v", okSel, okBtn)
		}
		if btn.Bounds.W < 49 || btn.Bounds.X < 0 || btn.Bounds.X+btn.Bounds.W > 240.5 {
			t.Fatalf("SelectMinimal pushed sibling button offscreen: btn=%+v sel=%+v", btn.Bounds, sel.Bounds)
		}
		if sel.Bounds.X+sel.Bounds.W > btn.Bounds.X+0.5 {
			t.Fatalf("SelectMinimal overlapped sibling button: sel=%+v btn=%+v", sel.Bounds, btn.Bounds)
		}
	})

	t.Run("long-meta-capped-preserves-label-and-check", func(t *testing.T) {
		selected := "m1"
		choices := []picker.SelectOption{
			{
				ID:    "m1",
				Label: "Claude Sonnet Reasoning Model",
				Meta:  "200k context · extended reasoning · enterprise production tier",
			},
			{
				ID:    "m2",
				Label: "Quick Draft Model With A Longer Wrapping Label Name",
				Meta:  "128k",
			},
		}
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Fill().Padding(16).Children(func() {
				picker.Select(c, &selected, choices, picker.SelectOptions{
					Label:      "Model",
					Variant:    picker.SelectMinimal,
					PopupWidth: 240,
				})
			})
		}, 480, 320)

		pickerClickRole(t, tt, ui.RolePopUpButton, "Model")
		tt.Frame()
		opt1, ok1 := tt.AccessByRole(ui.RoleOption, "Claude Sonnet Reasoning Model")
		if !ok1 {
			t.Fatal("missing option with long Meta")
		}
		labelBox, okLabel := tt.Find("Claude Sonnet Reasoning Model")
		if !okLabel || labelBox.W < 60 {
			t.Fatalf("long Meta crowded out option label: labelBox=%+v opt=%+v", labelBox, opt1.Bounds)
		}
		// Short Meta must remain intact alongside a long label.
		if !tt.HasText("128k") {
			t.Fatalf("short Meta was unexpectedly truncated: %v", tt.Texts())
		}
		if opt1.Description != "200k context · extended reasoning · enterprise production tier" {
			t.Fatalf("accessible description lost full Meta: got %q", opt1.Description)
		}
	})
}

func TestWavePickerSearchComposition(t *testing.T) {
	for _, mode := range []string{"combo", "multi", "search"} {
		t.Run(mode, func(t *testing.T) {
			value, query := "", ""
			var ids []string
			tt := ui.NewTester(func(c *ui.Context) {
				o := picker.SelectOptions{Label: "Choice", Query: &query}
				switch mode {
				case "combo":
					picker.Select(c, &value, pickerChoices(), o)
				case "multi":
					picker.MultiSelect(c, &ids, pickerChoices(), picker.MultiSelectOptions{SelectOptions: o})
				case "search":
					if _, id, ok := picker.SearchSelect(c, &query, value, []picker.SearchOption{{ID: "c", Label: "Gamma"}, {ID: "a", Label: "Alpha"}}, picker.SearchOptions{Label: "Choice"}); ok {
						value = id
					}
				}
			}, 320, 400)
			pickerClickRole(t, tt, ui.RoleComboBox, "Choice")
			tt.Key(0, ui.KeyDown)
			tt.Compose("Gam", 3)
			tt.Key(0, ui.KeyEnter)
			if value != "" || len(ids) != 0 || query != "" {
				t.Fatal("composition Enter reached the picker")
			}
			tt.Type("Gam")
			if value != "" || len(ids) != 0 || query != "Gam" || !tt.HasText("Gamma") {
				t.Fatalf("IME confirmed or lost the draft: value=%q IDs=%v query=%q", value, ids, query)
			}
			tt.Key(0, ui.KeyEnter)
			if mode == "multi" {
				if len(ids) != 1 || ids[0] != "c" {
					t.Fatalf("explicit Enter chose %v", ids)
				}
			} else if value != "c" {
				t.Fatalf("explicit Enter chose %q", value)
			}
		})
	}
}

func TestWavePickerChangeSeesClearedDraft(t *testing.T) {
	for _, popup := range []bool{false, true} {
		t.Run(fmt.Sprintf("popup-%t", popup), func(t *testing.T) {
			value, query, observed := "", "", "<no change>"
			tt := ui.NewTester(func(c *ui.Context) {
				picker.Select(c, &value, pickerChoices(), picker.SelectOptions{
					Label: "Choice", Query: &query, PopupSearch: popup,
					OnChange: func() { observed = query },
				})
			}, 320, 400)
			role := ui.RoleComboBox
			if popup {
				role = ui.RolePopUpButton
			}
			pickerClickRole(t, tt, role, "Choice")
			tt.Type("Gam")
			tt.Key(0, ui.KeyEnter)
			if value != "c" || observed != "" || query != "" {
				t.Fatalf("callback observed unfinished confirmation: value=%q observed=%q query=%q", value, observed, query)
			}
		})
	}
}

func TestWavePickerDraftRetirement(t *testing.T) {
	for _, popup := range []bool{false, true} {
		for _, replace := range []bool{false, true} {
			t.Run(fmt.Sprintf("popup-%t/replace-%t", popup, replace), func(t *testing.T) {
				value, oldQuery, newQuery := "", "", ""
				query := &oldQuery
				tt := ui.NewTester(func(c *ui.Context) {
					if query != nil {
						c.Key("choice")
						picker.Select(c, &value, pickerChoices(), picker.SelectOptions{Label: "Choice", Query: query, PopupSearch: popup})
					}
				}, 320, 400)
				role := ui.RoleComboBox
				if popup {
					role = ui.RolePopUpButton
				}
				pickerClickRole(t, tt, role, "Choice")
				tt.Type("Gam")
				if oldQuery != "Gam" || !tt.HasText("Gamma") {
					t.Fatalf("draft not editing: query=%q", oldQuery)
				}
				query = nil
				if replace {
					query = &newQuery
				}
				tt.Frame()
				if oldQuery != "" || newQuery != "" || value != "" || tt.HasText("Gamma") {
					t.Fatalf("retired draft or candidate survived: old=%q new=%q value=%q", oldQuery, newQuery, value)
				}
			})
		}
	}
}

func TestPopupSearchMovingAnchorKeepsKeyboardHighlight(t *testing.T) {
	selected, query := "alpha", ""
	inset := float32(12)
	choices := []picker.SelectOption{{ID: "alpha", Label: "Alpha"}, {ID: "beta", Label: "Beta"}}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(12, inset).Children(func() {
			picker.Select(c, &selected, choices, picker.SelectOptions{
				Label: "Model", Query: &query, PopupSearch: true, PopupWidth: 200,
			})
		})
	}, 480, 320)
	pickerClickRole(t, tt, ui.RolePopUpButton, "Model")
	tt.Frame()
	alpha, ok := tt.AccessByRole(ui.RoleOption, "Alpha")
	if !ok {
		t.Fatal("missing Alpha")
	}
	tt.Move(alpha.Bounds.X+alpha.Bounds.W/2, alpha.Bounds.Y+alpha.Bounds.H/2)
	tt.Key(0, ui.KeyDown)
	inset += 8
	tt.Frame()
	tt.Frame()
	moved, ok := tt.AccessByRole(ui.RoleOption, "Alpha")
	if !ok || moved.Bounds.X == alpha.Bounds.X {
		t.Fatal("popup did not follow the moving anchor")
	}
	tt.Key(0, ui.KeyEnter)
	if selected != "beta" {
		t.Fatalf("moving the anchor displaced keyboard selection: got %q", selected)
	}
}

func TestPopupSearchFractionalShiftAndOutsideStationaryPointerKeepKeyboardHighlight(t *testing.T) {
	for _, tc := range []struct {
		name    string
		outside bool
		shift   float32
	}{
		{name: "fractional-shift-inside", outside: false, shift: 8.3},
		{name: "anchor-slides-under-outside-pointer", outside: true, shift: 40},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selected, query := "alpha", ""
			inset := float32(12)
			choices := []picker.SelectOption{{ID: "alpha", Label: "Alpha"}, {ID: "beta", Label: "Beta"}}
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(12, inset).Children(func() {
					picker.Select(c, &selected, choices, picker.SelectOptions{
						Label: "Model", Query: &query, PopupSearch: true, PopupWidth: 200,
					})
				})
			}, 480, 320)
			pickerClickRole(t, tt, ui.RolePopUpButton, "Model")
			tt.Frame()
			alpha, ok := tt.AccessByRole(ui.RoleOption, "Alpha")
			if !ok {
				t.Fatal("missing Alpha")
			}
			px := float32(100.1)
			if tc.outside {
				px = alpha.Bounds.X + alpha.Bounds.W + 20
			}
			tt.Move(px, alpha.Bounds.Y+alpha.Bounds.H/2)
			tt.Key(0, ui.KeyDown)
			inset += tc.shift
			tt.Frame()
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			if selected != "beta" {
				t.Fatalf("%s displaced keyboard selection: got %q, want beta", tc.name, selected)
			}
		})
	}
}

func TestPopupSearchNonEmptyQueryTabShiftTabEscapeAndClear(t *testing.T) {
	selected, query := "alpha", ""
	choices := []picker.SelectOption{
		{ID: "alpha", Label: "Alpha"},
		{ID: "beta", Label: "Beta"},
		{ID: "gamma", Label: "Gamma"},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(16).Gap(8).Children(func() {
			ui.Button(c.Key("before"), "Before")
			picker.Select(c.Key("model"), &selected, choices, picker.SelectOptions{
				Label:             "Model",
				Variant:           picker.SelectMinimal,
				Query:             &query,
				PopupSearch:       true,
				SearchPlaceholder: "Filter models",
			})
			ui.Button(c.Key("after"), "After")
		})
	}, 480, 320)
	tt.SetLocale("en")

	openWithQuery := func(q string) {
		t.Helper()
		pickerClickRole(t, tt, ui.RolePopUpButton, "Model")
		tt.Frame()
		tt.Type(q)
		tt.Frame()
		if query != q {
			t.Fatalf("query = %q, want %q", query, q)
		}
	}

	// 1. Tab with non-empty query exits the popup directly to "After" instead of landing on clear button.
	openWithQuery("be")
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleListBox, "Model"); open {
		t.Fatal("Tab with non-empty query left PopupSearch open")
	}
	if !tt.Focused("After") {
		t.Fatalf("Tab with non-empty query did not focus After")
	}

	// 2. Shift+Tab with non-empty query exits directly to "Before".
	openWithQuery("ga")
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleListBox, "Model"); open {
		t.Fatal("Shift+Tab with non-empty query left PopupSearch open")
	}
	if !tt.Focused("Before") {
		t.Fatalf("Shift+Tab with non-empty query did not focus Before")
	}

	// 3. Escape with non-empty query closes the popup and returns focus to trigger.
	openWithQuery("al")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleListBox, "Model"); open {
		t.Fatal("Escape with non-empty query left PopupSearch open")
	}
	trigger, ok := tt.AccessByRole(ui.RolePopUpButton, "Model")
	if !ok || !trigger.Focused {
		t.Fatalf("Escape did not return focus to trigger: %+v", trigger)
	}

	// 4. Mouse clicking the clear button empties query while keeping popup open and editor focused.
	openWithQuery("be")
	pickerClickRole(t, tt, ui.RoleButton, "Clear selection")
	tt.Frame()
	if query != "" {
		t.Fatalf("clear button did not reset query: got %q", query)
	}
	if _, open := tt.AccessByRole(ui.RoleListBox, "Model"); !open {
		t.Fatal("clear button closed PopupSearch")
	}
	tt.Type("ga")
	tt.Frame()
	if query != "ga" {
		t.Fatalf("clear button lost search input keyboard focus: typing produced query=%q, want %q", query, "ga")
	}
}

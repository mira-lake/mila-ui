package picker_test

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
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
			selected := ui.NewSignal("model-00")
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Justify(s.End), s.Align(s.End)).Children(func() {
					picker.Select(selected, choices, picker.SelectOptions{
						Label:          prop.Str("Model"),
						Variant:        picker.SelectMinimal,
						Placement:      tc.placement,
						PopupWidth:     tc.width,
						PopupMaxHeight: tc.maxHeight,
					})
				})
			}, testkit.WithSize(480, 260))

			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Model")
			h.Frame()
			trigger := h.MustAccessByRole(ui.RolePopUpButton, "Model")
			popup := h.MustAccessByRole(ui.RoleList, "")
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
	selected := ui.NewSignal("alpha")
	query := ui.NewSignal("")
	changes := 0
	choices := []picker.SelectOption{
		{ID: "alpha", Label: "Alpha", Description: "Balanced default", Meta: "128k"},
		{ID: "locked", Label: "Beta Locked", Description: "Unavailable", Meta: "64k", Disabled: true},
		{ID: "beta", Label: "Beta Pro", Description: "Extended context", Meta: "1M"},
		{ID: "gamma", Label: "Gamma", Description: "Fast draft", Meta: "32k"},
	}
	h := testkit.New(t, func() {
		ui.Row().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(12), s.Align(s.End)).Children(func() {
			ui.Button("First")
			picker.Select(selected, choices, picker.SelectOptions{
				Label:             prop.Str("Model"),
				Variant:           picker.SelectMinimal,
				Placement:         picker.SelectAboveStart,
				PopupWidth:        260,
				Query:             query,
				PopupSearch:       true,
				SearchPlaceholder: prop.Str("Filter models"),
				OnChange:          func() { changes++ },
			})
			ui.Button("Next")
		})
	}, testkit.WithSize(520, 320))

	trigger := h.MustAccessByRole(ui.RolePopUpButton, "Model")
	initialWidth := trigger.Bounds.W

	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Model")
	if !h.Focused("Filter models") {
		t.Fatal("PopupSearch did not auto-focus the popup search input")
	}
	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Model")
	if _, open := h.AccessByRole(ui.RoleList, "Model"); open {
		t.Fatal("clicking the trigger again left its popup open")
	}
	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Model")
	h.Type("1M")
	afterType, _ := h.AccessByRole(ui.RolePopUpButton, "Model")
	if math.Abs(float64(afterType.Bounds.W-initialWidth)) > 0.5 {
		t.Fatalf("typing inside PopupSearch changed trigger width: before=%g after=%g", initialWidth, afterType.Bounds.W)
	}
	if !h.HasText("Beta Pro") || h.HasText("Gamma") {
		t.Fatalf("Meta query did not filter options: %v", h.Texts())
	}
	h.Key(0, ui.KeyEnter)
	if selected.Peek() != "beta" || query.Peek() != "" || changes != 1 {
		t.Fatalf("Enter did not confirm or clear query: selected=%q query=%q changes=%d", selected.Peek(), query.Peek(), changes)
	}
	if !h.Focused("Model") {
		t.Fatal("Enter confirmation did not return focus to trigger")
	}

	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Model")
	h.Frame()
	h.Key(0, ui.KeyUp)
	h.Key(0, ui.KeyEscape)
	if selected.Peek() != "beta" || changes != 1 || query.Peek() != "" {
		t.Fatalf("Escape altered selection or kept query: selected=%q query=%q changes=%d", selected.Peek(), query.Peek(), changes)
	}
	if !h.Focused("Model") {
		t.Fatal("Escape did not return focus to trigger")
	}

	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Model")
	h.Frame()
	h.Key(0, ui.KeyUp)
	h.Key(0, ui.KeyEnter)
	if selected.Peek() != "alpha" || changes != 2 {
		t.Fatalf("Up arrow did not skip disabled option: selected=%q changes=%d", selected.Peek(), changes)
	}

	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Model")
	h.Frame()
	list := h.MustAccessByRole(ui.RoleList, "Model")
	trig := h.MustAccessByRole(ui.RolePopUpButton, "Model")
	h.ClickOutside(ui.Rect{
		X: min(list.Bounds.X, trig.Bounds.X),
		Y: min(list.Bounds.Y, trig.Bounds.Y),
		W: max(list.Bounds.X+list.Bounds.W, trig.Bounds.X+trig.Bounds.W) - min(list.Bounds.X, trig.Bounds.X),
		H: max(list.Bounds.Y+list.Bounds.H, trig.Bounds.Y+trig.Bounds.H) - min(list.Bounds.Y, trig.Bounds.Y),
	})
	h.Frame()
	if _, open := h.AccessByRole(ui.RoleList, "Model"); open {
		t.Fatal("outside click did not dismiss PopupSearch")
	}
	if trigger, _ := h.AccessByRole(ui.RolePopUpButton, "Model"); trigger.Focused {
		t.Fatal("outside click stole focus back to trigger")
	}

	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Model")
	h.Frame()
	h.Key(0, ui.KeyTab)
	h.Frame()
	if _, open := h.AccessByRole(ui.RoleList, "Model"); open {
		t.Fatal("Tab did not dismiss PopupSearch")
	}
	if !h.Focused("Next") {
		t.Fatal("forward Tab from PopupSearch did not advance to Next")
	}

	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Model")
	h.Frame()
	h.Key(ui.Shift, ui.KeyTab)
	h.Frame()
	if _, open := h.AccessByRole(ui.RoleList, "Model"); open {
		t.Fatal("Shift+Tab did not dismiss PopupSearch")
	}
	if !h.Focused("First") {
		t.Fatal("Shift+Tab from PopupSearch did not move backward to First")
	}
}

func TestMultiSelectPopupSearchKeepsPopupOpenAndToggles(t *testing.T) {
	ids := ui.NewSignalFunc([]string{"alpha"}, slices.Equal)
	query := ui.NewSignal("")
	changes := 0
	choices := []picker.SelectOption{
		{ID: "alpha", Label: "Alpha", Meta: "v1"},
		{ID: "beta", Label: "Beta", Meta: "v2"},
		{ID: "gamma", Label: "Gamma", Meta: "v3"},
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
			picker.MultiSelect(ids, choices, picker.MultiSelectOptions{
				SelectOptions: picker.SelectOptions{
					Label:             prop.Str("Tags"),
					Variant:           picker.SelectMinimal,
					Query:             query,
					PopupSearch:       true,
					SearchPlaceholder: prop.Str("Filter tags"),
					OnChange:          func() { changes++ },
				},
			})
		})
	}, testkit.WithSize(480, 320))

	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Tags")
	h.Frame()
	opt := h.MustAccessByRole(ui.RoleListItem, "Beta")
	h.ClickAt(ui.Point{X: opt.Bounds.X + opt.Bounds.W/2, Y: opt.Bounds.Y + opt.Bounds.H/2})
	h.Frame()
	if !slices.Equal(ids.Peek(), []string{"alpha", "beta"}) || changes != 1 {
		t.Fatalf("pointer click failed to toggle: ids=%v changes=%d", ids.Peek(), changes)
	}
	if _, open := h.AccessByRole(ui.RoleList, "Tags"); !open {
		t.Fatal("MultiSelect PopupSearch closed after toggling an option")
	}
	if !h.Focused("Filter tags") {
		t.Fatal("MultiSelect PopupSearch lost search focus after pointer toggle")
	}
	h.Type("v3")
	h.KeyPress(0, ui.KeyEnter)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	if !slices.Equal(ids.Peek(), []string{"alpha", "beta", "gamma"}) || query.Peek() != "" || changes != 2 {
		t.Fatalf("keyboard confirm in MultiSelect PopupSearch failed: ids=%v query=%q changes=%d", ids.Peek(), query.Peek(), changes)
	}
}

func TestSelectOptionMetaAndMinimalRowCenteringAndTabOrder(t *testing.T) {
	selected := ui.NewSignal("a")
	multi := ui.NewSignalFunc([]string{"a"}, slices.Equal)
	query := ui.NewSignal("")
	choices := []picker.SelectOption{
		{ID: "a", Label: "Alpha", Description: "Primary", Meta: "200k"},
		{ID: "b", Label: "Beta", Meta: "1M"},
	}
	if !picker.MatchOption(choices[0], "200k") || picker.MatchOption(choices[0], "1m") {
		t.Fatal("MatchOption did not match Meta cleanly")
	}

	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(16), s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Button("Tall").Style(s.Height(48))
			picker.Select(selected, choices, picker.SelectOptions{
				Label:   prop.Str("Model"),
				Variant: picker.SelectMinimal,
			})
			picker.MultiSelect(multi, choices, picker.MultiSelectOptions{
				SelectOptions: picker.SelectOptions{
					Label:   prop.Str("Tags"),
					Variant: picker.SelectMinimal,
					Query:   query,
				},
			})
			ui.Button("After")
		})
	}, testkit.WithSize(720, 320))

	tall := h.MustAccessByRole(ui.RoleButton, "Tall")
	sel := h.MustAccessByRole(ui.RolePopUpButton, "Model")
	tallMid := tall.Bounds.Y + tall.Bounds.H/2
	selMid := sel.Bounds.Y + sel.Bounds.H/2
	if math.Abs(float64(tallMid-selMid)) > 1.5 {
		t.Fatalf("SelectMinimal did not vertically center in Row: tall=%v select=%v", tall.Bounds, sel.Bounds)
	}

	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Model")
	h.Frame()
	if !h.HasText("200k") {
		t.Fatalf("Meta text did not render: %v", h.Texts())
	}
	optA, ok := h.AccessByRole(ui.RoleListItem, "Alpha")
	if !ok || optA.Description != "Primary · 200k" {
		t.Fatalf("unexpected Meta accessible description: ok=%v desc=%q", ok, optA.Description)
	}
	h.Key(0, ui.KeyEscape)

	h.Key(0, ui.KeyTab)
	if !h.Focused("Tags") {
		t.Fatal("Tab from SelectMinimal trigger did not skip disclosure chevron to MultiSelect")
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("After") {
		t.Fatal("Tab from MultiSelect did not skip disclosure chevron to After")
	}
}

func TestPopupSearchHighlightFollowsIDAcrossCatalogRefresh(t *testing.T) {
	selected := ui.NewSignal("alpha")
	query := ui.NewSignal("")
	choices := ui.NewSignalFunc([]picker.SelectOption{
		{ID: "alpha", Label: "Alpha"},
		{ID: "beta", Label: "Beta"},
	}, nil)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
			picker.Select(selected, choices, picker.SelectOptions{
				Label:             prop.Str("Model"),
				Variant:           picker.SelectMinimal,
				Query:             query,
				PopupSearch:       true,
				SearchPlaceholder: prop.Str("Filter models"),
			})
		})
	}, testkit.WithSize(480, 320))

	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Model")
	h.Frame()
	h.Key(0, ui.KeyDown)
	choices.Set([]picker.SelectOption{
		{ID: "beta", Label: "Beta"},
		{ID: "alpha", Label: "Alpha"},
	})
	h.Frame()
	h.Key(0, ui.KeyEnter)
	if selected.Peek() != "beta" {
		t.Fatalf("Enter after catalog reorder committed %q, want %q", selected.Peek(), "beta")
	}

	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Model")
	h.Frame()
	choices.Set([]picker.SelectOption{
		{ID: "alpha", Label: "Alpha"},
		{ID: "gamma", Label: "Gamma"},
	})
	h.Frame()
	h.Key(0, ui.KeyEnter)
	if selected.Peek() != "beta" {
		t.Fatalf("Enter after highlighted option vanished committed %q, want unchanged %q", selected.Peek(), "beta")
	}
	if _, open := h.AccessByRole(ui.RoleList, "Model"); !open {
		t.Fatal("PopupSearch closed when Enter had no valid highlighted option after refresh")
	}

	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyEnter)
	if selected.Peek() != "alpha" {
		t.Fatalf("KeyDown+Enter after cleared highlight committed %q, want %q", selected.Peek(), "alpha")
	}
}

func TestPopupSearchIMECompositionEnterDoesNotImmediatelySelect(t *testing.T) {
	selected := ui.NewSignal("beta")
	query := ui.NewSignal("")
	choices := []picker.SelectOption{
		{ID: "alpha", Label: "Alpha"},
		{ID: "beta", Label: "Beta"},
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
			picker.Select(selected, choices, picker.SelectOptions{
				Label:             prop.Str("Model"),
				Variant:           picker.SelectMinimal,
				Query:             query,
				PopupSearch:       true,
				SearchPlaceholder: prop.Str("Filter models"),
			})
		})
	}, testkit.WithSize(480, 320))

	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Model")
	h.Frame()
	h.Compose("Al", 2)
	h.Key(0, ui.KeyEnter)
	if selected.Peek() != "beta" || query.Peek() != "" {
		t.Fatal("composition Enter reached the picker")
	}
	h.Type("Al")
	if query.Peek() != "Al" {
		t.Fatalf("IME commit did not populate query: got %q, want %q", query.Peek(), "Al")
	}
	if selected.Peek() != "beta" {
		t.Fatalf("IME commit Enter prematurely selected %q", selected.Peek())
	}
	if _, open := h.AccessByRole(ui.RoleList, "Model"); !open {
		t.Fatal("IME commit Enter closed PopupSearch")
	}

	h.Key(0, ui.KeyEnter)
	if selected.Peek() != "alpha" || query.Peek() != "" {
		t.Fatalf("second Enter after IME commit did not confirm Alpha: selected=%q query=%q", selected.Peek(), query.Peek())
	}
	if _, open := h.AccessByRole(ui.RoleList, "Model"); open {
		t.Fatal("second Enter did not close PopupSearch")
	}
}

func TestSelectMinimalShrinksInRowAndCapsLongMeta(t *testing.T) {
	t.Run("minimal-shrinks-for-sibling-button", func(t *testing.T) {
		selected := ui.NewSignal("long")
		choices := []picker.SelectOption{
			{ID: "long", Label: "Very Long Model Name That Exceeds A Compact Toolbar Row Width"},
		}
		h := testkit.New(t, func() {
			ui.Row().Style(s.Width(240), s.Padding(8), s.Gap(8), s.Align(s.Center)).Children(func() {
				picker.Select(selected, choices, picker.SelectOptions{
					Label:   prop.Str("Model"),
					Variant: picker.SelectMinimal,
				})
				ui.Button("Send").Style(s.Width(50), s.NoShrink(true))
			})
		}, testkit.WithSize(240, 120))

		sel := h.MustAccessByRole(ui.RolePopUpButton, "Model")
		btn := h.MustAccessByRole(ui.RoleButton, "Send")
		if btn.Bounds.W < 49 || btn.Bounds.X < 0 || btn.Bounds.X+btn.Bounds.W > 240.5 {
			t.Fatalf("SelectMinimal pushed sibling button offscreen: btn=%+v sel=%+v", btn.Bounds, sel.Bounds)
		}
		if sel.Bounds.X+sel.Bounds.W > btn.Bounds.X+0.5 {
			t.Fatalf("SelectMinimal overlapped sibling button: sel=%+v btn=%+v", sel.Bounds, btn.Bounds)
		}
	})

	t.Run("long-meta-capped-preserves-label-and-check", func(t *testing.T) {
		selected := ui.NewSignal("m1")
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
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
				picker.Select(selected, choices, picker.SelectOptions{
					Label:      prop.Str("Model"),
					Variant:    picker.SelectMinimal,
					PopupWidth: 240,
				})
			})
		}, testkit.WithSize(480, 320))

		pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Model")
		h.Frame()
		opt1 := h.MustAccessByRole(ui.RoleListItem, "Claude Sonnet Reasoning Model")
		labelBox := h.MustFind("Claude Sonnet Reasoning Model")
		if labelBox.W < 60 {
			t.Fatalf("long Meta crowded out option label: labelBox=%+v opt=%+v", labelBox, opt1.Bounds)
		}
		if !h.HasText("128k") {
			t.Fatalf("short Meta was unexpectedly truncated: %v", h.Texts())
		}
		if opt1.Description != "200k context · extended reasoning · enterprise production tier" {
			t.Fatalf("accessible description lost full Meta: got %q", opt1.Description)
		}
	})
}

func TestPickerSearchComposition(t *testing.T) {
	for _, mode := range []string{"combo", "multi", "search"} {
		t.Run(mode, func(t *testing.T) {
			value := ui.NewSignal("")
			query := ui.NewSignal("")
			ids := ui.NewSignalFunc([]string(nil), slices.Equal)
			h := testkit.New(t, func() {
				o := picker.SelectOptions{Label: prop.Str("Choice"), Query: query}
				switch mode {
				case "combo":
					picker.Select(value, pickerChoices(), o)
				case "multi":
					picker.MultiSelect(ids, pickerChoices(), picker.MultiSelectOptions{SelectOptions: o})
				case "search":
					picker.SearchSelect(query, value, []picker.SearchOption{
						{ID: "c", Label: "Gamma"},
						{ID: "a", Label: "Alpha"},
					}, picker.SearchOptions{
						Label:    prop.Str("Choice"),
						OnSelect: func(id string) { value.Set(id) },
					})
				}
			}, testkit.WithSize(320, 400))

			pickerClickRole(t, h.Tester, ui.RoleComboBox, "Choice")
			h.Key(0, ui.KeyDown)
			h.Compose("Gam", 3)
			h.Key(0, ui.KeyEnter)
			if value.Peek() != "" || len(ids.Peek()) != 0 || query.Peek() != "" {
				t.Fatal("composition Enter reached the picker")
			}
			h.Type("Gam")
			if value.Peek() != "" || len(ids.Peek()) != 0 || query.Peek() != "Gam" || !h.HasText("Gamma") {
				t.Fatalf("IME confirmed or lost the draft: value=%q IDs=%v query=%q", value.Peek(), ids.Peek(), query.Peek())
			}
			h.Key(0, ui.KeyEnter)
			if mode == "multi" {
				if len(ids.Peek()) != 1 || ids.Peek()[0] != "c" {
					t.Fatalf("explicit Enter chose %v", ids.Peek())
				}
			} else if value.Peek() != "c" {
				t.Fatalf("explicit Enter chose %q", value.Peek())
			}
		})
	}
}

func TestPickerChangeSeesClearedDraft(t *testing.T) {
	for _, popup := range []bool{false, true} {
		t.Run(fmt.Sprintf("popup-%t", popup), func(t *testing.T) {
			value := ui.NewSignal("")
			query := ui.NewSignal("")
			observed := "<no change>"
			h := testkit.New(t, func() {
				picker.Select(value, pickerChoices(), picker.SelectOptions{
					Label:       prop.Str("Choice"),
					Query:       query,
					PopupSearch: popup,
					OnChange:    func() { observed = query.Peek() },
				})
			}, testkit.WithSize(320, 400))

			role := ui.RoleComboBox
			if popup {
				role = ui.RolePopUpButton
			}
			pickerClickRole(t, h.Tester, role, "Choice")
			h.Type("Gam")
			h.Key(0, ui.KeyEnter)
			if value.Peek() != "c" || observed != "" || query.Peek() != "" {
				t.Fatalf("callback observed unfinished confirmation: value=%q observed=%q query=%q", value.Peek(), observed, query.Peek())
			}
		})
	}
}

func TestPickerDraftRetirement(t *testing.T) {
	for _, popup := range []bool{false, true} {
		t.Run(fmt.Sprintf("popup-%t", popup), func(t *testing.T) {
			value := ui.NewSignal("")
			query := ui.NewSignal("")
			mounted := ui.NewSignal(true)
			h := testkit.New(t, func() {
				ui.Show(mounted, func() {
					picker.Select(value, pickerChoices(), picker.SelectOptions{
						Label:       prop.Str("Choice"),
						Query:       query,
						PopupSearch: popup,
					})
				})
			}, testkit.WithSize(320, 400))

			role := ui.RoleComboBox
			if popup {
				role = ui.RolePopUpButton
			}
			pickerClickRole(t, h.Tester, role, "Choice")
			h.Type("Gam")
			if query.Peek() != "Gam" || !h.HasText("Gamma") {
				t.Fatalf("draft not editing: query=%q", query.Peek())
			}
			mounted.Set(false)
			h.Frame()
			if query.Peek() != "" || value.Peek() != "" || h.HasText("Gamma") {
				t.Fatalf("retired draft or candidate survived: query=%q value=%q", query.Peek(), value.Peek())
			}
		})
	}
}

func TestPopupSearchMovingAnchorKeepsKeyboardHighlight(t *testing.T) {
	selected := ui.NewSignal("alpha")
	query := ui.NewSignal("")
	inset := ui.NewSignal(float32(12))
	choices := []picker.SelectOption{{ID: "alpha", Label: "Alpha"}, {ID: "beta", Label: "Beta"}}
	h := testkit.New(t, func() {
		ui.Column().
			Style(s.Dynamic(func() s.Attr {
				return s.Of(s.Size(s.Fill, s.Fill), s.Padding(12, inset.Get()))
			})).
			Children(func() {
				picker.Select(selected, choices, picker.SelectOptions{
					Label:       prop.Str("Model"),
					Query:       query,
					PopupSearch: true,
					PopupWidth:  200,
				})
			})
	}, testkit.WithSize(480, 320))

	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Model")
	h.Frame()
	alpha := h.MustAccessByRole(ui.RoleListItem, "Alpha")
	h.MoveTo(ui.Point{X: alpha.Bounds.X + alpha.Bounds.W/2, Y: alpha.Bounds.Y + alpha.Bounds.H/2})
	h.Key(0, ui.KeyDown)
	inset.Set(inset.Peek() + 8)
	h.Frame()
	h.Frame()
	moved := h.MustAccessByRole(ui.RoleListItem, "Alpha")
	if moved.Bounds.X == alpha.Bounds.X {
		t.Fatal("popup did not follow the moving anchor")
	}
	h.Key(0, ui.KeyEnter)
	if selected.Peek() != "beta" {
		t.Fatalf("moving the anchor displaced keyboard selection: got %q", selected.Peek())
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
			selected := ui.NewSignal("alpha")
			query := ui.NewSignal("")
			inset := ui.NewSignal(float32(12))
			choices := []picker.SelectOption{{ID: "alpha", Label: "Alpha"}, {ID: "beta", Label: "Beta"}}
			h := testkit.New(t, func() {
				ui.Column().
					Style(s.Dynamic(func() s.Attr {
						return s.Of(s.Size(s.Fill, s.Fill), s.Padding(12, inset.Get()))
					})).
					Children(func() {
						picker.Select(selected, choices, picker.SelectOptions{
							Label:       prop.Str("Model"),
							Query:       query,
							PopupSearch: true,
							PopupWidth:  200,
						})
					})
			}, testkit.WithSize(480, 320))

			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Model")
			h.Frame()
			alpha := h.MustAccessByRole(ui.RoleListItem, "Alpha")
			px := float32(100.1)
			if tc.outside {
				px = alpha.Bounds.X + alpha.Bounds.W + 20
			}
			h.MoveTo(ui.Point{X: px, Y: alpha.Bounds.Y + alpha.Bounds.H/2})
			h.Key(0, ui.KeyDown)
			inset.Set(inset.Peek() + tc.shift)
			h.Frame()
			h.Frame()
			h.Key(0, ui.KeyEnter)
			if selected.Peek() != "beta" {
				t.Fatalf("%s displaced keyboard selection: got %q, want beta", tc.name, selected.Peek())
			}
		})
	}
}

func TestPopupSearchNonEmptyQueryTabShiftTabEscapeAndClear(t *testing.T) {
	selected := ui.NewSignal("alpha")
	query := ui.NewSignal("")
	choices := []picker.SelectOption{
		{ID: "alpha", Label: "Alpha"},
		{ID: "beta", Label: "Beta"},
		{ID: "gamma", Label: "Gamma"},
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(8)).Children(func() {
			ui.Button("Before")
			picker.Select(selected, choices, picker.SelectOptions{
				Label:             prop.Str("Model"),
				Variant:           picker.SelectMinimal,
				Query:             query,
				PopupSearch:       true,
				SearchPlaceholder: prop.Str("Filter models"),
			})
			ui.Button("After")
		})
	}, testkit.WithSize(480, 320))
	h.SetLocale("en")

	openWithQuery := func(q string) {
		t.Helper()
		pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Model")
		h.Frame()
		h.Type(q)
		h.Frame()
		if query.Peek() != q {
			t.Fatalf("query = %q, want %q", query.Peek(), q)
		}
	}

	openWithQuery("be")
	h.Key(0, ui.KeyTab)
	h.Frame()
	if _, open := h.AccessByRole(ui.RoleList, "Model"); open {
		t.Fatal("Tab with non-empty query left PopupSearch open")
	}
	if !h.Focused("After") {
		t.Fatalf("Tab with non-empty query did not focus After")
	}

	openWithQuery("ga")
	h.Key(ui.Shift, ui.KeyTab)
	h.Frame()
	if _, open := h.AccessByRole(ui.RoleList, "Model"); open {
		t.Fatal("Shift+Tab with non-empty query left PopupSearch open")
	}
	if !h.Focused("Before") {
		t.Fatalf("Shift+Tab with non-empty query did not focus Before")
	}

	openWithQuery("al")
	h.Key(0, ui.KeyEscape)
	h.Frame()
	if _, open := h.AccessByRole(ui.RoleList, "Model"); open {
		t.Fatal("Escape with non-empty query left PopupSearch open")
	}
	trigger, ok := h.AccessByRole(ui.RolePopUpButton, "Model")
	if !ok || !trigger.Focused {
		t.Fatalf("Escape did not return focus to trigger: %+v", trigger)
	}

	openWithQuery("be")
	pickerClickRole(t, h.Tester, ui.RoleButton, "Clear selection")
	h.Frame()
	if query.Peek() != "" {
		t.Fatalf("clear button did not reset query: got %q", query.Peek())
	}
	if _, open := h.AccessByRole(ui.RoleList, "Model"); !open {
		t.Fatal("clear button closed PopupSearch")
	}
	h.Type("ga")
	h.Frame()
	if query.Peek() != "ga" {
		t.Fatalf("clear button lost search input keyboard focus: typing produced query=%q, want %q", query.Peek(), "ga")
	}
}

func TestSearchEscapeRespectsTopLayer(t *testing.T) {
	for _, mode := range []string{"popup", "inline"} {
		t.Run(mode, func(t *testing.T) {
			var scope hovercard.Scope
			value, query := ui.NewSignal(""), ui.NewSignal("")
			h := testkit.New(t, func() {
				ui.Row().Style(s.Padding(24), s.Gap(48)).Children(func() {
					if mode == "popup" {
						picker.Select(value, []picker.SelectOption{{ID: "a", Label: "Alpha"}}, picker.SelectOptions{Label: prop.Str("Model"), PopupSearch: true, Query: query, SearchPlaceholder: prop.Str("Find")})
					} else {
						picker.SearchSelect(query, value, []picker.SearchOption{{ID: "a", Label: "Alpha"}}, picker.SearchOptions{Label: prop.Str("Find"), OnSelect: value.Set})
					}
					hovercard.HoverCard(ui.Button("Info"), hovercard.Options{Scope: &scope}, func() { ui.Text("Hint") })
				})
			}, testkit.WithSize(800, 600), testkit.WithReduceMotion(true))
			if mode == "popup" {
				pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Model")
			} else if err := h.Click("Find"); err != nil {
				t.Fatal(err)
			}
			h.Type("Al")
			if !h.HasText("Alpha") {
				t.Fatal("missing results")
			}
			if err := h.Hover("Info"); err != nil {
				t.Fatal(err)
			}
			h.Advance(time.Second)
			if !scope.Open() {
				t.Fatal("missing hint")
			}
			h.KeyPress(0, ui.KeyEscape)
			if mode == "inline" {
				if h.HasText("Alpha") {
					t.Fatal("inline dropdown remained open")
				}
				h.KeyRelease(0, ui.KeyEscape)
				return
			}
			if scope.Open() || query.Peek() != "Al" || !h.HasText("Alpha") {
				t.Fatalf("hint open=%v query=%q", scope.Open(), query.Peek())
			}
			h.KeyRepeat(0, ui.KeyEscape)
			h.KeyRelease(0, ui.KeyEscape)
			if !h.HasText("Alpha") {
				t.Fatal("held Escape closed the picker")
			}
			h.Key(0, ui.KeyEscape)
			if h.HasText("Alpha") {
				t.Fatal("picker remained open")
			}
		})
	}
}

func TestSearchEscapeOwnership(t *testing.T) {
	for _, mode := range []string{"closed", "open", "hint", "popup"} {
		t.Run(mode, func(t *testing.T) {
			var scope hovercard.Scope
			calls := 0
			q, sel := ui.NewSignal(""), ui.NewSignal("")
			h := testkit.New(t, func() {
				ui.Row().Style(s.Padding(24), s.Gap(48)).OnKey(func(k ui.KeyEvent) bool {
					if k.Key == ui.KeyEscape {
						calls++
						return true
					}
					return false
				}).Children(func() {
					if mode == "popup" {
						picker.Select(sel, []picker.SelectOption{{ID: "a", Label: "Alpha"}}, picker.SelectOptions{Label: prop.Str("Model"), PopupSearch: true, Query: q, SearchPlaceholder: prop.Str("Find")})
						return
					}
					picker.SearchSelect(q, sel, []picker.SearchOption{{ID: "a", Label: "Alpha"}}, picker.SearchOptions{Label: prop.Str("Find"), OnSelect: sel.Set})
					hovercard.HoverCard(ui.Button("Info"), hovercard.Options{Scope: &scope}, func() { ui.Text("Hint") })
				})
			}, testkit.WithSize(800, 600), testkit.WithReduceMotion(true))
			if mode == "popup" {
				pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Model")
			} else {
				h.MustClick("Find")
			}
			h.Type("Al")
			if !h.HasText("Alpha") {
				t.Fatal("no candidates")
			}
			if mode == "hint" {
				if err := h.Hover("Info"); err != nil {
					t.Fatal(err)
				}
				h.Advance(time.Second)
				if !scope.Open() {
					t.Fatal("hint not open")
				}
			}
			if mode == "closed" {
				h.Key(0, ui.KeyEnter)
				if sel.Peek() != "a" || h.HasText("Alpha") {
					t.Fatal("not selected")
				}
				if !h.Focused("Find") {
					t.Fatal("editor lost focus")
				}
			}
			h.KeyPress(0, ui.KeyEscape)
			if mode != "closed" && (calls != 0 || h.HasText("Alpha")) {
				t.Fatal("host intercepted first Escape")
			}
			h.KeyRepeat(0, ui.KeyEscape)
			h.KeyRelease(0, ui.KeyEscape)
			if mode == "closed" {
				if calls != 2 {
					t.Fatalf("closed picker forwarded %d events", calls)
				}
				return
			}
			if calls != 0 || h.HasText("Alpha") {
				t.Fatalf("host=%d hint=%t dropdown=%t", calls, scope.Open(), h.HasText("Alpha"))
			}
			h.Key(0, ui.KeyEscape)
			if calls != 1 {
				t.Fatal("new press did not reach host")
			}
		})
	}
}

func TestOpeningPopupSearchDoesNotConfirmFirstResult(t *testing.T) {
	value := ui.NewSignal("")
	h := testkit.New(t, func() {
		picker.Select(value, []picker.SelectOption{{ID: "a", Label: "Alpha"}}, picker.SelectOptions{
			Label: prop.Str("Choice"), Query: ui.NewSignal(""),
			PopupSearch: true, SearchPlaceholder: prop.Str("Filter"),
		})
	})
	h.Key(0, ui.KeyTab)
	h.KeyPress(0, ui.KeyEnter)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	if !h.Focused("Filter") || value.Peek() != "" {
		t.Fatalf("opening confirmed %q", value.Peek())
	}
	h.Key(0, ui.KeyEnter)
	if value.Peek() != "a" {
		t.Fatal("fresh Enter did not confirm")
	}
}

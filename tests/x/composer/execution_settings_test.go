package composer_test

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestExecutionPanelEscapeHierarchyAndCustomRenderLevelEditor(t *testing.T) {
	execState := &composer.ExecutionState{}
	models := sampleExecutionModels()
	perms := sampleExecutionPermissions()
	modelID := "row-5.4"
	customBudget := ui.NewSignal("")

	tt := newComposerTester(t, 820, 560, true, func() {
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.End)).Children(func() {

			composer.ExecutionPicker(execState, composer.ExecutionOptions{
				Models:        modelsVal(models),
				ModelID:       func() string { return modelID },
				Effort:        prop.Str("high"),
				OnModelChange: func(id string) { modelID = id },
				Permissions:   permsVal(perms),
				PermissionID:  prop.Str("ask"),
				RenderLevel: func(_ ui.Reader[*composer.ExecutionLevelContext]) {
					ui.TextInputBase(customBudget).Style(style.Height(28)).Label("Custom budget")
				},
			})
		})
	})

	trig, ok := tt.AccessByRole(ui.RoleButton, "Row-5.4 · High · Ask before edits")
	if !ok {
		t.Fatal("missing execution picker trigger")
	}
	tt.ClickAt(ui.Point{X: trig.Bounds.X + trig.Bounds.W/2, Y: trig.Bounds.Y + trig.Bounds.H/2})
	tt.Frame()

	// Typing '/' from initial panel focus expands search.
	tt.Type("/")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Clear selection"); !ok {
		t.Fatalf("expected '/' from initial focus to expand search")
	}

	// Move focus away from the search input onto a permission tile while search is expanded.
	permTile, ok := tt.AccessByRole(ui.RoleRadio, "Read-only")
	if !ok {
		t.Fatal("missing Read-only permission tile")
	}
	tt.ClickAt(ui.Point{X: permTile.Bounds.X + permTile.Bounds.W/2, Y: permTile.Bounds.Y + permTile.Bounds.H/2})
	tt.Frame()

	// First Escape must collapse search (NOT close the popup).
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !execState.Open {
		t.Fatalf("first Escape with expanded search and permission focus should keep popup open")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Search models…"); !ok {
		t.Fatalf("first Escape should collapse search back to icon trigger")
	}

	// Typing into custom RenderLevel textbox must NOT open search or steal focus.
	budgetInput, ok := tt.AccessByRole(ui.RoleTextField, "Custom budget")
	if !ok {
		t.Fatal("missing custom RenderLevel textbox")
	}
	tt.ClickAt(ui.Point{X: budgetInput.Bounds.X + budgetInput.Bounds.W/2, Y: budgetInput.Bounds.Y + budgetInput.Bounds.H/2})
	tt.Frame()
	tt.Type("42")
	tt.Frame()
	if customBudget.Peek() != "42" {
		t.Fatalf("expected custom RenderLevel textbox to receive '42', got %q", customBudget.Peek())
	}
	if execState.Query != "" {
		t.Fatalf("typing into custom RenderLevel textbox leaked into search Query=%q", execState.Query)
	}

	// Next Escape with search collapsed closes the popup.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if execState.Open {
		t.Fatalf("Escape with collapsed search should close popup")
	}

	// Verify inline ExecutionPanel also collapses expanded search on Escape
	// when focus is outside the search box (e.g. on a permission tile).
	inlineState := &composer.ExecutionState{Query: "row"}
	inlineTT := newComposerTester(t, 640, 420, true, func() {
		composer.ExecutionPanel(inlineState, composer.ExecutionOptions{
			Models:       modelsVal(models),
			ModelID:      prop.Str("row-5.4"),
			Effort:       prop.Str("high"),
			Permissions:  permsVal(perms),
			PermissionID: prop.Str("ask"),
		}, 560)
	})
	inlinePerm, ok := inlineTT.AccessByRole(ui.RoleRadio, "Read-only")
	if !ok {
		t.Fatal("missing inline Read-only tile")
	}
	inlineTT.ClickAt(ui.Point{X: inlinePerm.Bounds.X + inlinePerm.Bounds.W/2, Y: inlinePerm.Bounds.Y + inlinePerm.Bounds.H/2})
	inlineTT.Frame()
	inlineTT.Key(0, ui.KeyEscape)
	inlineTT.Frame()
	if inlineState.Query != "" {
		t.Fatalf("expected inline panel Escape to clear search query, got %q", inlineState.Query)
	}
	if _, ok := inlineTT.AccessByRole(ui.RoleButton, "Search models…"); !ok {
		t.Fatalf("expected inline panel Escape to collapse search back to icon trigger")
	}
}

func TestExecutionPanelKeyboardHighlightScrollIntoViewAndWrapping(t *testing.T) {
	execState := &composer.ExecutionState{}
	models := make([]composer.ExecutionModel, 0, 14)
	for i := 0; i < 14; i++ {
		id := fmt.Sprintf("m-%02d", i)
		models = append(models, composer.ExecutionModel{
			ID:       id,
			Label:    fmt.Sprintf("Model %02d", i),
			Disabled: i == 1,
		})
	}
	selected := "m-00"

	tt := newComposerTester(t, 640, 420, true, func() {
		composer.ExecutionPanel(execState, composer.ExecutionOptions{
			Models:        modelsVal(models),
			ModelID:       func() string { return selected },
			OnModelChange: func(id string) { selected = id },
		}, 560)
	})

	// Expand search so the search input owns focus and receives ArrowDown/ArrowUp/Enter.
	searchBtn, ok := tt.AccessByRole(ui.RoleButton, "Search models…")
	if !ok {
		t.Fatal("missing search trigger")
	}
	tt.ClickAt(ui.Point{X: searchBtn.Bounds.X + searchBtn.Bounds.W/2, Y: searchBtn.Bounds.Y + searchBtn.Bounds.H/2})
	tt.Frame()

	listBox, ok := tt.AccessByRole(ui.RoleList, "Model")
	if !ok {
		t.Fatal("missing model listbox")
	}

	// First ArrowDown from m-00 must skip disabled m-01 and land on m-02.
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if selected != "m-02" {
		t.Fatalf("expected ArrowDown to skip disabled m-01 and select m-02, got %q", selected)
	}

	// Step down to the last row (m-13) and verify it scrolls into the listbox viewport.
	for i := 0; i < 11; i++ {
		tt.Key(0, ui.KeyDown)
		tt.Frame()
	}
	lastOpt, ok := tt.AccessByRole(ui.RoleListItem, "Model 13")
	if !ok {
		t.Fatal("missing Model 13 option")
	}
	if lastOpt.Bounds.Y+lastOpt.Bounds.H > listBox.Bounds.Y+listBox.Bounds.H+2 {
		t.Fatalf("expected Model 13 (%+v) to scroll into listbox viewport (%+v)", lastOpt.Bounds, listBox.Bounds)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if selected != "m-13" {
		t.Fatalf("expected Enter on revealed last row to select m-13, got %q", selected)
	}

	// One more ArrowDown wraps back to m-00.
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if selected != "m-00" {
		t.Fatalf("expected ArrowDown at end to wrap to m-00, got %q", selected)
	}
}

func TestExecutionPanelKeyboardFavoriteActivationAndDuplicateSourceCue(t *testing.T) {
	execState := &composer.ExecutionState{Query: "sample"}
	providers := []composer.ExecutionProvider{
		{ID: "groupset", Label: "GroupSet"},
		{ID: "sample-pro", Label: "Sample Pro (Personal)", Badge: "GP"},
	}
	models := []composer.ExecutionModel{
		{ID: "groupset/sample-flash", Label: "Sample 3.8 Flash", ProviderID: "groupset", Provider: "GroupSet", Meta: "1M"},
		{ID: "gp/sample-flash", Label: "Sample 3.8 Flash", ProviderID: "sample-pro", Provider: "Sample Pro (Personal)", Meta: "1M"},
	}
	modelID := "groupset/sample-flash"
	toggledID := ""

	tt := newComposerTester(t, 640, 420, true, func() {
		composer.ExecutionPanel(execState, composer.ExecutionOptions{
			Providers:     providersVal(providers),
			ProviderID:    prop.Str("groupset"),
			Models:        modelsVal(models),
			ModelID:       func() string { return modelID },
			OnModelChange: func(id string) { modelID = id },
			OnToggleFavorite: func(id string) {
				toggledID = id
				for i := range models {
					if models[i].ID == id {
						models[i].Favorite = !models[i].Favorite
					}
				}
			},
		}, 600)
	})

	// Tab onto the first Sample 3.8 Flash row: source cue remains visible alongside the star
	// and accessible description preserves full "GroupSet · 1M".
	reachedStar := false
	for i := 0; i < 14; i++ {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, "Favorite Sample 3.8 Flash"); ok {
			if !tt.HasText("GroupSet") {
				t.Fatalf("expected duplicate provider source cue GroupSet to stay visible alongside star")
			}
			opt, ok := tt.AccessByRole(ui.RoleListItem, "Sample 3.8 Flash")
			if !ok || opt.Description != "GroupSet · 1M" {
				t.Fatalf("expected option accessible description %q, got ok=%v desc=%q", "GroupSet · 1M", ok, opt.Description)
			}
			// Next Tab focuses the star button itself; Enter toggles favorite via keyboard.
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			reachedStar = true
			break
		}
	}
	if !reachedStar {
		t.Fatalf("expected keyboard Tab to reach row and expose Favorite Sample 3.8 Flash button")
	}
	if toggledID != "groupset/sample-flash" || !models[0].Favorite {
		t.Fatalf("expected keyboard activation on star button to favorite groupset/sample-flash, got toggled=%q fav=%v", toggledID, models[0].Favorite)
	}
}

func TestExecutionPanelSpeedTogglesWithoutEnabledStandard(t *testing.T) {
	execState := &composer.ExecutionState{}
	models := []composer.ExecutionModel{
		{
			ID:           "boost-only",
			Label:        "Boost Only",
			DefaultSpeed: "standard",
			SupportedSpeeds: []composer.ExecutionSpeedMode{
				{ID: "standard", Label: "Standard", Speed: slider.ReasoningSpeedStandard, Disabled: true},
				{ID: "fast", Label: "Fast", Speed: slider.ReasoningSpeedFast},
				{ID: "ultrafast", Label: "Ultrafast", Speed: slider.ReasoningSpeedUltrafast},
			},
			SupportedEfforts: []slider.ReasoningLevel{
				{ID: "low", Label: "Low"},
				{ID: "high", Label: "High"},
			},
		},
	}
	speed := ""
	emitted := []string{}

	tt := newComposerTester(t, 640, 420, true, func() {
		composer.ExecutionPanel(execState, composer.ExecutionOptions{
			Models:        modelsVal(models),
			ModelID:       prop.Str("boost-only"),
			Effort:        prop.Str("high"),
			Speed:         func() string { return speed },
			OnSpeedChange: func(id string) { speed = id; emitted = append(emitted, id) },
		}, 560)
	})

	// Fallback must skip disabled Standard and resolve Fast as active.
	fastBtn, ok := tt.AccessByRole(ui.RoleSwitch, "Fast")
	if !ok {
		t.Fatal("missing Fast toggle")
	}
	// Clicking already-active Fast when Standard is disabled must NOT emit "" or "standard".
	tt.ClickAt(ui.Point{X: fastBtn.Bounds.X + fastBtn.Bounds.W/2, Y: fastBtn.Bounds.Y + fastBtn.Bounds.H/2})
	tt.Frame()
	if len(emitted) != 0 {
		t.Fatalf("clicking active Fast without enabled Standard should not emit invalid speed, got %v", emitted)
	}

	// Switching to enabled Ultrafast still works cleanly.
	ultraBtn, ok := tt.AccessByRole(ui.RoleSwitch, "Ultrafast")
	if !ok {
		t.Fatal("missing Ultrafast toggle")
	}
	tt.ClickAt(ui.Point{X: ultraBtn.Bounds.X + ultraBtn.Bounds.W/2, Y: ultraBtn.Bounds.Y + ultraBtn.Bounds.H/2})
	tt.Frame()
	if speed != "ultrafast" {
		t.Fatalf("expected switching to Ultrafast to emit ultrafast, got %q", speed)
	}
}

func TestExecutionPanelDefaultWidthAdaptsInsideNarrowParent(t *testing.T) {
	execState := &composer.ExecutionState{}
	providers := []composer.ExecutionProvider{
		{ID: "group", Label: "Group"},
		{ID: "second", Label: "Second"},
	}
	models := []composer.ExecutionModel{
		{ID: "row-sol", Label: "Row-6.2 Sol", ProviderID: "group", Meta: "1M"},
		{ID: "second-full", Label: "Second Full", ProviderID: "second", Meta: "1M"},
	}

	tt := newComposerTester(t, 800, 640, true, func() {
		ui.Column().Style(style.Width(340)).Children(func() {

			composer.ExecutionPanel(execState, composer.ExecutionOptions{
				Providers:  providersVal(providers),
				ProviderID: prop.Str("group"),
				Models:     modelsVal(models),
				ModelID:    prop.Str("row-sol"),
			}, 0)
		})
	})
	tt.Frame()

	// In narrow stacked mode, provider buttons sit side-by-side horizontally (same Y, increasing X)
	// rather than stacked vertically in a 44-DIP left rail.
	groupBtn, ok := tt.AccessByRole(ui.RoleButton, "Group")
	if !ok {
		t.Fatal("missing Group provider button")
	}
	secondBtn, ok := tt.AccessByRole(ui.RoleButton, "Second")
	if !ok {
		t.Fatal("missing Second provider button")
	}
	if secondBtn.Bounds.X <= groupBtn.Bounds.X {
		t.Fatalf("expected default-width ExecutionPanel inside 340-DIP parent to switch to horizontal narrow provider bar: group=%+v second=%+v", groupBtn.Bounds, secondBtn.Bounds)
	}
}

func TestExecutionModelArrowsFromFocusedOption(t *testing.T) {
	state := &composer.ExecutionState{}
	selected := "first"
	tt := newComposerTester(t, 640, 420, true, func() {
		composer.ExecutionPanel(state, composer.ExecutionOptions{
			Models: modelsVal([]composer.ExecutionModel{
				{ID: "first", Label: "First model"},
				{ID: "second", Label: "Second model"},
			}),
			ModelID:       func() string { return selected },
			OnModelChange: func(id string) { selected = id },
		}, 560)
	})
	click(t, tt, "First model")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if selected != "second" {
		t.Fatalf("Down then Enter selected %q", selected)
	}
}

func TestExecutionProviderArrowsMoveButtonFocus(t *testing.T) {
	for _, width := range []float32{360, 640} {
		state := &composer.ExecutionState{}
		provider := "first"
		tt := newComposerTester(t, int(width), 480, true, func() {
			composer.ExecutionPanel(state, composer.ExecutionOptions{
				Providers:        providersVal([]composer.ExecutionProvider{{ID: "first", Label: "First provider"}, {ID: "second", Label: "Second provider"}}),
				Models:           modelsVal([]composer.ExecutionModel{{ID: "a", Label: "Alpha", ProviderID: "first"}, {ID: "b", Label: "Beta", ProviderID: "second"}}),
				ProviderID:       func() string { return provider },
				OnProviderChange: func(id string) { provider = id },
			}, width)
		})
		click(t, tt, "First provider")
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("Second provider") || provider != "first" {
			t.Fatalf("width %v: Tab should focus the second provider while the first stays selected", width)
		}
		dir := ui.KeyDown
		if width == 360 {
			dir = ui.KeyRight
		}
		tt.Key(0, dir)
		tt.Key(0, ui.KeyEnter)
		if provider != "first" || !tt.Focused("First provider") {
			t.Fatalf("width %v focused %v selected %q", width, tt.Focused("First provider"), provider)
		}
	}
}

func TestExecutionPanelSwitchesBasicCapsuleAndAutoModels(t *testing.T) {
	groupEfforts := []slider.ReasoningLevel{
		{ID: "low", Label: "Low", ShortLabel: "low"},
		{ID: "medium", Label: "Medium", ShortLabel: "med"},
		{ID: "high", Label: "High", ShortLabel: "high"},
		{ID: "ultra", Label: "Ultra", ShortLabel: "ultra", Ultra: true},
	}
	genericEfforts := []slider.ReasoningLevel{
		{ID: "low", Label: "Low", ShortLabel: "low"},
		{ID: "medium", Label: "Medium", ShortLabel: "med"},
		{ID: "high", Label: "High", ShortLabel: "high"},
		{ID: "max", Label: "Max", ShortLabel: "max"},
	}
	models := []composer.ExecutionModel{
		{
			ID:               "second-full",
			Label:            "Second Full",
			Provider:         "ProviderB",
			Icon:             icons.Compass(),
			SupportedEfforts: genericEfforts,
			DefaultEffort:    "high",
		},
		{
			ID:               "row-group",
			Label:            "Row Group",
			Provider:         "Team01",
			Icon:             icons.Layers(),
			SupportedEfforts: groupEfforts,
			DefaultEffort:    "high",
		},
		{
			ID:       "small-fast",
			Label:    "Small Auto",
			Provider: "ProviderB",
			Icon:     icons.Compass(),
		},
	}

	perms := sampleExecutionPermissions()
	permID := "ask"
	var state composer.ExecutionState
	modelID := "second-full"
	effort := "high"
	currentEffort := ui.NewSignal(effort)
	rev := ui.NewSignal(0)
	tt := newComposerTester(t, 820, 560, true, func() {
		withReducedMotion(func() {
			frameModels := slices.Clone(models)
			frameModels[1].RenderLevel = composer.ReasoningLevelRenderer()
			composer.ExecutionPanel(&state, composer.ExecutionOptions{
				Models:             modelsVal(frameModels),
				ModelID:            func() string { rev.Get(); return modelID },
				OnModelChange:      func(id string) { modelID = id; rev.Set(rev.Peek() + 1); effort = "high"; currentEffort.Set(effort) },
				Effort:             currentEffort.Get,
				OnEffortChange:     func(id string) { effort = id; currentEffort.Set(id) },
				Permissions:        permsVal(perms),
				PermissionID:       func() string { rev.Get(); return permID },
				OnPermissionChange: func(id string) { permID = id; rev.Set(rev.Peek() + 1) },
			}, 0)
		})
	})

	measureTrackChroma := func(track ui.Rect) int {
		img := tt.Image()
		if img == nil {
			t.Fatal("expected non-nil screenshot")
		}
		var maxChroma int
		for y := int(track.Y) + 4; y < int(track.Y+track.H)-4; y++ {
			for x := int(track.X) + 4; x < int(track.X+track.W)-4; x++ {
				rgba := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
				hi := max(int(rgba.R), max(int(rgba.G), int(rgba.B)))
				lo := min(int(rgba.R), min(int(rgba.G), int(rgba.B)))
				if hi-lo > maxChroma {
					maxChroma = hi - lo
				}
			}
		}
		return maxChroma
	}

	permY := func() float32 {
		r, ok := tt.AccessByRole(ui.RoleRadio, "Read-only")
		if !ok {
			t.Fatal("missing Read-only permission control")
		}
		return r.Bounds.Y
	}

	// 1. Generic model defaults to neutral BasicReasoningSlider (low chroma) and supports captured drag.
	basicTrack := executionReasoningTrack(t, tt)
	basePermY := permY()
	if basicTrack.H != slider.ReasoningBarControlHeight {
		t.Fatalf("BasicReasoningSlider track height = %.1f, want %.1f", basicTrack.H, slider.ReasoningBarControlHeight)
	}
	if chroma := measureTrackChroma(basicTrack); chroma > 36 {
		t.Fatalf("generic model fallback should render neutral BasicReasoningSlider, got chroma=%d", chroma)
	}
	tt.Press(ui.Point{X: basicTrack.X + 10, Y: basicTrack.Y + basicTrack.H/2}, 0)
	tt.Frame()
	tt.MoveTo(ui.Point{X: basicTrack.X + basicTrack.W - 10, Y: basicTrack.Y - 10})
	tt.Frame()
	if effort != "max" {
		t.Fatalf("generic model captured drag: effort=%q want max", effort)
	}
	tt.Release(ui.Point{X: basicTrack.X + basicTrack.W - 10, Y: basicTrack.Y - 10})
	tt.Frame()

	// 2. Switching to Group model renders blue Group capsule (high chroma) and supports captured drag.
	if err := tt.Click("Row Group"); err != nil {
		t.Fatalf("switch to Row Group: %v", err)
	}
	tt.Frame()
	groupTrack := executionReasoningTrack(t, tt)
	if groupTrack.Y != basicTrack.Y || groupTrack.H != basicTrack.H {
		t.Fatalf("Group vs Basic track vertical mismatch: group=(y=%.1f,h=%.1f) basic=(y=%.1f,h=%.1f)", groupTrack.Y, groupTrack.H, basicTrack.Y, basicTrack.H)
	}
	if gotPermY := permY(); gotPermY != basePermY {
		t.Fatalf("switching Basic->Group shifted permissions Y: got %.1f want %.1f", gotPermY, basePermY)
	}
	if chroma := measureTrackChroma(groupTrack); chroma < 100 {
		t.Fatalf("Group model with ReasoningLevelRenderer should render vivid blue/violet capsule, got chroma=%d", chroma)
	}
	tt.Press(ui.Point{X: groupTrack.X + groupTrack.W - 16, Y: groupTrack.Y + groupTrack.H/2}, 0)
	tt.Frame()
	tt.MoveTo(ui.Point{X: groupTrack.X + 16, Y: groupTrack.Y - 10})
	tt.Frame()
	if effort != "low" {
		t.Fatalf("Group model captured drag: effort=%q want low", effort)
	}
	tt.Release(ui.Point{X: groupTrack.X + 16, Y: groupTrack.Y - 10})
	tt.Frame()

	// 3. Switching to a model with no SupportedEfforts removes the slider and shows automatic reasoning card.
	if err := tt.Click("Small Auto"); err != nil {
		t.Fatalf("switch to Small Auto: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleSlider, "Reasoning effort"); ok {
		t.Fatalf("no-effort model should not render a reasoning slider")
	}
	if gotPermY := permY(); gotPermY != basePermY {
		t.Fatalf("switching to auto-reasoning shifted permissions Y: got %.1f want %.1f", gotPermY, basePermY)
	}

	// 4. Switching back to generic model restores neutral BasicReasoningSlider cleanly.
	if err := tt.Click("Second Full"); err != nil {
		t.Fatalf("switch back to Second Full: %v", err)
	}
	tt.Frame()
	restoredTrack := executionReasoningTrack(t, tt)
	if chroma := measureTrackChroma(restoredTrack); chroma > 36 {
		t.Fatalf("returning to generic model should restore neutral BasicReasoningSlider, got chroma=%d", chroma)
	}
}

func TestExecutionPanelUnifiedReasoningHeightAcrossAllRenderersWideAndNarrow(t *testing.T) {
	efforts := []slider.ReasoningLevel{
		{ID: "low", Label: "Low", ShortLabel: "low"},
		{ID: "medium", Label: "Medium", ShortLabel: "med"},
		{ID: "high", Label: "High", ShortLabel: "high"},
		{ID: "max", Label: "Max", ShortLabel: "max"},
	}
	perms := sampleExecutionPermissions()
	for _, width := range []float32{560, 340} {
		t.Run(fmt.Sprintf("width=%.0f", width), func(t *testing.T) {
			execState := &composer.ExecutionState{}
			modelID := "basic"
			effort := "high"
			permID := "ask"

			rev := ui.NewSignal(0)
			tt := newComposerTester(t, int(width)+80, 620, true, func() {
				withReducedMotion(func() {
					models := []composer.ExecutionModel{
						{ID: "basic", Label: "Basic Model", SupportedEfforts: efforts, DefaultEffort: "high"},
						{ID: "group", Label: "Group Model", SupportedEfforts: efforts, DefaultEffort: "high", SupportsFast: true, RenderLevel: composer.ReasoningLevelRenderer()},
						{ID: "auto", Label: "Auto Model"},
						{
							ID:               "custom24",
							Label:            "Custom 24 Model",
							SupportedEfforts: efforts,
							DefaultEffort:    "high",
							RenderLevel: func(ctx ui.Reader[*composer.ExecutionLevelContext]) {
								ui.ButtonBase().Style(style.Width(120), style.Height(24)).Label("Custom 24px").OnClick(func() {
									ctx.Peek().OnSelect("max")
								})
							},
						},
					}

					composer.ExecutionPanel(execState, composer.ExecutionOptions{
						Models:        modelsVal(models),
						ModelID:       func() string { rev.Get(); return modelID },
						OnModelChange: func(id string) { modelID = id; rev.Set(rev.Peek() + 1) },
						Effort:        func() string { rev.Get(); return effort },
						OnEffortChange: func(id string) {
							effort = id
							rev.Set(rev.Peek() + 1)
						},
						Permissions:  permsVal(perms),
						PermissionID: func() string { rev.Get(); return permID },
					}, width)
				})
			})

			permY := func(label string) float32 {
				r, ok := tt.AccessByRole(ui.RoleRadio, "Read-only")
				if !ok {
					t.Fatalf("%s: missing Read-only permission tile", label)
				}
				return r.Bounds.Y
			}

			baseY := permY("basic")
			for _, id := range []string{"group", "auto", "custom24", "basic"} {
				modelID = id
				rev.Set(rev.Peek() + 1)
				tt.Frame()
				if got := permY(id); got != baseY {
					t.Fatalf("width=%.0f model=%q shifted permissions Y: got %.1f want %.1f", width, id, got, baseY)
				}
			}
		})
	}
}

func TestExecutionPickerRetiresSearchWithItsMountedOwner(t *testing.T) {
	for _, mode := range []string{"empty catalog", "replace state", "unmount", "disabled", "disabled ancestor", "hidden route", "window hidden"} {
		t.Run(mode, func(t *testing.T) {
			var first, second composer.ExecutionState
			owner := &first
			models := sampleExecutionModels()
			unavailable := ui.NewSignal(false)
			tt := newComposerTester(t, 820, 560, false, func() {
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Justify(style.End)).
					Disabled(func() bool { return unavailable.Get() && mode == "disabled ancestor" }).
					Hidden(func() bool { return unavailable.Get() && mode == "hidden route" }).Children(func() {
					ui.Show(func() bool { return !unavailable.Get() || mode != "unmount" }, func() {
						ui.DynamicOn(func() *composer.ExecutionState { unavailable.Get(); return owner }, func(st *composer.ExecutionState) {
							composer.ExecutionPicker(st, composer.ExecutionOptions{
								Models: func() []composer.ExecutionModel {
									if unavailable.Get() && mode == "empty catalog" {
										return nil
									}
									return models
								},
								ModelID: prop.Str("row-5.4"),
							}).Disabled(func() bool { return unavailable.Get() && mode == "disabled" })
						})
					})
				})
			})
			click(t, tt, "Row-5.4")
			tt.Type("second")
			if !first.Open || first.Query != "second" {
				t.Fatalf("expected an open picker with an active query, open=%v query=%q", first.Open, first.Query)
			}

			if mode == "replace state" {
				owner = &second
			}
			unavailable.Set(true)
			if mode == "window hidden" {
				tt.SetWindowHidden(true)
			}
			tt.Frame()
			if first.Open || first.Query != "" {
				t.Fatalf("unavailable execution state retained open=%v query=%q", first.Open, first.Query)
			}

			owner = &first
			unavailable.Set(false)
			if mode == "window hidden" {
				tt.SetWindowHidden(false)
			}
			tt.SettleFrames(2)
			if first.Open {
				t.Fatal("execution picker unexpectedly reopened")
			}
			click(t, tt, "Row-5.4")
			if !first.Open || first.Query != "" {
				t.Fatalf("expected a fresh opening, open=%v query=%q", first.Open, first.Query)
			}
		})
	}
}

func TestExecutionPanelInvalidWidthUsesDefault(t *testing.T) {
	width := float32(0)
	var state composer.ExecutionState
	var panel ui.Rect
	w := ui.NewSignal(width)
	tt := newComposerTester(t, 820, 560, false, func() {
		ui.DynamicOn(w.Get, func(width float32) {
			e := composer.ExecutionPanel(&state, composer.ExecutionOptions{
				Models: modelsVal(sampleExecutionModels()), ModelID: prop.Str("row-5.4"),
			}, width)
			ui.Watch(e.Size().Get, func(_, _ ui.Size) { panel = e.Bounds() })
		})
	})
	tt.Frame()
	want := panel
	if want.W <= 0 || want.H <= 0 {
		t.Fatalf("default panel has unusable bounds %v", want)
	}
	for _, width = range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1)), -5, 0} {
		w.Set(width)
		tt.Frame()
		tt.Frame()
		if panel != want {
			t.Errorf("width %v produced bounds %v, want %v", width, panel, want)
		}
	}
}

func TestExecutionPickerBlocksReleaseAfterLateAncestorDisable(t *testing.T) {
	var state composer.ExecutionState
	disabled, changes := ui.NewSignal(false), 0
	tt := newComposerTester(t, 820, 560, false, func() {
		parent := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Justify(style.End))
		parent.Children(func() {
			withReducedMotion(func() {
				composer.ExecutionPicker(&state, composer.ExecutionOptions{
					Models: modelsVal(sampleExecutionModels()), ModelID: prop.Str("row-5.4"),
					Permissions:        permsVal(sampleExecutionPermissions()),
					OnPermissionChange: func(string) { changes++ },
				})
			})
		})
		parent.Disabled(disabled)
	})
	click(t, tt, "Row-5.4")
	tile, ok := tt.AccessByRole(ui.RoleRadio, "Read-only")
	if !state.Open || !ok {
		t.Fatal("execution picker did not expose the Read-only permission")
	}
	r := tile.Bounds
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	disabled.Set(true)
	tt.Release(ui.Point{X: x, Y: y})
	tt.Frame()
	if changes != 0 || state.Open {
		t.Fatalf("disabled execution picker left permission changes=%d, open=%t", changes, state.Open)
	}
}

func TestExecutionPickerChevronBrightensOnHoverAndFocus(t *testing.T) {
	var state composer.ExecutionState
	tt := newComposerTester(t, 420, 160, true, func() {
		ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(24), style.Align(style.Center)).Children(func() {
			withReducedMotion(func() {
				composer.ExecutionPicker(&state, composer.ExecutionOptions{
					Models:  modelsVal(sampleExecutionModels()),
					ModelID: prop.Str("row-5.4"),
				})
			})
		})
	})
	tt.Frame()

	btn, ok := tt.AccessByRole(ui.RoleButton, "Row-5.4")
	if !ok {
		t.Fatal("missing execution picker trigger button")
	}
	r := btn.Bounds

	// Sample peak luminance inside the trailing chevron icon area (rightmost 18 DIP of the capsule).
	chevronPeakLuma := func() int {
		img := tt.Image()
		x0 := int(r.X + r.W - 20)
		x1 := int(r.X + r.W - 6)
		y0 := int(r.Y + 6)
		y1 := int(r.Y + r.H - 6)
		peak := 0
		for y := y0; y <= y1; y++ {
			for x := x0; x <= x1; x++ {
				px := img.RGBAAt(x, y)
				luma := int(px.R) + int(px.G) + int(px.B)
				if luma > peak {
					peak = luma
				}
			}
		}
		return peak
	}

	// Move pointer well away for resting state.
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	restPeak := chevronPeakLuma()

	// Hover trigger -> closed chevron must brighten from Text.Muted to Text.Secondary.
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Frame()
	hoverPeak := chevronPeakLuma()
	if hoverPeak <= restPeak+20 {
		t.Fatalf("closed chevron did not brighten on hover: rest=%d hover=%d", restPeak, hoverPeak)
	}

	// Move pointer away and focus trigger via Tab -> closed chevron must also brighten on focus.
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	focusPeak := chevronPeakLuma()
	if focusPeak <= restPeak+20 {
		t.Fatalf("closed chevron did not brighten on focus: rest=%d focus=%d", restPeak, focusPeak)
	}
}

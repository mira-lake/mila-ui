package composer_test

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func sampleExecutionModels() []composer.ExecutionModel {
	rowEfforts := []slider.ReasoningLevel{
		{ID: "low", Label: "Low"},
		{ID: "medium", Label: "Medium"},
		{ID: "high", Label: "High"},
		{ID: "xhigh", Label: "Extra High", ShortLabel: "Max", Ultra: true},
	}
	secondEfforts := []slider.ReasoningLevel{
		{ID: "low", Label: "Low"},
		{ID: "medium", Label: "Medium"},
		{ID: "high", Label: "High"},
		{ID: "max", Label: "Max", Ultra: true},
	}
	return []composer.ExecutionModel{
		{
			ID:               "row-5.4",
			Label:            "Row-5.4",
			ShortLabel:       "Row-5.4",
			Provider:         "Team01",
			Meta:             "1M ctx",
			Icon:             icons.Layers(),
			SupportedEfforts: rowEfforts,
			DefaultEffort:    "high",
			SupportsFast:     true,
		},
		{
			ID:               "second-full-4-6",
			Label:            "Second Full 4.6",
			ShortLabel:       "Full 4.6",
			Provider:         "ProviderB",
			Meta:             "200k ctx",
			Icon:             icons.Compass(),
			SupportedEfforts: secondEfforts,
			DefaultEffort:    "high",
			SupportsFast:     true,
		},
		{
			ID:           "sample-2.5-flash",
			Label:        "Sample 2.5 Flash",
			ShortLabel:   "Sample Flash",
			Provider:     "Team03",
			Meta:         "Auto reasoning",
			Icon:         icons.Cloud(),
			SupportsFast: false,
		},
	}
}

func sampleExecutionPermissions() []composer.ExecutionPermission {
	return []composer.ExecutionPermission{
		{
			ID:          "readonly",
			Label:       "Read-only",
			ShortLabel:  "Read-only",
			Description: "Inspect files without edits",
			Icon:        icons.Eye(),
			Tone:        composer.PermissionToneMuted,
		},
		{
			ID:          "ask",
			Label:       "Ask before edits",
			ShortLabel:  "Ask",
			Description: "Confirm writes & commands",
			Icon:        icons.Shield(),
			Tone:        composer.PermissionToneDefault,
		},
		{
			ID:          "full",
			Label:       "Full access",
			ShortLabel:  "Full",
			Description: "Run tools without prompts",
			Icon:        icons.ShieldAlert(),
			Tone:        composer.PermissionToneWarning,
		},
	}
}

func TestExecutionReasoningSliderDrag(t *testing.T) {
	for _, placement := range []string{"panel", "popover"} {
		t.Run(placement, func(t *testing.T) {
			var state composer.ExecutionState
			models := sampleExecutionModels()
			effort := "low"
			selection := ui.NewSignal(effort)
			var changes []string
			tt := newComposerTester(t, 820, 560, false, func() {
				withReducedMotion(func() {
					options := composer.ExecutionOptions{
						Models: modelsVal(models), ModelID: prop.Str(models[0].ID), Effort: selection.Get,
						OnEffortChange: func(id string) {
							effort = id
							selection.Set(id)
							changes = append(changes, id)
						},
					}
					if placement == "panel" {
						composer.ExecutionPanel(&state, options, 0)
					} else {
						composer.ExecutionPicker(&state, options)
					}
				})
			})
			if placement == "popover" {
				if err := tt.Click("Row-5.4 · Low"); err != nil {
					t.Fatalf("open execution picker: %v", err)
				}
			}

			track := executionReasoningTrack(t, tt)
			y := track.Y + track.H/2
			// Stay off the track while moving to exercise capture.
			outsideY := track.Y - 12
			tt.Press(ui.Point{X: track.X + 1, Y: y}, 0)
			tt.Frame()
			stops := []string{"medium", "high", "xhigh"}
			for i, id := range stops {
				x := track.X + track.W*float32(i+1)/3
				if i == len(stops)-1 {
					x--
				}
				tt.MoveTo(ui.Point{X: x, Y: outsideY})
				tt.Frame()
				if effort != id || !slices.Equal(changes, stops[:i+1]) {
					t.Fatalf("drag to %q: effort = %q, callbacks = %v, want %v", id, effort, changes, stops[:i+1])
				}
			}
			tt.Release(ui.Point{X: track.X + track.W - 1, Y: outsideY})
			tt.MoveTo(ui.Point{X: track.X + 1, Y: y})
			tt.Frame()
			if effort != "xhigh" || !slices.Equal(changes, stops) {
				t.Fatalf("after release: effort = %q, callbacks = %v, want %v", effort, changes, stops)
			}
			if placement == "popover" && !state.Open {
				t.Fatal("dragging closed the execution picker")
			}

			tt.Key(0, ui.KeyLeft)
			if effort != "high" {
				t.Fatalf("ArrowLeft after drag: effort = %q, want high", effort)
			}
			tt.Key(0, ui.KeyRight)
			if effort != "xhigh" {
				t.Fatalf("ArrowRight after drag: effort = %q, want xhigh", effort)
			}
			if err := tt.Click("Low"); err != nil {
				t.Fatalf("click Low stop: %v", err)
			}
			if effort != "low" || !slices.Equal(changes, []string{"medium", "high", "xhigh", "high", "xhigh", "low"}) {
				t.Fatalf("after keyboard and stop click: effort = %q, callbacks = %v", effort, changes)
			}
		})
	}
}

func TestExecutionReasoningSliderCancelsStaleDrag(t *testing.T) {
	for _, change := range []string{"model", "disabled"} {
		t.Run(change, func(t *testing.T) {
			var state composer.ExecutionState
			models := sampleExecutionModels()
			modelID, effort := models[0].ID, "low"
			disabled := false
			rev := ui.NewSignal(0)
			var changes []string
			tt := newComposerTester(t, 820, 560, false, func() {
				withReducedMotion(func() {
					composer.ExecutionPanel(&state, composer.ExecutionOptions{
						Models:  modelsVal(models),
						ModelID: func() string { rev.Get(); return modelID },
						Effort:  func() string { rev.Get(); return effort },
						OnEffortChange: func(id string) {
							effort = id
							changes = append(changes, id)
							rev.Set(rev.Peek() + 1)
						},
					}, 0).Disabled(func() bool { rev.Get(); return disabled })
				})
			})
			track := executionReasoningTrack(t, tt)
			y := track.Y + track.H/2
			tt.Press(ui.Point{X: track.X + track.W/3, Y: y}, 0)
			if effort != "medium" {
				t.Fatalf("begin drag: effort = %q, want medium", effort)
			}

			if change == "model" {
				modelID = models[1].ID
			} else {
				disabled = true
			}
			effort = "high"
			rev.Set(rev.Peek() + 1)
			tt.Frame()
			// Re-enable before pointer-up to verify that the old press was retired.
			disabled = false
			rev.Set(rev.Peek() + 1)
			tt.Frame()
			track = executionReasoningTrack(t, tt)
			x, y := track.X+track.W-1, track.Y+track.H/2
			tt.MoveTo(ui.Point{X: x, Y: y})
			tt.Release(ui.Point{X: x, Y: y})
			if effort != "high" || !slices.Equal(changes, []string{"medium"}) {
				t.Fatalf("stale drag after %s change: effort = %q, callbacks = %v", change, effort, changes)
			}

			tt.Press(ui.Point{X: track.X + 2*track.W/3, Y: y}, 0)
			tt.MoveTo(ui.Point{X: x, Y: y})
			tt.Release(ui.Point{X: x, Y: y})
			want := models[0].SupportedEfforts[3].ID
			if change == "model" {
				want = models[1].SupportedEfforts[3].ID
			}
			if effort != want || !slices.Equal(changes, []string{"medium", want}) {
				t.Fatalf("fresh drag after %s change: effort = %q, callbacks = %v, want medium then %q", change, effort, changes, want)
			}
		})
	}
}

func executionReasoningTrack(t *testing.T, tt *testkit.Harness) ui.Rect {
	t.Helper()
	track, ok := tt.AccessByRole(ui.RoleSlider, "Reasoning effort")
	if !ok || track.Offscreen || track.Disabled || track.Bounds.W <= 0 || track.Bounds.H <= 0 {
		t.Fatalf("missing visible, enabled reasoning slider: %+v", track)
	}
	return track.Bounds
}

func TestExecutionPickerOpenSearchSelectAndClose(t *testing.T) {
	execState := &composer.ExecutionState{}
	models := sampleExecutionModels()
	perms := sampleExecutionPermissions()
	modelID := "row-5.4"
	effort := "high"
	fast := false
	permID := "ask"

	tt := newComposerTester(t, 820, 560, false, func() {
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.End)).Children(func() {

			composer.ExecutionPicker(execState, composer.ExecutionOptions{
				Models:             modelsVal(models),
				ModelID:            func() string { return modelID },
				OnModelChange:      func(id string) { modelID = id },
				Effort:             func() string { return effort },
				OnEffortChange:     func(id string) { effort = id },
				Fast:               func() bool { return fast },
				OnFastChange:       func(v bool) { fast = v },
				Permissions:        permsVal(perms),
				PermissionID:       func() string { return permID },
				OnPermissionChange: func(id string) { permID = id },
			})
		})
	})

	// Open the popover by clicking the trigger capsule.
	trigger, ok := tt.AccessByRole(ui.RoleButton, "Row-5.4 · High · Ask before edits")
	if !ok {
		t.Fatalf("missing execution picker trigger")
	}
	tt.ClickAt(ui.Point{X: trigger.Bounds.X + trigger.Bounds.W/2, Y: trigger.Bounds.Y + trigger.Bounds.H/2})
	tt.Frame()
	if !execState.Open {
		t.Fatalf("expected execution picker popover to open")
	}

	// Search input should filter models and Enter should select the matched model
	// without closing the panel so effort/fast/permission stay editable.
	search, ok := tt.AccessNamed("Search models…")
	if !ok {
		t.Fatalf("missing model search input inside popover")
	}
	tt.ClickAt(ui.Point{X: search.Bounds.X + search.Bounds.W/2, Y: search.Bounds.Y + search.Bounds.H/2})
	tt.Type("second")
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleListItem, "Second Full 4.6"); !ok {
		t.Fatalf("expected Second Full 4.6 to match search")
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Row-5.4"); ok {
		t.Fatalf("expected Row-5.4 to be filtered out")
	}

	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if modelID != "second-full-4-6" {
		t.Fatalf("Enter on filtered search: got modelID=%q want second-full-4-6", modelID)
	}
	if !execState.Open {
		t.Fatalf("selecting a model should keep the unified panel open for slider/permission tweaks")
	}

	// First Escape clears the search query; second Escape closes the popover.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if execState.Query != "" {
		t.Fatalf("first Escape should clear query, got %q", execState.Query)
	}
	if !execState.Open {
		t.Fatalf("first Escape with non-empty query should keep popover open")
	}

	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if execState.Open {
		t.Fatalf("second Escape should close popover")
	}
}

func TestExecutionPickerSliderFastIndependentAndPermission(t *testing.T) {
	execState := &composer.ExecutionState{Open: true}
	models := sampleExecutionModels()
	perms := sampleExecutionPermissions()
	modelID := "row-5.4"
	effort := "high"
	fast := false
	permID := "readonly"

	rev := ui.NewSignal(0)
	tt := newComposerTester(t, 820, 560, true, func() {
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.End)).Children(func() {

			composer.ExecutionPicker(execState, composer.ExecutionOptions{
				Models:        modelsVal(models),
				ModelID:       func() string { rev.Get(); return modelID },
				OnModelChange: func(id string) { modelID = id; rev.Set(rev.Peek() + 1) },
				Effort:        func() string { rev.Get(); return effort },
				OnEffortChange: func(id string) {
					effort = id
					rev.Set(rev.Peek() + 1)
				},
				Fast:         func() bool { rev.Get(); return fast },
				OnFastChange: func(v bool) { fast = v; rev.Set(rev.Peek() + 1) },
				Permissions:  permsVal(perms),
				PermissionID: func() string { rev.Get(); return permID },
				OnPermissionChange: func(id string) {
					permID = id
					rev.Set(rev.Peek() + 1)
				},
			})
		})
	})

	// Toggle Fast switch — must not change effort.
	fastSw, ok := tt.AccessByRole(ui.RoleSwitch, "Fast")
	if !ok {
		t.Fatalf("missing Fast switch")
	}
	tt.ClickAt(ui.Point{X: fastSw.Bounds.X + fastSw.Bounds.W/2, Y: fastSw.Bounds.Y + fastSw.Bounds.H/2})
	tt.Frame()
	if !fast {
		t.Fatalf("expected Fast to become true")
	}
	if effort != "high" {
		t.Fatalf("toggling Fast must not mutate effort, got %q", effort)
	}

	// Switch effort to Extra High (Ultra) via stop label button.
	ultraBtn, ok := tt.AccessByRole(ui.RoleButton, "Extra High")
	if !ok {
		t.Fatalf("missing Extra High slider stop button")
	}
	tt.ClickAt(ui.Point{X: ultraBtn.Bounds.X + ultraBtn.Bounds.W/2, Y: ultraBtn.Bounds.Y + ultraBtn.Bounds.H/2})
	tt.Frame()
	if effort != "xhigh" {
		t.Fatalf("expected effort xhigh, got %q", effort)
	}
	if !fast {
		t.Fatalf("changing effort must not reset Fast")
	}

	// Single-click permission switch in segmented control.
	fullRadio, ok := tt.AccessByRole(ui.RoleRadio, "Full")
	if !ok {
		t.Fatalf("missing Full permission segment")
	}
	tt.ClickAt(ui.Point{X: fullRadio.Bounds.X + fullRadio.Bounds.W/2, Y: fullRadio.Bounds.Y + fullRadio.Bounds.H/2})
	tt.Frame()
	if permID != "full" {
		t.Fatalf("expected permID full, got %q", permID)
	}

	// Switching to a model with no reasoning stops and no Fast support disables Fast
	// and shows the calm automatic reasoning message.
	sampleOpt, ok := tt.AccessByRole(ui.RoleListItem, "Sample 2.5 Flash")
	if !ok {
		t.Fatalf("missing Sample 2.5 Flash option")
	}
	tt.ClickAt(ui.Point{X: sampleOpt.Bounds.X + sampleOpt.Bounds.W/2, Y: sampleOpt.Bounds.Y + sampleOpt.Bounds.H/2})
	tt.Frame()
	if modelID != "sample-2.5-flash" {
		t.Fatalf("expected sample-2.5-flash, got %q", modelID)
	}
	if _, ok := tt.AccessByRole(ui.RoleSlider, "Reasoning effort"); ok {
		t.Fatalf("non-reasoning model should not render ReasoningSlider")
	}
	fastSw, ok = tt.AccessByRole(ui.RoleSwitch, "Fast")
	if !ok || !fastSw.Disabled {
		t.Fatalf("expected Fast switch to be disabled on model without Fast support: %+v", fastSw)
	}
}

func TestExecutionPanelStandaloneWideAndNarrow(t *testing.T) {
	models := sampleExecutionModels()
	perms := sampleExecutionPermissions()

	for _, tc := range []struct {
		name  string
		width float32
		winW  int
	}{
		{name: "wide", width: 496, winW: 560},
		{name: "narrow", width: 340, winW: 380},
	} {
		t.Run(tc.name, func(t *testing.T) {
			execState := &composer.ExecutionState{}
			modelID := "row-5.4"
			effort := "medium"
			fast := false
			permID := "ask"

			tt := newTester(t, func() {
				c := ui.Current()
				c.SetTheme(theme.Theme(false))
				ui.Column().Style(style.Width(style.Fill), style.Padding(16)).Children(func() {
					composer.ExecutionPanel(execState, composer.ExecutionOptions{
						Models:             modelsVal(models),
						ModelID:            func() string { return modelID },
						OnModelChange:      func(id string) { modelID = id },
						Effort:             func() string { return effort },
						OnEffortChange:     func(id string) { effort = id },
						Fast:               func() bool { return fast },
						OnFastChange:       func(v bool) { fast = v },
						Permissions:        permsVal(perms),
						PermissionID:       func() string { return permID },
						OnPermissionChange: func(id string) { permID = id },
					}, tc.width)
				})
			}, float32(tc.winW), 600)
			tt.SetLocale("en")
			tt.Frame()

			s, ok := tt.AccessByRole(ui.RoleSlider, "Reasoning effort")
			if !ok {
				t.Fatalf("%s: missing ReasoningSlider inside ExecutionPanel", tc.name)
			}
			if s.Bounds.X+s.Bounds.W > float32(tc.winW) {
				t.Fatalf("%s: slider overflows window bounds: %+v > %d", tc.name, s.Bounds, tc.winW)
			}
			radio, ok := tt.AccessByRole(ui.RoleRadio, "Read-only")
			if !ok {
				t.Fatalf("%s: missing Read-only permission segment", tc.name)
			}
			tt.ClickAt(ui.Point{X: radio.Bounds.X + radio.Bounds.W/2, Y: radio.Bounds.Y + radio.Bounds.H/2})
			tt.Frame()
			if permID != "readonly" {
				t.Fatalf("%s: expected permID readonly, got %q", tc.name, permID)
			}
		})
	}
}

func TestComposerToolbarExecutionPlacement(t *testing.T) {
	state := composer.NewState()
	ctxState := sampleComposerContextState()
	models := sampleExecutionModels()
	perms := sampleExecutionPermissions()
	modelID := "row-5.4"
	effort := "high"
	fast := true
	permID := "ask"
	disabled := false

	rev := ui.NewSignal(0)
	tt := newComposerTester(t, 760, 560, false, func() {
		composer.Composer(state, composer.Options{
			Toolbar: composer.ToolbarOptions{
				Actions: actionsVal([]composer.ToolbarAction{
					{ID: "plan", Label: "Plan mode", ShortLabel: "Plan", Icon: icons.Compass(), IsPlanMode: true, Pinnable: true},
				}),
				Execution: composer.ExecutionOptions{
					Models:             modelsVal(models),
					ModelID:            func() string { rev.Get(); return modelID },
					OnModelChange:      func(id string) { modelID = id; rev.Set(rev.Peek() + 1) },
					Effort:             func() string { rev.Get(); return effort },
					OnEffortChange:     func(id string) { effort = id; rev.Set(rev.Peek() + 1) },
					Fast:               func() bool { rev.Get(); return fast },
					OnFastChange:       func(v bool) { fast = v; rev.Set(rev.Peek() + 1) },
					Permissions:        permsVal(perms),
					PermissionID:       func() string { rev.Get(); return permID },
					OnPermissionChange: func(id string) { permID = id; rev.Set(rev.Peek() + 1) },
				},
				Context: composer.ContextOptions{State: ctxState},
			},
			OnSubmit: func(composer.SubmitEvent) {},
		}).Disabled(func() bool { rev.Get(); return disabled })
	})

	plusBtn, ok := tt.AccessByRole(ui.RoleButton, "More actions")
	if !ok {
		t.Fatalf("missing leading plus menu button")
	}
	execBtn, ok := tt.AccessByRole(ui.RoleButton, "Row-5.4 · High · Fast · Ask before edits")
	if !ok {
		t.Fatalf("missing toolbar ExecutionPicker trigger")
	}
	ctxRect, ok := tt.Find("Context capacity 64%")
	if !ok {
		t.Fatalf("missing toolbar ContextCapacity ring")
	}

	// Execution picker leads the context capacity ring in the trailing group.
	if execBtn.Bounds.X <= plusBtn.Bounds.X+plusBtn.Bounds.W+40 {
		t.Fatalf("expected ExecutionPicker on the right side, got exec=%+v plus=%+v", execBtn.Bounds, plusBtn.Bounds)
	}
	if execBtn.Bounds.X+execBtn.Bounds.W > ctxRect.X+1 {
		t.Fatalf("expected ContextCapacity ring to the right of ExecutionPicker, got exec=%+v ctx=%+v", execBtn.Bounds, ctxRect)
	}

	// Opening from the Composer toolbar reveals the unified popover.
	tt.ClickAt(ui.Point{X: execBtn.Bounds.X + execBtn.Bounds.W/2, Y: execBtn.Bounds.Y + execBtn.Bounds.H/2})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleSlider, "Reasoning effort"); !ok {
		t.Fatalf("expected ReasoningSlider in opened toolbar ExecutionPicker popover")
	}

	// Disabling Composer closes the popover and disables the trigger.
	disabled = true
	rev.Set(rev.Peek() + 1)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleSlider, "Reasoning effort"); ok {
		t.Fatalf("disabling Composer should close ExecutionPicker popover")
	}
}

func TestExecutionPanelProviderRailFavoritesAndGlobalSearch(t *testing.T) {
	providers := []composer.ExecutionProvider{
		{ID: "group", Label: "Group", Icon: icons.Layers()},
		{ID: "second", Label: "Second", Icon: icons.Compass()},
		{ID: "groupset", Label: "GroupSet", Icon: icons.Code()},
		{ID: "sample-ultra", Label: "Sample Ultra", Badge: "GU", Icon: icons.Cloud()},
	}
	favorites := map[string]bool{
		"row-6.2-sol":   true,
		"sample-4-neon": true,
	}
	buildModels := func() []composer.ExecutionModel {
		return []composer.ExecutionModel{
			{ID: "row-6.2-sol", Label: "Row-6.2 Sol", ProviderID: "group", Provider: "Group", Icon: icons.Layers(), Favorite: favorites["row-6.2-sol"]},
			{ID: "row-6.2-extra", Label: "Row-6.2 Extra", ProviderID: "group", Provider: "Group", Icon: icons.Layers(), Favorite: favorites["row-6.2-extra"]},
			{ID: "second-full-5-5", Label: "Second Full 5.5", ProviderID: "second", Provider: "Second", Icon: icons.Compass(), Favorite: favorites["second-full-5-5"]},
			{ID: "groupset-set-5.3", Label: "Set-5.3", ProviderID: "groupset", Provider: "GroupSet", Icon: icons.Code(), Favorite: favorites["groupset-set-5.3"]},
			{ID: "groupset-ds-4.1", Label: "Extended V4.1", ProviderID: "groupset", Provider: "GroupSet", Icon: icons.Code(), Favorite: favorites["groupset-ds-4.1"]},
			{ID: "sample-4-neon", Label: "Sample 4 Neon", ProviderID: "sample-ultra", Provider: "Sample Ultra", Icon: icons.Cloud(), Favorite: favorites["sample-4-neon"]},
		}
	}

	execState := &composer.ExecutionState{}
	modelID := "row-6.2-sol"
	var lastProvider string

	tt := newTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(true))
		ui.Column().Style(style.Width(style.Fill), style.Padding(16)).Children(func() {
			composer.ExecutionPanel(execState, composer.ExecutionOptions{
				Providers:        providersVal(providers),
				OnProviderChange: func(id string) { lastProvider = id },
				Models:           buildModels,
				ModelID:          func() string { return modelID },
				OnModelChange:    func(id string) { modelID = id },
				OnToggleFavorite: func(id string) { favorites[id] = !favorites[id] },
			}, 0)
		})
	}, 660, 520)
	tt.SetLocale("en")
	tt.Frame()

	// Initial scope follows the active model's provider ("group").
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Row-6.2 Sol"); !ok {
		t.Fatalf("expected Group model Row-6.2 Sol visible in initial scope")
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Set-5.3"); ok {
		t.Fatalf("GroupSet model Set-5.3 should not appear under Group provider tab")
	}

	// Switch to GroupSet in the vertical provider rail.
	ocBtn, ok := tt.AccessByRole(ui.RoleButton, "GroupSet")
	if !ok {
		t.Fatalf("missing GroupSet button in provider rail")
	}
	tt.ClickAt(ui.Point{X: ocBtn.Bounds.X + ocBtn.Bounds.W/2, Y: ocBtn.Bounds.Y + ocBtn.Bounds.H/2})
	tt.Frame()
	if lastProvider != "groupset" {
		t.Fatalf("expected OnProviderChange(groupset), got %q", lastProvider)
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Set-5.3"); !ok {
		t.Fatalf("expected Set-5.3 under GroupSet provider tab")
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Row-6.2 Sol"); ok {
		t.Fatalf("Group model should not appear under GroupSet tab when search is empty")
	}

	// Global search spans all providers even while GroupSet tab is active.
	search, ok := tt.AccessNamed("Search models…")
	if !ok {
		t.Fatalf("missing search input")
	}
	tt.ClickAt(ui.Point{X: search.Bounds.X + search.Bounds.W/2, Y: search.Bounds.Y + search.Bounds.H/2})
	tt.Type("full")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Second Full 5.5"); !ok {
		t.Fatalf("global search from GroupSet tab failed to match Second Full 5.5")
	}

	// Switch to Favorites tab (clears search) and unstar Sample 4 Neon.
	favBtn, ok := tt.AccessByRole(ui.RoleButton, "Favorites")
	if !ok {
		t.Fatalf("missing Favorites button in provider rail")
	}
	tt.ClickAt(ui.Point{X: favBtn.Bounds.X + favBtn.Bounds.W/2, Y: favBtn.Bounds.Y + favBtn.Bounds.H/2})
	tt.Frame()
	sampleOpt, ok := tt.AccessByRole(ui.RoleListItem, "Sample 4 Neon")
	if !ok {
		t.Fatalf("expected starred Sample 4 Neon in Favorites view")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Unfavorite Sample 4 Neon"); ok {
		t.Fatalf("star button should stay hidden at rest so right-aligned specs stay crisp")
	}
	tt.MoveTo(ui.Point{X: sampleOpt.Bounds.X + sampleOpt.Bounds.W/2, Y: sampleOpt.Bounds.Y + sampleOpt.Bounds.H/2})
	tt.Frame()
	unpinBtn, ok := tt.AccessByRole(ui.RoleButton, "Unfavorite Sample 4 Neon")
	if !ok {
		t.Fatalf("missing unstar button on hovered favorited model row")
	}
	tt.ClickAt(ui.Point{X: unpinBtn.Bounds.X + unpinBtn.Bounds.W/2, Y: unpinBtn.Bounds.Y + unpinBtn.Bounds.H/2})
	tt.Frame()
	if favorites["sample-4-neon"] {
		t.Fatalf("expected clicking unstar button to remove sample-4-neon from favorites")
	}
}

func TestExecutionPanelFourPermissionsGridAndCustomLevelSlot(t *testing.T) {
	perms := []composer.ExecutionPermission{
		{ID: "read-only", Label: "Read-only", ShortLabel: "Read-only", Description: "Inspect without writes", Icon: icons.Eye(), Tone: composer.PermissionToneMuted},
		{ID: "ask", Label: "Ask before edits", ShortLabel: "Ask", Description: "Prompt before writes", Icon: icons.Shield(), Tone: composer.PermissionToneDefault},
		{ID: "auto-review", Label: "Auto Review", ShortLabel: "Auto Review", Description: "Auto-approve safe changes", Icon: icons.ShieldCheck(), Tone: composer.PermissionToneDefault},
		{ID: "full-access", Label: "Full Access", ShortLabel: "Full", Description: "Run tools without prompts", Icon: icons.ShieldAlert(), Tone: composer.PermissionToneWarning},
	}
	efforts := []slider.ReasoningLevel{
		{ID: "low", Label: "Low"},
		{ID: "high", Label: "High"},
		{ID: "ultra", Label: "Ultra", Ultra: true},
	}

	var customRendererCalls int
	var modelOverrideCalls int
	execState := &composer.ExecutionState{}
	modelID := "row-6.2-sol"
	effort := "high"
	permID := "ask"

	rev := ui.NewSignal(0)
	tt := newTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(false))
		models := []composer.ExecutionModel{
			{
				ID:               "row-6.2-sol",
				Label:            "Row-6.2 Sol",
				SupportedEfforts: efforts,
				SupportsFast:     true,
			},
			{
				ID:               "desk-standard",
				Label:            "Desk Standard",
				SupportedEfforts: efforts,
				RenderLevel: func(ctx ui.Reader[*composer.ExecutionLevelContext]) {
					modelOverrideCalls++

					ui.ButtonBase().Style(style.Width(140), style.Height(24)).Label("Desk Night Sky Ultra").OnClick(func() {
						ctx.Peek().OnSelect("ultra")
					})
				},
			},
		}
		ui.Column().Style(style.Width(style.Fill), style.Padding(16)).Children(func() {
			composer.ExecutionPanel(execState, composer.ExecutionOptions{
				Models:             modelsVal(models),
				ModelID:            func() string { rev.Get(); return modelID },
				OnModelChange:      func(id string) { modelID = id; rev.Set(rev.Peek() + 1) },
				Effort:             func() string { rev.Get(); return effort },
				OnEffortChange:     func(id string) { effort = id; rev.Set(rev.Peek() + 1) },
				Permissions:        permsVal(perms),
				PermissionID:       func() string { rev.Get(); return permID },
				OnPermissionChange: func(id string) { permID = id; rev.Set(rev.Peek() + 1) },
				RenderLevel: func(ctx ui.Reader[*composer.ExecutionLevelContext]) {
					customRendererCalls++

					ui.Dynamic(func() {
						cur := ctx.Get()
						ui.Row().Style(style.Gap(6)).Children(func() {
							for _, lvl := range cur.Levels {
								l := lvl

								ui.ButtonBase().Style(style.Width(72), style.Height(24)).Label("Custom " + l.Label).OnClick(func() {
									ctx.Peek().OnSelect(l.ID)
								})
							}
						})
					})
				},
			}, 560)
		})
	}, 620, 560)
	tt.SetLocale("en")
	tt.Frame()

	// ExecutionOptions.RenderLevel replaced the default ReasoningSlider.
	if customRendererCalls == 0 {
		t.Fatalf("expected ExecutionOptions.RenderLevel to be invoked")
	}
	if _, ok := tt.AccessByRole(ui.RoleSlider, "Reasoning effort"); ok {
		t.Fatalf("default ReasoningSlider should not render when RenderLevel is supplied")
	}
	customUltra, ok := tt.AccessByRole(ui.RoleButton, "Custom Ultra")
	if !ok {
		t.Fatalf("missing custom level block button")
	}
	tt.ClickAt(ui.Point{X: customUltra.Bounds.X + customUltra.Bounds.W/2, Y: customUltra.Bounds.Y + customUltra.Bounds.H/2})
	tt.Frame()
	if effort != "ultra" {
		t.Fatalf("custom level block click: got effort=%q want ultra", effort)
	}

	// 4 permissions lay out in a 2x2 radio tile grid (row 1: Read-only & Ask; row 2: Auto Review & Full Access).
	roTile, ok := tt.AccessByRole(ui.RoleRadio, "Read-only")
	if !ok {
		t.Fatalf("missing Read-only radio tile")
	}
	autoTile, ok := tt.AccessByRole(ui.RoleRadio, "Auto Review")
	if !ok {
		t.Fatalf("missing Auto Review radio tile")
	}
	if autoTile.Bounds.Y <= roTile.Bounds.Y+roTile.Bounds.H-2 {
		t.Fatalf("expected Auto Review on row 2 below Read-only: ro=%+v auto=%+v", roTile.Bounds, autoTile.Bounds)
	}
	tt.ClickAt(ui.Point{X: autoTile.Bounds.X + autoTile.Bounds.W/2, Y: autoTile.Bounds.Y + autoTile.Bounds.H/2})
	tt.Frame()
	if permID != "auto-review" {
		t.Fatalf("clicking Auto Review tile: got permID=%q want auto-review", permID)
	}

	// Per-model ExecutionModel.RenderLevel overrides ExecutionOptions.RenderLevel.
	deskOpt, ok := tt.AccessByRole(ui.RoleListItem, "Desk Standard")
	if !ok {
		t.Fatalf("missing Desk Standard option")
	}
	tt.ClickAt(ui.Point{X: deskOpt.Bounds.X + deskOpt.Bounds.W/2, Y: deskOpt.Bounds.Y + deskOpt.Bounds.H/2})
	tt.Frame()
	if modelOverrideCalls == 0 {
		t.Fatalf("expected per-model RenderLevel override to be invoked")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Desk Night Sky Ultra"); !ok {
		t.Fatalf("missing per-model custom level control")
	}
}

func TestExecutionPanelProviderRailOverflowScroll(t *testing.T) {
	providers := []composer.ExecutionProvider{
		{ID: "p1", Label: "Group", Icon: icons.Layers()},
		{ID: "p2", Label: "Second", Icon: icons.Compass()},
		{ID: "p3", Label: "GroupSet", Icon: icons.Code()},
		{ID: "p4", Label: "Sample GP", Badge: "GP", Icon: icons.Cloud()},
		{ID: "p5", Label: "Sample GU", Badge: "GU", Icon: icons.Cloud()},
		{ID: "p6", Label: "Desk", Icon: icons.Circle()},
		{ID: "p7", Label: "Grid", Icon: icons.Star()},
		{ID: "p8", Label: "Collection", Icon: icons.Box()},
		{ID: "p9", Label: "Group Work", Badge: "CW", Icon: icons.Layers()},
		{ID: "p10", Label: "Second Team", Badge: "CT", Icon: icons.Compass()},
		{ID: "p11", Label: "Sample Bucket", Badge: "GV", Icon: icons.Cloud()},
	}
	models := []composer.ExecutionModel{
		{ID: "m1", Label: "Row-6.2 Sol", ProviderID: "p1", Icon: icons.Layers(), Favorite: true},
		{ID: "m2", Label: "Row-6.2 Extra", ProviderID: "p1", Icon: icons.Layers()},
		{ID: "m11", Label: "Sample 4 Bucket", ProviderID: "p11", Icon: icons.Cloud()},
	}

	execState := &composer.ExecutionState{}
	providerID := "p1"
	modelID := "m1"

	rev := ui.NewSignal(0)
	tt := newTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(true))
		ui.Column().Style(style.Width(style.Fill), style.Padding(16)).Children(func() {
			composer.ExecutionPanel(execState, composer.ExecutionOptions{
				Providers:        providersVal(providers),
				ProviderID:       func() string { rev.Get(); return providerID },
				OnProviderChange: func(id string) { providerID = id; rev.Set(rev.Peek() + 1) },
				Models:           modelsVal(models),
				ModelID:          func() string { rev.Get(); return modelID },
				OnModelChange:    func(id string) { modelID = id; rev.Set(rev.Peek() + 1) },
				OnToggleFavorite: func(string) {},
			}, 600)
		})
	}, 660, 480, testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Hover the leftmost provider rail to reveal the bottom micro-nudge chevron.
	p1Btn, ok := tt.AccessByRole(ui.RoleButton, "Group")
	if !ok {
		t.Fatalf("missing Group provider button")
	}
	tt.MoveTo(ui.Point{X: p1Btn.Bounds.X + p1Btn.Bounds.W/2, Y: p1Btn.Bounds.Y + p1Btn.Bounds.H/2})
	tt.Frame()

	downBtn, ok := tt.AccessByRole(ui.RoleButton, "Scroll providers down")
	if !ok {
		t.Fatalf("expected Scroll providers down micro-arrow on hovered 11-provider rail")
	}
	tt.ClickAt(ui.Point{X: downBtn.Bounds.X + downBtn.Bounds.W/2, Y: downBtn.Bounds.Y + downBtn.Bounds.H/2})
	tt.Frame()
	tt.Frame()

	// After scrolling down, the upward micro-nudge chevron becomes available.
	if _, ok := tt.AccessByRole(ui.RoleButton, "Scroll providers up"); !ok {
		t.Fatalf("expected Scroll providers up micro-arrow after scrolling down")
	}

	// Favorites star stays pinned at the top of the rail regardless of scroll offset.
	favBtn, ok := tt.AccessByRole(ui.RoleButton, "Favorites")
	if !ok {
		t.Fatalf("missing sticky Favorites button")
	}
	if favBtn.Bounds.Y > 40 {
		t.Fatalf("Favorites button did not stay pinned near top of rail: %+v", favBtn.Bounds)
	}

	// Programmatically switching to the 11th provider auto-scrolls it into view.
	providerID = "p11"
	rev.Set(rev.Peek() + 1)
	tt.Frame()
	tt.Frame()
	p11Btn, ok := tt.AccessByRole(ui.RoleButton, "Sample Bucket")
	if !ok {
		t.Fatalf("missing 11th provider button")
	}
	if p11Btn.Bounds.Y+p11Btn.Bounds.H > 320 {
		t.Fatalf("expected 11th provider auto-scrolled into visible rail area, got bounds=%+v", p11Btn.Bounds)
	}
}

func TestExecutionPanelProviderRevealHonorsReducedMotion(t *testing.T) {
	providers := make([]composer.ExecutionProvider, 14)
	models := make([]composer.ExecutionModel, len(providers))
	for i := range providers {
		provider := fmt.Sprintf("Provider %02d", i+1)
		providers[i] = composer.ExecutionProvider{ID: provider, Label: provider}
		models[i] = composer.ExecutionModel{ID: provider, Label: "Model " + provider, ProviderID: provider}
	}
	for _, mode := range []struct {
		name                  string
		local, system, midway bool
	}{
		{name: "normal"},
		{name: "instance", local: true},
		{name: "system", system: true},
		{name: "instance enabled during scroll", local: true, midway: true},
		{name: "system enabled during scroll", system: true, midway: true},
	} {
		t.Run(mode.name, func(t *testing.T) {
			var state composer.ExecutionState
			active := providers[0].ID
			local := ui.NewSignal(mode.local && !mode.midway)
			var levelRendered, levelReduced bool
			rev := ui.NewSignal(0)
			tt := newTester(t, func() {
				theme.WithReducedMotion(local, func() {
					composer.ExecutionPanel(&state, composer.ExecutionOptions{
						Providers:  providersVal(providers),
						ProviderID: func() string { rev.Get(); return active },
						Models:     modelsVal(models),
						ModelID:    func() string { rev.Get(); return active },
						RenderLevel: func(ctx ui.Reader[*composer.ExecutionLevelContext]) {
							red := motion.Reduced(false)
							ui.Effect(func() {
								_ = ctx.Get()
								levelRendered, levelReduced = true, red.Get()
							})
							ui.Box().Style(style.Height(56))
						},
					}, 600)
				})
			}, 660, 480, testkit.WithReduceMotion(mode.system && !mode.midway))
			tt.SetLocale("en")
			tt.Advance(time.Second)
			firstProvider, ok := tt.AccessByRole(ui.RoleButton, active)
			if !ok {
				t.Fatal("missing initial provider")
			}
			tt.MoveTo(ui.Point{X: firstProvider.Bounds.X + firstProvider.Bounds.W/2, Y: firstProvider.Bounds.Y + firstProvider.Bounds.H/2})
			active = providers[len(providers)-1].ID
			levelRendered = false
			rev.Set(rev.Peek() + 1)
			tt.Frame()
			if mode.midway {
				tt.Advance(65 * time.Millisecond)
				levelRendered = false
				if mode.system {
					tt.SetPreferences(ui.Preferences{ReduceMotion: true})
				} else {
					local.Set(true)
					rev.Set(rev.Peek() + 1)
					tt.Frame()
				}
			}
			tt.Frame()
			initial, _ := tt.AccessByRole(ui.RoleButton, active)
			_, immediatelyCanScrollBack := tt.AccessByRole(ui.RoleButton, "Scroll providers up")
			reduced := mode.local || mode.system
			if !levelRendered || levelReduced != reduced {
				t.Errorf("custom level renderer got reduced motion %t, want %t", levelReduced, reduced)
			}
			tt.Advance(time.Second)
			settled, ok := tt.AccessByRole(ui.RoleButton, active)
			if !ok || settled.Bounds.Y+settled.Bounds.H > 300 {
				t.Fatal("selected provider never scrolled into view")
			}
			if (initial.Bounds == settled.Bounds) != reduced || immediatelyCanScrollBack != reduced {
				t.Fatalf("initial provider reveal: bounds=%v settled=%v can scroll up=%t, reduced=%t", initial.Bounds, settled.Bounds, immediatelyCanScrollBack, reduced)
			}
		})
	}
}

func TestExecutionPickerSpeedResolution(t *testing.T) {
	standard := composer.ExecutionSpeedMode{ID: "standard", Label: "Standard"}
	fast := composer.ExecutionSpeedMode{ID: "fast", Label: "Rush", Speed: slider.ReasoningSpeedFast}
	ultra := composer.ExecutionSpeedMode{ID: "ultra", Label: "Ultra", Speed: slider.ReasoningSpeedUltrafast}
	disabledUltra := ultra
	disabledUltra.Disabled = true
	tests := []struct {
		name         string
		modes        []composer.ExecutionSpeedMode
		effort       string
		speed        string
		defaultSpeed string
		fast         bool
		supportsFast bool
		want         composer.ExecutionSpeedMode
		wantSupport  bool
	}{
		{name: "no tiers", effort: "obsolete", speed: "ultra", defaultSpeed: "ultra", fast: true},
		{name: "sole disabled tier", modes: []composer.ExecutionSpeedMode{disabledUltra}},
		{name: "all tiers disabled", modes: []composer.ExecutionSpeedMode{
			disabledUltra,
			{ID: "standard", Label: "Standard", Disabled: true},
		}, speed: "ultra", defaultSpeed: "standard", fast: true, supportsFast: true},
		{name: "sole enabled booster", modes: []composer.ExecutionSpeedMode{ultra}, want: ultra, wantSupport: true},
		{name: "explicit standard takes precedence", modes: []composer.ExecutionSpeedMode{fast, ultra, standard},
			speed: "standard", defaultSpeed: "ultra", fast: true, want: standard, wantSupport: true},
		{name: "explicit booster takes precedence", modes: []composer.ExecutionSpeedMode{standard, fast, ultra},
			speed: "ultra", defaultSpeed: "standard", fast: true, want: ultra, wantSupport: true},
		{name: "legacy Fast resolves an enabled tier before default", modes: []composer.ExecutionSpeedMode{ultra, fast, standard},
			speed: "stale", defaultSpeed: "ultra", fast: true, want: fast, wantSupport: true},
		{name: "enabled default beats catalog order", modes: []composer.ExecutionSpeedMode{fast, ultra, standard},
			defaultSpeed: "ultra", want: ultra, wantSupport: true},
		{name: "disabled default and selection skip to enabled tier", modes: []composer.ExecutionSpeedMode{disabledUltra, fast, standard},
			speed: "ultra", defaultSpeed: "ultra", want: fast, wantSupport: true},
		{name: "unknown default falls back in catalog order", modes: []composer.ExecutionSpeedMode{disabledUltra, standard, fast},
			defaultSpeed: "obsolete", want: standard, wantSupport: true},
		{name: "binary Fast off", supportsFast: true, wantSupport: true},
		{name: "binary Fast on", supportsFast: true, fast: true, wantSupport: true,
			want: composer.ExecutionSpeedMode{ID: "fast", Label: "Quick", Speed: slider.ReasoningSpeedFast}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			model := composer.ExecutionModel{
				ID: "atlas", Label: "Atlas", DefaultEffort: "high",
				SupportedEfforts: []slider.ReasoningLevel{{ID: "high", Label: "High"}},
			}
			var picker, panel composer.ExecutionState
			var level composer.ExecutionLevelContext
			var callbacks int
			rev := ui.NewSignal(0)
			tt := newComposerTester(t, 780, 590, false, func() {
				withReducedMotion(func() {
					opts := composer.ExecutionOptions{
						Models:         func() []composer.ExecutionModel { rev.Get(); return []composer.ExecutionModel{model} },
						ModelID:        prop.Str("atlas"),
						Effort:         prop.Str(tc.effort),
						Speed:          prop.Str(tc.speed),
						Fast:           prop.Flag(tc.fast),
						FastLabel:      prop.Str("Quick"),
						OnSpeedChange:  func(string) { callbacks++ },
						OnFastChange:   func(bool) { callbacks++ },
						OnEffortChange: func(string) { callbacks++ },
						RenderLevel: func(ctx ui.Reader[*composer.ExecutionLevelContext]) {
							ui.Effect(func() { level = *ctx.Get() })
						},
					}
					ui.Row().Children(func() {
						composer.ExecutionPicker(&picker, opts)
					})

					composer.ExecutionPanel(&panel, opts, 520)
				})
			})
			neutral, ok := tt.AccessByRole(ui.RoleButton, "Atlas")
			if !ok {
				t.Fatal("missing neutral picker trigger")
			}

			model.SupportedSpeeds = tc.modes
			model.DefaultSpeed = tc.defaultSpeed
			model.SupportsFast = tc.supportsFast
			rev.Set(rev.Peek() + 1)
			tt.Frame()
			boosted := tc.want.Speed != slider.ReasoningSpeedStandard
			label := "Atlas"
			if boosted {
				label += " · " + tc.want.Label
			}
			trigger, ok := tt.AccessByRole(ui.RoleButton, label)
			if !ok {
				t.Fatalf("missing trigger accessible name %q", label)
			}
			if boosted && trigger.Bounds.W <= neutral.Bounds.W || !boosted && trigger.Bounds.W != neutral.Bounds.W {
				t.Fatalf("trigger width = %v, neutral = %v, boosted = %t", trigger.Bounds.W, neutral.Bounds.W, boosted)
			}
			if level.SpeedID != tc.want.ID || level.ActiveSpeed.ID != tc.want.ID ||
				level.HasActiveSpeed != (tc.want.ID != "") || level.Speed != tc.want.Speed ||
				level.Fast != boosted || level.SupportsFast != tc.wantSupport {
				t.Fatalf("level speed = %q/%v, has active = %v, Fast = %v, SupportsFast = %v; want %+v, SupportsFast = %v",
					level.SpeedID, level.Speed, level.HasActiveSpeed, level.Fast, level.SupportsFast, tc.want, tc.wantSupport)
			}
			if level.SelectedID != tc.effort || level.HasActiveLevel {
				t.Fatalf("picker applied host effort default: selected=%q, active=%v", level.SelectedID, level.HasActiveLevel)
			}
			for _, mode := range tc.modes {
				if mode.Speed == slider.ReasoningSpeedStandard {
					continue
				}
				node, ok := tt.AccessByRole(ui.RoleSwitch, mode.Label)
				if !ok || node.Checked != (mode.ID == tc.want.ID) || node.Disabled != mode.Disabled {
					t.Errorf("tier %q: got %+v (found=%v)", mode.ID, node, ok)
				}
			}
			binary, hasBinary := tt.AccessByRole(ui.RoleSwitch, "Quick")
			if hasBinary != (len(tc.modes) == 0) ||
				hasBinary && (binary.Checked != boosted || binary.Disabled == tc.supportsFast) {
				t.Errorf("legacy Fast switch = %+v (found=%v)", binary, hasBinary)
			}
			if callbacks != 0 {
				t.Errorf("rendering emitted %d selection callbacks", callbacks)
			}
		})
	}
}

func TestExecutionPanelThreeTierSpeedModes(t *testing.T) {
	if composer.UltrafastIcon() == nil {
		t.Fatalf("expected non-nil UltrafastIcon SVG")
	}
	execState := &composer.ExecutionState{}
	pickerState := &composer.ExecutionState{}
	rowSpeeds := []composer.ExecutionSpeedMode{
		{ID: "standard", Label: "Standard", Speed: slider.ReasoningSpeedStandard},
		{ID: "fast", Label: "Fast", Speed: slider.ReasoningSpeedFast},
		{ID: "ultrafast", Label: "Ultrafast", Speed: slider.ReasoningSpeedUltrafast},
	}
	models := []composer.ExecutionModel{
		{
			ID:               "row-6.2-sol",
			Label:            "Row-6.2 Sol",
			ShortLabel:       "Row-6.2 Sol",
			Provider:         "Group",
			Meta:             "1M ctx",
			Icon:             icons.Layers(),
			SupportedEfforts: sampleExecutionModels()[0].SupportedEfforts,
			DefaultEffort:    "high",
			SupportedSpeeds:  rowSpeeds,
			DefaultSpeed:     "standard",
		},
	}
	effort := "high"
	speedID := "standard"
	var lastFast bool
	var ctxSpeed slider.ReasoningSpeed
	var events []string
	adopt := false

	rev := ui.NewSignal(0)
	tt := newTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(true))
		opts := composer.ExecutionOptions{
			Models:         modelsVal(models),
			ModelID:        prop.Str("row-6.2-sol"),
			Effort:         func() string { rev.Get(); return effort },
			OnEffortChange: func(id string) { effort = id; rev.Set(rev.Peek() + 1) },
			Speed:          func() string { rev.Get(); return speedID },
			OnSpeedChange: func(id string) {
				events = append(events, "speed="+id)
				if adopt {
					speedID = id
				}
			},
			OnFastChange: func(on bool) {
				events = append(events, fmt.Sprintf("fast=%t", on))
				if adopt {
					lastFast = on
					rev.Set(rev.Peek() + 1)
				}
			},
			RenderLevel: func(ctx ui.Reader[*composer.ExecutionLevelContext]) {
				sel := ui.NewSignal(ctx.Peek().SelectedID).OwnedWrite()
				ui.Effect(func() {
					cur := ctx.Get()
					ctxSpeed = cur.Speed
					sel.Set(cur.SelectedID)
				})
				slider.ReasoningSlider(sel, func() []slider.ReasoningLevel { return ctx.Get().Levels }, slider.ReasoningSliderOptions{
					Label:    prop.Str("Effort"),
					Speed:    func() slider.ReasoningSpeed { return ctx.Get().Speed },
					OnChange: func(id string) { ctx.Peek().OnSelect(id) },
				})
			},
		}
		ui.Column().Style(style.Width(style.Fill), style.Padding(12), style.Gap(12)).Children(func() {
			composer.ExecutionPicker(pickerState, opts)

			composer.ExecutionPanel(execState, opts, 520)
		})
	}, 620, 440, testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	// Both Fast and Ultrafast render as lightweight mutually-exclusive header switches (no redundant Standard button).
	if _, ok := tt.AccessByRole(ui.RoleRadio, "Standard"); ok {
		t.Fatalf("did not expect bulky Standard radio button in lightweight header toggle layout")
	}
	fastSwitch, ok := tt.AccessByRole(ui.RoleSwitch, "Fast")
	if !ok {
		t.Fatalf("missing Fast header speed switch")
	}
	ultraSwitch, ok := tt.AccessByRole(ui.RoleSwitch, "Ultrafast")
	if !ok {
		t.Fatalf("missing Ultrafast header speed switch")
	}

	// Tab to Fast and activate it with the native switch keyboard action.
	for i := 0; i < 12 && !fastSwitch.Focused; i++ {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		fastSwitch, _ = tt.AccessByRole(ui.RoleSwitch, "Fast")
	}
	if !fastSwitch.Focused {
		t.Fatal("Fast switch is unreachable by Tab")
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	tt.Frame()
	if len(events) != 2 || events[0] != "speed=fast" || events[1] != "fast=true" {
		t.Fatalf("keyboard activation emitted %v", events)
	}
	fastSwitch, _ = tt.AccessByRole(ui.RoleSwitch, "Fast")
	if fastSwitch.Checked || speedID != "standard" || ctxSpeed != slider.ReasoningSpeedStandard {
		t.Fatalf("switch must keep the host selection when the host declines the change")
	}
	adopt = true
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if speedID != "fast" || !lastFast || ctxSpeed != slider.ReasoningSpeedFast {
		t.Fatalf("activating Fast: speedID=%q lastFast=%v ctxSpeed=%v", speedID, lastFast, ctxSpeed)
	}

	// 2. Clicking Ultrafast while Fast is active mutually excludes Fast and activates Ultrafast without altering effort.
	ultraSwitch, _ = tt.AccessByRole(ui.RoleSwitch, "Ultrafast")
	tt.ClickAt(ui.Point{X: ultraSwitch.Bounds.X + ultraSwitch.Bounds.W/2, Y: ultraSwitch.Bounds.Y + ultraSwitch.Bounds.H/2})
	tt.Frame()
	if speedID != "ultrafast" {
		t.Fatalf("clicking Ultrafast: got speedID=%q want ultrafast", speedID)
	}
	if !lastFast {
		t.Fatalf("expected OnFastChange(true) when selecting Ultrafast")
	}
	if ctxSpeed != slider.ReasoningSpeedUltrafast {
		t.Fatalf("expected ExecutionLevelContext.Speed == ReasoningSpeedUltrafast, got %v", ctxSpeed)
	}
	if effort != "high" {
		t.Fatalf("changing speed tier must not alter reasoning effort, got %q", effort)
	}

	// Trigger capsule tooltip/accessible label should include Ultrafast.
	if _, ok := tt.AccessByRole(ui.RoleButton, "Row-6.2 Sol · High · Ultrafast"); !ok {
		t.Fatalf("expected trigger accessible label to reflect Ultrafast speed tier")
	}

	// 3. Clicking the active Ultrafast switch again toggles off cleanly back to Standard.
	ultraSwitch, _ = tt.AccessByRole(ui.RoleSwitch, "Ultrafast")
	tt.ClickAt(ui.Point{X: ultraSwitch.Bounds.X + ultraSwitch.Bounds.W/2, Y: ultraSwitch.Bounds.Y + ultraSwitch.Bounds.H/2})
	tt.Frame()
	if speedID != "standard" || lastFast || ctxSpeed != slider.ReasoningSpeedStandard {
		t.Fatalf("expected toggling active Ultrafast off to reset to Standard: speedID=%q lastFast=%v ctxSpeed=%v", speedID, lastFast, ctxSpeed)
	}
}

func TestExecutionPickerTypeToSearchAndHeaderCollapse(t *testing.T) {
	execState := &composer.ExecutionState{}
	models := sampleExecutionModels()
	perms := sampleExecutionPermissions()
	modelID := "row-5.4"
	effort := "high"
	permID := "ask"

	tt := newComposerTester(t, 820, 560, true, func() {
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.End)).Children(func() {

			composer.ExecutionPicker(execState, composer.ExecutionOptions{
				Models:             modelsVal(models),
				ModelID:            func() string { return modelID },
				OnModelChange:      func(id string) { modelID = id },
				Effort:             func() string { return effort },
				OnEffortChange:     func(id string) { effort = id },
				Permissions:        permsVal(perms),
				PermissionID:       func() string { return permID },
				OnPermissionChange: func(id string) { permID = id },
			})
		})
	})

	// Open the popover; header starts collapsed with a compact search icon button.
	trigger, ok := tt.AccessByRole(ui.RoleButton, "Row-5.4 · High · Ask before edits")
	if !ok {
		t.Fatalf("missing execution picker trigger")
	}
	tt.ClickAt(ui.Point{X: trigger.Bounds.X + trigger.Bounds.W/2, Y: trigger.Bounds.Y + trigger.Bounds.H/2})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Search models…"); !ok {
		t.Fatalf("expected collapsed header to expose compact search trigger button")
	}

	// Typing directly after opening the popover auto-expands inline search without clicking the icon.
	tt.Type("sample")
	tt.Frame()
	if execState.Query != "sample" {
		t.Fatalf("expected type-to-search query=sample, got %q", execState.Query)
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Sample 2.5 Flash"); !ok {
		t.Fatalf("expected Sample 2.5 Flash to match type-to-search")
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Row-5.4"); ok {
		t.Fatalf("expected Row-5.4 to be filtered out")
	}

	// Escape clears the query and collapses the search header back to the icon trigger.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if execState.Query != "" {
		t.Fatalf("expected Escape to clear search query, got %q", execState.Query)
	}
	if !execState.Open {
		t.Fatalf("first Escape should collapse search while keeping popover open")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Search models…"); !ok {
		t.Fatalf("expected header to collapse back to search trigger button")
	}

	// Pressing '/' expands empty inline search; clicking clear collapses it again.
	tt.Type("/")
	tt.Frame()
	if execState.Query != "" {
		t.Fatalf("pressing '/' should expand empty search without inserting '/', got %q", execState.Query)
	}
	clearBtn, ok := tt.AccessByRole(ui.RoleButton, "Clear selection")
	if !ok {
		t.Fatalf("expected Clear button while inline search is expanded")
	}
	tt.ClickAt(ui.Point{X: clearBtn.Bounds.X + clearBtn.Bounds.W/2, Y: clearBtn.Bounds.Y + clearBtn.Bounds.H/2})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Search models…"); !ok {
		t.Fatalf("expected Clear button to collapse search header back to icon button")
	}
}

func TestExecutionPanelCrossProviderDuplicateSourceDisambiguation(t *testing.T) {
	execState := &composer.ExecutionState{}
	providers := []composer.ExecutionProvider{
		{ID: "groupset", Label: "GroupSet"},
		{ID: "sample-pro", Label: "Sample Pro (Personal)", Badge: "GP"},
	}
	models := []composer.ExecutionModel{
		{ID: "groupset/sol", Label: "Row-6.2 Sol", ProviderID: "groupset", Provider: "GroupSet", Meta: "1M"},
		{ID: "groupset/sample-flash", Label: "Sample 3.8 Flash", ProviderID: "groupset", Provider: "GroupSet", Meta: "1M"},
		{ID: "gp/sample-flash", Label: "Sample 3.8 Flash", ProviderID: "sample-pro", Provider: "Sample Pro (Personal)", Meta: "1M"},
	}
	providerID := "groupset"
	modelID := "groupset/sol"

	tt := newComposerTester(t, 640, 420, true, func() {
		composer.ExecutionPanel(execState, composer.ExecutionOptions{
			Providers:        providersVal(providers),
			ProviderID:       func() string { return providerID },
			Models:           modelsVal(models),
			ModelID:          func() string { return modelID },
			OnModelChange:    func(id string) { modelID = id },
			OnProviderChange: func(id string) { providerID = id },
		}, 600)
	})

	// Single-provider GroupSet view stays compact without redundant provider prefix.
	if tt.HasText("GroupSet · 1M") {
		t.Fatalf("single-provider GroupSet list should not show provider prefix")
	}

	// Cross-provider search matching duplicate model names disambiguates the unbadged provider.
	execState.Query = "sample"
	execState.Refresh()
	tt.Frame()
	if !tt.HasText("GroupSet · 1M") {
		t.Fatalf("expected duplicate cross-provider result to show GroupSet · 1M")
	}
	if !tt.HasText("GP · 1M") {
		t.Fatalf("expected badged duplicate cross-provider result to show GP · 1M")
	}

	// Cross-provider search matching a unique model name keeps compact capacity only.
	execState.Query = "sol"
	execState.Refresh()
	tt.Frame()
	if tt.HasText("GroupSet · 1M") {
		t.Fatalf("unique cross-provider result without Badge should stay compact (1M)")
	}
	if !tt.HasText("1M") {
		t.Fatalf("expected unique cross-provider result to display 1M")
	}
}

func TestExecutionPanelStarRestoresMetaOnPointerLeave(t *testing.T) {
	execState := &composer.ExecutionState{}
	providers := []composer.ExecutionProvider{
		{ID: "group", Label: "Group"},
	}
	models := []composer.ExecutionModel{
		{ID: "row-extra", Label: "Row-6.2 Extra", ProviderID: "group", Meta: "400k", Favorite: true},
		{ID: "row-terra", Label: "Row-6.1 Terra", ProviderID: "group", Meta: "256k"},
	}
	providerID := "group"
	modelID := "row-extra"

	tt := newComposerTester(t, 640, 420, true, func() {
		composer.ExecutionPanel(execState, composer.ExecutionOptions{
			Providers:     providersVal(providers),
			ProviderID:    func() string { return providerID },
			Models:        modelsVal(models),
			ModelID:       func() string { return modelID },
			OnModelChange: func(id string) { modelID = id },
			OnToggleFavorite: func(id string) {
				for i := range models {
					if models[i].ID == id {
						models[i].Favorite = !models[i].Favorite
					}
				}
			},
		}, 600)
	})

	extra, ok := tt.AccessByRole(ui.RoleListItem, "Row-6.2 Extra")
	if !ok {
		t.Fatal("missing Row-6.2 Extra option")
	}
	terra, ok := tt.AccessByRole(ui.RoleListItem, "Row-6.1 Terra")
	if !ok {
		t.Fatal("missing Row-6.1 Terra option")
	}

	// Click Extra (pointer focus) then move pointer to Terra: Extra must immediately restore 400k.
	tt.ClickAt(ui.Point{X: extra.Bounds.X + extra.Bounds.W/2, Y: extra.Bounds.Y + extra.Bounds.H/2})
	tt.Frame()
	tt.MoveTo(ui.Point{X: terra.Bounds.X + terra.Bounds.W/2, Y: terra.Bounds.Y + terra.Bounds.H/2})
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleButton, "Unfavorite Row-6.2 Extra"); ok {
		t.Fatalf("clicked row should not keep favorite star visible after pointer moves away")
	}
	if !tt.HasText("400k") {
		t.Fatalf("expected 400k capacity spec to restore on Row-6.2 Extra after pointer leave")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Favorite Row-6.1 Terra"); !ok {
		t.Fatalf("expected hovered Row-6.1 Terra row to show favorite star button")
	}
	if tt.HasText("256k") {
		t.Fatalf("expected hovered Row-6.1 Terra row to swap 256k spec for favorite star")
	}

	// Move pointer away and navigate via keyboard Tab: FocusVisible should still expose the star.
	tt.MoveTo(ui.Point{X: 1, Y: 1})
	tt.Frame()
	foundKeyboardStar := false
	for i := 0; i < 12; i++ {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, "Unfavorite Row-6.2 Extra"); ok {
			foundKeyboardStar = true
			break
		}
	}
	if !foundKeyboardStar {
		t.Fatalf("expected keyboard Tab focus on Row-6.2 Extra to expose favorite star button")
	}
}

func TestExecutionPickerAndPanelSiblingKeysIsolated(t *testing.T) {
	stateA := &composer.ExecutionState{}
	stateB := &composer.ExecutionState{}
	panelA := &composer.ExecutionState{}
	panelB := &composer.ExecutionState{}
	models := sampleExecutionModels()
	perms := sampleExecutionPermissions()
	modelA, modelB := "row-5.4", "second-full-4-6"

	tt := newComposerTester(t, 920, 760, true, func() {
		ui.Column().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
			ui.Row().Style(style.Gap(12)).Children(func() {
				composer.ExecutionPicker(stateA, composer.ExecutionOptions{
					Models:        modelsVal(models),
					ModelID:       func() string { return modelA },
					Effort:        prop.Str("high"),
					OnModelChange: func(id string) { modelA = id },
					Permissions:   permsVal(perms),
					PermissionID:  prop.Str("ask"),
				})

				composer.ExecutionPicker(stateB, composer.ExecutionOptions{
					Models:        modelsVal(models),
					ModelID:       func() string { return modelB },
					Effort:        prop.Str("medium"),
					OnModelChange: func(id string) { modelB = id },
					Permissions:   permsVal(perms),
					PermissionID:  prop.Str("readonly"),
				})
			})
			ui.Row().Style(style.Gap(12)).Children(func() {
				composer.ExecutionPanel(panelA, composer.ExecutionOptions{
					Models:  modelsVal(models),
					ModelID: func() string { return modelA },
				}, 320)

				composer.ExecutionPanel(panelB, composer.ExecutionOptions{
					Models:  modelsVal(models),
					ModelID: func() string { return modelB },
				}, 320)
			})
		})
	})

	// Opening picker-a must not open or collide with picker-b.
	trigA, ok := tt.AccessByRole(ui.RoleButton, "Row-5.4 · High · Ask before edits")
	if !ok {
		t.Fatal("missing picker-a trigger")
	}
	tt.ClickAt(ui.Point{X: trigA.Bounds.X + trigA.Bounds.W/2, Y: trigA.Bounds.Y + trigA.Bounds.H/2})
	tt.Frame()
	if !stateA.Open || stateB.Open {
		t.Fatalf("expected stateA.Open=true stateB.Open=false, got %v/%v", stateA.Open, stateB.Open)
	}
	stateA.Close()
	tt.Frame()

	trigB, ok := tt.AccessByRole(ui.RoleButton, "Second Full 4.6 · Medium · Read-only")
	if !ok {
		t.Fatal("missing picker-b trigger")
	}
	tt.ClickAt(ui.Point{X: trigB.Bounds.X + trigB.Bounds.W/2, Y: trigB.Bounds.Y + trigB.Bounds.H/2})
	tt.Frame()
	if stateA.Open || !stateB.Open {
		t.Fatalf("expected stateA.Open=false stateB.Open=true, got %v/%v", stateA.Open, stateB.Open)
	}
}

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

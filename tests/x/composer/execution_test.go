package composer_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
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

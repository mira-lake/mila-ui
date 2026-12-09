package composer_test

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func sampleExecutionModels() []composer.ExecutionModel {
	gptEfforts := []slider.ReasoningLevel{
		{ID: "low", Label: "Low"},
		{ID: "medium", Label: "Medium"},
		{ID: "high", Label: "High"},
		{ID: "xhigh", Label: "Extra High", ShortLabel: "Max", Ultra: true},
	}
	claudeEfforts := []slider.ReasoningLevel{
		{ID: "low", Label: "Low"},
		{ID: "medium", Label: "Medium"},
		{ID: "high", Label: "High"},
		{ID: "max", Label: "Max", Ultra: true},
	}
	return []composer.ExecutionModel{
		{
			ID:               "gpt-5.4",
			Label:            "GPT-5.4",
			ShortLabel:       "GPT-5.4",
			Provider:         "OpenAI",
			Meta:             "1M ctx",
			Icon:             brands.OpenAI(),
			SupportedEfforts: gptEfforts,
			DefaultEffort:    "high",
			SupportsFast:     true,
		},
		{
			ID:               "claude-opus-4-6",
			Label:            "Claude Opus 4.6",
			ShortLabel:       "Opus 4.6",
			Provider:         "Anthropic",
			Meta:             "200k ctx",
			Icon:             brands.Claude(),
			SupportedEfforts: claudeEfforts,
			DefaultEffort:    "high",
			SupportsFast:     true,
		},
		{
			ID:           "gemini-2.5-flash",
			Label:        "Gemini 2.5 Flash",
			ShortLabel:   "Gemini Flash",
			Provider:     "Google",
			Meta:         "Auto reasoning",
			Icon:         brands.Gemini(),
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
			var changes []string
			tt := newComposerTester(820, 560, false, func(c *ui.Context) {
				options := composer.ExecutionOptions{
					Models: models, ModelID: models[0].ID, Effort: effort,
					ReduceMotion: true,
					OnEffortChange: func(id string) {
						effort = id
						changes = append(changes, id)
					},
				}
				if placement == "panel" {
					composer.ExecutionPanel(c, &state, options, 0)
				} else {
					composer.ExecutionPicker(c, &state, options)
				}
			})
			if placement == "popover" {
				if err := tt.Click("GPT-5.4 · Low"); err != nil {
					t.Fatalf("open execution picker: %v", err)
				}
			}

			track := executionReasoningTrack(t, tt)
			y := track.Y + track.H/2
			// Stay off the track while moving to exercise capture.
			outsideY := track.Y - 12
			tt.Press(track.X+1, y)
			tt.Frame()
			stops := []string{"medium", "high", "xhigh"}
			for i, id := range stops {
				x := track.X + track.W*float32(i+1)/3
				if i == len(stops)-1 {
					x--
				}
				tt.Move(x, outsideY)
				tt.Frame()
				if effort != id || !slices.Equal(changes, stops[:i+1]) {
					t.Fatalf("drag to %q: effort = %q, callbacks = %v, want %v", id, effort, changes, stops[:i+1])
				}
			}
			tt.Release(track.X+track.W-1, outsideY)
			tt.Move(track.X+1, y)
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
			var changes []string
			tt := newComposerTester(820, 560, false, func(c *ui.Context) {
				composer.ExecutionPanel(c, &state, composer.ExecutionOptions{
					Models: models, ModelID: modelID, Effort: effort,
					Disabled: disabled, ReduceMotion: true,
					OnEffortChange: func(id string) {
						effort = id
						changes = append(changes, id)
					},
				}, 0)
			})
			track := executionReasoningTrack(t, tt)
			y := track.Y + track.H/2
			tt.Press(track.X+track.W/3, y)
			if effort != "medium" {
				t.Fatalf("begin drag: effort = %q, want medium", effort)
			}

			if change == "model" {
				modelID = models[1].ID
			} else {
				disabled = true
			}
			effort = "high"
			tt.Frame()
			// Re-enable before pointer-up to verify that the old press was retired.
			disabled = false
			tt.Frame()
			track = executionReasoningTrack(t, tt)
			x, y := track.X+track.W-1, track.Y+track.H/2
			tt.Move(x, y)
			tt.Release(x, y)
			if effort != "high" || !slices.Equal(changes, []string{"medium"}) {
				t.Fatalf("stale drag after %s change: effort = %q, callbacks = %v", change, effort, changes)
			}

			tt.Press(track.X+2*track.W/3, y)
			tt.Move(x, y)
			tt.Release(x, y)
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

func executionReasoningTrack(t *testing.T, tt *ui.Tester) ui.Rect {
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
	modelID := "gpt-5.4"
	effort := "high"
	fast := false
	permID := "ask"

	tt := newComposerTester(820, 560, false, func(c *ui.Context) {
		ui.Row(c).FillWidth().Justify(ui.End).Children(func() {
			c.Key("exec")
			composer.ExecutionPicker(c, execState, composer.ExecutionOptions{
				Models:             models,
				ModelID:            modelID,
				OnModelChange:      func(id string) { modelID = id },
				Effort:             effort,
				OnEffortChange:     func(id string) { effort = id },
				Fast:               fast,
				OnFastChange:       func(v bool) { fast = v },
				Permissions:        perms,
				PermissionID:       permID,
				OnPermissionChange: func(id string) { permID = id },
			})
		})
	})

	// Open the popover by clicking the trigger capsule.
	trigger, ok := tt.AccessByRole(ui.RoleButton, "GPT-5.4 · High · Ask before edits")
	if !ok {
		t.Fatalf("missing execution picker trigger")
	}
	tt.ClickAt(trigger.Bounds.X+trigger.Bounds.W/2, trigger.Bounds.Y+trigger.Bounds.H/2)
	tt.Frame()
	if !execState.Open {
		t.Fatalf("expected execution picker popover to open")
	}

	// Search input should filter models and Enter should select the matched model
	// without closing the panel so effort/fast/permission stay editable.
	search, ok := tt.Access("Search models…")
	if !ok {
		t.Fatalf("missing model search input inside popover")
	}
	tt.ClickAt(search.Bounds.X+search.Bounds.W/2, search.Bounds.Y+search.Bounds.H/2)
	tt.Type("claude")
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleOption, "Claude Opus 4.6"); !ok {
		t.Fatalf("expected Claude Opus 4.6 to match search")
	}
	if _, ok := tt.AccessByRole(ui.RoleOption, "GPT-5.4"); ok {
		t.Fatalf("expected GPT-5.4 to be filtered out")
	}

	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if modelID != "claude-opus-4-6" {
		t.Fatalf("Enter on filtered search: got modelID=%q want claude-opus-4-6", modelID)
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
	modelID := "gpt-5.4"
	effort := "high"
	fast := false
	permID := "readonly"

	tt := newComposerTester(820, 560, true, func(c *ui.Context) {
		ui.Row(c).FillWidth().Justify(ui.End).Children(func() {
			c.Key("exec")
			composer.ExecutionPicker(c, execState, composer.ExecutionOptions{
				Models:        models,
				ModelID:       modelID,
				OnModelChange: func(id string) { modelID = id },
				Effort:        effort,
				OnEffortChange: func(id string) {
					effort = id
				},
				Fast:         fast,
				OnFastChange: func(v bool) { fast = v },
				Permissions:  perms,
				PermissionID: permID,
				OnPermissionChange: func(id string) {
					permID = id
				},
			})
		})
	})

	// Toggle Fast switch — must not change effort.
	fastSw, ok := tt.AccessByRole(ui.RoleSwitch, "Fast")
	if !ok {
		t.Fatalf("missing Fast switch")
	}
	tt.ClickAt(fastSw.Bounds.X+fastSw.Bounds.W/2, fastSw.Bounds.Y+fastSw.Bounds.H/2)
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
	tt.ClickAt(ultraBtn.Bounds.X+ultraBtn.Bounds.W/2, ultraBtn.Bounds.Y+ultraBtn.Bounds.H/2)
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
	tt.ClickAt(fullRadio.Bounds.X+fullRadio.Bounds.W/2, fullRadio.Bounds.Y+fullRadio.Bounds.H/2)
	tt.Frame()
	if permID != "full" {
		t.Fatalf("expected permID full, got %q", permID)
	}

	// Switching to a model with no reasoning stops and no Fast support disables Fast
	// and shows the calm automatic reasoning message.
	geminiOpt, ok := tt.AccessByRole(ui.RoleOption, "Gemini 2.5 Flash")
	if !ok {
		t.Fatalf("missing Gemini 2.5 Flash option")
	}
	tt.ClickAt(geminiOpt.Bounds.X+geminiOpt.Bounds.W/2, geminiOpt.Bounds.Y+geminiOpt.Bounds.H/2)
	tt.Frame()
	if modelID != "gemini-2.5-flash" {
		t.Fatalf("expected gemini-2.5-flash, got %q", modelID)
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
			modelID := "gpt-5.4"
			effort := "medium"
			fast := false
			permID := "ask"

			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).FillWidth().Padding(16).Children(func() {
					c.Key("standalone-panel")
					composer.ExecutionPanel(c, execState, composer.ExecutionOptions{
						Models:             models,
						ModelID:            modelID,
						OnModelChange:      func(id string) { modelID = id },
						Effort:             effort,
						OnEffortChange:     func(id string) { effort = id },
						Fast:               fast,
						OnFastChange:       func(v bool) { fast = v },
						Permissions:        perms,
						PermissionID:       permID,
						OnPermissionChange: func(id string) { permID = id },
					}, tc.width)
				})
			}, tc.winW, 600)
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
			tt.ClickAt(radio.Bounds.X+radio.Bounds.W/2, radio.Bounds.Y+radio.Bounds.H/2)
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
	modelID := "gpt-5.4"
	effort := "high"
	fast := true
	permID := "ask"
	disabled := false

	tt := newComposerTester(760, 560, false, func(c *ui.Context) {
		c.Key("composer")
		composer.Composer(c, state, composer.Options{
			Disabled: disabled,
			Toolbar: composer.ToolbarOptions{
				Actions: []composer.ToolbarAction{
					{ID: "plan", Label: "Plan mode", ShortLabel: "Plan", Icon: icons.Compass(), IsPlanMode: true, Pinnable: true},
				},
				Execution: composer.ExecutionOptions{
					Models:             models,
					ModelID:            modelID,
					OnModelChange:      func(id string) { modelID = id },
					Effort:             effort,
					OnEffortChange:     func(id string) { effort = id },
					Fast:               fast,
					OnFastChange:       func(v bool) { fast = v },
					Permissions:        perms,
					PermissionID:       permID,
					OnPermissionChange: func(id string) { permID = id },
				},
				Context: composer.ContextOptions{State: ctxState},
			},
			OnSubmit: func(composer.SubmitEvent) {},
		})
	})

	plusBtn, ok := tt.AccessByRole(ui.RoleButton, "More actions")
	if !ok {
		t.Fatalf("missing leading plus menu button")
	}
	execBtn, ok := tt.AccessByRole(ui.RoleButton, "GPT-5.4 · High · Fast · Ask before edits")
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
	tt.ClickAt(execBtn.Bounds.X+execBtn.Bounds.W/2, execBtn.Bounds.Y+execBtn.Bounds.H/2)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleSlider, "Reasoning effort"); !ok {
		t.Fatalf("expected ReasoningSlider in opened toolbar ExecutionPicker popover")
	}

	// Disabling Composer closes the popover and disables the trigger.
	disabled = true
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleSlider, "Reasoning effort"); ok {
		t.Fatalf("disabling Composer should close ExecutionPicker popover")
	}
}

func TestExecutionPanelProviderRailFavoritesAndGlobalSearch(t *testing.T) {
	providers := []composer.ExecutionProvider{
		{ID: "codex", Label: "Codex", Icon: brands.OpenAI()},
		{ID: "claude", Label: "Claude", Icon: brands.Claude()},
		{ID: "opencode", Label: "OpenCode", Icon: brands.OpenCode()},
		{ID: "gemini-ultra", Label: "Gemini Ultra", Badge: "GU", Icon: brands.Gemini()},
	}
	favorites := map[string]bool{
		"gpt-6.2-sol":   true,
		"gemini-4-neon": true,
	}
	buildModels := func() []composer.ExecutionModel {
		return []composer.ExecutionModel{
			{ID: "gpt-6.2-sol", Label: "GPT-6.2 Sol", ProviderID: "codex", Provider: "Codex", Icon: brands.OpenAI(), Favorite: favorites["gpt-6.2-sol"]},
			{ID: "gpt-6.2-astra", Label: "GPT-6.2 Astra", ProviderID: "codex", Provider: "Codex", Icon: brands.OpenAI(), Favorite: favorites["gpt-6.2-astra"]},
			{ID: "claude-opus-5-5", Label: "Claude Opus 5.5", ProviderID: "claude", Provider: "Claude", Icon: brands.Claude(), Favorite: favorites["claude-opus-5-5"]},
			{ID: "opencode-glm-5.3", Label: "GLM-5.3", ProviderID: "opencode", Provider: "OpenCode", Icon: brands.OpenCode(), Favorite: favorites["opencode-glm-5.3"]},
			{ID: "opencode-ds-4.1", Label: "DeepSeek V4.1", ProviderID: "opencode", Provider: "OpenCode", Icon: brands.OpenCode(), Favorite: favorites["opencode-ds-4.1"]},
			{ID: "gemini-4-neon", Label: "Gemini 4 Neon", ProviderID: "gemini-ultra", Provider: "Gemini Ultra", Icon: brands.Gemini(), Favorite: favorites["gemini-4-neon"]},
		}
	}

	execState := &composer.ExecutionState{}
	modelID := "gpt-6.2-sol"
	var lastProvider string

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).FillWidth().Padding(16).Children(func() {
			c.Key("panel-providers")
			composer.ExecutionPanel(c, execState, composer.ExecutionOptions{
				Providers:        providers,
				OnProviderChange: func(id string) { lastProvider = id },
				Models:           buildModels(),
				ModelID:          modelID,
				OnModelChange:    func(id string) { modelID = id },
				OnToggleFavorite: func(id string) { favorites[id] = !favorites[id] },
			}, 0)
		})
	}, 660, 520)
	tt.SetLocale("en")
	tt.Frame()

	// Initial scope follows the active model's provider ("codex").
	if _, ok := tt.AccessByRole(ui.RoleOption, "GPT-6.2 Sol"); !ok {
		t.Fatalf("expected Codex model GPT-6.2 Sol visible in initial scope")
	}
	if _, ok := tt.AccessByRole(ui.RoleOption, "GLM-5.3"); ok {
		t.Fatalf("OpenCode model GLM-5.3 should not appear under Codex provider tab")
	}

	// Switch to OpenCode in the vertical provider rail.
	ocBtn, ok := tt.AccessByRole(ui.RoleButton, "OpenCode")
	if !ok {
		t.Fatalf("missing OpenCode button in provider rail")
	}
	tt.ClickAt(ocBtn.Bounds.X+ocBtn.Bounds.W/2, ocBtn.Bounds.Y+ocBtn.Bounds.H/2)
	tt.Frame()
	if lastProvider != "opencode" {
		t.Fatalf("expected OnProviderChange(opencode), got %q", lastProvider)
	}
	if _, ok := tt.AccessByRole(ui.RoleOption, "GLM-5.3"); !ok {
		t.Fatalf("expected GLM-5.3 under OpenCode provider tab")
	}
	if _, ok := tt.AccessByRole(ui.RoleOption, "GPT-6.2 Sol"); ok {
		t.Fatalf("Codex model should not appear under OpenCode tab when search is empty")
	}

	// Global search spans all providers even while OpenCode tab is active.
	search, ok := tt.Access("Search models…")
	if !ok {
		t.Fatalf("missing search input")
	}
	tt.ClickAt(search.Bounds.X+search.Bounds.W/2, search.Bounds.Y+search.Bounds.H/2)
	tt.Type("opus")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleOption, "Claude Opus 5.5"); !ok {
		t.Fatalf("global search from OpenCode tab failed to match Claude Opus 5.5")
	}

	// Switch to Favorites tab (clears search) and unstar Gemini 4 Neon.
	favBtn, ok := tt.AccessByRole(ui.RoleButton, "Favorites")
	if !ok {
		t.Fatalf("missing Favorites button in provider rail")
	}
	tt.ClickAt(favBtn.Bounds.X+favBtn.Bounds.W/2, favBtn.Bounds.Y+favBtn.Bounds.H/2)
	tt.Frame()
	geminiOpt, ok := tt.AccessByRole(ui.RoleOption, "Gemini 4 Neon")
	if !ok {
		t.Fatalf("expected starred Gemini 4 Neon in Favorites view")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Unfavorite Gemini 4 Neon"); ok {
		t.Fatalf("star button should stay hidden at rest so right-aligned specs stay crisp")
	}
	tt.Move(geminiOpt.Bounds.X+geminiOpt.Bounds.W/2, geminiOpt.Bounds.Y+geminiOpt.Bounds.H/2)
	tt.Frame()
	unpinBtn, ok := tt.AccessByRole(ui.RoleButton, "Unfavorite Gemini 4 Neon")
	if !ok {
		t.Fatalf("missing unstar button on hovered favorited model row")
	}
	tt.ClickAt(unpinBtn.Bounds.X+unpinBtn.Bounds.W/2, unpinBtn.Bounds.Y+unpinBtn.Bounds.H/2)
	tt.Frame()
	if favorites["gemini-4-neon"] {
		t.Fatalf("expected clicking unstar button to remove gemini-4-neon from favorites")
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
	modelID := "gpt-6.2-sol"
	effort := "high"
	permID := "ask"

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		models := []composer.ExecutionModel{
			{
				ID:               "gpt-6.2-sol",
				Label:            "GPT-6.2 Sol",
				SupportedEfforts: efforts,
				SupportsFast:     true,
			},
			{
				ID:               "kimi-standard",
				Label:            "Kimi Standard",
				SupportedEfforts: efforts,
				RenderLevel: func(ctx composer.ExecutionLevelContext) {
					modelOverrideCalls++
					c.Key("kimi-night-sky")
					ui.ButtonBase(c).Size(140, 24).Label("Kimi Night Sky Ultra").OnClick(func() {
						ctx.OnSelect("ultra")
					})
				},
			},
		}
		ui.Column(c).FillWidth().Padding(16).Children(func() {
			c.Key("panel-4perm-custom")
			composer.ExecutionPanel(c, execState, composer.ExecutionOptions{
				Models:             models,
				ModelID:            modelID,
				OnModelChange:      func(id string) { modelID = id },
				Effort:             effort,
				OnEffortChange:     func(id string) { effort = id },
				Permissions:        perms,
				PermissionID:       permID,
				OnPermissionChange: func(id string) { permID = id },
				RenderLevel: func(ctx composer.ExecutionLevelContext) {
					customRendererCalls++
					c.Key("custom-level-block")
					ui.Row(c).Gap(6).Children(func() {
						for _, lvl := range ctx.Levels {
							l := lvl
							c.Key(l.ID)
							ui.ButtonBase(c).Size(72, 24).Label("Custom " + l.Label).OnClick(func() {
								ctx.OnSelect(l.ID)
							})
						}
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
	tt.ClickAt(customUltra.Bounds.X+customUltra.Bounds.W/2, customUltra.Bounds.Y+customUltra.Bounds.H/2)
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
	tt.ClickAt(autoTile.Bounds.X+autoTile.Bounds.W/2, autoTile.Bounds.Y+autoTile.Bounds.H/2)
	tt.Frame()
	if permID != "auto-review" {
		t.Fatalf("clicking Auto Review tile: got permID=%q want auto-review", permID)
	}

	// Per-model ExecutionModel.RenderLevel overrides ExecutionOptions.RenderLevel.
	kimiOpt, ok := tt.AccessByRole(ui.RoleOption, "Kimi Standard")
	if !ok {
		t.Fatalf("missing Kimi Standard option")
	}
	tt.ClickAt(kimiOpt.Bounds.X+kimiOpt.Bounds.W/2, kimiOpt.Bounds.Y+kimiOpt.Bounds.H/2)
	tt.Frame()
	if modelOverrideCalls == 0 {
		t.Fatalf("expected per-model RenderLevel override to be invoked")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Kimi Night Sky Ultra"); !ok {
		t.Fatalf("missing per-model custom level control")
	}
}

func TestExecutionPanelProviderRailOverflowScroll(t *testing.T) {
	providers := []composer.ExecutionProvider{
		{ID: "p1", Label: "Codex", Icon: brands.OpenAI()},
		{ID: "p2", Label: "Claude", Icon: brands.Claude()},
		{ID: "p3", Label: "OpenCode", Icon: brands.OpenCode()},
		{ID: "p4", Label: "Gemini GP", Badge: "GP", Icon: brands.Gemini()},
		{ID: "p5", Label: "Gemini GU", Badge: "GU", Icon: brands.Gemini()},
		{ID: "p6", Label: "Kimi", Icon: brands.Kimi()},
		{ID: "p7", Label: "Qwen", Icon: brands.Qwen()},
		{ID: "p8", Label: "Volcengine", Icon: brands.Volcengine()},
		{ID: "p9", Label: "Codex Work", Badge: "CW", Icon: brands.OpenAI()},
		{ID: "p10", Label: "Claude Team", Badge: "CT", Icon: brands.Claude()},
		{ID: "p11", Label: "Gemini Vertex", Badge: "GV", Icon: brands.Gemini()},
	}
	models := []composer.ExecutionModel{
		{ID: "m1", Label: "GPT-6.2 Sol", ProviderID: "p1", Icon: brands.OpenAI(), Favorite: true},
		{ID: "m2", Label: "GPT-6.2 Astra", ProviderID: "p1", Icon: brands.OpenAI()},
		{ID: "m11", Label: "Gemini 4 Vertex", ProviderID: "p11", Icon: brands.Gemini()},
	}

	execState := &composer.ExecutionState{}
	providerID := "p1"
	modelID := "m1"

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).FillWidth().Padding(16).Children(func() {
			c.Key("panel-overflow")
			composer.ExecutionPanel(c, execState, composer.ExecutionOptions{
				Providers:        providers,
				ProviderID:       providerID,
				OnProviderChange: func(id string) { providerID = id },
				Models:           models,
				ModelID:          modelID,
				OnModelChange:    func(id string) { modelID = id },
				OnToggleFavorite: func(string) {},
				ReduceMotion:     true,
			}, 600)
		})
	}, 660, 480)
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Hover the leftmost provider rail to reveal the bottom micro-nudge chevron.
	p1Btn, ok := tt.AccessByRole(ui.RoleButton, "Codex")
	if !ok {
		t.Fatalf("missing Codex provider button")
	}
	tt.Move(p1Btn.Bounds.X+p1Btn.Bounds.W/2, p1Btn.Bounds.Y+p1Btn.Bounds.H/2)
	tt.Frame()

	downBtn, ok := tt.AccessByRole(ui.RoleButton, "Scroll providers down")
	if !ok {
		t.Fatalf("expected Scroll providers down micro-arrow on hovered 11-provider rail")
	}
	tt.ClickAt(downBtn.Bounds.X+downBtn.Bounds.W/2, downBtn.Bounds.Y+downBtn.Bounds.H/2)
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
	tt.Frame()
	tt.Frame()
	p11Btn, ok := tt.AccessByRole(ui.RoleButton, "Gemini Vertex")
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
			local := mode.local && !mode.midway
			var levelRendered, levelReduced bool
			tt := ui.NewTesterWith(func(c *ui.Context) {
				composer.ExecutionPanel(c, &state, composer.ExecutionOptions{
					Providers: providers, ProviderID: active, Models: models, ModelID: active, ReduceMotion: local,
					RenderLevel: func(level composer.ExecutionLevelContext) {
						levelRendered, levelReduced = true, level.ReduceMotion
						ui.Box(c).Height(56)
					},
				}, 600)
			}, 660, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: mode.system && !mode.midway}})
			tt.SetLocale("en")
			tt.Advance(time.Second)
			firstProvider, ok := tt.AccessByRole(ui.RoleButton, active)
			if !ok {
				t.Fatal("missing initial provider")
			}
			tt.Move(firstProvider.Bounds.X+firstProvider.Bounds.W/2, firstProvider.Bounds.Y+firstProvider.Bounds.H/2)
			active = providers[len(providers)-1].ID
			levelRendered = false
			tt.Frame()
			if mode.midway {
				tt.Advance(65 * time.Millisecond)
				levelRendered = false
				if mode.system {
					tt.SetPreferences(ui.Preferences{ReduceMotion: true})
				} else {
					local = true
					tt.Frame()
				}
			}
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
			tt := newComposerTester(780, 590, false, func(c *ui.Context) {
				opts := composer.ExecutionOptions{
					Models: []composer.ExecutionModel{model}, ModelID: "atlas",
					Effort: tc.effort, Speed: tc.speed, Fast: tc.fast, FastLabel: "Quick",
					OnSpeedChange:  func(string) { callbacks++ },
					OnFastChange:   func(bool) { callbacks++ },
					OnEffortChange: func(string) { callbacks++ },
					ReduceMotion:   true,
					RenderLevel:    func(ctx composer.ExecutionLevelContext) { level = ctx },
				}
				ui.Row(c).Children(func() {
					c.Key("speed-picker")
					composer.ExecutionPicker(c, &picker, opts)
				})
				c.Key("speed-panel")
				composer.ExecutionPanel(c, &panel, opts, 520)
			})
			neutral, ok := tt.AccessByRole(ui.RoleButton, "Atlas")
			if !ok {
				t.Fatal("missing neutral picker trigger")
			}

			model.SupportedSpeeds = tc.modes
			model.DefaultSpeed = tc.defaultSpeed
			model.SupportsFast = tc.supportsFast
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
	gptSpeeds := []composer.ExecutionSpeedMode{
		{ID: "standard", Label: "Standard", Speed: slider.ReasoningSpeedStandard},
		{ID: "fast", Label: "Fast", Speed: slider.ReasoningSpeedFast},
		{ID: "ultrafast", Label: "Ultrafast", Speed: slider.ReasoningSpeedUltrafast},
	}
	models := []composer.ExecutionModel{
		{
			ID:               "gpt-6.2-sol",
			Label:            "GPT-6.2 Sol",
			ShortLabel:       "GPT-6.2 Sol",
			Provider:         "Codex",
			Meta:             "1M ctx",
			Icon:             brands.OpenAI(),
			SupportedEfforts: sampleExecutionModels()[0].SupportedEfforts,
			DefaultEffort:    "high",
			SupportedSpeeds:  gptSpeeds,
			DefaultSpeed:     "standard",
		},
	}
	effort := "high"
	speedID := "standard"
	var lastFast bool
	var ctxSpeed slider.ReasoningSpeed
	var events []string
	adopt := false

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		opts := composer.ExecutionOptions{
			Models:         models,
			ModelID:        "gpt-6.2-sol",
			Effort:         effort,
			OnEffortChange: func(id string) { effort = id },
			Speed:          speedID,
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
				}
			},
			ReduceMotion: true,
			RenderLevel: func(ctx composer.ExecutionLevelContext) {
				ctxSpeed = ctx.Speed
				val := ctx.SelectedID
				c.Key("test-slider")
				slider.ReasoningSlider(c, &val, ctx.Levels, slider.ReasoningSliderOptions{
					Label:        "Effort",
					Speed:        ctx.Speed,
					ReduceMotion: true,
					OnChange:     ctx.OnSelect,
				})
			},
		}
		ui.Column(c).FillWidth().Padding(12).Gap(12).Children(func() {
			c.Key("picker-speed")
			composer.ExecutionPicker(c, pickerState, opts)
			c.Key("panel-speed")
			composer.ExecutionPanel(c, execState, opts, 520)
		})
	}, 620, 440)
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
	tt.ClickAt(ultraSwitch.Bounds.X+ultraSwitch.Bounds.W/2, ultraSwitch.Bounds.Y+ultraSwitch.Bounds.H/2)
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
	if _, ok := tt.AccessByRole(ui.RoleButton, "GPT-6.2 Sol · High · Ultrafast"); !ok {
		t.Fatalf("expected trigger accessible label to reflect Ultrafast speed tier")
	}

	// 3. Clicking the active Ultrafast switch again toggles off cleanly back to Standard.
	ultraSwitch, _ = tt.AccessByRole(ui.RoleSwitch, "Ultrafast")
	tt.ClickAt(ultraSwitch.Bounds.X+ultraSwitch.Bounds.W/2, ultraSwitch.Bounds.Y+ultraSwitch.Bounds.H/2)
	tt.Frame()
	if speedID != "standard" || lastFast || ctxSpeed != slider.ReasoningSpeedStandard {
		t.Fatalf("expected toggling active Ultrafast off to reset to Standard: speedID=%q lastFast=%v ctxSpeed=%v", speedID, lastFast, ctxSpeed)
	}
}

func TestExecutionPickerTypeToSearchAndHeaderCollapse(t *testing.T) {
	execState := &composer.ExecutionState{}
	models := sampleExecutionModels()
	perms := sampleExecutionPermissions()
	modelID := "gpt-5.4"
	effort := "high"
	permID := "ask"

	tt := newComposerTester(820, 560, true, func(c *ui.Context) {
		ui.Row(c).FillWidth().Justify(ui.End).Children(func() {
			c.Key("exec")
			composer.ExecutionPicker(c, execState, composer.ExecutionOptions{
				Models:             models,
				ModelID:            modelID,
				OnModelChange:      func(id string) { modelID = id },
				Effort:             effort,
				OnEffortChange:     func(id string) { effort = id },
				Permissions:        perms,
				PermissionID:       permID,
				OnPermissionChange: func(id string) { permID = id },
			})
		})
	})

	// Open the popover; header starts collapsed with a compact search icon button.
	trigger, ok := tt.AccessByRole(ui.RoleButton, "GPT-5.4 · High · Ask before edits")
	if !ok {
		t.Fatalf("missing execution picker trigger")
	}
	tt.ClickAt(trigger.Bounds.X+trigger.Bounds.W/2, trigger.Bounds.Y+trigger.Bounds.H/2)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Search models…"); !ok {
		t.Fatalf("expected collapsed header to expose compact search trigger button")
	}

	// Typing directly after opening the popover auto-expands inline search without clicking the icon.
	tt.Type("gemini")
	tt.Frame()
	if execState.Query != "gemini" {
		t.Fatalf("expected type-to-search query=gemini, got %q", execState.Query)
	}
	if _, ok := tt.AccessByRole(ui.RoleOption, "Gemini 2.5 Flash"); !ok {
		t.Fatalf("expected Gemini 2.5 Flash to match type-to-search")
	}
	if _, ok := tt.AccessByRole(ui.RoleOption, "GPT-5.4"); ok {
		t.Fatalf("expected GPT-5.4 to be filtered out")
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
	tt.ClickAt(clearBtn.Bounds.X+clearBtn.Bounds.W/2, clearBtn.Bounds.Y+clearBtn.Bounds.H/2)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Search models…"); !ok {
		t.Fatalf("expected Clear button to collapse search header back to icon button")
	}
}

func TestExecutionPanelCrossProviderDuplicateSourceDisambiguation(t *testing.T) {
	execState := &composer.ExecutionState{}
	providers := []composer.ExecutionProvider{
		{ID: "opencode", Label: "OpenCode"},
		{ID: "gemini-pro", Label: "Gemini Pro (Personal)", Badge: "GP"},
	}
	models := []composer.ExecutionModel{
		{ID: "opencode/sol", Label: "GPT-6.2 Sol", ProviderID: "opencode", Provider: "OpenCode", Meta: "1M"},
		{ID: "opencode/gemini-flash", Label: "Gemini 3.8 Flash", ProviderID: "opencode", Provider: "OpenCode", Meta: "1M"},
		{ID: "gp/gemini-flash", Label: "Gemini 3.8 Flash", ProviderID: "gemini-pro", Provider: "Gemini Pro (Personal)", Meta: "1M"},
	}
	providerID := "opencode"
	modelID := "opencode/sol"

	tt := newComposerTester(640, 420, true, func(c *ui.Context) {
		composer.ExecutionPanel(c, execState, composer.ExecutionOptions{
			Providers:        providers,
			ProviderID:       providerID,
			Models:           models,
			ModelID:          modelID,
			OnModelChange:    func(id string) { modelID = id },
			OnProviderChange: func(id string) { providerID = id },
		}, 600)
	})

	// Single-provider OpenCode view stays compact without redundant provider prefix.
	if tt.HasText("OpenCode · 1M") {
		t.Fatalf("single-provider OpenCode list should not show provider prefix")
	}

	// Cross-provider search matching duplicate model names disambiguates the unbadged provider.
	execState.Query = "gemini"
	tt.Frame()
	if !tt.HasText("OpenCode · 1M") {
		t.Fatalf("expected duplicate cross-provider result to show OpenCode · 1M")
	}
	if !tt.HasText("GP · 1M") {
		t.Fatalf("expected badged duplicate cross-provider result to show GP · 1M")
	}

	// Cross-provider search matching a unique model name keeps compact capacity only.
	execState.Query = "sol"
	tt.Frame()
	if tt.HasText("OpenCode · 1M") {
		t.Fatalf("unique cross-provider result without Badge should stay compact (1M)")
	}
	if !tt.HasText("1M") {
		t.Fatalf("expected unique cross-provider result to display 1M")
	}
}

func TestExecutionPanelStarRestoresMetaOnPointerLeave(t *testing.T) {
	execState := &composer.ExecutionState{}
	providers := []composer.ExecutionProvider{
		{ID: "codex", Label: "Codex"},
	}
	models := []composer.ExecutionModel{
		{ID: "gpt-astra", Label: "GPT-6.2 Astra", ProviderID: "codex", Meta: "400k", Favorite: true},
		{ID: "gpt-terra", Label: "GPT-6.1 Terra", ProviderID: "codex", Meta: "256k"},
	}
	providerID := "codex"
	modelID := "gpt-astra"

	tt := newComposerTester(640, 420, true, func(c *ui.Context) {
		composer.ExecutionPanel(c, execState, composer.ExecutionOptions{
			Providers:     providers,
			ProviderID:    providerID,
			Models:        models,
			ModelID:       modelID,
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

	astra, ok := tt.AccessByRole(ui.RoleOption, "GPT-6.2 Astra")
	if !ok {
		t.Fatal("missing GPT-6.2 Astra option")
	}
	terra, ok := tt.AccessByRole(ui.RoleOption, "GPT-6.1 Terra")
	if !ok {
		t.Fatal("missing GPT-6.1 Terra option")
	}

	// Click Astra (pointer focus) then move pointer to Terra: Astra must immediately restore 400k.
	tt.ClickAt(astra.Bounds.X+astra.Bounds.W/2, astra.Bounds.Y+astra.Bounds.H/2)
	tt.Frame()
	tt.Move(terra.Bounds.X+terra.Bounds.W/2, terra.Bounds.Y+terra.Bounds.H/2)
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleButton, "Unfavorite GPT-6.2 Astra"); ok {
		t.Fatalf("clicked row should not keep favorite star visible after pointer moves away")
	}
	if !tt.HasText("400k") {
		t.Fatalf("expected 400k capacity spec to restore on GPT-6.2 Astra after pointer leave")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Favorite GPT-6.1 Terra"); !ok {
		t.Fatalf("expected hovered GPT-6.1 Terra row to show favorite star button")
	}
	if tt.HasText("256k") {
		t.Fatalf("expected hovered GPT-6.1 Terra row to swap 256k spec for favorite star")
	}

	// Move pointer away and navigate via keyboard Tab: FocusVisible should still expose the star.
	tt.Move(1, 1)
	tt.Frame()
	foundKeyboardStar := false
	for i := 0; i < 12; i++ {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, "Unfavorite GPT-6.2 Astra"); ok {
			foundKeyboardStar = true
			break
		}
	}
	if !foundKeyboardStar {
		t.Fatalf("expected keyboard Tab focus on GPT-6.2 Astra to expose favorite star button")
	}
}

func TestExecutionPickerAndPanelSiblingKeysIsolated(t *testing.T) {
	stateA := &composer.ExecutionState{}
	stateB := &composer.ExecutionState{}
	panelA := &composer.ExecutionState{}
	panelB := &composer.ExecutionState{}
	models := sampleExecutionModels()
	perms := sampleExecutionPermissions()
	modelA, modelB := "gpt-5.4", "claude-opus-4-6"

	tt := newComposerTester(920, 760, true, func(c *ui.Context) {
		ui.Column(c).FillWidth().Gap(12).Children(func() {
			ui.Row(c).Gap(12).Children(func() {
				c.Key("picker-a")
				composer.ExecutionPicker(c, stateA, composer.ExecutionOptions{
					Models:        models,
					ModelID:       modelA,
					Effort:        "high",
					OnModelChange: func(id string) { modelA = id },
					Permissions:   perms,
					PermissionID:  "ask",
				})
				c.Key("picker-b")
				composer.ExecutionPicker(c, stateB, composer.ExecutionOptions{
					Models:        models,
					ModelID:       modelB,
					Effort:        "medium",
					OnModelChange: func(id string) { modelB = id },
					Permissions:   perms,
					PermissionID:  "readonly",
				})
			})
			ui.Row(c).Gap(12).Children(func() {
				c.Key("panel-a")
				composer.ExecutionPanel(c, panelA, composer.ExecutionOptions{
					Models:  models,
					ModelID: modelA,
				}, 320)
				c.Key("panel-b")
				composer.ExecutionPanel(c, panelB, composer.ExecutionOptions{
					Models:  models,
					ModelID: modelB,
				}, 320)
			})
		})
	})

	// Opening picker-a must not open or collide with picker-b.
	trigA, ok := tt.AccessByRole(ui.RoleButton, "GPT-5.4 · High · Ask before edits")
	if !ok {
		t.Fatal("missing picker-a trigger")
	}
	tt.ClickAt(trigA.Bounds.X+trigA.Bounds.W/2, trigA.Bounds.Y+trigA.Bounds.H/2)
	tt.Frame()
	if !stateA.Open || stateB.Open {
		t.Fatalf("expected stateA.Open=true stateB.Open=false, got %v/%v", stateA.Open, stateB.Open)
	}
	stateA.Close()
	tt.Frame()

	trigB, ok := tt.AccessByRole(ui.RoleButton, "Claude Opus 4.6 · Medium · Read-only")
	if !ok {
		t.Fatal("missing picker-b trigger")
	}
	tt.ClickAt(trigB.Bounds.X+trigB.Bounds.W/2, trigB.Bounds.Y+trigB.Bounds.H/2)
	tt.Frame()
	if stateA.Open || !stateB.Open {
		t.Fatalf("expected stateA.Open=false stateB.Open=true, got %v/%v", stateA.Open, stateB.Open)
	}
}

func TestExecutionPanelEscapeHierarchyAndCustomRenderLevelEditor(t *testing.T) {
	execState := &composer.ExecutionState{}
	models := sampleExecutionModels()
	perms := sampleExecutionPermissions()
	modelID := "gpt-5.4"
	customBudget := ""

	tt := newComposerTester(820, 560, true, func(c *ui.Context) {
		ui.Row(c).FillWidth().Justify(ui.End).Children(func() {
			c.Key("exec-custom")
			composer.ExecutionPicker(c, execState, composer.ExecutionOptions{
				Models:        models,
				ModelID:       modelID,
				Effort:        "high",
				OnModelChange: func(id string) { modelID = id },
				Permissions:   perms,
				PermissionID:  "ask",
				RenderLevel: func(_ composer.ExecutionLevelContext) {
					ui.TextInputBase(c, &customBudget).Height(28).Label("Custom budget")
				},
			})
		})
	})

	trig, ok := tt.AccessByRole(ui.RoleButton, "GPT-5.4 · High · Ask before edits")
	if !ok {
		t.Fatal("missing execution picker trigger")
	}
	tt.ClickAt(trig.Bounds.X+trig.Bounds.W/2, trig.Bounds.Y+trig.Bounds.H/2)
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
	tt.ClickAt(permTile.Bounds.X+permTile.Bounds.W/2, permTile.Bounds.Y+permTile.Bounds.H/2)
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
	tt.ClickAt(budgetInput.Bounds.X+budgetInput.Bounds.W/2, budgetInput.Bounds.Y+budgetInput.Bounds.H/2)
	tt.Frame()
	tt.Type("42")
	tt.Frame()
	if customBudget != "42" {
		t.Fatalf("expected custom RenderLevel textbox to receive '42', got %q", customBudget)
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
	inlineState := &composer.ExecutionState{Query: "gpt"}
	inlineTT := newComposerTester(640, 420, true, func(c *ui.Context) {
		c.Key("inline-esc")
		composer.ExecutionPanel(c, inlineState, composer.ExecutionOptions{
			Models:       models,
			ModelID:      "gpt-5.4",
			Effort:       "high",
			Permissions:  perms,
			PermissionID: "ask",
		}, 560)
	})
	inlinePerm, ok := inlineTT.AccessByRole(ui.RoleRadio, "Read-only")
	if !ok {
		t.Fatal("missing inline Read-only tile")
	}
	inlineTT.ClickAt(inlinePerm.Bounds.X+inlinePerm.Bounds.W/2, inlinePerm.Bounds.Y+inlinePerm.Bounds.H/2)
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

	tt := newComposerTester(640, 420, true, func(c *ui.Context) {
		c.Key("overflow-panel")
		composer.ExecutionPanel(c, execState, composer.ExecutionOptions{
			Models:        models,
			ModelID:       selected,
			OnModelChange: func(id string) { selected = id },
		}, 560)
	})

	// Expand search so the search input owns focus and receives ArrowDown/ArrowUp/Enter.
	searchBtn, ok := tt.AccessByRole(ui.RoleButton, "Search models…")
	if !ok {
		t.Fatal("missing search trigger")
	}
	tt.ClickAt(searchBtn.Bounds.X+searchBtn.Bounds.W/2, searchBtn.Bounds.Y+searchBtn.Bounds.H/2)
	tt.Frame()

	listBox, ok := tt.AccessByRole(ui.RoleListBox, "Model")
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
	lastOpt, ok := tt.AccessByRole(ui.RoleOption, "Model 13")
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
	execState := &composer.ExecutionState{Query: "gemini"}
	providers := []composer.ExecutionProvider{
		{ID: "opencode", Label: "OpenCode"},
		{ID: "gemini-pro", Label: "Gemini Pro (Personal)", Badge: "GP"},
	}
	models := []composer.ExecutionModel{
		{ID: "opencode/gemini-flash", Label: "Gemini 3.8 Flash", ProviderID: "opencode", Provider: "OpenCode", Meta: "1M"},
		{ID: "gp/gemini-flash", Label: "Gemini 3.8 Flash", ProviderID: "gemini-pro", Provider: "Gemini Pro (Personal)", Meta: "1M"},
	}
	modelID := "opencode/gemini-flash"
	toggledID := ""

	tt := newComposerTester(640, 420, true, func(c *ui.Context) {
		c.Key("kb-fav")
		composer.ExecutionPanel(c, execState, composer.ExecutionOptions{
			Providers:     providers,
			ProviderID:    "opencode",
			Models:        models,
			ModelID:       modelID,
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

	// Tab onto the first Gemini 3.8 Flash row: source cue remains visible alongside the star
	// and accessible description preserves full "OpenCode · 1M".
	reachedStar := false
	for i := 0; i < 14; i++ {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, "Favorite Gemini 3.8 Flash"); ok {
			if !tt.HasText("OpenCode") {
				t.Fatalf("expected duplicate provider source cue OpenCode to stay visible alongside star")
			}
			opt, ok := tt.AccessByRole(ui.RoleOption, "Gemini 3.8 Flash")
			if !ok || opt.Description != "OpenCode · 1M" {
				t.Fatalf("expected option accessible description %q, got ok=%v desc=%q", "OpenCode · 1M", ok, opt.Description)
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
		t.Fatalf("expected keyboard Tab to reach row and expose Favorite Gemini 3.8 Flash button")
	}
	if toggledID != "opencode/gemini-flash" || !models[0].Favorite {
		t.Fatalf("expected keyboard activation on star button to favorite opencode/gemini-flash, got toggled=%q fav=%v", toggledID, models[0].Favorite)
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

	tt := newComposerTester(640, 420, true, func(c *ui.Context) {
		c.Key("no-std")
		composer.ExecutionPanel(c, execState, composer.ExecutionOptions{
			Models:        models,
			ModelID:       "boost-only",
			Effort:        "high",
			Speed:         speed,
			OnSpeedChange: func(id string) { speed = id; emitted = append(emitted, id) },
		}, 560)
	})

	// Fallback must skip disabled Standard and resolve Fast as active.
	fastBtn, ok := tt.AccessByRole(ui.RoleSwitch, "Fast")
	if !ok {
		t.Fatal("missing Fast toggle")
	}
	// Clicking already-active Fast when Standard is disabled must NOT emit "" or "standard".
	tt.ClickAt(fastBtn.Bounds.X+fastBtn.Bounds.W/2, fastBtn.Bounds.Y+fastBtn.Bounds.H/2)
	tt.Frame()
	if len(emitted) != 0 {
		t.Fatalf("clicking active Fast without enabled Standard should not emit invalid speed, got %v", emitted)
	}

	// Switching to enabled Ultrafast still works cleanly.
	ultraBtn, ok := tt.AccessByRole(ui.RoleSwitch, "Ultrafast")
	if !ok {
		t.Fatal("missing Ultrafast toggle")
	}
	tt.ClickAt(ultraBtn.Bounds.X+ultraBtn.Bounds.W/2, ultraBtn.Bounds.Y+ultraBtn.Bounds.H/2)
	tt.Frame()
	if speed != "ultrafast" {
		t.Fatalf("expected switching to Ultrafast to emit ultrafast, got %q", speed)
	}
}

func TestExecutionPanelDefaultWidthAdaptsInsideNarrowParent(t *testing.T) {
	execState := &composer.ExecutionState{}
	providers := []composer.ExecutionProvider{
		{ID: "codex", Label: "Codex"},
		{ID: "claude", Label: "Claude"},
	}
	models := []composer.ExecutionModel{
		{ID: "gpt-sol", Label: "GPT-6.2 Sol", ProviderID: "codex", Meta: "1M"},
		{ID: "claude-opus", Label: "Claude Opus", ProviderID: "claude", Meta: "1M"},
	}

	tt := newComposerTester(800, 640, true, func(c *ui.Context) {
		ui.Column(c).Width(340).Children(func() {
			c.Key("constrained-panel")
			composer.ExecutionPanel(c, execState, composer.ExecutionOptions{
				Providers:  providers,
				ProviderID: "codex",
				Models:     models,
				ModelID:    "gpt-sol",
			}, 0)
		})
	})
	tt.Frame()

	// In narrow stacked mode, provider buttons sit side-by-side horizontally (same Y, increasing X)
	// rather than stacked vertically in a 44-DIP left rail.
	codexBtn, ok := tt.AccessByRole(ui.RoleButton, "Codex")
	if !ok {
		t.Fatal("missing Codex provider button")
	}
	claudeBtn, ok := tt.AccessByRole(ui.RoleButton, "Claude")
	if !ok {
		t.Fatal("missing Claude provider button")
	}
	if claudeBtn.Bounds.X <= codexBtn.Bounds.X {
		t.Fatalf("expected default-width ExecutionPanel inside 340-DIP parent to switch to horizontal narrow provider bar: codex=%+v claude=%+v", codexBtn.Bounds, claudeBtn.Bounds)
	}
}

func TestExecutionModelArrowsFromFocusedOption(t *testing.T) {
	state := &composer.ExecutionState{}
	selected := "first"
	tt := newComposerTester(640, 420, true, func(c *ui.Context) {
		composer.ExecutionPanel(c, state, composer.ExecutionOptions{
			Models: []composer.ExecutionModel{
				{ID: "first", Label: "First model"},
				{ID: "second", Label: "Second model"},
			},
			ModelID:       selected,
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
		tt := newComposerTester(int(width), 480, true, func(c *ui.Context) {
			composer.ExecutionPanel(c, state, composer.ExecutionOptions{
				Providers:        []composer.ExecutionProvider{{ID: "first", Label: "First provider"}, {ID: "second", Label: "Second provider"}},
				Models:           []composer.ExecutionModel{{ID: "a", Label: "Alpha", ProviderID: "first"}, {ID: "b", Label: "Beta", ProviderID: "second"}},
				ProviderID:       provider,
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

func TestExecutionPanelSwitchesBasicCodexAndAutoModels(t *testing.T) {
	codexEfforts := []slider.ReasoningLevel{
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
			ID:               "claude-opus",
			Label:            "Claude Opus",
			Provider:         "Anthropic",
			Icon:             brands.Claude(),
			SupportedEfforts: genericEfforts,
			DefaultEffort:    "high",
		},
		{
			ID:               "gpt-codex",
			Label:            "GPT Codex",
			Provider:         "OpenAI",
			Icon:             brands.OpenAI(),
			SupportedEfforts: codexEfforts,
			DefaultEffort:    "high",
		},
		{
			ID:       "haiku-fast",
			Label:    "Haiku Auto",
			Provider: "Anthropic",
			Icon:     brands.Claude(),
		},
	}

	perms := sampleExecutionPermissions()
	permID := "ask"
	var state composer.ExecutionState
	modelID := "claude-opus"
	effort := "high"
	tt := newComposerTester(820, 560, true, func(c *ui.Context) {
		frameModels := slices.Clone(models)
		frameModels[1].RenderLevel = composer.CodexLevelRenderer(c)
		composer.ExecutionPanel(c, &state, composer.ExecutionOptions{
			Models:             frameModels,
			ModelID:            modelID,
			OnModelChange:      func(id string) { modelID = id; effort = "high" },
			Effort:             effort,
			OnEffortChange:     func(id string) { effort = id },
			Permissions:        perms,
			PermissionID:       permID,
			OnPermissionChange: func(id string) { permID = id },
			ReduceMotion:       true,
		}, 0)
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
	tt.Press(basicTrack.X+10, basicTrack.Y+basicTrack.H/2)
	tt.Frame()
	tt.Move(basicTrack.X+basicTrack.W-10, basicTrack.Y-10)
	tt.Frame()
	if effort != "max" {
		t.Fatalf("generic model captured drag: effort=%q want max", effort)
	}
	tt.Release(basicTrack.X+basicTrack.W-10, basicTrack.Y-10)
	tt.Frame()

	// 2. Switching to Codex model renders blue Codex capsule (high chroma) and supports captured drag.
	if err := tt.Click("GPT Codex"); err != nil {
		t.Fatalf("switch to GPT Codex: %v", err)
	}
	tt.Frame()
	codexTrack := executionReasoningTrack(t, tt)
	if codexTrack.Y != basicTrack.Y || codexTrack.H != basicTrack.H {
		t.Fatalf("Codex vs Basic track vertical mismatch: codex=(y=%.1f,h=%.1f) basic=(y=%.1f,h=%.1f)", codexTrack.Y, codexTrack.H, basicTrack.Y, basicTrack.H)
	}
	if gotPermY := permY(); gotPermY != basePermY {
		t.Fatalf("switching Basic->Codex shifted permissions Y: got %.1f want %.1f", gotPermY, basePermY)
	}
	if chroma := measureTrackChroma(codexTrack); chroma < 100 {
		t.Fatalf("Codex model with CodexLevelRenderer should render vivid blue/violet capsule, got chroma=%d", chroma)
	}
	tt.Press(codexTrack.X+codexTrack.W-16, codexTrack.Y+codexTrack.H/2)
	tt.Frame()
	tt.Move(codexTrack.X+16, codexTrack.Y-10)
	tt.Frame()
	if effort != "low" {
		t.Fatalf("Codex model captured drag: effort=%q want low", effort)
	}
	tt.Release(codexTrack.X+16, codexTrack.Y-10)
	tt.Frame()

	// 3. Switching to a model with no SupportedEfforts removes the slider and shows automatic reasoning card.
	if err := tt.Click("Haiku Auto"); err != nil {
		t.Fatalf("switch to Haiku Auto: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleSlider, "Reasoning effort"); ok {
		t.Fatalf("no-effort model should not render a reasoning slider")
	}
	if gotPermY := permY(); gotPermY != basePermY {
		t.Fatalf("switching to auto-reasoning shifted permissions Y: got %.1f want %.1f", gotPermY, basePermY)
	}

	// 4. Switching back to generic model restores neutral BasicReasoningSlider cleanly.
	if err := tt.Click("Claude Opus"); err != nil {
		t.Fatalf("switch back to Claude Opus: %v", err)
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

			tt := newComposerTester(int(width)+80, 620, true, func(c *ui.Context) {
				models := []composer.ExecutionModel{
					{ID: "basic", Label: "Basic Model", SupportedEfforts: efforts, DefaultEffort: "high"},
					{ID: "codex", Label: "Codex Model", SupportedEfforts: efforts, DefaultEffort: "high", SupportsFast: true, RenderLevel: composer.CodexLevelRenderer(c)},
					{ID: "auto", Label: "Auto Model"},
					{
						ID:               "custom24",
						Label:            "Custom 24 Model",
						SupportedEfforts: efforts,
						DefaultEffort:    "high",
						RenderLevel: func(ctx composer.ExecutionLevelContext) {
							c.Key("custom-24-btn")
							ui.ButtonBase(c).Size(120, 24).Label("Custom 24px").OnClick(func() {
								ctx.OnSelect("max")
							})
						},
					},
				}
				c.Key("panel-height-contract")
				composer.ExecutionPanel(c, execState, composer.ExecutionOptions{
					Models:        models,
					ModelID:       modelID,
					OnModelChange: func(id string) { modelID = id },
					Effort:        effort,
					OnEffortChange: func(id string) {
						effort = id
					},
					Permissions:  perms,
					PermissionID: permID,
					ReduceMotion: true,
				}, width)
			})

			permY := func(label string) float32 {
				r, ok := tt.AccessByRole(ui.RoleRadio, "Read-only")
				if !ok {
					t.Fatalf("%s: missing Read-only permission tile", label)
				}
				return r.Bounds.Y
			}

			baseY := permY("basic")
			for _, id := range []string{"codex", "auto", "custom24", "basic"} {
				modelID = id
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
			unavailable := false
			tt := newComposerTester(820, 560, false, func(c *ui.Context) {
				ui.Column(c).Fill().Justify(ui.End).
					Disabled(unavailable && mode == "disabled ancestor").
					Hidden(unavailable && mode == "hidden route").Children(func() {
					if unavailable && mode == "unmount" {
						return
					}
					catalog := models
					if unavailable && mode == "empty catalog" {
						catalog = nil
					}
					composer.ExecutionPicker(c.Key("execution"), owner, composer.ExecutionOptions{
						Models: catalog, ModelID: "gpt-5.4", Disabled: unavailable && mode == "disabled",
					})
				})
			})
			click(t, tt, "GPT-5.4")
			tt.Type("claude")
			if !first.Open || first.Query != "claude" {
				t.Fatalf("expected an open picker with an active query, open=%v query=%q", first.Open, first.Query)
			}

			unavailable = true
			if mode == "replace state" {
				owner = &second
			}
			if mode == "window hidden" {
				tt.SetWindowHidden(true)
			}
			tt.Frame()
			if first.Open || first.Query != "" {
				t.Fatalf("unavailable execution state retained open=%v query=%q", first.Open, first.Query)
			}
			unavailable = false
			owner = &first
			if mode == "window hidden" {
				tt.SetWindowHidden(false)
			}
			tt.Frame()
			if first.Open {
				t.Fatal("execution picker unexpectedly reopened")
			}
			click(t, tt, "GPT-5.4")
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
	tt := newComposerTester(820, 560, false, func(c *ui.Context) {
		panel = composer.ExecutionPanel(c, &state, composer.ExecutionOptions{
			Models: sampleExecutionModels(), ModelID: "gpt-5.4",
		}, width).Bounds()
	})
	tt.Frame()
	want := panel
	if want.W <= 0 || want.H <= 0 {
		t.Fatalf("default panel has unusable bounds %v", want)
	}
	for _, width = range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1)), -5, 0} {
		tt.Frame()
		tt.Frame()
		if panel != want {
			t.Errorf("width %v produced bounds %v, want %v", width, panel, want)
		}
	}
}

func TestExecutionPickerBlocksReleaseAfterLateAncestorDisable(t *testing.T) {
	var state composer.ExecutionState
	disabled, changes := false, 0
	tt := newComposerTester(820, 560, false, func(c *ui.Context) {
		parent := ui.Column(c).Fill().Justify(ui.End)
		parent.Children(func() {
			composer.ExecutionPicker(c, &state, composer.ExecutionOptions{
				Models: sampleExecutionModels(), ModelID: "gpt-5.4",
				Permissions: sampleExecutionPermissions(), ReduceMotion: true,
				OnPermissionChange: func(string) { changes++ },
			})
		})
		parent.Disabled(disabled)
	})
	click(t, tt, "GPT-5.4")
	tile, ok := tt.AccessByRole(ui.RoleRadio, "Read-only")
	if !state.Open || !ok {
		t.Fatal("execution picker did not expose the Read-only permission")
	}
	r := tile.Bounds
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(x, y)
	disabled = true
	tt.Release(x, y)
	tt.Frame()
	if changes != 0 || state.Open {
		t.Fatalf("disabled execution picker left permission changes=%d, open=%t", changes, state.Open)
	}
}

func TestExecutionPickerChevronBrightensOnHoverAndFocus(t *testing.T) {
	var state composer.ExecutionState
	tt := newComposerTester(420, 160, true, func(c *ui.Context) {
		ui.Row(c).Fill().Padding(24).AlignItems(ui.Center).Children(func() {
			composer.ExecutionPicker(c, &state, composer.ExecutionOptions{
				Models:       sampleExecutionModels(),
				ModelID:      "gpt-5.4",
				ReduceMotion: true,
			})
		})
	})
	tt.Frame()

	btn, ok := tt.AccessByRole(ui.RoleButton, "GPT-5.4")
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
	tt.Move(2, 2)
	tt.Frame()
	restPeak := chevronPeakLuma()

	// Hover trigger -> closed chevron must brighten from Text.Muted to Text.Secondary.
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	hoverPeak := chevronPeakLuma()
	if hoverPeak <= restPeak+20 {
		t.Fatalf("closed chevron did not brighten on hover: rest=%d hover=%d", restPeak, hoverPeak)
	}

	// Move pointer away and focus trigger via Tab -> closed chevron must also brighten on focus.
	tt.Move(2, 2)
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	focusPeak := chevronPeakLuma()
	if focusPeak <= restPeak+20 {
		t.Fatalf("closed chevron did not brighten on focus: rest=%d focus=%d", restPeak, focusPeak)
	}
}

package composer_test

import (
	"testing"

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
		{ID: "xhigh", Label: "Extra High", ShortLabel: "Max", Ultra: true, Warning: "Higher latency & token usage"},
	}
	claudeEfforts := []slider.ReasoningLevel{
		{ID: "low", Label: "Low"},
		{ID: "medium", Label: "Medium"},
		{ID: "high", Label: "High"},
		{ID: "max", Label: "Max", Ultra: true, Warning: "Extended thinking budget"},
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

func TestExecutionPickerOpenSearchSelectAndClose(t *testing.T) {
	execState := &composer.ExecutionState{}
	models := sampleExecutionModels()
	perms := sampleExecutionPermissions()
	modelID := "gpt-5.4"
	effort := "high"
	fast := false
	permID := "ask"

	tt := newStep4Tester(820, 560, false, func(c *ui.Context) {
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

	tt := newStep4Tester(820, 560, true, func(c *ui.Context) {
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
	ctxState := sampleStep4ContextState()
	models := sampleExecutionModels()
	perms := sampleExecutionPermissions()
	modelID := "gpt-5.4"
	effort := "high"
	fast := true
	permID := "ask"
	disabled := false

	tt := newStep4Tester(760, 560, false, func(c *ui.Context) {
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

	// Execution picker must sit on the right side: right of "+" and directly left of ContextCapacity ring.
	if execBtn.Bounds.X <= plusBtn.Bounds.X+plusBtn.Bounds.W+40 {
		t.Fatalf("expected ExecutionPicker on the right side, got exec=%+v plus=%+v", execBtn.Bounds, plusBtn.Bounds)
	}
	if execBtn.Bounds.X+execBtn.Bounds.W > ctxRect.X+1 {
		t.Fatalf("expected ExecutionPicker directly left of ContextCapacity ring, got exec=%+v ctx=%+v", execBtn.Bounds, ctxRect)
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
			RenderLevel: func(c *ui.Context, ctx composer.ExecutionLevelContext) {
				modelOverrideCalls++
				c.Key("kimi-night-sky")
				ui.ButtonBase(c).Size(140, 24).Label("Kimi Night Sky Ultra").OnClick(func() {
					ctx.OnSelect("ultra")
				})
			},
		},
	}

	execState := &composer.ExecutionState{}
	modelID := "gpt-6.2-sol"
	effort := "high"
	permID := "ask"

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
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
				RenderLevel: func(c *ui.Context, ctx composer.ExecutionLevelContext) {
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

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		opts := composer.ExecutionOptions{
			Models:         models,
			ModelID:        "gpt-6.2-sol",
			Effort:         effort,
			OnEffortChange: func(id string) { effort = id },
			Speed:          speedID,
			OnSpeedChange:  func(id string) { speedID = id },
			OnFastChange:   func(on bool) { lastFast = on },
			ReduceMotion:   true,
			RenderLevel: func(c *ui.Context, ctx composer.ExecutionLevelContext) {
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

	// 1. Clicking Fast turns Fast on.
	tt.ClickAt(fastSwitch.Bounds.X+fastSwitch.Bounds.W/2, fastSwitch.Bounds.Y+fastSwitch.Bounds.H/2)
	tt.Frame()
	if speedID != "fast" || !lastFast || ctxSpeed != slider.ReasoningSpeedFast {
		t.Fatalf("clicking Fast: speedID=%q lastFast=%v ctxSpeed=%v", speedID, lastFast, ctxSpeed)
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

	tt := newStep4Tester(820, 560, true, func(c *ui.Context) {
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

	tt := newStep4Tester(640, 420, true, func(c *ui.Context) {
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

	tt := newStep4Tester(640, 420, true, func(c *ui.Context) {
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


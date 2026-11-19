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

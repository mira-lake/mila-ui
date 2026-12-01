package gallery

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	modelSelectorSessionID = "model-selector-session"
	modelSelectorBasicID   = "model-selector-basic-reasoning"
	modelSelectorCodexID   = "model-selector-codex-ultra"
)

type modelSelectorFamily struct {
	SessionForm, SessionModule, SessionPreview modelSelectorSessionDemo
	BasicForm, BasicModule, BasicPreview       basicReasoningBarDemo
	CodexForm, CodexModule, CodexPreview       codexUltraBarDemo
}

func (f *modelSelectorFamily) close() {
	for _, d := range []*modelSelectorSessionDemo{&f.SessionForm, &f.SessionModule, &f.SessionPreview} {
		d.close()
	}
}

type modelSelectorSessionDemo struct {
	Panel   composer.ExecutionState
	Trigger composer.ExecutionState
	composerExecutionSettings
	ShowPermInTrigger bool
	PanelWidthKey     string
	LevelSlotKey      string
	LastAction        string
	LastDetail        string
	Seeded            bool
}

func (d *modelSelectorSessionDemo) close() {
	d.Panel.Close()
	d.Trigger.Close()
}

func (d *modelSelectorSessionDemo) seed() {
	if d.Seeded {
		return
	}
	d.Seeded = true
	d.composerExecutionSettings.reset()
	d.PanelWidthKey = "wide"
	d.LevelSlotKey = "default"
}

func modelSelectorCopy(language, key string) string {
	return galleryText(language, "modelSelector"+key)
}

func gptExecutionSpeedModes() []composer.ExecutionSpeedMode {
	return []composer.ExecutionSpeedMode{
		{ID: "standard", Label: "Standard", Speed: slider.ReasoningSpeedStandard},
		{ID: "fast", Label: "Fast", Icon: icons.Zap(), Speed: slider.ReasoningSpeedFast},
		{ID: "ultrafast", Label: "Ultrafast", Icon: composer.UltrafastIcon(), Speed: slider.ReasoningSpeedUltrafast},
	}
}

func (d *modelSelectorSessionDemo) executionOptions(locale string) composer.ExecutionOptions {
	opts := d.composerExecutionSettings.options(locale, func(field, label, value string) {
		d.LastAction, d.LastDetail = field, executionChangeFeedback(locale, label, value)
	})
	if d.LevelSlotKey == "custom" {
		custom := slices.Clone(opts.Models)
		for i := range custom {
			custom[i].RenderLevel = nil
		}
		opts.Models = custom
		opts.RenderLevel = renderDemoCustomLevelSlot(locale)
	}
	opts.ShowPermissionInTrigger = d.ShowPermInTrigger
	return opts
}

func (d *modelSelectorSessionDemo) feedback(locale string) string {
	if d.LastAction != "" {
		return d.LastDetail
	}
	speedText := d.Speed
	if speedText == "" {
		speedText = "standard"
	}
	return galleryText(locale, "modelSelectorSessionFeedbackIdle", map[string]any{
		"provider":   d.Provider,
		"model":      d.Model,
		"effort":     d.Effort,
		"speed":      speedText,
		"permission": d.Permission,
	})
}

func renderModelSelectorSession(c *ui.Context, d *modelSelectorSessionDemo, compactPreview bool) {
	locale := c.Locale()
	d.seed()
	execOpts := d.executionOptions(locale)

	if compactPreview {
		t := c.Theme()
		c.Key("model-selector-session-preview")
		ui.Column(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Row(c).FillWidth().MaxWidth(340).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).
				Padding(8, 10).Radius(10).Background(t.Surface).Border(1, t.Border.Alpha(0.55)).
				Children(func() {
					ui.Text(c, modelSelectorCopy(locale, "PreviewTrigger")).
						Grow(1).MinWidth(0).FontSize(11.5).TextColor(t.TextMuted).SingleLine()
					c.Key("preview-trigger")
					composer.ExecutionPicker(c, &d.Trigger, execOpts)
				})

			// Show lightweight mutually-exclusive speed toggles synced with the picker.
			ui.Row(c).FillWidth().MaxWidth(340).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				ui.Text(c, modelSelectorCopy(locale, "FieldSpeed")).
					FontSize(11.5).TextColor(t.TextMuted).SingleLine()
				renderCodexSpeedToggles(c, &d.Speed, d.Effort == "ultra", false, func(id string) {
					d.Speed = id
					d.Fast = id != "standard"
				})
			})
		})
		return
	}

	panelW := float32(608)
	if d.PanelWidthKey == "narrow" {
		panelW = 340
	}

	ui.Column(c).FillWidth().AlignItems(ui.Center).Gap(16).Children(func() {
		// Synced collapsed capsule bar so users can test the upward popover too.
		ui.Row(c).Width(panelW).MaxWidthPercent(100).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(12).
			Padding(8, 12).Radius(10).Background(c.Theme().Surface.Alpha(0.6)).Border(1, c.Theme().Border.Alpha(0.5)).
			Children(func() {
				ui.Text(c, composerToolbarCopy(locale, "ExecTriggerLabel")).
					Grow(1).MinWidth(0).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted).SingleLine()
				c.Key("standalone-trigger")
				composer.ExecutionPicker(c, &d.Trigger, execOpts)
			})

		// Direct expanded standalone ExecutionPanel for immediate inspection & interaction.
		c.Key("standalone-panel")
		composer.ExecutionPanel(c, &d.Panel, execOpts, panelW)
	})
}

func modelSelectorSessionUsageSnippet() string {
	return `gptSpeeds := []composer.ExecutionSpeedMode{
	{ID: "standard", Label: "Standard", Speed: slider.ReasoningSpeedStandard},
	{ID: "fast", Label: "Fast", Icon: icons.Zap(), Speed: slider.ReasoningSpeedFast},
	{ID: "ultrafast", Label: "Ultrafast", Icon: composer.UltrafastIcon(), Speed: slider.ReasoningSpeedUltrafast},
}

composer.ExecutionPicker(c, &execState, composer.ExecutionOptions{
	Providers:          providers,   // vertical icon rail + ★ Favorites + overflow fade
	ProviderID:         providerID,
	OnProviderChange:   setProvider,
	Models:             models,      // SupportedEfforts (default: BasicReasoningSlider; Codex: RenderLevel: composer.CodexLevelRenderer)
	ModelID:            modelID,
	OnModelChange:      setModel,
	OnToggleFavorite:   toggleFav,
	Effort:             effortID,
	OnEffortChange:     setEffort,
	Speed:              speedID,     // "standard" | "fast" | "ultrafast"
	OnSpeedChange:      setSpeed,
	Permissions:        permissions, // <=3 segmented bar; 4+ auto 2x2 radio grid
	PermissionID:       permID,
	OnPermissionChange: setPerm,
})`
}

func (s *State) modelSelectorSessionSections() []documentSection {
	d := &s.ModelSelectors.SessionForm
	if s.Browser.ModuleStageOnly {
		d = &s.ModelSelectors.SessionModule
	}
	sections := make([]documentSection, 0, 2)

	sections = append(sections, documentSection{
		ID:    "usage",
		Title: modelSelectorCopy(s.locale, "SessionActionTitle"),
		Body: func(c *ui.Context, _ float32) {
			locale := c.Locale()
			d.seed()
			code := ""
			if !s.Browser.ModuleStageOnly {
				code = modelSelectorSessionUsageSnippet()
			}
			s.documentExample(c, documentExampleOptions{
				ID:    modelSelectorSessionID,
				Label: modelSelectorCopy(locale, "SessionTitle"),
				Code:  code,
				Preview: func() {
					renderModelSelectorSession(c, d, false)
				},
				Settings: func() {
					c.Key("exec-panel-layout")
					ui.Column(c).FillWidth().Gap(6).Children(func() {
						ui.Text(c, composerToolbarCopy(locale, "ExecPanelLayout")).
							FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
						segmented.Segmented(c, &d.PanelWidthKey, []segmented.SegmentOption{
							{ID: "wide", Label: composerToolbarCopy(locale, "ExecLayoutWide")},
							{ID: "narrow", Label: composerToolbarCopy(locale, "ExecLayoutNarrow")},
						}, segmented.Options{
							Label:    composerToolbarCopy(locale, "ExecPanelLayout"),
							Size:     button.Small,
							OnChange: func(string) { c.After(0) },
						})
					})

					c.Key("exec-level-slot-mode")
					ui.Column(c).FillWidth().Gap(6).Children(func() {
						ui.Text(c, composerToolbarCopy(locale, "ExecLevelSlot")).
							FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
						segmented.Segmented(c, &d.LevelSlotKey, []segmented.SegmentOption{
							{ID: "default", Label: composerToolbarCopy(locale, "ExecLevelDefault")},
							{ID: "custom", Label: composerToolbarCopy(locale, "ExecLevelCustom")},
						}, segmented.Options{
							Label:    composerToolbarCopy(locale, "ExecLevelSlot"),
							Size:     button.Small,
							OnChange: func(string) { c.After(0) },
						})
					})

					c.Key("exec-quick-toggles")
					ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
						c.Key("toggle-perm-label")
						button.Button(c, composerToolbarCopy(locale, "ExecShowPerm"), button.Options{
							Style: button.Style{Size: button.Small},
						}).OnClick(func() {
							d.ShowPermInTrigger = !d.ShowPermInTrigger
						})
						c.Key("preset-ultra-ultrafast")
						button.Button(c, "Ultra + Ultrafast", button.Options{
							Style: button.Style{Size: button.Small},
						}).OnClick(func() {
							d.Provider = "codex"
							d.Model = "gpt-6.2-sol"
							d.Effort = "ultra"
							d.Speed = "ultrafast"
							d.Fast = true
						})
						c.Key("preset-ultra-fast")
						button.Button(c, "Ultra + Fast", button.Options{
							Style: button.Style{Size: button.Small},
						}).OnClick(func() {
							d.Provider = "codex"
							d.Model = "gpt-6.2-sol"
							d.Effort = "ultra"
							d.Speed = "fast"
							d.Fast = true
						})
						c.Key("preset-opencode")
						button.Button(c, "OpenCode (18)", button.Options{
							Style: button.Style{Size: button.Small},
						}).OnClick(func() {
							d.Provider = "opencode"
						})
					})
				},
				Feedback: func() {
					ui.Text(c, d.feedback(c.Locale())).
						Role(ui.RoleStatus).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
				},
			})
		},
	})

	if !s.Browser.ModuleStageOnly {
		sections = append(sections, documentSection{
			ID:    "contract",
			Title: modelSelectorCopy(s.locale, "SessionContractTitle"),
			Body: func(c *ui.Context, _ float32) {
				ui.Text(c, modelSelectorCopy(c.Locale(), "SessionContract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
			},
		})
	}

	return sections
}

func modelSelectorSessionCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            747,
		ID:               modelSelectorSessionID,
		Name:             modelSelectorCopy("zh-Hans", "SessionTitle"),
		ShortName:        modelSelectorCopy("zh-Hans", "SessionTitle"),
		Purpose:          galleryText("zh-Hans", "catalog_model_selector_session_purpose"),
		NavigationGroup:  "AI 组件",
		NavigationModule: "模型选择器",
		Category:         "AI 输入",
		Topic:            "composer",
		sourceFile:       "model_selector.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.modelSelectorSessionSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.modelSelectorSessionSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}

func modelSelectorBasicCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            783,
		ID:               modelSelectorBasicID,
		Name:             modelSelectorCopy("zh-Hans", "BasicTitle"),
		ShortName:        modelSelectorCopy("zh-Hans", "BasicTitle"),
		Purpose:          modelSelectorCopy("zh-Hans", "BasicPurpose"),
		NavigationGroup:  "AI 组件",
		NavigationModule: "模型选择器",
		Category:         "AI 输入",
		Topic:            "slider",
		sourceFile:       "model_selector.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.modelSelectorBasicSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.modelSelectorBasicSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}

func modelSelectorCodexCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            748,
		ID:               modelSelectorCodexID,
		Name:             modelSelectorCopy("zh-Hans", "CodexTitle"),
		ShortName:        modelSelectorCopy("zh-Hans", "CodexTitle"),
		Purpose:          modelSelectorCopy("zh-Hans", "CodexPurpose"),
		NavigationGroup:  "AI 组件",
		NavigationModule: "模型选择器",
		Category:         "AI 输入",
		Topic:            "slider",
		sourceFile:       "model_selector.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.modelSelectorCodexSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.modelSelectorCodexSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}

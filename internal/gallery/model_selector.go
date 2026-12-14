package gallery

import (
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/slider"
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
	PanelWidthKey     *ui.Signal[string]
	LevelSlotKey      *ui.Signal[string]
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
	d.PanelWidthKey = ui.NewSignal("wide")
	d.LevelSlotKey = ui.NewSignal("default")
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

func (d *modelSelectorSessionDemo) executionOptions(locale string, customLevel, showPerm bool) composer.ExecutionOptions {
	opts := d.composerExecutionSettings.options(locale, func(field, label, value string) {
		d.LastAction, d.LastDetail = field, executionChangeFeedback(locale, label, value)
	})
	if customLevel {
		baseModels := opts.Models
		opts.Models = func() []composer.ExecutionModel {
			custom := slices.Clone(baseModels())
			for i := range custom {
				custom[i].RenderLevel = nil
			}
			return custom
		}
		opts.RenderLevel = renderDemoCustomLevelSlot(locale)
	}
	opts.ShowPermissionInTrigger = showPerm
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

func renderModelSelectorSession(d *modelSelectorSessionDemo, compactPreview bool) {
	c := ui.Current()
	locale := c.Locale()
	d.seed()
	type selectorCfg struct {
		customLevel bool
		showPerm    bool
	}
	readCfg := func() selectorCfg {
		d.selection.Get()
		return selectorCfg{
			customLevel: d.LevelSlotKey.Get() == "custom",
			showPerm:    d.ShowPermInTrigger,
		}
	}

	if compactPreview {
		ui.Column().Key("model-selector-session-preview").Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(10)).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.MaxWidth(340), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8), style.Padding(8, 10), style.Radius(10), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(0.55))).
				Children(func() {
					ui.Text(modelSelectorCopy(locale, "PreviewTrigger")).
						Style(style.Grow(1), style.MinWidth(0), style.FontSize(11.5), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))

					ui.DynamicOn(readCfg, func(cfg selectorCfg) {
						composer.ExecutionPicker(&d.Trigger, d.executionOptions(locale, cfg.customLevel, cfg.showPerm)).Key("preview-trigger")
					})
				})

			// Show lightweight mutually-exclusive speed toggles synced with the picker.
			ui.Row().Style(style.Width(style.Fill), style.MaxWidth(340), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
				ui.Text(modelSelectorCopy(locale, "FieldSpeed")).
					Style(style.FontSize(11.5), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
				renderCodexSpeedToggles(
					func() string { d.selection.Get(); return d.Speed },
					func() bool { d.effortChange.Get(); return d.Effort == "ultra" },
					func() bool { d.selection.Get(); return d.Speed == "" },
					func(id string) { d.executionOptions(locale, false, false).OnSpeedChange(id) },
				)
			})
		})
		return
	}

	panelW := func() float32 {
		if d.PanelWidthKey.Get() == "narrow" {
			return 340
		}
		return 608
	}
	ui.Column().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(16)).Children(func() {
		// Synced collapsed capsule bar so users can test the upward popover too.

		ui.Row().Style(style.Width(panelW), style.MaxWidth(style.Percent(100)), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(12), style.Padding(8, 12), style.Radius(10), style.Background(style.Palette.Surface.Alpha(0.6)), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(0.5))).
			Children(func() {
				ui.Text(composerToolbarCopy(locale, "ExecTriggerLabel")).
					Style(style.Grow(1), style.MinWidth(0), composerCaptionSize(), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))

				ui.DynamicOn(readCfg, func(cfg selectorCfg) {
					composer.ExecutionPicker(&d.Trigger, d.executionOptions(locale, cfg.customLevel, cfg.showPerm)).Key("standalone-trigger")
				})
			})

		// Direct expanded standalone ExecutionPanel for immediate inspection & interaction.

		type panelCfg struct {
			selectorCfg
			width float32
		}
		ui.DynamicOn(func() panelCfg {
			return panelCfg{selectorCfg: readCfg(), width: panelW()}
		}, func(cfg panelCfg) {
			composer.ExecutionPanel(&d.Panel, d.executionOptions(locale, cfg.customLevel, cfg.showPerm), cfg.width).Key("standalone-panel")
		})
	})
}

func modelSelectorSessionUsageSnippet() string {
	return `speeds := []composer.ExecutionSpeedMode{
	{ID: "standard", Label: "Standard", Speed: slider.ReasoningSpeedStandard},
	{ID: "fast", Label: "Fast", Icon: icons.Zap(), Speed: slider.ReasoningSpeedFast},
	{ID: "ultrafast", Label: "Ultrafast", Icon: composer.UltrafastIcon(), Speed: slider.ReasoningSpeedUltrafast},
}

models := []composer.ExecutionModel{{
	ID: "balanced", Label: "Balanced", ProviderID: "local",
	SupportedEfforts: levels, SupportedSpeeds: speeds,
	RenderLevel: composer.ReasoningLevelRenderer(),
}}

composer.ExecutionPicker(&execState, composer.ExecutionOptions{
	Providers:          func() []composer.ExecutionProvider { return providers }, // vertical icon rail + ★ Favorites + overflow fade
	ProviderID:         providerID.Get,
	OnProviderChange:   setProvider,
	Models:             func() []composer.ExecutionModel { return models },
	ModelID:            modelID.Get,
	OnModelChange:      setModel,
	OnToggleFavorite:   toggleFav,
	Effort:             effortID.Get,
	OnEffortChange:     setEffort,
	Speed:              speedID.Get, // "standard" | "fast" | "ultrafast"
	OnSpeedChange:      setSpeed,
	Permissions:        func() []composer.ExecutionPermission { return permissions }, // <=3 segmented bar; 4+ auto 2x2 radio grid
	PermissionID:       permID.Get,
	OnPermissionChange: setPerm,
})`
}

func (s *State) modelSelectorSessionSections() documentDetail {
	d := &s.ModelSelectors.SessionForm
	if s.Browser.ModuleStageOnly {
		d = &s.ModelSelectors.SessionModule
	}
	d.seed()
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: modelSelectorCopy(s.locale, "SessionActionTitle"),
			Preview: func(_ float32) {
				d.seed()
				renderModelSelectorSession(d, false)
			},
			Settings: func() {
				c := ui.Current()
				locale := c.Locale()

				ui.Column().Key("exec-panel-layout").Style(style.Width(style.Fill), style.Gap(6)).Children(func() {
					ui.Text(composerToolbarCopy(locale, "ExecPanelLayout")).
						Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted))
					segmented.Segmented(d.PanelWidthKey, []segmented.SegmentOption{
						{ID: "wide", Label: composerToolbarCopy(locale, "ExecLayoutWide")},
						{ID: "narrow", Label: composerToolbarCopy(locale, "ExecLayoutNarrow")},
					}, segmented.Options{
						Label: prop.Str(composerToolbarCopy(locale, "ExecPanelLayout")),
						Size:  button.Small,
					})
				})

				ui.Column().Key("exec-level-slot-mode").Style(style.Width(style.Fill), style.Gap(6)).Children(func() {
					ui.Text(composerToolbarCopy(locale, "ExecLevelSlot")).
						Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted))
					segmented.Segmented(d.LevelSlotKey, []segmented.SegmentOption{
						{ID: "default", Label: composerToolbarCopy(locale, "ExecLevelDefault")},
						{ID: "custom", Label: composerToolbarCopy(locale, "ExecLevelCustom")},
					}, segmented.Options{
						Label: prop.Str(composerToolbarCopy(locale, "ExecLevelSlot")),
						Size:  button.Small,
					})
				})

				ui.Row().Key("exec-quick-toggles").Style(style.Width(style.Fill), style.Wrap(true), style.Gap(8)).Children(func() {
					composerAction(button.Button(composerToolbarCopy(locale, "ExecShowPerm"), button.Options{
						Style: button.Style{Size: button.Small},
					}).Key("toggle-perm-label"), func() {
						defer d.selection.Notify()
						defer d.effortChange.Notify()
						d.ShowPermInTrigger = !d.ShowPermInTrigger
					})

					composerAction(button.Button("Ultra + Ultrafast", button.Options{
						Style: button.Style{Size: button.Small},
					}).Key("preset-ultra-ultrafast"), func() {
						defer d.selection.Notify()
						defer d.effortChange.Notify()
						d.Provider = "codex"
						d.Model = "gpt-6.2-sol"
						d.Effort = "ultra"
						d.Speed = "ultrafast"
						d.Fast = true
					})

					composerAction(button.Button("Ultra + Fast", button.Options{
						Style: button.Style{Size: button.Small},
					}).Key("preset-ultra-fast"), func() {
						defer d.selection.Notify()
						defer d.effortChange.Notify()
						d.Provider = "codex"
						d.Model = "gpt-6.2-sol"
						d.Effort = "ultra"
						d.Speed = "fast"
						d.Fast = true
					})

					composerAction(button.Button("OpenCode (18)", button.Options{
						Style: button.Style{Size: button.Small},
					}).Key("preset-opencode"), func() {
						defer d.selection.Notify()
						defer d.effortChange.Notify()
						d.Provider = "opencode"
					})
				})
			},
			Feedback: func() {
				c := ui.Current()

				ui.Text(func() string { d.selection.Get(); d.effortChange.Get(); return d.feedback(c.Locale()) }).
					Role(ui.RoleStatus).Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted))
			},
		}},
		Code: modelSelectorSessionUsageSnippet(),
	}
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
		Guide:            "model-selector",
		sourceFile:       "model_selector.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) documentDetail { return s.modelSelectorSessionSections() },
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.modelSelectorSessionSections(), d.ContentWidth)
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
		Guide:            "model-selector",
		sourceFile:       "model_selector.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) documentDetail { return s.modelSelectorBasicSections() },
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.modelSelectorBasicSections(), d.ContentWidth)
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
		Guide:            "model-selector",
		sourceFile:       "model_selector.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) documentDetail { return s.modelSelectorCodexSections() },
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.modelSelectorCodexSections(), d.ContentWidth)
		},
	}
}

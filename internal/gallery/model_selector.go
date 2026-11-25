package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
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
		for i := range opts.Models {
			opts.Models[i].RenderLevel = nil
		}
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
					Grow(1).MinWidth(0).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).SingleLine()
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
							FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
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
							FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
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
						Role(ui.RoleStatus).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
				},
			})
		},
	})

	if !s.Browser.ModuleStageOnly {
		sections = append(sections, documentSection{
			ID:    "contract",
			Title: modelSelectorCopy(s.locale, "SessionContractTitle"),
			Body: func(c *ui.Context, _ float32) {
				ui.Text(c, modelSelectorCopy(c.Locale(), "SessionContract")).FontSize(theme.FontBody).LineHeight(1.7)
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
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}

// ---------------------------------------------------------------------------
// ModelSelector-02: 通用基础思考条 (Basic Reasoning Bar)
// ---------------------------------------------------------------------------

type basicReasoningBarDemo struct {
	Effort       string
	PresetKey    string
	WidthKey     string
	Disabled     bool
	ReduceMotion bool
	LastAction   string
	Seeded       bool
}

func (d *basicReasoningBarDemo) seed() {
	if d.Seeded {
		return
	}
	d.Seeded = true
	d.Effort = "high"
	d.PresetKey = "four"
	d.WidthKey = "regular"
}

func basicReasoningLevels(preset string) []slider.ReasoningLevel {
	switch preset {
	case "std3":
		return []slider.ReasoningLevel{
			{ID: "low", Label: "Low", ShortLabel: "low"},
			{ID: "medium", Label: "Medium", ShortLabel: "med"},
			{ID: "high", Label: "High", ShortLabel: "high"},
		}
	case "long":
		return []slider.ReasoningLevel{
			{ID: "minimal", Label: "Minimal"},
			{ID: "balanced", Label: "Balanced"},
			{ID: "deep", Label: "Deep Thinking"},
			{ID: "extended", Label: "Extended Reasoning"},
			{ID: "max", Label: "Maximum Budget"},
		}
	case "dense7":
		return []slider.ReasoningLevel{
			{ID: "off", Label: "Off", ShortLabel: "off"},
			{ID: "minimal", Label: "Minimal", ShortLabel: "min"},
			{ID: "low", Label: "Low", ShortLabel: "low"},
			{ID: "medium", Label: "Medium", ShortLabel: "med"},
			{ID: "high", Label: "High", ShortLabel: "high"},
			{ID: "xhigh", Label: "Extra High", ShortLabel: "xhigh"},
			{ID: "max", Label: "Max", ShortLabel: "max"},
		}
	default:
		return []slider.ReasoningLevel{
			{ID: "low", Label: "Low", ShortLabel: "low"},
			{ID: "medium", Label: "Medium", ShortLabel: "med"},
			{ID: "high", Label: "High", ShortLabel: "high"},
			{ID: "xhigh", Label: "Extra High", ShortLabel: "xhigh"},
		}
	}
}

func renderBasicReasoningBar(c *ui.Context, d *basicReasoningBarDemo, compactPreview bool) {
	locale := c.Locale()
	d.seed()
	tok := theme.TokensFor(c.Theme())
	levels := basicReasoningLevels(d.PresetKey)

	var activeLevel slider.ReasoningLevel
	hasActive := false
	for _, lvl := range levels {
		if lvl.ID == d.Effort {
			activeLevel = lvl
			hasActive = true
			break
		}
	}
	if !hasActive && len(levels) > 0 {
		activeLevel = levels[len(levels)/2]
		d.Effort = activeLevel.ID
		hasActive = true
	}
	activeLabel := activeLevel.Label
	if activeLabel == "" {
		activeLabel = activeLevel.ShortLabel
	}

	if compactPreview {
		c.Key("basic-reasoning-preview")
		ui.Column(c).FillWidth().MaxWidth(340).Gap(8).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				ui.Text(c, composerToolbarCopy(locale, "FieldEffort")).
					FontSize(12).FontWeight(500).TextColor(tok.Text.Muted).SingleLine()
				badge := ui.Box(c).Padding(2, 8).Radius(10).Background(tok.Status.Neutral.Surface).Shrink(0)
				if tok.Mode == theme.AppearanceBlack {
					badge.Border(1, tok.Status.Neutral.Border)
				}
				badge.Children(func() {
					ui.Text(c, activeLabel).FontSize(11.5).FontWeight(600).TextColor(tok.Status.Neutral.Text).SingleLine()
				})
			})
			c.Key("preview-basic-slider")
			slider.BasicReasoningSlider(c, &d.Effort, levels, slider.BasicReasoningSliderOptions{
				Label:        modelSelectorCopy(locale, "BasicTitle"),
				ReduceMotion: d.ReduceMotion,
			})
		})
		return
	}

	cardW := float32(420)
	if d.WidthKey == "narrow" {
		// 220 DIP slider width + 2*18 DIP card padding + 2*1 DIP card border.
		cardW = 258
	}
	panelBorder := tok.Border.Base
	if tok.Mode == theme.AppearanceBlack {
		panelBorder = tok.Border.Control
	}

	c.Key("basic-reasoning-stage")
	ui.Column(c).FillWidth().AlignItems(ui.Center).Children(func() {
		ui.Column(c).Width(cardW).MaxWidthPercent(100).Padding(18).Gap(12).
			Radius(theme.RadiusPanel).Background(tok.Surface.Canvas).Border(1, panelBorder).
			Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
					ui.Row(c).AlignItems(ui.Center).Gap(7).MinWidth(0).Grow(1).Children(func() {
						ui.Icon(c, brands.Claude()).Size(17, 17).TextColor(tok.Text.Primary).Shrink(0).AccessHidden(true)
						ui.Text(c, "Claude Opus 5.5").MinWidth(0).FontSize(14).FontWeight(600).TextColor(tok.Text.Primary).SingleLine().Ellipsis("…")
					})
					badge := ui.Box(c).Padding(2, 8).Radius(10).Background(tok.Status.Neutral.Surface).Shrink(0)
					if tok.Mode == theme.AppearanceBlack {
						badge.Border(1, tok.Status.Neutral.Border)
					}
					badge.Children(func() {
						ui.Text(c, activeLabel).FontSize(11.5).FontWeight(600).TextColor(tok.Status.Neutral.Text).SingleLine()
					})
				})

				ui.Text(c, composerToolbarCopy(locale, "FieldEffort")).
					FontSize(12).FontWeight(500).TextColor(tok.Text.Muted).SingleLine()

				c.Key("basic-reasoning-slider")
				slider.BasicReasoningSlider(c, &d.Effort, levels, slider.BasicReasoningSliderOptions{
					Label:        modelSelectorCopy(locale, "BasicTitle"),
					Disabled:     d.Disabled,
					ReduceMotion: d.ReduceMotion,
					OnChange: func(id string) {
						d.LastAction = id
					},
				})
			})
	})
}

func renderBasicReasoningMatrix(c *ui.Context, locale string, reduceMotion bool) {
	tok := theme.TokensFor(c.Theme())
	cardBorder := tok.Border.Subtle
	if tok.Mode == theme.AppearanceBlack {
		cardBorder = tok.Border.Control
	}
	type caseCard struct {
		key    string
		title  string
		preset string
		effort string
		maxW   float32
	}
	cards := []caseCard{
		{key: "four", title: modelSelectorCopy(locale, "BasicMatrixStandard"), preset: "four", effort: "high", maxW: 0},
		{key: "narrow", title: modelSelectorCopy(locale, "BasicMatrixNarrow"), preset: "dense7", effort: "high", maxW: 220},
		{key: "long", title: modelSelectorCopy(locale, "BasicMatrixLong"), preset: "long", effort: "extended", maxW: 0},
		{key: "dense7", title: modelSelectorCopy(locale, "BasicMatrixDense"), preset: "dense7", effort: "xhigh", maxW: 0},
	}

	ui.Column(c).FillWidth().Gap(10).Children(func() {
		for row := 0; row < len(cards); row += 2 {
			c.Key(fmt.Sprintf("basic-matrix-row-%d", row/2))
			ui.Row(c).FillWidth().Wrap().Gap(12).Children(func() {
				for col := 0; col < 2 && row+col < len(cards); col++ {
					card := cards[row+col]
					levels := basicReasoningLevels(card.preset)
					frame := ui.Column(c.Key("basic-matrix-"+card.key)).Grow(1).MinWidth(260).Padding(14).Gap(8).
						Radius(theme.RadiusPanel).Background(tok.Surface.Base).Border(1, cardBorder)
					effort := ui.Local(frame, "effort", func() string { return card.effort })
					frame.Children(func() {
						ui.Text(c, card.title).FontSize(12).FontWeight(600).TextColor(tok.Text.Primary).SingleLine()
						slot := ui.Box(c).FillWidth().MinWidth(0)
						if card.maxW > 0 {
							slot.MaxWidth(card.maxW)
						}
						slot.Children(func() {
							c.Key("slider")
							slider.BasicReasoningSlider(c, effort, levels, slider.BasicReasoningSliderOptions{
								Label:        card.title,
								ReduceMotion: reduceMotion,
							})
						})
					})
				}
			})
		}
	})
}

func basicReasoningUsageSnippet() string {
	return `levels := []slider.ReasoningLevel{
	{ID: "low", Label: "Low", ShortLabel: "low"},
	{ID: "medium", Label: "Medium", ShortLabel: "med"},
	{ID: "high", Label: "High", ShortLabel: "high"},
	{ID: "xhigh", Label: "Extra High", ShortLabel: "xhigh"},
}

slider.BasicReasoningSlider(c, &effort, levels, slider.BasicReasoningSliderOptions{
	Label:    "Reasoning effort",
	OnChange: setEffort,
})`
}

func (s *State) modelSelectorBasicSections() []documentSection {
	d := &s.ModelSelectors.BasicForm
	if s.Browser.ModuleStageOnly {
		d = &s.ModelSelectors.BasicModule
	}
	sections := make([]documentSection, 0, 3)

	sections = append(sections, documentSection{
		ID:    "usage",
		Title: modelSelectorCopy(s.locale, "BasicTitle"),
		Body: func(c *ui.Context, _ float32) {
			locale := c.Locale()
			d.seed()
			code := ""
			if !s.Browser.ModuleStageOnly {
				code = basicReasoningUsageSnippet()
				ui.Text(c, modelSelectorCopy(locale, "BasicDesc")).
					FontSize(theme.FontBody).TextColor(c.Theme().TextMuted).LineHeight(1.6)
			}
			s.documentExample(c, documentExampleOptions{
				ID:    modelSelectorBasicID,
				Label: modelSelectorCopy(locale, "BasicTitle"),
				Code:  code,
				Preview: func() {
					renderBasicReasoningBar(c, d, false)
				},
				Settings: func() {
					c.Key("basic-preset")
					ui.Column(c).FillWidth().Gap(6).Children(func() {
						ui.Text(c, modelSelectorCopy(locale, "CodexPresetLabel")).
							FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
						segmented.Segmented(c, &d.PresetKey, []segmented.SegmentOption{
							{ID: "std3", Label: modelSelectorCopy(locale, "BasicPreset3")},
							{ID: "four", Label: modelSelectorCopy(locale, "BasicPreset4")},
							{ID: "long", Label: modelSelectorCopy(locale, "BasicPresetLong")},
							{ID: "dense7", Label: modelSelectorCopy(locale, "BasicPresetDense")},
						}, segmented.Options{
							Label:    modelSelectorCopy(locale, "CodexPresetLabel"),
							Size:     button.Small,
							OnChange: func(string) { c.After(0) },
						})
					})

					c.Key("basic-width")
					ui.Column(c).FillWidth().Gap(6).Children(func() {
						ui.Text(c, composerToolbarCopy(locale, "ExecPanelLayout")).
							FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
						segmented.Segmented(c, &d.WidthKey, []segmented.SegmentOption{
							{ID: "regular", Label: modelSelectorCopy(locale, "BasicWidthRegular")},
							{ID: "narrow", Label: modelSelectorCopy(locale, "BasicWidthNarrow")},
						}, segmented.Options{
							Label:    composerToolbarCopy(locale, "ExecPanelLayout"),
							Size:     button.Small,
							OnChange: func(string) { c.After(0) },
						})
					})

					c.Key("basic-quick-states")
					ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
						c.Key("basic-toggle-disabled")
						button.Button(c, modelSelectorCopy(locale, "ToggleDisabled"), button.Options{
							Style: button.Style{Size: button.Small},
						}).OnClick(func() {
							d.Disabled = !d.Disabled
						})
						c.Key("basic-toggle-reduce")
						button.Button(c, modelSelectorCopy(locale, "ToggleReduceMotion"), button.Options{
							Style: button.Style{Size: button.Small},
						}).OnClick(func() {
							d.ReduceMotion = !d.ReduceMotion
						})
					})
				},
				Feedback: func() {
					levels := basicReasoningLevels(d.PresetKey)
					status := galleryText(c.Locale(), "modelSelectorBasicFeedback", map[string]any{
						"effort": d.Effort,
						"count":  len(levels),
					})
					ui.Text(c, status).
						Role(ui.RoleStatus).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
				},
			})
		},
	})

	if !s.Browser.ModuleStageOnly {
		sections = append(sections, documentSection{
			ID:    "readouts",
			Title: modelSelectorCopy(s.locale, "BasicMatrixTitle"),
			Body: func(c *ui.Context, _ float32) {
				locale := c.Locale()
				ui.Text(c, modelSelectorCopy(locale, "BasicMatrixDesc")).
					FontSize(theme.FontBody).TextColor(c.Theme().TextMuted).LineHeight(1.6)
				renderBasicReasoningMatrix(c, locale, d.ReduceMotion)
			},
		})

		sections = append(sections, documentSection{
			ID:    "contract",
			Title: modelSelectorCopy(s.locale, "BasicContractTitle"),
			Body: func(c *ui.Context, _ float32) {
				ui.Text(c, modelSelectorCopy(c.Locale(), "BasicContract")).FontSize(theme.FontBody).LineHeight(1.7)
			},
		})
	}

	return sections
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
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}

// ---------------------------------------------------------------------------
// ModelSelector-03: Codex Ultra 思考条 (Codex Ultra Reasoning Bar)
// ---------------------------------------------------------------------------

type codexUltraBarDemo struct {
	Effort       string
	Speed        string
	PresetKey    string
	Disabled     bool
	ReduceMotion bool
	LastAction   string
	Seeded       bool
}

func (d *codexUltraBarDemo) seed() {
	if d.Seeded {
		return
	}
	d.Seeded = true
	d.Effort = "ultra"
	d.Speed = "standard"
	d.PresetKey = "codex6"
}

func codexReasoningLevels(preset string) []slider.ReasoningLevel {
	switch preset {
	case "compact4":
		return []slider.ReasoningLevel{
			{ID: "low", Label: "low", ShortLabel: "low"},
			{ID: "medium", Label: "medium", ShortLabel: "med"},
			{ID: "high", Label: "high", ShortLabel: "high"},
			{ID: "xhigh", Label: "xhigh", ShortLabel: "xhigh", Ultra: true},
		}
	case "flex6":
		return []slider.ReasoningLevel{
			{ID: "none", Label: "none", ShortLabel: "none"},
			{ID: "low", Label: "low", ShortLabel: "low"},
			{ID: "medium", Label: "medium", ShortLabel: "med"},
			{ID: "high", Label: "high", ShortLabel: "high"},
			{ID: "xhigh", Label: "xhigh", ShortLabel: "xhigh"},
			{ID: "max", Label: "max", ShortLabel: "max"},
		}
	default:
		return []slider.ReasoningLevel{
			{ID: "low", Label: "low", ShortLabel: "low"},
			{ID: "medium", Label: "medium", ShortLabel: "med"},
			{ID: "high", Label: "high", ShortLabel: "high"},
			{ID: "xhigh", Label: "xhigh", ShortLabel: "xhigh"},
			{ID: "max", Label: "max", ShortLabel: "max"},
			{ID: "ultra", Label: "ultra", ShortLabel: "ultra", Ultra: true},
		}
	}
}

func speedStringToReasoningSpeed(id string) slider.ReasoningSpeed {
	switch id {
	case "ultrafast":
		return slider.ReasoningSpeedUltrafast
	case "fast":
		return slider.ReasoningSpeedFast
	default:
		return slider.ReasoningSpeedStandard
	}
}

func renderCodexSpeedToggles(c *ui.Context, speedID *string, isUltra, disabled bool, onChange func(string)) {
	t := c.Theme()
	dark := t.Dark
	modes := gptExecutionSpeedModes()

	standardID := "standard"
	boosters := make([]composer.ExecutionSpeedMode, 0, len(modes))
	for _, m := range modes {
		if m.Speed == slider.ReasoningSpeedStandard {
			standardID = m.ID
			continue
		}
		boosters = append(boosters, m)
	}

	c.Key("codex-speed-toggles")
	ui.Row(c).Gap(6).AlignItems(ui.Center).Shrink(0).Children(func() {
		for _, m := range boosters {
			mode := m
			active := *speedID == mode.ID
			bg := t.Surface
			border := t.Border.Alpha(0.6)
			fg := t.TextMuted

			if active && !disabled {
				switch mode.Speed {
				case slider.ReasoningSpeedUltrafast:
					if isUltra {
						bg = ui.RGB(152, 89, 239).Alpha(0.18)
						border = ui.RGB(0, 194, 255).Alpha(0.55)
						fg = ui.RGB(135, 86, 232)
						if dark {
							fg = ui.RGB(108, 224, 255)
						}
					} else {
						bg = ui.RGB(0, 194, 255).Alpha(0.14)
						border = ui.RGB(0, 194, 255).Alpha(0.48)
						fg = ui.RGB(0, 132, 199)
						if dark {
							fg = ui.RGB(108, 224, 255)
						}
					}
				default:
					if isUltra {
						bg = ui.RGB(152, 89, 239).Alpha(0.16)
						border = ui.RGB(152, 89, 239).Alpha(0.45)
						fg = ui.RGB(135, 86, 232)
						if dark {
							fg = ui.RGB(189, 164, 255)
						}
					} else {
						bg = ui.RGB(2, 133, 255).Alpha(0.14)
						border = ui.RGB(2, 133, 255).Alpha(0.45)
						fg = ui.RGB(2, 133, 255)
						if dark {
							fg = ui.RGB(92, 179, 255)
						}
					}
				}
			}

			toggleVal := active
			c.Key("codex-speed-" + mode.ID)
			btn := ui.SwitchBase(c, &toggleVal).
				Row().
				Height(24).
				Padding(0, 8).
				Gap(4).
				Radius(12).
				AlignItems(ui.Center).
				Justify(ui.Center).
				Shrink(0).
				Disabled(disabled).
				Label(mode.Label).
				Tooltip(mode.Label).
				Background(bg).
				Border(1, border)

			if disabled {
				btn.Opacity(0.5)
			} else {
				btn.Cursor(ui.CursorPointer)
				if !active && (btn.Hovered() || btn.Focused()) {
					btn.Background(t.SurfaceHover)
					fg = t.Text
				}
				id := mode.ID
				btn.OnChange(func() {
					next := id
					if !toggleVal {
						next = standardID
					}
					*speedID = next
					if onChange != nil {
						onChange(next)
					}
				})
			}

			btn.Children(func() {
				if mode.Icon != nil {
					icSize := float32(12)
					if mode.Speed == slider.ReasoningSpeedUltrafast {
						icSize = 13.5
					}
					ui.Icon(c, mode.Icon).Size(icSize, icSize).TextColor(fg).Shrink(0).AccessHidden(true)
				}
				weight := 500
				if active {
					weight = 600
				}
				ui.Text(c, mode.Label).FontSize(11.5).FontWeight(weight).TextColor(fg).SingleLine().AccessHidden(true)
			})
		}
	})
}

func renderCodexUltraBar(c *ui.Context, d *codexUltraBarDemo, compactPreview bool) {
	locale := c.Locale()
	d.seed()
	t := c.Theme()
	dark := t.Dark
	levels := codexReasoningLevels(d.PresetKey)

	// Keep effort valid across preset switches.
	var activeLevel slider.ReasoningLevel
	hasActive := false
	for _, lvl := range levels {
		if lvl.ID == d.Effort {
			activeLevel = lvl
			hasActive = true
			break
		}
	}
	if !hasActive && len(levels) > 0 {
		activeLevel = levels[len(levels)-1]
		d.Effort = activeLevel.ID
		hasActive = true
	}
	isUltra := hasActive && activeLevel.Ultra
	speed := speedStringToReasoningSpeed(d.Speed)

	if compactPreview {
		c.Key("codex-ultra-preview")
		ui.Column(c).FillWidth().MaxWidth(340).Gap(8).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				ui.Text(c, activeLevel.Label).FontSize(12).FontWeight(600).TextColor(t.TextMuted).SingleLine()
				renderCodexSpeedToggles(c, &d.Speed, isUltra, false, nil)
			})
			c.Key("preview-slider")
			slider.ReasoningSlider(c, &d.Effort, levels, slider.ReasoningSliderOptions{
				Label:        modelSelectorCopy(locale, "CodexTitle"),
				Speed:        speed,
				ReduceMotion: d.ReduceMotion,
			})
		})
		return
	}

	c.Key("codex-ultra-stage")
	ui.Column(c).FillWidth().AlignItems(ui.Center).Children(func() {
		ui.Column(c).Width(420).MaxWidthPercent(100).Padding(18).Gap(12).
			Radius(theme.RadiusPanel).Background(t.Background).Border(1, t.Border).
			Children(func() {
				// Header row: OpenAI / Codex identity + live effort pill.
				ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
					ui.Row(c).AlignItems(ui.Center).Gap(7).MinWidth(0).Grow(1).Children(func() {
						ui.Icon(c, brands.OpenAI()).Size(17, 17).TextColor(t.Text).Shrink(0).AccessHidden(true)
						ui.Text(c, "GPT-6.2 Sol · Codex").FontSize(14).FontWeight(600).TextColor(t.Text).SingleLine()
					})
					badgeBg := ui.RGB(2, 133, 255).Alpha(0.14)
					badgeFg := ui.RGB(2, 133, 255)
					if isUltra {
						badgeBg = ui.RGB(152, 89, 239).Alpha(0.18)
						badgeFg = ui.RGB(135, 86, 232)
						if dark {
							badgeFg = ui.RGB(189, 164, 255)
						}
					} else if speed == slider.ReasoningSpeedUltrafast {
						badgeBg = ui.RGB(0, 194, 255).Alpha(0.16)
						badgeFg = ui.RGB(0, 132, 199)
						if dark {
							badgeFg = ui.RGB(108, 224, 255)
						}
					}
					ui.Box(c).Padding(2, 8).Radius(10).Background(badgeBg).Shrink(0).Children(func() {
						ui.Text(c, activeLevel.Label).FontSize(11.5).FontWeight(600).TextColor(badgeFg).SingleLine()
					})
				})

				// Effort title row + mutually-exclusive lightweight speed toggles (Fast / Ultrafast).
				ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
					ui.Text(c, composerToolbarCopy(locale, "FieldEffort")).
						FontSize(12).FontWeight(500).TextColor(t.TextMuted).SingleLine()
					renderCodexSpeedToggles(c, &d.Speed, isUltra, d.Disabled, func(id string) {
						d.LastAction = fmt.Sprintf("%s · %s", d.Effort, id)
					})
				})

				c.Key("codex-ultra-slider")
				slider.ReasoningSlider(c, &d.Effort, levels, slider.ReasoningSliderOptions{
					Label:        modelSelectorCopy(locale, "CodexTitle"),
					Speed:        speed,
					Disabled:     d.Disabled,
					ReduceMotion: d.ReduceMotion,
					OnChange: func(id string) {
						d.LastAction = fmt.Sprintf("%s · %s", id, d.Speed)
					},
				})
			})
	})
}

func renderCodexStateMatrix(c *ui.Context, locale string, reduceMotion bool) {
	t := c.Theme()
	levels := codexReasoningLevels("codex6")
	type presetCard struct {
		key    string
		title  string
		effort string
		speed  slider.ReasoningSpeed
	}
	cards := []presetCard{
		{key: "std", title: "Standard · high", effort: "high", speed: slider.ReasoningSpeedStandard},
		{key: "fast", title: "Fast · high", effort: "high", speed: slider.ReasoningSpeedFast},
		{key: "ultrafast", title: "Ultrafast · high", effort: "high", speed: slider.ReasoningSpeedUltrafast},
		{key: "ultra-warp", title: "Ultra + Ultrafast", effort: "ultra", speed: slider.ReasoningSpeedUltrafast},
	}

	ui.Column(c).FillWidth().Gap(10).Children(func() {
		for row := 0; row < len(cards); row += 2 {
			c.Key(fmt.Sprintf("codex-matrix-row-%d", row/2))
			ui.Row(c).FillWidth().Wrap().Gap(12).Children(func() {
				for col := 0; col < 2 && row+col < len(cards); col++ {
					card := cards[row+col]
					frame := ui.Column(c.Key("matrix-"+card.key)).Grow(1).MinWidth(260).Padding(14).Gap(8).
						Radius(theme.RadiusPanel).Background(t.Surface).Border(1, t.Border.Alpha(0.6))
					effort := ui.Local(frame, "effort", func() string { return card.effort })
					frame.Children(func() {
						title := card.title
						if *effort != card.effort {
							title = strings.Replace(title, card.effort, *effort, 1)
							if card.key == "ultra-warp" {
								title = *effort + " + Ultrafast"
							}
						}
						ui.Text(c, title).FontSize(12).FontWeight(600).TextColor(t.Text).SingleLine()
						c.Key("slider")
						slider.ReasoningSlider(c, effort, levels, slider.ReasoningSliderOptions{
							Label:        card.title,
							Speed:        card.speed,
							ReduceMotion: reduceMotion,
						})
					})
				}
			})
		}
	})
}

func codexUltraUsageSnippet() string {
	return `levels := []slider.ReasoningLevel{
	{ID: "low", Label: "low", ShortLabel: "low"},
	{ID: "medium", Label: "medium", ShortLabel: "med"},
	{ID: "high", Label: "high", ShortLabel: "high"},
	{ID: "xhigh", Label: "xhigh", ShortLabel: "xhigh"},
	{ID: "max", Label: "max", ShortLabel: "max"},
	{ID: "ultra", Label: "ultra", ShortLabel: "ultra", Ultra: true},
}

slider.ReasoningSlider(c, &effort, levels, slider.ReasoningSliderOptions{
	Label:    "Codex reasoning effort",
	Speed:    speed, // slider.ReasoningSpeedStandard | ReasoningSpeedFast | ReasoningSpeedUltrafast
	OnChange: setEffort,
})`
}

func (s *State) modelSelectorCodexSections() []documentSection {
	d := &s.ModelSelectors.CodexForm
	if s.Browser.ModuleStageOnly {
		d = &s.ModelSelectors.CodexModule
	}
	sections := make([]documentSection, 0, 3)

	sections = append(sections, documentSection{
		ID:    "usage",
		Title: modelSelectorCopy(s.locale, "CodexTitle"),
		Body: func(c *ui.Context, _ float32) {
			locale := c.Locale()
			d.seed()
			code := ""
			if !s.Browser.ModuleStageOnly {
				code = codexUltraUsageSnippet()
				ui.Text(c, modelSelectorCopy(locale, "CodexDesc")).
					FontSize(theme.FontBody).TextColor(c.Theme().TextMuted).LineHeight(1.6)
			}
			s.documentExample(c, documentExampleOptions{
				ID:    modelSelectorCodexID,
				Label: modelSelectorCopy(locale, "CodexTitle"),
				Code:  code,
				Preview: func() {
					renderCodexUltraBar(c, d, false)
				},
				Settings: func() {
					c.Key("codex-preset")
					ui.Column(c).FillWidth().Gap(6).Children(func() {
						ui.Text(c, modelSelectorCopy(locale, "CodexPresetLabel")).
							FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
						segmented.Segmented(c, &d.PresetKey, []segmented.SegmentOption{
							{ID: "codex6", Label: modelSelectorCopy(locale, "CodexPreset6")},
							{ID: "compact4", Label: modelSelectorCopy(locale, "CodexPreset4")},
							{ID: "flex6", Label: modelSelectorCopy(locale, "CodexPresetFlex")},
						}, segmented.Options{
							Label:    modelSelectorCopy(locale, "CodexPresetLabel"),
							Size:     button.Small,
							OnChange: func(string) { c.After(0) },
						})
					})

					c.Key("codex-quick-states")
					ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
						c.Key("codex-state-ultra-std")
						button.Button(c, "Ultra · Standard", button.Options{
							Style: button.Style{Size: button.Small},
						}).OnClick(func() {
							d.PresetKey = "codex6"
							d.Effort = "ultra"
							d.Speed = "standard"
						})
						c.Key("codex-state-high-fast")
						button.Button(c, "High · Fast", button.Options{
							Style: button.Style{Size: button.Small},
						}).OnClick(func() {
							d.Effort = "high"
							d.Speed = "fast"
						})
						c.Key("codex-state-high-ufast")
						button.Button(c, "High · Ultrafast", button.Options{
							Style: button.Style{Size: button.Small},
						}).OnClick(func() {
							d.Effort = "high"
							d.Speed = "ultrafast"
						})
						c.Key("codex-state-ultra-ufast")
						button.Button(c, "Ultra · Ultrafast", button.Options{
							Style: button.Style{Size: button.Small},
						}).OnClick(func() {
							d.PresetKey = "codex6"
							d.Effort = "ultra"
							d.Speed = "ultrafast"
						})
						c.Key("codex-toggle-disabled")
						button.Button(c, modelSelectorCopy(locale, "ToggleDisabled"), button.Options{
							Style: button.Style{Size: button.Small},
						}).OnClick(func() {
							d.Disabled = !d.Disabled
						})
						c.Key("codex-toggle-reduce")
						button.Button(c, modelSelectorCopy(locale, "ToggleReduceMotion"), button.Options{
							Style: button.Style{Size: button.Small},
						}).OnClick(func() {
							d.ReduceMotion = !d.ReduceMotion
						})
					})
				},
				Feedback: func() {
					status := galleryText(c.Locale(), "modelSelectorCodexFeedback", map[string]any{
						"effort": d.Effort,
						"speed":  d.Speed,
					})
					ui.Text(c, status).
						Role(ui.RoleStatus).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
				},
			})
		},
	})

	if !s.Browser.ModuleStageOnly {
		sections = append(sections, documentSection{
			ID:    "states",
			Title: modelSelectorCopy(s.locale, "CodexStatesTitle"),
			Body: func(c *ui.Context, _ float32) {
				locale := c.Locale()
				ui.Text(c, modelSelectorCopy(locale, "CodexStatesDesc")).
					FontSize(theme.FontBody).TextColor(c.Theme().TextMuted).LineHeight(1.6)
				renderCodexStateMatrix(c, locale, d.ReduceMotion)
			},
		})

		sections = append(sections, documentSection{
			ID:    "contract",
			Title: modelSelectorCopy(s.locale, "CodexContractTitle"),
			Body: func(c *ui.Context, _ float32) {
				ui.Text(c, modelSelectorCopy(c.Locale(), "CodexContract")).FontSize(theme.FontBody).LineHeight(1.7)
			},
		})
	}

	return sections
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
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}

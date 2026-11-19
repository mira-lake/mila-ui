package gallery

import (
	"fmt"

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
	modelSelectorCodexID   = "model-selector-codex-ultra"
)

type modelSelectorFamily struct {
	SessionForm, SessionModule, SessionPreview modelSelectorSessionDemo
	CodexForm, CodexModule, CodexPreview       codexUltraBarDemo
}

func (f *modelSelectorFamily) close() {
	for _, d := range []*modelSelectorSessionDemo{&f.SessionForm, &f.SessionModule, &f.SessionPreview} {
		d.close()
	}
}

type modelSelectorSessionDemo struct {
	Panel             composer.ExecutionState
	Trigger           composer.ExecutionState
	Provider          string
	Model             string
	Effort            string
	Speed             string
	Fast              bool
	Permission        string
	Favorites         map[string]bool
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
	d.Provider = "codex"
	d.Model = "gpt-6.2-sol"
	d.Effort = "xhigh"
	d.Speed = "standard"
	d.Fast = false
	d.Permission = "auto-review"
	d.PanelWidthKey = "wide"
	d.LevelSlotKey = "default"
	d.Favorites = map[string]bool{
		"gpt-6.2-sol":        true,
		"claude-opus-5-5":    true,
		"gu/gemini-4-neon":   true,
		"gu/gemini-4-carbon": true,
		"kimi-code/k3.1-pro": true,
	}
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

func syncExecutionModelSelection(models []composer.ExecutionModel, modelID string, effort *string, speed *string, fast *bool) {
	for _, m := range models {
		if m.ID != modelID {
			continue
		}
		if len(m.SupportedEfforts) > 0 {
			found := false
			for _, lvl := range m.SupportedEfforts {
				if lvl.ID == *effort {
					found = true
					break
				}
			}
			if !found {
				if m.DefaultEffort != "" {
					*effort = m.DefaultEffort
				} else {
					*effort = m.SupportedEfforts[0].ID
				}
			}
		}
		if len(m.SupportedSpeeds) > 0 {
			found := false
			for _, sp := range m.SupportedSpeeds {
				if sp.ID == *speed {
					found = true
					*fast = sp.Speed != slider.ReasoningSpeedStandard
					break
				}
			}
			if !found {
				if m.DefaultSpeed != "" {
					*speed = m.DefaultSpeed
				} else {
					*speed = m.SupportedSpeeds[0].ID
				}
				*fast = false
			}
		}
		return
	}
}

func (d *modelSelectorSessionDemo) executionOptions(locale string) composer.ExecutionOptions {
	models := composerToolbarExecutionModels(locale, d.Favorites)
	syncExecutionModelSelection(models, d.Model, &d.Effort, &d.Speed, &d.Fast)

	var customRenderer composer.ExecutionLevelRenderer
	if d.LevelSlotKey == "custom" {
		customRenderer = renderDemoCustomLevelSlot(locale)
	}

	return composer.ExecutionOptions{
		Providers:  composerToolbarExecutionProviders(locale),
		ProviderID: d.Provider,
		OnProviderChange: func(id string) {
			d.Provider = id
			d.LastAction = "provider"
			d.LastDetail = galleryText(locale, "composerToolbarFeedbackSelector", map[string]any{
				"field": composerToolbarCopy(locale, "FieldProvider"),
				"value": id,
			})
		},
		Models:  models,
		ModelID: d.Model,
		OnModelChange: func(id string) {
			d.Model = id
			syncExecutionModelSelection(models, d.Model, &d.Effort, &d.Speed, &d.Fast)
			d.LastAction = "model"
			d.LastDetail = galleryText(locale, "composerToolbarFeedbackSelector", map[string]any{
				"field": composerToolbarCopy(locale, "FieldModel"),
				"value": id,
			})
		},
		OnToggleFavorite: func(modelID string) {
			if d.Favorites == nil {
				d.Favorites = map[string]bool{}
			}
			d.Favorites[modelID] = !d.Favorites[modelID]
		},
		Effort: d.Effort,
		OnEffortChange: func(id string) {
			d.Effort = id
			d.LastAction = "effort"
			d.LastDetail = galleryText(locale, "composerToolbarFeedbackSelector", map[string]any{
				"field": composerToolbarCopy(locale, "FieldEffort"),
				"value": id,
			})
		},
		RenderLevel: customRenderer,
		Speed:       d.Speed,
		OnSpeedChange: func(id string) {
			d.Speed = id
			d.Fast = id != "standard"
			d.LastAction = "speed"
			d.LastDetail = galleryText(locale, "composerToolbarFeedbackSelector", map[string]any{
				"field": modelSelectorCopy(locale, "FieldSpeed"),
				"value": id,
			})
		},
		Fast: d.Fast,
		OnFastChange: func(on bool) {
			d.Fast = on
			if !on {
				d.Speed = "standard"
			} else if d.Speed == "standard" || d.Speed == "" {
				d.Speed = "fast"
			}
			d.LastAction = "fast"
			val := composerToolbarCopy(locale, "FastOff")
			if on {
				val = composerToolbarCopy(locale, "FastOn")
			}
			d.LastDetail = galleryText(locale, "composerToolbarFeedbackSelector", map[string]any{
				"field": composerToolbarCopy(locale, "FieldFast"),
				"value": val,
			})
		},
		Permissions:  composerToolbarExecutionPermissions(locale),
		PermissionID: d.Permission,
		OnPermissionChange: func(id string) {
			d.Permission = id
			d.LastAction = "permission"
			d.LastDetail = galleryText(locale, "composerToolbarFeedbackSelector", map[string]any{
				"field": composerToolbarCopy(locale, "FieldPermission"),
				"value": id,
			})
		},
		ShowPermissionInTrigger: d.ShowPermInTrigger,
	}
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
	Models:             models,      // SupportedEfforts, SupportedSpeeds, optional RenderLevel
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
		Title: modelSelectorCopy(s.locale, "SessionTitle"),
		Body: func(c *ui.Context, _ float32) {
			locale := c.Locale()
			d.seed()
			code := ""
			if !s.Browser.ModuleStageOnly {
				code = modelSelectorSessionUsageSnippet()
				ui.Text(c, modelSelectorCopy(locale, "SessionDesc")).
					FontSize(theme.FontBody).TextColor(c.Theme().TextMuted).LineHeight(1.6)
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
						}, segmented.SegmentedOptions{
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
						}, segmented.SegmentedOptions{
							Label:    composerToolbarCopy(locale, "ExecLevelSlot"),
							Size:     button.Small,
							OnChange: func(string) { c.After(0) },
						})
					})

					c.Key("exec-quick-toggles")
					ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
						c.Key("toggle-perm-label")
						button.Button(c, composerToolbarCopy(locale, "ExecShowPerm"), button.ButtonOptions{
							Style: button.ButtonStyle{Size: button.Small},
						}).OnClick(func() {
							d.ShowPermInTrigger = !d.ShowPermInTrigger
						})
						c.Key("preset-ultra-ultrafast")
						button.Button(c, "Ultra + Ultrafast", button.ButtonOptions{
							Style: button.ButtonStyle{Size: button.Small},
						}).OnClick(func() {
							d.Provider = "codex"
							d.Model = "gpt-6.2-sol"
							d.Effort = "ultra"
							d.Speed = "ultrafast"
							d.Fast = true
						})
						c.Key("preset-ultra-fast")
						button.Button(c, "Ultra + Fast", button.ButtonOptions{
							Style: button.ButtonStyle{Size: button.Small},
						}).OnClick(func() {
							d.Provider = "codex"
							d.Model = "gpt-6.2-sol"
							d.Effort = "ultra"
							d.Speed = "fast"
							d.Fast = true
						})
						c.Key("preset-opencode")
						button.Button(c, "OpenCode (18)", button.ButtonOptions{
							Style: button.ButtonStyle{Size: button.Small},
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
		Purpose:          modelSelectorCopy("zh-Hans", "SessionPurpose"),
		NavigationGroup:  "AI 组件",
		NavigationModule: "模型选择器",
		Category:         "AI 输入",
		Doc:              "docs/components/composer.md",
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
// ModelSelector-02: Codex Ultra 思考条 (Codex Ultra Reasoning Bar)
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

func codexReasoningLevels(locale, preset string) []slider.ReasoningLevel {
	ultraWarn := composerToolbarCopy(locale, "EffortUltraWarn")
	switch preset {
	case "compact4":
		return []slider.ReasoningLevel{
			{ID: "low", Label: "low", ShortLabel: "low"},
			{ID: "medium", Label: "medium", ShortLabel: "med"},
			{ID: "high", Label: "high", ShortLabel: "high"},
			{ID: "xhigh", Label: "xhigh", ShortLabel: "xhigh", Ultra: true, Warning: ultraWarn},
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
			{ID: "ultra", Label: "ultra", ShortLabel: "ultra", Ultra: true, Warning: ultraWarn},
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
	levels := codexReasoningLevels(locale, d.PresetKey)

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
					ui.Text(c, modelSelectorCopy(locale, "FieldEffort")).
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

				// Calm live hint line.
				note := modelSelectorCopy(locale, "CodexHintDefault")
				noteColor := t.TextMuted.Alpha(0.85)
				if isUltra && activeLevel.Warning != "" {
					note = activeLevel.Warning
					noteColor = ui.RGB(135, 86, 232)
					if dark {
						noteColor = ui.RGB(189, 164, 255)
					}
				} else if speed == slider.ReasoningSpeedUltrafast {
					note = modelSelectorCopy(locale, "CodexHintUltrafast")
					noteColor = ui.RGB(0, 132, 199)
					if dark {
						noteColor = ui.RGB(108, 224, 255)
					}
				} else if speed == slider.ReasoningSpeedFast {
					note = modelSelectorCopy(locale, "CodexHintFast")
					noteColor = ui.RGB(2, 133, 255)
				}
				ui.Box(c).FillWidth().MinHeight(16).Children(func() {
					ui.Text(c, note).FontSize(11).TextColor(noteColor).SingleLine()
				})
			})
	})
}

func renderCodexStateMatrix(c *ui.Context, locale string, reduceMotion bool) {
	t := c.Theme()
	levels := codexReasoningLevels(locale, "codex6")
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
					eff := card.effort
					c.Key("matrix-" + card.key)
					ui.Column(c).Grow(1).MinWidth(260).Padding(14).Gap(8).
						Radius(theme.RadiusPanel).Background(t.Surface).Border(1, t.Border.Alpha(0.6)).
						Children(func() {
							ui.Text(c, card.title).FontSize(12).FontWeight(600).TextColor(t.Text).SingleLine()
							c.Key("slider")
							slider.ReasoningSlider(c, &eff, levels, slider.ReasoningSliderOptions{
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
	{ID: "ultra", Label: "ultra", ShortLabel: "ultra", Ultra: true, Warning: "Uses more tokens and takes longer"},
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
						}, segmented.SegmentedOptions{
							Label:    modelSelectorCopy(locale, "CodexPresetLabel"),
							Size:     button.Small,
							OnChange: func(string) { c.After(0) },
						})
					})

					c.Key("codex-quick-states")
					ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
						c.Key("codex-state-ultra-std")
						button.Button(c, "Ultra · Standard", button.ButtonOptions{
							Style: button.ButtonStyle{Size: button.Small},
						}).OnClick(func() {
							d.PresetKey = "codex6"
							d.Effort = "ultra"
							d.Speed = "standard"
						})
						c.Key("codex-state-high-fast")
						button.Button(c, "High · Fast", button.ButtonOptions{
							Style: button.ButtonStyle{Size: button.Small},
						}).OnClick(func() {
							d.Effort = "high"
							d.Speed = "fast"
						})
						c.Key("codex-state-high-ufast")
						button.Button(c, "High · Ultrafast", button.ButtonOptions{
							Style: button.ButtonStyle{Size: button.Small},
						}).OnClick(func() {
							d.Effort = "high"
							d.Speed = "ultrafast"
						})
						c.Key("codex-state-ultra-ufast")
						button.Button(c, "Ultra · Ultrafast", button.ButtonOptions{
							Style: button.ButtonStyle{Size: button.Small},
						}).OnClick(func() {
							d.PresetKey = "codex6"
							d.Effort = "ultra"
							d.Speed = "ultrafast"
						})
						c.Key("codex-toggle-disabled")
						button.Button(c, modelSelectorCopy(locale, "ToggleDisabled"), button.ButtonOptions{
							Style: button.ButtonStyle{Size: button.Small},
						}).OnClick(func() {
							d.Disabled = !d.Disabled
						})
						c.Key("codex-toggle-reduce")
						button.Button(c, modelSelectorCopy(locale, "ToggleReduceMotion"), button.ButtonOptions{
							Style: button.ButtonStyle{Size: button.Small},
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
		Doc:              "docs/components/slider.md",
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

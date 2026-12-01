package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ---------------------------------------------------------------------------
// ModelSelector-02: 通用基础思考条 (Basic Reasoning Bar)
// ---------------------------------------------------------------------------

type basicReasoningBarDemo struct {
	Effort        string
	PresetKey     string
	WidthKey      string
	Disabled      bool
	ReduceMotion  bool
	LastAction    string
	Seeded        bool
	MatrixEfforts [4]string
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
			Radius(theme.TokensOf(c).Radius.Panel).Background(tok.Surface.Canvas).Border(1, panelBorder).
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
	renderBasicReasoningMatrixWithEfforts(c, locale, reduceMotion, nil)
}

func renderBasicReasoningMatrixWithEfforts(c *ui.Context, locale string, reduceMotion bool, efforts *[4]string) {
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
					idx := row + col
					card := cards[idx]
					levels := basicReasoningLevels(card.preset)
					frame := ui.Column(c.Key("basic-matrix-"+card.key)).Grow(1).MinWidth(260).Padding(14).Gap(8).
						Radius(theme.TokensOf(c).Radius.Panel).Background(tok.Surface.Base).Border(1, cardBorder)
					var effort *string
					if efforts != nil {
						if efforts[idx] == "" {
							efforts[idx] = card.effort
						}
						effort = &efforts[idx]
					} else {
						effort = ui.Local(frame, "effort", func() string { return card.effort })
					}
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
					FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted).LineHeight(1.6)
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
							FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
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
							FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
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
						Role(ui.RoleStatus).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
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
					FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted).LineHeight(1.6)
				renderBasicReasoningMatrixWithEfforts(c, locale, d.ReduceMotion, &d.MatrixEfforts)
			},
		})

		sections = append(sections, documentSection{
			ID:    "contract",
			Title: modelSelectorCopy(s.locale, "BasicContractTitle"),
			Body: func(c *ui.Context, _ float32) {
				ui.Text(c, modelSelectorCopy(c.Locale(), "BasicContract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
			},
		})
	}

	return sections
}

// ---------------------------------------------------------------------------
// ModelSelector-03: Codex Ultra 思考条 (Codex Ultra Reasoning Bar)
// ---------------------------------------------------------------------------

type codexUltraBarDemo struct {
	Effort        string
	Speed         string
	PresetKey     string
	Disabled      bool
	ReduceMotion  bool
	LastAction    string
	Seeded        bool
	MatrixEfforts [4]string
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
			Radius(theme.TokensOf(c).Radius.Panel).Background(t.Background).Border(1, t.Border).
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
	renderCodexStateMatrixWithEfforts(c, locale, reduceMotion, nil)
}

func renderCodexStateMatrixWithEfforts(c *ui.Context, locale string, reduceMotion bool, efforts *[4]string) {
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
					idx := row + col
					card := cards[idx]
					frame := ui.Column(c.Key("matrix-"+card.key)).Grow(1).MinWidth(260).Padding(14).Gap(8).
						Radius(theme.TokensOf(c).Radius.Panel).Background(t.Surface).Border(1, t.Border.Alpha(0.6))
					var effort *string
					if efforts != nil {
						if efforts[idx] == "" {
							efforts[idx] = card.effort
						}
						effort = &efforts[idx]
					} else {
						effort = ui.Local(frame, "effort", func() string { return card.effort })
					}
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
					FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted).LineHeight(1.6)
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
							FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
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
						Role(ui.RoleStatus).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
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
					FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted).LineHeight(1.6)
				renderCodexStateMatrixWithEfforts(c, locale, d.ReduceMotion, &d.MatrixEfforts)
			},
		})

		sections = append(sections, documentSection{
			ID:    "contract",
			Title: modelSelectorCopy(s.locale, "CodexContractTitle"),
			Body: func(c *ui.Context, _ float32) {
				ui.Text(c, modelSelectorCopy(c.Locale(), "CodexContract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
			},
		})
	}

	return sections
}

package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ---------------------------------------------------------------------------
// ModelSelector-02: 通用基础思考条 (Basic Reasoning Bar)
// ---------------------------------------------------------------------------

type basicReasoningBarDemo struct {
	Effort        *ui.Signal[string]
	PresetKey     *ui.Signal[string]
	WidthKey      *ui.Signal[string]
	Disabled      *ui.Signal[bool]
	ReduceMotion  *ui.Signal[bool]
	LastAction    string
	Seeded        bool
	MatrixEfforts [4]*ui.Signal[string]
}

func (d *basicReasoningBarDemo) seed() {
	if d.Seeded {
		return
	}
	d.Seeded = true
	d.Disabled = ui.NewSignal(false)
	d.ReduceMotion = ui.NewSignal(false)
	d.Effort = ui.NewSignal("high")
	d.PresetKey = ui.NewSignal("four")
	d.WidthKey = ui.NewSignal("regular")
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

func memoReasoningLevels(fn func() []slider.ReasoningLevel) func() []slider.ReasoningLevel {
	var cur []slider.ReasoningLevel
	var has bool
	ver := memoVersion(func() bool {
		next := fn()
		if !has || !reasoningLevelsEqual(cur, next) {
			cur, has = next, true
			return true
		}
		return false
	})
	return func() []slider.ReasoningLevel { ver.Get(); return cur }
}

func reasoningSelection(levels func() []slider.ReasoningLevel, effort *ui.Signal[string], last bool) func() slider.ReasoningLevel {
	var cur slider.ReasoningLevel
	var has bool
	ver := memoVersion(func() bool {
		options, id := levels(), effort.Get()
		var next slider.ReasoningLevel
		found := false
		for _, level := range options {
			if level.ID == id {
				next, found = level, true
				break
			}
		}
		if !found {
			if last {
				next = options[len(options)-1]
			} else {
				next = options[len(options)/2]
			}
		}
		if !has || next != cur {
			cur, has = next, true
			return true
		}
		return false
	})
	active := func() slider.ReasoningLevel { ver.Get(); return cur }
	readers.WatchString(func() string { return active().ID }, func(id, _ string) { effort.Set(id) })
	return active
}

func reasoningLevelsEqual(a, b []slider.ReasoningLevel) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func renderBasicReasoningBar(d *basicReasoningBarDemo, compactPreview bool) {
	c := ui.Current()
	locale := c.Locale()
	d.seed()
	levels := memoReasoningLevels(func() []slider.ReasoningLevel { return basicReasoningLevels(d.PresetKey.Get()) })
	active := reasoningSelection(levels, d.Effort, false)
	activeLabel := func() string {
		lvl := active()
		if lvl.Label != "" {
			return lvl.Label
		}
		return lvl.ShortLabel
	}
	if compactPreview {
		ui.Column().Key("basic-reasoning-preview").Style(style.Width(style.Fill), style.MaxWidth(340), style.Gap(8)).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
				ui.Text(composerToolbarCopy(locale, "FieldEffort")).
					Style(style.FontSize(12), style.FontWeight(500), paintutil.MutedText(theme.TokensOf()), style.SingleLine(true))

				badge := ui.Box().Style(style.Padding(2, 8), style.Radius(10), style.Background(theme.Color(func(tok *theme.Tokens) style.Color { return tok.Status.Neutral.Surface })), style.NoShrink(true))
				badge.Style(theme.Style(func(tok *theme.Tokens) style.Attr {
					if tok.Mode == theme.AppearanceBlack {
						return style.Of(style.BorderWidth(1), style.BorderColor(tok.Status.Neutral.Border))
					}
					return style.BorderWidth(0)
				}))
				badge.Children(func() {
					ui.Text(activeLabel).Style(style.FontSize(11.5), style.FontWeight(600), style.TextColor(theme.Color(func(tok *theme.Tokens) style.Color { return tok.Status.Neutral.Text })), style.SingleLine(true))
				})
			})

			galleryWithReduced(d.ReduceMotion.Get, func() {
				slider.BasicReasoningSlider(d.Effort, levels, slider.BasicReasoningSliderOptions{
					Label: prop.Str(modelSelectorCopy(locale, "BasicTitle")),
				}).Key("preview-basic-slider")
			})
		})
		return
	}

	cardW := func() float32 {
		if d.WidthKey.Get() == "narrow" {
			return 258
		}
		return 420
	}
	panelBorder := theme.Color(func(tok *theme.Tokens) style.Color {
		if tok.Mode == theme.AppearanceBlack {
			return tok.Border.Control
		}
		return tok.Border.Base
	})
	ui.Column().Key("basic-reasoning-stage").Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
		ui.Column().Style(style.Width(cardW), style.MaxWidth(style.Percent(100)), style.Padding(18), style.Gap(12), paintutil.PanelRadius(theme.TokensOf()), style.Background(theme.Color(func(tok *theme.Tokens) style.Color { return tok.Surface.Canvas })), style.BorderWidth(1), style.BorderColor(panelBorder)).
			Children(func() {
				ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
					ui.Row().Style(style.Align(style.Center), style.Gap(7), style.MinWidth(0), style.Grow(1)).Children(func() {
						ui.Icon(brands.Claude()).Style(style.Width(17), style.Height(17), paintutil.PrimaryText(theme.TokensOf()), style.NoShrink(true)).AccessHidden(true)

						ui.Text("Claude Opus 5.5").Style(style.MinWidth(0), style.FontSize(14), style.FontWeight(600), paintutil.PrimaryText(theme.TokensOf()), style.SingleLine(true), style.Ellipsis("…"))
					})

					badge := ui.Box().Style(style.Padding(2, 8), style.Radius(10), style.Background(theme.Color(func(tok *theme.Tokens) style.Color { return tok.Status.Neutral.Surface })), style.NoShrink(true))
					badge.Style(theme.Style(func(tok *theme.Tokens) style.Attr {
						if tok.Mode == theme.AppearanceBlack {
							return style.Of(style.BorderWidth(1), style.BorderColor(tok.Status.Neutral.Border))
						}
						return style.BorderWidth(0)
					}))
					badge.Children(func() {
						ui.Text(activeLabel).Style(style.FontSize(11.5), style.FontWeight(600), style.TextColor(theme.Color(func(tok *theme.Tokens) style.Color { return tok.Status.Neutral.Text })), style.SingleLine(true))
					})
				})

				ui.Text(composerToolbarCopy(locale, "FieldEffort")).
					Style(style.FontSize(12), style.FontWeight(500), paintutil.MutedText(theme.TokensOf()), style.SingleLine(true))

				galleryWithReduced(d.ReduceMotion.Get, func() {
					slider.BasicReasoningSlider(d.Effort, levels, slider.BasicReasoningSliderOptions{
						Label: prop.Str(modelSelectorCopy(locale, "BasicTitle")),
						OnChange: func(id string) {
							d.LastAction = id
						},
					}).Disabled(d.Disabled.Get).Key("basic-reasoning-slider")
				})
			})
	})
}

func renderBasicReasoningMatrixWithEfforts(locale string, reduceMotion func() bool, efforts *[4]*ui.Signal[string]) {
	cardBorder := theme.Color(func(tok *theme.Tokens) style.Color {
		if tok.Mode == theme.AppearanceBlack {
			return tok.Border.Control
		}
		return tok.Border.Subtle
	})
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

	ui.Column().Style(style.Width(style.Fill), style.Gap(10)).Children(func() {
		for row := 0; row < len(cards); row += 2 {
			ui.Row().Key(fmt.Sprintf("basic-matrix-row-%d", row/2)).Style(style.Width(style.Fill), style.Wrap(true), style.Gap(12)).Children(func() {
				for col := 0; col < 2 && row+col < len(cards); col++ {
					idx := row + col
					card := cards[idx]
					levels := basicReasoningLevels(card.preset)

					frame := ui.Column().Key("basic-matrix-"+card.key).Style(style.Grow(1), style.MinWidth(260), style.Padding(14), style.Gap(8), paintutil.PanelRadius(theme.TokensOf()), style.Background(theme.Color(func(tok *theme.Tokens) style.Color { return tok.Surface.Base })), style.BorderWidth(1), style.BorderColor(cardBorder))
					var effort *ui.Signal[string]
					if efforts == nil {
						effort = ui.NewSignal(card.effort)
					} else {
						if efforts[idx] == nil {
							efforts[idx] = ui.NewSignal(card.effort)
						}
						effort = efforts[idx]
					}
					frame.Children(func() {
						ui.Text(card.title).Style(style.FontSize(12), style.FontWeight(600), paintutil.PrimaryText(theme.TokensOf()), style.SingleLine(true))
						slot := ui.Box().Style(style.Width(style.Fill), style.MinWidth(0))
						if card.maxW > 0 {
							slot.Style(style.MaxWidth(card.maxW))
						}
						slot.Children(func() {
							galleryWithReduced(reduceMotion, func() {
								slider.BasicReasoningSlider(effort, levels, slider.BasicReasoningSliderOptions{
									Label: prop.Str(card.title),
								}).Key("slider")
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

effort := ui.NewSignal("high")
slider.BasicReasoningSlider(effort, levels, slider.BasicReasoningSliderOptions{
	Label:    prop.Str("Reasoning effort"),
	OnChange: setEffort,
})`
}

func (s *State) modelSelectorBasicSections() documentDetail {
	d := &s.ModelSelectors.BasicForm
	if s.Browser.ModuleStageOnly {
		d = &s.ModelSelectors.BasicModule
	}
	d.seed()
	stages := []documentStage{{
		ID:    "usage",
		Title: modelSelectorCopy(s.locale, "BasicTitle"),
		Preview: func(_ float32) {
			d.seed()
			renderBasicReasoningBar(d, false)
		},
		Settings: func() {
			c := ui.Current()
			locale := c.Locale()

			ui.Column().Key("basic-preset").Style(style.Width(style.Fill), style.Gap(6)).Children(func() {
				ui.Text(modelSelectorCopy(locale, "CodexPresetLabel")).
					Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted))
				segmented.Segmented(d.PresetKey, []segmented.SegmentOption{
					{ID: "std3", Label: modelSelectorCopy(locale, "BasicPreset3")},
					{ID: "four", Label: modelSelectorCopy(locale, "BasicPreset4")},
					{ID: "long", Label: modelSelectorCopy(locale, "BasicPresetLong")},
					{ID: "dense7", Label: modelSelectorCopy(locale, "BasicPresetDense")},
				}, segmented.Options{
					Label: prop.Str(modelSelectorCopy(locale, "CodexPresetLabel")),
					Size:  button.Small,
				})
			})

			ui.Column().Key("basic-width").Style(style.Width(style.Fill), style.Gap(6)).Children(func() {
				ui.Text(composerToolbarCopy(locale, "ExecPanelLayout")).
					Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted))
				segmented.Segmented(d.WidthKey, []segmented.SegmentOption{
					{ID: "regular", Label: modelSelectorCopy(locale, "BasicWidthRegular")},
					{ID: "narrow", Label: modelSelectorCopy(locale, "BasicWidthNarrow")},
				}, segmented.Options{
					Label: prop.Str(composerToolbarCopy(locale, "ExecPanelLayout")),
					Size:  button.Small,
				})
			})

			ui.Row().Key("basic-quick-states").Style(style.Width(style.Fill), style.Wrap(true), style.Gap(8)).Children(func() {
				composerAction(button.Button(modelSelectorCopy(locale, "ToggleDisabled"), button.Options{
					Style: button.Style{Size: button.Small},
				}).Key("basic-toggle-disabled"), func() {
					d.Disabled.Set(!d.Disabled.Get())
				})

				composerAction(button.Button(modelSelectorCopy(locale, "ToggleReduceMotion"), button.Options{
					Style: button.Style{Size: button.Small},
				}).Key("basic-toggle-reduce"), func() {
					d.ReduceMotion.Set(!d.ReduceMotion.Get())
				})
			})
		},
		Feedback: func() {
			c := ui.Current()
			ui.Text(func() string {
				levels := basicReasoningLevels(d.PresetKey.Get())
				status := galleryText(c.Locale(), "modelSelectorBasicFeedback", map[string]any{
					"effort": d.Effort.Get(),
					"count":  len(levels),
				})

				return status
			}).
				Role(ui.RoleStatus).Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted))
		},
	}}

	if !s.Browser.ModuleStageOnly {
		stages = append(stages, documentStage{
			ID:          "readouts",
			Title:       modelSelectorCopy(s.locale, "BasicMatrixTitle"),
			DirectStage: true,
			Preview: func(_ float32) {
				c := ui.Current()
				renderBasicReasoningMatrixWithEfforts(c.Locale(), d.ReduceMotion.Get, &d.MatrixEfforts)
			},
		})
	}

	return documentDetail{
		Stages: stages,
		Code:   basicReasoningUsageSnippet(),
	}
}

// ---------------------------------------------------------------------------
// ModelSelector-03: Codex Ultra 思考条 (Codex Ultra Reasoning Bar)
// ---------------------------------------------------------------------------

type codexUltraBarDemo struct {
	Effort        *ui.Signal[string]
	Speed         *ui.Signal[string]
	PresetKey     *ui.Signal[string]
	Disabled      *ui.Signal[bool]
	ReduceMotion  *ui.Signal[bool]
	LastAction    string
	Seeded        bool
	MatrixEfforts [4]*ui.Signal[string]
}

func (d *codexUltraBarDemo) seed() {
	if d.Seeded {
		return
	}
	d.Seeded = true
	d.Disabled = ui.NewSignal(false)
	d.ReduceMotion = ui.NewSignal(false)
	d.Effort = ui.NewSignal("ultra")
	d.Speed = ui.NewSignal("standard")
	d.PresetKey = ui.NewSignal("codex6")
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

func renderCodexSpeedToggles(speedID func() string, isUltra, disabled func() bool, onChange func(string)) {
	tokens := theme.TokensOf()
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

	ui.Row().Key("codex-speed-toggles").Style(style.Gap(6), style.Align(style.Center), style.NoShrink(true)).Children(func() {
		for _, m := range boosters {
			mode := m
			active := func() bool { return speedID() == mode.ID }
			type colors struct{ bg, border, fg style.Color }
			var curTone colors
			var hasTone bool
			toneVer := memoVersion(func() bool {
				dark := tokens.Get().Native.Dark
				isUltra := isUltra()

				bg := style.Palette.Surface
				border := style.Palette.Border.Alpha(0.6)
				fg := style.Palette.TextMuted

				if active() && !disabled() {
					switch mode.Speed {
					case slider.ReasoningSpeedUltrafast:
						if isUltra {
							bg = style.RGB(152, 89, 239).Alpha(0.18)
							border = style.RGB(0, 194, 255).Alpha(0.55)
							fg = style.RGB(135, 86, 232)
							if dark {
								fg = style.RGB(108, 224, 255)
							}
						} else {
							bg = style.RGB(0, 194, 255).Alpha(0.14)
							border = style.RGB(0, 194, 255).Alpha(0.48)
							fg = style.RGB(0, 132, 199)
							if dark {
								fg = style.RGB(108, 224, 255)
							}
						}
					default:
						if isUltra {
							bg = style.RGB(152, 89, 239).Alpha(0.16)
							border = style.RGB(152, 89, 239).Alpha(0.45)
							fg = style.RGB(135, 86, 232)
							if dark {
								fg = style.RGB(189, 164, 255)
							}
						} else {
							bg = style.RGB(2, 133, 255).Alpha(0.14)
							border = style.RGB(2, 133, 255).Alpha(0.45)
							fg = style.RGB(2, 133, 255)
							if dark {
								fg = style.RGB(92, 179, 255)
							}
						}
					}
				}

				next := colors{bg, border, fg}
				if !hasTone || next != curTone {
					curTone, hasTone = next, true
					return true
				}
				return false
			})
			tone := func() colors { toneVer.Get(); return curTone }
			btn := button.StyleButton(ui.Button(""), button.Style{Variant: button.Quiet, Size: button.Small, Selected: active}).Disabled(disabled).
				Key("codex-speed-"+mode.ID).Role(ui.RoleSwitch).Checked(active).Label(mode.Label).Tooltip(mode.Label).
				Style(style.Direction(style.Horizontal), style.Height(24), style.MinHeight(24), style.Padding(0, 8), style.Gap(4), style.Radius(12), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true), style.BorderWidth(1), style.Dynamic(func() style.Attr {
					t := tone()
					hover := style.Of()
					if !disabled() && !active() {
						hover = style.Of(style.Hover(style.Background(style.Palette.SurfaceHover)), style.Focused(style.Background(style.Palette.SurfaceHover)))
					}
					return style.Of(style.Background(t.bg), style.BorderColor(t.border), hover, style.Disabled(style.Opacity(0.5)))
				}))
			composerAction(btn, func() {
				if disabled() {
					return
				}
				next := mode.ID
				if active() {
					next = standardID
				}
				onChange(next)
			})
			fg := func() style.Color { return tone().fg }
			btn.Children(func() {
				if mode.Icon != nil {
					icSize := float32(12)
					if mode.Speed == slider.ReasoningSpeedUltrafast {
						icSize = 13.5
					}
					ui.Icon(mode.Icon).Style(style.Width(icSize), style.Height(icSize), style.TextColor(fg), style.NoShrink(true)).AccessHidden(true)
				}
				weight := func() style.Weight {
					if active() {
						return 600
					}
					return 500
				}
				ui.Text(mode.Label).Style(style.FontSize(11.5), style.FontWeight(weight), style.TextColor(fg), style.SingleLine(true)).AccessHidden(true)
			})
		}
	})
}

func renderCodexUltraBar(d *codexUltraBarDemo, compactPreview bool) {
	c := ui.Current()
	locale := c.Locale()
	d.seed()
	levels := memoReasoningLevels(func() []slider.ReasoningLevel { return codexReasoningLevels(d.PresetKey.Get()) })
	active := reasoningSelection(levels, d.Effort, true)
	isUltra := func() bool { return active().Ultra }
	speed := func() slider.ReasoningSpeed { return speedStringToReasoningSpeed(d.Speed.Get()) }
	if compactPreview {
		ui.Column().Key("codex-ultra-preview").Style(style.Width(style.Fill), style.MaxWidth(340), style.Gap(8)).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
				ui.Text(func() string { return active().Label }).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
				renderCodexSpeedToggles(d.Speed.Get, isUltra, func() bool { return false }, d.Speed.Set)
			})

			galleryWithReduced(d.ReduceMotion.Get, func() {
				slider.ReasoningSlider(d.Effort, levels, slider.ReasoningSliderOptions{
					Label: prop.Str(modelSelectorCopy(locale, "CodexTitle")),
					Speed: speed,
				}).Key("preview-slider")
			})
		})
		return
	}

	tokens := theme.TokensOf()
	ui.Column().Key("codex-ultra-stage").Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
		ui.Column().Style(style.Width(420), style.MaxWidth(style.Percent(100)), style.Padding(18), style.Gap(12), paintutil.PanelRadius(tokens), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).
			Children(func() {
				// Header row: OpenAI / Codex identity + live effort pill.
				ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
					ui.Row().Style(style.Align(style.Center), style.Gap(7), style.MinWidth(0), style.Grow(1)).Children(func() {
						ui.Icon(brands.OpenAI()).Style(style.Width(17), style.Height(17), style.TextColor(style.Palette.Text), style.NoShrink(true)).AccessHidden(true)
						ui.Text("GPT-6.2 Sol · Codex").Style(style.FontSize(14), style.FontWeight(600), style.TextColor(style.Palette.Text), style.SingleLine(true))
					})
					type pill struct{ bg, fg style.Color }
					var curColors pill
					var hasColors bool
					colorsVer := memoVersion(func() bool {
						dark := tokens.Get().Native.Dark
						badgeBg := style.RGB(2, 133, 255).Alpha(0.14)
						badgeFg := style.RGB(2, 133, 255)
						if isUltra() {
							badgeBg = style.RGB(152, 89, 239).Alpha(0.18)
							badgeFg = style.RGB(135, 86, 232)
							if dark {
								badgeFg = style.RGB(189, 164, 255)
							}
						} else if speed() == slider.ReasoningSpeedUltrafast {
							badgeBg = style.RGB(0, 194, 255).Alpha(0.16)
							badgeFg = style.RGB(0, 132, 199)
							if dark {
								badgeFg = style.RGB(108, 224, 255)
							}
						}

						next := pill{badgeBg, badgeFg}
						if !hasColors || next != curColors {
							curColors, hasColors = next, true
							return true
						}
						return false
					})
					colors := func() pill { colorsVer.Get(); return curColors }
					ui.Box().Style(style.Padding(2, 8), style.Radius(10), style.Background(func() style.Color { return colors().bg }), style.NoShrink(true)).Children(func() {
						ui.Text(func() string { return active().Label }).Style(style.FontSize(11.5), style.FontWeight(600), style.TextColor(func() style.Color { return colors().fg }), style.SingleLine(true))
					})
				})

				// Effort title row + mutually-exclusive lightweight speed toggles (Fast / Ultrafast).
				ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
					ui.Text(composerToolbarCopy(locale, "FieldEffort")).
						Style(style.FontSize(12), style.FontWeight(500), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
					renderCodexSpeedToggles(d.Speed.Get, isUltra, d.Disabled.Get, func(id string) {
						d.Speed.Set(id)
						d.LastAction = fmt.Sprintf("%s · %s", d.Effort.Get(), id)
					})
				})

				galleryWithReduced(d.ReduceMotion.Get, func() {
					slider.ReasoningSlider(d.Effort, levels, slider.ReasoningSliderOptions{
						Label: prop.Str(modelSelectorCopy(locale, "CodexTitle")),
						Speed: speed,
						OnChange: func(id string) {
							d.LastAction = fmt.Sprintf("%s · %s", id, d.Speed.Get())
						},
					}).Disabled(d.Disabled.Get).Key("codex-ultra-slider")
				})
			})
	})
}

func renderCodexStateMatrix(locale string, reduceMotion bool) {
	renderCodexStateMatrixWithEfforts(locale, func() bool { return reduceMotion }, nil)
}

func renderCodexStateMatrixWithEfforts(locale string, reduceMotion func() bool, efforts *[4]*ui.Signal[string]) {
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

	ui.Column().Style(style.Width(style.Fill), style.Gap(10)).Children(func() {
		for row := 0; row < len(cards); row += 2 {
			ui.Row().Key(fmt.Sprintf("codex-matrix-row-%d", row/2)).Style(style.Width(style.Fill), style.Wrap(true), style.Gap(12)).Children(func() {
				for col := 0; col < 2 && row+col < len(cards); col++ {
					idx := row + col
					card := cards[idx]

					frame := ui.Column().Key("matrix-"+card.key).Style(style.Grow(1), style.MinWidth(260), style.Padding(14), style.Gap(8), paintutil.PanelRadius(theme.TokensOf()), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(0.6)))
					var effort *ui.Signal[string]
					if efforts == nil {
						effort = ui.NewSignal(card.effort)
					} else {
						if efforts[idx] == nil {
							efforts[idx] = ui.NewSignal(card.effort)
						}
						effort = efforts[idx]
					}
					frame.Children(func() {
						ui.Text(func() string {
							title := card.title
							if effort.Get() != card.effort {
								title = strings.Replace(title, card.effort, effort.Get(), 1)
								if card.key == "ultra-warp" {
									title = effort.Get() + " + Ultrafast"
								}
							}
							return title
						}).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(style.Palette.Text), style.SingleLine(true))

						galleryWithReduced(reduceMotion, func() {
							slider.ReasoningSlider(effort, levels, slider.ReasoningSliderOptions{
								Label: prop.Str(card.title),
								Speed: func() slider.ReasoningSpeed { return card.speed },
							}).Key("slider")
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

effort := ui.NewSignal("high")
slider.ReasoningSlider(effort, levels, slider.ReasoningSliderOptions{
	Label:    prop.Str("Codex reasoning effort"),
	Speed:    speed.Get,
	OnChange: setEffort,
})`
}

func (s *State) modelSelectorCodexSections() documentDetail {
	d := &s.ModelSelectors.CodexForm
	if s.Browser.ModuleStageOnly {
		d = &s.ModelSelectors.CodexModule
	}
	d.seed()
	stages := []documentStage{{
		ID:    "usage",
		Title: modelSelectorCopy(s.locale, "CodexTitle"),
		Preview: func(_ float32) {
			d.seed()
			renderCodexUltraBar(d, false)
		},
		Settings: func() {
			c := ui.Current()
			locale := c.Locale()

			ui.Column().Key("codex-preset").Style(style.Width(style.Fill), style.Gap(6)).Children(func() {
				ui.Text(modelSelectorCopy(locale, "CodexPresetLabel")).
					Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted))
				segmented.Segmented(d.PresetKey, []segmented.SegmentOption{
					{ID: "codex6", Label: modelSelectorCopy(locale, "CodexPreset6")},
					{ID: "compact4", Label: modelSelectorCopy(locale, "CodexPreset4")},
					{ID: "flex6", Label: modelSelectorCopy(locale, "CodexPresetFlex")},
				}, segmented.Options{
					Label: prop.Str(modelSelectorCopy(locale, "CodexPresetLabel")),
					Size:  button.Small,
				})
			})

			ui.Row().Key("codex-quick-states").Style(style.Width(style.Fill), style.Wrap(true), style.Gap(8)).Children(func() {
				composerAction(button.Button("Ultra · Standard", button.Options{
					Style: button.Style{Size: button.Small},
				}).Key("codex-state-ultra-std"), func() {
					d.PresetKey.Set("codex6")
					d.Effort.Set("ultra")
					d.Speed.Set("standard")
				})

				composerAction(button.Button("High · Fast", button.Options{
					Style: button.Style{Size: button.Small},
				}).Key("codex-state-high-fast"), func() {
					d.Effort.Set("high")
					d.Speed.Set("fast")
				})

				composerAction(button.Button("High · Ultrafast", button.Options{
					Style: button.Style{Size: button.Small},
				}).Key("codex-state-high-ufast"), func() {
					d.Effort.Set("high")
					d.Speed.Set("ultrafast")
				})

				composerAction(button.Button("Ultra · Ultrafast", button.Options{
					Style: button.Style{Size: button.Small},
				}).Key("codex-state-ultra-ufast"), func() {
					d.PresetKey.Set("codex6")
					d.Effort.Set("ultra")
					d.Speed.Set("ultrafast")
				})

				composerAction(button.Button(modelSelectorCopy(locale, "ToggleDisabled"), button.Options{
					Style: button.Style{Size: button.Small},
				}).Key("codex-toggle-disabled"), func() {
					d.Disabled.Set(!d.Disabled.Get())
				})

				composerAction(button.Button(modelSelectorCopy(locale, "ToggleReduceMotion"), button.Options{
					Style: button.Style{Size: button.Small},
				}).Key("codex-toggle-reduce"), func() {
					d.ReduceMotion.Set(!d.ReduceMotion.Get())
				})
			})
		},
		Feedback: func() {
			c := ui.Current()
			ui.Text(func() string {
				status := galleryText(c.Locale(), "modelSelectorCodexFeedback", map[string]any{
					"effort": d.Effort.Get(),
					"speed":  d.Speed.Get(),
				})

				return status
			}).
				Role(ui.RoleStatus).Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted))
		},
	}}

	if !s.Browser.ModuleStageOnly {
		stages = append(stages, documentStage{
			ID:          "states",
			Title:       modelSelectorCopy(s.locale, "CodexStatesTitle"),
			DirectStage: true,
			Preview: func(_ float32) {
				c := ui.Current()
				renderCodexStateMatrixWithEfforts(c.Locale(), d.ReduceMotion.Get, &d.MatrixEfforts)
			},
		})
	}

	return documentDetail{
		Stages: stages,
		Code:   codexUltraUsageSnippet(),
	}
}

package composer

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderExecutionModelSettings(c *ui.Context, activeModel ExecutionModel, o ExecutionOptions, tok theme.Tokens) {
	activeEffort, hasEffort := findExecutionEffort(activeModel.SupportedEfforts, o.Effort)
	activeSpeed := resolveExecutionSpeed(c, activeModel, o)
	speedModes := activeModel.SupportedSpeeds
	hasSpeedModes := len(speedModes) > 0
	supportsFast := activeModel.SupportsFast
	if hasSpeedModes {
		supportsFast = slices.ContainsFunc(speedModes, func(mode ExecutionSpeedMode) bool {
			return mode.ID != "" && !mode.Disabled && mode.Speed != slider.ReasoningSpeedStandard
		})
	}
	isUltra := hasEffort && activeEffort.Ultra
	renderer := activeModel.RenderLevel
	if renderer == nil {
		renderer = o.RenderLevel
	}

	c.Key("exec-stage-header")
	heroMeta := formatExecutionCompactMeta(activeModel.Meta)
	// Reserve the effort pill height while allowing larger text to grow.
	ui.Row(c).FillWidth().MinWidth(0).MinHeight(19).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
		ui.Row(c).MinWidth(0).Grow(1).AlignItems(ui.Center).Gap(7).Children(func() {
			if activeModel.Icon != nil {
				ui.Icon(c, activeModel.Icon).Size(17, 17).TextColor(tok.Text.Primary).Shrink(0).AccessHidden(true)
			}
			ui.Text(c, activeModel.Label).MinWidth(0).FontSize(tok.Typography.Body).FontWeight(600).TextColor(tok.Text.Primary).SingleLine().Ellipsis("…")
			if heroMeta != "" {
				ui.Text(c, heroMeta).FontSize(tok.Typography.Micro).FontWeight(500).TextColor(tok.Text.Muted).SingleLine().Shrink(0)
			}
		})
		if hasEffort {
			effortName := activeEffort.Label
			if effortName == "" {
				effortName = activeEffort.ShortLabel
			}
			tone := tok.Status.Neutral
			if renderer != nil || activeSpeed.Speed != slider.ReasoningSpeedStandard {
				tone = executionSpeedTone(tok, activeSpeed.Speed, isUltra)
			}
			c.Key("exec-effort-badge")
			tagOpts := tag.Options{
				Tone:       tag.TagNeutral,
				Size:       tag.TagMicro,
				Pill:       true,
				Borderless: tok.Mode != theme.AppearanceBlack,
			}
			if tone != tok.Status.Neutral && tone.Mark.A != 0 {
				tagOpts.Color = tone.Mark
			}
			badge := tag.Tag(c, effortName, tagOpts).Background(tone.Surface).Padding(1, 7)
			if tok.Mode == theme.AppearanceBlack {
				badge.Border(1, tone.Border)
			}
		}
	})

	levelTitle := o.LevelTitle
	if levelTitle == "" {
		levelTitle = i18n.Text(c, "composerEffortLabel", nil)
	}
	lvlCtx := ExecutionLevelContext{
		Label:           levelTitle,
		Model:           activeModel,
		Levels:          activeModel.SupportedEfforts,
		SelectedID:      o.Effort,
		ActiveLevel:     activeEffort,
		HasActiveLevel:  hasEffort,
		SpeedID:         activeSpeed.ID,
		Speed:           activeSpeed.Speed,
		ActiveSpeed:     activeSpeed,
		HasActiveSpeed:  activeSpeed.ID != "",
		SupportedSpeeds: speedModes,
		Fast:            activeSpeed.Speed != slider.ReasoningSpeedStandard,
		SupportsFast:    supportsFast,
		Disabled:        o.Disabled,
		ReduceMotion:    motion.Reduced(c, o.ReduceMotion),
		OnSelect: func(id string) {
			if o.OnEffortChange != nil {
				o.OnEffortChange(id)
			}
		},
		OnSpeedChange: func(id string) {
			if o.OnSpeedChange != nil {
				o.OnSpeedChange(id)
			}
		},
		OnFastChange: func(on bool) {
			if o.OnFastChange != nil {
				o.OnFastChange(on)
			}
		},
	}

	c.Key("exec-level-slot")
	levelSlot := ui.Column(c).FillWidth().MinWidth(0).Gap(8)
	levelSlot.Children(func() {
		// Lock header height to 24 DIP so models with and without speed pills
		// keep the reasoning bar at the exact same vertical position.
		// A speed switch can finish a press only for the model that received it.
		c.Key("exec-speed-header-" + keyPart(activeModel.ID))
		ui.Row(c).FillWidth().Height(24).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			ui.Text(c, levelTitle).
				FontSize(tok.Typography.Caption).FontWeight(500).TextColor(tok.Text.Muted).SingleLine()

			if hasSpeedModes {
				renderExecutionSpeedToggles(c, speedModes, activeSpeed.ID, isUltra, o)
			} else if o.OnFastChange != nil || anyExecutionModelSupportsFast(o.Models) {
				renderExecutionFastToggle(c, o, activeModel.SupportsFast, isUltra)
			}
		})

		// Lock the reasoning slot body to ReasoningBarTotalHeight (60 DIP)
		// so default, Codex, auto-reasoning, and arbitrary custom RenderLevel
		// callbacks never shift the permissions section below.
		c.Key("exec-level-body")
		ui.Column(c).FillWidth().MinWidth(0).Height(slider.ReasoningBarTotalHeight).Justify(ui.Center).Children(func() {
			if renderer != nil {
				c.Key("exec-custom-level")
				renderer(lvlCtx)
			} else {
				renderDefaultExecutionLevel(c, levelSlot, lvlCtx, levelTitle, tok)
			}
		})
	})
}

// CodexLevelRenderer returns an [ExecutionLevelRenderer] bound to c that
// renders the Codex 24-DIP capsule slider.ReasoningSlider (with Ultra
// blue-violet glow and independent Fast/Ultrafast particle motion) for models
// that opt into the Codex reasoning bar through ExecutionModel.RenderLevel or
// ExecutionOptions.RenderLevel. It keeps a stable local effort binding and
// model-scoped key so pointer capture survives rebuilds during dragging.
func CodexLevelRenderer(c *ui.Context) ExecutionLevelRenderer {
	return func(ctx ExecutionLevelContext) {
		if len(ctx.Levels) == 0 {
			renderExecutionEffortUnsupported(c, theme.TokensOf(c))
			return
		}
		label := ctx.Label
		if label == "" {
			label = i18n.Text(c, "composerEffortLabel", nil)
		}
		slot := ui.Box(c).FillWidth().MinWidth(0)
		slot.Children(func() {
			selected := ui.Local(slot, "effort", func() string { return "" })
			*selected = ctx.SelectedID
			c.Key("exec-codex-reasoning-slider-" + keyPart(ctx.Model.ID))
			slider.ReasoningSlider(c, selected, ctx.Levels, slider.ReasoningSliderOptions{
				Label:        label,
				Fast:         ctx.Fast,
				Speed:        ctx.Speed,
				Disabled:     ctx.Disabled,
				ReduceMotion: ctx.ReduceMotion,
				OnChange:     ctx.OnSelect,
			})
		})
	}
}

func renderDefaultExecutionLevel(c *ui.Context, slot ui.Element, ctx ExecutionLevelContext, label string, tok theme.Tokens) {
	if len(ctx.Levels) > 0 {
		// The host owns the effort value. Keep the binding address stable so
		// rebuilding the slot during a drag preserves native pointer capture.
		selected := ui.Local(slot, "effort", func() string { return "" })
		*selected = ctx.SelectedID
		// A press belongs to the model whose stops the user saw.
		c.Key("exec-reasoning-slider-" + keyPart(ctx.Model.ID))
		slider.BasicReasoningSlider(c, selected, ctx.Levels, slider.BasicReasoningSliderOptions{
			Label:        label,
			Disabled:     ctx.Disabled,
			ReduceMotion: ctx.ReduceMotion,
			OnChange:     ctx.OnSelect,
		})
		return
	}
	renderExecutionEffortUnsupported(c, tok)
}

func renderExecutionEffortUnsupported(c *ui.Context, tok theme.Tokens) {
	c.Key("exec-reasoning-unsupported")
	ui.Row(c).FillWidth().Height(slider.ReasoningBarTotalHeight).Padding(0, 12).Gap(8).Radius(tok.Radius.Card).
		AlignItems(ui.Center).Justify(ui.Center).
		Background(tok.Surface.Base).Border(1, tok.Border.Subtle).
		Children(func() {
			ui.Icon(c, icons.Sparkles()).Size(14, 14).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
			ui.Text(c, i18n.Text(c, "composerExecEffortUnsupported", nil)).
				FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).SingleLine()
		})
}

// renderExecutionSpeedToggles renders lightweight, mutually-exclusive 24-DIP
// speed toggle capsules (e.g. ⚡ Fast | ⚡⚡ Ultrafast) in the reasoning header
// row. Turning one booster on automatically deactivates the other; clicking the
// active booster returns to Standard when that tier is available.
func renderExecutionSpeedToggles(c *ui.Context, modes []ExecutionSpeedMode, selectedID string, isUltra bool, o ExecutionOptions) {
	tok := theme.TokensOf(c)

	// Resolve an enabled Standard fallback ID returned when toggling an active booster off.
	stdMode, hasStandard := findEnabledExecutionStandardSpeed(modes)
	boosters := make([]ExecutionSpeedMode, 0, len(modes))
	for _, m := range modes {
		if m.ID == "" || m.Speed == slider.ReasoningSpeedStandard {
			continue
		}
		boosters = append(boosters, m)
	}
	if len(boosters) == 0 {
		return
	}

	c.Key("exec-speed-toggles")
	ui.Row(c).Gap(6).AlignItems(ui.Center).Shrink(0).Children(func() {
		for _, m := range boosters {
			mode := m
			active := selectedID == mode.ID
			disabled := o.Disabled || mode.Disabled
			canToggle := !disabled && (!active || hasStandard)
			lbl := mode.Label
			if lbl == "" {
				lbl = executionSpeedLabel(c, mode.Speed, o.FastLabel)
			}
			ic := executionSpeedIcon(mode)

			bg, border, fg := tok.Action.Secondary, tok.Border.Control, tok.Text.Muted
			if active && !disabled {
				tone := executionSpeedTone(tok, mode.Speed, isUltra)
				bg, border, fg = tone.Surface, tone.Border, tone.Text
			}

			toggleVal := active
			c.Key(executionSpeedSwitchKey("speed-"+keyPart(mode.ID), disabled))
			btn := ui.SwitchBase(c, &toggleVal).
				Row().
				Height(24).
				Padding(0, 8).
				Gap(4).
				Radius(theme.RadiusPill).
				AlignItems(ui.Center).
				Justify(ui.Center).
				Shrink(0).
				Disabled(disabled).
				Label(lbl).
				Tooltip(lbl).
				Background(bg).
				Border(1, border)

			if disabled {
				btn.Opacity(0.5)
			} else {
				if canToggle {
					btn.Cursor(ui.CursorPointer)
				}
				if !active && (btn.Hovered() || btn.Focused()) {
					btn.Background(tok.Surface.Hover)
					fg = tok.Text.Primary
				}
				btn.OnChange(func() {
					nextID := mode.ID
					nextFast := true
					if !toggleVal {
						if !hasStandard {
							return
						}
						nextID = stdMode.ID
						nextFast = false
					}
					if o.OnSpeedChange != nil {
						o.OnSpeedChange(nextID)
					}
					if o.OnFastChange != nil {
						o.OnFastChange(nextFast)
					}
				})
			}

			oledControl(tok, btn, true, active)
			btn.Children(func() {
				if ic != nil {
					icSize := float32(12)
					if mode.Speed == slider.ReasoningSpeedUltrafast {
						icSize = 13.5
					}
					ui.Icon(c, ic).Size(icSize, icSize).TextColor(fg).Shrink(0).AccessHidden(true)
				}
				weight := 500
				if active {
					weight = 600
				}
				ui.Text(c, lbl).FontSize(tok.Typography.Caption).FontWeight(weight).TextColor(fg).SingleLine().AccessHidden(true)
			})
		}
	})
}

// A switch that becomes unavailable retires its press even if the host enables
// it again before the pointer is released.
func executionSpeedSwitchKey(key string, disabled bool) string {
	if disabled {
		return "disabled-" + key
	}
	return key
}

func renderExecutionFastToggle(c *ui.Context, o ExecutionOptions, supported, isUltra bool) {
	tok := theme.TokensOf(c)
	fastLabel := o.FastLabel
	if fastLabel == "" {
		fastLabel = i18n.Text(c, "composerExecFast", nil)
	}
	disabled := o.Disabled || !supported
	fastVal := o.Fast && supported

	bg, border, fg := tok.Action.Secondary, tok.Border.Control, tok.Text.Muted
	if fastVal && !disabled {
		tone := executionSpeedTone(tok, slider.ReasoningSpeedFast, isUltra)
		bg, border, fg = tone.Surface, tone.Border, tone.Text
	}

	tip := fastLabel
	if !supported {
		tip = i18n.Text(c, "composerExecFastUnsupported", nil)
	}

	c.Key(executionSpeedSwitchKey("exec-fast-toggle", disabled))
	btn := ui.SwitchBase(c, &fastVal).
		Row().
		Height(24).
		Padding(0, 8).
		Gap(4).
		Radius(theme.RadiusPill).
		AlignItems(ui.Center).
		Justify(ui.Center).
		Shrink(0).
		Disabled(disabled).
		Label(fastLabel).
		Tooltip(tip).
		Background(bg).
		Border(1, border)

	if disabled {
		btn.Opacity(0.5)
	} else {
		btn.Cursor(ui.CursorPointer)
		if !fastVal && (btn.Hovered() || btn.Focused()) {
			btn.Background(tok.Surface.Hover)
			fg = tok.Text.Primary
		}
		btn.OnChange(func() {
			if o.OnFastChange != nil {
				o.OnFastChange(fastVal)
			}
		})
	}
	oledControl(tok, btn, true, fastVal)
	btn.Children(func() {
		ui.Icon(c, icons.Zap()).Size(12, 12).TextColor(fg).Shrink(0).AccessHidden(true)
		weight := 500
		if fastVal {
			weight = 600
		}
		ui.Text(c, fastLabel).FontSize(tok.Typography.Caption).FontWeight(weight).TextColor(fg).SingleLine().AccessHidden(true)
	})
}

func findExecutionEffort(levels []slider.ReasoningLevel, id string) (slider.ReasoningLevel, bool) {
	for _, l := range levels {
		if l.ID == id && id != "" {
			return l, true
		}
	}
	return slider.ReasoningLevel{}, false
}

func anyExecutionModelSupportsFast(models []ExecutionModel) bool {
	for i := range models {
		if models[i].SupportsFast {
			return true
		}
	}
	return false
}

func executionSpeedTone(tok theme.Tokens, speed slider.ReasoningSpeed, ultra bool) theme.Tone {
	switch {
	case ultra:
		return tok.Accent.Purple
	case speed == slider.ReasoningSpeedUltrafast:
		return tok.Accent.Teal
	default:
		return tok.Accent.Blue
	}
}

func findEnabledExecutionStandardSpeed(modes []ExecutionSpeedMode) (ExecutionSpeedMode, bool) {
	for _, m := range modes {
		if m.ID != "" && m.Speed == slider.ReasoningSpeedStandard && !m.Disabled {
			return m, true
		}
	}
	return ExecutionSpeedMode{}, false
}

func resolveExecutionSpeed(c *ui.Context, model ExecutionModel, o ExecutionOptions) ExecutionSpeedMode {
	if len(model.SupportedSpeeds) > 0 {
		var firstEnabled, defaultMode, fastMode ExecutionSpeedMode
		for _, mode := range model.SupportedSpeeds {
			if mode.ID == "" || mode.Disabled {
				continue
			}
			if mode.ID == o.Speed {
				return mode
			}
			if firstEnabled.ID == "" {
				firstEnabled = mode
			}
			if mode.ID == model.DefaultSpeed && defaultMode.ID == "" {
				defaultMode = mode
			}
			if o.Fast && mode.Speed == slider.ReasoningSpeedFast && fastMode.ID == "" {
				fastMode = mode
			}
		}
		if fastMode.ID != "" {
			return fastMode
		}
		if defaultMode.ID != "" {
			return defaultMode
		}
		// A catalog without enabled modes has no active tier. The zero
		// value supplies neutral Standard visuals without selecting a mode.
		return firstEnabled
	}

	if o.Fast && model.SupportsFast {
		return ExecutionSpeedMode{
			ID:    "fast",
			Label: executionSpeedLabel(c, slider.ReasoningSpeedFast, o.FastLabel),
			Icon:  icons.Zap(),
			Speed: slider.ReasoningSpeedFast,
		}
	}
	return ExecutionSpeedMode{}
}

func executionSpeedLabel(c *ui.Context, speed slider.ReasoningSpeed, customFast string) string {
	switch speed {
	case slider.ReasoningSpeedUltrafast:
		return i18n.Text(c, "composerExecSpeedUltrafast", nil)
	case slider.ReasoningSpeedFast:
		if customFast != "" {
			return customFast
		}
		return i18n.Text(c, "composerExecFast", nil)
	default:
		return i18n.Text(c, "composerExecSpeedStandard", nil)
	}
}

func executionSpeedIcon(mode ExecutionSpeedMode) *ui.SVG {
	if mode.Icon != nil {
		return mode.Icon
	}
	switch mode.Speed {
	case slider.ReasoningSpeedUltrafast:
		return UltrafastIcon()
	case slider.ReasoningSpeedFast:
		return icons.Zap()
	default:
		return nil
	}
}

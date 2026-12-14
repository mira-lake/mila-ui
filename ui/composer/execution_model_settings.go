package composer

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (o *ExecutionOptions) currentEffort() string {
	if o.EffortFunc != nil {
		return o.EffortFunc()
	}
	return o.Effort
}

func executionLevel(o ExecutionOptions, effort string) ExecutionLevelContext {
	activeModel, _ := findExecutionModel(o.Models, o.ModelID)
	activeEffort, hasEffort := findExecutionEffort(activeModel.SupportedEfforts, effort)
	activeSpeed := resolveExecutionSpeed(activeModel, o)
	speedModes := activeModel.SupportedSpeeds
	hasSpeedModes := len(speedModes) > 0
	supportsFast := activeModel.SupportsFast
	if hasSpeedModes {
		supportsFast = slices.ContainsFunc(speedModes, func(mode ExecutionSpeedMode) bool {
			return mode.ID != "" && !mode.Disabled && mode.Speed != slider.ReasoningSpeedStandard
		})
	}
	return ExecutionLevelContext{
		Label:      o.LevelTitle,
		Model:      activeModel,
		Levels:     activeModel.SupportedEfforts,
		SelectedID: effort, SelectedIDFunc: o.EffortFunc,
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
		ReduceMotion:    o.ReduceMotion,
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
}

type speedHeader struct {
	model, title, label, selected    string
	fast, supported, showFast, ultra bool
	modes                            []ExecutionSpeedMode
}

func sameSpeedHeader(a, b *speedHeader) bool {
	return a.model == b.model && a.title == b.title && a.label == b.label && a.selected == b.selected && a.fast == b.fast && a.supported == b.supported && a.showFast == b.showFast && a.ultra == b.ultra && slices.Equal(a.modes, b.modes)
}

func renderExecutionModelSettings(read func() ExecutionOptions) {
	tokens := theme.TokensOf()
	ui.Dynamic(func() {
		o := read()
		activeModel, _ := findExecutionModel(o.Models, o.ModelID)
		activeEffort, hasEffort := findExecutionEffort(activeModel.SupportedEfforts, o.currentEffort())
		activeSpeed := resolveExecutionSpeed(activeModel, o)
		isUltra := hasEffort && activeEffort.Ultra
		renderer := activeModel.RenderLevel
		if renderer == nil {
			renderer = o.RenderLevel
		}

		heroMeta := formatExecutionCompactMeta(activeModel.Meta)
		// Reserve the effort pill height while allowing larger text to grow.
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(19), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
			ui.Row().Style(s.MinWidth(0), s.Grow(1), s.Align(s.Center), s.Gap(7)).Children(func() {
				if activeModel.Icon != nil {
					ui.Icon(activeModel.Icon).Style(s.Width(17), s.Height(17), paintutil.PrimaryText(tokens), s.NoShrink(true)).AccessHidden(true)
				}
				ui.Text(activeModel.Label).Style(s.MinWidth(0), paintutil.BodySize(tokens), s.FontWeight(600), paintutil.PrimaryText(tokens), s.SingleLine(true), s.Ellipsis("…"))
				if heroMeta != "" {
					ui.Text(heroMeta).Style(microStyle(tokens), s.FontWeight(500), s.SingleLine(true), s.NoShrink(true))
				}
			})
			if hasEffort {
				effortName := activeEffort.Label
				if effortName == "" {
					effortName = activeEffort.ShortLabel
				}
				tone := func() theme.Tone {
					tok := tokens.Get()
					if renderer != nil || activeSpeed.Speed != slider.ReasoningSpeedStandard {
						return executionSpeedTone(*tok, activeSpeed.Speed, isUltra)
					}
					return tok.Status.Neutral
				}
				mount.Keyed(func() bool { return tokens.Get().Traits.StrokeElevation }, func(stroke bool) {
					tag.Tag(effortName, tag.Options{
						Tone:       func() tag.Tone { return tag.TagNeutral },
						Size:       tag.TagMicro,
						Pill:       true,
						Borderless: !stroke,
						Color:      func() s.Color { return tagMark(tokens.Get(), tone()) },
					}).Style(s.Padding(1, 7), s.Dynamic(func() s.Attr {
						t := tone()
						if tokens.Get().Traits.StrokeElevation {
							return s.Of(s.Background(t.Surface), s.BorderWidth(1), s.BorderColor(t.Border))
						}
						return s.Background(t.Surface)
					}))
				})
			}
		})
	})
	header := ui.NewMemoFunc(func() *speedHeader {
		o := read()
		ctx := executionLevel(o, o.currentEffort())
		return &speedHeader{ctx.Model.ID, ctx.Label, o.FastLabel, ctx.SpeedID, o.Fast, ctx.Model.SupportsFast, o.OnFastChange != nil || anyExecutionModelSupportsFast(o.Models), ctx.ActiveLevel.Ultra, slices.Clone(ctx.SupportedSpeeds)}
	}, sameSpeedHeader)
	levelSlot := ui.Column().Key("exec-level-slot").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8))
	levelSlot.Children(func() {
		ui.Dynamic(func() {
			h := header.Get()
			o := peekExecution(read)
			o.OnFastChange = func(on bool) {
				if cur := read(); cur.ModelID == o.ModelID && cur.OnFastChange != nil {
					cur.OnFastChange(on)
				}
			}
			o.OnSpeedChange = func(id string) {
				if cur := read(); cur.ModelID == o.ModelID && cur.OnSpeedChange != nil {
					cur.OnSpeedChange(id)
				}
			}
			// Lock header height to 24 DIP so models with and without speed pills
			// keep the reasoning bar at the exact same vertical position.
			// A speed switch can finish a press only for the model that received it.
			ui.Row().Key("exec-speed-header-"+keyPart(h.model)).Style(s.Width(s.Fill), s.Height(24), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
				ui.Text(h.title).
					Style(captionStyle(tokens), s.FontWeight(500), s.SingleLine(true))

				if len(h.modes) > 0 {
					renderExecutionSpeedToggles(h.modes, h.selected, h.ultra, o)
				} else if h.showFast {
					renderExecutionFastToggle(o, h.supported, h.ultra)
				}
			})
		})
		// Lock the reasoning slot body to ReasoningBarTotalHeight (60 DIP)
		// so default, capsule, auto-reasoning, and arbitrary custom RenderLevel
		// callbacks never shift the permissions section below.
		ui.Column().Key("exec-level-body").Style(s.Width(s.Fill), s.MinWidth(0), s.Height(slider.ReasoningBarTotalHeight), s.Justify(s.Center)).Children(func() {
			ui.Show(func() bool {
				o := read()
				model, _ := findExecutionModel(o.Models, o.ModelID)
				return model.RenderLevel == nil && o.LevelView != nil
			}, func() {
				peekExecution(read).LevelView(func() ExecutionLevelContext {
					o := read()
					return executionLevel(o, o.currentEffort())
				})
			}, func() {
				ui.Dynamic(func() {
					o := read()
					// The mounted slider tracks subsequent changes through SelectedIDFunc.
					ctx := executionLevel(o, ui.Untrack(o.currentEffort))
					renderer := ctx.Model.RenderLevel
					if renderer == nil {
						renderer = o.RenderLevel
					}
					if renderer != nil {
						renderer(ctx)
					} else {
						renderDefaultExecutionLevel(ctx)
					}
				})
			})
		})
	})
}

// ReasoningLevelRenderer returns an [ExecutionLevelRenderer] that
// renders the 24-DIP capsule [slider.ReasoningSlider] (with Ultra
// blue-violet glow and independent Fast/Ultrafast particle motion) for models
// that opt into the reasoning bar through ExecutionModel.RenderLevel or
// ExecutionOptions.RenderLevel. EffortFunc updates the local selection
// without replacing the active slider during a drag.
func ReasoningLevelRenderer() ExecutionLevelRenderer {
	return func(ctx ExecutionLevelContext) {
		if len(ctx.Levels) == 0 {
			renderExecutionEffortUnsupported()
			return
		}
		label := prop.Str(ctx.Label)
		if label == nil {
			label = i18n.Live(ui.Current(), "composerEffortLabel")
		}
		speed := ctx.Speed
		if speed == slider.ReasoningSpeedStandard && ctx.Fast {
			speed = slider.ReasoningSpeedFast
		}
		build := func() {
			slider.ReasoningSlider(levelSelection(ctx), ctx.Levels, slider.ReasoningSliderOptions{
				Label:    label,
				Speed:    func() slider.ReasoningSpeed { return speed },
				OnChange: ctx.OnSelect,
			}).Disabled(ctx.Disabled)
		}
		slot := ui.Box().Style(s.Width(s.Fill), s.MinWidth(0))
		slot.Children(func() {
			if ctx.ReduceMotion {
				theme.WithReducedMotion(readers.FlagOf(prop.True), build).Style(s.Width(s.Fill), s.MinWidth(0))
			} else {
				build()
			}
		})
	}
}

// Keep the native slider and its selection signal for the life of this
// level control. Programmatic changes do not generate a selection event.
func levelSelection(ctx ExecutionLevelContext) *ui.Signal[string] {
	selected := ui.NewSignal(ctx.SelectedID)
	if ctx.SelectedIDFunc != nil {
		ui.Watch(ctx.SelectedIDFunc, func(v, _ string) { selected.Set(v) })
	}
	return selected
}

func renderDefaultExecutionLevel(ctx ExecutionLevelContext) {
	if len(ctx.Levels) > 0 {
		build := func() {
			slider.BasicReasoningSlider(levelSelection(ctx), ctx.Levels, slider.BasicReasoningSliderOptions{
				Label:    prop.Str(ctx.Label),
				OnChange: ctx.OnSelect,
			}).Disabled(ctx.Disabled)
		}
		if ctx.ReduceMotion {
			theme.WithReducedMotion(readers.FlagOf(prop.True), build).Style(s.Width(s.Fill), s.MinWidth(0))
		} else {
			build()
		}
		return
	}
	renderExecutionEffortUnsupported()
}

func renderExecutionEffortUnsupported() {
	tokens := theme.TokensOf()
	ui.Row().
		Key("exec-reasoning-unsupported").
		Style(s.Width(s.Fill), s.Height(slider.ReasoningBarTotalHeight), s.Padding(0, 12), s.Gap(8), s.Align(s.Center), s.Justify(s.Center), s.BorderWidth(1),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.Radius(tok.Radius.Card), s.Background(tok.Surface.Base), s.BorderColor(tok.Border.Subtle))
			})).
		Children(func() {
			ui.Icon(icons.Sparkles()).Style(s.Width(14), s.Height(14), paintutil.MutedText(tokens), s.NoShrink(true)).AccessHidden(true)
			ui.Text(i18n.Text("composerExecEffortUnsupported", nil)).
				Style(captionStyle(tokens), s.SingleLine(true))
		})
}

// renderExecutionSpeedToggles renders lightweight, mutually-exclusive 24-DIP
// speed toggle capsules (e.g. ⚡ Fast | ⚡⚡ Ultrafast) in the reasoning header
// row. Turning one booster on automatically deactivates the other; clicking the
// active booster returns to Standard when that tier is available.
func renderExecutionSpeedToggles(modes []ExecutionSpeedMode, selectedID string, isUltra bool, o ExecutionOptions) {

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

	ui.Row().Key("exec-speed-toggles").Style(s.Gap(6), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		for _, m := range boosters {
			mode := m
			active := selectedID == mode.ID
			disabled := o.Disabled || mode.Disabled
			canToggle := !disabled && (!active || hasStandard)
			lbl := mode.Label
			if lbl == "" {
				lbl = executionSpeedLabel(mode.Speed, o.FastLabel)
			}
			ic := executionSpeedIcon(mode)

			toggleVal := ui.NewSignal(active)

			btn := ui.SwitchBase(toggleVal).
				Style(s.Direction(s.Horizontal), s.Height(24), s.Padding(0, 8), s.Gap(4), s.Radius(theme.RadiusPill), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.BorderWidth(1)).Disabled(disabled).
				Label(lbl).
				Tooltip(lbl)

			if disabled {
				btn.Style(ui.LiveOpacity(0.5))
			} else {
				if canToggle {
					btn.Style(s.Cursor(s.CursorPointer))
				}

				onChange := func() {
					defer toggleVal.Set(active)
					nextID := mode.ID
					nextFast := true
					if !toggleVal.Peek() {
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
				}
				bindSpeedKeys(btn, toggleVal, onChange)
			}

			bindSpeedStyle(btn, active, disabled, isUltra, mode.Speed)
			btn.Children(func() {
				if ic != nil {
					icSize := float32(12)
					if mode.Speed == slider.ReasoningSpeedUltrafast {
						icSize = 13.5
					}
					ui.Icon(ic).Style(s.Width(icSize), s.Height(icSize), s.NoShrink(true)).AccessHidden(true)
				}
				weight := 500
				if active {
					weight = 600
				}
				ui.Text(lbl).Style(s.FontWeight(s.Weight(weight)), s.SingleLine(true)).AccessHidden(true)
			})
		}
	})
}

func bindSpeedStyle(btn ui.Element, active, disabled, ultra bool, speed slider.ReasoningSpeed) {
	tokens := theme.TokensOf()
	btn.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		bg, border, fg := tok.Action.Secondary, tok.Border.Control, tok.Text.Muted
		var hover s.Attr
		if active && !disabled {
			tone := executionSpeedTone(*tok, speed, ultra)
			bg, border, fg = tone.Surface, tone.Border, tone.Text
		} else if !disabled {
			hover = s.Hover(s.Background(tok.RestingSurface(tok.Surface.Hover)))
		}
		return s.Of(s.Background(bg), s.BorderColor(border), s.TextColor(fg), s.FontSize(tok.Typography.Caption), hover)
	}))
	bindOLEDControl(tokens, btn, true, active)
}

func bindSpeedKeys(btn ui.Element, value *ui.Signal[bool], change func()) {
	btn.OnChange(change)
	btn.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 || k.Key != ui.KeyEnter && k.Key != ui.KeySpace {
			return false
		}
		if !k.Repeat {
			value.Set(!value.Peek())
			change()
		}
		return true
	})
}

func renderExecutionFastToggle(o ExecutionOptions, supported, isUltra bool) {
	fastLabel := o.FastLabel
	if fastLabel == "" {
		fastLabel = i18n.Text("composerExecFast", nil)
	}
	disabled := o.Disabled || !supported
	fastVal := o.Fast && supported

	tip := fastLabel
	if !supported {
		tip = i18n.Text("composerExecFastUnsupported", nil)
	}

	fast := ui.NewSignal(fastVal)
	btn := ui.SwitchBase(fast).
		Style(s.Direction(s.Horizontal), s.Height(24), s.Padding(0, 8), s.Gap(4), s.Radius(theme.RadiusPill), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.BorderWidth(1)).Disabled(disabled).
		Label(fastLabel).
		Tooltip(tip)

	if disabled {
		btn.Style(ui.LiveOpacity(0.5))
	} else {
		btn.Style(s.Cursor(s.CursorPointer))

		bindSpeedKeys(btn, fast, func() {
			defer fast.Set(fastVal)
			if o.OnFastChange != nil {
				o.OnFastChange(fast.Peek())
			}
		})
	}
	bindSpeedStyle(btn, fastVal, disabled, isUltra, slider.ReasoningSpeedFast)
	btn.Children(func() {
		ui.Icon(icons.Zap()).Style(s.Width(12), s.Height(12), s.NoShrink(true)).AccessHidden(true)
		weight := 500
		if fastVal {
			weight = 600
		}
		ui.Text(fastLabel).Style(s.FontWeight(s.Weight(weight)), s.SingleLine(true)).AccessHidden(true)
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

func resolveExecutionSpeed(model ExecutionModel, o ExecutionOptions) ExecutionSpeedMode {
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
			Label: executionSpeedLabel(slider.ReasoningSpeedFast, o.FastLabel),
			Icon:  icons.Zap(),
			Speed: slider.ReasoningSpeedFast,
		}
	}
	return ExecutionSpeedMode{}
}

func executionSpeedLabel(speed slider.ReasoningSpeed, customFast string) string {
	switch speed {
	case slider.ReasoningSpeedUltrafast:
		return i18n.Text("composerExecSpeedUltrafast", nil)
	case slider.ReasoningSpeedFast:
		if customFast != "" {
			return customFast
		}
		return i18n.Text("composerExecFast", nil)
	default:
		return i18n.Text("composerExecSpeedStandard", nil)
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

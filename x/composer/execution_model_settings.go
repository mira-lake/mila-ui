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

func findEnabledExecutionSpeed(modes []ExecutionSpeedMode, id string) (ExecutionSpeedMode, bool) {
	if id == "" {
		return ExecutionSpeedMode{}, false
	}
	for _, m := range modes {
		if m.ID == id && !m.Disabled {
			return m, true
		}
	}
	return ExecutionSpeedMode{}, false
}

func hasEnabledExecutionSpeed(modes []ExecutionSpeedMode, id string) bool {
	_, ok := findEnabledExecutionSpeed(modes, id)
	return ok
}

func modelSupportsFast(m ExecutionModel) bool {
	if len(m.SupportedSpeeds) == 0 {
		return m.SupportsFast
	}
	for _, mode := range m.SupportedSpeeds {
		if mode.ID != "" && !mode.Disabled && mode.Speed != slider.ReasoningSpeedStandard {
			return true
		}
	}
	return false
}

func modelAllowsFastChange(m ExecutionModel, on bool) bool {
	if !modelSupportsFast(m) {
		return false
	}
	if !on && len(m.SupportedSpeeds) > 0 {
		_, hasStd := findEnabledExecutionStandardSpeed(m.SupportedSpeeds)
		return hasStd
	}
	return true
}

func sameExecutionSpeedModes(a, b []ExecutionSpeedMode) bool {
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

func cloneExecutionSpeedModes(src []ExecutionSpeedMode) []ExecutionSpeedMode {
	if len(src) == 0 {
		return nil
	}
	cp := make([]ExecutionSpeedMode, len(src))
	copy(cp, src)
	return cp
}

func executionLevel(
	eb *execBinding,
	activeModel ExecutionModel,
	effort string,
	modelGen uint64,
	verifyModel func(uint64, string) (ExecutionModel, bool),
) ExecutionLevelContext {
	activeEffort, hasEffort := findExecutionEffort(activeModel.SupportedEfforts, effort)
	activeSpeed := resolveExecutionSpeed(eb.ctx, activeModel, eb.speed(), eb.fast(), eb.fastLabel())
	speedModes := activeModel.SupportedSpeeds
	supportsFast := modelSupportsFast(activeModel)
	capturedID := activeModel.ID
	return ExecutionLevelContext{
		Label:           eb.levelTitle(),
		Model:           activeModel,
		Levels:          activeModel.SupportedEfforts,
		SelectedID:      effort,
		ActiveLevel:     activeEffort,
		HasActiveLevel:  hasEffort,
		SpeedID:         activeSpeed.ID,
		Speed:           activeSpeed.Speed,
		ActiveSpeed:     activeSpeed,
		HasActiveSpeed:  activeSpeed.ID != "",
		SupportedSpeeds: speedModes,
		Fast:            activeSpeed.Speed != slider.ReasoningSpeedStandard,
		SupportsFast:    supportsFast,
		Disabled:        eb.disabled(),
		OnSelect: func(id string) {
			m, ok := verifyModel(modelGen, capturedID)
			if !ok {
				return
			}
			if _, valid := findExecutionEffort(m.SupportedEfforts, id); !valid {
				return
			}
			eb.fireEffort(id)
		},
		OnSpeedChange: func(id string) {
			m, ok := verifyModel(modelGen, capturedID)
			if !ok || !hasEnabledExecutionSpeed(m.SupportedSpeeds, id) {
				return
			}
			eb.fireSpeed(id)
		},
		OnFastChange: func(on bool) {
			m, ok := verifyModel(modelGen, capturedID)
			if !ok || !modelAllowsFastChange(m, on) {
				return
			}
			eb.fireFast(on)
		},
	}
}

type speedHeader struct {
	gen                                        uint64
	model, title, label, selected              string
	fast, supported, showFast, ultra, disabled bool
	modes                                      []ExecutionSpeedMode
}

func sameSpeedHeader(a, b *speedHeader) bool {
	return a.gen == b.gen && a.model == b.model && a.title == b.title && a.label == b.label && a.selected == b.selected && a.fast == b.fast && a.supported == b.supported && a.showFast == b.showFast && a.ultra == b.ultra && a.disabled == b.disabled && sameExecutionSpeedModes(a.modes, b.modes)
}

func executionLevelRendererKey(activeModel ExecutionModel, optionsRenderer ExecutionLevelRenderer) string {
	if activeModel.RenderLevel != nil {
		if activeModel.RenderLevelKey != "" {
			return "key:" + activeModel.RenderLevelKey
		}
		return "model:" + activeModel.ID
	}
	if optionsRenderer != nil {
		return "options"
	}
	return "default"
}

func sameExecutionModel(a, b ExecutionModel) bool {
	return a.ID == b.ID &&
		a.Label == b.Label &&
		a.ShortLabel == b.ShortLabel &&
		a.ProviderID == b.ProviderID &&
		a.Provider == b.Provider &&
		a.Meta == b.Meta &&
		a.Icon == b.Icon &&
		a.Favorite == b.Favorite &&
		a.DefaultEffort == b.DefaultEffort &&
		a.DefaultSpeed == b.DefaultSpeed &&
		a.SupportsFast == b.SupportsFast &&
		a.Disabled == b.Disabled &&
		a.RenderLevelKey == b.RenderLevelKey &&
		(a.RenderLevel == nil) == (b.RenderLevel == nil) &&
		slices.Equal(a.SupportedEfforts, b.SupportedEfforts) &&
		sameExecutionSpeedModes(a.SupportedSpeeds, b.SupportedSpeeds)
}

func sameExecutionLevelContext(a, b *ExecutionLevelContext) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return a.Label == b.Label &&
		sameExecutionModel(a.Model, b.Model) &&
		slices.Equal(a.Levels, b.Levels) &&
		a.SelectedID == b.SelectedID &&
		a.ActiveLevel == b.ActiveLevel &&
		a.HasActiveLevel == b.HasActiveLevel &&
		a.SpeedID == b.SpeedID &&
		a.Speed == b.Speed &&
		a.ActiveSpeed == b.ActiveSpeed &&
		a.HasActiveSpeed == b.HasActiveSpeed &&
		sameExecutionSpeedModes(a.SupportedSpeeds, b.SupportedSpeeds) &&
		a.Fast == b.Fast &&
		a.SupportsFast == b.SupportsFast &&
		a.Disabled == b.Disabled
}

func renderExecutionModelSettings(eb *execBinding) {
	tokens := eb.gate.tokens
	alive := mount.Alive()
	var modelGen uint64
	lastModelID := eb.peekModelID()
	syncModelGen := func() (uint64, string) {
		curID := eb.peekModelID()
		if curID != lastModelID {
			lastModelID = curID
			modelGen++
		}
		return modelGen, curID
	}
	readers.WatchString(func() string {
		eb.state.changes.Get()
		return eb.modelID()
	}, func(next, _ string) {
		if next != lastModelID {
			lastModelID = next
			modelGen++
		}
	})
	verifyModel := func(capturedGen uint64, capturedID string) (ExecutionModel, bool) {
		if !*alive || !eb.guard() || capturedID == "" {
			return ExecutionModel{}, false
		}
		curGen, curID := syncModelGen()
		if curGen != capturedGen || curID != capturedID {
			return ExecutionModel{}, false
		}
		models := readers.UntrackValue(func() []ExecutionModel { return eb.models() })
		m, ok := findExecutionModel(models, capturedID)
		if !ok {
			return ExecutionModel{}, false
		}
		return m, true
	}
	ui.Dynamic(func() {
		activeModel, _ := findExecutionModel(eb.models(), eb.modelID())
		activeEffort, hasEffort := findExecutionEffort(activeModel.SupportedEfforts, eb.effort())
		activeSpeed := resolveExecutionSpeed(eb.ctx, activeModel, eb.speed(), eb.fast(), eb.fastLabel())
		isUltra := hasEffort && activeEffort.Ultra
		renderer := activeModel.RenderLevel
		if renderer == nil {
			renderer = eb.o.RenderLevel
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
				toneFor := func(tok *theme.Tokens) theme.Tone {
					if renderer != nil || activeSpeed.Speed != slider.ReasoningSpeedStandard {
						return executionSpeedTone(*tok, activeSpeed.Speed, isUltra)
					}
					return tok.Status.Neutral
				}
				mount.KeyedBool(func() bool { return tokens.Get().Traits.StrokeElevation }, func(stroke bool) {
					tag.Tag(effortName, tag.Options{
						Tone:       func() tag.Tone { return tag.Neutral },
						Size:       tag.Micro,
						Pill:       true,
						Borderless: !stroke,
						Color:      func() s.Color { tok := tokens.Get(); return tagMark(tok, toneFor(tok)) },
					}).Style(s.Padding(1, 7), s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						t := toneFor(tok)
						if stroke {
							return s.Of(s.Background(t.Surface), s.BorderWidth(1), s.BorderColor(t.Border))
						}
						return s.Background(t.Surface)
					}))
				})
			}
		})
	})
	header := ui.NewMemoFunc(func() *speedHeader {
		models := eb.models()
		id := eb.modelID()
		gen, _ := syncModelGen()
		activeModel, _ := findExecutionModel(models, id)
		ctx := executionLevel(eb, activeModel, eb.effort(), gen, verifyModel)
		return &speedHeader{
			gen:       gen,
			model:     ctx.Model.ID,
			title:     ctx.Label,
			label:     eb.fastLabel(),
			selected:  ctx.SpeedID,
			fast:      eb.fast(),
			supported: ctx.Model.SupportsFast,
			showFast:  eb.o.OnFastChange != nil || anyExecutionModelSupportsFast(models),
			ultra:     ctx.ActiveLevel.Ultra,
			disabled:  ctx.Disabled,
			modes:     cloneExecutionSpeedModes(ctx.SupportedSpeeds),
		}
	}, sameSpeedHeader)
	levelCtx := ui.NewMemoFunc(func() *ExecutionLevelContext {
		id := eb.modelID()
		gen, _ := syncModelGen()
		activeModel, _ := findExecutionModel(eb.models(), id)
		activeModel.SupportedEfforts = slices.Clone(activeModel.SupportedEfforts)
		activeModel.SupportedSpeeds = cloneExecutionSpeedModes(activeModel.SupportedSpeeds)
		ctx := executionLevel(eb, activeModel, eb.effort(), gen, verifyModel)
		return &ctx
	}, sameExecutionLevelContext)
	levelSlot := ui.Column().Key("exec-level-slot").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8))
	levelSlot.Children(func() {
		ui.Dynamic(func() {
			h := header.Get()
			// Lock header height to 24 DIP so models with and without speed pills
			// keep the reasoning bar at the exact same vertical position.
			// A speed switch can finish a press only for the model that received it.
			ui.Row().Key("exec-speed-header-"+keyPart(h.model)).Style(s.Width(s.Fill), s.Height(24), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
				ui.Text(h.title).
					Style(captionStyle(tokens), s.FontWeight(500), s.SingleLine(true))

				if len(h.modes) > 0 {
					renderExecutionSpeedToggles(eb, h.gen, h.model, h.label, h.modes, h.selected, h.ultra, h.disabled, verifyModel)
				} else if h.showFast {
					renderExecutionFastToggle(eb, h.gen, h.model, h.label, h.fast, h.supported, h.ultra, h.disabled, verifyModel)
				}
			})
		})
		// Lock the reasoning slot body to ReasoningBarTotalHeight (60 DIP)
		// so default, capsule, auto-reasoning, and arbitrary custom RenderLevel
		// callbacks never shift the permissions section below.
		ui.Column().Key("exec-level-body").Style(s.Width(s.Fill), s.MinWidth(0), s.Height(slider.ReasoningBarTotalHeight), s.Justify(s.Center)).Children(func() {
			mount.KeyedString(func() string {
				activeModel, _ := findExecutionModel(eb.models(), eb.modelID())
				return executionLevelRendererKey(activeModel, eb.o.RenderLevel)
			}, func(key string) {
				if key == "default" {
					renderDefaultExecutionLevel(levelCtx)
					return
				}
				if key == "options" {
					eb.o.RenderLevel(levelCtx)
					return
				}
				r := readers.UntrackValue(func() ExecutionLevelRenderer {
					activeModel, _ := findExecutionModel(eb.models(), eb.modelID())
					if activeModel.RenderLevel != nil {
						return activeModel.RenderLevel
					}
					return eb.o.RenderLevel
				})
				if r != nil {
					r(levelCtx)
				} else {
					renderDefaultExecutionLevel(levelCtx)
				}
			})
		})
	})
}

// ReasoningLevelRenderer returns an [ExecutionLevelRenderer] that
// renders the 24-DIP capsule [slider.ReasoningSlider] (with Ultra
// blue-violet glow and independent Fast/Ultrafast particle motion) for models
// that opt into the reasoning bar through ExecutionModel.RenderLevel or
// ExecutionOptions.RenderLevel. Live selection and speed changes update in
// place without replacing the active slider during a drag.
func ReasoningLevelRenderer() ExecutionLevelRenderer {
	return renderReasoningLevel
}

func renderReasoningLevel(ctx ui.Reader[*ExecutionLevelContext]) {
	if ctx == nil {
		return
	}
	c := ui.Current()
	mount.KeyedString(func() string {
		cur := ctx.Get()
		if cur == nil || len(cur.Levels) == 0 {
			return ""
		}
		if cur.Model.ID != "" {
			return cur.Model.ID
		}
		return "\x00"
	}, func(key string) {
		if key == "" {
			renderExecutionEffortUnsupported()
			return
		}
		selected := levelSelection(ctx)
		label := func() string {
			if cur := ctx.Get(); cur != nil && cur.Label != "" {
				return cur.Label
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "composerEffortLabel", nil)
		}
		speed := func() slider.ReasoningSpeed {
			cur := ctx.Get()
			if cur == nil {
				return slider.ReasoningSpeedStandard
			}
			if cur.Speed == slider.ReasoningSpeedStandard && cur.Fast {
				return slider.ReasoningSpeedFast
			}
			return cur.Speed
		}
		levels := func() []slider.ReasoningLevel {
			if cur := ctx.Get(); cur != nil {
				return cur.Levels
			}
			return nil
		}
		ui.Box().Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
			slider.ReasoningSlider(selected, levels, slider.ReasoningSliderOptions{
				Label:     label,
				Speed:     speed,
				DefaultID: levelDefaultID(ctx),
				OnChange: func(id string) {
					if cur := ctx.Peek(); cur != nil && cur.OnSelect != nil {
						cur.OnSelect(id)
					}
				},
			}).Disabled(func() bool {
				cur := ctx.Get()
				return cur != nil && cur.Disabled
			})
		})
	})
}

func levelDefaultID(ctx ui.Reader[*ExecutionLevelContext]) prop.Text {
	return func() string {
		if cur := ctx.Get(); cur != nil {
			return cur.Model.DefaultEffort
		}
		return ""
	}
}

// Keep the native slider and its selection signal for the life of this
// level control. Programmatic changes do not generate a selection event.
func levelSelection(ctx ui.Reader[*ExecutionLevelContext]) *ui.Signal[string] {
	initID := ""
	if cur := ctx.Peek(); cur != nil {
		initID = cur.SelectedID
	}
	selected := ui.NewSignal(initID)
	readers.WatchString(func() string {
		if cur := ctx.Get(); cur != nil {
			return cur.SelectedID
		}
		return ""
	}, func(v, _ string) { selected.Set(v) })
	return selected
}

func renderDefaultExecutionLevel(ctx ui.Reader[*ExecutionLevelContext]) {
	if ctx == nil {
		renderExecutionEffortUnsupported()
		return
	}
	mount.KeyedString(func() string {
		cur := ctx.Get()
		if cur == nil || len(cur.Levels) == 0 {
			return ""
		}
		if cur.Model.ID != "" {
			return cur.Model.ID
		}
		return "\x00"
	}, func(key string) {
		if key == "" {
			renderExecutionEffortUnsupported()
			return
		}
		selected := levelSelection(ctx)
		label := func() string {
			if cur := ctx.Get(); cur != nil {
				return cur.Label
			}
			return ""
		}
		levels := func() []slider.ReasoningLevel {
			if cur := ctx.Get(); cur != nil {
				return cur.Levels
			}
			return nil
		}
		slider.BasicReasoningSlider(selected, levels, slider.BasicReasoningSliderOptions{
			Label:     label,
			DefaultID: levelDefaultID(ctx),
			OnChange: func(id string) {
				if cur := ctx.Peek(); cur != nil && cur.OnSelect != nil {
					cur.OnSelect(id)
				}
			},
		}).Disabled(func() bool {
			cur := ctx.Get()
			return cur != nil && cur.Disabled
		})
	})
}

func effortUnsupportedSurfaceStyle(tok *theme.Tokens) s.Attr {
	return s.Of(s.Radius(tok.Radius.Card), s.Background(tok.Surface.Base), s.BorderColor(tok.Border.Subtle))
}

func renderExecutionEffortUnsupported() {
	c := ui.Current()
	row := ui.Row().
		Key("exec-reasoning-unsupported").
		Style(s.Width(s.Fill), s.Height(slider.ReasoningBarTotalHeight), s.Padding(0, 12), s.Gap(8), s.Align(s.Center), s.Justify(s.Center), s.BorderWidth(1))
	tokens := paintutil.ObserveTheme(row)
	row.Style(s.Dynamic(func() s.Attr { return effortUnsupportedSurfaceStyle(tokens.Get()) })).
		Children(func() {
			ui.Icon(icons.Sparkles()).Style(s.Width(14), s.Height(14), paintutil.MutedText(tokens), s.NoShrink(true)).AccessHidden(true)
			ui.Text(i18n.Live(c, "composerExecEffortUnsupported")).
				Style(captionStyle(tokens), s.SingleLine(true))
		})
}

// renderExecutionSpeedToggles renders lightweight, mutually-exclusive 24-DIP
// speed toggle capsules (e.g. Fast | Ultrafast) in the reasoning header row.
// Turning one booster on automatically deactivates the other; clicking the
// active booster returns to Standard when that tier is available.
func renderExecutionSpeedToggles(
	eb *execBinding,
	modelGen uint64,
	modelID, fastLabel string,
	modes []ExecutionSpeedMode,
	selectedID string,
	isUltra, hostDisabled bool,
	verifyModel func(uint64, string) (ExecutionModel, bool),
) {
	tokens := eb.gate.tokens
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
			disabled := hostDisabled || mode.Disabled
			canToggle := !disabled && (!active || hasStandard)
			lbl := mode.Label
			if lbl == "" {
				lbl = executionSpeedLabel(eb.ctx, mode.Speed, fastLabel)
			}
			ic := executionSpeedIcon(mode)

			toggleVal := ui.NewSignal(active)
			var onChange func()
			if !disabled {
				onChange = func() {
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
					m, ok := verifyModel(modelGen, modelID)
					if !ok || !hasEnabledExecutionSpeed(m.SupportedSpeeds, mode.ID) {
						return
					}
					curMode, ok := findEnabledExecutionSpeed(m.SupportedSpeeds, nextID)
					if !ok || (curMode.Speed != slider.ReasoningSpeedStandard) != nextFast {
						return
					}
					eb.fireSpeed(nextID)
					m, ok = verifyModel(modelGen, modelID)
					if !ok {
						return
					}
					curMode, ok = findEnabledExecutionSpeed(m.SupportedSpeeds, nextID)
					if !ok || (curMode.Speed != slider.ReasoningSpeedStandard) != nextFast {
						return
					}
					eb.fireFast(nextFast)
				}
			}
			icSize := float32(12)
			if mode.Speed == slider.ReasoningSpeedUltrafast {
				icSize = 13.5
			}
			buildSpeedSwitchPill(tokens, toggleVal, lbl, lbl, active, disabled, canToggle, isUltra, mode.Speed, ic, icSize, onChange)
		}
	})
}

func buildSpeedSwitchPill(
	tokens ui.Reader[*theme.Tokens],
	value *ui.Signal[bool],
	label, tip string,
	active, disabled, clickable, isUltra bool,
	speed slider.ReasoningSpeed,
	icon *ui.SVG,
	iconSize float32,
	onChange func(),
) {
	btn := ui.SwitchBase(value).
		Style(s.Direction(s.Horizontal), s.Height(24), s.Padding(0, 8), s.Gap(4), s.Radius(theme.RadiusPill), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.BorderWidth(1)).Disabled(disabled).
		Label(label).
		Tooltip(tip)
	if disabled {
		btn.Style(ui.LiveOpacity(0.5))
	} else {
		if clickable {
			btn.Style(s.Cursor(s.CursorPointer))
		}
		if onChange != nil {
			bindSpeedKeys(btn, value, onChange)
		}
	}
	bindSpeedStyle(tokens, btn, active, disabled, isUltra, speed)
	btn.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.Width(iconSize), s.Height(iconSize), s.NoShrink(true)).AccessHidden(true)
		}
		weight := 500
		if active {
			weight = 600
		}
		ui.Text(label).Style(s.FontWeight(s.Weight(weight)), s.SingleLine(true)).AccessHidden(true)
	})
}

func bindSpeedStyle(tokens ui.Reader[*theme.Tokens], btn ui.Element, active, disabled, ultra bool, speed slider.ReasoningSpeed) {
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
	theme.BindCompactControl(btn, tokens, true, active)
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

func renderExecutionFastToggle(
	eb *execBinding,
	modelGen uint64,
	modelID, customLabel string,
	fastOn, supported, isUltra, hostDisabled bool,
	verifyModel func(uint64, string) (ExecutionModel, bool),
) {
	tokens := eb.gate.tokens
	fastLabel := customLabel
	if fastLabel == "" {
		fastLabel = i18n.TextFor(i18n.ResolveLocaleIn(eb.ctx), "composerExecFast", nil)
	}
	disabled := hostDisabled || !supported
	fastVal := fastOn && supported

	tip := fastLabel
	if !supported {
		tip = i18n.TextFor(i18n.ResolveLocaleIn(eb.ctx), "composerExecFastUnsupported", nil)
	}

	fast := ui.NewSignal(fastVal)
	var onChange func()
	if !disabled {
		onChange = func() {
			defer fast.Set(fastVal)
			m, ok := verifyModel(modelGen, modelID)
			if !ok || len(m.SupportedSpeeds) > 0 || !m.SupportsFast {
				return
			}
			eb.fireFast(fast.Peek())
		}
	}
	buildSpeedSwitchPill(tokens, fast, fastLabel, tip, fastVal, disabled, true, isUltra, slider.ReasoningSpeedFast, icons.Zap(), 12, onChange)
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

func resolveExecutionSpeed(c *ui.Context, model ExecutionModel, speedID string, fast bool, fastLabel string) ExecutionSpeedMode {
	if len(model.SupportedSpeeds) > 0 {
		var firstEnabled, defaultMode, fastMode ExecutionSpeedMode
		for _, mode := range model.SupportedSpeeds {
			if mode.ID == "" || mode.Disabled {
				continue
			}
			if mode.ID == speedID {
				return mode
			}
			if firstEnabled.ID == "" {
				firstEnabled = mode
			}
			if mode.ID == model.DefaultSpeed && defaultMode.ID == "" {
				defaultMode = mode
			}
			if fast && mode.Speed == slider.ReasoningSpeedFast && fastMode.ID == "" {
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

	if fast && model.SupportsFast {
		return ExecutionSpeedMode{
			ID:    "fast",
			Label: executionSpeedLabel(c, slider.ReasoningSpeedFast, fastLabel),
			Icon:  icons.Zap(),
			Speed: slider.ReasoningSpeedFast,
		}
	}
	return ExecutionSpeedMode{}
}

func executionSpeedLabel(c *ui.Context, speed slider.ReasoningSpeed, customFast string) string {
	loc := i18n.ResolveLocaleIn(c)
	switch speed {
	case slider.ReasoningSpeedUltrafast:
		return i18n.TextFor(loc, "composerExecSpeedUltrafast", nil)
	case slider.ReasoningSpeedFast:
		if customFast != "" {
			return customFast
		}
		return i18n.TextFor(loc, "composerExecFast", nil)
	default:
		return i18n.TextFor(loc, "composerExecSpeedStandard", nil)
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

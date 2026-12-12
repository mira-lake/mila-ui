package composer

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"

	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	execPopoverNarrowBreak   float32 = 556
	execPopoverProviderBreak float32 = 600
	execTriggerHeight        float32 = 28
)

// ExecutionPicker renders a calm 28-DIP session execution trigger capsule
// paired with an upward unified control panel combining provider filtering,
// searchable model selection, the pluggable level slot (defaulting to the
// 24-DIP reasoning effort slider + independent Fast switch), and single-click
// permission selection.
// StateFunc takes precedence over state. A nil effective state panics.
func ExecutionPicker(state *ExecutionState, o ExecutionOptions) ui.Element {
	if state == nil && o.StateFunc == nil {
		panic("composer: ExecutionPicker requires a non-nil *ExecutionState")
	}
	return mountExecution(state, o, true, 0)
}

func executionTrigger(state *ExecutionState, o ExecutionOptions, enabled func() bool) ui.Element {
	c := ui.Current()
	if state == nil {
		panic("composer: ExecutionPicker requires a non-nil *ExecutionState")
	}
	if len(o.Models) == 0 && len(o.Permissions) == 0 {
		ui.Box().Hidden(true)
		return ui.Element{}
	}
	tokens := theme.TokensOf()
	read := o.OptionsFunc
	open := state.open
	hot := ui.NewSignal(false)
	var trigger ui.Element
	label := func() string {
		o := read()
		activeModel, hasModel := findExecutionModel(o.Models, o.ModelID)
		activeEffort, hasEffort := findExecutionEffort(activeModel.SupportedEfforts, o.currentEffort())
		activePerm, hasPerm := findExecutionPermission(o.Permissions, o.PermissionID)
		activeSpeed := resolveExecutionSpeed(activeModel, o)
		boosted := activeSpeed.Speed != slider.ReasoningSpeedStandard

		speedLabel := ""
		if boosted {
			speedLabel = activeSpeed.Label
			if speedLabel == "" {
				speedLabel = executionSpeedLabel(activeSpeed.Speed, o.FastLabel)
			}
		}
		return buildExecutionTooltip(activeModel, hasModel, activeEffort, hasEffort, speedLabel, activePerm, hasPerm)
	}
	accLabel := ui.Untrack(label)
	if accLabel == "" {
		accLabel = i18n.Text("composerExecLabel", nil)
	}
	trigger = button.Button(accLabel, button.Options{
		Style: button.Style{
			Variant:      button.Neutral,
			Size:         button.Small,
			Pill:         true,
			Disabled:     o.Disabled || c.WindowHidden().Peek(),
			ReduceMotion: o.ReduceMotion,
		},
		Content: func() {
			ui.Dynamic(func() {
				o := read()
				activeModel, hasModel := findExecutionModel(o.Models, o.ModelID)
				activeEffort, hasEffort := findExecutionEffort(activeModel.SupportedEfforts, o.currentEffort())
				activePerm, hasPerm := findExecutionPermission(o.Permissions, o.PermissionID)
				activeSpeed := resolveExecutionSpeed(activeModel, o)
				boosted := activeSpeed.Speed != slider.ReasoningSpeedStandard
				isUltra := hasEffort && activeEffort.Ultra
				inner := ui.Row().Style(s.Align(s.Center), s.Gap(5))
				disabled := o.Disabled
				inner.Children(func() {
					// Brand icon.
					if hasModel && activeModel.Icon != nil {
						iconColor := func() s.Color {
							if disabled {
								return tokens.Get().Text.Muted
							}
							return tokens.Get().Text.Secondary
						}
						ui.Icon(activeModel.Icon).Style(s.Width(14), s.Height(14), s.TextColor(iconColor), s.NoShrink(true)).AccessHidden(true)
					} else if !hasModel && hasPerm && activePerm.Icon != nil {
						ui.Icon(activePerm.Icon).Key("perm-only-icon").Style(s.Width(13), s.Height(13), s.TextColor(func() s.Color { return executionPermissionTone(*tokens.Get(), activePerm.Tone).Text }), s.NoShrink(true)).AccessHidden(true)
					}

					// Model short label.
					modelText := i18n.Text("composerExecSelectModel", nil)
					if hasModel {
						modelText = activeModel.ShortLabel
						if modelText == "" {
							modelText = activeModel.Label
						}
					} else if hasPerm {
						modelText = activePerm.ShortLabel
						if modelText == "" {
							modelText = activePerm.Label
						}
					}

					ui.Text(modelText).Style(s.FontWeight(500), s.SingleLine(true), s.Ellipsis("…"), s.MaxWidth(132), s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						ink := tok.Text.Primary
						if disabled {
							ink = tok.Text.Muted
						}
						return s.Of(s.FontSize(tok.Typography.Label), s.TextColor(ink))
					})).AccessHidden(true)

					// Active effort tag (quiet, or soft violet on Ultra).
					if hasEffort && !o.CompactTrigger {
						effortText := activeEffort.ShortLabel
						if effortText == "" {
							effortText = activeEffort.Label
						}
						if effortText != "" {
							ui.Text("·").Key("dot").Style(s.Dynamic(func() s.Attr { return captionMuted(tokens.Get()) }), s.SingleLine(true)).AccessHidden(true)
							ui.Text(effortText).Style(s.SingleLine(true), s.Dynamic(func() s.Attr {
								tok := tokens.Get()
								if isUltra && !disabled {
									return s.Of(s.FontSize(tok.Typography.Caption), s.FontWeight(500), s.TextColor(tok.Accent.Purple.Text))
								}
								return s.Of(captionMuted(tok), s.FontWeight(400))
							})).AccessHidden(true)
						}
					}

					// Speed indicator: single lightning for Fast, double lightning for Ultrafast.
					if boosted && !disabled {
						boltIcon := executionSpeedIcon(activeSpeed)
						if boltIcon == nil {
							boltIcon = icons.Zap()
						}
						boltColor := func() s.Color { return executionSpeedTone(*tokens.Get(), activeSpeed.Speed, isUltra).Text }
						boltSize := float32(12)
						if activeSpeed.Speed == slider.ReasoningSpeedUltrafast {
							boltSize = 13
						}
						ui.Icon(boltIcon).Style(s.Width(boltSize), s.Height(boltSize), s.TextColor(boltColor), s.NoShrink(true)).AccessHidden(true)
					}

					// Permission cue: subtle shield when elevated, or short text when requested.
					if hasModel && hasPerm && (o.ShowPermissionInTrigger || activePerm.Tone == PermissionToneWarning || activePerm.Tone == PermissionToneDanger) {
						permColor := func() s.Color { return executionPermissionTone(*tokens.Get(), activePerm.Tone).Text }
						permIcon := activePerm.Icon
						if permIcon == nil {
							permIcon = icons.Shield()
						}
						ui.Row().Style(s.Align(s.Center), s.Gap(3), s.NoShrink(true)).Children(func() {
							ui.Icon(permIcon).Style(s.Width(12), s.Height(12), s.TextColor(permColor), s.NoShrink(true)).AccessHidden(true)
							if o.ShowPermissionInTrigger && !o.CompactTrigger {
								pt := activePerm.ShortLabel
								if pt == "" {
									pt = activePerm.Label
								}
								ui.Text(pt).Style(paintutil.CaptionSize(tokens), s.TextColor(permColor), s.SingleLine(true)).AccessHidden(true)
							}
						})
					}

					ui.Icon(func() *ui.SVG {
						if open.Get() {
							return icons.ChevronUp()
						}
						return icons.ChevronDown()
					}).Style(s.Width(12), s.Height(12), s.MarginStart(1), s.TextColor(func() s.Color {
						if open.Get() || hot.Get() || trigger.Focused() {
							return tokens.Get().Text.Secondary
						}
						return tokens.Get().Text.Muted
					}), s.NoShrink(true)).AccessHidden(true)
				})
			})
		},
	}).Style(s.Height(execTriggerHeight)).
		Style(s.Padding(0, 7, 0, 9)).
		Style(s.Gap(5)).
		HasPopup(ui.PopupDialog)
	trigger.Label(label)
	trigger.Ref(&state.trigger).Expanded(open)
	trigger.Tooltip(func() string {
		if open.Get() {
			return ""
		}
		return label()
	})

	trigger.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		edge, bg := tok.Border.Control, tok.Surface.Base
		if open.Get() && !o.Disabled {
			edge, bg = tok.Selection.Border, tok.Surface.Hover
			o := read()
			model, _ := findExecutionModel(o.Models, o.ModelID)
			effort, _ := findExecutionEffort(model.SupportedEfforts, o.currentEffort())
			activeSpeed := resolveExecutionSpeed(model, o)
			if effort.Ultra {
				edge = tok.Accent.Purple.Border
			} else if activeSpeed.Speed == slider.ReasoningSpeedUltrafast {
				edge = tok.Accent.Teal.Border
			}
		}
		return s.Of(s.Background(tok.RestingSurface(bg)), s.BorderWidth(1), s.BorderColor(edge), s.Hover(s.Background(tok.RestingSurface(tok.Surface.Hover))), s.Pressed(s.Background(tok.RestingSurface(tok.Surface.Pressed))), s.Disabled(s.Opacity(.5)))
	}))
	trigger.OnHover(hot.Set)
	toggle := func() {
		if !enabled() {
			return
		}
		if open.Peek() {
			state.Close()
			return
		}
		state.Query = ""
		state.lastQuery = ""
		state.highlightID = read().ModelID
		state.Open = true
		open.Set(true)
	}
	trigger.OnClick(toggle)
	show := func() {
		if !open.Peek() {
			toggle()
		}
	}
	trigger.OnShortcut(0, ui.KeyUp, show).OnShortcut(0, ui.KeyDown, show)
	available := overlay.WatchAnchor(trigger, open, state.Close)
	renderExecutionPopover(trigger, state, o, func() bool { return enabled() && open.Peek() && available() })
	return trigger
}

func renderExecutionPopover(trigger ui.Element, state *ExecutionState, o ExecutionOptions, guard func() bool) {
	c := ui.Current()
	placement := o.Placement
	if placement == 0 {
		placement = surface.PlacementAboveEnd
	}
	hasProviders := len(o.Providers) > 0
	defaultW := execPopoverWideWidth
	narrowBreak := execPopoverNarrowBreak
	if hasProviders {
		defaultW = execPopoverWithProviderWidth
		narrowBreak = execPopoverProviderBreak
	}
	narrow := ui.NewMemo(func() bool {
		w := c.Size().Get().Width
		return w > 0 && w < narrowBreak
	})

	surface.PopoverWith(trigger, state.open, surface.PopoverOptions{
		Placement: placement,
		WidthFunc: func() float32 {
			if narrow.Get() {
				return min(360, max(288, c.Size().Get().Width-24))
			}
			return defaultW
		},
		MaxHeight: 480,
		NoPadding: true,
	}, func() {
		panel := o
		panel.OptionsFunc = func() ExecutionOptions { return guardExecution(o.OptionsFunc(), guard) }
		renderExecutionPanelContent(state, panel, narrow.Get, true)
	})
}

func guardExecutionAction[T any](guard func() bool, action func(T)) func(T) {
	if action == nil {
		return nil
	}
	return func(value T) {
		if guard != nil && guard() {
			action(value)
		}
	}
}

func buildExecutionTooltip(
	model ExecutionModel, hasModel bool,
	effort slider.ReasoningLevel, hasEffort bool,
	speedLabel string,
	perm ExecutionPermission, hasPerm bool,
) string {
	parts := make([]string, 0, 4)
	if hasModel {
		parts = append(parts, model.Label)
	}
	if hasEffort {
		lbl := effort.Label
		if lbl == "" {
			lbl = effort.ShortLabel
		}
		if lbl != "" {
			parts = append(parts, lbl)
		}
	}
	if speedLabel != "" {
		parts = append(parts, speedLabel)
	}
	if hasPerm {
		parts = append(parts, perm.Label)
	}
	return strings.Join(parts, " · ")
}

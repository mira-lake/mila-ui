package composer

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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
// permission selection. A nil state panics. To switch owners, wrap
// ExecutionPicker in ui.DynamicOn keyed by the active *ExecutionState.
func ExecutionPicker(state *ExecutionState, o ExecutionOptions) ui.Element {
	if state == nil {
		panic("composer: ExecutionPicker requires a non-nil *ExecutionState")
	}
	return mountExecution(state, o, true, 0, nil)
}

func executionTrigger(eb *execBinding) {
	c := eb.ctx
	state := eb.state
	if !eb.hasModels && !eb.hasPerms && !eb.hasProviders {
		ui.Box().Hidden(true)
		return
	}
	tokens := theme.TokensOf()
	open := state.open
	hot := ui.NewSignal(false).OwnedWrite()
	var trigger ui.Element
	label := func() string {
		models := eb.models()
		perms := eb.permissions()
		activeModel, hasModel := findExecutionModel(models, eb.modelID())
		activeEffort, hasEffort := findExecutionEffort(activeModel.SupportedEfforts, eb.effort())
		activePerm, hasPerm := findExecutionPermission(perms, eb.permissionID())
		fastLabel := eb.fastLabel()
		activeSpeed := resolveExecutionSpeed(c, activeModel, eb.speed(), eb.fast(), fastLabel)
		boosted := activeSpeed.Speed != slider.ReasoningSpeedStandard

		speedLabel := ""
		if boosted {
			speedLabel = activeSpeed.Label
			if speedLabel == "" {
				speedLabel = executionSpeedLabel(c, activeSpeed.Speed, fastLabel)
			}
		}
		if tip := buildExecutionTooltip(activeModel, hasModel, activeEffort, hasEffort, speedLabel, activePerm, hasPerm); tip != "" {
			return tip
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "composerExecLabel", nil)
	}
	accLabel := ui.Untrack(label)
	trigger = button.Button(accLabel, button.Options{
		Style: button.Style{
			Variant: button.Neutral,
			Size:    button.Small,
			Pill:    true,
		},
		Content: func() {
			ui.Dynamic(func() {
				disabled := eb.disabled()
				models := eb.models()
				perms := eb.permissions()
				activeModel, hasModel := findExecutionModel(models, eb.modelID())
				activeEffort, hasEffort := findExecutionEffort(activeModel.SupportedEfforts, eb.effort())
				activePerm, hasPerm := findExecutionPermission(perms, eb.permissionID())
				activeSpeed := resolveExecutionSpeed(c, activeModel, eb.speed(), eb.fast(), eb.fastLabel())
				boosted := activeSpeed.Speed != slider.ReasoningSpeedStandard
				isUltra := hasEffort && activeEffort.Ultra
				compact := eb.compactTrigger()
				inner := ui.Row().Style(s.Align(s.Center), s.Gap(5))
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
					modelText := i18n.TextFor(i18n.ResolveLocaleIn(c), "composerExecSelectModel", nil)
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

					ui.Text(modelText).Style(s.FontWeight(500), s.SingleLine(true), s.Ellipsis("…"), s.MaxWidth(132), modelLabelStyle(tokens, disabled)).AccessHidden(true)

					// Active effort tag (quiet, or soft violet on Ultra).
					if hasEffort && !compact {
						effortText := activeEffort.ShortLabel
						if effortText == "" {
							effortText = activeEffort.Label
						}
						if effortText != "" {
							ui.Text("·").Key("dot").Style(captionStyle(tokens), s.SingleLine(true)).AccessHidden(true)
							ui.Text(effortText).Style(s.SingleLine(true), theme.Style(func(tok *theme.Tokens) s.Attr {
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
					if hasModel && hasPerm && (eb.o.ShowPermissionInTrigger || activePerm.Tone == PermissionToneWarning || activePerm.Tone == PermissionToneDanger) {
						permColor := func() s.Color { return executionPermissionTone(*tokens.Get(), activePerm.Tone).Text }
						permIcon := activePerm.Icon
						if permIcon == nil {
							permIcon = icons.Shield()
						}
						ui.Row().Style(s.Align(s.Center), s.Gap(3), s.NoShrink(true)).Children(func() {
							ui.Icon(permIcon).Style(s.Width(12), s.Height(12), s.TextColor(permColor), s.NoShrink(true)).AccessHidden(true)
							if eb.o.ShowPermissionInTrigger && !compact {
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
	}).Disabled(c.WindowHidden().Get).Style(s.Height(execTriggerHeight)).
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
		disabled := eb.disabled()
		edge, bg := tok.Border.Control, tok.Surface.Base
		if open.Get() && !disabled {
			edge, bg = tok.Selection.Border, tok.Surface.Hover
			model, _ := findExecutionModel(eb.models(), eb.modelID())
			effort, _ := findExecutionEffort(model.SupportedEfforts, eb.effort())
			activeSpeed := resolveExecutionSpeed(c, model, eb.speed(), eb.fast(), eb.fastLabel())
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
		if !eb.canInteract() {
			return
		}
		if open.Peek() {
			state.Dismiss()
			return
		}
		state.Query = ""
		state.lastQuery = ""
		state.highlightID = eb.peekModelID()
		state.Open = true
		open.Set(true)
	}
	mount.BindGuardedClick(trigger, func() bool { return eb.canInteract() }, toggle)
	show := func() {
		if !open.Peek() {
			toggle()
		}
	}
	trigger.OnShortcut(0, ui.KeyUp, show).OnShortcut(0, ui.KeyDown, show)
	available := watchPickerAnchor(trigger, open, func() { state.Dismiss() })
	eb.anchorAvailable = available
	renderExecutionPopover(trigger, eb)
}

// A keyed rebuild replaces the trigger while the host still owns the open
// popup. Only a live trigger losing availability should dismiss that popup.
func watchPickerAnchor(trigger ui.Element, open *ui.Signal[bool], dismiss func()) func() bool {
	local := ui.NewSignal(open.Peek()).OwnedWrite()
	ui.Watch(open.Get, func(on, _ bool) { local.Set(on) })
	return overlay.WatchAnchor(trigger, local, func() {
		if trigger.Valid() {
			dismiss()
		}
	})
}

func renderExecutionPopover(trigger ui.Element, eb *execBinding) {
	c := eb.ctx
	placement := eb.o.Placement
	if placement == 0 {
		placement = surface.PlacementAboveEnd
	}
	hasProviders := eb.hasProviders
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

	surface.PopoverWith(trigger, eb.state.open, surface.PopoverOptions{
		Placement: placement,
		Width:     defaultW,
		MaxHeight: 480,
		NoPadding: true,
		Configure: func(panel ui.Element) {
			panel.Style(s.Dynamic(func() s.Attr {
				sz := c.Size().Get()
				w := defaultW
				if narrow.Get() {
					w = min(360, max(288, sz.Width-24))
				}
				if sz.Width > 0 {
					edge := min(float32(12), max(0, min(sz.Width, sz.Height)/4))
					w = min(w, max(0, sz.Width-2*edge))
				}
				return s.Width(w)
			}))
		},
	}, func() {
		renderExecutionPanelContent(eb, narrow.Get, true)
	})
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

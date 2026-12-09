package composer

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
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
// permission selection. Key the picker before calling. Panics if state is nil.
func ExecutionPicker(c *ui.Context, state *ExecutionState, o ExecutionOptions) ui.Element {
	if state == nil {
		panic("composer: ExecutionPicker requires a non-nil *ExecutionState")
	}
	if len(o.Models) == 0 && len(o.Permissions) == 0 {
		state.Close()
		ui.Box(c).Hidden(true) // Consume the caller's key.
		return ui.Element{}
	}
	tok := theme.TokensOf(c)
	activeModel, hasModel := findExecutionModel(o.Models, o.ModelID)
	activeEffort, hasEffort := findExecutionEffort(activeModel.SupportedEfforts, o.Effort)
	activePerm, hasPerm := findExecutionPermission(o.Permissions, o.PermissionID)
	activeSpeed := resolveExecutionSpeed(c, activeModel, o)
	boosted := activeSpeed.Speed != slider.ReasoningSpeedStandard
	isUltra := hasEffort && activeEffort.Ultra

	speedLabel := ""
	if boosted {
		speedLabel = activeSpeed.Label
		if speedLabel == "" {
			speedLabel = executionSpeedLabel(c, activeSpeed.Speed, o.FastLabel)
		}
	}
	tooltip := buildExecutionTooltip(activeModel, hasModel, activeEffort, hasEffort, speedLabel, activePerm, hasPerm)
	accLabel := tooltip
	if accLabel == "" {
		accLabel = i18n.Text(c, "composerExecLabel", nil)
	}

	// Consume the caller's pending c.Key directly on the trigger so sibling
	// ExecutionPickers with distinct caller keys never collide.
	// The picker trigger groups the model and execution settings.
	var chevronEl ui.Element
	trigger := button.Button(c, accLabel, button.Options{
		Style: button.Style{
			Variant:      button.Neutral,
			Size:         button.Small,
			Pill:         true,
			Disabled:     o.Disabled || c.WindowHidden(),
			ReduceMotion: o.ReduceMotion,
		},
		Content: func() {
			inner := ui.Row(c).AlignItems(ui.Center).Gap(5)
			disabled := inner.IsDisabled()
			inner.Children(func() {
				// Brand icon.
				if hasModel && activeModel.Icon != nil {
					c.Key("brand")
					iconColor := tok.Text.Secondary
					if disabled {
						iconColor = tok.Text.Muted
					}
					ui.Icon(c, activeModel.Icon).Size(14, 14).TextColor(iconColor).Shrink(0).AccessHidden(true)
				} else if !hasModel && hasPerm && activePerm.Icon != nil {
					c.Key("perm-only-icon")
					ui.Icon(c, activePerm.Icon).Size(13, 13).TextColor(executionPermissionTone(tok, activePerm.Tone).Text).Shrink(0).AccessHidden(true)
				}

				// Model short label.
				modelText := i18n.Text(c, "composerExecSelectModel", nil)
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
				c.Key("model-label")
				labelColor := tok.Text.Primary
				if disabled {
					labelColor = tok.Text.Muted
				}
				ui.Text(c, modelText).FontSize(tok.Typography.Label).FontWeight(500).TextColor(labelColor).SingleLine().Ellipsis("…").MaxWidth(132).AccessHidden(true)

				// Active effort tag (quiet, or soft violet on Ultra).
				if hasEffort && !o.CompactTrigger {
					effortText := activeEffort.ShortLabel
					if effortText == "" {
						effortText = activeEffort.Label
					}
					if effortText != "" {
						c.Key("dot")
						ui.Text(c, "·").FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).SingleLine().AccessHidden(true)
						c.Key("effort-label")
						effortColor := tok.Text.Muted
						effortWeight := 400
						if isUltra && !disabled {
							effortWeight = 500
							effortColor = tok.Accent.Purple.Text
						}
						ui.Text(c, effortText).FontSize(tok.Typography.Caption).FontWeight(effortWeight).TextColor(effortColor).SingleLine().AccessHidden(true)
					}
				}

				// Speed indicator: single lightning for Fast, double lightning for Ultrafast.
				if boosted && !disabled {
					c.Key("fast-bolt")
					boltIcon := executionSpeedIcon(activeSpeed)
					if boltIcon == nil {
						boltIcon = icons.Zap()
					}
					boltColor := executionSpeedTone(tok, activeSpeed.Speed, isUltra).Text
					boltSize := float32(12)
					if activeSpeed.Speed == slider.ReasoningSpeedUltrafast {
						boltSize = 13
					}
					ui.Icon(c, boltIcon).Size(boltSize, boltSize).TextColor(boltColor).Shrink(0).AccessHidden(true)
				}

				// Permission cue: subtle shield when elevated, or short text when requested.
				if hasModel && hasPerm && (o.ShowPermissionInTrigger || activePerm.Tone == PermissionToneWarning || activePerm.Tone == PermissionToneDanger) {
					c.Key("perm-cue")
					permColor := executionPermissionTone(tok, activePerm.Tone).Text
					permIcon := activePerm.Icon
					if permIcon == nil {
						permIcon = icons.Shield()
					}
					ui.Row(c).AlignItems(ui.Center).Gap(3).Shrink(0).Children(func() {
						ui.Icon(c, permIcon).Size(12, 12).TextColor(permColor).Shrink(0).AccessHidden(true)
						if o.ShowPermissionInTrigger && !o.CompactTrigger {
							pt := activePerm.ShortLabel
							if pt == "" {
								pt = activePerm.Label
							}
							ui.Text(c, pt).FontSize(tok.Typography.Caption).TextColor(permColor).SingleLine().AccessHidden(true)
						}
					})
				}

				c.Key("chevron")
				chev := icons.ChevronDown()
				if state.Open {
					chev = icons.ChevronUp()
				}
				chevronEl = ui.Icon(c, chev).Size(12, 12).MarginStart(1).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
			})
		},
	}).Height(execTriggerHeight).
		Padding(0, 7, 0, 9).
		Gap(5).
		HasPopup(ui.PopupDialog)
	state.keyGen = ownerGeneration(trigger, state)
	mount.Bind(c, trigger, "execution-picker-mount", state, (*ExecutionState).Close)
	o.Disabled = trigger.IsDisabled()
	if o.Disabled {
		state.Close()
	}
	guard := overlay.WatchAnchor(c, trigger, &state.Open, state.Close)
	trigger.Expanded(state.Open)
	if !state.Open && tooltip != "" {
		trigger.Tooltip(tooltip)
	}
	trigger.Bind(&state.trigger)

	bg := tok.Surface.Base
	borderColor := tok.Border.Control
	if state.Open && !o.Disabled {
		bg = tok.Surface.Hover
		borderColor = tok.Selection.Border
		if isUltra {
			borderColor = tok.Accent.Purple.Border
		} else if activeSpeed.Speed == slider.ReasoningSpeedUltrafast {
			borderColor = tok.Accent.Teal.Border
		}
	} else if !o.Disabled {
		trigger.Cursor(ui.CursorPointer)
		if trigger.Pressed() {
			bg = tok.Surface.Pressed
		} else if trigger.Hovered() || trigger.Focused() {
			bg = tok.Surface.Hover
			borderColor = tok.Border.Base
		}
	} else {
		trigger.Opacity(0.5)
	}
	trigger.Background(bg).Border(1, borderColor)
	oledControl(tok, trigger, true, state.Open)
	if chevronEl.Valid() {
		chevColor := tok.Text.Muted
		if state.Open || (!o.Disabled && (trigger.Hovered() || trigger.Focused())) {
			chevColor = tok.Text.Secondary
		}
		chevronEl.TextColor(chevColor)
	}

	toggleOpen := func() {
		if trigger.IsDisabled() || !trigger.InView() || c.WindowHidden() {
			return
		}
		state.Open = !state.Open
		if state.Open {
			state.Query = ""
			state.lastQuery = ""
			state.highlightID = o.ModelID
		}
		c.Invalidate()
	}
	if !o.Disabled {
		trigger.OnClick(toggleOpen)
		if !state.Open && (trigger.Shortcut(0, ui.KeyUp) || trigger.Shortcut(0, ui.KeyDown)) {
			toggleOpen()
		}
	}

	wasOpen := state.wasOpen || state.Open
	renderExecutionPopover(c, trigger, state, o, guard)
	if wasOpen && !state.Open {
		state.Close()
	}
	state.wasOpen = state.Open
	return trigger
}

func renderExecutionPopover(c *ui.Context, trigger ui.Element, state *ExecutionState, o ExecutionOptions, guard func() bool) {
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
	winW, _ := c.Size()
	narrow := winW > 0 && winW < narrowBreak
	popW := defaultW
	if narrow {
		popW = min(360, max(288, winW-24))
	}

	c.Key(state.key("popover-" + strconv.FormatUint(trigger.ID(), 10)))
	surface.PopoverWith(c, trigger, &state.Open, surface.PopoverOptions{
		Placement: placement,
		Width:     popW,
		MaxHeight: 480,
		NoPadding: true,
	}, func() {
		// Copy the callbacks for this build so both built-in controls and
		// custom level renderers check the picker owner before dispatch.
		o.OnProviderChange = guardExecutionAction(guard, o.OnProviderChange)
		o.OnModelChange = guardExecutionAction(guard, o.OnModelChange)
		o.OnToggleFavorite = guardExecutionAction(guard, o.OnToggleFavorite)
		o.OnEffortChange = guardExecutionAction(guard, o.OnEffortChange)
		o.OnSpeedChange = guardExecutionAction(guard, o.OnSpeedChange)
		o.OnFastChange = guardExecutionAction(guard, o.OnFastChange)
		o.OnPermissionChange = guardExecutionAction(guard, o.OnPermissionChange)
		renderExecutionPanelContent(c, state, o, narrow, true)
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

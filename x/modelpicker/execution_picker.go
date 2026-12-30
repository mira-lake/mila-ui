package modelpicker

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/composerface"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
)

const (
	execPopoverNarrowBreak   float32 = 556
	execPopoverProviderBreak float32 = 600
	execTriggerHeight        float32 = 28
)

// Picker renders a calm 28-DIP session execution trigger capsule
// paired with an upward unified control panel combining provider filtering,
// searchable model selection, the pluggable level slot (defaulting to the
// 24-DIP reasoning effort slider + independent Fast switch), and single-click
// permission selection. A nil state panics. To switch owners, wrap
// Picker in ui.DynamicOn keyed by the active *State.
func Picker(state *State, o Options) ui.Element {
	if state == nil {
		panic("modelpicker: Picker requires a non-nil *State")
	}
	return mountExecution(state, o, true, 0)
}

type triggerModel struct {
	ID, Label, ShortLabel string
	Icon                  *ui.SVG
}

func executionTrigger(eb *execBinding) {
	c := eb.ctx
	state := eb.state
	if !eb.hasModels && !eb.hasPerms && !eb.hasProviders {
		ui.Box().Hidden(true)
		return
	}
	tokens := eb.gate.Tokens
	open := state.open
	hot := ui.NewSignal(false).OwnedWrite()
	var trigger ui.Element
	type triggerSelection struct {
		model      triggerModel
		effort     Level
		speed      SpeedMode
		permission Permission
	}
	active := readers.MemoFunc(func() Model {
		model, _ := findExecutionModel(eb.models.Get(), eb.modelID())
		return model
	}, nil)
	source := readers.Memo(func() string {
		model := active.Get()
		models := eb.models.Get()
		if executionModelView(&model).AmbiguousSource(len(models), modelViewAt(models)) {
			return executionModelSourceBadge(nil, &model, eb.providers(), true)
		}
		return ""
	})
	selection := readers.MemoFunc(func() triggerSelection {
		model := active.Get()
		effort, _ := findExecutionEffort(model.SupportedEfforts, eb.effort())
		speed := resolveExecutionSpeed(c, model, eb.speed(), eb.fast(), eb.fastLabel())
		perm, _ := findExecutionPermission(eb.permissions(), eb.permissionID())
		// Keep the rendered fields independent of mutable host catalogs.
		return triggerSelection{
			model:  triggerModel{ID: model.ID, Label: model.Label, ShortLabel: model.ShortLabel, Icon: model.Icon},
			effort: effort, speed: speed, permission: perm,
		}
	}, func(a, b triggerSelection) bool { return a == b })
	label := func() string {
		v := selection.Get()
		activeSpeed := v.speed
		boosted := activeSpeed.Speed != SpeedStandard

		speedLabel := ""
		if boosted {
			speedLabel = activeSpeed.Label
			if speedLabel == "" {
				speedLabel = executionSpeedLabel(c, activeSpeed.Speed, eb.fastLabel())
			}
		}
		if tip := buildExecutionTooltip(v.model, source.Get(), v.effort, speedLabel, v.permission); tip != "" {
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
				v := selection.Get()
				activeModel, hasModel := v.model, v.model.ID != ""
				activeEffort, hasEffort := v.effort, v.effort.ID != ""
				activePerm, hasPerm := v.permission, v.permission.ID != ""
				activeSpeed := v.speed
				boosted := activeSpeed.Speed != SpeedStandard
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
							ui.Text("·").Key("dot").Style(paintutil.MutedCaption(tokens), s.SingleLine(true)).AccessHidden(true)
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
						if activeSpeed.Speed == SpeedUltrafast {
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
			v := selection.Get()
			if v.effort.Ultra {
				edge = tok.Accent.Purple.Border
			} else if v.speed.Speed == SpeedUltrafast {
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
	available := composerface.WatchPickerAnchor(trigger, open, func() { state.Dismiss() })
	eb.anchorAvailable = available
	renderExecutionPopover(trigger, eb)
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

	var pickerEscape mount.EscapePress
	pickerEscape.Bind(trigger)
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
		renderPanelContent(eb, narrow.Get, &pickerEscape)
	})
}

func buildExecutionTooltip(
	model triggerModel,
	source string,
	effort Level,
	speedLabel string,
	perm Permission,
) string {
	parts := make([]string, 0, 5)
	if model.ID != "" {
		parts = append(parts, model.Label)
		if source != "" {
			parts = append(parts, source)
		}
	}
	if effort.ID != "" {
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
	if perm.ID != "" {
		name := perm.Label
		if name == "" {
			name = perm.ShortLabel
		}
		if name != "" {
			parts = append(parts, name)
		}
	}
	return strings.Join(parts, " · ")
}

package composer

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	execPopoverWideWidth   float32 = 520
	execPopoverLeftWidth   float32 = 212
	execPopoverNarrowBreak float32 = 556
	execModelListMaxHeight float32 = 236
	execModelListNarrowMax float32 = 148
	execTriggerHeight      float32 = 28
)

var (
	execFastBlue     = ui.RGB(2, 133, 255)   // #0285ff
	execUltraViolet  = ui.RGB(152, 89, 239)  // #9859ef
	execUltraTextLgt = ui.RGB(135, 86, 232)  // #8756e8
	execUltraTextDrk = ui.RGB(189, 164, 255) // #bda4ff
)

// ExecutionPermissionTone tunes subtle semantic tinting for a permission
// posture in the collapsed trigger capsule and panel description.
type ExecutionPermissionTone int

const (
	PermissionToneDefault ExecutionPermissionTone = iota
	PermissionToneMuted
	PermissionToneWarning
	PermissionToneDanger
)

// ExecutionModel describes one selectable session model inside ExecutionPicker.
// SupportedEfforts lists the valid reasoning levels for this model in ascending
// order; leave empty for models that manage reasoning automatically.
type ExecutionModel struct {
	ID               string
	Label            string
	ShortLabel       string
	Provider         string
	Meta             string
	Icon             *ui.SVG
	Shortcut         string
	SupportedEfforts []slider.ReasoningLevel
	DefaultEffort    string
	SupportsFast     bool
	Disabled         bool
}

// ExecutionPermission describes one session execution permission posture
// (for example read-only, ask before edits, or full access).
type ExecutionPermission struct {
	ID          string
	Label       string
	ShortLabel  string
	Description string
	Icon        *ui.SVG
	Tone        ExecutionPermissionTone
	Disabled    bool
}

// ExecutionState holds caller-owned transient UI state for ExecutionPicker.
// Retain one zero-ready value per picker instance and call Close when
// discarding a host view.
type ExecutionState struct {
	Open  bool
	Query string

	wasOpen        bool
	highlightID    string
	lastQuery      string
	suppressSubmit bool
	trigger        ui.Handle
	searchInput    ui.Handle
}

// Close resets transient popover open state, search query, and highlight.
func (s *ExecutionState) Close() {
	if s == nil {
		return
	}
	s.Open = false
	s.wasOpen = false
	s.Query = ""
	s.lastQuery = ""
	s.highlightID = ""
	s.suppressSubmit = false
}

// ExecutionOptions configures ExecutionPicker and ExecutionPanel: a unified
// session selector combining searchable Model selection, a 24-DIP capsule
// ReasoningSlider, an independent Fast mode toggle, and a single-click
// Permission posture selector.
type ExecutionOptions struct {
	Models        []ExecutionModel
	ModelID       string
	OnModelChange func(id string)

	Effort         string
	OnEffortChange func(id string)

	Fast         bool
	FastLabel    string
	OnFastChange func(fast bool)

	Permissions        []ExecutionPermission
	PermissionID       string
	OnPermissionChange func(id string)

	SearchPlaceholder       string
	ShowPermissionInTrigger bool
	CompactTrigger          bool
	Disabled                bool
	ReduceMotion            bool
	Placement               surface.PopoverPlacement
	Appearance              *theme.Appearance
}

// ExecutionPicker renders a calm 28-DIP session execution trigger capsule
// paired with an upward unified control panel combining searchable model
// selection, the 24-DIP reasoning effort slider, independent Fast acceleration,
// and single-click permission selection. Key the picker before calling.
func ExecutionPicker(c *ui.Context, state *ExecutionState, o ExecutionOptions) ui.Element {
	if state == nil {
		panic("mila: ExecutionPicker requires a non-nil *ExecutionState")
	}
	if len(o.Models) == 0 && len(o.Permissions) == 0 {
		return ui.Element{}
	}
	if o.Disabled && state.Open {
		state.Close()
	}
	if !state.Open && state.wasOpen {
		state.Query = ""
		state.lastQuery = ""
		state.highlightID = ""
		state.suppressSubmit = false
	}

	t := c.Theme()
	dark := t.Dark
	activeModel, hasModel := findExecutionModel(o.Models, o.ModelID)
	activeEffort, hasEffort := findExecutionEffort(activeModel.SupportedEfforts, o.Effort)
	activePerm, hasPerm := findExecutionPermission(o.Permissions, o.PermissionID)
	fastActive := o.Fast && activeModel.SupportsFast
	isUltra := hasEffort && activeEffort.Ultra

	fastLabel := o.FastLabel
	if fastLabel == "" {
		fastLabel = i18n.Text(c, "composerExecFast", nil)
	}
	tooltip := buildExecutionTooltip(activeModel, hasModel, activeEffort, hasEffort, fastActive, fastLabel, activePerm, hasPerm)
	accLabel := tooltip
	if accLabel == "" {
		accLabel = i18n.Text(c, "composerExecLabel", nil)
	}

	c.Key("execution-picker-anchor")
	trigger := ui.ButtonBase(c).
		Height(execTriggerHeight).
		Padding(0, 9).
		Gap(5).
		Radius(execTriggerHeight / 2).
		AlignItems(ui.Center).
		Shrink(0).
		Disabled(o.Disabled).
		Label(accLabel).
		HasPopup(ui.PopupDialog).
		Expanded(state.Open)
	if !state.Open && tooltip != "" {
		trigger.Tooltip(tooltip)
	}
	trigger.Bind(&state.trigger)

	bg := t.Surface.Alpha(0.55)
	borderColor := t.Border.Alpha(0.55)
	if state.Open && !o.Disabled {
		bg = t.SurfaceHover
		borderColor = t.Accent.Alpha(0.55)
		if isUltra {
			borderColor = execUltraViolet.Alpha(0.65)
		}
	} else if !o.Disabled {
		trigger.Cursor(ui.CursorPointer)
		if trigger.Pressed() {
			bg = t.SurfacePressed
		} else if trigger.Hovered() || trigger.Focused() {
			bg = t.SurfaceHover
			borderColor = t.Border
		}
	} else {
		trigger.Opacity(0.5)
	}
	trigger.Background(bg).Border(1, borderColor)

	toggleOpen := func() {
		if o.Disabled {
			return
		}
		state.Open = !state.Open
		if state.Open {
			state.Query = ""
			state.lastQuery = ""
			state.highlightID = o.ModelID
			state.suppressSubmit = false
		}
		c.Invalidate()
	}
	if !o.Disabled {
		trigger.OnClick(toggleOpen)
		if !state.Open && (trigger.Shortcut(0, ui.KeyUp) || trigger.Shortcut(0, ui.KeyDown)) {
			toggleOpen()
		}
	}

	trigger.Children(func() {
		// Brand icon.
		if hasModel && activeModel.Icon != nil {
			c.Key("brand")
			iconColor := t.Text.Alpha(0.85)
			if o.Disabled {
				iconColor = t.TextMuted
			}
			ui.Icon(c, activeModel.Icon).Size(14, 14).TextColor(iconColor).Shrink(0).AccessHidden(true)
		} else if !hasModel && hasPerm && activePerm.Icon != nil {
			c.Key("perm-only-icon")
			ui.Icon(c, activePerm.Icon).Size(13, 13).TextColor(executionPermToneColor(c, activePerm.Tone)).Shrink(0).AccessHidden(true)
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
		labelColor := t.Text
		if o.Disabled {
			labelColor = t.TextMuted
		}
		ui.Text(c, modelText).FontSize(12.5).FontWeight(500).TextColor(labelColor).SingleLine().MaxWidth(132).AccessHidden(true)

		// Active effort tag (quiet, or soft violet on Ultra).
		if hasEffort && !o.CompactTrigger {
			effortText := activeEffort.ShortLabel
			if effortText == "" {
				effortText = activeEffort.Label
			}
			if effortText != "" {
				c.Key("dot")
				ui.Text(c, "·").FontSize(12).TextColor(t.TextMuted.Alpha(0.6)).SingleLine().AccessHidden(true)
				c.Key("effort-label")
				effortColor := t.TextMuted
				effortWeight := 400
				if isUltra && !o.Disabled {
					effortWeight = 500
					if dark {
						effortColor = execUltraTextDrk
					} else {
						effortColor = execUltraTextLgt
					}
				}
				ui.Text(c, effortText).FontSize(12).FontWeight(effortWeight).TextColor(effortColor).SingleLine().AccessHidden(true)
			}
		}

		// Fast lightning indicator (electric blue normal, violet on Ultra).
		if fastActive && !o.Disabled {
			c.Key("fast-bolt")
			boltColor := execFastBlue
			if isUltra {
				boltColor = execUltraViolet
			}
			ui.Icon(c, icons.Zap()).Size(12, 12).TextColor(boltColor).Shrink(0).AccessHidden(true)
		}

		// Permission cue: subtle shield when elevated, or short text when requested.
		if hasModel && hasPerm && (o.ShowPermissionInTrigger || activePerm.Tone == PermissionToneWarning || activePerm.Tone == PermissionToneDanger) {
			c.Key("perm-cue")
			permColor := executionPermToneColor(c, activePerm.Tone)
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
					ui.Text(c, pt).FontSize(11.5).TextColor(permColor).SingleLine().AccessHidden(true)
				}
			})
		}

		c.Key("chevron")
		chev := icons.ChevronDown()
		if state.Open {
			chev = icons.ChevronUp()
		}
		ui.Icon(c, chev).Size(12, 12).TextColor(t.TextMuted).Shrink(0).AccessHidden(true)
	})

	placement := o.Placement
	if placement == 0 {
		placement = surface.PopoverAboveEnd
	}
	winW, _ := c.Size()
	narrow := winW > 0 && winW < execPopoverNarrowBreak
	popW := execPopoverWideWidth
	if narrow {
		popW = min(352, max(284, winW-24))
	}

	c.Key("execution-picker-popover")
	surface.PopoverWith(c, trigger, &state.Open, surface.PopoverOptions{
		Placement:  placement,
		Width:      popW,
		MaxHeight:  440,
		NoPadding:  true,
		Appearance: o.Appearance,
	}, func() {
		renderExecutionPanelContent(c, state, o, narrow, true)
	})

	state.wasOpen = state.Open
	return trigger
}

// ExecutionPanel renders the unified Session Execution control panel directly
// inline inside an elevated card surface. Use this when embedding the model,
// reasoning slider, Fast toggle, and permission selector inside a settings
// pane, drawer, or standalone preview stage without a trigger popover.
func ExecutionPanel(c *ui.Context, state *ExecutionState, o ExecutionOptions, width float32) ui.Element {
	if state == nil {
		panic("mila: ExecutionPanel requires a non-nil *ExecutionState")
	}
	narrow := width > 0 && width < execPopoverWideWidth
	panelW := width
	if panelW <= 0 {
		panelW = execPopoverWideWidth
	}
	t := c.Theme()
	c.Key("execution-panel-card")
	card := ui.Column(c).
		Width(panelW).
		MaxWidthPercent(100).
		Radius(theme.RadiusPanel).
		Background(t.Background).
		Border(1, t.Border).
		Clip()
	card.Children(func() {
		renderExecutionPanelContent(c, state, o, narrow, false)
	})
	return card
}

func renderExecutionPanelContent(c *ui.Context, state *ExecutionState, o ExecutionOptions, narrow, inPopover bool) {
	t := c.Theme()
	filtered := filterExecutionModels(o.Models, state.Query)

	if state.Query != state.lastQuery {
		state.lastQuery = state.Query
		state.highlightID = firstEnabledExecutionModelID(filtered, o.ModelID)
	} else if !containsEnabledExecutionModel(filtered, state.highlightID) {
		state.highlightID = firstEnabledExecutionModelID(filtered, o.ModelID)
	}

	closeAndReturn := func() {
		if !inPopover {
			return
		}
		state.Open = false
		state.Query = ""
		state.lastQuery = ""
		state.highlightID = ""
		state.suppressSubmit = false
		state.trigger.Focus(c)
		c.Invalidate()
	}

	selectModel := func(id string) {
		if o.Disabled || id == "" {
			return
		}
		state.highlightID = id
		if o.OnModelChange != nil {
			o.OnModelChange(id)
		}
		c.Invalidate()
	}

	moveHighlight := func(delta int) {
		if len(filtered) == 0 {
			return
		}
		cur := -1
		for i, m := range filtered {
			if m.ID == state.highlightID {
				cur = i
				break
			}
		}
		n := len(filtered)
		for step := 1; step <= n; step++ {
			idx := (cur + delta*step + n*n) % n
			if !filtered[idx].Disabled {
				state.highlightID = filtered[idx].ID
				c.Invalidate()
				return
			}
		}
	}

	c.Key("exec-root")
	var container ui.Element
	if narrow || len(o.Models) == 0 {
		container = ui.Column(c).FillWidth().MinWidth(0)
	} else {
		container = ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Stretch)
	}
	if inPopover && container.Shortcut(0, ui.KeyEscape) {
		closeAndReturn()
	}

	container.Children(func() {
		if len(o.Models) > 0 {
			c.Key("exec-model-rail")
			railBg := t.Surface.Alpha(0.55)
			if t.Dark {
				railBg = ui.RGBA(255, 255, 255, 0.025)
			}
			rail := ui.Column(c).MinWidth(0).Background(railBg)
			if narrow {
				rail.FillWidth()
			} else {
				rail.Width(execPopoverLeftWidth).Shrink(0)
			}
			rail.Children(func() {
				renderExecutionModelSearch(c, state, o, moveHighlight, selectModel, closeAndReturn, inPopover)
				ui.Box(c).FillWidth().Height(1).Background(t.Border.Alpha(0.5)).AccessHidden(true)
				renderExecutionModelList(c, state, o, filtered, selectModel, narrow)
			})

			c.Key("exec-pane-divider")
			if narrow {
				ui.Box(c).FillWidth().Height(1).Background(t.Border.Alpha(0.55)).AccessHidden(true)
			} else {
				ui.Box(c).Width(1).Shrink(0).Background(t.Border.Alpha(0.55)).AccessHidden(true)
			}
		}

		c.Key("exec-control-stage")
		stage := ui.Column(c).MinWidth(0).Padding(16).Gap(14)
		if narrow || len(o.Models) == 0 {
			stage.FillWidth()
		} else {
			stage.Grow(1)
		}
		stage.Children(func() {
			renderExecutionControlStage(c, o)
		})
	})
}

func renderExecutionModelSearch(
	c *ui.Context,
	state *ExecutionState,
	o ExecutionOptions,
	moveHighlight func(int),
	selectModel func(string),
	closeAndReturn func(),
	inPopover bool,
) {
	t := c.Theme()
	placeholder := o.SearchPlaceholder
	if placeholder == "" {
		placeholder = i18n.Text(c, "composerModelSearch", nil)
	}
	c.Key("exec-search-row")
	ui.Row(c).FillWidth().Height(38).Padding(0, 10).Gap(6).AlignItems(ui.Center).Children(func() {
		ui.Icon(c, icons.Search()).Size(14, 14).TextColor(t.TextMuted).Shrink(0).AccessHidden(true)
		c.Key("exec-search-input")
		inp := ui.TextInputBase(c, &state.Query).
			Bind(&state.searchInput).
			Grow(1).MinWidth(0).Height(28).
			Placeholder(placeholder).
			FontSize(12.5).
			TextColor(t.Text).
			Padding(0).
			FocusRing(false).
			Disabled(o.Disabled).
			Label(placeholder)
		if inPopover && !o.Disabled {
			inp.AutoFocus()
		}
		composing := inp.Composing()
		inp.OnTextKey(func(k ui.TextKey) bool {
			if composing && k.Key == ui.KeyEnter {
				state.suppressSubmit = true
			}
			return false
		})
		if !composing && !o.Disabled {
			if inp.Shortcut(0, ui.KeyDown) {
				moveHighlight(1)
			} else if inp.Shortcut(0, ui.KeyUp) {
				moveHighlight(-1)
			} else if inp.Shortcut(0, ui.KeyEscape) {
				if state.Query != "" {
					state.Query = ""
					c.Invalidate()
				} else if inPopover {
					closeAndReturn()
				}
			}
		}
		suppress := state.suppressSubmit
		state.suppressSubmit = false
		if inp.Submitted() && !suppress && !composing && !o.Disabled {
			if state.highlightID != "" {
				selectModel(state.highlightID)
			}
		}
		if state.Query != "" && !o.Disabled {
			c.Key("exec-search-clear")
			clr := ui.ButtonBase(c).Size(20, 20).Radius(10).
				AlignItems(ui.Center).Justify(ui.Center).
				Cursor(ui.CursorPointer).TabStop(false).KeepFocus().
				Label(i18n.Text(c, "selectClear", nil))
			if clr.Hovered() {
				clr.Background(t.SurfaceHover)
			}
			clr.OnClick(func() {
				state.Query = ""
				state.searchInput.Focus(c)
				c.Invalidate()
			})
			clr.Children(func() {
				ui.Icon(c, icons.X()).Size(11, 11).TextColor(t.TextMuted).AccessHidden(true)
			})
		}
	})
}

func renderExecutionModelList(
	c *ui.Context,
	state *ExecutionState,
	o ExecutionOptions,
	filtered []ExecutionModel,
	selectModel func(string),
	narrow bool,
) {
	t := c.Theme()
	maxH := execModelListMaxHeight
	if narrow {
		maxH = execModelListNarrowMax
	}
	c.Key("exec-model-scroll")
	ui.Scroll(c).FillWidth().MaxHeight(maxH).MinHeight(0).Padding(6).Gap(2).
		Role(ui.RoleListBox).Label(i18n.Text(c, "composerModelLabel", nil)).Children(func() {
		if len(filtered) == 0 {
			c.Key("exec-model-empty")
			ui.Row(c).FillWidth().Padding(16).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				ui.Text(c, i18n.Text(c, "composerExecModelEmpty", nil)).
					FontSize(12).TextColor(t.TextMuted).SingleLine()
			})
			return
		}
		for _, m := range filtered {
			model := m
			selected := model.ID == o.ModelID
			highlighted := model.ID == state.highlightID && !selected
			disabled := o.Disabled || model.Disabled

			c.Key(model.ID)
			row := ui.ButtonBase(c).
				FillWidth().MinWidth(0).
				Padding(7, 8).
				Gap(8).
				Radius(7).
				AlignItems(ui.Center).
				Justify(ui.Start).
				Disabled(disabled).
				Role(ui.RoleOption).
				Selected(selected).
				Label(model.Label)

			switch {
			case selected:
				row.Background(t.Accent.Alpha(0.11))
			case highlighted:
				row.Background(t.SurfaceHover)
			case !disabled && row.Pressed():
				row.Background(t.SurfacePressed)
			case !disabled && row.Hovered():
				row.Background(t.SurfaceHover)
			}
			if disabled {
				row.Opacity(0.55)
			} else {
				row.Cursor(ui.CursorPointer)
				row.OnClick(func() { selectModel(model.ID) })
			}

			row.Children(func() {
				if model.Icon != nil {
					c.Key("icon")
					icColor := t.Text.Alpha(0.82)
					if disabled {
						icColor = t.TextMuted.Alpha(0.55)
					} else if selected {
						icColor = t.Text
					}
					ui.Icon(c, model.Icon).Size(15, 15).TextColor(icColor).Shrink(0).AccessHidden(true)
				}
				c.Key("text")
				ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
					weight := 500
					if selected {
						weight = 600
					}
					txtColor := t.Text
					if disabled {
						txtColor = t.TextMuted
					}
					ui.Text(c, model.Label).FontSize(12.5).FontWeight(weight).TextColor(txtColor).SingleLine().AccessHidden(true)
					sub := executionModelSubtitle(model)
					if sub != "" {
						ui.Text(c, sub).FontSize(11).TextColor(t.TextMuted).SingleLine().AccessHidden(true)
					}
				})
				if selected {
					c.Key("check")
					ui.Icon(c, icons.Check()).Size(14, 14).TextColor(t.Accent).Shrink(0).AccessHidden(true)
				} else if model.Shortcut != "" {
					c.Key("shortcut")
					ui.Text(c, model.Shortcut).FontSize(10.5).TextColor(t.TextMuted.Alpha(0.75)).SingleLine().Shrink(0).AccessHidden(true)
				}
			})
		}
	})
}

func renderExecutionControlStage(c *ui.Context, o ExecutionOptions) {
	t := c.Theme()
	dark := t.Dark
	activeModel, hasModel := findExecutionModel(o.Models, o.ModelID)
	activeEffort, hasEffort := findExecutionEffort(activeModel.SupportedEfforts, o.Effort)
	isUltra := hasEffort && activeEffort.Ultra
	catalogHasFast := o.OnFastChange != nil || anyExecutionModelSupportsFast(o.Models)

	// 1. Active model identity header with live effort readout.
	if hasModel {
		c.Key("exec-stage-header")
		ui.Column(c).FillWidth().MinWidth(0).Gap(3).Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				ui.Row(c).MinWidth(0).Grow(1).AlignItems(ui.Center).Gap(7).Children(func() {
					if activeModel.Icon != nil {
						ui.Icon(c, activeModel.Icon).Size(17, 17).TextColor(t.Text).Shrink(0).AccessHidden(true)
					}
					ui.Text(c, activeModel.Label).FontSize(14.5).FontWeight(600).TextColor(t.Text).SingleLine()
				})
				if hasEffort {
					effortName := activeEffort.Label
					if effortName == "" {
						effortName = activeEffort.ShortLabel
					}
					pillBg := execFastBlue.Alpha(0.12)
					pillFg := execFastBlue
					if isUltra {
						pillBg = execUltraViolet.Alpha(0.16)
						if dark {
							pillFg = execUltraTextDrk
						} else {
							pillFg = execUltraTextLgt
						}
					}
					c.Key("exec-effort-badge")
					ui.Box(c).Padding(2, 8).Radius(10).Background(pillBg).Shrink(0).Children(func() {
						ui.Text(c, effortName).FontSize(11.5).FontWeight(600).TextColor(pillFg).SingleLine()
					})
				}
			})
			sub := executionModelSubtitle(activeModel)
			if sub != "" {
				ui.Text(c, sub).FontSize(11.5).TextColor(t.TextMuted).SingleLine()
			}
		})
	}

	// 2. Hero Reasoning Power Slider + independent Fast lightning switch.
	if hasModel {
		c.Key("exec-reasoning-section")
		ui.Column(c).FillWidth().MinWidth(0).Gap(8).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				ui.Text(c, i18n.Text(c, "composerEffortLabel", nil)).
					FontSize(12).FontWeight(500).TextColor(t.TextMuted).SingleLine()

				if catalogHasFast {
					renderExecutionFastToggle(c, o, activeModel.SupportsFast, isUltra)
				}
			})

			if len(activeModel.SupportedEfforts) > 0 {
				effortVal := o.Effort
				c.Key("exec-reasoning-slider")
				slider.ReasoningSlider(c, &effortVal, activeModel.SupportedEfforts, slider.ReasoningSliderOptions{
					Label:        i18n.Text(c, "composerEffortLabel", nil),
					Fast:         o.Fast && activeModel.SupportsFast,
					Disabled:     o.Disabled,
					ReduceMotion: o.ReduceMotion,
					OnChange: func(id string) {
						if o.OnEffortChange != nil {
							o.OnEffortChange(id)
						}
					},
				})

				// Fixed-height calm note line (Ultra warning / Fast status / keyboard hint).
				noteText := i18n.Text(c, "composerExecEffortHint", nil)
				noteColor := t.TextMuted.Alpha(0.85)
				if isUltra && activeEffort.Warning != "" {
					noteText = activeEffort.Warning
					if dark {
						noteColor = execUltraTextDrk
					} else {
						noteColor = execUltraTextLgt
					}
				} else if o.Fast && activeModel.SupportsFast {
					noteText = i18n.Text(c, "composerExecFastOnHint", nil)
					noteColor = execFastBlue
				}
				c.Key("exec-reasoning-note")
				ui.Box(c).FillWidth().MinHeight(16).Children(func() {
					ui.Text(c, noteText).FontSize(11).TextColor(noteColor).SingleLine()
				})
			} else {
				c.Key("exec-reasoning-unsupported")
				ui.Row(c).FillWidth().Height(58).Padding(0, 12).Gap(8).Radius(10).
					AlignItems(ui.Center).Justify(ui.Center).
					Background(t.Surface).Border(1, t.Border.Alpha(0.45)).
					Children(func() {
						ui.Icon(c, icons.Sparkles()).Size(14, 14).TextColor(t.TextMuted).Shrink(0).AccessHidden(true)
						ui.Text(c, i18n.Text(c, "composerExecEffortUnsupported", nil)).
							FontSize(12).TextColor(t.TextMuted).SingleLine()
					})
			}
		})
	}

	// 3. Permission Posture (single-click segmented bar — zero nested popovers).
	if len(o.Permissions) > 0 {
		if hasModel {
			c.Key("exec-perm-divider")
			ui.Box(c).FillWidth().Height(1).Background(t.Border.Alpha(0.5)).AccessHidden(true)
		}
		activePerm, hasPerm := findExecutionPermission(o.Permissions, o.PermissionID)
		c.Key("exec-perm-section")
		ui.Column(c).FillWidth().MinWidth(0).Gap(7).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				ui.Text(c, i18n.Text(c, "composerPermissionLabel", nil)).
					FontSize(12).FontWeight(500).TextColor(t.TextMuted).SingleLine()
				if hasPerm && activePerm.Description != "" {
					descColor := executionPermToneColor(c, activePerm.Tone)
					if activePerm.Tone == PermissionToneDefault {
						descColor = t.TextMuted
					}
					ui.Text(c, activePerm.Description).FontSize(11).TextColor(descColor).SingleLine()
				}
			})

			permID := o.PermissionID
			segOpts := make([]segmented.SegmentOption, 0, len(o.Permissions))
			for _, p := range o.Permissions {
				lbl := p.ShortLabel
				if lbl == "" {
					lbl = p.Label
				}
				segOpts = append(segOpts, segmented.SegmentOption{
					ID:          p.ID,
					Label:       lbl,
					Description: p.Description,
					Icon:        p.Icon,
					Disabled:    p.Disabled,
				})
			}
			c.Key("exec-perm-segmented")
			segmented.Segmented(c, &permID, segOpts, segmented.SegmentedOptions{
				Label:        i18n.Text(c, "composerPermissionLabel", nil),
				Size:         button.Small,
				Block:        len(segOpts) <= 4,
				Disabled:     o.Disabled,
				ReduceMotion: o.ReduceMotion,
				OnChange: func(id string) {
					if o.OnPermissionChange != nil {
						o.OnPermissionChange(id)
					}
				},
			})
		})
	}
}

func renderExecutionFastToggle(c *ui.Context, o ExecutionOptions, supported, isUltra bool) {
	t := c.Theme()
	fastLabel := o.FastLabel
	if fastLabel == "" {
		fastLabel = i18n.Text(c, "composerExecFast", nil)
	}
	disabled := o.Disabled || !supported
	fastVal := o.Fast && supported

	accent := execFastBlue
	if isUltra {
		accent = execUltraViolet
	}
	bg := t.Surface
	border := t.Border.Alpha(0.65)
	fg := t.TextMuted
	if fastVal && !disabled {
		bg = accent.Alpha(0.14)
		border = accent.Alpha(0.45)
		fg = accent
		if isUltra && t.Dark {
			fg = execUltraTextDrk
		}
	}

	tip := fastLabel
	if !supported {
		tip = i18n.Text(c, "composerExecFastUnsupported", nil)
	}

	c.Key("exec-fast-toggle")
	btn := ui.SwitchBase(c, &fastVal).
		Row().
		Height(24).
		Padding(0, 8).
		Gap(4).
		Radius(12).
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
			btn.Background(t.SurfaceHover)
			fg = t.Text
		}
		btn.OnChange(func() {
			if o.OnFastChange != nil {
				o.OnFastChange(fastVal)
			}
		})
	}
	btn.Children(func() {
		ui.Icon(c, icons.Zap()).Size(12, 12).TextColor(fg).Shrink(0).AccessHidden(true)
		weight := 500
		if fastVal {
			weight = 600
		}
		ui.Text(c, fastLabel).FontSize(11.5).FontWeight(weight).TextColor(fg).SingleLine().AccessHidden(true)
	})
}

func findExecutionModel(models []ExecutionModel, id string) (ExecutionModel, bool) {
	for _, m := range models {
		if m.ID == id && id != "" {
			return m, true
		}
	}
	return ExecutionModel{}, false
}

func findExecutionEffort(levels []slider.ReasoningLevel, id string) (slider.ReasoningLevel, bool) {
	for _, l := range levels {
		if l.ID == id && id != "" {
			return l, true
		}
	}
	return slider.ReasoningLevel{}, false
}

func findExecutionPermission(perms []ExecutionPermission, id string) (ExecutionPermission, bool) {
	for _, p := range perms {
		if p.ID == id && id != "" {
			return p, true
		}
	}
	return ExecutionPermission{}, false
}

func anyExecutionModelSupportsFast(models []ExecutionModel) bool {
	for _, m := range models {
		if m.SupportsFast {
			return true
		}
	}
	return false
}

func filterExecutionModels(models []ExecutionModel, query string) []ExecutionModel {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return models
	}
	out := make([]ExecutionModel, 0, len(models))
	for _, m := range models {
		hay := strings.ToLower(m.Label + " " + m.ShortLabel + " " + m.Provider + " " + m.Meta + " " + m.ID)
		if strings.Contains(hay, q) {
			out = append(out, m)
		}
	}
	return out
}

func firstEnabledExecutionModelID(models []ExecutionModel, preferred string) string {
	for _, m := range models {
		if !m.Disabled && m.ID == preferred {
			return m.ID
		}
	}
	for _, m := range models {
		if !m.Disabled {
			return m.ID
		}
	}
	return ""
}

func containsEnabledExecutionModel(models []ExecutionModel, id string) bool {
	if id == "" {
		return false
	}
	for _, m := range models {
		if !m.Disabled && m.ID == id {
			return true
		}
	}
	return false
}

func executionModelSubtitle(m ExecutionModel) string {
	switch {
	case m.Provider != "" && m.Meta != "":
		return m.Provider + " · " + m.Meta
	case m.Provider != "":
		return m.Provider
	default:
		return m.Meta
	}
}

func executionPermToneColor(c *ui.Context, tone ExecutionPermissionTone) ui.Color {
	t := c.Theme()
	switch tone {
	case PermissionToneWarning:
		return t.Warning
	case PermissionToneDanger:
		return t.Danger
	case PermissionToneMuted:
		return t.TextMuted
	default:
		return t.Text.Alpha(0.8)
	}
}

func buildExecutionTooltip(
	model ExecutionModel, hasModel bool,
	effort slider.ReasoningLevel, hasEffort bool,
	fastActive bool, fastLabel string,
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
	if fastActive && fastLabel != "" {
		parts = append(parts, fastLabel)
	}
	if hasPerm {
		parts = append(parts, perm.Label)
	}
	return strings.Join(parts, " · ")
}

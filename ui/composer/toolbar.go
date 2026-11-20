package composer

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	sendModeIDQueue     = "queue"
	sendModeIDSteer     = "steer"
	sendModeIDInterrupt = "interrupt"

	toolbarControlHeight float32 = 28
	recorderExpandedW    float32 = 220
)

func buildToolbar(
	c *ui.Context,
	state *State,
	files *dropzone.State,
	o Options,
	status Status,
	mode SendMode,
	draftEmpty bool,
	preparing bool,
	palette composerPalette,
	narrow bool,
	reduced bool,
	submit func(),
) {
	gap := float32(6)
	if narrow {
		gap = 4
	}
	selectors := hasToolbarSelectors(o.Toolbar)
	planPinned := hasPinnedPlanAction(state, o.Toolbar.Actions)
	selectorDisabled := o.Disabled || o.ReadOnly

	renderSelectors := func(inNarrowRow bool) {
		permMaxW, modelMaxW, effortMaxW := float32(150), float32(210), float32(124)
		if inNarrowRow {
			permMaxW, modelMaxW, effortMaxW = 140, 180, 112
		}
		renderToolbarSelector(
			c,
			"permission-selector",
			o.Toolbar.Permissions,
			&state.permQuery,
			i18n.Text(c, "composerPermissionLabel", nil),
			"",
			permMaxW,
			selectorDisabled,
			o.Appearance,
		)
		renderToolbarSelector(
			c,
			"model-selector",
			o.Toolbar.Model,
			&state.modelQuery,
			i18n.Text(c, "composerModelLabel", nil),
			i18n.Text(c, "composerModelSearch", nil),
			modelMaxW,
			selectorDisabled,
			o.Appearance,
		)
		renderToolbarSelector(
			c,
			"effort-selector",
			o.Toolbar.Effort,
			&state.effortQuery,
			i18n.Text(c, "composerEffortLabel", nil),
			"",
			effortMaxW,
			selectorDisabled,
			o.Appearance,
		)
	}

	if narrow && selectors {
		c.Key("toolbar-selectors")
		ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Gap(4).Children(func() {
			renderSelectors(true)
		})
	}

	c.Key("toolbar")
	row := ui.Row(c).FillWidth().MinWidth(0).MinHeight(toolbarControlHeight).AlignItems(ui.Center).Gap(gap)
	toolbarRect := row.Bounds()
	row.Children(func() {
		c.Key("leading-group")
		leading := ui.Row(c).MinWidth(0).Shrink(1).AlignItems(ui.Center).Gap(gap)
		if o.Toolbar.CompactDraftDock {
			leading.Grow(1)
		}
		leading.Children(func() {
			renderPlusMenu(c, state, o, palette, reduced)
			renderPinnedActions(c, state, o, palette, narrow, reduced)
			if o.LeadingToolbar != nil {
				c.Key("leading-slot")
				o.LeadingToolbar(c)
			}
			if !narrow && selectors {
				renderSelectors(false)
			}
			if state.PlanMode && !planPinned {
				renderPlanModePill(c, state, o, palette, narrow, reduced)
			}
			if o.Toolbar.CompactDraftDock {
				renderCompactToolbarDock(c, state, files, o, palette)
			}
		})

		if !o.Toolbar.CompactDraftDock {
			ui.Spacer(c).MinWidth(4)
		}

		c.Key("trailing-group")
		ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(gap).Children(func() {
			if o.TrailingToolbar != nil {
				c.Key("trailing-slot")
				o.TrailingToolbar(c)
			}
			if o.Toolbar.CompactDraftDock {
				renderContextCapacity(c, o)
			}
			if hasToolbarExecution(o.Toolbar) {
				execOpts := o.Toolbar.Execution
				execOpts.Disabled = o.Disabled || o.ReadOnly || execOpts.Disabled
				execOpts.ReduceMotion = reduced || execOpts.ReduceMotion
				if narrow {
					execOpts.CompactTrigger = true
				}
				if execOpts.Appearance == nil {
					execOpts.Appearance = o.Appearance
				}
				c.Key("execution-picker")
				ExecutionPicker(c, &state.execState, execOpts)
			} else {
				state.execState.Close()
			}
			if !o.Toolbar.CompactDraftDock {
				renderContextCapacity(c, o)
			}
			if showSendModeSelector(o.SendModeVisibility, status) {
				renderSendModeMenu(c, state, o, mode, narrow, reduced)
			}
			if o.Voice.Enabled {
				renderVoiceRecorder(c, o, toolbarRect, gap, reduced)
			}
			renderSendButton(c, o, status, mode, draftEmpty, preparing, o.Orchestration.Enabled && state.HasActiveCheckout(), reduced, submit)
		})
	})
}

func renderPlanModePill(c *ui.Context, state *State, o Options, palette composerPalette, narrow, reduced bool) {
	c.Key("plan-mode")
	tip := i18n.Text(c, "composerPlanModeTooltip", nil)
	activeLabel := i18n.Text(c, "composerPlanModeActive", nil)
	b := ui.ButtonBase(c).Height(toolbarControlHeight).Shrink(0).Radius(toolbarControlHeight / 2).
		AlignItems(ui.Center).Justify(ui.Center).Gap(5).
		Label(activeLabel).Tooltip(tip).Disabled(o.Disabled || o.ReadOnly)
	if narrow {
		b.Width(toolbarControlHeight).Padding(0)
	} else {
		b.Padding(0, 10, 0, 8)
	}
	bg := palette.planFill
	if !b.IsDisabled() {
		if b.Pressed() {
			bg = palette.planPress
		} else if b.Hovered() {
			bg = palette.planHover
		}
	}
	b.Background(bg).Border(1, palette.planBorder).TextColor(palette.planText)
	b.Children(func() {
		ui.Icon(c, icons.Compass()).Size(theme.IconSmall, theme.IconSmall).TextColor(palette.planText).Shrink(0).AccessHidden(true)
		if !narrow {
			ui.Text(c, i18n.Text(c, "composerPlanMode", nil)).FontSize(theme.FontCaption).FontWeight(500).
				TextColor(palette.planText).SingleLine().Shrink(0)
		}
	})
	if !o.Disabled && !o.ReadOnly {
		b.OnClick(func() {
			state.PlanMode = !state.PlanMode
			if o.OnPlanModeChange != nil {
				o.OnPlanModeChange(state.PlanMode)
			}
		})
	}
	_ = reduced
}

func showSendModeSelector(vis SendModeVisibility, status Status) bool {
	switch vis {
	case SendModeAlways:
		return true
	case SendModeHidden:
		return false
	default:
		return status == StatusStreaming
	}
}

func renderSendModeMenu(c *ui.Context, state *State, o Options, mode SendMode, narrow, reduced bool) {
	if o.Disabled || o.ReadOnly {
		state.sendMenuOpen = false
	}
	queueSel := mode == SendModeQueue
	steerSel := mode == SendModeSteer
	interruptSel := mode == SendModeInterrupt
	groups := []menu.MenuGroup{{
		ID: "send-modes",
		Items: []menu.MenuEntry{
			{
				ID:          sendModeIDQueue,
				Label:       sendModeLabel(c, SendModeQueue),
				Description: i18n.Text(c, "composerSendModeQueueDesc", nil),
				Icon:        sendModeIcon(SendModeQueue),
				Selected:    &queueSel,
			},
			{
				ID:          sendModeIDSteer,
				Label:       sendModeLabel(c, SendModeSteer),
				Description: i18n.Text(c, "composerSendModeSteerDesc", nil),
				Icon:        sendModeIcon(SendModeSteer),
				Selected:    &steerSel,
			},
			{
				ID:          sendModeIDInterrupt,
				Label:       sendModeLabel(c, SendModeInterrupt),
				Description: i18n.Text(c, "composerSendModeInterruptDesc", nil),
				Icon:        sendModeIcon(SendModeInterrupt),
				Selected:    &interruptSel,
			},
		},
	}}

	activeLabel := sendModeLabel(c, mode)
	c.Key("send-mode")
	trigger := menu.DropdownMenu(c, &state.sendMenuOpen, groups, menu.MenuOptions{
		Label:      activeLabel,
		Placement:  menu.MenuAboveEnd,
		Width:      256,
		Appearance: o.Appearance,
		Trigger: button.ButtonOptions{
			Icon: sendModeIcon(mode),
			Style: button.ButtonStyle{
				Variant:      button.Quiet,
				Size:         button.Small,
				IconOnly:     narrow,
				Disabled:     o.Disabled || o.ReadOnly,
				ReduceMotion: reduced,
			},
		},
		OnAction: func(id string) {
			next, ok := parseSendModeID(id)
			if !ok {
				return
			}
			changed := state.SendMode != next
			state.SendMode = next
			if changed && o.OnSendModeChange != nil {
				o.OnSendModeChange(next)
			}
		},
	})
	trigger.FontSize(theme.FontCaption)
	if !trigger.IsDisabled() && !trigger.Hovered() && !trigger.Pressed() && !state.sendMenuOpen {
		trigger.TextColor(c.Theme().TextMuted)
	}
	if !narrow {
		trigger.Tooltip(i18n.Text(c, "composerSendModeLabel", nil) + ": " + activeLabel)
	}
}

func renderVoiceRecorder(c *ui.Context, o Options, toolbarRect ui.Rect, gap float32, reduced bool) {
	// Bound the sliding capsule to the toolbar lane left of SendButton so
	// expansion never shifts or covers the send/stop control.
	var slideBounds ui.Rect
	if toolbarRect.W > 0 {
		availW := max(toolbarControlHeight*2, toolbarRect.W-toolbarControlHeight-gap)
		slideBounds = ui.Rect{
			X: toolbarRect.X,
			Y: toolbarRect.Y,
			W: availW,
			H: toolbarRect.H,
		}
	}
	c.Key("voice-recorder")
	recorder.Recorder(c, recorder.RecorderOptions{
		Phase:        o.Voice.Phase,
		Appearance:   recorder.Quiet,
		Size:         recorder.SizeSmall,
		Expansion:    recorder.SlideAuto,
		Elapsed:      o.Voice.Elapsed,
		Samples:      o.Voice.Samples,
		Width:        recorderExpandedW,
		SlideBounds:  slideBounds,
		Disabled:     o.Disabled || o.ReadOnly,
		ReduceMotion: reduced,
		OnStart:      o.Voice.OnStart,
		OnConfirm:    o.Voice.OnConfirm,
		OnCancel:     o.Voice.OnCancel,
	})
}

func renderSendButton(c *ui.Context, o Options, status Status, mode SendMode, draftEmpty, preparing, checkoutActive, reduced bool, submit func()) {
	sendStatus := button.SendIdle
	var labels button.SendButtonLabels
	switch {
	case checkoutActive:
		sendStatus = button.SendIdle
		labels.Send = i18n.Text(c, "composerOrchCommitBtn", nil)
	case status == StatusSubmitting:
		sendStatus = button.SendSubmitting
	case status == StatusStreaming && draftEmpty && !preparing:
		sendStatus = button.SendStreaming
	default:
		sendStatus = button.SendIdle
		if preparing {
			labels.Send = i18n.Text(c, "composerAttachmentPreparing", nil)
		} else if status == StatusStreaming && !draftEmpty {
			labels.Send = sendActionLabel(c, mode)
		}
	}
	var onSend, onStop func()
	if checkoutActive {
		if !o.Disabled && !o.ReadOnly {
			onSend = submit
		}
	} else if sendStatus == button.SendIdle && !preparing && !o.Disabled && !o.ReadOnly && !draftEmpty && status != StatusSubmitting && o.OnSubmit != nil {
		onSend = submit
	}
	if sendStatus == button.SendStreaming && !o.Disabled && o.OnStop != nil {
		onStop = o.OnStop
	}
	empty := draftEmpty && !preparing && !checkoutActive
	c.Key("send-action")
	button.SendButton(c, button.SendButtonOptions{
		Status:       sendStatus,
		Empty:        empty,
		Disabled:     o.Disabled || (!checkoutActive && preparing && sendStatus != button.SendStreaming) || (o.ReadOnly && sendStatus != button.SendStreaming),
		ReduceMotion: reduced,
		Size:         button.Small,
		Shape:        button.SendRound,
		Labels:       labels,
		OnSend:       onSend,
		OnStop:       onStop,
	})
}

func sendModeLabel(c *ui.Context, mode SendMode) string {
	switch normalizeSendMode(mode) {
	case SendModeSteer:
		return i18n.Text(c, "composerSendModeSteer", nil)
	case SendModeInterrupt:
		return i18n.Text(c, "composerSendModeInterrupt", nil)
	default:
		return i18n.Text(c, "composerSendModeQueue", nil)
	}
}

func sendActionLabel(c *ui.Context, mode SendMode) string {
	switch normalizeSendMode(mode) {
	case SendModeSteer:
		return i18n.Text(c, "composerSendSteerAction", nil)
	case SendModeInterrupt:
		return i18n.Text(c, "composerSendInterruptAction", nil)
	default:
		return i18n.Text(c, "composerSendQueueAction", nil)
	}
}

func sendModeIcon(mode SendMode) *ui.SVG {
	switch normalizeSendMode(mode) {
	case SendModeSteer:
		return icons.CornerDownRight()
	case SendModeInterrupt:
		return icons.Zap()
	default:
		return icons.ListPlus()
	}
}

func parseSendModeID(id string) (SendMode, bool) {
	switch id {
	case sendModeIDQueue:
		return SendModeQueue, true
	case sendModeIDSteer:
		return SendModeSteer, true
	case sendModeIDInterrupt:
		return SendModeInterrupt, true
	default:
		return SendModeQueue, false
	}
}

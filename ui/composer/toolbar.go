package composer

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	sendModeIDQueue     = "queue"
	sendModeIDSteer     = "steer"
	sendModeIDInterrupt = "interrupt"

	toolbarControlHeight float32 = 28
	recorderExpandedW    float32 = 220
)

// ContextOptions configures the compact 28-DIP context-capacity ring in the
// trailing inner toolbar. When State is nil, the ring is omitted. Compaction
// shares meter.ContextWindow's host-owned compaction lifecycle contract.
type ContextOptions struct {
	State           *meter.ContextCapacityState
	Read            func(meter.ContextRead)
	Compaction      meter.ContextCompaction
	OnCompact       func()
	CompactDisabled bool
	Compacting      bool
	Buffer          *meter.ContextAmount
	ReserveLabel    string
	ReduceMotion    bool
}

// ToolbarOptions configures the leading action menu and pinned actions,
// context capacity ring, and session execution picker.
type ToolbarOptions struct {
	Actions        []ToolbarAction
	OnAction       func(id string)
	OnPinnedChange func(pinned []string)
	Execution      ExecutionOptions
	Context        ContextOptions
}

func hasToolbarExecution(o ToolbarOptions) bool {
	return len(o.Execution.Models) > 0 || len(o.Execution.Permissions) > 0
}

func buildToolbar(
	c *ui.Context,
	state *State,
	files *dropzone.State,
	viewer *imageviewer.State,
	armedRefIdx int,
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
	planPinned := hasPinnedPlanAction(state, o.Toolbar.Actions)

	c.Key("toolbar")
	row := ui.Row(c).FillWidth().MinWidth(0).MinHeight(toolbarControlHeight).AlignItems(ui.Center).Gap(gap)
	toolbarRect := row.Bounds()
	row.Children(func() {
		c.Key("leading-group")
		leading := ui.Row(c).MinWidth(0).Grow(1).Shrink(1).AlignItems(ui.Center).Gap(gap)
		leading.Children(func() {
			renderPlusMenu(c, state, o, palette, reduced)
			renderPinnedActions(c, state, o, palette, narrow, reduced)
			if o.LeadingToolbar != nil {
				c.Key("leading-slot")
				o.LeadingToolbar(c)
			}
			if state.PlanMode && !planPinned {
				renderPlanModePill(c, state, o, palette, narrow, reduced)
			}
			renderCompactToolbarDock(c, state, files, viewer, o, palette, armedRefIdx, preparing, reduced)
		})

		c.Key("trailing-group")
		ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(gap).Children(func() {
			if o.TrailingToolbar != nil {
				c.Key("trailing-slot")
				o.TrailingToolbar(c)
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
			renderContextCapacity(c, o)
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

func renderContextCapacity(c *ui.Context, o Options) {
	if o.Toolbar.Context.State == nil {
		return
	}
	if o.Disabled {
		o.Toolbar.Context.State.Close()
	}
	c.Key("context-capacity-wrap")
	ui.Row(c).Shrink(0).AlignItems(ui.Center).Disabled(o.Disabled).Children(func() {
		meter.ContextCapacityWith(c, o.Toolbar.Context.State, meter.ContextCapacityOptions{
			Read:            o.Toolbar.Context.Read,
			Compaction:      o.Toolbar.Context.Compaction,
			OnCompact:       o.Toolbar.Context.OnCompact,
			CompactDisabled: o.Toolbar.Context.CompactDisabled,
			Compacting:      o.Toolbar.Context.Compacting,
			Buffer:          o.Toolbar.Context.Buffer,
			ReserveLabel:    o.Toolbar.Context.ReserveLabel,
			ReduceMotion:    o.Toolbar.Context.ReduceMotion,
			Compact:         true,
			Placement:       surface.PopoverAboveEnd,
			Appearance:      o.Appearance,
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
	oledControl(c.Theme(), b, true, false)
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
	oledControl(c.Theme(), trigger, false, state.sendMenuOpen)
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

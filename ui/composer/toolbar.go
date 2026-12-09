package composer

import (
	"time"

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
	tok theme.Tokens,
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
	row.Children(func() {
		c.Key("leading-group")
		leading := ui.Row(c).MinWidth(0).Grow(1).Shrink(1).AlignItems(ui.Center).Gap(gap)
		leading.Children(func() {
			renderPlusMenu(c, state, o, tok, palette, reduced)
			renderPinnedActions(c, state, o, tok, palette, narrow)
			if o.LeadingToolbar != nil {
				c.Key("leading-slot")
				o.LeadingToolbar()
			}
			if state.PlanMode && !planPinned {
				renderPlanModePill(c, state, o, tok, palette, narrow)
			}
			renderCompactToolbarDock(c, state, files, viewer, o, tok, palette, armedRefIdx, preparing, reduced)
		})

		c.Key("trailing-group")
		ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(gap).Children(func() {
			if o.TrailingToolbar != nil {
				c.Key("trailing-slot")
				o.TrailingToolbar()
			}
			if hasToolbarExecution(o.Toolbar) {
				execOpts := o.Toolbar.Execution
				execOpts.Disabled = o.Disabled || o.ReadOnly || execOpts.Disabled
				execOpts.ReduceMotion = reduced || execOpts.ReduceMotion
				if narrow {
					execOpts.CompactTrigger = true
				}
				c.Key(state.key("execution"))
				ExecutionPicker(c, &state.execState, execOpts)
			} else {
				state.execState.Close()
			}
			renderContextCapacity(c, state, o, reduced)
			if !o.Disabled && status == StatusStreaming && draftEmpty && o.EscapeStop == EscapeStopDouble {
				if now := c.Now(); state.EscapeStopArmed(now) {
					remaining := escapeStopDoubleWindow - now.Sub(state.lastEscapeStopAt)
					if remaining < time.Millisecond {
						remaining = time.Millisecond
					}
					c.After(remaining)
					c.Key("escape-stop-armed-hint")
					ui.Text(c, i18n.Text(c, "composerEscapeStopArmedHint", nil)).
						Role(ui.RoleStatus).FontSize(tok.Typography.Caption).
						TextColor(tok.Accent.Amber.Text).SingleLine()
				}
			}
			if showSendModeSelector(o.SendModeVisibility, status) {
				renderSendModeMenu(c, state, o, tok, mode, narrow, reduced)
			}
			if o.Voice.Enabled {
				renderVoiceButton(c.Key(state.key("voice-recorder")), o, reduced)
			}
			renderSendButton(c.Key(state.key("send")), o, status, mode, draftEmpty, preparing, state.HasActiveCheckout(), reduced, submit)
		})
	})
}

func renderContextCapacity(c *ui.Context, state *State, o Options, reduced bool) {
	if o.Toolbar.Context.State == nil {
		return
	}
	if o.Disabled {
		o.Toolbar.Context.State.Close()
	}
	c.Key(state.key("context-capacity-wrap"))
	ui.Row(c).Shrink(0).AlignItems(ui.Center).Disabled(o.Disabled).Children(func() {
		meter.ContextCapacityWith(c, o.Toolbar.Context.State, meter.ContextCapacityOptions{
			Read:            o.Toolbar.Context.Read,
			Compaction:      o.Toolbar.Context.Compaction,
			OnCompact:       o.Toolbar.Context.OnCompact,
			CompactDisabled: o.Toolbar.Context.CompactDisabled,
			Compacting:      o.Toolbar.Context.Compacting,
			Buffer:          o.Toolbar.Context.Buffer,
			ReserveLabel:    o.Toolbar.Context.ReserveLabel,
			ReduceMotion:    reduced || o.Toolbar.Context.ReduceMotion,
			Compact:         true,
			Placement:       surface.PlacementAboveEnd,
		})
	})
}

func renderPlanModePill(c *ui.Context, state *State, o Options, tok theme.Tokens, palette composerPalette, narrow bool) {
	c.Key(state.key("plan"))
	tip := i18n.Text(c, "composerPlanModeTooltip", nil)
	activeLabel := i18n.Text(c, "composerPlanModeActive", nil)
	b := button.Button(c, i18n.Text(c, "composerPlanMode", nil), button.Options{
		Style: button.Style{
			Size:         button.Small,
			Variant:      button.Quiet,
			Pill:         true,
			IconOnly:     narrow,
			Disabled:     o.Disabled || o.ReadOnly,
			ReduceMotion: o.ReduceMotion,
		},
		Icon: icons.Compass(),
	}).Label(activeLabel).Tooltip(tip).FontSize(tok.Typography.Caption)
	if b.IsDisabled() {
		return
	}
	bg := palette.plan.Surface
	if b.Pressed() {
		bg = palette.plan.SurfacePressed
	} else if b.Hovered() {
		bg = palette.plan.SurfaceHover
	}
	b.Background(bg).Border(1, palette.plan.Border).TextColor(palette.plan.Text)
	oledToneControl(tok, b, palette.plan)
	b.OnClick(func() {
		state.PlanMode = !state.PlanMode
		if o.OnPlanModeChange != nil {
			o.OnPlanModeChange(state.PlanMode)
		}
	})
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

func renderSendModeMenu(c *ui.Context, state *State, o Options, tok theme.Tokens, mode SendMode, narrow, reduced bool) {
	if o.Disabled || o.ReadOnly {
		state.sendMenuOpen = false
	}
	queueSel := mode == SendModeQueue
	steerSel := mode == SendModeSteer
	interruptSel := mode == SendModeInterrupt
	groups := []menu.MenuGroup{{
		ID: "send-modes",
		Items: []menu.Entry{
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
	c.Key(state.key("send-mode"))
	trigger := menu.DropdownMenu(c, &state.sendMenuOpen, groups, menu.Options{
		Label:     activeLabel,
		Placement: menu.MenuAboveEnd,
		Width:     256,

		Trigger: button.Options{
			Icon: sendModeIcon(mode),
			Style: button.Style{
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
	oledControl(tok, trigger, false, state.sendMenuOpen)
	trigger.FontSize(tok.Typography.Caption)
	if !trigger.IsDisabled() && !trigger.Hovered() && !trigger.Pressed() && !state.sendMenuOpen {
		trigger.TextColor(tok.Text.Muted)
	}
	if !narrow {
		trigger.Tooltip(i18n.Text(c, "composerSendModeLabel", nil) + ": " + activeLabel)
	}
}

func renderVoiceButton(c *ui.Context, o Options, reduced bool) {
	recorder.Recorder(c, recorder.Options{
		Expansion:    recorder.InPlace,
		Size:         recorder.SizeSmall,
		Appearance:   recorder.Quiet,
		Phase:        o.Voice.Phase,
		Elapsed:      o.Voice.Elapsed,
		Samples:      o.Voice.Samples,
		Disabled:     o.Disabled || o.ReadOnly,
		ReduceMotion: reduced,
		OnStart:      o.Voice.OnStart,
		OnConfirm:    o.Voice.OnConfirm,
		OnCancel:     o.Voice.OnCancel,
	})
}

func submitShortcutHint(shortcut SubmitShortcut) string {
	if shortcut == SubmitEnter {
		return "Enter"
	}
	return "Ctrl+Enter"
}

func checkoutCommitLabel(c *ui.Context, shortcut SubmitShortcut, short bool) string {
	if short {
		return i18n.Text(c, "composerOrchCommitShortBtn", nil)
	}
	if shortcut == SubmitEnter {
		return i18n.Text(c, "composerOrchCommitBtn", nil)
	}
	return i18n.Text(c, "composerOrchCommitModBtn", nil)
}

func renderSendButton(c *ui.Context, o Options, status Status, mode SendMode, draftEmpty, preparing, checkoutActive, reduced bool, submit func()) {
	if checkoutActive {
		commitLabel := checkoutCommitLabel(c, o.SubmitShortcut, false)
		disabled := o.Disabled || o.ReadOnly || preparing
		b := button.IconButton(c, commitLabel, icons.Check(), button.Style{
			Variant:      button.Primary,
			Size:         button.Small,
			IconOnly:     true,
			Disabled:     disabled,
			ReduceMotion: reduced,
		}).Size(toolbarControlHeight, toolbarControlHeight).Radius(theme.RadiusPill).
			Tooltip(commitLabel)
		if !disabled && submit != nil {
			b.OnClick(submit)
		}
		return
	}

	canSubmitEmpty := o.AllowEmptySubmit && status != StatusStreaming
	sendStatus := button.SendIdle
	var labels button.SendButtonLabels
	switch {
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
	if sendStatus == button.SendIdle && !preparing && !o.Disabled && !o.ReadOnly && (!draftEmpty || canSubmitEmpty) && status != StatusSubmitting && o.OnSubmit != nil {
		onSend = submit
	}
	if sendStatus == button.SendStreaming && !o.Disabled && o.OnStop != nil {
		onStop = o.OnStop
	}
	empty := draftEmpty && !canSubmitEmpty && !preparing
	// The wrapper always exists so the button keeps one identity while the
	// queued-send cue comes and goes with the draft.
	var btn ui.Element
	ui.Box(c).Shrink(0).Children(func() {
		c.Key("send")
		btn = button.SendButton(c, button.SendButtonOptions{
			Status:       sendStatus,
			Empty:        empty,
			Disabled:     o.Disabled || (preparing && sendStatus != button.SendStreaming) || (o.ReadOnly && sendStatus != button.SendStreaming),
			ReduceMotion: reduced,
			Size:         button.Small,
			Shape:        button.SendRound,
			Labels:       labels,
			OnSend:       onSend,
			OnStop:       onStop,
		})
		if status == StatusStreaming && onSend != nil {
			renderQueuedSendCue(c, mode)
		}
	})
	if sendStatus == button.SendIdle && !preparing {
		baseLabel := labels.Send
		if baseLabel == "" {
			baseLabel = i18n.Text(c, "sendButtonSend", nil)
		}
		btn.Tooltip(i18n.Text(c, "composerSendTooltipShortcut", map[string]any{
			"label":    baseLabel,
			"shortcut": submitShortcutHint(o.SubmitShortcut),
		}))
	}
}

// renderQueuedSendCue marks the send arrow with the active send mode's glyph
// while a run streams, so a non-empty draft reads as queued, steering or
// interrupting rather than as a fresh send.
func renderQueuedSendCue(c *ui.Context, mode SendMode) {
	tok := theme.TokensOf(c)
	const size = 14
	ui.Box(c).Absolute().End(-3).Bottom(-3).Size(size, size).Radius(theme.RadiusPill).
		Background(tok.Surface.Raised).Border(theme.BorderWidthBase, tok.Border.Subtle).
		AlignItems(ui.Center).Justify(ui.Center).AccessHidden(true).IgnoreInput(true).
		Children(func() {
			ui.Icon(c, sendModeIcon(mode)).Size(9, 9).TextColor(tok.Text.Secondary)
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

package composer

import (
	"fmt"
	"math"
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
	"github.com/mira-lake/mila-ui/ui/spinner"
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
				renderVoiceButton(c, state, o, reduced)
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

func renderVoiceButton(c *ui.Context, state *State, o Options, reduced bool) {
	phase := o.Voice.Phase
	if phase > recorder.Processing {
		phase = recorder.Idle
	}
	t := c.Theme()
	black := theme.ModeOf(t) == theme.AppearanceBlack
	disabled := o.Disabled || o.ReadOnly

	label := i18n.Text(c, "recorderStart", nil)
	tip := label
	var onClick func()
	switch phase {
	case recorder.Idle:
		if !disabled {
			onClick = o.Voice.OnStart
		}
	case recorder.Recording:
		label = i18n.Text(c, "recorderConfirm", nil)
		seconds := int64(max(0, o.Voice.Elapsed) / time.Second)
		reading := fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
		tip = i18n.Text(c, "composerVoiceCancelHint", map[string]any{
			"label":   label,
			"elapsed": reading,
		})
		if !disabled {
			onClick = o.Voice.OnConfirm
		}
	case recorder.Processing:
		label = i18n.Text(c, "recorderBusy", nil)
		tip = label
	}

	c.Key("voice-recorder")
	btnDisabled := disabled || phase == recorder.Processing || onClick == nil
	b := button.StyleButton(c, ui.ButtonBase(c), button.ButtonStyle{
		Variant:      button.Quiet,
		Size:         button.Small,
		IconOnly:     true,
		Disabled:     btnDisabled,
		ReduceMotion: reduced,
	}).Size(toolbarControlHeight, toolbarControlHeight).Radius(toolbarControlHeight / 2).
		Padding(0).Center().Label(label).Description(label).Tooltip(tip).
		Busy(phase == recorder.Processing).DimDisabled(phase != recorder.Processing || disabled)

	if phase == recorder.Recording {
		seconds := int64(max(0, o.Voice.Elapsed) / time.Second)
		b.Value(fmt.Sprintf("%d:%02d", seconds/60, seconds%60))
	}
	if (phase == recorder.Recording || phase == recorder.Processing) && !disabled && o.Voice.OnCancel != nil {
		popupOpen := state != nil && (state.completionOpen || state.plusMenuOpen || state.sendMenuOpen || state.execState.Open || state.orchMoreOpen || state.dockScopeOpen)
		if o.Toolbar.Context.State != nil && o.Toolbar.Context.State.Open() {
			popupOpen = true
		}
		if b.Shortcut(0, ui.KeyEscape) || (!c.FocusTakesText() && !popupOpen && c.Shortcut(0, ui.KeyEscape) && !c.ShortcutRepeated()) {
			o.Voice.OnCancel()
		}
	}

	switch phase {
	case recorder.Recording:
		if black {
			b.Background(t.Background).Border(1, t.Danger).TextColor(t.Danger).FocusRing(false)
			if b.FocusVisible() {
				b.BorderColor(ui.Transparent).InsetShadow(0, 0, 0, oledFocusWidth(t), t.Focus)
			}
		} else {
			face := t.Danger
			if t.Dark {
				// Use a deeper saturated crimson in dark mode so white Check keeps crisp >= 5:1 contrast.
				face = ui.RGB(217, 45, 58)
			}
			if !b.IsDisabled() {
				if b.Pressed() {
					face = face.Mix(ui.RGB(0, 0, 0), .18)
				} else if b.Hovered() {
					face = face.Mix(ui.RGB(0, 0, 0), .09)
				}
			}
			b.Background(face).Border(1, ui.Transparent).TextColor(ui.RGB(255, 255, 255))
		}
		if !reduced && !c.WindowHidden() && c.WindowActive() && !black {
			b.Draw(func(p *ui.Painter, r ui.Rect) {
				// Confined inner breathing halo inside the 28-DIP circle; never shifts or overlaps siblings.
				phaseRad := float64(p.Now().UnixMilli()%1400) / 1400.0 * 2 * math.Pi
				pulse := float32(0.5 - 0.5*math.Cos(phaseRad))
				ring := ui.Rect{X: r.X + 1.5, Y: r.Y + 1.5, W: r.W - 3, H: r.H - 3}
				p.Stroke(ring, ui.RGBA(255, 255, 255, 0.34*pulse), ring.H/2, 1.5)
				p.AnimationFrameRate(30)
			})
		}
	case recorder.Processing:
		if black {
			b.Background(t.Background).Border(1, t.Border).TextColor(t.TextMuted)
		} else {
			b.Background(t.SurfaceHover).Border(1, t.Border.Alpha(.65)).TextColor(t.TextMuted)
		}
	default:
		oledControl(t, b, false, false)
	}

	if onClick != nil {
		b.OnClick(onClick)
	}

	b.Children(func() {
		switch phase {
		case recorder.Recording:
			glyphCol := ui.RGB(255, 255, 255)
			if black {
				glyphCol = t.Danger
			}
			ui.Icon(c, icons.Check()).Size(14, 14).TextColor(glyphCol).AccessHidden(true)
		case recorder.Processing:
			spinner.Spinner(c, spinner.Options{Size: spinner.Small, ReduceMotion: reduced}).AccessHidden(true)
		default:
			icCol := t.TextMuted
			if !b.IsDisabled() && (b.Hovered() || b.Pressed() || b.Focused()) {
				icCol = t.Text
			}
			ui.Icon(c, icons.Mic()).Size(14, 14).TextColor(icCol).AccessHidden(true)
		}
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
		c.Key("send-action")
		b := button.IconButton(c, commitLabel, icons.Check(), button.ButtonStyle{
			Variant:      button.Primary,
			Size:         button.Small,
			IconOnly:     true,
			Disabled:     disabled,
			ReduceMotion: reduced,
		}).Size(toolbarControlHeight, toolbarControlHeight).Radius(toolbarControlHeight / 2).
			Tooltip(commitLabel)
		if !disabled && submit != nil {
			b.OnClick(submit)
		}
		return
	}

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
	if sendStatus == button.SendIdle && !preparing && !o.Disabled && !o.ReadOnly && !draftEmpty && status != StatusSubmitting && o.OnSubmit != nil {
		onSend = submit
	}
	if sendStatus == button.SendStreaming && !o.Disabled && o.OnStop != nil {
		onStop = o.OnStop
	}
	empty := draftEmpty && !preparing
	c.Key("send-action")
	btn := button.SendButton(c, button.SendButtonOptions{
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

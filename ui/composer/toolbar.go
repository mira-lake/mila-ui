package composer

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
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

func popupFlag(field *bool) *ui.Signal[bool] {
	open := ui.NewSignal(*field)
	ui.Watch(open.Get, func(v, _ bool) { *field = v })
	return open
}

func toolbar(active *ui.Signal[*composerBinding], opts *ui.Memo[*Options]) {
	view := func() *composerFrame { return active.Get().frame.Get() }
	gap := func() float32 {
		if view().narrow {
			return 4
		}
		return 6
	}
	type tools struct {
		owner                           *composerBinding
		cfg                             *Options
		tok                             *theme.Tokens
		narrow, disabled, reduced, plan bool
		mode                            SendMode
		pins                            string
	}
	key := ui.NewMemoFunc(func() *tools {
		f := view()
		b := active.Get()
		st := b.state
		value := tools{b, f.config, f.tok, f.narrow, f.o.Disabled, f.reduced, f.plan, st.SendMode, strings.Join(st.PinnedActions, "\x00")}
		return &value
	}, func(a, b *tools) bool { return *a == *b }).Get
	// Keep the open menu and model search mounted as the palette changes.
	type controls struct {
		owner                     *composerBinding
		cfg                       *Options
		narrow, disabled, reduced bool
	}
	controlKey := ui.NewMemoFunc(func() *controls {
		f := view()
		value := controls{active.Get(), f.config, f.narrow, f.o.Disabled, f.reduced}
		return &value
	}, func(a, b *controls) bool { return *a == *b }).Get
	ui.Row().Key("toolbar").Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(toolbarControlHeight), s.Align(s.Center), s.Gap(gap)).Children(func() {
		ui.Row().Key("leading-group").Style(s.MinWidth(0), s.Grow(1), s.Shrink(1), s.Align(s.Center), s.Gap(gap)).Children(func() {
			ui.DynamicOn(controlKey, func(k *controls) {
				f := k.owner.frame.Peek()
				renderPlusMenu(f.state, f.o, k.reduced)
			})
			ui.DynamicOn(key, func(k *tools) {
				f := k.owner.frame.Peek()
				o := f.o
				st := f.state
				renderPinnedActions(st, o, *k.tok, f.palette, k.narrow)
			})
			ui.DynamicOn(opts.Get, func(o *Options) {
				if o.LeadingToolbar != nil {
					o.LeadingToolbar()
				}
			})
			ui.DynamicOn(key, func(k *tools) {
				f := k.owner.frame.Peek()
				o := f.o
				st := f.state
				if f.plan && !hasPinnedPlanAction(st, o.Toolbar.Actions) {
					renderPlanModePill(st, o, *k.tok, f.palette, k.narrow)
				}
			})
			ui.DynamicOn(active.Get, func(b *composerBinding) { b.dock() })
		})
		ui.Row().Key("trailing-group").Style(s.NoShrink(true), s.Align(s.Center), s.Gap(gap)).Children(func() {
			ui.DynamicOn(opts.Get, func(o *Options) {
				if o.TrailingToolbar != nil {
					o.TrailingToolbar()
				}
			})
			ui.DynamicOn(active.Get, func(b *composerBinding) {
				st := b.state
				ui.Show(func() bool { return hasToolbarExecution(view().o.Toolbar) }, func() {
					ExecutionPicker(&st.tray.execState, ExecutionOptions{OptionsFunc: func() ExecutionOptions {
						k := controlKey()
						o := *k.cfg
						e := o.Toolbar.Execution
						e.Disabled = e.Disabled || k.disabled || o.ReadOnly
						e.ReduceMotion = e.ReduceMotion || k.reduced
						e.CompactTrigger = e.CompactTrigger || k.narrow
						return e
					}})
				})
				ui.DynamicOn(key, func(k *tools) { renderContextCapacity(st, b.frame.Peek().o, k.reduced) })
				ui.Dynamic(func() {
					f := view()
					c := ui.Current()
					if !f.o.Disabled && f.o.Status == StatusStreaming && f.empty && f.o.EscapeStop == EscapeStopDouble && st.EscapeStopArmed(c.Now()) {
						left := max(time.Millisecond, escapeStopDoubleWindow+time.Nanosecond-c.Now().Sub(st.tray.lastEscapeStopAt))
						ui.OnCleanup(c.After(left, func() { st.tray.lastEscapeStopAt = time.Time{}; st.Refresh() }))
						ui.Text(i18n.Text("composerEscapeStopArmedHint", nil)).Role(ui.RoleStatus).Style(s.FontSize(f.tok.Typography.Caption), s.TextColor(f.tok.Accent.Amber.Text), s.SingleLine(true))
					}
				})
				ui.DynamicOn(key, func(k *tools) {
					o := b.frame.Peek().o
					if showSendModeSelector(o.SendModeVisibility, o.Status) {
						renderSendModeMenu(st, o, *k.tok, k.mode, k.narrow, k.reduced)
					}
				})
				ui.Show(func() bool { return view().o.Voice.Enabled }, func() { renderVoiceButton(view) })
				ui.Show(func() bool { return view().checkout }, func() {
					ui.Dynamic(func() {
						f := view()
						label := checkoutCommitLabel(f.o.SubmitShortcut, false)
						button.IconButton(label, icons.Check(), button.Style{Variant: button.Primary, Size: button.Small, IconOnly: true, Disabled: f.o.Disabled || f.o.ReadOnly || f.preparing, ReduceMotion: f.reduced}).
							Style(s.Width(toolbarControlHeight), s.Height(toolbarControlHeight), s.Radius(theme.RadiusPill)).
							Tooltip(label).
							OnClick(func() { b.submit(st.Text, nil) })
					})
				}, b.send)
			})
		})
	})
}

func renderContextCapacity(state *State, o Options, reduced bool) {
	if o.Toolbar.Context.State == nil {
		return
	}
	ui.Row().Key(state.key("context-capacity-wrap")).Style(s.NoShrink(true), s.Align(s.Center)).Disabled(o.Disabled).Children(func() {
		meter.ContextCapacityWith(o.Toolbar.Context.State, meter.ContextCapacityOptions{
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

func renderPlanModePill(state *State, o Options, tok theme.Tokens, palette composerPalette, narrow bool) {
	tip := i18n.Text("composerPlanModeTooltip", nil)
	activeLabel := i18n.Text("composerPlanModeActive", nil)
	b := button.Button(i18n.Text("composerPlanMode", nil), button.Options{
		Style: button.Style{
			Size:         button.Small,
			Variant:      button.Quiet,
			Pill:         true,
			IconOnly:     narrow,
			Disabled:     o.Disabled || o.ReadOnly,
			ReduceMotion: o.ReduceMotion,
		},
		Icon: icons.Compass(),
	}).Label(activeLabel).Tooltip(tip).Style(s.FontSize(tok.Typography.Caption))
	if o.Disabled || o.ReadOnly {
		return
	}
	bg := palette.plan.Surface
	b.Style(s.Hover(s.Background(palette.plan.SurfaceHover)), s.Pressed(s.Background(palette.plan.SurfacePressed)))
	b.Style(s.Background(bg)).Style(s.BorderWidth(1), s.BorderColor(palette.plan.Border)).Style(s.TextColor(palette.plan.Text))
	oledToneControl(tok, b, palette.plan)
	b.OnClick(func() {
		state.PlanMode = !state.PlanMode
		state.Refresh()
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

func renderSendModeMenu(state *State, o Options, tok theme.Tokens, mode SendMode, narrow, reduced bool) {
	if o.Disabled || o.ReadOnly {
		state.tray.sendMenuOpen = false
	}
	queueSel := mode == SendModeQueue
	steerSel := mode == SendModeSteer
	interruptSel := mode == SendModeInterrupt
	groups := []menu.MenuGroup{{
		ID: "send-modes",
		Items: []menu.Entry{
			{
				ID:          sendModeIDQueue,
				Label:       sendModeLabel(SendModeQueue),
				Description: i18n.Text("composerSendModeQueueDesc", nil),
				Icon:        sendModeIcon(SendModeQueue),
				Selected:    ui.NewSignal(queueSel),
			},
			{
				ID:          sendModeIDSteer,
				Label:       sendModeLabel(SendModeSteer),
				Description: i18n.Text("composerSendModeSteerDesc", nil),
				Icon:        sendModeIcon(SendModeSteer),
				Selected:    ui.NewSignal(steerSel),
			},
			{
				ID:          sendModeIDInterrupt,
				Label:       sendModeLabel(SendModeInterrupt),
				Description: i18n.Text("composerSendModeInterruptDesc", nil),
				Icon:        sendModeIcon(SendModeInterrupt),
				Selected:    ui.NewSignal(interruptSel),
			},
		},
	}}

	activeLabel := sendModeLabel(mode)

	trigger := menu.DropdownMenu(popupFlag(&state.tray.sendMenuOpen), groups, menu.Options{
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
			state.Refresh()
			if changed && o.OnSendModeChange != nil {
				o.OnSendModeChange(next)
			}
		},
	})
	oledControl(tok, trigger, false, state.tray.sendMenuOpen)
	trigger.Style(s.FontSize(tok.Typography.Caption))
	if !state.tray.sendMenuOpen {
		trigger.Style(s.TextColor(tok.Text.Muted))
	}
	if !narrow {
		trigger.Tooltip(i18n.Text("composerSendModeLabel", nil) + ": " + activeLabel)
	}
}

func renderVoiceButton(view func() *composerFrame) {
	recorder.Recorder(func() recorder.Options {
		f := view()
		o := f.o
		reduced := f.reduced
		return recorder.Options{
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
		}
	})
}

func submitShortcutHint(shortcut SubmitShortcut) string {
	if shortcut == SubmitEnter {
		return "Enter"
	}
	return "Ctrl+Enter"
}

func checkoutCommitLabel(shortcut SubmitShortcut, short bool) string {
	if short {
		return i18n.Text("composerOrchCommitShortBtn", nil)
	}
	if shortcut == SubmitEnter {
		return i18n.Text("composerOrchCommitBtn", nil)
	}
	return i18n.Text("composerOrchCommitModBtn", nil)
}

type sendFace struct {
	status                  button.SendStatus
	empty, disabled, queued bool
	mode                    SendMode
	labels                  button.SendButtonLabels
}

func (b *composerBinding) send() {
	c := ui.Current()
	face := ui.NewMemoFunc(func() *sendFace {
		f := b.frame.Get()
		o := f.o
		mode := b.state.SendMode
		out := sendFace{mode: mode, disabled: o.Disabled}
		switch {
		case o.Status == StatusSubmitting:
			out.status = button.SendSubmitting
		case o.Status == StatusStreaming && f.empty && !f.preparing:
			out.status = button.SendStreaming
			out.disabled = out.disabled || o.OnStop == nil
		default:
			out.disabled = out.disabled || o.ReadOnly || f.preparing
			out.empty = f.empty && !o.AllowEmptySubmit || o.OnSubmit == nil
			if f.preparing {
				out.labels.Send = i18n.TextFor(i18n.ResolveLocaleIn(c), "composerAttachmentPreparing", nil)
			} else if o.Status == StatusStreaming && !f.empty {
				out.labels.Send = sendActionLabel(i18n.ResolveLocaleIn(c), mode)
				out.queued = !out.disabled && o.OnSubmit != nil
			}
		}
		return &out
	}, func(a, b *sendFace) bool { return *a == *b })
	badge.BadgeBox(func() badge.Options {
		v := face.Get()
		return badge.Options{Icon: sendModeIcon(v.mode), Tone: badge.BadgeNeutral, Subtle: true, Size: badge.BadgeSmall, Anchor: badge.BadgeBottomEnd, Overlap: badge.BadgeCircular, NoCutout: true, Decorative: true, Invisible: !v.queued, ReduceMotion: b.frame.Get().reduced}
	}, func() {
		btn := button.SendButton(button.SendButtonOptions{
			StatusFunc: func() button.SendStatus { return face.Get().status }, EmptyFunc: func() bool { return face.Get().empty },
			DisabledFunc: func() bool { return face.Get().disabled }, LabelsFunc: func() button.SendButtonLabels { return face.Get().labels },
			ReduceMotionFunc: func() bool { return b.frame.Get().reduced }, Size: button.Small, Shape: button.SendRound,
			OnSend: func() {
				if b.options.Peek().Status == b.frame.Peek().o.Status {
					b.submit(b.state.Text, nil)
				}
			},
			OnStop: func() {
				o := b.options.Peek()
				if b.enabled() && o.Status == StatusStreaming && o.OnStop != nil {
					o.OnStop()
				}
			},
		})
		btn.Tooltip(func() string {
			v := face.Get()
			if v.status != button.SendIdle || b.frame.Get().preparing {
				return ""
			}
			label := v.labels.Send
			if label == "" {
				label = i18n.TextFor(i18n.ResolveLocaleIn(c), "sendButtonSend", nil)
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "composerSendTooltipShortcut", map[string]any{"label": label, "shortcut": submitShortcutHint(b.frame.Get().o.SubmitShortcut)})
		})
	})
}

func sendModeLabel(mode SendMode) string {
	switch normalizeSendMode(mode) {
	case SendModeSteer:
		return i18n.Text("composerSendModeSteer", nil)
	case SendModeInterrupt:
		return i18n.Text("composerSendModeInterrupt", nil)
	default:
		return i18n.Text("composerSendModeQueue", nil)
	}
}

func sendActionLabel(locale string, mode SendMode) string {
	switch normalizeSendMode(mode) {
	case SendModeSteer:
		return i18n.TextFor(locale, "composerSendSteerAction", nil)
	case SendModeInterrupt:
		return i18n.TextFor(locale, "composerSendInterruptAction", nil)
	default:
		return i18n.TextFor(locale, "composerSendQueueAction", nil)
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

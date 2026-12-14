package composer

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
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
				renderContextCapacity(b)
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
						button.IconButton(label, icons.Check(), button.Style{Variant: button.Primary, Size: button.Small, IconOnly: true}).Disabled(f.o.Disabled || f.o.ReadOnly || f.preparing).
							Style(s.Width(toolbarControlHeight), s.Height(toolbarControlHeight), s.Radius(theme.RadiusPill)).
							Tooltip(label).
							OnClick(func() { b.submit(st.Text, nil) })
					})
				}, b.send)
			})
		})
	})
}

type contextCompat struct {
	hasBuf bool
	buf    meter.ContextAmount
	comp   meter.ContextCompaction
	active bool
}

func hasContextCompaction(comp meter.ContextCompaction) bool {
	return comp.Phase != meter.ContextCompactionIdle || comp.ID != "" || comp.Detail != "" || comp.Released.Known || len(comp.Targets) > 0
}

func contextCompactionsEqual(a, b meter.ContextCompaction) bool {
	if a.ID != b.ID || a.Phase != b.Phase || a.SummaryCategoryID != b.SummaryCategoryID || a.Released != b.Released || a.Detail != b.Detail || len(a.Targets) != len(b.Targets) {
		return false
	}
	for i := range a.Targets {
		if a.Targets[i] != b.Targets[i] {
			return false
		}
	}
	return true
}

func contextCompatEqual(a, b *contextCompat) bool {
	return a.hasBuf == b.hasBuf && a.buf == b.buf && a.active == b.active && contextCompactionsEqual(a.comp, b.comp)
}

func extractContextCompat(ctx ContextOptions) contextCompat {
	var out contextCompat
	if ctx.Buffer != nil {
		out.hasBuf = true
		out.buf = *ctx.Buffer
	}
	comp := ctx.Compaction
	if ctx.Compacting && comp.Phase == meter.ContextCompactionIdle {
		comp.Phase = meter.ContextCompactionRunning
	}
	if hasContextCompaction(comp) {
		if len(comp.Targets) > 0 {
			comp.Targets = append([]meter.ContextCompactionTarget(nil), comp.Targets...)
		}
		out.comp = comp
	}
	out.active = out.hasBuf || hasContextCompaction(out.comp)
	return out
}

func projectComposerContextSnapshot(base meter.ContextSnapshot, compat contextCompat) meter.ContextSnapshot {
	next := base
	if compat.hasBuf {
		buf := compat.buf
		next.Buffer = &buf
	}
	if hasContextCompaction(compat.comp) {
		comp := compat.comp
		if len(comp.Targets) > 0 {
			comp.Targets = append([]meter.ContextCompactionTarget(nil), comp.Targets...)
		}
		next.Compaction = comp
	}
	return next
}

func renderContextCapacity(b *composerBinding) {
	compatMemo := ui.NewMemoFunc(func() *contextCompat {
		v := extractContextCompat(b.frame.Get().o.Toolbar.Context)
		return &v
	}, contextCompatEqual)
	reducedMemo := ui.NewMemo(func() bool {
		f := b.frame.Get()
		return f.reduced || f.o.Toolbar.Context.ReduceMotion
	})
	ui.DynamicOn(func() *meter.ContextCapacityState {
		return b.frame.Get().o.Toolbar.Context.State
	}, func(src *meter.ContextCapacityState) {
		if src == nil {
			return
		}
		useProxy := ui.NewSignal(compatMemo.Peek().active)
		readers.WatchBool(func() bool {
			return compatMemo.Get().active
		}, func(active, _ bool) {
			if active && !useProxy.Peek() {
				useProxy.Set(true)
			}
		})
		ui.Row().Key(b.state.key("context-capacity-wrap")).
			Style(s.NoShrink(true), s.Align(s.Center)).
			Disabled(func() bool { return b.frame.Get().o.Disabled }).
			Children(func() {
				theme.WithReducedMotion(reducedMemo, func() {
					mount.Keyed(func() uint8 {
						ctx := b.frame.Get().o.Toolbar.Context
						var caps uint8
						if ctx.Read != nil {
							caps |= 1 << 0
						}
						if ctx.OnCompact != nil {
							caps |= 1 << 1
						}
						if useProxy.Get() {
							caps |= 1 << 2
						}
						return caps
					}, func(caps uint8) {
						target := src
						if caps&(1<<2) != 0 {
							initSnap := readers.UntrackValue(func() meter.ContextSnapshot { return src.Snapshot() })
							initCompat := *compatMemo.Peek()
							proxy := meter.NewContextCapacityState(projectComposerContextSnapshot(initSnap, initCompat))
							proxy.SetOpen(readers.UntrackValue(func() bool { return src.Open() }))
							proxy.SetExpanded(readers.UntrackValue(func() bool { return src.Expanded() }))

							var (
								projInit bool
								lastRef  meter.ContextRef
								lastSnap meter.ContextSnapshot
								lastComp contextCompat
								projRev  uint64
							)
							readers.WatchUint64(func() uint64 {
								lastSnap = src.Snapshot()
								lastComp = *compatMemo.Get()
								projRev++
								return projRev
							}, func(_, _ uint64) {
								if !projInit {
									projInit = true
									lastRef = lastSnap.Ref
									return
								}
								next := projectComposerContextSnapshot(lastSnap, lastComp)
								if proxy.Update(lastRef, next) {
									lastRef = next.Ref
								}
							})
							readers.WatchBool(func() bool { return src.Open() }, func(open, _ bool) {
								proxy.SetOpen(open)
							})
							readers.WatchBool(func() bool { return proxy.Open() }, func(open, _ bool) {
								src.SetOpen(open)
							})
							readers.WatchBool(func() bool { return src.Expanded() }, func(exp, _ bool) {
								proxy.SetExpanded(exp)
							})
							readers.WatchBool(func() bool { return proxy.Expanded() }, func(exp, _ bool) {
								src.SetExpanded(exp)
							})
							target = proxy
						}
						opts := meter.ContextCapacityOptions{
							CompactDisabled: func() bool { return b.frame.Get().o.Toolbar.Context.CompactDisabled },
							ReserveLabel:    func() string { return b.frame.Get().o.Toolbar.Context.ReserveLabel },
							Compact:         true,
							Placement:       surface.PlacementAboveEnd,
						}
						if caps&(1<<0) != 0 {
							opts.Read = func(r meter.ContextRead) {
								if fn := readers.UntrackValue(func() func(meter.ContextRead) { return b.frame.Get().o.Toolbar.Context.Read }); fn != nil {
									fn(r)
								}
							}
						}
						if caps&(1<<1) != 0 {
							opts.OnCompact = func() {
								if target != src {
									src.SetOpen(false)
								}
								if fn := readers.UntrackValue(func() func() { return b.frame.Get().o.Toolbar.Context.OnCompact }); fn != nil {
									fn()
								}
							}
						}
						meter.ContextCapacity(target, opts)
					})
				})
			})
	})
}

func renderPlanModePill(state *State, o Options, tok theme.Tokens, palette composerPalette, narrow bool) {
	tip := i18n.Text("composerPlanModeTooltip", nil)
	activeLabel := i18n.Text("composerPlanModeActive", nil)
	b := button.Button(i18n.Text("composerPlanMode", nil), button.Options{
		Style: button.Style{
			Size:     button.Small,
			Variant:  button.Quiet,
			Pill:     true,
			IconOnly: narrow,
		},
		Icon: icons.Compass,
	}).Disabled(o.Disabled || o.ReadOnly).Label(activeLabel).Tooltip(tip).Style(s.FontSize(tok.Typography.Caption))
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
		Label:     prop.Str(activeLabel),
		Placement: menu.MenuAboveEnd,
		Width:     256,

		Trigger: button.Options{
			Icon: func() *ui.SVG { return sendModeIcon(mode) },
			Style: button.Style{
				Variant:  button.Quiet,
				Size:     button.Small,
				IconOnly: narrow,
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
	}).Disabled(o.Disabled || o.ReadOnly)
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
	theme.WithReducedMotion(readers.Func[bool](func() bool { return view().reduced }), func() {
		mount.Keyed(func() uint8 {
			v := view().o.Voice
			var caps uint8
			if v.OnStart != nil {
				caps |= 1 << 0
			}
			if v.OnConfirm != nil {
				caps |= 1 << 1
			}
			if v.OnCancel != nil {
				caps |= 1 << 2
			}
			return caps
		}, func(caps uint8) {
			opts := recorder.Options{
				Expansion:  recorder.InPlace,
				Size:       recorder.SizeSmall,
				Appearance: recorder.Quiet,
				Phase:      func() recorder.Phase { return view().o.Voice.Phase },
				Elapsed:    func() time.Duration { return view().o.Voice.Elapsed },
				Samples:    func() []float32 { return view().o.Voice.Samples },
			}
			if caps&(1<<0) != 0 {
				opts.OnStart = func() {
					if fn := readers.UntrackValue(func() func() { return view().o.Voice.OnStart }); fn != nil {
						fn()
					}
				}
			}
			if caps&(1<<1) != 0 {
				opts.OnConfirm = func() {
					if fn := readers.UntrackValue(func() func() { return view().o.Voice.OnConfirm }); fn != nil {
						fn()
					}
				}
			}
			if caps&(1<<2) != 0 {
				opts.OnCancel = func() {
					if fn := readers.UntrackValue(func() func() { return view().o.Voice.OnCancel }); fn != nil {
						fn()
					}
				}
			}
			recorder.Recorder(opts).Disabled(func() bool {
				o := view().o
				return o.Disabled || o.ReadOnly
			})
		})
	}).Style(s.NoShrink(true))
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
	sendLabel               string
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
				out.sendLabel = i18n.TextFor(i18n.ResolveLocaleIn(c), "composerAttachmentPreparing", nil)
			} else if o.Status == StatusStreaming && !f.empty {
				out.sendLabel = sendActionLabel(i18n.ResolveLocaleIn(c), mode)
				out.queued = !out.disabled && o.OnSubmit != nil
			}
		}
		return &out
	}, func(a, b *sendFace) bool { return *a == *b })
	reducedMemo := ui.NewMemo(func() bool { return b.frame.Get().reduced })
	theme.WithReducedMotion(reducedMemo, func() {
		badge.BadgeBox(-1, badge.Options{
			Icon:       func() *ui.SVG { return sendModeIcon(face.Get().mode) },
			Tone:       func() badge.Tone { return badge.BadgeNeutral },
			Subtle:     true,
			Size:       badge.BadgeSmall,
			Anchor:     badge.BadgeBottomEnd,
			Overlap:    badge.BadgeCircular,
			NoCutout:   true,
			Decorative: true,
			Invisible:  func() bool { return !face.Get().queued },
		}, func() {
			btn := button.SendButton(button.SendButtonOptions{
				Status: func() button.SendStatus { return face.Get().status }, Empty: func() bool { return face.Get().empty },
				Labels: button.SendButtonLabels{Send: func() string { return face.Get().sendLabel }},
				Size:   button.Small, Shape: button.SendRound,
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
			}).Disabled(func() bool { return face.Get().disabled })
			btn.Tooltip(func() string {
				v := face.Get()
				if v.status != button.SendIdle || b.frame.Get().preparing {
					return ""
				}
				label := v.sendLabel
				if label == "" {
					label = i18n.TextFor(i18n.ResolveLocaleIn(c), "sendButtonSend", nil)
				}
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "composerSendTooltipShortcut", map[string]any{"label": label, "shortcut": submitShortcutHint(b.frame.Get().o.SubmitShortcut)})
			})
		})
	}).Style(s.NoShrink(true))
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

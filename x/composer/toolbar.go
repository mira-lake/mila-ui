package composer

import (
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"
	"github.com/mira-lake/mila-ui/internal/uishared/composerface"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/contextmeter"
	"github.com/mira-lake/mila-ui/x/modelpicker"
	"github.com/mira-lake/mila-ui/x/sendbutton"
)

const (
	sendModeIDQueue     = "queue"
	sendModeIDSteer     = "steer"
	sendModeIDInterrupt = "interrupt"

	toolbarControlHeight float32 = 28
)

// ContextOptions configures the compact 28-DIP context-capacity ring in the
// trailing inner toolbar. When State is nil, the ring is omitted. Compaction
// state and reserved buffer come from contextmeter.ContextSnapshot on State.
type ContextOptions struct {
	// State binds the host-owned context capacity state; nil omits the context ring from the toolbar.
	State *contextmeter.ContextCapacityState
	// Read forwards host read-inspection requests from the context capacity popover.
	Read func(contextmeter.ContextRead)
	// OnCompact forwards quick-compact actions from the context capacity popover.
	OnCompact func()
	// CompactDisabled disables the quick-compact action independently of host availability.
	CompactDisabled prop.Bool
	// ReserveLabel optionally overrides the default localized buffer reserve label in the context popover.
	ReserveLabel prop.Text
}

// ToolbarOptions configures the leading action menu and pinned actions,
// context capacity ring, and session execution picker.
type ToolbarOptions struct {
	// Actions supplies entries rendered inside the leading "+" menu and optionally pinned to the toolbar.
	Actions func() []ToolbarAction
	// OnAction is invoked with the activated ToolbarAction.ID for non-completion, non-plan-mode entries.
	OnAction func(id string)
	// OnPinnedChange reports the updated slice of pinned action IDs when the user pins or unpins an entry.
	OnPinnedChange func(pinned []string)
	// Execution configures the embedded session execution picker trigger in the inner toolbar.
	Execution modelpicker.Options
	// Context configures the embedded 28-DIP context-capacity ring in the trailing toolbar.
	Context ContextOptions
}

type toolbarActionSnap struct {
	items []ToolbarAction
}

func sameToolbarActionSnap(a, b *toolbarActionSnap) bool {
	if len(a.items) != len(b.items) {
		return false
	}
	for i := range a.items {
		if a.items[i] != b.items[i] {
			return false
		}
	}
	return true
}

type toolbarTools struct {
	tok                                       *theme.Tokens
	status                                    Status
	narrow, disabled, readOnly, reduced, plan bool
	mode                                      SendMode
	locale                                    string
	pins                                      []string
	actions                                   *toolbarActionSnap
}

func sameToolbarTools(a, b *toolbarTools) bool {
	return a.tok == b.tok &&
		a.status == b.status &&
		a.narrow == b.narrow &&
		a.disabled == b.disabled &&
		a.readOnly == b.readOnly &&
		a.reduced == b.reduced &&
		a.plan == b.plan &&
		a.mode == b.mode &&
		a.locale == b.locale &&
		a.actions == b.actions &&
		slices.Equal(a.pins, b.pins)
}

type toolbarControls struct {
	narrow, disabled, readOnly, reduced bool
	locale                              string
	actions                             *toolbarActionSnap
}

type escapeStopSnap struct {
	armed   bool
	armedAt time.Time
}

func sameToolbarControls(a, b *toolbarControls) bool {
	return a.narrow == b.narrow &&
		a.disabled == b.disabled &&
		a.readOnly == b.readOnly &&
		a.reduced == b.reduced &&
		a.locale == b.locale &&
		a.actions == b.actions
}

func toolbar(b *composerBinding) {
	st := b.state
	o := b.o
	view := func() *composerFrame { return b.frame.Get() }
	gap := func() float32 {
		if b.narrow.Get() {
			return 4
		}
		return 6
	}
	row := ui.Row().Key("toolbar")
	compact := b.narrow
	leadingSize, trailingSize := s.MinWidth(0), s.NoShrink(true)
	queueCaption := o.Orchestration.Enabled && o.SendModeVisibility == SendModeHidden
	face := b.sendFace(queueCaption)
	var hintWidth *ui.Memo[float32]
	if (queueCaption || o.SendHint != nil) && o.OnSubmit != nil {
		hintWidth = ui.NewMemo(func() float32 {
			if b.narrow.Get() {
				return 0
			}
			text := face.Get().sendHint
			if text == "" && queueCaption {
				// Preserve the default slot when the draft clears or Save replaces Send.
				text = sendModeLabelFor(i18n.ResolveLocaleIn(b.ctx), SendModeQueue)
			}
			return b.ctx.ShapeText(text, sendHintStyle(b.gate.Tokens.Get()), 0).Width
		})
		// Use compact controls when the hint leaves a narrow toolbar.
		// Let longer model names ellipsize before they displace pinned actions.
		compact = ui.NewMemo(func() bool {
			if b.narrow.Get() {
				return true
			}
			available := row.Size().Get().Width - gap() - hintWidth.Get()
			return available <= composerNarrowThreshold
		})
		leadingSize = s.MinWidth(s.MaxContent)
		trailingSize = s.MinWidth(0)
	}

	actionsMemo := readers.MemoFunc(func() *toolbarActionSnap {
		src := readToolbarActions(o.Toolbar)
		if len(src) == 0 {
			return &toolbarActionSnap{}
		}
		cp := make([]ToolbarAction, len(src))
		copy(cp, src)
		return &toolbarActionSnap{items: cp}
	}, sameToolbarActionSnap)
	keyMemo := readers.MemoFunc(func() *toolbarTools {
		f := view()
		value := toolbarTools{
			tok:      f.tok,
			status:   f.o.status,
			narrow:   compact.Get(),
			disabled: f.o.disabled,
			readOnly: f.o.readOnly,
			reduced:  f.reduced,
			plan:     f.plan,
			mode:     st.SendMode,
			locale:   b.ctx.Locale(),
			pins:     slices.Clone(st.PinnedActions),
			actions:  actionsMemo.Get(),
		}
		return &value
	}, sameToolbarTools)
	// Keep the open menu mounted as the palette changes.
	controlKeyMemo := readers.MemoFunc(func() *toolbarControls {
		f := view()
		value := toolbarControls{
			narrow:   f.narrow,
			disabled: f.o.disabled,
			readOnly: f.o.readOnly,
			reduced:  f.reduced,
			locale:   b.ctx.Locale(),
			actions:  actionsMemo.Get(),
		}
		return &value
	}, sameToolbarControls)
	row.Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(toolbarControlHeight), s.Align(s.Center), s.Gap(gap)).Children(func() {
		ui.Row().Key("leading-group").Style(leadingSize, s.Grow(1), s.Shrink(1), s.Align(s.Center), s.Gap(gap)).Children(func() {
			mount.Keyed(controlKeyMemo.Get, func(k *toolbarControls) {
				f := b.frame.Peek()
				renderPlusMenu(f.state, f.o, b.gate.Tokens, k.actions.items, k.reduced)
			})
			mount.Keyed(keyMemo.Get, func(k *toolbarTools) {
				f := b.frame.Peek()
				renderPinnedActions(f.state, f.o, k.actions.items, *k.tok, f.palette, k.narrow)
			})
			if o.LeadingToolbar != nil {
				o.LeadingToolbar()
			}
			mount.Keyed(keyMemo.Get, func(k *toolbarTools) {
				f := b.frame.Peek()
				if f.plan && !hasPinnedPlanAction(f.state, k.actions.items) {
					renderPlanModePill(f.state, f.o, *k.tok, f.palette, k.narrow, k.locale, k.actions.items)
				}
			})
			if hintWidth != nil {
				// Keep room for the fold button and a scrollable chip even when
				// a submission clears the last attachment.
				ui.Row().Style(s.Width(2*toolbarControlHeight), s.MinWidth(0), s.Grow(1), s.Align(s.Center)).Children(func() { b.dock() })
			} else {
				b.dock()
			}
		})
		ui.Row().Key("trailing-group").Style(trailingSize, s.Align(s.Center), s.Gap(gap)).Children(func() {
			if o.TrailingToolbar != nil {
				o.TrailingToolbar()
			}
			ui.Show(func() bool { return o.Toolbar.Execution.HasChoices() }, func() {
				opts := o.Toolbar.Execution
				when := opts.CompactTrigger
				opts.CompactTrigger = func() bool { return compact.Get() || prop.ReadBool(when) }
				modelpicker.Picker(&st.tray.execState, opts).
					Disabled(func() bool { f := view(); return f.o.disabled || f.o.readOnly })
			})
			renderContextCapacity(o.Toolbar.Context, func() bool { return view().o.disabled })
			mount.Keyed(keyMemo.Get, func(k *toolbarTools) {
				f := b.frame.Peek()
				if showSendModeSelector(f.o.SendModeVisibility, k.status) {
					renderSendModeMenu(st, f.o, b.gate.Tokens, k.mode, k.narrow, k.locale)
				} else {
					st.tray.sendMenuOpen = false
				}
			})
			if o.Voice.Enabled {
				renderVoiceButton(b)
			}
			if hintWidth != nil {
				b.sendHint(hintWidth, face)
			}
			ui.Show(func() bool { return view().checkout }, func() {
				label := ui.NewMemo(func() string {
					return checkoutCommitLabel(view().o.SubmitShortcut, false)
				})
				disabled := ui.NewMemo(func() bool {
					f := view()
					return f.o.disabled || f.o.readOnly || f.preparing
				})
				btn := button.IconButton(label.Get, icons.Check(), button.Style{Variant: button.Primary, Size: button.Small, IconOnly: true}).
					Disabled(disabled.Get).
					Style(s.Width(toolbarControlHeight), s.Height(toolbarControlHeight), s.Radius(theme.RadiusPill)).
					Tooltip(label.Get)
				button.BindClick(btn, func() func() bool { return st.captureCheckout() }, func() {
					if b.inputEnabled() && st.HasActiveCheckout() && !disabled.Peek() {
						b.submit(st.Text, nil)
					}
				})
			}, func() { b.send(face) })
		})
	})
}

// Anchor outside the whole composer so confirmation leaves the editor,
// trays and toolbar targets clear.
func (b *composerBinding) escapeStopHint(shell ui.Element) {
	if b.o.EscapeStop != EscapeStopDouble {
		return
	}
	st := b.state
	escapeStopMemo := readers.MemoFunc(func() escapeStopSnap {
		f := b.frame.Get()
		c := ui.Current()
		if !f.o.disabled && f.o.status == StatusStreaming && f.empty && !f.preparing &&
			st.EscapeStopArmed(c.Now()) {
			return escapeStopSnap{armed: true, armedAt: st.tray.lastEscapeStopAt}
		}
		return escapeStopSnap{}
	}, func(a, b escapeStopSnap) bool {
		return a.armed == b.armed && a.armedAt.Equal(b.armedAt)
	})
	ui.Dynamic(func() {
		snap := escapeStopMemo.Get()
		if !snap.armed {
			return
		}
		readers.Untrack(func() {
			c := ui.Current()
			left := max(time.Millisecond, escapeStopDoubleWindow+time.Nanosecond-c.Now().Sub(snap.armedAt))
			ui.OnCleanup(c.After(left, func() { st.tray.lastEscapeStopAt = time.Time{}; st.Refresh() }))
			mount.Keyed(b.gate.Tokens.Get, func(tok *theme.Tokens) {
				ui.AttachTo(shell, ui.Placement{Side: ui.SideTop, Align: s.End, Offset: 6}, func(panel ui.Element) {
					panel.IgnoreInput(true).
						MaterialFunc(func() ui.Material { return b.gate.Tokens.Get().FloatingMaterial() }).
						Style(tok.FloatingStyle(), s.Padding(6, 10))
					ui.Text(func() string {
						return i18n.Text("composerEscapeStopArmedHint", nil)
					}).Role(ui.RoleStatus).Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Accent.Amber.Text))
				})
			})
		})
	})
}

func renderContextCapacity(ctx ContextOptions, disabled func() bool) {
	if ctx.State == nil {
		return
	}
	contextmeter.ContextCapacity(ctx.State, contextmeter.ContextCapacityOptions{
		Read:            ctx.Read,
		OnCompact:       ctx.OnCompact,
		CompactDisabled: ctx.CompactDisabled,
		ReserveLabel:    ctx.ReserveLabel,
		Compact:         true,
		Placement:       surface.PlacementAboveEnd,
	}).Disabled(disabled)
}

func planActionDisabled(actions []ToolbarAction) bool {
	for _, a := range actions {
		if a.IsPlanMode && a.Disabled {
			return true
		}
	}
	return false
}

func renderPlanModePill(state *State, o resolvedOptions, tok theme.Tokens, palette composerPalette, narrow bool, locale string, actions []ToolbarAction) {
	disabled := o.disabled || o.readOnly || o.DisablePlanMode || planActionDisabled(actions)
	tip := i18n.TextFor(locale, "composerPlanModeTooltip", nil)
	activeLabel := i18n.TextFor(locale, "composerPlanModeActive", nil)
	b := button.Button(i18n.TextFor(locale, "composerPlanMode", nil), button.Options{
		Style: button.Style{
			Size:     button.Small,
			Variant:  button.Quiet,
			Pill:     true,
			IconOnly: narrow,
		},
		Icon: icons.Compass,
	}).Disabled(disabled).Label(activeLabel).Tooltip(tip).Style(s.FontSize(tok.Typography.Caption))
	if disabled {
		return
	}
	bg := palette.plan.Surface
	b.Style(s.Hover(s.Background(palette.plan.SurfaceHover)), s.Pressed(s.Background(palette.plan.SurfacePressed)))
	b.Style(s.Background(bg)).Style(s.BorderWidth(1), s.BorderColor(palette.plan.Border)).Style(s.TextColor(palette.plan.Text))
	oledToneControl(tok, b, palette.plan)
	blocked := mount.GuardTargetRelease(b, func() func() bool {
		wasPlan := state.PlanMode
		return func() bool {
			return state.canInteract != nil && state.canInteract() && state.PlanMode == wasPlan
		}
	})
	b.OnClick(func() {
		if blocked() || state.canInteract == nil || !state.canInteract() || readers.PeekBool(o.ReadOnly) || planActionDisabled(readToolbarActions(o.Toolbar)) {
			return
		}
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

func renderSendModeMenu(state *State, o resolvedOptions, tokens ui.Reader[*theme.Tokens], mode SendMode, narrow bool, locale string) {
	if o.disabled || o.readOnly {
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
				Label:       sendModeLabelFor(locale, SendModeQueue),
				Description: i18n.TextFor(locale, "composerSendModeQueueDesc", nil),
				Icon:        sendModeIcon(SendModeQueue),
				Selected:    ui.NewSignal(queueSel),
			},
			{
				ID:          sendModeIDSteer,
				Label:       sendModeLabelFor(locale, SendModeSteer),
				Description: i18n.TextFor(locale, "composerSendModeSteerDesc", nil),
				Icon:        sendModeIcon(SendModeSteer),
				Selected:    ui.NewSignal(steerSel),
			},
			{
				ID:          sendModeIDInterrupt,
				Label:       sendModeLabelFor(locale, SendModeInterrupt),
				Description: i18n.TextFor(locale, "composerSendModeInterruptDesc", nil),
				Icon:        sendModeIcon(SendModeInterrupt),
				Selected:    ui.NewSignal(interruptSel),
			},
		},
	}}

	activeLabel := sendModeLabelFor(locale, mode)
	open := composerface.PopupFlag(&state.tray.sendMenuOpen)

	trigger := menu.DropdownMenu(open, groups, menu.Options{
		Label:     prop.Str(activeLabel),
		Placement: menu.AboveEnd,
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
	}).Disabled(o.disabled || o.readOnly)
	composerface.BindOLEDFocus(tokens, trigger)
	trigger.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		isOpen := open.Get()
		if isOpen {
			return s.Of(s.FontSize(tok.Typography.Caption), tok.CompactControlStyle(false, true))
		}
		return s.Of(s.FontSize(tok.Typography.Caption), tok.CompactControlStyle(false, false), s.TextColor(tok.Text.Muted))
	}))
	if !narrow {
		trigger.Tooltip(i18n.TextFor(locale, "composerSendModeLabel", nil) + ": " + activeLabel)
	}
}

func renderVoiceButton(b *composerBinding) {
	v := b.o.Voice
	opts := recorder.Options{
		Expansion:  recorder.InPlace,
		StartLabel: v.Unavailable,
		Size:       recorder.SizeSmall,
		Appearance: recorder.Quiet,
		Phase: func() recorder.Phase {
			if prop.ReadText(v.Unavailable) != "" || v.Phase == nil {
				return recorder.Idle
			}
			return v.Phase()
		},
		Elapsed:   v.Elapsed,
		Samples:   v.Samples,
		OnStart:   v.OnStart,
		OnConfirm: v.OnConfirm,
		OnCancel:  v.OnCancel,
	}
	theme.WithReducedMotion(readers.Func[bool](func() bool { return b.frame.Get().reduced }), func() {
		recorder.Recorder(opts).Disabled(func() bool {
			f := b.frame.Get()
			return f.o.disabled || f.o.readOnly || prop.ReadText(v.Unavailable) != ""
		})
	}).Style(s.NoShrink(true))
}

func submitShortcutHint(shortcut SubmitShortcut) string {
	if shortcut == SubmitEnter {
		return "Enter"
	}
	return primaryModifier() + "+Enter"
}

func checkoutCommitLabel(shortcut SubmitShortcut, short bool) string {
	if short {
		return i18n.Text("composerOrchCommitShortBtn", nil)
	}
	if shortcut == SubmitEnter {
		return i18n.Text("composerOrchCommitBtn", nil)
	}
	return i18n.Text("composerOrchCommitModBtn", map[string]any{"modifier": primaryModifier()})
}

type sendFace struct {
	status                  sendbutton.Status
	empty, disabled, queued bool
	mode                    SendMode
	sendLabel, sendHint     string
}

func (st *State) captureDraft(files *dropzone.State) func(*dropzone.State) bool {
	text, revision := st.Text, st.ed.draftRevision
	// Only progress ticks leave both the draft and its actions unchanged.
	var input, action uint64
	if files != nil {
		input = dropzonecore.SelectionInputRevision(files)
		action = dropzonecore.ActionRevision(files)
	}
	cards, pastes := st.IncludedDraftAttachments(), st.PastedSnippets()
	return func(live *dropzone.State) bool {
		return st.Text == text && st.ed.draftRevision == revision && live == files &&
			(files == nil || dropzonecore.SelectionInputRevision(files) == input && dropzonecore.ActionRevision(files) == action) &&
			slices.Equal(pastes, st.att.pastedSnippets) && slices.Equal(cards, st.IncludedDraftAttachments())
	}
}

func (st *State) captureCheckout() func() bool {
	id, epoch := st.CheckedOutBlockID(), st.tray.draftBox.editorEpoch
	current := st.captureDraft(st.draftFiles())
	return func() bool {
		return st.canInteract != nil && st.canInteract() && id != "" && st.CheckedOutBlockID() == id &&
			st.tray.draftBox.editorEpoch == epoch && current(st.draftFiles())
	}
}

// A streaming follow-up and an ordinary send can share the same arrow.
// Holding it must not switch destination or submit a replacement draft.
func (b *composerBinding) captureSend() func() bool {
	st := b.state
	editor := b.editor
	if editor != nil && editor.Composing() {
		return readers.False
	}
	focused := editor != nil && editor.Focused()
	mode, plan := st.SendMode, st.PlanMode
	slot := st.editorSlotKey()
	hasFiles, enabled := readers.PeekBool(b.o.HasAttachments), readers.PeekBool(b.o.Attachments.Enabled)
	draft := st.captureDraft(resolveAttachmentFiles(st, b.o.Attachments, enabled))
	status := readStatus(b.o.Status)
	var current func() bool
	if b.o.CaptureTarget != nil {
		current = b.o.CaptureTarget()
	}
	return func() bool {
		if !b.current() || slot != st.editorSlotKey() || b.editor != editor ||
			editor != nil && (editor.Composing() || focused && !editor.Focused()) {
			return false
		}
		return st.SendMode == mode && st.PlanMode == plan && readers.PeekBool(b.o.HasAttachments) == hasFiles &&
			readers.PeekBool(b.o.Attachments.Enabled) == enabled &&
			draft(resolveAttachmentFiles(st, b.o.Attachments, enabled)) &&
			readStatus(b.o.Status) == status && (current == nil || current())
	}
}

func sendHintStyle(tok *theme.Tokens) s.Attr {
	return s.Of(tok.Typography.Attr(theme.TextCaption), s.LetterSpacing(0))
}

func (b *composerBinding) sendFace(queueCaption bool) ui.Reader[*sendFace] {
	c := ui.Current()
	return readers.MemoFunc(func() *sendFace {
		f := b.frame.Get()
		if f.checkout {
			return &sendFace{}
		}
		o := f.o
		mode := b.state.SendMode
		out := sendFace{mode: mode, disabled: o.disabled}
		switch {
		case o.status == StatusSubmitting || f.protectStop:
			out.status = sendbutton.Submitting
		case o.status == StatusStreaming && f.empty && !f.preparing:
			out.status = sendbutton.Streaming
			out.disabled = out.disabled || o.stopDisabled || o.OnStop == nil
		default:
			out.disabled = out.disabled || o.readOnly || o.submitDisabled || f.preparing
			out.empty = f.empty && !o.allowEmptySubmit || o.OnSubmit == nil
			if f.preparing {
				out.sendLabel = i18n.TextFor(i18n.ResolveLocaleIn(c), "composerAttachmentPreparing", nil)
				break
			}
			out.sendLabel = prop.ReadText(o.SendLabel)
			if f.empty {
				break
			}
			canSend := !out.disabled && o.OnSubmit != nil
			out.queued = canSend && o.status == StatusStreaming
			if canSend && !f.narrow {
				out.sendHint = prop.ReadText(o.SendHint)
				if out.sendHint == "" && out.sendLabel == "" && queueCaption && out.queued && mode == SendModeQueue {
					out.sendHint = sendModeLabelFor(i18n.ResolveLocaleIn(c), mode)
				}
			}
			if out.sendLabel == "" && o.status == StatusStreaming {
				out.sendLabel = sendActionLabel(i18n.ResolveLocaleIn(c), mode)
			}
		}
		return &out
	}, func(a, b *sendFace) bool { return *a == *b })
}

// The button owns the spoken label. Let the caption shrink before Send moves.
func (b *composerBinding) sendHint(width *ui.Memo[float32], face ui.Reader[*sendFace]) {
	ui.Show(func() bool { return !b.narrow.Get() }, func() {
		ui.Text(func() string { return face.Get().sendHint }).AccessHidden(true).IgnoreInput(true).
			Style(s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1), s.TextAlign(s.End), s.Dynamic(func() s.Attr {
				tok := b.gate.Tokens.Get()
				return s.Of(sendHintStyle(tok), s.Width(width.Get()), s.TextColor(tok.Text.Muted))
			}))
	})
}

func (b *composerBinding) send(face ui.Reader[*sendFace]) {
	c := ui.Current()
	ui.OnCleanup(func() { b.stopGuard.clear() })
	reducedMemo := ui.NewMemo(func() bool { return b.frame.Get().reduced })
	theme.WithReducedMotion(reducedMemo, func() {
		badge.Box(-1, badge.Options{
			Icon:       func() *ui.SVG { return sendModeIcon(face.Get().mode) },
			Tone:       func() badge.Tone { return badge.Neutral },
			Subtle:     true,
			Size:       badge.Small,
			Anchor:     badge.BottomEnd,
			Overlap:    badge.Circular,
			NoCutout:   true,
			Decorative: true,
			Invisible:  func() bool { return !face.Get().queued },
		}, func() {
			var pointerRelease bool
			var recheck func() bool
			btn := sendbutton.Button(sendbutton.Options{
				CaptureTarget: func() func() bool {
					valid := b.captureSend()
					return func() bool {
						if !valid() {
							return false
						}
						if pointerRelease {
							recheck = valid
						}
						return true
					}
				},
				SendRevision: b.sendRevision.Get,
				Status:       func() sendbutton.Status { return face.Get().status }, Empty: func() bool { return face.Get().empty },
				Labels: sendbutton.Labels{Send: func() string { return face.Get().sendLabel }},
				Size:   button.Small, Shape: sendbutton.Round,
				OnSend: func() {
					pointer, valid := pointerRelease, recheck
					pointerRelease, recheck = false, nil
					// Wait until the button has accepted the entire press before
					// returning focus. Blur handlers may replace the draft or owner.
					if editor := b.editor; pointer && editor != nil && !editor.Focused() {
						editor.Focus()
						if !mount.FocusedEnabled(editor.Element, nil) || valid == nil || !b.inputEnabled() || editor != b.editor || !valid() {
							return
						}
					}
					if !b.inputEnabled() || b.state.HasActiveCheckout() {
						return
					}
					if readers.UntrackValue(func() Status { return readStatus(b.o.Status) }) == b.frame.Peek().o.status {
						b.submitDraft(b.state.Text, nil, pointer)
					}
				},
				OnStop: func() {
					pointerRelease = false
					if b.inputEnabled() && !readers.PeekBool(b.o.StopDisabled) && readers.UntrackValue(func() Status { return readStatus(b.o.Status) }) == StatusStreaming && b.o.OnStop != nil {
						b.o.OnStop()
					}
				},
			}).Disabled(func() bool { return face.Get().disabled }).KeepFocus()
			// Keep the editor's native preedit intact on press. Keyboard
			// activation follows the button's own Enter and Space handling.
			mount.ObserveInput(btn, func(ev ui.InputEvent) {
				pointerRelease = ev.Kind == ui.InputPointerUp && ev.Button == 0 && !ev.Canceled
				if pointerRelease {
					// A rejected release runs neither action. An assistive
					// activation can follow without another input event.
					c.Post(func() { pointerRelease, recheck = false, nil })
				}
			})
			type sendTipSnap struct {
				tip       string
				locale    string
				status    sendbutton.Status
				sendLabel string
			}
			tipMemo := readers.MemoFunc(func() sendTipSnap {
				v := face.Get()
				frame := b.frame.Get()
				loc := i18n.ResolveLocaleIn(c)
				snap := sendTipSnap{locale: loc, status: v.status, sendLabel: v.sendLabel}
				if frame.preparing {
					return snap
				}
				switch v.status {
				case sendbutton.Streaming:
					snap.tip = i18n.TextFor(loc, "sendButtonStop", nil)
					return snap
				case sendbutton.Submitting:
					snap.tip = i18n.TextFor(loc, "sendButtonSubmitting", nil)
					return snap
				}
				label := v.sendLabel
				if label == "" {
					label = i18n.TextFor(loc, "sendButtonSend", nil)
				}
				snap.tip = i18n.TextFor(loc, "composerSendTooltipShortcut", map[string]any{"label": label, "shortcut": submitShortcutHint(frame.o.SubmitShortcut)})
				return snap
			}, func(a, b sendTipSnap) bool { return a == b })
			btn.Tooltip(tipMemo.Peek().tip)
			readers.WatchFunc(tipMemo.Get, func(snap, _ sendTipSnap) {
				if btn.Valid() {
					btn.Tooltip(snap.tip)
				}
			}, func(a, b sendTipSnap) bool { return a == b })
		})
	}).Style(s.NoShrink(true))
}

func sendModeLabelFor(locale string, mode SendMode) string {
	switch normalizeSendMode(mode) {
	case SendModeSteer:
		return i18n.TextFor(locale, "composerSendModeSteer", nil)
	case SendModeInterrupt:
		return i18n.TextFor(locale, "composerSendModeInterrupt", nil)
	default:
		return i18n.TextFor(locale, "composerSendModeQueue", nil)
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

package taskcard

import (
	"strings"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// State belongs to one attempt occurrence and window. Keep separate instances
// for sender/receiver, details and other windows. Disclosure retains native body
// selection and Scroll. It never acknowledges unread updates or changes host facts.
// All State methods are safe on a nil receiver and outside a window context.
type State struct {
	Expanded *ui.Signal[bool]
	Scroll   *ui.ScrollState

	mu     sync.Mutex
	signal dispatchSignal
}

// NewState allocates an independent reading state for one task-card endpoint.
func NewState() *State {
	return &State{
		Expanded: ui.NewSignal(false),
		Scroll:   ui.NewScrollState(),
	}
}

func (st *State) expandedSignal() *ui.Signal[bool] {
	if st == nil {
		return nil
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.Expanded == nil {
		st.Expanded = ui.NewSignal(false)
	}
	return st.Expanded
}

// ScrollState returns the lazily initialized native scroll state for this
// card's instruction viewport, or nil when st is nil.
func (st *State) ScrollState() *ui.ScrollState {
	if st == nil {
		return nil
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.Scroll == nil {
		st.Scroll = ui.NewScrollState()
	}
	return st.Scroll
}

// IsExpanded reports whether this endpoint's instruction body is currently
// open. Reads establish a reactive dependency on first call; a nil receiver
// returns false without panicking.
func (st *State) IsExpanded() bool {
	sig := st.expandedSignal()
	if sig == nil {
		return false
	}
	return sig.Get()
}

// SetExpanded sets this endpoint's disclosure state. It is a no-op on a nil
// receiver and safe outside a window context.
func (st *State) SetExpanded(open bool) {
	sig := st.expandedSignal()
	if sig == nil {
		return
	}
	if sig.Peek() != open {
		sig.Set(open)
	}
}

// Labels contains caller-localized UI copy. Empty fields use the current locale.
// From and To precede the host-resolved identity. Status labels name phases;
// Waiting names the independent attention mark and never changes execution.
type Labels struct {
	From, To, Copy, Instruction, Unread, Waiting                                  string
	Unknown, Dispatched, Queued, Running, Returned, Failed, Interrupted, Canceled string
}

// Options configures one card. BodyHeight defaults to 224 DIPs and bounds the
// original-text viewport. Content optionally builds rich instructions in that
// viewport synchronously; it owns selection, while copy still uses Instruction.
// MaxWidth caps the message surface, defaulting to 560 DIPs. The host supplies
// the full conversation column. Received cards use its trailing edge and at
// most 90 percent of its width. ReduceMotion disables the paint-driven running
// marker and dispatch trace, as do system preferences.
// Reactive *Func overrides take precedence over their static counterparts and
// never fall back to static values when returning nil.
type Options struct {
	StateFunc        func() *State
	Attempt          Attempt
	AttemptFunc      func() Attempt
	Observation      Observation
	ObservationFunc  func() Observation
	Side             Side
	SideFunc         func() Side
	Actions          Actions
	ActionsFunc      func() Actions
	Labels           Labels
	LabelsFunc       func() Labels
	BodyHeight       float32
	BodyHeightFunc   func() float32
	MaxWidth         float32
	MaxWidthFunc     func() float32
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	Content          func()
	ContentFunc      func() func()
	// ToolName opts a sent occurrence into the shared tool row. NameWidth aligns adjacent tool rows.
	// IconColor optionally tints the leading icon on resting tool rows.
	// Style selects resting framing for sent tool rows (ToolCallQuiet default).
	ToolName      string
	ToolNameFunc  func() string
	NameWidth     float32
	NameWidthFunc func() float32
	IconColor     s.Color
	IconColorFunc func() s.Color
	Style         card.ToolCallStyle
	StyleFunc     func() card.ToolCallStyle
}

// Card renders a compact dispatch with independent disclosure and operation
// regions. Nil state keeps details open without a disclosure control. Updates
// never toggle disclosure or scroll to end.
func Card(state *State, o Options) ui.Element {
	readSide, sideDyn := readers.Option(o.Side, o.SideFunc)
	readToolName, toolNameDyn := readers.Option(o.ToolName, o.ToolNameFunc)

	if !sideDyn && !toolNameDyn {
		if o.Side == Sent && o.ToolName != "" {
			return sentCall(state, o)
		}
		return plainCard(state, o)
	}

	isSentTool := func() bool {
		return readSide() == Sent && readToolName() != ""
	}
	host := ui.Column().Style(s.MinWidth(0), s.Width(s.Fill), s.Gap(0))
	host.Children(func() {
		ui.DynamicOn(isSentTool, func(sent bool) {
			if sent {
				sentCall(state, o)
				return
			}
			plainCard(state, o)
		})
	})
	return host
}

func plainCard(state *State, o Options) ui.Element {
	c := ui.Current()
	rawReadState := readers.Live(state, o.StateFunc)
	rawReadAttempt := readers.Live(o.Attempt, o.AttemptFunc)
	rawReadSide := readers.Live(o.Side, o.SideFunc)
	stateDyn := o.StateFunc != nil
	var stateVersion uint64
	stateMemo := ui.NewMemoFunc(func() *State {
		st := rawReadState()
		stateVersion++
		return st
	}, nil)
	readState := stateMemo.Get
	readAttempt := readCardAttempt(o)
	readObs := cardObservation(o)
	readSide, _ := readers.Option(o.Side, o.SideFunc)
	actions := cardActions(o)

	readBodyHeight, _ := readers.Option(o.BodyHeight, o.BodyHeightFunc)
	readMaxWidth, _ := readers.Option(o.MaxWidth, o.MaxWidthFunc)
	readOwnDisabled, ownDisDyn := readers.Option(o.Disabled, o.DisabledFunc)
	readContent, contentDyn := readers.SlotSource(o.Content, o.ContentFunc)
	reduced := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)

	labelsMemo := cardLabels(c, o)
	isOpenMemo := ui.NewMemo(func() bool {
		st := readState()
		return st == nil || st.IsExpanded()
	})
	readHasState := func() bool {
		return readState() != nil
	}
	descriptionMemo := ui.NewMemo(func() string {
		obs := readObs()
		l := labelsMemo.Get()
		desc := phaseLabel(obs, *l)
		if obs.Attention {
			desc += " · " + l.Waiting
		}
		if obs.Unread {
			desc += " · " + l.Unread
		}
		return desc
	})

	alive := true
	ui.OnCleanup(func() { alive = false })
	winHidden := c.WindowHidden()

	var triggerEl ui.Element
	var bodyEl ui.Element

	root := ui.Column().Role(ui.RoleGroup)
	probe := paintutil.ObserveHost(root)
	tokens := probe.Tokens()

	syncUnavailable := func() bool {
		return ui.Untrack(readOwnDisabled) || probe.IsDisabledSync()
	}

	root.Style(
		s.MinWidth(0),
		s.Gap(0),
		s.Dynamic(func() s.Attr {
			tok := *tokens.Get()
			obs := readObs()
			side := readSide()
			width := sanitizePositive(readMaxWidth(), 560)
			attrs := []s.Attr{
				s.Width(width),
				tok.PanelStyle(),
			}
			if side == Received {
				attrs = append(attrs, s.MaxWidth(s.Percent(90)), s.AlignSelf(s.End))
			} else {
				attrs = append(attrs, s.MaxWidth(s.Percent(100)), s.AlignSelf(s.Start))
			}
			switch {
			case side == Sent && obs.Phase == Failed:
				fill := tok.RestingSurface(theme.Composite(tok.Status.Danger.Surface, tok.Surface.Base))
				attrs = append(attrs, s.Background(fill), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Status.Danger.Border))
			case obs.Attention:
				fill := tok.RestingSurface(theme.Composite(tok.Status.Warning.Surface, tok.Surface.Base))
				attrs = append(attrs, s.Background(fill), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Status.Warning.Border))
			}
			return s.Of(attrs...)
		}),
	)

	// Escape collapses an expanded card when focus is inside the card and
	// returns focus to the disclosure trigger.
	root.OnKey(func(ev ui.KeyEvent) bool {
		if !alive || ev.Mods != 0 || ev.Key != ui.KeyEscape {
			return false
		}
		if syncUnavailable() {
			return false
		}
		st := stateMemo.Peek()
		if st == nil || !st.IsExpanded() {
			return false
		}
		st.SetExpanded(false)
		if triggerEl.Valid() {
			triggerEl.Focus()
		}
		return true
	})

	// Track focus inside the collapsible body before Hidden(!open) clears it so
	// programmatic collapse restores focus to the disclosure trigger.
	hadFocusInBody := false
	ui.Watch(isOpenMemo.Get, func(open, prev bool) {
		if !alive {
			return
		}
		if prev && !open && hadFocusInBody {
			hadFocusInBody = false
			if triggerEl.Valid() && !syncUnavailable() {
				triggerEl.Focus()
			}
		}
	})

	root.Children(func() {
		// Keep internal disabled on a child layer so caller root.Disabled(true) is
		// never cleared by internal DisabledFunc transitions.
		content := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(0))
		if o.Disabled || ownDisDyn {
			content.Disabled(readOwnDisabled)
		}
		content.Children(func() {
			// Summary / disclosure header.
			mountHeader := func(interactive bool) {
				var trigger ui.Element
				trigHover := ui.NewSignal(false).OwnedWrite()
				trigFocusVis := ui.NewSignal(false).OwnedWrite()
				trigPressed := ui.NewSignal(false).OwnedWrite()

				if !interactive {
					trigger = ui.Row().Role(ui.RoleGroup)
					triggerEl = ui.Element{}
				} else {
					trigger = ui.ButtonBase().Expanded(isOpenMemo.Get)
					triggerEl = trigger
					readers.WatchSnapshot(tokens.Get, func(tok, _ *theme.Tokens) {
						if trigger.Valid() && tok != nil {
							tok.ConfigureFocusRing(trigger, false)
						}
					})
					trigger.OnHover(func(in bool) {
						trigHover.Set(in)
						if !in {
							trigPressed.Set(false)
						}
					})
					trigger.OnFocus(func(in bool) {
						trigFocusVis.Set(in && trigger.FocusVisible())
						if !in {
							trigPressed.Set(false)
						}
					})
					trigger.OnPress(trigPressed.Set)
					ui.Watch(func() bool { return readOwnDisabled() || probe.Get() || winHidden.Get() }, func(blocked, _ bool) {
						if blocked {
							trigPressed.Set(false)
						}
					})
					guard := mount.GuardPress(trigger, probe, func() uint64 {
						stateMemo.Peek()
						return stateVersion
					}, readOwnDisabled)
					trigger.OnClick(func() {
						if !guard.AllowClick() {
							return
						}
						if st := stateMemo.Peek(); st != nil {
							st.SetExpanded(!st.IsExpanded())
						}
					})
				}

				trigger.Label(func() string { return readAttempt().Title }).
					Description(descriptionMemo.Get).
					Style(
						s.Width(s.Fill),
						s.MinWidth(0),
						s.MinHeight(40),
						s.Padding(10, 12),
						s.Gap(9),
						s.Align(s.Center),
						s.Dynamic(func() s.Attr {
							tok := *tokens.Get()
							attrs := []s.Attr{
								s.Radius(theme.NestedRadius(tok.Radius.Card, theme.BorderWidthBase)),
							}
							if interactive {
								attrs = append(attrs, s.Cursor(s.CursorPointer))
							}
							return s.Of(attrs...)
						}),
					)

				showFailedChip := ui.NewMemo(func() bool {
					return readSide() == Received && readObs().Phase == Failed
				})
				showAttention := ui.NewMemo(func() bool { return readObs().Attention })
				showUnread := ui.NewMemo(func() bool { return readObs().Unread })

				trigger.Children(func() {
					ui.Row().Style(s.NoShrink(true), s.Gap(4), s.Align(s.Center)).Children(func() {
						mountPhaseMark(tokens, readObs, descriptionMemo.Get, reduced, probe, readOwnDisabled)
						ui.Show(showFailedChip, func() {
							renderFailedChip(tokens, func() string { return labelsMemo.Get().Failed })
						})
						ui.Show(showAttention, func() {
							renderAttentionChip(tokens, func() string { return labelsMemo.Get().Waiting })
						})
					})

					ui.Text(func() string { return readAttempt().Title }).
						AccessHidden(true).
						Style(
							s.Grow(1),
							s.MinWidth(0),
							s.SingleLine(true),
							s.Ellipsis("…"),
							s.FontWeight(500),
							paintutil.BodySize(tokens),
						)

					ui.Show(showUnread, func() {
						ui.Box().Role(ui.RoleStatus).
							Label(func() string { return labelsMemo.Get().Unread }).
							Tooltip(func() string { return labelsMemo.Get().Unread }).
							Style(s.Width(12), s.Height(14), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).
							Children(func() {
								mountUnreadDot(tokens)
							})
					})

					if interactive {
						ui.Icon(func() *ui.SVG {
							if isOpenMemo.Get() {
								return icons.ChevronUp()
							}
							return icons.ChevronDown()
						}).AccessHidden(true).Style(
							s.Width(12),
							s.Height(12),
							s.NoShrink(true),
							s.Dynamic(func() s.Attr {
								tok := *tokens.Get()
								if trigHover.Get() || trigFocusVis.Get() || trigPressed.Get() {
									return s.TextColor(tok.Text.Primary)
								}
								return s.TextColor(tok.Text.Muted)
							}),
						)
					}
				})
			}

			if stateDyn {
				ui.DynamicOn(readHasState, mountHeader)
			} else {
				mountHeader(state != nil)
			}

			// Collapsible body (always mounted while Hidden(!open) so selection and
			// scroll position survive disclosure toggles).
			bodyEl = ui.Column().
				Hidden(func() bool { return !isOpenMemo.Get() }).
				Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8), s.Padding(0, 12, 10))
			ui.Watch(bodyEl.FocusWithin, func(within, _ bool) {
				if isOpenMemo.Peek() {
					hadFocusInBody = within
				}
			})

			bodyEl.Children(func() {
				mountDispatchBody(tokens, readState, stateDyn, readAttempt, labelsMemo.Get, readBodyHeight, readContent, contentDyn)
			})

			// Footer operations row.
			ui.Row().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Padding(0, 8, 6),
				s.Gap(4),
				s.Align(s.Center),
			).Children(func() {
				footer := newCardFooter(rawReadState, rawReadSide, rawReadAttempt, actions, probe, readOwnDisabled, reduced)
				footer.session(tokens, readAttempt, readSide, labelsMemo.Get)
				footer.copyButton(func() string { return labelsMemo.Get().Copy })
				ui.Show(func() bool {
					a := actions.Get()
					return readSide() == Received && a.Origin != "" && a.OnIntent != nil
				}, func() { footer.icon(OpenOrigin, icons.CornerUpLeft(), func() string { return actions.Get().Origin }) })
				footer.details()
			})
		})
	})

	return root
}

func mountPhaseMark(
	tokens ui.Reader[*theme.Tokens],
	readObs func() Observation,
	readDesc func() string,
	reduced ui.Reader[bool],
	probeDis ui.Reader[bool],
	readOwnDis func() bool,
) {
	ui.DynamicOn(func() bool {
		p := readObs().Phase
		return p == Running || p == Unknown || p > Canceled
	}, func(useDot bool) {
		if useDot {
			ui.Box().Style(
				s.Width(16),
				s.Height(16),
				s.NoShrink(true),
				s.Align(s.Center),
				s.Justify(s.Center),
			).Children(func() {
				theme.WithReducedMotion(readers.Func[bool](func() bool {
					r := reduced.Get()
					pd := probeDis.Get()
					od := readOwnDis()
					return r || pd || od
				}), func() {
					status.SessionStatusDot(func() status.SessionTone {
						if readObs().Phase == Running {
							return status.SessionRunning
						}
						return status.SessionUnknown
					}, status.SessionStatusOptions{
						Label: readDesc,
					})
				}).Style(s.NoShrink(true))
			})
			return
		}
		ui.Icon(func() *ui.SVG {
			switch readObs().Phase {
			case Queued:
				return icons.Clock()
			case Returned:
				return icons.CircleCheck()
			case Failed:
				return icons.CircleAlert()
			case Interrupted:
				return icons.Pause()
			case Canceled:
				return icons.CircleSlash()
			default:
				return icons.Send()
			}
		}).Role(ui.RoleStatus).Label(readDesc).Tooltip(readDesc).Style(
			s.Width(16),
			s.Height(16),
			s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				tok := *tokens.Get()
				ink := tok.Status.Neutral.Mark
				switch readObs().Phase {
				case Returned:
					ink = tok.Status.Success.Mark
				case Failed:
					ink = tok.Status.Danger.Mark
				}
				return s.TextColor(ink)
			}),
		)
	})
}

func renderAttentionChip(tokens ui.Reader[*theme.Tokens], readLabel func() string) ui.Element {
	chip := tag.Tag(readLabel, tag.Options{
		Tone:    func() tag.Tone { return tag.TagWarning },
		Variant: tag.Subtle,
		Size:    tag.TagMicro,
		Dot:     true,
	}).Role(ui.RoleStatus).Label(readLabel).Tooltip(readLabel)
	chip.Style(s.Dynamic(func() s.Attr {
		tok := *tokens.Get()
		if tok.Traits.FlatRestingSurfaces {
			return s.Background(tok.Surface.Canvas)
		}
		return s.Attr{}
	}))
	return chip
}

func renderFailedChip(tokens ui.Reader[*theme.Tokens], readLabel func() string) ui.Element {
	chip := tag.Tag(readLabel, tag.Options{
		Tone:    func() tag.Tone { return tag.TagDanger },
		Variant: tag.Subtle,
		Size:    tag.TagMicro,
	}).AccessHidden(true)
	chip.Style(s.Dynamic(func() s.Attr {
		tok := *tokens.Get()
		if tok.Traits.FlatRestingSurfaces {
			return s.Background(tok.Surface.Canvas)
		}
		return s.Attr{}
	}))
	return chip
}

type actionTarget struct {
	state       *State
	side        Side
	taskID      string
	attemptID   string
	instruction string
}

func mountUnreadDot(tokens ui.Reader[*theme.Tokens]) {
	dot := ui.Box().AccessHidden(true).Style(s.Width(5), s.Height(5))
	dot.Draw(func(p *ui.Painter, r ui.Rect) {
		tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
		ink := paintutil.PainterColor(p, tok, status.SessionUnreadColorForTokens(*tok))
		p.Fill(r, ink, min(r.W, r.H)/2)
	})
	initWatch := false
	readers.WatchSnapshot(tokens.Get, func(_, _ *theme.Tokens) {
		if initWatch && dot.Valid() {
			dot.Repaint()
		}
		initWatch = true
	})
}

type cardFooter struct {
	owner      *ui.Memo[*actionTarget]
	generation func() uint64
	actions    *ui.Memo[*Actions]
	probe      *paintutil.HostProbe
	disabled   func() bool
	reduced    ui.Reader[bool]
}

func newCardFooter(state func() *State, side func() Side, attempt func() Attempt, actions *ui.Memo[*Actions], probe *paintutil.HostProbe, disabled func() bool, reduced ui.Reader[bool]) *cardFooter {
	owner := ui.NewMemoFunc(func() *actionTarget {
		att := attempt()
		return &actionTarget{state: state(), side: side(), taskID: att.TaskID, attemptID: att.ID, instruction: att.Instruction}
	}, nil)
	return &cardFooter{owner: owner, generation: mount.OwnerGeneration(owner.Get), actions: actions, probe: probe, disabled: disabled, reduced: reduced}
}

func (f *cardFooter) style() button.Style {
	return button.Style{Variant: button.Quiet, Size: button.Small}
}

func (f *cardFooter) copyButton(readLabel func() string) {
	owner := f.owner
	style := f.style()
	style.IconOnly = true
	// Remount on identity changes. The content reader also revokes a held
	// press on a publication which restores the same instruction.
	mount.Keyed(func() actionTarget { return *owner.Get() }, func(k actionTarget) {
		button.CopyButton(readLabel, func() string {
			_ = owner.Get()
			return k.instruction
		}, button.CopyButtonOptions{
			RetainFocus: true,
			Style:       style,
		}).Disabled(f.disabled)
	})
}

func (f *cardFooter) session(tokens ui.Reader[*theme.Tokens], readAttempt func() Attempt, readSide func() Side, readLabels func() *Labels) {
	ui.DynamicOn(func() bool {
		act := f.actions.Get()
		return act.Session != "" && act.OnIntent != nil
	}, func(present bool) {
		if !present {
			ui.Box().Style(s.Grow(1))
			return
		}
		descFn := func() string {
			att := readAttempt()
			l := readLabels()
			if readSide() == Received {
				return l.From + " " + att.Source
			}
			return l.To + " " + att.Target
		}
		label := func() string { return f.actions.Get().Session }
		b := button.Button(label, button.Options{
			Style: f.style(),
			Content: func() {
				ui.Icon(func() *ui.SVG {
					if readSide() == Received {
						return icons.ArrowUpLeft()
					}
					return icons.ArrowUpRight()
				}).AccessHidden(true).Style(
					s.Width(14),
					s.Height(14),
					s.NoShrink(true),
					paintutil.MutedText(tokens),
				)
				ui.Text(func() string {
					att := readAttempt()
					if readSide() == Received {
						return att.Source
					}
					return att.Target
				}).AccessHidden(true).Style(
					s.MinWidth(0),
					s.SingleLine(true),
					s.Ellipsis("…"),
					s.Dynamic(func() s.Attr {
						tok := *tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Body), s.TextColor(tok.Text.Muted))
					}),
				)
			},
		}).Disabled(f.disabled).Description(descFn).Tooltip(descFn).Style(
			s.Grow(1),
			s.Shrink(1),
			s.MinWidth(0),
			s.Justify(s.Start),
			s.Align(s.Center),
		)

		f.bind(b, OpenSession, label)
	})
}

func (f *cardFooter) details() {
	ui.Show(func() bool {
		a := f.actions.Get()
		return a.Details != "" && a.OnIntent != nil
	}, func() { f.icon(OpenDetails, icons.PanelRightOpen(), func() string { return f.actions.Get().Details }) })
}

func (f *cardFooter) icon(kind IntentKind, icon *ui.SVG, label func() string) {
	f.bind(button.IconButton(label, icon, f.style()).Disabled(f.disabled), kind, label)
}

func (f *cardFooter) bind(b ui.Element, kind IntentKind, label func() string) {
	guard := mount.GuardPress(b, f.probe, f.generation, f.disabled)
	b.OnClick(func() {
		if !guard.AllowClick() || ui.Untrack(label) == "" {
			return
		}
		k := f.owner.Peek()
		if fn := f.actions.Peek().OnIntent; fn != nil {
			fn(Intent{TaskID: k.taskID, AttemptID: k.attemptID, Kind: kind})
		}
	})
}

func phaseLabel(o Observation, l Labels) string {
	switch o.Phase {
	case Dispatched:
		return l.Dispatched
	case Queued:
		return l.Queued
	case Running:
		return l.Running
	case Returned:
		return l.Returned
	case Failed:
		return l.Failed
	case Interrupted:
		return l.Interrupted
	case Canceled:
		return l.Canceled
	default:
		return l.Unknown
	}
}

func resolveLabels(c *ui.Context, l Labels) Labels {
	loc := i18n.ResolveLocaleIn(c)
	for _, field := range []struct {
		value *string
		key   string
	}{
		{&l.From, "taskCardFrom"},
		{&l.To, "taskCardTo"},
		{&l.Copy, "taskCardCopy"},
		{&l.Instruction, "taskCardInstruction"},
		{&l.Unread, "taskCardUnread"},
		{&l.Waiting, "taskCardWaiting"},
		{&l.Unknown, "taskCardUnknown"},
		{&l.Dispatched, "taskCardDispatched"},
		{&l.Queued, "taskCardQueued"},
		{&l.Running, "taskCardRunning"},
		{&l.Returned, "taskCardReturned"},
		{&l.Failed, "taskCardFailed"},
		{&l.Interrupted, "taskCardInterrupted"},
		{&l.Canceled, "taskCardCanceled"},
	} {
		if *field.value == "" {
			*field.value = i18n.TextFor(loc, field.key, nil)
		}
	}
	return l
}

func mountDispatchBody(
	tokens ui.Reader[*theme.Tokens],
	readState func() *State,
	stateDyn bool,
	readAttempt func() Attempt,
	readLabels func() *Labels,
	readBodyHeight func() float32,
	readContent func() readers.Slot,
	contentDyn bool,
) {
	metaMemo := ui.NewMemo(func() string {
		att := readAttempt()
		parts := make([]string, 0, 3)
		for _, value := range []string{att.Model, att.Effort, att.DispatchedAt} {
			if value != "" {
				parts = append(parts, value)
			}
		}
		return strings.Join(parts, " · ")
	})

	ui.Text(metaMemo.Get).
		Hidden(func() bool { return metaMemo.Get() == "" }).
		Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Dynamic(func() s.Attr {
				tok := *tokens.Get()
				return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
			}),
		)

	mountScroll := func(st *State) {
		scroll := ui.ScrollView().
			Label(func() string { return readLabels().Instruction }).
			Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Dynamic(func() s.Attr {
					return s.MaxHeight(sanitizePositive(readBodyHeight(), 224))
				}),
			)
		if st != nil {
			scroll.TrackScroll(st.ScrollState())
		}
		scroll.Children(func() {
			ui.Column().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.NoShrink(true),
				s.LineHeight(1.6),
				paintutil.BodySize(tokens),
			).Children(func() {
				render := func() {
					var fn func()
					readers.Untrack(func() { fn = readContent().Build })
					if fn != nil {
						fn()
						return
					}
					ui.Text(func() string { return readAttempt().Instruction }).Selectable().PreserveSpaces().Style(s.Width(s.Fill), s.MinWidth(0))
				}
				if contentDyn {
					ui.DynamicOn(func() uint64 { return readContent().Version }, func(uint64) { render() })
				} else {
					render()
				}
			})
		})
	}

	if stateDyn {
		ui.DynamicOn(readState, mountScroll)
	} else {
		var current *State
		readers.Untrack(func() { current = readState() })
		mountScroll(current)
	}
}

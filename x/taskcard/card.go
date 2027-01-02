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
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

var footerButtonStyle = button.Style{Variant: button.Quiet, Size: button.Small}

// State belongs to one attempt occurrence and window. Keep separate instances
// for sender/receiver, details and other windows. Disclosure retains Scroll.
// Native body selection can be lost on blur or collapse. Disclosure never
// acknowledges unread updates or changes host facts.
// All State methods are safe on a nil receiver and outside a window context.
type State struct {
	// Expanded holds the reactive disclosure state for the instruction body.
	Expanded *ui.Signal[bool]
	// Scroll retains the native scroll position of the instruction viewport.
	Scroll *ui.ScrollState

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

// Labels contains caller-localized UI copy. Nil or empty fields use the current
// locale. From and To precede the host-resolved identity. Status labels name
// phases; Waiting names the independent attention mark and never changes execution.
type Labels struct {
	// From overrides the localized "From" prefix preceding Attempt.Source.
	From prop.Text
	// To overrides the localized "To" prefix preceding Attempt.Target.
	To prop.Text
	// Copy overrides the localized copy-instruction button label.
	Copy prop.Text
	// Instruction overrides the localized accessible label for the instruction region.
	Instruction prop.Text
	// Unread overrides the localized unread indicator wording.
	Unread prop.Text
	// Waiting overrides the localized attention-required wording.
	Waiting prop.Text
	// Unknown overrides the localized wording for [Unknown].
	Unknown prop.Text
	// Dispatched overrides the localized wording for [Dispatched].
	Dispatched prop.Text
	// Queued overrides the localized wording for [Queued].
	Queued prop.Text
	// Running overrides the localized wording for [Running].
	Running prop.Text
	// Returned overrides the localized wording for [Returned].
	Returned prop.Text
	// Failed overrides the localized wording for [Failed].
	Failed prop.Text
	// Interrupted overrides the localized wording for [Interrupted].
	Interrupted prop.Text
	// Canceled overrides the localized wording for [Canceled].
	Canceled prop.Text
}

// Options configures one card. Attempt, Side, BodyHeight, MaxWidth, Content,
// NameWidth, and Style are mount-time configuration; remount with ui.DynamicOn
// when switching attempts or layout modes. BodyHeight defaults to 224 DIPs and
// bounds the original-text viewport. Content optionally builds rich instructions
// in that viewport synchronously; it owns selection, while copy still uses
// Instruction. MaxWidth caps the message surface, defaulting to 560 DIPs on
// plain cards. Received cards use the conversation column's trailing edge and at
// most 90 percent of its width. Disable the card via native Element.Disabled on
// the returned element or an ancestor, and control reduced motion via
// theme.WithReducedMotion or motion.Adopt.
type Options struct {
	// Attempt supplies the immutable dispatch envelope rendered by the card.
	Attempt Attempt
	// Observation supplies the live host-observed phase, attention, and unread state.
	Observation func() Observation
	// Side selects [Sent] (default) or [Received] placement and relationship wording.
	Side Side
	// Actions configures optional host navigation intents and action labels.
	Actions Actions
	// Labels overrides localized UI wording for prefixes, actions, and phases.
	Labels Labels
	// BodyHeight bounds the scrollable instruction viewport in DIPs (default 224).
	BodyHeight float32
	// MaxWidth caps the card width in DIPs (default 560 on plain cards).
	MaxWidth float32
	// Content optionally renders rich instruction content synchronously inside the viewport.
	Content func()
	// ToolName opts a sent occurrence into the shared tool row when non-empty.
	ToolName prop.Text
	// NameWidth reserves a fixed tool-name column width in DIPs to align adjacent tool rows.
	NameWidth float32
	// IconColor optionally tints the leading icon on resting sent tool rows.
	IconColor func() s.Color
	// Style selects resting framing for sent tool rows ([toolcall.Quiet] default).
	Style toolcall.Style
}

// Card renders a compact dispatch with independent disclosure and operation
// regions. Nil state keeps details open without a disclosure control. Updates
// never toggle disclosure or scroll to end.
func Card(state *State, o Options) ui.Element {
	if o.Side != Sent || o.ToolName == nil {
		return plainCard(state, o)
	}
	isSentTool := func() bool {
		return o.ToolName() != ""
	}
	host := ui.Column().Style(
		s.MinWidth(0),
		s.AlignSelf(s.Start),
		s.Gap(0),
		s.Dynamic(func() s.Attr {
			if isSentTool() {
				if uimath.FinitePositive(o.MaxWidth) {
					return s.Of(s.Width(s.Fill), s.MaxWidth(o.MaxWidth))
				}
				return s.Width(s.Fill)
			}
			return s.Of(s.Width(uimath.FinitePositiveOr(o.MaxWidth, 560)), s.MaxWidth(s.Percent(100)))
		}),
	)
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
	readObs := cardObservation(o.Observation)
	labelsMemo := cardLabels(c, o.Labels)
	expSig := state.expandedSignal()

	descriptionMemo := ui.NewMemo(func() string {
		obs := readObs()
		l := labelsMemo.Get()
		desc := phaseLabel(obs, *l)
		if obs.Attention {
			desc += " · " + l.waiting
		}
		if obs.Unread {
			desc += " · " + l.unread
		}
		return desc
	})

	alive := true
	root := ui.Column().Role(ui.RoleGroup)
	tokens := paintutil.ObserveTheme(root)
	host := observeCardHost(root)
	var pressGeneration uint64
	applyPlainRootStyle(root, tokens, o, readObs)

	var triggerEl, bodyEl ui.Element
	var escapeSettling *ui.Signal[bool]
	var bodyHidden, unmountingBody, hadBodyFocus bool
	if expSig != nil {
		escapeSettling = ui.NewSignal(false).OwnedWrite()
	}
	ui.OnCleanup(func() {
		alive = false
		unmountingBody = false
		hadBodyFocus = false
		root = ui.Element{}
		triggerEl = ui.Element{}
		bodyEl = ui.Element{}
	})

	if expSig != nil {
		var escape mount.EscapePress
		root.OnKey(func(ev ui.KeyEvent) bool {
			if !alive || ev.Mods != 0 || ev.Key != ui.KeyEscape {
				return false
			}
			if host.blocked(true) {
				return false
			}
			if ev.Repeat {
				return expSig.Peek()
			}
			pressGeneration++
			if !expSig.Peek() {
				return false
			}
			escape.Take()
			escapeSettling.Set(true)
			state.SetExpanded(false)
			blockedAfter := host.blocked(true)
			if !alive {
				return true
			}
			if expSig.Peek() {
				escapeSettling.Set(false)
				return true
			}
			inCard := root.Valid() && ui.Untrack(root.FocusWithin)
			inBody := hadBodyFocus && !c.FocusInOverlay() && !ui.Untrack(c.Root().FocusWithin)
			hadBodyFocus = false
			escapeSettling.Set(false)
			blockedAfter = host.blocked(true) || blockedAfter
			if !alive || expSig.Peek() || blockedAfter || !triggerEl.Valid() {
				return true
			}
			if inCard || inBody {
				triggerEl.Focus(ui.FocusOptions{PreventScroll: true})
			}
			return true
		})
		escape.Bind(root)
	}

	sessionHandoff := mount.HandoffOnRemoval{PreventScroll: true}
	root.Children(func() {
		triggerEl = mountPlainHeader(state, expSig, o, tokens, readObs, labelsMemo.Get, descriptionMemo.Get, host, &pressGeneration)
		if triggerEl.Valid() {
			sessionHandoff.Bind(triggerEl)
		}

		bodyEl = ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8), s.Padding(0, 12, 10))
		if expSig != nil {
			collapsed := func() bool {
				hide := !expSig.Get() && !escapeSettling.Get()
				bodyHidden = hide
				return hide
			}
			bodyEl.Hidden(collapsed).Disabled(collapsed)
			readers.WatchBool(expSig.Get, func(next, prev bool) {
				if alive && prev && !next {
					unmountingBody = true
				}
			})
		}
		bodyEl.Children(func() {
			mountDispatchBody(tokens, state, o, labelsMemo.Get)
		})

		ui.Row().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Padding(0, 8, 6),
			s.Gap(4),
			s.Align(s.Center),
		).Children(func() {
			mountPlainSessionAction(tokens, o, labelsMemo.Get, host, &sessionHandoff)
			copyBtn := mountCopyButton(o.Attempt.Instruction, func() string { return labelsMemo.Get().copy })
			if !triggerEl.Valid() {
				sessionHandoff.Bind(copyBtn)
			}
			if o.Side == Received && o.Actions.Origin != nil && o.Actions.OnIntent != nil {
				mountIntentIcon(o.Attempt, o.Actions.OnIntent, OpenOrigin, icons.CornerUpLeft(), o.Actions.Origin, host)
			}
			if o.Actions.Details != nil && o.Actions.OnIntent != nil {
				mountIntentIcon(o.Attempt, o.Actions.OnIntent, OpenDetails, icons.PanelRightOpen(), o.Actions.Details, host)
			}
		})
	})

	if expSig != nil {
		bindPlainDisclosureFocus(c, expSig, escapeSettling, bodyEl, triggerEl, host, &alive, &bodyHidden, &unmountingBody, &hadBodyFocus)
	}
	return root
}

func bindPlainDisclosureFocus(
	c *ui.Context,
	open, escapeSettling *ui.Signal[bool],
	body, trigger ui.Element,
	host *cardHost,
	alive, bodyHidden, unmountingBody, hadBodyFocus *bool,
) {
	*hadBodyFocus = body.Valid() && open.Peek() && ui.Untrack(body.FocusWithin)
	if body.Valid() {
		readers.WatchBool(body.FocusWithin, func(in, _ bool) {
			if !*alive {
				return
			}
			if open.Peek() {
				*hadBodyFocus = in
			}
		})
		// A host Watch can blur body outside collapse hiding or content unmount.
		body.OnFocusLeave(func() {
			if !*bodyHidden && !*unmountingBody {
				*hadBodyFocus = false
			}
		})
	}
	readers.WatchBool(open.Get, func(next, prev bool) {
		*unmountingBody = false
		if !*alive {
			return
		}
		if prev && !next {
			if escapeSettling.Peek() {
				return
			}
			lostFocus := *hadBodyFocus && !c.FocusInOverlay() && !ui.Untrack(c.Root().FocusWithin)
			inBody := body.Valid() && ui.Untrack(body.FocusWithin) || lostFocus
			*hadBodyFocus = false
			if !inBody || !trigger.Valid() {
				return
			}
			if host.syncDisabled() || host.gate.Peek().Hidden {
				return
			}
			trigger.Focus(ui.FocusOptions{PreventScroll: true})
			return
		}
		if next && body.Valid() {
			*hadBodyFocus = ui.Untrack(body.FocusWithin)
		}
	})
}

func applyPlainRootStyle(root ui.Element, tokens ui.Reader[*theme.Tokens], o Options, readObs func() Observation) {
	width := uimath.FinitePositiveOr(o.MaxWidth, 560)
	alignAttr := s.Of(s.MaxWidth(s.Percent(100)), s.AlignSelf(s.Start))
	if o.Side == Received {
		alignAttr = s.Of(s.MaxWidth(s.Percent(90)), s.AlignSelf(s.End))
	}
	if o.Observation == nil {
		root.Style(s.MinWidth(0), s.Gap(0), s.Width(width), alignAttr, paintutil.Panel(tokens))
		return
	}
	root.Style(
		s.MinWidth(0),
		s.Gap(0),
		s.Width(width),
		alignAttr,
		s.Dynamic(func() s.Attr {
			tok := *tokens.Get()
			obs := readObs()
			switch {
			case o.Side == Sent && obs.Phase == Failed:
				fill := tok.RestingSurface(theme.Composite(tok.Status.Danger.Surface, tok.Surface.Base))
				return s.Of(tok.PanelStyle(), s.Background(fill), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Status.Danger.Border))
			case obs.Attention:
				fill := tok.RestingSurface(theme.Composite(tok.Status.Warning.Surface, tok.Surface.Base))
				return s.Of(tok.PanelStyle(), s.Background(fill), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Status.Warning.Border))
			default:
				return tok.PanelStyle()
			}
		}),
	)
}

func mountPlainHeader(
	state *State,
	expSig *ui.Signal[bool],
	o Options,
	tokens ui.Reader[*theme.Tokens],
	readObs func() Observation,
	readLabels func() *resolvedLabels,
	readDesc func() string,
	host *cardHost,
	pressGeneration *uint64,
) ui.Element {
	interactive := expSig != nil
	var trigger ui.Element
	trigHover := ui.NewSignal(false).OwnedWrite()
	trigFocusVis := ui.NewSignal(false).OwnedWrite()
	trigPressed := ui.NewSignal(false).OwnedWrite()

	if !interactive {
		trigger = ui.Row().Role(ui.RoleGroup)
	} else {
		trigger = ui.ButtonBase().Expanded(expSig.Get)
		trigger.OnKey(mount.RepeatActivation)
		paintutil.BindFocusRing(trigger, tokens, nil)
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
		mount.ObservePress(trigger, trigPressed.Set)
		readers.WatchBool(func() bool { return host.unavailable() }, func(blocked, _ bool) {
			if blocked {
				*pressGeneration++
				trigPressed.Set(false)
			}
		})
		blocked := mount.GuardTargetRelease(trigger, func() func() bool {
			generation := *pressGeneration
			expanded := expSig.Peek()
			return func() bool { return generation == *pressGeneration && expanded == expSig.Peek() }
		})
		trigger.OnClick(func() {
			if blocked() || host.blocked(false) {
				return
			}
			state.SetExpanded(!state.IsExpanded())
		})
		trigger.Style(
			s.Cursor(s.CursorPointer),
			s.Background(func() s.Color {
				tok := tokens.Get()
				switch {
				case host.disabled.Get():
					return s.Transparent
				case trigPressed.Get():
					return tok.Surface.Pressed
				case trigHover.Get():
					return tok.Surface.Hover
				default:
					return s.Transparent
				}
			}),
			s.Disabled(s.Background(s.Transparent), s.Cursor(s.CursorDefault)),
		)
	}

	trigger.Label(o.Attempt.Title).
		Description(readDesc).
		Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.MinHeight(40),
			s.Padding(10, 12),
			s.Gap(9),
			s.Align(s.Center),
			s.Radius(func() float32 {
				return theme.NestedRadius(tokens.Get().Radius.Card, theme.BorderWidthBase)
			}),
		)

	showFailedChip := ui.NewMemo(func() bool {
		return o.Side == Received && readObs().Phase == Failed
	})
	showAttention := ui.NewMemo(func() bool { return readObs().Attention })
	showUnread := ui.NewMemo(func() bool { return readObs().Unread })

	trigger.Children(func() {
		ui.Row().Style(s.MinWidth(0), s.Gap(4), s.Align(s.Center)).Children(func() {
			mountPhaseMark(tokens, readObs, readDesc)
			ui.Show(showFailedChip, func() {
				renderFailedChip(tokens, func() string { return readLabels().failed })
			})
			ui.Show(showAttention, func() {
				renderAttentionChip(tokens, func() string { return readLabels().waiting }).Style(s.NoShrink(false), s.MinWidth(34))
			})
		})

		ui.Text(o.Attempt.Title).
			AccessHidden(true).Tooltip(o.Attempt.Title).
			Style(
				s.Grow(1),
				s.MinWidth(s.Percent(12)),
				s.SingleLine(true),
				s.Ellipsis("…"),
				s.FontWeight(500),
				paintutil.BodySize(tokens),
			)

		ui.Show(showUnread, func() {
			mountUnreadIndicator(tokens, readLabels)
		})

		if interactive {
			ui.Icon(func() *ui.SVG {
				if expSig.Get() {
					return icons.ChevronUp()
				}
				return icons.ChevronDown()
			}).AccessHidden(true).Style(
				s.Width(12),
				s.Height(12),
				s.NoShrink(true),
				s.TextColor(func() s.Color {
					tok := tokens.Get()
					if trigHover.Get() || trigFocusVis.Get() || trigPressed.Get() {
						return tok.Text.Primary
					}
					return tok.Text.Muted
				}),
			)
		}
	})

	if !interactive {
		return ui.Element{}
	}
	return trigger
}

func mountPhaseMark(tokens ui.Reader[*theme.Tokens], readObs func() Observation, readDesc func() string) {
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
				session.StatusDot(func() session.Tone {
					if readObs().Phase == Running {
						return session.Running
					}
					return session.Unknown
				}, session.StatusOptions{
					Label: readDesc,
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
			s.TextColor(func() s.Color {
				tok := tokens.Get()
				switch readObs().Phase {
				case Returned:
					return tok.Status.Success.Mark
				case Failed:
					return tok.Status.Danger.Mark
				default:
					return tok.Status.Neutral.Mark
				}
			}),
		)
	})
}

func renderAttentionChip(tokens ui.Reader[*theme.Tokens], readLabel func() string) ui.Element {
	chip := tag.Tag(readLabel, tag.Options{
		Tone:    func() tag.Tone { return tag.Warning },
		Variant: tag.Subtle,
		Size:    tag.Micro,
		Dot:     true,
	}).Role(ui.RoleStatus).Label(readLabel).Tooltip(readLabel)
	chip.Style(s.Background(func() s.Color {
		tok := tokens.Get()
		return tok.RestingSurface(tok.Status.Warning.Surface)
	}))
	return chip
}

func renderFailedChip(tokens ui.Reader[*theme.Tokens], readLabel func() string) ui.Element {
	chip := tag.Tag(readLabel, tag.Options{
		Tone:    func() tag.Tone { return tag.Danger },
		Variant: tag.Subtle,
		Size:    tag.Micro,
	}).AccessHidden(true).Tooltip(readLabel)
	chip.Style(s.NoShrink(false), s.MinWidth(24), s.Background(func() s.Color {
		tok := tokens.Get()
		return tok.RestingSurface(tok.Status.Danger.Surface)
	}))
	return chip
}

func mountUnreadIndicator(tokens ui.Reader[*theme.Tokens], readLabels func() *resolvedLabels) {
	unreadLabel := func() string { return readLabels().unread }
	ui.Box().Role(ui.RoleStatus).
		Label(unreadLabel).
		Tooltip(unreadLabel).
		Style(s.Width(12), s.Height(14), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).
		Children(func() {
			mountUnreadDot(tokens)
		})
}

func mountUnreadDot(tokens ui.Reader[*theme.Tokens]) {
	dot := ui.Box().AccessHidden(true).Style(s.Width(5), s.Height(5))
	alive := true
	ui.OnCleanup(func() {
		alive = false
		dot = ui.Element{}
	})
	dot.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
		ink := paintutil.PainterColor(p, tok, session.UnreadColor(tok))
		p.Fill(r, ink, min(r.W, r.H)/2)
	})
	bindTokenRepaint(dot, &alive, tokens)
}

func mountCopyButton(instruction string, readLabel func() string) ui.Element {
	style := footerButtonStyle
	style.IconOnly = true
	return button.CopyButton(readLabel, instruction, button.CopyButtonOptions{
		RetainFocus: true,
		Style:       style,
	})
}

func mountPlainSessionAction(
	tokens ui.Reader[*theme.Tokens],
	o Options,
	readLabels func() *resolvedLabels,
	host *cardHost,
	handoff *mount.HandoffOnRemoval,
) {
	if o.Actions.Session == nil || o.Actions.OnIntent == nil {
		ui.Box().Style(s.Grow(1))
		return
	}
	ui.DynamicOn(func() bool {
		return o.Actions.Session() != ""
	}, func(present bool) {
		if !present {
			ui.Box().Style(s.Grow(1))
			return
		}
		icon := icons.ArrowUpRight()
		endpoint := o.Attempt.Target
		if o.Side == Received {
			icon = icons.ArrowUpLeft()
			endpoint = o.Attempt.Source
		}
		descFn := func() string {
			l := readLabels()
			if o.Side == Received {
				return l.from + " " + endpoint
			}
			return l.to + " " + endpoint
		}
		b := button.Button(o.Actions.Session, button.Options{
			Style: footerButtonStyle,
			Content: func() {
				ui.Icon(icon).AccessHidden(true).Style(
					s.Width(14),
					s.Height(14),
					s.NoShrink(true),
					paintutil.MutedText(tokens),
				)
				ui.Text(endpoint).AccessHidden(true).Style(
					s.MinWidth(0),
					s.SingleLine(true),
					s.Ellipsis("…"),
					paintutil.MutedBody(tokens),
				)
			},
		}).Tooltip(descFn).Style(
			s.Grow(1),
			s.Shrink(1),
			s.MinWidth(0),
			s.Justify(s.Start),
			s.Align(s.Center),
		)
		bindIntentClick(b, o.Attempt, o.Actions.OnIntent, OpenSession, o.Actions.Session, host)
		if handoff != nil {
			handoff.Watch(b)
		}
	})
}

func mountIntentIcon(
	att Attempt,
	onIntent func(Intent),
	kind IntentKind,
	icon *ui.SVG,
	label prop.Text,
	host *cardHost,
) {
	ui.Show(func() bool { return label() != "" }, func() {
		b := button.IconButton(label, icon, footerButtonStyle)
		bindIntentClick(b, att, onIntent, kind, label, host)
	})
}

func bindIntentClick(
	b ui.Element,
	att Attempt,
	onIntent func(Intent),
	kind IntentKind,
	label prop.Text,
	host *cardHost,
) {
	mount.BindAvailableClick(b, func() bool { return host.unavailable() }, func() {
		if host.blocked(false) || readers.PeekText(label) == "" {
			return
		}
		onIntent(Intent{TaskID: att.TaskID, AttemptID: att.ID, Kind: kind})
	})
}

func phaseLabel(o Observation, l resolvedLabels) string {
	switch o.Phase {
	case Dispatched:
		return l.dispatched
	case Queued:
		return l.queued
	case Running:
		return l.running
	case Returned:
		return l.returned
	case Failed:
		return l.failed
	case Interrupted:
		return l.interrupted
	case Canceled:
		return l.canceled
	default:
		return l.unknown
	}
}

func resolveLabels(c *ui.Context, l Labels) resolvedLabels {
	loc := i18n.ResolveLocaleIn(c)
	pick := func(t prop.Text, key string) string {
		if v := prop.ReadText(t); v != "" {
			return v
		}
		return i18n.TextFor(loc, key, nil)
	}
	return resolvedLabels{
		from:        pick(l.From, "taskCardFrom"),
		to:          pick(l.To, "taskCardTo"),
		copy:        pick(l.Copy, "taskCardCopy"),
		instruction: pick(l.Instruction, "taskCardInstruction"),
		unread:      pick(l.Unread, "taskCardUnread"),
		waiting:     pick(l.Waiting, "taskCardWaiting"),
		unknown:     pick(l.Unknown, "taskCardUnknown"),
		dispatched:  pick(l.Dispatched, "taskCardDispatched"),
		queued:      pick(l.Queued, "taskCardQueued"),
		running:     pick(l.Running, "taskCardRunning"),
		returned:    pick(l.Returned, "taskCardReturned"),
		failed:      pick(l.Failed, "taskCardFailed"),
		interrupted: pick(l.Interrupted, "taskCardInterrupted"),
		canceled:    pick(l.Canceled, "taskCardCanceled"),
	}
}

func mountDispatchBody(
	tokens ui.Reader[*theme.Tokens],
	state *State,
	o Options,
	readLabels func() *resolvedLabels,
) {
	parts := make([]string, 0, 3)
	for _, value := range []string{o.Attempt.Model, o.Attempt.Effort, o.Attempt.DispatchedAt} {
		if value != "" {
			parts = append(parts, value)
		}
	}
	if len(parts) > 0 {
		ui.Text(strings.Join(parts, " · ")).Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			paintutil.MutedCaption(tokens),
		)
	}

	scroll := ui.ScrollView().
		Label(func() string { return readLabels().instruction }).
		Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.MaxHeight(uimath.FinitePositiveOr(o.BodyHeight, 224)),
		)
	if state != nil {
		scroll.TrackScroll(state.ScrollState())
	}
	scroll.Children(func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.NoShrink(true),
			s.LineHeight(1.6),
			paintutil.BodySize(tokens),
		).Children(func() {
			if o.Content != nil {
				o.Content()
				return
			}
			ui.Text(o.Attempt.Instruction).Selectable().PreserveSpaces().Style(s.Width(s.Fill), s.MinWidth(0))
		})
	})
}

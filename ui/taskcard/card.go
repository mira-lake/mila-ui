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
	rawReadState := o.StateFunc
	if rawReadState == nil {
		rawReadState = func() *State { return state }
	}
	rawReadAttempt := o.AttemptFunc
	if rawReadAttempt == nil {
		rawReadAttempt = func() Attempt { return o.Attempt }
	}
	rawReadSide := o.SideFunc
	if rawReadSide == nil {
		rawReadSide = func() Side { return o.Side }
	}
	stateDyn := o.StateFunc != nil
	stateVersioned := mount.TrackOwner(rawReadState)
	readState := ui.NewMemo(func() *State { return stateVersioned.Get().Value }).Get
	readAttempt, _ := readers.Option(o.Attempt, o.AttemptFunc)
	readObs, _ := readers.Option(o.Observation, o.ObservationFunc)
	readSide, _ := readers.Option(o.Side, o.SideFunc)
	readActions, _ := readers.Replace(o.Actions, o.ActionsFunc)
	readLabelsRaw, _ := readers.Option(o.Labels, o.LabelsFunc)
	readBodyHeight, _ := readers.Option(o.BodyHeight, o.BodyHeightFunc)
	readMaxWidth, _ := readers.Option(o.MaxWidth, o.MaxWidthFunc)
	readOwnDisabled, ownDisDyn := readers.Option(o.Disabled, o.DisabledFunc)
	readContent, contentDyn := readers.SlotSource(o.Content, o.ContentFunc)
	reduced := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)

	labelsMemo := ui.NewMemo(func() Labels {
		return resolveLabels(c, readLabelsRaw())
	})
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
		desc := phaseLabel(obs, l)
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

	var probeOwnDis func() bool
	if ownDisDyn {
		probeOwnDis = readOwnDisabled
	}
	root := ui.Column().Role(ui.RoleGroup)
	probe := attachHostProbe(c, root, probeOwnDis)
	tokens := probe.Tokens()

	syncUnavailable := func() bool {
		return ui.Untrack(readOwnDisabled) || probe.SyncDisabled()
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
		st := ui.Untrack(readState)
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
				trigAlive := true
				ui.OnCleanup(func() { trigAlive = false })

				if !interactive {
					trigger = ui.Row().Role(ui.RoleGroup)
					triggerEl = ui.Element{}
				} else {
					trigger = ui.ButtonBase().Expanded(isOpenMemo.Get)
					triggerEl = trigger
					ui.Watch(tokens.Get, func(tok, _ *theme.Tokens) {
						if trigAlive && trigger.Valid() && tok != nil {
							tok.ConfigureFocusRing(trigger, false)
						}
					})
					trigger.OnHover(func(in bool) {
						if !trigAlive {
							return
						}
						if trigHover.Peek() != in {
							trigHover.Set(in)
						}
						if !in && trigPressed.Peek() {
							trigPressed.Set(false)
						}
					})
					trigger.OnFocus(func(in bool) {
						if !trigAlive {
							return
						}
						fv := in && trigger.Valid() && trigger.FocusVisible()
						if trigFocusVis.Peek() != fv {
							trigFocusVis.Set(fv)
						}
						if !in && trigPressed.Peek() {
							trigPressed.Set(false)
						}
					})
					ui.Watch(func() bool {
						own := readOwnDisabled()
						anc := probe.Disabled().Get()
						hid := winHidden.Get()
						return own || anc || hid
					}, func(unavail, _ bool) {
						if trigAlive && unavail && trigPressed.Peek() {
							trigPressed.Set(false)
						}
					})
					mount.BindOwnerClick(trigger, &trigAlive, stateVersioned,
						func(st *State) bool { return st != nil },
						func(st *State) {
							st.SetExpanded(!st.IsExpanded())
						},
						mount.ClickOptions{Unavailable: syncUnavailable,
							Pressed: func(on bool) {
								if trigAlive && trigPressed.Peek() != on {
									trigPressed.Set(on)
								}
							}},
					)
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
						mountPhaseMark(tokens, readObs, descriptionMemo.Get, reduced, probe.Disabled(), readOwnDisabled)
						ui.Show(showFailedChip.Get, func() {
							renderFailedChip(tokens, func() string { return labelsMemo.Get().Failed })
						})
						ui.Show(showAttention.Get, func() {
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
							s.Dynamic(func() s.Attr {
								return s.FontSize(tokens.Get().Typography.Body)
							}),
						)

					ui.Show(showUnread.Get, func() {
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
			ui.Watch(func() bool {
				return bodyEl.FocusWithin()
			}, func(within, _ bool) {
				if within && ui.Untrack(isOpenMemo.Get) {
					hadFocusInBody = true
				} else if !within && ui.Untrack(isOpenMemo.Get) {
					hadFocusInBody = false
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
				mountSessionAction(tokens, &alive, rawReadState, readAttempt, rawReadAttempt, readSide, rawReadSide, readActions, labelsMemo.Get, reduced, readOwnDisabled, syncUnavailable)
				mountGuardedCopyButton(c, &alive, rawReadState, rawReadSide, rawReadAttempt, func() string { return labelsMemo.Get().Copy }, reduced, readOwnDisabled, probe, syncUnavailable)
				showOrigin := ui.NewMemo(func() bool {
					return readSide() == Received && readActions().Origin != "" && readActions().OnIntent != nil
				})
				ui.Show(showOrigin.Get, func() {
					mountIntentAction(&alive, OpenOrigin, rawReadState, rawReadSide, rawReadAttempt, readActions, func() string { return readActions().Origin }, reduced, readOwnDisabled, syncUnavailable)
				})
				showDetails := ui.NewMemo(func() bool {
					return readActions().Details != "" && readActions().OnIntent != nil
				})
				ui.Show(showDetails.Get, func() {
					mountIntentAction(&alive, OpenDetails, rawReadState, rawReadSide, rawReadAttempt, readActions, func() string { return readActions().Details }, reduced, readOwnDisabled, syncUnavailable)
				})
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
				status.SessionStatusDot(status.SessionStatusOptions{
					ToneFunc: func() status.SessionTone {
						if readObs().Phase == Running {
							return status.SessionRunning
						}
						return status.SessionUnknown
					},
					LabelFunc: readDesc,
					ReduceMotionFunc: func() bool {
						r := reduced.Get()
						pd := probeDis.Get()
						od := readOwnDis()
						return r || pd || od
					},
				})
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
		Tone:    tag.TagWarning,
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
		Tone:    tag.TagDanger,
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

type intentKey struct {
	state     *State
	side      Side
	taskID    string
	attemptID string
	kind      IntentKind
}

type copyIdentityKey struct {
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
	ui.Watch(tokens.Get, func(_, _ *theme.Tokens) {
		if initWatch && dot.Valid() {
			dot.Repaint()
		}
		initWatch = true
	})
}

func mountGuardedCopyButton(
	c *ui.Context,
	alive *bool,
	readState func() *State,
	readSide func() Side,
	readAttempt func() Attempt,
	readLabel func() string,
	reduced ui.Reader[bool],
	readOwnDisabled func() bool,
	probe *hostProbe,
	syncUnavailable func() bool,
) {
	copyOwnerVer := mount.TrackOwner(func() copyIdentityKey {
		st := readState()
		side := readSide()
		att := readAttempt()
		return copyIdentityKey{
			state:       st,
			side:        side,
			taskID:      att.TaskID,
			attemptID:   att.ID,
			instruction: att.Instruction,
		}
	})
	mount.Keyed(func() copyIdentityKey {
		return copyOwnerVer.Get().Value
	}, func(k copyIdentityKey) {
		copyAlive := true
		ui.OnCleanup(func() { copyAlive = false })

		var (
			primaryDown   bool
			pressSnap     mount.Owner[copyIdentityKey]
			fromPointer   bool
			commitSnap    mount.Owner[copyIdentityKey]
			releaseDenied bool
		)

		wrap := ui.Box().DimDisabled(false)
		wrap.ObserveInput(func(in ui.InputEvent) {
			if !copyAlive || !*alive {
				return
			}
			switch in.Kind {
			case ui.InputKeyDown:
				releaseDenied = false
				fromPointer = false
				primaryDown = false
			case ui.InputPointerDown:
				if in.Button == 0 {
					snapNow := ui.Untrack(copyOwnerVer.Get)
					if syncUnavailable() {
						primaryDown = false
						return
					}
					primaryDown = true
					pressSnap = snapNow
					releaseDenied = false
					fromPointer = false
				} else {
					primaryDown = false
					fromPointer = false
				}
			case ui.InputPointerUp:
				if in.Canceled {
					primaryDown = false
					fromPointer = false
					releaseDenied = false
					return
				}
				if in.Button == 0 {
					liveSnap := ui.Untrack(copyOwnerVer.Get)
					stale := !primaryDown || liveSnap != pressSnap || syncUnavailable()
					primaryDown = false
					if stale {
						releaseDenied = true
						fromPointer = false
						c.Post(func() {
							if copyAlive {
								releaseDenied = false
							}
						})
					} else {
						releaseDenied = false
						fromPointer = true
						commitSnap = pressSnap
						c.Post(func() {
							if copyAlive {
								fromPointer = false
							}
						})
					}
				}
			}
		})

		wrap.Children(func() {
			button.CopyButton(
				readLabel,
				k.instruction,
				button.CopyButtonOptions{
					RetainFocus: true,
					Style: button.Style{
						Variant:  button.Quiet,
						Size:     button.Small,
						IconOnly: true,
						DisabledFunc: func() bool {
							own := readOwnDisabled()
							anc := probe != nil && probe.Disabled().Get()
							syncDis := probe != nil && probe.SyncDisabled()
							if syncDis {
								primaryDown = false
							}
							if own || anc || syncDis || releaseDenied {
								return true
							}
							if fromPointer && ui.Untrack(copyOwnerVer.Get) != commitSnap {
								return true
							}
							return false
						},
						ReduceMotionFunc: reduced.Get,
					},
				},
			)
		})
	})
}

func mountSessionAction(
	tokens ui.Reader[*theme.Tokens],
	alive *bool,
	rawReadState func() *State,
	readAttempt func() Attempt,
	rawReadAttempt func() Attempt,
	readSide func() Side,
	rawReadSide func() Side,
	readActions func() Actions,
	readLabels func() Labels,
	reduced ui.Reader[bool],
	readOwnDis func() bool,
	syncUnavailable func() bool,
) {
	ui.DynamicOn(func() bool {
		act := readActions()
		return act.Session != "" && act.OnIntent != nil
	}, func(present bool) {
		if !present {
			ui.Box().Style(s.Grow(1))
			return
		}
		btnAlive := true
		ui.OnCleanup(func() { btnAlive = false })
		descFn := func() string {
			att := readAttempt()
			l := readLabels()
			if readSide() == Received {
				return l.From + " " + att.Source
			}
			return l.To + " " + att.Target
		}
		b := button.Button(func() string { return readActions().Session }, button.Options{
			Style: button.Style{
				Variant:          button.Quiet,
				Size:             button.Small,
				DisabledFunc:     readOwnDis,
				ReduceMotionFunc: reduced.Get,
			},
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
					s.Dynamic(func() s.Attr {
						return s.TextColor(tokens.Get().Text.Muted)
					}),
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
		}).Description(descFn).Tooltip(descFn).Style(
			s.Grow(1),
			s.Shrink(1),
			s.MinWidth(0),
			s.Justify(s.Start),
			s.Align(s.Center),
		)

		ownerVer := mount.TrackOwner(func() intentKey {
			st := rawReadState()
			side := rawReadSide()
			att := rawReadAttempt()
			return intentKey{
				state:     st,
				side:      side,
				taskID:    att.TaskID,
				attemptID: att.ID,
				kind:      OpenSession,
			}
		})
		mount.BindOwnerClick(b, &btnAlive, ownerVer,
			func(intentKey) bool {
				act := ui.Untrack(readActions)
				return *alive && act.Session != "" && act.OnIntent != nil
			},
			func(k intentKey) {
				if act := ui.Untrack(readActions); act.Session != "" && act.OnIntent != nil {
					act.OnIntent(Intent{TaskID: k.taskID, AttemptID: k.attemptID, Kind: k.kind})
				}
			},
			mount.ClickOptions{Unavailable: syncUnavailable},
		)
	})
}

func mountIntentAction(
	alive *bool,
	kind IntentKind,
	readState func() *State,
	readSide func() Side,
	readAttempt func() Attempt,
	readActions func() Actions,
	readLabel func() string,
	reduced ui.Reader[bool],
	readOwnDis func() bool,
	syncUnavailable func() bool,
) {
	icon := icons.ArrowUpRight()
	switch kind {
	case OpenOrigin:
		icon = icons.CornerUpLeft()
	case OpenDetails:
		icon = icons.PanelRightOpen()
	}
	btnAlive := true
	ui.OnCleanup(func() { btnAlive = false })
	b := button.IconButton(readLabel, icon, button.Style{
		Variant:          button.Quiet,
		Size:             button.Small,
		DisabledFunc:     readOwnDis,
		ReduceMotionFunc: reduced.Get,
	})
	ownerVer := mount.TrackOwner(func() intentKey {
		st := readState()
		side := readSide()
		att := readAttempt()
		return intentKey{
			state:     st,
			side:      side,
			taskID:    att.TaskID,
			attemptID: att.ID,
			kind:      kind,
		}
	})
	mount.BindOwnerClick(b, &btnAlive, ownerVer,
		func(intentKey) bool {
			act := ui.Untrack(readActions)
			return *alive && ui.Untrack(readLabel) != "" && act.OnIntent != nil
		},
		func(k intentKey) {
			if act := ui.Untrack(readActions); ui.Untrack(readLabel) != "" && act.OnIntent != nil {
				act.OnIntent(Intent{TaskID: k.taskID, AttemptID: k.attemptID, Kind: k.kind})
			}
		},
		mount.ClickOptions{Unavailable: syncUnavailable},
	)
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
	readLabels func() Labels,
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
				s.Dynamic(func() s.Attr {
					return s.FontSize(tokens.Get().Typography.Body)
				}),
			).Children(func() {
				if contentDyn {
					ui.DynamicOn(func() uint64 { return readContent().Version }, func(ver uint64) {
						if ver != 0 {
							if fn := ui.Untrack(readContent).Build; fn != nil {
								fn()
								return
							}
						}
						ui.Text(func() string { return readAttempt().Instruction }).
							Selectable().
							PreserveSpaces().
							Style(s.Width(s.Fill), s.MinWidth(0))
					})
				} else if slot := ui.Untrack(readContent); slot.Build != nil {
					slot.Build()
				} else {
					ui.Text(func() string { return readAttempt().Instruction }).
						Selectable().
						PreserveSpaces().
						Style(s.Width(s.Fill), s.MinWidth(0))
				}
			})
		})
	}

	if stateDyn {
		ui.DynamicOn(readState, mountScroll)
	} else {
		mountScroll(ui.Untrack(readState))
	}
}

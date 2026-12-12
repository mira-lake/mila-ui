package taskcard

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const dispatchTraceDuration = 740 * time.Millisecond

type dispatchSignal struct {
	seen  bool
	phase Phase
	start time.Time
}

type sentIdentityKey struct {
	state     *State
	taskID    string
	attemptID string
	targetID  string
}

func sentCall(state *State, o Options) ui.Element {
	c := ui.Current()
	rawReadState := o.StateFunc
	if rawReadState == nil {
		rawReadState = func() *State { return state }
	}
	rawReadAttempt := o.AttemptFunc
	if rawReadAttempt == nil {
		rawReadAttempt = func() Attempt { return o.Attempt }
	}
	stateDyn := o.StateFunc != nil
	attemptDyn := o.AttemptFunc != nil
	sentOwnerVer := mount.TrackOwner(func() sentIdentityKey {
		st := rawReadState()
		att := rawReadAttempt()
		return sentIdentityKey{
			state:     st,
			taskID:    att.TaskID,
			attemptID: att.ID,
			targetID:  att.TargetID,
		}
	})
	sentKeyMemo := ui.NewMemo(func() sentIdentityKey {
		return sentOwnerVer.Get().Value
	})
	readState := ui.NewMemo(func() *State { return sentKeyMemo.Get().state }).Get
	readAttempt, _ := readers.Option(o.Attempt, o.AttemptFunc)
	readObs, obsDyn := readers.Option(o.Observation, o.ObservationFunc)
	readActions, actionsDyn := readers.Replace(o.Actions, o.ActionsFunc)
	readLabelsRaw, _ := readers.Option(o.Labels, o.LabelsFunc)
	readBodyHeight, _ := readers.Option(o.BodyHeight, o.BodyHeightFunc)
	readMaxWidth, maxWDyn := readers.Option(o.MaxWidth, o.MaxWidthFunc)
	readOwnDisabled, ownDisDyn := readers.Option(o.Disabled, o.DisabledFunc)
	readContent, contentDyn := readers.SlotSource(o.Content, o.ContentFunc)
	readToolName, _ := readers.Option(o.ToolName, o.ToolNameFunc)
	readNameWidth, _ := readers.Option(o.NameWidth, o.NameWidthFunc)
	readIconColor, _ := readers.Option(o.IconColor, o.IconColorFunc)
	readStyle, _ := readers.Option(o.Style, o.StyleFunc)
	reduced := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)

	tokensBase := theme.TokensOf()
	initOv := paintutil.InitialThemeOverride(tokensBase.Peek())
	overrideSig := ui.NewSignal[*ui.Theme](initOv).OwnedWrite()
	tokens := ui.NewMemo(func() *theme.Tokens {
		base := tokensBase.Get()
		if ov := overrideSig.Get(); ov != nil {
			return theme.TokensPtrFor(ov)
		}
		return base
	})

	labelsMemo := ui.NewMemo(func() Labels {
		return resolveLabels(c, readLabelsRaw())
	})

	alive := true
	ui.OnCleanup(func() { alive = false })

	root := ui.Box().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.AlignSelf(s.Start),
	)
	if maxWDyn {
		root.Style(s.Dynamic(func() s.Attr {
			mw := readMaxWidth()
			if mw > 0 && !math.IsNaN(float64(mw)) && !math.IsInf(float64(mw), 0) {
				return s.MaxWidth(mw)
			}
			return s.MaxWidth(s.Auto)
		}))
	} else if o.MaxWidth > 0 && !math.IsNaN(float64(o.MaxWidth)) && !math.IsInf(float64(o.MaxWidth), 0) {
		root.Style(s.MaxWidth(o.MaxWidth))
	}

	var probeOwnDis func() bool
	if ownDisDyn {
		probeOwnDis = readOwnDisabled
	}
	probe := attachHostProbeWithOverride(c, root, probeOwnDis, tokensBase, overrideSig)
	syncUnavailable := func() bool {
		return ui.Untrack(readOwnDisabled) || probe.SyncDisabled()
	}

	mountSentTool := func(id sentIdentityKey) {
		mountedSnap := ui.Untrack(sentOwnerVer.Get)
		var expSig *ui.Signal[bool]
		var expFn func() *ui.Signal[bool]
		if stateDyn || attemptDyn {
			expFn = func() *ui.Signal[bool] {
				snap := sentOwnerVer.Get()
				if snap.Value.state == nil {
					return nil
				}
				return snap.Value.state.expandedSignal()
			}
		} else if id.state != nil {
			expSig = id.state.expandedSignal()
		}

		heading := card.ToolCallOptions{
			ExpandedFunc: expFn,
			NameFunc:     readToolName,
			NameWidthFunc: func() float32 {
				return readNameWidth()
			},
			SummaryFunc: func() string { return readAttempt().Title },
			ExpandedSummaryFunc: func() string {
				target := readAttempt().Target
				if target == "" {
					return ""
				}
				return labelsMemo.Get().To + " " + target
			},
			Icon:          icons.Send(),
			IconColorFunc: readIconColor,
			StatusFunc: func() string {
				return phaseLabel(readObs(), labelsMemo.Get())
			},
			StatusIconFunc: func() *ui.SVG {
				switch readObs().Phase {
				case Dispatched:
					return icons.Circle()
				case Queued:
					return icons.Clock()
				case Running:
					if reduced.Get() {
						return icons.LoaderCircle()
					}
					return nil
				case Returned, Failed:
					return nil
				case Interrupted:
					return icons.CirclePause()
				case Canceled:
					return icons.CircleSlash()
				default:
					return icons.CircleDashed()
				}
			},
			StatusColorFunc: func() s.Color {
				if readObs().Phase == Running && reduced.Get() {
					return tokens.Get().Status.Info.Mark
				}
				return s.Color{}
			},
			BusyFunc: func() bool {
				return readObs().Phase == Running && !reduced.Get()
			},
			SucceededFunc: func() bool {
				return readObs().Phase == Returned
			},
			FailedFunc: func() bool {
				return readObs().Phase == Failed
			},
			HideStatusTextFunc: func() bool {
				return readObs().Phase == Running
			},
			StyleFunc:          readStyle,
			AttentionFrameFunc: func() bool { return readObs().Attention },
			Disabled:           o.Disabled,
			DisabledFunc:       o.DisabledFunc,
			ReduceMotionFunc:   reduced.Get,
		}

		mountHeaderMeta := func() {
			showAtt := ui.NewMemo(func() bool { return readObs().Attention })
			showUnread := ui.NewMemo(func() bool { return readObs().Unread })
			ui.Show(showAtt.Get, func() {
				renderAttentionChip(tokens, func() string { return labelsMemo.Get().Waiting })
			})
			ui.Show(showUnread.Get, func() {
				ui.Box().Role(ui.RoleStatus).
					Label(func() string { return labelsMemo.Get().Unread }).
					Tooltip(func() string { return labelsMemo.Get().Unread }).
					Style(s.Width(12), s.Height(14), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).
					Children(func() {
						mountUnreadDot(tokens)
					})
			})
		}
		if obsDyn {
			hasMeta := ui.NewMemo(func() bool {
				obs := readObs()
				return obs.Attention || obs.Unread
			})
			heading.HeaderMetadataFunc = func() func() {
				if !hasMeta.Get() {
					return nil
				}
				return mountHeaderMeta
			}
		} else if o.Observation.Attention || o.Observation.Unread {
			heading.HeaderMetadata = mountHeaderMeta
		}

		buildTrailingAction := func() *card.ToolCallAction {
			att := readAttempt()
			act := readActions()
			if id.targetID == "" || att.TargetID == "" || act.Session == "" || act.OnIntent == nil {
				return nil
			}
			return &card.ToolCallAction{
				Icon:        icons.ArrowUpRight(),
				Label:       act.Session,
				Description: att.Target,
				OnClick: func() {
					if !alive || syncUnavailable() {
						return
					}
					if ui.Untrack(sentOwnerVer.Get) != mountedSnap {
						return
					}
					liveAtt := ui.Untrack(readAttempt)
					liveAct := ui.Untrack(readActions)
					if liveAtt.TargetID == "" || liveAct.Session == "" || liveAct.OnIntent == nil {
						return
					}
					if liveAtt.TaskID != id.taskID || liveAtt.ID != id.attemptID || liveAtt.TargetID != id.targetID {
						return
					}
					liveAct.OnIntent(Intent{TaskID: id.taskID, AttemptID: id.attemptID, Kind: OpenSession})
				},
			}
		}
		if attemptDyn || actionsDyn {
			heading.TrailingActionFunc = buildTrailingAction
		} else {
			heading.TrailingAction = buildTrailingAction()
		}

		heading.Detail = func() {
			hasTitle := ui.NewMemo(func() bool { return readAttempt().Title != "" })
			ui.Show(hasTitle.Get, func() {
				ui.Text(func() string { return readAttempt().Title }).Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.FontWeight(500),
					s.Dynamic(func() s.Attr {
						return s.FontSize(tokens.Get().Typography.Body)
					}),
				)
			})
			mountDispatchBody(tokens, readState, stateDyn, readAttempt, labelsMemo.Get, readBodyHeight, readContent, contentDyn)
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Text(func() string { return labelsMemo.Get().Instruction }).Style(
					s.Grow(1),
					s.MinWidth(0),
					s.Dynamic(func() s.Attr {
						tok := *tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
					}),
				)
				mountGuardedCopyButton(
					c,
					&alive,
					rawReadState,
					func() Side { return Sent },
					rawReadAttempt,
					func() string { return labelsMemo.Get().Copy },
					reduced,
					readOwnDisabled,
					probe,
					syncUnavailable,
				)
				showDetails := ui.NewMemo(func() bool {
					return readActions().Details != "" && readActions().OnIntent != nil
				})
				ui.Show(showDetails.Get, func() {
					mountIntentAction(
						&alive,
						OpenDetails,
						rawReadState,
						func() Side { return Sent },
						rawReadAttempt,
						readActions,
						func() string { return readActions().Details },
						reduced,
						readOwnDisabled,
						syncUnavailable,
					)
				})
			})
		}

		card.ToolCall(expSig, heading)
	}

	root.Children(func() {
		if stateDyn || attemptDyn {
			ui.DynamicOn(sentKeyMemo.Get, mountSentTool)
		} else {
			mountSentTool(ui.Untrack(sentKeyMemo.Get))
		}
	})

	mountDispatchTrace(c, root, readState, readObs, reduced, probe, readOwnDisabled, tokens)
	return root
}

// mountDispatchTrace paints a single short trace away from the dispatch icon
// when delivery is observed. Reading, opening a session, and unrelated updates
// do not restart it. Animation frames are paced with a cancelable timer so
// stopping (disable, hide, inactive, offscreen, reduced motion, or completion)
// cancels immediately with zero tail frames.
func mountDispatchTrace(
	c *ui.Context,
	row ui.Element,
	readState func() *State,
	readObs func() Observation,
	reduced ui.Reader[bool],
	probe *hostProbe,
	readOwnDisabled func() bool,
	tokens ui.Reader[*theme.Tokens],
) {
	interactivePace := motion.PaceOf(motion.CadenceInteractive)
	winActive := c.WindowActive()
	winHidden := c.WindowHidden()
	inView := row.InView(ui.InViewOptions{})
	dirReader := mount.WatchDirection(c, row)
	pacer := mount.NewFramePacer(c, row)

	alive := true
	ui.OnCleanup(func() {
		alive = false
		pacer.Cancel()
	})

	startSig := ui.NewSignal(time.Time{}).OwnedWrite()
	paintedTrace := false

	type traceIn struct {
		st      *State
		phase   Phase
		reduced bool
		dis     bool
		active  bool
		hidden  bool
		inView  bool
		dir     ui.Direction
	}
	readers.WatchSnapshot(func() traceIn {
		return traceIn{
			st:      readState(),
			phase:   readObs().Phase,
			reduced: reduced.Get(),
			dis: func() bool {
				pd := probe.Disabled().Get()
				od := readOwnDisabled()
				return pd || od
			}(),
			active: winActive.Get(),
			hidden: winHidden.Get(),
			inView: inView.Get(),
			dir:    dirReader.Get(),
		}
	}, func(in, _ traceIn) {
		if !alive {
			return
		}
		var start time.Time
		if in.st != nil {
			in.st.mu.Lock()
			if !in.st.signal.seen || in.st.signal.phase != in.phase {
				in.st.signal.seen = true
				in.st.signal.phase = in.phase
				in.st.signal.start = time.Time{}
				if in.phase == Dispatched {
					in.st.signal.start = c.Now()
				}
			}
			start = in.st.signal.start
			in.st.mu.Unlock()
		}
		if startSig.Peek() != start {
			startSig.Set(start)
		}
		canRun := !start.IsZero() &&
			c.Now().Sub(start) < dispatchTraceDuration &&
			!in.reduced &&
			!in.dis &&
			in.active &&
			!in.hidden &&
			in.inView
		if !canRun {
			pacer.Cancel()
			if paintedTrace && in.inView && !in.hidden && row.Valid() {
				row.Repaint()
			}
			return
		}
		if in.inView && !in.hidden && row.Valid() {
			row.Repaint()
		}
	})

	row.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !alive || !row.Valid() || p.Disabled() || p.ReduceMotion() {
			paintedTrace = false
			pacer.Cancel()
			return
		}
		start := startSig.Peek()
		if start.IsZero() {
			paintedTrace = false
			pacer.Cancel()
			return
		}
		if reduced.Peek() || probe.Disabled().Peek() || ui.Untrack(readOwnDisabled) || !winActive.Peek() || winHidden.Peek() || !inView.Peek() {
			paintedTrace = false
			pacer.Cancel()
			return
		}
		v := p.Visible()
		if max(v.X, r.X) >= min(v.X+v.W, r.X+r.W) || max(v.Y, r.Y) >= min(v.Y+v.H, r.Y+r.H) {
			paintedTrace = false
			pacer.Cancel()
			return
		}
		elapsed := p.Now().Sub(start)
		if elapsed < 0 || elapsed >= dispatchTraceDuration {
			paintedTrace = false
			pacer.Cancel()
			return
		}
		paintedTrace = true
		f := elapsed.Seconds() / dispatchTraceDuration.Seconds()
		tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
		ink := paintutil.TokenColor(tok, tok.Status.Info.Mark)
		rtl := dirReader.Peek() == ui.RightToLeft

		end := r.X + 10 + float32(f)*min(float32(72), r.W/3)
		for i := range 4 {
			x := end - float32(i*3)
			if x > r.X+5 {
				if rtl {
					x = r.X + r.W - (x - r.X) - 3
				}
				p.Fill(ui.Rect{X: x, Y: r.Y + 1, W: 3, H: 1}, ink.Alpha(float32(math.Sin(math.Pi*f))*.42*(1-float32(i)/4)), .5)
			}
		}
		pacer.Schedule(interactivePace.Peek(), p.Accelerated(), dispatchTraceDuration-elapsed)
	})
}

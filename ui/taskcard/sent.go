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
	nameWidth float32
	iconColor s.Color
	style     card.ToolCallStyle
}

func sentCall(state *State, o Options) ui.Element {
	c := ui.Current()
	rawReadState := readers.Live(state, o.StateFunc)
	rawReadAttempt := readers.Live(o.Attempt, o.AttemptFunc)
	stateDyn := o.StateFunc != nil
	attemptDyn := o.AttemptFunc != nil
	readNameWidth, nameWDyn := readers.Option(o.NameWidth, o.NameWidthFunc)
	readIconColor, iconColDyn := readers.Option(o.IconColor, o.IconColorFunc)
	readStyle, styleDyn := readers.Option(o.Style, o.StyleFunc)
	sentOwnerVer := ui.NewMemoFunc(func() *sentIdentityKey {
		st := rawReadState()
		att := rawReadAttempt()
		nw := readNameWidth()
		if math.IsNaN(float64(nw)) {
			nw = 0
		}
		return &sentIdentityKey{
			state:     st,
			taskID:    att.TaskID,
			attemptID: att.ID,
			targetID:  att.TargetID,
			nameWidth: nw,
			iconColor: readIconColor(),
			style:     readStyle(),
		}
	}, func(a, b *sentIdentityKey) bool { return *a == *b })
	readState := func() *State { return sentOwnerVer.Get().state }
	readAttempt := readCardAttempt(o)
	readObs := cardObservation(o)
	actions := cardActions(o)

	readBodyHeight, _ := readers.Option(o.BodyHeight, o.BodyHeightFunc)
	readMaxWidth, maxWDyn := readers.Option(o.MaxWidth, o.MaxWidthFunc)
	readOwnDisabled := readers.Value(o.Disabled, o.DisabledFunc)
	readContent, contentDyn := readers.SlotSource(o.Content, o.ContentFunc)
	readToolName, _ := readers.Option(o.ToolName, o.ToolNameFunc)
	reduced := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)

	labelsMemo := cardLabels(c, o)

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

	probe := paintutil.NewHostProbe(false, nil, nil)
	probe.Attach(root)
	tokens := probe.Tokens()
	syncUnavailable := func() bool {
		return ui.Untrack(readOwnDisabled) || probe.IsDisabledSync()
	}

	mountSentTool := func(id sentIdentityKey) {
		mountedSnap := sentOwnerVer.Peek()
		var expSig *ui.Signal[bool]
		if id.state != nil {
			expSig = id.state.expandedSignal()
		}

		heading := card.ToolCallOptions{
			Name:      readToolName,
			NameWidth: id.nameWidth,
			Summary:   func() string { return readAttempt().Title },
			ExpandedSummary: func() string {
				target := readAttempt().Target
				if target == "" {
					return ""
				}
				return labelsMemo.Get().To + " " + target
			},
			Icon:      icons.Send(),
			IconColor: id.iconColor,
			Status: func() string {
				return phaseLabel(readObs(), *labelsMemo.Get())
			},
			StatusIcon: func() *ui.SVG {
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
			StatusColor: func() s.Color {
				if readObs().Phase == Running && reduced.Get() {
					return tokens.Get().Status.Info.Mark
				}
				return s.Color{}
			},
			Busy: func() bool {
				return readObs().Phase == Running && !reduced.Get()
			},
			Succeeded: func() bool {
				return readObs().Phase == Returned
			},
			Failed: func() bool {
				return readObs().Phase == Failed
			},
			HideStatusText: func() bool {
				return readObs().Phase == Running
			},
			Style:          id.style,
			AttentionFrame: func() bool { return readObs().Attention },
		}

		mountHeaderMeta := func() {
			showAtt := ui.NewMemo(func() bool { return readObs().Attention })
			showUnread := ui.NewMemo(func() bool { return readObs().Unread })
			ui.Show(showAtt, func() {
				renderAttentionChip(tokens, func() string { return labelsMemo.Get().Waiting })
			})
			ui.Show(showUnread, func() {
				ui.Box().Role(ui.RoleStatus).
					Label(func() string { return labelsMemo.Get().Unread }).
					Tooltip(func() string { return labelsMemo.Get().Unread }).
					Style(s.Width(12), s.Height(14), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).
					Children(func() {
						mountUnreadDot(tokens)
					})
			})
		}
		if o.ObservationFunc != nil || o.Observation.Attention || o.Observation.Unread {
			heading.HeaderMetadata = mountHeaderMeta
		}

		buildTrailingAction := func() *card.ToolCallAction {
			att := readAttempt()
			act := actions.Get()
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
					ui.Flush()
					if sentOwnerVer.Peek() != mountedSnap {
						return
					}
					var liveAtt Attempt
					readers.Untrack(func() { liveAtt = readAttempt() })
					liveAct := actions.Peek()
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
		heading.TrailingAction = buildTrailingAction

		heading.Detail = func() {
			hasTitle := ui.NewMemo(func() bool { return readAttempt().Title != "" })
			ui.Show(hasTitle, func() {
				ui.Text(func() string { return readAttempt().Title }).Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.FontWeight(500),
					paintutil.BodySize(tokens),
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
				footer := newCardFooter(rawReadState, readers.Fixed(Sent), rawReadAttempt, actions, probe, readOwnDisabled, reduced)
				footer.copyButton(func() string { return labelsMemo.Get().Copy })
				footer.details()
			})
		}

		build := func() {
			el := card.ToolCall(expSig, heading)
			if o.Disabled || o.DisabledFunc != nil {
				el.Disabled(readOwnDisabled)
			}
		}
		if o.ReduceMotion || o.ReduceMotionFunc != nil {
			theme.WithReducedMotion(reduced, build).Style(s.Width(s.Fill), s.MinWidth(0))
		} else {
			build()
		}
	}

	root.Children(func() {
		if stateDyn || attemptDyn || nameWDyn || iconColDyn || styleDyn {
			mount.Keyed(func() sentIdentityKey { return *sentOwnerVer.Get() }, mountSentTool)
		} else {
			mountSentTool(*sentOwnerVer.Peek())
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
	probe *paintutil.HostProbe,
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
			dis:     readOwnDisabled() || probe.IsDisabledSync(),
			active:  winActive.Get(),
			hidden:  winHidden.Get(),
			inView:  inView.Get(),
			dir:     dirReader.Get(),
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
		if reduced.Peek() || probe.IsDisabledSync() || ui.Untrack(readOwnDisabled) || !winActive.Peek() || winHidden.Peek() || !inView.Peek() {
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

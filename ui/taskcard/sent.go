package taskcard

import (
	"math"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const dispatchTraceDuration = 740 * time.Millisecond

type dispatchSignal struct {
	seen  bool
	phase Phase
	start time.Time
}

func sentCall(state *State, o Options) ui.Element {
	c := ui.Current()
	readObs := cardObservation(o.Observation)
	labelsMemo := cardLabels(c, o.Labels)
	reduced := motion.Reduced(false)

	alive := true
	root := ui.Box().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.AlignSelf(s.Start),
	)
	tokens := paintutil.ObserveTheme(root)
	hostDisabled, syncDisabled := observeHostDisabled(root)

	ui.OnCleanup(func() {
		alive = false
		root = ui.Element{}
	})

	mountSent := func(iconColor s.Color) {
		mountSentTool(state, o, iconColor, tokens, readObs, labelsMemo.Get, reduced, syncDisabled, &alive)
	}

	root.Children(func() {
		if o.IconColor != nil {
			mount.KeyedAny(func() any { return o.IconColor() }, func(v any) {
				mountSent(v.(s.Color))
			})
		} else {
			mountSent(s.Color{})
		}
	})

	mountDispatchTrace(c, root, state, readObs, reduced, hostDisabled, tokens)
	return root
}

func mountSentTool(
	state *State,
	o Options,
	iconColor s.Color,
	tokens ui.Reader[*theme.Tokens],
	readObs func() Observation,
	readLabels func() *resolvedLabels,
	reduced ui.Reader[bool],
	syncDisabled func() bool,
	alive *bool,
) {
	expSig := state.expandedSignal()
	nameWidth := o.NameWidth
	if math.IsNaN(float64(nameWidth)) {
		nameWidth = 0
	}

	heading := card.ToolCallOptions{
		Name:      o.ToolName,
		NameWidth: nameWidth,
		Summary:   prop.Str(o.Attempt.Title),
		Icon:      icons.Send(),
		IconColor: iconColor,
		Status: func() string {
			return phaseLabel(readObs(), *readLabels())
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
		Style:          o.Style,
		AttentionFrame: func() bool { return readObs().Attention },
	}

	if o.Attempt.Target != "" {
		heading.ExpandedSummary = func() string {
			return readLabels().to + " " + o.Attempt.Target
		}
	}

	if o.Observation != nil {
		heading.HeaderMetadata = func() {
			showAtt := ui.NewMemo(func() bool { return readObs().Attention })
			showUnread := ui.NewMemo(func() bool { return readObs().Unread })
			ui.Show(showAtt, func() {
				renderAttentionChip(tokens, func() string { return readLabels().waiting })
			})
			ui.Show(showUnread, func() {
				mountUnreadIndicator(tokens, readLabels)
			})
		}
	}

	if o.Attempt.TargetID != "" && o.Actions.Session != nil && o.Actions.OnIntent != nil {
		heading.TrailingAction = func() *card.ToolCallAction {
			label := o.Actions.Session()
			if label == "" {
				return nil
			}
			return &card.ToolCallAction{
				Icon:        icons.ArrowUpRight(),
				Label:       label,
				Description: o.Attempt.Target,
				OnClick: func() {
					if !*alive || syncDisabled() || readers.PeekText(o.Actions.Session) == "" {
						return
					}
					o.Actions.OnIntent(Intent{
						TaskID:    o.Attempt.TaskID,
						AttemptID: o.Attempt.ID,
						Kind:      OpenSession,
					})
				},
			}
		}
	}

	heading.Detail = func() {
		if o.Attempt.Title != "" {
			ui.Text(o.Attempt.Title).Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.FontWeight(500),
				paintutil.BodySize(tokens),
			)
		}
		mountDispatchBody(tokens, state, o, readLabels)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text(func() string { return readLabels().instruction }).Style(
				s.Grow(1),
				s.MinWidth(0),
				paintutil.MutedCaption(tokens),
			)
			mountCopyButton(o.Attempt.Instruction, func() string { return readLabels().copy })
			if o.Actions.Details != nil && o.Actions.OnIntent != nil {
				mountIntentIcon(o.Attempt, o.Actions.OnIntent, OpenDetails, icons.PanelRightOpen(), o.Actions.Details, syncDisabled)
			}
		})
	}

	card.ToolCall(expSig, heading)
}

// mountDispatchTrace paints a single short trace away from the dispatch icon
// when delivery is observed. Reading, opening a session, and unrelated updates
// do not restart it. Animation frames are paced with a cancelable timer so
// stopping (disable, hide, inactive, offscreen, reduced motion, or completion)
// cancels immediately with zero tail frames.
func mountDispatchTrace(
	c *ui.Context,
	row ui.Element,
	state *State,
	readObs func() Observation,
	reduced ui.Reader[bool],
	hostDisabled ui.Reader[bool],
	tokens ui.Reader[*theme.Tokens],
) {
	wp := weak.Make(c)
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
		row = ui.Element{}
	})

	var (
		traceStart   time.Time
		paintedTrace bool
		lastDis      bool
	)

	readers.WatchUint64(func() uint64 {
		var bits uint64 = uint64(readObs().Phase)
		if reduced.Get() {
			bits |= 1 << 8
		}
		if hostDisabled.Get() {
			bits |= 1 << 9
		}
		if winActive.Get() {
			bits |= 1 << 10
		}
		if winHidden.Get() {
			bits |= 1 << 11
		}
		if inView.Get() {
			bits |= 1 << 12
		}
		bits |= uint64(dirReader.Get()) << 13
		return bits
	}, func(bits, _ uint64) {
		ctx := wp.Value()
		if !alive || ctx == nil {
			return
		}
		phase := Phase(bits & 0xff)
		red := bits&(1<<8) != 0
		dis := bits&(1<<9) != 0
		active := bits&(1<<10) != 0
		hidden := bits&(1<<11) != 0
		visible := bits&(1<<12) != 0
		enteringDis := dis && !lastDis
		lastDis = dis

		var start time.Time
		if state != nil {
			state.mu.Lock()
			if !state.signal.seen || state.signal.phase != phase {
				state.signal.seen = true
				state.signal.phase = phase
				state.signal.start = time.Time{}
				if phase == Dispatched {
					state.signal.start = ctx.Now()
				}
			}
			start = state.signal.start
			state.mu.Unlock()
		}
		traceStart = start

		canRun := !start.IsZero() &&
			ctx.Now().Sub(start) < dispatchTraceDuration &&
			!red && !dis && active && !hidden && visible
		if !canRun {
			pacer.Cancel()
			if paintedTrace && visible && !hidden && !enteringDis && row.Valid() {
				row.Repaint()
			}
			return
		}
		if visible && !hidden && row.Valid() {
			row.Repaint()
		}
	})

	row.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !alive || !row.Valid() || r.W <= 0 || r.H <= 0 || p.Disabled() || p.ReduceMotion() {
			paintedTrace = false
			pacer.Cancel()
			return
		}
		start := traceStart
		if start.IsZero() {
			paintedTrace = false
			pacer.Cancel()
			return
		}
		if reduced.Peek() || hostDisabled.Peek() || !winActive.Peek() || winHidden.Peek() || !inView.Peek() {
			paintedTrace = false
			pacer.Cancel()
			return
		}
		if !paintutil.VisibleOverlap(r, p.Visible()) {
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

package card

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Only animations owned by this header are snapped on disable. A group
// drives its own chevron through the panel's shared openness channel.
type toolHeaderMotion struct {
	alive           *bool
	chevron, reveal *ui.Animated
	handoff         *toolCallStatusHandoff
	summary, status *motion.TextSwapController
	watcher         *syncDisableWatcher
}

func newToolHeaderMotion(alive *bool, disabled func() bool) *toolHeaderMotion {
	m := &toolHeaderMotion{alive: alive}
	m.watcher = newSyncDisableWatcher(alive, m.active, disabled, m.settle)
	return m
}

func (m *toolHeaderMotion) active() bool {
	return m.handoff.isActive() || m.status.Active().Peek() ||
		(m.summary != nil && m.summary.Active().Peek()) ||
		(m.chevron != nil && !ui.Untrack(m.chevron.Settled)) ||
		(m.reveal != nil && !ui.Untrack(m.reveal.Settled))
}

func (m *toolHeaderMotion) settle() {
	m.handoff.cancelOnDisabled()
	if m.chevron != nil {
		paintutil.Snap(m.chevron, m.chevron.Target())
	}
	if m.reveal != nil {
		paintutil.Snap(m.reveal, m.reveal.Target())
	}
}

func (m *toolHeaderMotion) move(x *ui.Animated, target float32, jump bool, spec ui.Animation) {
	if jump {
		paintutil.Snap(x, target)
	} else if x.Target() != target || (ui.Untrack(x.Settled) && x.Peek() != target) {
		x.Animate(target, spec)
		m.watcher.Start()
	}
}

func (m *toolHeaderMotion) bindChevron(
	env toolCallActivityEnv, expanded ui.Reader[*ui.Signal[bool]], openness ui.Reader[float32],
) ui.Reader[float32] {
	if openness != nil {
		return openness
	}
	var chevronState cardcore.ChevronMotionState
	initOpen := float32(0)
	if exp := expanded.Peek(); exp != nil && exp.Peek() {
		initOpen = 1
	}
	m.chevron = ui.NewAnimated(initOpen, toolCallChevronMotion)
	ui.OnCleanup(m.chevron.Stop)
	type chevIn struct {
		expanded bool
		instant  bool
	}
	readers.WatchSnapshot(func() chevIn {
		exp := expanded.Get()
		return chevIn{
			expanded: exp != nil && exp.Get(),
			instant:  env.paused(),
		}
	}, func(in, _ chevIn) {
		if !*m.alive {
			return
		}
		target, jump := chevronState.Step(in.expanded, in.instant || env.syncDisabled())
		m.move(m.chevron, target, jump, toolCallChevronMotion)
	})
	return m.chevron
}

func (m *toolHeaderMotion) bindReveal(
	env toolCallActivityEnv, hsMemo ui.Reader[*cardcore.HeaderState],
	head ui.Element, rowHovered, trailingActive ui.Reader[bool],
) {
	m.reveal = ui.NewAnimated(0, toolCallHoverMotion)
	ui.OnCleanup(m.reveal.Stop)
	var revealState cardcore.TrailingRevealState
	type revealIn struct {
		hasTrailing bool
		wantReveal  bool
		instant     bool
		reduced     bool
	}
	readers.WatchSnapshot(func() revealIn {
		hs := hsMemo.Get()
		dis := env.ownDisabled.Get()
		headFocusVis := head.Valid() && head.FocusVisible()
		want := hs.HasTrailing && !dis && (rowHovered.Get() || headFocusVis || trailingActive.Get())
		return revealIn{
			hasTrailing: hs.HasTrailing,
			wantReveal:  want,
			instant:     env.paused(),
			reduced:     env.reduced.Get(),
		}
	}, func(in, _ revealIn) {
		if !*m.alive {
			return
		}
		if !in.hasTrailing {
			paintutil.Snap(m.reveal, 0)
			return
		}
		target, jump := revealState.Step(in.wantReveal, in.instant || env.syncDisabled(), in.reduced)
		m.move(m.reveal, target, jump, toolCallHoverMotion)
	})
}

// Register before the text swaps so the completion and reclassification
// flags reach both readers in the same flush.
func (m *toolHeaderMotion) bindHandoff(
	env toolCallActivityEnv, hsMemo ui.Reader[*cardcore.HeaderState], st *toolHeaderStatus,
	colorsMemo ui.Reader[*toolHeaderColors], readExpandedSummary func() string,
) {
	m.handoff = newToolCallStatusHandoff(env.c)
	type handoffWatchIn struct {
		actuallyBusy    bool
		visualBusy      bool
		outcome         cardcore.Outcome
		hasResultMark   bool
		instant         bool
		busyInk         s.Color
		expandedView    bool
		expandedSummary string
	}
	readers.WatchSnapshot(func() handoffWatchIn {
		hs := hsMemo.Get()
		busy := st.busy()
		return handoffWatchIn{
			actuallyBusy:    busy,
			visualBusy:      hs.VisualBusy,
			outcome:         classifyToolCallOutcome(busy, st.attention(), st.softAttention(), st.failed(), st.succeeded(), st.icon(), st.failure()),
			hasResultMark:   st.resultMark().Build != nil,
			instant:         env.paused(),
			busyInk:         colorsMemo.Get().busyInk,
			expandedView:    hs.ExpandedView,
			expandedSummary: readExpandedSummary(),
		}
	}, func(in, _ handoffWatchIn) {
		if !*m.alive {
			return
		}
		m.handoff.step(
			env.c.Now(),
			in.actuallyBusy,
			in.visualBusy,
			in.outcome,
			in.hasResultMark,
			in.instant || env.syncDisabled(),
			in.busyInk,
			in.expandedView,
			in.expandedSummary,
		)
		if m.handoff.isActive() {
			m.watcher.Start()
		}
	})
}

func (m *toolHeaderMotion) bindText(
	box ui.Element, env toolCallActivityEnv, hsMemo ui.Reader[*cardcore.HeaderState],
	colorsMemo ui.Reader[*toolHeaderColors], displayStatusMemo ui.Reader[string], singleCall bool,
) {
	handoff := m.handoff
	if singleCall {
		m.summary = motion.NewTextSwap(box, func() string { return hsMemo.Get().Summary }, motion.TextSwapStepOptions{
			ColorFunc: func() s.Color {
				if hsMemo.Get().InteractiveSummary {
					return env.tokens.Get().Action.InlineText
				}
				return colorsMemo.Get().summaryInk
			},
			Visible:          func() bool { return hsMemo.Get().Summary != "" },
			Suppress:         func() bool { return !handoff.summaryAllowSig.Get() },
			Cancel:           handoff.summaryCancel.Get,
			ReduceMotionFunc: env.reduced.Get,
		})
		m.summary.WatchDisabled(box)
	}

	m.status = motion.NewTextSwap(box, displayStatusMemo.Get, motion.TextSwapStepOptions{
		ColorFunc:                func() s.Color { return colorsMemo.Get().tone.Text },
		Visible:                  func() bool { return hsMemo.Get().ShowStatusPill },
		Suppress:                 func() bool { return !handoff.statusAllowSig.Get() },
		AllowEnterFromHiddenFunc: handoff.statusAllowSig.Get,
		Cancel:                   handoff.statusCancel.Get,
		ReduceMotionFunc:         env.reduced.Get,
	})
	m.status.WatchDisabled(box)
	ui.Watch(func() bool {
		return m.status.Active().Get() || (m.summary != nil && m.summary.Active().Get())
	}, func(rolling, _ bool) {
		if *m.alive && rolling {
			m.watcher.Start()
		}
	})
}

func mountToolHeaderActivity(
	head ui.Element, o *ToolCallOptions, activityOnParent bool, hsMemo ui.Reader[*cardcore.HeaderState],
	visualBusyMemo ui.Reader[bool], readRetryField func() bool, env toolCallActivityEnv,
) {
	readActivityMarkerOnly := readers.Live(o.ActivityMarkerOnly, o.ActivityMarkerOnlyFunc)
	readCompactionField, compactionDyn := readers.Option(o.CompactionField, o.CompactionFieldFunc)
	readRecapBeam, _ := readers.Option(o.RecapBeam, o.RecapBeamFunc)
	retryDyn := o.RetryFieldFunc != nil
	fieldReduced := ui.NewMemo(func() bool {
		return env.reduced.Get() || env.ownDisabled.Get()
	})
	if o.RecapBeam || o.RecapBeamFunc != nil {
		recapActive := ui.NewMemo(func() bool {
			return readRecapBeam() && visualBusyMemo.Get()
		})
		mountToolCallRecapBeam(head, recapActive, env)
	}
	mountFieldLayer := func(attach func(ui.Element)) {
		theme.WithReducedMotion(fieldReduced, func() {
			layer := ui.Box().Style(paintutil.UnderlayStyle).PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false)
			attach(layer)
		}).Style(paintutil.UnderlayStyle).PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false)
	}
	if o.RetryField || retryDyn {
		retryActive := func() bool {
			return !readRecapBeam() && readRetryField() && visualBusyMemo.Get()
		}
		head.Children(func() {
			ui.Show(retryActive, func() {
				mountFieldLayer(button.RetryField)
			})
		})
	}
	if o.CompactionField || compactionDyn {
		if !compactionDyn && !retryDyn && o.CompactionField && !o.RetryField && !o.RecapBeam && o.RecapBeamFunc == nil {
			head.Children(func() {
				mountFieldLayer(func(layer ui.Element) {
					button.SummaryField(layer, visualBusyMemo.Get)
				})
			})
		} else {
			compActive := func() bool {
				return !readRecapBeam() && readCompactionField() && !readRetryField()
			}
			head.Children(func() {
				ui.Show(compActive, func() {
					mountFieldLayer(func(layer ui.Element) {
						button.SummaryField(layer, visualBusyMemo.Get)
					})
				})
			})
		}
	}
	if !activityOnParent {
		expandedOutlineActive := ui.NewMemo(func() bool {
			hs := hsMemo.Get()
			return !readRecapBeam() && !readRetryField() && !readCompactionField() &&
				hs.VisualBusy && hs.ShowingDetail && !readActivityMarkerOnly()
		})
		mountToolCallActivityOutline(head, expandedOutlineActive, true, env)
	}
}

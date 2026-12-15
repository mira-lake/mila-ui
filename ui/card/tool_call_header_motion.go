package card

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/pixelbutton"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// Only animations owned by this header are snapped on disable. A group
// drives its own chevron through the panel's shared openness channel.
type toolHeaderMotion struct {
	alive           *bool
	chevron, reveal *ui.Animated
	handoff         *toolCallStatusHandoff
	summary, status *motion.TextSwapController
}

func newToolHeaderMotion(alive *bool) *toolHeaderMotion {
	return &toolHeaderMotion{alive: alive}
}

func (m *toolHeaderMotion) move(x *ui.Animated, target float32, jump bool, spec ui.Animation) {
	if jump {
		paintutil.Snap(x, target)
	} else if x.Target() != target || (ui.Untrack(x.Settled) && x.Peek() != target) {
		x.Animate(target, spec)
	}
}

func (m *toolHeaderMotion) bindChevron(
	env toolCallActivityEnv, expanded *ui.Signal[bool], openness ui.Reader[float32],
) ui.Reader[float32] {
	if openness != nil {
		return openness
	}
	if expanded == nil {
		return ui.NewSignal(float32(0))
	}
	var chevronState cardcore.ChevronMotionState
	initOpen := float32(0)
	if expanded.Peek() {
		initOpen = 1
	}
	m.chevron = ui.NewAnimated(initOpen, toolCallChevronMotion)
	ui.OnCleanup(m.chevron.Stop)

	readers.WatchUint64(func() uint64 {
		var bits uint64
		if expanded.Get() {
			bits |= 1 << 0
		}
		if env.paused() {
			bits |= 1 << 1
		}
		return bits
	}, func(bits, _ uint64) {
		if !*m.alive {
			return
		}
		exp := bits&(1<<0) != 0
		instant := bits&(1<<1) != 0
		target, jump := chevronState.Step(exp, instant || env.syncDisabled())
		m.move(m.chevron, target, jump, toolCallChevronMotion)
	})
	return m.chevron
}

func (m *toolHeaderMotion) bindReveal(
	env toolCallActivityEnv, hsMemo ui.Reader[*cardcore.HeaderState],
	head ui.Element, rowHovered, trailingActive ui.Reader[bool],
) {
	m.reveal = ui.NewAnimated(0, toolCallHoverMotion)
	ui.OnCleanup(func() {
		m.reveal.Stop()
		head = ui.Element{}
	})
	var revealState cardcore.TrailingRevealState
	readers.WatchUint64(func() uint64 {
		hs := hsMemo.Get()
		dis := env.disabled.Get()
		headFocusVis := head.Valid() && head.FocusVisible()
		want := hs.HasTrailing && !dis && (rowHovered.Get() || headFocusVis || trailingActive.Get())
		var bits uint64
		if hs.HasTrailing {
			bits |= 1 << 0
		}
		if want {
			bits |= 1 << 1
		}
		if env.paused() {
			bits |= 1 << 2
		}
		if env.reduced.Get() {
			bits |= 1 << 3
		}
		return bits
	}, func(bits, _ uint64) {
		if !*m.alive {
			return
		}
		hasTrailing := bits&(1<<0) != 0
		if !hasTrailing {
			paintutil.Snap(m.reveal, 0)
			return
		}
		want := bits&(1<<1) != 0
		instant := bits&(1<<2) != 0
		reduced := bits&(1<<3) != 0
		target, jump := revealState.Step(want, instant || env.syncDisabled(), reduced)
		m.move(m.reveal, target, jump, toolCallHoverMotion)
	})
}

// Register before the text swaps so the completion and reclassification
// flags reach both readers in the same flush.
func (m *toolHeaderMotion) bindHandoff(
	env toolCallActivityEnv, hsMemo ui.Reader[*cardcore.HeaderState], st *toolHeaderStatus,
	colorsMemo ui.Reader[*toolHeaderColors], expandedSummary prop.Text,
) {
	m.handoff = newToolCallStatusHandoff(env.ctx())
	var (
		initialized     bool
		lastActuallyBus bool
		lastVisualBusy  bool
		lastOutcome     cardcore.Outcome
		lastHasResult   bool
		lastInstant     bool
		lastBusyInk     s.Color
		lastExpView     bool
		lastExpSummary  string
		rev             uint64
	)
	hasResultMark := st.resultMark != nil
	readers.WatchUint64(func() uint64 {
		hs := hsMemo.Get()
		busy := st.readBusy()
		outcome := classifyToolCallOutcome(busy, st.readAttention(), st.readSoftAttention(), st.readFailed(), st.readSucceeded(), st.readIcon(), st.readFailure())
		instant := env.paused()
		busyInk := colorsMemo.Get().busyInk
		expView := hs.ExpandedView
		expSum := prop.ReadText(expandedSummary)
		if !initialized || busy != lastActuallyBus || hs.VisualBusy != lastVisualBusy ||
			outcome != lastOutcome || hasResultMark != lastHasResult || instant != lastInstant ||
			busyInk != lastBusyInk || expView != lastExpView || expSum != lastExpSummary {
			initialized = true
			lastActuallyBus = busy
			lastVisualBusy = hs.VisualBusy
			lastOutcome = outcome
			lastHasResult = hasResultMark
			lastInstant = instant
			lastBusyInk = busyInk
			lastExpView = expView
			lastExpSummary = expSum
			rev++
		}
		return rev
	}, func(_, _ uint64) {
		if !*m.alive {
			return
		}
		ctx := env.ctx()
		if ctx == nil {
			return
		}
		m.handoff.step(
			ctx.Now(),
			lastActuallyBus,
			lastVisualBusy,
			lastOutcome,
			lastHasResult,
			lastInstant || env.syncDisabled(),
			lastBusyInk,
			lastExpView,
			lastExpSummary,
		)
	})
}

func (m *toolHeaderMotion) bindText(
	box ui.Element, env toolCallActivityEnv, hsMemo ui.Reader[*cardcore.HeaderState],
	colorsMemo ui.Reader[*toolHeaderColors], displayStatusMemo ui.Reader[string], singleCall bool,
) {
	handoff := m.handoff
	if singleCall {
		m.summary = motion.NewTextSwap(box, func() string { return hsMemo.Get().Summary }, motion.TextSwapStepOptions{
			Color: func() s.Color {
				if hsMemo.Get().InteractiveSummary {
					return env.tokens.Get().Action.InlineText
				}
				return colorsMemo.Get().summaryInk
			},
			Visible:  func() bool { return hsMemo.Get().Summary != "" },
			Suppress: func() bool { return !handoff.summaryAllowSig.Get() },
			Cancel:   func() bool { return handoff.summaryCancel.Get() || env.reduced.Get() || env.disabled.Get() },
		})
		m.summary.WatchDisabled(box)
	}

	m.status = motion.NewTextSwap(box, displayStatusMemo.Get, motion.TextSwapStepOptions{
		Color:                func() s.Color { return colorsMemo.Get().tone.Text },
		Visible:              func() bool { return hsMemo.Get().ShowStatusPill },
		Suppress:             func() bool { return !handoff.statusAllowSig.Get() },
		AllowEnterFromHidden: handoff.statusAllowSig.Get,
		Cancel:               func() bool { return handoff.statusCancel.Get() || env.reduced.Get() || env.disabled.Get() },
	})
	m.status.WatchDisabled(box)
}

func mountToolHeaderActivity(
	head ui.Element, o *ToolCallOptions, activityOnParent bool, hsMemo ui.Reader[*cardcore.HeaderState],
	visualBusyMemo ui.Reader[bool], env toolCallActivityEnv,
) {
	if o.RecapBeam != nil {
		recapActive := ui.NewMemo(func() bool {
			return prop.ReadBool(o.RecapBeam) && visualBusyMemo.Get()
		})
		mountToolCallRecapBeam(head, recapActive, env)
	}
	mountFieldLayer := func(attach func(ui.Element)) {
		layer := ui.Box().Style(paintutil.UnderlayStyle).PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false)
		attach(layer)
	}
	if o.RetryField != nil {
		retryActive := func() bool {
			return !prop.ReadBool(o.RecapBeam) && prop.ReadBool(o.RetryField) && visualBusyMemo.Get()
		}
		head.Children(func() {
			ui.Show(retryActive, func() {
				mountFieldLayer(pixelbutton.RetryField)
			})
		})
	}
	if o.CompactionField != nil {
		compActive := func() bool {
			return !prop.ReadBool(o.RecapBeam) && prop.ReadBool(o.CompactionField) && !prop.ReadBool(o.RetryField)
		}
		head.Children(func() {
			ui.Show(compActive, func() {
				mountFieldLayer(func(layer ui.Element) {
					pixelbutton.SummaryField(layer, visualBusyMemo.Get)
				})
			})
		})
	}
	if !activityOnParent {
		expandedOutlineActive := ui.NewMemo(func() bool {
			hs := hsMemo.Get()
			return !prop.ReadBool(o.RecapBeam) && !prop.ReadBool(o.RetryField) && !prop.ReadBool(o.CompactionField) &&
				hs.VisualBusy && hs.ShowingDetail && !prop.ReadBool(o.ActivityMarkerOnly)
		})
		mountToolCallActivityOutline(head, expandedOutlineActive, true, env)
	}
}

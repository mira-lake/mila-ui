package card

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/spinnerpaint"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	toolCallCheckHandoffDuration  = 680 * time.Millisecond
	toolCallDirectHandoffDuration = 220 * time.Millisecond
)

func isStoppedStatusIcon(icon *ui.SVG) bool {
	// Only explicit stopped terminal markers (cancellation, permission denial,
	// or interruption) count as known terminal outcomes. Non-terminal
	// icons (Clock, CircleDashed, Circle, LoaderCircle) and decorative
	// StatusColor never consume a completion handoff.
	return icon != nil && (icon == icons.CircleSlash() || icon == icons.CircleSlash2() || icon == icons.ShieldBan() || icon == icons.CirclePause())
}

func classifyToolCallOutcome(actuallyBusy, attention, softAttention, failed, succeeded bool, statusIcon *ui.SVG, failureText string) cardcore.Outcome {
	return cardcore.ClassifyOutcome(cardcore.OutcomeInput{
		Busy:          actuallyBusy,
		Attention:     attention,
		SoftAttention: softAttention,
		Failed:        failed,
		HasFailure:    failureText != "",
		Succeeded:     succeeded,
		StoppedIcon:   isStoppedStatusIcon(statusIcon),
	})
}

type toolCallStatusHandoff struct {
	c               *ui.Context
	alive           bool
	core            cardcore.StatusHandoff
	progress        *ui.Animated
	activeSig       *ui.Signal[bool]
	withCheckSig    *ui.Signal[bool]
	fromArcSig      *ui.Signal[bool]
	fromInk         s.Color
	busyInk         s.Color
	summaryAllowSig *ui.Signal[bool]
	summaryCancel   *ui.Signal[bool]
	statusAllowSig  *ui.Signal[bool]
	statusCancel    *ui.Signal[bool]
	allowGen        uint64
	expandTrack     cardcore.SummaryExpandState
}

func newToolCallStatusHandoff(c *ui.Context) *toolCallStatusHandoff {
	h := &toolCallStatusHandoff{
		c:               c,
		alive:           true,
		progress:        ui.NewAnimated(1, ui.Animation{Duration: toolCallDirectHandoffDuration, Ease: ui.Linear}),
		activeSig:       ui.NewSignal(false).OwnedWrite(),
		withCheckSig:    ui.NewSignal(false).OwnedWrite(),
		fromArcSig:      ui.NewSignal(false).OwnedWrite(),
		summaryAllowSig: ui.NewSignal(false).OwnedWrite(),
		summaryCancel:   ui.NewSignal(false).OwnedWrite(),
		statusAllowSig:  ui.NewSignal(false).OwnedWrite(),
		statusCancel:    ui.NewSignal(false).OwnedWrite(),
	}
	ui.OnCleanup(func() {
		h.alive = false
		h.allowGen++
		h.progress.Stop()
	})
	ui.Watch(h.progress.Settled, func(settled, _ bool) {
		if !h.alive || !settled || !h.activeSig.Peek() {
			return
		}
		active, _ := h.core.Finish(h.progress.Peek(), true)
		if !active {
			h.syncSignals(false)
		}
	})
	return h
}

func (st *toolCallStatusHandoff) syncSignals(active bool) {
	if st.activeSig.Peek() != active {
		st.activeSig.Set(active)
	}
	wc := st.core.WithCheck()
	if st.withCheckSig.Peek() != wc {
		st.withCheckSig.Set(wc)
	}
	fa := st.core.FromArc()
	if st.fromArcSig.Peek() != fa {
		st.fromArcSig.Set(fa)
	}
}

func (st *toolCallStatusHandoff) step(
	now time.Time,
	actuallyBusy, visualBusy bool,
	outcome cardcore.Outcome,
	hasResultMark, instant bool,
	busyInk s.Color,
	expandedView bool,
	expandedSummary string,
) {
	res := st.core.Step(cardcore.HandoffStepInput{
		ActuallyBusy:  actuallyBusy,
		VisualBusy:    visualBusy,
		Outcome:       outcome,
		HasResultMark: hasResultMark,
		Instant:       instant,
		Now:           now,
	})
	if res.SaveBusyInk {
		st.busyInk = busyInk
	}
	if res.Started {
		st.fromInk = st.busyInk
		paintutil.Snap(st.progress, 0)
	}
	switch res.Action {
	case cardcore.HandoffJumpSettled:
		paintutil.Snap(st.progress, 1)
		st.syncSignals(false)
	case cardcore.HandoffAnimate:
		dur := toolCallDirectHandoffDuration
		if res.WithCheck {
			dur = toolCallCheckHandoffDuration
		}
		if res.Started {
			st.progress.Animate(1, ui.Animation{Duration: dur, Ease: ui.Linear})
		}
		active, _ := st.core.Finish(st.progress.Peek(), ui.Untrack(st.progress.Settled))
		st.syncSignals(active)
	default:
		st.syncSignals(false)
	}

	expandSummaryChanged := st.expandTrack.Step(expandedView, expandedSummary)
	summaryAllow := !instant && res.CompletedNow && !expandSummaryChanged
	summaryCancel := instant || actuallyBusy || expandSummaryChanged || res.Reclassified
	statusAllow := !instant && res.CompletedNow
	statusCancel := instant || actuallyBusy || res.Reclassified

	if st.summaryAllowSig.Peek() != summaryAllow {
		st.summaryAllowSig.Set(summaryAllow)
	}
	if st.summaryCancel.Peek() != summaryCancel {
		st.summaryCancel.Set(summaryCancel)
	}
	if st.statusAllowSig.Peek() != statusAllow {
		st.statusAllowSig.Set(statusAllow)
	}
	if st.statusCancel.Peek() != statusCancel {
		st.statusCancel.Set(statusCancel)
	}
	if summaryAllow || statusAllow {
		st.allowGen++
		gen := st.allowGen
		st.c.Post(func() {
			if !st.alive || gen != st.allowGen {
				return
			}
			if st.summaryAllowSig.Peek() {
				st.summaryAllowSig.Set(false)
			}
			if st.statusAllowSig.Peek() {
				st.statusAllowSig.Set(false)
			}
		})
	} else {
		st.allowGen++
	}
}

func (st *toolCallStatusHandoff) isActive() bool {
	return st.activeSig.Peek() || !ui.Untrack(st.progress.Settled)
}

func (st *toolCallStatusHandoff) cancelOnDisabled() {
	st.allowGen++
	st.core.Finish(1, true)
	paintutil.Snap(st.progress, 1)
	st.syncSignals(false)
	if st.summaryAllowSig.Peek() {
		st.summaryAllowSig.Set(false)
	}
	if st.statusAllowSig.Peek() {
		st.statusAllowSig.Set(false)
	}
	if !st.summaryCancel.Peek() {
		st.summaryCancel.Set(true)
	}
	if !st.statusCancel.Peek() {
		st.statusCancel.Set(true)
	}
}

func (st *toolCallStatusHandoff) sample() cardcore.HandoffSlotFrame {
	return cardcore.SampleHandoffSlot(
		st.activeSig.Get(),
		st.withCheckSig.Get(),
		st.fromArcSig.Get(),
		st.progress.Get(),
	)
}

// renderToolCallRollText renders single-line summary or status text via
// ctrl.Render inside a clipped 1-column grid so visual rolling never churns
// element hierarchy or clips outgoing text to a narrower incoming width.
func renderToolCallRollText(
	ctrl *motion.TextSwapController,
	colorFunc func() s.Color,
	grow bool,
	tooltipFunc func() string,
	build func(text string, ink s.Color, ghost bool) ui.Element,
) ui.Element {
	wrap := ctrl.Render(motion.TextSwapOptions{
		ColorFunc:    colorFunc,
		AccessHidden: true,
		Build:        build,
	})
	if grow {
		wrap.Style(s.Basis(0), s.Grow(1))
	} else {
		wrap.Style(s.Shrink(1))
	}
	if tooltipFunc != nil {
		wrap.Tooltip(tooltipFunc)
	}
	return wrap
}

// mountToolCallStatusSlot keeps renderSettled permanently mounted under its
// stable child container so custom ResultMark subtrees retain their mounted
// state across handoff completion and dynamic TrailingAction updates.
func mountToolCallStatusSlot(
	st *toolCallStatusHandoff,
	visualBusy ui.Reader[bool],
	tokens ui.Reader[*theme.Tokens],
	renderSettled func(),
) {
	// Frozen busy arc overlay (visible only during active handoff from spinner arc).
	arcCanvas := ui.Box().Style(
		s.Position(s.Absolute),
		s.Top(0),
		s.InsetStart(0),
		s.Width(16),
		s.Height(16),
		s.Align(s.Center),
		s.Justify(s.Center),
		ui.LiveOpacity(func() float32 {
			f := st.sample()
			if !f.ShowFrozenArc {
				return 0
			}
			return f.ArcAlpha
		}),
		ui.LivePose(func() s.Transform {
			f := st.sample()
			if !f.ShowFrozenArc {
				return s.Transform{}
			}
			return s.Transform{Scale: f.ArcScale}
		}),
	).IgnoreInput(true).AccessHidden(true).Hidden(func() bool {
		return visualBusy.Get() || !st.activeSig.Get() || !st.fromArcSig.Get()
	})
	arcCanvas.Draw(func(p *ui.Painter, r ui.Rect) {
		if !st.activeSig.Peek() || !st.fromArcSig.Peek() {
			return
		}
		if !cardcore.SampleHandoffSlot(true, st.withCheckSig.Peek(), true, st.progress.Peek()).ShowFrozenArc {
			return
		}
		tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
		track := paintutil.PainterColor(p, tok, tok.Border.Hairline)
		ink := paintutil.PainterColor(p, tok, st.fromInk)
		head := spinnerpaint.ArcHead(st.core.FrozenAt(), false)
		spinnerpaint.PaintArc(p, r, ink, track, head)
	})

	// Intermediate success checkmark beat overlay.
	checkBox := ui.Box().Style(
		s.Position(s.Absolute),
		s.Top(0),
		s.InsetStart(0),
		s.Width(16),
		s.Height(16),
		s.Align(s.Center),
		s.Justify(s.Center),
		ui.LiveOpacity(func() float32 {
			f := st.sample()
			if !f.ShowCheck {
				return 0
			}
			return f.CheckAlpha
		}),
		ui.LivePose(func() s.Transform {
			f := st.sample()
			if !f.ShowCheck {
				return s.Transform{}
			}
			return s.Transform{Scale: f.CheckScale}
		}),
	).IgnoreInput(true).AccessHidden(true).Hidden(func() bool {
		return visualBusy.Get() || !st.activeSig.Get() || !st.withCheckSig.Get()
	})
	checkBox.Children(func() {
		ui.Icon(icons.Check()).Style(
			s.Width(13),
			s.Height(13),
			s.TextColor(func() s.Color { return tokens.Get().Status.Success.Mark }),
		).AccessHidden(true)
	})

	// Permanently mounted settled-mark container.
	settled := ui.Box().Style(
		s.Position(s.Absolute),
		s.Top(0),
		s.InsetStart(0),
		s.Width(16),
		s.Height(16),
		s.Align(s.Center),
		s.Justify(s.Center),
		ui.LiveOpacity(func() float32 {
			f := st.sample()
			if !f.ApplySettled {
				return 1
			}
			return f.SettledAlpha
		}),
		ui.LivePose(func() s.Transform {
			f := st.sample()
			if !f.ApplySettled {
				return s.Transform{}
			}
			return s.Transform{Scale: f.SettledScale}
		}),
	).IgnoreInput(true).AccessHidden(true).Hidden(visualBusy.Get)
	settled.Children(renderSettled)
}

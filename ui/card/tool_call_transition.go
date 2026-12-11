package card

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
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

func classifyToolCallOutcome(o ToolCallOptions, failureText string, actuallyBusy bool) cardcore.Outcome {
	return cardcore.ClassifyOutcome(cardcore.OutcomeInput{
		Busy:          actuallyBusy,
		Attention:     o.Attention,
		SoftAttention: o.SoftAttention,
		Failed:        o.Failed,
		HasFailure:    failureText != "",
		Succeeded:     o.Succeeded,
		StoppedIcon:   isStoppedStatusIcon(o.StatusIcon),
	})
}

type toolCallStatusHandoff struct {
	core    cardcore.StatusHandoff
	fromInk ui.Color
	busyInk ui.Color
	track   ui.Color
	arcDraw func(*ui.Painter, ui.Rect)
}

func (st *toolCallStatusHandoff) step(
	c *ui.Context,
	owner ui.Element,
	actuallyBusy, visualBusy bool,
	outcome cardcore.Outcome,
	hasResultMark, instant bool,
	busyInk ui.Color,
) (active bool, progress float32, completedNow bool, reclassified bool) {
	res := st.core.Step(cardcore.HandoffStepInput{
		ActuallyBusy:  actuallyBusy,
		VisualBusy:    visualBusy,
		Outcome:       outcome,
		HasResultMark: hasResultMark,
		Instant:       instant,
		Now:           c.Now(),
	})
	if res.SaveBusyInk {
		st.busyInk = busyInk
	}
	if res.Started {
		st.fromInk = st.busyInk
		owner.Jump("status-handoff", 0)
	}
	switch res.Action {
	case cardcore.HandoffJumpSettled:
		owner.Jump("status-handoff", 1)
		return false, 1, res.CompletedNow, res.Reclassified
	case cardcore.HandoffAnimate:
		dur := toolCallDirectHandoffDuration
		if res.WithCheck {
			dur = toolCallCheckHandoffDuration
		}
		raw := owner.AnimateTo("status-handoff", 1, ui.Animation{Duration: dur, Ease: ui.Linear})
		active, progress = st.core.Finish(raw, owner.Settled("status-handoff"))
		return active, progress, res.CompletedNow, false
	default:
		return false, 1, res.CompletedNow, false
	}
}

// renderToolCallRollText renders single-line summary or status text via
// motion.RenderTextSwap inside a clipped 1-column grid so visual rolling never
// churns element hierarchy or clips outgoing text to a narrower incoming width.
// Because the enclosing header disclosure/group or summary button already owns
// the single accessible label, visual text layers stay AccessHidden(true).
func renderToolCallRollText(c *ui.Context, frame motion.TextSwapFrame, current string, color ui.Color, grow bool, tooltip string, build func(text string, ink ui.Color, ghost bool) ui.Element) ui.Element {
	wrap := motion.RenderTextSwap(c, frame, current, motion.TextSwapOptions{
		Color:        color,
		AccessHidden: true,
		Build:        build,
	})
	if grow {
		wrap.Basis(0).Grow(1)
	} else {
		wrap.Shrink(1)
	}
	if tooltip != "" {
		wrap.Tooltip(tooltip)
	}
	return wrap
}

// renderToolCallStatusSlot keeps renderSettled permanently mounted under the
// named "settled-mark" child so custom ResultMark subtrees retain their
// ui.Local state across handoff completion.
func renderToolCallStatusSlot(c *ui.Context, st *toolCallStatusHandoff, active bool, progress float32, tok theme.Tokens, renderSettled func()) {
	slot := cardcore.SampleHandoffSlot(active, st.core.WithCheck(), st.core.FromArc(), progress)
	if slot.ShowFrozenArc {
		renderFrozenArcOverlay(c, st, tok, slot.ArcAlpha, slot.ArcScale)
	}
	if slot.ShowCheck {
		box := ui.Box(c.Key("handoff-check")).Absolute().Top(0).Start(0).Size(16, 16).Center().AccessHidden(true)
		if slot.CheckAlpha != 1 || slot.CheckScale != 1 {
			box.Opacity(slot.CheckAlpha).Scale(slot.CheckScale, slot.CheckScale)
		}
		box.Children(func() {
			ui.Icon(c, icons.Check()).Size(13, 13).TextColor(tok.Status.Success.Mark).AccessHidden(true)
		})
	}
	settled := ui.Box(c.Key("settled-mark")).Absolute().Top(0).Start(0).Size(16, 16).Center().AccessHidden(true)
	if slot.ApplySettled {
		settled.Opacity(slot.SettledAlpha).Scale(slot.SettledScale, slot.SettledScale)
	}
	settled.Children(renderSettled)
}

func renderFrozenArcOverlay(c *ui.Context, st *toolCallStatusHandoff, tok theme.Tokens, alpha, scale float32) {
	st.track = tok.Border.Hairline
	if st.arcDraw == nil {
		st.arcDraw = func(p *ui.Painter, r ui.Rect) {
			head := spinnerpaint.ArcHead(st.core.FrozenAt(), false)
			spinnerpaint.PaintArc(p, r, st.fromInk, st.track, head)
		}
	}
	ui.Box(c.Key("handoff-busy")).Absolute().Top(0).Start(0).Size(16, 16).Center().
		Opacity(alpha).Scale(scale, scale).AccessHidden(true).
		Draw(st.arcDraw)
}

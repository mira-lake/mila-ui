package card

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/spinnerpaint"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	toolCallCheckHandoffDuration  = 680 * time.Millisecond
	toolCallDirectHandoffDuration = 220 * time.Millisecond
	toolCallTextRollDuration      = 220 * time.Millisecond
	toolCallTextRollShift         = float32(7)
)

type toolCallOutcome uint8

const (
	toolOutcomeNone toolCallOutcome = iota
	toolOutcomeSuccess
	toolOutcomeFailed
	toolOutcomeStopped
)

func classifyToolCallOutcome(o ToolCallOptions, failureText string, actuallyBusy bool) toolCallOutcome {
	if actuallyBusy || o.Attention {
		return toolOutcomeNone
	}
	if o.Failed || failureText != "" {
		return toolOutcomeFailed
	}
	if o.Succeeded {
		return toolOutcomeSuccess
	}
	// Only explicit stopped terminal markers (canceled/denied CircleSlash or
	// interrupted CirclePause) count as known terminal outcomes. Non-terminal
	// icons (Clock, CircleDashed, Circle, LoaderCircle) and decorative
	// StatusColor never consume a completion handoff.
	if o.StatusIcon != nil && (o.StatusIcon == icons.CircleSlash() || o.StatusIcon == icons.CircleSlash2() || o.StatusIcon == icons.CirclePause()) {
		return toolOutcomeStopped
	}
	return toolOutcomeNone
}

type toolCallStatusHandoff struct {
	initialized   bool
	sawBusy       bool
	hadBusyVisual bool
	active        bool
	fromArc       bool
	withCheck     bool
	outcome       toolCallOutcome
	fromInk       ui.Color
	frozenAt      time.Time
	busyInk       ui.Color
}

type toolCallTextRoll struct {
	initialized bool
	lastText    string
	lastColor   ui.Color
	lastVisible bool
	oldText     string
	oldColor    ui.Color
	fadeInOnly  bool
	rolling     bool
}

type toolCallTextRollFrame struct {
	rolling   bool
	progress  float32
	oldText   string
	oldColor  ui.Color
	shift     float32
	fadeInNew bool
}

func clamp01(v float32) float32 {
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}

func easeOutCubic(t float32) float32 {
	u := 1 - clamp01(t)
	return 1 - u*u*u
}

func (st *toolCallStatusHandoff) step(
	c *ui.Context,
	owner ui.Element,
	actuallyBusy, visualBusy bool,
	outcome toolCallOutcome,
	hasResultMark, instant bool,
	busyInk ui.Color,
) (active bool, progress float32, completedNow bool, reclassified bool) {
	if !st.initialized {
		st.initialized = true
		st.sawBusy = actuallyBusy
		st.hadBusyVisual = visualBusy
		st.busyInk = busyInk
		st.outcome = outcome
		owner.Jump("status-handoff", 1)
		return false, 1, false, false
	}
	if actuallyBusy {
		st.sawBusy = true
		st.hadBusyVisual = visualBusy
		st.busyInk = busyInk
		st.active = false
		st.fromArc = false
		st.withCheck = false
		st.outcome = toolOutcomeNone
		owner.Jump("status-handoff", 1)
		return false, 1, false, false
	}
	// Execution stopped without a known receipt yet (for example, Busy cleared
	// on an earlier frame before the result arrived, or entered Attention).
	// Keep sawBusy latched so the real receipt still triggers once, while
	// clearing hadBusyVisual so a later receipt never flashes a stale Arc.
	if outcome == toolOutcomeNone {
		st.hadBusyVisual = false
		if st.active {
			st.active = false
			st.fromArc = false
			st.withCheck = false
			st.outcome = toolOutcomeNone
			owner.Jump("status-handoff", 1)
			return false, 1, false, true
		}
		st.outcome = toolOutcomeNone
		return false, 1, false, false
	}
	if instant {
		if st.sawBusy {
			st.sawBusy = false
			completedNow = true
		}
		st.hadBusyVisual = false
		st.active = false
		st.fromArc = false
		st.withCheck = false
		st.outcome = outcome
		owner.Jump("status-handoff", 1)
		return false, 1, completedNow, false
	}
	if st.sawBusy {
		st.sawBusy = false
		completedNow = true
		st.fromArc = st.hadBusyVisual
		st.hadBusyVisual = false
		st.active = true
		st.outcome = outcome
		st.withCheck = outcome == toolOutcomeSuccess && !hasResultMark
		st.fromInk = st.busyInk
		st.frozenAt = c.Now()
		owner.Jump("status-handoff", 0)
	} else if st.active && (outcome != st.outcome || (st.withCheck && hasResultMark)) {
		// Reclassified while the previous handoff (such as a success check
		// beat) was still on screen: immediately drop the stale confirmation so
		// the updated outcome mark renders on this exact frame.
		st.active = false
		st.fromArc = false
		st.withCheck = false
		st.outcome = outcome
		owner.Jump("status-handoff", 1)
		return false, 1, false, true
	} else {
		st.outcome = outcome
	}
	if !st.active {
		return false, 1, completedNow, false
	}
	dur := toolCallDirectHandoffDuration
	if st.withCheck {
		dur = toolCallCheckHandoffDuration
	}
	progress = owner.AnimateTo("status-handoff", 1, ui.Animation{Duration: dur, Ease: ui.Linear})
	if progress >= 1 && owner.Settled("status-handoff") {
		st.active = false
		st.fromArc = false
		st.withCheck = false
		return false, 1, completedNow, false
	}
	return true, progress, completedNow, false
}

func (st *toolCallTextRoll) step(owner ui.Element, key string, text string, color ui.Color, visible, suppress, allowEnterFromHidden, cancel bool) toolCallTextRollFrame {
	if !st.initialized {
		st.initialized = true
		st.lastText = text
		st.lastColor = color
		st.lastVisible = visible
		owner.Jump(key, 1)
		return toolCallTextRollFrame{}
	}
	if cancel || !visible {
		st.lastText = text
		st.lastColor = color
		st.lastVisible = visible
		st.rolling = false
		st.fadeInOnly = false
		owner.Jump(key, 1)
		return toolCallTextRollFrame{}
	}
	changed := false
	if !suppress {
		if st.lastVisible && text != st.lastText && st.lastText != "" && text != "" {
			st.oldText = st.lastText
			st.oldColor = st.lastColor
			st.fadeInOnly = false
			changed = true
		} else if !st.lastVisible && allowEnterFromHidden && text != "" {
			st.oldText = ""
			st.oldColor = color
			st.fadeInOnly = true
			changed = true
		}
	}
	st.lastText = text
	st.lastColor = color
	st.lastVisible = visible
	if changed {
		st.rolling = true
		owner.Jump(key, 0)
	}
	if !st.rolling {
		return toolCallTextRollFrame{}
	}
	progress := owner.AnimateTo(key, 1, ui.Animation{Duration: toolCallTextRollDuration, Ease: ui.Linear})
	if progress >= 1 && owner.Settled(key) {
		st.rolling = false
		st.fadeInOnly = false
		return toolCallTextRollFrame{}
	}
	return toolCallTextRollFrame{
		rolling:   true,
		progress:  progress,
		oldText:   st.oldText,
		oldColor:  st.oldColor,
		shift:     toolCallTextRollShift,
		fadeInNew: st.fadeInOnly,
	}
}

// renderToolCallRollText renders single-line summary or status text inside a
// consistent clipped 1-column grid so visual rolling never churns element
// hierarchy or clips outgoing text to a narrower incoming width. Because the
// enclosing header disclosure/group or summary button already owns the single
// accessible label, visual text layers stay AccessHidden(true).
func renderToolCallRollText(c *ui.Context, frame toolCallTextRollFrame, current string, color ui.Color, grow bool, tooltip string, build func(text string, ink ui.Color, ghost bool) ui.Element) ui.Element {
	wrap := ui.Grid(c).Columns(1).Clip().MinWidth(0).AccessHidden(true)
	if grow {
		wrap.Basis(0).Grow(1)
	} else {
		wrap.Shrink(1)
	}
	if tooltip != "" {
		wrap.Tooltip(tooltip)
	}
	return wrap.Children(func() {
		incoming := build(current, color, false)
		incoming.ColumnStart(1).RowStart(1).AccessHidden(true)
		if !frame.rolling {
			return
		}
		enterT := easeOutCubic(frame.progress)
		enterAlpha := easeOutCubic(clamp01(frame.progress / .82))
		shift := frame.shift
		if frame.fadeInNew {
			shift = 5
		}
		enterY := shift * (1 - enterT)
		incoming.Translate(0, enterY).Opacity(enterAlpha)

		exitT := easeOutCubic(clamp01(frame.progress / .68))
		exitY := -shift * exitT
		exitAlpha := 1 - exitT
		// Keep the outgoing layer mounted through the entire roll (even once
		// exitAlpha hits 0 in the second half) so the 1-column Grid keeps a
		// stable max(old, new) width and clickable target geometry until settle.
		if frame.oldText != "" {
			outgoing := build(frame.oldText, frame.oldColor, true)
			outgoing.ColumnStart(1).RowStart(1).PassThrough().AccessHidden(true).
				Translate(0, exitY).Opacity(exitAlpha)
		}
	})
}

// renderToolCallStatusSlot keeps renderSettled permanently mounted under the
// named "settled-mark" child so custom ResultMark subtrees retain their
// ui.Local state across handoff completion.
func renderToolCallStatusSlot(c *ui.Context, st *toolCallStatusHandoff, active bool, progress float32, tok theme.Tokens, renderSettled func()) {
	settledAlpha := float32(1)
	settledScale := float32(1)
	if active {
		if st.withCheck {
			const (
				enterEnd  = float32(180.0 / 680.0)
				settleBeg = float32(460.0 / 680.0)
			)
			switch {
			case progress < enterEnd:
				u := easeOutCubic(progress / enterEnd)
				outAlpha := 1 - u
				outScale := 1 - .18*u
				if st.fromArc && outAlpha > .01 {
					renderFrozenArcOverlay(c, st, tok, outAlpha, outScale)
				}
				inScale := .72 + .28*u
				ui.Box(c.Key("handoff-check")).Absolute().Top(0).Start(0).Size(16, 16).Center().
					Opacity(u).Scale(inScale, inScale).AccessHidden(true).Children(func() {
					ui.Icon(c, icons.Check()).Size(13, 13).TextColor(tok.Status.Success.Mark).AccessHidden(true)
				})
				settledAlpha = 0
				settledScale = .78
			case progress < settleBeg:
				ui.Box(c.Key("handoff-check")).Absolute().Top(0).Start(0).Size(16, 16).Center().
					AccessHidden(true).Children(func() {
					ui.Icon(c, icons.Check()).Size(13, 13).TextColor(tok.Status.Success.Mark).AccessHidden(true)
				})
				settledAlpha = 0
				settledScale = .78
			default:
				u := easeOutCubic((progress - settleBeg) / (1 - settleBeg))
				checkAlpha := 1 - u
				checkScale := 1 - .16*u
				if checkAlpha > .01 {
					ui.Box(c.Key("handoff-check")).Absolute().Top(0).Start(0).Size(16, 16).Center().
						Opacity(checkAlpha).Scale(checkScale, checkScale).AccessHidden(true).Children(func() {
						ui.Icon(c, icons.Check()).Size(13, 13).TextColor(tok.Status.Success.Mark).AccessHidden(true)
					})
				}
				settledAlpha = u
				settledScale = .78 + .22*u
			}
		} else {
			outT := easeOutCubic(clamp01(progress / .68))
			outAlpha := 1 - outT
			outScale := 1 - .16*outT
			if st.fromArc && outAlpha > .01 {
				renderFrozenArcOverlay(c, st, tok, outAlpha, outScale)
			}
			inT := easeOutCubic(progress)
			settledAlpha = inT
			settledScale = .78 + .22*inT
		}
	}
	settled := ui.Box(c.Key("settled-mark")).Absolute().Top(0).Start(0).Size(16, 16).Center().AccessHidden(true)
	if active {
		settled.Opacity(settledAlpha).Scale(settledScale, settledScale)
	}
	settled.Children(renderSettled)
}

func renderFrozenArcOverlay(c *ui.Context, st *toolCallStatusHandoff, tok theme.Tokens, alpha, scale float32) {
	head := spinnerpaint.ArcHead(st.frozenAt, false)
	ink := st.fromInk
	track := tok.Border.Hairline
	ui.Box(c.Key("handoff-busy")).Absolute().Top(0).Start(0).Size(16, 16).Center().
		Opacity(alpha).Scale(scale, scale).AccessHidden(true).
		Draw(func(p *ui.Painter, r ui.Rect) {
			spinnerpaint.PaintArc(p, r, ink, track, head)
		})
}

package card

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
)

type toolCallIconMotion struct {
	core            cardcore.IconMotion
	icon            *ui.SVG
	anim            *icons.Animated
	ink             ui.Color
	activity        toolCallMotion
	ambientPace     motion.FramePace
	interactivePace motion.FramePace
	draw            func(*ui.Painter, ui.Rect)
}

// renderToolCallIcon renders the leading 14-DIP semantic tool icon. At rest,
// for icons without a dedicated motion recipe, under ReduceMotion, or when the
// window is hidden/inactive, it renders the standard static ui.Icon with zero
// animation scheduling overhead.
func renderToolCallIcon(
	c *ui.Context,
	stateOwner ui.Element,
	icon *ui.SVG,
	ink ui.Color,
	running, hovered, splitLayer, instant bool,
	activity toolCallMotion,
) {
	interactivePace := motion.PaceOf(c, motion.CadenceInteractive)
	ambientPace := motion.PaceOf(c, motion.CadenceAmbient)
	st := ui.Local(stateOwner, "tool-call-icon-motion", func() toolCallIconMotion { return toolCallIconMotion{} })
	iconChanged := st.icon != icon
	st.icon = icon

	if icon == nil {
		st.core.Step(false, false, instant, iconChanged, running, hovered, time.Time{}, 0, 0, 0)
		ui.Box(c).Size(14, 14).IgnoreInput(splitLayer).Shrink(0).AccessHidden(true)
		return
	}
	anim, hasMotion := icons.AnimatedFor(icon)
	if !hasMotion || instant {
		st.core.Step(true, hasMotion, instant, iconChanged, running, hovered, time.Time{}, 0, 0, 0)
		ui.Icon(c, icon).Size(14, 14).IgnoreInput(splitLayer).Shrink(0).TextColor(ink).AccessHidden(true)
		return
	}

	now := c.Now()
	loopPeriod := anim.LoopPeriod()
	hoverDur := anim.HoverDuration()
	var settleDur time.Duration
	if phase, needSettle := st.core.PrepareSettle(true, true, false, iconChanged, running, now, loopPeriod); needSettle {
		settleDur = anim.SettleDuration(phase)
	}
	phase := st.core.Step(true, true, false, iconChanged, running, hovered, now, loopPeriod, hoverDur, settleDur)
	if phase == cardcore.IconIdle {
		ui.Icon(c, icon).Size(14, 14).IgnoreInput(splitLayer).Shrink(0).TextColor(ink).AccessHidden(true)
		return
	}

	st.anim = anim
	st.ink = ink
	st.activity = activity
	st.ambientPace = ambientPace
	st.interactivePace = interactivePace
	if st.draw == nil {
		st.draw = func(p *ui.Painter, r ui.Rect) {
			clip := p.Visible()
			if !st.activity.paintActive(c, r, clip) {
				st.core.Pause()
				if paintutil.VisibleOverlap(r, clip) && st.icon != nil {
					p.Icon(st.icon, r, st.ink)
				}
				return
			}
			sample := st.core.Sample(p.Now(), st.anim.LoopPeriod(), st.anim.HoverDuration())
			switch sample.Phase {
			case cardcore.IconRunning:
				st.anim.Paint(p, r, st.ink, sample.PhaseVal, false)
			case cardcore.IconSettling:
				st.anim.PaintSettle(p, r, st.ink, sample.SettleFrom, sample.Progress)
			case cardcore.IconHovering:
				st.anim.Paint(p, r, st.ink, sample.PhaseVal, true)
			default:
				if st.icon != nil {
					p.Icon(st.icon, r, st.ink)
				}
				return
			}
			if sample.RequestAmbient {
				motion.RequestFrame(p, st.ambientPace)
			} else if sample.RequestInteractive {
				motion.RequestFrame(p, st.interactivePace)
			}
		}
	}
	ui.Box(c.Key("tool-icon")).Size(14, 14).IgnoreInput(splitLayer).Shrink(0).AccessHidden(true).Draw(st.draw)
}

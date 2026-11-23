package card

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
)

type toolCallIconPhase uint8

const (
	toolIconIdle toolCallIconPhase = iota
	toolIconRunning
	toolIconSettling
	toolIconHovering
)

type toolCallIconMotion struct {
	initialized bool
	mode        toolCallIconPhase
	wasHovered  bool
	icon        *ui.SVG
	startAt     time.Time
	settleFrom  float32
	settleDur   time.Duration
}

// renderToolCallIcon renders the leading 14-DIP semantic tool icon. At rest,
// for icons without a dedicated motion recipe, under ReduceMotion, or when the
// window is hidden/inactive, it renders the standard static ui.Icon with zero
// animation scheduling overhead.
func renderToolCallIcon(
	c *ui.Context,
	stateOwner, viewOwner ui.Element,
	icon *ui.SVG,
	ink ui.Color,
	running, hovered, splitLayer, reduceMotion, windowLive bool,
) {
	st := ui.Local(stateOwner, "tool-call-icon-motion", func() toolCallIconMotion { return toolCallIconMotion{} })
	if st.initialized && st.icon != icon {
		st.mode = toolIconIdle
		st.settleFrom = 0
		st.settleDur = 0
	}
	st.icon = icon

	if icon == nil {
		st.initialized = true
		st.wasHovered = hovered
		st.mode = toolIconIdle
		ui.Box(c).Size(14, 14).IgnoreInput(splitLayer).Shrink(0).AccessHidden(true)
		return
	}
	anim, hasMotion := icons.AnimatedFor(icon)
	if !hasMotion {
		st.initialized = true
		st.wasHovered = hovered
		st.mode = toolIconIdle
		ui.Icon(c, icon).Size(14, 14).IgnoreInput(splitLayer).Shrink(0).TextColor(ink).AccessHidden(true)
		return
	}

	now := c.Now()
	if reduceMotion {
		st.initialized = true
		st.wasHovered = hovered
		st.mode = toolIconIdle
		ui.Icon(c, icon).Size(14, 14).IgnoreInput(splitLayer).Shrink(0).TextColor(ink).AccessHidden(true)
		return
	}

	if !windowLive {
		st.initialized = true
		st.wasHovered = hovered
		if running {
			if st.mode != toolIconRunning {
				st.mode = toolIconRunning
				st.startAt = now
			}
		} else if st.mode != toolIconIdle {
			st.mode = toolIconIdle
		}
		ui.Icon(c, icon).Size(14, 14).IgnoreInput(splitLayer).Shrink(0).TextColor(ink).AccessHidden(true)
		return
	}

	// Expire completed transient states on view rebuilds even if offscreen.
	switch st.mode {
	case toolIconSettling:
		if now.Sub(st.startAt) >= st.settleDur {
			st.mode = toolIconIdle
		}
	case toolIconHovering:
		if now.Sub(st.startAt) >= anim.HoverDuration() {
			st.mode = toolIconIdle
		}
	}

	if running {
		if st.mode != toolIconRunning {
			st.mode = toolIconRunning
			st.startAt = now
		}
	} else {
		if st.mode == toolIconRunning {
			period := anim.LoopPeriod()
			var phase float32
			if period > 0 {
				elapsed := max(time.Duration(0), now.Sub(st.startAt))
				phase = float32(math.Mod(float64(elapsed)/float64(period), 1))
			}
			settleDur := anim.SettleDuration(phase)
			if settleDur > 0 && viewOwner.InView() {
				st.mode = toolIconSettling
				st.settleFrom = phase
				st.settleDur = settleDur
				st.startAt = now
			} else {
				st.mode = toolIconIdle
			}
		} else if st.initialized && !st.wasHovered && hovered && st.mode == toolIconIdle && viewOwner.InView() {
			st.mode = toolIconHovering
			st.startAt = now
		}
	}
	st.initialized = true
	st.wasHovered = hovered

	if st.mode == toolIconIdle {
		ui.Icon(c, icon).Size(14, 14).IgnoreInput(splitLayer).Shrink(0).TextColor(ink).AccessHidden(true)
		return
	}

	ui.Box(c.Key("tool-icon")).Size(14, 14).IgnoreInput(splitLayer).Shrink(0).AccessHidden(true).
		Draw(func(p *ui.Painter, r ui.Rect) {
			v := p.Visible()
			if r.W <= 0 || r.H <= 0 || max(v.X, r.X) >= min(v.X+v.W, r.X+r.W) || max(v.Y, r.Y) >= min(v.Y+v.H, r.Y+r.H) {
				if st.mode == toolIconHovering || st.mode == toolIconSettling {
					st.mode = toolIconIdle
				}
				return
			}
			pNow := p.Now()
			switch st.mode {
			case toolIconRunning:
				period := anim.LoopPeriod()
				var phase float32
				if period > 0 {
					elapsed := max(time.Duration(0), pNow.Sub(st.startAt))
					phase = float32(math.Mod(float64(elapsed)/float64(period), 1))
				}
				anim.Paint(p, r, ink, phase, false)
				p.AnimationFrameRate(60)
			case toolIconSettling:
				elapsed := pNow.Sub(st.startAt)
				if elapsed >= st.settleDur || st.settleDur <= 0 {
					st.mode = toolIconIdle
					p.Icon(icon, r, ink)
					return
				}
				progress := float32(elapsed) / float32(st.settleDur)
				anim.PaintSettle(p, r, ink, st.settleFrom, progress)
				p.AnimationFrameRate(60)
			case toolIconHovering:
				dur := anim.HoverDuration()
				elapsed := pNow.Sub(st.startAt)
				if elapsed >= dur || dur <= 0 {
					st.mode = toolIconIdle
					p.Icon(icon, r, ink)
					return
				}
				phase := float32(elapsed) / float32(dur)
				anim.Paint(p, r, ink, phase, true)
				p.AnimationFrameRate(60)
			default:
				p.Icon(icon, r, ink)
			}
		})
}

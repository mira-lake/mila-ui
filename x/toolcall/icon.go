package toolcall

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// mountToolCallIcon renders the leading 14-DIP semantic tool icon on a
// persistent paint-only canvas. At rest, for icons without a dedicated motion
// recipe, under ReduceMotion, or when the window is hidden/inactive/disabled,
// it paints the static glyph with zero timer scheduling overhead.
func mountToolCallIcon(
	icon *ui.SVG,
	readInkKey func() s.Color,
	resolvePaintInk func(*ui.Painter, *theme.Tokens) s.Color,
	readRunning func() bool,
	readHovered func() bool,
	splitLayer bool,
	env toolCallActivityEnv,
) ui.Element {
	canvas := ui.Box().Style(
		s.Width(14),
		s.Height(14),
		s.NoShrink(true),
	).IgnoreInput(splitLayer).AccessHidden(true)

	if icon == nil {
		return canvas
	}

	alive := true
	ui.OnCleanup(func() {
		alive = false
		canvas = ui.Element{}
	})

	anim, hasMotion := icons.AnimatedFor(icon)
	if !hasMotion {
		readers.WatchAny(func() any {
			return struct {
				ink   uint64
				stamp uint64
			}{
				ink:   packColor(readInkKey()),
				stamp: paintutil.TokenStamp(env.tokens.Get()),
			}
		}, func(_, prev any) {
			if prev != nil && alive && env.inView.Peek() && !env.winHidden.Peek() && canvas.Valid() {
				canvas.Repaint()
			}
		})
		canvas.Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.H <= 0 || !paintutil.VisibleOverlap(r, p.Visible()) {
				return
			}
			tok := paintutil.PainterTokens(p.Theme(), env.tokens.Peek())
			p.Icon(icon, r, resolvePaintInk(p, tok))
		})
		return canvas
	}

	fp := mount.NewFramePacer(env.ctx(), canvas)
	var core cardcore.IconMotion

	type animIconSnap struct {
		ink     uint64
		running bool
		hovered bool
		instant bool
		dis     bool
		stamp   uint64
	}
	prevPhase := cardcore.IconIdle
	readers.WatchAny(func() any {
		return animIconSnap{
			ink:     packColor(readInkKey()),
			running: readRunning(),
			hovered: readHovered(),
			instant: env.paused(),
			dis:     env.disabled.Get(),
			stamp:   paintutil.TokenStamp(env.tokens.Get()),
		}
	}, func(nextRaw, prevRaw any) {
		if !alive {
			return
		}
		next := nextRaw.(animIconSnap)
		initialized := prevRaw != nil
		var visualChanged, onlyEnterDis bool
		if initialized {
			prev := prevRaw.(animIconSnap)
			visualChanged = next.ink != prev.ink || next.stamp != prev.stamp
			otherChanged := visualChanged || next.running != prev.running || next.hovered != prev.hovered || (next.instant != prev.instant && next.dis == prev.dis)
			onlyEnterDis = !otherChanged && next.dis && !prev.dis
		}
		if next.instant || (env.syncDisabled != nil && env.syncDisabled()) {
			core.Step(true, true, true, false, next.running, next.hovered, time.Time{}, 0, 0, 0)
			fp.Cancel()
			if initialized && !onlyEnterDis && env.inView.Peek() && !env.winHidden.Peek() && (visualChanged || prevPhase != cardcore.IconIdle) && canvas.Valid() {
				canvas.Repaint()
			}
			prevPhase = cardcore.IconIdle
			return
		}
		ctx := env.ctx()
		if ctx == nil {
			return
		}
		now := ctx.Now()
		loopPeriod := anim.LoopPeriod()
		hoverDur := anim.HoverDuration()
		var settleDur time.Duration
		if phase, needSettle := core.PrepareSettle(true, true, false, false, next.running, now, loopPeriod); needSettle {
			settleDur = anim.SettleDuration(phase)
		}
		phase := core.Step(true, true, false, false, next.running, next.hovered, now, loopPeriod, hoverDur, settleDur)
		if phase == cardcore.IconIdle {
			fp.Cancel()
		}
		if initialized && env.inView.Peek() && !env.winHidden.Peek() && (visualChanged || phase != cardcore.IconIdle || prevPhase != cardcore.IconIdle) && canvas.Valid() {
			canvas.Repaint()
		}
		prevPhase = phase
	})

	canvas.Draw(func(p *ui.Painter, r ui.Rect) {
		ctx := env.ctx()
		if ctx == nil || r.W <= 0 || r.H <= 0 {
			fp.Cancel()
			return
		}
		tok := paintutil.PainterTokens(p.Theme(), env.tokens.Peek())
		ink := resolvePaintInk(p, tok)
		clip := p.Visible()
		if !paintutil.VisibleOverlap(r, clip) {
			fp.Cancel()
			core.Pause()
			return
		}
		if p.Disabled() || env.pausedPeek() || !paintutil.PaintActive(ctx, r, clip) {
			fp.Cancel()
			core.Pause()
			p.Icon(icon, r, ink)
			return
		}
		sample := core.Sample(p.Now(), anim.LoopPeriod(), anim.HoverDuration())
		switch sample.Phase {
		case cardcore.IconRunning:
			anim.Paint(p, r, ink, sample.PhaseVal, false)
		case cardcore.IconSettling:
			anim.PaintSettle(p, r, ink, sample.SettleFrom, sample.Progress)
		case cardcore.IconHovering:
			anim.Paint(p, r, ink, sample.PhaseVal, true)
		default:
			fp.Cancel()
			p.Icon(icon, r, ink)
			return
		}
		if sample.RequestAmbient {
			fp.Request(p, env.ambientPace.Peek())
		} else if sample.RequestInteractive {
			fp.Request(p, env.interactivePace.Peek())
		} else {
			fp.Cancel()
		}
	})

	return canvas
}

func packColor(col s.Color) uint64 {
	return uint64(col.R) | uint64(col.G)<<8 | uint64(col.B)<<16 | uint64(col.A)<<24
}

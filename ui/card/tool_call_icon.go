package card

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
		var (
			initialized bool
			lastInk     uint64
			lastStamp   uint64
			rev         uint64
		)
		readers.WatchUint64(func() uint64 {
			ink := packColor(readInkKey())
			stamp := paintutil.TokenStamp(env.tokens.Get())
			if !initialized || ink != lastInk || stamp != lastStamp {
				lastInk, lastStamp = ink, stamp
				rev++
			}
			return rev
		}, func(_, _ uint64) {
			if initialized && alive && env.inView.Peek() && !env.winHidden.Peek() && canvas.Valid() {
				canvas.Repaint()
			}
			initialized = true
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

	var (
		initialized   bool
		prevPhase     = cardcore.IconIdle
		lastInk       uint64
		lastRunning   bool
		lastHovered   bool
		lastInstant   bool
		lastDis       bool
		lastStamp     uint64
		visualChanged bool
		onlyEnterDis  bool
		rev           uint64
	)
	readers.WatchUint64(func() uint64 {
		ink := packColor(readInkKey())
		running := readRunning()
		hovered := readHovered()
		dis := env.disabled.Get()
		instant := env.paused()
		stamp := paintutil.TokenStamp(env.tokens.Get())
		vis := ink != lastInk || stamp != lastStamp
		otherChanged := vis || running != lastRunning || hovered != lastHovered || (instant != lastInstant && dis == lastDis)
		if !initialized || otherChanged || dis != lastDis {
			visualChanged = vis
			onlyEnterDis = !otherChanged && dis && !lastDis
			lastInk, lastRunning, lastHovered, lastInstant, lastDis, lastStamp = ink, running, hovered, instant, dis, stamp
			rev++
		}
		return rev
	}, func(_, _ uint64) {
		if !alive {
			return
		}
		if lastInstant || (env.syncDisabled != nil && env.syncDisabled()) {
			core.Step(true, true, true, false, lastRunning, lastHovered, time.Time{}, 0, 0, 0)
			fp.Cancel()
			if initialized && !onlyEnterDis && env.inView.Peek() && !env.winHidden.Peek() && (visualChanged || prevPhase != cardcore.IconIdle) && canvas.Valid() {
				canvas.Repaint()
			}
			prevPhase = cardcore.IconIdle
			initialized = true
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
		if phase, needSettle := core.PrepareSettle(true, true, false, false, lastRunning, now, loopPeriod); needSettle {
			settleDur = anim.SettleDuration(phase)
		}
		phase := core.Step(true, true, false, false, lastRunning, lastHovered, now, loopPeriod, hoverDur, settleDur)
		if phase == cardcore.IconIdle {
			fp.Cancel()
		}
		if initialized && env.inView.Peek() && !env.winHidden.Peek() && (visualChanged || phase != cardcore.IconIdle || prevPhase != cardcore.IconIdle) && canvas.Valid() {
			canvas.Repaint()
		}
		prevPhase = phase
		initialized = true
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

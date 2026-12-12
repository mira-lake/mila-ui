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
	readIcon func() *ui.SVG,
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

	fp := mount.NewFramePacer(env.c, canvas)
	alive := true
	ui.OnCleanup(func() { alive = false })

	var (
		core    cardcore.IconMotion
		curIcon *ui.SVG
		curAnim *icons.Animated
	)

	type iconStepKey struct {
		icon    *ui.SVG
		ink     s.Color
		running bool
		hovered bool
		instant bool
		tok     *theme.Tokens
	}

	initialized := false
	prevPhase := cardcore.IconIdle
	readers.WatchSnapshot(func() iconStepKey {
		return iconStepKey{
			icon:    readIcon(),
			ink:     readInkKey(),
			running: readRunning(),
			hovered: readHovered(),
			instant: env.paused(),
			tok:     env.tokens.Get(),
		}
	}, func(k, prev iconStepKey) {
		if !alive {
			return
		}
		iconChanged := curIcon != k.icon
		curIcon = k.icon
		visualChanged := iconChanged || k.ink != prev.ink || k.tok != prev.tok
		if k.icon == nil {
			curAnim = nil
			core.Step(false, false, k.instant, iconChanged, k.running, k.hovered, time.Time{}, 0, 0, 0)
			fp.Cancel()
			if initialized && env.inView.Peek() && !env.winHidden.Peek() && (visualChanged || prevPhase != cardcore.IconIdle) && canvas.Valid() {
				canvas.Repaint()
			}
			prevPhase = cardcore.IconIdle
			initialized = true
			return
		}
		anim, hasMotion := icons.AnimatedFor(k.icon)
		curAnim = anim
		if !hasMotion || k.instant || (env.syncDisabled != nil && env.syncDisabled()) {
			core.Step(true, hasMotion, true, iconChanged, k.running, k.hovered, time.Time{}, 0, 0, 0)
			fp.Cancel()
			if initialized && env.inView.Peek() && !env.winHidden.Peek() && (visualChanged || prevPhase != cardcore.IconIdle) && canvas.Valid() {
				canvas.Repaint()
			}
			prevPhase = cardcore.IconIdle
			initialized = true
			return
		}
		now := env.c.Now()
		loopPeriod := anim.LoopPeriod()
		hoverDur := anim.HoverDuration()
		var settleDur time.Duration
		if phase, needSettle := core.PrepareSettle(true, true, false, iconChanged, k.running, now, loopPeriod); needSettle {
			settleDur = anim.SettleDuration(phase)
		}
		phase := core.Step(true, true, false, iconChanged, k.running, k.hovered, now, loopPeriod, hoverDur, settleDur)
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
		icon := curIcon
		if icon == nil {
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
		if curAnim == nil || p.Disabled() || env.pausedPeek() || !paintutil.PaintActive(env.c, r, clip) {
			fp.Cancel()
			core.Pause()
			p.Icon(icon, r, ink)
			return
		}
		sample := core.Sample(p.Now(), curAnim.LoopPeriod(), curAnim.HoverDuration())
		switch sample.Phase {
		case cardcore.IconRunning:
			curAnim.Paint(p, r, ink, sample.PhaseVal, false)
		case cardcore.IconSettling:
			curAnim.PaintSettle(p, r, ink, sample.SettleFrom, sample.Progress)
		case cardcore.IconHovering:
			curAnim.Paint(p, r, ink, sample.PhaseVal, true)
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

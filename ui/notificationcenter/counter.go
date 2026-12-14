package notificationcenter

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/bellcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var badgeMotionConfig = bellcore.BadgeConfig{
	EnterDuration: theme.DurationSpring,
	PopDuration:   theme.DurationSlow,
	ExitDuration:  theme.DurationFast,
}

func bellIconInk(t *theme.Tokens, variant button.Variant, disabled, active, center bool) s.Color {
	switch {
	case disabled:
		return t.Disabled.Icon
	case variant == button.Primary:
		return t.Action.OnPrimary
	case variant == button.Danger:
		return t.Action.DangerText
	case active && (!center || variant == button.Quiet):
		return t.Selection.Text
	case variant == button.Quiet:
		return t.Action.OnGhost
	default:
		return t.Action.OnSecondary
	}
}

func renderMotion(icon ui.Element, m bellMetrics, readCount func() int, variant button.Variant,
	tokens ui.Reader[*theme.Tokens], active func() bool, reduce, inView ui.Reader[bool],
	disabled func() bool, center bool,
) {
	c := ui.Current()
	pace := motion.PaceOf(motion.CadenceInteractive)
	count := func() int {
		if readCount == nil {
			return 0
		}
		return max(0, readCount())
	}
	displayed := ui.NewSignal(ui.Untrack(count)).OwnedWrite()
	scaleSig := ui.NewSignal(float32(1)).OwnedWrite()
	opacitySig := ui.NewSignal(float32(1)).OwnedWrite()
	instant := ui.NewSignal(true).OwnedWrite()
	var bell bellcore.BellMotion
	var pulse bellcore.BadgeMotion
	var body, clapper float32
	var accelerated, pending bool
	var sampled time.Time
	var loop *ui.FrameLoop
	stop := func() {
		loop.Stop()
		bell.Snap(ui.Untrack(active))
		body, clapper = bell.SettledTilt(), 0
		pulse.Reset()
		instant.Set(true)
		displayed.Set(ui.Untrack(count))
		scaleSig.Set(1)
		opacitySig.Set(1)
		if icon.Valid() {
			icon.Repaint()
		}
	}
	icon.Draw(func(p *ui.Painter, r ui.Rect) {
		accelerated = p.Accelerated()
		t := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		ink := bellIconInk(t, variant, p.Disabled(), ui.Untrack(active), center)
		angle, lag := body, clapper
		if p.Disabled() {
			angle, lag = bell.SettledTilt(), 0
			if !pending && (bell.Animating() || pulse.Mode != bellcore.BadgeIdle || !instant.Peek()) {
				pending = true
				c.Post(func() {
					pending = false
					if icon.Valid() && disabled() {
						stop()
					}
				})
			}
		}
		paintBell(p, r, angle, lag, p.Theme().Resolve(ink))
	})
	pill := unreadBadge(m, displayed, scaleSig, opacitySig, instant, tokens)
	badgeInView := pill.InView(ui.InViewOptions{})
	sample := func(now time.Time) bool {
		sampled = now
		if bell.Animating() {
			body, clapper, _ = bell.Sample(now, bellMotionConfig)
			icon.Repaint()
		}
		if pulse.Mode != bellcore.BadgeIdle {
			scale, opacity, done := pulse.Sample(now, badgeMotionConfig)
			if done {
				pulse.Reset()
				if ui.Untrack(count) == 0 {
					instant.Set(true)
				}
				displayed.Set(ui.Untrack(count))
				scale, opacity = 1, 1
			}
			scaleSig.Set(scale)
			opacitySig.Set(opacity)
		}
		return bell.Animating() || pulse.Mode != bellcore.BadgeIdle
	}
	loop = ui.OnFrame(func(f ui.Frame) bool {
		if disabled() || !inView.Peek() {
			stop()
			return false
		}
		if fps := pace.Peek().EffectiveFPS(accelerated); fps > 0 && f.Now.Sub(sampled) < time.Duration(float64(time.Second)/float64(fps)) {
			return true
		}
		return sample(f.Now)
	})
	loop.Stop()
	ui.OnCleanup(func() {
		loop.Stop()
		icon = ui.Element{}
		pill = ui.Element{}
	})
	var (
		initialized bool
		prevCount   int
		prevOpen    bool
		prevStill   bool
		prevStamp   uint64
		rev         uint64
	)
	readers.WatchUint64(func() uint64 {
		cnt := count()
		op := active()
		still := reduce.Get() || !inView.Get() || !c.WindowActive().Get() || c.WindowHidden().Get()
		stamp := paintutil.TokenStamp(tokens.Get())
		if !initialized || cnt != prevCount || op != prevOpen || still != prevStill || stamp != prevStamp {
			rev++
		}
		return rev
	}, func(_, _ uint64) {
		cnt := ui.Untrack(count)
		op := ui.Untrack(active)
		still := ui.Untrack(reduce.Get) || !ui.Untrack(inView.Get) || !ui.Untrack(c.WindowActive().Get) || ui.Untrack(c.WindowHidden().Get)
		stamp := paintutil.TokenStamp(tokens.Peek())
		lastCount, lastOpen, lastStamp := prevCount, prevOpen, prevStamp
		prevCount, prevOpen, prevStill, prevStamp = cnt, op, still, stamp
		if !initialized || still || c.Instant() || disabled() {
			initialized = true
			stop()
			return
		}
		if op == lastOpen && cnt == lastCount && stamp == lastStamp {
			return
		}
		now := c.Now()
		if op != lastOpen {
			bell.StartTilt(now, op, bellMotionConfig)
		}
		if cnt > lastCount {
			bell.TriggerRing(now, op, bellMotionConfig)
		}
		if cnt != lastCount {
			applyBadgeUpdate(&pulse, now, cnt, lastCount, badgeInView, instant, displayed, scaleSig, opacitySig)
		}
		icon.Repaint()
		if sample(now) {
			loop.Start()
		} else {
			loop.Stop()
		}
	})
}

func applyBadgeUpdate(
	pulse *bellcore.BadgeMotion, now time.Time, curCount, prevCount int,
	badgeInView ui.Reader[bool], instant *ui.Signal[bool], displayed *ui.Signal[int],
	scaleSig, opacitySig *ui.Signal[float32],
) {
	suppress := prevCount > 0 && !badgeInView.Peek()
	instant.Set(suppress || displayed.Peek() == 0)
	if suppress {
		pulse.Reset()
		scaleSig.Set(1)
		opacitySig.Set(1)
		displayed.Set(curCount)
		return
	}
	retargetBadge(pulse, now, curCount, prevCount)
	if curCount > 0 {
		displayed.Set(curCount)
	}
}

func retargetBadge(b *bellcore.BadgeMotion, now time.Time, count, last int) {
	scale, alpha, done := b.Sample(now, badgeMotionConfig)
	if done {
		scale, alpha = 1, 1
	}
	next := bellcore.BadgeMotion{StartAt: now, LastAt: now, FromScale: scale, FromOpacity: alpha}
	switch {
	case count == 0:
		next.Mode = bellcore.BadgeExit
	case last == 0:
		next.Mode = bellcore.BadgeEnter
		if done {
			next.FromScale, next.FromOpacity = bellcore.BadgeEnterStartScale, bellcore.BadgeEnterStartOpacity
		} else {
			next.FromScale = max(bellcore.BadgeEnterStartScale, min(scale, 1))
			next.FromOpacity = max(bellcore.BadgeEnterStartOpacity, alpha)
		}
	case count > last:
		next.Mode = bellcore.BadgePop
		next.FromOpacity = 1
	default:
		return
	}
	*b = next
}

func unreadBadge(m bellMetrics, count ui.Reader[int], scale, opacity ui.Reader[float32], instant ui.Reader[bool], tokens ui.Reader[*theme.Tokens]) ui.Element {
	c := ui.Current()
	text := ui.NewMemo(func() string {
		if count.Get() == 0 {
			return ""
		}
		return badge.FormatBadgeCount(count.Get(), 0)
	})
	width := ui.NewMemo(func() float32 {
		font := tokens.Get().Typography
		return max(m.badgeMinWidth, c.ShapeText(text.Get(), s.Of(s.Font(font.UIFont), s.FontSize(font.Micro), s.FontWeight(600), s.FontFeatures("tnum")), 0).Width+m.badgePadX)
	})
	pill := badge.Badge(badge.Options{Dot: true, Decorative: true, Tone: func() badge.Tone { return badge.BadgeNeutral }})
	pill.Style(s.Position(s.Absolute), s.InsetEnd(s.Offset(m.badgeOffsetEnd)), s.Top(s.Offset(m.badgeOffsetTop)), s.Height(m.badgeHeight), s.Width(width), s.Radius(theme.RadiusPill),
		s.Background(func() s.Color { return tokens.Get().Text.Primary }), s.Overflow(s.Clip), s.Align(s.Center), s.Justify(s.Center),
		ui.LivePose(func() s.Transform { return s.Transform{Scale: scale.Get()} }),
		ui.LiveOpacity(opacity.Get),
		motion.Animate(&ui.Transition{Width: true, Position: true, Animation: motion.SpringNumericCompact}, instant.Get),
	).Hidden(func() bool { return count.Get() == 0 }).IgnoreInput(true)
	pill.Children(func() {
		theme.WithReducedMotion(instant, func() {
			motion.NumericText(text, func() float64 { return float64(count.Get()) }, motion.NumericOptions{Tempo: motion.NumericCompact}).
				Style(paintutil.MicroSize(tokens), s.FontWeight(600), s.LineHeight(1),
					s.TextColor(func() s.Color { return tokens.Get().Surface.Canvas }), s.SingleLine(true)).AccessHidden(true)
		})
	})
	return pill
}

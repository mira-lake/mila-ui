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

type pose struct{ scale, opacity float32 }

type bellInput struct {
	count       int
	open, still bool
	tok         *theme.Tokens
}

func renderMotion(icon ui.Element, m bellMetrics, o BellButtonOptions,
	tokens ui.Reader[*theme.Tokens], active func() bool, reduce, inView ui.Reader[bool],
	disabled func() bool, center bool,
) {
	c := ui.Current()
	pace := motion.PaceOf(motion.CadenceInteractive)
	count := func() int { return max(0, readers.Resolve(o.Count, o.CountFunc)) }
	displayed := ui.NewSignal(ui.Untrack(count)).OwnedWrite()
	visual := ui.NewSignal(pose{1, 1}).OwnedWrite()
	instant := ui.NewSignal(true).OwnedWrite()
	var bell bellcore.BellMotion
	var pulse bellcore.BadgeMotion
	var body, clapper float32
	var accelerated bool
	var sampled time.Time
	var pending bool
	var loop *ui.FrameLoop
	stop := func() {
		loop.Stop()
		bell.Snap(ui.Untrack(active))
		body, clapper = bell.SettledTilt(), 0
		pulse.Reset()
		instant.Set(true)
		displayed.Set(ui.Untrack(count))
		visual.Set(pose{1, 1})
		icon.Repaint()
	}
	icon.Draw(func(p *ui.Painter, r ui.Rect) {
		accelerated = p.Accelerated()
		t := tokens.Peek()
		if native := p.Theme(); native != nil && (t.Native == nil || *native != *t.Native) {
			t = theme.TokensPtrFor(native)
		}
		ink := t.Action.OnSecondary
		on := ui.Untrack(active)
		switch {
		case p.Disabled():
			ink = t.Disabled.Icon
		case o.Variant == button.Primary:
			ink = t.Action.OnPrimary
		case o.Variant == button.Danger:
			ink = t.Action.DangerText
		case on && (!center || o.Variant == button.Quiet):
			ink = t.Selection.Text
		case o.Variant == button.Quiet:
			ink = t.Action.OnGhost
		}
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
	pill := unreadBadge(m, displayed, visual, instant, tokens)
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
			visual.Set(pose{scale, opacity})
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
	initialized := false
	readers.WatchSnapshot(func() bellInput {
		return bellInput{count(), active(), reduce.Get() || readers.Resolve(o.Disabled, o.DisabledFunc) || !inView.Get() || !c.WindowActive().Get() || c.WindowHidden().Get(), tokens.Get()}
	}, func(cur, prev bellInput) {
		if !initialized || cur.still || c.Instant() || disabled() {
			initialized = true
			stop()
			return
		}
		if cur.open == prev.open && cur.count == prev.count && cur.tok == prev.tok {
			return
		}
		now := c.Now()
		if cur.open != prev.open {
			bell.StartTilt(now, cur.open, bellMotionConfig)
		}
		if cur.count > prev.count {
			bell.TriggerRing(now, cur.open, bellMotionConfig)
		}
		if cur.count != prev.count {
			suppress := prev.count > 0 && !badgeInView.Peek()
			instant.Set(suppress || displayed.Peek() == 0)
			if suppress {
				pulse.Reset()
				visual.Set(pose{1, 1})
				displayed.Set(cur.count)
			} else {
				retargetBadge(&pulse, now, cur.count, prev.count)
				if cur.count > 0 {
					displayed.Set(cur.count)
				}
			}
		}
		icon.Repaint()
		if sample(now) {
			loop.Start()
		} else {
			loop.Stop()
		}
	})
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

func unreadBadge(m bellMetrics, count ui.Reader[int], visual ui.Reader[pose], instant ui.Reader[bool], tokens ui.Reader[*theme.Tokens]) ui.Element {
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
	pill := badge.Badge(badge.Options{Dot: true, Decorative: true, Tone: badge.BadgeNeutral})
	pill.Style(s.Position(s.Absolute), s.InsetEnd(s.Offset(m.badgeOffsetEnd)), s.Top(s.Offset(m.badgeOffsetTop)), s.Height(m.badgeHeight), s.Width(width), s.Radius(theme.RadiusPill),
		s.Background(func() s.Color { return tokens.Get().Text.Primary }), s.Overflow(s.Clip), s.Align(s.Center), s.Justify(s.Center),
		ui.LivePose(func() s.Transform { return s.Transform{Scale: visual.Get().scale} }),
		ui.LiveOpacity(func() float32 { return visual.Get().opacity }),
		motion.Animate(&ui.Transition{Width: true, Position: true, Animation: motion.SpringNumericCompact}, instant.Get),
	).Hidden(func() bool { return count.Get() == 0 }).IgnoreInput(true)
	pill.Children(func() {
		motion.NumericText(text, func() float64 { return float64(count.Get()) }, motion.NumericOptions{Tempo: motion.NumericCompact, ReduceMotionFunc: instant.Get}).
			Style(paintutil.MicroSize(tokens), s.FontWeight(600), s.LineHeight(1),
				s.TextColor(func() s.Color { return tokens.Get().Surface.Canvas }), s.SingleLine(true)).AccessHidden(true)
	})
	return pill
}

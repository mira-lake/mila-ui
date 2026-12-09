package notificationcenter

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/bellcore"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var badgeMotionConfig = bellcore.BadgeConfig{
	EnterDuration: theme.DurationSpring,
	PopDuration:   theme.DurationSlow,
	ExitDuration:  theme.DurationFast,
}

// badgeInstantAnim synchronizes MyGo's native ContentTransition record
// immediately without animating so a subsequent positive arrival can still roll
// smoothly from the displayed numeral.
var badgeInstantAnim = ui.Animation{Duration: -1}

type badgeStateKey struct{}

type badgeMotionState struct {
	owner       any
	initialized bool
	wasVisible  bool
	lastCount   int
	lastDisplay string
	lastWidth   float32
	exitCount   int
	exitDisplay string
	exitWidth   float32
	motion      bellcore.BadgeMotion
}

func (st *badgeMotionState) snap(count int) {
	st.motion.Reset()
	st.exitCount = 0
	st.exitDisplay = ""
	st.exitWidth = 0
	st.lastCount = count
}

func measureBadgePill(c *ui.Context, count int, metrics bellMetrics) (string, float32) {
	tok := theme.TokensOf(c)
	display := badge.FormatBadgeCount(count, 0)
	width, _ := c.MeasureText(0, ui.Span{Text: display, Font: tok.Typography.UIFont, Size: tok.Typography.Micro, Weight: 600, Features: "tnum"})
	return display, max(metrics.badgeMinWidth, width+metrics.badgePadX)
}

func unreadBadge(c *ui.Context, owner any, triggerHandle *ui.Handle, tok *theme.Tokens, metrics bellMetrics, count int, anchorInView, disabledNow, deferLate, reduced bool) (active bool, syncDisabled func() bool) {
	c.Key("unread-badge")
	pill := badge.Badge(c, badge.Options{Dot: true, Decorative: true, Tone: badge.BadgeNeutral})
	st := ui.Local(pill, badgeStateKey{}, func() badgeMotionState { return badgeMotionState{} })

	rebound := !st.initialized || st.owner != owner
	disabled := disabledNow || pill.IsDisabled()
	// Use the badge's own committed visibility once it was already visible on
	// the preceding frame so a scrolled-off badge never burns frames while only
	// the lower edge of its 40-DIP trigger remains onscreen. When transitioning
	// from hidden to visible, fall back to anchorInView for the initial frame.
	inView := anchorInView
	if !rebound && st.wasVisible {
		inView = pill.InView()
	}
	hardSuppressed := motion.Reduced(c, reduced) || c.Instant() || disabled || c.WindowHidden() || !c.WindowActive() || !inView
	now := c.Now()

	// When a late-disabled ancestor may have re-enabled on this exact frame,
	// keep displaying the previously committed count so native width/numeral
	// transitions start from the real prior visual state without an inverted
	// flash; the wrapper's paint check absorbs the change silently if still
	// disabled or triggers the follow-up animated frame if re-enabled.
	effectiveCount := count
	if !rebound && !hardSuppressed && deferLate {
		effectiveCount = st.lastCount
	}
	display, pillWidth := measureBadgePill(c, effectiveCount, metrics)

	switch {
	case rebound:
		st.owner = owner
		st.initialized = true
		st.wasVisible = false
		st.snap(effectiveCount)
	case hardSuppressed:
		st.snap(effectiveCount)
	case deferLate:
		saved := st.lastCount
		st.snap(saved)
	default:
		if effectiveCount != st.lastCount {
			curScale, curOpacity, done := st.motion.Sample(now, badgeMotionConfig)
			if done {
				curScale, curOpacity = 1, 1
			}
			switch {
			case st.lastCount == 0 && effectiveCount > 0:
				st.motion.Mode = bellcore.BadgeEnter
				st.motion.StartAt = now
				st.motion.LastAt = now
				st.motion.FromScale = max(bellcore.BadgeEnterStartScale, min(curScale, 1))
				if done {
					st.motion.FromScale = bellcore.BadgeEnterStartScale
					st.motion.FromOpacity = bellcore.BadgeEnterStartOpacity
				} else {
					st.motion.FromOpacity = max(bellcore.BadgeEnterStartOpacity, curOpacity)
				}
				st.exitCount = 0
				st.exitDisplay = ""
				st.exitWidth = 0
			case st.lastCount > 0 && effectiveCount == 0:
				st.motion.Mode = bellcore.BadgeExit
				st.motion.StartAt = now
				st.motion.LastAt = now
				st.motion.FromScale = curScale
				st.motion.FromOpacity = curOpacity
				st.exitCount = st.lastCount
				if st.lastDisplay != "" {
					st.exitDisplay = st.lastDisplay
					st.exitWidth = st.lastWidth
				} else {
					st.exitDisplay, st.exitWidth = measureBadgePill(c, st.lastCount, metrics)
				}
			case effectiveCount > st.lastCount:
				st.motion.Mode = bellcore.BadgePop
				st.motion.StartAt = now
				st.motion.LastAt = now
				st.motion.FromScale = curScale
				st.motion.FromOpacity = 1
				st.exitCount = 0
				st.exitDisplay = ""
				st.exitWidth = 0
			default:
				// Decreases to a positive count let NumericText roll downward cleanly without pop.
				if st.motion.Mode == bellcore.BadgeExit {
					st.snap(effectiveCount)
				}
			}
			st.lastCount = effectiveCount
		}
	}

	if effectiveCount > 0 {
		st.lastDisplay = display
		st.lastWidth = pillWidth
	}

	scale, opacity, done := st.motion.Sample(now, badgeMotionConfig)
	if done && st.motion.Mode != bellcore.BadgeIdle {
		st.snap(effectiveCount)
		scale, opacity = 1, 1
	}

	exiting := st.motion.Mode == bellcore.BadgeExit
	entering := st.motion.Mode == bellcore.BadgeEnter
	visible := effectiveCount > 0 || exiting
	st.wasVisible = visible

	shownText := display
	shownValue := float64(effectiveCount)
	shownWidth := pillWidth
	if exiting && st.exitDisplay != "" {
		shownText = st.exitDisplay
		shownValue = float64(st.exitCount)
		shownWidth = max(metrics.badgeMinWidth, st.exitWidth)
	}

	pill.Absolute().End(metrics.badgeOffsetEnd).Top(metrics.badgeOffsetTop).Size(shownWidth, metrics.badgeHeight).Radius(theme.RadiusPill).
		Background(tok.Text.Primary).Clip().Center().TransformOrigin(.5, .5).Hidden(!visible)

	if visible {
		if scale != 1 {
			pill.Scale(scale, scale)
		}
		if opacity != 1 {
			pill.Opacity(opacity)
		}
	}

	animating := st.motion.Mode != bellcore.BadgeIdle && !hardSuppressed && !deferLate
	if animating {
		motion.RequestContextFrame(c)
		watch := paintutil.WatchDisabledHandle(c, triggerHandle)
		pill.Draw(func(p *ui.Painter, r ui.Rect) {
			if watch.Disabled(c) || !paintutil.PaintActive(c, r, p.Visible()) {
				st.snap(st.lastCount)
			}
		})
	}

	still := hardSuppressed || !visible
	// Keep the position/width transition registered throughout visible frames
	// (including exit and mid-exit re-entry) so in-flight width springs settle
	// or retarget smoothly instead of snapping to target width.
	if !still {
		if rebound || deferLate {
			pill.Transition(ui.ElementTransition{Position: true, Width: true, Duration: -1})
		} else {
			pill.Transition(ui.ElementTransition{Position: true, Width: true, Animation: &overlay.NumericPillTransition})
		}
	}
	pill.Children(func() {
		c.Key("count")
		opts := motion.NumericOptions{
			Tempo:        motion.NumericCompact,
			ReduceMotion: still,
		}
		if !still && (entering || exiting || rebound || deferLate) {
			opts.Animation = &badgeInstantAnim
		}
		motion.NumericText(c, shownText, shownValue, opts).
			FontSize(tok.Typography.Micro).FontWeight(600).LineHeight(1).TextColor(tok.Surface.Canvas).SingleLine().AccessHidden(true)
	})

	pendingCount := count
	syncDisabled = func() bool {
		changed := st.lastCount != pendingCount || st.motion.Mode != bellcore.BadgeIdle
		st.snap(pendingCount)
		return changed
	}
	return animating, syncDisabled
}

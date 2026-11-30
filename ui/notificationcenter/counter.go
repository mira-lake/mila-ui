package notificationcenter

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	badgeEnterDuration = theme.DurationSpring
	badgePopDuration   = theme.DurationSlow
	badgeExitDuration  = theme.DurationFast

	badgeEnterStartScale   = float32(0.68)
	badgeEnterStartOpacity = float32(0.85)
	badgeEnterPeakScale    = float32(1.14)
	badgeEnterPeakAt       = float32(0.46)
	badgeEnterFadeAt       = float32(0.30)

	badgePopPeakScale = float32(1.18)
	badgePopPeakAt    = float32(0.34)

	badgeExitEndScale = float32(0.62)
)

// badgeInstantAnim synchronizes MyGo's native ContentTransition record
// immediately without animating so a subsequent positive arrival can still roll
// smoothly from the displayed numeral.
var badgeInstantAnim = ui.Animation{Duration: -1}

type badgeAnimMode uint8

const (
	badgeIdle badgeAnimMode = iota
	badgeEnter
	badgePop
	badgeExit
)

type badgeStateKey struct{}

type badgeMotionState struct {
	owner       *State
	initialized bool
	wasVisible  bool
	lastCount   int
	lastDisplay string
	lastWidth   float32
	exitCount   int
	exitDisplay string
	exitWidth   float32
	mode        badgeAnimMode
	startAt     time.Time
	lastAt      time.Time
	fromScale   float32
	fromOpacity float32
}

func (st *badgeMotionState) snap(count int) {
	st.mode = badgeIdle
	st.startAt = time.Time{}
	st.lastAt = time.Time{}
	st.fromScale = 1
	st.fromOpacity = 1
	st.exitCount = 0
	st.exitDisplay = ""
	st.exitWidth = 0
	st.lastCount = count
}

func (st *badgeMotionState) sampleTime(now time.Time) time.Time {
	if !st.lastAt.IsZero() && now.Before(st.lastAt) {
		return st.lastAt
	}
	st.lastAt = now
	return now
}

func (st *badgeMotionState) duration() time.Duration {
	switch st.mode {
	case badgeEnter:
		return badgeEnterDuration
	case badgePop:
		return badgePopDuration
	case badgeExit:
		return badgeExitDuration
	default:
		return 0
	}
}

func (st *badgeMotionState) sample(now time.Time) (scale, opacity float32, done bool) {
	if st.mode == badgeIdle {
		return 1, 1, true
	}
	dur := st.duration()
	if dur <= 0 {
		return 1, 1, true
	}
	at := st.sampleTime(now)
	elapsed := at.Sub(st.startAt)
	if elapsed <= 0 {
		return st.fromScale, st.fromOpacity, false
	}
	if elapsed >= dur {
		if st.mode == badgeExit {
			return badgeExitEndScale, 0, true
		}
		return 1, 1, true
	}
	u := float32(float64(elapsed) / float64(dur))
	switch st.mode {
	case badgeEnter:
		scale = badgeTwoPhasePeak(st.fromScale, badgeEnterPeakScale, 1, badgeEnterPeakAt, u)
		fade := min(float32(1), u/badgeEnterFadeAt)
		opacity = st.fromOpacity + (1-st.fromOpacity)*fade
		return scale, opacity, false
	case badgePop:
		scale = badgeTwoPhasePeak(st.fromScale, badgePopPeakScale, 1, badgePopPeakAt, u)
		return scale, 1, false
	case badgeExit:
		scale = st.fromScale + (badgeExitEndScale-st.fromScale)*badgeEaseInOutQuad(u)
		opacity = st.fromOpacity * (1 - badgeEaseOutQuad(u))
		return scale, opacity, false
	default:
		return 1, 1, true
	}
}

func badgeTwoPhasePeak(from, peak, to, peakAt, u float32) float32 {
	if u <= peakAt {
		t := u / peakAt
		return from + (peak-from)*badgeEaseOutCubic(t)
	}
	t := (u - peakAt) / (1 - peakAt)
	return peak + (to-peak)*badgeEaseInOutCubic(t)
}

func badgeEaseOutCubic(t float32) float32 {
	inv := 1 - t
	return 1 - inv*inv*inv
}

func badgeEaseInOutCubic(t float32) float32 {
	if t < 0.5 {
		return 4 * t * t * t
	}
	inv := -2*t + 2
	return 1 - inv*inv*inv/2
}

func badgeEaseOutQuad(t float32) float32 {
	inv := 1 - t
	return 1 - inv*inv
}

func badgeEaseInOutQuad(t float32) float32 {
	if t < 0.5 {
		return 2 * t * t
	}
	inv := -2*t + 2
	return 1 - inv*inv/2
}

func measureBadgePill(c *ui.Context, count int) (string, float32) {
	display := badge.FormatBadgeCount(count, 0)
	width, _ := c.MeasureText(0, ui.Span{Text: display, Font: c.Theme().Font, Size: theme.FontMicro, Weight: 600, Features: "tnum"})
	return display, max(float32(18), width+6)
}

func unreadBadge(c *ui.Context, s *State, tok *theme.Tokens, count int, anchorInView, disabledNow, deferLate, reduced bool) (active bool, syncDisabled func() bool) {
	c.Key("unread-badge")
	pill := badge.Badge(c, badge.Options{Dot: true, Decorative: true, Tone: badge.BadgeNeutral})
	st := ui.Local(pill, badgeStateKey{}, func() badgeMotionState { return badgeMotionState{} })

	rebound := !st.initialized || st.owner != s
	disabled := disabledNow || pill.IsDisabled()
	// Use the badge's own committed visibility once it was already visible on
	// the preceding frame so a scrolled-off badge never burns frames while only
	// the lower edge of its 40-DIP trigger remains onscreen. When transitioning
	// from hidden to visible, fall back to anchorInView for the initial frame.
	inView := anchorInView
	if !rebound && st.wasVisible {
		inView = pill.InView()
	}
	hardSuppressed := reduced || c.Preferences().ReduceMotion || c.Instant() || disabled || c.WindowHidden() || !c.WindowActive() || !inView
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
	display, pillWidth := measureBadgePill(c, effectiveCount)

	switch {
	case rebound:
		st.owner = s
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
			curScale, curOpacity, done := st.sample(now)
			if done {
				curScale, curOpacity = 1, 1
			}
			switch {
			case st.lastCount == 0 && effectiveCount > 0:
				st.mode = badgeEnter
				st.startAt = now
				st.lastAt = now
				st.fromScale = max(badgeEnterStartScale, min(curScale, 1))
				if done {
					st.fromScale = badgeEnterStartScale
					st.fromOpacity = badgeEnterStartOpacity
				} else {
					st.fromOpacity = max(badgeEnterStartOpacity, curOpacity)
				}
				st.exitCount = 0
				st.exitDisplay = ""
				st.exitWidth = 0
			case st.lastCount > 0 && effectiveCount == 0:
				st.mode = badgeExit
				st.startAt = now
				st.lastAt = now
				st.fromScale = curScale
				st.fromOpacity = curOpacity
				st.exitCount = st.lastCount
				if st.lastDisplay != "" {
					st.exitDisplay = st.lastDisplay
					st.exitWidth = st.lastWidth
				} else {
					st.exitDisplay, st.exitWidth = measureBadgePill(c, st.lastCount)
				}
			case effectiveCount > st.lastCount:
				st.mode = badgePop
				st.startAt = now
				st.lastAt = now
				st.fromScale = curScale
				st.fromOpacity = 1
				st.exitCount = 0
				st.exitDisplay = ""
				st.exitWidth = 0
			default:
				// Decreases to a positive count let NumericText roll downward cleanly without pop.
				if st.mode == badgeExit {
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

	scale, opacity, done := st.sample(now)
	if done && st.mode != badgeIdle {
		st.snap(effectiveCount)
		scale, opacity = 1, 1
	}

	exiting := st.mode == badgeExit
	entering := st.mode == badgeEnter
	visible := effectiveCount > 0 || exiting
	st.wasVisible = visible

	shownText := display
	shownValue := float64(effectiveCount)
	shownWidth := pillWidth
	if exiting && st.exitDisplay != "" {
		shownText = st.exitDisplay
		shownValue = float64(st.exitCount)
		shownWidth = max(float32(18), st.exitWidth)
	}

	pill.Absolute().End(-5).Top(-5).Size(shownWidth, 18).Radius(9).
		Background(tok.Text.Primary).Clip().Center().TransformOrigin(.5, .5).Hidden(!visible)

	if visible {
		if scale != 1 {
			pill.Scale(scale, scale)
		}
		if opacity != 1 {
			pill.Opacity(opacity)
		}
	}

	animating := st.mode != badgeIdle && !hardSuppressed && !deferLate
	if animating {
		c.AnimationFrame()
		watch := paintutil.WatchDisabledHandle(c, &s.trigger)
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
			FontSize(theme.FontMicro).FontWeight(600).LineHeight(1).TextColor(tok.Surface.Canvas).SingleLine().AccessHidden(true)
	})

	pendingCount := count
	syncDisabled = func() bool {
		changed := st.lastCount != pendingCount || st.mode != badgeIdle
		st.snap(pendingCount)
		return changed
	}
	return animating, syncDisabled
}

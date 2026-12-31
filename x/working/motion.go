package working

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/workingcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	workingRipplePeriod  = 2200 * time.Millisecond
	thinkingRipplePeriod = 2850 * time.Millisecond
)

type workingAfterglow = workingcore.WorkingAfterglow

// Paint callbacks return the requested cadence. Zero means settled.
type paintRate uint8

const (
	quiet paintRate = iota
	ambient
	interactive
	fading
	moonRate
	starRate
)

// Afterglow keeps the ambient cadence but has a target at rest.
func glowRate(active bool, glow float32) paintRate {
	if active {
		return ambient
	}
	if glow > 0 {
		return fading
	}
	return quiet
}

// bindPaint owns one cancellable deadline per drawing. A clipped drawing may
// vanish without another Draw, so visibility and teardown also cancel it.
// The layout can share the same reduced-motion preference.
func bindPaint(el ui.Element, track, pause func(), draw func(*ui.Painter, ui.Rect, *theme.Tokens, bool) paintRate) ui.Reader[bool] {
	c := ui.Current()
	tokens := theme.TokensOf()
	reduced := motion.Reduced()
	ambientPace := motion.PaceOf(motion.CadenceAmbient)
	enterPace := motion.PaceOf(motion.CadenceInteractive)
	gate := overlay.TrackAvailability(el, nil, nil)
	pacer := mount.NewFramePacer(c, el)
	var disposed bool
	// Instant is cleared between layout and paint and sends no notification.
	// Drive finite transitions before layout so even an interruption with no
	// input change can settle the very next frame. Only repaint when due.
	var transitionDue time.Time
	transition := ui.OnFrame(func(f ui.Frame) bool {
		if disposed || !el.Valid() || transitionDue.IsZero() {
			return false
		}
		if c.Instant() {
			pause()
		} else if f.Now.Before(transitionDue) {
			return true
		}
		el.Repaint()
		return false
	})
	transition.Stop()
	ui.OnCleanup(func() {
		disposed = true
		transition.Stop()
		pacer.Cancel()
		el = ui.Element{}
	})
	ui.Watch(func() bool { return gate.Get().InView }, func(in, was bool) {
		if !in && was {
			transition.Stop()
			pacer.Cancel()
			pause()
		}
	})
	readers.WatchChange(func() any {
		return [2]motion.FramePace{ambientPace.Get(), enterPace.Get()}
	}, func() {
		pacer.Cancel()
	})
	windowPaused := ui.NewMemo(func() bool {
		a := gate.Get()
		return a.Hidden || a.Inactive
	})
	ui.Effect(func() {
		track()
		_ = tokens.Get()
		_ = ambientPace.Get()
		_ = enterPace.Get()
		paused, reduce := windowPaused.Get(), reduced.Get()
		transition.Stop()
		if paused || reduce || c.Instant() {
			pacer.Cancel()
			pause()
		}
		if !disposed && el.Valid() {
			el.Repaint()
		}
	})
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		if disposed {
			return
		}
		transitionDue = time.Time{}
		disabled := p.Disabled()
		availability := gate.Peek()
		if availability.Hidden || !paintutil.VisibleOverlap(r, p.Visible()) {
			pacer.Cancel()
			pause()
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		allowed := !disabled && !availability.Inactive && !p.ReduceMotion() && !reduced.Peek()
		rate := draw(p, r, tok, allowed)
		pace := ambientPace.Peek()
		switch rate {
		case quiet:
			pacer.Cancel()
			return
		case interactive:
			pace = enterPace.Peek()
		case moonRate:
			pace = pace.Cap(20)
		case starRate:
			pace = pace.Cap(5)
		}
		if rate == interactive || rate == fading {
			fps := pace.EffectiveFPS(p.Accelerated())
			var d time.Duration
			if fps > 0 && !(rate == interactive && pace.FPS == motion.FPSAuto) {
				// A finite handoff always needs a final sample, even when
				// the next permitted ambient frame is minutes away.
				d = min(motion.BoundedFrameDelay(fps, 0), workingWordEnter+workingWordStagger)
			}
			pacer.Cancel()
			transitionDue = p.Now().Add(d)
			transition.Start()
			return
		}
		if fps := pace.EffectiveFPS(p.Accelerated()); fps > 0 {
			if _, ok := motion.FrameInterval(float64(fps)); !ok {
				pacer.Cancel()
				return
			}
		}
		pacer.Request(p, pace)
	})
	return reduced
}

// workingBarClock coordinates the single shared phase used by the default
// activity dot and the status text inside one Bar.
type workingBarClock struct {
	last   time.Time
	phase  float64
	moving bool
}

func (k *workingBarClock) step(now time.Time, period time.Duration, moving, animate bool) float64 {
	if !animate || period <= 0 {
		k.last, k.moving = now, false
		return k.phase
	}
	if now == k.last && k.moving == moving {
		return k.phase
	}
	dt := now.Sub(k.last)
	if moving {
		if k.last.IsZero() || (!k.moving && dt > 250*time.Millisecond) {
			k.phase = 0
		} else if k.moving && dt > 0 {
			// Reduce long intervals before converting to floating point.
			if dt > 250*time.Millisecond {
				dt %= period
			}
			k.phase = math.Mod(k.phase+float64(dt)/float64(period), 1)
		}
	}
	k.last, k.moving = now, moving
	return k.phase
}

package working

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/workingcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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

func bindStatePaint[T comparable](el ui.Element, state ui.Reader[T], pause func(), draw func(*ui.Painter, ui.Rect, *theme.Tokens, T, bool) paintRate) {
	bindPaint(el, func() { state.Get() }, pause, func(p *ui.Painter, r ui.Rect, tok *theme.Tokens, allowed bool) paintRate {
		return draw(p, r, tok, state.Peek(), allowed)
	})
}

// bindPaint owns one cancellable deadline per drawing. A clipped drawing may
// vanish without another Draw, so visibility and teardown also cancel it.
func bindPaint(el ui.Element, track, pause func(), draw func(*ui.Painter, ui.Rect, *theme.Tokens, bool) paintRate) {
	c := ui.Current()
	tokens := theme.TokensOf()
	reduced := motion.Reduced(false)
	ambientPace := motion.PaceOf(motion.CadenceAmbient)
	enterPace := motion.PaceOf(motion.CadenceInteractive)
	inView := el.InView(ui.InViewOptions{})
	var cancel func()
	var due time.Time
	var interval time.Duration
	var disposed bool
	stop := func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}
	// Instant is cleared between layout and paint and sends no notification.
	// Drive finite transitions before layout so even an interruption with no
	// input change can settle the very next frame. Only repaint when due.
	var transitionDue time.Time
	transition := ui.OnFrame(func(f ui.Frame) bool {
		if transitionDue.IsZero() {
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
	ui.OnCleanup(func() { disposed = true; stop() })
	ui.Watch(inView.Get, func(in, was bool) {
		if !in && was {
			transition.Stop()
			stop()
			pause()
		}
	})
	ui.Effect(func() {
		track()
		_ = tokens.Get()
		_ = ambientPace.Get()
		_ = enterPace.Get()
		active, hidden, reduce := c.WindowActive().Get(), c.WindowHidden().Get(), reduced.Get()
		transition.Stop()
		if hidden || !active || reduce || c.Instant() {
			stop()
			pause()
		}
		el.Repaint()
	})
	wake := func() {
		cancel = nil
		if !disposed && el.Valid() {
			el.Repaint()
		}
	}
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		if disposed {
			return
		}
		transitionDue = time.Time{}
		disabled := p.Disabled()
		if c.WindowHidden().Peek() || !paintutil.VisibleOverlap(r, p.Visible()) {
			stop()
			pause()
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		allowed := !disabled && c.WindowActive().Peek() && !p.ReduceMotion() && !reduced.Peek()
		rate := draw(p, r, tok, allowed)
		pace := ambientPace.Peek()
		switch rate {
		case quiet:
			stop()
			return
		case interactive:
			pace = enterPace.Peek()
		case moonRate:
			pace = pace.Cap(20)
		case starRate:
			pace = pace.Cap(5)
		}
		fps := pace.EffectiveFPS(p.Accelerated())
		var d time.Duration
		if fps > 0 && !(rate == interactive && pace.FPS == motion.FPSAuto) {
			delay := float64(time.Second) / float64(fps)
			if delay >= 1<<63 {
				stop()
				return
			}
			d = max(time.Nanosecond, time.Duration(delay))
		}
		at := p.Now().Add(d)
		if rate == interactive || rate == fading {
			stop()
			transitionDue = at
			transition.Start()
			return
		}
		// Continuous effects only need the painter or a cancellable deadline.
		if d == 0 {
			stop()
			p.AnimationFrame()
			return
		}
		if cancel != nil && d == interval && !at.Before(due) {
			return
		}
		stop()
		due, interval, cancel = at, d, c.After(d, wake)
	})
}

// workingBarClock coordinates the single shared phase used by the default
// activity dot and the status text inside one WorkingBar.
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
		} else if k.moving && dt > 0 && dt <= 250*time.Millisecond {
			k.phase = math.Mod(k.phase+float64(dt)/float64(period), 1)
		}
	}
	k.last, k.moving = now, moving
	return k.phase
}

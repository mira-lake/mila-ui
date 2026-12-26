package toggle

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/spinnerpaint"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
)

var busyShieldStyle = s.Of(
	s.Position(s.Absolute),
	s.Insets(0),
	s.ZIndex(100),
)

func mountInertShield(inert prop.Bool) {
	if inert == nil {
		return
	}
	ui.ButtonBase().
		Style(busyShieldStyle).
		Disabled(true).
		AccessHidden(true).
		Hidden(func() bool { return !inert() })
}

func busyArc(ink ui.Reader[s.Color], disabled ui.Reader[bool], reduced ui.Reader[bool], liveInk func(*ui.Painter) s.Color) ui.Element {
	c := ui.Current()
	pace := motion.PaceOf(motion.CadenceAmbient)
	hidden := c.WindowHidden()
	active := c.WindowActive()

	arc := ui.Box().
		Style(s.Width(14), s.Height(14), s.NoShrink(true)).
		AccessHidden(true)
	inView := arc.InView(ui.InViewOptions{})

	alive := true
	var (
		stepCancel func()
		stepAt     time.Time
	)
	cancelStep := func() {
		if stepCancel != nil {
			stepCancel()
			stepCancel = nil
			stepAt = time.Time{}
		}
	}
	scheduleStep := func(now time.Time, delay time.Duration) {
		const step = spinnerpaint.ArcPeriod / 16
		if delay <= 0 {
			delay = step
		}
		at := now.Add(delay)
		if stepCancel != nil && !at.Before(stepAt) {
			return
		}
		cancelStep()
		stepAt = at
		stepCancel = c.After(delay, func() {
			stepCancel = nil
			stepAt = time.Time{}
			if alive && arc.Valid() {
				arc.Repaint()
			}
		})
	}
	ui.OnCleanup(func() {
		alive = false
		cancelStep()
	})

	type busyArcEnv struct {
		hidden, active, inView, disabled, reduced bool
		ink                                       s.Color
		pace                                      motion.FramePace
	}
	readers.WatchAny(func() any {
		return busyArcEnv{
			hidden:   hidden.Get(),
			active:   active.Get(),
			inView:   inView.Get(),
			disabled: disabled.Get(),
			reduced:  reduced.Get(),
			ink:      ink.Get(),
			pace:     pace.Get(),
		}
	}, func(nextRaw, prevRaw any) {
		next := nextRaw.(busyArcEnv)
		if next.hidden || !next.active || !next.inView || next.disabled || next.reduced {
			cancelStep()
		}
		if prevRaw != nil && arc.Valid() {
			arc.Repaint()
		}
	})

	arc.Draw(func(p *ui.Painter, r ui.Rect) {
		clip := p.Visible()
		if !paintutil.VisibleOverlap(r, clip) {
			cancelStep()
			return
		}
		head := -math.Pi / 2
		dis := p.Disabled() || disabled.Peek()
		red := reduced.Peek()
		activeNow := !hidden.Peek() && active.Peek() && inView.Peek()
		if !dis && !red && activeNow {
			// Sixteen discrete positions retain the busy thumb's 75 ms cadence.
			const step = spinnerpaint.ArcPeriod / 16
			now := p.Now()
			sample := now.Truncate(step)
			head = spinnerpaint.ArcHead(sample, false)
			delay := sample.Add(step).Sub(now)
			if fps := pace.Peek().EffectiveFPS(p.Accelerated()); fps > 0 && float64(fps) < 1/step.Seconds() {
				if d := float64(time.Second) / float64(fps); d < 1<<63 {
					delay = time.Duration(d)
				}
			}
			scheduleStep(now, delay)
		} else {
			cancelStep()
		}
		col := ink.Peek()
		if liveInk != nil {
			if live := liveInk(p); live.A != 0 {
				col = live
			}
		}
		if col.Themed() {
			if nt := p.Theme(); nt != nil {
				col = nt.Resolve(col)
			}
		}
		spinnerpaint.PaintArc(p, r, col, s.Transparent, head)
	})
	return arc
}

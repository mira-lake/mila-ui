package timerexamples

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/timer"
)

// Clock holds host-owned elapsed duration, start timestamp, and phase for interactive timer examples.
type Clock struct {
	Elapsed time.Duration
	Started time.Time
	Phase   timer.Status
}

// ElapsedAt returns the total elapsed duration at now without mutating the clock.
func (clock Clock) ElapsedAt(now time.Time) time.Duration {
	if clock.Phase == timer.Running {
		return clock.Elapsed + max(0, now.Sub(clock.Started))
	}
	return clock.Elapsed
}

// Model holds host-owned clock state for interactive countdown and stopwatch examples.
type Model struct {
	Clock *ui.Signal[Clock]
}

// Timer06 demonstrates a 15-second countdown timer with start, pause, reset controls,
// and visibility-aware scheduling.
//
//mila:example Timer-06
func Timer06(model *Model) {
	// Retain model.Clock (ui.NewSignal(Clock{})) on the owning window model.
	c := ui.Current()
	total := 15 * time.Second
	value := ui.NewSignal(total)
	status := ui.NewSignal(timer.Idle)
	controls := timer.Controls(value.Get, timer.Options{
		Label:     prop.Str("Remaining time"),
		Variant:   timer.Outline,
		Status:    status.Get,
		Countdown: true,
		Caption:   prop.Str("Left"),
	}, timer.ControlOptions{
		OnStart: func() {
			now := c.Now()
			clock := model.Clock.Peek()
			if clock.ElapsedAt(now) >= total {
				clock.Elapsed = 0
			}
			clock.Started, clock.Phase = now, timer.Running
			model.Clock.Set(clock)
		},
		OnPause: func() {
			model.Clock.Set(Clock{Elapsed: model.Clock.Peek().ElapsedAt(c.Now()), Phase: timer.Paused})
		},
		OnReset: func() { model.Clock.Set(Clock{}) },
	})
	inView, hidden, active := controls.InView(ui.InViewOptions{}), c.WindowHidden(), c.WindowActive()
	type schedule struct {
		clock   Clock
		visible bool
	}
	ui.Watch(func() schedule {
		return schedule{model.Clock.Get(), active.Get() && !hidden.Get() && inView.Get()}
	}, func(current, _ schedule) {
		var cancel, refresh func()
		refresh = func() {
			clock := current.clock
			elapsed := clock.ElapsedAt(c.Now())
			duration, phase := max(0, total-elapsed), clock.Phase
			if duration == 0 {
				phase = timer.Finished
				if clock.Phase == timer.Running {
					model.Clock.Set(Clock{Elapsed: total, Phase: timer.Finished})
				}
			} else if phase == timer.Running && duration <= 5*time.Second {
				phase = timer.Ending
			}
			value.Set(duration)
			status.Set(phase)
			if current.visible && clock.Phase == timer.Running && phase != timer.Finished {
				cancel = c.After((duration-1)%time.Second+1, refresh)
			}
		}
		refresh()
		ui.OnCleanup(func() {
			if cancel != nil {
				cancel()
			}
		})
	})
}

// Timer07 demonstrates a decimal stopwatch with start, pause, reset controls,
// and visibility-aware scheduling.
//
//mila:example Timer-07
func Timer07(model *Model) {
	// Retain model.Clock (ui.NewSignal(Clock{})) on the owning window model.
	c := ui.Current()
	value := ui.NewSignal(time.Duration(0))
	status := ui.NewSignal(timer.Idle)
	controls := timer.Controls(value.Get, timer.Options{
		Label:   prop.Str("Elapsed (s)"),
		Variant: timer.Outline,
		Status:  status.Get,
		Format:  timer.Decimal,
		Caption: prop.Str("Elapsed (s)"),
	}, timer.ControlOptions{
		OnStart: func() {
			now := c.Now()
			clock := model.Clock.Peek()
			clock.Started, clock.Phase = now, timer.Running
			model.Clock.Set(clock)
		},
		OnPause: func() {
			model.Clock.Set(Clock{Elapsed: model.Clock.Peek().ElapsedAt(c.Now()), Phase: timer.Paused})
		},
		OnReset: func() { model.Clock.Set(Clock{}) },
	})
	inView, hidden, active := controls.InView(ui.InViewOptions{}), c.WindowHidden(), c.WindowActive()
	type schedule struct {
		clock   Clock
		visible bool
	}
	ui.Watch(func() schedule {
		return schedule{model.Clock.Get(), active.Get() && !hidden.Get() && inView.Get()}
	}, func(current, _ schedule) {
		var cancel, refresh func()
		refresh = func() {
			clock := current.clock
			duration, phase := clock.ElapsedAt(c.Now()), clock.Phase
			value.Set(duration)
			status.Set(phase)
			if current.visible && clock.Phase == timer.Running && phase != timer.Finished {
				cancel = c.After(50*time.Millisecond, refresh)
			}
		}
		refresh()
		ui.OnCleanup(func() {
			if cancel != nil {
				cancel()
			}
		})
	})
}

# Timer

Timer presents task duration, elapsed session time and remaining time using
native MyGo text, icons and timer accessibility semantics. Applications supply
both duration and status. The component creates no clock or background worker.

## Basic readout

Import the timer package and call `timer.Timer` inside a mounted view.

```go
import (
	"time"

	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/timer"
)
```

```go
timer.Timer(func() time.Duration { return 12800 * time.Millisecond }, timer.Options{
	Label:  prop.Str("Task duration"),
	Format: timer.Decimal,
	Status: func() timer.Status { return timer.Running },
})
```

`Soft` is a subtle filled capsule, `Outline` a transparent capsule with a fine
border, and `Plain` an unboxed inline reading. `Small`, `Medium` (default) and
`Large` use 28/36/44-DIP heights with 14/16/20-DIP figures. The icon stays in a
fixed slot. `HideIcon` removes it; `Caption` adds a short caller-localized inline
label, such as “Left”. Keep captions short and put long descriptions outside
the capsule. `Label` supplies the accessible purpose independently of the
visible caption. A missing label uses the library's localized “Timer”.

Digits use tabular features and a cached width reservation so ordinary ticks
keep their width. Crossing into an additional digit/hour field may grow the
readout. Hour fields continue beyond 24 in clock formats.
Hosts must allow enough room for their duration range.

## Formats and states

| Format | Example | Precision |
| --- | --- | --- |
| `Clock` (default) | `01:23`, `1:02:03` | Whole seconds; hours appear when needed |
| `Decimal` | `12.80` | Hundredths of a second |
| `Hours` | `00:01:23` | Whole seconds with an hour field |
| `Compact` | `9m`, `2h 54m`, `14d 9h` | Whole minutes, or days and whole hours from 24h onward |

`timer.FormatDuration` truncates fractional units. For time remaining, use
`timer.FormatCountdown` or set `Countdown: true` on a readout. Both round
positive values up to a second for `Clock` and `Hours`, or to a minute for
`Compact` before splitting into units. A 59s countdown reads `1m` in compact
format. A day is 24h and a zero trailing unit is omitted. `Decimal` keeps
hundredths. All formats clamp negative durations to zero and invalid formats
use `Clock`.

`Idle`, `Running`, `Paused`, `Ending`, `Finished`, `Overdue` and `Unknown` are
caller-supplied facts. A duration of zero never implies completion. `Ending`
is a running countdown requiring attention; it uses warning color. `Finished`
uses a check and success color. `Overdue` uses a crossed timer, danger color and
an explicit `+` before the positive time past the deadline. `Unknown` and invalid
statuses show a dash. Shape and accessible state text distinguish states without
color or motion. Chaining `.Disabled(...)` dims the readout and disables its
composed actions; it does not pause a clock.

Timer uses `ui.RoleTimer`, exposing its formatted value and localized state
without turning every tick into a live announcement. Applications may announce
a meaningful completion once through their own notification flow.

## Actions and caller-owned clocks

`timer.Controls(duration, options, timer.ControlOptions{...})` composes the readout with native
start/pause and reset icon buttons. `Running`/`Ending` offer pause; `Paused`
offers resume; other known states offer start. Start can restart a finished
clock. Missing callbacks disable their action; unknown readings disable
start/pause. Explicit action labels override the library's Chinese/English
labels. Reduced motion (`theme.WithReducedMotion`, `motion.Adopt`, or the system
preference) applies to button feedback. Digits do not animate or flash.

Keep a model per clock and window. In a changing list, use `ui.For` with a
stable clock ID. Pass `remaining.Get` as the `duration` argument and bind
`Options.Status` to the status signal's `Get` method so ticks update
the mounted readout and the toggle keeps keyboard focus. The gallery has
separate owners for directory cards, module examples and detail pages.

Mount the view while its page is active. `InView(ui.InViewOptions{})` tracks
whether the last frame showed any part of the controls inside their clipping
viewport. A watch cancels the next update when the controls leave view or the
window becomes hidden or inactive. On return or remount, the readout catches
up from its deadline. Pausing preserves the fractional time remaining.
Reset, pause, completion and unmount cancel pending updates. Keep completion
effects in the application lifecycle so they can run even when the readout
is offscreen.

This complete countdown consumer demonstrates start, pause, resume, reset and
explicit completion. It uses the window clock, which `ui.Tester` controls.
Each `After` callback targets the next change to the displayed second.

```go
package example

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/timer"
)

const total = 15 * time.Second

// Keep one Countdown per clock and window. Its zero value is idle.
type Countdown struct {
	deadline time.Time
	paused   time.Duration
}

func (m *Countdown) read(now time.Time) (time.Duration, timer.Status) {
	if m.paused > 0 {
		return m.paused, timer.Paused
	}
	if m.deadline.IsZero() {
		return total, timer.Idle
	}
	left := m.deadline.Sub(now)
	switch {
	case left <= 0:
		return 0, timer.Finished
	case left <= 5*time.Second:
		return left, timer.Ending
	default:
		return left, timer.Running
	}
}

func (m *Countdown) View() {
	c := ui.Current()
	left, phase := m.read(c.Now())
	remaining := ui.NewSignal(left)
	status := ui.NewSignal(phase)

	var visible bool
	var cancel func()
	stop := func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}
	ui.OnCleanup(stop)

	var refresh func()
	refresh = func() {
		stop()
		left, phase := m.read(c.Now())
		remaining.Set(left)
		status.Set(phase)
		if visible && (phase == timer.Running || phase == timer.Ending) {
			// Clock rounds up. Wake when the next whole second becomes visible.
			delay := left % time.Second
			if delay == 0 {
				delay = time.Second
			}
			cancel = c.After(delay, refresh)
		}
	}

	controls := timer.Controls(remaining.Get, timer.Options{
		Label:     prop.Str("Time remaining"),
		Caption:   prop.Str("Left"),
		Countdown: true,
		Status:    status.Get,
		Variant:   timer.Outline,
	}, timer.ControlOptions{
		OnStart: func() {
			duration := total
			if m.paused > 0 {
				duration = m.paused
			}
			*m = Countdown{deadline: c.Now().Add(duration)}
			refresh()
		},
		OnPause: func() {
			if left := m.deadline.Sub(c.Now()); left > 0 {
				*m = Countdown{paused: left}
			}
			refresh()
		},
		OnReset: func() {
			*m = Countdown{}
			refresh()
		},
	})
	inView := controls.InView(ui.InViewOptions{})
	ui.Watch(func() bool {
		return inView.Get() && !c.WindowHidden().Get() && c.WindowActive().Get()
	}, func(show, _ bool) {
		visible = show
		refresh()
	})
}
```

To compose different controls, use `Timer` beside existing `button` components
and handle their actions in the same caller model.

## Gallery

| Code | Form |
| --- | --- |
| `Timer-01` | Basic Timer |
| `Timer-02` | Timer Appearance |
| `Timer-03` | Timer Sizes |
| `Timer-04` | Timer Formats |
| `Timer-05` | Timer States |
| `Timer-06` | Countdown Timer |
| `Timer-07` | Timer with Controls |

For event timestamps with explicit observation time, see
[Relative event time](relative-time.md).

[Implementation](../../ui/timer)

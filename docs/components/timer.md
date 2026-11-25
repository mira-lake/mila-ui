# Timer

Timer presents task duration, elapsed session time and remaining time using
native MyGo text, icons and timer accessibility semantics. Applications supply
both duration and status. The component creates no clock or background worker.

## Basic readout

```go
import (
    "time"
    "github.com/mira-lake/mila-ui/ui/timer"
)
```

```go
timer.Timer(c, timer.Options{
    Label: "Task duration", Duration: 12800*time.Millisecond,
    Format: timer.Decimal, Status: timer.Running,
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
readout. The component preserves the full duration rather than clipping it or
wrapping it at 24 hours. Hosts must allow enough room for their duration range.

## Formats and states

| Format | Example | Precision |
| --- | --- | --- |
| `Clock` (default) | `01:23`, `1:02:03` | Whole seconds; hours appear when needed |
| `Decimal` | `12.80` | Hundredths of a second |
| `Hours` | `00:01:23` | Whole seconds; hours always appear |

`FormatDuration` truncates fractional units and clamps negative inputs to zero.
For a remaining-time readout set `Countdown: true`: positive whole-second
formats round up, avoiding a visible zero before the deadline. `Decimal` keeps
hundredth-second precision. Invalid formats use `Clock`.

`Idle`, `Running`, `Paused`, `Ending`, `Finished`, `Overdue` and `Unknown` are
caller-supplied facts. A duration of zero never implies completion. `Ending`
is a running countdown requiring attention; it uses warning color. `Finished`
uses a check and success color. `Overdue` uses a crossed timer, danger color and
an explicit `+` before the positive time past the deadline. `Unknown` and invalid
statuses show a dash. Shape and accessible state text distinguish states without
color or motion. `Disabled` dims the readout and disables its composed actions;
it does not pause a clock.

Timer uses `ui.RoleTimer`, exposing its formatted value and localized state
without turning every tick into a live announcement. Applications may announce
a meaningful completion once through their own notification flow.

## Actions and caller-owned clocks

`Controls(c, options, ControlOptions{...})` composes the readout with native
start/pause and reset icon buttons. `Running`/`Ending` offer pause; `Paused`
offers resume; other known states offer start. Start can restart a finished
clock. Missing callbacks disable their action; unknown readings disable
start/pause. Explicit action labels override the library's Chinese/English
labels. `ReduceMotion` applies to button feedback and always respects the system
preference. Digits do not animate or flash.

Retain the model per instance/window, key sibling instances before construction,
and pass whether their page is active to the scheduling helper. Schedule only while needed, use
elapsed time/deadlines rather than incrementing a counter per frame, and keep
completion effects in the host's action/lifecycle layer. The gallery has separate
owners for directory cards, module examples and detail pages.

`InView` uses the previous committed layout. The helper below asks for one
settling frame when a clock becomes active, a window returns, or size/locale
changes. It requests further ticks only while the controls intersect their
native clipping viewport. The scroll host must also request one settling frame
after changing scroll position or surrounding layout, so re-entry observes the
new geometry; the gallery's existing document scroll tracking does this.
Unmounted previews bootstrap through fresh native local state on remount.
Elapsed time remains in the application model, so returning catches up immediately.
A paused/finished clock and a hidden window request no continuing ticks. Task
completion effects belong to application lifecycle handling, independent of
whether the readout is visible.

This complete countdown consumer demonstrates start, pause, resume, reset and
explicit completion. The time source is MyGo's frame time, which the native
Tester can control.

```go
package example

import (
    "time"

    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/timer"
)

// Countdown is retained by the application, once per instance/window.
type Countdown struct {
    elapsed time.Duration
    started time.Time
    status timer.Status
}

// View is mounted by the application while its page is active.
func (m *Countdown) View(c *ui.Context) {
    const total = 15*time.Second
    now := c.Now()
    elapsed := m.elapsed
    if m.status == timer.Running {
        elapsed += max(0, now.Sub(m.started))
    }
    o := timer.Options{
        Label: "Time remaining", Caption: "Left", Countdown: true,
        Duration: max(0, total-elapsed), Status: m.status, Variant: timer.Outline,
    }
    if elapsed >= total {
        o.Status = timer.Finished
    } else if m.status == timer.Running && o.Duration <= 5*time.Second {
        o.Status = timer.Ending
    }
    controls := timer.Controls(c, o, timer.ControlOptions{
        OnStart: func() {
            if elapsed >= total {
                m.elapsed = 0
            }
            m.started = now
            m.status = timer.Running
        },
        OnPause: func() { m.elapsed = elapsed; m.status = timer.Paused },
        OnReset: func() { m.elapsed = 0; m.status = timer.Idle },
    })
    interval := o.Duration%time.Second
    if interval == 0 { interval = time.Second }
    refreshTimer(c, controls, m.status == timer.Running && o.Status != timer.Finished, interval)
}

type timerViewport struct {
    active bool
    width, height float32
    locale string
}

func refreshTimer(c *ui.Context, controls ui.Element, active bool, interval time.Duration) {
    w, h := c.Size()
    viewport := timerViewport{active && !c.WindowHidden(), w, h, c.Locale()}
    last := ui.Local(controls, "timer-viewport", func() timerViewport { return timerViewport{} })
    if viewport.active && *last != viewport { c.After(0) }
    *last = viewport
    if viewport.active && controls.InView() { c.After(interval) }
}
```

To compose different controls, use `Timer` beside existing `button` components
and handle their actions in the same caller model. Never retain a returned
`ui.Element` across build passes.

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

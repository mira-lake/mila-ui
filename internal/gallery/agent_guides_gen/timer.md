---
packages: ["ui/timer"]
---

# Timer & Relative Time (`ui/timer`)

Duration and countdown readouts (`timer.Timer`, `timer.Controls`) plus elapsed event-timestamp pills (`timer.RelativeTime`) with inspectable absolute-date popovers and deterministic formatting helpers.

## Use / Do Not Use

- Use `timer.Timer` (or `timer.Controls` with start/pause/reset buttons) for elapsed or countdown durations in `Clock`, `Decimal`, `Hours`, or `Compact` formats.
- Use `timer.RelativeTime` for event timestamps relative to an explicit observation time `Now` (e.g., `"3h"`, `"in 2h"`, `"now"`), with hover tooltips and a click-to-inspect absolute date popover.
- Do not expect `ui/timer` to run a background clock, `time.Ticker`, or goroutine; the host supplies `Duration` / `Time` / `Now` and schedules UI refreshes via `c.After(...)` only while visible and active.
- Do not infer `Status` from `Duration == 0`; set `timer.Finished`, `timer.Overdue`, `timer.Ending`, or `timer.Unknown` explicitly.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/timer` (and `github.com/mira-lake/mila-ui/ui/prop` for `prop.Text`).
- Duration readouts: `timer.Timer(duration, o)`, `timer.Controls(duration, o, actions)` (positional `duration func() time.Duration`), `timer.FormatDuration(value, format)`, and `timer.FormatCountdown(value, format)`. `timer.Options` exposes reactive `Label` / `Caption` (`prop.Text`, accepting `prop.Str` or `func() string`), live `Status` (`func() Status`; nil defaults to `timer.Idle`), and mount-time static `Format`, `Variant`, `Size`, `Countdown`, `HideIcon` (wrap in `ui.DynamicOn` to switch dynamically). `timer.ControlOptions` exposes `OnStart`, `OnPause`, `OnReset` plus `prop.Text` `StartLabel`, `PauseLabel`, `ResetLabel`. Enums: `timer.Format` (`timer.Clock`, `timer.Decimal`, `timer.Hours`, `timer.Compact`), `timer.Variant` (`timer.Soft`, `timer.Outline`, `timer.Plain`), `timer.Size` (`timer.Small`, `timer.Medium`, `timer.Large`), `timer.Status` (`timer.Idle`, `timer.Running`, `timer.Paused`, `timer.Ending`, `timer.Finished`, `timer.Overdue`, `timer.Unknown`).
- Event timestamps: `timer.RelativeTime(event, now, o)` (positional `event, now func() time.Time`) and `timer.FormatRelativeTime(event, now, language)` with `timer.RelativeTimeOptions` (`Label` as `prop.Text`).
- Forms: `Timer-01..07` (basic timer, variants, sizes, formats, all 7 statuses, `Countdown: true`, `Controls` with start/pause/reset) and `RelativeTime-01..02` (relative time thresholds and clock controls, exact threshold boundary comparison).

## State, Identity & Host Ownership

- Keep one model per clock or event timestamp per window, key changing lists with `ui.For` by stable ID, and pass reactive getter closures for `duration`, `Options.Status`, `event`, and `now` so ticks update in place and toggle buttons preserve keyboard focus.
- Caller owns elapsed durations, start deadlines (`c.Now()`), `timer.Status`, and event/observation `time.Time` values on the window model.
- No public `Close()` method exists on `ui/timer`; `RelativeTime` popover state cleans up automatically on unmount.
- The host owns completion side effects, notifications, and viewport-aware refresh scheduling (`ui.Watch` over `el.InView(ui.InViewOptions{})`, `!c.WindowHidden().Get()`, and `c.WindowActive().Get()` driving `c.After(...)`, cancelled via `ui.OnCleanup`).

## Key Contracts & Pitfalls

- `timer.Compact` shows minutes, hours and minutes, or days and hours (`9m`, `2h 54m`, `14d 9h`). `timer.FormatDuration` truncates. For remaining time, `Options.Countdown: true` and `timer.FormatCountdown` round positive durations up to a minute in `Compact` or a second in `Clock` and `Hours`. `Decimal` keeps hundredths.
- Chain native `.Disabled(...)` on the returned `ui.Element` (or an ancestor) to dim the readout and disable `Controls` buttons without pausing a caller clock; configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`. Omitting `OnStart` / `OnPause` / `OnReset` disables those individual buttons (`Unknown` status disables start/pause).
- Convert the event `time.Time` returned by `event` to the viewer's time zone (`In(loc)`) before passing it to `timer.RelativeTime` so absolute date tooltips, popovers, and clipboard copy show the intended UTC offset and zone name.
- Zero `event` or `now` timestamps render `"—"`; when `event` is known and only `now` is zero, `RelativeTime` still allows inspecting and copying the full event date. An empty `language` passed to `FormatRelativeTime` selects Chinese (`zh-Hans`).

## Related & Next Hop

- Task and activity indicators: [status-indicator.md](status-indicator.md), [working.md](working.md)
- Data presentation conventions: [patterns-data.md](../patterns-data.md)

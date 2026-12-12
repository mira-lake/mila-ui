---
packages: ["ui/timer"]
---

# Timer & Relative Time (`ui/timer`)

Duration and countdown readouts (`timer.Timer`, `timer.Controls`) plus elapsed event-timestamp pills (`timer.RelativeTime`) with inspectable absolute-date popovers and deterministic formatting helpers.

## Use / Do Not Use

- Use `timer.Timer` (or `timer.Controls` with start/pause/reset buttons) for elapsed or countdown durations in `Clock`, `Decimal`, or `Hours` formats.
- Use `timer.RelativeTime` for event timestamps relative to an explicit observation time `Now` (e.g., `"3h"`, `"in 2h"`, `"now"`), with hover tooltips and a click-to-inspect absolute date popover.
- Do not expect `ui/timer` to run a background clock, `time.Ticker`, or goroutine; the host supplies `Duration` / `Time` / `Now` and schedules UI refreshes via `c.After(...)` only while visible and active.
- Do not infer `Status` from `Duration == 0`; set `timer.Finished`, `timer.Overdue`, `timer.Ending`, or `timer.Unknown` explicitly.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/timer`.
- Duration readouts: `timer.Timer(o)`, `timer.Controls(o, actions)`, `timer.FormatDuration(value, format)` with `timer.Options` (including `*Func` reactive overrides `DurationFunc`, `FormatFunc`, `StatusFunc`, `VariantFunc`, `SizeFunc`, `LabelFunc`, `CaptionFunc`, `CountdownFunc`, `HideIconFunc`, `DisabledFunc`), `timer.ControlOptions` (`OnStart`, `OnPause`, `OnReset`, plus `*LabelFunc` and `ReduceMotionFunc`), `timer.Format` (`timer.Clock`, `timer.Decimal`, `timer.Hours`), `timer.Variant` (`timer.Soft`, `timer.Outline`, `timer.Plain`), `timer.Size` (`timer.Small`, `timer.Medium`, `timer.Large`), and `timer.Status` (`timer.Idle`, `timer.Running`, `timer.Paused`, `timer.Ending`, `timer.Finished`, `timer.Overdue`, `timer.Unknown`).
- Event timestamps: `timer.RelativeTime(o)` and `timer.FormatRelativeTime(event, now, language)` with `timer.RelativeTimeOptions` (`Time`/`TimeFunc`, `Now`/`NowFunc`, `Label`/`LabelFunc`, `Disabled`/`DisabledFunc`).
- Forms: `Timer-01..07` (basic timer, variants, sizes, formats, all 7 statuses, `Countdown: true`, `Controls` with start/pause/reset) and `RelativeTime-01..02` (relative time thresholds and clock controls, exact threshold boundary comparison).

## State, Identity & Host Ownership

- Keep one model per clock or event timestamp per window, key changing lists with `ui.For` by stable ID, and bind `DurationFunc` / `StatusFunc` / `TimeFunc` / `NowFunc` to signals so ticks update in place and toggle buttons preserve keyboard focus.
- Caller owns elapsed durations, start deadlines (`c.Now()`), `timer.Status`, and event/observation `time.Time` values on the window model.
- No public `Close()` method exists on `ui/timer`; `RelativeTime` popover state cleans up automatically on unmount.
- The host owns completion side effects, notifications, and viewport-aware refresh scheduling (`ui.Watch` over `el.InView(ui.InViewOptions{})`, `!c.WindowHidden().Get()`, and `c.WindowActive().Get()` driving `c.After(...)`, cancelled via `ui.OnCleanup`).

## Key Contracts & Pitfalls

- Set `Options.Countdown: true` (or `CountdownFunc`) for remaining-time readouts so positive `Clock` and `Hours` values round up to the next second instead of showing `00:00` prematurely (`Decimal` keeps hundredths).
- `Options.Disabled` dims the readout and disables `Controls` buttons without pausing a caller clock; omitting `OnStart` / `OnPause` / `OnReset` disables those individual buttons (`Unknown` status disables start/pause).
- On `RelativeTimeOptions`, convert `RelativeTimeOptions.Time` to the viewer's time zone (`In(loc)`) before passing it so absolute date tooltips, popovers, and clipboard copy show the intended UTC offset and zone name.
- Zero `Time` or `Now` renders `"—"`; when `Time` is known and only `Now` is zero, `RelativeTime` still allows inspecting and copying the full event date. An empty `language` passed to `FormatRelativeTime` selects Chinese (`zh-Hans`).

## Related & Next Hop

- Task and activity indicators: [status-indicator.md](status-indicator.md), [working.md](working.md)
- Data presentation conventions: [patterns-data.md](../patterns-data.md)

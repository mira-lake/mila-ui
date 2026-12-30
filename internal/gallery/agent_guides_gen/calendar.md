---
packages: ["ui/calendar"]
extended: true
---

# Calendar & Date Pickers (`ui/calendar`)

Inline single-day, multi-date, range, and unit calendars (`Calendar`) alongside anchored popover triggers (`DatePicker` and `DateRangePicker`) for civil dates.

## Use / Do Not Use

- Use `calendar.Calendar` for always-visible inline date or period selection across single days, multiple days, ranges, weeks, months, quarters, or years.
- Use `calendar.DatePicker` for popover selection of one day, week, month, quarter, or year, and `calendar.DateRangePicker` for two-endpoint inclusive ranges with optional presets and two-month layout.
- Do not use `calendar.Calendar` or `calendar.DatePicker` when users need hour and minute time selection; use `calendar.DateReel` or `calendar.DateReelPicker` ([date-reel.md](date-reel.md)).
- Do not assume `DateRange` endpoints are timestamps or query intervals; they represent inclusive civil days in the chosen `time.Location`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/calendar`.
- Primary calls: `calendar.Calendar(state, value, o)` (`*State`, `*ui.Signal[CalendarValue]`, `Options`), `calendar.DatePicker(state, value, o)` (`*DateFieldState`, `*ui.Signal[time.Time]`, `DatePickerOptions`), `calendar.DateRangePicker(state, value, o)` (`*DateFieldState`, `*ui.Signal[DateRange]`, `DateRangePickerOptions`), and `calendar.ShiftMonth(d, n)`. Dynamic option fields use `prop.Text`, `prop.Bool`, and getter functions directly (`Label`, `Placeholder`, `ReadOnly`, `Constraints`, `Today`, `Presets`); disable via `.Disabled(...)` on the returned `ui.Element` and control reduced motion via `theme.WithReducedMotion`.
- Types & modes: `calendar.State`, `calendar.DateFieldState` (`Open`, `OpenSignal`, `SetOpen`), `calendar.Options`, `calendar.DatePickerOptions`, `calendar.DateRangePickerOptions`, `calendar.CalendarValue`, `calendar.DateRange`, `calendar.DateRangePreset`, `calendar.DateConstraints`, and `calendar.CalendarMode` (`calendar.Day`, `calendar.Multiple`, `calendar.Range`, `calendar.Week`, `calendar.Month`, `calendar.Quarter`, `calendar.Year`).
- Forms: `Calendar-01..03` (single day, multiple dates, date range), `DatePicker-01..08` (basic, clearable, constrained, confirm-gated, week, month, quarter, year pickers), and `DateRangePicker-01..03` (two-month range, preset shortcuts, constrained max-span range).

## State, Identity & Host Ownership

- Retain one `*calendar.State` per inline `calendar.Calendar`, and one `*calendar.DateFieldState` per `calendar.DatePicker` or `calendar.DateRangePicker` in the window; never share a state across objects or windows. Use a stable `.Key(...)` on the returned element when rendering multiple or dynamically switched calendars/pickers.
- Passing `nil` `state` or `nil` `value` to `Calendar`, `DatePicker`, or `DateRangePicker` returns a zero `ui.Element{}`; swap owners cleanly with `ui.DynamicOn`. Construct `Calendar`'s `*ui.Signal[CalendarValue]` with `ui.NewSignalFunc(CalendarValue{}, nil)` because `CalendarValue` contains a `Days` slice.
- No public `Close()` method exists on `ui/calendar`; popover dismissal, unavailability, unmount, or owner swaps automatically discard pending drafts.
- Caller owns the bound signal (`*ui.Signal[CalendarValue]`, `*ui.Signal[time.Time]`, `*ui.Signal[DateRange]`) and `OnChange` side effects (`Calendar`, `DatePicker`, and `DateRangePicker` write the bound signal before calling `OnChange` on explicit adoption); `State` retains only local browsed month and focus, never clearing host selections on appearance changes.

## Key Contracts & Pitfalls

- In `calendar.DatePicker`, selecting a week, month, quarter, or year stores its first civil day in the bound `*ui.Signal[time.Time]` with zeroed time-of-day; when `DatePickerOptions.Confirm` is true, picks remain in the popover draft until `Apply` is clicked.
- In `calendar.DateRangePicker`, the bound `*ui.Signal[DateRange]` mutates only on `Apply` or `Clear`; picking an earlier second day automatically orders endpoints, a third pick starts a fresh range, and missing, reversed, blocked, or over-`MaxDays` candidates cannot be applied.
- `DateConstraints.AllowsRange` enforces inclusive `Min`/`Max`, `DisabledDate`, and `MaxDays` (0 = unlimited); when `DisabledDate` is non-nil, ranges exceeding 3660 days fail closed to bound render cost—keep `DisabledDate` pure and fast.
- `DatePickerOptions.ShowToday` picks today (or keeps it in draft when `Confirm: true`), whereas on `calendar.Options` (in multiple/range modes) and `DateRangePickerOptions` `ShowToday` navigates without mutating selection.
- `ReadOnly` (a `prop.Bool` getter such as `prop.True`) allows keyboard/month inspection while blocking value edits and `Clear`; `WeekStartsOn: nil` inherits the window region (`ui.Current().Region()`).

## Layout & Sizing

- `DateRangePickerOptions.Months: 2` (and `Options.Months: 2`) displays two side-by-side months and collapses automatically to one month in viewports narrower than 700 DIP.
- With two months visible, each heading opens a month grid in its own column. The arrows page through years there. The other column still accepts day picks. Choosing a month restores consecutive months within the date bounds. Escape returns to days before dismissing the popover.

## Related & Next Hop

- Cylindrical date-time reels in the same package: [date-reel.md](date-reel.md)
- Forms and picker composition: [patterns-forms.md](../patterns-forms.md)

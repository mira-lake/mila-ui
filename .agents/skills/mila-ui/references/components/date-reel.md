---
packages: ["ui/calendar"]
---

# DateReel (`ui/calendar`)

Cylindrical scroll-wheel date-and-time or time-only drum picker (`DateReel`) and anchored popover trigger (`DateReelPicker`) with draft isolation and quick-pick presets.

## Use / Do Not Use

- Use `calendar.DateReel` for inline schedule cards needing simultaneous date and hour/minute selection or time-only wheel picking with optional quick-pick presets.
- Use `calendar.DateReelPicker` for compact form fields that open `DateReel` inside an anchored popover and commit on `Confirm` or `Clear`.
- Do not use for civil-date-only calendars, multi-date selection, or date ranges without time-of-day; use `calendar.Calendar`, `calendar.DatePicker`, or `calendar.DateRangePicker` ([calendar.md](calendar.md)).
- Do not assume turning a reel mutates the bound `*ui.Signal[time.Time]`; all edits stay in `DateReelState.Draft()` or `DateReelFieldState.Draft()` until `Confirm` activates.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/calendar`.
- Primary calls: `calendar.DateReel(state, value, o)` (`*DateReelState`, `*ui.Signal[time.Time]`, `DateReelOptions`) and `calendar.DateReelPicker(state, value, o)` (`*DateReelFieldState`, `*ui.Signal[time.Time]`, `DateReelPickerOptions`). Dynamic option fields use `prop.Text`, `prop.Bool`, and getter functions directly (`Title`, `Label`, `ConfirmLabel`, `CancelLabel`, `Placeholder`, `Constraints`, `Today`, `Presets`, `Accent`, `ReadOnly`); disable via `.Disabled(...)` on the returned `ui.Element` and control reduced motion via `theme.WithReducedMotion`.
- Configuration types & enums: `calendar.DateReelState` (`Draft`), `calendar.DateReelFieldState` (`Open`, `OpenSignal`, `SetOpen`, `Draft`), `calendar.DateReelOptions`, `calendar.DateReelPickerOptions`, `calendar.DateReelPreset`, `calendar.DateConstraints`, `calendar.DateReelLayout` (`calendar.DateReelRelative`, `calendar.DateReelCalendar`, `calendar.DateReelTime`), and `calendar.DateReelClock` (`calendar.DateReelClockAuto`, `calendar.DateReelClock12`, `calendar.DateReelClock24`).
- Forms: `DateReel-01..04` (relative schedule reel, calendar date-time reel, date-time wheel picker popover, time-only reel picker).

## State, Identity & Host Ownership

- Retain one `*calendar.DateReelState` per inline `DateReel` and one `*calendar.DateReelFieldState` per `DateReelPicker` on the window model; never share across instances or windows. A `nil` `state` uses component-local fallback state scoped to the mount; use a stable `.Key(...)` on the returned element when switching or listing distinct pickers.
- Inline `DateReel` preserves the draft across remounts with the same state and signal. Reset restores the bound value or fallback. When the focused Reset button disappears, focus returns to the last edited column if available, otherwise to another available column. A picker discards its popup draft on unavailability, unmount or rebinding.
- The host owns the `*ui.Signal[time.Time]`, `Presets`, `Today` seed location, and `DateReelOptions.OnConfirm` / `DateReelPickerOptions.OnChange` side effects (the bound signal is updated before `OnConfirm`/`OnChange`, even on same-value confirmation).

## Key Contracts & Pitfalls

- Zero bound `time.Time` indicates an absent selection and seeds the initial draft from `DateReelOptions.Today` (or `ui.Current().Now()`) in that seed's `time.Location` without mutating the bound signal during mount or render.
- In `DateReelPicker`, Cancel, Escape, outside clicks and `SetOpen(false)` leave `Draft()` readable without committing. Reopening seeds it from the bound signal. Cancel and Escape refocus the trigger. Outside clicks can focus the clicked control.
- `DateReelOptions.MinuteStep` accepts `1`, `5`, `10`, `15`, `20`, or `30` (zero defaults to `5`); `calendar.DateReelTime` keeps the draft's date and `time.Location` while ignoring `DateConstraints` and only reading hour and minute wall-clock components from `DateReelPreset.Time`. In date layouts, changing month or year under `DateConstraints` searches at most `732` days in either direction for a permitted day and keeps the prior draft if none matches.
- `DateReelOptions.ReadOnly` allows wheel inspection without mutating the draft or confirming; disabling the returned `ui.Element` blocks interaction and halts active reel motion.

## Related & Next Hop

- Civil-date calendars and range pickers: [calendar.md](calendar.md)
- Forms and picker composition: [patterns-forms.md](../patterns-forms.md)

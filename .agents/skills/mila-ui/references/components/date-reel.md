---
packages: ["ui/calendar"]
---

# DateReel (`ui/calendar`)

Cylindrical scroll-wheel date-and-time or time-only drum picker (`DateReel`) and anchored popover trigger (`DateReelPicker`) with draft isolation and quick-pick presets.

## Use / Do Not Use

- Use `calendar.DateReel` for inline schedule cards needing simultaneous date and hour/minute selection or time-only wheel picking with optional quick-pick presets.
- Use `calendar.DateReelPicker` for compact form fields that open `DateReel` inside an anchored popover and commit on `Confirm` or `Clear`.
- Do not use for civil-date-only calendars, multi-date selection, or date ranges without time-of-day; use `calendar.Calendar`, `calendar.DatePicker`, or `calendar.DateRangePicker` ([calendar.md](calendar.md)).
- Do not assume turning a reel mutates `*value`; all edits stay in `DateReelState.Draft()` or `DateReelFieldState.Draft()` until `Confirm` activates.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/calendar`.
- Primary calls: `calendar.DateReel(c, s, value, o)` and `calendar.DateReelPicker(c, s, value, o)`.
- Configuration types & enums: `calendar.DateReelState`, `calendar.DateReelFieldState`, `calendar.DateReelOptions`, `calendar.DateReelPickerOptions`, `calendar.DateReelPreset`, `calendar.DateConstraints`, `calendar.DateReelLayout` (`calendar.DateReelRelative`, `calendar.DateReelCalendar`, `calendar.DateReelTime`), and `calendar.DateReelClock` (`calendar.DateReelClockAuto`, `calendar.DateReelClock12`, `calendar.DateReelClock24`).
- Forms: `DateReel-01..04` (relative schedule reel, calendar date-time reel, date-time wheel picker popover, time-only reel picker).

## State, Identity & Host Ownership

- Key every `calendar.DateReel` and `calendar.DateReelPicker` with `c.Key(...)`.
- Retain one `*calendar.DateReelState` per inline `DateReel` and one `*calendar.DateReelFieldState` per `DateReelPicker` on the window model; never share across instances or windows.
- No public `Close()` method exists on `ui/calendar`; popover dismissal and unavailable triggers clean up automatically and discard uncommitted drafts.
- The host owns `*value` (`*time.Time`), `Presets`, `Today` seed location, and `DateReelOptions.OnConfirm` / `DateReelPickerOptions.OnChange` side effects.

## Key Contracts & Pitfalls

- Zero `*value` indicates an absent selection and seeds the initial draft from `DateReelOptions.Today` (or `Context.Now`) in that seed's `time.Location` without writing `*value` during render.
- In `DateReelPicker`, opening initializes the draft from `*value`; `Cancel`, `Escape`, and outside clicks close the popover without modifying `*value` and return focus to the trigger.
- `DateReelOptions.MinuteStep` accepts `1`, `5`, `10`, `15`, `20`, or `30` (zero defaults to `5`); `calendar.DateReelTime` keeps the draft's date and `time.Location` while ignoring `DateConstraints` and only reading hour and minute wall-clock components from `DateReelPreset.Time`.
- `DateReelOptions.ReadOnly` allows wheel inspection without mutating the draft or confirming; `DateReelOptions.Disabled` blocks interaction and halts active reel motion.

## Related & Next Hop

- Civil-date calendars and range pickers: [calendar.md](calendar.md)
- Forms and picker composition: [patterns-forms.md](../patterns-forms.md)

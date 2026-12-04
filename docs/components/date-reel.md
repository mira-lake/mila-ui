# Date reel

`DateReel` and `DateReelPicker` in `ui/calendar` provide cylindrical date-and-time
wheel selection with inertial fling, critically damped slot snapping, cosine
foreshortening, a full-width glass selection lens, and explicit draft confirmation.

Unlike `Calendar`, `DatePicker` and `DateRangePicker`—which normalize values to
midnight civil dates—`DateReel` and `DateReelPicker` preserve wall-clock hours,
minutes and the caller's `time.Location`. Existing civil-date APIs remain
unchanged; see [Calendars and date pickers](calendar.md).

## Complete consumer example

```go
package schedule

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type Model struct {
	Inline    calendar.DateReelState
	Field     calendar.DateReelFieldState
	SendAt    time.Time
	PublishAt time.Time
	Today     time.Time
}

func (m *Model) View(c *ui.Context) {
	c.SetTheme(theme.Theme(false))
	if m.Today.IsZero() {
		loc := time.FixedZone("UTC+08", 8*3600)
		m.Today = time.Date(2026, time.November, 12, 9, 0, 0, 0, loc)
		m.SendAt = m.Today.AddDate(0, 0, 1)
	}
	loc := m.Today.Location()

	ui.Column(c).Gap(16).Padding(20).Children(func() {
		c.Key("send-later")
		calendar.DateReel(c, &m.Inline, &m.SendAt, calendar.DateReelOptions{
			Label:      "Send later",
			Title:      "Send later",
			Today:      m.Today,
			Clock:      calendar.DateReelClock12,
			MinuteStep: 5,
			Presets: []calendar.DateReelPreset{
				{ID: "tonight", Label: "Tonight 6:00 PM", Time: time.Date(2026, time.November, 12, 18, 0, 0, 0, loc)},
				{ID: "tomorrow", Label: "Tomorrow 9:00 AM", Time: time.Date(2026, time.November, 13, 9, 0, 0, 0, loc)},
			},
			ConfirmLabel: "Schedule",
			ShowCancel:   true,
		})

		c.Key("publish-at")
		calendar.DateReelPicker(c, &m.Field, &m.PublishAt, calendar.DateReelPickerOptions{
			DateReelOptions: calendar.DateReelOptions{
				Label:      "Publish at",
				Today:      m.Today,
				Clock:      calendar.DateReelClock24,
				MinuteStep: 5,
			},
			Placeholder: "Select date and time",
			Clearable:   true,
		})
	})
}
```

## Value, precision and timezone semantics

- **Bound value (`*time.Time`)**: holds the caller's committed local date-and-time
  moment. A zero `time.Time` (`value.IsZero()`) represents an empty selection.
- **Timezone (`Location`)**: dates and times are expressed in the `Location` of a
  non-zero `*value`, else a non-zero `Today`, else the window clock (`c.Now()`).
  The component never converts moments to UTC or guesses a server timezone.
  `time.Date` in that `Location` constructs confirmed moments; job scheduling,
  reminder delivery and daylight-saving ambiguity policy stay with the host.
- **Precision (`MinuteStep`)**: confirmed values have zero seconds and nanoseconds.
  `MinuteStep` defaults to `5` and normalizes to a positive divisor of `60`
  (`1`, `5`, `10`, `15`, `20` or `30`).
- **Clock mode (`Clock`)**: `DateReelClockAuto` uses `c.Region().HourCycle` when
  it specifies 12 or 24 hours and otherwise falls back to the locale's time
  format. `DateReelClock12` shows `12, 1..11` plus an `AM`/`PM` drum.
  `DateReelClock24` shows `00..23` with no period drum.

## Draft separation and confirmation

- Keep one `DateReelState` (inline) or `DateReelFieldState` (popover field) per
  logical field and window, and key before calling.
- **Browsing vs. committing**: spinning drums, clicking visible curved slots,
  typing digits/letters or choosing `Presets` modifies only `Draft()`. Rendering
  never rewrites the caller's `*value`, even when constraints change.
- **Confirmation**: clicking the confirm action (or pressing `Enter` on a focused
  reel column) writes the validated draft moment to `*value` and then invokes
  `OnConfirm` (`DateReel`) or `OnConfirm`/`OnChange` (`DateReelPicker`), even if
  the confirmed moment equals the previous committed value. Confirming while a
  spring is still in motion commits the exact snapped target (`Draft()`), never a
  stale mid-flight slot.
- **Reset and dismissal**: inline `Reset`/`Cancel` restores the draft from the
  committed value and invokes `OnCancel` when provided. In `DateReelPicker`,
  `Cancel`, `Escape` and outside clicks close the popover without adopting the
  draft, stop active motion, and return focus to the trigger button. `Clearable`
  exposes an explicit clear button when `*value` is non-zero (remaining mounted
  but disabled when `Disabled || ReadOnly`), setting `*value` to
  `time.Time{}` and calling `OnChange(time.Time{})`.
- **Availability**: a disabled field or ancestor, a hidden route or window,
  unmount, or a replacement state closes the popup, discards its draft, and
  stops motion. Availability loss is silent. Reopening starts from the bound
  moment. Explicit Cancel continues to invoke `OnCancel`.

## Layouts and valid-date clamping

- **`DateReelRelative` (default)**: shows a relative day drum (`Today` plus
  localized weekday/month/day labels across the bounded window) paired with hour,
  minute and optional period drums. When `DateConstraints.Min`/`Max` are omitted,
  the day drum spans 30 days back through 1 year ahead of `Today`.
- **`DateReelCalendar`**: shows separate Month, Day, Year and time drums.
  With no explicit bounds, the date range runs from January 1 of the reference
  year minus 100 through December 31 of the reference year plus 10. The reference
  year comes from `Today`, or the window clock when `Today` is zero, in the
  location of a nonzero bound value when present. Switching month or year clamps
  the draft day to the destination month's length (`Jan 31 → Feb 29` in a leap
  year, `Feb 29 → Feb 28` in a common year) and steps to the nearest day
  permitted by `DateConstraints` (`Min`, `Max` and `DisabledDate`), preserving
  the draft hour and minute.

Chinese date summaries and relative-day drum labels separate the date and
weekday with ` · `. Drum width measurement uses the same formatted labels;
other locales retain their CLDR ordering and punctuation.

## Interaction, accessibility and motion budget

- **Pointer & wheel**: vertical drag tracks 1:1 with rubber-banding at non-cyclic
  bounds and projects release velocity onto the nearest integer slot via a
  zero-bounce spring (`320ms`). Pointer cancel (`PressCanceled`) restores the
  pre-drag slot without flinging. Vertical wheel/trackpad scrolling over an
  enabled reel steps only that column and consumes the scroll event so outer
  containers never scroll underneath. Tapping a visible upper or lower slot steps
  smoothly to that item.
- **Keyboard & assistive metadata**: each drum is a focusable `RoleStepper` with
  localized `Label`, current `Value` text and numeric `Range`. `Up`/`Down` step
  by 1, `PageUp`/`PageDown` step by larger increments (7 days, 3 months, 10 years,
  3/6 hours, ~15 minutes), `Home`/`End` jump to column bounds, `Left`/`Right`
  move across columns (mirrored in RTL), digits/letters match slots by typeahead,
  and `Enter` confirms. Polite live announcements fire once motion settles.
- **Reduced motion & idle budget**: `ReduceMotion` (or system reduced-motion
  preference) jumps directly to target slots with zero pending frames. At rest, or
  upon closing/disabling, no timers or frame requests remain active, and rendering
  evaluates only the 11 visible cylinder slots around the current angle.

## Gallery

- `DateReel-01` (`date-reel-schedule`): inline schedule date reel with relative
  day drum, 12/24-hour clock, quick presets and explicit schedule confirmation.
- `DateReel-02` (`date-reel-calendar`): inline month/day/year/time reel showing
  month-end, leap-year and range clamping.
- `DateReel-03` (`date-reel-picker`): compact trigger field with clear action and
  anchored `DateReelPicker` popover.

## Time of day

Set `Layout: calendar.DateReelTime` in either `DateReelOptions` or the embedded
options of `DateReelPickerOptions`. The same drums, glass lens, native focus,
keyboard shortcuts and explicit draft confirmation are reused. Only hour,
minute and (in 12-hour mode) AM/PM appear. Default summary, field, accessible
label, clear action and placeholder use time semantics; supply time-oriented
`Title`, `Label`, `Placeholder` and preset labels when overriding them.

```go
calendar.DateReelPicker(c, &m.Field, &m.PublishAt, calendar.DateReelPickerOptions{
    DateReelOptions: calendar.DateReelOptions{
        Layout: calendar.DateReelTime,
        Clock: calendar.DateReelClock24,
        MinuteStep: 5,
    },
    Clearable: true,
})
```

For a non-zero binding, editing and presets retain its civil date and exact
`Location`. Time presets take the supplied `Time.Hour()` and `Time.Minute()` as
wall-clock components, without converting the preset's timezone or adopting its
date. Zero bindings seed from `Today`, else `c.Now()`, including that reference's
date and Location. Initialization never writes the binding. Confirmation uses
the same nearest-step rounding (clamped to the last slot of that day), zero
seconds/nanoseconds and explicit commit callbacks as date-time modes.
`DateConstraints` is ignored in this layout: it neither blocks confirmation nor
moves the retained date. This is a time of day, not a duration or timer.
Go's `time.Date` daylight-saving normalization still applies; ambiguous or
nonexistent local times remain subject to the host's scheduling policy.

Mode, clock and minute-step changes retire active motion and typeahead, then
synchronize column targets. Surviving time columns keep their native keyed
identity; removed date/period columns cannot redirect input into a sibling.

`DateReel-04` (`date-reel-time`, `#components/DateReel-04`) is the discoverable
time picker form; its settings switch 12/24 hours without creating another entry.

The time-only inline card fills its parent up to 320 DIP. The picker popover
also targets 320 DIP and contracts to the window width minus 24 DIP, with a
260-DIP minimum. Both clock modes keep the same panel width, and
the compact drum typography and the original cylindrical motion remain shared.
The gallery's time presets use morning/noon/evening intent labels, and the
committed-time readout follows its selected clock mode and locale.

`DateReel-03` uses the display name Date-Time Wheel Picker; it retains the same date-time wheel and confirmation behavior.

[Implementation](../../ui/calendar)

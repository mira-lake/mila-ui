# Calendars and date pickers

`Calendar`, `DatePicker` and `DateRangePicker` share one date grid. MyGo
`ButtonBase` handles activation, focus, disabled state and accessibility.
`PopoverBase` handles positioning, outside/Escape dismissal and focus return.
Keep one `calendar.State` or `calendar.DateFieldState` per control and window.
Bind each field to a signal that lives as long as its model. Library rendering performs no I/O.

Use these imports for the window view examples.

```go
import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/prop"
)
```

```go
var field calendar.DateFieldState
day := ui.NewSignal(time.Time{})
calendar.DatePicker(&field, day, calendar.DatePickerOptions{
	Label: prop.Str("Due date"), Clearable: true, ShowToday: true,
})
```

Zero time is absent. New values are civil dates at midnight in the seed/value's
Location; time-of-day is intentionally not retained. For cylindrical local
date-and-time selection that preserves hours and minutes (`DateReel` and
`DateReelPicker`), see [Date reel](date-reel.md). They are not UTC instants.
Set `Today` to supply a reference date and location. By default the picker uses
the window clock. `WeekStartsOn` follows the window region by default.
Displayed month and weekday names and dates follow CLDR. The host constructs any exclusive-end query using
calendar arithmetic and its own DST/zone policy.

## Inline calendar

Pass a retained `*calendar.State` and `*ui.Signal[calendar.CalendarValue]` (constructed with `ui.NewSignalFunc(calendar.CalendarValue{}, nil)` because `CalendarValue` contains a `Days` slice) to `calendar.Calendar(state, value, o)`. `Options.OnChange` (`func(calendar.CalendarValue)`) runs after the signal updates. Modes are `Day`,
`Multiple`, `Range`, `Week`, `Month`,
`Quarter` and `Year`. `CalendarValue.Start/End` are inclusive;
`Days` is the multiple-date selection, cloned before changes. Range mode emits
a start-only draft on the first pick, an ordered range on the second, and starts
a new candidate on the third. Confirmed multi-day spans render as a connected
band across rows with solid endpoints and a tinted interior; while picking the
second endpoint, hovering or moving keyboard focus over an eligible day renders
a live preview band and framed candidate endpoint in either direction.
Week/month/quarter/year select whole units.
The header keeps the month or year title on the left and the optional current-date
action followed by previous/next arrows on the right. Enabled current-day and
current-unit (month/quarter/year) cells use `tok.Action.InlineText` weight-600
text with a persistent 3.5-DIP bottom dot (switching to `tok.Action.OnPrimary`
on solid selected fills). Disabled current-day and current-unit cells keep
normal `tok.Disabled.Text` styling and render the 3.5-DIP dot in
`tok.Disabled.Icon`. Clicking the month heading opens a month grid.
Two visible months share one navigation group in the second month's header.
The arrows move the pair together when both columns show days. Opening a
month grid replaces just that column and keeps the panel and footer in place.
The arrows now page through years for that column. The other calendar stays
interactive. Choose its heading to switch columns or pick a day to resume day
selection. Click the year or press Escape to restore both calendars. A second
Escape dismisses the popover.
There is no standalone current-date row below the grid.
The clickable month title fits its text; header whitespace is not a click target.
Title and current-date text actions use foreground-only hover/press feedback on
the unchanged header surface. Navigation icons retain compact local hover fills,
and keyboard focus uses the native focus ring.

## Current-date shortcuts

`ShowToday` is opt-in and defaults to false. Its label and behavior follow the
selection mode, including while browsing a different year or the month grid:

| Mode | Header action | Behavior |
| --- | --- | --- |
| Day | Today | Select today's civil date. |
| Week | This week | Select the current week using `WeekStartsOn` or the region. |
| Month | This month | Select the current month. |
| Quarter | This quarter | Select the current quarter. |
| Year | This year | Select the current year. |
| Multiple / Range | Back to today | Navigate to the current month without changing selection. |

Single-value shortcuts use the same selection and validation path as picking a
day or whole unit. Immediate fields adopt and close; `Confirm` fields keep the
shortcut in the draft until Apply. Read-only/disabled single-value shortcuts and
current units that cross constraints are disabled. Explicit same-value adoption
still notifies the host. `Today` supplies the reference date and Location.

Collection navigation never adds/removes a day or changes a range endpoint. It is
disabled when today's month is already in the visible pair; navigating elsewhere
enables it again. Read-only collections can still navigate. Range shortcuts that
fill a complete candidate belong to host-supplied `Presets` instead.

## Keyboard and availability

Navigation leaves the selection unchanged. In the day grid, arrows move a day or a week.
Home and End move to the first and last selectable days of the current week.
If the week has no selectable day, focus stays put. PageUp/Down move a month
and Shift+PageUp/Down move a year, clamping at month-end. Enter/Space
select with native button activation. Month/quarter/year grids use arrows to move by cell/row and PageUp/Down to change the displayed year block. Tab leaves the date grid after its current
keyboard stop; headers, unit buttons, presets and footer remain native controls.
Day and unit cells disable the default native focus ring and paint a custom
`DrawOver` focus ring (`tok.Focus.Ring`, adding an inner separator stroke on
solid selected fills); pointer selection does not force a keyboard ring. While
navigating by keyboard, pointer hover fills on cells are suppressed until actual
pointer movement, pointer press, or focus leaves the calendar (disabling the
calendar or hiding the window also clears this transient navigation state).
`ReadOnly` allows navigation but blocks selection. Disabling the returned `ui.Element` (via `.Disabled(...)`) or an ancestor blocks all actions.
Opening a month's title in a two-month view focuses that month in its year grid.
Choosing a month there focuses a day in that month, including in read-only fields.
The adjacent month follows the chosen column within the date bounds. While
the month grid is open, it owns the single grid Tab stop. Narrowing the window
keeps the active month in focus.
The grid's roving Tab stop skips blocked days or whole units; changing constraints
does not move focus away from a navigation button.

## Single field

DatePicker accepts Day, Week, Month, Quarter or Year (collection modes fall back
to Day). Unit picks return their first day. `Clearable` adds a named clear action.
`Confirm` retains a candidate until Apply. Its footer has a subtle separator and
right-aligned Cancel/Apply actions, without a duplicate single-date summary.
Without Confirm, a valid day/unit pick
updates the binding and closes. Optional `DatePickerOptions.OnChange(time.Time)` runs after binding on each explicit adoption, including same-value Apply or Clear. The returned native element is the trigger; its click is opening, not date adoption. A zero value renders Placeholder. Labels are
caller-owned; library actions use the component catalog.

## Inclusive range field

Popovers open below the trigger when space allows and flip above automatically
when space below is shorter than their natural height and more room exists
above. The calendar grid (`calendar-scroll`) and presets area (`presets-scroll`)
scroll independently—with the presets area bounded by available vertical height
up to `120 DIP`—while the confirmation bar remains fixed below both.

```go
// The host supplies today as a time.Time in the reporting zone.
var rangeField calendar.DateFieldState
period := ui.NewSignal(calendar.DateRange{})
calendar.DateRangePicker(&rangeField, period, calendar.DateRangePickerOptions{
	Label: prop.Str("Period"), Clearable: true,
	Months: 2,
	Today:  func() time.Time { return today },
	Presets: func() []calendar.DateRangePreset {
		return []calendar.DateRangePreset{
			{ID: "last7", Label: "Last 7 days", Range: calendar.DateRange{
				Start: today.AddDate(0, 0, -6), End: today,
			}},
		}
	},
})
```

Optional `DateRangePickerOptions.OnChange(DateRange)` observes explicit range adoption after binding. Both endpoints are required for Apply. Selecting backwards orders the selected
endpoints; confirmed ranges paint a connected span band, and moving the pointer
or keyboard cursor after the first pick renders a live end-date preview band. Presets only fill the draft. Relative preset dates are computed by the
host using its own clock and zone. Cancel, outside click and Escape adopt nothing;
reopening resets from the current caller value. Clear is an explicit adoption of
an absent range. Two months use one shared navigation state and collapse to one
below 700 DIP window width.
Day and unit columns contract with the available width in narrower popovers.
In short popovers, `calendar-scroll` and `presets-scroll` scroll independently
(with presets bounded by available height up to `120 DIP`) while each month's
header and weekday row stay sticky at the top on an opaque overlay surface and
the confirmation footer remains fixed below both; popovers at least 420 DIP wide
place the range draft summary and right-aligned Cancel/Apply actions on a single
row, while narrower popovers stack the summary above the actions.

Both fields return a zero `ui.Element{}` if the state or value signal is nil.
Use `ui.DynamicOn` to swap state or value signal owners cleanly. The clear action appears for a populated, enabled
field and is disabled in read-only mode. Both fields close and discard their
candidate when the field or an ancestor is disabled, the route or window
is hidden, the field is removed, or a different state or signal takes its place. The next opening starts from the current bound
value. `OnChange` runs after the field closes and updates the bound value for an
explicit adoption.

## Constraints and boundaries

`DateConstraints.Min/Max` are inclusive day limits, `DisabledDate` is a pure day
predicate, and `MaxDays` counts inclusive civil days independent of DST. With
`DisabledDate` set, `AllowsRange` rejects spans longer than 3660 inclusive civil
days even if the predicate would allow every day. Ranges and units may not
cross blocked days. Buttons for impossible endpoints/units and
Apply are disabled. Constraint changes never silently erase caller values;
new picks and Apply validate current options. Multiple selection checks each
new day. Range predicates receive midnight civil dates in their original
Location, including when a host supplies time-of-day endpoints. A local-day scan
that cannot advance after a location transition is rejected rather than repeated.
Preset adoption also normalizes endpoints to civil dates. These are finite
calendar views, not scheduling/event-management or time-of-day controls.
Business save, queries and authoritative results stay with
the host. The Web SDK draws to a canvas. See [Web accessibility support](../architecture/publish-web.md#web-accessibility-support).

## Gallery

Calendar-01..03: single day, discrete multiple days, inline range.
DatePicker-01..08: basic, clearable, constrained, explicit confirmation, week,
month, quarter, year. DateRangePicker-01..03: two months, presets, seven-day limit.
Month, quarter and year examples omit the current-date action by default. Every
calendar example exposes an option for it, and its usage snippet follows that
setting. Day/week and collection examples enable it by default.
Inline gallery calendars stay 280 DIP wide and are centered in the preview;
their usage snippets show this host-owned alignment.
The demo uses a fixed 2026-11-12 date in UTC+08 so comparisons are repeatable;
production consumers may use the live window clock.

[Implementation](../../ui/calendar)

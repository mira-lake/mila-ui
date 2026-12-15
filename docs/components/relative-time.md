# Relative event time

`timer.RelativeTime` displays an event timestamp, separately from duration and
countdown semantics in [Timer](timer.md). Applications supply both event time
and observation time and own refresh scheduling.

```go
package example

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func EventTime(event, observed ui.Reader[time.Time]) {
	timer.RelativeTime(event.Get, observed.Get, timer.RelativeTimeOptions{
		Label: prop.Str("Last update"),
	})
}
```

Mount it alone or directly in any synchronous trailing slot. Pass two
`ui.NewSignal` getters holding timestamps and update them with `Set` as data
arrives so the readout and open detail stay in sync. For fixed timestamps,
pass constant `func() time.Time` closures. Use
`event.In(viewerLocation)` to select the viewer's zone. Absolute dates use that
location and expose numeric UTC offset and zone name, independent of machine
local time. `FormatRelativeTime(event, now, language)` supplies the same compact
format for custom compositions.

## Thresholds

| Absolute time distance | Past | Future |
| --- | --- | --- |
| Below 1 minute | `now` / `刚刚` | `in <1m` / `<1m 后` |
| 1 minute to below 1 hour | Whole minutes, floored | Explicit future prefix/suffix |
| 1 hour to below 24 hours | Whole hours, floored | Explicit future prefix/suffix |
| 24 hours to below 7 days | Whole 24-hour days, floored | Explicit future prefix/suffix |
| 7 days to below 35 days | Whole 7-day weeks, floored | Explicit future prefix/suffix |
| At least 35 days | Local month/day; year if different | Same date with future wording |

Both languages use compact units. For example, three hours ago reads `3h`
and two hours ahead reads `in 2h` in English or `2h 后` in Chinese.

Thresholds use elapsed time, not calendar days. Equal timestamps show now;
every future instant is explicitly future. Zero Time or Now shows `—`. If only
Now is unknown, the known full event date remains inspectable with an explicit
observation-unavailable explanation. No input is replaced by the current clock.
Chinese and English follow the native locale and honor host `mila.<key>`
overrides. MyGo can fall back to the host source language before the library's
Simplified Chinese source. An empty language explicitly selects Chinese for both
compact values and default labels. Full date detail uses
`YYYY-MM-DD HH:mm:ss ±HH:mm zone`.

## Inspection and scheduling

The quiet native button exposes compact value and full date description.
Hover or keyboard focus shows a full date tooltip. Pointer, Enter or Space
opens a native popover, including without hover; Escape/outside press dismisses
it. Changes are available on inspection, not announced as a live timer.
The trigger owns Enter inside native list/tree scopes, and handles Escape while
its detail is open so the enclosing section stays expanded. With multiple details
open, Escape from a trigger or its popup closes that detail and returns focus to
its trigger. The popup stays anchored to the same trigger as focus changes.
Tab reaches its copy action without recreating the popup.
Expanded triggers retain a quiet background and brighter text. Detail text is
selectable, and a native copy button writes the displayed full date and zone,
omitting future/observation annotations. Unknown events disable date copy;
a known event remains copyable when only the observation time is unknown.

The component reads no clock and schedules no time refresh, goroutine or ticker.
Keep the two timestamps per instance and window. In a changing list, use
`ui.For` with a stable event ID. Applications can refresh at chosen thresholds
or on data arrival. Stop scheduling updates for hidden and offscreen views
and catch up on return.

Gallery `RelativeTime-01` has direct segmented selection for recent,
minute/hour/day/week/date, prior-year, future, unknown and unknown-observation
samples, with clock run/pause, one-minute advance and reset in Settings. It
refreshes only while active, visible, running and displaying an available
observation. It catches up when a known sample returns. The preview includes
standalone use and a 340-DIP sidebar with comparison rows.
Directory, module and detail models are independent. `RelativeTime-02`
selects a minute/hour/day/week/date threshold and compares one second before,
at and after it. The primary item action and date disclosure operate
independently. The example epoch is synthetic.

For Web screen-reader support, see the
[pinned backend limitation](../architecture/publish-web.md#web-accessibility-support).

The detail popover presents the absolute date and optional future/observation
annotation on separate lines. The annotation is secondary text; copying still
copies only the absolute date with the supplied offset and zone. Tooltips and
native descriptions retain the combined date and annotation.

[Implementation](../../ui/timer)

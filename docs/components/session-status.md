# Session status standard

Find **AI Components → Session Status → SessionStatus-01** for the nine-tone
reference and an interactive program/status/unread combination. Application
observations remain host-owned.

Example imports for this page:

```go
import (
    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/status"
)
```

```go
// Program identity and unread are independent of the execution observation.
status.SessionProgramTag(c, "Codex", hasUnread)
status.SessionStatusDot(c, status.SessionStatusOptions{
    Tone: observedTone, Unread: hasUnread,
})
ui.Text(c, status.SessionStatusText(c, observedTone))
```

| Supplied tone | Visual meaning |
| --- | --- |
| `SessionRunning` | Blue, gently breathing: executing |
| `SessionWaiting` | Steady amber: a question/approval needs attention; execution may continue |
| `SessionInterrupting` | Breathing amber ring/core: interruption awaiting confirmation |
| `SessionAgents` | Purple: main session idle with known running subtasks |
| `SessionUnread` | Green: idle with unread replies |
| `SessionIdle` | Gray: idle, round finished or interrupted |
| `SessionOffline` | Hollow: confirmed released or not started |
| `SessionError` | Red: a known execution error |
| `SessionUnknown` | Dashed: connection or execution facts awaiting confirmation |

The original `SessionOffline` value remains compatible; it does not mean an
unverified connection loss. Empty/unrecognized tones display unknown. A known
idle tone with `Unread: true` uses the green dot; active, waiting, interrupting,
subtask, error, released and unknown dots retain their primary meaning while
the program tag can independently stay green. `SessionUnread` is also accepted
as the earlier explicit idle/unread observation.

`SessionProgramTag` is neutral unless the host explicitly supplies unread. Neutral
does not assert an unavailable read receipt. `SessionStatusOptions.Label` can
provide the host's exact description; the default is localized. Text and shape
support the colors, including a static amber ring/core for interrupt-pending.

The host supplies the actual program identity, never a title-derived guess.
Selecting a conversation does not clear unread. A product
acknowledges reading only after the newest content is actually read; a rendered
row, hover, selection or elapsed animation is not a receipt.

Breathing is paint-only, requesting 30 fps on a stable 12×14 DIP marker slot, with no
timer, polling, goroutine or per-frame view rebuild. Hidden/offscreen markers
schedule no animation. Both `SessionStatusOptions.ReduceMotion` and native
system preferences disable movement. Motion never advances execution or confirms an outcome.

The nine tones describe compact conversation navigation. Detailed tasks,
requests, native Working indicators and authoritative outcomes retain their
own components and facts. No application session protocol or backend collector
is included in this standard.

Detail links distinguish single-task Status Indicator, ongoing Activity Indicator and the work phases/readings in Working from this session lifecycle standard.

[Implementation](../../ui/status)

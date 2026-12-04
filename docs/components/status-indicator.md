# Task and operation status indicator

`StatusIndicator` displays a caller-supplied task or operation phase. It is
noninteractive: no checkbox state, click action, Tab stop or command. Use it
beside task text or inside a dialog, with the host retaining the actual task
identity, operation and outcome. Pass a `status.State` for the current phase.
The gallery route is `status-indicator`
(page 113), under **Feedback & Status → Status Indicator**.

Example imports for this page:

```go
import (
    "github.com/mira-lake/mila-ui/ui/status"
)
```

```go
// currentState and taskLabel are supplied by the original host task/window.
c.Key(taskWindowKey)
status.StatusIndicator(c, status.StatusIndicatorOptions{
    State: currentState,
    Label: taskLabel,
})
```

| State | Presentation | Meaning |
| --- | --- | --- |
| `StatusUnknown` | Neutral minus | No established state; zero and unsupported values use this presentation |
| `StatusPending` | Static clock | Waiting according to the caller |
| `StatusRunning` | Shared arc-glow spinner | Active work with no known completion fraction |
| `StatusDone` | Green circular check | Caller-confirmed completion |
| `StatusFailed` | Red circular x | Caller-reported failure |

Use `state.Text(c)` for the localized name, `state.Glyph()` for the shared read-only
icon, and `state.Color(c)` for the current theme’s marker color.

All states reserve one 24-DIP circular marker with a 16-DIP glyph and 12-DIP text
spacing. Long labels wrap without resizing the marker. Semantic theme colors
and different shapes convey each phase. The optional `Label` is visible task
text from the host. If omitted, the localized state name appears. Accessibility
uses `RoleStatus` and the task plus current state; internal decoration is hidden
from the accessibility tree. No busy-region flag delays the current status.

## Motion and updates

Running reuses the 16-DIP [arc-glow spinner](spinner.md) shown in `Spinner-01`,
with the status accent color and its faint track inside the existing marker.
Entering Done uses a 160 ms check reveal;
showing an already completed item for the first time displays it immediately.
The semantic state changes immediately even while its glyph is transitioning.
The animation never advances a task, computes a percentage, submits work or
fabricates a completion receipt. Retry, cancellation, details, deletion and
renaming belong to the host or an explicitly named composition.

`ReduceMotion: true` disables motion for this instance. The system's native
reduced-motion preference also applies; running then keeps a static loader
glyph with its state name intact. Reduced motion does not mean completion.

Keep a stable Context key for each task and window so a phase update preserves
the marker slot and native animation state. Keep different tasks in separate
keys. Do not use translated labels as identities or retain the returned
`ui.Element` across builds. Publish asynchronous updates through the original
window's update path, after the host checks the original request/target; this
component adds no request or persistence layer.

The gallery enumerates all five phases and a separate manual transition
example, each with matching public usage. Its buttons only select local sample
states below the preview; they are not part of the indicator API or an actual
Todo tool. Directory cards display a static completed sample.

Library-owned state names and accessible phrases use the library catalogs. The host supplies task labels and executes actions.

For a finite collection with a title, current-list count, descriptions and
optional row actions, use the [task checklist composition](task-checklist.md).
It uses the shared monochrome task marker without making the marker clickable.

For connected numbered/icon/dot process sequences and optional stable-ID host
update helpers, use [Stepper](stepper.md). Both components share the supplied
status vocabulary and use the arc-glow spinner for running motion.

See [Activity Indicator](particle-orb.md) for activity visuals, [Session Status](session-status.md) for session lifecycle/collaboration, and [Working](working-state.md) for work phases and readings. These remain separate responsibilities.

## Shared monochrome task marker

`TaskMarker(c, TaskMarkerOptions{State: currentState})` returns a decorative
16-DIP mark for task rows. Stepper, TaskChecklist and the AI Todo list consume
this owner: pending ring, native arc-glow running spinner, filled completion
check, danger cross and neutral unknown minus. `Text` optionally numbers
waiting/unknown steps; `Icon` optionally decorates waiting/completed steps.
Running/failure symbols cannot be replaced by caller decoration. The row owns
accessible task/state text; the marker and its spinner are hidden from access.

Use a stable Context key per task/window. A task initially shown complete has
its full check immediately; a later completion traces the check over 180 ms.
Reduced motion skips this reveal and slows the spinner orbit to six seconds.
No drawing advances facts or performs work. The standalone `StatusIndicator`
uses the arc-glow spinner in its own indicator slot and a static glyph under
reduced motion.

[Implementation](../../ui/status)

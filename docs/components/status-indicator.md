# Task and operation status indicator

`Indicator` displays a caller-supplied task or operation phase. It is
noninteractive: no checkbox state, click action, Tab stop or command. Use it
beside task text or inside a dialog, with the host retaining the actual task
identity, operation and outcome. Pass a `status.State` for the current phase.
The gallery route is `status-indicator`
(`StatusIndicator-01`), under **Feedback & Status → Status Indicator**.

Example imports for this page:

```go
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/status"
)
```

```go
currentState := ui.NewSignal(status.Pending)
taskLabel := ui.NewSignal("Build package")
status.Indicator(currentState.Get, status.StatusIndicatorOptions{
	Label: taskLabel.Get,
})
```

| State | Presentation | Meaning |
| --- | --- | --- |
| `Unknown` | Neutral minus | No established state; zero and unsupported values use this presentation |
| `Pending` | Static clock | Waiting according to the caller |
| `Running` | Shared arc-glow spinner | Active work with no known completion fraction |
| `Done` | Green circular check | Caller-confirmed completion |
| `Failed` | Red circular x | Caller-reported failure |

Use `state.Text()` for the localized name, `state.Glyph()` for the shared read-only
icon, and `state.Color(tok)` (`*theme.Tokens`, or `nil` for the active theme’s snapshot) for the marker color.

All states reserve one 24-DIP circular marker with a 16-DIP glyph and 12-DIP text
spacing. Long labels wrap without resizing the marker. Semantic theme colors
and different shapes convey each phase. The optional `Label` is visible task
text from the host. If omitted, the localized state name appears. Accessibility
uses `RoleStatus` and the task plus current state; internal decoration is hidden
from the accessibility tree. No busy-region flag delays the current status.

## Motion and updates

`Symbol` repaints on the first result of an asynchronous `Color` getter even when the state stays unchanged.

Running reuses the 16-DIP [arc-glow spinner](spinner.md) shown in `Spinner-01`,
with the status accent color and its faint track inside the existing marker.
Entering Done uses a 160 ms check reveal;
showing an already completed item for the first time displays it immediately.
The semantic state changes immediately even while its glyph is transitioning.
The animation never advances a task, computes a percentage, submits work or
fabricates a completion receipt. Retry, cancellation, details, deletion and
renaming belong to the host or an explicitly named composition.

`theme.WithReducedMotion` disables motion for a scoped subtree. The system's native
reduced-motion preference also applies; running then keeps a static loader
glyph with its state name intact. Reduced motion does not mean completion.

Mount one indicator per task and window. Publish phase changes with
`currentState.Set` on the UI thread to preserve the marker and its animation
state. In a changing list, key `ui.For` by task ID and keep the signals with
the task. For asynchronous updates, capture `ui.Current()` before starting
work and check the request and target inside the `Post` callback before
updating the signals.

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

`status.TaskMarker(currentState.Get, status.TaskMarkerOptions{})` returns a decorative
16-DIP mark for task rows. Stepper, `checklist.Checklist` and the AI Todo list consume
this owner: pending ring, native arc-glow running spinner, filled completion
check, danger cross and neutral unknown minus. `Text` optionally numbers
waiting/unknown steps; `Icon` optionally decorates waiting/completed steps.
Running/failure symbols cannot be replaced by caller decoration. The row owns
accessible task/state text; the marker and its spinner are hidden from access.

Keep the marker mounted for the lifetime of the task row. A task initially shown complete has
its full check immediately; a later completion traces the check over 180 ms.
Reduced motion skips this reveal and slows the spinner orbit to six seconds.
No drawing advances facts or performs work. The standalone `Indicator`
uses the arc-glow spinner in its own indicator slot and a static glyph under
reduced motion.

[Implementation](../../ui/status)

# Working state definitions

Working state (`github.com/mira-lake/mila-ui/x/working`), the live connection and the round owning each reading are
separate observations. Packages under `x/*` are experimental, are not covered by
the stable `ui/*` v1 compatibility commitment, and may change as domain patterns
evolve. Discover the live visual state directory under **AI
Conversation → Working State** (`Working-01`),
which pairs each execution and connection state with a live `Bar`
preview alongside its meaning and visual rules.

Example imports for this page:

```go
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/working"
)
```

| Execution state | Meaning |
| --- | --- |
| `ExecutionWorking` | Execution is active, including tool calls, commands and output. |
| `ExecutionThinking` | The upstream explicitly reports thinking. A tool call alone is working. |
| `ExecutionWaiting` | The task needs a user reply, confirmation or permission before continuing. |
| `ExecutionCompleted` | The executor confirmed a successful round ending. |
| `ExecutionStopped` | The executor confirmed termination after a stop or cancel request. |
| `ExecutionFailed` | The executor confirmed a failed round ending. |
| `ExecutionPaused` | A real suspension that the executor can resume; not ordinary question waiting. |
| `ExecutionReady` | There is no active execution. Before the first observation the host omits the bar. |

```go
execution := ui.NewSignal(working.ExecutionWaiting)
working.Bar(func() working.BarData {
	return working.BarData{
		Visible:         true,
		Execution:       execution.Get(),
		AnimateActivity: true,
	}
}, working.BarOptions{})
```

Publish a confirmed change with `execution.Set` on the UI thread.
`AnimateActivity` permits decoration and an explicit execution state determines
whether that decoration can move. Reduced motion retains the active face and
truthful label while suppressing animation. `Status` can override the default
localized execution label while connected. `ExecutionUnspecified` keeps the original caller-owned
`Status`, `AnimateActivity` and `OrbPhase` behavior.

`Disconnected` means the workbench's live state connection was interrupted.
The bar shows a warning border and a localized disconnection label. The
default dot and label use warning ink, and motion stops. Keep supplying the
last readings and execution state until the connection resumes. The backend
may still be working.
Reconnection supplies an authoritative observation; a model-service failure is
a separate execution event.

After an ending the host retains that round's values and details, with its actual
Completed, Stopped or Failed result. Previous round describes data ownership,
not another execution phase. A new round uses its own original `MetricsRef`.
A stop click is an intent; the executor's acknowledgement supplies Stopped.
A completed ordinary answer waiting for the next message is an ending, not
Waiting for reply.

A typical flow is Working → explicit Thinking → Waiting for reply → Working →
a confirmed result. Only phases actually reported by the host appear. State
changes and animation never manufacture task outcomes or token readings.

See [Status Indicator](status-indicator.md) (one task), [Activity Indicator](particle-orb.md) (activity visuals), and [Session Status](session-status.md) (session lifecycle/collaboration).

[Implementation](../../x/working)

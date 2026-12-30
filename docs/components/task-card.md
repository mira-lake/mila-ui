# Task cards

`github.com/mira-lake/mila-ui/x/taskcard` presents a dispatch's status and original instructions in a
conversation. Packages under `x/*` are experimental, are not covered by the
stable `ui/*` v1 compatibility commitment, and may change as domain patterns
evolve. `TaskCard-01` starts at the coordinator's sent messages;
`TaskCard-02` starts at one receiving worker. Both share the same public Card.

## Dispatch envelope and status

```go
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/taskcard"
)
```

```go
// Keep the original dispatch immutable and reading local to this occurrence.
reading := taskcard.NewState()
observation := ui.NewSignal(snapshot)
taskcard.Card(reading, taskcard.Options{
	Attempt:     attempt,
	Observation: observation.Get,
	Side:        taskcard.Sent,
	ToolName:    prop.Str("Dispatch task"),
	Actions: taskcard.Actions{
		Session:  prop.Str("Open conversation"),
		Details:  prop.Str("Dispatch details"),
		OnIntent: adoptIntent,
	},
})
```

The host supplies `attempt` as a `taskcard.Attempt`, `snapshot` as a
`taskcard.Observation` and `adoptIntent` as a `func(taskcard.Intent)`.
Call `observation.Set` with later observations for that attempt.

`Attempt` retains a stable short Title, complete Instruction, TaskID/attempt ID,
SourceID/TargetID conversation identities, their Source/Target display names and
optional model/effort/dispatch time. Relations come from the host, never from
self-identification in instruction prose. Later status does not replace the
original. A new dispatch attempt has its own ID; PreviousID can retain its link
to an earlier dispatch. Execution and retry policy are outside the component.

`Observation` contains only Phase, Attention and Unread. Hosts supply the status;
the card does not collect progress, format a last-known narrative, display a
result summary or run an execution-feedback workflow. Attention is a boolean
independent of execution. Unread is also independent and rendering, hover,
disclosure and navigation never acknowledge it.

| Phase | Mark and meaning |
| --- | --- |
| Unknown | Neutral dashed mark; current status unconfirmed |
| Dispatched | Paper plane; host confirms dispatch |
| Queued | Clock; host confirms queued, without implying execution |
| Running | Shared blue paint-driven activity mark |
| Returned | Neutral check; returned does not assert acceptance |
| Failed | Local danger mark |
| Interrupted | Neutral pause bars |
| Canceled | Neutral slashed circle |

Attention applies the shared warning surface and border (or canvas fill with
warning border in pure-black OLED mode) to both sent and received cards and
surfaces the localized attention label alongside the amber dot. Failed sent
cards retain full danger surface/border framing (taking precedence over
attention when both are set), while failed received cards intentionally avoid a
full red frame and instead pair the leading danger icon with a compact failed
label. Unread stays trailing beside the chevron as a separate green dot. Each
has its own label and tooltip; the unread mark has a 12-by-14-DIP tooltip
target. Reduced motion freezes the running activity. Hidden/offscreen marks stop
requesting paint. No polling, percentage guess, clock, global registry or idle
view loop is introduced. Host transport must adopt the right task/attempt and
reject obsolete updates before supplying the snapshot.

## Sent tool row

Set `Options.ToolName` on a sent occurrence to compose its heading with
`toolcall.ToolCall`, and pass `Options.Style` (`toolcall.Style`) to match
the framing of adjacent `ToolCall` rows (including pure-black OLED mode). Pass
the same `NameWidth` as adjacent tool calls. The compact heading shows the task
title, receipt mark (hollow circle for dispatched, clock for queued, compact
blue spinner without duplicate status text while running, pause circle for
interrupted) and disclosure. The compact 26-DIP independent outbound arrow
appears as soon as the host can resolve a target conversation.
Its accessible description and tooltip identify that target. Selecting the
heading puts the destination in the summary and reveals the full wrapping task
title, original metadata and selectable instruction.
The copy and details controls live in that open surface. Sent tool rows fill the
available column up to the supplied MaxWidth. The standalone gallery caps them
at 560 DIP and has a 320-DIP setting.

A short trace moves away from the dispatch icon once when the host supplies
the dispatched phase. Reduced motion keeps the heading still. Settled receipts
need no animation loop. Running, attention and unread retain separate meanings.
Received occurrences keep their right-aligned message surface and independent
reading state. The display name of the destination can change without changing
the task, attempt or session that the host opens.

The [tool call guide](tool-call.md) describes the disclosure used to present an invocation. The task card keeps its source and destination identifiers separate from their display names.

## Message surface and reading

Keep one State per original attempt occurrence and window; sender and receiver
must not share it. In a changing list, use a stable occurrence ID with
`ui.For` and keep the reading state and observation signal with that occurrence. The `Expanded` signal and native `Scroll` state
remain independent of status changes. Nil State keeps instructions open with a
static heading and no disclosure control. Folding retains the scroll position
and prevents input to hidden content. Native text selection can be lost when
the body loses focus or the card folds. Enter or Space toggles disclosure.
Escape folds the card and returns focus to the header.
Disclosure is immediate, so status changes do not animate the message layout.
Hover brightens the disclosure chevron without adding a separate header fill or
elevation; the card stays one continuous surface. Native keyboard focus remains
visible on the disclosure control.

On the message surface, the 14-DIP title and state mark lead the card. A directional arrow plus
the actual other conversation name is the session action. Copy, original-message
and dispatch-detail actions use native icons with labels/tooltips. Operation
controls are siblings of the disclosure and selectable original, so text
selection and operations never toggle the body. There are no mutable progress,
exception, result or last-observed caption rows.

Opening reveals the complete original at 14 DIPs/1.6 line height, with a viewport
capped at 224 DIPs by default. BodyHeight overrides that cap. Model, effort and
dispatch time are secondary metadata from the original envelope. Copy always
uses the exact original, including Unicode and newlines, with a native clipboard
receipt. Content can synchronously compose richer original instructions; it owns
selection, while copy still uses Instruction. Bind changing content inside the slot
or wrap structural replacements in `ui.DynamicOn`.

On the message surface, MaxWidth defaults to a 560-DIP cap. Sent cards use the actual conversation
column's leading edge. Received cards use its trailing edge and at most 90
percent of its width. The host supplies the full column; the compact gallery
setting only reduces the card cap to 320 DIPs. Mila theme, 5-DIP corners (`theme.TokensOf().Get().Radius.Card` in a binding) and
low-contrast surfaces/boundaries provide the shared appearance.

## Host navigation and gallery relations

`Actions` exposes only available Session, received-side Origin and Details
capabilities. Each Intent carries TaskID and AttemptID. The host resolves the
other endpoint from the original SourceID/TargetID; a display name is not an
identity. The library performs no external navigation, execution or persistence.
Dispatch details show only the original instructions and metadata at sending.

The gallery's coordinator contains two separately addressed dispatches:
keyboard navigation → navigation worker, and icon inventory → icon worker.
Each worker conversation renders only its own dispatch. Clicking a session name
locates that task's actual endpoint; Origin returns to its original coordinator
message, and Details reads that dispatch's original envelope. Separate native
occurrences retain their reading state under stable session/attempt keys.
The catalog forms key their host instances separately, so switching sidebar
forms cannot reuse another form's current endpoint.

The settings select which visible task's supplied status to inspect. They edit
the presentation snapshot and do not pretend to start execution or return
results. The public card has no feedback transport or result workflow.
Web assistive technology inherits the pinned SDK's
[accessibility bridge limitation](../architecture/publish-web.md#web-accessibility-support).

[Implementation](../../x/taskcard)

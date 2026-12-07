---
packages: ["ui/taskcard"]
---

# Task Card (`ui/taskcard`)

Conversation dispatch card (`taskcard.Card`) rendering an immutable `Attempt` envelope (`Title`, `Instruction`, `SourceID`/`TargetID`, metadata) and host-supplied `Observation` (`Phase`, `Attention`, `Unread`) on either the `Sent` or `Received` side.

## Use / Do Not Use

- Use `taskcard.Card` to display delegated task instructions and status receipts inside coordinator (`taskcard.Sent`) or worker (`taskcard.Received`) conversations, including compact sent tool rows (`Options.ToolName`).
- Use `ui/taskmonitor` for a live summary list of running/finished background jobs, or `ui/card` (`ToolCall`) for ordinary tool invocations.
- Do not use `taskcard.Card` to collect progress streams, invent completion receipts, or resolve session endpoints from display names; `Attempt.SourceID` / `TargetID` carry identity.
- Do not share one `*taskcard.State` across sender and receiver occurrences or across windows.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/taskcard`.
- Primary call & types: `taskcard.Card(c, state, o)` with `*taskcard.State`, `taskcard.Options`, `taskcard.Attempt`, `taskcard.Observation`, `taskcard.Actions`, `taskcard.Intent`, `taskcard.Labels`.
- Enums: `taskcard.Side` (`taskcard.Sent`, `taskcard.Received`), `taskcard.IntentKind` (`taskcard.OpenSession`, `taskcard.OpenOrigin`, `taskcard.OpenDetails`), `taskcard.Phase` (`taskcard.Unknown`, `taskcard.Dispatched`, `taskcard.Queued`, `taskcard.Running`, `taskcard.Returned`, `taskcard.Failed`, `taskcard.Interrupted`, `taskcard.Canceled`).
- Forms: `TaskCard-01..02` (`Sent` coordinator dispatch card and compact tool row; `Received` worker dispatch card with origin/session actions).

## State, Identity & Host Ownership

- Key every `taskcard.Card` with `c.Key(...)` using the occurrence's `Attempt.ID` (retries get a new `ID` and link via `PreviousID`).
- Retain one `*taskcard.State` (`Expanded`, `Scroll`) per attempt occurrence and window; passing `nil` keeps instructions open with a static heading and no disclosure toggle.
- No public `Close()` method exists on `taskcard.State`; paint-driven running markers stop automatically when hidden, offscreen, or unmounted.
- The host owns transport, session navigation (`Actions.OnIntent`), stale-update filtering, and clearing `Observation.Unread` / `Attention` (disclosure and viewing never acknowledge them).

## Key Contracts & Pitfalls

- `taskcard.Sent` cards compose `card.ToolCall` directly (sharing `NameWidth`, `IconColor`, `Options.Style`, and hover/focus-revealed `TrailingAction` aligned with `card.ToolCall`), with `Options.ToolName` switching into compact tool-row presentation.
- Leaving an action label (`Actions.Session`, `Actions.Origin`, `Actions.Details`) empty omits that button so only host-supported destinations are shown.
- `Options.Content` renders synchronous rich instructions inside the `BodyHeight`-bounded viewport (default 224 DIPs), while copy actions always copy the full original `Attempt.Instruction`.
- `Options.MaxWidth` defaults to 560 DIPs; `taskcard.Received` cards align to the trailing edge and cap at 90% of the conversation column width.

## Related & Next Hop

- AI conversation and tool-call patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Tool invocation rows: [tool-call.md](tool-call.md)
- Background job monitor: [task-monitor.md](task-monitor.md)

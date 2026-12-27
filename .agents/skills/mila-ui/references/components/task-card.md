---
packages: ["x/taskcard"]
---

# Task Card (`x/taskcard`)

Experimental conversation dispatch card (`taskcard.Card`) rendering an immutable `Attempt` envelope (`Title`, `Instruction`, `SourceID`/`TargetID`, metadata) and host-supplied `Observation` (`Phase`, `Attention`, `Unread`) on either the `Sent` or `Received` side.

## Use / Do Not Use

- Use `taskcard.Card` to display delegated task instructions and status receipts inside coordinator (`taskcard.Sent`) or worker (`taskcard.Received`) conversations, including compact sent tool rows (`Options.ToolName`).
- Use `x/taskmonitor` for a live summary list of running/finished background jobs, or `x/toolcall` (`toolcall.ToolCall`) for ordinary tool invocations.
- Do not use `taskcard.Card` to collect progress streams, invent completion receipts, or resolve session endpoints from display names; `Attempt.SourceID` / `TargetID` carry identity.
- Do not share one `*taskcard.State` across sender and receiver occurrences or across windows.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/x/taskcard` (experimental `x/*` package; with `github.com/mira-lake/mila-ui/ui/prop` for `prop.Text` helpers).
- Primary call & types: `taskcard.Card(state, o)` with `*taskcard.State` (`taskcard.NewState()`, `State.ScrollState()`, `State.IsExpanded()`, `State.SetExpanded(open)`), `taskcard.Options` (`Observation` `func() taskcard.Observation`, `ToolName` `prop.Text`, `IconColor` `func() s.Color`, static `Attempt`, `Side`, `Actions`, `Labels`, `BodyHeight`, `MaxWidth`, `Content`, `NameWidth`, `Style`), `taskcard.Attempt`, `taskcard.Observation`, `taskcard.Actions` (`Session`, `Origin`, `Details` `prop.Text`, `OnIntent`), `taskcard.Intent`, `taskcard.Labels` (all label fields `prop.Text`). Disable via native `Element.Disabled` on the returned `ui.Element` or an ancestor, and control reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Enums: `taskcard.Side` (`taskcard.Sent`, `taskcard.Received`), `taskcard.IntentKind` (`taskcard.OpenSession`, `taskcard.OpenOrigin`, `taskcard.OpenDetails`), `taskcard.Phase` (`taskcard.Unknown`, `taskcard.Dispatched`, `taskcard.Queued`, `taskcard.Running`, `taskcard.Returned`, `taskcard.Failed`, `taskcard.Interrupted`, `taskcard.Canceled`).
- Forms: `TaskCard-01..02` (`Sent` coordinator dispatch card and compact tool row; `Received` worker dispatch card with origin/session actions).

## State, Identity & Host Ownership

- In dynamic conversation lists, always provide stable occurrence `Attempt.ID` keys via `ui.For` or `ui.List` (`Element.Key` on `taskcard.Card` is only for automation/targeting, not a substitute for `ui.For` keys; retries get a new `ID` and link via `PreviousID`) and keep the reading `*taskcard.State` and observation signal with that occurrence.
- Retain one `*taskcard.State` (`Expanded` `*ui.Signal[bool]`, `Scroll` `*ui.ScrollState`) per attempt occurrence and window; passing `nil` keeps instructions open with a static heading and no disclosure toggle. All `State` methods are nil-safe and safe outside a window context (`IsExpanded()` tracks changes inside reactive bindings).
- Pass a reactive `Options.Observation` closure (such as a signal getter function) and bind `Options.IconColor` and `prop.Text` labels/tool names for live updates without remounting (`Sent` cards switch layouts when `ToolName` crosses empty/non-empty); wrap in `ui.DynamicOn` (or key in `ui.For`) when swapping `state`, `Attempt`, `Side`, `Style`, `MaxWidth`, or `Content`.
- No public `Close()` method exists on `taskcard.State`; paint-driven running markers stop automatically when hidden, offscreen, or unmounted.
- The host owns transport, session navigation (`Actions.OnIntent`), stale-update filtering, and clearing `Observation.Unread` / `Attention` (disclosure and viewing never acknowledge them).

## Key Contracts & Pitfalls

- `taskcard.Sent` cards compose `toolcall.ToolCall` directly (sharing `NameWidth`, `IconColor`, and `Options.Style` with adjacent `toolcall.ToolCall` rows), with `Options.ToolName` switching into compact tool-row presentation.
- Leaving an action label (`Actions.Session`, `Actions.Origin`, `Actions.Details`) empty omits that button so only host-supported destinations are shown.
- `Options.Content` renders synchronous rich instructions inside the `BodyHeight`-bounded viewport (default 224 DIPs), while copy actions always copy the full original `Attempt.Instruction`.
- Plain cards default to 560 DIPs wide. `taskcard.Received` cards align to the trailing edge and also cap their width at 90% of the conversation column. A `taskcard.Sent` row with a non-empty `Options.ToolName` fills the column by default (`Fill`). Only an explicit, positive, finite `Options.MaxWidth` caps its width.

## Related & Next Hop

- AI conversation and tool-call patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Tool invocation rows: [tool-call.md](tool-call.md)
- Background job monitor: [task-monitor.md](task-monitor.md)

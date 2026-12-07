---
packages: ["ui/card"]
---

# Tool Call & Execution Group (`ui/card`)

Collapsible AI tool invocation row (`card.ToolCall`, `card.ToolCallHeader`), chronological execution stage container (`card.ToolGroup`) with urgency-ranked category filtering, and conversation recap card (`card.Recap`).

## Use / Do Not Use

- Use `card.ToolCall` for single tool invocations with status pills, elapsed time, optional inline `DiffStats`, clickable `OnOpenSummary`, `TrailingAction`, and collapsible detail/action slots.
- Use `card.ToolGroup` with `*card.ToolGroupState` to group chronological tool rows under one collapsible stage header with priority-ranked category filter pills (`ToolGroupFilter`).
- Do not use `card.ToolCall` for cross-session task dispatches (`ui/taskcard`) or background job summaries (`ui/taskmonitor`).
- Do not perform I/O or mutate state inside `Detail`, `Actions`, `ResultMark`, or `ToolGroupOptions.Rows` closures; all slots run synchronously per build.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/card`.
- Tool calls & recaps: `card.ToolCall(c, expanded, o)`, `card.ToolCallHeader(c, expanded, o)`, `card.Recap(c, state, o)` with `*bool`, `*card.RecapState`, `card.ToolCallOptions`, `card.ToolCallAction`, `card.ToolCallDiffStats`, `card.ToolCallStyle` (`card.ToolCallQuiet`, `card.ToolCallSoft`, `card.ToolCallOutlined`).
- Execution groups & icon helpers: `card.ToolGroup(c, state, o)` with `*card.ToolGroupState`, `card.ToolGroupOptions`, `card.ToolGroupStyle` (`card.ToolGroupContained`, `card.ToolGroupSeparated`), `card.ToolGroupFilter`, `card.ToolGroupFilterPriority` (`card.ToolGroupFilterCompleted`, `card.ToolGroupFilterRunning`, `card.ToolGroupFilterFailed`, `card.ToolGroupFilterPending`), `card.ToolIconColor(t, tone)`, `card.ToolIconTint(c, tone, tint)`, `card.ToolIconTones()`.
- Forms: `ToolCall-01..07` (basic/running/attention/failed/succeeded tool calls, inline diff stats and clickable summary, `ToolGroupContained` and `ToolGroupSeparated`, priority filter overflow, `CompactionField` / `RecapBeam` / `RetryField` motion surfaces, `SoftAttention` deferrable prompt, `TrailingAction` and `BusyIconAccent`).

## State, Identity & Host Ownership

- Key every `card.ToolCall`, `card.ToolGroup`, and child row inside `Rows` with `c.Key(...)` using stable invocation/stage IDs.
- Caller owns `*expanded` (`*bool`), `*card.RecapState`, and `*card.ToolGroupState` (one per stage). Both states can start at zero value. `card.ToolGroup` and `card.Recap` return `ui.Element{}` if passed nil state.
- `ToolGroupState.Close()` dismisses the category overflow menu and preserves disclosure and filter state for reuse.
- The host owns tool execution, decision handling inside `Actions`, file navigation in `OnOpenSummary`, and filtering chronological child rows via `ToolGroupState.Includes(id, category)`.

## Key Contracts & Pitfalls

- Set `NameWidth` consistently across sibling `ToolCall` rows (default 92 DIP) to align summaries; narrow rows compress summary first, then drop `NameWidth` padding or fall back to icon-only before truncating `Status` (`CompactStatus` provides a shorter narrow badge while keeping full `Status` on hover/a11y).
- `Attention` frames a blocking pending decision in warning tint, whereas `SoftAttention` uses neutral framing with a quiet pill and subdued amber dot; `Failed` and `Attention` always take color priority over `IconTone`, `IconColor`, and `BusyIconAccent`.
- Pass `ToolGroupOptions.FollowingText: true` when assistant prose arrives after the stage, `Reading: true` to protect an expanded child from auto-collapse, and `RevealIDs` to admit attention-requesting rows through active filters.
- `TrailingAction` reveals smoothly on row hover or keyboard focus without shifting row geometry, and replaces the status mark on direct hover or focus even while spinning (hovering elsewhere in the row reveals it when the spinner is absent). The `Actions` slot keeps a quiet row framed; `TrailingAction` alone leaves the quiet frame behavior intact.
- Denied or rejected tool outcomes can supply `icons.ShieldBan()` in `StatusIcon` alongside `icons.CircleSlash()`, `icons.CircleSlash2()`, or `icons.CirclePause()` for settled non-error status marks.
- `ToolGroupFilterPriority` ranks urgent categories first (`Pending` > `Failed` > `Running` > `Completed`) so completed filters fold into the overflow menu before pending/failed ones.

## Related & Next Hop

- AI conversation, composer, and tool patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Delegated task dispatches: [task-card.md](task-card.md)
- Inline text-swap status helper: [text-motion.md](text-motion.md)

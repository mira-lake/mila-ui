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
- Tool calls & recaps: `card.ToolCall(expanded, o)`, `card.ToolCallHeader(expanded, o)`, `card.Recap(state, o)` (`card.NewRecapState()`, `RecapState.IsExpanded()`, `RecapState.SetExpanded(open)`) with `*ui.Signal[bool]`, `*card.RecapState`, `card.ToolCallOptions`, `card.ToolCallAction`, `card.ToolCallDiffStats`, `card.ToolCallStyle` (`card.ToolCallQuiet`, `card.ToolCallSoft`, `card.ToolCallOutlined`).
- Execution groups & icon helpers: `card.ToolGroup(state, o)` (`card.NewToolGroupState()`, `ToolGroupState.IsOpen()`, `ToolGroupState.SetOpen(open)`, `ToolGroupState.Close()`, `ToolGroupState.Includes(id, category)`) with `*card.ToolGroupState`, `card.ToolGroupOptions`, `card.ToolGroupStyle` (`card.ToolGroupContained`, `card.ToolGroupSeparated`), `card.ToolGroupFilter`, `card.ToolGroupFilterPriority` (`card.ToolGroupFilterCompleted`, `card.ToolGroupFilterRunning`, `card.ToolGroupFilterFailed`, `card.ToolGroupFilterPending`), `card.ToolIconColor(t, tone)`, `card.ToolIconTint(tone, tint)`, `card.ToolIconTintForTokens(tok, tone, tint)`, `card.ToolIconTones()`.
- Forms: `ToolCall-01..07` (basic/running/attention/failed/succeeded tool calls, inline diff stats and clickable summary, `ToolGroupContained` and `ToolGroupSeparated`, priority filter overflow, `CompactionField` / `RecapBeam` / `RetryField` motion surfaces, `SoftAttention` deferrable prompt, `TrailingAction` and `BusyIconAccent`).

## State, Identity & Host Ownership

- In dynamic lists, key `ui.For` by stable invocation/stage ID (or chain `.Key(...)` on `ToolCall`, `ToolGroup`, and `Recap` among siblings) and keep per-invocation `*ui.Signal[bool]` disclosure and state owners attached to each item.
- Caller owns `expanded` (`*ui.Signal[bool]`, or `ToolCallOptions.ExpandedFunc`), `*card.RecapState`, and `*card.ToolGroupState` (one per stage). Both `RecapState` and `ToolGroupState` work at zero value or via constructors; `card.ToolGroup(nil, o)` without `StateFunc` and `card.Recap(nil, o)` return a zero `ui.Element{}`.
- Use `*Func` fields on `ToolCallOptions` (`ExpandedFunc`, `NameFunc`, `SummaryFunc`, `StatusFunc`, `ElapsedFunc`, `CompactStatusFunc`, `BusyFunc`, `AttentionFunc`, `SoftAttentionFunc`, `FailedFunc`, `SucceededFunc`, `DetailFunc`, `ActionsFunc`, etc.) and `ToolGroupOptions` (`StateFunc`, `StyleFunc`, `FailureTextFunc`, `FollowingTextFunc`, `ReadingFunc`, `RevealFunc`, `RevealIDsFunc`, `RowsFunc`, `FiltersFunc`, `DisabledFunc`, etc.) for reactive updates without remounting (`*Func` overrides never fall back to static values when returning `nil`).
- `ToolGroupState.Close()` dismisses the category overflow menu and preserves disclosure and filter state for reuse.
- The host owns tool execution, decision handling inside `Actions`, file navigation in `OnOpenSummary`, and filtering chronological child rows via `ToolGroupState.Includes(id, category)`.

## Key Contracts & Pitfalls

- Set `NameWidth` consistently across sibling `ToolCall` rows (default 92 DIP) to align summaries; narrow rows compress summary first, then drop `NameWidth` padding or fall back to icon-only before truncating `Status` (`CompactStatus` provides a shorter narrow badge while keeping full `Status` on hover/a11y).
- `Attention` frames a blocking pending decision in warning tint, whereas `SoftAttention` uses neutral framing with a quiet pill and subdued amber dot; `Failed` and `Attention` always take color priority over `IconTone`, `IconColor`, and `BusyIconAccent`.
- Pass `ToolGroupOptions.FollowingText` / `FollowingTextFunc` when assistant prose arrives after the stage, `Reading` / `ReadingFunc` to protect an expanded child from auto-collapse, and `RevealIDs` / `RevealIDsFunc` to admit attention-requesting rows through active filters.
- `TrailingAction` reveals smoothly on row hover or keyboard focus without shifting row geometry, and replaces the status mark on direct hover or focus even while spinning (hovering elsewhere in the row reveals it when the spinner is absent). The `Actions` slot keeps a quiet row framed; `TrailingAction` alone leaves the quiet frame behavior intact. Denied or rejected tool outcomes can supply `icons.ShieldBan()` in `StatusIcon` alongside `icons.CircleSlash()`, `icons.CircleSlash2()`, or `icons.CirclePause()` for settled non-error status marks.
- `ToolGroupFilterPriority` ranks urgent categories first (`Pending` > `Failed` > `Running` > `Completed`) so completed filters fold into the overflow menu before pending/failed ones.
- Read `card.ToolIconTint(tone, tint)` inside a reactive binding (or call `card.ToolIconTintForTokens(tok, tone, tint)` with resolved tokens) to follow theme updates live.

## Related & Next Hop

- AI conversation, composer, and tool patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Delegated task dispatches: [task-card.md](task-card.md)
- Inline text-swap status helper: [text-motion.md](text-motion.md)

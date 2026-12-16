---
packages: ["ui/card"]
---

# Tool Call & Execution Group (`ui/card`)

Collapsible AI tool invocation row (`card.ToolCall`), chronological execution stage container (`card.ToolGroup`) with urgency-ranked category filtering, and conversation recap card (`card.Recap`).

## Use / Do Not Use

- Use `card.ToolCall` for single tool invocations with status pills, elapsed time, optional inline `DiffStats`, clickable `OnOpenSummary`, `TrailingAction`, and collapsible detail/action slots.
- Use `card.ToolGroup` with `*card.ToolGroupState` to group chronological tool rows under one collapsible stage header with priority-ranked category filter pills (`ToolGroupFilter`).
- Do not use `card.ToolCall` for cross-session task dispatches (`x/taskcard`) or background job summaries (`x/taskmonitor`).
- Do not perform I/O or mutate state inside `Detail`, `Actions`, `ResultMark`, `HeaderMetadata`, or `ToolGroupOptions.Rows` closures; all slots run synchronously per build.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/card` (and `github.com/mira-lake/mila-ui/ui/prop` for static `prop.Str`, `prop.True`, `prop.False`, and `prop.Flag` helpers).
- Tool calls & recaps: `card.ToolCall(expanded, o)` and `card.Recap(state, o)` (`card.NewRecapState()`, `RecapState.IsExpanded()`, `RecapState.SetExpanded(open)`) with `*ui.Signal[bool]`, `*card.RecapState`, `card.ToolCallOptions`, `card.ToolCallAction`, `card.ToolCallDiffStats`, `card.ToolCallStyle` (`card.ToolCallQuiet`, `card.ToolCallSoft`, `card.ToolCallOutlined`).
- Execution groups & icon helpers: `card.ToolGroup(state, o)` (`card.NewToolGroupState()`, `ToolGroupState.IsOpen()`, `ToolGroupState.SetOpen(open)`, `ToolGroupState.Dismiss()`, `ToolGroupState.Includes(id, category)`) with `*card.ToolGroupState`, `card.ToolGroupOptions`, `card.ToolGroupStyle` (`card.ToolGroupContained`, `card.ToolGroupSeparated`), `card.ToolGroupFilter`, `card.ToolGroupFilterPriority` (`card.ToolGroupFilterCompleted`, `card.ToolGroupFilterRunning`, `card.ToolGroupFilterFailed`, `card.ToolGroupFilterPending`), `card.ToolIconTint(tok, tone, tint)`, `card.ToolIconTones()`.
- Forms: `ToolCall-01..07` (basic/running/attention/failed/succeeded tool calls, inline diff stats and clickable summary, `ToolGroupContained` and `ToolGroupSeparated`, priority filter overflow, `CompactionField` / `RecapBeam` / `RetryField` motion surfaces, `SoftAttention` deferrable prompt, `TrailingAction` and `BusyIconAccent`).

## State, Identity & Host Ownership

- In dynamic lists, provide stable invocation/stage IDs via `ui.For` or `ui.List` (`Element.Key` is only for automation/targeting, not a substitute for `ui.For` keys) and retain per-invocation `*ui.Signal[bool]` disclosure and state owners on each item.
- Caller owns `expanded` (`*ui.Signal[bool]`), `*card.RecapState`, and `*card.ToolGroupState` (one per stage). Both `RecapState` and `ToolGroupState` work at zero value or via constructors; `card.ToolGroup(nil, o)` and `card.Recap(nil, o)` return a zero `ui.Element{}`. Wrap in `ui.DynamicOn` when swapping state owners or structural options (`Style`, `IconTone`, `IconTint`, `NameWidth`, or `Detail` presence on `Recap`) while mounted.
- Live fields on `ToolCallOptions` (`Name`, `Summary`, `Status`, `Elapsed`, `CompactStatus`, `ExpandedSummary`, `OpenSummaryLabel` as `prop.Text`; `Busy`, `Attention`, `SoftAttention`, `Failed`, `Succeeded`, `HideStatusText`, `BusyIconAccent`, `AttentionFrame`, `ActivityMarkerOnly`, `CompactionField`, `RecapBeam`, `RetryField` as `prop.Bool`; `StatusIcon`, `StatusColor`, `DiffStats`, `TrailingAction` as getters) and `ToolGroupOptions` (`FailureText`, `FilterLabel`, `MoreLabel` as `prop.Text`; `FollowingText`, `Reading`, `Reveal` as `prop.Bool`; `RevealIDs`, `Filters` as getters) update in place without remounting. Disable via `Element.Disabled`; control reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- No public `Close()` method exists on `ui/card`. `ToolGroupState.Dismiss()` closes the category overflow menu and preserves disclosure and filter state for reuse.
- The host owns tool execution, decision handling inside `Actions`, file navigation in `OnOpenSummary`, and filtering chronological child rows via `ToolGroupState.Includes(id, category)`.

## Key Contracts & Pitfalls

- Set `NameWidth` consistently across sibling `ToolCall` rows (default 92 DIP) to align summaries; narrow rows compress summary first, then drop `NameWidth` padding or fall back to icon-only before truncating `Status` (`CompactStatus` provides a shorter narrow badge while keeping full `Status` on hover/a11y).
- `Attention` frames a blocking pending decision in warning tint, whereas `SoftAttention` uses neutral framing with a quiet pill and subdued amber dot; `Failed` and `Attention` always take color priority over `IconTone`, `IconColor`, and `BusyIconAccent`.
- Pass `ToolGroupOptions.FollowingText` when assistant prose arrives after the stage, `Reading` to protect an expanded child from auto-collapse, and `RevealIDs` to admit attention-requesting rows through active filters.
- Hover or keyboard-focus the header or its trailing button to reveal `TrailingAction` in the status slot without shifting layout, even while running. `Actions` keeps a quiet row framed, while `TrailingAction` alone does not. Denied/rejected outcomes can supply `icons.ShieldBan` in `StatusIcon` alongside `icons.CircleSlash`, `icons.CircleSlash2`, or `icons.CirclePause` for settled non-error marks.
- `ToolGroupFilterPriority` ranks urgent categories first (`Pending` > `Failed` > `Running` > `Completed`) so completed filters fold into the overflow menu before pending/failed ones.
- Call `card.ToolIconTint(tok, tone, tint)` with resolved `*theme.Tokens` (or `nil` to fall back to the active window or default tokens, or set `ToolCallOptions.IconTone` and `IconTint`) to follow theme updates live.

## Related & Next Hop

- AI conversation, composer, and tool patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Delegated task dispatches: [task-card.md](task-card.md)
- Inline text-swap status helper: [text-motion.md](text-motion.md)

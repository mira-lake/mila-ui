---
packages: ["x/toolcall"]
---

# Tool Call & Execution Group (`x/toolcall`)

Collapsible AI tool invocation row (`toolcall.ToolCall`), chronological execution stage container (`toolcall.Group`) with urgency-ranked category filtering, and conversation recap card (`toolcall.Recap`).

## Use / Do Not Use

- Use `toolcall.ToolCall` for single tool invocations with status pills, elapsed time, optional inline `DiffStats`, clickable `OnOpenSummary`, `TrailingAction`, and collapsible detail/action slots.
- Use `toolcall.Group` with `*toolcall.GroupState` to group chronological tool rows under one collapsible stage header with priority-ranked category filter pills (`toolcall.GroupFilter`).
- Do not use `toolcall.ToolCall` for cross-session task dispatches (`x/taskcard`) or background job summaries (`x/taskmonitor`).
- Do not perform I/O or mutate state inside `Detail`, `Actions`, `ResultMark`, `HeaderMetadata`, or `GroupOptions.Rows` closures; all slots run synchronously per build.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/x/toolcall` (and `github.com/mira-lake/mila-ui/ui/prop` for static `prop.Str`, `prop.True`, `prop.False`, and `prop.Flag` helpers).
- Tool calls & recaps: `toolcall.ToolCall(expanded, o)` and `toolcall.Recap(state, o)` (`toolcall.NewRecapState()`, `RecapState.IsExpanded()`, `RecapState.SetExpanded(open)`) with `*ui.Signal[bool]`, `*toolcall.RecapState`, `toolcall.Options`, `toolcall.Action`, `toolcall.DiffStats`, `toolcall.Style` (`toolcall.Quiet`, `toolcall.Soft`, `toolcall.Outlined`).
- Execution groups & icon helpers: `toolcall.Group(state, o)` (`toolcall.NewGroupState()`, `GroupState.IsOpen()`, `GroupState.SetOpen(open)`, `GroupState.Dismiss()`, `GroupState.Includes(id, category)`) with `*toolcall.GroupState`, `toolcall.GroupOptions`, `toolcall.GroupStyle` (`toolcall.GroupContained`, `toolcall.GroupSeparated`), `toolcall.GroupFilter`, `toolcall.GroupFilterPriority` (`toolcall.GroupFilterCompleted`, `toolcall.GroupFilterRunning`, `toolcall.GroupFilterFailed`, `toolcall.GroupFilterPending`), `toolcall.IconTint(tok, tone, tint)`, `toolcall.IconTones()`.
- Forms: `ToolCall-01..07` (basic/running/attention/failed/succeeded tool calls, inline diff stats and clickable summary, `GroupContained` and `GroupSeparated`, priority filter overflow, `CompactionField` / `RecapBeam` / `RetryField` motion surfaces, `SoftAttention` deferrable prompt, `TrailingAction` and `BusyIconAccent`).

## State, Identity & Host Ownership

- In dynamic lists, provide stable invocation/stage IDs via `ui.For` or `ui.List` (`Element.Key` is only for automation/targeting, not a substitute for `ui.For` keys) and retain per-invocation `*ui.Signal[bool]` disclosure and state owners on each item.
- Caller owns `expanded` (`*ui.Signal[bool]`), `*toolcall.RecapState`, and `*toolcall.GroupState` (one per stage). Both `RecapState` and `GroupState` work at zero value or via constructors; `toolcall.Group(nil, o)` and `toolcall.Recap(nil, o)` return a zero `ui.Element{}`. Wrap in `ui.DynamicOn` when swapping state owners or structural options (`Style`, `IconTone`, `IconTint`, `NameWidth`, or `Detail` presence on `Recap`) while mounted.
- Live fields on `toolcall.Options` (`Name`, `Summary`, `Status`, `Elapsed`, `CompactStatus`, `ExpandedSummary`, `OpenSummaryLabel` as `prop.Text`; `Busy`, `Attention`, `SoftAttention`, `Failed`, `Succeeded`, `HideStatusText`, `BusyIconAccent`, `AttentionFrame`, `ActivityMarkerOnly`, `CompactionField`, `RecapBeam`, `RetryField` as `prop.Bool`; `StatusIcon`, `StatusColor`, `DiffStats`, `TrailingAction` as getters) and `toolcall.GroupOptions` (`FailureText`, `FilterLabel`, `MoreLabel` as `prop.Text`; `FollowingText`, `Reading`, `Reveal` as `prop.Bool`; `RevealIDs`, `Filters` as getters) update in place without remounting. Disable via `Element.Disabled`; control reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- No public `Close()` method exists on `x/toolcall`. `GroupState.Dismiss()` closes the category overflow menu and preserves disclosure and filter state for reuse.
- The host owns tool execution, decision handling inside `Actions`, file navigation in `OnOpenSummary`, and filtering chronological child rows via `GroupState.Includes(id, category)`.

## Key Contracts & Pitfalls

- Set `NameWidth` consistently across sibling `ToolCall` rows (default 92 DIP) to align summaries; narrow rows compress summary first, then drop `NameWidth` padding or fall back to icon-only before truncating `Status` (`CompactStatus` provides a shorter narrow badge while keeping full `Status` on hover/a11y).
- `Attention` frames a blocking pending decision in warning tint, whereas `SoftAttention` uses neutral framing with a quiet pill and subdued amber dot; `Failed` and `Attention` always take color priority over `IconTone`, `IconColor`, and `BusyIconAccent`.
- Pass `GroupOptions.FollowingText` when assistant prose arrives after the stage, `Reading` to protect an expanded child from auto-collapse, and `RevealIDs` to admit attention-requesting rows through active filters.
- Hover or keyboard-focus the header or its trailing button to reveal `TrailingAction` in the status slot without shifting layout, even while running. `Actions` keeps a quiet row framed, while `TrailingAction` alone does not. Denied/rejected outcomes can supply `icons.ShieldBan` in `StatusIcon` alongside `icons.CircleSlash`, `icons.CircleSlash2`, or `icons.CirclePause` for settled non-error marks.
- `GroupFilterPriority` ranks urgent categories first (`Pending` > `Failed` > `Running` > `Completed`) so completed filters fold into the overflow menu before pending/failed ones.
- Call `toolcall.IconTint(tok, tone, tint)` with resolved `*theme.Tokens` (or `nil` to fall back to the active window or default tokens, or set `Options.IconTone` and `IconTint`) to follow theme updates live.

## Related & Next Hop

- AI conversation, composer, and tool patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Delegated task dispatches: [task-card.md](task-card.md)
- Inline text-swap status helper: [text-motion.md](text-motion.md)

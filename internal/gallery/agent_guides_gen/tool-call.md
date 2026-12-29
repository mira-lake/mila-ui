---
packages: ["x/toolcall"]
---

# Tool Call & Execution Group (`x/toolcall`)

Tool calls, translated reasoning, execution groups, and conversation recaps.

## Use / Do Not Use

- Use `toolcall.ToolCall` for one invocation with status, elapsed time, optional `DiffStats`, `OnOpenSummary`, `TrailingAction`, and collapsible detail.
- Use `toolcall.Group` for a collapsible stage with priority-ranked category filters.
- Do not use `toolcall.ToolCall` for cross-session task dispatches (`x/taskcard`) or background job summaries (`x/taskmonitor`).
- Do not perform I/O or mutate state inside `Detail`, `Actions`, `ResultMark`, `HeaderMetadata`, or `GroupOptions.Rows` closures; all slots run synchronously per build.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/x/toolcall` (and `github.com/mira-lake/mila-ui/ui/prop` for static `prop.Str`, `prop.True`, `prop.False`, and `prop.Flag` helpers).
- Tool calls & recaps: `toolcall.ToolCall(expanded, o)` and `toolcall.Recap(state, o)` (`toolcall.NewRecapState()`, `RecapState.IsExpanded()`, `RecapState.SetExpanded(open)`) with `*ui.Signal[bool]`, `*toolcall.RecapState`, `toolcall.Options`, `toolcall.Action`, `toolcall.DiffStats`, `toolcall.Style` (`toolcall.Quiet`, `toolcall.Soft`, `toolcall.Outlined`).
- `toolcall.Thinking(expanded, o)` with `toolcall.ThinkingOptions` (`OriginalSummary`, `TranslatedSummary`, `TranslatedBadgeLabel`, `OriginalBadgeLabel`, `ShowOriginalLabel`, `ShowTranslatedLabel` `prop.Text`). Bind `View` and `OnViewChange` to `toolcall.TranslationView` (`TranslationViewTranslated` or `TranslationViewOriginal`). When `TranslationReady` is true and `TranslationFailed` is false, `TranslatedSummary` replaces `OriginalSummary` only while `Busy` is false and `View` is `TranslationViewTranslated`. `TranslationFailed` keeps original; `Failed` marks invocation errors.
- Execution groups & icon helpers: `toolcall.Group(state, o)` (`toolcall.NewGroupState()`, `GroupState.Open()`, `GroupState.SetOpen(open)`, `GroupState.Dismiss()`, `GroupState.Includes(id, category)`) with `*toolcall.GroupState`, `toolcall.GroupOptions`, `toolcall.GroupStyle` (`toolcall.GroupContained`, `toolcall.GroupSeparated`), `toolcall.GroupFilter`, `toolcall.GroupFilterPriority` (`toolcall.GroupFilterCompleted`, `toolcall.GroupFilterRunning`, `toolcall.GroupFilterFailed`, `toolcall.GroupFilterPending`), `toolcall.IconTint(tok, tone, tint)`, `toolcall.IconTones()`.
- Forms: `ToolCall-01..08` (states, diff stats, clickable summary, group styles, filter overflow, motion, `SoftAttention`, `TrailingAction`, `BusyIconAccent`, and translated reasoning).

## State, Identity & Host Ownership

- Key `ui.For` or `ui.List` by stable invocation/stage ID. Keep disclosure and state on each item. `Element.Key` only supports automation and targeting.
- Caller owns `expanded` (`*ui.Signal[bool]`), `*toolcall.RecapState`, and `*toolcall.GroupState` (one per stage). Both `RecapState` and `GroupState` work at zero value or via constructors; `toolcall.Group(nil, o)` and `toolcall.Recap(nil, o)` return a zero `ui.Element{}`. Wrap in `ui.DynamicOn` when swapping state owners or structural options (`Style`, `IconTone`, `IconTint`, `NameWidth`, or `Detail` presence on `Recap`) while mounted.
- Live fields on `toolcall.Options` (`Name`, `Summary`, `Status`, `Elapsed`, `CompactStatus`, `ExpandedSummary`, `OpenSummaryLabel` as `prop.Text`; `Busy`, `Attention`, `SoftAttention`, `Failed`, `Succeeded`, `HideStatusText`, `BusyIconAccent`, `AttentionFrame`, `ActivityMarkerOnly`, `CompactionField`, `RecapBeam`, `RetryField` as `prop.Bool`; `StatusIcon`, `StatusColor`, `IconColor`, `DiffStats`, `TrailingAction` as getters) and `toolcall.GroupOptions` (`FailureText`, `FilterLabel`, `MoreLabel` as `prop.Text`; `FollowingText`, `Reading`, `Reveal` as `prop.Bool`; `RevealIDs`, `Filters` as getters) update in place without remounting. Disable via `Element.Disabled`; control reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- No public `Close()` method exists on `x/toolcall`. `GroupState.Dismiss()` closes the category overflow menu and preserves disclosure and filter state for reuse.
- The host owns tool execution, decision handling inside `Actions`, file navigation in `OnOpenSummary`, and filtering chronological child rows via `GroupState.Includes(id, category)`.

## Key Contracts & Pitfalls

- Share `NameWidth` (default 92 DIP) to align sibling summaries. Narrow rows shrink the summary, then drop padding or show only the icon before clipping `Status`. `CompactStatus` shortens the badge but keeps full hover and accessible text.
- `Attention` uses warning framing. `SoftAttention` keeps neutral framing with a quiet pill and amber dot. Pending calls defer `Failed` colors. Warning and failure override icon tints.
- Pass `GroupOptions.FollowingText` when assistant prose arrives after the stage, `Reading` to protect an expanded child from auto-collapse, and `RevealIDs` to admit attention-requesting rows through active filters.
- Hover or focus the header or button to reveal `TrailingAction` in place. Removing a focused summary or trailing action returns focus to the disclosure when present. Only `Actions` keeps a quiet row framed. Leading icon hover animation runs only on interactive or running cards. Collapsed `Group` headers prioritize failure > running > completed. Use `icons.ShieldBan`, `CircleSlash`, `CircleSlash2`, or `CirclePause` in `StatusIcon` for denied or paused outcomes.
- `GroupFilterPriority` ranks urgent categories first (`Pending` > `Failed` > `Running` > `Completed`) so completed filters fold into the overflow menu before pending/failed ones.
- Bind `toolcall.Options.IconColor` to a getter for live tints (nil or transparent uses tone/state colors); or set `Options.IconTone`/`IconTint` or call `toolcall.IconTint(tok, tone, tint)` (`nil` uses window/default tokens).

## Related & Next Hop

- AI conversation, composer, and tool patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Delegated task dispatches: [task-card.md](task-card.md)
- Inline text-swap status helper: [text-motion.md](text-motion.md)

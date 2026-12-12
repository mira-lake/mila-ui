---
packages: ["ui/diffviewer"]
---

# DiffStats (`ui/diffviewer`)

Standalone inline change-statistics readouts (`StatsNumbers`, `StatsBar` five-cell overview, and `StatsCompact`) rendered from caller-observed addition/deletion counts without constructing a diff.

## Use / Do Not Use

- Use `diffviewer.DiffStats` inside file lists, commit rows, and headers when showing `+added / -deleted` line counts or non-text states (`StatsPending`, `StatsBinary`, `StatsUncountable`, `StatsUnknown`) without allocating an `editor.DiffState`.
- Use `DiffStatsOptions.CountWidth` measured across sibling rows so numeric columns align vertically.
- Do not use when full side-by-side/unified hunks or turn-level multi-file cards are needed; use `diffviewer.DiffViewer` ([diff-viewer.md](diff-viewer.md)) or `diffviewer.TurnChanges`.
- Do not pass guessed totals into `Added`/`Deleted`; use `diffviewer.StatsPartial` for lower-bound counts or `diffviewer.StatsUnknown`/`diffviewer.StatsPending` when incomplete.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/diffviewer`.
- Primary calls: `diffviewer.DiffStats(o)` for static snapshots and `diffviewer.DiffStatsFunc(read)` (e.g., bound to `Get` on a `ui.Signal[diffviewer.DiffStatsOptions]`) for reactive live counts, both returning `ui.Element`.
- Status & variant enums: `diffviewer.StatsStatus` (`diffviewer.StatsUnknown`, `diffviewer.StatsComplete`, `diffviewer.StatsPartial`, `diffviewer.StatsPending`, `diffviewer.StatsBinary`, `diffviewer.StatsUncountable`) and `diffviewer.StatsVariant` (`diffviewer.StatsNumbers`, `diffviewer.StatsBar`, `diffviewer.StatsCompact`).
- Forms: `DiffStats-01..03` (exact numeric counts, five-cell bar overview with popover details, compact abbreviated statistics).

## State, Identity & Host Ownership

- Chain `.Key(...)` on the returned `ui.Element` inside dynamic lists (or use the original item ID as the `ui.For` key in reorderable collections) so each mount's disclosure state follows its row; retain no returned `ui.Element`.
- In `DiffStatsFunc`, switching between `StatsBar` and `StatsCompact` preserves an open detail popover while switching to `StatsNumbers` retires it.
- No caller-retained state struct or public `Close()` method exists on `ui/diffviewer`; `DiffStats` creates no `DiffState`, document, or clock.
- The host owns line counting and `DiffStatsOptions.Status`.

## Key Contracts & Pitfalls

- `diffviewer.StatsBar` and `diffviewer.StatsCompact` render as native buttons whose popover opens on pointer click, `Enter`, or `Space` and closes on `Escape` or outside click; detail text is selectable and copy writes exact ungrouped counts with a `≥` prefix for `diffviewer.StatsPartial`.
- `diffviewer.StatsUnknown`, `diffviewer.StatsPending`, `diffviewer.StatsBinary`, and `diffviewer.StatsUncountable` ignore `Added` and `Deleted` counts rather than rendering `+0 -0`.
- `diffviewer.StatsPartial` marks counts as lower bounds (`≥`), never estimates of the full comparison.
- `DiffStatsOptions.OmitZero` visually hides the `+0` or `-0` token in `StatsNumbers` / `StatsCompact` when only one direction is nonzero while keeping accessible labels and values exact.

## Related & Next Hop

- Full split and unified diff surfaces: [diff-viewer.md](diff-viewer.md)
- Code and diff workbench patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)

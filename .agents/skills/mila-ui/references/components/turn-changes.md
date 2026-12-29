---
packages: ["x/turnchanges"]
---

# Turn Changes (`x/turnchanges`)

Read-only turn-end file-change summary card (`turnchanges.Card`) aggregating `diffviewer.DiffCounts` counts, per-file `A`/`D`/`R` kind badges, and optional inline `diffviewer.ReadOnlyPreview` previews.

## Use / Do Not Use

- Use `turnchanges.Card` at the end of an AI turn or run to summarize modified/added/deleted/renamed files with expandable inline read-only diff previews.
- Use `diffviewer.DiffViewer` (`ui/diffviewer`) for editable or interactive code diffs with hunk revert/keep actions and find/go-to-line toolbars, `diffviewer.ReadOnlyPreview` for standalone read-only diff previews, or `ui/textdiff` for prose diffs.
- Do not expect `turnchanges.Card` to inspect Git repositories, compute file diffs, or apply edits; all `FileChange` entries and `diffviewer.DiffCounts` values are caller-supplied snapshots.
- Do not allow editing or mutating controls inside a custom `Options.RenderPreview` callback; keep previews strictly read-only.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/x/turnchanges` alongside `github.com/mira-lake/mila-ui/ui/diffviewer` (for `diffviewer.DiffCounts` and `diffviewer.StatsStatus`) and `github.com/mira-lake/mila-ui/ui/prop` for `prop.Text`.
- Primary call & state: `turnchanges.Card(state, files, o)` (`func Card[L ui.ListValue[FileChange]](state *State, files L, o Options) ui.Element`, accepting slices, getter functions, signals, or memos; pass typed `[]turnchanges.FileChange(nil)` for a nil literal). `turnchanges.Options` exposes reactive `Title` (`prop.Text`), `Total` (`func() *diffviewer.DiffCounts`), `Revision` (`func() uint64`), and mount-time static `VisibleLimit`, `PreviewHeight`, `Style`, `ColorMode`, `Theme`, `HideFileIcons`, `IconTint`, `HideKindBadges`, `BadgeTint`, `RenderPreview`, `OnOpenDiff`, `OnOpenFile`, `OnOpenAll`, `OnStateChange`.
- State methods: `State.FileExpanded(id)`, `State.SetFileExpanded(id, open)`, `State.ToggleFile(id)`, `State.CollapseFiles()`, `State.Refresh()`.
- Types & enums: `turnchanges.FileChangeKind` (`turnchanges.FileModified`, `turnchanges.FileAdded`, `turnchanges.FileDeleted`, `turnchanges.FileRenamed`), plus `diffviewer.DiffCounts` and `diffviewer.StatsStatus` (`diffviewer.StatsUnknown`, `diffviewer.StatsComplete`, `diffviewer.StatsPartial`, `diffviewer.StatsPending`, `diffviewer.StatsBinary`, `diffviewer.StatsUncountable`).
- Forms: `TurnChanges-01` (read-only turn changes card with inline read-only diff preview, `VisibleLimit` folding, and round metrics footer).

## State, Identity & Host Ownership

- Retain one `*turnchanges.State` per turn and window (zero value starts collapsed as a single-line summary bar; passing `nil` renders all rows open with no collapse or overflow toggles); chain `.Key(...)` on the returned `ui.Element` in lists.
- Caller owns `files` (`ui.ListValue[FileChange]`, including optional retained `*editor.DiffState` buffers) and `turnchanges.State`; give each `FileChange` a stable unique `ID` (or `Path` when `ID` is empty) so rows retain identity across reordering and updates. Call `State.Refresh()` after direct `Expanded` / `ShowAll` edits (file disclosure methods publish automatically), and also call `State.Refresh()` after assigning an accepted proposal in `OnStateChange`.
- No public `Close()` method exists on `turnchanges.State`; inline preview states clean up automatically on collapse or unmount. Chain native `.Disabled(...)` on the returned `ui.Element` to disable interaction, and configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- The host owns opening external diff views (`OnOpenDiff`, `OnOpenFile`, `OnOpenAll`) and computing line statistics.

## Key Contracts & Pitfalls

- When `Options.Total` is `nil` (or returns `nil`), aggregate counts sum `diffviewer.StatsComplete` and `diffviewer.StatsPartial` entries with uint64 saturation; when at least one countable entry exists, any partial, pending, uncountable, unknown, or overflowing entry marks the header `diffviewer.StatsPartial`, whereas when no entry has counts the header keeps the non-countable status (`Counting`, `Binary`, `Uncountable`, or `Unknown`).
- Setting `VisibleLimit > 0` (with non-nil `state`) folds extra files behind an inline show-more/show-less toggle while preserving caller slice order.
- Clicking a file row toggles its inline read-only preview when `FileChange.Diff` or `Options.RenderPreview` (`func(FileChange)`) is present (mirroring `FileChange.Diff` buffers via `diffviewer.ReadOnlyPreview` without mutating the caller's `DiffState`; advance `Options.Revision` when a `FileChange.Diff` buffer pointer or presentation changes); otherwise it invokes `OnOpenDiff` (or `OnOpenFile` if `OnOpenDiff` is nil).
- `Escape` inside an open inline preview closes that preview and restores focus to its row; a subsequent `Escape` inside the list collapses the card and focuses the card header.

## Related & Next Hop

- Full code diff viewer, read-only previews, and hunk actions: [diff-viewer.md](diff-viewer.md)
- AI conversation and round metrics: [working.md](working.md), [patterns-code-and-ai.md](../patterns-code-and-ai.md)

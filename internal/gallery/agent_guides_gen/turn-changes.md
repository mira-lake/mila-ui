---
packages: ["ui/diffviewer"]
---

# Turn Changes (`ui/diffviewer`)

Read-only turn-end file-change summary card (`diffviewer.TurnChanges`) aggregating `diffviewer.DiffStatsOptions` counts, per-file `A`/`D`/`R` kind badges, and optional inline read-only `diffviewer.DiffViewer` previews.

## Use / Do Not Use

- Use `diffviewer.TurnChanges` at the end of an AI turn or run to summarize modified/added/deleted/renamed files with expandable inline read-only diff previews.
- Use `diffviewer.DiffViewer` directly for editable or interactive code diffs with hunk revert/keep actions and find/go-to-line toolbars, or `ui/textdiff` for prose diffs.
- Do not expect `diffviewer.TurnChanges` to inspect Git repositories, compute file diffs, or apply edits; all `FileChange` entries and `DiffStatsOptions` are caller-supplied snapshots.
- Do not allow editing or mutating controls inside a custom `TurnChangesOptions.RenderPreview` callback; keep previews strictly read-only.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/diffviewer`.
- Primary call & state: `diffviewer.TurnChanges(state, files, o)` returning `ui.Element`, with `*diffviewer.TurnChangesState`, `[]diffviewer.FileChange`, and `diffviewer.TurnChangesOptions` (including `FilesFunc`, `TitleFunc`, `TotalFunc`, `VisibleLimitFunc`, `PreviewHeightFunc`, `StyleFunc`, `ColorModeFunc`, `ThemeFunc`, `ReduceMotionFunc`, `DisabledFunc`, `RevisionFunc`, and `OnStateChange`).
- State methods: `TurnChangesState.FileExpanded(id)`, `TurnChangesState.SetFileExpanded(id, open)`, `TurnChangesState.ToggleFile(id)`, `TurnChangesState.CollapseFiles()`, `TurnChangesState.Refresh()`.
- Types & enums: `diffviewer.FileChangeKind` (`diffviewer.FileModified`, `diffviewer.FileAdded`, `diffviewer.FileDeleted`, `diffviewer.FileRenamed`), `diffviewer.DiffStatsOptions`, `diffviewer.StatsStatus` (`diffviewer.StatsUnknown`, `diffviewer.StatsComplete`, `diffviewer.StatsPartial`, `diffviewer.StatsPending`, `diffviewer.StatsBinary`, `diffviewer.StatsUncountable`).
- Forms: `TurnChanges-01` (read-only turn changes card with inline read-only diff preview, `VisibleLimit` folding, and round metrics footer).

## State, Identity & Host Ownership

- Retain one `*diffviewer.TurnChangesState` per turn and window (zero value starts collapsed as a single-line summary bar; passing `nil` renders all rows open with no collapse or overflow toggles); chain `.Key(...)` on the returned `ui.Element` in lists.
- Caller owns `[]diffviewer.FileChange` (or `FilesFunc`, including optional retained `*editor.DiffState` buffers) and `TurnChangesState`; give each `FileChange` a stable unique `ID` (or `Path` when `ID` is empty) so rows retain identity across reordering and updates. Call `TurnChangesState.Refresh()` after direct `Expanded` / `ShowAll` edits (file disclosure methods publish automatically), or use `OnStateChange` to accept state proposals explicitly.
- No public `Close()` method exists on `diffviewer.TurnChangesState`; inline preview states clean up automatically on collapse or unmount.
- The host owns opening external diff views (`OnOpenDiff`, `OnOpenFile`, `OnOpenAll`) and computing line statistics.

## Key Contracts & Pitfalls

- When `TurnChangesOptions.Total` (or `TotalFunc`) is `nil`, aggregate counts sum `StatsComplete` and `StatsPartial` entries with uint64 saturation and mark the combined header `StatsPartial` whenever any file is partial, pending, uncountable, unknown, or overflows.
- Setting `VisibleLimit > 0` (with non-nil `state`) folds extra files behind an inline show-more/show-less toggle while preserving caller slice order.
- Clicking a file row toggles its inline read-only preview when `FileChange.Diff` or `TurnChangesOptions.RenderPreview` (`func(FileChange)`) is present (mirroring `FileChange.Diff` buffers into an isolated read-only state without mutating the caller's `DiffState`; advance `RevisionFunc` when a `FileChange.Diff` buffer pointer or presentation changes); otherwise it invokes `OnOpenDiff` (or `OnOpenFile` if `OnOpenDiff` is nil).
- `Escape` inside an open inline preview closes that preview and restores focus to its row; a subsequent `Escape` inside the list collapses the card and focuses the card header.

## Related & Next Hop

- Full code diff viewer and hunk actions: [diff-viewer.md](diff-viewer.md)
- AI conversation and round metrics: [working.md](working.md), [patterns-code-and-ai.md](../patterns-code-and-ai.md)

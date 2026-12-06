---
packages: ["ui/threadpanel"]
---

# Session Panels (`ui/threadpanel`)

Desktop session inspector suite (`ThreadInfo-01..04`) providing four caller-owned panels: session `Overview`, `GitPanel`, revision-bound `ChangesPanel`, and multi-version `ArtifactsPanel`.

## Use / Do Not Use

- Use `ui/threadpanel` when building desktop inspector sidebars or wide master-detail panels for session context, Git sync and commits, staged/unstaged file diffs, or versioned deliverables.
- Use `ui/taskcard` for single conversation dispatch cards, or `ui/diffviewer.TurnChanges` for inline per-turn change summaries inside a chat stream.
- Do not expect `ui/threadpanel` to run Git commands, read files, or persist review markers; every panel renders immutable snapshots and reports intents via callbacks.
- Do not retain `*ui.Context` or `ui.Element` values in callbacks or share one state struct across windows.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/threadpanel`.
- `threadpanel.Overview(c, state, data, o)` (`ThreadInfo-01`): `OverviewState` (`EnsureInitialized`, `RevealCollaborator`, `OpenArtifactDetails`, `ArtifactDetailsOpen`, `OverviewAutoLimits`, `UserToggledSection`), `OverviewData`, `OverviewOptions` (`FitViewport`, `OnOpenCollaboration`, `OnOpenGit`, `OnOpenChanges`, `OnOpenArtifacts`, `OnOpenArtifact`, `OnOpenSession`).
- `threadpanel.GitPanel(c, state, data, o)` (`ThreadInfo-02`): `GitState`, `GitData` (`GitSyncState`, `GitPrimaryAction`, `GitMenuAction`, `GitCommit`, `GitCommitFile`, `GitBranchOption`), `GitOptions`.
- `threadpanel.ChangesPanel(c, state, data, o)` (`ThreadInfo-03`): `ChangesState` (`IsViewed`, `SetViewed`, `ReviewedCount`), `ChangesData` (`ChangeScope`, `ChangeFile`, `ChangeReviewNote`), `ChangesOptions`.
- `threadpanel.ArtifactsPanel(c, state, data, o)` (`ThreadInfo-04`): `ArtifactsState` (`ActiveRevision`), `ArtifactsData` (`Artifact`, `ArtifactKind`, `ArtifactRevision`), `ArtifactsOptions`.
- Layout threshold: `threadpanel.WideSplitThreshold` (`520` DIP) switches narrow drill-down to side-by-side master-detail (`ChangesPanel` auto-switches `DiffViewer` to split at `>= 760` DIP).

## State, Identity & Host Ownership

- Key each mounted panel with `c.Key(...)`. Zero values of `OverviewState`, `GitState`, `ChangesState`, and `ArtifactsState` are ready to use; keep one per mounted panel and window.
- No public `Close()` method exists on any `ui/threadpanel` state type; nested states clean up automatically on unmount.
- Callers own clocks (`Now`), Git/file/artifact snapshots, staging mutations, and persisting `ChangesState.ViewedRevisions` or `ArtifactsState.SelectedVersions`.

## Key Contracts & Pitfalls

- `OverviewOptions.FitViewport: true` adapts `Commits`, `Files changed`, and `Artifacts` symmetrically to fit one screen until the user toggles or expands a section; wiring `OnOpen*` replaces inline search triggers with `↗` drill-down actions while preserving trailing column alignment.
- `GitPanel` deduplicates `MenuActions` whose non-empty `ID` matches `GitPrimaryAction.ID` and renders `GitPrimaryAction.DisabledReason` inline when disabled.
- `ChangesState.IsViewed` binds to `ChangeFile.Revision` (using `"*"` when empty), so updating a file's revision automatically clears stale viewed marks.
- `ArtifactsPanel` deduplicates items by `Artifact.ID`, treats the last revision as latest, caps inline Markdown/code previews at 32 KiB UTF-8, and surfaces an older-version banner with a one-click `Latest` jump.

## Related & Next Hop

- Underlying diff viewer and file tree controls: [diff-viewer.md](diff-viewer.md), [file-tree.md](file-tree.md)
- Expandable sections and information lists: [expandable-card.md](expandable-card.md), [list.md](list.md)
- Desktop workbench shell layout: [split.md](split.md)

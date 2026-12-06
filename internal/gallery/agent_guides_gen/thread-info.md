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
- `threadpanel.GitPanel(c, state, data, o)` (`ThreadInfo-02`): `GitState` (`PickFilesOpen`), `GitData` (`GitSyncState`, `GitPrimaryAction`, `GitMenuAction`, `GitFileSelection`, `GitCommit`, `GitCommitFile`, `GitBranchOption`, `SecondaryAction`, `ExternalPartialStaging`, `GeneratingCommitMessage`), `GitOptions` (`OnSelectBase`, `OnPrimaryAction`, `OnSecondaryAction`, `OnGenerateCommitMessage`, `OnToggleCommitFile`, `OnMenuAction`, `OnOpenChanges`, `OnSelectCommit`, `OnOpenCommitFile`, `OnOpenCommitDiff`).
- `threadpanel.ChangesPanel(c, state, data, o)` (`ThreadInfo-03`): `ChangesState` (`IsViewed`, `SetViewed`, `ReviewedCount`, `IsExpanded`, `SetExpanded`, `ExpandAll`, `CollapseAll`), `ChangesData` (`ChangeScope`, `ChangeFile`, `ChangeFileKind`, `ChangeSelectionRef`, `ChangeReviewNote`), `ChangesOptions` (`OnToggleExpand`, `OnScopeChange`, `OnSelectFile`, `OnViewedChange`, `OnStageFile`, `OnUnstageFile`, `OnRevertFile`, `OnOpenInWorkspace`, `OnOpenExternal`, `OnAttachToChat`, `OnAddNote`, `OnSendNoteNow`, `OnDeleteNote`, `OnSendNotes`).
- `threadpanel.ArtifactsPanel(c, state, data, o)` (`ThreadInfo-04`): `ArtifactsState` (`ActiveRevision`), `ArtifactsData` (`Artifact`, `ArtifactKind`, `ArtifactRevision`), `ArtifactsOptions`.
- Layout thresholds: `threadpanel.WideSplitThreshold` (`520` DIP) switches `GitPanel` and `ArtifactsPanel` from drill-down to side-by-side master-detail. `ChangesPanel` renders a continuous multi-file diff stream with sticky headers, docks its right-side file index at `>= 620` DIP (overlay drawer below `620` DIP), and auto-switches `DiffViewer` to split at `>= 760` DIP.

## State, Identity & Host Ownership

- Key each mounted panel with `c.Key(...)`. Zero values of `OverviewState`, `GitState`, `ChangesState`, and `ArtifactsState` are ready to use; keep one per mounted panel and window.
- No public `Close()` method exists on any `ui/threadpanel` state type; nested states clean up automatically on unmount.
- Callers own clocks (`Now`), Git/file/artifact snapshots, staging mutations, destructive confirmation dialogs (for example `surface.AlertDialog` in `OnRevertFile`), and persisting `ChangesState.ViewedRevisions` or `ArtifactsState.SelectedVersions`.

## Key Contracts & Pitfalls

- `OverviewOptions.FitViewport: true` adapts `Commits`, `Files changed`, and `Artifacts` symmetrically to fit one screen until the user toggles or expands a section; wiring `OnOpen*` replaces inline search triggers with `↗` drill-down actions while preserving trailing column alignment.
- `GitPanel` pairs a compact 2-line branch/sync header with a stage-aware action zone: optional `OnGenerateCommitMessage` trigger, default-collapsed `CommitFiles` picker (auto-expanded with a note when `ExternalPartialStaging` is true), optional `SecondaryAction`, and a `menu.ActionMenu` overflow (`Command`, `Reason`, `HoldDuration`, `Section`, `Icon`) deduplicating items whose `ID` matches `GitPrimaryAction.ID`. Supplying `GitCommitFile.OldText`/`NewText` enables inline frameless diff quick-preview in commit detail alongside `OnOpenCommitDiff`.
- `ChangesPanel` binds `ChangesState.IsViewed` to `ChangeFile.Revision` (`"*"` when empty), separates generated/lock noise files and collapses large diffs by default, and offers dual-track zero-footprint annotations (1-click line/file `OnAttachToChat` plus inline gutter notes via `OnAddNote`/`OnSendNoteNow`/`OnSendNotes`).
- `ArtifactsPanel` deduplicates items by `Artifact.ID`, treats the last revision as latest, caps inline Markdown/code previews at 32 KiB UTF-8, and surfaces an older-version banner with a one-click `Latest` jump.

## Related & Next Hop

- Underlying diff viewer and file tree controls: [diff-viewer.md](diff-viewer.md), [file-tree.md](file-tree.md)
- Expandable sections and information lists: [expandable-card.md](expandable-card.md), [list.md](list.md)
- Desktop workbench shell layout: [split.md](split.md)

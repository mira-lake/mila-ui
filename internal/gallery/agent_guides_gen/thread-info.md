---
packages: ["ui/threadpanel"]
---

# Session Panels (`ui/threadpanel`)

Desktop inspector suite (`ThreadInfo-01..06`) providing six caller-owned panels: `Overview`, `GitPanel`, `ChangesPanel`, `ArtifactsPanel`, `FilesPanel`, and `CollaborationPanel`.

## Use / Do Not Use

- Use `ui/threadpanel` for desktop inspector sidebars or master-detail panels covering session context, Git sync/commits, diffs, deliverables, file editing, or session lineage trees.
- Use `ui/taskcard` for single dispatch cards, or `ui/diffviewer.TurnChanges` for inline per-turn change summaries.
- Do not expect `ui/threadpanel` to run Git commands, read files, or persist markers; every panel renders immutable snapshots and emits intent callbacks.
- Do not retain `*ui.Context` or `ui.Element` in callbacks or share one state struct across windows.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/threadpanel`.
- `threadpanel.Overview(c, state, data, o)` (`ThreadInfo-01`): `OverviewState` (`EnsureInitialized`, `RevealCollaborator`, `OpenArtifactDetails`, `ArtifactDetailsOpen`, `OverviewAutoLimits`, `UserToggledSection`), `OverviewData`, `OverviewOptions` (`FitViewport`, `OnOpenCollaboration`, `OnOpenGit`, `OnOpenChanges`, `OnOpenArtifacts`, `OnOpenArtifact`, `OnOpenSession`).
- `threadpanel.GitPanel(c, state, data, o)` (`ThreadInfo-02`): `GitState` (`PickFilesOpen`), `GitData` (`GitSyncState`, `GitPrimaryAction`, `GitMenuAction`, `GitFileSelection`, `GitCommit`, `GitCommitFile`, `GitBranchOption`), `GitOptions` (`OnSelectBase`, `OnPrimaryAction`, `OnSecondaryAction`, `OnGenerateCommitMessage`, `OnToggleCommitFile`, `OnMenuAction`, `OnOpenChanges`, `OnSelectCommit`, `OnOpenCommitFile`, `OnOpenCommitDiff`).
- `threadpanel.ChangesPanel(c, state, data, o)` (`ThreadInfo-03`): `ChangesState` (`IsViewed`, `SetViewed`, `ReviewedCount`, `IsExpanded`, `SetExpanded`, `ExpandAll`, `CollapseAll`), `ChangesData` (`ChangeScope`, `ChangeFile`, `ChangeFileKind`, `ChangeSelectionRef`, `ChangeReviewNote`), `ChangesOptions` (`OnToggleExpand`, `OnScopeChange`, `OnSelectFile`, `OnViewedChange`, `OnStageFile`, `OnUnstageFile`, `OnRevertFile`, `OnOpenInWorkspace`, `OnOpenFileInTab`, `OnOpenExternal`, `OnAttachToChat`, `OnAddNote`, `OnSendNoteNow`, `OnDeleteNote`, `OnSendNotes`).
- `threadpanel.ArtifactsPanel(c, state, data, o)` (`ThreadInfo-04`): `ArtifactsState` (`ActiveRevision`), `ArtifactsData` (`Artifact`, `ArtifactKind`, `ArtifactRevision`), `ArtifactsOptions`.
- `threadpanel.FilesPanel(c, state, data, o)` (`ThreadInfo-05`): `FilesState` (`Close`), `FilesData`, `FileDocument`, `FilesOptions` (`OnSelectFile`, `OnOpenInTab`, `OnChange`, `OnSave`, `OnReadDir`, `OnRefresh`, `OnTreeAction`), `threadpanel.ResolveFileKind`, `FileKind` (`FileKindAuto`, `FileKindMarkdown`, `FileKindCode`, `FileKindImage`, `FileKindHTML`, `FileKindBinary`).
- `threadpanel.CollaborationPanel(c, state, data, o)` (`ThreadInfo-06`): `CollaborationState` (`Close`), `CollaborationData`, `CollabMember`, `CollaborationOptions` (`Actions`, `OnOpen`, `OnOpenInTab`, `OnToggleSubscription`, `OnStop`), `CollabRelation` (`CollabRelationParent`, `CollabRelationCurrent`, `CollabRelationSibling`, `CollabRelationChildSession`, `CollabRelationSubagent`), `CollabSubscription` (`CollabSubscriptionSubscribed`, `CollabSubscriptionUnwatched`), `CollabOrigin` (`CollabOriginFresh`, `CollabOriginFork`, `CollabOriginCrossModelFork`), `CollabFilter` (`CollabFilterActive`, `CollabFilterAll`).
- Thresholds: `threadpanel.WideSplitThreshold` (`520` DIP) splits `GitPanel`, `ArtifactsPanel`, and `FilesPanel` (docked 220-DIP right tree vs overlay drawer); `ChangesPanel` docks its index at `>= 620` DIP and switches `DiffViewer` to split at `>= 760` DIP.

## State, Identity & Host Ownership

- Key each panel with `c.Key(...)`. Zero values of all six state structs are ready to use; keep one per mounted panel and window.
- Call `threadpanel.FilesState.Close()` (cancels `Tree` reads, closes `Markdown`/`ImageViewer` overlays, resets narrow drawer) and `threadpanel.CollaborationState.Close()` (resets transient search and hover order-hold) when discarding early; both panels also bind unmount cleanup. The other four state types expose no public `Close()`.
- Callers own clocks (`Now`), snapshots, staging/stop mutations, destructive dialogs, and persisting `ViewedRevisions`, `SelectedVersions`, or saved file revisions.

## Key Contracts & Pitfalls

- `OverviewOptions.FitViewport: true` balances section quotas until toggled; wiring `OnOpen*` aligns `↗` drill-down actions on the right rail.
- `GitPanel` deduplicates `menu.ActionMenu` entries matching `GitPrimaryAction.ID` and renders inline frameless commit diff previews when `OldText`/`NewText` are set.
- `ChangesPanel` binds `IsViewed` to `ChangeFile.Revision` (`"*"` when empty), supports `OnOpenFileInTab` (precedes `OnOpenInWorkspace` for sticky-header `↗`), and separates noise files.
- `ArtifactsPanel` deduplicates by `Artifact.ID`, caps inline previews at 32 KiB UTF-8, and surfaces an older-version banner with `Latest`.
- `FilesPanel` reloads `Markdown`/`Code` buffers only when `(Path, Revision)` changes, never mutates `FilesData.Tree` under `FilterChangedOnly`, and omits duplicate preview toggles on Markdown.
- `CollaborationPanel` renders three active sections (`Context`, `Child Sessions`, `Subagents`; empty sections omitted), caps depth at 3 layers (`(+N)` pill + bubbled status), keeps binary `CollabSubscription` orthogonal to `CollabOrigin`, freezes order while hovered, folds settled rows under `CollabFilterAll`, aligns runtime and active-row elapsed columns, and gates `OnStop` behind a continuous hold strictly on active subscribed dispatched rows with `CanStop: true`.

## Related & Next Hop

- Embedded controls: [markdown-editor.md](markdown-editor.md), [code-editor.md](code-editor.md), [diff-viewer.md](diff-viewer.md), [file-tree.md](file-tree.md), [image-viewer.md](image-viewer.md)
- Shell layout: [split.md](split.md)

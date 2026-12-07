---
packages: ["ui/threadpanel"]
extended: true
---

# Session Panels (`ui/threadpanel`)

Desktop inspector suite (`ThreadInfo-01..06`): `Overview`, `GitPanel`, `ChangesPanel`, `ArtifactsPanel`, `FilesPanel`, `CollaborationPanel`.

## Use / Do Not Use

- Use for inspector sidebars covering session context, Git sync/commits, diffs, deliverables, file editing, or session lineage.
- Use `ui/taskcard` for single dispatch cards, or `ui/diffviewer.TurnChanges` for inline per-turn summaries.
- No Git/file I/O or persistence; supply immutable snapshots and handle intent callbacks.
- Never retain `*ui.Context` or `ui.Element` in callbacks or share state across windows.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/threadpanel`.
- `threadpanel.Overview(c, state, data, o)` (`ThreadInfo-01`): `OverviewState` (`EnsureInitialized`, `RevealCollaborator`, `OpenArtifactDetails`, `ArtifactDetailsOpen`, `OverviewAutoLimits`, `UserToggledSection`), `OverviewData`, `OverviewOptions` (`FitViewport`, `OnOpenCollaboration`, `OnOpenGit`, `OnOpenChanges`, `OnOpenArtifacts`, `OnOpenArtifact`, `OnOpenSession`).
- `threadpanel.GitPanel(c, state, data, o)` (`ThreadInfo-02`): `GitState` (`PickFilesOpen`, `GitAutoCommitLimit`), `GitData` (`GitSyncState`, `GitPrimaryAction`, `GitMenuAction`, `GitFileSelection`, `GitCommit`, `GitCommitFile`, `GitBranchOption`), `GitOptions` (`FitViewport`, `OnSelectBase`, `OnPrimaryAction`, `OnSecondaryAction`, `OnGenerateCommitMessage`, `OnToggleCommitFile`, `OnMenuAction`, `OnOpenChanges`, `OnSelectCommit`, `OnOpenCommitFile`, `OnOpenCommitDiff`).
- `threadpanel.ChangesPanel(c, state, data, o)` (`ThreadInfo-03`): `ChangesState` (`IndexWidth`, `IndexPosition`, `IndexDockedClosed`, `SplitModeOverride`, `IsViewed`, `SetViewed`, `ReviewedCount`, `IsExpanded`, `SetExpanded`, `ExpandAll`, `CollapseAll`), `ChangesData` (`RootPath`, `ChangeScope`, `ChangeFile`, `ChangeFileKind`, `ChangeSelectionRef`, `ChangeReviewNote`), `ChangesOptions` (`OnToggleExpand`, `OnScopeChange`, `OnSelectFile`, `OnViewedChange`, `OnStageFile`, `OnUnstageFile`, `OnRevertFile`, `OnOpenInWorkspace`, `OnOpenFileInTab`, `OnOpenExternal`, `OnAttachToChat`, `OnAddNote`, `OnSendNoteNow`, `OnDeleteNote`, `OnSendNotes`).
- `threadpanel.ArtifactsPanel(c, state, data, o)` (`ThreadInfo-04`): `ArtifactsState` (`ActiveRevision`), `ArtifactsData` (`Artifact`, `ArtifactKind`, `ArtifactRevision`), `ArtifactsOptions`.
- `threadpanel.FilesPanel(c, state, data, o)` (`ThreadInfo-05`): `FilesState` (`TreeWidth`, `TreePosition`, `PreviewTab`, `PreviewPath`, `AutoSave`, `EditorPrefs`, `Close`), `FilesTreePosition` (`FilesTreeRight`, `FilesTreeLeft`), `FilesEditorPrefs`, `FilesData` (`OpenFiles`, `RootPath`), `FileDocument`, `FilesOptions` (`RevealHighlight`, `RevealSeq`, `OnSelectFile`, `OnCloseFile`, `OnCloseFiles`, `OnCopyPath`, `OnOpenInTab`, `OnChange`, `OnSave`, `OnReadDir`, `OnRefresh`, `OnTreeAction`), `threadpanel.ResolveFileKind`, `FileKind` (`FileKindAuto`, `FileKindMarkdown`, `FileKindCode`, `FileKindImage`, `FileKindHTML`, `FileKindBinary`).
- `threadpanel.CollaborationPanel(c, state, data, o)` (`ThreadInfo-06`): `CollaborationState` (`HideSubscriptionBadges`, `SectionExpanded`, `CollaborationAutoLimits`, `Close`), `CollaborationData`, `CollabMember` (`ProviderIcon`), `CollaborationOptions` (`FitViewport`, `Actions`, `OnOpen`, `OnOpenInTab`, `OnToggleSubscription`, `OnStop`), `CollabRelation` (`CollabRelationParent`, `CollabRelationCurrent`, `CollabRelationSibling`, `CollabRelationChildSession`, `CollabRelationSubagent`), `CollabSubscription` (`CollabSubscriptionSubscribed`, `CollabSubscriptionUnwatched`), `CollabOrigin` (`CollabOriginFresh`, `CollabOriginFork`, `CollabOriginCrossModelFork`), `CollabFilter` (`CollabFilterActive`, `CollabFilterAll`).
- `threadpanel.PanelHeader(c, activeID, tabs, o)` (`PanelTab`, `PanelHeaderOptions`): 36-DIP inspector header bar using `button.ExpandingIconButton` (selected tab stays smoothly expanded, unselected tabs expand on hover/focus) with optional `OnCollapse`.
- `threadpanel.FileView(c, state, doc, o)` (`FileViewState` + `Close`, `FileViewOptions`), `threadpanel.DiffView(c, state, file, o)` (`DiffViewState`, `DiffViewOptions`), `threadpanel.ArtifactView(c, state, artifact, o)` (`ArtifactViewState`, `ArtifactViewOptions`): standalone workspace-tab document/diff/artifact views sharing `FileDocument`/`ChangeFile`/`Artifact` and editor preferences with `FilesPanel`.
- Thresholds: `threadpanel.WideSplitThreshold` (`520` DIP) splits `GitPanel`, `ArtifactsPanel`, `FilesPanel`; `ChangesPanel` docks at `>= 620` DIP; manual `Split` needs `>= 520` DIP; `DiffView` splits at `>= 720` DIP.

## State, Identity & Host Ownership

- Key with `c.Key(...)`. Zero values work; retain one per mounted panel and window.
- Call `threadpanel.FilesState.Close()`, `threadpanel.FileViewState.Close()`, and `threadpanel.CollaborationState.Close()` when discarding early. Other states have no `Close()`.
- Hosts own clocks (`Now`), snapshots, mutations, destructive dialogs, and persistence.

## Key Contracts & Pitfalls

- `OverviewOptions.FitViewport` balances quotas until toggled; `OnOpen*` aligns `↗` right.
- `GitPanel` deduplicates `menu.ActionMenu` entries matching `GitPrimaryAction.ID`, previews inline diffs, and supports `GitOptions.FitViewport` commit folding.
- `ChangesPanel` starts collapsed, defaults to Unified (`SplitModeOverride: 2` splits), docks a draggable index (`[180, min(360, w-220)]`, dbl-click `220`), binds `IsViewed` to `Revision` (`"*"` if empty), uses `↖`, and offers `Copy >` via `RootPath`.
- `ArtifactsPanel` deduplicates by `Artifact.ID`, caps previews at 32 KiB UTF-8, shows `Latest` on older versions.
- `FilesPanel` reloads on `(Path, Revision)`, renders a 2-row 34-DIP header (Row 1 tabs, `⌄` overflow, `PreviewTab` off, visible-only collapse; Row 2 hidden when empty/narrow-tree with `↖`, full path + `Copy >`, `{}` YAML `HoverCard`, editor controls), preserves wide tree pref, auto-opens tree/search when empty, binds `Cmd/Ctrl+P/W`, `Shift+Y`, `Alt+C`, `Shift+Alt+C`, flushes `AutoSave`, syncs `FilesEditorPrefs`.
- `CollaborationPanel` uses session-list rows (`ProviderIcon`/fallback, inline `Parent` pill, 28-DIP status dot, `↖` tab open), `FitViewport` balanced folding, `Active`/`All` counts, bell toggle (`HideSubscriptionBadges`), `Sibling`/`ChildSession` watch toggles, `Collapse` transitions, depth-3 cap, hover freeze, `CollabFilterAll` `Completed`, and hold `OnStop`.

## Related & Next Hop

- [markdown-editor.md](markdown-editor.md), [code-editor.md](code-editor.md), [diff-viewer.md](diff-viewer.md), [file-tree.md](file-tree.md), [image-viewer.md](image-viewer.md), [split.md](split.md)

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
- `threadpanel.ChangesPanel(c, state, data, o)` (`ThreadInfo-03`): `ChangesState` (`IsViewed`, `SetViewed`, `ReviewedCount`, `IsExpanded`, `SetExpanded`, `ExpandAll`, `CollapseAll`), `ChangesPrefs` (`ListMode`, `HideTests`, `DisableNoiseGrouping`, `IgnoreWhitespace`, `WrapLines`, `SplitMode`, `IndexClosed`, `IndexWidth`, `IndexPosition`, `SeparateNoiseFiles`, `EffectiveSplitMode`, `EffectiveIndexPosition`, `Clone`), `DiffSplitPreference` (`DiffSplitUnified`, `DiffSplitSideBySide`), `ChangesData` (`RootPath`, `ChangeScope`, `ChangeFile`, `ChangeFileKind`, `ChangeSelectionRef`, `ChangeReviewNote`), `ChangesOptions` (`Prefs`, `OnPrefsChange`, `OnToggleExpand`, `OnScopeChange`, `OnSelectFile`, `OnViewedChange`, `OnStageFile`, `OnUnstageFile`, `OnRevertFile`, `OnOpenInWorkspace`, `OnOpenFileInTab`, `OnOpenExternal`, `OnAttachToChat`, `OnAddNote`, `OnSendNoteNow`, `OnDeleteNote`, `OnSendNotes`).
- `threadpanel.ArtifactsPanel(c, state, data, o)` (`ThreadInfo-04`): `ArtifactsState` (`ActiveRevision`), `ArtifactsData` (`Artifact`, `ArtifactKind`, `ArtifactRevision`), `ArtifactsOptions`.
- `threadpanel.FilesPanel(c, state, data, o)` (`ThreadInfo-05`): `FilesState` (`PreviewTab`, `PreviewPath`, `Close`), `FilesPrefs` (`TreeClosed`, `TreeWidth`, `TreePosition`, `AutoSave`, `FilterChangedOnly`, `DisablePreview`, `Editor`, `EffectiveTreePosition`, `TreeOpen`, `PreviewMode`, `Clone`), `FilesTreePosition` (`FilesTreeRight`, `FilesTreeLeft`), `FilesEditorPrefs` (`DisableSoftWrap`, `HideLineNumbers`, `HideIndentGuides`, `ShowWhitespace`, `TabSize`, `SoftWrap`, `LineNumbers`, `IndentGuides`, `SetSoftWrap`, `SetLineNumbers`, `SetIndentGuides`), `FilesData` (`OpenFiles`, `RootPath`), `FileDocument`, `FilesOptions` (`Prefs`, `OnPrefsChange`, `RevealHighlight`, `RevealSeq`, `OnSelectFile`, `OnCloseFile`, `OnCloseFiles`, `OnCopyPath`, `OnOpenInTab`, `OnChange`, `OnSave`, `OnReadDir`, `OnRefresh`, `OnTreeAction`), `threadpanel.ResolveFileKind`, `FileKind` (`FileKindAuto`, `FileKindMarkdown`, `FileKindCode`, `FileKindImage`, `FileKindHTML`, `FileKindBinary`).
- `threadpanel.CollaborationPanel(c, state, data, o)` (`ThreadInfo-06`): `CollaborationState` (`SectionExpanded`, `CollaborationAutoLimits`, `Close`), `CollaborationPrefs` (`Filter`, `ShowRuntimeTags`, `EffectiveFilter`, `Clone`), `CollaborationData`, `CollabMember` (`ProviderIcon`, `DeliveryMode`, `FinishedAt`, `Duration`), `CollaborationOptions` (`Prefs`, `OnPrefsChange`, `FitViewport`, `Actions`, `OnOpen`, `OnOpenInTab`, `OnToggleSubscription`, `OnStop`), `CollabRelation` (`CollabRelationParent`, `CollabRelationCurrent`, `CollabRelationSibling`, `CollabRelationChildSession`, `CollabRelationSubagent`), `CollabSubscription` (`CollabSubscriptionSubscribed`, `CollabSubscriptionUnwatched`), `CollabDeliveryMode` (`CollabDeliveryQueued`, `CollabDeliveryImmediate`), `CollabOrigin` (`CollabOriginFresh`, `CollabOriginFork`, `CollabOriginCrossModelFork`), `CollabFilter` (`CollabFilterActive`, `CollabFilterAll`).
- `threadpanel.PanelHeader(c, activeID, tabs, o)` (`PanelTab`, `PanelHeaderOptions`): 36-DIP inspector header bar using `button.ExpandingIconButton` (selected tab stays smoothly expanded, unselected tabs expand on hover/focus) with optional `OnCollapse`.
- `threadpanel.SessionCanvas(c, state, o)` (`SessionCanvasState` + `DismissTransient`, `SessionCanvasOptions`): mechanism-agnostic session canvas with full-width far-right scrollbar (`FullBleed` for custom/terminal viewports), synchronized centered `Body`/`BottomDock`, auto-hiding top-left `LeftRail`, and true-floating dual-mode `threadpanel.CompanionPane(c, state, o)` (`CompanionState` + `DismissTransient`, `CompanionPrefs` with `UserClosed`/`GlobalDisabled`/`Order`/`Hidden`/`IsUserOpen`/`SetUserOpen`/`IsVisible`/`SetVisible`/`Normalize`/`Clone`, `CompanionCard`, `CompanionOptions` with `Prefs`/`OnPrefsChange`, `CompanionLabels`) plus `threadpanel.EnvironmentCard` and `threadpanel.CompanionCollabCard` (`CompanionCollabCardOptions` with `ShowRuntimeTags`, `HoverScope`; `WorkerItem` with `Completed`, `Relation`, `Subscription`, `DeliveryMode`, `Origin`, `Worktree`, `Summary`, `TotalDuration`, `UpdatedText`).
- `threadpanel.FileView(c, state, doc, o)` (`FileViewState` + `Close`, `FileViewOptions` with `Prefs`/`OnPrefsChange`), `threadpanel.DiffView(c, state, file, o)` (`DiffViewState`, `DiffViewOptions`), `threadpanel.ArtifactView(c, state, artifact, o)` (`ArtifactViewState`, `ArtifactViewOptions`): standalone workspace-tab document/diff/artifact views sharing `FileDocument`/`ChangeFile`/`Artifact` and `FilesPrefs` with `FilesPanel`.
- Thresholds: `threadpanel.WideSplitThreshold` (`520` DIP) splits `GitPanel`, `ArtifactsPanel`, `FilesPanel`; `ChangesPanel` docks at `>= 620` DIP; manual `Split` needs `>= 520` DIP; `DiffView` splits at `>= 720` DIP.

## State, Identity & Host Ownership

- Key with `c.Key(...)`. Zero values work; retain one per mounted panel and window.
- Call `threadpanel.FilesState.Close()`, `threadpanel.FileViewState.Close()`, and `threadpanel.CollaborationState.Close()` when discarding early. Other states have no `Close()`.
- Hosts own clocks (`Now`), snapshots, mutations, destructive dialogs, and persistence. `CompanionPrefs`, `FilesPrefs`, `ChangesPrefs`, and `CollaborationPrefs` are pure-value JSON-ready structs whose zero values represent factory defaults and marshal to `"{}"` (with string-backed enums `FilesTreePosition`, `DiffSplitPreference`, and `CollabFilter`). Pass `Prefs` + `OnPrefsChange` to persist; `FilesPanel` and `ChangesPanel` splitters commit `OnPrefsChange` once on pointer release, double-click reset, or keyboard arrow step (never mid-drag).

## Key Contracts & Pitfalls

- `OverviewOptions.FitViewport` balances quotas until toggled; `OnOpen*` aligns `↗` right.
- `GitPanel` deduplicates `menu.ActionMenu` entries matching `GitPrimaryAction.ID`, previews inline diffs, and supports `GitOptions.FitViewport` commit folding.
- `ChangesPanel` starts collapsed, defaults to Unified (`ChangesPrefs{SplitMode: DiffSplitSideBySide}` splits), docks a draggable index (`[180, min(360, w-220)]`, dbl-click `220`), binds `IsViewed` to `Revision` (`"*"` if empty), uses `↖`, and offers `Copy >` via `RootPath`.
- `ArtifactsPanel` deduplicates by `Artifact.ID`, caps previews at 32 KiB UTF-8, shows `Latest` on older versions.
- `FilesPanel` reloads on `(Path, Revision)`, renders a 2-row 34-DIP header (Row 1 tabs, `⌄` overflow, `PreviewTab` off, visible-only collapse; Row 2 hidden when empty/narrow-tree with `↖`, full path + `Copy >`, `{}` YAML `HoverCard`, editor controls), preserves wide `FilesPrefs.TreeClosed`, auto-opens tree/search when empty, binds `Cmd/Ctrl+P/W`, `Shift+Y`, `Alt+C`, `Shift+Alt+C`, flushes `FilesPrefs.AutoSave`, and syncs `FilesPrefs.Editor` (`FilesEditorPrefs`).
- `CollaborationPanel` keeps main rows slim (brand icon with zero unread state, title, `Parent`/worktree/`(+N)` badges, running-only elapsed time, quiet `icons.CircleCheck` for settled rows or 28-DIP status dot, `↖` tab open), moves role, subscription + `CollabDeliveryMode`, origin, runtime, worktree, total duration, relative time, and summary into a slow left-opening `hovercard.HoverCard` (`hovercard.StartStart`, dismissed by `CollaborationState.Close()`), toggles inline non-subagent runtime tags (`CollaborationPrefs.ShowRuntimeTags`, default off; subagents are always subscribed and never labeled `Exec`), restricts `OnToggleSubscription` to active `Sibling`/`ChildSession`, caps depth at 3, freezes order on hover, supports `FitViewport` balanced folding, `CollabFilterAll` `Completed`, and hold `OnStop`. `CompanionCollabCard` matches the same slim row, zero-unread, quiet `CircleCheck`, optional `ShowRuntimeTags`, and slow `StartStart` `HoverCard` grammar.

## Related & Next Hop

- [markdown-editor.md](markdown-editor.md), [code-editor.md](code-editor.md), [diff-viewer.md](diff-viewer.md), [file-tree.md](file-tree.md), [image-viewer.md](image-viewer.md), [split.md](split.md)

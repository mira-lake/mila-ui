---
packages: ["x/threadpanel"]
---

# Session Panels (`x/threadpanel`)

Experimental desktop session inspector panels (`ThreadInfo-01`, `ThreadInfo-02`, `ThreadInfo-04`, `ThreadInfo-06`), shared inspector header/feedback chrome, and standalone artifact viewer.

## Use / Do Not Use

- Use `x/threadpanel` to inspect session overview, Git status/history, artifacts, and three-layer session collaboration trees.
- Use `x/filepanel` ([file-panel.md](file-panel.md)) for workspace file browsing/editing (`ThreadInfo-05`), `x/changespanel` ([changes-panel.md](changes-panel.md)) for diff streams (`ThreadInfo-03`), and `x/sessioncanvas` ([session-canvas.md](session-canvas.md)) for reading/launch canvases and companion panes.
- Use `x/taskcard` for single dispatch cards, or `x/turnchanges.Card` for inline per-turn summaries.
- Hosts own snapshots, intents, Git, I/O, and persistence; never retain `*ui.Context` or `ui.Element` in callbacks or share state across windows.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/x/threadpanel` (experimental `x/*` package; pair with `x/session` for status tones and `session.CollabRelation`, `session.CollabSubscription`, `session.CollabDeliveryMode`, `session.CollabOrigin`).
- `threadpanel.Overview(state, data, o)` (`ThreadInfo-01`): `*ui.Signal[*OverviewData]`, `OverviewState` (`EnsureInitialized`, `RevealCollaborator`, `OpenArtifactDetails`, `ArtifactDetailsOpen`, `OverviewAutoLimits`, `UserToggledSection`, `Refresh`), `OverviewData` (`OverviewCollaborator`), `OverviewOptions` (`FitViewport`, `OnParentChange`, `OnNotifyChange`, `OnBaseChange`, `OnOpenCollaboration`, `OnOpenGit`, `OnOpenChanges`, `OnOpenArtifacts`, `OnOpenArtifact`, `OnOpenSession`).
- `threadpanel.GitPanel(state, data, o)` (`ThreadInfo-02`): `*ui.Signal[*GitData]`, `GitState` (`PickFilesOpen`, `GitAutoCommitLimit`, `GitState.Reset`, `Refresh`), `GitData` (`GitSyncState`, `GitPrimaryAction`, `GitMenuAction`, `GitFileSelection`, `GitCommit`, `GitCommitFile`, `GitBranchOption`), `GitOptions` (`Label` `prop.Text`, `FitViewport`, `ValidateCommitMessage`, `OnSelectBase`, `OnPrimaryAction`, `OnSecondaryAction`, `OnGenerateCommitMessage`, `OnToggleCommitFile`, `OnMenuAction`, `OnOpenChanges`, `OnSelectCommit`, `OnOpenCommitFile`, `OnOpenCommitDiff`).
- `threadpanel.ArtifactsPanel(state, data, o)` (`ThreadInfo-04`): `*ui.Signal[*ArtifactsData]`, `ArtifactsState` (`ActiveRevision`, `ArtifactsState.Reset`, `Refresh`), `ArtifactsData` (`Artifact`, `ArtifactKind`, `ArtifactRevision`), `ArtifactsOptions` (`Label` `prop.Text`, `OnSelect`, `OnSelectVersion`—anonymous ID conflicts report `""`, `OnOpenInWorkspace`, `OnJumpToTurn`—nil disables button); standalone `threadpanel.ArtifactView(state, artifact, o)` (`*ui.Signal[*Artifact]`, `ArtifactViewState`, `ArtifactViewOptions` with `Revision` `func() ArtifactRevision`).
- `threadpanel.CollaborationPanel(state, data, o)` (`ThreadInfo-06`): `*ui.Signal[*CollaborationData]`, `CollaborationState` (`SectionExpanded`, `CollaborationAutoLimits`, `CollaborationState.Reset`, `Refresh`), `CollaborationPrefs` (`Filter`, `ShowRuntimeTags`, `EffectiveFilter`, `Clone`), `CollaborationData`, `CollabMember` (`ProviderIcon`, `DeliveryMode`, `FinishedAt`, `Duration`, `session.CollabRelation`/`CollabSubscription`/`CollabDeliveryMode`/`CollabOrigin`), `CollaborationOptions` (`Label` `prop.Text`, `Prefs`, `OnPrefsChange`, `FitViewport`, `Actions`, `OnOpen`, `OnOpenInTab`, `OnToggleSubscription`, `OnStop`), `CollabFilter` (`CollabFilterActive`, `CollabFilterAll`).
- Shared chrome & threshold: `threadpanel.PanelHeader(activeID, tabs, o)` (`activeID` `ui.StringValue`, `tabs` `ui.ListValue` of `PanelTab`, `PanelHeaderOptions` with `CollapseLabel` `prop.Text`, `CollapseKey`, `OnCollapse`), `threadpanel.PanelFeedbackBar(message, o)` (`message` `ui.StringValue`, `PanelFeedbackBarOptions` with `DismissLabel` `prop.Text`), `threadpanel.WideSplitThreshold` (`520` DIP).

## State, Identity & Host Ownership

- Retain one zero-value state per mounted panel and window (nil panics); key siblings and publish immutable `*ui.Signal[*Data]` snapshots with static `Options`. Call `Refresh()` on the UI thread after direct edits.
- No public `Close()`. Reset transient state with `threadpanel.GitState.Reset()`, `threadpanel.ArtifactsState.Reset()`, `threadpanel.ArtifactViewState.Reset()`, or `threadpanel.CollaborationState.Reset()`.
- Hosts own `Now`, mutations, confirmations, and persistence. Zero-value `CollaborationPrefs` marshals to `{}`; bind `Prefs` and `OnPrefsChange`. Disable via `Element.Disabled`; configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.

## Key Contracts & Pitfalls

- `OverviewOptions.FitViewport` balances quotas until toggled; `Overview` separates committed changes from uncommitted files, omits totals when unavailable, clears empty-group selection, and shares collaboration status/hover UI with `CollaborationPanel`.
- `GitOptions.ValidateCommitMessage` returns empty to allow commit; `GitPanel` supports `GitOptions.FitViewport`, omits menu duplicates of `GitPrimaryAction.ID`, reuses unchanged `GitData.Commits`, and replaces `GitData.CommitFiles` on selection changes.
- `ArtifactsPanel` deduplicates by `Artifact.ID`, caps previews at 32 KiB UTF-8, and shows `Latest` on older versions; `GitPanel` and `ArtifactsPanel` split at `>= threadpanel.WideSplitThreshold`.
- `CollaborationPanel` carries zero unread marks (`session.Unread` -> `session.Idle`), caps depth at 3, freezes dispatched row order on hover, restricts `OnToggleSubscription` to active `Sibling`/`ChildSession` rows, hides runtime tags by default (`CollaborationPrefs.ShowRuntimeTags`), folds completed items under `CollabFilterAll`, and requires continuous hold for `OnStop`.

## Related & Next Hop

- Panels & canvases: [file-panel.md](file-panel.md), [changes-panel.md](changes-panel.md), [session-canvas.md](session-canvas.md), [session-status.md](session-status.md)
- Primitives: [diff-viewer.md](diff-viewer.md), [file-tree.md](file-tree.md), [hover-card.md](hover-card.md), [markdown.md](markdown.md), [code-block.md](code-block.md)

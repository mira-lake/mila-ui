---
packages: ["ui/hovercard", "x/session", "x/sidebar"]
---

# Project Navigation (`ui/hovercard`, `x/session`, `x/sidebar`)

Experimental navigation for projects, Git worktrees and sessions.

## Use / Do Not Use

- Use `sidebar.WorkspaceTree` with `*sidebar.WorkspaceState`. `WorkspaceJumpOptions` and `WorkspaceWorktreePeekOptions` control keyboard hints.
- Use `sidebar.Sidebar` with `sidebar.RowAction` / `sidebar.StyleRowAction` and `session.StatusDot` for custom trees.
- Use `sidebar.SessionHoverCard` and `sidebar.WorktreeHoverCard` with a shared `*hovercard.Scope`.
- Do not use `x/sidebar` for flat single-level lists ([list.md](list.md)) or in-page settings tabs ([settings.md](settings.md)).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/hovercard`, `github.com/mira-lake/mila-ui/x/session`, `github.com/mira-lake/mila-ui/x/sidebar`, and `github.com/mira-lake/mila-ui/ui/prop`.
- `sidebar.WorkspaceTree(state, projects, treeOpts)` takes `ui.ListValue[WorkspaceProject]` (nil omits reveal); `SelectedID`/`Label` are `prop.Text`; `DisableReorder`, `RevealHighlight`, spotlight `Enabled`/`ForceActive` are `prop.Bool`; share `Filter` with `WorkspaceSectionBar` for search Down/Enter.
- `sidebar.WorkspaceSectionBar(state, projects, o)` pairs `WorkspaceFilterState` and `WorkspacePrefs` (`AttentionCount`/`CollapsedCount` `func() int`, negative hides; `Title`/`ManageLabel` `prop.Text`; `HideSearchButton`; nil `OnNewProject`/`OnNewSession`/`OnMarkAllRead`/`OnOpenSettings` omit entries; `OnViewReset`/`OnClearFilters`/`OnSearchDismissed` follow reset/clear/Escape). Persist via `OnPrefsChange`. Pass all projects to `WorkspaceEmptyFilterOptions.Projects` (`ClearFilters` keeps visibility, `ResetView` resets it).
- `sidebar.SessionHoverCard`/`WorktreeHoverCard` (`Program`, `ProgramIcon`, `StatusSummary`, `WorktreeBranch`, `Workers`, `ActiveWorkers`, `FamilyWorkers`, `SyncSummary`, `ChangeSummary`, `Clean`, `SessionCount`, `RunningCount`, `ActiveShells`, `SuppressPreview`, `OnOpenFamily`, `OpenFamilyLabel`) and `SessionActionMenu`/`WorktreeActionMenu` (`WorktreeMenuOptions`: `BaseBranch`, `Ahead`, `Behind`, `DirtyFiles`, `UnmergedCommits`, `RunningSessions`, `HasRemote`, `HasUpstream`, `PullRequestLabel`, `ExtraActions`; `SessionMenuOptions`: `AllowedActions`, `ExtraActions`) attach to rows. Interactive overlays need `Interactive: true` and matching `Scope`.
- `sidebar.ArchivedSessionsView(state, entries, o)` defaults to archived sessions (`RestoreUndo`/`DeleteHold` `<= 0` use defaults); `ArchivedSessionsRecycleBin` shows bin items. Only `ArchivedSessionsMoveToRecycleBin` makes `OnDelete` reversible (nil omits removal).
- Set `sidebar.SessionMenuOptions.CommandMode` for four command groups with `HeaderIcon`, `QueueCommand`, F2/Alt+E bindings, and `OnAction` routing by object ID.
- Forms: `Sidebar-10`, `Session-03`, `Sidebar-11`, `WorkspaceTree-01..02`.

## State, Identity & Host Ownership

- Keep project IDs unique and selectable IDs distinct within the raw `SelectedID` scope (optionally narrowed by `SelectedProjectID`). Remount via `ui.DynamicOn` when switching workspaces or `ShowWorktrees`/`HideWorkerBadges`/`RuntimeTagMode`.
- Pass a reactive `projects` getter/signal to `WorkspaceTree`, call `WorkspaceFilterState.Track()` before `FilterProjects`, and call `Invalidate()` after direct `WorkspaceFilterState` or `ArchivedSessionsState` edits.
- Row/tail callbacks (`OnProjectRow`, `OnWorktreeRow`, `OnSessionRow`, `OnProjectTail`, `OnWorktreeTail`, `OnSessionTail`) mount once; bind overlays to `row ui.Element` with reactive getters by ID.
- Share one `*hovercard.Scope` per tree (`Dismiss()` closes previews). Keep `sidebar.ArchivedSessionsState` per source or call `DismissTransient()` before switching; retire with `ArchivedSessionsState.Close()`.
- In `OnRestore(ids, complete)`, call `complete(err)` once on the UI thread for the whole request (nil only on full success) and publish updated lists for partial results.
- Host owns tree data, `session.HasUnread`, per-session `undobutton.State` (`Reset()`, `Settled`; retain per stable ID across row unmount so folded/scrolled/filtered rows still commit and settle), per-row `menu.ActionMenuState` (`Dismiss()`), `WorkspacePrefs` (`OnPrefsChange`), `WorkspaceFilterState`, and `OnProjectToggle`/`OnWorktreeToggle`.

## Key Contracts & Pitfalls

- Folded projects show and announce one status (attention > running > unread). The dot yields to actions on hover or keyboard focus. Folded worktrees show `session.ShellBadge`, `session.WorkerBadge`, `session.RunningBadge` in order; expanding moves worker/running counts to sessions. `session.UnreadInk` marks the nearest visible icon.
- `WorkspaceTreeOptions.ShowWorktrees: false` flattens Git projects to `Project -> Session` with `session.WorktreeBadge`; `HideWorktreeNodes: true` hides `WorkspaceWorktree.Node`.
- `WorkspaceTree` virtualizes `> 48` visible rows (disabling `AnimateChanges`). `WorkspaceState.Reveal(sidebar.WorkspaceTarget{SessionID: id})` expands only ancestors and scrolls once; deepest nonempty field (`ProjectID`, `WorktreeID`, `SessionID`) wins, parents/hidden worktrees scope lookup, and empty/missing/ambiguous targets cancel sweep. `RevealHighlight` runs 520 ms.
- 3-level drag-to-reorder (`OnReorderProject`/`OnReorderWorktree`/`OnReorderSession`) re-validates order; when `WorkspacePrefs.SwitchToManualSort()` enters `WorkspaceSortManual`, persist displayed sibling session order before applying `toIndex`.
- `Jump` defaults to `Alt` (hold ~200 ms, press 1–9); `WorktreePeek` defaults to `Alt+Shift`.
- Action menus enforce a `600ms` hold (`DefaultWorktreeRemoveHoldDuration`, `DefaultSessionDeleteHoldDuration`; `HoldDuration` overrides delete only). Disable via `.Disabled(...)`; configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.

## Related & Next Hop

- [Session status](session-status.md) covers badges and `session.DotMinimal` for `WorkspaceTreeOptions.StatusDotSemantics`.
- See [menu.md](menu.md) for `ActionMenu-03` and `WorktreeActionMenu-01`, and [overlay patterns](../patterns-overlays.md) for hover scopes.

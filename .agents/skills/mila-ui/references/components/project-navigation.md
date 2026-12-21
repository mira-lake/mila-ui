---
packages: ["ui/hovercard", "x/session", "x/sidebar"]
---

# Project Navigation (`ui/hovercard`, `x/session`, `x/sidebar`)

Experimental workspace navigation for projects, Git worktrees, and sessions with a shared hierarchy, filters, row actions, and previews.

## Use / Do Not Use

- Use `sidebar.WorkspaceTree` with `*sidebar.WorkspaceState` for multi-level Project -> Worktree -> Session navigation (`WorkspaceTreeOptions.ShowWorktrees`) with dual modifier spotlights (`WorkspaceJumpOptions`, `WorkspaceWorktreePeekOptions`) and coordinated hover cards.
- Use `sidebar.Sidebar` with `sidebar.RowAction` / `sidebar.StyleRowAction` and `session.StatusDot` when building a custom sidebar tree outside the workspace schema.
- Use `sidebar.SessionHoverCard` and `sidebar.WorktreeHoverCard` with a shared `*hovercard.Scope` so dense row sweeps dwell cleanly without flashing overlays.
- Do not use `x/sidebar` for flat single-level lists ([list.md](list.md)) or in-page settings tabs ([settings.md](settings.md)).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/hovercard`, `github.com/mira-lake/mila-ui/x/session`, and `github.com/mira-lake/mila-ui/x/sidebar` (experimental `x/*` packages; plus `github.com/mira-lake/mila-ui/ui/prop`).
- Render projects with `sidebar.WorkspaceTree(state, projects, treeOpts)` (`ui.ListValue[WorkspaceProject]`; pass `nil` `state` when reveal is unneeded). `SelectedID`/`Label` are `prop.Text`; `DisableReorder`, `RevealHighlight`, and spotlight `Enabled`/`ForceActive` are `prop.Bool`. `sidebar.RowAction` also works with `sidebar.Sidebar`.
- `sidebar.WorkspaceSectionBar(state, projects, o)` pairs `sidebar.WorkspaceFilterState` and `sidebar.WorkspacePrefs`, with `AttentionCount`/`CollapsedCount` as `func() int` (negative hides) and `Title`/`ManageLabel` as `prop.Text`. Persist via `OnPrefsChange`; recover empty results with `sidebar.WorkspaceEmptyFilterFooter` (`ClearFilters` keeps display prefs; `ResetView` restores defaults).
- Attach `sidebar.SessionHoverCard(anchor, o)` or `sidebar.WorktreeHoverCard(anchor, o)` (reactive fields + `SuppressPreview`) and `sidebar.SessionActionMenu` / `sidebar.WorktreeActionMenu` to row anchors. Retain `sidebar.ArchivedSessionsState` for `sidebar.ArchivedSessionsView(state, entries, o)`, calling `DismissTransient` on leave and `Close` on retirement.
- Set `sidebar.SessionMenuOptions.CommandMode` for four command groups. Supply `HeaderIcon` and `QueueCommand`, bind F2 and Alt+E on the row, and route `OnAction` by object ID.
- Forms: `ProjectNavigation-01..05` (navigation, row elements, hover cards, workbench, settings).

## State, Identity & Host Ownership

- Keep project and session IDs unique. When projects reuse worktree IDs, pair `SelectedID` with `SelectedProjectID` and call `WorkspaceState.RevealInProject(projectID, id)` to target one project. Without a project scope, selection and `Reveal` match raw IDs. Wrap `WorkspaceTree` in `ui.DynamicOn` when switching independent workspaces or mount-time display flags (`ShowWorktrees`, `HideWorkerBadges`, `RuntimeTagMode`).
- Pass a reactive `projects` getter or signal to `sidebar.WorkspaceTree` and call `WorkspaceFilterState.Track()` before `FilterProjects`; call `WorkspaceFilterState.Invalidate()` after direct search/preference edits and `ArchivedSessionsState.Invalidate()` after direct `Query`/`BatchMode` edits.
- Row and tail callbacks (`OnProjectRow`, `OnWorktreeRow`, `OnSessionRow`, `OnProjectTail`, `OnWorktreeTail`, `OnSessionTail`) mount once per row; bind live overlay data by ID via reactive getters on menu/hover-card options and attach overlays to the supplied `row ui.Element`.
- Retain one `*hovercard.Scope` per navigation container and call `hovercard.Scope.Dismiss()` to close active hover previews; call `ArchivedSessionsState.Close()` when permanently retiring `sidebar.ArchivedSessionsView` (a closed `ArchivedSessionsState` cannot be reused).
- Host owns tree data, unread flags (`session.HasUnread`), per-session `undobutton.State` (`Reset()` to clear timers/pending state; watch `Settled`), per-row `menu.ActionMenuState` (`Dismiss()` to close popups), `sidebar.WorkspacePrefs` (`OnPrefsChange`), `sidebar.WorkspaceFilterState`, and `OnProjectToggle`/`OnWorktreeToggle`.

## Key Contracts & Pitfalls

- Collapsed worktrees conserve badges rarest-to-most-frequent (`session.ShellBadge` -> `session.WorkerBadge` -> `session.RunningBadge`); expanded worktrees move worker/running badges to child sessions.
- `WorkspaceTreeOptions.ShowWorktrees: false` flattens Git projects to `Project -> Session` with `session.WorktreeBadge` on standalone worktrees; set `WorkspaceWorktree.Node` for the host column (`HideWorktreeNodes: true` hides it).
- `sidebar.WorkspaceTree` virtualizes `> 48` visible rows (disabling `AnimateChanges`). Call `WorkspaceState.Reveal(id)` to expand ancestors and scroll once; `RevealHighlight` runs a 520 ms paint-only sweep (toggled by `WorkspaceDisplayControls.RevealHighlight` / `WorkspacePrefs.DisableReveal`).
- 3-level drag-to-reorder (`OnReorderProject`, `OnReorderWorktree`, `OnReorderSession`) re-validates visibility and order across standard/virtualized trees; when `WorkspacePrefs.SwitchToManualSort()` enters `WorkspaceSortManual`, persist displayed sibling session order before applying `toIndex`.
- Holding `Alt` (`Jump`) for ~200 ms shows `1..9` keycaps (`Alt+1..9` jumps immediately); `Alt+Shift` (`WorktreePeek`) highlights folded rollups without layout shift.
- `SessionHoverCard` allows one interactive action (`OnOpenFamily`, `hovercard.Options.Interactive: true`); action menus enforce a `600ms` hold (`DefaultWorktreeRemoveHoldDuration` / `DefaultSessionDeleteHoldDuration`). Chain `.Disabled(...)` on returned elements to disable interaction and configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.

## Related & Next Hop

- Session status badges and tones: [session-status.md](session-status.md)
- See [menu.md](menu.md) for `SessionMenu-01` and `WorktreeMenu-01`, and [overlay patterns](../patterns-overlays.md) for hover scopes.

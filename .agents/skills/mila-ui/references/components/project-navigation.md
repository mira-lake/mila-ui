---
packages: ["ui/hovercard", "ui/sidebar", "ui/status"]
---

# Project Navigation (`ui/hovercard`, `ui/sidebar`, `ui/status`)

Hierarchical project, Git worktree, and AI session navigation combining `sidebar.WorkspaceTree`, `sidebar.Sidebar`, `sidebar.SessionHoverCard`, `sidebar.WorktreeHoverCard`, `sidebar.WorktreeActionMenu`, and `status` row indicators.

## Use / Do Not Use

- Use `sidebar.WorkspaceTree` for multi-level Project -> Worktree -> Session navigation (`WorkspaceTreeOptions.ShowWorktrees`) with dual modifier spotlights (`WorkspaceJumpOptions`, `WorkspaceWorktreePeekOptions`) and coordinated hover cards.
- Use `sidebar.Sidebar` with `sidebar.RowAction` / `sidebar.StyleRowAction` and `status.SessionStatusDot` when building a custom sidebar tree outside the workspace schema.
- Use `sidebar.SessionHoverCard` and `sidebar.WorktreeHoverCard` with a shared `*hovercard.Scope` so dense row sweeps dwell cleanly without flashing overlays.
- Do not use `ui/sidebar` for flat single-level lists (`components/list.md`) or in-page settings tabs (`components/settings.md`).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/hovercard`, `github.com/mira-lake/mila-ui/ui/sidebar`, and `github.com/mira-lake/mila-ui/ui/status`.
- Tree & rows: `sidebar.WorkspaceTree(c, projects, treeOpts)`, `sidebar.Sidebar(c, nodes, opts)`, `sidebar.RowAction`, `sidebar.StyleRowAction`, `sidebar.StyleNavigationRow`, `sidebar.WorkspaceProject`, `sidebar.WorkspaceWorktree`, `sidebar.WorkspaceSession`, `sidebar.WorkspaceTreeOptions`.
- Section bar & filter state: `sidebar.WorkspaceFilterState` (`EnsureInit`, `FilterProjects`, `ClearFilters`, `Reset`, `ResetFacets`, `ActiveFacetCount`, `ActiveViewFilterCount`, `ExpandAllOverrides`, `ProjectVisiblePtr`, `IsProjectVisible`, `HiddenProjectCount`, `ShowAllProjects`, `PruneProjectVisibility`), `sidebar.WorkspaceSectionBar`, `sidebar.WorkspaceSectionBarOptions` (`Collapsed`, `CollapsedCount`, `CollapsedCountSet`, `OnManage`, `ManageLabel` for full-row collapsible headers and hover-revealed management triggers), `sidebar.WorkspaceDisplayPrefs`, `sidebar.WorkspaceEmptyFilterFooter`, `sidebar.WorkspaceEmptyFilterOptions`, `sidebar.SessionNeedsAttention`, `sidebar.AttentionCount`, `sidebar.HasUnreadSessions`, `sidebar.WorkspaceSortRecent` / `WorkspaceSortName` / `WorkspaceSortStatus`.
- Hover, actions & archive view: `sidebar.SessionHoverCard`, `sidebar.SessionHoverCardContent`, `sidebar.WorktreeHoverCard`, `sidebar.WorktreeHoverCardContent`, `sidebar.WorktreeActionMenu`, `sidebar.SessionActionMenu`, `sidebar.SessionMenuItems`, `sidebar.SessionMenuOptions`, `sidebar.SessionMenuActionID`, `sidebar.DefaultSessionDeleteHoldDuration`, `sidebar.ArchivedSessionsView`, `sidebar.ArchivedSessionsState` (`Close`, `DismissTransient`), `sidebar.ArchivedSessionsOptions`, `sidebar.ArchivedSession`, `hovercard.HoverCard`, `hovercard.Scope`, plus `status.SessionStatusDot`, `status.SessionShellBadge`, `status.SessionWorkerBadge`, `status.SessionRunningBadge`, `status.SessionWorktreeBadge`.
- Forms: `ProjectNavigation-01..ProjectNavigation-05` (project/session list with archive undo & unread counts, worktree badge conservation, slow session/worktree hover cards, full workspace tree workbench, navigation & appearance settings).

## State, Identity & Host Ownership

- Provide unique IDs across `WorkspaceProject`, `WorkspaceWorktree`, and `WorkspaceSession` (keys prefix `p:`, `w:`, and `s:` internally, while `SelectedID` and `RevealID` match raw IDs).
- Retain one `*hovercard.Scope` per navigation container and call `hovercard.Scope.Close()` when retiring the container to dismiss active previews and reset warm-handoff timers; call `ArchivedSessionsState.Close()` when retiring `sidebar.ArchivedSessionsView`.
- Host owns session/worktree data, read acknowledgement (`status.SessionHasUnread`), per-session archive undo states (`button.UndoButtonState`, call `Close()` on disposal or session removal), per-worktree and per-session `menu.ActionMenuState`, and `WorkspaceTreeOptions` selection/disclosure callbacks.

## Key Contracts & Pitfalls

- In `WorkspaceTree`, collapsed worktrees conserve information left-to-right from rarest to most frequent (`SessionShellBadge` -> `SessionWorkerBadge` -> `SessionRunningBadge`) while expanded worktrees move worker/running indicators onto child session rows.
- `WorkspaceTreeOptions.ShowWorktrees: false` flattens Git projects cleanly to `Project -> Session` and attaches `status.SessionWorktreeBadge` only to standalone non-primary worktree sessions.
- Set `WorkspaceWorktree.Node` (4–5 char host short-name) for a fixed-width muted column before branch names, or `WorkspaceTreeOptions.HideWorktreeNodes: true` to hide it.
- `sidebar.WorkspaceTree` virtualizes above 48 visible rows (disabling `AnimateChanges`). Advance `WorkspaceTreeOptions.RevealSeq` with `RevealID` to expand collapsed ancestors and scroll once; set `WorkspaceTreeOptions.RevealHighlight: true` for a paint-only 520 ms soft reveal sweep (suppressed under reduced motion, disabled state, hidden/inactive windows, or missing targets), and bind `WorkspaceDisplayPrefs.RevealHighlight` (`*bool`, default `true`) in `WorkspaceSectionBarOptions.Display` for the View Options switch (`Link reveal highlight`).
- Holding `Alt` (default `Jump`) reveals `1..9` jump keycaps while `Alt+Shift` (default `WorktreePeek`) highlights folded worktree rollups; both dim competing badges without shifting layout.
- `SessionHoverCard` supports one optional interactive action (`hovercard.Options.Interactive: true`), while `WorktreeActionMenu` enforces a `600ms` hold (`sidebar.DefaultWorktreeRemoveHoldDuration`) and safety guards for worktree removal.

## Related & Next Hop

- Session status badges and tones: [session-status.md](session-status.md)
- Overlay hover scopes and menus: [patterns-overlays.md](../patterns-overlays.md)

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
- Tree & rows: `sidebar.WorkspaceTree(c, projects, treeOpts)` (3-level sibling drag-to-reorder via `OnReorderProject`, `OnReorderWorktree`, `OnReorderSession`, `DisableReorder`, and disclosure callbacks `OnProjectToggle` / `OnWorktreeToggle`), `sidebar.Sidebar`, `sidebar.RowAction`, `sidebar.StyleRowAction`, `sidebar.StyleNavigationRow`, `sidebar.WorkspaceProject`, `sidebar.WorkspaceWorktree`, `sidebar.WorkspaceSession`, `sidebar.WorkspaceTreeOptions`.
- Section bar, prefs & filter: `sidebar.WorkspacePrefs` (JSON `"{}"`; `Clone`, `EffectiveSort`, `SwitchToManualSort`, `IsStatusIncluded`/`SetStatusIncluded`, `IsRuntimeIncluded`/`SetRuntimeIncluded`, `IsProjectVisible`/`SetProjectVisible`, `HasActiveFilters`, `ClearFilters`, `ResetView`), `sidebar.WorkspaceFilterState` (`FilterProjects`, `ClearSearch`, `Reset`, `ExpandAllOverrides`), `sidebar.WorkspaceSectionBar`, `sidebar.WorkspaceSectionBarOptions` (`Prefs`, `OnPrefsChange`, `DisplayControls`, `Collapsible`, `*int` `AttentionCount` (`nil` auto, `new(int)` omits suffix, `>0` shown) and `CollapsedCount` (`nil` auto, `new(int)` = `0`, `<0` hidden), `OnManage`, `ManageLabel`), `sidebar.WorkspaceDisplayControls`, `sidebar.WorkspaceEmptyFilterFooter`, `sidebar.WorkspaceEmptyFilterOptions`, `sidebar.SessionNeedsAttention`, `sidebar.AttentionCount`, `sidebar.HasUnreadSessions`, `sidebar.WorkspaceSortRecent` / `WorkspaceSortManual` / `WorkspaceSortName` / `WorkspaceSortStatus`, `sidebar.WorkspaceStatusRunning` / `WorkspaceRuntimeAgent` / `WorkspaceUnreadOnly` / `WorkspaceWorkersWith`.
- Hover, actions & archive: `sidebar.SessionHoverCard`, `sidebar.SessionHoverCardContent`, `sidebar.WorktreeHoverCard`, `sidebar.WorktreeHoverCardContent` (`Placement` uses `hovercard.Placement`, `hovercard.PlacementAuto` -> `hovercard.EndStart`), `sidebar.WorktreeActionMenu`, `sidebar.SessionActionMenu` (`WorktreeMenuOptions.Disabled`, `SessionMenuOptions.Disabled`), `sidebar.SessionMenuItems`, `sidebar.SessionMenuOptions`, `sidebar.SessionMenuActionID`, `sidebar.DefaultSessionDeleteHoldDuration`, `sidebar.ArchivedSessionsView`, `sidebar.ArchivedSessionsState` (`Close`, `DismissTransient`), `sidebar.ArchivedSessionsOptions`, `sidebar.ArchivedSession`, `hovercard.HoverCard`, `hovercard.Scope`, `status.SessionStatusDot`, `status.SessionShellBadge`, `status.SessionWorkerBadge`, `status.SessionRunningBadge`, `status.SessionWorktreeBadge`.
- Forms: `ProjectNavigation-01..ProjectNavigation-05` (project/session list, worktree badge conservation, hover cards, workspace tree workbench, navigation settings).

## State, Identity & Host Ownership

- Use unique IDs across `WorkspaceProject`, `WorkspaceWorktree`, and `WorkspaceSession` (internal keys prefix `p:`, `w:`, `s:`; `SelectedID`/`RevealID` match raw IDs).
- Retain one `*hovercard.Scope` per navigation container and call `hovercard.Scope.Close()` on retirement; call `ArchivedSessionsState.Close()` when retiring `sidebar.ArchivedSessionsView`.
- Host owns tree data, unread flags (`status.SessionHasUnread`), per-session `button.UndoButtonState` (call `Close()` on removal), row `menu.ActionMenuState`, persistent `sidebar.WorkspacePrefs` (saved via `OnPrefsChange`), ephemeral `sidebar.WorkspaceFilterState`, and `OnProjectToggle`/`OnWorktreeToggle`.

## Key Contracts & Pitfalls

- Collapsed worktrees conserve badges rarest-to-most-frequent (`SessionShellBadge` -> `SessionWorkerBadge` -> `SessionRunningBadge`); expanded worktrees move worker/running badges to child sessions.
- `WorkspaceTreeOptions.ShowWorktrees: false` flattens Git projects to `Project -> Session` with `status.SessionWorktreeBadge` on standalone worktrees; set `WorkspaceWorktree.Node` for the host column (or `HideWorktreeNodes: true` to hide it).
- `sidebar.WorkspaceTree` virtualizes >48 visible rows (disabling `AnimateChanges`). Advance `RevealSeq` with `RevealID` to expand ancestors and scroll once; `RevealHighlight: true` runs a 520 ms paint-only sweep (toggled by `WorkspaceDisplayControls.RevealHighlight`, stored in `WorkspacePrefs.DisableReveal`).
- 3-level drag-to-reorder (`OnReorderProject`, `OnReorderWorktree`, `OnReorderSession`) re-validates visibility and order across standard/virtualized trees; when `WorkspacePrefs.SwitchToManualSort()` enters `WorkspaceSortManual`, persist displayed sibling session order before applying `toIndex`.
- Holding `Alt` (`Jump`) shows `1..9` keycaps; `Alt+Shift` (`WorktreePeek`) highlights folded rollups without layout shift.
- `SessionHoverCard` allows one interactive action (`hovercard.Options.Interactive: true`); `WorktreeActionMenu` enforces a `600ms` hold (`sidebar.DefaultWorktreeRemoveHoldDuration`).

## Related & Next Hop

- Session status badges and tones: [session-status.md](session-status.md)
- Overlay hover scopes and menus: [patterns-overlays.md](../patterns-overlays.md)

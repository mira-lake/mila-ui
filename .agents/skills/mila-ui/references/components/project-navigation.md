---
packages: ["ui/hovercard", "ui/sidebar", "ui/status"]
---

# Project Navigation (`ui/hovercard`, `ui/sidebar`, `ui/status`)

Navigate projects, Git worktrees and sessions with a shared hierarchy, filters, row actions and previews.

## Use / Do Not Use

- Use `sidebar.WorkspaceTree` (static) or `sidebar.WorkspaceTreeFunc` (reactive) for multi-level Project -> Worktree -> Session navigation (`WorkspaceTreeOptions.ShowWorktrees`) with dual modifier spotlights (`WorkspaceJumpOptions`, `WorkspaceWorktreePeekOptions`) and coordinated hover cards.
- Use `sidebar.Sidebar` / `sidebar.SidebarFunc` with `sidebar.RowAction` / `sidebar.StyleRowAction` and `status.SessionStatusDot` when building a custom sidebar tree outside the workspace schema.
- Use `sidebar.SessionHoverCard` and `sidebar.WorktreeHoverCard` with a shared `*hovercard.Scope` so dense row sweeps dwell cleanly without flashing overlays.
- Do not use `ui/sidebar` for flat single-level lists ([list.md](list.md)) or in-page settings tabs ([settings.md](settings.md)).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/hovercard`, `github.com/mira-lake/mila-ui/ui/sidebar`, and `github.com/mira-lake/mila-ui/ui/status`.
- Render static projects with `sidebar.WorkspaceTree(projects, treeOpts)`. Pass a `func() ([]WorkspaceProject, WorkspaceTreeOptions)` to `sidebar.WorkspaceTreeFunc` for live rows. `sidebar.RowAction` also works with `sidebar.SidebarFunc`.
- `sidebar.WorkspaceSectionBar(state, projects, o)` pairs `sidebar.WorkspaceFilterState` with `sidebar.WorkspacePrefs`. Persist changes via `WorkspaceSectionBarOptions.OnPrefsChange`. Use `sidebar.WorkspaceEmptyFilterFooter` to recover from empty results. `ClearFilters` keeps display preferences, while `ResetView` restores defaults.
- Attach `sidebar.SessionHoverCard(anchor, o)` or `sidebar.WorktreeHoverCard(anchor, o)` to row anchors. Use `sidebar.SessionActionMenuFunc` and `sidebar.WorktreeActionMenuFunc` for live actions. Retain `sidebar.ArchivedSessionsState` for `sidebar.ArchivedSessionsViewFunc`, call `DismissTransient` on leave and `Close` on retirement.
- Forms include `ProjectNavigation-01..05` (navigation, row elements, hover cards, workbench and settings).

## State, Identity & Host Ownership

- Use unique IDs across `WorkspaceProject`, `WorkspaceWorktree`, and `WorkspaceSession` (internal keys prefix `p:`, `w:`, `s:`; `SelectedID`/`RevealID` match raw IDs). Keep `SourceID` constant for updates to one workspace and change it when replacing with an independent workspace that may reuse IDs.
- Use `sidebar.WorkspaceTreeFunc` to read `*ui.Signal[[]WorkspaceProject]` (created with `ui.NewSignalFunc`) and `*ui.Signal[string]` selection, calling `WorkspaceFilterState.Track()` before `FilterProjects` so toolbar edits update the tree reactively; call `WorkspaceFilterState.Invalidate()` after direct host edits to search or preference fields, and call `ArchivedSessionsState.Invalidate()` after direct edits to `Query` or `BatchMode`.
- Row and tail callbacks (`OnProjectRow`, `OnWorktreeRow`, `OnSessionRow`, `OnProjectTail`, `OnWorktreeTail`, `OnSessionTail`) mount once per row; bind changing overlay data by object ID (`SessionActionMenuFunc`, `WorktreeActionMenuFunc`, or reactive `hovercard.HoverCard`) and attach overlays/actions to the supplied `row ui.Element`.
- Retain one `*hovercard.Scope` per navigation container and call `hovercard.Scope.Close()` on retirement; call `ArchivedSessionsState.Close()` when retiring `sidebar.ArchivedSessionsView`.
- Host owns tree data, unread flags (`status.SessionHasUnread`), per-session `button.UndoButtonState` (call `Close()` on removal and watch `Settled` via `ui.Watch`), per-row `menu.ActionMenuState` (call `Close()` on retirement), persistent `sidebar.WorkspacePrefs` (saved via `OnPrefsChange`), ephemeral `sidebar.WorkspaceFilterState`, and `OnProjectToggle`/`OnWorktreeToggle`.

## Key Contracts & Pitfalls

- Collapsed worktrees conserve badges rarest-to-most-frequent (`SessionShellBadge` -> `SessionWorkerBadge` -> `SessionRunningBadge`); expanded worktrees move worker/running badges to child sessions.
- `WorkspaceTreeOptions.ShowWorktrees: false` flattens Git projects to `Project -> Session` with `status.SessionWorktreeBadge` on standalone worktrees; set `WorkspaceWorktree.Node` for the host column (or `HideWorktreeNodes: true` to hide it).
- `sidebar.WorkspaceTree` virtualizes `> 48` visible rows (disabling `AnimateChanges`). Advance `RevealSeq` with `RevealID` to expand ancestors and scroll once; `RevealHighlight: true` runs a 520 ms paint-only sweep (toggled by `WorkspaceDisplayControls.RevealHighlight`, stored in `WorkspacePrefs.DisableReveal`).
- 3-level drag-to-reorder (`OnReorderProject`, `OnReorderWorktree`, `OnReorderSession`) re-validates visibility and order across standard/virtualized trees; when `WorkspacePrefs.SwitchToManualSort()` enters `WorkspaceSortManual`, persist displayed sibling session order before applying `toIndex`.
- Holding `Alt` (`Jump`) for ~200 ms shows `1..9` keycaps (`Alt+1..9` jumps immediately); `Alt+Shift` (`WorktreePeek`) highlights folded rollups without layout shift.
- `SessionHoverCard` allows one interactive action (`OnOpenFamily`, setting `hovercard.Options.Interactive: true`); `WorktreeActionMenu` and `SessionActionMenu` enforce a `600ms` hold (`DefaultWorktreeRemoveHoldDuration` / `DefaultSessionDeleteHoldDuration`) for removal/deletion.

## Related & Next Hop

- Session status badges and tones: [session-status.md](session-status.md)
- See [menu.md](menu.md) for `SessionMenu-01` and `WorktreeMenu-01`, and [overlay patterns](../patterns-overlays.md) for hover scopes.

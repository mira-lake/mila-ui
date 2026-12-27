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
- `sidebar.WorkspaceTree(state, projects, treeOpts)` takes `ui.ListValue[WorkspaceProject]`. Use nil state without reveal. `SelectedID`/`Label` are `prop.Text`. `DisableReorder`, `RevealHighlight`, and spotlight `Enabled`/`ForceActive` are `prop.Bool`.
- `sidebar.WorkspaceSectionBar(state, projects, o)` pairs `sidebar.WorkspaceFilterState` and `sidebar.WorkspacePrefs`, with `AttentionCount`/`CollapsedCount` as `func() int` (negative hides) and `Title`/`ManageLabel` as `prop.Text`. Persist via `OnPrefsChange`. Give `WorkspaceEmptyFilterFooter` all projects via `Projects`. `ClearFilters` keeps project visibility, `ResetView` resets it.
- Attach `sidebar.SessionHoverCard(anchor, o)` / `sidebar.WorktreeHoverCard(anchor, o)` (reactive fields, `SuppressPreview`) and `sidebar.SessionActionMenu` / `sidebar.WorktreeActionMenu` to rows. Session totals include active subagents. Set `OnOpenFamily` and `OpenFamilyLabel` for collaboration. Interactive overlays need `Interactive: true` and matching `Scope`.
- `sidebar.ArchivedSessionsView(state, entries, o)` defaults to archived sessions. Use `sidebar.ArchivedSessionsRecycleBin` for bin contents. Only `o.Mode == sidebar.ArchivedSessionsMoveToRecycleBin` makes `OnDelete` reversible. Omit `OnDelete` to hide removal.
- Set `sidebar.SessionMenuOptions.CommandMode` for four command groups. Supply `HeaderIcon` and `QueueCommand`, bind F2 and Alt+E on the row, and route `OnAction` by object ID.
- Forms: `ProjectNavigation-01..05` (navigation, row elements, hover cards, workbench, settings).

## State, Identity & Host Ownership

- Use unique project and session IDs. Scope reused worktree IDs with `SelectedProjectID` alongside `SelectedID` and `WorkspaceState.RevealInProject(projectID, id)`. Without a scope, selection and `Reveal` use raw IDs. Remount via `ui.DynamicOn` when switching workspaces or `ShowWorktrees`, `HideWorkerBadges`, `RuntimeTagMode`.
- Pass a reactive `projects` getter or signal to `sidebar.WorkspaceTree` and call `WorkspaceFilterState.Track()` before `FilterProjects`; call `WorkspaceFilterState.Invalidate()` after direct search/preference edits and `ArchivedSessionsState.Invalidate()` after direct `Query`/`BatchMode` edits.
- Row and tail callbacks (`OnProjectRow`, `OnWorktreeRow`, `OnSessionRow`, `OnProjectTail`, `OnWorktreeTail`, `OnSessionTail`) mount once. Attach overlays to `row ui.Element` with reactive getters by ID.
- Use one `*hovercard.Scope` per tree and `Dismiss()` for previews. Keep `sidebar.ArchivedSessionsState` per source or call `DismissTransient()` before switching. It clears selection and cancels gestures and receipts. Search and expansion persist. Retire with `ArchivedSessionsState.Close()`.
- In `OnRestore(ids, complete)`, call `complete(err)` once on the UI thread for the entire request. Pass nil only for full success. Publish list changes for all actions, including partial results.
- Host owns tree data, unread flags (`session.HasUnread`), per-session `undobutton.State` (`Reset()` to clear timers/pending state; watch `Settled`), per-row `menu.ActionMenuState` (`Dismiss()` to close popups), `sidebar.WorkspacePrefs` (`OnPrefsChange`), `sidebar.WorkspaceFilterState`, and `OnProjectToggle`/`OnWorktreeToggle`.

## Key Contracts & Pitfalls

- Folded worktrees show `session.ShellBadge`, `session.WorkerBadge`, `session.RunningBadge` in order. Expanding moves worker and running counts to sessions. Unread replies mark the nearest visible row (project, worktree or session) with `session.UnreadInk`, title emphasis in monochrome and an accessible label. Exiting rows are excluded. Folding, scrolling and keyboard hints preserve unread state.
- `WorkspaceTreeOptions.ShowWorktrees: false` flattens Git projects to `Project -> Session` with `session.WorktreeBadge` on standalone worktrees; set `WorkspaceWorktree.Node` for the host column (`HideWorktreeNodes: true` hides it).
- `sidebar.WorkspaceTree` virtualizes `> 48` visible rows (disabling `AnimateChanges`). Call `WorkspaceState.Reveal(id)` to expand ancestors and scroll once; `RevealHighlight` runs a 520 ms paint-only sweep (toggled by `WorkspaceDisplayControls.RevealHighlight` / `WorkspacePrefs.DisableReveal`).
- 3-level drag-to-reorder (`OnReorderProject`, `OnReorderWorktree`, `OnReorderSession`) re-validates visibility and order across standard/virtualized trees; when `WorkspacePrefs.SwitchToManualSort()` enters `WorkspaceSortManual`, persist displayed sibling session order before applying `toIndex`.
- `Jump` defaults to `Alt` (hold ~200 ms for keycaps, press 1–9 to jump). `WorktreePeek` defaults to `Alt+Shift`. Read current modifiers for preview labels.
- Action menus enforce a `600ms` hold (`DefaultWorktreeRemoveHoldDuration`, `DefaultSessionDeleteHoldDuration` for neutral archive and danger delete, `HoldDuration` overrides delete only). Chain `.Disabled(...)` to disable and use `theme.WithReducedMotion` or `motion.Adopt`.

## Related & Next Hop

- [Session status](session-status.md) covers badges and `session.DotMinimal` for `WorkspaceTreeOptions.StatusDotSemantics`.
- See [menu.md](menu.md) for `SessionMenu-01` and `WorktreeMenu-01`, and [overlay patterns](../patterns-overlays.md) for hover scopes.

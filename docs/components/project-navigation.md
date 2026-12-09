# Project and session navigation

`ProjectNavigation-01` (`project-session-navigation`, `-page 423`) lives under
**AI Agents & Sessions → Projects & Sessions**. It composes `Sidebar`, `status.SessionStatusDot`, `RowAction`, `button.UndoButton` and
`menu.ActionMenu`. It introduces no session-specific tree model. Retain the
nodes, observations, per-object undo states and menu states in the caller's window model.
Create the presentation state when its view first opens and retain it for that
window. The Gallery detail, module and catalog card each own their selection,
scroll position, observations and pending actions. The [Gallery composition](../../internal/gallery/project_navigation.go)
handles archive receipts and row actions. Its [visible conversation list](../../internal/gallery/project_navigation_window.go)
applies the five-row limit to the remaining conversations. Applications can
supply observations from a shared host-owned source.

Conversation nodes use the same provider marks as `ModelSelector-01`.
Codex uses `brands.OpenAI()`, Gemini uses `brands.Gemini()` and Claude uses
`brands.Claude()`. The caller supplies the icon from the conversation's
provider identity.

Enable `HideDisclosure` to omit the chevron. The projected project icon
switches between `icons.Folder()` and `icons.FolderOpen()` using the same
open flag as the tree. Press the project row or use native Left/Right keys
to change disclosure. Hover and press give the row
a quiet surface while its leading marker continues to identify the current
project. The right edge is reserved for
one primary action, shown with a message-plus glyph for new conversation
or an archive glyph for a conversation.
`RowAction` appears on row hover or keyboard focus and activates only on a press;
it never performs an action merely because the pointer moved. Each row reserves
one 28×28 DIP right-edge slot: at rest it centers the status dot (or the Show
more hidden-unread badge), and on hover, keyboard focus or during an active
undo window the primary action replaces the dot in place so labels never shift.
Context-only menus provide
the other actions without an inline ellipsis button.

From a focused row, Tab enters its primary action; Shift+Tab returns to the row.
Tab from the action leaves the tree, while arrow keys on rows keep native tree
navigation. Use one primary row action per row. `StyleRowAction` applies the same reveal
and keyboard behavior to the existing undo control; active feedback stays visible
after the pointer leaves.

The single 28-DIP tail slot keeps the status marker, the Show more unread badge
and the revealed primary action on one shared centerline without leaving extra
resting whitespace. Released/not-started conversations retain an
empty slot at rest. Action tooltips use short verbs and accessible action
names include the object title. Solid gray still means a connected, resident idle conversation;
unknown remains a distinct dashed mark. The shared status component keeps its
complete vocabulary for other consumers.
Use `c.Key` before the row action. The project action uses `OnClick`; the
conversation action uses only `UndoButtonOptions.OnCommit`.

See [Sidebar-09](sidebar.md#connected-sidebar-with-leading-icons).
It shows the same compact `Sidebar` and folder icon
alignment, with each trunk centered under its icon (8-DIP inset).
It uses 34-DIP project and conversation rows with a 6-DIP top margin on
each project after the first. The shared tree adds a 6-DIP inset below an
open project's last child. The 40/64-DIP child icon and label
anchors share the connected geometry. The 32-DIP More/Less command has a
4-DIP gap above it.
The gallery pane is 340×360 DIP with 18 DIP vertical and 16 DIP horizontal
insets and a subtle 1-DIP border across light, dark and black appearances. When both projects and all conversations are open, the pane scrolls.
The current path and current group marker use neutral primary ink. Every project
keeps a muted marker in that same slot, whether expanded or collapsed.
`NeutralSelection` keeps only the selected title and default icon in normal
foreground ink (with selected weight); the selected row still retains its
indented selection pill surface in light/dark (`tok.Selection.Surface`) or, in
pure black, its black surface with an outline (`tok.Selection.Border` at rest,
`tok.Text.Secondary` on hover, `tok.Text.Primary` on press, or the focus ring
when keyboard-focused; full-width on top-level rows and indented on nested rows). Provider unread ink remains independent. The example includes a long
conversation title: it ellipsizes before the reserved tail while its full name
remains available to the row tooltip, accessibility and object actions.

## Archive with an undo window

A click starts the existing `UndoButton`'s 2.5-second reservoir window. The icon
changes to Undo and its full face fills upward; another click or focused Escape
cancels. Waiting remains visible after hover ends. Closing the project, leaving
the page or disabling the list cancels a pending action. The context menu carries
other actions, so there is no duplicate immediate archive entry.

Keep one `button.UndoButtonState` per original ID and window. `OnCommit(ticket)`
sends the archive request only after the undo window. The copied usage passes a
completion callback to the host helper `requestArchive(originalID, ticket, complete)`. Deliver
the actual result on the UI thread; it calls `state.Complete(ticket, err)` and
ignores stale receipts. Call `state.Close()` when retiring the action's state.
Record an accepted success by original ID immediately.
The mounted row becomes inert and shows its check for 600ms. Remove it when
`Settled()` is true or when the button unmounts during feedback. Admit its
fifth-row replacement in that same tree build. In the Gallery host, a short
`ArchiveReflowUntil` window selects native position transitions for 200ms, with
100ms exit fading. The outgoing face retains its text layout and is inert;
surviving rows move once, and the More control and following project stay put
when a replacement keeps the visible count unchanged. No manual row-height
animation precedes the native removal. Ordinary More/Less and project disclosure
retain their existing collapse transitions after that window. Reduced
motion removes the row immediately after feedback. Failure keeps its row and
allows retry; elapsed time alone never represents success.

The gallery records successful receipts in `Archived` and applies removals
before building the next tree, outside row traversal.
The reset control restores the example. On an accepted success for the currently
open conversation, clear the selected ID and invoke the host's `requestHome()`.
Pending, canceled, failed and stale results do not navigate. Archiving another
conversation also leaves the current destination alone; check the current ID at
receipt time rather than capturing it at submission. The standalone gallery
simulates this home intent without navigating away from the component page.
Unread acknowledgement, execution and authoritative data remain with the caller.
See the [shared undo button contract](button.md#timed-undo-and-reservoir-fill).


## Unread independently of execution

The provider glyph turns the shared unread green when the caller supplies
`status.SessionHasUnread(observation.Tone, observation.Unread)`. The example includes
both running/unread and idle/unread conversations. Running, waiting and other
primary status dots keep their existing meanings; idle with unread uses the
shared green status dot. Opening a conversation invokes `confirmOriginalRead(id)`,
including reopening the already-current conversation. The standalone gallery
simulates an immediate accepted read and clears green; running/waiting keep their
primary tones, and the legacy explicit unread tone returns to idle. The read hook
is separate from `OnSelect`, which deduplicates navigation.

A real host confirms that the latest reply is available and actually visible,
then updates the original observation after accepting its read receipt. Merely
assigning SelectedID, hovering, folding, opening More/Less or undoing an archive
does not call this hook. An unavailable or rejected read keeps unread.

The composition derives each node's generic `IconColor` from
`status.SessionUnreadColor(c.Theme())` on every build, so theme changes keep the
same state and shared SVGs remain read-only. Transparent `IconColor` restores
the ordinary row color. This adapts the independent provider mark and status
presentation to the existing compact icon slot.


## Five conversations and Show more

Each project initially shows at most five conversations. If the current
conversation falls outside the first five, it replaces the fifth seat; it does
not create a sixth seat. More than five adds a compact Show more row with the
remaining count. Expanded lists offer Show less. Hidden unread replies remain
visible as a small unread count on that control.

The caller retains each project's `ShowAll` preference independently. The
composition projects `SidebarNode` values over the complete list and points
`Open` back to the original disclosure flag; it does not truncate source data.
`OnActivate` handles the local command without selecting a destination. Closing
and reopening a project preserves its five/all preference, current ID and
unread observations. Archiving safely refills the visible window from the
remaining original list; at five or fewer the extra control disappears.

`AnimateChanges` uses finite native collapse transitions and natural sibling reflow for the
project and More/Less changes, including reversal while moving. Exiting rows
are inert, so a hidden pending undo cancels rather than submitting later.
Reduced motion shows the new list immediately. This is a local disclosure;
loading, ordering, filtering and paging external data remain caller-owned.

The composition retains `Scroll` with its caller-owned model and supplies it to
the existing native scroller. Updating unread or primary observations changes
only presentation; it does not reorder the source list or reset its viewport.
Returning to a mounted list uses that same scroll state. Removal still performs
normal native reflow and clamps only when the remaining content is shorter.

## Rendering cost

The composition keeps scroll and selection state with the host. Offscreen rows can leave the native tree while their data stays available. The [project navigation benchmarks](../../internal/gallery/project_navigation_performance_test.go) exercise rendering and filtering. See [animation pacing](../architecture/performance.md#animation-pacing) for continuously animated rows.

## Navigation row elements

`ProjectNavigation-02` (`project-navigation-row-elements`, `-page 794`)
isolates the trailing badge rules for worktree container rows and persistent
session rows before combining them with hover cards:

- Worktree rows follow information conservation across collapsed and expanded
  states using uniform count badges (`status.SessionShellBadge`,
  `status.SessionWorkerBadge`, `status.SessionRunningBadge`):
  - **Collapsed**: trailing counts render left-to-right from rarest to most
    frequent (`[active shells] -> [purple workers] -> [right-anchored running sessions]`),
    omitting zeros so rare active shells never shift frequent states and
    aligning column-for-column with session rows (`[Agent/CLI] -> [purple workers] -> [status dot]`).
  - **Expanded**: running sessions and active workers appear on child rows
    underneath, leaving only short-lived active shell counts (if any) on the
    worktree row. Idle worktrees without active shells remain completely clear.

## Session and worktree hover cards

`ProjectNavigation-03` (`project-navigation-hover-cards`, `-page 795`) showcases
`sidebar.SessionHoverCard` and `sidebar.WorktreeHoverCard` on clean minimal
triggers, composing `hovercard.HoverCard` with the shared
`hovercard.SlowOpenDelay` (`380ms`) cold dwell and `hovercard.SlowWarmDelay`
(`80ms`) warm-handoff debounce so pointer sweeps across dense navigation rows
do not flash heavy overlays.

- `sidebar.SessionHoverCard` renders three structured sections: identity and
  status (including unread and orthogonal `QueuePaused` indicators),
  caller-ordered metadata `Fields`, and a background worker digest paired with
  a single optional interactive `OnOpenFamily` action (`hovercard.Options.Interactive: true`).
  Row management actions (pin, rename, archive) stay on the row context menu.
- `sidebar.WorktreeHoverCard` renders a slow read-only card with four plain-language
  facts: branch sync summary, working tree cleanliness or uncommitted changes,
  attached sessions (plus any active short-lived shell tags), and host node path.
- `sidebar.SessionHoverCardContent` and `sidebar.WorktreeHoverCardContent` expose
  the inner card layouts for settings previews or custom containers. Both
  `SessionHoverCardOptions.Placement` and `WorktreeHoverCardOptions.Placement`
  use `hovercard.Placement`, whose zero value (`hovercard.PlacementAuto`)
  defaults to `hovercard.EndStart`.

## Worktree and session tree

```go
package workspace

import (
    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/sidebar"
)

type Model struct {
    Projects []sidebar.WorkspaceProject
    Selected string
}

func (m *Model) View(c *ui.Context) {
    sidebar.WorkspaceTree(c, m.Projects, sidebar.WorkspaceTreeOptions{
        Label: "Projects", ShowWorktrees: true, SelectedID: m.Selected,
        OnSelectSession: func(_, _, id string) { m.Selected = id },
    })
}
```

Project and worktree disclosures write through `Open` when supplied, otherwise into the retained slice element’s `Expanded` field; set `WorkspaceTreeOptions.OnProjectToggle` and `WorkspaceTreeOptions.OnWorktreeToggle` to observe user-initiated pointer and keyboard expand/collapse changes for immediate persistence. Internal row keys use `p:`, `w:` and `s:` prefixes. Keep raw worktree and session IDs unique across the tree because `SelectedID` and `RevealID` match those IDs directly. Set `RevealID` and advance a nonzero `RevealSeq` when the row is present to expand collapsed ancestors and request one scroll; enable `WorkspaceTreeOptions.RevealHighlight: true` to pair each reveal with a one-shot 520 ms soft reveal sweep across the targeted worktree or session row (paint-only, suppressed under reduced motion, disabled state, inactive/hidden windows, or missing/filtered targets). Store persistent sort, filter, visibility, display, and section collapse settings in pure-value `sidebar.WorkspacePrefs` (whose zero value selects all statuses/runtimes/projects, default display toggles on, recent sort, and expanded section, marshaling to `"{}"`), pass `Prefs` and `OnPrefsChange` on `WorkspaceSectionBarOptions` (and `WorkspaceEmptyFilterOptions`), and keep only ephemeral search/menu/override state in `sidebar.WorkspaceFilterState`. Enable `WorkspaceDisplayControls.RevealHighlight` inside `WorkspaceSectionBarOptions.DisplayControls` to expose the localized top-level View Options switch (`Link reveal highlight` / `联动扫光提示`) backed by `WorkspacePrefs.DisableReveal` and included in view reset detection without altering the Visibility submenu count. Set `WorkspaceSectionBarOptions.Collapsible: true` to make the entire section header row clickable (mutating `WorkspacePrefs.SectionCollapsed` and firing `OnPrefsChange`) with a hover-revealed trailing chevron and collapsed item count (`CollapsedCount`), and optionally set `OnManage` / `ManageLabel` for a hover-revealed management action button alongside quiet `Text.Faint` resting toolbar icons. Both `AttentionCount` and `CollapsedCount` are `*int` where omitting the field or passing `nil` derives automatically and negative values hide the count: for `AttentionCount`, `new(int)` explicitly overrides to `0` and omits the numeric suffix (only `n > 0` appends a count suffix); for `CollapsedCount`, `new(int)` renders an explicit `0` while `&n` (`n > 0`) renders that count.

Key each sibling overlay in a row callback by kind and object ID. In tail callbacks the host builds and styles its actions with `sidebar.RowAction` or `sidebar.StyleRowAction`. Return true from `OnSessionTail` while its action should occupy the status slot. Flattening keeps the owning worktree pointer and ID for Git sessions. Direct project sessions receive nil and the empty worktree ID.

`ProjectNavigation-04` (`project-navigation-workbench`, `-page 796`) composes
`sidebar.WorkspaceTree` to demonstrate the full project, worktree, and
persistent session hierarchy with live dynamic creation and removal motion:

- **Flush project headers and flat sibling worktrees**: top-level projects
  render as 0-DIP collapsible headers without outer tree lines. Git projects
  keep primary `main` first alongside all standalone worktrees as flat siblings
  (empty 0-session worktrees stay visible with their disclosure chevron hidden),
  drawing a single subtle vertical guide under expanded worktrees so titles keep
  wide horizontal room. Worktree rows keep their branch icon while using muted
  resting ink and subtle inter-worktree top spacing so child session rows stay
  the primary focal layer. When `WorkspaceWorktree.Node` is supplied and
  `WorkspaceTreeOptions.HideWorktreeNodes` is false, a fixed-width muted host
  short-name slot renders immediately before the branch name (ellipsizing longer
  strings and collapsing to zero width when no worktree under a project sets
  `Node`). Non-Git projects mount sessions directly at two levels. Like
  `Sidebar`, set `.Height(...)` on the returned `WorkspaceTree` or `.Grow(1)` it
  within a height-bounded parent so its inner scroll pane remains bounded. When
  the visible row count exceeds `48`, `WorkspaceTree` automatically switches to
  viewport-windowed rendering (6-row overscan) inside the shared scroll pane
  while preserving `RoleTreeItem` semantics, reveal scrolls, and `1..9` jump
  bindings.
- **Single-click fold, double-click rollback, collapsed selection cue and tail workspace entry**: clicking any
  non-empty worktree row folds or expands it just like a project header while
  updating trailing conservation badges (`[active shells] -> [purple workers] ->
  [right-anchored running sessions]`). When `ShowWorktrees` is enabled and a
  collapsed worktree contains the currently selected non-exiting session
  (`containsSelected`), the row displays a subtle selection-tinted surface with
  a 2-DIP leading accent bar in light/dark (or a restrained half-step charcoal
  surface wash in pure black) and emphasized branch text/icon ink. Entering a
  worktree workspace uses double-click (which invokes `OnSelectWorktree` and
  automatically rolls back the first click's fold toggle within `600ms` so
  double-clicking does not accidentally toggle disclosure), a caller-injected
  hover workspace icon placed to the left of the rightmost `+` action, or its
  context menu. Worktree rows aggregate their branch name and applicable rollup
  counts (active shells, plus worker and running counts when folded or peeked)
  into their accessible `Label`; session rows aggregate title, active worker
  count (when enabled), status text, unread and paused flags, and—in flattened
  mode (`ShowWorktrees: false`) only—the standalone worktree branch name.
- **Configurable runtime tags, worker badges, tint intensity, and strict 3-slot alignment**:
  session rows align non-Git sessions to the same vertical axis as Git worktree
  sessions when `ShowWorktrees` is enabled. Trailing indicators occupy three
  right-aligned slots: Slot 1 (`28 DIP`, status dot / hover archive /
  `1–9` jump keycap), Slot 2 (at least `28 DIP` when purple worker badges are
  enabled and either the worker badge or Slot 3 is shown, collapsing to zero
  when `HideWorkerBadges` is true), and Slot 3 (`Agent` / `CLI` runtime tag,
  defaulting to `RuntimeTagHover`, independent of keyboard shortcuts, and never
  replacing purple worker badges). Worktree count rollup columns (`[active
  shells]`, `[purple workers]`, and `[running sessions]`) each use a minimum
  `28 DIP` width when shown or reserved, right-aligned with counts above `9`
  capped at `9+`.
  `BadgeTint` scales pill badge
  saturation between `0%` monochrome and `100%` vivid without altering semantic
  status dots.
- **Symmetric dual spotlight shortcuts (`WorkspaceJumpOptions` & `WorkspaceWorktreePeekOptions`)**:
  - **Session `1–9` jump spotlight (`Jump`, default `Alt`)**: pressing
    window-scoped `Modifier+1..9` jumps immediately; holding `Modifier` for `180ms` reveals
    right-edge `shortcut.Kbd` `1–9` keycaps on visible sessions while dimming
    and desaturating competing pill badges to quiet monochrome gray with zero
    layout shift.
  - **Worktree summary perspective (`WorktreePeek`, default `Alt+Shift`, requires `ShowWorktrees: true`)**:
    holding `Modifier` for `180ms` highlights every worktree row with its folded
    `[>_ N][• N][● N]` summary while dimming and desaturating child sessions
    into a quiet backdrop without collapsing the tree or adding project-level
    rollups.
- **Single `ShowWorktrees` switch**: disabling `ShowWorktrees` flattens Git
  projects cleanly to `Project -> Session` without layout collisions, attaching
  `status.SessionWorktreeBadge` only to standalone (non-primary) worktree
  sessions.
- **Smooth single, atomic, and batch transitions**: Within the `<= 48` visible-row
  threshold, `WorkspaceTree` coordinates group and row transitions so single
  session inserts, atomic worktree + session creation, concurrent multi-item
  batches, archive undo removal, and whole-worktree removal reflow smoothly
  without nested double-collapse. Once visible rows exceed `48` (virtualized
  mode), `AnimateChanges` is automatically suppressed and row updates settle
  immediately.
- **Direct 3-level sibling drag-to-reorder**: supply `OnReorderProject`,
  `OnReorderWorktree`, and/or `OnReorderSession` on `WorkspaceTreeOptions` to
  enable direct whole-row pointer drag-to-reorder without permanent grip icons
  (nil callbacks keep their level non-draggable with zero input overhead).
  Holding briefly or moving slightly gives quiet pre-lift feedback, and
  crossing the `6 DIP` vertical threshold activates dragging while keeping
  single-click selection/disclosure, worktree double-click, hover tail actions,
  and right-click context menus unaffected. Reordering is strictly order-only
  within the same sibling container—projects reorder among projects, worktrees
  reorder within their project (including primary worktrees), and sessions
  reorder within their exact parent worktree (or direct non-Git project) without
  ever re-parenting across containers. Keep container and item IDs non-empty
  and unique within each sibling container (ambiguous empty container or item
  IDs disable drag-to-reorder). During an active drag, the grabbed row or
  expanded project/worktree block elevates into a floating card
  (`tok.Surface.Overlay` with `tok.Selection.Mark` border and
  `tok.Shadow.Floating`, or `tok.Surface.Hover` in pure black) with a grabbing
  cursor while crossed siblings spring out of the way (or shift immediately
  under reduced motion) to expose a recessed landing well (`tok.Surface.Inset`
  fill, `tok.Selection.Border` rim, and a leading `2.5 DIP` `tok.Selection.Mark`
  accent rail respecting LTR and RTL) across both standard and virtualized
  trees, with bounded edge auto-scroll. On drop, release commits only after
  re-validating committed layout visibility, enabled state, parent disclosure,
  and sibling order; accepted moves spring smoothly into place with a brief
  `150ms` `tok.Selection.Mark` drop glow, while declined drops, `Esc`, system
  press cancellation, leaving the window, or `DisableReorder: true` (for
  example while `FilterProjects` reports active filtering) abort or spring back
  cleanly. When `WorkspacePrefs.SwitchToManualSort()` reports a transition into
  `WorkspaceSortManual`, persist the currently displayed sibling session order
  from `WorkspaceFilterState.FilterProjects` back into the authoritative project
  slice before applying `toIndex` so the drop lands at the dragged slot and
  untouched sibling groups keep their displayed order.
- **Assembled sidebar chrome, composable view/filter menu, hover cards, and context menus**:
  `ProjectNavigation-04` wires a compact 4-icon top bar (inline quick search,
  a right-opening `menu.DropdownMenu` view and filter control menu combining
  exclusive sort cascades, searchable 3-level `menu.MenuControlCheckbox`
  filters, dynamic project and display-property `menu.MenuControlVisibility`
  eye toggles, `menu.MenuControlSwitch` toggles, keep-open group header
  `Reset`/`Show all` actions, and one-shot actions including a link to
  `ProjectNavigation-05`, plus new project/session buttons and a slim
  active-filter summary strip that occupies zero height when inactive), 380ms
  slow `SessionHoverCard` / `WorktreeHoverCard` overlays, and right-click
  `WorktreeActionMenu` + `menu.ActionMenu` context menus. Filtering preserves
  matched parent paths, retains disclosure overrides while active, and never
  auto-jumps `SelectedID` when hidden.

## Navigation and list settings

`ProjectNavigation-05` (`project-navigation-settings`, `-page 798`) composes
`ui/settings` grouped cards paired with a live synchronized `WorkspaceTree`
preview and status-dot legend to organize every orthogonal navigation setting:

- **Hierarchy & sorting**: `ShowWorktrees`, `HideWorktreeGuides`, and session
  ordering (`recent`, `name`, `status`).
- **Inline badges & pill tint**: `HideWorkerBadges`, `RuntimeTagMode`, and
  `BadgeTint` follows the appearance default. Use `theme.TintPercent(0)` for monochrome.
- **Semantic status dots (independent of pill tint)**:
  `StatusDotSemantics` (`SessionDotFull` vs `SessionDotFocused`) and
  `StatusDotSaturation` (`SessionDotStandard`, `SessionDotSoft`,
  `SessionDotMonochrome`).
- **Slow hover cards**: enable toggle, warm-handoff pacing, and drag-reorderable
  session metadata fields via `ui/reorderlist`.
- **Dual spotlight shortcuts**: enable toggles and modifier customization for
  both `Jump` (`1–9`) and `WorktreePeek`.

## Worktree and Git action menu

Keep a map of worktree IDs to `*menu.ActionMenuState` per window. The example’s host helper `model.worktreeMenuState(wt.ID)` allocates a missing entry and returns the retained pointer directly.

`WorktreeMenu-01` (`menu-worktree`, `-page 797`) showcases
`sidebar.WorktreeActionMenu`, building on `menu.ActionMenu` with the same
header identity bar, aligned monospace command column, inline disabled reasons,
`Disabled` trigger/context-menu guard (shared with `SessionMenuOptions.Disabled`),
and `600ms` continuous hold-to-confirm danger fill as `SessionMenu-01`:

- **Comparison-base header identity**: `sidebar.WorktreeMenuHeaderDetail`
  summarizes primary checkout status, comparison base (`BaseBranch`),
  ahead/behind commit counts, missing upstream state, working tree cleanliness,
  and lock state directly in the menu header.
- **Three-section capability structure**:
  - **Section 0 (Workspace & daily work)**: open worktree workspace, new
    session, view changes (`git diff`), open terminal, copy path, and optional
    external-app submenu (`ExternalApps`).
  - **Section 1 (Sync & delivery)**: conditional `git commit` when dirty,
    merge into base (`git merge`, omitted on primary checkouts), sync with base
    (`SyncCommand`, default `git rebase`), upstream-aware `Publish branch`
    (`git push -u`) vs `Push branch` (`git push`), Pull Request (guarded until
    upstream is published), and an AI wrap-up/conflict action that requires `OnAction`. Dirty files disable merge and sync. Without a remote, publish, push and pull request actions are omitted.
  - **Section 2 (Standalone lifecycle)**: `Rename branch` (`git branch -m`) and
    `Hold to remove worktree` (`git worktree remove`, `600ms` hold), both
    omitted on primary checkouts. Removal enforces prioritized safety guards
    for locked worktrees, active running sessions, uncommitted dirty files, and
    unmerged commits.

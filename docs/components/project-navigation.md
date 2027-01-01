# Project and session navigation

`Sidebar-10` lives under
**AI Agents & Sessions → Projects & Sessions**. It composes `Sidebar` (`github.com/mira-lake/mila-ui/x/sidebar`), `session.StatusDot` (`github.com/mira-lake/mila-ui/x/session`), `RowAction`, `undobutton.Button` and
`menu.ActionMenu`. Packages under `x/*` are experimental, are not covered by the
stable `ui/*` v1 compatibility commitment, and may change as domain patterns
evolve. It introduces no session-specific tree model. Retain the
nodes, observations, per-object undo states and menu states in the caller's window model.
Create the presentation state when its view first opens and retain it for that
window. The Gallery detail, module and catalog card each own their selection,
scroll position, observations and pending actions. The [Gallery composition](../../internal/gallery/project_navigation.go)
handles archive receipts and row actions. Its [visible conversation list](../../internal/gallery/project_navigation_window.go)
applies the five-row limit to the remaining conversations. Applications can
supply observations from a shared host-owned source.

Supply each conversation's provider mark through `SidebarNode.Icon` or
`WorkspaceSession.ProviderIcon`. The host maps the provider identity to
the same icon it uses in the model selector.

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
In the Gallery, folded projects summarize all remaining conversations, including
those behind Show more. For custom `Sidebar` trees, compute the status before
limiting the list and render it in `Trailing`.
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
Mount the action in the row's `Trailing` callback. Use `OnClick` on the
project action and only `undobutton.Options.OnCommit` on the conversation
action. Pass a function reading `state.Phase() != undobutton.Idle` to
`StyleRowAction` so the action stays visible through the undo and feedback phases.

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

A click starts the existing `undobutton.Button`'s 2.5-second reservoir window. The icon
changes to Undo and its full face fills upward; only another activation of the
button or host `Reset()` cancels. `Escape` does not cancel and propagates
normally. Waiting remains visible after hover ends. Collapsing the project,
scrolling out of view, filtering, hiding the window, disabling the list, or
changing the duration do not cancel a pending undo window; it still commits and
settles on schedule so the row is removed even while folded or scrolled away.
The context menu contains other actions and omits immediate archive.

Keep one `undobutton.State` per original ID and window. In Sidebar-10, call
`model.WatchArchives()` once at the window root, outside the page. The
window keeps the current attempt for each session. After a same-source edit,
call `model.Invalidate()` to retire removed sessions and their menus. Use a
fresh ID for a replacement record and call `model.ReplaceSource(nextNodes)`
when changing sources, even if they share IDs. Call `model.Close()` on retirement.

`OnCommit(ticket)` sends the archive request only after the undo window. Pass a completion
callback to the host helper `requestArchive(originalID, ticket, complete)`.
Deliver the result on the UI thread and call `state.Complete(ticket, err)`.
A false return means the receipt is stale or duplicated. Check that the same
attempt still owns the ID after calling the host or updating a signal.
Call `state.Reset()` to retire an attempt. If its button is offscreen when a
request fails, the host announces the session name and failure once.
Record an accepted success by original ID immediately.
The mounted row becomes inert and shows its check for 600ms. Observe
`state.Settled` with `ui.Watch` to remove the row when feedback finishes.
Also handle unmount during feedback so an accepted archive stays removed.
Publish the removal and fifth-row replacement together. In the Gallery host, a short
`ArchiveReflowUntil` window selects native position transitions for 200ms, with
100ms exit fading. The outgoing face retains its text layout and is inert;
surviving rows move once, and the More control and following project stay put
when a replacement keeps the visible count unchanged. No manual row-height
animation precedes the native removal. Ordinary More/Less and project disclosure
retain their existing collapse transitions after that window. Reduced
motion removes the row immediately after feedback. Failure keeps its row and
allows retry; elapsed time alone never represents success.

The gallery records successful receipts in `Archived` and applies removals
outside row traversal. Pass a reactive signal or getter to `sidebar.Sidebar` to
publish the resulting list.
The reset control restores the example. On an accepted success for the currently
open conversation, clear the selected ID and invoke the host's `requestHome()`.
Pending, canceled, failed and stale results do not navigate. Archiving another
conversation also leaves the current destination alone; check the current ID at
receipt time. The standalone gallery
simulates this home intent without navigating away from the component page.
Unread acknowledgement, execution and authoritative data remain with the caller.
See the [shared undo button contract](button.md#timed-undo-and-reservoir-fill).

## Archived sessions and the recycle bin

Pass a reactive list of `sidebar.ArchivedSession` records to
`sidebar.ArchivedSessionsView(state, entries, options)`. Give each record a
unique ID. Assign a fresh ID when a record changes, for example by including
its revision in the ID. Keep a separate `sidebar.ArchivedSessionsState` per
source, or call `DismissTransient()` before switching sources, even when
both lists are identical. This clears checked rows, closes confirmation,
cancels pending gestures and invalidates receipts. Search, disclosure and
batch mode persist. Temporarily disabling or unmounting the view keeps the
selection for the same source. Call `Invalidate()` after editing `Query` or
`BatchMode` directly and `Close()` when retiring the state.

Choose `sidebar.ArchivedSessionsOptions.Mode` at mount. A nonempty `Title`
overrides the localized heading. Omit `OnDelete` to hide removal actions.

| Mode | Records | What `OnDelete(ids)` requests |
| --- | --- | --- |
| `sidebar.ArchivedSessionsDefault` (zero) | Archived sessions | Permanent deletion |
| `sidebar.ArchivedSessionsMoveToRecycleBin` | Archived sessions | A move to the recycle bin |
| `sidebar.ArchivedSessionsRecycleBin` | Sessions in the recycle bin | Permanent deletion |

Supply `ArchivedAtLabel` and `ArchivedAtOrder` for the time the session
entered that collection. A continuous hold (`ArchivedSessionsOptions.DeleteHold`,
`<= 0` defaults to `DefaultSessionDeleteHoldDuration`) confirms a single removal.
A batch requires dialog confirmation. Publish the resulting entries as
the host finishes each operation. Only the host changes records.

A row or group restore starts an undo window (`ArchivedSessionsOptions.RestoreUndo`,
`<= 0` uses the default) and captures the exact target session records on
`ArchivedSessionsState`. Only another activation of the button or explicit
invalidation cancels; `Escape` propagates normally. Collapsing a group,
scrolling out of view, temporarily disabling the view, unmounting the view for
the same source, or narrowing, emptying, reordering, or adding unrelated or new
members after activation do not cancel an active countdown: the action commits
its click-time member snapshot once and never restores members added later.
A batch restore submits immediately.
In `OnRestore(ids, complete)`, call `complete(err)` once on the UI thread
for the entire request, including synchronous rejection. Pass an error for cancellation or any failed ID.
Pass `nil` only when every ID succeeded. Post background results through
`Window.Update` and keep error details in the host.

The row or group button stays busy until the receipt arrives. Failure
allows retry. Success clears after brief feedback whether the row or view is
mounted or hidden. A change to the target records during a press cancels that
press, including retries, group and batch actions. While mounted, including
after a remount before the deadline, the view invalidates a restore if any
captured record was deleted or changed. `DismissTransient()` and `Close()`
invalidate outstanding attempts and receipts.

If the page is absent at the deadline, the original `OnRestore` receives
the IDs captured at activation. The component cannot inspect an unmounted
page's list. Check all IDs against the original source in the host and
reject stale requests with `complete(err)`. Keep this check independent of
page visibility. Late and duplicate receipts have no effect. The batch toolbar
clears selection on submission and the list reflects partial results. Batch
failures trigger a screen reader announcement.

## Unread independently of execution

The provider glyph turns the shared unread green when the caller supplies
`session.HasUnread(observation.Tone, observation.Unread)`. The example includes
both running/unread and idle/unread conversations. Running, waiting and other
primary status dots keep their existing meanings. Full mode
also shows a green status dot for idle conversations with unread replies. Opening a conversation invokes `confirmOriginalRead(id)`,
including reopening the already-current conversation. The standalone gallery
simulates an immediate accepted read and clears green; running/waiting keep their
primary tones, and the explicit unread tone returns to idle. The read hook
is separate from `OnSelect`, which deduplicates navigation.

A real host confirms that the latest reply is available and actually visible,
then updates the original observation after accepting its read receipt. Merely
assigning SelectedID, hovering, folding, opening More/Less or undoing an archive
does not call this hook. An unavailable or rejected read keeps unread.

Capture `tokens := theme.TokensOf()` at mount. In the nodes getter passed to
`sidebar.Sidebar`, read the unread observation and set `SidebarNode.IconColor` to
`session.UnreadColor(*tokens.Get())` for unread conversations.
Leave `IconColor` at its zero value for ordinary row ink. This follows theme
changes and keeps shared SVGs read-only.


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
are inert, while active undo countdowns continue on their `State` and settle
even while folded.
Reduced motion shows the new list immediately. This is a local disclosure;
loading, ordering, filtering and paging external data remain caller-owned.

The composition retains `Scroll` with its caller-owned model and supplies it to
the native scroller. Create it once with `ui.NewScrollState()`. Updating
unread or primary observations preserves the list order and viewport.
Returning to a mounted list uses that same scroll state. Removal still performs
normal native reflow and clamps only when the remaining content is shorter.

## Rendering cost

The composition keeps scroll and selection state with the host. Offscreen rows can leave the native tree while their data stays available. The [project navigation benchmarks](../../internal/gallery/project_navigation_performance_test.go) exercise rendering and filtering. See [animation pacing](../architecture/performance.md#animation-pacing) for continuously animated rows.

## Navigation row elements

`Session-03` isolates the trailing badge rules for worktree container rows and persistent
session rows before combining them with hover cards:

- Worktree rows follow information conservation across collapsed and expanded
  states using uniform count badges (`session.ShellBadge`,
  `session.WorkerBadge`, `session.RunningBadge`):
  - **Collapsed**: trailing counts render left-to-right from rarest to most
    frequent (`[active shells] -> [purple workers] -> [right-anchored running sessions]`),
    omitting zeros so rare active shells never shift frequent states and
    aligning column-for-column with session rows (`[Agent/CLI] -> [purple workers] -> [status dot]`).
    When a collapsed worktree contains unread replies, its leading branch icon
    also lights up with `session.UnreadInk` without adding trailing markers.
  - **Expanded**: running sessions, active workers, and unread cues appear on child rows
    underneath, leaving only short-lived active shell counts (if any) on the
    worktree row. Idle worktrees without active shells remain completely clear.

## Session and worktree hover cards

`Sidebar-11` showcases `sidebar.SessionHoverCard` and `sidebar.WorktreeHoverCard` on clean minimal
triggers, composing `hovercard.HoverCard` with the shared
`hovercard.SlowOpenDelay` (`380ms`) cold dwell and `hovercard.SlowWarmDelay`
(`80ms`) warm-handoff debounce so pointer sweeps across dense navigation rows
do not flash heavy overlays.

- `sidebar.SessionHoverCard` groups identity (`Program`, `ProgramIcon`, `Title`, `WorktreeBranch`) and status (`Status`, `StatusSummary`), caller-ordered
  metadata `Fields`, `Workers` (up to four active or recent subagent rows), and a summary of `ActiveWorkers` and `FamilyWorkers`. Unread
  replies and `QueuePaused` can appear alongside execution status. Supply
  `OnOpenFamily` to let users open the collaboration panel. Pin, rename and
  archive stay in the row menu.
- `sidebar.WorktreeHoverCard` shows branch sync (`SyncSummary`), uncommitted changes (`Clean`, `ChangeSummary` overriding the default summary for either `Clean` state), session
  counts (`SessionCount`, `RunningCount`), `ActiveShells`, and the host (`Node`) and `Path`. The card shows the total
  session count and adds the running count when positive. A session waiting
  for input can have no running work.
- `sidebar.SessionHoverCardContent` and `sidebar.WorktreeHoverCardContent` expose
  the inner card layouts for settings previews or custom containers. Both
  `SessionHoverCardOptions.Placement` and `WorktreeHoverCardOptions.Placement`
  use `hovercard.Placement`, whose zero value (`hovercard.PlacementAuto`)
  defaults to `hovercard.EndStart`.

## Worktree and session tree

Use `sidebar.WorkspaceTree` for both fixed and live project trees (pass a slice,
getter function, signal, or memo for `projects`, and a `prop.Text` getter for
`SelectedID`). Create the model with `NewModel(projects)`. Publish replacements
with `Projects.Set(next)` or call `Projects.Notify()` after editing the retained
slice in place. Wrap `WorkspaceTree` in `ui.DynamicOn` when switching to an
independent workspace that may reuse row IDs.

```go
package workspace

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

type Model struct {
	State    sidebar.WorkspaceState
	Projects *ui.Signal[[]sidebar.WorkspaceProject]
	Selected *ui.Signal[string]
}

func NewModel(projects []sidebar.WorkspaceProject) *Model {
	return &Model{
		Projects: ui.NewSignalFunc(projects, nil),
		Selected: ui.NewSignal(""),
	}
}

func (m *Model) View() {
	sidebar.WorkspaceTree(&m.State, m.Projects, sidebar.WorkspaceTreeOptions{
		Label:           prop.Str("Projects"),
		ShowWorktrees:   true,
		SelectedID:      m.Selected.Get,
		OnSelectSession: func(_, _, id string) { m.Selected.Set(id) },
	}).Style(s.Height(360))
}
```

Project and worktree disclosures write through `Open` when supplied or update
`Expanded` on the retained slice element. Use `WorkspaceTreeOptions.OnProjectToggle`
and `OnWorktreeToggle` to persist pointer and keyboard changes immediately.

The tree prefixes row keys with `p:`, `w:` and `s:`. Keep project IDs unique.
Selection uses raw IDs. Pair `SelectedID` with `SelectedProjectID` when projects
reuse IDs, and keep selectable IDs distinct within the selection scope.

Call `WorkspaceState.Reveal(sidebar.WorkspaceTarget{SessionID: id})` to show
a session once. Supply `ProjectID` and/or `WorktreeID` to disambiguate repeated
session IDs. The deepest nonempty field determines the row. Omit `SessionID`
to target a worktree, or supply only `ProjectID` to show a project. Reveal
expands only ancestors. A collapsed target stays collapsed. With
`ShowWorktrees: false`, a worktree can still scope a session but has no row
of its own. Empty, missing, exiting and ambiguous targets clear any sweep
without scrolling or changing disclosure.

`RevealHighlight` (`prop.True` or a `func() bool` getter) adds a 520 ms
paint-only sweep to the target row. Reduced motion, disabled state, an inactive
or hidden window, and missing or filtered targets suppress the sweep.

Store sort, filter, visibility, display and collapse settings in
`sidebar.WorkspacePrefs`. Its zero value includes all statuses, runtimes and
projects, enables the default display options, sorts by recency and expands
the section. It marshals to `{}`. Pass `Prefs` and `OnPrefsChange` on both
`WorkspaceSectionBarOptions` and `WorkspaceEmptyFilterOptions`.

Project visibility is a separate preference. Hiding a project leaves the
session filter count unchanged. `ClearFilters` keeps hidden projects, sort
order, display settings and section collapse. `ResetView` also restores
project visibility.

Supply the full project list before filtering through
`WorkspaceEmptyFilterOptions.Projects`. When every listed project is hidden,
the footer can show them again without clearing search, session filters or
visibility choices for projects outside that list. It calls `OnPrefsChange`
on restore and reserves `OnClear` for clearing filters or leaving priority
mode. Without the list, the footer can restore all saved projects when
visibility is the only restriction.

Keep temporary search, menu and disclosure overrides in
`sidebar.WorkspaceFilterState`. Call its `Track()` method in the tree source
before `FilterProjects` to follow toolbar changes. After direct host edits
to search or preference fields, call `Invalidate()` on the filter state.

Enable `WorkspaceDisplayControls.RevealHighlight` in
`WorkspaceSectionBarOptions.DisplayControls` to expose the localized
**Link reveal highlight** switch in View Options. It updates
`WorkspacePrefs.DisableReveal` and participates in view reset detection
without changing the Visibility submenu count.

Set `WorkspaceSectionBarOptions.Collapsible` to make the whole header toggle
`WorkspacePrefs.SectionCollapsed` and fire `OnPrefsChange`. The expanded
header reveals its chevron on hover. The collapsed header shows the chevron
and item count. Set `OnManage` and `ManageLabel` for a management action on
hover. Resting toolbar icons use `Text.Faint`. Set `HideSearchButton: true` to omit the inline search toggle when an outer toolbar owns search. For optional toolbar and view-menu entries, `OnNewProject`, `OnNewSession`, `OnMarkAllRead`, and `OnOpenSettings` hide or omit their entries when `nil`. By contrast, `OnViewReset`, `OnClearFilters`, and `OnSearchDismissed` are optional post-action notifications invoked after the bar resets view/filters, clears filters, or dismisses inline search via `Escape` (their built-in actions still run when `nil`).

`AttentionCount` and `CollapsedCount` are optional `func() int` getters. A nil
getter computes the count automatically. A negative return value hides the count.
Only positive attention counts add a numeric suffix. For `CollapsedCount`,
returning `0` displays zero and positive values display the supplied count.

Row and tail callbacks mount once per row. Bind changing overlay data by
object ID and attach each menu or hover card to the supplied row element.
Build tail actions with `sidebar.RowAction` or `sidebar.StyleRowAction`.
`OnSessionTail` returns the initial active flag. Supply `SessionTailActive`
to read live action state and keep the status slot clear while the action is
busy. Flattened Git sessions retain their owning worktree pointer and ID.
Direct project sessions receive nil and the empty worktree ID.

`WorkspaceTree-01` composes `sidebar.WorkspaceTree` to demonstrate the full project, worktree, and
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
  `Node`). Non-Git projects mount sessions directly at two levels. Give
  the tree a fixed height with `.Style(s.Height(360))` or use `.Style(s.Grow(1))`
  within a height-bounded parent to bound the inner scroll pane. When
  the visible row count exceeds `48`, `WorkspaceTree` automatically switches to
  viewport-windowed rendering (6-row overscan) inside the shared scroll pane
  while preserving `RoleTreeItem` semantics, reveal scrolls, and `1..9` jump
  bindings.
- **Single-click fold, double-click rollback, collapsed selection cue and tail workspace entry**: clicking any
  non-empty worktree row folds or expands it while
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
  context menu. A worktree's accessible label includes its branch and active
  shells. Folding the worktree or holding the peek shortcut adds active worker
  and running session counts. Session labels include the title, active worker
  count (when enabled), status, unread and paused flags, and the standalone
  branch name in flat mode (`ShowWorktrees: false`).
- **Unread replies** stay on the session icon until its parent folds. A folded
  worktree highlights its branch icon and announces unread replies. A folded
  project highlights its folder or custom icon independently of the trailing
  dot. Exiting sessions are excluded. The cue uses `session.UnreadInk` and
  `StatusDotSaturation`, with title emphasis in monochrome. It survives hover,
  selection, scrolling and keyboard hints. Folding and expanding preserve the
  host's read state.
- **Folded projects** show and announce only the most urgent session status
  across the filtered project, including all worktrees. Waiting or errors take
  priority over running sessions or active workers, followed by unread replies.
  The dot yields to the project action on hover or keyboard focus and disappears
  on expansion. In `session.DotMinimal`, unread alone marks only the leading icon.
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
  - **Session `1–9` jump spotlight (`Jump.Enabled`, default modifier `Alt`)**: pressing
    window-scoped `Modifier+1..9` jumps immediately; holding `Modifier` for `180ms` reveals
    right-edge `shortcut.Kbd` `1–9` keycaps on visible sessions while dimming
    and desaturating competing pill badges to quiet monochrome gray with zero
    layout shift.
  - **Worktree summary perspective (`WorktreePeek.Enabled`, default modifier `Alt+Shift`, requires `ShowWorktrees: true`)**:
    holding `Modifier` for `180ms` highlights every worktree row with its folded
    `[>_ N][• N][● N]` summary while dimming and desaturating child sessions
    into a quiet backdrop without collapsing the tree or adding project-level
    rollups.
- **Single `ShowWorktrees` switch**: disabling `ShowWorktrees` flattens Git
  projects cleanly to `Project -> Session` without layout collisions, attaching
  `session.WorktreeBadge` only to standalone (non-primary) worktree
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
  press cancellation, leaving the window, or `DisableReorder: prop.True` (for
  example while `FilterProjects` reports active filtering) abort or spring back
  cleanly. When `WorkspacePrefs.SwitchToManualSort()` reports a transition into
  `WorkspaceSortManual`, persist the currently displayed sibling session order
  from `WorkspaceFilterState.FilterProjects` back into the authoritative project
  slice before applying `toIndex` so the drop lands at the dragged slot and
  untouched sibling groups keep their displayed order.
- **Assembled sidebar chrome, composable view/filter menu, hover cards, and context menus**:
  `WorkspaceTree-01` wires a compact 4-icon top bar (inline quick search,
  a right-opening `menu.DropdownMenu` view and filter control menu combining
  exclusive sort cascades, searchable 3-level `menu.ControlCheckbox`
  filters, dynamic project and display-property `menu.ControlVisibility`
  eye toggles, `menu.ControlSwitch` toggles, keep-open group header
  `Reset`/`Show all` actions, and one-shot actions including a link to
  `WorkspaceTree-02`, plus new project/session buttons and a slim
  active-filter summary strip that occupies zero height when inactive), 380ms
  slow `SessionHoverCard` / `WorktreeHoverCard` overlays, and right-click
  `WorktreeActionMenu` + `menu.ActionMenu` context menus. Filtering preserves
  matched parent paths, retains disclosure overrides while active, and never
  auto-jumps `SelectedID` when hidden. When you open a different session
  from search, the example reveals its path once after search and any
  temporary facet or attention filters are cleared. Cancelling a search
  without changing sessions preserves the previous disclosure state.

## Navigation and list settings

`WorkspaceTree-02` pairs five groups of `ui/settings` controls with a live `sidebar.WorkspaceTree`. At a
content width of 840 DIP or more, the settings scroll beside the preview.
Narrow layouts use `settings.PinnedStage` and let users switch between the
tree and details. Hovering, tabbing to a control or editing a value updates
the preview. Moving into the tree returns control to the list. The example
keeps its settings and selection separate from `WorkspaceTree-01`.

- **Hierarchy and sorting** cover `ShowWorktrees`, `HideWorktreeGuides`,
  `HideWorktreeNodes` and session order (`recent`, `name`, `status`).
- **Row details and color** use `HideWorkerBadges`, `RuntimeTagMode` and
  `BadgeTint`. The default tint follows the appearance. Use
  `theme.TintPercent(0)` for monochrome badges.
- **Status dots** use
  `StatusDotSemantics` (`session.DotFull` or `session.DotMinimal`) and
  `StatusDotSaturation` (`session.DotStandard`, `session.DotSoft`,
  `session.DotMonochrome`). Minimal keeps resting rows clear and signals
  running subagents even when active subagent counts are hidden. The provider icon
  signals unread replies. In monochrome or without an icon, unread titles
  carry a stronger weight.
- **Slow hover cards** support changing the delay between rows and
  reordering fields with `ui/reorderlist`. The preview shows the edited
  field above the card, including when that field is below the fold.
- **Shortcut previews** let users choose modifiers for `Jump` (`1–9`) and
  `WorktreePeek`. Switching a modifier or restoring defaults updates the
  preview controls as well as the shortcuts.

## Worktree and Git action menu

Keep a map of worktree IDs to `*menu.ActionMenuState` per window. The example’s
host helper `model.worktreeMenuState(wt.ID)` allocates a missing entry and
returns the retained pointer directly. For changing branch details or
capabilities, pass reactive getters in `WorktreeMenuOptions` (`BaseBranch`, `Ahead`, `Behind`, `DirtyFiles`, `UnmergedCommits`, `RunningSessions`, `HasRemote`, `HasUpstream`, `PullRequestLabel`, plus `ExtraActions` to append caller actions) to
`sidebar.WorktreeActionMenu` (and use `SessionMenuOptions.AllowedActions` to restrict built-in session menu items or `SessionMenuOptions.ExtraActions` to append caller actions). Pass the row element as the context target. Call
`state.Dismiss()` to close a menu and clear pending
confirmations.

`WorktreeActionMenu-01` showcases `sidebar.WorktreeActionMenu`, building on `menu.ActionMenu` with the same
header identity bar, aligned monospace command column, inline disabled reasons,
chained `.Disabled(...)` trigger/context-menu guard (shared with
`sidebar.SessionActionMenu`), and `600ms` continuous hold-to-confirm danger fill
as `ActionMenu-03`. The trailing icon distinguishes Git commands from host
actions. A submenu keeps its disclosure arrow.

`sidebar.WorktreeMenuHeaderDetail` summarizes the primary checkout, comparison
base, ahead and behind counts, missing upstream, local changes, and lock state.
The menu groups actions into four sections, omitting any empty sections.

- **Section 0** opens the workspace, starts a session, opens a terminal, copies
  the path, or launches an app from the optional `ExternalApps` submenu.
- **Section 1** starts with `git diff`. Local changes add `git commit` and
  disable merge and sync. Only standalone checkouts offer `git merge`.
  Sync displays `git pull` for a primary checkout tracking a remote branch
  and `git rebase` otherwise. Set `SyncCommand` to match the host's operation.
  With a remote, users can publish (`git push -u`) or push (`git push`).
- **Section 2** offers a pull request when a remote exists and an AI action
  for finishing work or resolving conflicts. A pull request needs an upstream.
- **Section 3** lets users rename the branch (`git branch -m`) or hold for
  600 ms to remove a standalone checkout (`git worktree remove`). Primary
  checkouts omit both actions. Locks, running sessions, local changes, and
  unmerged commits block removal in that order of priority.

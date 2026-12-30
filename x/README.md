# Experimental Packages (`x/*`)

The `x/` tree holds experimental domain components and application shells built on top of Mila UI's stable `ui/*` primitives.

## Stability Policy

Packages under `github.com/mira-lake/mila-ui/x/<pkg>` are **experimental** and are **not** covered by the stable `ui/*` v1 compatibility commitment. Exported types, option fields, function signatures, and package boundaries in `x/*` may evolve as application-level patterns mature.

## Dependency Rules

- `x/*` packages may import stable `ui/*` packages, shared `internal/uishared/*` and `internal/uikernel/*` layers, and explicitly declared `x/*` dependencies.
- Inter-package edges inside `x/*` must form a declared, acyclic directed graph (DAG).
- Stable `ui/*` packages and shared internal layers must **never** import `x/*`.

## Packages

### Base Layer

- `x/changespanel` — Multi-file diff stream, revision-bound review tracking, inline review notes, and standalone diff view.
- `x/contextmeter` — Context capacity, usage breakdowns, and compaction controls.
- `x/filepanel` — Workspace file browser, multi-file editor tabs, and standalone single-file view.
- `x/goal` — Goal status and progress popovers with host-owned actions.
- `x/inlineedit` — Selection-anchored AI rewrite controls with host-owned requests and acceptance.
- `x/machineview` — Collapsible multi-machine service status overview panels and rollups.
- `x/messagenav` — Conversation turn/chapter rails, search, and anchored source directory.
- `x/modelpicker` — Model selection panels, popovers, and reasoning effort sliders.
- `x/quotapool` — Subscription quota pool indicators, workbench rails, and detail cards.
- `x/sendbutton` — Fixed-footprint send/submitting/stop action button.
- `x/session` — Session status dots, program tags, runtime tags, worker/worktree badges, and shared collaboration enums.
- `x/shell` — Multi-region workbench shell layout with optional full-width title bar, navigation rail, collapsible navigation and tool panes, and floating cards.
- `x/speechbubble` — Message surfaces with complete-content disclosure, inline tags, aligned actions, and image/file attachments.
- `x/taskmonitor` — Background task monitoring popovers and collapsible panels.
- `x/todo` — External three-state AI plan popovers, inline lists, and segmented status rails.
- `x/toolcall` — Tool invocation rows, chronological execution groups with category filters, and conversation recap cards.
- `x/turnchanges` — Read-only end-of-turn file-change summary cards with aggregated counts, kind markers, overflow folding, and inline read-only diff previews.
- `x/working` — Animated execution orbs, activity rings, and status bars.

### Dependent Layer

- `x/approval` (`x/toolcall`) — Review a request, inspect its details and send a choice to the host.
- `x/composer` (`x/contextmeter`, `x/modelpicker`, `x/sendbutton`) — Native AI message composer shell with completion, attachments, queueing, and toolbar controls.
- `x/planreview` (`x/toolcall`) — Editable Markdown plan reviews, quoted comments and version-bound decisions.
- `x/sessioncanvas` (`x/session`, `x/speechbubble`, `x/todo`) — Session reading and virtualized canvases, streaming replies, launch dissolve, floating companion panes, environment footer, and cache policy control.
- `x/sidebar` (`x/session`) — Workspace navigation trees, collapsible rails, and archived session views.
- `x/taskcard` (`x/session`, `x/toolcall`) — Delegated task attempt cards and dispatch trace indicators.
- `x/threadpanel` (`x/session`) — Desktop session overview, Git, artifacts, and collaboration inspector panels plus shared panel header and feedback chrome.

---
packages: ["ui/taskmonitor"]
---

# Task Monitor (`ui/taskmonitor`)

Synchronized background job inspector in two forms: a compact upward toolbar trigger (`taskmonitor.Popover`) and a three-stage collapsible sidebar section (`taskmonitor.Panel`) over host-owned `[]taskmonitor.Task` snapshots.

## Use / Do Not Use

- Use `taskmonitor.Popover` in composer toolbars or status rails for on-demand background job inspection with tabular count badges.
- Use `taskmonitor.Panel` (with `Options.Flat: true` for stacked sidebars) for an inline collapsible list with compact scrolling (`CompactMaxHeight`, default 212 DIPs) and full-height expansion.
- Do not use `ui/taskmonitor` to run shell commands, poll processes, or measure elapsed wall time; the host supplies `Task.Status` and formatted `Task.Elapsed`.
- Do not use `ui/taskmonitor` for delegated agents, conversation cards, or finite step plans; use `ui/threadpanel`, `ui/taskcard`, `ui/checklist`, or `ui/stepper`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/taskmonitor`.
- Primary calls: `taskmonitor.Popover(state, opts)` and `taskmonitor.Panel(state, opts)` with `*taskmonitor.State`, `taskmonitor.Options`, `taskmonitor.Task`.
- State methods: `State.Open()`, `State.SetOpen(open)`, `State.Close()`, `State.Expanded()`, `State.SetExpanded(expanded)`, `State.FullHeight()`, `State.SetFullHeight(full)`.
- Enums: `taskmonitor.TaskKind` (`taskmonitor.TaskCommand`, `taskmonitor.TaskBuild`, `taskmonitor.TaskSchedule`) and `taskmonitor.TaskStatus` (`taskmonitor.TaskRunning`, `taskmonitor.TaskWaiting`, `taskmonitor.TaskCompleted`, `taskmonitor.TaskFailed`, `taskmonitor.TaskCanceled`).
- Forms: `TaskMonitor-01` (Background Task Monitor: synchronized toolbar `Popover` and flat/framed `Panel` with status grouping and row quick actions).

## State, Identity & Host Ownership

- Chain `.Key(...)` on `taskmonitor.Popover` and `taskmonitor.Panel` among siblings and retain one `*taskmonitor.State` per surface and window (zero value starts `Panel` expanded in compact scroll mode unless `State.SetExpanded(false)` was called beforehand; `Open()`, `Expanded()`, and `FullHeight()` track changes inside reactive bindings). Use `Options.StateFunc` to switch owners reactively; a `nil` state without a getter renders nothing.
- Use reactive `*Func` fields on `Options` (`TasksFunc`, `TitleFunc`, `HideWhenEmptyFunc`, `CompactMaxHeightFunc`, `ReduceMotionFunc`, `OnOpenFunc`, `OnStopFunc`, `OnDismissFunc`, `OnClearFinishedFunc`, `OnExpandAllFunc`) to publish live updates or revoke row callbacks without rebuilding.
- Call `State.Close()` to dismiss an open `Popover` programmatically (for example when retiring or switching host views); disabling, hiding, or unmounting the trigger also closes the popover.
- The host owns `Options.Tasks` and mutates job state in `OnOpen(id)`, `OnStop(id)`, `OnDismiss(id)`, `OnClearFinished()`, and `OnExpandAll()`.

## Key Contracts & Pitfalls

- Rows sort stably by operational priority (`TaskRunning` → `TaskWaiting` → `TaskFailed` → `TaskCompleted` → `TaskCanceled`), preserving caller slice order within each status group.
- Per-row quick actions appear on hover or keyboard `FocusWithin` gated by `Task.CanOpen`, `Task.CanStop`, and `Task.CanDismiss` together with matching callbacks on `Options` (or `OnOpenFunc`/`OnStopFunc`/`OnDismissFunc`).
- Closed popovers build zero task rows; setting `Options.HideWhenEmpty` / `HideWhenEmptyFunc` to true collapses `State.Open` and omits the trigger element whenever `Tasks` is empty.
- Give every `Task` a nonempty unique `ID` so hover reveals, scroll stability, and per-row action callbacks target the right job across live `TasksFunc` updates.

## Related & Next Hop

- AI composer and utility tray integration: [composer.md](composer.md)
- Conversation dispatch cards: [task-card.md](task-card.md)
- AI workflow patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)

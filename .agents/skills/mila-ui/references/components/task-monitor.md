---
packages: ["x/taskmonitor"]
---

# Task Monitor (`x/taskmonitor`)

Experimental synchronized background task and background process inspector in two forms: a compact upward toolbar trigger (`taskmonitor.Popover`) and a three-stage collapsible sidebar section (`taskmonitor.Panel`) over host-owned `[]taskmonitor.Task` snapshots.

## Use / Do Not Use

- Use `taskmonitor.Popover` in composer working bars or status rails for on-demand background process (`Options.ProcessMode: true`) or generic background job (`Options.ProcessMode: false`) inspection with tabular count badges.
- Use `taskmonitor.Panel` (with `Options.Flat: true` for stacked sidebars) for an inline collapsible list with compact scrolling (`CompactMaxHeight`, default 212 DIPs) and full-height expansion.
- Do not use `x/taskmonitor` to spawn or poll OS processes, infer liveness, or measure elapsed wall time; the host supplies `Task.Status`, `Task.Elapsed`, and action callbacks.
- Do not use `x/taskmonitor` for delegated subagents, queued user messages, conversation cards, or finite step plans; use `x/threadpanel`, `x/composer`, `x/taskcard`, `x/todo`, `ui/checklist`, or `ui/stepper`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/x/taskmonitor` (experimental `x/*` package; plus `github.com/mira-lake/mila-ui/ui/prop` for `prop.Text`).
- Primary calls: `taskmonitor.Popover(state, tasks, o)` and `taskmonitor.Panel(state, tasks, o)` (both generic over `V ui.ListValue[Task]`, accepting a slice, getter function, signal, or memo) with `*taskmonitor.State`, `taskmonitor.Options`, `taskmonitor.Task`.
- State methods: `State.Open()`, `State.SetOpen(open)`, `State.Dismiss()`, `State.Expanded()`, `State.SetExpanded(expanded)`, `State.FullHeight()`, `State.SetFullHeight(full)`.
- Enums: `taskmonitor.TaskKind` (`taskmonitor.TaskCommand`, `taskmonitor.TaskBuild`, `taskmonitor.TaskSchedule`) and `taskmonitor.TaskStatus` (`taskmonitor.TaskRunning`, `taskmonitor.TaskWaiting`, `taskmonitor.TaskCompleted`, `taskmonitor.TaskFailed`, `taskmonitor.TaskCanceled`, `taskmonitor.TaskUnknown`).
- Forms: `TaskMonitor-01` (Background processes: synchronized working-bar `Popover` and flat/framed `Panel` with `Options.ProcessMode: true`, status grouping, and row quick actions).

## State, Identity & Host Ownership

- Chain `.Key(...)` on `taskmonitor.Popover` and `taskmonitor.Panel` among siblings and retain one `*taskmonitor.State` per surface and window (zero value starts `Panel` expanded in compact scroll mode unless `State.SetExpanded(false)` was called beforehand; `Open()`, `Expanded()`, and `FullHeight()` track changes inside reactive bindings). Passing a `nil` state renders nothing; wrap in `ui.DynamicOn` to switch state owners or static options (`ProcessMode`, `HideWhenEmpty`, `Flat`, `CompactMaxHeight`).
- `Options.Title` is `prop.Text` (`prop.Str` or `func() string`), while `ProcessMode`, `HideWhenEmpty`, `PreferAboveCompact`, `Flat`, `CompactMaxHeight`, and action callbacks are mount-time static. Chain native `.Disabled(...)` on the returned `ui.Element` to disable controls, and configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- No public `Close()` method exists on `x/taskmonitor`. Call `State.Dismiss()` to close an open `Popover` programmatically while keeping the state reusable; disabling, hiding, or unmounting the trigger also closes the popover.
- The host owns `tasks` and mutates item state in `OnOpen(id)`, `OnStop(id)`, `OnDismiss(id)`, `OnClearFinished()`, and `OnExpandAll()`.

## Key Contracts & Pitfalls

- Rows sort stably by operational priority (`TaskRunning` → `TaskWaiting` → `TaskUnknown` → `TaskFailed` → `TaskCompleted` → `TaskCanceled`), preserving caller slice order within each status group.
- With `Options.ProcessMode: true`, default copy switches to background processes, the `Popover` badge counts only confirmed `TaskRunning` items and omits any number at zero (never falling back to failed, waiting, or total counts), finished and unknown records remain inspectable, and `OnStop` applies only to `TaskRunning` items. Default `ProcessMode: false` preserves generic task wording and fallback badge counts.
- `TaskUnknown` represents a host-disconnected or unconfirmed state: it is neither running nor finished, renders an explicit unknown-status readout without stale elapsed text, and never allows `OnStop`, `OnDismiss`, or `OnClearFinished` (while still permitting `OnOpen` when `CanOpen` is true).
- Per-row quick actions appear on hover or keyboard `FocusWithin` gated by `Task.CanOpen`, `Task.CanStop`, and `Task.CanDismiss` together with matching callbacks on `Options`.
- Closed popovers build zero task rows; setting `Options.HideWhenEmpty: true` collapses `State.Open` and omits the trigger element whenever `tasks` is empty.
- Give every `Task` a nonempty unique `ID` so hover reveals, scroll stability, and per-row action callbacks target the right item across live `tasks` updates.

## Related & Next Hop

- AI composer and utility tray integration: [composer.md](composer.md)
- Conversation dispatch cards: [task-card.md](task-card.md)
- AI workflow patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)

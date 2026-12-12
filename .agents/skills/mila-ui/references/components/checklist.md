---
packages: ["ui/checklist"]
---

# Checklist & Todo (`ui/checklist`)

Caller-owned task checklists with per-row action buttons (`TaskChecklist`) and external AI plan readouts (`TodoList`, `TodoPopover`, `TodoRail`).

## Use / Do Not Use

- Use `checklist.TaskChecklist` for small finite task lists with status markers (`status.State`), optional details, explicit completion counts, and per-item host action buttons.
- Use `checklist.TodoPopover`, `checklist.TodoList`, and `checklist.TodoRail` to display an external agent or host plan without mutating plan state inside the widget.
- Do not use `checklist.TaskChecklist` for large unbounded histories; every supplied item is built eagerly (use `ui/list` or `ui/table` for virtualized streams).
- Do not use `ui/checklist` for interactive multi-select forms; use [checkbox.md](checkbox.md).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/checklist`.
- Primary calls: `checklist.TaskChecklist(o)`, `checklist.TodoList(o)`, `checklist.TodoPopover(st, o)`, and `checklist.TodoRail(o)`.
- State & structs/enums: `checklist.NewTodoState()`, `checklist.TodoState` (`IsOpen()`, `SetOpen(open)`, `Close()`), `checklist.TaskChecklistOptions`, `checklist.TaskChecklistItem`, `checklist.TodoOptions`, `checklist.TodoItem`, and `checklist.TodoStatus` (`checklist.TodoPending`, `checklist.TodoInProgress`, `checklist.TodoCompleted`).
- Forms: `TaskChecklist-01` (status markers and actions) and `TodoList-01` (AI Todo popover and status rail).

## State, Identity & Host Ownership

- Keep every `TaskChecklistItem.ID` and `TodoItem.ID` unique and stable across `ItemsFunc` updates; for reorderable checklist groups, use `ui.For` over stable group IDs (and chain `.Key(...)` on `TaskChecklist`/`TodoPopover` among siblings when needed).
- Retain one `*checklist.TodoState` per `TodoPopover` and window (zero value ready; holds only popup visibility and scroll position, never tasks). Use `TodoOptions.StateFunc` to switch state owners reactively; a `nil` state without a getter builds nothing, and a getter returning `nil` hides the trigger.
- Use reactive `*Func` overrides (`TitleFunc`, `DescriptionFunc`, `ItemsFunc`, `ShowSummaryFunc`, `ReduceMotionFunc`, `OnActionFunc` on `TaskChecklistOptions`; `StateFunc`, `TitleFunc`, `ItemsFunc`, `LoadingFunc`, `DisabledFunc`, `HideCountFunc`, `ReduceMotionFunc` on `TodoOptions`) for live updates without rebuilding.
- Call `checklist.TodoState.Close()` to dismiss the to-do popover when retiring its owner; disabling or unmounting the trigger also dismisses the panel.
- The host owns all task items, display order, status updates, and side effects in `TaskChecklistOptions.OnAction` / `OnActionFunc`.

## Key Contracts & Pitfalls

- `TaskChecklistOptions.ShowSummary` counts only explicit `Done` items present in `Items`, never inferred totals or server counts; an `ActionLabel` without `OnAction` (or `OnActionFunc` returning `nil`) renders a disabled button.
- `TodoOptions.Loading` / `LoadingFunc` signals that a plan update is arriving while leaving existing `Items` readable; `TodoItem.ActiveTitle` optionally overrides `TodoItem.Title` while `TodoStatus` is `checklist.TodoInProgress`.
- Unrecognized `TodoStatus` values render an unknown state and never count toward completion; `TodoOptions.HideCount` switches `TodoPopover` to a 24x24 icon-only trigger while keeping the full count in tooltip and accessibility text.
- `TodoPopover` prefers opening below the trigger and flips above if space is tight, building zero task rows while closed; `Escape` and explicit close restore trigger focus.

## Related & Next Hop

- [Stepper](stepper.md) owns the live task plan in `TaskChecklist-02`.

- AI workbench and task tracking patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Collection and status primitives: [patterns-data.md](../patterns-data.md)

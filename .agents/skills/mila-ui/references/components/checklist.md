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
- Primary calls: `checklist.TaskChecklist(c, o)`, `checklist.TodoList(c, o)`, `checklist.TodoPopover(c, s, o)`, and `checklist.TodoRail(c, o)`.
- Structs & enums: `checklist.TaskChecklistOptions`, `checklist.TaskChecklistItem`, `checklist.TodoOptions`, `checklist.TodoItem`, `checklist.TodoState`, and `checklist.TodoStatus` (`checklist.TodoPending`, `checklist.TodoInProgress`, `checklist.TodoCompleted`).
- Forms: `TaskChecklist-01` (task checklist with status markers and actions) and `TodoList-01` (AI Todo popover and status rail).

## State, Identity & Host Ownership

- Key `checklist.TaskChecklist` and `checklist.TodoPopover` with `c.Key(...)` and keep every `TaskChecklistItem.ID` and `TodoItem.ID` unique and stable.
- Retain one `*checklist.TodoState` per `TodoPopover` and window (holds only popup visibility and scroll position, never tasks).
- No public `Close()` method exists on `ui/checklist`; unmount cleanup runs automatically.
- The host owns all task items, display order, status updates, and side effects in `TaskChecklistOptions.OnAction`.

## Key Contracts & Pitfalls

- `TaskChecklistOptions.ShowSummary` counts only explicit `Done` items present in `Items`, never inferred totals or server counts; an `ActionLabel` without `TaskChecklistOptions.OnAction` renders a disabled button.
- `TodoOptions.Loading` signals that a plan update is arriving while leaving existing `Items` readable; `TodoItem.ActiveTitle` optionally overrides `TodoItem.Title` while `TodoStatus` is `checklist.TodoInProgress`.
- Unrecognized `TodoStatus` values render an unknown state and never count toward completion; `TodoOptions.HideCount` switches `TodoPopover` to a 24x24 icon-only trigger while keeping the full count in tooltip and accessibility text.
- `TodoPopover` prefers opening above the trigger and flips if space is tight, building zero task rows while closed; `Escape` and explicit close restore trigger focus.

## Related & Next Hop

- AI workbench and task tracking patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Collection and status primitives: [patterns-data.md](../patterns-data.md)

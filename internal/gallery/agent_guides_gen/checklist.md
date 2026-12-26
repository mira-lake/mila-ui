---
packages: ["ui/checklist"]
---

# Checklist (`ui/checklist`)

Caller-owned finite task checklists (`TaskChecklist`) with status markers, optional details, explicit completion counts, and per-row trailing action buttons.

## Use / Do Not Use

- Use `checklist.TaskChecklist` for small finite task lists with status markers (`status.State`), optional details, explicit completion counts, and per-item host action buttons.
- Use `x/todo` ([todo.md](todo.md)) for external three-state AI plan popovers, inline plan lists, and segmented status rails.
- Do not use `checklist.TaskChecklist` for large unbounded histories; every supplied item is built eagerly (use `ui/list` or `ui/table` for virtualized streams).
- Do not use `ui/checklist` for interactive multi-select forms; use [checkbox.md](checkbox.md).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/checklist` (and `github.com/mira-lake/mila-ui/ui/prop` for `prop.Text`).
- Primary call: `checklist.TaskChecklist(items, o)`. The positional `items` argument accepts any `ui.ListValue` (slice, `func() []...`, signal, or memo).
- Types: `checklist.TaskChecklistOptions` (`Title`, `Description` as `prop.Text`; static `ShowSummary`, `OnAction`) and `checklist.TaskChecklistItem` (`ID`, `Title`, `Detail`, `ActionLabel`, `State`).
- Forms: `TaskChecklist-01` (status markers and per-row actions).

## State, Identity & Host Ownership

- Keep every `TaskChecklistItem.ID` unique and stable across reactive `items` updates; for reorderable checklist groups, use `ui.For` over stable group IDs and chain `.Key(...)` on `TaskChecklist` among siblings when needed.
- Wrap `TaskChecklist` in `ui.DynamicOn` if toggling mount-time static `ShowSummary` dynamically.
- Use `prop.Str` or a `func() string` getter for `Title`/`Description` (`prop.Text`), native `.Disabled(...)` on the returned `ui.Element` to disable interaction, and ambient `theme.WithReducedMotion` or `motion.Adopt` for reduced motion.
- No public `Close()` method exists on `ui/checklist`; row state and animations clean up automatically on unmount.
- The host owns all task items, display order, status updates, and side effects in `TaskChecklistOptions.OnAction`.

## Key Contracts & Pitfalls

- `TaskChecklistOptions.ShowSummary` counts only explicit `Done` items present in `items`, never inferred totals or server counts; empty lists omit a zero-denominator summary.
- An `ActionLabel` without `OnAction` renders a disabled native button; removing `ActionLabel` mid-press cancels activation.
- Task rows remain read-only status semantics; only enabled row action buttons receive keyboard Tab focus.

## Related & Next Hop

- [Todo](todo.md) for external AI plan popovers, inline lists, and status rails (`x/todo`).
- [Stepper](stepper.md) owns the live task plan in `TaskChecklist-02`.
- Collection and status primitives: [patterns-data.md](../patterns-data.md)

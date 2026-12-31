---
packages: ["x/todo"]
---

# Todo (`x/todo`)

Experimental external AI plan popovers (`Popover`), inline plan lists (`List`), and segmented status rails (`Rail`) with explicit completion counts.

## Use / Do Not Use

- Use `todo.Popover`, `todo.List`, and `todo.Rail` to display an external agent or host plan without mutating plan state inside the widget.
- Use `ui/checklist` ([checklist.md](checklist.md)) for general finite task checklists with per-row action buttons (`Checklist`).
- Do not use `x/todo` for interactive multi-select forms or background process monitoring; use [checkbox.md](checkbox.md) or [task-monitor.md](task-monitor.md).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/x/todo` (experimental `x/*` package, plus `github.com/mira-lake/mila-ui/ui/prop` for `prop.Text` and `prop.Bool`).
- Primary calls: `todo.Popover(st, items, o)`, `todo.List(items, o)`, and `todo.Rail(items)`. Each positional `items` argument accepts any `ui.ListValue` (slice, `func() []...`, signal, or memo).
- State & structs/enums: `todo.NewState()`, `todo.State` (`IsOpen()`, `SetOpen(open)`, `Dismiss()`), `todo.Options` (`Title` as `prop.Text`, `Loading` as `prop.Bool`, static `HideCount` and `HideWhenEmpty`), `todo.Item` (`ID`, `Title`, `ActiveTitle`, `Detail`, `Status`), and `todo.Status` (`todo.Pending`, `todo.InProgress`, `todo.Completed`).
- Forms: `StatusEntry-01` (Status Bar Entries, alongside [goal](goal.md) and [background tasks](task-monitor.md)).

## State, Identity & Host Ownership

- Keep every `Item.ID` unique and stable across reactive `items` updates; chain `.Key(...)` on `Popover`, `List`, or `Rail` among siblings when needed.
- Retain one `*todo.State` per `Popover` and window (zero value ready; holds only popup visibility and scroll position, never tasks). Passing a `nil` `st` omits the trigger; wrap `Popover` in `ui.DynamicOn` to switch state owners or static options dynamically.
- Use `prop.Str` or a `func() string` getter for `Options.Title` (`prop.Text`), `prop.True`/`prop.Flag` or a `func() bool` getter for `Options.Loading` (`prop.Bool`), native `.Disabled(...)` on the returned `ui.Element` to disable interaction, and ambient `theme.WithReducedMotion` or `motion.Adopt` for reduced motion.
- No public `Close()` method exists on `x/todo`. Call `todo.State.Dismiss()` to close the popover while keeping the state reusable; disabling or unmounting the trigger also dismisses the panel.
- The host owns all plan items, display order, status mapping, and execution.

## Key Contracts & Pitfalls

- `Options.Loading` signals that a plan update is arriving while leaving existing `items` readable; `Item.ActiveTitle` optionally overrides `Item.Title` while `Status` is `todo.InProgress`.
- Unrecognized `Status` values render an unknown state and never count toward completion; by default, empty plans display an em dash rather than `0 / 0` or `All done`.
- `Options.HideCount` switches `Popover` to a 24x24 icon-only trigger while keeping the full count in tooltip and accessibility text.
- Set `Options.HideWhenEmpty` at mount to hide the `Popover` trigger without leaving a gap and close the popup when there are no items, even during loading. Returning items restore only the trigger. Completed plans stay visible. `List` ignores this option.
- `Popover` prefers opening below the trigger and flips above if space is tight, building zero task rows while closed; `Escape` and explicit close restore trigger focus.

## Related & Next Hop

- [Checklist](checklist.md) for finite task lists with per-row actions (`ui/checklist`).
- AI workbench and task tracking patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)

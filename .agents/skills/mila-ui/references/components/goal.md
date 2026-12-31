---
packages: ["x/goal"]
---

# Goal (`x/goal`)

Show a long-running goal in a compact status pill with an upward popover.

## Use / Do Not Use

- Use `goal.Popover` to display progress and expose pause, resume, cancel and clear actions.
- Do not use it to schedule or run work. The host controls execution.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/x/goal`.
- Call `goal.Popover(state, o)` with a retained `*goal.State` and keyed `goal.Options`.
- See [Status Bar Entries](todo.md) for the shared plan, goal and background task example.

## State, Identity & Host Ownership

- Keep one zero-ready `goal.State` per mounted popover. Key siblings with `.Key(...)`. Use `ui.DynamicOn` to switch owners.
- Use `State.SetOpen` for programmatic changes. Call `State.Refresh()` after writing `Open` directly. `State.Dismiss()` closes the popover for reuse.
- Supply a live `Status` getter returning `goal.Inactive`, `goal.Active`, `goal.Paused`, `goal.Blocked`, `goal.Completed` or `goal.Stopped`. The host handles `OnPause`, `OnResume`, `OnCancel` and `OnClear`.
- Use `goal.Blocked` when progress requires user action. Explain the reason in `Summary`. Blocked goals use a warning tone and offer the same `OnResume` and `OnCancel` actions as paused goals.

## Key Contracts & Pitfalls

- A nil state hides the trigger. Inactive goals hide it unless `ShowWhenInactive` is set.
- Pass `Title`, `Summary`, `Elapsed`, `Rounds` and `Usage` as `prop.Text` getters. Supply `BudgetRatio` as a fraction from 0 to 1.
- A nil action callback hides its button. Use native `.Disabled(...)` to disable the entire control.

## Related & Next Hop

- [Composer](composer.md) exposes the top tray slot.

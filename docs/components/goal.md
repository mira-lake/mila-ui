# Goal popover

The **Status Bar Entries** example (`StatusEntry-01`) combines goals with [plans](todo.md) and [background tasks](task-monitor.md).

Keep the popover mounted to animate changes in visibility. Existing entries appear immediately on mount. Hiding an entry dismisses its panel and removes it from keyboard navigation immediately. Reduced motion skips the transition.

Use `goal.Popover` from `github.com/mira-lake/mila-ui/x/goal` to show the
current goal in a toolbar or in the [composer](composer.md) top tray.
Retain a zero-value `goal.State` per control. The host owns the task and
publishes its current status through a getter.

```go
package goalexample

import (
    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/prop"
    "github.com/mira-lake/mila-ui/x/goal"
)

func View(state *goal.State, status *ui.Signal[goal.Status], pause, resume func()) {
    goal.Popover(state, goal.Options{
        Title: prop.Str("Review changes"),
        Status: status.Get,
        OnPause: pause,
        OnResume: resume,
    }).Key("review-goal")
}
```

The trigger hides when the state is nil or the status is `goal.Inactive`
unless `ShowWhenInactive` keeps an inactive goal visible. Use `goal.Paused`
for a deliberate pause. Use `goal.Blocked` when the goal needs user action
to proceed, such as after reaching a usage or budget limit. The trigger and
status label use the warning tone. Supply the reason in `Summary` and update
it when the goal resumes.

Supply `OnPause` for active goals, `OnResume` for paused or blocked goals,
`OnCancel` for any of these three states and `OnClear` for completed or
stopped goals. Omitted callbacks hide their buttons. The host formats
`Elapsed`, `Rounds` and `Usage` and supplies `BudgetRatio` as a fraction
from 0 to 1. The ratio alone does not change the goal status.

Use `state.SetOpen(true)` to open the panel and `state.Dismiss()` to close
it for reuse. Call `state.Refresh()` after writing `Open` directly.

[Example](../../examples/goal) · [Implementation](../../x/goal)

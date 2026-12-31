# External AI Todo list (`x/todo`)

See also [goals](goal.md) and [background tasks](task-monitor.md).

Keep the popover mounted to animate changes in visibility. Existing entries appear immediately on mount. Hiding an entry dismisses its panel and removes it from keyboard navigation immediately. Reduced motion skips the transition.

`StatusEntry-01` lives under **AI Conversation → Status Bar Entries**. `todo.Popover`
returns a compact Todo icon/count button. Place this in the host's tool region;
its native floating panel opens outside the message stream. It prefers
the space below the trigger when there is room and flips above near the
bottom edge.

In a [working bar](working-bar.md), put elapsed time and total usage in
`BarData.Snapshot.Metrics` so both readings appear together before Details.
Use `BarOptions.Trailing` for the plan, goal, background tasks and stop button,
in that order.

Retain one `todo.State` as `m.todoPopup` on the window model for
each plan.

```go
package example

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/todo"
)

func PlanPopover(popup *todo.State) ui.Element {
	items := ui.NewSignalFunc([]todo.Item{
		{ID: "read", Title: "Inspect the interface", Status: todo.Completed},
		{ID: "layout", Title: "Adjust the layout", ActiveTitle: "Adjusting the layout",
			Status: todo.InProgress},
		{ID: "verify", Title: "Verify keyboard interactions", Status: todo.Pending},
	}, nil)
	return todo.Popover(popup, items, todo.Options{Loading: prop.False})
}
```

## Data and state

The host supplies the complete current finite list in display order. IDs are
stable and unique within the plan. Call `items.Set(next)` from a UI handler
after insertions, removals, reordering or status changes. The popup does
not retain a seed copy, change statuses, execute commands, edit tasks or
keep protocol history.
Only visibility and scroll position live in `todo.State`. Its zero value is
ready to use (or construct one with `todo.NewState()`). `IsOpen()` tracks
visibility in bindings, `SetOpen(true)` opens the panel and `Dismiss()` closes
it while keeping the state reusable. Wrap `todo.Popover` in `ui.DynamicOn` to
switch state owners. A nil state returns an empty element.

`todo.Pending`, `todo.InProgress` and `todo.Completed` describe plan items. The
host maps its protocol's `pending`, `in_progress` and `completed` to these
values. A failed command can leave its plan item in progress while the agent
fixes it; command failures and waiting reasons belong to their own host facts.
Unsupported values read as unknown and do not count as completed. `ActiveTitle`
replaces `Title` only while that item is in progress; optional `Detail` stays
below it.

## Trigger, panel, and semantics

When `items` is nonempty, the trigger displays a compact 18-DIP
[segmented progress ring](progress-ring.md) alongside the completion count
(`done / total`, animated with `motion.NumericText`) so discrete progress is
readable without opening the panel; past six items the compact ring switches
smoothly to a continuous arc. By default, empty lists keep the checklist icon and an em dash
(`—`), never `0 / 0` or `All done`.

With `HideCount`, the trigger is a 24×24 DIP icon button with a 16-DIP ring for
nonempty lists. Its tooltip and accessible description retain the count.

For an icon-only status bar, pass `todo.Options{HideCount: true, HideWhenEmpty: true}`.
The mount-time `HideWhenEmpty` option applies only to `Popover`. With no items,
even during loading, the trigger takes no space and the popup closes. When
items return, the trigger reappears with the popup closed. A completed plan
still has items and stays visible.

For a nonempty plan, the panel header shows a 24-DIP `progressring.Ring`
with the completed count at its center. The title, count and close action
sit above a hairline divider. An empty `Title` uses `Todos`, changing to
`All done` only for a nonempty complete list. A custom `Title` is preserved.
Complete plans remain available to review. `Loading`
announces a plan update while keeping any supplied items readable.

The panel is at most 388 DIP wide and 340 DIP tall, bounded by the viewport and
available space around its trigger. Its header and count remain outside an
internally scrolling list. Only the trigger and close action take Tab stops;
items expose list-item status text and detail, not editable checkboxes.
Native Escape and outside-press dismissal remain in effect. Explicit close and
Escape return to the trigger; an outside press can focus its actual target.
Disabling or unmounting the trigger dismisses its panel. No item rows or row
spinners are mounted while closed; when the trigger remains visible in an active
window with a running step, its compact progress ring continues its gentle active
breathing unless reduced motion is active.

Completion draws a check over 180 ms when a visible keyed item changes to
completed; a list first shown complete stays still. Running uses the
[arc glow spinner](spinner.md), slowing to a six-second orbit under
system/instance reduced motion. Progress ring transitions settle cleanly after
state updates. Motion never advances the plan. Popover entrance/exit follows
the native overlay transition.

## Inline list and segmented rail

For inline panels such as `ExpandableCard-03` or `sessioncanvas.CompanionPlanCard`,
callers can pair `progressring.Ring` in the panel header with `todo.List` for
read-only monochrome rows, active titles, details, loading announcement and
empty state directly inside the host container using the same `todo.Options`;
`todo.Rail` remains available for callers that specifically want the two-DIP
horizontal segmented bar.

For general finite task lists with per-row action buttons, see
[Finite task checklist](task-checklist.md) (`ui/checklist`).
[Public tests](../../tests/x/todo) cover popover dismissal, scrolling, inline
composition, and rail cadence.

[Implementation](../../x/todo)

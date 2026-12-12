# Finite task checklist

`TaskChecklist` is a small task/plan/Todo-style composition of the public
`status.TaskMarker`, shared buttons and native list semantics. It accepts supplied
items and optional row actions. Find both forms under 内容与集合 → 任务清单 (Content
& Collections → Task Checklist). `TaskChecklist-01` (`task-checklist`, page 114)
shows standard and narrow containers. `TaskChecklist-02` (`task-plan-updates`,
page 181) shows a live host plan.

```go
package example

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/status"
)

func ReviewChanges(inspectOriginalTask func(string)) ui.Element {
	return checklist.TaskChecklist(checklist.TaskChecklistOptions{
		Title:       "Review changes",
		Description: "Check the current interface changes.",
		ShowSummary: true,
		Items: []checklist.TaskChecklistItem{
			{ID: "copy", Title: "Check copy", State: status.StatusDone},
			{ID: "layout", Title: "Review narrow layout", State: status.StatusRunning,
				Detail: "Check wrapping and the trailing action.", ActionLabel: "View"},
		},
		OnAction: inspectOriginalTask,
	})
}
```

## Data and identity

`TaskChecklistItem` supplies stable unique `ID`, meaningful `Title`, optional
`Detail` and `ActionLabel`, and a caller-owned `status.State`. Order is caller
order. Neither rendering nor a built-in animation changes any of those facts.
Mount each group once per window. For groups that can reorder, use `ui.For`
over stable group IDs. Capture the original group and window in the host
action. `OnAction` receives the original item ID even after reordering.

For a live checklist, create `items := ui.NewSignalFunc(initialItems, nil)`
and pass `ItemsFunc: items.Get`. Publish a new slice with `items.Set(next)`
on the UI thread. Rows keep their identity by item ID when their order,
details or status change. Non-nil getters override the corresponding static
options. Use `OnActionFunc` to change the handler or return nil to revoke it.

Action labels are caller-localized short verbs. An absent label omits the
button; a label without a callback shows a disabled native button. Removing
the label or callback for a rendered frame cancels any press on that action.
The marker and task row remain read-only. Callbacks deliver intent only; any service call,
retry policy, authoritative update and stale-reply filtering belong to the host.
This composition adds no deletion, rename, Todo protocol or persistence.

`ShowSummary` counts explicit `StatusDone` values against the number of supplied
items. It says **this list**, not a server total, and does not create a progress
percentage. Unknown and unsupported states do not count as done. With no items,
the list says no items were supplied and omits a zero-denominator summary; this
is not a successful empty server response.

## Layout and semantics

The title/optional description and list are separated by 24 DIP. Each task keeps
the shared 16-DIP monochrome marker and 12-DIP title gap. Descriptions begin at the title
column and wrap naturally. Rows use 4-DIP outer vertical padding and 12-DIP gaps;
the first-line slot aligns the marker with the shared 28-DIP Small button.
Completed task text is muted and struck through; running text has medium weight;
failed text and crosses use the danger color.
Long task titles keep their action beside their own row without overlap.
[`status.TaskMarker`](../../ui/status/marker.go) owns the row marker. Stepper
and Todo rows share its waiting and unknown outline. The Todo trigger and
popover header use the separate [segmented progress ring](progress-ring.md)
for aggregate progress.

The component adds no decorative outer card or fixed viewport. Supply a real
parent width and, when needed, a host scroll container. The gallery bounds its
standard specimen to 640 DIP and its narrow specimen to 300 DIP, shrinking to
the actual document width. This is a finite list, not a virtualized history view.
The existing `checklist.TaskChecklist` public surface keeps its task and action contracts.

A group names the collection, a native list contains list items, and each task
retains its noninteractive status semantics. Detail text is associated with its
status. Only enabled native row actions take keyboard focus. Reduced motion
slows the shared arc-glow spinner and skips the done reveal, and host-owned labels are never task identities.
Library-owned default title, count, empty copy and action names use its Chinese
and English catalogs. Business titles/details remain caller-owned.

The Gallery keeps separate state for each checklist. [Public tests](../../tests/checklist) exercise independent groups, disabled actions and explicit summary updates.

For a connected process representation and optional `stepper.State` snapshot,
original-ID update and current-step helpers, see [Stepper](stepper.md).
`TaskChecklist-02` demonstrates projecting those same host facts into this
checklist. Keep the plan in host state and initialize it once. Description
visibility applies to each projection, and an empty replacement remains empty.

## External AI Todo popup

`TodoList-01` lives under **AI Chat & Execution → AI Todo List**. `TodoPopover`
returns a compact Todo icon/count button. Place this in the host's tool region;
its native floating panel opens outside the message stream. It prefers
the space below the trigger when there is room and flips above near the
bottom edge.

Retain one `checklist.TodoState` as `m.todoPopup` on the window model for
each plan. The following view fragment uses the imports above and keeps
the current plan in a signal.

```go
items := ui.NewSignalFunc([]checklist.TodoItem{
	{ID: "read", Title: "Inspect the interface", Status: checklist.TodoCompleted},
	{ID: "layout", Title: "Adjust the layout", ActiveTitle: "Adjusting the layout",
		Status: checklist.TodoInProgress},
	{ID: "verify", Title: "Verify keyboard interactions", Status: checklist.TodoPending},
}, nil)
checklist.TodoPopover(&m.todoPopup, checklist.TodoOptions{ItemsFunc: items.Get})
```

The host supplies the complete current finite list in display order. IDs are
stable and unique within the plan. Call `items.Set(next)` from a UI handler
after insertions, removals, reordering or status changes. The popup does
not retain a seed copy, change statuses, execute commands, edit tasks or
keep protocol history.
Only visibility and scroll position live in `TodoState`. Its zero value is
ready to use. `IsOpen()` tracks visibility in bindings, `SetOpen(true)`
opens the panel and `Close()` dismisses it. Use `TodoOptions.StateFunc` to
switch state owners reactively. A nil state without a getter builds nothing.
When the getter returns nil, the trigger is hidden.

`TodoPending`, `TodoInProgress` and `TodoCompleted` describe plan items. The host
maps its protocol's `pending`, `in_progress` and `completed` to these values.
A failed command can leave its plan item in progress while the agent fixes it;
command failures and waiting reasons belong to their own host facts. Unsupported
values read as unknown and do not count as completed. `ActiveTitle` replaces
Title only while that item is in progress; optional Detail stays below it.

When `Items` is nonempty, the trigger displays a compact 18-DIP
[segmented progress ring](progress-ring.md) alongside the completion count
(`done / total`, animated with `motion.NumericText`) so discrete progress is
readable without opening the panel; past six items the compact ring switches
smoothly to a continuous arc. Empty lists keep the checklist icon and an em dash
(`—`), never `0 / 0` or `All done`.

With `HideCount`, the trigger is a 24×24 DIP icon button with a 16-DIP ring for nonempty lists. Its tooltip and accessible description retain the count.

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

The Gallery controls exercise host updates, complete/empty/loading lists and
long titles with internal scrolling. Matching code uses the current settings.
The original `TaskChecklist-01` and `TaskChecklist-02` contracts are preserved.

For inline panels such as `ExpandableCard-03`, callers can pair
`progressring.Ring` in the panel header with `checklist.TodoList` for read-only
monochrome rows, active titles, details, loading announcement and empty state
directly inside the host container using the same `TodoOptions`; `checklist.TodoRail`
remains available for callers that specifically want the two-DIP horizontal bar.

[Implementation](../../ui/checklist)

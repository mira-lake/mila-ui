# Finite task checklist

`TaskChecklist` is a small task-list composition of the public
`status.TaskMarker`, shared buttons and native list semantics. It accepts supplied
items and optional row actions. Find both forms under 内容与集合 → 任务清单 (Content
& Collections → Task Checklist). `TaskChecklist-01` (`task-checklist`, page 114)
shows standard and narrow containers. `TaskChecklist-02` (`task-plan-updates`,
page 181) shows a live host plan. For external three-state AI plan popovers,
inline lists, and segmented status rails, see [AI Todo List](todo.md) (`x/todo`).

```go
package example

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
)

func ReviewChanges(inspectOriginalTask func(string)) ui.Element {
	return checklist.TaskChecklist([]checklist.TaskChecklistItem{
		{ID: "copy", Title: "Check copy", State: status.Done},
		{ID: "layout", Title: "Review narrow layout", State: status.Running,
			Detail: "Check wrapping and the trailing action.", ActionLabel: "View"},
	}, checklist.TaskChecklistOptions{
		Title:       prop.Str("Review changes"),
		Description: prop.Str("Check the current interface changes."),
		ShowSummary: true,
		OnAction:    inspectOriginalTask,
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
and pass `items` (or `items.Get`) as the first argument to `TaskChecklist`.
Publish a new slice with `items.Set(next)` on the UI thread. Rows keep their
identity by item ID when their order, details or status change. Pass `prop.Text`
readers for live `Title` or `Description` updates.

Action labels are caller-localized short verbs. An absent label omits the
button; a label without a callback shows a disabled native button. Removing
the label or callback for a rendered frame cancels any press on that action.
The marker and task row remain read-only. Callbacks deliver intent only; any service call,
retry policy, authoritative update and stale-reply filtering belong to the host.
This composition adds no deletion, rename, Todo protocol or persistence.

`ShowSummary` counts explicit `status.Done` values against the number of supplied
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
and [AI Todo List](todo.md) rows share its waiting and unknown outline.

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

[Implementation](../../ui/checklist)

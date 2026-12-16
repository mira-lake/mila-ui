# Step sequences and task updates

`Stepper` displays a finite sequence of supplied task or procedure states. It
uses native layout, scrolling and optional buttons, with the shared monochrome task markers
used by the checklist and AI Todo popup. This is a process stepper; MyGo's numeric `ui.Stepper`
changes a number and is a different control. Existing `StatusIndicator-01` and
`TaskChecklist-01` retain their public APIs and original gallery destinations.

The examples use these imports. Initialize the plan in a function that returns
an error, then keep the same plan for the lifetime of the task group.

```go
import (
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/stepper"
)
```

## Supplied facts and stable IDs

```go
// Initialize once with the original task-group/window owner.
var plan stepper.State
if err := plan.Replace([]stepper.StepItem{
	{ID: "login", Title: "Login", State: status.Done},
	{ID: "verify", Title: "Verification", State: status.Running,
		Detail: "Verify the original request."},
	{ID: "finish", Title: "Finish", Caption: "Optional", State: status.Pending},
}, "verify"); err != nil {
	return err
}
```

```go
stepper.Stepper(plan.StepItems, stepper.Options{
	Label: prop.Str("Account setup"), Current: plan.Current,
})
```

Pass the method values `plan.StepItems` and `plan.Current` into the view.
They track the plan revision so updates refresh the mounted steps and current
highlight. For a fixed snapshot, pass a plain `[]stepper.StepItem` slice (or `plan.StepItems()`) and `Current: prop.Str(plan.Current())`.

Each `StepItem` has a nonempty unique `ID`, caller-localized `Title`, optional
`Detail` and `Caption`, explicit `status.State`, optional `Icon` and a `Disabled`
viewing capability. Empty titles use a localized `Step N` fallback. Titles are
not identities. Order is caller order. `CurrentID` marks a current step, not a
completion threshold. Earlier items are not marked done automatically, and
changing the current ID never changes their states. Unrecognized states display
unknown, as in the existing status indicator. An empty list states that no steps
were supplied, without claiming a successful operation or a completion fraction.

The state helper is optional: direct callers can supply `[]StepItem` and their
own `Current` getter. The host owns all domain data, task execution and actual results.
Items passed directly remain caller-owned presentation data, subject to the same ID
contract. The helper is not a transport, executor or authoritative Todo service.

## Update interface

| Method | Effect |
| --- | --- |
| `Replace(items, currentID) error` | Validate unique/nonempty IDs and current membership; adopt a copied complete snapshot only on success |
| `Update(id, state, detail) bool` | Replace one original item's state and detail; empty detail explicitly clears it; false means the ID was absent |
| `SetCurrent(id) bool` | Mark an existing ID or clear for `""`. A missing ID leaves the current ID unchanged |
| `StepItems() []StepItem` | Return a cloned step snapshot and register a reactive dependency on first tracked read |
| `Current() string` | Return the active step ID and register a reactive dependency on first tracked read |

```go
// Adopt an actual result on the original window's UI thread.
window.Update(func() {
	if !requestStillCurrent() {
		return
	}
	if !plan.Update("verify", status.Failed, "The original verification failed.") {
		return // The original item is no longer in this view's snapshot.
	}
	plan.SetCurrent("verify") // Highlight only; no execution or auto-completion.
})
```

Here `window` is the original `*mygo.Window`. The host supplies
`requestStillCurrent func() bool` to check the group, request and revision
when the queued callback actually runs.

`Replace` copies the slice once, so later edits of the producer's slice cannot
silently change the adopted plan. It preserves labels, states and order; invalid
IDs/current references return an error without partial adoption. Symbols are
read-only SVG resources, not cloned mutable asset trees. Handle replacement
errors in the host and keep the prior valid plan. Updates never target by label
or visual index. These methods use no internal mutex: all view/model adoption
runs on the owning UI thread. The host rejects stale or cross-group results and
owns persistence, cancellation, retries and synchronization with its Todo tool.
A UI state mutation is not evidence that an external task actually ran.

`Disabled` blocks user viewing, not host reporting; an unavailable step can still
be reported current. Progress, inspection and capability remain distinct facts.

## Forms and appearance

- Default `Numbers` uses ordered number markers, explicit done checks,
  running indicators and failure crosses. Numbering is position, not an ID.
- `Icons` keeps caller icons for completed/waiting steps; running uses the
  shared arc-glow spinner and failures keep their distinct cross. The icon/line example
  connects login, verification, payment and completion as a compact workbench row.
- `LabelsBelow` puts labels/descriptions below centered markers and connectors.
  Captions, descriptions and dot-style state text share that centered axis;
  horizontal inline and vertical descriptions keep their start alignment.
- `Vertical` stacks markers, connected rails and wrapping descriptions.
- `Dots` uses small static dots with explicit text states; running work
  uses the same 16-DIP arc-glow spinner as the other forms.

Each 28-DIP step slot holds a 16-DIP task marker. Running and current steps
use stronger text. Failed steps use danger colors. Outgoing connectors use
`Status.Success.Border` for completed steps, `Status.Info.Border` for running
steps and `Border.Hairline` otherwise. Checklist titles also strike through
completed work. The current ID highlights a step without changing its state.

The fallback border in [`status.TaskMarker`](../../ui/status/marker.go) draws
the 16-DIP waiting and unknown outlines for numbered and icon steps, task
checklists, and Todo rows. The static 10-DIP dots have their own outline in
[`stepMarker`](../../ui/stepper/stepper.go). Both widths are internal appearance
settings. MyGo draws the border inside the marker slot, so check the number and
icon fit when adjusting the stroke.

`status.TaskMarker` also composes the completion check and the running arc.
`ui/spinner` owns paint scheduling and the glow resource. System or instance
reduced motion replaces the running arc with a static glyph and skips the
180 ms completion reveal. Hidden or inactive windows stop the orbit. The standalone
[`StatusIndicator`](status-indicator.md) uses its own 24-DIP slot and semantic
colors. It uses the shared arc-glow spinner while running and shows a static
glyph under reduced motion.

Ordinary horizontal inline layouts give each non-final step—as well as a final
step with non-empty `Detail` or `Caption`—a flexible 148-DIP minimum slot. Only
when the final step has empty `Detail` and `Caption` does it use its natural
width capped at 240 DIP (contributing 100 DIP to the strip minimum). With `LabelsBelow` or
`Dots`, the group minimum is 180 DIP times the step count. Horizontal
sequences use native scrolling when the content exceeds the host. Use Shift+wheel
or horizontal touch input over the strip.
Vertical detail text wraps to the available width. Keep the plan finite. Use
`checklist.TaskChecklist` for task, worker and history views.

## Viewing is separate from completion

```go
stepper.Stepper(plan.StepItems, stepper.Options{
	Current:  plan.Current,
	OnSelect: func(id string) { inspectOriginalStep(id) },
})
```

The host supplies `inspectOriginalStep func(string)`. Without `OnSelect`,
the stepper has no step buttons or Tab stops. With it, Tab and Shift+Tab
visit enabled buttons. Enter or Space activates the focused button.
Selection reports the original ID once and leaves state and current ID
unchanged. The host may inspect a task, open a separate detail view or adopt
its own navigation policy. The library builds no hidden execution command or
form-completion engine. Chaining `.Disabled(...)` on the returned element blocks those user actions.

The named native list contains list items with supplied state in their accessible
names; current items/buttons carry `CurrentStep`. Decorative markers and rails
are hidden from accessibility.

## Reuse the original task checklist

`TaskChecklist-02` converts the same caller-owned state into the existing public
checklist's item fields and routes View actions to the original ID:

```go
checklist.TaskChecklist(func() []checklist.TaskChecklistItem {
	steps := plan.StepItems()
	items := make([]checklist.TaskChecklistItem, len(steps))
	for i, step := range steps {
		items[i] = checklist.TaskChecklistItem{
			ID: step.ID, Title: step.Title, Detail: step.Detail,
			State: step.State, ActionLabel: "View",
		}
	}
	return items
}, checklist.TaskChecklistOptions{
	Title:       prop.Str("Implementation plan"),
	ShowSummary: true,
	OnAction:    inspectOriginalTask,
})
```

The list getter reads the current snapshot each time the plan changes.
The host callback `inspectOriginalTask func(string)` receives the chosen ID.
Only explicit Done values contribute to that current-list summary. The demo's
update buttons simulate local host adoption: completion plus advance, failure,
retry and complete snapshot reload. They do not connect a real Todo service or
Agent. Production tool adapters call the same stable-ID update surface after
checking their original scope and actual outcome.

## Gallery and validation

| Code | Form | Entry slug | Page index |
| --- | --- | --- | --- |
| Stepper-01 | Horizontal numbers | stepper-basic | 174 |
| Stepper-02 | Icons and connectors | stepper-icons | 175 |
| Stepper-03 | Labels below | stepper-below | 176 |
| Stepper-04 | Vertical details | stepper-vertical | 177 |
| Stepper-05 | Failure and recovery | stepper-error | 178 |
| Stepper-06 | Selectable viewing | stepper-selectable | 179 |
| Stepper-07 | Dots and text states | stepper-dots | 180 |
| TaskChecklist-02 | Live Task Plan | task-plan-updates | 181 |

New examples have Chinese/English copy, configuration-matched current source
caches and independent form/card owners. Locale changes relabel sample copy
without resetting IDs or supplied states, and explicitly cleared details remain
cleared. The demo's checklist projection caches only its current model revision
and locale, never a query or task history.
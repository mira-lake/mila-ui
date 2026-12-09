# Step sequences and task updates

`Stepper` displays a finite sequence of supplied task or procedure states. It
uses native layout, scrolling and optional buttons, with the shared monochrome task markers
used by the checklist and AI Todo popup. This is a process stepper; MyGo's numeric `ui.Stepper`
changes a number and is a different control. Existing `StatusIndicator-01` and
`TaskChecklist-01` retain their public APIs and original gallery destinations.

Example imports for this page:

```go
import (
    "github.com/mira-lake/mila-ui/ui/checklist"
    "github.com/mira-lake/mila-ui/ui/status"
    "github.com/mira-lake/mila-ui/ui/stepper"
)
```

## Supplied facts and stable IDs

```go
// Initialize once with the original task-group/window owner.
var plan stepper.State
if err := plan.Replace([]stepper.StepItem{
    {ID: "login", Title: "Login", State: status.StatusDone},
    {ID: "verify", Title: "Verification", State: status.StatusRunning,
        Detail: "Verify the original request."},
    {ID: "finish", Title: "Finish", Caption: "Optional", State: status.StatusPending},
}, "verify"); err != nil {
    return err
}
```

```go
// Inside that owner's view; never reinitialize the plan in each build.
c.Key(taskGroupWindowKey)
stepper.Stepper(c, plan.Items, stepper.Options{
    Label: "Account setup", CurrentID: plan.CurrentID,
})
```

Each `StepItem` has a nonempty unique `ID`, caller-localized `Title`, optional
`Detail` and `Caption`, explicit `status.State`, optional `Icon` and a `Disabled`
viewing capability. Empty titles use a localized `Step N` fallback. Titles are
not identities. Order is caller order. `CurrentID` marks a current step, not a
completion threshold. Earlier items are not marked done automatically, and
changing the current ID never changes their states. Unrecognized states display
unknown, as in the existing status indicator. An empty list states that no steps
were supplied, without claiming a successful operation or a completion fraction.

The state helper is optional: direct callers can supply `[]StepItem` and their
own `CurrentID`. The host owns all domain data, task execution and actual results.
Exported `Items` remain caller-owned presentation data, subject to the same ID
contract. The helper is not a transport, executor or authoritative Todo service.

## Update interface

| Method | Effect |
| --- | --- |
| `Replace(items, currentID) error` | Validate unique/nonempty IDs and current membership; adopt a copied complete snapshot only on success |
| `Update(id, state, detail) bool` | Replace one original item's state and detail; empty detail explicitly clears it; false means the ID was absent |
| `SetCurrent(id) bool` | Mark an existing ID, or clear for `""`; false preserves the current ID when the target is absent |

```go
// Adopt an actual result on the original window's UI thread.
window.Update(func() {
    // The host checks the original group/request/version before this point.
    if !plan.Update("verify", status.StatusFailed, "The original verification failed.") {
        return // The original item is no longer in this view's snapshot.
    }
    plan.SetCurrent("verify") // Highlight only; no execution or auto-completion.
})
```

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

- Default `StepperNumbers` uses ordered number markers, explicit done checks,
  running indicators and failure crosses. Numbering is position, not an ID.
- `StepperIcons` keeps caller icons for completed/waiting steps; running uses the
  shared arc-glow spinner and failures keep their distinct cross. The icon/line example
  connects login, verification, payment and completion as a compact workbench row.
- `LabelsBelow` puts labels/descriptions below centered markers and connectors.
  Captions, descriptions and dot-style state text share that centered axis;
  horizontal inline and vertical descriptions keep their start alignment.
- `Vertical` stacks markers, connected rails and wrapping descriptions.
- `StepperDots` uses small static dots with explicit text states; running work
  uses the same 16-DIP arc-glow spinner as the other forms.

The appearance follows `TodoList-01`: 16-DIP monochrome markers inside stable
28-DIP step slots, stronger active text, muted waiting/completed titles, and
outgoing connectors at .72 (done), .32 (running) and .10 (other) text opacity.
Failure retains a danger cross/text. Step titles remain readable milestones;
checklist task titles additionally strike through completed work. A current ID
only highlights viewing context and does not change a marker's supplied phase.

The fallback border in [`status.TaskMarker`](../../ui/status/marker.go) draws
the 16-DIP waiting and unknown outlines for numbered and icon steps, task
checklists, and Todo rows. The static 10-DIP dots have their own outline in
[`stepMarker`](../../ui/stepper/stepper.go). Both widths are internal appearance
settings. MyGo draws the border inside the marker slot, so check the number and
icon fit when adjusting the stroke.

`status.TaskMarker` also composes the completion check and the running arc.
`ui/spinner` owns paint scheduling and the glow resource. System or instance
reduced motion slows the orbit to six seconds and skips the 180 ms completion
reveal. Hidden or inactive windows stop the orbit. The standalone
[`StatusIndicator`](status-indicator.md) uses its own 24-DIP slot and semantic
colors. It uses the shared arc-glow spinner while running and shows a static
glyph under reduced motion.

Ordinary horizontal inline layouts give each non-final step—as well as a final
step with non-empty `Detail` or `Caption`—a flexible 148-DIP minimum slot. Only
when the final step has empty `Detail` and `Caption` does it use its natural
width capped at 240 DIP (contributing 100 DIP to the strip minimum). With `LabelsBelow` or
`StepperDots`, the group minimum is 180 DIP times the step count. Horizontal
sequences use native scrolling when the content exceeds the host. Use Shift+wheel
or horizontal touch input over the strip.
Vertical detail text wraps to the actual available width. This is not a virtual
history list or a promise for unbounded worker plans; Use the existing `checklist.TaskChecklist` for its original task/worker/history contract.

## Viewing is separate from completion

```go
stepper.Stepper(c, plan.Items, stepper.Options{
    CurrentID: plan.CurrentID,
    OnSelect: func(id string) { inspectOriginalStep(id) },
})
```

Without `OnSelect`, there are no step buttons or Tab stops. With it, enabled
native buttons take Tab/Shift+Tab and activate with Enter/Space; disabled items
are skipped. Selection invokes the original ID once and does not change state
or current ID. The host may inspect a task, open a separate detail view or adopt
its own navigation policy. The library builds no hidden execution command or
form-completion engine. Whole-component `Disabled` blocks those user actions.

The named native list contains list items with supplied state in their accessible
names; current items/buttons carry `CurrentStep`. Decorative markers and rails
are hidden from accessibility.

## Reuse the original task checklist

`TaskChecklist-02` converts the same caller-owned state into the existing public
checklist's item fields and routes View actions to the original ID:

```go
items := make([]checklist.TaskChecklistItem, len(plan.Items))
for i, step := range plan.Items {
    items[i] = checklist.TaskChecklistItem{
        ID: step.ID, Title: step.Title, Detail: step.Detail,
        State: step.State, ActionLabel: "View",
    }
}
checklist.TaskChecklist(c, checklist.TaskChecklistOptions{
    Title: "Implementation plan", Items: items, ShowSummary: true,
    OnAction: inspectOriginalTask,
})
```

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
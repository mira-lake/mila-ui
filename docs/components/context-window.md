# Context windows

`ContextWindow` (in the experimental `github.com/mira-lake/mila-ui/x/contextmeter`
package) adds an approximate occupancy map and
host-reported compaction to `ContextSnapshot`. It shares `ExpandableCard` with
the compact `ContextUsage` panel. The basic panel remains available unchanged.
Packages under `x/*` are experimental, are not covered by the stable `ui/*` v1
compatibility commitment, and may change as domain patterns evolve.
The gallery provides one **Advanced Context Window** (`ContextMeter-03`)
with compaction and release receipts, under `#components/module/context`.

Example imports for this page:

```go
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/contextmeter"
	"github.com/mira-lake/mila-ui/ui/prop"
)
```

Prepare the retained state once per window. The host supplies `initial` as a
`contextmeter.ContextSnapshot` carrying `Model`, `ModelIcon`, `Reasoning`, `Threshold`,
optional `Buffer` (`*contextmeter.ContextAmount`), and `Compaction`
(`contextmeter.ContextCompaction`). The `requestCompact func()` handler starts a host
request. Mount `view` once and publish updates via `state.Update(expected, next)`
on the UI thread.

```go
initial.Model = modelName
initial.ModelIcon = modelIcon
initial.Reasoning = reasoning
initial.Threshold = 0.8
initial.Buffer = &reserve
state := contextmeter.NewContextCapacityState(initial)
noOlderMessages := ui.NewSignal(false)

view := func() {
	contextmeter.ContextWindow(state, contextmeter.ContextWindowOptions{
		ReserveLabel:    prop.Str("Reserved space"),
		CompactDisabled: noOlderMessages.Get,
		OnCompact:       requestCompact,
	})
}
```

The caller supplies observed Used, Window, Remaining, categories and optional
reserve in a common unit/scope. Unknown is not zero. Estimates remain readable;
only comparable categories that align with Used form a decomposition. Otherwise
the map shows actual total usage. Missing or inconsistent remaining/reserve
budgets leave an unknown region, rather than inventing available capacity.
Overflow stays visible in the headline; the fixed map shows window capacity.
Host formatting and quality marks are preserved at rest.

The map contains 200 cells in 20 columns. Cells are an approximation: the
caption states their approximate size; exact amounts remain in the readings.
Small categories can be below cell resolution. Square cells and their gaps use
integer device pixels at each display scale; any unused room is centered at the
edges. Pointer inspection uses that same painted geometry. Internal gaps belong
to the nearest cell, keeping a category's highlight stable while moving between
its cells. Inspection captions retain the caller's formatted amount and quality,
including for categories below cell resolution. Known reserved space uses a
light, hatched treatment at the end of the window, matching the basic and folded
tracks. `ContextSnapshot.Buffer` retains its existing
meaning: only set `ReserveLabel` when the host knows what it reserves. Output
reserve, automatic compaction buffer and a compaction threshold are not
interchangeable facts.
`Threshold` in `(0, 1]` draws a marker and caption; zero/invalid omits them.
The English caption reads “Compaction threshold: {percent}%”. The component never chooses a threshold or runs automatic compaction.

The folded four-DIP rail uses the [shared capacity-rail geometry](usage-meter.md),
with its radius clamped to half the height and projecting allowance marks for
over-window usage. Its compact density and category proportions are retained.

Totals remain visible while inspecting or folding. Pointer inspection on the
map and native keyboard/toggle inspection on category rows share nonempty IDs
that are unique in the snapshot and stable across updates. Missing or duplicate
IDs preserve category readings without ambiguous category actions. Escape
clears pinned inspection before folding. The grid does not create 200
keyboard stops. Category rows inspect the supplied snapshot without inferring
loaded files or opening current disk content. Model, optional ModelIcon and optional Reasoning share one
quiet, noninteractive header tag. The model name truncates first at narrow
widths; reasoning remains visible, and the tooltip retains the full label.
These are caller-supplied identity facts, not a model picker or a window-size
policy. Omit unknown metadata rather than inferring it from the snapshot.
Scope, source and other optional snapshot metadata appear below the panel.

## Category disclosure

The whole caption row below the map is a native disclosure. Its existing cell
reading and optional compaction threshold remain visible; a trailing arrow
shares the outer header's alignment. Pointer hover softly tints the entire row.
Enter, Space or a click anywhere on it independently opens or closes the
category list, with no additional visible heading or label. With no categories,
it remains a plain caption without a meaningless disclosure.

Only the category list folds. The complete map, overall
readings, remaining/reserved budget and compaction action stay available. The
caption remains in place while the list's natural height contracts over 200 ms;
the budget/action row follows below. System reduced motion, `motion.Adopt`, or `theme.WithReducedMotion` presents
the target geometry immediately. Closing rows stop accepting input and leave
the accessibility tree immediately, including during the closing transition.
If the host closes categories while a child is focused, focus returns to this
disclosure while the outer panel remains open.

`ContextCapacityState.WindowExpanded` / `SetWindowExpanded` and
`CategoriesExpanded` / `SetCategoriesExpanded` store the outer panel and category
list disclosure preferences (both initially open). Keep the state on the original
window when the host owns persistence; snapshot replacement, compaction results
and outer folding do not reset category disclosure. Pinned inspection remains independent; transient hover and hidden row focus do not take over inspection.

## Compaction intent and receipt

Omit `OnCompact` for a read-only view. With it, pressing the native button emits
one caller callback. It does not change the snapshot or begin library-owned
background work. Running disables repeated presses; the host controls further
eligibility through `CompactDisabled` (`prop.Bool`).

Define these callbacks alongside `state`, before wiring `requestCompact`.
Call `begin` with a unique request ID when the host accepts the request. Call
`complete` on the UI thread after verifying the result still belongs to this
window and its current source revision.

```go
begin := func(requestID string) {
	cur := state.Snapshot()
	next := cur
	next.Compaction = contextmeter.ContextCompaction{
		ID: requestID, Phase: contextmeter.ContextCompactionRunning,
		Targets: []contextmeter.ContextCompactionTarget{
			{CategoryID: "messages", Amount: 215000},
		},
		SummaryCategoryID: "summary",
	}
	state.Update(cur.Ref, next)
}

complete := func(requestID string, next contextmeter.ContextSnapshot, released contextmeter.ContextAmount) {
	cur := state.Snapshot()
	if cur.Compaction.ID != requestID || cur.Compaction.Phase != contextmeter.ContextCompactionRunning {
		return
	}
	next.Compaction = cur.Compaction
	next.Compaction.Phase = contextmeter.ContextCompactionDone
	next.Compaction.Released = released
	next.Compaction.Detail = "Recent messages retained"
	state.Update(cur.Ref, next)
}
```

Targets identify known older prefixes within category IDs, in the snapshot's
unit. Invalid, unknown or out-of-range targets do not animate unrelated cells.
The folded rail pulses only over the targeted prefix. Under reduced motion a
static outline identifies the affected cells or rail segment.
The remainder stays stable while Running. With a successful snapshot, summary
cells arrive and freed cells return to the new distribution. Released is an
explicit result: a total decrease could also contain file removal or other
changes, so the library does not infer a saving. Unknown release shows completion
without a fabricated number. Hover or keyboard-focus the available-capacity
reading to inspect the latest completed, failed or cancelled receipt seen by
this window, including host-supplied detail. The receipt remains available
through idle and the next request until a newer result arrives.

Use Failed or Cancelled to report those facts without shrinking the supplied
snapshot. The component never transitions an operation by time. The host owns
request matching, stale-result rejection, cancellation, errors, persistence and
real model execution. The mounted panel retains the last receipt
across snapshot replacements. Mount a fresh panel for a different window
so it starts without the previous receipt. Publish results on the window/UI thread.
Legitimate independent snapshot updates remain possible in every phase.

One bounded presentation cache retains numeric endpoints and 200 cell colors,
not conversation history. Headline, percentage and budget numbers share one
native finite progress, preserving a balanced budget between balanced endpoints.
Continuous shimmer and summary-glyph motion is paint-driven and limited to visible Running
content. Folding retains native state and a nonvisual native operation status,
including explicit release amounts and failure details. The action reuses
`pixelbutton.Button` (PixelButton-01). On activation the face ripples briefly.
While Running, paired pixel fronts repeatedly converge across the face. The label reads “Summarizing…” and the ends of three tiny
lines gather in turn in the leading icon slot. The action keeps its width.
Success shows a check for 850 milliseconds and then restores the idle action icon. The completed receipt and updated snapshot persist while the host can accept a fresh request. Failure uses an alert.
System and instance reduced motion retain the static glyph, busy outline and accessible status. No goroutine, timer or I/O in this component
turns an operation into success. The Gallery fixture publishes its own
receipts, stops offering compaction when only the retained recent messages
remain, and starts with a fresh window identity when reset.

The [shared context percent standard](context-percent.md) supplies the percentage
and occupancy tone. While folded the percentage gains emphasis; while open it
stays secondary to the map. Its compact rounded background uses a soft tint of
that same tone: success below 70%, warning from 70% to below 90%, danger at 90%
or above, and neutral when unknown. The standalone ContextPercent remains
unboxed. Colors use the displayed numeric snapshot, with the same finite
transition as the other readouts; the compaction marker does not redefine the
occupancy bands.

## Independent readable composition

`ContextSnapshot.CategoriesEstimated` selects a readable-content estimate with
its own chart scope. Native Used/Window remain the headline; the map and folded
rail identify their estimated scope, and category cells use category/Window
without scaling to native Used. Unfilled cells remain unknown rather than free.
The separate host-supplied budget readings retain their native meaning. Unknown
native Used does not erase known, comparable readable categories. The default
false value preserves strict observed-partition behavior. See the
[readable composition contract](usage-meter.md#compact-context-panel).

[Implementation](../../x/contextmeter)

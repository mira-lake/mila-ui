# Usage meters and context composition

`UsageMeter` (in `github.com/mira-lake/mila-ui/ui/meter`
package) shows capacity against a positive allowance. It is not task progress.
`ContextUsage` (in `x/contextmeter`) composes an observed context total with independently scoped
readable estimates. Both compose native keyed toggles and transitions, with
compact geometry and an independent three-column table for context. Packages
under `x/*` are experimental, are not covered by the stable `ui/*` v1
compatibility commitment, and may change as domain patterns evolve.

Discover `UsageMeter-01..06` for basic, segmented, compact, near-limit,
over-limit and unknown forms, and `ContextMeter-02` for the inline context panel.
See `ExpandableCard-08` in [expandable cards](expandable-card.md#summary-strip), which shows
the same always-visible summary strip and folding details with storage data.

Example imports for this page:

```go
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/x/contextmeter"
	"github.com/mira-lake/mila-ui/ui/prop"
)
```

```go
meter.UsageMeter(12.4, 20.0, meter.UsageMeterOptions{
	Label: prop.Str("Workspace storage"), Unit: prop.Str("GB"),
	Segments: func() []meter.UsageSegment {
		return []meter.UsageSegment{
			{ID: "docs", Label: "Documents", Value: 4.2},
			{ID: "media", Label: "Images and media", Value: 6.1},
			{ID: "backup", Label: "Backups", Value: 2.1},
		}
	},
})
```

`UsageMeter` takes `used` and `limit` as positional `ui.FloatValue` arguments
(static numeric literals, functions returning `float64`, or `*ui.Signal` /
`*ui.Memo` / `*ui.Async` of `float64`). For changing readings, pass reactive
value arguments alongside `Segments` and `WarnAt` closures bound to the same
observation source, and publish changes on the UI thread while the meter stays
mounted.

All values share one unit. Categories are nonnegative, finite and non-overlapping;
their sum must equal Used, allowing floating-point rounding tolerance. A mismatch
retains the actual total bar and each supplied value with an explicit notice.
Give each segment a unique, nonempty ID and keep it stable across updates.
Missing or repeated IDs also fall back to the total bar and display-only
category readings.
A zero is known zero. Set `Unknown: prop.True` (or a reactive `prop.Bool`
reader) for unavailable observations; invalid values or a nonpositive limit also
show unavailable rather than fabricating zero.
The unavailable reading uses a dashed rail. A known zero retains its
continuous remaining-capacity span.

The default warning threshold is 0.9; `WarnAt` overrides it in `(0, 1]`.
Above the limit, the percentage remains above 100% and the remainder becomes an
explicit overage. The bar uses total usage as denominator with a vertical marker
at the allowance. This marker shares the capacity reference renderer: a thin
line extends four DIPs beyond the rail, separated from the fill by one-DIP side
gaps. Its meaning remains the allowance, independent of the cycle example’s
elapsed-time reference. Category colors retain their meaning across warning states.
`Compact: true` omits the legends; its native track group remains keyboard
reachable for inspection, alongside the actual total meter summary. The rail
also provides the keyboard actions when there is no interactive legend. A
zero-width span has no track action. A visible legend can still show and
inspect an actual zero amount.

`meter.UsageColor(tok *theme.Tokens, index int)` returns a slot from `tok`'s
seven-color categorical scale (negative indices use the first slot and indices
beyond the palette wrap; passing `nil` samples a non-reactive fallback snapshot
of the active window's scoped tokens, or default Light tokens outside a window).
For transparent segment colors, the meter uses each segment's input index and
the current theme. In a custom legend, capture `tokens := theme.TokensOf()` and
read `meter.UsageColor(tokens.Get(), index)` inside a reactive color binding to
follow window theme changes. Supply explicit `Color` values when category
colors must stay fixed across reordering. Colors identify categories, while text
conveys quantities, labels and warning states. Native text wraps in narrow hosts.
Numbers use tabular font features and compact `k` notation above 1,000; hosts that
need exact formatted counts can use `contextmeter.ContextAmount` or `descriptions.Statistic` separately.

## Inspection and motion

The target gutter is 2 DIP. Narrow segments keep the pixels left after rounding
both edges to device pixels. A following segment can donate the gap if it has
room, and a segment that ends the track needs no trailing deduction.
The remainder has its own neutral span and legend item. Track and legend
consume the same data and stable IDs.

Hovering a span or legend previews its amount and share of the allowance in the
headline. Other spans and legends fade to 28% opacity over 160 ms; the matching
legend gains a soft background. Leaving restores the total unless an item is
pinned. Press a legend or span to pin/unpin its category. Native focus also
previews a category; arrows and Home/End move inside the single Tab group.
Escape clears the pin and focus preview without moving native focus. Values
are never edited by inspection; the meter's accessible total stays authoritative.

The headline rolls changed digits and updates the caption with the reading.
Entering, switching, or leaving category inspection updates the number and caption immediately.
Springs animate the position and width of each span. Hover fades and numeric
transitions settle without rebuilding the view. Reduced
motion combines `theme.WithReducedMotion` / `motion.Adopt` with the native system preference. Pin/focus presentation is local to the
mounted meter and window; removed IDs clear stale pins. Keep explicit colors when
reordering IDs should also preserve their color assignments.

## Separating overview and breakdown

`UsageMeterOptions.Layout` optionally places the existing overview and breakdown
in separate containers. Build the overview once and the breakdown at most once,
in a stable order, synchronously within that call. Do not retain either
builder. Both regions share inspection state. Hover, focus and pinned
selection link them in both directions.

For a folding composition, put the overview in an always-visible slot and the
breakdown in retained details, as shown in
[the summary-strip card](expandable-card.md#summary-strip). `Compact: true`
still omits breakdown content. A custom layout keeps track inspection reachable
with the keyboard even while its breakdown is folded. A pinned inspection owns
Escape within either region; after it clears, the containing disclosure may
handle a subsequent Escape. The default layout and keyboard order are unchanged.
Unknown observations still invoke the layout with the unavailable overview and
an empty breakdown; mismatched categories keep their actual amounts without
fabricating comparable geometry.

## Compact context panel

Use `contextmeter.ContextUsage(read, expanded)` with a `func() contextmeter.ContextSnapshot`
reader (such as a signal getter). Include a confirmed capacity reservation in
`ContextSnapshot.Buffer` when available.

```go
expanded := ui.NewSignal(true)
buffer := contextmeter.ContextAmount{Known: true, Amount: 33000, Text: "33.0k"}
initial.Buffer = &buffer
snapshot := ui.NewSignalFunc(initial, nil)
contextmeter.ContextUsage(snapshot.Get, expanded)
```

The native title disclosure folds details while retaining the observed
percentage, used/window summary and thin track. Three fixed reading columns
hold the category label, right-aligned amount and right-aligned share of Window.
The panel consumes the shared `ExpandableCard` summary-strip presentation
(`OverviewStyle: card.OverviewStrip`): a traditional header, an independently
interactive band with a quiet surface and top divider, and folding details.
Header hover stays within the header; the summary track and aligned category
table retain their two-way hover/focus/pinned inspection. Other category labels
and values stay readable while their color marks recede. The track remains
keyboard-reachable while details are folded. Positive spans are named native
toggle buttons, alongside a separate meter reading. Zero-width spans do not
take focus. The card keeps its soft edge,
weak shadow and quieter detail surface, with no nested `InfoCard`.
Its summary and track occupy the always-visible band; folding retains detail
controls. Escape clears pinned inspection first from
the track or category rows; a subsequent Escape folds the details.
The compact track uses six-DIP height and one-DIP gutters; the foundation meter
uses the regular sixteen-DIP height and two-DIP gutters. Matching rows/spans
share the existing native hover/focus/pinned inspection; viewing does not edit
the snapshot. The headline always describes actual observed total usage.

Track spans share one vertical drawing plane. Edges and gutters are rounded to
device pixels, including fractional display scales. A narrow span keeps its
visible pixel and takes gutter room from a wider neighbor; spans too small to
separate at that resolution remain contiguous. A span below pixel resolution
does not introduce another empty gutter. Quantities and hit regions retain their
measured proportions rather than receiving an artificial minimum allocation.

Reuse the [ContextSnapshot](context-window.md) from the responsible host. Used,
Window and Remaining preserve Known, Amount, Text and Quality. Categories can
form the used portion of the bar only when CategoriesComparable is true, all
values are valid, and their sum matches observed Used within rounding tolerance.
Otherwise their independent numbers remain visible and the bar uses observed
Used, with an explicit explanation. Estimates are never stretched to Used.
An unavailable total does not erase known categories. Unknown is shown as a dash;
a known zero stays zero. Shares use Window, never the category sum. A supplied
category Percent is retained when a valid common window can support it.

Buffer is an optional capacity reservation, not consumed input. Supply it only
when the source explicitly confirms the reservation. Nil omits its
row; a nonnil unknown amount stays unknown. A known valid reservation sits at
the end of the window, after available space, with a light hatched fill shared
by the expanded context map and its folded track. An unclaimed budget gap is
never labelled as available. Remaining is supplied by the host,
not calculated from readable estimates. A complete partition must reconcile
Used + Buffer + Remaining with Window within floating-point rounding tolerance;
unknown, invalid or mismatched budget amounts are not combined into alleged free
space. Blank space in an incomplete
track is explicitly not actual remaining capacity. Over-window observations keep
their actual percentage and warning. Library code never collects these values.

A nil `Expanded` keeps the details visible. Retain the disclosure signal on
the original window model to preserve its preference across remounts. Update
`ContextSnapshot.Buffer` on the snapshot signal if the reservation changes. Hosts own source rejection,
update ordering, disposal and any actual context reader or compression. Category inspection performs no I/O or
business action. There is no loaded-file list: a disk file, a tool read and a
captured instruction fragment do not by themselves establish a complete list
of files resident in the displayed context. Instruction-file content may be
classified with instructions when its captured source supports that attribution.

Set `CategoriesEstimated: true` for an independently scoped readable composition.
`CategoriesComparable` must still confirm a common request, source, unit and
window, with non-overlapping known categories. Their amounts are not reconciled
to observed Used. A roundoff-sized excess at the window boundary is accepted
without changing category amounts. Larger excesses make the composition
unavailable. Above the track, the caption shows the readable estimate's
share of Window. Inspecting a span or row shows the matching category name and
estimate in that same caption, even while folded. Native occupancy remains in
the headline. Missing Quality
gets an estimate marker. Only the readable categories participate in this track
and table: unfilled space is not interactive or labelled as observed remaining
capacity. Known host budget readings remain in a separate, noninteractive group
below the composition. A known readable
composition remains visible when native Used is unavailable. Invalid,
incomparable, incomplete or over-window estimates retain their numbers without
fabricating a chart. Observed overage has its own warning, including when the
readable composition is unavailable. With `CategoriesEstimated` false, the
original strict observed-partition validation above remains in force.

Give every category a nonempty ID that is unique in the snapshot and stable
across updates. Duplicate or missing IDs preserve the supplied readings and
make the category chart unavailable for inspection.

Instruction-file content can remain its own captured-content category when its
source supports that attribution. This does not imply a per-file inventory or
prove that arbitrary files read by a tool are still resident in the request.
Switching readings preserves local disclosure and category inspection.

Scope, Basis, At, SourceLabel and Detail remain optional caller provenance.
Library-owned messages use library catalogs; category labels and formatted
amounts remain host-localized. Native metadata is not a claim that the pinned
MyGo Web accessibility bridge supports screen readers.

Context panel totals use the [shared context percent standard](context-percent.md).
The percentage and track keep their positions and sizes as details fold. Category
shares retain their independent neutral numeric columns. Generic allowance meters
keep their own caller-supplied WarnAt behavior.

## Standalone capacity and reading rows

`CapacityBar-01`, `ReadingRow-01` and `ReadingRow-03` provide the regular
sixteen-DIP bare track, independent aligned rows and full-width cycle readings;
`CapacityBar-02`, `ReadingRow-02` and `ReadingRow-04` pair them with explicit
six-DIP slim-rail forms (`CapacityBarCompact`) for sidebars, lists and dense
quota summaries. All six share `ui/meter` track geometry and reference painting
with `UsageMeter`, while retaining distinct over-limit coordinate policies.
Regular rails use sixteen-DIP height and a four-DIP outer radius; category seams
stay square. `ContextUsage` retains its compact height and measured gutters.

```go
elapsed := 30.0 // Supplied by the host from a trusted cycle start and duration.
meter.CapacityReading(95.8, 100.0, meter.CapacityReadingOptions{
	Label: prop.Str("Weekly"), ValueLabel: prop.Str("Left"), ValueText: prop.Str("4.2%"),
	Detail: prop.Str("30% of 7-day cycle elapsed"), Meta: prop.Str("Resets in 4.9 days"),
	Bar: meter.CapacityBarOptions{
		Reference: func() *float64 { return &elapsed },
		TextIncludesValue: true,
		Text:      prop.Str("95.8% consumed; 30% of the 7-day cycle elapsed; resets in 4.9 days"),
	},
})
```

Call `meter.CapacityBar(value, capacity, options)` directly for a bare bar.
`value` and `capacity` are positional `ui.FloatValue` arguments sharing a unit;
capacity must be positive, values nonnegative and finite.
On a standard rail, `Unknown` draws a dashed outline without an observed fill
and exposes an unavailable native reading. A known zero keeps its continuous
neutral rail. A row replaces a missing value with `—`.
A valid overage retains its true native value and host text, while the fill
clips to 100%. These bars always use capacity as the denominator, even for
overage. Hosts must make the overage readable in their supplied text. Color defaults to theme accent; no risk threshold is inferred.

The standard tooltip and accessible label include the percentage. Set
`TextIncludesValue` when `Text` already names that amount. Empty text falls
back to the percentage. The native meter keeps the original numeric value.

`Reference` is an optional value in the same unit and coordinate. It is not
inherently a warning or limit: the host supplies its meaning in `Text` and nearby
visible copy. Nonfinite, negative or out-of-range references are omitted rather
than clamped. Nil means absent, distinct from a real zero at the left edge.
Cycle examples use consumed fill and elapsed-time mark; remaining percentage
is the tail. An unknown cycle has no mark. Main and weekly readings stay separate.
The host owns polling, reset arithmetic, reading text and projections.

`CapacityReading` puts the label and host-formatted value on a shared header
baseline above a full-width track, with optional single-line `Detail` (leading)
and `Meta` (trailing) captions below the track for host-supplied cycle progress
and reset timing. Regular readings use fourteen-DIP body text (medium label,
semibold tabular value), an eight-DIP header/marker-lane gap, and regular bar
size by default: sixteen-DIP track height and four-DIP corner radius. Explicit
compact readings (`CapacityBarCompact`) use twelve-DIP header text, a four-DIP
gap and the six-DIP slim rail. A twenty-eight-DIP lane (fourteen DIPs for
compact) reserves room for a thin projecting time/reference line extending
above and below the track. The one-DIP stroke has a one-DIP neutral gap on
either side through the fill. The line has no inset border or boxed appearance,
and its reserved lane keeps it clear of the heading and following content,
including when absent. The value's trailing edge and the label's leading edge
align with the bar. Long header and footer content stays single-line with native
tooltips. At narrow widths, the value fits its header slot and a trailing
caption leaves room for a leading caption when both are supplied.
With `ValueLabel`, the muted qualifier sits directly beside the
semibold tabular value at the trailing edge. No surrounding card, billing
navigation, settings action or subscription logic is added by the component.

`CapacityBarOptions.Size` accepts `CapacityBarCompact` or `CapacityBarRegular`.
`CapacityBarDefault` (and unrecognized sizes) uses regular size in all three
consumers. Explicit compact size remains available for narrow, dense hosts.
Both sizes share
validation, coordinates, true readings, hover and finite fill motion.

Regular rows share default label/value columns of 96/104 DIPs; explicit compact
rows use 96/88 DIPs. Pass identical
`LabelWidth`/`ValueWidth` to a group to choose another alignment. Labels,
qualifiers and values stay on one line, using ellipsis within their columns.
Native hover tooltips disclose the complete text.
The central bar takes the remaining width. The text columns narrow to leave
room for the rail in constrained hosts. Four-DIP vertical padding gives
the row a quiet hover surface without changing its reading anchors.
Use meaningful host-localized tails, including units or “left” where needed.
Supply `ValueLabel` to separate a short qualifier from the value: the qualifier
uses muted caption text at the column's leading edge, while `ValueText` uses
larger medium-weight tabular figures at its trailing edge. Their first baselines
align. Omit `ValueLabel` for one tabular tail. Regular rows use fourteen-DIP
label/value text; explicit compact rows use twelve-DIP text. Both strings stay
host-owned; the component does not split or interpret formatted text. Unknown
observations retain the qualifier and show a dash in the value slot.
The native bar label retains the full label, actual percentage and supplied
`Text`; custom text should describe the reference and the tail's meaning.

The compact six-DIP round track sits in a fourteen-DIP marker lane. Boundary marks stay
inside the track's horizontal edges and share its coordinate. Its one-DIP reference stroke
has a one-DIP neutral gap on each side where space permits, with edges snapped
to device pixels. These annotation gaps do not rescale the measured fill.
Hovering the bar reveals its full supplied reading; hovering a row adds a subtle
neutral surface and lifts the fill contrast. The finite 120 ms hover feedback
uses `ui.Animated`, repaints on demand and settles after pointer leave.
The SDK controls tooltip delay and dismissal. The 220 ms fill transition
starts from the current fill and only repaints between host updates. System
reduced motion and reference updates apply immediately. Idle bars schedule
no work.


The related [capacity entry](context-percent.md#capacity-entry-and-detail-track)
keeps a seven-DIP track in its popup. It retains host-formatted total readings,
separates known overage from unavailable observations and uses matching category
colors. Its density and partial-estimate semantics remain distinct from the
regular capacity reading and ContextUsage decomposition.

## Forecasts and reset times

In `CapacityBar-03`, `Comparison: true` draws a solid observation and hatches
only the increase to the projected total. Pass the same positive maximum to
each bar. Five equal intervals align the rows and unused space stays open.
The bar updates immediately. Its image description and tooltip combine `Label`
and `Text` without converting the observation to a percentage of the chart.

The default capacity rail draws the observation over a muted projection.
Both presentations take a total in the same unit from `Projection`.
Return nil to omit it. Zero is a real forecast. Negative and nonfinite
forecasts are omitted. An exceeded forecast leaves a tick inside the track.
Both fills and the tick stop at the ends of the scale. An independent forecast
stays visible when there is no observation. The default rail uses a dashed
outline for missing data. Include both amounts and their units in `Text`.

`ReadingRow-05` aligns the host's reset time in an optional `Meta` column.
Use the same `MetaWidth` across rows. `Reference` still positions a separate
tick for elapsed time. The application computes the tick and refreshes the
formatted time, including when the observed amount is unknown.

## Stacked readings and a shared key

Use `ReadingRow-06` (`Stacked: true`) when the capacity track itself is the
primary visual anchor and numeric readouts should stay subordinate. The bar
spans the full row width while a single header line above it places `Label`
and optional `Status` on the left, paired with quiet `ValueLabel` plus
`ValueText` and monospace `Meta` on the right.

`Stacked` ignores `LabelWidth` and `ValueWidth`. When `MetaWidth` is positive,
trailing timestamps or durations align across sibling rows; otherwise `Meta`
sizes to its content and hides when empty. Unset or transparent `ValueColor`
renders in quiet tertiary regular ink so healthy rows do not compete with the
bar; supplying a semantic color (such as warning or danger ink, including
`style.LightDark` values) lifts the reading to medium weight once resolved.

```go
meter.CapacityLegend(meter.CapacityLegendOptions{
	Fill: prop.Str("Used"), Reference: prop.Str("Elapsed"),
})
elapsed := 43.0
meter.ReadingRow(93, 100, meter.ReadingRowOptions{
	Stacked: true, Label: prop.Str("Weekly"),
	ValueLabel: prop.Str("Left"), ValueText: prop.Str("7%"),
	Meta: prop.Str("4d 6h"), MetaWidth: 76,
	Bar: meter.CapacityBarOptions{
		Size: meter.CapacityBarCompact, Reference: func() *float64 { return &elapsed },
		TextIncludesValue: true, Text: prop.Str("93% used, 43% elapsed"),
	},
})
```

Use `Status` for a short annotation beside the heading and `MetaTooltip`
for an exact time. `ValueColor` applies only to the reading. An independent
reading may still be available when the observation is missing. Pass it in
`UnknownText` to replace the dash while keeping the track unknown. Supply
the same `Color` to a custom fill and its legend. Omit a legend label to
hide that sample.

## Selectable bar strips

Use `BarStrip-01` (`meter.BarStrip(items, options)`) to select between discrete
periods or buckets while comparing their magnitudes on one shared vertical
scale. Each tile pairs a short top reading, a vertical observed bar with an
optional translucent forecast cap (`Projection`), and a compact bottom caption.

```go
selected := ui.NewSignal("current")
meter.BarStrip([]meter.BarStripItem{
	{ID: "w1", Label: "11/24", ValueText: "18.4×", Value: 18.4},
	{ID: "w2", Label: "12/01", ValueText: "29.1×", Value: 29.1},
	{ID: "current", Label: "Current", ValueText: "21.6×", Value: 21.6, Projection: 36.0},
}, meter.BarStripOptions{
	Label:      prop.Str("Period comparison"),
	SelectedID: selected.Get,
	OnSelect:   selected.Set,
})
```

`items` accepts any `ui.ListValue[meter.BarStripItem]`. Give each item a stable,
unique `ID`. When `Scale` is omitted or non-positive, the strip auto-scales from
the largest finite positive `Value` or `Projection` across visible items. Small
strictly positive values keep an 8% minimum visible bar height, while exact
zeros stay empty on the neutral rail. Unknown observations show an em dash
without erasing an independent `Projection` cap. Disable individual tiles with
`BarStripItem.Disabled` or disable the whole strip via native `Element.Disabled`.

For a standalone proportional track without legends, `meter.CompositionTrack(total, parts, o)` renders an explicit total and nonnegative `meter.CompositionPart` slices, displaying `CompositionOptions.Fallback` (`prop.Text`) when the total or part amounts are invalid or exceed the total.

[Implementation](../../ui/meter)

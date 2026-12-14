# Change statistics

`diffviewer.DiffStats` presents line counts without creating a `DiffState`,
buffer or `DiffView`. Mount it alone or synchronously in any trailing/content
slot. The application owns original item IDs, counting and completeness.

```go
package example

import (
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func ChangeCount() {
	diffviewer.DiffStats(diffviewer.DiffCounts{
		Added:   12480,
		Deleted: 37,
		Status:  diffviewer.StatsComplete,
	}, diffviewer.DiffStatsOptions{
		Variant: diffviewer.StatsCompact,
		Label:   prop.Str("Document changes"),
	}).Key("change-a")
}
```

## Facts and presentation

| Status | Meaning |
| --- | --- |
| `StatsUnknown` (zero value) | No observation; supplied counts are ignored |
| `StatsComplete` | Counts cover the full comparison; zero means exactly zero |
| `StatsPartial` | Observed lower bounds; a leading `≥` marks incompleteness, including partial zero |
| `StatsPending` | Counting has not finished; supplied counts are ignored |
| `StatsBinary` | Binary comparison with no line counts |
| `StatsUncountable` | Line counts do not apply for another reason |

Invalid statuses behave as unknown. Counts are unsigned 64-bit values; the
overview avoids an overflow-prone integer sum. Missing data is never zero.

`StatsNumbers` shows exact signed figures and wraps between them if needed.
Nonzero counts use the theme's addition and deletion colors. Zero stays readable
in the theme's muted text color. Set `OmitZero: true` to hide the `+0`
or `−0` half when only one side is nonzero.
`CountWidth` optionally reserves a minimum width for each numeric column, with
trailing-aligned tabular figures. Use the same width for a summary and its rows,
and account for the compact button's padding when aligning their outer edges.
Zero keeps intrinsic sizing; larger values still receive their required width.
`StatsBar` shows five cells: the filled count grows with
`ceil(log10(total+1)*2)`, capped at five, with at least two filled cells when
both directions are nonzero. The split approximates the ratio;
both signs retain a cell when both are nonzero. Exact zero leaves all cells
empty. Each cell is 5×8 DIP, with 2-DIP gaps. Pending statistics use a static
alternating neutral strip; the component schedules no motion or refresh.
The strip is an overview, not a counting progress indicator.

`StatsCompact` truncates large values to integer `k/M/G/T/P/E` figures. It does
not round up or change the underlying exact value. Prefer bar/compact forms
in narrow trailing slots. An exact 20-digit value still needs its text width.
Bar/compact forms use `—` for unknown, a compact `BIN`/localized binary label,
and `N/A`/localized uncountable label. Invalid statuses use the unknown face.

## Interaction and lifetime

Bar and compact forms use native buttons: Tab focuses; Enter/Space or pointer
opens a native detail popover; Escape/outside press dismisses it. The trigger
claims Enter even inside a native list or tree, without submitting its selected
row. The focused trigger handles Escape while its popover is open; Tab enters
the popup controls. Escape from those controls closes their own popup and
returns focus to its trigger. An outside click keeps focus with its destination.
The accessible value contains the exact signed pair or the localized status
when counts are unavailable. The description includes the status and any exact
counts even while the detail is closed.
The popup keeps the original control's identity when other overlays or focus
tooltips appear and disappear, preserving its keyboard focus and local state.
The numbers form is a noninteractive semantic group. Signs and text carry
meaning without color.
The floating detail follows the shared surface appearance, supports text
selection, and offers a native copy button. Large displayed counts have comma
grouping for reading; the copy button writes the exact signed, ungrouped pair
(`+12480 −37`). Partial readings copy a leading `≥` so the lower-bound fact
survives outside the interface. Missing/non-countable readings disable count
copy. Opening a detail adds a quiet background to its trigger without changing
the facts.

Use `DiffStats` with a `diffviewer.DiffCounts` value for a fixed snapshot. For
live counts, create a signal with `counts := ui.NewSignal(diffviewer.DiffCounts{...})`
and mount `diffviewer.DiffStats(counts.Get, opts)`. Updating the signal refreshes
the readout, open detail, and copy target together. Wrap `DiffStats` in
`ui.DynamicOn` when switching `Variant` or `OmitZero` dynamically.

Each mount owns its disclosure state. The returned element stays valid until
unmount. The optional `.Key("change-a")` names it for automation. In a
reorderable collection, use the original item ID as the `ui.For` key so the
disclosure follows its row.
DiffViewer's status row reuses the numbers form with its
existing native statistics cache, without changing the diff engine.

Gallery: `DiffStats-01` (exact), `DiffStats-02` (bar), `DiffStats-03` (compact),
pages 560–562. Each has an independent primary item action and a wrapping
segmented data selector in the separate Settings region, covering mixed and
large values, zero, partial, partial zero, pending, unknown, binary,
uncountable, additions only and deletions only, plus an explicit maximum-uint64
sample. The preview pairs standalone use with a 340-DIP multirow sidebar,
including stable comparison rows. Native arrows select directly; locale and
layout changes preserve the caller's selected data ID.

See [Web accessibility support](../architecture/publish-web.md#web-accessibility-support).

[Implementation](../../ui/diffviewer)

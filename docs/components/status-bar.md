# Service status bar

`status.Bar` renders an ordered sequence of discrete service status intervals
with rounded vertical bars, gap-snapping pointer and keyboard period inspection,
an anchored floating tooltip, optional start/end labels, and a coordinated
bidirectional [status legend](#standalone-legend-and-counts). The Gallery form
is `StatusBar-01` (Service Status Bar, slug `status-bar`, page `806`) under
**Specialized → Status Bar**.

## Usage

```go
package statusbarexample

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type Model struct {
	Segments   []status.BarSegment
	Inspection status.BarInspection
	Appearance *theme.Appearance
}

func (m *Model) View(c *ui.Context) {
	status.Bar(c.Key("api-history"), status.BarOptions{
		Label:      "API Gateway",
		Segments:   m.Segments,
		StartLabel: "24h ago",
		EndLabel:   "Now",
		ShowLegend: true,
		ShowCounts: true,
		Inspection: &m.Inspection,
		Appearance: m.Appearance,
	})
}
```

## Standalone legend and counts

Share one `*status.BarInspection` across a standalone `status.BarLegend` and
one or more `status.Bar` strips, computing counts with `status.CountBarSegments`:

```go
func sharedLegendView(c *ui.Context, insp *status.BarInspection, segments []status.BarSegment) {
	counts := status.CountBarSegments(segments, nil)
	ui.Column(c).FillWidth().Gap(theme.SpaceTight).Children(func() {
		status.BarLegend(c.Key("legend"), status.BarLegendOptions{
			Counts:     counts,
			ShowCounts: true,
			HideZero:   true,
			Inspection: insp,
		})
		status.Bar(c.Key("bar"), status.BarOptions{
			Label:      "Worker Pool",
			Segments:   segments,
			Inspection: insp,
		})
	})
}
```

## Built-in and custom statuses

When `Statuses` is omitted, `status.Bar` and `status.BarLegend` use
`status.DefaultBarStatuses(c)`, providing five localized categories mapped to
`ui/theme` semantic `Status` marks across Moon Light, Moon Dark, OLED Pure
Black, and High Contrast:

| Constant | Tone | Severity | Meaning |
| --- | --- | --- | --- |
| `BarOperational` | `BarToneSuccess` | `0` | Normal service operation |
| `BarUnknown` | `BarToneNeutral` | `10` | Missing telemetry or unrecognized status |
| `BarMaintenance` | `BarToneInfo` | `20` | Planned maintenance window |
| `BarDegraded` | `BarToneWarning` | `30` | Elevated latency or partial degradation |
| `BarOutage` | `BarToneDanger` | `40` | Service interruption |

Custom `BarStatus` entries resolve color via `status.ResolveBarTone`: when
`Color` is non-transparent (`Color.A > 0`), `Color` takes precedence and maps
through `theme.ToneFromSeed` for contrast-checked tokens; when `Color` is zero
(transparent), `Tone` selects `tok.Status.*` (with the zero value
`BarToneNeutral` mapping to `tok.Status.Neutral`). If a custom `Statuses` slice
omits `BarUnknown`, unrecognized segment status IDs still fall back to a
neutral `BarUnknown` entry (and `CountBarSegments` counts them under
`BarUnknown`) without inserting `BarUnknown` into the legend.

## Inspection, options, and live updates

- **Segment silhouettes, `Height`, and `Compact`**: `BarStyleStrip` (default)
  renders slim vertical strips (`20` DIP standard / `16` DIP compact) with slim
  vertical swatches in `BarLegend`. `BarStyleBlock` renders shorter blocks
  (`13` DIP standard / `10` DIP compact). Setting a finite positive `Height`
  overrides the default visual height and clamps to `[8, 64]` DIP; `Compact`
  also tightens the minimum hit height (`22` vs `26` DIP) and vertical stack
  spacing.
- **`Label`, `Appearance`, and empty `Segments`**: `BarOptions.Label` is used
  solely for accessibility (group name and per-segment accessible description;
  no visible heading is rendered). Non-nil `Appearance` styles the floating
  period tooltip when compatible with `c.Theme()`; foreign themes fall back to
  `c.Theme()`. Passing an empty `Segments` slice renders a localized empty-state
  placeholder inset row (and still renders the legend if `ShowLegend: true`,
  with no counts).
- **`BarLegendOptions` with `Counts == nil` or `Inspection == nil`**: Both
  `ShowCounts` and `HideZero` take effect only when `Counts` is non-nil; when
  `Counts == nil`, all statuses remain visible with no count badges. Passing
  `Inspection: nil` to `BarLegend` (or `Bar`) falls back to component-local
  inspection state so local hover/focus/pin visuals work without linking to
  other components.
- **`BarInspection` methods**: All four methods are nil-safe. `ActiveStatus()`
  returns the currently spotlighted status ID in priority order **legend hover
  > active legend focus (unless suppressed by `Escape`) > pinned status** (or
  `""`). `Pinned()` returns the pinned status ID (or `""`). `SetPinned(id)`
  pins `id` (or clears the pin when `id == ""`), and `Clear()` clears the
  pinned spotlight without disturbing live hover or focus.
- **Gap-snapping hover and keyboard focus**: Narrow gaps between segments snap
  to the nearest interval so horizontal sweeps do not flicker, and at most one
  bar tooltip displays at a time across a window. Pointer clicks on the
  read-only plot never show a focus ring or pin a tooltip. Keyboard `Tab` focus
  steps through intervals with `Left` / `Right` / `Home` / `End`, and `Escape`
  dismisses the tooltip while keeping focus.
- **Bidirectional legend coordination**: Share one `*status.BarInspection`
  between `status.BarLegend` and one or more `status.Bar` strips. Hovering or
  focusing a legend item spotlights matching bars and softens others; clicking
  pins that spotlight until clicked again, cleared with `Escape`, or reconciled
  away if the pinned status is removed from the legend's `Statuses` dictionary.
  Hovering or focusing a bar softly illuminates its status in the legend,
  yielding whenever a legend hover, active legend focus, or pin is active.
  `Escape` handling is scoped to the focused control (`Bar` plot or `BarLegend`
  root) and dismisses one layer at a time (on a focused `Bar`, the first
  `Escape` clears active segment inspection/tooltip while a subsequent `Escape`
  clears the legend pin).
- **Segment fields and in-place color updates**: Each `BarSegment` carries `ID`
  (stable unique key for live updates and tooltip tracking—color transitions
  match by `(ID, occurrence index)`, while tooltip leave-grace requires the
  same slot index and key, and for empty or duplicate IDs additionally requires
  the full `BarSegment` value at that slot to remain identical), `Label`
  (tooltip header; empty falls back to a localized 1-based label), `Status`,
  and optional `Description` (appended in full to the accessible label, while
  the visual floating tooltip clamps display to 3 lines). Idle settled bars
  schedule zero animation frames. Hidden, inactive, or disabled views suppress
  motion and floating tooltips immediately, while `ReduceMotion` disables
  transition animations and keeps period tooltips inspectable.

[Implementation](../../ui/status)

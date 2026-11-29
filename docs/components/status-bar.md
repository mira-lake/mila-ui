# Service status bar

`status.Bar` renders an ordered sequence of discrete service status intervals
with rounded vertical bars, gap-snapping pointer and keyboard period inspection,
an anchored floating tooltip, optional start/end labels, and a coordinated
bidirectional [status legend](../../ui/status/bar_legend.go). The Gallery form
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

Custom `BarStatus` entries can supply either a semantic `Tone` or an explicit
seed `Color` (resolved through `theme.ToneFromSeed` for consistent contrast).
Unrecognized segment status IDs fall back to `BarUnknown`.

## Inspection, legend spotlighting, and live updates

- **Segment silhouettes**: `BarStyleStrip` (default) renders tall, slender
  capsule-rounded vertical strips (`32` DIP standard / `22` DIP compact) with
  vertical pill swatches in `BarLegend`. Set `Style: status.BarStyleBlock` for
  shorter rounded rectangular blocks (`20` DIP standard / `14` DIP compact).
- **Gap-snapping hover and keyboard focus**: Narrow gaps between segments snap
  to the nearest interval so horizontal sweeps do not flicker, and at most one
  bar tooltip displays at a time across a window. Pointer clicks on the
  read-only plot never show a focus ring or pin a tooltip. Keyboard `Tab` focus
  steps through intervals with `Left` / `Right` / `Home` / `End`, and `Escape`
  dismisses the tooltip while keeping focus.
- **Bidirectional legend coordination**: Share one `*status.BarInspection`
  between `status.BarLegend` and one or more `status.Bar` strips. Hovering or
  focusing a legend item spotlights matching bars and softens others; clicking
  pins that spotlight until clicked again or cleared with `Escape`. Hovering or
  focusing a bar softly illuminates its status in the legend.
- **In-place color updates**: Supply stable non-empty `BarSegment.ID` values so
  status changes transition smoothly in place without replaying entrance motion.
  Idle settled bars schedule zero animation frames. Hidden, inactive, or
  disabled views suppress motion and floating tooltips immediately, while
  `ReduceMotion` disables transition animations and keeps period tooltips
  inspectable.

[Implementation](../../ui/status)

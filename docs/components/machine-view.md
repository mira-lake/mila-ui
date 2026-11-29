# Machine status view

`ui/machineview` is an L3 composite widget that groups monitored services by
machine on top of [status.Bar](status-bar.md) and a shared interactive
[status.BarLegend](../../ui/status/bar_legend.go). The Gallery form is
`MachineView-01` (Machine Status View, slug `machine-view`, page `807`) under
**AI Components → Machine View**.

## Usage

```go
package machineviewexample

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/machineview"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type Model struct {
	Fleet      machineview.State
	Machines   []machineview.Machine
	Appearance *theme.Appearance
}

func (m *Model) View(c *ui.Context) {
	machineview.View(c.Key("fleet"), &m.Fleet, machineview.Options{
		Title:      "Compute Fleet",
		Subtitle:   "Last 90 days",
		Machines:   m.Machines,
		StartLabel: "90d ago",
		EndLabel:   "Today",
		Appearance: m.Appearance,
	})
}
```

## Collapse rollup and shared spotlighting

- **Collapsed worst-case rollup**: When a machine is collapsed,
  `machineview.RollupMachine` synthesizes a full-width compact status bar
  directly beneath the machine header line by picking the highest-severity
  status across aligned service intervals (`Outage > Degraded > Maintenance >
  Unknown > Operational`), attributing affected services in each interval's
  tooltip. Host-supplied `Machine.SummarySegments` take precedence; unaligned
  service slices fall back to the machine's live health summary without
  fabricating misaligned buckets.
- **Expanded detail rows**: Expanding a machine hides the collapsed rollup bar
  to avoid duplication and reveals indented full-width service rows with each
  service's own `status.Bar`, role, and uptime readout.
- **Shared legend spotlight**: Hovering, focusing, or pinning a status in the
  shared fleet legend spotlights matching intervals across all collapsed and
  expanded machines simultaneously.
- **Segment style and embeddable layouts**: `BarStyle` forwards
  `status.BarStyleStrip` (default slender vertical strips) or
  `status.BarStyleBlock` (compact rounded blocks) to the fleet legend, collapsed
  rollup bars, and expanded service rows. Use `Flat: true`, `HideHeader: true`,
  `DefaultCollapsed: true`, and `State.CollapseHealthy` to embed the view
  inside tabbed pages or multi-panel dashboards.

[Implementation](../../ui/machineview)

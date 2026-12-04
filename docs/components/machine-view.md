# Machine status view

`ui/machineview` is a composite machine status panel that groups monitored
services by machine on top of [status.Bar](status-bar.md) and a shared
interactive [status.BarLegend](status-bar.md). The Gallery form is
`MachineView-01` (Machine Status View, slug `machine-view`, page `807`) under
**AI Ops & Setup → Machine View**.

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
	theme.Adopt(c, m.Appearance)
	machineview.View(c.Key("fleet"), &m.Fleet, machineview.Options{
		Title:      "Compute Fleet",
		Subtitle:   "Last 90 days",
		Machines:   m.Machines,
		StartLabel: "90d ago",
		EndLabel:   "Today",
	})
}
```

## State, identity, and data contracts

- **State ownership and `nil` fallback**: Retain a `machineview.State` (zero
  value ready to use) when you need bulk helpers or shared inspection access.
  Calling `machineview.View(c, nil, o)` falls back to element-local state so
  disclosure toggles and legend spotlighting still work within that mounted
  view.
- **`State` methods and sticky overrides**: `Expanded(id, defaultExpanded)`
  reads the per-machine disclosure override (returning `defaultExpanded` on a
  `nil` `*State` or when no override exists). `SetExpanded(id, open)`,
  `ExpandAll(machines)`, `CollapseAll(machines)`, and `CollapseHealthy(machines,
  statuses)` write sticky per-machine disclosure overrides (all writing methods
  are no-ops on a `nil` `*State`; `SetExpanded` also ignores an empty ID).
  Recorded overrides are sticky and take precedence over later changes to
  `Options.DefaultCollapsed`. `CollapseHealthy` collapses a machine only when
  it has at least one service and **all** of its services have healthy live
  status and **all** of their historical segments are healthy (at or below the
  lowest severity in `statuses`, non-synthetic); machines with zero services or
  with any non-healthy service or historical segment are expanded.
  `Inspection()` returns the embedded `*status.BarInspection` (ready on a
  zero-value `State`, or `nil` on a `nil` `*State`).
- **Stable IDs**: Provide unique, non-empty `Machine.ID` values across
  `Options.Machines` (used for element keying and `State` disclosure overrides;
  empty IDs fall back to `Name+"#"+index` or `"machine#"+index`) and unique
  `Service.ID` values within each machine (empty IDs fall back to positional
  keys).
- **Live status precedence (`Service.Current` vs `Service.Segments`)**: A
  service's live status uses `Service.Current` when non-empty; otherwise it
  falls back to the last entry of `Service.Segments`, or `status.BarUnknown`
  when `Segments` is empty.
- **Custom `Statuses`, display order, and severity comparison**: When
  `Options.Statuses` is supplied, the caller's slice order is preserved for
  legend display, while `BarStatus.Severity` is used for health and worst-case
  comparison: the lowest `Severity` among valid entries is the healthy baseline
  and higher values represent more severe faults. If a custom dictionary omits
  `status.BarUnknown`, a synthetic fallback `BarUnknown` ranks strictly above
  the healthy baseline and strictly below any explicit higher-severity fault
  regardless of numeric spacing.

## Collapse rollup, summaries, and shared spotlighting

- **Collapsed worst-case rollup (`RollupMachine`)**: When a machine is
  collapsed, `machineview.RollupMachine` synthesizes a full-width compact
  status bar directly beneath the machine header line by picking the
  highest-severity status across aligned service intervals (`Outage > Degraded
  > Maintenance > Unknown > Operational` for the default vocabulary) and
  attributing affected services in each interval's tooltip (listing the top
  three most severe affected services when multiple services are impacted, plus
  a remaining count for any additional services). Host-supplied
  `Machine.SummarySegments` take precedence (returning `Aligned: true`).
  Otherwise alignment requires at least one service, identical non-zero segment
  counts across all services, and matching non-empty `Label` values at each
  bucket index (empty labels are tolerated). Unaligned service slices return
  `Aligned: false` and fall back to the machine's live health summary without
  fabricating misaligned buckets.
- **Fleet summary (`Summarize`)**: `machineview.Summarize(c, machines,
  statuses)` aggregates `TotalMachines`, `HealthyMachines`,
  `AffectedMachines`, `TotalServices`, `AffectedServices`, `WorstStatus` (based
  on live service status; empty when `machines` is empty), and `SegmentCounts`
  (totalling every service history segment under its resolved status ID, with
  unrecognized IDs counted under `status.BarUnknown`). Machines with zero
  services count as affected and contribute `status.BarUnknown` to
  `WorstStatus`. Passing `c == nil` to `Summarize` or `RollupMachine` is safe
  (synthesized strings fall back to the default source catalog locale).
- **Expanded detail rows**: Expanding a machine hides the collapsed rollup bar
  to avoid duplication and reveals indented full-width service rows with each
  service's own `status.Bar`, role, and uptime readout.
- **Shared legend spotlight**: Hovering, focusing, or pinning a status in the
  shared fleet legend spotlights matching intervals across all collapsed and
  expanded machines simultaneously. Pressing `Escape` while a pin is active
  clears the pin within this view's scope; when keyboard focus is inside a
  child `status.Bar`, the first `Escape` may dismiss that bar's active period
  inspection before a subsequent `Escape` clears the pin.
- **Segment style and embeddable layouts**: `BarStyle` forwards
  `status.BarStyleStrip` (default slender vertical strips) or
  `status.BarStyleBlock` (compact rounded blocks) to the fleet legend, collapsed
  rollup bars, and expanded service rows. Use `Flat: true`, `HideHeader: true`,
  `HideLegend: true`, `DefaultCollapsed: true`, and `State.CollapseHealthy` to
  embed the view inside tabbed pages or multi-panel dashboards.

[Implementation](../../ui/machineview)

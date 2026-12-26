# Machine status view

`github.com/mira-lake/mila-ui/x/machineview` is a composite machine status panel that groups monitored
services by machine on top of [statusbar.Bar](status-bar.md) and a shared
interactive [statusbar.Legend](status-bar.md). Packages under `x/*` are
experimental, are not covered by the stable `ui/*` v1 compatibility commitment,
and may change as domain patterns evolve. The Gallery form is
`MachineView-01` (Machine Status View, slug `machine-view`, page `807`) under
**AI Ops & Setup → Machine View**.

## Usage

```go
package machineviewexample

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/machineview"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type Model struct {
	Fleet      machineview.State
	Machines   *ui.Signal[[]machineview.Machine]
	Appearance *ui.Signal[*theme.Appearance]
}

func NewModel(machines []machineview.Machine, appearance *theme.Appearance) *Model {
	return &Model{
		Machines:   ui.NewSignalFunc(machines, nil),
		Appearance: ui.NewSignal(appearance),
	}
}

func (m *Model) View() {
	theme.AdoptAppearance(m.Appearance)
	machineview.View(&m.Fleet, m.Machines, machineview.Options{
		Title:      prop.Str("Compute Fleet"),
		Subtitle:   prop.Str("Last 90 days"),
		StartLabel: prop.Str("90d ago"),
		EndLabel:   prop.Str("Today"),
	})
}
```

Create one model per window and mount `m.View` once. Publish a new fleet
snapshot with `m.Machines.Set(next)` on the UI thread. Passing a signal or
`func() []machineview.Machine` as the `machines` argument keeps rows with
stable IDs mounted across reorders. Use `m.Appearance.Set(nextAppearance)` to
change the window theme.

## State, identity, and data contracts

- **State ownership and `nil` fallback**: Retain a `machineview.State` (zero
  value ready to use) when you need bulk helpers or shared inspection access.
  Calling `machineview.View(nil, machines, o)` falls back to element-local state so
  disclosure toggles and legend spotlighting still work within that mounted
  view. To switch state owners on a mounted view, wrap `View` in `ui.DynamicOn`.
- **`State` methods and sticky overrides**: `Expanded(id, defaultExpanded)`
  tracks disclosure changes in a binding. It returns `defaultExpanded` on a
  nil receiver or when no override exists. `SetExpanded(id, open)`,
  `ExpandAll(machines)`, `CollapseAll(machines)`, and `CollapseHealthy(machines,
  statuses)` write sticky per-machine disclosure overrides (all writing methods
  are no-ops on a `nil` `*State`; `SetExpanded` also ignores an empty ID).
  Recorded overrides are sticky and take precedence over later changes to
  `Options.DefaultCollapsed`. `CollapseHealthy` collapses a machine only when
  it has at least one service and **all** of its services have healthy live
  status and **all** of their historical segments are healthy (at or below the
  lowest severity in `statuses`, non-synthetic); machines with zero services or
  with any non-healthy service or historical segment are expanded.
  `Inspection()` returns the embedded `*statusbar.Inspection` (ready on a
  zero-value `State`, or `nil` on a `nil` `*State`).
- **Stable IDs**: Provide unique, non-empty `Machine.ID` values across
  `machines` (used for element keying and `State` disclosure overrides;
  empty IDs fall back to `Name+"#"+index` or `"machine#"+index`) and unique
  `Service.ID` values within each machine (empty IDs fall back to positional
  keys).
- **Live status precedence (`Service.Current` vs `Service.Segments`)**: A
  service's live status uses `Service.Current` when non-empty; otherwise it
  falls back to the last entry of `Service.Segments`, or `statusbar.Unknown`
  when `Segments` is empty.
- **Custom `Statuses`, display order, and severity comparison**: When
  `Options.Statuses` is supplied, the caller's slice order is preserved for
  legend display, while `Status.Severity` is used for health and worst-case
  comparison: the lowest `Severity` among valid entries is the healthy baseline
  and higher values represent more severe faults. If a custom dictionary omits
  `statusbar.Unknown`, a synthetic fallback `Unknown` ranks strictly above
  the healthy baseline and strictly below any explicit higher-severity fault
  regardless of numeric spacing.

## Collapse rollup, summaries, and shared spotlighting

- **Collapsed worst-case rollup (`RollupMachine`)**: When a machine is
  collapsed, `machineview.RollupMachine(machine, statuses)` synthesizes a
  full-width compact status bar beneath the header by picking the
  highest-severity status across aligned service intervals
  (`Outage > Degraded > Maintenance > Unknown > Operational` by default) and
  attributing affected services in each interval's tooltip (listing the top
  three most severe affected services when multiple services are impacted, plus
  a remaining count for any additional services). Host-supplied
  `Machine.SummarySegments` take precedence (returning `Aligned: true`).
  Otherwise alignment requires at least one service, identical non-zero segment
  counts across all services, and matching non-empty `Label` values at each
  bucket index (empty labels are tolerated). Unaligned service slices return
  `Aligned: false` and fall back to the machine's live health summary without
  fabricating misaligned buckets.
- **Fleet summary (`Summarize`)**: `machineview.Summarize(machines, statuses)`
  aggregates `TotalMachines`, `HealthyMachines`,
  `AffectedMachines`, `TotalServices`, `AffectedServices`, `WorstStatus` (based
  on live service status; empty when `machines` is empty), and `SegmentCounts`
  (totalling every service history segment under its resolved status ID, with
  unrecognized IDs counted under `statusbar.Unknown`). Machines with zero
  services count as affected and contribute `statusbar.Unknown` to
  `WorstStatus`. `Summarize` and `RollupMachine` use the current
  window's locale when available and the library default outside a window.
  `SummarizeIn` and `RollupMachineIn` accept an explicit window context as
  their first argument. Pass nil there for the default locale.
- **Expanded detail rows**: Expanding a machine hides the collapsed rollup bar
  to avoid duplication and reveals indented full-width service rows with each
  service's own `statusbar.Bar`, role, and uptime readout.
- **Shared legend spotlight**: Hovering, focusing, or pinning a status in the
  shared fleet legend spotlights matching intervals across all collapsed and
  expanded machines simultaneously. Pressing `Escape` while a pin is active
  clears the pin within this view's scope; when keyboard focus is inside a
  child `statusbar.Bar`, the first `Escape` may dismiss that bar's active period
  inspection before a subsequent `Escape` clears the pin.
- **Segment style and embeddable layouts**: `BarStyle` forwards
  `statusbar.StyleStrip` (default slender vertical strips) or
  `statusbar.StyleBlock` (compact rounded blocks) to the fleet legend, collapsed
  rollup bars, and expanded service rows. Use `Flat: true`, `HideHeader: true`,
  `HideLegend: true`, `DefaultCollapsed: true`, and `State.CollapseHealthy` to
  embed the view inside tabbed pages or multi-panel dashboards.

[Implementation](../../x/machineview)

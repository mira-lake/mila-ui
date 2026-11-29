# Chart cards

`ChartCard` wraps any chart from [ui/chart](../../ui/chart) in a framed,
theme-aware panel with an optional header, rolling headline metric,
interactive series breakdown list, and collapsible details drawer.
Discover two Gallery forms, `ChartCard-01` (vertical 7D/14D segmented
breakdown card) and `ChartCard-02` (horizontal segmented breakdown card).

Example imports for this page:

```go
import (
    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/chart"
)
```

```go
package main

import (
    "fmt"

    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/chart"
)

type spendModel struct {
    bars        chart.BarChartState
    detailsOpen bool
    ready       bool
}

func (m *spendModel) view(c *ui.Context) {
    if !m.ready {
        m.ready = true
        _ = m.bars.Replace(chart.BarChartSnapshot{
            Categories: []chart.BarChartCategory{
                {ID: "mon", Label: "Mon"},
                {ID: "tue", Label: "Tue"},
                {ID: "wed", Label: "Wed"},
            },
            Series: []chart.BarChartSeries{
                {ID: "alpha", Label: "Alpha", Values: []float64{120, 90, 140}},
                {ID: "beta", Label: "Beta", Values: []float64{60, 80, 40}},
            },
        })
    }

    seriesData := []struct {
        id, label string
        subtotal  float64
    }{
        {"alpha", "Alpha", 350},
        {"beta", "Beta", 180},
    }
    var total float64
    rows := make([]chart.ChartCardSeries, len(seriesData))
    for i, item := range seriesData {
        visible := m.bars.SeriesVisible(item.id)
        if visible {
            total += item.subtotal
        }
        rows[i] = chart.ChartCardSeries{
            ID:       item.id,
            Label:    item.label,
            Value:    fmt.Sprintf("%.0f", item.subtotal),
            Color:    m.bars.SeriesColor(c.Theme(), item.id),
            Inactive: !visible,
        }
    }

    c.Key("spend-card")
    chart.ChartCard(c, chart.ChartCardOptions{
        Title:           "Daily spend",
        Subtitle:        "3 days",
        Metric:          fmt.Sprintf("%.0f", total),
        MetricValue:     total,
        MetricUnit:      "units",
        Width:           420,
        Series:          rows,
        OnSeriesToggle:  func(id string, visible bool) { m.bars.SetSeriesVisible(id, visible) },
        DetailsLabel:    "Details",
        DetailsExpanded: &m.detailsOpen,
        Details: func() {
            ui.Text(c, "Peak day: Mon")
        },
    }, func(scope chart.ChartCardScope) {
        c.Key("bars")
        chart.BarChart(c, &m.bars, chart.BarChartOptions{
            Label:              "Daily spend bars",
            Height:             168,
            Mode:               chart.BarStacked,
            Segmented:          true,
            HideLabel:          true,
            HideValueAxis:      true,
            HideLegend:         true,
            HideHelp:           true,
            ShowShares:         true,
            SortReadoutByValue: true,
            HighlightSeriesID:  scope.HighlightedSeriesID,
        })
    })
}
```

## Structure and ownership

`ChartCard` stays free of domain terms and data fetching. Callers retain their
selected period, chart state (`BarChartState`, `LineChartState`,
`PieChartState`, etc.) and any disclosure boolean on their window model:

- **Header**: `Title`, `Subtitle`, and optional `Controls` (such as a compact
  `segmented.Segmented` range switcher). Controls wrap cleanly on narrow cards.
- **Rolling headline metric**: `Metric`, `MetricValue`, and optional
  `MetricUnit` render via `motion.NumericText` (`NumericMetric` cadence). Pass
  `math.NaN()` for `MetricValue` when displaying a non-numeric placeholder such
  as `—`.
- **Same-frame series highlight**: `ChartCard` reserves the chart body slot in
  visual/focus order above `Series`, populates `Series` first to resolve the
  active row under the pointer or visible keyboard focus, and passes
  `ChartCardScope.HighlightedSeriesID` straight into `body` on the same build
  pass—zero frame lag and zero extra invalidations.
- **Interactive or static series rows**: Each `ChartCardSeries` defaults to
  active (`Inactive: false`). Supply `OnSeriesToggle` to make each row a native
  toggle button (pointer click, Space, Enter); omit `OnSeriesToggle` for a
  read-only breakdown list that still supports hover highlighting. Pass
  `state.SeriesColor(c.Theme(), id)` so breakdown dots match the exact base
  colors resolved by `BarChart`.
- **Optional collapsible details**: Supply `Details` to add a bottom summary
  section. When `DetailsExpanded` is non-nil, a native `RoleDisclosure` trigger
  toggles `*DetailsExpanded` and `Escape` scoped strictly inside the details
  section folds only the drawer and returns focus to the trigger—never
  interfering with `Escape` clearing chart inspection above. Leave
  `DetailsExpanded` nil to render `Details` always open without a trigger.
- **Unclipped floating readouts**: `ChartCard` keeps its root frame unclipped
  while applying the active appearance's panel surface and OLED corner brackets
  so floating chart readouts over compact plot heights are never clipped at the
  card edge.

[Implementation](../../ui/chart/card.go)

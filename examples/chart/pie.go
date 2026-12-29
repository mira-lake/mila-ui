package chartexamples

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// PieModel holds host-owned state for pie and donut chart examples.
type PieModel struct {
	Chart       chart.PieChartState
	Snapshot    *ui.Signal[chart.PieChartSnapshot]
	Selected    *ui.Signal[string]
	Initialized bool
}

// Replace atomically adopts a pie chart snapshot and updates external detail rows.
func (m *PieModel) Replace(snapshot chart.PieChartSnapshot) error {
	if err := m.Chart.Replace(snapshot); err != nil {
		return err
	}
	if m.Snapshot == nil {
		m.Snapshot = ui.NewSignalFunc(snapshot, nil)
	} else {
		m.Snapshot.Set(snapshot)
	}
	if m.Selected != nil {
		if sel := m.Selected.Peek(); sel != "" {
			found := false
			for _, item := range snapshot.Items {
				if item.ID == sel {
					found = true
					break
				}
			}
			if !found {
				m.Selected.Set("")
			}
		}
	}
	m.Initialized = true
	return nil
}

// PieChart01 demonstrates a standard pie chart.
//
//mila:example PieChart-01
func PieChart01(model *PieModel) {
	// Retain one PieChartState per chart/window and adopt snapshots outside View.
	if !model.Initialized {
		snapshot := chart.PieChartSnapshot{Items: []chart.PieChartItem{
			{ID: "model-0", Label: "Sol", Value: 42},
			{ID: "model-1", Label: "Astra", Value: 28},
			{ID: "model-2", Label: "Terra", Value: 18},
			{ID: "model-3", Label: "Luna", Value: 12},
		}}
		if err := model.Chart.Replace(snapshot); err == nil {
			model.Initialized = true
		}
	}

	// View
	chart.PieChart(&model.Chart, chart.PieChartOptions{
		Label:       prop.Str("Usage by model · Sample data"),
		Description: prop.Str("Hover to inspect a reading, or press Tab and use the arrow keys, Home, or End. Esc clears the highlight."),
		Unit:        prop.Str("kToken"),
		Height:      260,
		Donut:       false,
		ShowTotal:   false,
		CenterLabel: prop.Str("Visible total"),
		Loading:     prop.False,
		Error:       prop.Str(""),
		FormatValue: func(v float64) string { return fmt.Sprintf("%.0f", v) },
	})
}

// PieChart02 demonstrates a donut chart without a center total metric.
//
//mila:example PieChart-02
func PieChart02(model *PieModel) {
	// Retain one PieChartState per chart/window and adopt snapshots outside View.
	if !model.Initialized {
		snapshot := chart.PieChartSnapshot{Items: []chart.PieChartItem{
			{ID: "model-0", Label: "Sol", Value: 42},
			{ID: "model-1", Label: "Astra", Value: 28},
			{ID: "model-2", Label: "Terra", Value: 18},
			{ID: "model-3", Label: "Luna", Value: 12},
		}}
		if err := model.Chart.Replace(snapshot); err == nil {
			model.Initialized = true
		}
	}

	// View
	chart.PieChart(&model.Chart, chart.PieChartOptions{
		Label:       prop.Str("Usage by model · Sample data"),
		Description: prop.Str("Hover to inspect a reading, or press Tab and use the arrow keys, Home, or End. Esc clears the highlight."),
		Unit:        prop.Str("kToken"),
		Height:      260,
		Donut:       true,
		ShowTotal:   false,
		CenterLabel: prop.Str("Visible total"),
		Loading:     prop.False,
		Error:       prop.Str(""),
		FormatValue: func(v float64) string { return fmt.Sprintf("%.0f", v) },
	})
}

// PieChart03 demonstrates a donut chart displaying the visible total in the center cutout.
//
//mila:example PieChart-03
func PieChart03(model *PieModel) {
	// Retain one PieChartState per chart/window and adopt snapshots outside View.
	if !model.Initialized {
		snapshot := chart.PieChartSnapshot{Items: []chart.PieChartItem{
			{ID: "model-0", Label: "Sol", Value: 42},
			{ID: "model-1", Label: "Astra", Value: 28},
			{ID: "model-2", Label: "Terra", Value: 18},
			{ID: "model-3", Label: "Luna", Value: 12},
		}}
		if err := model.Chart.Replace(snapshot); err == nil {
			model.Initialized = true
		}
	}

	// View
	chart.PieChart(&model.Chart, chart.PieChartOptions{
		Label:       prop.Str("Usage by model · Sample data"),
		Description: prop.Str("Hover to inspect a reading, or press Tab and use the arrow keys, Home, or End. Esc clears the highlight."),
		Unit:        prop.Str("kToken"),
		Height:      260,
		Donut:       true,
		ShowTotal:   true,
		CenterLabel: prop.Str("Visible total"),
		HideReadout: false,
		Loading:     prop.False,
		Error:       prop.Str(""),
		FormatValue: func(v float64) string { return fmt.Sprintf("%.0f", v) },
	})
}

// PieChart04 demonstrates a linked donut chart filtering detail rows on slice activation.
//
//mila:example PieChart-04
func PieChart04(model *PieModel) {
	// Retain model.Chart and model.Selected (initialized with ui.NewSignal("")) on the owning window model.
	snapshot := chart.PieChartSnapshot{Items: []chart.PieChartItem{
		{ID: "model-0", Label: "Sol", Value: 42},
		{ID: "model-1", Label: "Astra", Value: 28},
		{ID: "model-2", Label: "Terra", Value: 18},
		{ID: "model-3", Label: "Luna", Value: 12},
	}}
	if !model.Initialized {
		if err := model.Chart.Replace(snapshot); err == nil {
			model.Initialized = true
		}
	}
	if model.Snapshot == nil {
		model.Snapshot = ui.NewSignalFunc(snapshot, nil)
	}

	// View
	chart.PieChart(&model.Chart, chart.PieChartOptions{
		Label:       prop.Str("Usage by model · Sample data"),
		Description: prop.Str("Hover or use the arrows to inspect without selecting. Click or press Enter to choose a category. Select it again or choose All categories to show everything."),
		Unit:        prop.Str("kToken"),
		Height:      260,
		Donut:       true,
		ShowTotal:   true,
		CenterLabel: prop.Str("Visible total"),
		Loading:     prop.False,
		Error:       prop.Str(""),
		FormatValue: func(v float64) string { return fmt.Sprintf("%.0f", v) },
		HideReadout: true,
		SelectedID:  model.Selected.Get,
		OnActivate: func(id string) {
			if model.Selected.Peek() == id {
				model.Selected.Set("")
			} else {
				model.Selected.Set(id)
			}
		},
	})
	button.Button("All categories", button.Options{}).OnClick(func() { model.Selected.Set("") })
	// Follow model.Replace updates while preserving series palette order.
	ui.Dynamic(func() {
		cur := model.Snapshot.Get()
		for slot, item := range cur.Items {
			ui.Show(func() bool { return model.Selected.Get() == "" || model.Selected.Get() == item.ID }, func() {
				dotColor := theme.Color(func(tok *theme.Tokens) style.Color {
					return tok.Chart.Series[slot%len(tok.Chart.Series)]
				})
				ui.Row().Key("detail-"+item.ID).Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8), style.Padding(6, 0)).Children(func() {
					ui.Box().Style(style.Width(8), style.Height(8), style.Radius(theme.RadiusPill), style.Background(dotColor), style.Shrink(0)).AccessHidden(true)
					ui.Show(func() bool { return model.Selected.Get() == item.ID }, func() {
						ui.Text("Filtered").Role(ui.RoleStatus)
					})
					ui.Text(item.Label).Style(style.Grow(1))
					value := fmt.Sprintf("%.0f kToken", item.Value)
					if math.IsNaN(item.Value) {
						value = "—"
					}
					ui.Text(value).Style(style.FontFeatures("tnum"))
				})
			})
		}
	})
}

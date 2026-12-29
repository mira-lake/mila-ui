package chartexamples

import (
	"fmt"
	"math"
	"slices"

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
	Initialized bool
}

// LinkedPieModel holds host-owned selection and the single publish entry for PieChart04.
type LinkedPieModel struct {
	Selected *ui.Signal[string]
	Publish  func(chart.PieChartSnapshot) error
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
func PieChart04(model *LinkedPieModel) {
	// Retain model.Selected (initialized with ui.NewSignal("")) and update data only through model.Publish.
	type pieRow struct {
		id, label string
		value     float64
		slot      int
		color     style.Color
	}
	var pie chart.PieChartState
	slots, byID := map[string]int{}, map[string]pieRow{}
	summarize := func(snap chart.PieChartSnapshot) []pieRow {
		next := make([]pieRow, len(snap.Items))
		for i, item := range snap.Items {
			slot, ok := slots[item.ID]
			if !ok {
				slot = len(slots)
				slots[item.ID] = slot
			}
			next[i] = pieRow{id: item.ID, label: item.Label, value: item.Value, slot: slot, color: item.Color}
			byID[item.ID] = next[i]
		}
		return next
	}
	snapshot := chart.PieChartSnapshot{Items: []chart.PieChartItem{
		{ID: "model-0", Label: "Sol", Value: 42},
		{ID: "model-1", Label: "Astra", Value: 28},
		{ID: "model-2", Label: "Terra", Value: 18},
		{ID: "model-3", Label: "Luna", Value: 12},
	}}
	_ = pie.Replace(snapshot)
	rows := ui.NewSignalFunc(summarize(snapshot), nil)
	model.Publish = func(snap chart.PieChartSnapshot) error {
		if err := pie.Replace(snap); err != nil {
			return err
		}
		next := summarize(snap)
		if sel := model.Selected.Peek(); sel != "" && !slices.ContainsFunc(next, func(r pieRow) bool { return r.id == sel }) {
			model.Selected.Set("")
		}
		rows.Set(next)
		return nil
	}

	chart.PieChart(&pie, chart.PieChartOptions{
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
	// Keep first-seen palette slots and explicit item colors matched with the slices.
	ids := ui.NewMemoFunc(func() []string {
		cur := rows.Get()
		out := make([]string, len(cur))
		for i, r := range cur {
			out[i] = r.id
		}
		return out
	}, slices.Equal)
	ui.For(ids.Get, func(id string) string { return id }, func(id string) {
		ui.Show(func() bool { return model.Selected.Get() == "" || model.Selected.Get() == id }, func() {
			dotColor := theme.Color(func(tok *theme.Tokens) style.Color {
				rows.Get()
				r := byID[id]
				if r.color != (style.Color{}) {
					return r.color
				}
				return tok.Chart.Series[r.slot%len(tok.Chart.Series)]
			})
			ui.Row().Key("detail-"+id).Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8), style.Padding(6, 0)).Children(func() {
				ui.Box().Style(style.Width(8), style.Height(8), style.Radius(theme.RadiusPill), style.Background(dotColor), style.Shrink(0)).AccessHidden(true)
				ui.Show(func() bool { return model.Selected.Get() == id }, func() {
					ui.Text("Filtered").Role(ui.RoleStatus)
				})
				ui.Text(func() string { rows.Get(); return byID[id].label }).Style(style.Grow(1))
				ui.Text(func() string {
					rows.Get()
					v := byID[id].value
					if math.IsNaN(v) {
						return "—"
					}
					return fmt.Sprintf("%.0f kToken", v)
				}).Style(style.FontFeatures("tnum"))
			})
		})
	})
}

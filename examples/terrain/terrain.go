// Package terrainexamples contains canonical, compilable Mila UI activity terrain usage examples.
package terrainexamples

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/terrain"
)

// Model holds host-owned state for activity terrain examples.
type Model struct {
	Chart       terrain.ActivityTerrainState
	Unit        *ui.Signal[string]
	Loading     prop.Bool
	Error       prop.Text
	Initialized bool
}

// PublishMetric adopts a metric's hourly snapshot and updates Unit atomically on success.
func (m *Model) PublishMetric(unit string, days [7]string, hours []terrain.TerrainHour) error {
	if err := m.Chart.Replace(days, hours); err != nil {
		return err
	}
	m.Initialized = true
	if m.Unit != nil {
		m.Unit.Set(unit)
	}
	return nil
}

// ActivityTerrain01 demonstrates a weekly 3D activity terrain with host metric controls.
//
//mila:example ActivityTerrain-01
func ActivityTerrain01(
	model *Model,
	hours []terrain.TerrainHour,
	formatQuantity func(float64) string,
	drawMetricChoices func(),
	openHour func(string),
) {
	// Retain model.Chart and model.Unit (initialized with ui.NewSignal("Sessions")) on the window model.
	// Adopt each metric snapshot with model.Chart.Replace before updating model.Unit so values match the unit.
	days := [7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	if err := model.Chart.Replace(days, hours); err == nil {
		model.Initialized = true
	}

	// In the view; the host owns timezone aggregation and real data reads.
	terrain.ActivityTerrain(&model.Chart, terrain.ActivityTerrainOptions{
		Unit:            model.Unit.Get,
		ShowSummary:     true,
		FormatValue:     formatQuantity,
		LeadingControls: drawMetricChoices, // Call model.PublishMetric when switching metrics.
		OnSelect:        func(hour terrain.TerrainHour) { openHour(hour.ID) },
	}).Label("Weekly activity terrain")
}

// ActivityTerrain02 demonstrates a weekly 3D token volume terrain with summary statistics.
//
//mila:example ActivityTerrain-02
func ActivityTerrain02(
	model *Model,
	hours []terrain.TerrainHour,
	formatQuantity func(float64) string,
	openHour func(string),
) {
	// Retain model.Chart on the window model and adopt host snapshots outside rendering.
	// Each known hour supplies its original ID, Day (0-6), Hour (0-23), and Value.
	if !model.Initialized {
		days := [7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
		if err := model.Chart.Replace(days, hours); err == nil {
			model.Initialized = true
		}
	}

	// In the view; the host owns timezone aggregation and real data reads.
	terrain.ActivityTerrain(&model.Chart, terrain.ActivityTerrainOptions{
		Unit:        prop.Str("tokens"),
		ShowSummary: true,
		FormatValue: formatQuantity,
		OnSelect:    func(hour terrain.TerrainHour) { openHour(hour.ID) },
	}).Label("Weekly activity terrain")
}

// ActivityTerrain03 demonstrates a top-down activity terrain projection without the summary bar.
//
//mila:example ActivityTerrain-03
func ActivityTerrain03(
	model *Model,
	hours []terrain.TerrainHour,
	formatQuantity func(float64) string,
	openHour func(string),
) {
	// Retain model.Chart on the window model and adopt host snapshots outside rendering.
	// Call SetTopView(true) once when initializing top-down projection.
	if !model.Initialized {
		days := [7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
		if err := model.Chart.Replace(days, hours); err == nil {
			model.Chart.SetTopView(true)
			model.Initialized = true
		}
	}

	// In the view; the host owns timezone aggregation and real data reads.
	terrain.ActivityTerrain(&model.Chart, terrain.ActivityTerrainOptions{
		Unit:        prop.Str("Sessions"),
		ShowSummary: false,
		FormatValue: formatQuantity,
		OnSelect:    func(hour terrain.TerrainHour) { openHour(hour.ID) },
	}).Label("Weekly activity terrain")
}

// ActivityTerrain04 demonstrates loading and error status bindings on an activity terrain.
//
//mila:example ActivityTerrain-04
func ActivityTerrain04(
	model *Model,
	hours []terrain.TerrainHour,
	formatQuantity func(float64) string,
	openHour func(string),
) {
	// Retain model.Chart on the window model and adopt host snapshots outside rendering.
	// Omitted coordinates remain unknown; explicit zero means no activity.
	if !model.Initialized {
		days := [7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
		if err := model.Chart.Replace(days, hours); err == nil {
			model.Initialized = true
		}
	}

	// In the view; bind model.Loading (prop.Bool) and model.Error (prop.Text) to host refresh status.
	terrain.ActivityTerrain(&model.Chart, terrain.ActivityTerrainOptions{
		Unit:        prop.Str("Sessions"),
		ShowSummary: true,
		FormatValue: formatQuantity,
		Loading:     model.Loading,
		Error:       model.Error,
		OnSelect:    func(hour terrain.TerrainHour) { openHour(hour.ID) },
	}).Label("Weekly activity terrain")
}

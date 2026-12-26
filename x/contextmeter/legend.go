package contextmeter

import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/metertrack"
)

func contextLegendRows(source []metercore.ContextUsageRow, colors []s.Color, categoriesOnly bool) metertrack.LegendRows {
	rows := metertrack.NewLegendRows(len(source))
	for i, r := range source {
		if categoriesOnly && (r.Key.Kind == metercore.ItemFree || r.Key.Kind == metercore.ItemReserve) {
			continue
		}
		rows.Add(metertrack.LegendEntry{Key: r.Key, Index: r.TrackIndex, Label: r.Label, Value: r.Value, Percent: r.Percent}, colors, i)
	}
	return rows
}

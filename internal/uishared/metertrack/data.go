package metertrack

import (
	"math"
	"slices"

	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
)

func SameFloat64(a, b float64) bool { return a == b || (math.IsNaN(a) && math.IsNaN(b)) }

func SameTrackItem(a, b metercore.TrackItem) bool {
	return a.Key == b.Key && a.Label == b.Label && SameFloat64(a.Value, b.Value) &&
		a.AmountLabel == b.AmountLabel && a.ColorSlot == b.ColorSlot && a.SourceIndex == b.SourceIndex
}

func SameData(a, b *Data) bool {
	return SameFloat64(a.Denominator, b.Denominator) && SameFloat64(a.Used, b.Used) && SameFloat64(a.Limit, b.Limit) &&
		a.Label == b.Label && a.Unit == b.Unit && a.Keyboard == b.Keyboard && a.Saturate == b.Saturate &&
		slices.EqualFunc(a.Items, b.Items, SameTrackItem) && slices.Equal(a.Colors, b.Colors)
}

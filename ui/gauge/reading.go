package gauge

import (
	"cmp"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type gaugeRange struct {
	lo, hi float64
	valid  bool
}

type reading struct {
	gaugeRange
	value, target    float64
	known            bool
	text, band, unit string
	tone, baseTone   Tone
}

// Only the highest start at or below the minimum can be active there.
// Stable sorting keeps the last supplied band at each equal start.
func reachableBands(raw []GaugeThreshold, bounds gaugeRange) []GaugeThreshold {
	bands := make([]GaugeThreshold, 0, len(raw))
	for _, b := range raw {
		if uimath.IsFinite(b.From) && b.From <= bounds.hi {
			bands = append(bands, b)
		}
	}
	slices.SortStableFunc(bands, func(a, b GaugeThreshold) int { return cmp.Compare(a.From, b.From) })
	out := bands[:0]
	for i, b := range bands {
		if i+1 < len(bands) && bands[i+1].From <= max(bounds.lo, b.From) {
			continue
		}
		out = append(out, b)
	}
	clear(bands[len(out):])
	return out
}

func hasCaption(bands []GaugeThreshold) bool {
	for _, b := range bands {
		if b.Label != "" {
			return true
		}
	}
	return false
}

func observeReading(readValue func() float64, o Options) (*ui.Memo[gaugeRange], *ui.Memo[[]GaugeThreshold], *ui.Memo[string], *ui.Memo[reading]) {
	bounds := ui.NewMemo(func() gaugeRange {
		lo, hi, valid := resolveBounds(readFloatOrZero(o.Min), readFloatOrZero(o.Max), prop.ReadBool(o.Unknown))
		return gaugeRange{lo, hi, valid}
	})
	bands := ui.NewMemoFunc(func() []GaugeThreshold {
		if o.Thresholds == nil {
			return nil
		}
		return reachableBands(o.Thresholds(), bounds.Get())
	}, slices.Equal[[]GaugeThreshold])
	unit := ui.NewMemo(func() string { return prop.ReadText(o.Unit) })
	base := ui.NewMemo(func() Tone { return readToneOrDefault(o.Tone) })
	fact := ui.NewMemo(func() reading {
		r := reading{gaugeRange: bounds.Get(), unit: unit.Get(), baseTone: base.Get(), text: "—"}
		raw := readValue()
		if !r.valid || !uimath.IsFinite(raw) {
			return r
		}
		r.known = true
		r.value = min(max(raw, r.lo), r.hi)
		r.target = (r.value - r.lo) / (r.hi - r.lo)
		r.text = gaugeText(r.value, r.target, r.unit, o.Decimals)
		r.tone, r.band = gaugeBand(r.baseTone, bands.Get(), func(start float64) bool { return start <= r.value })
		return r
	})
	return bounds, bands, unit, fact
}

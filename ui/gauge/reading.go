package gauge

import (
	"cmp"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/gaugecore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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

func resolveBounds(rawMin, rawMax float64, unknown bool) (lo, hi float64, known bool) {
	lo, hi = rawMin, rawMax
	if lo == 0 && hi == 0 {
		hi = 100
	}
	known = !unknown && uimath.IsFinite(lo) && uimath.IsFinite(hi) && hi > lo && uimath.IsFinite(hi-lo)
	if !known {
		return 0, 100, false
	}
	return lo, hi, true
}

func readToneOrDefault(fn func() Tone) Tone {
	if fn == nil {
		return Accent
	}
	return fn()
}

// Only the highest start at or below the minimum can be active there.
// Stable sorting keeps the last supplied band at each equal start.
func reachableBands(read func() []GaugeThreshold, bounds gaugeRange) []GaugeThreshold {
	if read == nil || !bounds.valid {
		return nil
	}
	raw := read()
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

// gaugeBand searches the finite ascending starts returned by reachableBands.
func gaugeBand(defaultTone Tone, thresholds []GaugeThreshold, reached func(float64) bool) (Tone, string) {
	for i := len(thresholds) - 1; i >= 0; i-- {
		b := thresholds[i]
		if reached(b.From) {
			return b.Tone, b.Label
		}
	}
	return defaultTone, ""
}

func hasCaption(bands []GaugeThreshold) bool {
	for _, b := range bands {
		if b.Label != "" {
			return true
		}
	}
	return false
}

func gaugeText(value, fraction float64, unit string, decimals int) string {
	return gaugecore.FormatReading(value, fraction, unit, decimals, "")
}

type readingSource struct {
	bounds func() gaugeRange
	bands  func() []GaugeThreshold
	unit   func() string
	fact   func() reading
}

func observeReading(readValue func() float64, o Options) readingSource {
	var bounds gaugeRange
	boundsVersion := readers.VersionMemo(func() bool {
		lo, hi, valid := resolveBounds(prop.ReadFloat64(o.Min), prop.ReadFloat64(o.Max), prop.ReadBool(o.Unknown))
		next := gaugeRange{lo, hi, valid}
		changed := next != bounds
		bounds = next
		return changed
	})
	readBounds := func() gaugeRange { boundsVersion.Get(); return bounds }

	var bands []GaugeThreshold
	bandsVersion := readers.VersionMemo(func() bool {
		next := reachableBands(o.Thresholds, readBounds())
		if slices.Equal(next, bands) {
			return false
		}
		bands = next
		return true
	})
	readBands := func() []GaugeThreshold { bandsVersion.Get(); return bands }

	unit := ui.NewMemo(func() string { return prop.ReadText(o.Unit) })
	base := ui.NewMemo(func() int { return int(readToneOrDefault(o.Tone)) })
	var fact reading
	factVersion := readers.VersionMemo(func() bool {
		next := reading{gaugeRange: readBounds(), unit: unit.Get(), baseTone: Tone(base.Get()), text: "—"}
		if raw := readValue(); next.valid && uimath.IsFinite(raw) {
			next.known = true
			next.value = min(max(raw, next.lo), next.hi)
			next.target = (next.value - next.lo) / (next.hi - next.lo)
			next.text = gaugeText(next.value, next.target, next.unit, o.Decimals)
			next.tone, next.band = gaugeBand(next.baseTone, readBands(), func(start float64) bool { return start <= next.value })
		}
		changed := next != fact
		fact = next
		return changed
	})
	return readingSource{
		bounds: readBounds, bands: readBands, unit: unit.Get,
		fact: func() reading { factVersion.Get(); return fact },
	}
}

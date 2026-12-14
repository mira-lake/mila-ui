package gallery

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	uichart "github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var sparklineIDs = []string{"sparkline-metric", "sparkline-inline", "sparkline-bar"}

func sparklineIndex(id string) int          { return slices.Index(sparklineIDs, id) }
func sparklineCopy(lang, key string) string { return galleryText(lang, "sparkline"+key) }

type sparklineFixtureKey struct {
	Index, RangeIdx, Step, DataState int
	Missing                          bool
}

type sparklineCodeKey struct {
	Language                                             string
	Index, RangeIdx, Step, DataState                     int
	Area, IncludeZero, Missing, StaticRows, Reduced, Dis bool
}

type sparklineReceipt struct {
	MetricKey string
	PointID   string
	Label     string
	Unit      string
	Value     float64
	Signed    bool
}

type sparklineDemo struct {
	Primary   uichart.SparklineState
	Secondary uichart.SparklineState
	Tertiary  uichart.SparklineState
	Rows      [5]uichart.SparklineState

	RangeIdx, Step, DataState                                 *ui.Signal[int]
	Area, IncludeZero, Missing, StaticRows, Reduced, Disabled *ui.Signal[bool]
	Inspected, Activated                                      *ui.Signal[*sparklineReceipt]
	samples                                                   [3]uichart.SparklineSnapshot
	changes                                                   *ui.Signal[*[3]string]
	initialized                                               bool
	fixtureKey                                                sparklineFixtureKey
	code                                                      exampleCodeCache
}

type sparklineFamily struct {
	Forms, Modules, Previews [3]sparklineDemo
}

func newSparklineFamily() sparklineFamily {
	var f sparklineFamily
	for i := range 3 {
		f.Forms[i].init()
		f.Modules[i].init()
		f.Previews[i].init()
	}
	return f
}

func (d *sparklineDemo) init() {
	if d.RangeIdx == nil {
		d.RangeIdx, d.Step, d.DataState = ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0)
		d.Area, d.StaticRows = ui.NewSignal(true), ui.NewSignal(true)
		d.IncludeZero, d.Missing = ui.NewSignal(false), ui.NewSignal(false)
		d.Reduced, d.Disabled = ui.NewSignal(false), ui.NewSignal(false)
		d.Inspected, d.Activated = ui.NewSignalFunc(&sparklineReceipt{}, func(a, b *sparklineReceipt) bool { return *a == *b }), ui.NewSignalFunc(&sparklineReceipt{}, func(a, b *sparklineReceipt) bool { return *a == *b })
		d.changes = ui.NewSignalFunc(&[3]string{}, func(a, b *[3]string) bool { return *a == *b })
	}
}

func sparklineSeriesPoints(values []float64, prefix string, seqStart int, labels []string) uichart.SparklineSnapshot {
	pts := make([]uichart.SparklinePoint, len(values))
	for i, v := range values {
		lbl := fmt.Sprintf("T-%02d", len(values)-1-i)
		if i < len(labels) {
			lbl = labels[i]
		}
		pts[i] = uichart.SparklinePoint{
			ID:    fmt.Sprintf("%s-s%d", prefix, seqStart+i),
			Label: lbl,
			Value: v,
		}
	}
	return uichart.SparklineSnapshot{Points: pts}
}

func makeSparklineReceipt(metricKey, id, unit string, signed bool, points []uichart.SparklinePoint) (sparklineReceipt, bool) {
	if id == "" {
		return sparklineReceipt{}, false
	}
	for _, p := range points {
		if p.ID == id {
			return sparklineReceipt{
				MetricKey: metricKey,
				PointID:   p.ID,
				Label:     p.Label,
				Unit:      unit,
				Value:     p.Value,
				Signed:    signed,
			}, true
		}
	}
	return sparklineReceipt{}, false
}

func formatSparklineReceipt(lang string, r sparklineReceipt) string {
	if r.MetricKey == "" {
		return ""
	}
	metric := sparklineCopy(lang, r.MetricKey)
	var val string
	if math.IsNaN(r.Value) {
		val = sparklineCopy(lang, "MissingValue")
	} else {
		v := fmt.Sprintf("%.0f", r.Value)
		if r.Signed && r.Value > 0 {
			v = fmt.Sprintf("+%.0f", r.Value)
		}
		if r.Unit == "%" || strings.HasPrefix(r.Unit, "/") {
			val = v + r.Unit
		} else if r.Unit != "" {
			val = v + " " + r.Unit
		} else {
			val = v
		}
	}
	if r.Label != "" {
		return fmt.Sprintf("%s · %s · %s", metric, r.Label, val)
	}
	return fmt.Sprintf("%s · %s", metric, val)
}

func sparklinePrimaryFixture(rangeIdx, step, dataState int, missing bool) (uichart.SparklineSnapshot, string) {
	switch dataState {
	case 1:
		return uichart.SparklineSnapshot{
			Points: []uichart.SparklinePoint{{ID: "only-0", Label: "14:00", Value: 58}},
		}, "0%"
	case 2:
		pts := make([]uichart.SparklinePoint, 12)
		for i := range pts {
			pts[i] = uichart.SparklinePoint{ID: fmt.Sprintf("const-%d", i), Label: fmt.Sprintf("14:%02d", i*5), Value: 52}
		}
		return uichart.SparklineSnapshot{Points: pts}, "0.0%"
	case 3:
		return uichart.SparklineSnapshot{}, ""
	}

	var base []float64
	var labels []string
	change := "+11.4%"
	switch rangeIdx {
	case 1:
		base = []float64{41, 44, 39, 46, 49, 47, 52, 55, 51, 56, 54, 59, 62, 58, 61, 64}
		for i := range base {
			labels = append(labels, fmt.Sprintf("%02d:00", (i+8)%24))
		}
		change = "+18.2%"
	case 2:
		base = []float64{38, 42, 45, 43, 48, 51, 49, 53, 50, 55, 58, 57, 60, 63}
		for i := range base {
			labels = append(labels, fmt.Sprintf("D-%d", len(base)-1-i))
		}
		change = "+24.6%"
	default:
		base = []float64{46, 48, 45, 51, 53, 49, 54, 52, 56, 55, 59, 57, 61, 58}
		for i := range base {
			labels = append(labels, fmt.Sprintf("14:%02d", i*4))
		}
	}

	n := len(base)
	pts := make([]uichart.SparklinePoint, n)
	for i := range n {
		seq := i + step
		v := base[seq%n]
		if seq >= n {
			v = math.Round((v+3.2*math.Sin(float64(seq)*0.8))*10) / 10
		}
		if missing && (i == 5 || i == 6) {
			v = math.NaN()
		}
		lbl := labels[i]
		if step > 0 && rangeIdx == 0 {
			minute := (i*4 + step*4) % 60
			hour := 14 + (i*4+step*4)/60
			lbl = fmt.Sprintf("%02d:%02d", hour%24, minute)
		}
		pts[i] = uichart.SparklinePoint{
			ID:    fmt.Sprintf("r%d-s%d", rangeIdx, seq),
			Label: lbl,
			Value: v,
		}
	}
	return uichart.SparklineSnapshot{Points: pts}, change
}

func sparklineMetricFixtures(rangeIdx, step, dataState int, missing bool) (primary, secondary, tertiary uichart.SparklineSnapshot, pChange, sChange, tChange string) {
	primary, pChange = sparklinePrimaryFixture(rangeIdx, step, dataState, missing)
	switch dataState {
	case 1:
		secondary = uichart.SparklineSnapshot{Points: []uichart.SparklinePoint{{ID: "lat-only", Label: "14:00", Value: 312}}}
		tertiary = uichart.SparklineSnapshot{Points: []uichart.SparklinePoint{{ID: "cache-only", Label: "14:00", Value: 88}}}
		return primary, secondary, tertiary, pChange, "0%", "0%"
	case 2:
		latConst := make([]uichart.SparklinePoint, 12)
		cacheConst := make([]uichart.SparklinePoint, 12)
		for i := range 12 {
			lbl := fmt.Sprintf("14:%02d", i*5)
			latConst[i] = uichart.SparklinePoint{ID: fmt.Sprintf("lat-const-%d", i), Label: lbl, Value: 320}
			cacheConst[i] = uichart.SparklinePoint{ID: fmt.Sprintf("cache-const-%d", i), Label: lbl, Value: 84}
		}
		return primary, uichart.SparklineSnapshot{Points: latConst}, uichart.SparklineSnapshot{Points: cacheConst}, pChange, "0.0%", "0.0%"
	case 3:
		return uichart.SparklineSnapshot{}, uichart.SparklineSnapshot{}, uichart.SparklineSnapshot{}, "", "", ""
	}

	latBase := []float64{385, 372, 360, 390, 348, 340, 352, 334, 326, 318, 329, 312}
	cacheBase := []float64{72, 72, 76, 76, 80, 80, 78, 84, 84, 86, 86, 88}
	n := len(latBase)
	latVals := make([]float64, n)
	cacheVals := make([]float64, n)
	latLabels := make([]string, n)
	for i := range n {
		seq := i + step
		lv := latBase[seq%n]
		cv := cacheBase[seq%n]
		if seq >= n {
			lv = max(220.0, math.Round(lv-float64((seq%5)*4)))
			cv = min(98.0, cv+float64((seq%3)*2))
		}
		if missing && i == 4 {
			lv = math.NaN()
			cv = math.NaN()
		}
		latVals[i] = lv
		cacheVals[i] = cv
		latLabels[i] = fmt.Sprintf("14:%02d", (seq*5)%60)
	}
	secondary = sparklineSeriesPoints(latVals, "lat", step, latLabels)
	tertiary = sparklineSeriesPoints(cacheVals, "cache", step, latLabels)
	return primary, secondary, tertiary, pChange, "-14%", "+6%"
}

func sparklineBarFixtures(step, dataState int, missing bool) (dailySnap, deltaSnap uichart.SparklineSnapshot, dChange, lChange string) {
	switch dataState {
	case 1:
		return uichart.SparklineSnapshot{Points: []uichart.SparklinePoint{{ID: "b0", Label: "11/14", Value: 148}}},
			uichart.SparklineSnapshot{Points: []uichart.SparklinePoint{{ID: "d0", Label: "11/14", Value: -21}}},
			"0%", "vs 320 ms"
	case 3:
		return uichart.SparklineSnapshot{}, uichart.SparklineSnapshot{}, "", ""
	}
	dailyBase := []float64{112, 138, 126, 164, 152, 88, 0, 134, 149, 172, 161, 142, 96, 148}
	deltaBase := []float64{-18, -12, 8, 24, -6, -22, 0, 34, 19, -15, -28, 14, -9, -21}
	n := len(dailyBase)
	daily := make([]float64, n)
	deltas := make([]float64, n)
	labels := make([]string, n)
	for i := range n {
		seq := i + step
		dv := dailyBase[seq%n]
		lv := deltaBase[seq%n]
		if seq >= n && dv > 0 {
			dv += float64(((seq * 7) % 19) - 8)
		}
		if missing && i == 9 {
			dv = math.NaN()
			lv = math.NaN()
		}
		daily[i] = dv
		deltas[i] = lv
		labels[i] = fmt.Sprintf("11/%02d", (seq%28)+1)
	}
	return sparklineSeriesPoints(daily, "day", step, labels),
		sparklineSeriesPoints(deltas, "delta", step, labels),
		"+8.5%", "vs 320 ms"
}

func sparklineRowFixtures(step int) (out [5]uichart.SparklineSnapshot) {
	r0Base := []float64{48, 51, 49, 54, 57, 55, 60, 62, 59, 64}
	r1Base := []float64{360, 345, 352, 330, 318, 325, 309, 298, 304, 292}
	r2 := []float64{18, 19, 17, math.NaN(), math.NaN(), 21, 19, 18, 16, 17}
	r3 := []float64{88, 88, 88, 88, 88, 88, 88, 88, 88, 88}
	r4 := []float64{0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	n := len(r0Base)
	r0 := make([]float64, n)
	r1 := make([]float64, n)
	for i := range n {
		seq := i + step
		r0[i] = r0Base[seq%n]
		r1[i] = r1Base[seq%n]
		if seq >= n {
			r0[i] += float64(seq % 5)
			r1[i] -= float64(seq % 7)
		}
	}
	rows := [][]float64{r0, r1, r2, r3, r4}
	for rIdx, vals := range rows {
		labels := make([]string, len(vals))
		seqStart := step
		if rIdx >= 2 {
			seqStart = 0
		}
		for i := range vals {
			minute := ((seqStart + i) * 5) % 60
			hour := 14 + ((seqStart+i)*5)/60
			labels[i] = fmt.Sprintf("%02d:%02d", hour%24, minute)
		}
		out[rIdx] = sparklineSeriesPoints(vals, fmt.Sprintf("row%d", rIdx), seqStart, labels)
	}
	return out
}

func (d *sparklineDemo) bindSamples(index int) {
	d.init()
	readers.WatchSnapshot(func() sparklineFixtureKey {
		return sparklineFixtureKey{index, d.RangeIdx.Get(), d.Step.Get(), d.DataState.Get(), d.Missing.Get()}
	}, func(key, _ sparklineFixtureKey) {
		if d.initialized && key == d.fixtureKey {
			return
		}
		d.fixtureKey, d.initialized = key, true
		d.Activated.Set(&sparklineReceipt{})
		replace := func(state *uichart.SparklineState, snap uichart.SparklineSnapshot) {
			if err := state.Replace(snap); err != nil {
				panic(err)
			}
		}
		if index == 1 {
			for i, snap := range sparklineRowFixtures(key.Step) {
				replace(&d.Rows[i], snap)
			}
			return
		}
		var change [3]string
		if index == 0 {
			d.samples[0], d.samples[1], d.samples[2], change[0], change[1], change[2] = sparklineMetricFixtures(key.RangeIdx, key.Step, key.DataState, key.Missing)
			replace(&d.Tertiary, d.samples[2])
		} else {
			d.samples[0], d.samples[1], change[0], change[1] = sparklineBarFixtures(key.Step, key.DataState, key.Missing)
		}
		replace(&d.Primary, d.samples[0])
		replace(&d.Secondary, d.samples[1])
		d.changes.Set(new(change))
		r := *d.Inspected.Peek()
		if r.PointID != "" {
			for _, snap := range d.samples {
				if next, ok := makeSparklineReceipt(r.MetricKey, r.PointID, r.Unit, r.Signed, snap.Points); ok {
					d.Inspected.Set(new(next))
					return
				}
			}
			d.Inspected.Set(&sparklineReceipt{})
		}
	})
}

func (d *sparklineDemo) record(dest *ui.Signal[*sparklineReceipt], metricKey, unit string, signed bool, series int) func(string) {
	return func(id string) {
		if id == "" && dest.Peek().MetricKey != metricKey {
			return
		}
		receipt, _ := makeSparklineReceipt(metricKey, id, unit, signed, d.samples[series].Points)
		dest.Set(new(receipt))
	}
}

func sparklineTone(t uichart.SparklineTone) func() uichart.SparklineTone {
	return func() uichart.SparklineTone { return t }
}

// Sparkline's header, plot kind and input topology are construction options.
// Only their changes replace the plot. New observations update it in place.
func (d *sparklineDemo) plot(series int, state *uichart.SparklineState, o uichart.SparklineOptions) {
	galleryWithReduced(d.Reduced, func() {
		ui.DynamicOn(func() uint8 {
			var bits uint8
			if o.Kind != uichart.SparklineBar {
				if d.Area.Get() {
					bits |= 1
				}
				if o.IncludeZero || o.Range == nil && d.IncludeZero.Get() {
					bits |= 2
				}
			}
			if o.Inline && d.StaticRows.Get() {
				bits |= 4
			}
			return bits
		}, func(bits uint8) {
			opts := o
			if !o.Inline {
				opts.Change = func() string { return (*d.changes.Get())[series] }
			}
			opts.Area = bits&1 != 0
			opts.IncludeZero = bits&2 != 0
			opts.Static = bits&4 != 0
			uichart.Sparkline(state, opts).Disabled(d.Disabled.Get)
		})
	}, style.Width(style.Fill), style.MinWidth(0))
}

func renderSparklinePreview(index int, d *sparklineDemo) {
	c := ui.Current()
	d.bindSamples(index)
	lang := c.Locale()

	switch index {
	case 0:
		ui.Column().Style(style.Width(style.Fill), style.MaxWidth(256), style.Padding(4, 2)).Children(func() {
			galleryWithReduced(prop.True, func() {
				uichart.Sparkline(&d.Primary, uichart.SparklineOptions{
					Label:       prop.Str(sparklineCopy(lang, "MetricSpeed")),
					Change:      prop.Str((*d.changes.Peek())[0]),
					Unit:        prop.Str("tok/s"),
					Height:      42,
					Area:        true,
					Tone:        sparklineTone(uichart.SparklineSuccess),
					Static:      true,
					FormatValue: func(v float64) string { return fmt.Sprintf("%.0f", v) },
				})
			}, style.Width(style.Fill), style.MinWidth(0))
		})

	case 1:
		units := []string{"tok/s", "ms", "ms"}
		tones := []uichart.SparklineTone{uichart.SparklineSuccess, uichart.SparklineWarning, uichart.SparklineAccent}
		ui.Column().Style(style.Width(style.Fill), style.MaxWidth(268), style.Padding(2, 0), style.Gap(8)).Children(func() {
			for i := range 3 {
				row := ui.Row().Style(style.Width(style.Fill), style.Justify(style.SpaceBetween), style.Align(style.Center), style.Gap(8))
				if i < 2 {
					row.Style(style.Padding(0, 0, 6), style.BorderWidth(0, 0, 1, 0), style.BorderColor(style.Palette.Border.Alpha(0.28)))
				}
				row.Children(func() {
					ui.Text(sparklineCopy(lang, fmt.Sprintf("Row%d", i))).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.MinWidth(0), style.Grow(1))
					galleryWithReduced(prop.True, func() {
						uichart.Sparkline(&d.Rows[i], uichart.SparklineOptions{
							Inline:       true,
							Static:       true,
							ShowValue:    true,
							Area:         true,
							Width:        68,
							Height:       20,
							ReadoutWidth: 54,
							Tone:         sparklineTone(tones[i]),
							Unit:         prop.Str(units[i]),
							FormatValue:  func(v float64) string { return fmt.Sprintf("%.0f", v) },
						})
					})
				})
			}
		})

	case 2:
		ui.Column().Style(style.Width(style.Fill), style.MaxWidth(256), style.Padding(4, 2)).Children(func() {
			galleryWithReduced(prop.True, func() {
				uichart.Sparkline(&d.Primary, uichart.SparklineOptions{
					Label:       prop.Str(sparklineCopy(lang, "BarDaily")),
					Change:      prop.Str((*d.changes.Peek())[0]),
					Unit:        prop.Str("k"),
					Height:      42,
					Kind:        uichart.SparklineBar,
					Tone:        sparklineTone(uichart.SparklineAccent),
					Static:      true,
					FormatValue: func(v float64) string { return fmt.Sprintf("%.0f", v) },
				})
			}, style.Width(style.Fill), style.MinWidth(0))
		})
	}
}

func renderSparkline(index int, d *sparklineDemo, contentWidth float32) {
	c := ui.Current()
	d.bindSamples(index)
	ui.Watch(d.Disabled.Get, func(off, _ bool) {
		if off {
			d.Inspected.Set(&sparklineReceipt{})
		}
	})
	lang := c.Locale()

	help := sparklineCopy(lang, "InspectHelp")
	narrow := contentWidth > 0 && contentWidth < 540
	intFmt := func(v float64) string { return fmt.Sprintf("%.0f", v) }

	switch index {
	case 0:
		ui.Column().Style(style.Width(style.Fill), style.MaxWidth(880), style.MinWidth(0), style.Gap(18)).Children(func() {
			ui.Row().Style(style.Wrap(true), style.Gap(6), style.Align(style.Center)).Children(func() {
				for rIdx, rKey := range []string{"Range1H", "Range24H", "Range7D"} {
					chartChoice(sparklineCopy(lang, rKey), d.RangeIdx, rIdx, button.Neutral)
				}
			})
			speedLabel := sparklineCopy(lang, "MetricSpeed")
			latLabel := sparklineCopy(lang, "MetricLatency")
			cacheLabel := sparklineCopy(lang, "MetricCache")
			buildSpeed := func() {
				d.plot(0, &d.Primary, uichart.SparklineOptions{
					Label:       prop.Str(speedLabel),
					Description: prop.Str(help),
					Unit:        prop.Str("tok/s"),
					Height:      54,
					Tone:        sparklineTone(uichart.SparklineSuccess),
					FormatValue: intFmt,
					OnInspect:   d.record(d.Inspected, "MetricSpeed", "tok/s", false, 0),
					OnActivate:  d.record(d.Activated, "MetricSpeed", "tok/s", false, 0),
				})
			}
			buildLatency := func() {
				d.plot(1, &d.Secondary, uichart.SparklineOptions{
					Label:       prop.Str(latLabel),
					Description: prop.Str(help),
					Unit:        prop.Str("ms"),
					Height:      54,
					Tone:        sparklineTone(uichart.SparklineWarning),
					FormatValue: intFmt,
					OnInspect:   d.record(d.Inspected, "MetricLatency", "ms", false, 1),
					OnActivate:  d.record(d.Activated, "MetricLatency", "ms", false, 1),
				})
			}
			buildCache := func() {
				d.plot(2, &d.Tertiary, uichart.SparklineOptions{
					Label:       prop.Str(cacheLabel),
					Description: prop.Str(help),
					Unit:        prop.Str("%"),
					Height:      54,
					Curve:       uichart.SparklineStep,
					Range:       func() *uichart.LineChartRange { return &uichart.LineChartRange{Min: 0, Max: 100} },
					Tone:        sparklineTone(uichart.SparklineAccent),
					FormatValue: intFmt,
					OnInspect:   d.record(d.Inspected, "MetricCache", "%", false, 2),
					OnActivate:  d.record(d.Activated, "MetricCache", "%", false, 2),
				})
			}
			if narrow {
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(16)).Children(func() {
					ui.Column().Key("card-speed").Style(style.Width(style.Fill), style.MinWidth(0), style.BorderColor(style.Palette.Border.Alpha(0.28)), style.BorderWidth(0, 0, 1, 0), style.Padding(0, 0, 16)).Children(buildSpeed)
					ui.Column().Key("card-latency").Style(style.Width(style.Fill), style.MinWidth(0), style.BorderColor(style.Palette.Border.Alpha(0.28)), style.BorderWidth(0, 0, 1, 0), style.Padding(0, 0, 16)).Children(buildLatency)
					ui.Column().Key("card-cache").Style(style.Width(style.Fill), style.MinWidth(0)).Children(buildCache)
				})
			} else {
				ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(24)).Children(func() {
					ui.Column().Key("card-speed").Style(style.MinWidth(210), style.Grow(1), style.Padding(2, 20, 2, 0), style.BorderColor(style.Palette.Border.Alpha(0.28)), style.BorderWidth(0, 1, 0, 0)).Children(buildSpeed)
					ui.Column().Key("card-latency").Style(style.MinWidth(210), style.Grow(1), style.Padding(2, 20, 2, 0), style.BorderColor(style.Palette.Border.Alpha(0.28)), style.BorderWidth(0, 1, 0, 0)).Children(buildLatency)
					ui.Column().Key("card-cache").Style(style.MinWidth(196), style.Grow(1), style.Padding(2, 0)).Children(buildCache)
				})
			}
		})

	case 1:
		units := []string{"tok/s", "ms", "ms", "%", "/min"}
		tones := []uichart.SparklineTone{
			uichart.SparklineSuccess,
			uichart.SparklineWarning,
			uichart.SparklineAccent,
			uichart.SparklineNeutral,
			uichart.SparklineSuccess,
		}
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center)).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.MaxWidth(680), style.MinWidth(0), style.Radius(10), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(0.45))).Children(func() {
				if !narrow {
					ui.Row().Style(style.Width(style.Fill), style.Padding(10, 16), style.Justify(style.SpaceBetween), style.Align(style.Center), style.BorderColor(style.Palette.Border.Alpha(0.40)), style.BorderWidth(0, 0, 1, 0)).Children(func() {
						ui.Text(sparklineCopy(lang, "TableHeaderItem")).Style(theme.TextRoleStyle(theme.TextCaption), style.FontWeight(600), style.TextColor(style.Palette.TextMuted))
						ui.Text(sparklineCopy(lang, "TableHeaderTrend")).Style(theme.TextRoleStyle(theme.TextCaption), style.FontWeight(600), style.TextColor(style.Palette.TextMuted))
					})
				}
				for i := range 5 {
					if narrow {
						avail := max(float32(220), contentWidth-76)
						sparkW := max(float32(116), avail-112)
						col := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(10, 14), style.Gap(6))
						if i < 4 {
							col.Style(style.BorderWidth(0, 0, 1, 0), style.BorderColor(style.Palette.Border.Alpha(0.30)))
						}
						col.Children(func() {
							ui.Text(sparklineCopy(lang, fmt.Sprintf("Row%d", i))).Style(theme.TextRoleStyle(theme.TextBody), style.FontWeight(500), style.SingleLine(true))
							d.plot(0, &d.Rows[i], uichart.SparklineOptions{
								Label:        prop.Str(sparklineCopy(lang, fmt.Sprintf("Row%d", i))),
								Description:  prop.Str(help),
								Inline:       true,
								ShowValue:    true,
								IncludeZero:  i == 4,
								Width:        sparkW,
								Height:       22,
								ReadoutWidth: 100,
								Tone:         sparklineTone(tones[i]),
								Unit:         prop.Str(units[i]),
								FormatValue:  intFmt,
							})
						})
					} else {
						row := ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(10, 16), style.Justify(style.SpaceBetween), style.Align(style.Center), style.Gap(14))
						if i < 4 {
							row.Style(style.BorderWidth(0, 0, 1, 0), style.BorderColor(style.Palette.Border.Alpha(0.30)))
						}
						row.Children(func() {
							ui.Column().Style(style.MinWidth(0), style.Grow(1), style.Gap(2)).Children(func() {
								ui.Text(sparklineCopy(lang, fmt.Sprintf("Row%d", i))).Style(theme.TextRoleStyle(theme.TextBody), style.FontWeight(500), style.SingleLine(true))
								ui.Text(sparklineCopy(lang, fmt.Sprintf("Row%dSub", i))).Style(style.FontSize(11.5), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
							})
							d.plot(0, &d.Rows[i], uichart.SparklineOptions{
								Label:        prop.Str(sparklineCopy(lang, fmt.Sprintf("Row%d", i))),
								Description:  prop.Str(help),
								Inline:       true,
								ShowValue:    true,
								IncludeZero:  i == 4,
								Width:        104,
								Height:       24,
								ReadoutWidth: 104,
								Tone:         sparklineTone(tones[i]),
								Unit:         prop.Str(units[i]),
								FormatValue:  intFmt,
							})
						})
					}
				}
			})
		})

	case 2:
		dailyLabel := sparklineCopy(lang, "BarDaily")
		deltaLabel := sparklineCopy(lang, "BarDelta")
		signedFmt := func(v float64) string {
			if v > 0 {
				return fmt.Sprintf("+%.0f", v)
			}
			return fmt.Sprintf("%.0f", v)
		}

		buildDaily := func() {
			d.plot(0, &d.Primary, uichart.SparklineOptions{
				Label:       prop.Str(dailyLabel),
				Description: prop.Str(help),
				Unit:        prop.Str("k tok"),
				Height:      56,
				Kind:        uichart.SparklineBar,
				Tone:        sparklineTone(uichart.SparklineAccent),
				FormatValue: intFmt,
				OnInspect:   d.record(d.Inspected, "BarDaily", "k tok", false, 0),
				OnActivate:  d.record(d.Activated, "BarDaily", "k tok", false, 0),
			})
		}
		buildDelta := func() {
			d.plot(1, &d.Secondary, uichart.SparklineOptions{
				Label:         prop.Str(deltaLabel),
				Description:   prop.Str(help),
				Unit:          prop.Str("ms"),
				Height:        56,
				Kind:          uichart.SparklineBar,
				Tone:          sparklineTone(uichart.SparklineWarning),
				NegativeColor: style.Palette.Success,
				FormatValue:   signedFmt,
				OnInspect:     d.record(d.Inspected, "BarDelta", "ms", true, 1),
				OnActivate:    d.record(d.Activated, "BarDelta", "ms", true, 1),
			})
		}

		ui.Column().Style(style.Width(style.Fill), style.MaxWidth(860), style.MinWidth(0)).Children(func() {
			if narrow {
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(16)).Children(func() {
					ui.Column().Key("bar-daily-card").Style(style.Width(style.Fill), style.MinWidth(0), style.BorderColor(style.Palette.Border.Alpha(0.28)), style.BorderWidth(0, 0, 1, 0), style.Padding(0, 0, 16)).Children(buildDaily)
					ui.Column().Key("bar-delta-card").Style(style.Width(style.Fill), style.MinWidth(0)).Children(buildDelta)
				})
			} else {
				ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(28)).Children(func() {
					ui.Column().Key("bar-daily-card").Style(style.MinWidth(250), style.Grow(1), style.Padding(2, 24, 2, 0), style.BorderColor(style.Palette.Border.Alpha(0.28)), style.BorderWidth(0, 1, 0, 0)).Children(buildDaily)
					ui.Column().Key("bar-delta-card").Style(style.MinWidth(250), style.Grow(1), style.Padding(2, 0)).Children(buildDelta)
				})
			}
		})
	}
}

func (d *sparklineDemo) source(index int, language string) string {
	d.init()
	key := sparklineCodeKey{
		Language:    language,
		Index:       index,
		RangeIdx:    d.RangeIdx.Get(),
		Step:        d.Step.Get(),
		DataState:   d.DataState.Get(),
		Area:        d.Area.Get(),
		IncludeZero: d.IncludeZero.Get(),
		Missing:     d.Missing.Get(),
		StaticRows:  d.StaticRows.Get(),
		Reduced:     d.Reduced.Get(),
		Dis:         d.Disabled.Get(),
	}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		var b strings.Builder
		b.WriteString("// Retain SparklineState on your window/row model outside View.\n")
		b.WriteString("// 0 is a true baseline observation; math.NaN() marks a missing sample.\n")
		b.WriteString("snapshot := chart.SparklineSnapshot{\n    Points: []chart.SparklinePoint{\n")

		var sample uichart.SparklineSnapshot
		var change string
		switch index {
		case 0:
			sample, change = sparklinePrimaryFixture(key.RangeIdx, key.Step, key.DataState, key.Missing)
		case 1:
			sample = sparklineRowFixtures(key.Step)[0]
		case 2:
			sample, _, change, _ = sparklineBarFixtures(key.Step, key.DataState, key.Missing)
		}
		for _, p := range sample.Points {
			if math.IsNaN(p.Value) {
				fmt.Fprintf(&b, "        {ID: %q, Label: %q, Value: math.NaN()},\n", p.ID, p.Label)
			} else {
				fmt.Fprintf(&b, "        {ID: %q, Label: %q, Value: %g},\n", p.ID, p.Label, p.Value)
			}
		}
		b.WriteString("    },\n}\n")
		b.WriteString("if err := model.Sparkline.Replace(snapshot); err != nil { return err }\n\n")
		b.WriteString("// View\n")
		var callBuf strings.Builder
		callBuf.WriteString("chart.Sparkline(&model.Sparkline, chart.SparklineOptions{\n")

		switch index {
		case 0:
			fmt.Fprintf(&callBuf, "    Label: prop.Str(%q), Change: prop.Str(%q), Unit: prop.Str(\"tok/s\"), Height: 54,\n", sparklineCopy(language, "MetricSpeed"), change)
			fmt.Fprintf(&callBuf, "    Tone: func() chart.SparklineTone { return chart.SparklineSuccess }, Area: %t, IncludeZero: %t,\n", d.Area.Get(), d.IncludeZero.Get())
			callBuf.WriteString("    FormatValue: func(v float64) string { return fmt.Sprintf(\"%.0f\", v) },\n")
		case 1:
			fmt.Fprintf(&callBuf, "    Label: prop.Str(%q), Unit: prop.Str(\"tok/s\"),\n", sparklineCopy(language, "Row0"))
			callBuf.WriteString("    Inline: true, ShowValue: true, Width: 104, Height: 24, ReadoutWidth: 104,\n")
			fmt.Fprintf(&callBuf, "    Static: %t, Area: %t, IncludeZero: %t,\n", d.StaticRows.Get(), d.Area.Get(), d.IncludeZero.Get())
			callBuf.WriteString("    FormatValue: func(v float64) string { return fmt.Sprintf(\"%.0f\", v) },\n")
		case 2:
			fmt.Fprintf(&callBuf, "    Label: prop.Str(%q), Change: prop.Str(%q), Unit: prop.Str(\"k tok\"), Height: 56,\n", sparklineCopy(language, "BarDaily"), change)
			callBuf.WriteString("    Kind: chart.SparklineBar, Tone: func() chart.SparklineTone { return chart.SparklineAccent },\n")
			callBuf.WriteString("    FormatValue: func(v float64) string { return fmt.Sprintf(\"%.0f\", v) },\n")
		}
		callBuf.WriteString("})")
		if d.Disabled.Get() {
			callBuf.WriteString(".Disabled(true)")
		}
		call := callBuf.String()
		if d.Reduced.Get() {
			call = fmt.Sprintf("theme.WithReducedMotion(ui.NewSignal(true), func() {\n    %s\n})", strings.ReplaceAll(call, "\n", "\n    "))
		}
		b.WriteString(call)
		return b.String()
	})
}

func (s *State) sparklineSections(index int) documentDetail {
	d := &s.Sparklines.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.Sparklines.Modules[index]
	}
	d.init()
	var feedback func()
	if index != 1 {
		feedback = func() {
			c := ui.Current()
			ui.Text(func() string {
				lang := c.Locale()
				if text := formatSparklineReceipt(lang, *d.Inspected.Get()); text != "" {
					return sparklineCopy(lang, "InspectingPrefix") + text
				}
				if text := formatSparklineReceipt(lang, *d.Activated.Get()); text != "" {
					return sparklineCopy(lang, "ActivatedPrefix") + text
				}
				return sparklineCopy(lang, "ReceiptIdle")
			}).Style(theme.TextRoleStyle(theme.TextCaption), style.TextColor(style.Palette.TextMuted), style.FontFeatures("tnum"))
		}
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: sparklineCopy(s.locale, "Usage"),
			Preview: func(contentWidth float32) {
				renderSparkline(index, d, contentWidth)
			},
			Settings: func() {
				c := ui.Current()
				lang := c.Locale()
				ui.Column().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
					ui.Row().Style(style.Wrap(true), style.Gap(12)).Children(func() {
						if index != 2 {
							checkbox.Checkbox(d.Area, checkbox.Options{Label: prop.Str(sparklineCopy(lang, "Area"))})
							checkbox.Checkbox(d.IncludeZero, checkbox.Options{Label: prop.Str(sparklineCopy(lang, "IncludeZero"))})
						}
						if index == 1 {
							checkbox.Checkbox(d.StaticRows, checkbox.Options{Label: prop.Str(sparklineCopy(lang, "StaticRows"))})
						} else {
							checkbox.Checkbox(d.Missing, checkbox.Options{Label: prop.Str(sparklineCopy(lang, "Missing"))})
						}
						checkbox.Checkbox(d.Reduced, checkbox.Options{Label: prop.Str(sparklineCopy(lang, "Reduced"))})
						checkbox.Checkbox(d.Disabled, checkbox.Options{Label: prop.Str(sparklineCopy(lang, "Disabled"))})
					})

					ui.Row().Style(style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
						if index != 1 {
							for st := range 4 {
								if index == 2 && st == 2 {
									continue
								}

								chartChoice(sparklineCopy(lang, fmt.Sprintf("State%d", st)), d.DataState, st, button.Neutral)
							}
						}

						button.Button(sparklineCopy(lang, "PushSample"), button.Options{
							Style: button.Style{Size: button.Small},
						}).OnClick(func() {
							d.DataState.Set(0)
							d.Step.Set(d.Step.Peek() + 1)
						})
					})
				})
			},
			Feedback: feedback,
		}},
		BuildCode: func() string { return d.source(index, s.locale) },
	}
}

func sparklineCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{
		Index:            581 + index,
		ID:               sparklineIDs[index],
		Name:             sparklineCopy("zh-Hans", fmt.Sprintf("Title%d", index)),
		ShortName:        sparklineCopy("zh-Hans", fmt.Sprintf("Title%d", index)),
		Purpose:          sparklineCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)),
		Category:         "数据展示",
		NavigationGroup:  "专业组件",
		NavigationModule: "迷你趋势图",
		Topic:            "sparkline", Guide: "sparkline",
		sourceFile:  "sparkline.go",
		Measure:     MeasureReading,
		LivePreview: true,
		frame:       scrollFrame,
		sections:    func(s *State) documentDetail { return s.sparklineSections(index) },
		render: func(s *State, size demoSize) {
			s.renderDocumentDetail(s.sparklineSections(index), size.ContentWidth)
		},
	}
}

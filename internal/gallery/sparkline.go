package gallery

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	uichart "github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/checkbox"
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
	Index, RangeIdx, DataState                           int
	Area, IncludeZero, Missing, StaticRows, Reduced, Dis bool
}

type sparklineDemo struct {
	Primary   uichart.SparklineState
	Secondary uichart.SparklineState
	Tertiary  uichart.SparklineState
	Rows      [5]uichart.SparklineState

	RangeIdx                      int
	Step                          int
	DataState                     int
	Area, IncludeZero, Missing    bool
	StaticRows, Reduced, Disabled bool
	InspectedID, ActivatedID      string
	initialized                   bool
	fixtureKey                    sparklineFixtureKey
	code                          exampleCodeCache[sparklineCodeKey]
}

type sparklineFamily struct {
	Forms, Modules, Previews [3]sparklineDemo
}

func newSparklineFamily() sparklineFamily {
	var f sparklineFamily
	for i := range 3 {
		f.Forms[i].Area = true
		f.Modules[i].Area = true
		f.Previews[i].Area = true
		f.Forms[i].StaticRows = true
		f.Modules[i].StaticRows = true
		f.Previews[i].StaticRows = true
	}
	return f
}

func sparklineSeriesPoints(values []float64, prefix string, labels []string) uichart.SparklineSnapshot {
	pts := make([]uichart.SparklinePoint, len(values))
	for i, v := range values {
		lbl := fmt.Sprintf("T-%02d", len(values)-1-i)
		if i < len(labels) {
			lbl = labels[i]
		}
		pts[i] = uichart.SparklinePoint{
			ID:    fmt.Sprintf("%s-%d", prefix, i),
			Label: lbl,
			Value: v,
		}
	}
	return uichart.SparklineSnapshot{Points: pts}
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

func (d *sparklineDemo) prepare(index int) {
	key := sparklineFixtureKey{index, d.RangeIdx, d.Step, d.DataState, d.Missing}
	if d.initialized && d.fixtureKey == key {
		return
	}
	d.fixtureKey, d.initialized = key, true

	switch index {
	case 0:
		primary, _ := sparklinePrimaryFixture(d.RangeIdx, d.Step, d.DataState, d.Missing)
		_ = d.Primary.Replace(primary)

		latVals := []float64{385, 372, 360, 390, 348, 340, 352, 334, 326, 318, 329, 312}
		cacheVals := []float64{72, 72, 76, 76, 80, 80, 78, 84, 84, 86, 86, 88}
		latLabels := make([]string, len(latVals))
		for i := range latVals {
			seq := i + d.Step
			latLabels[i] = fmt.Sprintf("14:%02d", (seq*5)%60)
			if d.Step > 0 {
				latVals[i] = math.Max(220, math.Round(latVals[i]-float64((seq%5)*4)))
			}
			if d.Missing && i == 4 {
				latVals[i] = math.NaN()
				cacheVals[i] = math.NaN()
			}
		}
		if d.DataState == 3 {
			_ = d.Secondary.Replace(uichart.SparklineSnapshot{})
			_ = d.Tertiary.Replace(uichart.SparklineSnapshot{})
		} else {
			_ = d.Secondary.Replace(sparklineSeriesPoints(latVals, fmt.Sprintf("lat-%d", d.Step), latLabels))
			_ = d.Tertiary.Replace(sparklineSeriesPoints(cacheVals, fmt.Sprintf("cache-%d", d.Step), latLabels))
		}

	case 1:
		r0 := []float64{48, 51, 49, 54, 57, 55, 60, 62, 59, 64}
		r1 := []float64{360, 345, 352, 330, 318, 325, 309, 298, 304, 292}
		r2 := []float64{18, 19, 17, math.NaN(), math.NaN(), 21, 19, 18, 16, 17}
		r3 := []float64{88, 88, 88, 88, 88, 88, 88, 88, 88, 88}
		r4 := []float64{0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
		if d.Step > 0 {
			for i := range r0 {
				r0[i] += float64((i + d.Step) % 4)
				r1[i] -= float64((i + d.Step) % 6)
			}
		}
		rows := [][]float64{r0, r1, r2, r3, r4}
		for rIdx, vals := range rows {
			labels := make([]string, len(vals))
			for i := range vals {
				labels[i] = fmt.Sprintf("14:%02d", i*5)
			}
			_ = d.Rows[rIdx].Replace(sparklineSeriesPoints(vals, fmt.Sprintf("row%d-s%d", rIdx, d.Step), labels))
		}

	case 2:
		daily := []float64{112, 138, 126, 164, 152, 88, 0, 134, 149, 172, 161, 142, 96, 148}
		deltas := []float64{-18, -12, 8, 24, -6, -22, 0, 34, 19, -15, -28, 14, -9, -21}
		labels := make([]string, len(daily))
		for i := range daily {
			seq := i + d.Step
			labels[i] = fmt.Sprintf("11/%02d", i+1)
			if d.Step > 0 && daily[i] > 0 {
				daily[i] += float64(((seq * 7) % 19) - 8)
			}
			if d.Missing && i == 9 {
				daily[i] = math.NaN()
				deltas[i] = math.NaN()
			}
		}
		if d.DataState == 3 {
			_ = d.Primary.Replace(uichart.SparklineSnapshot{})
			_ = d.Secondary.Replace(uichart.SparklineSnapshot{})
		} else if d.DataState == 1 {
			_ = d.Primary.Replace(uichart.SparklineSnapshot{Points: []uichart.SparklinePoint{{ID: "b0", Label: "11/14", Value: 148}}})
			_ = d.Secondary.Replace(uichart.SparklineSnapshot{Points: []uichart.SparklinePoint{{ID: "d0", Label: "11/14", Value: -21}}})
		} else {
			_ = d.Primary.Replace(sparklineSeriesPoints(daily, fmt.Sprintf("day-%d", d.Step), labels))
			_ = d.Secondary.Replace(sparklineSeriesPoints(deltas, fmt.Sprintf("delta-%d", d.Step), labels))
		}
	}
}

func sparklineCard(c *ui.Context, minW, maxW float32, build func()) ui.Element {
	t := c.Theme()
	col := ui.Column(c).MinWidth(minW).Grow(1).Padding(14, 16).Gap(10).Radius(10).
		Background(t.Surface).Border(1, t.Border.Alpha(0.55))
	if maxW > 0 {
		col.MaxWidth(maxW)
	}
	return col.Children(build)
}

func renderSparklinePreview(c *ui.Context, index int, d *sparklineDemo) {
	d.prepare(index)
	lang := c.Locale()
	t := c.Theme()

	switch index {
	case 0:
		_, change := sparklinePrimaryFixture(d.RangeIdx, d.Step, d.DataState, d.Missing)
		ui.Column(c).FillWidth().MaxWidth(260).Padding(10, 12).Radius(8).Background(t.Background).Border(1, t.Border.Alpha(0.5)).Children(func() {
			c.Key("preview-metric")
			uichart.Sparkline(c, &d.Primary, uichart.SparklineOptions{
				Label:        sparklineCopy(lang, "MetricSpeed"),
				Change:       change,
				Unit:         "tok/s",
				Height:       42,
				Area:         true,
				Tone:         uichart.SparklineSuccess,
				Static:       true,
				ReduceMotion: true,
				FormatValue:  func(v float64) string { return fmt.Sprintf("%.0f", v) },
			})
		})

	case 1:
		units := []string{"tok/s", "ms", "ms"}
		tones := []uichart.SparklineTone{uichart.SparklineSuccess, uichart.SparklineWarning, uichart.SparklineAccent}
		ui.Column(c).FillWidth().MaxWidth(270).Padding(8, 10).Gap(6).Radius(8).Background(t.Background).Border(1, t.Border.Alpha(0.5)).Children(func() {
			for i := range 3 {
				c.Key(fmt.Sprintf("preview-row-%d", i))
				ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Children(func() {
					ui.Text(c, sparklineCopy(lang, fmt.Sprintf("Row%d", i))).FontSize(12).TextColor(t.TextMuted).SingleLine().MinWidth(0).Grow(1)
					uichart.Sparkline(c, &d.Rows[i], uichart.SparklineOptions{
						Inline:       true,
						Static:       true,
						ShowValue:    true,
						Area:         true,
						Width:        72,
						Height:       20,
						ReadoutWidth: 56,
						Tone:         tones[i],
						Unit:         units[i],
						ReduceMotion: true,
						FormatValue:  func(v float64) string { return fmt.Sprintf("%.0f", v) },
					})
				})
			}
		})

	case 2:
		ui.Column(c).FillWidth().MaxWidth(260).Padding(10, 12).Radius(8).Background(t.Background).Border(1, t.Border.Alpha(0.5)).Children(func() {
			c.Key("preview-bar")
			uichart.Sparkline(c, &d.Primary, uichart.SparklineOptions{
				Label:        sparklineCopy(lang, "BarDaily"),
				Change:       "+8.5%",
				Unit:         "k",
				Height:       42,
				Kind:         uichart.SparklineBar,
				Tone:         uichart.SparklineAccent,
				Static:       true,
				ReduceMotion: true,
				FormatValue:  func(v float64) string { return fmt.Sprintf("%.0f", v) },
			})
		})
	}
}

func renderSparkline(c *ui.Context, index int, d *sparklineDemo) {
	d.prepare(index)
	lang := c.Locale()
	t := c.Theme()
	help := sparklineCopy(lang, "InspectHelp")

	switch index {
	case 0:
		_, change := sparklinePrimaryFixture(d.RangeIdx, d.Step, d.DataState, d.Missing)
		ui.Column(c).FillWidth().MaxWidth(860).MinWidth(0).Gap(14).Children(func() {
			ui.Row(c).Wrap().Gap(6).AlignItems(ui.Center).Children(func() {
				for rIdx, rKey := range []string{"Range1H", "Range24H", "Range7D"} {
					c.Key(fmt.Sprintf("range-%d", rIdx))
					variant := button.Quiet
					if d.RangeIdx == rIdx {
						variant = button.Neutral
					}
					idxCopy := rIdx
					button.Button(c, sparklineCopy(lang, rKey), button.ButtonOptions{
						Style: button.ButtonStyle{Size: button.Small, Variant: variant},
					}).OnClick(func() { d.RangeIdx = idxCopy })
				}
			})

			ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(14).Children(func() {
				c.Key("card-speed")
				sparklineCard(c, 240, 380, func() {
					c.Key("metric-speed")
					uichart.Sparkline(c, &d.Primary, uichart.SparklineOptions{
						Label:        sparklineCopy(lang, "MetricSpeed"),
						Description:  help,
						Change:       change,
						Unit:         "tok/s",
						Height:       52,
						Area:         d.Area,
						IncludeZero:  d.IncludeZero,
						Tone:         uichart.SparklineSuccess,
						Disabled:     d.Disabled,
						ReduceMotion: d.Reduced,
						FormatValue:  func(v float64) string { return fmt.Sprintf("%.0f", v) },
						OnInspect:    func(id string) { d.InspectedID = id },
						OnActivate:   func(id string) { d.ActivatedID = id },
					})
				})

				c.Key("card-latency")
				sparklineCard(c, 240, 380, func() {
					c.Key("metric-latency")
					uichart.Sparkline(c, &d.Secondary, uichart.SparklineOptions{
						Label:        sparklineCopy(lang, "MetricLatency"),
						Description:  help,
						Change:       "-14%",
						Unit:         "ms",
						Height:       52,
						Area:         d.Area,
						IncludeZero:  d.IncludeZero,
						Tone:         uichart.SparklineWarning,
						Disabled:     d.Disabled,
						ReduceMotion: d.Reduced,
						FormatValue:  func(v float64) string { return fmt.Sprintf("%.0f", v) },
						OnInspect:    func(id string) { d.InspectedID = id },
						OnActivate:   func(id string) { d.ActivatedID = id },
					})
				})

				c.Key("card-cache")
				sparklineCard(c, 220, 380, func() {
					c.Key("metric-cache")
					uichart.Sparkline(c, &d.Tertiary, uichart.SparklineOptions{
						Label:        sparklineCopy(lang, "MetricCache"),
						Description:  help,
						Change:       "+6%",
						Unit:         "%",
						Height:       52,
						Curve:        uichart.SparklineStep,
						Area:         d.Area,
						Range:        &uichart.LineChartRange{Min: 0, Max: 100},
						Tone:         uichart.SparklineAccent,
						Disabled:     d.Disabled,
						ReduceMotion: d.Reduced,
						FormatValue:  func(v float64) string { return fmt.Sprintf("%.0f", v) },
						OnInspect:    func(id string) { d.InspectedID = id },
						OnActivate:   func(id string) { d.ActivatedID = id },
					})
				})
			})

			receipt := sparklineCopy(lang, "ReceiptIdle")
			if d.InspectedID != "" {
				receipt = sparklineCopy(lang, "InspectingPrefix") + d.InspectedID
			} else if d.ActivatedID != "" {
				receipt = sparklineCopy(lang, "ActivatedPrefix") + d.ActivatedID
			}
			ui.Text(c, receipt).FontSize(theme.FontCaption).TextColor(t.TextMuted).FontFeatures("tnum")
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
		ui.Column(c).FillWidth().MaxWidth(620).MinWidth(0).Radius(10).Background(t.Surface).Border(1, t.Border.Alpha(0.55)).Children(func() {
			ui.Row(c).FillWidth().Padding(10, 16).Justify(ui.SpaceBetween).AlignItems(ui.Center).
				BorderWidth(0, 0, 1, 0).BorderColor(t.Border.Alpha(0.45)).Children(func() {
				ui.Text(c, sparklineCopy(lang, "TableHeaderItem")).FontSize(theme.FontCaption).FontWeight(600).TextColor(t.TextMuted)
				ui.Text(c, sparklineCopy(lang, "TableHeaderTrend")).FontSize(theme.FontCaption).FontWeight(600).TextColor(t.TextMuted)
			})
			for i := range 5 {
				c.Key(fmt.Sprintf("inline-row-%d", i))
				row := ui.Row(c).FillWidth().MinWidth(0).Padding(10, 16).Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(12)
				if i < 4 {
					row.BorderWidth(0, 0, 1, 0).BorderColor(t.Border.Alpha(0.32))
				}
				row.Children(func() {
					ui.Column(c).MinWidth(0).Grow(1).Gap(2).Children(func() {
						ui.Text(c, sparklineCopy(lang, fmt.Sprintf("Row%d", i))).FontSize(theme.FontBody).FontWeight(500).SingleLine()
						ui.Text(c, sparklineCopy(lang, fmt.Sprintf("Row%dSub", i))).FontSize(11.5).TextColor(t.TextMuted).SingleLine()
					})
					c.Key(fmt.Sprintf("inline-spark-%d", i))
					uichart.Sparkline(c, &d.Rows[i], uichart.SparklineOptions{
						Label:        sparklineCopy(lang, fmt.Sprintf("Row%d", i)),
						Description:  help,
						Inline:       true,
						ShowValue:    true,
						Area:         d.Area,
						IncludeZero:  i == 4 || d.IncludeZero,
						Static:       d.StaticRows,
						Disabled:     d.Disabled,
						ReduceMotion: d.Reduced,
						Width:        96,
						Height:       24,
						ReadoutWidth: 104,
						Tone:         tones[i],
						Unit:         units[i],
						FormatValue:  func(v float64) string { return fmt.Sprintf("%.0f", v) },
					})
				})
			}
		})

	case 2:
		ui.Column(c).FillWidth().MaxWidth(820).MinWidth(0).Gap(14).Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(16).Children(func() {
				c.Key("bar-daily-card")
				sparklineCard(c, 260, 400, func() {
					c.Key("bar-daily")
					uichart.Sparkline(c, &d.Primary, uichart.SparklineOptions{
						Label:        sparklineCopy(lang, "BarDaily"),
						Description:  help,
						Change:       "+8.5%",
						Unit:         "k tok",
						Height:       54,
						Kind:         uichart.SparklineBar,
						Tone:         uichart.SparklineAccent,
						Disabled:     d.Disabled,
						ReduceMotion: d.Reduced,
						FormatValue:  func(v float64) string { return fmt.Sprintf("%.0f", v) },
						OnInspect:    func(id string) { d.InspectedID = id },
						OnActivate:   func(id string) { d.ActivatedID = id },
					})
				})

				c.Key("bar-delta-card")
				sparklineCard(c, 260, 400, func() {
					c.Key("bar-delta")
					uichart.Sparkline(c, &d.Secondary, uichart.SparklineOptions{
						Label:         sparklineCopy(lang, "BarDelta"),
						Description:   help,
						Change:        "vs 320 ms",
						Unit:          "ms",
						Height:        54,
						Kind:          uichart.SparklineBar,
						Tone:          uichart.SparklineWarning,
						NegativeColor: t.Success,
						Disabled:      d.Disabled,
						ReduceMotion:  d.Reduced,
						FormatValue: func(v float64) string {
							if v > 0 {
								return fmt.Sprintf("+%.0f", v)
							}
							return fmt.Sprintf("%.0f", v)
						},
						OnInspect:  func(id string) { d.InspectedID = id },
						OnActivate: func(id string) { d.ActivatedID = id },
					})
				})
			})

			receipt := sparklineCopy(lang, "ReceiptIdle")
			if d.InspectedID != "" {
				receipt = sparklineCopy(lang, "InspectingPrefix") + d.InspectedID
			} else if d.ActivatedID != "" {
				receipt = sparklineCopy(lang, "ActivatedPrefix") + d.ActivatedID
			}
			ui.Text(c, receipt).FontSize(theme.FontCaption).TextColor(t.TextMuted).FontFeatures("tnum")
		})
	}
}

func (d *sparklineDemo) source(index int, language string) string {
	key := sparklineCodeKey{
		Language:    language,
		Index:       index,
		RangeIdx:    d.RangeIdx,
		DataState:   d.DataState,
		Area:        d.Area,
		IncludeZero: d.IncludeZero,
		Missing:     d.Missing,
		StaticRows:  d.StaticRows,
		Reduced:     d.Reduced,
		Dis:         d.Disabled,
	}
	return d.code.get(key, func() string {
		var b strings.Builder
		b.WriteString("// Retain SparklineState on your window/row model outside View.\n")
		b.WriteString("// 0 is a true baseline observation; math.NaN() marks a missing sample.\n")
		b.WriteString("snapshot := chart.SparklineSnapshot{\n    Points: []chart.SparklinePoint{\n")

		var sample uichart.SparklineSnapshot
		switch index {
		case 0:
			sample, _ = sparklinePrimaryFixture(d.RangeIdx, 0, d.DataState, d.Missing)
		case 1:
			sample = sparklineSeriesPoints([]float64{48, 51, 49, 54, 57, 60, 64}, "row0", []string{"14:00", "14:05", "14:10", "14:15", "14:20", "14:25", "14:30"})
		case 2:
			vals := []float64{112, 138, 126, 164, 88, 0, 148}
			if d.Missing {
				vals[4] = math.NaN()
			}
			sample = sparklineSeriesPoints(vals, "day", []string{"11/08", "11/09", "11/10", "11/11", "11/12", "11/13", "11/14"})
		}

		limit := min(8, len(sample.Points))
		for i := range limit {
			p := sample.Points[i]
			if math.IsNaN(p.Value) {
				fmt.Fprintf(&b, "        {ID: %q, Label: %q, Value: math.NaN()},\n", p.ID, p.Label)
			} else {
				fmt.Fprintf(&b, "        {ID: %q, Label: %q, Value: %g},\n", p.ID, p.Label, p.Value)
			}
		}
		b.WriteString("    },\n}\n")
		b.WriteString("if err := model.Sparkline.Replace(snapshot); err != nil { return err }\n\n")
		b.WriteString("// View\nc.Key(\"sparkline\")\n")
		b.WriteString("chart.Sparkline(c, &model.Sparkline, chart.SparklineOptions{\n")

		switch index {
		case 0:
			fmt.Fprintf(&b, "    Label: %q, Change: \"+11.4%%\", Unit: \"tok/s\", Height: 52,\n", sparklineCopy(language, "MetricSpeed"))
			fmt.Fprintf(&b, "    Tone: chart.SparklineSuccess, Area: %t, IncludeZero: %t,\n", d.Area, d.IncludeZero)
			fmt.Fprintf(&b, "    Disabled: %t, ReduceMotion: %t,\n", d.Disabled, d.Reduced)
			b.WriteString("    FormatValue: func(v float64) string { return fmt.Sprintf(\"%.0f\", v) },\n")
		case 1:
			fmt.Fprintf(&b, "    Label: %q, Unit: \"tok/s\",\n", sparklineCopy(language, "Row0"))
			fmt.Fprintf(&b, "    Inline: true, ShowValue: true, Width: 96, Height: 24, ReadoutWidth: 104,\n")
			fmt.Fprintf(&b, "    Static: %t, Area: %t, Disabled: %t, ReduceMotion: %t,\n", d.StaticRows, d.Area, d.Disabled, d.Reduced)
			b.WriteString("    FormatValue: func(v float64) string { return fmt.Sprintf(\"%.0f\", v) },\n")
		case 2:
			fmt.Fprintf(&b, "    Label: %q, Change: \"+8.5%%\", Unit: \"k tok\", Height: 54,\n", sparklineCopy(language, "BarDaily"))
			fmt.Fprintf(&b, "    Kind: chart.SparklineBar, Tone: chart.SparklineAccent,\n")
			fmt.Fprintf(&b, "    Disabled: %t, ReduceMotion: %t,\n", d.Disabled, d.Reduced)
			b.WriteString("    FormatValue: func(v float64) string { return fmt.Sprintf(\"%.0f\", v) },\n")
		}
		b.WriteString("})")
		return b.String()
	})
}

func (s *State) sparklineSections(index int) []documentSection {
	d := &s.Sparklines.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.Sparklines.Modules[index]
	}
	return []documentSection{
		{ID: "usage", Title: sparklineCopy(s.locale, "Usage"), Body: func(c *ui.Context, _ float32) {
			s.documentExample(c, documentExampleOptions{
				ID:    sparklineIDs[index],
				Label: sparklineCopy(c.Locale(), "Usage"),
				Code:  d.source(index, c.Locale()),
				Preview: func() {
					renderSparkline(c, index, d)
				},
				Settings: func() {
					lang := c.Locale()
					ui.Column(c).FillWidth().Gap(12).Children(func() {
						ui.Row(c).Wrap().Gap(12).Children(func() {
							if index != 2 {
								checkbox.Checkbox(c, &d.Area, checkbox.CheckboxOptions{Label: sparklineCopy(lang, "Area")})
								checkbox.Checkbox(c, &d.IncludeZero, checkbox.CheckboxOptions{Label: sparklineCopy(lang, "IncludeZero")})
							}
							if index == 1 {
								checkbox.Checkbox(c, &d.StaticRows, checkbox.CheckboxOptions{Label: sparklineCopy(lang, "StaticRows")})
							} else {
								checkbox.Checkbox(c, &d.Missing, checkbox.CheckboxOptions{Label: sparklineCopy(lang, "Missing")})
							}
							checkbox.Checkbox(c, &d.Reduced, checkbox.CheckboxOptions{Label: sparklineCopy(lang, "Reduced")})
							checkbox.Checkbox(c, &d.Disabled, checkbox.CheckboxOptions{Label: sparklineCopy(lang, "Disabled")})
						})

						ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
							if index != 1 {
								for st := range 4 {
									if index == 2 && st == 2 {
										continue
									}
									c.Key(fmt.Sprintf("spark-state-%d", st))
									variant := button.Quiet
									if d.DataState == st {
										variant = button.Neutral
									}
									stCopy := st
									button.Button(c, sparklineCopy(lang, fmt.Sprintf("State%d", st)), button.ButtonOptions{
										Style: button.ButtonStyle{Size: button.Small, Variant: variant},
									}).OnClick(func() { d.DataState = stCopy })
								}
							}
							c.Key("push-sparkline")
							button.Button(c, sparklineCopy(lang, "PushSample"), button.ButtonOptions{
								Style: button.ButtonStyle{Size: button.Small},
							}).OnClick(func() {
								d.DataState = 0
								d.Step++
							})
						})
					})
				},
			})
		}},
		{ID: "contract", Title: sparklineCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, sparklineCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
		}},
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
		Doc:              "docs/components/sparkline.md",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.sparklineSections(index) },
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.sparklineSections(index) {
				section.Body(c, size.ContentWidth)
			}
		},
	}
}

package gallery

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/heatmap"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var heatmapIDs = []string{"heatmap-year", "heatmap-tokens", "heatmap-levels", "heatmap-colors", "heatmap-quarter", "heatmap-states"}

func heatmapCopy(language, key string) string { return galleryText(language, "heatmap"+key) }

type heatmapFamily struct{ Forms, Modules [6]*heatmapDemo }
type heatmapDemo struct {
	Chart                 heatmap.ActivityHeatmapState
	Year, Tone, Status    *ui.Signal[int]
	CellSize              *ui.Signal[float32]
	Reduced, zeroSnapshot *ui.Signal[bool]
	selected              *ui.Signal[string]
	summary               *ui.Signal[*heatmap.HeatmapSummary]
	code                  exampleCodeCache
}

func newHeatmapDemo() *heatmapDemo {
	return &heatmapDemo{
		Year: ui.NewSignal(2025), Tone: ui.NewSignal(0), Status: ui.NewSignal(0),
		CellSize: ui.NewSignal(float32(9)), Reduced: ui.NewSignal(false), zeroSnapshot: ui.NewSignal(false),
		selected: ui.NewSignal(""), summary: ui.NewSignalFunc(&heatmap.HeatmapSummary{}, func(a, b *heatmap.HeatmapSummary) bool { return *a == *b }),
	}
}

type heatmapSourceKey struct {
	Year, Form, Tone, Status int
	Reduced, ZeroSnapshot    bool
	CellSize                 float32
	Locale                   string
}

func (f *heatmapFamily) form(index int) *heatmapDemo {
	return heatmapSlot(&f.Forms, index)
}
func (f *heatmapFamily) module(index int) *heatmapDemo {
	return heatmapSlot(&f.Modules, index)
}
func heatmapSlot(slots *[6]*heatmapDemo, index int) *heatmapDemo {
	if slots[index] == nil {
		slots[index] = newHeatmapDemo()
	}
	return slots[index]
}
func heatmapDateRange(index, year int) (first, last string) {
	if index == 4 {
		return fmt.Sprintf("%d-09-01", year), fmt.Sprintf("%d-11-30", year)
	}
	return fmt.Sprintf("%d-01-01", year), fmt.Sprintf("%d-12-31", year)
}

func (d *heatmapDemo) adopt(index int, language string) {
	year, zero := d.Year.Peek(), d.zeroSnapshot.Peek()
	first, last := heatmapDateRange(index, year)
	start, _ := time.Parse(time.DateOnly, first)
	end, _ := time.Parse(time.DateOnly, last)
	unit := heatmapCopy(language, "Activities")
	if index == 1 {
		unit = "tokens"
	}
	points := make([]heatmap.HeatmapDay, 0, int(end.Sub(start)/(24*time.Hour))+1)
	rng := rand.New(rand.NewPCG(uint64(year), 19))
	for date := start; !date.After(end); date = date.AddDate(0, 0, 1) {
		value := float64(1 + rng.IntN(19))
		if index == 1 {
			value *= 12000
		}
		if zero {
			value = 0
		}
		key := date.Format(time.DateOnly)
		exact := fmt.Sprintf("%.0f", value)
		for at := len(exact) - 3; at > 0; at -= 3 {
			exact = exact[:at] + "," + exact[at:]
		}
		points = append(points, heatmap.HeatmapDay{Date: key, Value: value, Label: fmt.Sprintf("%s · %s %s", key, exact, unit)})
	}
	if err := d.Chart.Replace(first, last, points); err != nil {
		panic(err)
	}
	d.selected.Set(d.Chart.Selected)
	d.summary.Set(new(d.Chart.Summary()))
}
func heatmapNumber(value float64) string {
	if value >= 1000000 {
		return fmt.Sprintf("%.2fM", value/1000000)
	}
	if value >= 1000 {
		return fmt.Sprintf("%.1fk", value/1000)
	}
	return fmt.Sprintf("%.0f", value)
}
func renderHeatmap(index int, d *heatmapDemo) {
	lang := ui.Current().Locale()
	type data struct {
		year int
		zero bool
	}
	readers.WatchSnapshot(func() data { return data{d.Year.Get(), d.zeroSnapshot.Get()} }, func(_, _ data) {
		d.adopt(index, lang)
	})
	unit := heatmapCopy(lang, "Activities")
	if index == 1 {
		unit = "tokens"
	}
	ui.Watch(d.CellSize.Get, func(sz, _ float32) {
		d.Chart.SetCellSize(sz)
	})
	o := heatmap.ActivityHeatmapOptions{
		Label: prop.Str(heatmapCopy(lang, "ChartLabel")), ShowLegend: true, FormatValue: heatmapNumber,
		Unit:     func() string { return fmt.Sprintf("%s · %d", unit, d.Year.Get()) },
		OnSelect: func(day heatmap.HeatmapDay) { d.selected.Set(day.Date) },
	}
	switch index {
	case 2:
		o.Thresholds = func() [3]float64 { return [3]float64{3, 6, 10} }
		o.WeekStartsOn = time.Monday
	case 3:
		o.Color = theme.Color(func(t *theme.Tokens) style.Color {
			switch d.Tone.Get() {
			case 1:
				return t.Brand.Primary
			case 2:
				return style.Hex("#9671c9")
			default:
				return t.Chart.Series[0]
			}
		})
	case 5:
		o.Loading = func() bool { return d.Status.Get() == 1 }
		o.Error = func() string {
			if d.Status.Get() == 2 {
				return heatmapCopy(lang, "Failed")
			}
			return ""
		}
	}
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(theme.SpaceControl)).Children(func() {
		if index < 2 {
			ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceMicro)).Children(func() {
				for _, year := range []int{2025, 2024, 2023} {
					chartChoice(fmt.Sprint(year), d.Year, year, button.Primary)
				}
			})
		}
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Dynamic(func() style.Attr {
			if index == 4 {
				return style.MaxWidth(212)
			}
			if index >= 2 || d.CellSize.Get() <= 9 {
				return style.MaxWidth(676)
			}
			return style.Attr{}
		})).Children(func() {
			galleryWithReduced(d.Reduced, func() {
				heatmap.ActivityHeatmap(&d.Chart, o)
			}, style.Width(style.Fill), style.MinWidth(0))
		})
		if index == 1 {
			ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl)).Children(func() {
				caption := style.Of(theme.TextRoleStyle(theme.TextCaption), style.TextColor(style.Palette.TextMuted))
				ui.Text(func() string {
					return fmt.Sprintf("%s %d", heatmapCopy(lang, "ActiveDays"), d.summary.Get().ActiveDays)
				}).Style(caption)
				ui.Text(func() string { return fmt.Sprintf("%s %d", heatmapCopy(lang, "Streak"), d.summary.Get().LongestStreak) }).Style(caption)
				ui.Text(func() string {
					return fmt.Sprintf("%s %s", heatmapCopy(lang, "Peak"), heatmapNumber(d.summary.Get().Peak.Value))
				}).Style(caption)
			})
		}
	})
}

func (d *heatmapDemo) source(index int, language string) string {
	cacheKey := heatmapSourceKey{Year: d.Year.Get(), Form: index, Tone: d.Tone.Get(), Status: d.Status.Get(), Reduced: d.Reduced.Get(), ZeroSnapshot: d.zeroSnapshot.Get(), CellSize: d.CellSize.Get(), Locale: language}
	if d.code.matches(cacheKey) {
		return d.code.text
	}
	return d.code.build(cacheKey, func() string {
		start, end := heatmapDateRange(index, d.Year.Get())
		fixture := ""
		if d.zeroSnapshot.Get() {
			fixture = fmt.Sprintf(`start, _ := time.Parse(time.DateOnly, %q)
end, _ := time.Parse(time.DateOnly, %q)
var days []heatmap.HeatmapDay
for date := start; !date.After(end); date = date.AddDate(0, 0, 1) {
    key := date.Format(time.DateOnly)
    days = append(days, heatmap.HeatmapDay{Date: key, Value: 0, Label: key + %q})
}
`, start, end, " · 0 "+heatmapCopy(language, "Activities"))
		}
		extra := fmt.Sprintf("    Unit: prop.Str(%q), FormatValue: formatQuantity,\n", heatmapCopy(language, "Activities")+fmt.Sprintf(" · %d", d.Year.Get()))
		switch index {
		case 1:
			extra = fmt.Sprintf("    Unit: prop.Str(%q), FormatValue: formatTokens,\n", fmt.Sprintf("tokens · %d", d.Year.Get()))
		case 2:
			extra += "    Thresholds: func() [3]float64 { return [3]float64{3, 6, 10} }, WeekStartsOn: time.Monday,\n"
		case 3:
			extra += []string{"    Color: theme.Color(func(t *theme.Tokens) style.Color { return t.Chart.Series[0] }),\n", "    Color: theme.Color(func(t *theme.Tokens) style.Color { return t.Brand.Primary }),\n", "    Color: func() style.Color { return style.Hex(\"#9671c9\") },\n"}[d.Tone.Get()]
		case 5:
			loadStr := "prop.False"
			if d.Status.Get() == 1 {
				loadStr = "prop.True"
			}
			extra += fmt.Sprintf("    Loading: %s, Error: prop.Str(%q),\n", loadStr, map[bool]string{true: heatmapCopy(language, "Failed")}[d.Status.Get() == 2])
		}
		setCell := ""
		if d.CellSize.Get() > 0 {
			setCell = fmt.Sprintf("chart.SetCellSize(%g)\n", d.CellSize.Get())
		}
		call := fmt.Sprintf(`heatmap.ActivityHeatmap(&chart, heatmap.ActivityHeatmapOptions{
    Label: prop.Str(%q), ShowLegend: true,
%s    OnSelect: func(day heatmap.HeatmapDay) { openDay(day.Date) },
})`, heatmapCopy(language, "ChartLabel"), extra)
		if d.Reduced.Get() {
			call = fmt.Sprintf("theme.WithReducedMotion(ui.NewSignal(true), func() {\n    %s\n})", strings.ReplaceAll(call, "\n", "\n    "))
		}
		return fmt.Sprintf(`// Keep chart on the window model. Adopt host data outside rendering.
var chart heatmap.ActivityHeatmapState
%s%sif err := chart.Replace(%q, %q, days); err != nil {
    return err
}

// In the view; missing dates in days mean zero activity.
%s`, fixture, setCell, start, end, call)
	})
}
func (s *State) heatmapSections(index int) documentDetail {
	var d *heatmapDemo
	if s.Browser.ModuleStageOnly {
		d = s.Heatmaps.module(index)
	} else {
		d = s.Heatmaps.form(index)
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: heatmapCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				renderHeatmap(index, d)
			},
			Settings: func() {
				c := ui.Current()
				ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl)).Children(func() {
					if index == 0 || index == 1 {
						for i, size := range []float32{9, 16, 24} {
							chartChoiceButton(heatmapCopy(c.Locale(), []string{"Compact", "Comfortable", "Large"}[i]), func() bool { return d.CellSize.Get() == size }, button.Primary, func() { d.CellSize.Set(size) })
						}
					}
					checkbox.Checkbox(d.Reduced, checkbox.Options{Label: func() string { return heatmapCopy(c.Locale(), "ReduceMotion") }})
					if index == 3 {
						for tone, key := range []string{"Blue", "Clay", "Violet"} {
							chartChoice(heatmapCopy(c.Locale(), key), d.Tone, tone, button.Primary)
						}
					}
					if index == 5 {
						for status, key := range []string{"Loaded", "Loading", "Error", "Empty"} {
							button.Button(heatmapCopy(c.Locale(), key), button.Options{Style: button.Style{Size: button.Small}}).OnClick(func() {
								d.Status.Set(status)
								if status == 0 || status == 3 {
									d.zeroSnapshot.Set(status == 3)
								}
							})
						}
					}
				})
			},
			Feedback: func() {
				chartSelectionFeedback(d.selected, heatmapCopy(ui.Current().Locale(), "Selected"))
			},
		}},
		BuildCode: func() string { return d.source(index, s.locale) },
	}
}

func chartSelectionFeedback(selected *ui.Signal[string], prefix string) {
	ui.Show(textDiffers(selected, ""), func() {
		ui.Text(func() string { return prefix + selected.Get() }).Style(theme.TextRoleStyle(theme.TextCaption), style.TextColor(style.Palette.TextMuted))
	})
}

func heatmapCatalogEntry(index int) CatalogEntry {
	id := heatmapIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 378 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "专业组件", NavigationModule: "活动热力图", Category: "数据展示", Topic: "activity-heatmap", Guide: "heatmap", sourceFile: "activity_heatmap.go", Measure: MeasureWide, LivePreview: false, frame: scrollFrame, render: func(s *State, size demoSize) {
		s.renderDocumentDetail(s.heatmapSections(index), size.ContentWidth)
	}, sections: func(s *State) documentDetail { return s.heatmapSections(index) }}
}

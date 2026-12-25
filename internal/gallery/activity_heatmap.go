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
}

func newHeatmapDemo() *heatmapDemo {
	return &heatmapDemo{
		Year: ui.NewSignal(2025), Tone: ui.NewSignal(0), Status: ui.NewSignal(0),
		CellSize: ui.NewSignal(float32(9)), Reduced: ui.NewSignal(false), zeroSnapshot: ui.NewSignal(false),
		selected: ui.NewSignal(""), summary: ui.NewSignalFunc(&heatmap.HeatmapSummary{}, func(a, b *heatmap.HeatmapSummary) bool { return *a == *b }),
	}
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
	dayLabel := "heatmapDayActivities"
	if index == 1 {
		dayLabel = "heatmapDayTokens"
	}
	points := make([]heatmap.HeatmapDay, 0, int(end.Sub(start)/(24*time.Hour))+1)
	rng := rand.New(rand.NewPCG(uint64(year), 19))
	args := make(map[string]any, 2)
	for date := start; !date.After(end); date = date.AddDate(0, 0, 1) {
		value := 1 + rng.IntN(19)
		if index == 1 {
			value *= 12000
		}
		if zero {
			value = 0
		}
		key := date.Format(time.DateOnly)
		args["date"], args["count"] = key, value
		label := galleryText(language, dayLabel, args)
		points = append(points, heatmap.HeatmapDay{Date: key, Value: float64(value), Label: label})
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
	c := ui.Current()
	type heatmapKey struct {
		year int
		zero bool
		lang string
	}
	readers.WatchAny(func() any {
		return heatmapKey{d.Year.Get(), d.zeroSnapshot.Get(), c.Locale()}
	}, func(next, _ any) {
		k := next.(heatmapKey)
		d.adopt(index, k.lang)
	})
	ui.Watch(d.CellSize.Get, func(sz, _ float32) {
		d.Chart.SetCellSize(sz)
	})
	o := heatmap.ActivityHeatmapOptions{
		Label: liveText(heatmapCopy, "ChartLabel"), ShowLegend: true, FormatValue: heatmapNumber,
		Unit: func() string {
			curLang := c.Locale()
			if index == 4 {
				return galleryText(curLang, "heatmapQuarterUnit", map[string]any{"unit": heatmapCopy(curLang, "Activities"), "year": fmt.Sprint(d.Year.Get())})
			}
			unit := heatmapCopy(curLang, "Activities")
			if index == 1 {
				unit = "tokens"
			}
			return fmt.Sprintf("%s · %d", unit, d.Year.Get())
		},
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
				return heatmapCopy(c.Locale(), "Failed")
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
				return style.MaxWidth(288)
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
		if index == 5 {
			ui.Box().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(676), style.MinHeight(18)).Children(func() {
				ui.Show(func() bool { return d.Status.Get() == 3 }, func() {
					ui.Text(func() string {
						return galleryText(c.Locale(), "heatmapEmptyNotice", map[string]any{"year": fmt.Sprint(d.Year.Get())})
					}).Role(ui.RoleStatus).Style(theme.TextRoleStyle(theme.TextCaption), style.TextColor(style.Palette.TextMuted))
				})
			})
		}
		if index == 1 {
			ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl)).Children(func() {
				caption := style.Of(theme.TextRoleStyle(theme.TextCaption), style.TextColor(style.Palette.TextMuted))
				ui.Text(func() string {
					return fmt.Sprintf("%s %d", heatmapCopy(c.Locale(), "ActiveDays"), d.summary.Get().ActiveDays)
				}).Style(caption)
				ui.Text(func() string {
					return fmt.Sprintf("%s %d", heatmapCopy(c.Locale(), "Streak"), d.summary.Get().LongestStreak)
				}).Style(caption)
				ui.Text(func() string {
					return fmt.Sprintf("%s %s", heatmapCopy(c.Locale(), "Peak"), heatmapNumber(d.summary.Get().Peak.Value))
				}).Style(caption)
			})
		}
	})
}

func (s *State) heatmapSections(index int) documentDetail {
	var d *heatmapDemo
	if s.Browser.ModuleStageOnly {
		d = s.Heatmaps.module(index)
	} else {
		d = s.Heatmaps.form(index)
	}
	stageTitle := heatmapCopy(s.locale, "Usage")
	if index == 4 {
		stageTitle = heatmapCopy(s.locale, "QuarterUsage")
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: stageTitle,
			Preview: func(_ float32) {
				renderHeatmap(index, d)
			},
			Settings: func() {
				c := ui.Current()
				ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl)).Children(func() {
					if index == 0 || index == 1 {
						for i, size := range []float32{9, 16, 24} {
							i, size := i, size
							chartChoiceButton(liveText(heatmapCopy, []string{"Compact", "Comfortable", "Large"}[i]), func() bool { return d.CellSize.Get() == size }, button.Primary, func() { d.CellSize.Set(size) })
						}
					}
					checkbox.Checkbox(d.Reduced, checkbox.Options{Label: func() string { return heatmapCopy(c.Locale(), "ReduceMotion") }})
					if index == 3 {
						for tone, key := range []string{"Blue", "Clay", "Violet"} {
							tone, key := tone, key
							chartChoice(liveText(heatmapCopy, key), d.Tone, tone, button.Primary)
						}
					}
					if index == 5 {
						for status, key := range []string{"Loaded", "Loading", "Error", "Empty"} {
							status, key := status, key
							button.Button(liveText(heatmapCopy, key), button.Options{Style: button.Style{
								Size:     button.Small,
								Variant:  button.Quiet,
								Selected: func() bool { return d.Status.Get() == status },
							}}).OnClick(func() {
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
				chartSelectionFeedback(d.selected, liveText(heatmapCopy, "Selected"))
			},
		}},
		Code: compiledExample(fmt.Sprintf("ActivityHeatmap-%02d", index+1)),
	}
}

func chartSelectionFeedback(selected *ui.Signal[string], prefix prop.Text) {
	ui.Show(textDiffers(selected, ""), func() {
		ui.Text(func() string { return prefix() + selected.Get() }).Style(theme.TextRoleStyle(theme.TextCaption), style.TextColor(style.Palette.TextMuted))
	})
}

func heatmapCatalogEntry(index int) CatalogEntry {
	id := heatmapIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 378 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "专业组件", NavigationModule: "活动热力图", Category: "数据展示", Topic: "activity-heatmap", Guide: "heatmap", sourceFile: "activity_heatmap.go", Measure: MeasureWide, LivePreview: false, frame: scrollFrame, sections: func(s *State) documentDetail { return s.heatmapSections(index) }}
}

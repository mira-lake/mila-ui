package gallery

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var dateReelIDs = []string{"date-reel-schedule", "date-reel-calendar", "date-reel-picker", "date-reel-time"}
var dateReelCodes = []string{"DateReel-01", "DateReel-02", "DateReel-03", "DateReel-04"}
var dateReelEnglish = []string{"Schedule Date Reel", "Calendar Date-Time Reel", "Date-Time Wheel Picker", "Time Reel Picker"}

func dateReelIndex(id string) int { return stringIndex(dateReelIDs, id) }
func reelCopy(language, key string, args ...map[string]any) string {
	return galleryText(language, "reel"+key, args...)
}

type dateReelDemo struct {
	Inline                                       calendar.DateReelState
	Field                                        calendar.DateReelFieldState
	Moment                                       *ui.Signal[time.Time]
	MinuteStep                                   *ui.Signal[int]
	TwentyFour, Disabled, ReadOnly, ReduceMotion *ui.Signal[bool]
}

type dateReelSlots [4]*dateReelDemo
type dateReelFamily struct{ Forms, Previews, Modules dateReelSlots }

func (slots *dateReelSlots) at(index int) *dateReelDemo {
	if slots[index] == nil {
		d := new(dateReelDemo)
		d.init(index)
		slots[index] = d
	}
	return slots[index]
}

func demoReelToday() time.Time {
	return time.Date(2026, time.November, 12, 9, 0, 0, 0, time.FixedZone("UTC+08", 8*3600))
}

func (d *dateReelDemo) init(index int) {
	if d.Moment != nil {
		return
	}
	today := demoReelToday()
	moment := today.AddDate(0, 0, 1)
	if index == 1 {
		moment = time.Date(2026, time.January, 31, 14, 30, 0, 0, today.Location())
	}
	d.Moment = ui.NewSignal(moment)
	d.MinuteStep = ui.NewSignal(5)
	d.TwentyFour = ui.NewSignal(index == 1)
	d.Disabled = ui.NewSignal(false)
	d.ReadOnly = ui.NewSignal(false)
	d.ReduceMotion = ui.NewSignal(false)
}

func reelPresets(language string) []calendar.DateReelPreset {
	today := demoReelToday()
	loc := today.Location()
	return []calendar.DateReelPreset{
		{ID: "evening", Label: reelCopy(language, "PresetEvening"), Time: time.Date(2026, time.November, 12, 18, 0, 0, 0, loc)},
		{ID: "tomorrow", Label: reelCopy(language, "PresetTomorrow"), Time: time.Date(2026, time.November, 13, 9, 0, 0, 0, loc)},
		{ID: "monday", Label: reelCopy(language, "PresetMonday"), Time: time.Date(2026, time.November, 16, 9, 30, 0, 0, loc)},
	}
}

func renderDateReelForm(index int, d *dateReelDemo, compact bool) {
	c := ui.Current()
	d.init(index)
	lang := c.Locale()
	today := demoReelToday()
	o := calendar.DateReelOptions{
		Label:        prop.Str(reelCopy(lang, fmt.Sprintf("Title%d", index))),
		Title:        prop.Str(reelCopy(lang, "Eyebrow0")),
		Today:        func() time.Time { return today },
		Layout:       calendar.DateReelRelative,
		ConfirmLabel: prop.Str(reelCopy(lang, "Confirm0")),
		ShowCancel:   index < 2,
		ReadOnly:     d.ReadOnly.Get,
	}
	placeholder := "Placeholder"
	switch index {
	case 1:
		o.Layout = calendar.DateReelCalendar
		o.Title = prop.Str(reelCopy(lang, "Eyebrow1"))
		o.ConfirmLabel = prop.Str(reelCopy(lang, "Confirm1"))
		o.Constraints = func() calendar.DateConstraints {
			return calendar.DateConstraints{
				Min: time.Date(2024, time.January, 1, 0, 0, 0, 0, today.Location()),
				Max: time.Date(2030, time.December, 31, 0, 0, 0, 0, today.Location()),
			}
		}
	case 3:
		o.Layout = calendar.DateReelTime
		o.Title = prop.Str(reelCopy(lang, "Eyebrow3"))
		o.ConfirmLabel = prop.Str(reelCopy(lang, "Confirm3"))
		placeholder = "TimePlaceholder"
		o.Presets = func() []calendar.DateReelPreset {
			return []calendar.DateReelPreset{
				{ID: "morning", Label: reelCopy(lang, "Morning"), Time: today},
				{ID: "noon", Label: reelCopy(lang, "Noon"), Time: today.Add(3 * time.Hour)},
				{ID: "evening", Label: reelCopy(lang, "Evening"), Time: today.Add(9 * time.Hour)},
			}
		}
	default:
		o.Presets = func() []calendar.DateReelPreset { return reelPresets(lang) }
	}
	renderControl := func(align style.Alignment, fill bool) {
		attrs := []style.Attr{style.MinWidth(0), style.Align(align)}
		if fill {
			attrs = append(attrs, style.Width(style.Fill))
		}
		galleryWithReduced(d.ReduceMotion, func() {
			ui.DynamicOn(func() uint32 {
				clk := uint32(calendar.DateReelClock12)
				if d.TwentyFour.Get() {
					clk = uint32(calendar.DateReelClock24)
				}
				return (clk << 16) | uint32(d.MinuteStep.Get()&0xffff)
			}, func(packed uint32) {
				opts := o
				opts.Clock = calendar.DateReelClock(packed >> 16)
				opts.MinuteStep = int(packed & 0xffff)
				if index < 2 {
					calendar.DateReel(&d.Inline, d.Moment, opts).Disabled(d.Disabled.Get)
				} else {
					calendar.DateReelPicker(&d.Field, d.Moment, calendar.DateReelPickerOptions{
						DateReelOptions: opts, Placeholder: prop.Str(reelCopy(lang, placeholder)), Clearable: true,
					}).Disabled(d.Disabled.Get)
				}
			})
		}, attrs...)
	}
	renderCommitted := func() {
		tok := theme.TokensOf()
		ui.Text(func() string {
			moment := d.Moment.Get()
			if moment.IsZero() {
				return reelCopy(lang, "CommittedEmpty")
			}
			var value string
			if index == 3 {
				hc, skeleton := 12, "hm"
				if d.TwentyFour.Get() {
					hc, skeleton = 24, "Hm"
				}
				value = i18n.FormatDate(lang, moment, i18n.DateOptions{Skeleton: skeleton, HourCycle: hc})
			} else {
				value = moment.Format("2006-01-02 15:04 -07:00")
			}
			return reelCopy(lang, "Committed", map[string]any{"value": value})
		}).Role(ui.RoleStatus).Style(paintutil.CaptionSize(tok), style.FontFeatures("tnum"), style.TextColor(style.Palette.TextMuted))
	}
	if index < 2 {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(theme.SpaceControl)).Children(func() {
			renderControl(style.Center, true)
			if !compact {
				renderCommitted()
			}
		})
		return
	}
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center)).Children(func() {
		ui.Column().Style(style.MinWidth(0), style.MaxWidth(style.Fill), style.Align(style.Start), style.Gap(theme.SpaceControl)).Children(func() {
			renderControl(style.Start, false)
			if !compact {
				renderCommitted()
			}
		})
	})
}

func (s *State) dateReelSections(index int) documentDetail {
	slots := &s.DateReels.Forms
	if s.Browser.ModuleStageOnly {
		slots = &s.DateReels.Modules
	}
	d := slots.at(index)
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: reelCopy(s.locale, fmt.Sprintf("Title%d", index)),
			Preview: func(_ float32) {
				renderDateReelForm(index, d, false)
			},
			Settings: func() {
				c := ui.Current()
				ui.Column().Style(style.Gap(10)).Children(func() {
					ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl)).Children(func() {
						checkbox.Checkbox(d.TwentyFour, checkbox.Options{Label: func() string { return reelCopy(c.Locale(), "Clock24") }})
						checkbox.Checkbox(d.Disabled, checkbox.Options{Label: func() string { return reelCopy(c.Locale(), "Disabled") }})
						checkbox.Checkbox(d.ReadOnly, checkbox.Options{Label: func() string { return reelCopy(c.Locale(), "ReadOnly") }})
						checkbox.Checkbox(d.ReduceMotion, checkbox.Options{Label: func() string { return reelCopy(c.Locale(), "ReduceMotion") }})
					})
					ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(8)).Children(func() {
						tok := theme.TokensOf()
						ui.Text(reelCopy(c.Locale(), "StepLabel")).Style(paintutil.CaptionSize(tok), style.TextColor(style.Palette.TextMuted))
						for _, step := range []int{1, 5, 15, 20, 30} {
							step := step
							selected := func() bool { return d.MinuteStep.Get() == step }
							ui.DynamicOn(func() button.Variant {
								if selected() {
									return button.Neutral
								}
								return button.Quiet
							}, func(v button.Variant) {
								button.Button(fmt.Sprintf("%dm", step), button.Options{Style: button.Style{
									Size:    button.Small,
									Variant: v,
								}}).AccessSelected(selected).OnClick(func() { d.MinuteStep.Set(step) })
							})
						}
					})
				})
			},
		}},
		Code: compiledExample(dateReelCodes[index]),
	}
}

func dateReelCatalogEntry(index int) CatalogEntry {
	id := dateReelIDs[index]
	keyBase := "catalog_date_reel_schedule"
	switch index {
	case 1:
		keyBase = "catalog_date_reel_calendar"
	case 2:
		keyBase = "catalog_date_reel_picker"
	case 3:
		keyBase = "catalog_date_reel_time"
	}
	return CatalogEntry{
		ID:               id,
		Index:            dateReelCatalogIndex(index),
		Name:             galleryText("zh-Hans", keyBase+"_name"),
		ShortName:        galleryText("zh-Hans", keyBase+"_short"),
		Purpose:          galleryText("zh-Hans", keyBase+"_purpose"),
		NavigationGroup:  "专业组件",
		NavigationModule: "日期与时间",
		Category:         "输入与选择",
		Topic:            "date-reel", Guide: "date-reel",
		sourceFile:  "date_reel.go",
		Measure:     MeasureReading,
		LivePreview: index >= 2,
		frame:       scrollFrame,
		sections:    func(s *State) documentDetail { return s.dateReelSections(index) },
	}
}

func dateReelCatalogIndex(index int) int {
	if index == 3 {
		return 468
	}
	return 456 + index
}

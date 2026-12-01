package gallery

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var dateReelIDs = []string{"date-reel-schedule", "date-reel-calendar", "date-reel-picker", "date-reel-time"}
var dateReelCodes = []string{"DateReel-01", "DateReel-02", "DateReel-03", "DateReel-04"}
var dateReelEnglish = []string{"Schedule Date Reel", "Calendar Date-Time Reel", "Date-Time Wheel Picker", "Time Reel Picker"}

func dateReelIndex(id string) int { return slices.Index(dateReelIDs, id) }
func reelCopy(language, key string, args ...map[string]any) string {
	return galleryText(language, "reel"+key, args...)
}

type dateReelCodeKey struct {
	Index                            int
	Language                         string
	TwentyFour                       bool
	MinuteStep                       int
	Disabled, ReadOnly, ReduceMotion bool
}

type dateReelDemo struct {
	initialized                      bool
	Inline                           calendar.DateReelState
	Field                            calendar.DateReelFieldState
	Moment                           time.Time
	TwentyFour                       bool
	MinuteStep                       int
	Disabled, ReadOnly, ReduceMotion bool
	code                             exampleCodeCache[dateReelCodeKey]
}

type dateReelFamily struct{ Forms, Previews, Modules [4]dateReelDemo }

func demoReelToday() time.Time {
	return time.Date(2026, time.November, 12, 9, 0, 0, 0, time.FixedZone("UTC+08", 8*3600))
}

func (d *dateReelDemo) init(index int) {
	if d.initialized {
		return
	}
	d.initialized = true
	today := demoReelToday()
	d.MinuteStep = 5
	switch index {
	case 0:
		d.Moment = today.AddDate(0, 0, 1) // Tomorrow 09:00
		d.TwentyFour = false
	case 1:
		d.Moment = time.Date(2026, time.January, 31, 14, 30, 0, 0, today.Location())
		d.TwentyFour = true
	case 2, 3:
		d.Moment = today.AddDate(0, 0, 1)
		d.TwentyFour = false
	}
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

func renderDateReelForm(c *ui.Context, index int, d *dateReelDemo, compact bool) {
	d.init(index)
	lang := c.Locale()
	today := demoReelToday()
	clock := calendar.DateReelClock12
	if d.TwentyFour {
		clock = calendar.DateReelClock24
	}
	step := d.MinuteStep
	if step <= 0 {
		step = 5
	}

	ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(12).Children(func() {
		c.Key("control")
		switch index {
		case 0:
			calendar.DateReel(c, &d.Inline, &d.Moment, calendar.DateReelOptions{
				Label:        reelCopy(lang, "Title0"),
				Title:        reelCopy(lang, "Eyebrow0"),
				Today:        today,
				Layout:       calendar.DateReelRelative,
				Clock:        clock,
				MinuteStep:   step,
				Presets:      reelPresets(lang),
				ConfirmLabel: reelCopy(lang, "Confirm0"),
				ShowCancel:   true,
				Disabled:     d.Disabled,
				ReadOnly:     d.ReadOnly,
				ReduceMotion: d.ReduceMotion,
			})
		case 1:
			calendar.DateReel(c, &d.Inline, &d.Moment, calendar.DateReelOptions{
				Label:        reelCopy(lang, "Title1"),
				Title:        reelCopy(lang, "Eyebrow1"),
				Today:        today,
				Layout:       calendar.DateReelCalendar,
				Clock:        clock,
				MinuteStep:   step,
				Constraints:  calendar.DateConstraints{Min: time.Date(2024, time.January, 1, 0, 0, 0, 0, today.Location()), Max: time.Date(2030, time.December, 31, 0, 0, 0, 0, today.Location())},
				ConfirmLabel: reelCopy(lang, "Confirm1"),
				ShowCancel:   true,
				Disabled:     d.Disabled,
				ReadOnly:     d.ReadOnly,
				ReduceMotion: d.ReduceMotion,
			})
		default:
			layout := calendar.DateReelRelative
			title, eyebrow, placeholder, confirm := "Title2", "Eyebrow0", "Placeholder", "Confirm0"
			presets := reelPresets(lang)
			if index == 3 {
				layout = calendar.DateReelTime
				title, eyebrow, placeholder, confirm = "Title3", "Eyebrow3", "TimePlaceholder", "Confirm3"
				presets = []calendar.DateReelPreset{
					{ID: "morning", Label: reelCopy(lang, "Morning"), Time: today},
					{ID: "noon", Label: reelCopy(lang, "Noon"), Time: today.Add(3 * time.Hour)},
					{ID: "evening", Label: reelCopy(lang, "Evening"), Time: today.Add(9 * time.Hour)},
				}
			}
			calendar.DateReelPicker(c, &d.Field, &d.Moment, calendar.DateReelPickerOptions{
				DateReelOptions: calendar.DateReelOptions{
					Label:        reelCopy(lang, title),
					Title:        reelCopy(lang, eyebrow),
					Today:        today,
					Layout:       layout,
					Clock:        clock,
					MinuteStep:   step,
					Presets:      presets,
					ConfirmLabel: reelCopy(lang, confirm),
					Disabled:     d.Disabled,
					ReadOnly:     d.ReadOnly,
					ReduceMotion: d.ReduceMotion,
				},
				Placeholder: reelCopy(lang, placeholder),
				Clearable:   true,
			})
		}

		if !compact {
			status := reelCopy(lang, "CommittedEmpty")
			if !d.Moment.IsZero() {
				status = reelCopy(lang, "Committed", map[string]any{"value": func() string {
					if index == 3 {
						hc, skeleton := 12, "hm"
						if d.TwentyFour {
							hc, skeleton = 24, "Hm"
						}
						return i18n.FormatDate(lang, d.Moment, i18n.DateOptions{Skeleton: skeleton, HourCycle: hc})
					}
					return d.Moment.Format("2006-01-02 15:04 -07:00")
				}()})
			}
			ui.Text(c, status).
				Role(ui.RoleStatus).
				FontSize(theme.TokensOf(c).Typography.Caption).
				FontFeatures("tnum").
				TextColor(c.Theme().TextMuted)
		}
	})
}

func (d *dateReelDemo) source(index int, language string) string {
	d.init(index)
	key := dateReelCodeKey{
		Index:        index,
		Language:     language,
		TwentyFour:   d.TwentyFour,
		MinuteStep:   d.MinuteStep,
		Disabled:     d.Disabled,
		ReadOnly:     d.ReadOnly,
		ReduceMotion: d.ReduceMotion,
	}
	return d.code.get(key, func() string { return d.buildSource(index, language) })
}

func (d *dateReelDemo) buildSource(index int, language string) string {

	clockExpr := "calendar.DateReelClock12"
	if d.TwentyFour {
		clockExpr = "calendar.DateReelClock24"
	}
	step := d.MinuteStep
	if step <= 0 {
		step = 5
	}

	if index == 3 {
		return fmt.Sprintf(`import (
    "time"

    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/calendar"
)

type TimeReelExample struct {
    Field calendar.DateReelFieldState
    Reminder time.Time
    Today time.Time
}

func (m *TimeReelExample) View(c *ui.Context) {
    if m.Today.IsZero() {
        m.Today = time.Date(2026, time.November, 12, 9, 0, 0, 0, time.FixedZone("UTC+08", 8*3600))
        m.Reminder = m.Today.AddDate(0, 0, 1)
    }
    c.Key("reminder-time")
    calendar.DateReelPicker(c, &m.Field, &m.Reminder, calendar.DateReelPickerOptions{
        DateReelOptions: calendar.DateReelOptions{
            Label: %q,
            Title: %q,
            Today: m.Today,
            Layout: calendar.DateReelTime,
            Clock: %s,
            MinuteStep: %d,
            Presets: []calendar.DateReelPreset{
                {ID: "morning", Label: %q, Time: m.Today},
                {ID: "noon", Label: %q, Time: m.Today.Add(3*time.Hour)},
                {ID: "evening", Label: %q, Time: m.Today.Add(9*time.Hour)},
            },
            ConfirmLabel: %q,
            Disabled: %t,
            ReadOnly: %t,
            ReduceMotion: %t,
        },
        Placeholder: %q,
        Clearable: true,
    })
}
`, reelCopy(language, "Title3"), reelCopy(language, "Eyebrow3"), clockExpr, step,
			reelCopy(language, "Morning"), reelCopy(language, "Noon"), reelCopy(language, "Evening"),
			reelCopy(language, "Confirm3"), d.Disabled, d.ReadOnly, d.ReduceMotion, reelCopy(language, "TimePlaceholder"))
	}

	switch index {
	case 0:
		return fmt.Sprintf(`import (
    "time"

    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/calendar"
)

type DateReelExample struct {
    Reel      calendar.DateReelState
    Scheduled time.Time
    Today     time.Time
}

func (m *DateReelExample) ensureInit() {
    if m.Today.IsZero() {
        loc := time.FixedZone("UTC+08", 8*3600)
        m.Today = time.Date(2026, time.November, 12, 9, 0, 0, 0, loc)
        m.Scheduled = m.Today.AddDate(0, 0, 1)
    }
}

func (m *DateReelExample) View(c *ui.Context) {
    m.ensureInit()
    loc := m.Today.Location()
    c.Key("schedule-reel")
    calendar.DateReel(c, &m.Reel, &m.Scheduled, calendar.DateReelOptions{
        Label: %q,
        Title: %q,
        Today: m.Today,
        Layout: calendar.DateReelRelative,
        Clock: %s,
        MinuteStep: %d,
        Presets: []calendar.DateReelPreset{
            {ID: "evening", Label: %q, Time: time.Date(2026, time.November, 12, 18, 0, 0, 0, loc)},
            {ID: "tomorrow", Label: %q, Time: time.Date(2026, time.November, 13, 9, 0, 0, 0, loc)},
            {ID: "monday", Label: %q, Time: time.Date(2026, time.November, 16, 9, 30, 0, 0, loc)},
        },
        ConfirmLabel: %q,
        ShowCancel: true,
        Disabled: %t,
        ReadOnly: %t,
        ReduceMotion: %t,
    })
}
`, reelCopy(language, "Title0"), reelCopy(language, "Eyebrow0"), clockExpr, step,
			reelCopy(language, "PresetEvening"), reelCopy(language, "PresetTomorrow"), reelCopy(language, "PresetMonday"),
			reelCopy(language, "Confirm0"), d.Disabled, d.ReadOnly, d.ReduceMotion)

	case 1:
		return fmt.Sprintf(`import (
    "time"

    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/calendar"
)

type DateReelExample struct {
    Reel     calendar.DateReelState
    Deadline time.Time
    Today    time.Time
}

func (m *DateReelExample) ensureInit() {
    if m.Today.IsZero() {
        loc := time.FixedZone("UTC+08", 8*3600)
        m.Today = time.Date(2026, time.November, 12, 9, 0, 0, 0, loc)
        m.Deadline = time.Date(2026, time.January, 31, 14, 30, 0, 0, loc)
    }
}

func (m *DateReelExample) View(c *ui.Context) {
    m.ensureInit()
    loc := m.Today.Location()
    c.Key("calendar-reel")
    calendar.DateReel(c, &m.Reel, &m.Deadline, calendar.DateReelOptions{
        Label: %q,
        Title: %q,
        Today: m.Today,
        Layout: calendar.DateReelCalendar,
        Clock: %s,
        MinuteStep: %d,
        Constraints: calendar.DateConstraints{
            Min: time.Date(2024, time.January, 1, 0, 0, 0, 0, loc),
            Max: time.Date(2030, time.December, 31, 0, 0, 0, 0, loc),
        },
        ConfirmLabel: %q,
        ShowCancel: true,
        Disabled: %t,
        ReadOnly: %t,
        ReduceMotion: %t,
    })
}
`, reelCopy(language, "Title1"), reelCopy(language, "Eyebrow1"), clockExpr, step,
			reelCopy(language, "Confirm1"), d.Disabled, d.ReadOnly, d.ReduceMotion)

	default:
		return fmt.Sprintf(`import (
    "time"

    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/calendar"
)

type DateReelExample struct {
    Field     calendar.DateReelFieldState
    PublishAt time.Time
    Today     time.Time
}

func (m *DateReelExample) ensureInit() {
    if m.Today.IsZero() {
        loc := time.FixedZone("UTC+08", 8*3600)
        m.Today = time.Date(2026, time.November, 12, 9, 0, 0, 0, loc)
        m.PublishAt = m.Today.AddDate(0, 0, 1)
    }
}

func (m *DateReelExample) View(c *ui.Context) {
    m.ensureInit()
    loc := m.Today.Location()
    c.Key("publish-at")
    calendar.DateReelPicker(c, &m.Field, &m.PublishAt, calendar.DateReelPickerOptions{
        DateReelOptions: calendar.DateReelOptions{
            Label: %q,
            Title: %q,
            Today: m.Today,
            Layout: calendar.DateReelRelative,
            Clock: %s,
            MinuteStep: %d,
            Presets: []calendar.DateReelPreset{
                {ID: "evening", Label: %q, Time: time.Date(2026, time.November, 12, 18, 0, 0, 0, loc)},
                {ID: "tomorrow", Label: %q, Time: time.Date(2026, time.November, 13, 9, 0, 0, 0, loc)},
                {ID: "monday", Label: %q, Time: time.Date(2026, time.November, 16, 9, 30, 0, 0, loc)},
            },
            ConfirmLabel: %q,
            Disabled: %t,
            ReadOnly: %t,
            ReduceMotion: %t,
        },
        Placeholder: %q,
        Clearable: true,
    })
}
`, reelCopy(language, "Title2"), reelCopy(language, "Eyebrow0"), clockExpr, step,
			reelCopy(language, "PresetEvening"), reelCopy(language, "PresetTomorrow"), reelCopy(language, "PresetMonday"),
			reelCopy(language, "Confirm0"), d.Disabled, d.ReadOnly, d.ReduceMotion, reelCopy(language, "Placeholder"))
	}
}

func (s *State) dateReelSections(index int) []documentSection {
	d := &s.DateReels.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.DateReels.Modules[index]
	}
	d.init(index)
	return []documentSection{
		{
			ID:    "usage",
			Title: reelCopy(s.locale, fmt.Sprintf("Title%d", index)),
			Body: func(c *ui.Context, _ float32) {
				if !s.Browser.ModuleStageOnly {
					ui.Text(c, reelCopy(c.Locale(), fmt.Sprintf("Desc%d", index))).
						FontSize(theme.TokensOf(c).Typography.Body).
						LineHeight(1.6).
						TextColor(theme.TokensOf(c).Text.Secondary)
				}
				code := ""
				if !s.Browser.ModuleStageOnly {
					code = d.source(index, c.Locale())
				}
				s.documentExample(c, documentExampleOptions{
					ID:      dateReelIDs[index],
					Label:   reelCopy(c.Locale(), fmt.Sprintf("Title%d", index)),
					Code:    code,
					Preview: func() { renderDateReelForm(c, index, d, false) },
					Settings: func() {
						ui.Column(c).Gap(10).Children(func() {
							ui.Row(c).Wrap().Gap(theme.SpaceControl).Children(func() {
								c.Key("clock24")
								checkbox.Checkbox(c, &d.TwentyFour, checkbox.Options{Label: reelCopy(c.Locale(), "Clock24")})
								c.Key("disabled")
								checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: reelCopy(c.Locale(), "Disabled")})
								c.Key("readonly")
								checkbox.Checkbox(c, &d.ReadOnly, checkbox.Options{Label: reelCopy(c.Locale(), "ReadOnly")})
								c.Key("reduced")
								checkbox.Checkbox(c, &d.ReduceMotion, checkbox.Options{Label: reelCopy(c.Locale(), "ReduceMotion")})
							})
							ui.Row(c).Wrap().AlignItems(ui.Center).Gap(8).Children(func() {
								ui.Text(c, reelCopy(c.Locale(), "StepLabel")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
								for _, step := range []int{1, 5, 15, 20, 30} {
									stepVal := step
									c.Key(stepVal)
									variant := button.Quiet
									if d.MinuteStep == stepVal {
										variant = button.Neutral
									}
									button.StyleButton(c, ui.Button(c, fmt.Sprintf("%dm", stepVal)), button.Style{
										Size:    button.Small,
										Variant: variant,
									}).AccessSelected(d.MinuteStep == stepVal).OnClick(func() {
										d.MinuteStep = stepVal
									})
								}
							})
						})
					},
				})
			},
		},
		{
			ID:    "contract",
			Title: reelCopy(s.locale, "ContractTitle"),
			Body: func(c *ui.Context, _ float32) {
				ui.Text(c, reelCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
			},
		},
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
		Topic:            "date-reel",
		sourceFile:       "date_reel.go",
		Measure:          MeasureReading,
		LivePreview:      index >= 2,
		frame:            scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.dateReelSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		},
		sections: func(s *State) []documentSection { return s.dateReelSections(index) },
	}
}

func dateReelCatalogIndex(index int) int {
	if index == 3 {
		return 468
	}
	return 456 + index
}

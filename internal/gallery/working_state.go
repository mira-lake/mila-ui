package gallery

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/working"
)

const workingStateID = "working-state-definitions"

func stateCopy(locale, key string) string { return galleryText(locale, "workingState"+key) }

type workingStateRow struct {
	key          string
	exec         working.ExecutionState
	disconnected bool
	terminal     bool
	code         string
	ids          []string
}

func workingStateReadings(locale, elapsed, total, speed, quality string) []working.Metric {
	return []working.Metric{
		{ID: "elapsed", Label: galleryText(locale, "workingMetric3"), Value: elapsed, Known: true, Quality: quality},
		{ID: "total", Label: galleryText(locale, "workingMetric4"), Value: total, Known: true, Quality: quality},
		{ID: "speed", Label: galleryText(locale, "workingMetric5"), Value: speed, Unit: "Token/s", Known: speed != "", Missing: "—", Quality: quality},
	}
}

var workingExecutionRows = []workingStateRow{
	{key: "Working", exec: working.ExecutionWorking, code: "ExecutionWorking"},
	{key: "Thinking", exec: working.ExecutionThinking, code: "ExecutionThinking"},
	{key: "Waiting", exec: working.ExecutionWaiting, code: "ExecutionWaiting"},
	{key: "Completed", exec: working.ExecutionCompleted, terminal: true, code: "ExecutionCompleted", ids: []string{"elapsed", "total"}},
	{key: "Stopped", exec: working.ExecutionStopped, terminal: true, code: "ExecutionStopped", ids: []string{"elapsed", "total"}},
	{key: "Failed", exec: working.ExecutionFailed, terminal: true, code: "ExecutionFailed", ids: []string{"elapsed", "total"}},
	{key: "Paused", exec: working.ExecutionPaused, code: "ExecutionPaused", ids: []string{"elapsed", "total"}},
	{key: "Ready", exec: working.ExecutionReady, code: "ExecutionReady"},
}

func workingStateRowMetrics(locale string, item workingStateRow) ([]working.Metric, []string) {
	switch item.key {
	case "Completed":
		return workingStateReadings(locale, "18.4s", "12.4k", "46", ""), item.ids
	case "Stopped":
		return workingStateReadings(locale, "6.2s", "3.8k", "39", ""), item.ids
	case "Failed":
		return workingStateReadings(locale, "4.1s", "1.9k", "", ""), item.ids
	case "Paused":
		return workingStateReadings(locale, "11.2s", "6.4k", "42", ""), item.ids
	case "Disconnected":
		return workingStateReadings(locale, "9.6s", "8.2k", "41", galleryText(locale, "workingStale")), []string{"elapsed", "total"}
	default:
		return nil, nil
	}
}

func (s *State) workingStateWide(width float32) func() bool {
	read := s.previewWidth(width)
	return func() bool { return read() >= 680 }
}

func renderWorkingStateItem(item workingStateRow, wide func() bool, last bool) {
	c := ui.Current()
	tok := theme.TokensOf()
	ref := working.MetricsRef{Round: "4", Window: "working-state-" + item.key}
	metrics, ids := workingStateRowMetrics(c.Locale(), item)
	opts := working.BarOptions{
		Visible:         true,
		Execution:       item.exec,
		Disconnected:    item.disconnected,
		AnimateActivity: true,
		MetricsOptions: working.MetricsOptions{
			Slot: ref,
			IDs:  ids,
			Snapshot: working.MetricsSnapshot{
				Ref:      ref,
				Terminal: item.terminal,
				Outcome:  stateCopy(c.Locale(), item.key),
				Metrics:  metrics,
			},
		},
	}
	bar := func() {
		ui.Column().Style(style.MinWidth(0), style.Dynamic(func() style.Attr {
			if wide() {
				return style.Of(style.Width(316), style.NoShrink(true))
			}
			return style.Width(style.Fill)
		})).Children(func() { working.WorkingBar(opts) })
	}
	copyBlock := func() {
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(3)).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(8)).Children(func() {
				ui.Text(stateCopy(c.Locale(), item.key)).Style(style.FontSize(func() float32 { return tok.Get().Typography.Body }), style.FontWeight(600), style.SingleLine(true))
				if item.code != "" {
					ui.Text(item.code).Style(style.FontSize(func() float32 { return tok.Get().Typography.Micro }), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
				}
			})
			ui.Text(stateCopy(c.Locale(), item.key+"Meaning")).Style(style.FontSize(func() float32 { return tok.Get().Typography.Body }), style.LineHeight(1.5))
			ui.Text(stateCopy(c.Locale(), item.key+"Visual")).Style(style.FontSize(func() float32 { return tok.Get().Typography.Caption }), style.TextColor(style.Palette.TextMuted), style.LineHeight(1.45))
		})
	}
	row := ui.Column().Key(item.key).Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(10, 0))
	if !last {
		row.Style(style.BorderWidth(0, 0, 1, 0), style.BorderColor(style.Palette.Border.Alpha(.55)))
	}
	row.Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Dynamic(func() style.Attr {
			if wide() {
				return style.Of(style.Direction(style.Horizontal), style.Align(style.Center), style.Gap(16))
			}
			return style.Of(style.Direction(style.Vertical), style.Align(style.Stretch), style.Gap(8))
		})).Children(func() {
			bar()
			copyBlock()
		})
	})
}

func renderWorkingStateDirectory(wide func() bool) {
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
		for i, item := range workingExecutionRows {
			renderWorkingStateItem(item, wide, i == len(workingExecutionRows)-1)
		}
	})
}

func renderWorkingDefinitions() {
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6)).Children(func() {
		for _, item := range []workingStateRow{
			workingExecutionRows[0], // Working
			workingExecutionRows[2], // Waiting
			workingExecutionRows[5], // Failed
		} {
			ref := working.MetricsRef{Round: "thumb", Window: "working-state-thumb-" + item.key}
			working.WorkingBar(working.BarOptions{
				Visible:         true,
				Execution:       item.exec,
				AnimateActivity: true,
				ReduceMotion:    true,
				MetricsOptions:  working.MetricsOptions{Slot: ref, Snapshot: working.MetricsSnapshot{Ref: ref, Terminal: item.terminal}},
			}).Key(item.key)
		}
	})
}

func (s *State) workingStateSections() documentDetail {
	stages := []documentStage{{
		ID:    "execution",
		Title: stateCopy(s.locale, "Execution"),
		Preview: func(width float32) {
			renderWorkingStateDirectory(s.workingStateWide(width))
		},
	}}
	if !s.Browser.ModuleStageOnly {
		stages = append(stages, documentStage{
			ID:          "connection",
			Title:       stateCopy(s.locale, "Connection"),
			DirectStage: true,
			Preview: func(width float32) {
				c := ui.Current()
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceControl)).Children(func() {
					tok := theme.TokensOf()
					ui.Column().Style(
						style.Width(style.Fill), style.MinWidth(0), style.Padding(4, 14),
						style.Radius(func() float32 { return tok.Get().Radius.Panel }),
						style.BorderWidth(1), style.BorderColor(style.Palette.Border),
						style.Background(func() style.Color {
							t := c.Theme()
							return t.Surface.Mix(t.Background, .55)
						}),
					).Children(func() {
						renderWorkingStateItem(workingStateRow{
							key: "Disconnected", exec: working.ExecutionWorking, disconnected: true, code: "Disconnected: true",
						}, s.workingStateWide(width), true)
					})
					descriptions.Descriptions(descriptions.Options{Label: stateCopy(c.Locale(), "Connection"), Compact: true, LabelWidth: 116, Items: []descriptions.DescriptionItem{
						{ID: "round", Label: stateCopy(c.Locale(), "Round"), Value: stateCopy(c.Locale(), "RoundMeaning"), Detail: stateCopy(c.Locale(), "RoundVisual")},
					}})
				})
			},
			Settings: func() {
				c := ui.Current()
				button.Button(stateCopy(c.Locale(), "OpenExample"), button.Options{Style: button.Style{Size: button.Small, Variant: button.Quiet}}).OnClick(func() {
					s.openNavCatalogCode("Working-02")
				})
			},
		})
	}
	return documentDetail{
		Stages: stages,
		Code: `// WorkingBar derives the face, ink and cadence from the observed execution.
observedExecution := ui.NewSignal(working.ExecutionWorking)
working.WorkingBar(func() working.BarOptions {
    return working.BarOptions{
        Visible:         true,
        Execution:       observedExecution.Get(),
        AnimateActivity: true,
    }
})`,
	}
}

func workingStateCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 250, ID: workingStateID, Name: stateCopy("zh-Hans", "Name"), ShortName: stateCopy("zh-Hans", "Name"), Purpose: stateCopy("zh-Hans", "Purpose"), NavigationGroup: "视觉标准", NavigationModule: "状态定义", Category: "反馈与状态", Topic: "working-state", Guide: "working", sourceFile: "working_state.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, size demoSize) {
			s.renderDocumentDetail(s.workingStateSections(), size.ContentWidth)
		}, sections: func(s *State) documentDetail { return s.workingStateSections() },
	}
}

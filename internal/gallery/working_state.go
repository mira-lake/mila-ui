package gallery

import (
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

func renderWorkingStateItem(c *ui.Context, item workingStateRow, width float32, last bool) {
	c.Key(item.key)
	ref := working.MetricsRef{Round: "4", Window: "working-state-" + item.key}
	metrics, ids := workingStateRowMetrics(c.Locale(), item)
	opts := working.WorkingBarOptions{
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
		box := ui.Column(c).MinWidth(0)
		if width >= 680 {
			box.Width(316).Shrink(0)
		} else {
			box.FillWidth()
		}
		box.Children(func() { working.WorkingBar(c, opts) })
	}
	copyBlock := func() {
		ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, stateCopy(c.Locale(), item.key)).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(600).SingleLine()
				if item.code != "" {
					ui.Text(c, item.code).FontSize(11).TextColor(c.Theme().TextMuted).SingleLine()
				}
			})
			ui.Text(c, stateCopy(c.Locale(), item.key+"Meaning")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.5)
			ui.Text(c, stateCopy(c.Locale(), item.key+"Visual")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted).LineHeight(1.45)
		})
	}
	row := ui.Column(c).FillWidth().MinWidth(0).Padding(10, 0)
	if !last {
		row.BorderWidth(0, 0, 1, 0).BorderColor(c.Theme().Border.Alpha(.55))
	}
	row.Children(func() {
		if width >= 680 {
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(16).Children(func() {
				bar()
				copyBlock()
			})
		} else {
			ui.Column(c).FillWidth().MinWidth(0).Gap(8).Children(func() {
				bar()
				copyBlock()
			})
		}
	})
}

func renderWorkingStateDirectory(c *ui.Context, width float32) {
	ui.Column(c).FillWidth().MinWidth(0).Children(func() {
		for i, item := range workingExecutionRows {
			renderWorkingStateItem(c, item, width, i == len(workingExecutionRows)-1)
		}
	})
}

func renderWorkingDefinitions(c *ui.Context) {
	ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
		for _, item := range []workingStateRow{
			workingExecutionRows[0], // Working
			workingExecutionRows[2], // Waiting
			workingExecutionRows[5], // Failed
		} {
			c.Key(item.key)
			ref := working.MetricsRef{Round: "thumb", Window: "working-state-thumb-" + item.key}
			working.WorkingBar(c, working.WorkingBarOptions{
				Visible:         true,
				Execution:       item.exec,
				AnimateActivity: true,
				ReduceMotion:    true,
				MetricsOptions:  working.MetricsOptions{Slot: ref, Snapshot: working.MetricsSnapshot{Ref: ref, Terminal: item.terminal}},
			})
		}
	})
}

func (s *State) workingStateSections() []documentSection {
	return []documentSection{
		{ID: "execution", Title: stateCopy(s.locale, "Execution"), Body: func(c *ui.Context, width float32) {
			s.documentExample(c, documentExampleOptions{
				ID:    "working-state-legend",
				Label: stateCopy(c.Locale(), "Execution"),
				Code:  "// Supply observed Execution; WorkingBar derives face, ink and wave cadence.\nworking.WorkingBar(c, working.WorkingBarOptions{\n    Visible:         true,\n    Execution:       observedExecution,\n    AnimateActivity: true,\n})",
				Preview: func() {
					renderWorkingStateDirectory(c, width)
				},
			})
		}},
		{ID: "connection", Title: stateCopy(s.locale, "Connection"), Body: func(c *ui.Context, width float32) {
			ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).Children(func() {
				ui.Column(c).FillWidth().MinWidth(0).Padding(4, 14).Radius(theme.TokensOf(c).Radius.Panel).Border(1, c.Theme().Border).Background(c.Theme().Surface.Mix(c.Theme().Background, .55)).Children(func() {
					renderWorkingStateItem(c, workingStateRow{
						key: "Disconnected", exec: working.ExecutionWorking, disconnected: true, code: "Disconnected: true",
					}, width, true)
				})
				descriptions.Descriptions(c, descriptions.Options{Label: stateCopy(c.Locale(), "Connection"), Compact: true, LabelWidth: 116, Items: []descriptions.DescriptionItem{
					{ID: "round", Label: stateCopy(c.Locale(), "Round"), Value: stateCopy(c.Locale(), "RoundMeaning"), Detail: stateCopy(c.Locale(), "RoundVisual")},
				}})
			})
		}},
		{ID: "flow", Title: stateCopy(s.locale, "Flow"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, stateCopy(c.Locale(), "FlowExample")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
			button.Button(c, stateCopy(c.Locale(), "OpenExample"), button.Options{Style: button.Style{Size: button.Small, Variant: button.Quiet}}).OnClick(func() {
				s.Page, s.Mode = workingBarCatalogEntry(5).Index, ""
			})
		}},
	}
}

func workingStateCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 250, ID: workingStateID, Name: stateCopy("zh-Hans", "Name"), ShortName: stateCopy("zh-Hans", "Name"), Purpose: stateCopy("zh-Hans", "Purpose"), NavigationGroup: "视觉标准", NavigationModule: "状态定义", Category: "反馈与状态", Topic: "working-state", sourceFile: "working_state.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.workingStateSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		}, sections: func(s *State) []documentSection { return s.workingStateSections() },
	}
}

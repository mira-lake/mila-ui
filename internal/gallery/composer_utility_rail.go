package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/x/meter"
	"github.com/mira-lake/mila-ui/x/taskmonitor"
)

const composerUtilityRailID = "composer-utility-rail"

type composerUtilityRailEntry struct {
	ID   string
	Mode string // "off", "auto", "always"
}

type composerUtilityRailDemo struct {
	Composer composer.State
	Context  *meter.ContextCapacityState
	composerTopTray
	composerExecutionSettings
	Seeded bool
}

func (d *composerUtilityRailDemo) close() {
	d.Composer.Close()
	d.composerTopTray.close()
	if d.Context != nil {
		d.Context.Dismiss()
	}
}

func composerRailCopy(language, key string) string {
	return galleryText(language, "composerRail"+key)
}

func (d *composerUtilityRailDemo) seed(locale string) {
	if d.Seeded {
		return
	}
	d.Seeded = true
	d.resetDemo(locale)
}

func (d *composerUtilityRailDemo) resetDemo(locale string) {
	d.Composer.ClearDraft()
	d.composerTopTray.reset(locale)
	d.ShowTaskSidebar = true
	d.composerExecutionSettings.reset()
	if d.Context != nil {
		d.Context.Dismiss()
	}
	d.Context = meter.NewContextCapacityState(meter.ContextSnapshot{
		Readable: true,
		Ref: meter.ContextRef{
			Program:  "editor",
			Session:  "sess-composer-06",
			Window:   "win-1",
			Snapshot: "snap-06",
			Request:  "req-06",
			Source:   "observed",
		},
		Percent:              "28.5%",
		Used:                 meter.ContextAmount{Known: true, Amount: 57000, Text: "57k"},
		Window:               meter.ContextAmount{Known: true, Amount: 200000, Text: "200k"},
		Remaining:            meter.ContextAmount{Known: true, Amount: 143000, Text: "143k"},
		CategoriesComparable: true,
		Categories: []meter.ContextCategory{
			{ID: "system", Name: composerToolbarCopy(locale, "CatSystem"), Value: meter.ContextAmount{Known: true, Amount: 14000, Text: "14k"}, Color: meter.UsageColor(nil, contextDemoColorSlot("system")), Readable: true},
			{ID: "files", Name: composerToolbarCopy(locale, "CatFiles"), Value: meter.ContextAmount{Known: true, Amount: 16000, Text: "16k"}, Color: meter.UsageColor(nil, contextDemoColorSlot("files")), Readable: true},
			{ID: "tools", Name: composerToolbarCopy(locale, "CatTools"), Value: meter.ContextAmount{Known: true, Amount: 9000, Text: "9k"}, Color: meter.UsageColor(nil, contextDemoColorSlot("tools")), Readable: true},
			{ID: "history", Name: composerToolbarCopy(locale, "CatHistory"), Value: meter.ContextAmount{Known: true, Amount: 18000, Text: "18k"}, Color: meter.UsageColor(nil, contextDemoColorSlot("messages")), Readable: true},
		},
	})
	d.LastAction = ""
	d.LastDetail = ""
}

func renderComposerUtilityRail(d *composerUtilityRailDemo, compactPreview bool) {
	c := ui.Current()
	ui.Watch(c.Locale, func(locale, _ string) { d.seed(locale) })
	d.bindExecution(&d.composerExecutionSettings)
	streaming := ui.NewMemo(func() bool {
		d.changed.Get()
		_, running := d.workingExecution()
		return running
	})
	minLines, maxLines := 3, 6
	if compactPreview {
		minLines, maxLines = 2, 4
	}

	stage := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(720))
	stage.Children(func() {
		galleryWithReduced(prop.Flag(compactPreview), func() {
			composer.Composer(&d.Composer, composer.Options{
				Label:       liveText(composerRailCopy, "Label"),
				Placeholder: liveText(composerRailCopy, "Placeholder"),
				Status: func() composer.Status {
					if streaming.Get() {
						return composer.StatusStreaming
					}
					return composer.StatusIdle
				},
				SendModeVisibility: composer.SendModeHidden,
				SubmitShortcut:     composer.SubmitEnter,
				MinLines:           minLines,
				MaxLines:           maxLines,
				TopTray: func() {
					d.renderTopTray("composer-06", compactPreview)
				},
				Completion: composer.CompletionOptions{
					Items: func() []composer.CompletionItem { return d.completionCommands(c.Locale()) },
					OnCommand: func(item composer.CompletionItem, args string) {
						d.runUtility(c.Locale(), item.ShortToken, args)
					},
				},
				Toolbar: composer.ToolbarOptions{
					Execution: d.composerExecutionSettings.options(c.Locale, nil),
					Context: composer.ContextOptions{
						State: d.Context,
					},
				},
				OnSubmit: func(ev composer.SubmitEvent) {
					defer d.changed.Notify()
					locale := c.Locale()
					trimmed := strings.TrimSpace(ev.Text)
					token, args := splitComposerCommand(trimmed)
					if d.runUtility(locale, token, args) {
						d.Composer.ClearDraft()
						return
					}
					d.LastAction = "submit"
					d.LastDetail = galleryText(locale, "composerRailFeedbackSubmit", map[string]any{"text": trimmed})
					d.Composer.ClearDraft()
				},
				OnStop: func() {
					defer d.changed.Notify()
					d.WorkingExecKey = "stopped"
					d.LastAction = "stop"
					d.LastDetail = composerOrchCopy(c.Locale(), "FeedbackStopped")
				},
			}).Key("composer-utility-rail-live")
		}, style.Width(style.Fill), style.MinWidth(0))
	})
}

func renderComposerUtilityRailControls(d *composerUtilityRailDemo) {
	c := ui.Current()

	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(720), style.Gap(14)).Children(func() {
		d.renderExecutionControls()

		ui.Text(liveText(composerRailCopy, "GoalStatusHeading")).
			Style(composerCaptionSize(), style.FontWeight(500), style.TextColor(style.Palette.TextMuted))
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Align(style.Center), style.Gap(10)).Children(func() {
			goal := ui.NewSignal(d.GoalStatusKey)
			ui.Watch(func() string { d.changed.Get(); return d.GoalStatusKey }, func(v, _ string) { goal.Set(v) })
			segmented.Segmented(goal, func() []segmented.SegmentOption {
				locale := c.Locale()
				return []segmented.SegmentOption{
					{ID: "inactive", Label: composerRailCopy(locale, "GoalOff")},
					{ID: "active", Label: composerRailCopy(locale, "GoalActive")},
					{ID: "paused", Label: composerRailCopy(locale, "GoalPaused")},
					{ID: "completed", Label: composerRailCopy(locale, "GoalDone")},
				}
			}, segmented.Options{OnChange: func(v string) { d.GoalStatusKey = v; d.changed.Notify() }}).Key("rail-goal-seg")

			composerAction(button.Button(liveText(composerRailCopy, "BtnAddTask"), button.Options{
				Icon:  icons.Plus,
				Style: button.Style{Variant: button.Neutral, Size: button.Small},
			}).Key("rail-add-task"), func() {
				defer d.changed.Notify()
				locale := c.Locale()
				d.TaskSeq++
				id := fmt.Sprintf("task-%d", d.TaskSeq)
				d.Tasks = append([]taskmonitor.Task{{
					ID:      id,
					Title:   galleryText(locale, "composerRailAddedTaskTitle", map[string]any{"n": fmt.Sprint(d.TaskSeq)}),
					Kind:    taskmonitor.TaskCommand,
					Status:  taskmonitor.TaskRunning,
					Elapsed: "0.4s",
					Summary: composerRailCopy(locale, "AddedTaskSummary"),
					CanStop: true,
					CanOpen: true,
				}}, d.Tasks...)
				d.LastAction = "task-add"
				d.LastDetail = galleryText(locale, "composerRailFeedbackTaskAdd", map[string]any{"n": fmt.Sprint(d.TaskSeq)})
			})

			composerAction(button.Button(liveText(composerOrchCopy, "BtnReset"), button.Options{
				Icon:  icons.RotateCcw,
				Style: button.Style{Variant: button.Quiet, Size: button.Small},
			}).Key("rail-reset"), func() {
				defer d.changed.Notify()
				d.resetDemo(c.Locale())
			})
		})

		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6)).Children(func() {
			ui.Text(liveText(composerRailCopy, "SidebarMirrorHeading")).
				Style(composerCaptionSize(), style.FontWeight(600), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))

			taskmonitor.Panel(&d.TasksSidebar, func() []taskmonitor.Task { d.changed.Get(); return d.Tasks }, d.taskMonitorOptions(c.Locale, true)).Key("rail-sidebar-panel")
		})

		ui.Text(func() string { d.changed.Get(); return d.feedback(c.Locale()) }).Role(ui.RoleStatus).
			Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.Ellipsis("…"))
	})
}

func (s *State) composerUtilityRailDetail() documentDetail {
	d := &s.Composers.UtilityRailForm
	if s.Browser.ModuleStageOnly {
		d = &s.Composers.UtilityRailModule
	}
	d.seed(s.locale)
	return documentDetail{
		Stages: []documentStage{{
			ID:    "preview",
			Title: galleryText(s.locale, "documentSections01"),
			Preview: func(_ float32) {
				renderComposerUtilityRail(d, false)
			},
			Settings: func() {
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(20)).Children(func() {
					renderComposerUtilityRailControls(d)
					ui.DynamicOn(func() *composerWorkingSettings { d.changed.Get(); return d.WorkingSettings }, func(settings *composerWorkingSettings) { settings.render(&d.composerTopTray) })
				})
			},
		}},
		Code: compiledExample("Composer-05"),
	}
}

func composerUtilityRailCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            763,
		ID:               composerUtilityRailID,
		Name:             composerRailCopy("zh-Hans", "Title"),
		ShortName:        galleryText("zh-Hans", "catalog_composer_utility_rail_short"),
		Purpose:          galleryText("zh-Hans", "catalog_composer_utility_rail_purpose"),
		NavigationGroup:  "AI 组件",
		NavigationModule: "AI 输入框",
		Category:         "AI 输入",
		Topic:            "composer",
		Guide:            "composer",
		sourceFile:       "composer_utility_rail.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) documentDetail { return s.composerUtilityRailDetail() },
	}
}

package gallery

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type taskChecklistDemo struct {
	States                              *ui.Signal[*[4]status.State]
	Details, Actions, Reduced, Reversed *ui.Signal[bool]
	LastID                              *ui.Signal[string]
}

type taskChecklistFamily struct {
	initialized                  bool
	Standard, Narrow             taskChecklistDemo
	moduleStandard, moduleNarrow taskChecklistDemo
}

func initialChecklistStates() [4]status.State {
	return [4]status.State{status.Done, status.Running, status.Failed, status.Pending}
}

func (f *taskChecklistFamily) ensure() *taskChecklistFamily {
	if f.initialized {
		return f
	}
	makeDemo := func(standard bool) taskChecklistDemo {
		return taskChecklistDemo{
			States:  ui.NewSignalFunc(new(initialChecklistStates()), func(a, b *[4]status.State) bool { return *a == *b }),
			Details: ui.NewSignal(standard), Actions: ui.NewSignal(standard),
			Reduced: ui.NewSignal(false), Reversed: ui.NewSignal(false), LastID: ui.NewSignal(""),
		}
	}
	*f = taskChecklistFamily{
		Standard: makeDemo(true), Narrow: makeDemo(false),
		moduleStandard: makeDemo(true), moduleNarrow: makeDemo(false),
	}
	f.initialized = true
	return f
}

func (d *taskChecklistDemo) setCurrent(phase status.State) {
	states := *d.States.Peek()
	states[1] = phase
	d.States.Set(new(states))
}

type taskChecklistSpec struct {
	checklist.TaskChecklistOptions
	TitleText, DescText string
	Items               []checklist.TaskChecklistItem
	ReduceMotion        bool
}

func checklistHeader(language string, narrow bool) taskChecklistSpec {
	title, desc := galleryText(language, "checklistTitle"), galleryText(language, "checklistDescription")
	if narrow {
		title, desc = galleryText(language, "checklistNarrowTitle"), ""
	}
	return taskChecklistSpec{
		TaskChecklistOptions: checklist.TaskChecklistOptions{
			Title:       prop.Str(title),
			Description: prop.Str(desc),
			ShowSummary: true,
		},
		TitleText: title,
		DescText:  desc,
	}
}

func checklistOptions(d *taskChecklistDemo, language string, narrow bool) taskChecklistSpec {
	o := checklistHeader(language, narrow)
	o.ReduceMotion = d.Reduced.Get()
	states, details, actions := *d.States.Get(), d.Details.Get(), d.Actions.Get()
	for i, id := range []string{"copy", "layout", "feedback", "spacing"} {
		item := checklist.TaskChecklistItem{ID: id, Title: galleryText(language, "checklistTask"+id), State: states[i]}
		if narrow && id == "layout" {
			item.Title = galleryText(language, "checklistLongTask")
		}
		if details {
			item.Detail = galleryText(language, "checklistDetail"+id)
		}
		if actions {
			item.ActionLabel = galleryText(language, "checklistView")
		}
		o.Items = append(o.Items, item)
	}
	if d.Reversed.Get() {
		for i, j := 0, len(o.Items)-1; i < j; i, j = i+1, j-1 {
			o.Items[i], o.Items[j] = o.Items[j], o.Items[i]
		}
	}
	return o
}

func (s *State) taskChecklistDetail() documentDetail {
	s.TaskChecklist.ensure()
	return s.TaskChecklist.detail(s.locale, s.Browser.ModuleStageOnly)
}

func (f *taskChecklistFamily) detail(locale string, module bool) documentDetail {
	standard, compact := &f.Standard, &f.Narrow
	if module {
		standard, compact = &f.moduleStandard, &f.moduleNarrow
	}
	stages := make([]documentStage, 0, 2)
	for _, narrow := range []bool{false, true} {
		id, titleKey, limit, d := "standard", "checklistStandardTitle", float32(640), standard
		if narrow {
			id, titleKey, limit, d = "narrow", "checklistNarrowExample", 300, compact
		}
		stage := documentStage{
			ID:    id,
			Title: galleryText(locale, titleKey),
			Preview: func(_ float32) {
				c := ui.Current()
				var opts checklist.TaskChecklistOptions
				if narrow {
					opts = checklist.TaskChecklistOptions{
						Title:       liveGallery("checklistNarrowTitle"),
						ShowSummary: true,
					}
				} else {
					opts = checklist.TaskChecklistOptions{
						Title:       liveGallery("checklistTitle"),
						Description: liveGallery("checklistDescription"),
						ShowSummary: true,
					}
				}
				opts.OnAction = func(id string) { d.LastID.Set(id) }
				items := func() []checklist.TaskChecklistItem { return checklistOptions(d, c.Locale(), narrow).Items }
				ui.Column().Style(style.Width(style.Fill), style.MaxWidth(limit), style.MinWidth(0)).Children(func() {
					galleryWithReduced(d.Reduced, func() {
						checklist.TaskChecklist(items, opts)
					}, style.Width(style.Fill), style.MinWidth(0))
				})
			},
			Settings: func() {
				c := ui.Current()
				controlLabel := func(key string) func() string {
					return func() string {
						loc := c.Locale()
						return galleryText(loc, "checklistControl", map[string]any{"control": galleryText(loc, key), "example": galleryText(loc, titleKey)})
					}
				}
				ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl)).Children(func() {
					for _, control := range []struct {
						Key   string
						Value *ui.Signal[bool]
					}{{"checklistShowDetails", d.Details}, {"checklistShowActions", d.Actions}, {"checklistReduced", d.Reduced}} {
						control := control
						checkbox.Checkbox(control.Value, checkbox.Options{Label: liveGallery(control.Key)}).Label(controlLabel(control.Key))
					}
				})
				button.ActionGroup().Children(func() {
					for _, change := range []struct {
						Key string
						Do  func()
					}{
						{"checklistMarkDone", func() { d.setCurrent(status.Done) }},
						{"checklistMarkRunning", func() { d.setCurrent(status.Running) }},
						{"checklistReverse", toggleFlag(d.Reversed)},
						{"checklistReset", func() { d.States.Set(new(initialChecklistStates())); d.LastID.Set("") }},
					} {
						change := change
						button.Button(liveGallery(change.Key), button.Options{Style: button.Style{Size: button.Small}}).Label(controlLabel(change.Key)).OnClick(change.Do)
					}
				})
			},
		}
		stage.Feedback = func() {
			c := ui.Current()
			ui.Show(textDiffers(d.LastID, ""), func() {
				ui.Text(func() string {
					locale := c.Locale()
					for _, item := range checklistOptions(d, locale, narrow).Items {
						if item.ID == d.LastID.Get() {
							return galleryText(locale, "checklistFeedback", map[string]any{"task": item.Title})
						}
					}
					return ""
				}).Style(paintutil.BodySize(theme.TokensOf()), style.LineHeight(1.6))
			})
		}
		stages = append(stages, stage)
	}
	detail := documentDetail{Stages: stages}
	if !module {
		detail.Code = compiledExample("TaskChecklist-01")
	}
	return detail
}

func checklistCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 114, ID: "task-checklist", Name: galleryText("zh-Hans", "catalog_task_checklist_name"), ShortName: galleryText("zh-Hans", "catalog_task_checklist_name"), Purpose: galleryText("zh-Hans", "catalog_task_checklist_purpose"),
		NavigationGroup: "AI 组件", NavigationModule: "任务与计划", Category: "Mila 专用组合", Topic: "task-checklist", Guide: "checklist", sourceFile: "task_checklist.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.taskChecklistDetail() },
	}
}

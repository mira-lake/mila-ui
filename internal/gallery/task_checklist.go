package gallery

import (
	"fmt"
	"slices"
	"strings"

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

type taskChecklistCodeKey struct {
	narrow                              bool
	language                            string
	states                              [4]status.State
	details, actions, reduced, reversed bool
}

type taskChecklistDemo struct {
	States                              *ui.Signal[*[4]status.State]
	Details, Actions, Reduced, Reversed *ui.Signal[bool]
	LastID                              *ui.Signal[string]
	code                                exampleCodeCache
}

type taskChecklistFamily struct {
	Standard, Narrow             taskChecklistDemo
	moduleStandard, moduleNarrow taskChecklistDemo
}

func initialChecklistStates() [4]status.State {
	return [4]status.State{status.StatusDone, status.StatusRunning, status.StatusFailed, status.StatusPending}
}

func newTaskChecklists() taskChecklistFamily {
	makeDemo := func(standard bool) taskChecklistDemo {
		return taskChecklistDemo{
			States:  ui.NewSignalFunc(new(initialChecklistStates()), func(a, b *[4]status.State) bool { return *a == *b }),
			Details: ui.NewSignal(standard), Actions: ui.NewSignal(standard),
			Reduced: ui.NewSignal(false), Reversed: ui.NewSignal(false), LastID: ui.NewSignal(""),
		}
	}
	return taskChecklistFamily{
		Standard: makeDemo(true), Narrow: makeDemo(false),
		moduleStandard: makeDemo(true), moduleNarrow: makeDemo(false),
	}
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
		slices.Reverse(o.Items)
	}
	return o
}

func checklistDemoCode(d *taskChecklistDemo, language string, narrow bool) string {
	key := taskChecklistCodeKey{narrow: narrow, language: language, states: *d.States.Get(), details: d.Details.Get(), actions: d.Actions.Get(), reduced: d.Reduced.Get(), reversed: d.Reversed.Get()}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		o := checklistOptions(d, language, narrow)
		if d.Actions.Get() {
			o.OnAction = func(string) {}
		}
		return checklistCode(o)
	})
}

func checklistCode(o taskChecklistSpec) string {
	var b strings.Builder
	b.WriteString("checklist.TaskChecklist([]checklist.TaskChecklistItem{\n")
	for _, item := range o.Items {
		symbol := "status.StatusUnknown"
		for _, spec := range indicatorSpecs {
			if spec.State == item.State {
				symbol = spec.Symbol
			}
		}
		fmt.Fprintf(&b, "    {ID: %q, Title: %q,\n        Detail: %q, State: %s, ActionLabel: %q},\n", item.ID, item.Title, item.Detail, symbol, item.ActionLabel)
	}
	fmt.Fprintf(&b, "}, checklist.TaskChecklistOptions{\n    Title: prop.Str(%q), Description: prop.Str(%q),\n    ShowSummary: %t,\n", o.TitleText, o.DescText, o.ShowSummary)
	if o.OnAction != nil {
		b.WriteString("    OnAction: inspectOriginalTask, // receives the original item ID; does not complete it\n")
	}
	b.WriteString("}).Key(taskGroupWindowKey)")
	if o.ReduceMotion {
		return "theme.WithReducedMotion(ui.NewSignal(true), func() {\n    " + strings.ReplaceAll(b.String(), "\n", "\n    ") + "\n})"
	}
	return b.String()
}

func (s *State) taskChecklistDetail() documentDetail {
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
				language := ui.Current().Locale()
				spec := checklistHeader(language, narrow)
				opts := spec.TaskChecklistOptions
				opts.OnAction = func(id string) { d.LastID.Set(id) }
				items := func() []checklist.TaskChecklistItem { return checklistOptions(d, language, narrow).Items }
				ui.Column().Style(style.Width(style.Fill), style.MaxWidth(limit), style.MinWidth(0)).Children(func() {
					galleryWithReduced(d.Reduced, func() {
						checklist.TaskChecklist(items, opts)
					}, style.Width(style.Fill), style.MinWidth(0))
				})
			},
			Settings: func() {
				c := ui.Current()
				title := galleryText(c.Locale(), titleKey)
				controlLabel := func(control string) string {
					return galleryText(c.Locale(), "checklistControl", map[string]any{"control": control, "example": title})
				}
				ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl)).Children(func() {
					for _, control := range []struct {
						Key   string
						Value *ui.Signal[bool]
					}{{"checklistShowDetails", d.Details}, {"checklistShowActions", d.Actions}, {"checklistReduced", d.Reduced}} {
						text := galleryText(c.Locale(), control.Key)
						checkbox.Checkbox(control.Value, checkbox.Options{Label: prop.Str(text)}).Label(controlLabel(text))
					}
				})
				button.ActionGroup().Children(func() {
					for _, change := range []struct {
						Key string
						Do  func()
					}{
						{"checklistMarkDone", func() { d.setCurrent(status.StatusDone) }},
						{"checklistMarkRunning", func() { d.setCurrent(status.StatusRunning) }},
						{"checklistReverse", toggleFlag(d.Reversed)},
						{"checklistReset", func() { d.States.Set(new(initialChecklistStates())); d.LastID.Set("") }},
					} {
						text := galleryText(c.Locale(), change.Key)
						button.Button(text, button.Options{Style: button.Style{Size: button.Small}}).Label(controlLabel(text)).OnClick(change.Do)
					}
				})
			},
		}
		stage.Feedback = func() {
			locale := ui.Current().Locale()
			ui.Show(textDiffers(d.LastID, ""), func() {
				ui.Text(func() string {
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
		detail.BuildCode = func() string {
			narrow := strings.Replace(checklistDemoCode(compact, locale, true), `.Key(taskGroupWindowKey)`, `.Key(taskGroupWindowKey + "-narrow")`, 1)
			return "// Standard checklist\n" + checklistDemoCode(standard, locale, false) + "\n\n// Narrow checklist\n" + narrow
		}
	}
	return detail
}

func checklistCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 114, ID: "task-checklist", Name: galleryText("zh-Hans", "catalog_task_checklist_name"), ShortName: galleryText("zh-Hans", "catalog_task_checklist_name"), Purpose: galleryText("zh-Hans", "catalog_task_checklist_purpose"),
		NavigationGroup: "AI 组件", NavigationModule: "任务与计划", Category: "Mila 专用组合", Topic: "task-checklist", Guide: "checklist", sourceFile: "task_checklist.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.taskChecklistDetail() },
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.taskChecklistDetail(), d.ContentWidth)
		},
	}
}

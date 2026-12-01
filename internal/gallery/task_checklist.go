package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/checklist"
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
	States                              [4]status.State
	Details, Actions, Reduced, Reversed bool
	LastID                              string
	code                                exampleCodeCache[taskChecklistCodeKey]
}

type taskChecklistFamily struct{ Standard, Narrow taskChecklistDemo }

func newTaskChecklists() taskChecklistFamily {
	base := taskChecklistDemo{States: [4]status.State{status.StatusDone, status.StatusRunning, status.StatusFailed, status.StatusPending}, Details: true, Actions: true}
	narrow := base
	narrow.Details, narrow.Actions = false, false
	return taskChecklistFamily{Standard: base, Narrow: narrow}
}

func checklistOptions(d *taskChecklistDemo, language string, narrow bool) checklist.TaskChecklistOptions {
	o := checklist.TaskChecklistOptions{Title: galleryText(language, "checklistTitle"), Description: galleryText(language, "checklistDescription"), ShowSummary: true, ReduceMotion: d.Reduced}
	if narrow {
		o.Title, o.Description = galleryText(language, "checklistNarrowTitle"), ""
	}
	for i, id := range []string{"copy", "layout", "feedback", "spacing"} {
		item := checklist.TaskChecklistItem{ID: id, Title: galleryText(language, "checklistTask"+id), State: d.States[i]}
		if narrow && id == "layout" {
			item.Title = galleryText(language, "checklistLongTask")
		}
		if d.Details {
			item.Detail = galleryText(language, "checklistDetail"+id)
		}
		if d.Actions {
			item.ActionLabel = galleryText(language, "checklistView")
		}
		o.Items = append(o.Items, item)
	}
	if d.Reversed {
		slices.Reverse(o.Items)
	}
	return o
}

func checklistDemoCode(d *taskChecklistDemo, language string, narrow bool) string {
	key := taskChecklistCodeKey{narrow: narrow, language: language, states: d.States, details: d.Details, actions: d.Actions, reduced: d.Reduced, reversed: d.Reversed}
	return d.code.get(key, func() string {
		o := checklistOptions(d, language, narrow)
		if d.Actions {
			o.Action = func(string) {}
		}
		return checklistCode(o)
	})
}

func checklistCode(o checklist.TaskChecklistOptions) string {
	var b strings.Builder
	fmt.Fprintf(&b, "c.Key(taskGroupWindowKey)\nchecklist.TaskChecklist(c, checklist.TaskChecklistOptions{\n    Title: %q, Description: %q,\n    ShowSummary: %t, ReduceMotion: %t,\n    Items: []checklist.TaskChecklistItem{\n", o.Title, o.Description, o.ShowSummary, o.ReduceMotion)
	for _, item := range o.Items {
		symbol := "status.StatusUnknown"
		for _, spec := range indicatorSpecs {
			if spec.State == item.State {
				symbol = spec.Symbol
			}
		}
		fmt.Fprintf(&b, "        {ID: %q, Title: %q,\n            Detail: %q, State: %s, ActionLabel: %q},\n", item.ID, item.Title, item.Detail, symbol, item.ActionLabel)
	}
	b.WriteString("    },\n")
	if o.Action != nil {
		b.WriteString("    Action: inspectOriginalTask, // receives the original item ID; does not complete it\n")
	}
	b.WriteString("})")
	return b.String()
}

func (s *State) taskChecklistSections() []documentSection {
	var sections []documentSection
	for _, narrow := range []bool{false, true} {
		id, titleKey, descriptionKey, limit, d := "standard", "checklistStandardTitle", "checklistStandardDescription", float32(640), &s.TaskChecklist.Standard
		if narrow {
			id, titleKey, descriptionKey, limit, d = "narrow", "checklistNarrowExample", "checklistNarrowDescription", 300, &s.TaskChecklist.Narrow
		}
		sections = append(sections, documentSection{ID: id, Title: galleryText(s.locale, titleKey), Body: func(c *ui.Context, width float32) {
			title := galleryText(c.Locale(), titleKey)
			o := checklistOptions(d, c.Locale(), narrow)
			o.Action = func(id string) { d.LastID = id }
			if !s.Browser.ModuleStageOnly {
				ui.Text(c, galleryText(c.Locale(), descriptionKey)).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.6).TextColor(c.Theme().TextMuted)
			}
			example := documentExampleOptions{ID: id, Label: title, Code: checklistDemoCode(d, c.Locale(), narrow), Preview: func() {
				ui.Column(c).FillWidth().MaxWidth(limit).MinWidth(0).Children(func() { checklist.TaskChecklist(c, o) })
			}, Settings: func() {
				controlLabel := func(control string) string {
					return galleryText(c.Locale(), "checklistControl", map[string]any{"control": control, "example": title})
				}
				ui.Row(c).Wrap().Gap(theme.SpaceControl).Children(func() {
					for _, control := range []struct {
						Key   string
						Value *bool
					}{{"checklistShowDetails", &d.Details}, {"checklistShowActions", &d.Actions}, {"checklistReduced", &d.Reduced}} {
						text := galleryText(c.Locale(), control.Key)
						checkbox.Checkbox(c, control.Value, checkbox.Options{Label: text}).Label(controlLabel(text))
					}
				})
				button.ActionGroup(c).Children(func() {
					for _, change := range []struct {
						Key string
						Do  func()
					}{{"checklistMarkDone", func() { d.States[1] = status.StatusDone }}, {"checklistMarkRunning", func() { d.States[1] = status.StatusRunning }}, {"checklistReverse", func() { d.Reversed = !d.Reversed }}, {"checklistReset", func() { d.States = newTaskChecklists().Standard.States; d.LastID = "" }}} {
						text := galleryText(c.Locale(), change.Key)
						button.Button(c, text, button.Options{Style: button.Style{Size: button.Small, ReduceMotion: true}}).Label(controlLabel(text)).OnClick(change.Do)
					}
				})
			}}
			for _, item := range o.Items {
				if item.ID == d.LastID {
					example.Feedback = func() {
						ui.Text(c, galleryText(c.Locale(), "checklistFeedback", map[string]any{"task": item.Title})).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.6)
					}
				}
			}
			s.documentExample(c, example)
		}})
	}
	return append(sections, documentSection{ID: "contract", Title: galleryText(s.locale, "indicatorContractTitle"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, galleryText(c.Locale(), "checklistContract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
	}})
}

func checklistCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 114, ID: "task-checklist", Name: galleryText("zh-Hans", "catalog_task_checklist_name"), ShortName: galleryText("zh-Hans", "catalog_task_checklist_name"), Purpose: galleryText("zh-Hans", "catalog_task_checklist_purpose"),
		NavigationGroup: "AI 组件", NavigationModule: "任务与计划", Category: "Mila 专用组合", Topic: "task-checklist", sourceFile: "task_checklist.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.taskChecklistSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.taskChecklistSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}

package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/stepper"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var stepperIDs = []string{"stepper-basic", "stepper-icons", "stepper-below", "stepper-vertical", "stepper-error", "stepper-selectable", "stepper-dots", "task-plan-updates"}

func stepperIndex(id string) int { return slices.Index(stepperIDs, id) }
func stepCopy(language, key string, args ...map[string]any) string {
	return galleryText(language, "step"+key, args...)
}

var flowStepIDs = []string{"login", "verify", "pay", "done"}
var todoStepIDs = []string{"review", "build", "test", "ship"}

type stepCodeKey struct {
	index                      int
	language                   string
	revision                   uint64
	disabled, details, reduced bool
}

type stepChecklistKey struct {
	language string
	revision uint64
	details  bool
}

type stepperDemo struct {
	Model                      stepper.State
	Disabled, Details, Reduced *ui.Signal[bool]
	InspectedID                *ui.Signal[string]
	language                   string
	detailKeys                 map[string]string
	code                       exampleCodeCache[stepCodeKey]
	checklistKey               stepChecklistKey
	checklist                  []checklist.TaskChecklistItem
}

type stepperFamily struct{ Forms, Modules, Previews [8]stepperDemo }

func newStepperDemo(index int) stepperDemo {
	d := stepperDemo{
		Details:     ui.NewSignal(index == 2 || index == 3 || index == 4 || index == 7),
		Disabled:    ui.NewSignal(false),
		Reduced:     ui.NewSignal(false),
		InspectedID: ui.NewSignal(""),
		detailKeys:  make(map[string]string),
	}
	ids := flowStepIDs
	if index == 7 {
		ids = todoStepIDs
	}
	items := make([]stepper.StepItem, len(ids))
	for i, id := range ids {
		state := status.StatusPending
		if i == 0 {
			state = status.StatusDone
		}
		if i == 1 {
			state = status.StatusRunning
		}
		items[i] = stepper.StepItem{ID: id, State: state}
		d.detailKeys[id] = "Detail" + id
	}
	current := ids[1]
	if index == 1 || index == 6 {
		items[1].State = status.StatusDone
		items[2].State = status.StatusRunning
		current = ids[2]
	}
	if index == 1 {
		for i, icon := range [...]*ui.SVG{icons.UserRound(), icons.Shield(), icons.CreditCard(), icons.Smile()} {
			items[i].Icon = icon
		}
	}
	if index == 4 {
		items[1].State = status.StatusFailed
		d.detailKeys[ids[1]] = "Failure"
	}
	if index == 5 {
		items[3].Disabled = true
	}
	if err := d.Model.Replace(items, current); err != nil {
		panic(err)
	}
	return d
}

func newStepperFamily() stepperFamily {
	var f stepperFamily
	for i := range f.Forms {
		f.Forms[i] = newStepperDemo(i)
		f.Modules[i] = newStepperDemo(i)
		f.Previews[i] = newStepperDemo(i)
	}
	return f
}

func (d *stepperDemo) localize(language string) {
	language = exampleLocale([]string{language})
	if d.language == language {
		return
	}
	d.language = language
	for i := range d.Model.Items {
		d.localizeItem(&d.Model.Items[i], language)
	}
	d.Model.Notify()
}

func (d *stepperDemo) localizeItem(item *stepper.StepItem, language string) {
	item.Title = stepCopy(language, "Title"+item.ID)
	item.Detail = ""
	if key := d.detailKeys[item.ID]; key != "" {
		item.Detail = stepCopy(language, key)
	}
}

func (d *stepperDemo) updateCurrent(state status.State) {
	key := "Updating"
	if state == status.StatusFailed {
		key = "Failure"
	}
	if d.Model.Update(d.Model.CurrentID, state, stepCopy(d.language, key)) {
		d.detailKeys[d.Model.CurrentID] = key
	}
}

func (d *stepperDemo) advance() {
	current := d.Model.CurrentID
	if current == "" {
		return
	}
	doneKey := "Detail" + current
	d.Model.Update(current, status.StatusDone, stepCopy(d.language, doneKey))
	d.detailKeys[current] = doneKey
	next := ""
	after := false
	for _, item := range d.Model.Items {
		if after && item.State != status.StatusDone {
			next = item.ID
			break
		}
		if item.ID == current {
			after = true
		}
	}
	d.Model.SetCurrent(next)
	if next != "" {
		d.Model.Update(next, status.StatusRunning, stepCopy(d.language, "Updating"))
		d.detailKeys[next] = "Updating"
	}
}

func stepperItems(d *stepperDemo) []stepper.StepItem {
	_ = d.Model.Version()
	if d.Details.Get() {
		return d.Model.Items
	}
	items := slices.Clone(d.Model.Items)
	for i := range items {
		items[i].Detail = ""
	}
	return items
}

func stepperOptions(index int, d *stepperDemo) stepper.Options {
	o := stepper.Options{CurrentIDFunc: d.Model.Current, DisabledFunc: d.Disabled.Get, ReduceMotionFunc: d.Reduced.Get}
	if index == 1 {
		o.Style = stepper.StepperIcons
	}
	if index == 2 {
		o.LabelsBelow = true
	}
	if index == 3 {
		o.Vertical = true
	}
	if index == 6 {
		o.Style = stepper.StepperDots
	}
	if index == 5 {
		o.OnSelect = d.InspectedID.Set
	}
	return o
}

func (d *stepperDemo) checklistItems() []checklist.TaskChecklistItem {
	key := stepChecklistKey{d.language, d.Model.Version(), d.Details.Get()}
	if d.checklist != nil && d.checklistKey == key {
		return d.checklist
	}
	d.checklist = make([]checklist.TaskChecklistItem, len(d.Model.Items))
	d.checklistKey = key
	for i, item := range d.Model.Items {
		detail := item.Detail
		if !key.details {
			detail = ""
		}
		d.checklist[i] = checklist.TaskChecklistItem{ID: item.ID, Title: item.Title, Detail: detail, State: item.State, ActionLabel: stepCopy(d.language, "Inspect")}
	}
	return d.checklist
}

func renderStepper(index int, d *stepperDemo) {
	ui.Watch(ui.Current().Locale, func(locale, _ string) { d.localize(locale) })
	if index == 7 {
		checklist.TaskChecklist(checklist.TaskChecklistOptions{
			TitleFunc: browserLabel("stepTodoTitle"), DescriptionFunc: browserLabel("stepTodoDescription"),
			ItemsFunc: d.checklistItems, ShowSummary: true, ReduceMotionFunc: d.Reduced.Get, OnAction: d.InspectedID.Set,
		}).Disabled(d.Disabled)
	} else {
		o := stepperOptions(index, d)
		o.LabelFunc = browserLabel("stepFlowLabel")
		stepper.Stepper(func() []stepper.StepItem { return stepperItems(d) }, o)
	}
}

func stepperCode(index int, d *stepperDemo, language string) string {
	key := stepCodeKey{index, language, d.Model.Version(), d.Disabled.Get(), d.Details.Get(), d.Reduced.Get()}
	return d.code.get(key, func() string {
		var b strings.Builder
		if index == 7 {
			b.WriteString("// Retain model (stepper.State) and planInitialized (bool) with the original task group/window.\nif !planInitialized {\n")
		} else {
			b.WriteString("// Retain model (stepper.State) with the original task group/window; initialize once.\nif len(model.Items) == 0 {\n")
		}
		b.WriteString("    model.Items = []stepper.StepItem{\n")
		for _, item := range d.Model.Items {
			if d.language != language {
				d.localizeItem(&item, language)
			}
			if index != 7 && !key.details {
				item.Detail = ""
			}
			symbol := "status.StatusUnknown"
			switch item.State {
			case status.StatusPending:
				symbol = "status.StatusPending"
			case status.StatusRunning:
				symbol = "status.StatusRunning"
			case status.StatusDone:
				symbol = "status.StatusDone"
			case status.StatusFailed:
				symbol = "status.StatusFailed"
			}
			fmt.Fprintf(&b, "    {ID: %q, Title: %q, Detail: %q, State: %s, Disabled: %t", item.ID, item.Title, item.Detail, symbol, item.Disabled)
			if item.Icon != nil {
				fmt.Fprintf(&b, ", Icon: %s", iconSource(item.Icon))
			}
			b.WriteString("},\n")
		}
		fmt.Fprintf(&b, "    }\n    model.CurrentID = %q\n", d.Model.CurrentID)
		if index == 7 {
			b.WriteString("    planInitialized = true\n")
		}
		b.WriteString("}\n\n// Bind to subsequent updates of the same model.\n")
		if index == 7 {
			b.WriteString("items := func() []checklist.TaskChecklistItem {\n    steps := model.StepItems()\n    items := make([]checklist.TaskChecklistItem, len(steps))\n    for i, step := range steps {\n")
			detail := "step.Detail"
			if !key.details {
				detail = `""`
			}
			fmt.Fprintf(&b, "        items[i] = checklist.TaskChecklistItem{ID: step.ID, Title: step.Title, Detail: %s, State: step.State, ActionLabel: %q}\n    }\n    return items\n}\n", detail, stepCopy(language, "Inspect"))

			fmt.Fprintf(&b, "checklist.TaskChecklist(checklist.TaskChecklistOptions{Title: %q, Description: %q, ItemsFunc: items,\n    ShowSummary: true, ReduceMotion: %t, OnAction: inspectOriginalTask}).Key(taskGroupWindowKey).Disabled(%t)\n", stepCopy(language, "TodoTitle"), stepCopy(language, "TodoDescription"), key.reduced, key.disabled)
		} else {
			style := []string{"stepper.StepperNumbers", "stepper.StepperIcons", "stepper.StepperDots"}[stepperOptions(index, d).Style]
			fmt.Fprintf(&b, "stepper.Stepper(model.StepItems, stepper.Options{Label: %q, CurrentIDFunc: model.Current,\n    Style: %s, Vertical: %t, LabelsBelow: %t, Disabled: %t, ReduceMotion: %t", stepCopy(language, "FlowLabel"), style, index == 3, index == 2, key.disabled, key.reduced)
			if index == 5 {
				b.WriteString(", OnSelect: inspectOriginalStep")
			}
			b.WriteString("})\n")
		}
		id := flowStepIDs[1]
		if index == 7 {
			id = todoStepIDs[1]
		}
		fmt.Fprintf(&b, "\n// Adopt actual host results on this original window's UI thread:\n// ok := model.Update(%q, status.StatusRunning, %q)\n// model.SetCurrent(%q) // Highlights only; does not complete other items.\n// model.Replace(nextSnapshot, nextCurrentID) // Validate error before adoption.\n", id, stepCopy(language, "Updating"), id)
		return b.String()
	})
}

func (s *State) stepperSections(index int) documentDetail {
	d := &s.Steppers.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.Steppers.Modules[index]
	}

	var feedback func()
	if index == 5 || index == 7 {
		feedback = func() {
			c := ui.Current()
			ui.Show(func() bool { return d.InspectedID.Get() != "" }, func() {
				ui.Text(func() string {
					locale := c.Locale()
					id := d.InspectedID.Get()
					return stepCopy(locale, "InspectFeedback", map[string]any{"title": stepCopy(locale, "Title"+id)})
				}).Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Body) }))
			})
		}
	}
	maxWidth := func() float32 {
		switch index {
		case 0, 1, 4, 5:
			if d.Details.Get() {
				return 768
			}
			return 608
		case 2, 6:
			return 720
		case 3:
			return 210
		default:
			return 900
		}
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: stepCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				ui.Column().Style(style.Width(style.Fill), style.MaxWidth(maxWidth), style.MinWidth(0)).Children(func() { renderStepper(index, d) })
			},
			Settings: func() {
				c := ui.Current()
				ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceControl)).Children(func() {
					ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl)).Children(func() {
						checkbox.Checkbox(d.Details, checkbox.Options{LabelFunc: browserLabel("stepDetails")})
						checkbox.Checkbox(d.Reduced, checkbox.Options{LabelFunc: browserLabel("stepReduced")})
						checkbox.Checkbox(d.Disabled, checkbox.Options{LabelFunc: browserLabel("stepDisabled")})
					})

					ui.Text(browserLabel("stepUpdateLabel")).Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Caption) }), style.TextColor(style.Palette.TextMuted))
					ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
						finished := func() bool { return d.Model.Current() == "" }
						button.Button(browserLabel("stepAdvance"), button.Options{Style: button.Style{Size: button.Small}}).Disabled(finished).OnClick(d.advance)
						button.Button(browserLabel("stepFail"), button.Options{Style: button.Style{Size: button.Small}}).Disabled(finished).OnClick(func() { d.updateCurrent(status.StatusFailed) })
						button.Button(browserLabel("stepRetry"), button.Options{Style: button.Style{Size: button.Small}}).Disabled(finished).OnClick(func() { d.updateCurrent(status.StatusRunning) })
						button.Button(browserLabel("stepReplace"), button.Options{Style: button.Style{Size: button.Small}}).OnClick(func() {
							initial := newStepperDemo(index)
							initial.localize(c.Locale())
							d.detailKeys, d.language = initial.detailKeys, initial.language
							d.InspectedID.Set("")
							if err := d.Model.Replace(initial.Model.Items, initial.Model.CurrentID); err != nil {
								panic(err)
							}
						})
					})
				})
			},
			Feedback: feedback,
		}},
		BuildCode: func() string { return stepperCode(index, d, s.locale) },
	}
}

func stepperCatalogEntry(index int, id string) CatalogEntry {
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	group, module, topic := "基础控件", "步骤条", "stepper"
	if index == 7 {
		group, module = "AI 组件", "任务与计划"
	}
	return CatalogEntry{Index: 174 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: group, NavigationModule: module, Category: "反馈与状态", Topic: topic, Guide: "stepper", sourceFile: "stepper.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.stepperSections(index), d.ContentWidth)
		}, sections: func(s *State) documentDetail { return s.stepperSections(index) }}
}

package gallery

import (
	"fmt"
	"slices"
	"strings"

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
	Model                      stepper.StepperState
	Disabled, Details, Reduced bool
	InspectedID                string
	language                   string
	detailKeys                 map[string]string
	revision                   uint64
	code                       exampleCodeCache[stepCodeKey]
	checklistKey               stepChecklistKey
	checklist                  []checklist.TaskChecklistItem
}
type stepperFamily struct{ Forms, Previews [8]stepperDemo }

func newStepperDemo(index int) stepperDemo {
	d := stepperDemo{Details: index == 2 || index == 3 || index == 4 || index == 7, detailKeys: make(map[string]string)}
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
		item := &d.Model.Items[i]
		item.Title = stepCopy(language, "Title"+item.ID)
		item.Detail = ""
		if key := d.detailKeys[item.ID]; key != "" {
			item.Detail = stepCopy(language, key)
		}
	}
}
func (d *stepperDemo) updateCurrent(state status.StatusState) {
	key := "Updating"
	if state == status.StatusFailed {
		key = "Failure"
	}
	if d.Model.Update(d.Model.CurrentID, state, stepCopy(d.language, key)) {
		d.detailKeys[d.Model.CurrentID] = key
		d.revision++
	}
}
func (d *stepperDemo) advance() {
	current := d.Model.CurrentID
	if current == "" {
		return
	}
	d.Model.Update(current, status.StatusDone, "")
	d.detailKeys[current] = ""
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
	d.revision++
}
func stepperItems(d *stepperDemo) []stepper.StepItem {
	if d.Details {
		return d.Model.Items
	}
	items := slices.Clone(d.Model.Items)
	for i := range items {
		items[i].Detail = ""
	}
	return items
}
func stepperOptions(index int, d *stepperDemo, language string) stepper.StepperOptions {
	o := stepper.StepperOptions{Label: stepCopy(language, "FlowLabel"), CurrentID: d.Model.CurrentID, Disabled: d.Disabled, ReduceMotion: d.Reduced}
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
		o.OnSelect = func(id string) { d.InspectedID = id }
	}
	return o
}
func (d *stepperDemo) checklistItems() []checklist.TaskChecklistItem {
	key := stepChecklistKey{d.language, d.revision, d.Details}
	if d.checklist != nil && d.checklistKey == key {
		return d.checklist
	}
	d.checklist = make([]checklist.TaskChecklistItem, len(d.Model.Items))
	d.checklistKey = key
	for i, item := range d.Model.Items {
		detail := item.Detail
		if !d.Details {
			detail = ""
		}
		d.checklist[i] = checklist.TaskChecklistItem{ID: item.ID, Title: item.Title, Detail: detail, State: item.State, ActionLabel: stepCopy(d.language, "Inspect")}
	}
	return d.checklist
}
func renderStepper(c *ui.Context, index int, d *stepperDemo) {
	d.localize(c.Locale())
	c.Key("sequence")
	if index == 7 {
		checklist.TaskChecklist(c, checklist.TaskChecklistOptions{Title: stepCopy(c.Locale(), "TodoTitle"), Description: stepCopy(c.Locale(), "TodoDescription"), Items: d.checklistItems(), ShowSummary: true, ReduceMotion: d.Reduced, Action: func(id string) { d.InspectedID = id }}).Disabled(d.Disabled)
	} else {
		stepper.Stepper(c, stepperItems(d), stepperOptions(index, d, c.Locale()))
	}
}
func stepperCode(index int, d *stepperDemo, language string) string {
	d.localize(language)
	key := stepCodeKey{index, language, d.revision, d.Disabled, d.Details, d.Reduced}
	return d.code.get(key, func() string {
		var b strings.Builder
		items := d.Model.Items
		if index == 7 {
			b.WriteString("// Retain model (stepper.StepperState) and planInitialized (bool) with the original task group/window.\nif !planInitialized {\n")
		} else {
			items = stepperItems(d)
			b.WriteString("// Retain model (stepper.StepperState) with the original task group/window; initialize once.\nif len(model.Items) == 0 {\n")
		}
		b.WriteString("    if err := model.Replace([]stepper.StepItem{\n")
		for _, item := range items {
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
			if index == 1 {
				name := map[string]string{"login": "UserRound", "verify": "Shield", "pay": "CreditCard", "done": "Smile"}[item.ID]
				fmt.Fprintf(&b, ", Icon: icons.%s()", name)
			}
			b.WriteString("},\n")
		}
		fmt.Fprintf(&b, "    }, %q); err != nil { panic(err) }\n", d.Model.CurrentID)
		if index == 7 {
			b.WriteString("    planInitialized = true\n")
		}
		b.WriteString("}\n\n// View: read supplied facts. Never reset the retained model in each build.\n")
		if index == 7 {
			b.WriteString("items := make([]checklist.TaskChecklistItem, len(model.Items))\nfor i, step := range model.Items {\n")
			detail := "step.Detail"
			if !d.Details {
				detail = `""`
			}
			fmt.Fprintf(&b, "    items[i] = checklist.TaskChecklistItem{ID: step.ID, Title: step.Title, Detail: %s, State: step.State, ActionLabel: %q}\n}\n", detail, stepCopy(language, "Inspect"))
			b.WriteString("c.Key(taskGroupWindowKey)\n")
			fmt.Fprintf(&b, "checklist.TaskChecklist(c, checklist.TaskChecklistOptions{Title: %q, Description: %q, Items: items,\n    ShowSummary: true, ReduceMotion: %t, Action: inspectOriginalTask}).Disabled(%t)\n", stepCopy(language, "TodoTitle"), stepCopy(language, "TodoDescription"), d.Reduced, d.Disabled)
		} else {
			style := []string{"stepper.StepperNumbers", "stepper.StepperIcons", "stepper.StepperDots"}[stepperOptions(index, d, language).Style]
			fmt.Fprintf(&b, "stepper.Stepper(c, model.Items, stepper.StepperOptions{Label: %q, CurrentID: model.CurrentID,\n    Style: %s, Vertical: %t, LabelsBelow: %t, Disabled: %t, ReduceMotion: %t", stepCopy(language, "FlowLabel"), style, index == 3, index == 2, d.Disabled, d.Reduced)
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
func (s *State) stepperSections(index int) []documentSection {
	d := &s.Steppers.Forms[index]
	return []documentSection{{ID: "usage", Title: stepCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
		language := c.Locale()
		d.localize(language)
		var feedback func()
		for _, item := range d.Model.Items {
			if d.InspectedID != "" && item.ID == d.InspectedID {
				title := item.Title
				feedback = func() {
					ui.Text(c, stepCopy(language, "InspectFeedback", map[string]any{"title": title})).FontSize(theme.FontBody)
				}
				break
			}
		}

		maxWidth := float32(900)
		switch index {
		case 0, 1, 4, 5:
			maxWidth = 608
			if d.Details {
				maxWidth = 768
			}
		case 2, 6:
			maxWidth = 720
		case 3:
			maxWidth = 210
		}
		s.documentExample(c, documentExampleOptions{ID: "usage", Label: stepCopy(c.Locale(), "Usage"), Code: stepperCode(index, d, c.Locale()), Preview: func() {
			ui.Column(c).FillWidth().MaxWidth(maxWidth).MinWidth(0).Children(func() { renderStepper(c, index, d) })
		}, Settings: func() {
			ui.Column(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
				ui.Row(c).Wrap().Gap(theme.SpaceControl).Children(func() {
					checkbox.Checkbox(c, &d.Details, checkbox.CheckboxOptions{Label: stepCopy(c.Locale(), "Details")})
					checkbox.Checkbox(c, &d.Reduced, checkbox.CheckboxOptions{Label: stepCopy(c.Locale(), "Reduced")})
					checkbox.Checkbox(c, &d.Disabled, checkbox.CheckboxOptions{Label: stepCopy(c.Locale(), "Disabled")})
				})
				ui.Text(c, stepCopy(c.Locale(), "UpdateLabel")).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
				ui.Row(c).Wrap().Gap(8).Children(func() {
					button.Button(c, stepCopy(c.Locale(), "Advance"), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small}}).Disabled(d.Model.CurrentID == "").OnClick(d.advance)
					button.Button(c, stepCopy(c.Locale(), "Fail"), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small}}).Disabled(d.Model.CurrentID == "").OnClick(func() { d.updateCurrent(status.StatusFailed) })
					button.Button(c, stepCopy(c.Locale(), "Retry"), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small}}).Disabled(d.Model.CurrentID == "").OnClick(func() { d.updateCurrent(status.StatusRunning) })
					button.Button(c, stepCopy(c.Locale(), "Replace"), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small}}).OnClick(func() {
						reduced, details, disabled, revision := d.Reduced, d.Details, d.Disabled, d.revision
						*d = newStepperDemo(index)
						d.Reduced, d.Details, d.Disabled, d.revision = reduced, details, disabled, revision+1
						d.localize(language)
					})
				})
			})
		}, Feedback: feedback})
	}}, {ID: "updates", Title: stepCopy(s.locale, "UpdatesTitle"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, stepCopy(c.Locale(), "UpdatesContract")).FontSize(theme.FontBody).LineHeight(1.7)
	}}, {ID: "contract", Title: stepCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, stepCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
	}}}
}
func stepperCatalogEntry(index int, id string) CatalogEntry {
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	group, module, doc := "基础控件", "步骤条", "docs/components/stepper.md"
	if index == 7 {
		group, module = "AI 组件", "任务与计划"
	}
	return CatalogEntry{Index: 174 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: group, NavigationModule: module, Category: "反馈与状态", Doc: doc, Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.stepperSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		}, sections: func(s *State) []documentSection { return s.stepperSections(index) }}
}

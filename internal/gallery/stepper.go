package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"github.com/mira-lake/mila-ui/icons"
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
	Model                      mila.StepperState
	Disabled, Details, Reduced bool
	InspectedID                string
	language                   string
	detailKeys                 map[string]string
	revision                   uint64
	code                       exampleCodeCache[stepCodeKey]
	checklistKey               stepChecklistKey
	checklist                  []mila.TaskChecklistItem
}
type stepperFamily struct{ Forms, Previews [8]stepperDemo }

func newStepperDemo(index int) stepperDemo {
	d := stepperDemo{Details: index == 2 || index == 3 || index == 4 || index == 7, detailKeys: make(map[string]string)}
	ids := flowStepIDs
	if index == 7 {
		ids = todoStepIDs
	}
	items := make([]mila.StepItem, len(ids))
	for i, id := range ids {
		state := mila.StatusPending
		if i == 0 {
			state = mila.StatusDone
		}
		if i == 1 {
			state = mila.StatusRunning
		}
		items[i] = mila.StepItem{ID: id, State: state}
		d.detailKeys[id] = "Detail" + id
	}
	current := ids[1]
	if index == 1 || index == 6 {
		items[1].State = mila.StatusDone
		items[2].State = mila.StatusRunning
		current = ids[2]
	}
	if index == 4 {
		items[1].State = mila.StatusFailed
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
func (d *stepperDemo) updateCurrent(state mila.StatusState) {
	key := "Updating"
	if state == mila.StatusFailed {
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
	d.Model.Update(current, mila.StatusDone, "")
	d.detailKeys[current] = ""
	next := ""
	after := false
	for _, item := range d.Model.Items {
		if after && item.State != mila.StatusDone {
			next = item.ID
			break
		}
		if item.ID == current {
			after = true
		}
	}
	d.Model.SetCurrent(next)
	if next != "" {
		d.Model.Update(next, mila.StatusRunning, stepCopy(d.language, "Updating"))
		d.detailKeys[next] = "Updating"
	}
	d.revision++
}
func stepperItems(index int, d *stepperDemo) []mila.StepItem {
	items := slices.Clone(d.Model.Items)
	for i := range items {
		if !d.Details {
			items[i].Detail = ""
		}
		if index == 1 {
			items[i].Icon = []*ui.SVG{icons.UserRound(), icons.BadgeCheck(), icons.CreditCard(), icons.Smile()}[i%4]
		}
	}
	return items
}
func stepperOptions(index int, d *stepperDemo, language string) mila.StepperOptions {
	o := mila.StepperOptions{Label: stepCopy(language, "FlowLabel"), CurrentID: d.Model.CurrentID, Disabled: d.Disabled, ReduceMotion: d.Reduced}
	if index == 1 {
		o.Style = mila.StepperIcons
	}
	if index == 2 {
		o.LabelsBelow = true
	}
	if index == 3 {
		o.Vertical = true
	}
	if index == 6 {
		o.Style = mila.StepperDots
	}
	if index == 5 {
		o.OnSelect = func(id string) { d.InspectedID = id }
	}
	return o
}
func (d *stepperDemo) checklistItems() []mila.TaskChecklistItem {
	key := stepChecklistKey{d.language, d.revision, d.Details}
	if d.checklist != nil && d.checklistKey == key {
		return d.checklist
	}
	d.checklist = make([]mila.TaskChecklistItem, len(d.Model.Items))
	d.checklistKey = key
	for i, item := range d.Model.Items {
		detail := item.Detail
		if !d.Details {
			detail = ""
		}
		d.checklist[i] = mila.TaskChecklistItem{ID: item.ID, Title: item.Title, Detail: detail, State: item.State, ActionLabel: stepCopy(d.language, "Inspect")}
	}
	return d.checklist
}
func renderStepper(c *ui.Context, index int, d *stepperDemo) {
	d.localize(c.Locale())
	c.Key("sequence")
	if index == 7 {
		mila.TaskChecklist(c, mila.TaskChecklistOptions{Title: stepCopy(c.Locale(), "TodoTitle"), Description: stepCopy(c.Locale(), "TodoDescription"), Items: d.checklistItems(), ShowSummary: true, ReduceMotion: d.Reduced, Action: func(id string) { d.InspectedID = id }}).Disabled(d.Disabled)
	} else {
		mila.Stepper(c, stepperItems(index, d), stepperOptions(index, d, c.Locale()))
	}
}
func stepperCode(index int, d *stepperDemo, language string) string {
	d.localize(language)
	key := stepCodeKey{index, language, d.revision, d.Disabled, d.Details, d.Reduced}
	return d.code.get(key, func() string {
		var b strings.Builder
		b.WriteString("// Retain model (mila.StepperState) with the original task group/window; initialize once.\nif len(model.Items) == 0 {\n    if err := model.Replace([]mila.StepItem{\n")
		for _, item := range stepperItems(index, d) {
			symbol := "mila.StatusUnknown"
			switch item.State {
			case mila.StatusPending:
				symbol = "mila.StatusPending"
			case mila.StatusRunning:
				symbol = "mila.StatusRunning"
			case mila.StatusDone:
				symbol = "mila.StatusDone"
			case mila.StatusFailed:
				symbol = "mila.StatusFailed"
			}
			fmt.Fprintf(&b, "    {ID: %q, Title: %q, Detail: %q, State: %s, Disabled: %t", item.ID, item.Title, item.Detail, symbol, item.Disabled)
			if index == 1 {
				name := map[string]string{"login": "UserRound", "verify": "BadgeCheck", "pay": "CreditCard", "done": "Smile"}[item.ID]
				fmt.Fprintf(&b, ", Icon: icons.%s()", name)
			}
			b.WriteString("},\n")
		}
		fmt.Fprintf(&b, "    }, %q); err != nil { panic(err) }\n}\n\n// View: read supplied facts. Never reset the retained model in each build.\n", d.Model.CurrentID)
		if index == 7 {
			b.WriteString("items := make([]mila.TaskChecklistItem, len(model.Items))\nfor i, step := range model.Items {\n")
			fmt.Fprintf(&b, "    items[i] = mila.TaskChecklistItem{ID: step.ID, Title: step.Title, Detail: step.Detail, State: step.State, ActionLabel: %q}\n}\n", stepCopy(language, "Inspect"))
			fmt.Fprintf(&b, "mila.TaskChecklist(c, mila.TaskChecklistOptions{Title: %q, Description: %q, Items: items,\n    ShowSummary: true, ReduceMotion: %t, Action: inspectOriginalTask}).Disabled(%t)\n", stepCopy(language, "TodoTitle"), stepCopy(language, "TodoDescription"), d.Reduced, d.Disabled)
		} else {
			style := []string{"mila.StepperNumbers", "mila.StepperIcons", "mila.StepperDots"}[stepperOptions(index, d, language).Style]
			fmt.Fprintf(&b, "mila.Stepper(c, model.Items, mila.StepperOptions{Label: %q, CurrentID: model.CurrentID,\n    Style: %s, Vertical: %t, LabelsBelow: %t, Disabled: %t, ReduceMotion: %t", stepCopy(language, "FlowLabel"), style, index == 3, index == 2, d.Disabled, d.Reduced)
			if index == 5 {
				b.WriteString(", OnSelect: inspectOriginalStep")
			}
			b.WriteString("})\n")
		}
		id := flowStepIDs[1]
		if index == 7 {
			id = todoStepIDs[1]
		}
		fmt.Fprintf(&b, "\n// Adopt actual host results on this original window's UI thread:\n// ok := model.Update(%q, mila.StatusRunning, %q)\n// model.SetCurrent(%q) // Highlights only; does not complete other items.\n// model.Replace(nextSnapshot, nextCurrentID) // Validate error before adoption.\n", id, stepCopy(language, "Updating"), id)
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
					ui.Text(c, stepCopy(language, "InspectFeedback", map[string]any{"title": title})).FontSize(mila.FontBody)
				}
				break
			}
		}

		s.documentExample(c, documentExampleOptions{ID: "usage", Label: stepCopy(c.Locale(), "Usage"), Code: stepperCode(index, d, c.Locale()), Preview: func() {
			ui.Column(c).FillWidth().MaxWidth(900).MinWidth(0).Children(func() { renderStepper(c, index, d) })
		}, Settings: func() {
			ui.Column(c).FillWidth().Gap(mila.SpaceControl).Children(func() {
				ui.Row(c).Wrap().Gap(mila.SpaceControl).Children(func() {
					mila.Checkbox(c, &d.Details, mila.CheckboxOptions{Label: stepCopy(c.Locale(), "Details")})
					mila.Checkbox(c, &d.Reduced, mila.CheckboxOptions{Label: stepCopy(c.Locale(), "Reduced")})
					mila.Checkbox(c, &d.Disabled, mila.CheckboxOptions{Label: stepCopy(c.Locale(), "Disabled")})
				})
				ui.Text(c, stepCopy(c.Locale(), "UpdateLabel")).FontSize(mila.FontCaption).TextColor(c.Theme().TextMuted)
				ui.Row(c).Wrap().Gap(mila.SpaceControl).Children(func() {
					mila.Button(c, stepCopy(c.Locale(), "Advance"), mila.ButtonOptions{Style: mila.ButtonStyle{Size: mila.Small}}).Disabled(d.Model.CurrentID == "").OnClick(d.advance)
					mila.Button(c, stepCopy(c.Locale(), "Fail"), mila.ButtonOptions{Style: mila.ButtonStyle{Size: mila.Small, Variant: mila.Quiet}}).Disabled(d.Model.CurrentID == "").OnClick(func() { d.updateCurrent(mila.StatusFailed) })
					mila.Button(c, stepCopy(c.Locale(), "Retry"), mila.ButtonOptions{Style: mila.ButtonStyle{Size: mila.Small, Variant: mila.Quiet}}).Disabled(d.Model.CurrentID == "").OnClick(func() { d.updateCurrent(mila.StatusRunning) })
					mila.Button(c, stepCopy(c.Locale(), "Replace"), mila.ButtonOptions{Style: mila.ButtonStyle{Size: mila.Small, Variant: mila.Quiet}}).OnClick(func() {
						reduced, details, disabled, revision := d.Reduced, d.Details, d.Disabled, d.revision
						*d = newStepperDemo(index)
						d.Reduced, d.Details, d.Disabled, d.revision = reduced, details, disabled, revision+1
						d.localize(language)
					})
				})
			})
		}, Feedback: feedback})
	}}, {ID: "updates", Title: stepCopy(s.locale, "UpdatesTitle"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, stepCopy(c.Locale(), "UpdatesContract")).FontSize(mila.FontBody).LineHeight(1.7)
	}}, {ID: "contract", Title: stepCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, stepCopy(c.Locale(), "Contract")).FontSize(mila.FontBody).LineHeight(1.7)
	}}}
}
func stepperCatalogEntry(index int, id string) CatalogEntry {
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	group, module, doc := "基础控件", "步骤条", "docs/stepper.md"
	if index == 7 {
		group, module = "场景组合", "任务与计划"
	}
	return CatalogEntry{Index: 174 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: group, NavigationModule: module, Category: "反馈与状态", Doc: doc, Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.stepperSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(mila.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		}, sections: func(s *State) []documentSection { return s.stepperSections(index) }}
}

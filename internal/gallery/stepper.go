package gallery

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/stepper"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var stepperIDs = []string{"stepper-basic", "stepper-icons", "stepper-below", "stepper-vertical", "stepper-error", "stepper-selectable", "stepper-dots", "task-plan-updates"}
var stepperCodes = []string{"Stepper-01", "Stepper-02", "Stepper-03", "Stepper-04", "Stepper-05", "Stepper-06", "Stepper-07", "Checklist-02"}

func stepperIndex(id string) int { return stringIndex(stepperIDs, id) }
func stepCopy(language, key string, args ...map[string]any) string {
	return galleryText(language, "step"+key, args...)
}

var flowStepIDs = []string{"login", "verify", "pay", "done"}
var todoStepIDs = []string{"review", "build", "test", "ship"}

type stepChecklistKey struct {
	language string
	revision uint64
	details  bool
}

type stepperDemo struct {
	Model                      stepper.State
	initialCurrent             string
	items                      []stepper.StepItem
	revision                   uint64
	rev                        *ui.Signal[uint64]
	Disabled, Details, Reduced *ui.Signal[bool]
	InspectedID                *ui.Signal[string]
	preserveStepDetail         bool
	language                   string
	detailKeys                 map[string]string
	checklistKey               stepChecklistKey
	checklist                  []checklist.Item
}

func (d *stepperDemo) bumpRev() {
	d.revision++
	if d.rev != nil {
		d.rev.Set(d.revision)
	}
}

func (d *stepperDemo) currentRev() uint64 {
	if d.rev != nil {
		return d.rev.Get()
	}
	return d.revision
}

func (d *stepperDemo) replace(items []stepper.StepItem, currentID string) error {
	if err := d.Model.Replace(items, currentID); err != nil {
		return err
	}
	d.items = d.Model.StepItems()
	d.bumpRev()
	return nil
}

func (d *stepperDemo) update(id string, state status.State, detail string) bool {
	if !d.Model.Update(id, state, detail) {
		return false
	}
	d.items = d.Model.StepItems()
	d.bumpRev()
	return true
}

func (d *stepperDemo) setCurrent(id string) bool {
	if !d.Model.SetCurrent(id) {
		return false
	}
	d.bumpRev()
	return true
}

type stepperFamily struct {
	initialized              bool
	Forms, Modules, Previews [8]stepperDemo
}

func newStepperDemo(index int) stepperDemo {
	d := stepperDemo{
		rev:                ui.NewSignal(uint64(0)),
		Details:            ui.NewSignal(index == 2 || index == 3 || index == 4 || index == 7),
		Disabled:           ui.NewSignal(false),
		Reduced:            ui.NewSignal(false),
		InspectedID:        ui.NewSignal(""),
		preserveStepDetail: index == 4,
		detailKeys:         make(map[string]string),
	}
	ids := flowStepIDs
	if index == 7 {
		ids = todoStepIDs
	}
	items := make([]stepper.StepItem, len(ids))
	for i, id := range ids {
		state := status.Pending
		if i == 0 {
			state = status.Done
		}
		if i == 1 {
			state = status.Running
		}
		items[i] = stepper.StepItem{ID: id, State: state}
		d.detailKeys[id] = "Detail" + id
	}
	current := ids[1]
	if index == 1 || index == 6 {
		items[1].State = status.Done
		items[2].State = status.Running
		current = ids[2]
	}
	if index == 1 {
		for i, icon := range [...]*ui.SVG{icons.UserRound(), icons.Shield(), icons.CreditCard(), icons.Smile()} {
			items[i].Icon = icon
		}
	}
	if index == 4 {
		items[1].State = status.Failed
		d.detailKeys[ids[1]] = "Failure"
	}
	if index == 5 {
		items[3].Disabled = true
	}
	// Publish the initial snapshot in the locale watch, where model writes are allowed.
	d.items, d.initialCurrent = items, current
	return d
}

func (f *stepperFamily) ensure() *stepperFamily {
	if f.initialized {
		return f
	}
	for i := range f.Forms {
		f.Forms[i] = newStepperDemo(i)
		f.Modules[i] = newStepperDemo(i)
		f.Previews[i] = newStepperDemo(i)
	}
	// Only the detail page includes the retry control for the failed step.
	for _, d := range []*stepperDemo{&f.Modules[4], &f.Previews[4]} {
		d.detailKeys[d.initialCurrent] = "FailureSummary"
	}
	f.initialized = true
	return f
}

func (d *stepperDemo) localize(language string) {
	language = exampleLocale([]string{language})
	if d.language == language {
		return
	}
	items, current := d.items, d.initialCurrent
	if d.language != "" {
		items, current = d.Model.StepItems(), d.Model.Current()
	}
	d.language = language
	for i := range items {
		d.localizeItem(&items[i], language)
	}
	if err := d.replace(items, current); err != nil {
		panic(err)
	}
}

func (d *stepperDemo) localizeItem(item *stepper.StepItem, language string) {
	item.Title = stepCopy(language, "Title"+item.ID)
	item.Detail = ""
	if key := d.detailKeys[item.ID]; key != "" {
		item.Detail = stepCopy(language, key)
	}
}

func (d *stepperDemo) updateCurrent(state status.State) {
	current := d.Model.Current()
	key := "Updating"
	if state == status.Failed {
		key = "Failure"
	} else if d.preserveStepDetail && current != "" {
		key = "Detail" + current
	}
	if d.update(current, state, stepCopy(d.language, key)) {
		d.detailKeys[current] = key
	}
}

func (d *stepperDemo) advance() {
	current := d.Model.Current()
	if current == "" {
		return
	}
	doneKey := "Detail" + current
	d.update(current, status.Done, stepCopy(d.language, doneKey))
	d.detailKeys[current] = doneKey
	next := ""
	after := false
	for _, item := range d.items {
		if after && item.State != status.Done {
			next = item.ID
			break
		}
		if item.ID == current {
			after = true
		}
	}
	d.setCurrent(next)
	if next != "" {
		nextKey := "Updating"
		if d.preserveStepDetail {
			nextKey = "Detail" + next
		}
		d.update(next, status.Running, stepCopy(d.language, nextKey))
		d.detailKeys[next] = nextKey
	}
}

func stepperItems(d *stepperDemo) []stepper.StepItem {
	_ = d.currentRev()
	if d.Details.Get() {
		return d.items
	}
	var items []stepper.StepItem
	if d.items != nil {
		items = make([]stepper.StepItem, len(d.items))
		copy(items, d.items)
	}
	for i := range items {
		items[i].Detail = ""
	}
	return items
}

func stepperOptions(index int, d *stepperDemo) stepper.Options {
	o := stepper.Options{Current: d.Model.Current}
	if index == 1 {
		o.Style = stepper.Icons
	}
	if index == 2 {
		o.LabelsBelow = true
	}
	if index == 3 {
		o.Vertical = true
	}
	if index == 6 {
		o.Style = stepper.Dots
	}
	if index == 5 {
		o.OnSelect = d.InspectedID.Set
	}
	return o
}

func (d *stepperDemo) checklistItems() []checklist.Item {
	key := stepChecklistKey{d.language, d.currentRev(), d.Details.Get()}
	if d.checklist != nil && d.checklistKey == key {
		return d.checklist
	}
	d.checklist = make([]checklist.Item, len(d.items))
	d.checklistKey = key
	for i, item := range d.items {
		detail := item.Detail
		if !key.details {
			detail = ""
		}
		d.checklist[i] = checklist.Item{ID: item.ID, Title: item.Title, Detail: detail, State: item.State, ActionLabel: stepCopy(d.language, "Inspect")}
	}
	return d.checklist
}

func renderStepper(index int, d *stepperDemo) {
	ui.Watch(ui.Current().Locale, func(locale, _ string) { d.localize(locale) })
	galleryWithReduced(d.Reduced, func() {
		if index == 7 {
			checklist.Checklist(d.checklistItems, checklist.Options{
				Title: browserLabel("stepTodoTitle"), Description: browserLabel("stepTodoDescription"),
				ShowSummary: true, OnAction: d.InspectedID.Set,
			}).Disabled(d.Disabled)
		} else {
			o := stepperOptions(index, d)
			o.Label = browserLabel("stepFlowLabel")
			stepper.Stepper(func() []stepper.StepItem { return stepperItems(d) }, o).Disabled(d.Disabled)
		}
	}, style.Width(style.Fill), style.MinWidth(0))
}

func stepStatusTagTone(st status.State) tag.Tone {
	switch st {
	case status.Done:
		return tag.Success
	case status.Running:
		return tag.Processing
	case status.Failed:
		return tag.Danger
	default:
		return tag.Neutral
	}
}

func (d *stepperDemo) statusItem(inspectedOnly bool) (stepper.StepItem, bool) {
	_ = d.currentRev()
	if inspectedOnly {
		id := d.InspectedID.Get()
		if id == "" {
			return stepper.StepItem{}, false
		}
		for _, item := range d.items {
			if item.ID == id {
				return item, true
			}
		}
		return stepper.StepItem{}, false
	}
	if current := d.Model.Current(); current != "" {
		for _, item := range d.items {
			if item.ID == current {
				return item, true
			}
		}
	}
	if len(d.items) > 0 {
		return d.items[len(d.items)-1], true
	}
	return stepper.StepItem{}, false
}

func renderStepperStatusRow(index int, d *stepperDemo) {
	c := ui.Current()
	tokens := theme.TokensOf()
	inspectedOnly := index == 5
	stateText := func() string {
		_ = c.Locale()
		if item, ok := d.statusItem(inspectedOnly); ok {
			return item.State.Text()
		}
		return ""
	}
	ui.Row().Style(
		style.Width(style.Fill),
		style.MinWidth(0),
		style.MinHeight(24),
		style.Align(style.Center),
		style.Wrap(true),
		style.Gap(theme.SpaceInline),
	).Children(func() {
		ui.Show(func() bool {
			_, ok := d.statusItem(inspectedOnly)
			return ok
		}, func() {
			ui.Text(func() string {
				locale := c.Locale()
				item, ok := d.statusItem(inspectedOnly)
				if !ok {
					return ""
				}
				title := stepCopy(locale, "Title"+item.ID)
				if inspectedOnly {
					return stepCopy(locale, "InspectFeedback", map[string]any{"title": title})
				}
				return title
			}).Role(ui.RoleStatus).Style(paintutil.PrimaryLabel(tokens))
			tag.Tag(stateText, tag.Options{
				Tone: func() tag.Tone {
					if item, ok := d.statusItem(inspectedOnly); ok {
						return stepStatusTagTone(item.State)
					}
					return tag.Neutral
				},
				Dot: true,
			}).Role(ui.RoleStatus).Label(stateText)
		})
	})
}

func (s *State) stepperSections(index int) documentDetail {
	s.Steppers.ensure()
	d := &s.Steppers.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.Steppers.Modules[index]
	}

	var feedback func()
	if index == 7 {
		feedback = func() {
			c := ui.Current()
			ui.Show(textDiffers(d.InspectedID, ""), func() {
				ui.Text(func() string {
					locale := c.Locale()
					id := d.InspectedID.Get()
					return stepCopy(locale, "InspectFeedback", map[string]any{"title": stepCopy(locale, "Title"+id)})
				}).Style(paintutil.BodySize(theme.TokensOf()))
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
		case 7:
			return 640
		default:
			return 900
		}
	}
	// Anchor the dots at their usual inset so the scrollbar grows below
	// them instead of recentering the entire example.
	dots := index == 6 && !s.Browser.ModuleStageOnly
	return documentDetail{
		Stages: []documentStage{{
			ID:       "usage",
			Title:    stepCopy(s.locale, "Usage"),
			AlignTop: dots,
			Preview: func(_ float32) {
				ui.Column().Style(style.Width(style.Fill), style.MaxWidth(maxWidth), style.MinWidth(0), style.Gap(theme.SpaceControl),
					style.When(dots, style.PaddingTop(theme.SpaceGroup)),
				).Children(func() {
					renderStepper(index, d)
					if index == 4 || index == 5 {
						renderStepperStatusRow(index, d)
					}
				})
			},
			Settings: func() {
				c := ui.Current()
				ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceControl)).Children(func() {
					ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl)).Children(func() {
						checkbox.Checkbox(d.Details, checkbox.Options{Label: browserLabel("stepDetails")})
						checkbox.Checkbox(d.Reduced, checkbox.Options{Label: browserLabel("stepReduced")})
						checkbox.Checkbox(d.Disabled, checkbox.Options{Label: browserLabel("stepDisabled")})
					})

					ui.Text(browserLabel("stepUpdateLabel")).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted))
					ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
						finished := func() bool { return d.Model.Current() == "" }
						button.Button(browserLabel("stepAdvance"), button.Options{Style: button.Style{Size: button.Small}}).Disabled(finished).OnClick(d.advance)
						button.Button(browserLabel("stepFail"), button.Options{Style: button.Style{Size: button.Small}}).Disabled(finished).OnClick(func() { d.updateCurrent(status.Failed) })
						button.Button(browserLabel("stepRetry"), button.Options{Style: button.Style{Size: button.Small}}).Disabled(finished).OnClick(func() { d.updateCurrent(status.Running) })
						button.Button(browserLabel("stepReplace"), button.Options{Style: button.Style{Size: button.Small}}).OnClick(func() {
							initial := newStepperDemo(index)
							initial.localize(c.Locale())
							d.detailKeys, d.language = initial.detailKeys, initial.language
							d.InspectedID.Set("")
							if err := d.replace(initial.items, initial.Model.Current()); err != nil {
								panic(err)
							}
						})
					})
				})
			},
			Feedback: feedback,
		}},
		Code: compiledExample(stepperCodes[index]),
	}
}

func stepperCatalogEntry(index int, id string) CatalogEntry {
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	group, module, topic := "基础控件", "步骤条", "stepper"
	if index == 7 {
		group, module = "AI 组件", "任务与计划"
	}
	return CatalogEntry{key: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: group, NavigationModule: module, Category: "反馈与状态", Topic: topic, Guide: "stepper", sourceFile: "stepper.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.stepperSections(index) }}
}
